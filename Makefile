.PHONY: build run install clean fmt setup help

BINARY := llmchat
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -s -w -X main.version=$(VERSION)

## build: compile the binary to ./llmchat
build:
	go build -ldflags "$(LDFLAGS)" -o $(BINARY) ./cmd/llmchat

## run: build and run immediately
run: build
	./$(BINARY)

## install: install to GOPATH/bin
install:
	go install -ldflags "$(LDFLAGS)" ./cmd/llmchat

## lint: run golangci-lint
lint:
	golangci-lint run ./...

## fmt: format all Go files with gofmt -s
fmt:
	gofmt -s -w ./...

## clean: remove built artefacts
clean:
	rm -f $(BINARY)

## setup: download dependencies and tidy go.sum
setup:
	go mod download
	go mod tidy

## help: print this help
help:
	@grep -E '^## ' Makefile | sed 's/## //' | column -t -s ':'
