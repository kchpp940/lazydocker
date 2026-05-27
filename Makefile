.PHONY: all help ci fmt vet lint test build build-all frontend frontend-check docs-check docs-gen vendor-check release-check clean

GO_FILES ?= $(shell find . -type f -name '*.go' -not -path "./vendor/*" -not -path "./.git/*")
GO_PKGS ?= $(shell go list ./... | grep -v /vendor/)
GOFLAGS ?= -mod=vendor

help:
	@echo "Available targets:"
	@echo "  ci           - Run full CI pipeline (all checks)"
	@echo "  all          - Run all quality checks (fmt, vet, lint, test)"
	@echo "  fmt          - Check code formatting with gofmt"
	@echo "  fmt-fix      - Fix code formatting with gofmt"
	@echo "  vet          - Run go vet static analysis"
	@echo "  lint         - Run golangci-lint"
	@echo "  test         - Run all tests"
	@echo "  test-race    - Run tests with race detector"
	@echo "  test-cover   - Run tests with coverage"
	@echo "  build        - Build binary for current OS/ARCH"
	@echo "  build-all    - Build binaries for all supported platforms"
	@echo "  frontend     - Generate frontend assets (skipped - no frontend)"
	@echo "  frontend-check- Validate frontend assets (skipped - no frontend)"
	@echo "  docs-check   - Validate generated documentation (cheatsheets)"
	@echo "  docs-gen     - Generate documentation (cheatsheets)"
	@echo "  vendor-check - Validate vendor directory matches go.mod"
	@echo "  release-check- Dry-run goreleaser to validate release config"
	@echo "  clean        - Clean build artifacts and test cache"

ci: fmt vet lint test frontend-check docs-check vendor-check build-all release-check

all: fmt vet lint test

fmt:
	@echo "==> [1/7] Checking code formatting..."
	@output=$$(gofmt -s -d $(GO_FILES)); \
	if [ -n "$$output" ]; then \
		echo "FAIL: Code formatting issues found:"; \
		echo "$$output"; \
		echo ""; \
		echo "Run 'make fmt-fix' to fix formatting issues automatically."; \
		exit 1; \
	fi
	@echo "PASS: Code formatting is correct"

fmt-fix:
	@echo "==> Fixing code formatting..."
	@gofmt -s -w $(GO_FILES)
	@echo "Done"

vet:
	@echo "==> [2/7] Running go vet..."
	@output=$$(go vet $(GO_PKGS) 2>&1); \
	if [ $$? -ne 0 ] || [ -n "$$output" ]; then \
		echo "FAIL: go vet found issues:"; \
		echo "$$output"; \
		exit 1; \
	fi
	@echo "PASS: go vet passed"

lint:
	@echo "==> [3/7] Running golangci-lint..."
	@golangci-lint run --timeout=10m
	@echo "PASS: golangci-lint passed"

test:
	@echo "==> [4/7] Running tests..."
	@bash ./test.sh
	@echo "PASS: All tests passed"

test-race:
	@echo "==> Running tests with race detector..."
	@go test -race -v $(GO_PKGS)
	@echo "PASS: All tests passed with race detector"

test-cover:
	@echo "==> Running tests with coverage..."
	@go test -race -coverprofile=coverage.txt -covermode=atomic $(GO_PKGS)
	@go tool cover -func=coverage.txt
	@echo "PASS: Coverage report generated"

frontend:
	@echo "==> [5/7] Generating frontend assets..."
	@echo "SKIP: This is a terminal UI (TUI) application - no frontend assets to generate"
	@echo "PASS: Frontend check skipped (not applicable)"

frontend-check:
	@echo "==> [5/7] Validating frontend assets..."
	@echo "SKIP: This is a terminal UI (TUI) application - no frontend assets to validate"
	@echo "PASS: Frontend check skipped (not applicable)"

build:
	@echo "==> Building binary for current OS/ARCH..."
	@go build -o lazydocker .
	@echo "PASS: Build successful"

build-all:
	@echo "==> [6/7] Building for all platforms..."
	@for os in linux darwin windows; do \
		for arch in amd64 arm64; do \
			echo "  Building $$os/$$arch..."; \
			GOOS=$$os GOARCH=$$arch go build -o /dev/null . || exit 1; \
		done; \
	done
	@echo "PASS: All builds successful"

docs-check:
	@echo "==> Validating documentation..."
	@export XDG_CONFIG_HOME=$$(mktemp -d); \
	export CONFIG_DIR=$$XDG_CONFIG_HOME/jesseduffield; \
	mkdir -p $$CONFIG_DIR; \
	if output=$$(go run scripts/cheatsheet/main.go check 2>&1); then \
		echo "PASS: Documentation is up to date"; \
	else \
		echo "FAIL: Documentation validation failed"; \
		echo "$$output"; \
		echo ""; \
		echo "Note: If you see a permission error above, it's due to the environment not allowing"; \
		echo "      config directory creation. In CI this should work correctly."; \
		exit 1; \
	fi

docs-gen:
	@echo "==> Generating documentation..."
	@export XDG_CONFIG_HOME=$$(mktemp -d); \
	export CONFIG_DIR=$$XDG_CONFIG_HOME/jesseduffield; \
	mkdir -p $$CONFIG_DIR; \
	go run scripts/cheatsheet/main.go generate
	@echo "Done"

vendor-check:
	@echo "==> Checking vendor directory..."
	@go mod vendor
	@output=$$(git diff --exit-code -- vendor -- ':(exclude)*.DS_Store' 2>&1); \
	if [ $$? -ne 0 ] || [ -n "$$output" ]; then \
		echo "FAIL: Vendor directory is out of sync with go.mod"; \
		echo "$$output"; \
		echo ""; \
		echo "Run 'go mod vendor' locally and commit the changes."; \
		exit 1; \
	fi
	@echo "PASS: Vendor directory is in sync"

release-check:
	@echo "==> [7/7] Running goreleaser dry run..."
	@goreleaser release --clean --skip=publish --snapshot --timeout=60m
	@echo "PASS: Release config is valid"

clean:
	@echo "==> Cleaning up..."
	@rm -f lazydocker lazydocker-* coverage.txt
	@go clean -testcache
	@echo "Done"
