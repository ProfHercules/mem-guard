.PHONY: help build install clean format lint check test coverage upgrade tools mem-guard release-snapshot

# ----- defaults -----

TEST_LOG ?= /tmp/mem-guard_make_test.log
TEST_VERBOSE ?= 0
BIN_DIR := bin
BIN := $(BIN_DIR)/mem-guard

help: ## Show this help.
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# ----- build / install / clean -----

build: ## Build the mem-guard binary into ./bin.
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN) ./cmd/mem-guard
	@echo "Built $(BIN)"

install: ## go install the CLI into $$GOBIN.
	go install ./cmd/mem-guard

clean: ## Remove build artifacts and coverage files.
	rm -rf $(BIN_DIR) dist coverage.out coverage.html

# ----- format / lint / check -----

format: ## Run gofmt, goimports, and golangci-lint --fix.
	go fix ./...
	gofmt -w .
	@if command -v goimports >/dev/null 2>&1; then \
		goimports -w .; \
	else \
		echo "goimports not installed (run 'make tools')"; \
	fi
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run --fix ./...; \
	else \
		echo "golangci-lint not installed (run 'make tools')"; \
	fi

lint: ## Run go vet, golangci-lint, and deadcode.
	go vet ./...
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint not installed (run 'make tools')"; exit 1; \
	fi
	@if command -v deadcode >/dev/null 2>&1; then \
		deadcode ./...; \
	else \
		echo "deadcode not installed (run 'make tools')"; \
	fi

check: format lint ## Run format then lint. Used as the pre-commit gate.
	@echo "Format and lint passed."

# ----- tests / coverage -----

test: ## Run all tests with race detector and coverage.
	go clean -testcache
	@TEST_FLAGS="-race -count=1 -coverprofile=coverage.out -coverpkg=./..."; \
	if [ "$(TEST_VERBOSE)" = "1" ]; then TEST_FLAGS="$$TEST_FLAGS -v"; fi; \
	echo "Running tests (TEST_VERBOSE=$(TEST_VERBOSE), log=$(TEST_LOG))..."; \
	go test $$TEST_FLAGS ./... > $(TEST_LOG) 2>&1; \
	status=$$?; \
	cat $(TEST_LOG); \
	if [ $$status -ne 0 ]; then \
		echo ""; \
		echo "=== Failure Summary ==="; \
		grep -E "^(--- FAIL:|FAIL[[:space:]])" $(TEST_LOG) || true; \
		echo ""; \
		echo "Tests failed! Full log: $(TEST_LOG)"; \
		exit $$status; \
	fi
	@echo ""
	@echo "=== Coverage Summary ==="
	@go tool cover -func=coverage.out | tail -1

coverage: ## Open the HTML coverage report in a browser.
	@if [ ! -f coverage.out ]; then \
		echo "No coverage file found. Run 'make test' first."; \
		exit 1; \
	fi
	go tool cover -html=coverage.out

# ----- maintenance -----

upgrade: ## Update all Go dependencies to their latest versions.
	go clean -cache -testcache
	go get -u ./...
	go mod tidy
	go build ./...
	@echo "Dependencies upgraded. Run 'make test' to verify."

tools: ## Install the dev tools used by format/lint targets.
	go install golang.org/x/tools/cmd/goimports@latest
	go install golang.org/x/tools/cmd/deadcode@latest
	@echo ""
	@echo "Install golangci-lint via your package manager or:"
	@echo "  curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b \$$(go env GOPATH)/bin latest"

# ----- dogfood -----

mem-guard: build ## Run mem-guard against its own source (excluding testdata).
	@echo "Running mem-guard on its own packages..."
	@PKGS=$$(go list ./... | grep -v '/testdata'); \
	$(BIN) -no-exit-code $$PKGS

# ----- release -----

release-snapshot: ## Build a goreleaser snapshot under ./dist (no publish).
	@if ! command -v goreleaser >/dev/null 2>&1; then \
		echo "goreleaser not installed - https://goreleaser.com/install/"; exit 1; \
	fi
	goreleaser release --snapshot --clean --skip=publish
