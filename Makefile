.PHONY: dev test-env prod build test sync-data sync-api sync-user

dev:
	APP_ENV=dev GIN_MODE=debug go run ./cmd/server

test-env:
	APP_ENV=test GIN_MODE=test go run ./cmd/server

prod:
	APP_ENV=prod GIN_MODE=release go run ./cmd/server

build:
	go build -o bin/server ./cmd/server
	go build -o bin/init ./cmd/init

test:
	go test -v ./...

sync-data:
	APP_ENV=$${APP_ENV:-dev} go run ./cmd/init -task=sync_data

sync-api:
	APP_ENV=$${APP_ENV:-dev} go run ./cmd/init -task=sync_api

sync-user:
	APP_ENV=$${APP_ENV:-dev} go run ./cmd/init -task=sync_user
