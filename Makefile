APP := shipguard
BIN := bin/$(APP)
MODULE := example.com/devflow

VERSION ?= 0.2.0-dev
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_DATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

LDFLAGS := -X $(MODULE)/internal/platform/buildinfo.Version=$(VERSION)
LDFLAGS += -X $(MODULE)/internal/platform/buildinfo.Commit=$(COMMIT)
LDFLAGS += -X $(MODULE)/internal/platform/buildinfo.BuildDate=$(BUILD_DATE)

.PHONY: build test lint coverage clean

build:
	mkdir -p bin
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN) ./cmd/shipguard

test:
	go test -race -v ./...

lint:
	go vet ./...

coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -func=coverage.out

clean:
	rm -rf bin coverage.out
