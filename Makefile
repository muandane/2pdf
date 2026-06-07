# 2pdf — Markdown/HTML to PDF CLI

BINARY      ?= 2pdf
MODULE      := $(shell go list -m)
VERSION     ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT      ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
BUILD_DATE  ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

BUILD_DIR   ?= bin
DIST_DIR    ?= dist

GO          ?= go
GOOS        ?= $(shell go env GOOS)
GOARCH      ?= $(shell go env GOARCH)

# Dev build: fast, with debug symbols.
DEV_LDFLAGS :=

# Production build: strip symbols, inject metadata, reproducible paths.
PROD_LDFLAGS := -s -w \
	-X 'main.version=$(VERSION)' \
	-X 'main.commit=$(COMMIT)' \
	-X 'main.buildDate=$(BUILD_DATE)'

GO_BUILD_FLAGS     :=
GO_PROD_BUILD_FLAGS := -trimpath -buildvcs=false

# Usage: make run FILE=doc.md
#        make run ARGS="doc.md notes.html"
FILE ?=
ARGS ?= $(FILE)

.PHONY: all build build-prod run test test-v test-race vet fix fmt tidy clean install help

all: test build

help:
	@echo "2pdf Makefile targets:"
	@echo ""
	@echo "  make build          Dev binary -> ./$(BINARY)"
	@echo "  make build-prod     Stripped release binary -> $(DIST_DIR)/$(BINARY)"
	@echo "  make install        Install to \$$(go env GOPATH)/bin"
	@echo "  make run FILE=x.md  Build dev binary and convert FILE"
	@echo "  make run ARGS=\"a.md b.html\"  Convert multiple files"
	@echo ""
	@echo "  make test           Run all tests"
	@echo "  make test-v         Run tests (verbose)"
	@echo "  make test-race      Run tests with -race"
	@echo "  make vet            go vet ./..."
	@echo "  make fix            go fix ./..."
	@echo "  make fmt            go fmt ./..."
	@echo "  make tidy           go mod tidy"
	@echo ""
	@echo "  make clean          Remove build artifacts"
	@echo ""
	@echo "Variables: VERSION COMMIT GOOS GOARCH BINARY"

build:
	$(GO) build $(GO_BUILD_FLAGS) -ldflags "$(DEV_LDFLAGS)" -o $(BINARY) .

build-prod:
	@mkdir -p $(DIST_DIR)
	GOOS=$(GOOS) GOARCH=$(GOARCH) $(GO) build $(GO_PROD_BUILD_FLAGS) \
		-ldflags "$(PROD_LDFLAGS)" \
		-o $(DIST_DIR)/$(BINARY) .

install: build-prod
	@install -d "$$(go env GOPATH)/bin"
	@install -m 755 $(DIST_DIR)/$(BINARY) "$$(go env GOPATH)/bin/$(BINARY)"

run: build
	@if [ -z "$(ARGS)" ]; then \
		echo "usage: make run FILE=doc.md  or  make run ARGS=\"a.md b.html\""; \
		exit 1; \
	fi
	./$(BINARY) $(ARGS)

test:
	$(GO) test ./...

test-v:
	$(GO) test -v ./...

test-race:
	$(GO) test -race ./...

vet:
	$(GO) vet ./...

fix:
	$(GO) fix ./...

fmt:
	$(GO) fmt ./...

tidy:
	$(GO) mod tidy

clean:
	rm -f $(BINARY)
	rm -rf $(BUILD_DIR) $(DIST_DIR)

check: fmt vet fix test
