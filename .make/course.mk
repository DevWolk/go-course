.PHONY: build serve logs gocourse mcp clean

# docker compose exec reads stdin even with -T; make mcp needs it for the
# MCP client.
build: up ## Build bin/gocourse in the build container
	$(GO) build -ldflags "$(LDFLAGS)" -o bin/gocourse ./cmd/gocourse </dev/null

# The server listens on all interfaces inside its container; Compose
# publishes the port on host loopback only.
serve: build ## Start the course in the background, or restart it with a fresh build
	$(COMPOSE) up --detach --force-recreate --wait $(COURSE_SERVICE)
	echo "Course: http://127.0.0.1:$(COURSE_PORT)/"
	echo "Your code and progress: $(WORKSPACE). Log: make logs. Stop: make stop."

logs: ## Follow the course server's log
	$(COMPOSE) logs --follow $(COURSE_SERVICE)

# Without ARGS gocourse would start a server that only the container can reach.
gocourse: ## Run a gocourse command, e.g. make gocourse ARGS="check basics/packages"
	test -n "$(ARGS)" || { echo 'usage: make gocourse ARGS="list" (or path, run, check, reset, watch LESSON)'; exit 2; }
	$(MAKE) build
	$(DOCKER_EXEC_TERM) $(GOCOURSE) $(ARGS)

mcp: build ## Serve the tutor tools to an AI assistant over stdio (run with make -s)
	$(DOCKER_EXEC) $(GOCOURSE) mcp

clean: ## Remove local build outputs
	rm -f bin/gocourse
