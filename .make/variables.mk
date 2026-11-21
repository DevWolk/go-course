COMPOSE_FILE := docker/docker-compose.yml
GO_SERVICE := go
COURSE_SERVICE := course
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X main.version=$(VERSION)
# The Go release the course targets is written in .go-version only.
export GO_VERSION := $(shell cat .go-version)
# Your code and progress when the course runs in Docker.
WORKSPACE := .cache/workspace
export COURSE_PORT ?= 3999

-include .make/options.local.mk

COMPOSE := docker compose -f $(COMPOSE_FILE)
DOCKER_EXEC := $(COMPOSE) exec -T $(GO_SERVICE)
DOCKER_EXEC_TTY := $(COMPOSE) exec $(GO_SERVICE)
# A terminal gets a TTY so that Ctrl+C reaches the command; a pipe gets none.
DOCKER_EXEC_TERM := $(COMPOSE) exec $(if $(shell test -t 0 && echo tty),,-T) $(GO_SERVICE)
GO := $(DOCKER_EXEC) go
TOOL := $(GO) tool -modfile=tools.mod
GOCOURSE := ./bin/gocourse -workspace $(WORKSPACE)

export HOST_UID ?= $(shell id -u)
export HOST_GID ?= $(shell id -g)
