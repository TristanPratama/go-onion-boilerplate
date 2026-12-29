ifneq (,$(wildcard ./.env))
    include .env
    export
endif

DB_SSLMODE ?= verify-full
DATABASE_URL := postgresql://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)

migration-create:
	go run -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.3 create -ext sql -dir internal/database/migration -seq $(name)

migration-up:
	@go run -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.3 -path internal/database/migration -database "$(DATABASE_URL)" up

migration-down:
	@go run -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.3 -path internal/database/migration -database "$(DATABASE_URL)" down 1

run:
	go run ./cmd/app/main.go

build:
	go build ./cmd/app/main.go

test:
	go test -v -coverpkg=./... ./...

test-coverage:
	go test -v -covermode=atomic -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

mock:
	go run github.com/vektra/mockery/v2@v2.53.5 --all --recursive --exclude internal/mocks --output ./internal/mocks

swagger:
	go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g ./internal/routes/routes.go --outputTypes go,json,yaml

swagger-clean:
	rm -f docs/docs.go docs/swagger.json docs/swagger.yaml

.PHONY: migration-create migration-up migration-down run build test test-coverage mock swagger swagger-clean