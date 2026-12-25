.PHONY: fmt vet lint test ui-test vuln check

fmt: up ## Format Go source using the project configuration
	$(TOOL) golangci-lint fmt ./...

vet: up ## Run go vet
	$(GO) vet ./...

lint: up ## Run the pinned linters
	$(TOOL) golangci-lint run ./...

test: up ## Run the Go tests with race detection
	$(GO) test -race -count=1 ./...

ui-test: up ## Run the web UI helper tests with Node's test runner
	$(DOCKER_EXEC) node --test internal/ship/web/ui/tests/*.test.mjs

vuln: up ## Check reachable vulnerabilities in dependencies
	$(TOOL) govulncheck ./...

check: vet lint test lessons ui-test vuln ## Run the quality gate: vet, lint, race tests, every lesson, UI tests, govulncheck
