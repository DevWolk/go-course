COMPOSE := docker compose -f docker/docker-compose.yml
export HOST_UID ?= $(shell id -u)
export HOST_GID ?= $(shell id -g)
# The Go release the course targets is written in .go-version only.
export GO_VERSION := $(shell cat .go-version)
EXEC := $(COMPOSE) exec -T go
GO := $(EXEC) go
TOOL := $(GO) tool -modfile=tools.mod
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X main.version=$(VERSION)

.PHONY: up down image-build build check fmt lint vet test lessons import lessonfix go-update go-version-files ui-test vuln serve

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

# Check out the upstream sources at the commits pinned in
# tools/importcourse/sources.json and rebuild the imported lessons that
# _content/course.json lists. Hand-written lessons are not touched.
import: up
	$(GO) run ./tools/importcourse -fetch

# Rewrite lesson code to the forms of the Go release in .go-version. Lessons
# in internal/lessonfix/keep.json keep their older form on purpose.
lessonfix: up
	$(GO) run ./tools/lessonfix -content _content -overlay tools/importcourse/overlay

# make go-update VERSION=1.28.0 moves the course to another Go release.
# Afterwards read the release notes for lessons worth adding.
go-update:
	@test -n "$(VERSION)" || { echo "usage: make go-update VERSION=1.28.0"; exit 2; }
	printf '%s\n' "$(VERSION)" > .go-version
	$(MAKE) down image-build up
	$(MAKE) go-version-files lessonfix check

# The files that repeat the Go version, checked by TestGoVersionIsWrittenOnce.
go-version-files: up
	$(GO) mod edit -go=$(basename $(GO_VERSION)).0
	$(GO) mod edit -modfile=tools.mod -go=$(GO_VERSION)
	sed -i -E 's/needs Go [0-9]+\.[0-9]+ or newer/needs Go $(basename $(GO_VERSION)) or newer/' README.md
	sed -i -E '/^module lesson$$/,/^```$$/ s/^go [0-9]+\.[0-9]+$$/go $(basename $(GO_VERSION))/' _content/packages/modules/lesson.md

ui-test: up
	$(EXEC) node --test internal/server/ui/tests/*.test.mjs

vuln: up
	$(TOOL) govulncheck ./...

check: vet lint test lessons ui-test vuln

# The course listens on 3999 inside the container, published on host loopback.
serve: build
	$(EXEC) ./bin/gocourse -workspace .cache/workspace serve -container -addr 0.0.0.0:3999
