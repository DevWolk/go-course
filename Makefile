COMPOSE := docker compose -f docker/docker-compose.yml
export HOST_UID ?= $(shell id -u)
export HOST_GID ?= $(shell id -g)
EXEC := $(COMPOSE) exec -T go
GO := $(EXEC) go
TOOL := $(GO) tool -modfile=tools.mod
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X main.version=$(VERSION)

.PHONY: up down image-build build check fmt lint vet test lessons ui-test vuln serve

up:
	$(COMPOSE) up -d --wait go 2>/dev/null || $(COMPOSE) up -d go

down:
	$(COMPOSE) down

image-build:
	$(COMPOSE) build go

build: up
	$(GO) build -ldflags "$(LDFLAGS)" -o bin/gocourse ./cmd/gocourse

fmt: up
	$(TOOL) golangci-lint fmt ./...

vet: up
	$(GO) vet ./...

lint: up
	$(TOOL) golangci-lint run ./...

test: up
	$(GO) test -race -count=1 ./...

# Every example runs, every exercise fails with its starting code and passes
# with its solution.
lessons: up
	$(GO) test -count=1 -run '^TestLessons' -lessons .

ui-test: up
	$(EXEC) node --test internal/server/ui/tests/*.test.mjs

vuln: up
	$(TOOL) govulncheck ./...

check: vet lint test lessons ui-test vuln

# The course listens on 3999 inside the container, published on host loopback.
serve: build
	$(EXEC) ./bin/gocourse -workspace .cache/workspace serve -container -addr 0.0.0.0:3999
