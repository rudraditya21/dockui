GO ?= go
BINARY ?= dockui

.PHONY: help build test fmt format

help:
	@printf '%s\n' 'build  Build the DockUI binary' 'test   Run all Go tests' 'fmt    Format Go source files'

build:
	$(GO) build -o $(BINARY) .

test:
	$(GO) test ./...

fmt:
	$(GO) fmt ./...

format: fmt
