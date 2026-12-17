BIN    := bin/todo
PREFIX ?= $(HOME)/.local

.PHONY: build test cover bench lint install run

build:
	go build -trimpath -ldflags="-s -w" -o $(BIN) ./cmd/todo

test:
	go test ./...

cover:
	go test -cover ./...

bench:
	go test -run='^$$' -bench=. ./internal/...

lint:
	@test -z "$$(gofmt -l .)" || (echo "needs gofmt:"; gofmt -l .; exit 1)
	go vet ./...

install: build
	install -d $(PREFIX)/bin
	install -m 0755 $(BIN) $(PREFIX)/bin/todo

run:
	@mkdir -p tmp
	TODO_FILE=./tmp/dev.md go run ./cmd/todo
