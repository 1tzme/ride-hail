.PHONY: help build run-driver run-ride run-admin docker-up docker-down

APP_NAME := ride-hail-system

help:
	@echo "Targets:"
	@echo "  build        Build binary"
	@echo "  run-driver   Run driver service"
	@echo "  run-ride     Run ride service"
	@echo "  run-admin    Run admin service"
	@echo "  docker-up    Start dependencies (db/rabbitmq)"
	@echo "  docker-down  Stop dependencies"

build:
	go build -o $(APP_NAME) .

run-driver:
	go run cmd/main.go driver

run-ride:
	go run cmd/main.go rider

run-admin:
	go run cmd/main.go admin

docker-up:
	docker compose up -d

docker-down:
	docker compose down
