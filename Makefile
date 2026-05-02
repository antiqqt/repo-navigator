.PHONY: all build test lint fmt tidy vet clean check

BIN      := reponavigator
CMD      := ./cmd/reponavigator
LINT     := golangci-lint

all: test build

check: vet lint test

build:
	@mkdir -p bin
	go build -o bin/$(BIN) $(CMD)

test:
	go test ./...

lint:
	$(LINT) run ./...

fmt:
	go fmt ./...
	$(LINT) fmt ./...

tidy:
	go mod tidy

vet:
	go vet ./...

clean:
	rm -rf bin/
