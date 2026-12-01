.PHONY: build install test

build:
	mkdir -p bin
	go build -o ./bin/deepai-mcp ./cmd/deepai-mcp

install: build
	mkdir -p ~/.local/bin
	install -m 755 ./bin/deepai-mcp ~/.local/bin/deepai-mcp

test:
	go test ./...
