.PHONY: cache-init image-build up bash ps stop down deps

cache-init: ## Create writable caches and the course workspace owned by the host user
	mkdir -p .cache/go-build .cache/go-mod .cache/home $(WORKSPACE) bin

image-build: ## Build the toolchain image for the Go release in .go-version
	$(COMPOSE) build --pull $(GO_SERVICE)

up: cache-init ## Start the build container
	$(COMPOSE) up --detach --wait $(GO_SERVICE) 2>/dev/null || $(COMPOSE) up --detach $(GO_SERVICE)

bash: up ## Open a shell in the build container
	$(DOCKER_EXEC_TTY) bash

ps: ## Show the project's containers
	$(COMPOSE) ps --all

stop: ## Stop the containers, the course server included
	$(COMPOSE) stop

down: ## Remove the containers, keeping the caches and your course workspace
	$(COMPOSE) down --remove-orphans

deps: up ## Download the pinned module and tool dependencies
	$(GO) mod download
	$(GO) mod download -modfile=tools.mod
