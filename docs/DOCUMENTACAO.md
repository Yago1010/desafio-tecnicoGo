# Documentação técnica — Desafio API

Este arquivo complementa o [README](../README.md) com visão global da arquitetura, comportamento dos microsserviços, testes e **deploy em Kubernetes**.

## Componentes

### Gateway HTTP (`cmd/gateway`)

- **Contrato público REST** sob `/v1/...`.
- **OpenAPI/Swagger** servido como YAML em `/openapi.yaml` e UI estática em `/docs` ([Swagger UI via CDN](../internal/gateway/docs/swagger.go)).
- Valida payloads mínimos, traduz chamadas REST → **clientes gRPC** (`google.golang.org/grpc`) para os microsserviços internos (`users`, `movies`).
- **JWT** HS256 emitido após `/v1/auth/login` (credenciais checam no serviço `users` por gRPC). Rotas protegidas exigem `Authorization: Bearer <token>` ([middleware](../internal/gateway/httpapi/router.go)).

### Serviço `users` (`cmd/users`)

Implementa **hexagonal architecture**:

| Camada        | Pasta (referência principal)                                      |
|---------------|-------------------------------------------------------------------|
| Domínio       | [internal/users/domain](../internal/users/domain/)                |
| Casos de uso  | [internal/users/application](../internal/users/application/)      |
| Portas        | [internal/users/ports](../internal/users/ports/)                   |
| Adaptadores   | MySQL (`adapters/mysql`) e servidor gRPC (`adapters/grpc`)        |

Fluxos:

1. **`Register`** — valida entrada, gera bcrypt e insere usuário único pelo e‑mail (`UNIQUE`).
2. **`Login`** — compara bcrypt; erros são mapeados para códigos gRPC compatíveis com o gateway.

Persistência é **MySQL** (DDL idempotente no boot em [`migrate.go`](../internal/users/adapters/mysql/migrate.go)).

### Serviço `movies` (`cmd/movies`)

Separa **CQRS no nível da aplicação**:

| Lado                     | Pasta                                                | Responsabilidades principais                                                         |
|--------------------------|------------------------------------------------------|--------------------------------------------------------------------------------------|
| **Command** (escrita)    | [`application/command`](../internal/movies/application/command/) | Cria/atualiza/apaga · **publica eventos RabbitMQ após operações bem-sucedidas**    |
| **Query** (leitura)      | [`application/query`](../internal/movies/application/query/)     | Listagem paginada (Scan Dynamo + token opaco simples `id:<valor>`), `GetMovie` por id |
| **Adaptadores DynamoDB** | [`adapters/dynamodb`](../internal/movies/adapters/dynamodb/)     | Persistência única neste MVP                                                         |
| **Adaptador RabbitMQ**   | [`adapters/rabbitmq`](../internal/movies/adapters/rabbitmq/)      | Publisher + `Noop` se `RABBITMQ_URL` vazio                                           |
| **gRPC servers**        | [`adapters/grpc`](../internal/movies/adapters/grpc/)              | dois serviços gerados pelo proto: comandos × consultas                              |

Contratos protobuf: [`api/movies/v1/movies.proto`](../api/movies/v1/movies.proto).

**Decisão de modelagem DynamoDB**: tabela única `movies`, chave **`id`** (N). Seeds do dataset histórico preservam seus ids; **filmagens criadas pela API** usam **`time.Now().UnixNano()` como id novo** para reduzir risco colisão vs. registros pré-carregados.

**CQRS pragmatic**: leituras e escritas compartilham a mesma tabela física aqui por simplicidade, mas comandos sempre passam pela camada de comando e escritas publicam eventos ao message broker — o projeto orienta onde evoluir para projeções separadas/read models.

### Mensageria + worker (`cmd/worker`)

- **`movies`** publica mensagens JSON no exchange `movies` (**topic**) com routing keys como `movie.created`, `movie.updated`, `movie.deleted` (ver [`command.Service`](../internal/movies/application/command/service.go)).
- **`worker`** declara uma fila durável (`movies.events` por default), faz bind `*`/`#`, consome mensagens apenas para fins demonstrativos (observabilidade no log).

Isso garante dois canais funcionais solicitados pelo desafio: **RPC síncrono (gRPC)** + **mensageria assíncrona (RabbitMQ)**.

### Automação de seed (`cmd/seed`)

- Faz parsing **streaming do JSON grande** montado como array (`[ {...}, ... ]`) sem carregar todos os elementos na RAM.
- Garante tabela DynamoDB existe (`EnsureTable`).
- Usa **`BatchWriteItem`** em páginas de **25**.

## Variáveis de ambiente mais importantes

| Variável                         | Consumidor | Observação                                                                |
|---------------------------------|------------|----------------------------------------------------------------------------|
| `USERS_GRPC_ADDR`               | users      | address bind interno `:50051`                                              |
| `USERS_MYSQL_DSN`             | users      | DSN completo                                                              |
| `MOVIES_GRPC_ADDR`             | movies     | `:50052`                                                                   |
| `MOVIES_DYNAMODB_TABLE`        | movies     | Nome físico                                                                |
| `AWS_REGION` / `AWS_ENDPOINT_URL` / `AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY` | movies (`aws-sdk-go-v2`), seed | Credenciais “dummy” + endpoint local funcionam contra DynamoDB Local |
| `RABBITMQ_URL`                   | movies,worker | Omita em cenários só leitura (publisher `Noop`)                      |
| `JWT_SECRET`                    | gateway    | **Troque sempre fora demo**                                               |
| `USERS_GRPC_DIAL`, `MOVIES_GRPC_DIAL` | gateway | Targets `host:port` internos Compose/K8s                                 |

## Testes automatizados

| Pacote                                                             | Cobre                                                                              |
|-------------------------------------------------------------------|------------------------------------------------------------------------------------|
| [`internal/users/application`](../internal/users/application/) | Registro, login bcrypt, erro com credencial inválida                               |
| [`internal/movies/application/command`](../internal/movies/application/command/) | Fluxos comando + garantia que eventos foram publicados (publisher fake) |
| [`internal/gateway/auth`](../internal/gateway/auth/)             | Emissão/parse JWT HS256                                                           |

Rodar todos:

```bash
go test ./...
```

### Testes de integração opcionais (não obrigatórios neste projeto)

Se quiser subir infra real e usar `grpcurl`/Postman contra os servidores já expõe contratos públicos suficientemente testáveis. Uma segunda fase poderia usar `//go:build integration` ou `dockertest` sem alterar obrigatoriamente o escopo atual.

## Deploy em Kubernetes (guia rápido)

Manifests em [`deploy/k8s/`](../deploy/k8s/) criam um namespace **`desafio-api`** com infra mínima (MySQL singleton, RabbitMQ, DynamoDB Local, deployments dos binários).

### Passo-a-passo (cluster local `kind`)

1. Crie ou use um cluster (exemplo `kind`):

   ```bash
   kind create cluster --name desafio
   ```

2. Compile e carregue as imagens criadas pela raiz (`desafio-api/`):

   ```bash
   docker build -f deploy/Dockerfile.gateway -t desafio-api/gateway:latest .
   docker build -f deploy/Dockerfile.users   -t desafio-api/users:latest .
   docker build -f deploy/Dockerfile.movies  -t desafio-api/movies:latest .
   docker build -f deploy/Dockerfile.worker -t desafio-api/worker:latest .
   kind load docker-image desafio-api/gateway:latest desafio-api/users:latest \
     desafio-api/movies:latest desafio-api/worker:latest --name desafio
   ```

3. Ordem sugerida de `kubectl apply` (infra → aplicativos):

   ```bash
   kubectl apply -f deploy/k8s/namespace.yaml
   kubectl apply -f deploy/k8s/secret-mysql.yaml
   kubectl apply -f deploy/k8s/configmap-env.yaml
   kubectl apply -f deploy/k8s/mysql.yaml
   kubectl apply -f deploy/k8s/rabbitmq.yaml
   kubectl apply -f deploy/k8s/dynamodb-local.yaml

   kubectl wait --for=condition=available deployment/mysql -n desafio-api --timeout=240s || true

   kubectl apply -f deploy/k8s/users.yaml
   kubectl apply -f deploy/k8s/movies.yaml
   kubectl apply -f deploy/k8s/worker.yaml
   kubectl apply -f deploy/k8s/gateway.yaml
   ```

4. Acesso HTTP público rápido: o [`gateway.yaml`](../deploy/k8s/gateway.yaml) expõe **`NodePort 30080`**. Para `kind`, normalmente faz-se **port-mapping extra** ao criar o cluster ou usar `kubectl port-forward`:

   ```bash
   kubectl port-forward -n desafio-api svc/gateway 8080:8080
   ```

5. Seeds em cluster: DynamoDB Local do manifest é **volátil (memória)**. Para cenários grandes, você pode criar uma `Job` usando a imagem `desafio-api/seed` + `PersistentVolumeClaim` contendo cópias do dataset, ou automatizar ingestão menor para demo. Compose continua sendo o caminho recomendado para carregar **`data/movies.json` inteiro**.

### Produção AWS (visão rápida)

- Substitua `AWS_ENDPOINT_URL` vazio/`nil` quando apontando para DynamoDB gerenciado; use **Secrets** para JWT e AWS credenciais.
- RDS/Aurora (MySQL) em vez da instância containerizada.
- RabbitMQ gerenciado (Amazon MQ / cluster dedicado).

## Diagrama textual

```text
Cliente HTTP
    |
    v
Gateway (Swagger + JWT)
    |
    +-- gRPC ---> Users (Hexagonal → MySQL)
    |
    +-- gRPC ---> Movies
                      |
                      +--> DynamoDB
                      '--> RabbitMQ (eventos comando)
Worker <---------------- RabbitMQ (observe fila auditiva)
Seed job (opcional Compose) ---> DynamoDB Local (BatchWrite grande JSON)
```

## Troubleshooting rápido

| Sintoma                                                  | Possível causa                                                                   |
|----------------------------------------------------------|----------------------------------------------------------------------------------|
| `users` crash loop                                       | MySQL não pronto ou DSN divergindo do deployment                                 |
| `movies` sem eventos                                      | Rabbit inativo ou publisher `Noop` sem URL                                     |
| `gateway` erro `Unavailable` aos gRPC peers              | Nomes DNS errados nos env `*_GRPC_DIAL`; confirme `Service` porta                |
| `BatchWriteItem` `UnprocessedItems` no seed              | Throttle local pouco provável · reexecutar comando / reduzir `sleep`/tamanhos    |

## Referências públicas relacionadas ao ecossistema de skills instaláveis

- Diretório de skills (instalações auxiliares): [skills.sh](https://skills.sh/)
