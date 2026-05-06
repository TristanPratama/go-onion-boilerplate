ifneq (,$(wildcard ./.env))
    include .env
    export
endif

DATABASE_URL := postgresql://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable

migration-create:
	migrate create -ext sql -dir internal/migration -seq $(name)

migration-up:
	migrate -path internal/migration -database "$(DATABASE_URL)" up

migration-down:
	migrate -path internal/migration -database "$(DATABASE_URL)" down
	
run:
	go run ./cmd/app/main.go

build:
	go build ./cmd/app/main.go

test:
	go test -v ./...

test-coverage:
	go test -v -covermode=atomic -coverprofile=coverage.out -coverpkg=./... ./...
	go tool cover -html=coverage.out -o coverage.html

mock:
	go run github.com/vektra/mockery/v2@latest --all --recursive --exclude internal\\mocks --output ./internal/mocks

swagger:
	go run github.com/swaggo/swag/cmd/swag init -g ./internal/routes/routes.go

swagger-clean:
	rm -rf docs

.PHONY: migration-create migration-up migration-down run build test test-coverage mock swagger swagger-clean