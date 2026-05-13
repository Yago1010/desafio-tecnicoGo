.PHONY: proto tidy test docker-build compose-up compose-down seed

proto:
	cd api && buf generate --template buf.gen.yaml

tidy:
	go mod tidy

test:
	go test ./...

TAG?=latest
docker-build:
	docker build -f deploy/Dockerfile.gateway -t desafio-api/gateway:$(TAG) .
	docker build -f deploy/Dockerfile.users -t desafio-api/users:$(TAG) .
	docker build -f deploy/Dockerfile.movies -t desafio-api/movies:$(TAG) .
	docker build -f deploy/Dockerfile.seed -t desafio-api/seed:$(TAG) .
	docker build -f deploy/Dockerfile.worker -t desafio-api/worker:$(TAG) .

compose-up:
	docker compose -f deploy/docker-compose.yml up --build -d

compose-down:
	docker compose -f deploy/docker-compose.yml down

seed:
	docker compose -f deploy/docker-compose.yml --profile seed run --rm seed
