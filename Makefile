.PHONY: build run lint fmt clean all

BINARY = mcpclimb

build:
	go build -o $(BINARY) .

run:
	go run .

lint:
	golangci-lint run ./...

fmt:
	gofmt -s -w .

clean:
	rm -f $(BINARY)

all: fmt lint build
