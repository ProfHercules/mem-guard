.PHONY: build install clean format lint check test coverage upgrade mem-guard release-snapshot

BIN_DIR := bin
BIN := $(BIN_DIR)/mem-guard
TEST_LOG ?= /tmp/mem-guard_make_test.log
TEST_VERBOSE ?= 0

build:
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN) ./cmd/mem-guard
	@echo "Built $(BIN)"

install:
	go install ./cmd/mem-guard

clean:
	rm -rf $(BIN_DIR) dist coverage.out coverage.html

format:
	go fix ./...
	go tool goimports -w .
	gofmt -w .
	go tool scopeguard -fix ./...
	@if command -v golangci-lint >/dev/null 2>&1; then golangci-lint run --fix ./...; else echo "golangci-lint not found, skipping. Install: https://golangci-lint.run/welcome/install/"; fi

lint:
	go vet ./...
	@if command -v golangci-lint >/dev/null 2>&1; then golangci-lint run ./...; else echo "golangci-lint not found, skipping. Install: https://golangci-lint.run/welcome/install/"; fi
	go tool deadcode ./...

check: format lint
	@echo "Format and lint passed."

upgrade:
	go clean -cache -testcache
	go get -u ./...
	go mod tidy
	go build ./...
	@echo "Dependencies upgraded. Run 'make test' to verify."

test:
	go clean -cache -testcache
	@TEST_FLAGS="-race -count=1 -coverprofile=coverage.out"; \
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

coverage:
	@if [ ! -f coverage.out ]; then \
		echo "No coverage file found. Run 'make test' first."; \
		exit 1; \
	fi
	go tool cover -html=coverage.out

mem-guard: build
	@echo "Running mem-guard on its own packages..."
	@PKGS=$$(go list ./... | grep -v '/testdata'); \
	$(BIN) -no-exit-code $$PKGS

release-snapshot:
	@if ! command -v goreleaser >/dev/null 2>&1; then \
		echo "goreleaser not installed - https://goreleaser.com/install/"; exit 1; \
	fi
	goreleaser release --snapshot --clean --skip=publish
