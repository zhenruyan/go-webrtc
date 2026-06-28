.PHONY: all build test test-race cover fmt fmt-check vet lint check tidy clean run-server run-p2p

GO        ?= go
BIN_DIR   ?= bin
PKGS      := ./...

all: check build

## build: compile all packages and binaries (pure Go, CGO disabled)
build:
	CGO_ENABLED=0 $(GO) build $(PKGS)
	CGO_ENABLED=0 $(GO) build -o $(BIN_DIR)/signaling-server ./cmd/signaling-server
	CGO_ENABLED=0 $(GO) build -o $(BIN_DIR)/p2p ./cmd/p2p

## test: run all tests
test:
	$(GO) test $(PKGS)

## test-race: run tests with the race detector
test-race:
	$(GO) test -race $(PKGS)

## cover: produce coverage profile and HTML report
cover:
	$(GO) test -covermode=atomic -coverprofile=coverage.txt $(PKGS)
	$(GO) tool cover -html=coverage.txt -o coverage.html
	@echo "coverage written to coverage.html"

## fmt: format all Go code
fmt:
	gofmt -w .

## fmt-check: fail if any file is not gofmt-ed
fmt-check:
	@unformatted=$$(gofmt -l .); \
	if [ -n "$$unformatted" ]; then \
		echo "Not gofmt-ed:"; echo "$$unformatted"; exit 1; \
	fi

## vet: run go vet
vet:
	$(GO) vet $(PKGS)

## lint: run golangci-lint (install if available)
lint:
	@command -v golangci-lint >/dev/null 2>&1 && golangci-lint run || \
		echo "golangci-lint not installed; skipping (see https://golangci-lint.run)"

## check: fmt-check + vet + lint + test
check: fmt-check vet lint test

## tidy: tidy go.mod/go.sum
tidy:
	$(GO) mod tidy

## run-server: start the signaling server with the web demo
run-server:
	$(GO) run ./cmd/signaling-server -web ./web

## run-p2p: start an interactive P2P peer (make run-p2p ID=alice PEER=bob)
run-p2p:
	$(GO) run ./cmd/p2p -id $(ID) $(if $(PEER),-peer $(PEER),)

## clean: remove build artifacts
clean:
	rm -rf $(BIN_DIR) coverage.txt coverage.html

## help: list targets
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## //'
