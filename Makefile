-include .env
export

WEB_PORT ?= 1234

.PHONY: run migrate

run: ## Run the web app
	go run cmd/web/main.go --port=${WEB_PORT}

migrate: ## Run database migrations
	go run cmd/cli/main.go database:migrate

help: ## Show available commands
	@grep -h -E '^[a-zA-Z_-]+:.*?## .*$$' ${MAKEFILE_LIST} | awk 'BEGIN {FS = ":.*?## "}; \
	{printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

