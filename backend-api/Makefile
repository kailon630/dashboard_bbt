.PHONY: help run build test clean install migrate

help: ## Mostra esta mensagem de ajuda
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

install: ## Instala dependências
	go mod download
	go mod tidy

run: ## Roda a aplicação
	go run cmd/api/main.go

build: ## Compila a aplicação
	go build -o dashboard-api cmd/api/main.go

test: ## Roda os testes
	go test ./... -v

clean: ## Remove binários
	rm -f dashboard-api backend-api

migrate: ## Aplica migrations no banco
	@echo "Aplicando migrations..."
	@echo "TODO: Implementar migrate com golang-migrate ou similar"

docker-up: ## Sobe containers Docker (dev)
	docker-compose up -d

docker-down: ## Para containers Docker
	docker-compose down

docker-logs: ## Mostra logs do Docker
	docker-compose logs -f
