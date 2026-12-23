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

INSTALL_DIR ?= $(HOME)/.local/bin

.PHONY: install uninstall

install: build
	mkdir -p $(INSTALL_DIR)
	install -m 0755 $(BIN) $(INSTALL_DIR)/$(APP)

uninstall:
	rm -f $(INSTALL_DIR)/$(APP)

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

.PHONY: verify

verify:
	go mod tidy
	go fmt ./...
	go vet ./...
	go test -race -count=1 ./...
	go test ./... -coverprofile=coverage.out
	go tool cover -func=coverage.out

.PHONY: build-devdoctor

build-devdoctor:
	mkdir -p bin
	go build -trimpath -o bin/devdoctor ./cmd/devdoctor

.PHONY: quality quality-test quality-open

quality:
	bash scripts/quality/run.sh

quality-test:
	PYTHONPATH="$(CURDIR)/scripts/quality" \
	python3 -m unittest discover \
		-s scripts/quality/tests -v

quality-open:
	open reports/quality/index.html
