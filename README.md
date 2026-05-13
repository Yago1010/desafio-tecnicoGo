# Desafio API — Go, 3 microsserviços, gRPC, CQRS, Hexagonal, MySQL, DynamoDB, RabbitMQ, Kubernetes

API do desafio técnico: **gateway HTTP** (único ponto REST + Swagger), **users** (gRPC + MySQL), **movies** (gRPC + DynamoDB + mensageria). Comunicação síncrona via **gRPC** e assíncrona via **RabbitMQ**.

- **Relatório de testes e checklist de requisitos**: [RELATORIO.md](RELATORIO.md)
- **Arquitetura aprofundada e deploy K8s**: [docs/DOCUMENTACAO.md](docs/DOCUMENTACAO.md)

Repositório sugerido no GitHub: [Yago1010/desafio-tecnicoGo](https://github.com/Yago1010/desafio-tecnicoGo)

---

## Índice

1. [Estrutura de pastas](#estrutura-de-pastas)
2. [Tecnologias e bibliotecas (e por quê)](#tecnologias-e-bibliotecas-e-por-quê)
3. [Arquiteturas (hexagonal e CQRS)](#arquiteturas-hexagonal-e-cqrs)
4. [Fluxo de dados](#fluxo-de-dados)
5. [Pré-requisitos](#pré-requisitos)
6. [Subir localmente (Docker Compose)](#subir-localmente-docker-compose)
7. [Testes unitários](#testes-unitários)
8. [Protobuf / gRPC](#protobuf--grpc)
9. [Testar com curl / PowerShell](#testar-com-curl--powershell)
10. [Build de imagens e Kubernetes](#build-de-imagens-e-kubernetes)
11. [Scripts PowerShell](#scripts-powershell)

---

## Estrutura de pastas

| Caminho | Conteúdo |
|---------|-----------|
| [`cmd/gateway`](cmd/gateway) | `main` do API Gateway HTTP. |
| [`cmd/users`](cmd/users) | `main` do microsserviço de usuários (gRPC). |
| [`cmd/movies`](cmd/movies) | `main` do microsserviço de filmes (gRPC). |
| [`cmd/worker`](cmd/worker) | Consumidor RabbitMQ (demonstração de eventos). |
| [`cmd/seed`](cmd/seed) | Job para popular DynamoDB a partir do JSON. |
| [`api/users/v1`](api/users/v1) | Protobuf do contrato `UsersService`. |
| [`api/movies/v1`](api/movies/v1) | Protobuf `MoviesCommandService` e `MoviesQueryService`. |
| [`gen/proto`](gen/proto) | Código Go gerado por **Buf** (não editar manualmente). |
| [`internal/gateway`](internal/gateway) | HTTP (Chi), JWT, embed OpenAPI/Swagger UI. |
| [`internal/users`](internal/users) | Domínio, aplicação, portas, adaptadores MySQL e gRPC. |
| [`internal/movies`](internal/movies) | CQRS (`application/command`, `application/query`), DynamoDB, RabbitMQ, gRPC. |
| [`data/movies.json`](data/movies.json) | Dataset de filmes para seed (~2,7 MB). |
| [`deploy/docker-compose.yml`](deploy/docker-compose.yml) | Orquestração local: MySQL, DynamoDB Local, RabbitMQ, serviços. |
| [`deploy/k8s`](deploy/k8s) | Manifests Kubernetes (demo). |
| [`deploy/Dockerfile.*`](deploy) | Imagens multi-stage **distroless** (superfície de ataque menor). |
| [`scripts`](scripts) | Automação PowerShell: verify local, E2E HTTP, build/load K8s. |

---

## Tecnologias e bibliotecas (e por quê)

| Tecnologia | Onde aparece | Motivo da escolha |
|------------|--------------|-------------------|
| **Go 1.22+** | Todo o monorepo | Concorrência nativa, binário único, ecossistema forte para rede e gRPC. |
| **gRPC + protobuf** | Contratos em `api/`, stubs em `gen/proto` | Contrato tipado entre microsserviços, performance e geração de código com **Buf** (lint/breaking e `buf generate` reproduzível). |
| **Buf** | [`api/buf.yaml`](api/buf.yaml), [`Makefile`](Makefile) | Padroniza geração sem depender de `protoc` manual em cada máquina. |
| **Chi** (`go-chi/chi/v5`) | [`internal/gateway/httpapi`](internal/gateway/httpapi) | Router HTTP leve, middlewares idiomáticos (`RequestID`, `Timeout`, `Recoverer`). |
| **JWT (golang-jwt/jwt/v5)** | [`internal/gateway/auth`](internal/gateway/auth) | Login stateless no gateway após validação no serviço `users`; HS256 com segredo por env. |
| **MySQL 8 + driver `go-sql-driver/mysql`** | `users` | Requisito do desafio para persistência de usuários; driver amplamente usado. |
| **bcrypt (`golang.org/x/crypto`)** | [`internal/users/application`](internal/users/application) | Hash de senha com custo padrão; evita armazenar senha em claro. |
| **AWS SDK Go v2 (DynamoDB)** | [`internal/movies/adapters/dynamodb`](internal/movies/adapters/dynamodb) | Requisito DynamoDB; SDK v2 é o caminho oficial e suporta endpoint customizado (**DynamoDB Local**). |
| **RabbitMQ (`amqp091-go`)** | movies + worker | Mensageria madura, fácil de subir em Docker e K8s; exchange **topic** para routing keys de evento. |
| **Docker Compose** | [`deploy/docker-compose.yml`](deploy/docker-compose.yml) | Um comando sobe toda a stack para desenvolvimento e demos. |
| **Kubernetes** | [`deploy/k8s`](deploy/k8s) | Requisito de deploy em cluster; manifests explícitos sem Helm para clareza em desafio júnior. |
| **Swagger / OpenAPI 3** | YAML embed + UI CDN em [`internal/gateway/docs`](internal/gateway/docs) | Contrato HTTP legível para avaliadores; UI em `/docs` sem empacotar assets pesados no binário. |
| **Google UUID** | users (IDs) | IDs únicos para usuários em formato string compatível com JWT `sub`. |

---

## Arquiteturas (hexagonal e CQRS)

### Hexagonal no serviço `users`

- **Núcleo**: [`internal/users/domain`](internal/users/domain) — entidades e erros de domínio.
- **Casos de uso**: [`internal/users/application`](internal/users/application) — `Register` e `Login`; dependem de interfaces (portas), não de MySQL diretamente.
- **Portas**: [`internal/users/ports`](internal/users/ports) — `UserRepository`.
- **Adaptadores**: MySQL e gRPC server chamam a aplicação.

**Por quê**: facilita testes com repositório em memória e troca futura de banco sem reescrever regras.

### CQRS pragmático no serviço `movies`

- **Command** ([`internal/movies/application/command`](internal/movies/application/command)): criar, atualizar, apagar; após persistência publica eventos.
- **Query** ([`internal/movies/application/query`](internal/movies/application/query)): listar e obter; só leitura DynamoDB.

**Por quê**: separa intenção de leitura vs escrita (requisito CQRS) sem duplicar banco físico neste MVP — documentado em [DOCUMENTACAO.md](docs/DOCUMENTACAO.md) como evolução possível para read models.

---

## Fluxo de dados

1. Cliente chama **HTTP** no gateway (`/v1/...`).
2. Gateway usa **clientes gRPC** para `users` (registro/login) e `movies` (CRUD + listagem).
3. `movies` grava no **DynamoDB** e envia mensagens JSON ao **RabbitMQ** em operações de escrita.
4. **Worker** consome a fila ligada ao exchange `movies` e registra eventos (prova de mensageria).

---

## Pré-requisitos

- **Go 1.22+**
- [**Buf**](https://buf.build/) — apenas se alterar `.proto` (`make proto`).
- **Docker Desktop** + plugin **Compose** — para subir a stack completa.
- **kubectl** — para Kubernetes (contexto com API real, não `http://localhost:8080` conflitante com o gateway).

---

## Subir localmente (Docker Compose)

Na raiz **`desafio-api/`**:

```bash
docker compose -f deploy/docker-compose.yml up --build -d
```

| Serviço | Host |
|---------|------|
| Gateway HTTP | `http://localhost:8080` |
| RabbitMQ Management | `http://localhost:15672` (guest/guest) |
| MySQL | `localhost:3306` (root/root) |
| DynamoDB Local | `localhost:8000` |

**Swagger**: `http://localhost:8080/docs` · especificação: `http://localhost:8080/openapi.yaml`

### Seed DynamoDB

O arquivo `data/movies.json` está no `.dockerignore` das imagens para não inflar o build; o Compose monta o volume no job `seed`:

```bash
docker compose -f deploy/docker-compose.yml --profile seed run --rm seed
```

Pode demorar (dataset grande).

---

## Testes unitários

```bash
make test
# ou
go test ./...
```

Pacotes principais com `_test.go`:

- `internal/gateway/auth` — JWT.
- `internal/gateway/httpapi` — rotas HTTP com mocks gRPC.
- `internal/users/application` — registro/login e bcrypt.
- `internal/movies/application/command` — comandos e publisher fake.

---

## Protobuf / gRPC

Após editar `api/*/v1/*.proto`:

```bash
make proto
```

---

## Testar com curl / PowerShell

Exemplo mínimo (bash):

```bash
curl -sS -X POST http://localhost:8080/v1/users \
  -H 'Content-Type: application/json' \
  -d '{"email":"bob@example.com","password":"SenhaSegura123"}'

TOKEN=$(curl -sS -X POST http://localhost:8080/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"bob@example.com","password":"SenhaSegura123"}' | jq -r '.access_token')

curl -sS "http://localhost:8080/v1/movies?page_size=5" \
  -H "Authorization: Bearer $TOKEN"
```

Fluxo completo (registro, login, listagem, CRUD) está no histórico do README original e pode usar **PowerShell** — ver também `scripts/e2e-http.ps1`.

---

## Build de imagens e Kubernetes

```bash
TAG=latest
docker build -f deploy/Dockerfile.gateway -t desafio-api/gateway:$TAG .
docker build -f deploy/Dockerfile.users -t desafio-api/users:$TAG .
docker build -f deploy/Dockerfile.movies -t desafio-api/movies:$TAG .
docker build -f deploy/Dockerfile.worker -t desafio-api/worker:$TAG .
docker build -f deploy/Dockerfile.seed -t desafio-api/seed:$TAG .
```

Detalhes de **kind**, ordem de `kubectl apply` e **port-forward** estão em [docs/DOCUMENTACAO.md](docs/DOCUMENTACAO.md).

---

## Scripts PowerShell

| Script | Uso |
|--------|-----|
| [`scripts/verify-local.ps1`](scripts/verify-local.ps1) | Sobe Compose, valida `/healthz`, `/openapi.yaml`, `/docs`. |
| [`scripts/e2e-http.ps1`](scripts/e2e-http.ps1) | Registro + login + `GET /v1/movies`. |
| [`scripts/k8s-build.ps1`](scripts/k8s-build.ps1) | Build das imagens `desafio-api/*:latest`. |
| [`scripts/k8s-load-kind.ps1`](scripts/k8s-load-kind.ps1) | `kind load docker-image ...` |
| [`scripts/k8s-dryrun.ps1`](scripts/k8s-dryrun.ps1) | `kubectl apply --dry-run=client` (cluster acessível). |
| [`scripts/k8s-apply.ps1`](scripts/k8s-apply.ps1) | `kubectl apply` + `rollout status`. |

**Atenção**: se `kubectl` usar API em `http://localhost:8080`, haverá conflito com o gateway da aplicação — ajuste o kubeconfig.

---

## Licença

Projeto de desafio técnico — use e adapte conforme necessário para avaliação ou portfólio.
