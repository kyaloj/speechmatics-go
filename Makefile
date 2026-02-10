# speechmatics-go Makefile
# Local build pipeline: lint, vet, security, test, build, release

BINARY_NAME := speechmatics
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-X main.version=$(VERSION)"
COVERAGE_FILE := coverage.out
COVERAGE_THRESHOLD := 80
DIST_DIR := dist

# Cross-compilation targets
PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64

.PHONY: all check ci lint vet security test build release clean install-tools help

## Meta targets

all: check ## Default: run full check pipeline

check: lint vet security test build ## Run lint, vet, security, test, build

ci: check ## Alias for check (used in CI)

## Linting and analysis

lint: ## Run golangci-lint
	golangci-lint run ./...

vet: ## Run go vet
	go vet ./...

security: ## Run gosec and govulncheck
	gosec -quiet -exclude-dir=examples ./...
	govulncheck ./... || echo "govulncheck: found vulnerabilities (review above)"

## Testing

test: ## Run tests with race detector and coverage
	go test -race -coverprofile=$(COVERAGE_FILE) $$(go list ./... | grep -v /examples/)
	@echo "--- Coverage Report ---"
	@go tool cover -func=$(COVERAGE_FILE) | tail -1
	@COVERAGE=$$(go tool cover -func=$(COVERAGE_FILE) | tail -1 | awk '{print $$3}' | sed 's/%//'); \
	THRESHOLD=$(COVERAGE_THRESHOLD); \
	if [ $$(echo "$$COVERAGE < $$THRESHOLD" | bc -l) -eq 1 ]; then \
		echo "FAIL: Coverage $$COVERAGE% is below threshold $$THRESHOLD%"; \
		exit 1; \
	else \
		echo "OK: Coverage $$COVERAGE% meets threshold $$THRESHOLD%"; \
	fi

## Building

build: ## Build the CLI binary
	go build $(LDFLAGS) -o $(BINARY_NAME) ./cmd/speechmatics/

release: ## Cross-compile release binaries into dist/
	@mkdir -p $(DIST_DIR)
	@for platform in $(PLATFORMS); do \
		OS=$${platform%/*}; \
		ARCH=$${platform#*/}; \
		OUTPUT=$(DIST_DIR)/$(BINARY_NAME)-$${OS}-$${ARCH}; \
		if [ "$$OS" = "windows" ]; then OUTPUT=$${OUTPUT}.exe; fi; \
		echo "Building $$OUTPUT..."; \
		GOOS=$$OS GOARCH=$$ARCH go build $(LDFLAGS) -o $$OUTPUT ./cmd/speechmatics/; \
	done
	@echo "Release binaries in $(DIST_DIR)/"
	@ls -lh $(DIST_DIR)/

## Cleanup

clean: ## Remove build artifacts
	rm -f $(BINARY_NAME)
	rm -rf $(DIST_DIR)
	rm -f $(COVERAGE_FILE)

## Tool installation

install-tools: ## Install development tools (golangci-lint, gosec, govulncheck)
	@command -v golangci-lint >/dev/null 2>&1 || { \
		echo "Installing golangci-lint..."; \
		go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest; \
	}
	@command -v gosec >/dev/null 2>&1 || { \
		echo "Installing gosec..."; \
		go install github.com/securego/gosec/v2/cmd/gosec@latest; \
	}
	@command -v govulncheck >/dev/null 2>&1 || { \
		echo "Installing govulncheck..."; \
		go install golang.org/x/vuln/cmd/govulncheck@latest; \
	}
	@echo "All tools installed."

## Help

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'
