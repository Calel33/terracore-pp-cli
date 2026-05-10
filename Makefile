.PHONY: build test lint install clean

build:
	go build -o bin/terracore-pp-cli ./cmd/terracore-pp-cli

test:
	go test ./...

lint:
	golangci-lint run

install:
	go install ./cmd/terracore-pp-cli

clean:
	rm -rf bin/

build-mcp:
	go build -o bin/terracore-pp-mcp ./cmd/terracore-pp-mcp

install-mcp:
	go install ./cmd/terracore-pp-mcp

build-all: build build-mcp
