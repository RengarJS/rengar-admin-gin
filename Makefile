.PHONY: dev test-env prod build deploy test sync-data sync-api sync-user

dev:
	APP_ENV=dev go run ./cmd/server

test-env:
	APP_ENV=test go run ./cmd/server

prod:
	APP_ENV=prod go run ./cmd/server

build:
	go build -o bin/server ./cmd/server
	go build -o bin/init ./cmd/init

deploy:
	go run ./cmd/deploy

test:
	go test -v ./...

sync-data:
	APP_ENV=$${APP_ENV:-dev} go run ./cmd/init -task=sync_data

sync-api:
	APP_ENV=$${APP_ENV:-dev} go run ./cmd/init -task=sync_api

sync-user:
	APP_ENV=$${APP_ENV:-dev} go run ./cmd/init -task=sync_user
