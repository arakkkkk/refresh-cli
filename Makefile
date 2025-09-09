SHELL := /bin/bash

BINARY := refresh
PKG := refresh-cli
DATE ?= $(shell date -u +'%Y-%m-%dT%H:%M:%SZ')
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo 'nogit')
VERSION ?= v0.0.0
LDFLAGS := -X '$(PKG)/internal/version.Version=$(VERSION)' -X '$(PKG)/internal/version.Commit=$(COMMIT)' -X '$(PKG)/internal/version.Date=$(DATE)'

.PHONY: all build run test clean fmt

all: build

build:
	@mkdir -p bin
	go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY) ./cmd/refresh
	@echo "Built bin/$(BINARY)"

run:
	go run -ldflags "$(LDFLAGS)" ./cmd/refresh $(ARGS)

test:
	go test ./...

clean:
	rm -rf bin

fmt:
	go fmt ./...

