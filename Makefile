.PHONY: build run test clean docker-build docker-up docker-down migrate

build:
	go build -o bin/server ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./...

clean:
	rm -rf bin/

docker-build:
	docker-compose build

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

migrate:
	migrate -path internal/database/migrations -database "postgres://postgres:postgres@localhost:5432/pr_service?sslmode=disable" up

