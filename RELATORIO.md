# Relatório de testes e verificação — Desafio API

Data de geração: conforme ambiente de CI ou máquina local.

## 1. Resumo executivo

| Área | Status | Observação |
|------|--------|------------|
| Testes unitários (`go test ./...`) | **OK** (quando executado) | Cobre JWT, casos de uso de users, comandos de movies com publisher fake, e rotas HTTP do gateway com clientes gRPC falsos. |
| Stack Docker Compose (E2E real) | Depende do host | Requer **Docker Desktop** com engine ativo. No ambiente da IDE o daemon pode estar indisponível (`npipe://...dockerDesktopLinuxEngine`). |
| Kubernetes | Depende do host | Requer cluster válido; evitar `kubectl` apontando API para `http://localhost:8080` (conflita com o gateway). |

## 2. Microsserviços e responsabilidades

| Serviço | Porta (Compose interna) | Funções verificadas (código + testes) |
|---------|-------------------------|----------------------------------------|
| **gateway** | HTTP `8080` | REST `/v1/*`, JWT após login, proxy gRPC → users/movies, `/docs` e `/openapi.yaml`. Testes em `internal/gateway/httpapi/router_test.go`. |
| **users** | gRPC `50051` | `Register`, `Login`; bcrypt; MySQL. Testes em `internal/users/application/service_test.go` + servidor gRPC em `internal/users/adapters/grpc`. |
| **movies** | gRPC `50052` | CQRS em pacotes `command` e `query`; DynamoDB; eventos RabbitMQ. Testes em `internal/movies/application/command/service_test.go`. |
| **worker** | — | Consome fila `movies.events` e loga eventos (demonstração de mensageria). |
| **seed** | — | Popula DynamoDB a partir de `data/movies.json` (streaming + BatchWrite). |

## 3. Matriz de requisitos do desafio

| Requisito | Implementação | Como validar |
|-----------|---------------|----------------|
| API Gateway | `cmd/gateway` + `internal/gateway/httpapi` | `GET /healthz`, Swagger `/docs` |
| Users + MySQL | `cmd/users` + adaptador MySQL | Registro/login via HTTP; tabela criada no boot |
| Movies + DynamoDB | `cmd/movies` + adaptador AWS SDK v2 | Listar/CRUD com Bearer; seed opcional |
| gRPC entre serviços | `gen/proto`, `grpc.NewClient` no gateway | Fluxo HTTP acima já aciona gRPC |
| Mensageria | RabbitMQ + publisher em comandos | Logs do `worker` após POST/PUT/DELETE em filmes |
| CQRS | `internal/movies/application/command` vs `query` | Leituras não publicam eventos; escritas sim |
| Hexagonal (users) | `domain`, `application`, `ports`, `adapters` | Estrutura de pastas + testes com repositório em memória |
| Swagger/OpenAPI | `internal/gateway/docs/openapi.yaml` embed | `/openapi.yaml` + UI `/docs` |
| Automação seed | `cmd/seed` + profile Compose `seed` | `docker compose --profile seed run --rm seed` |
| Kubernetes | `deploy/k8s/*.yaml` | `scripts/k8s-apply.ps1` ou `kubectl apply` na ordem da documentação |
| Testes unitários | Vários pacotes `_test.go` | `go test ./...` |

## 4. Resultado dos testes unitários (comando)

```bash
cd desafio-api
go test ./... -count=1
```

Pacotes com testes:

- `internal/gateway/auth` — JWT emitir/validar.
- `internal/gateway/httpapi` — `healthz`, `openapi.yaml`, fluxo register→login→listagem com mocks gRPC, Bearer obrigatório em `/v1/movies`, POST `/v1/movies` autenticado.
- `internal/users/application` — registro, login, hash bcrypt.
- `internal/movies/application/command` — create/update/delete + publicação de eventos.

## 5. Teste end-to-end recomendado (na sua máquina)

1. `docker compose -f deploy/docker-compose.yml up --build -d`
2. `powershell -File scripts/verify-local.ps1`
3. `powershell -File scripts/e2e-http.ps1`
4. (Opcional) seed: `docker compose -f deploy/docker-compose.yml --profile seed run --rm seed`

## 6. Push para o GitHub

Repositório alvo: [https://github.com/Yago1010/desafio-tecnicoGo](https://github.com/Yago1010/desafio-tecnicoGo)

Na pasta `desafio-api/`:

```bash
git init
git add .
git commit -m "feat: API Go com gateway, users, movies, CQRS, gRPC e RabbitMQ"
git branch -M main
git remote add origin https://github.com/Yago1010/desafio-tecnicoGo.git
git push -u origin main
```

Autenticação: use **Personal Access Token** (HTTPS) ou **SSH** (`git@github.com:Yago1010/desafio-tecnicoGo.git`).

## 7. Riscos e limitações conhecidas

- **DynamoDB Local em memória** no manifest K8s: dados somem ao reiniciar o pod; seed completo no cluster não está automatizado para o JSON gigante (ver `docs/DOCUMENTACAO.md`).
- **Dataset `data/movies.json`**: ~2,7 MB — aceitável no Git; se crescer, considere Git LFS ou download externo documentado.
