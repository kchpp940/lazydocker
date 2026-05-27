.PHONY: all help generate check build test lint fmt clean vendor hooks install-hooks

GOFLAGS ?= -mod=vendor
GENERATE_CMD = go run scripts/generate/main.go

all: help

help:
	@echo "Available targets:"
	@echo "  make generate      - Run all code generators (calls unified entrypoint)"
	@echo "  make check         - Verify all generated files are up to date (calls unified entrypoint)"
	@echo "  make build         - Build the binary"
	@echo "  make test          - Run tests"
	@echo "  make lint          - Run linter"
	@echo "  make fmt           - Format code"
	@echo "  make vendor        - Update vendor directory"
	@echo "  make hooks         - Install git hooks (pre-commit, etc.)"
	@echo "  make clean         - Clean build artifacts"
	@echo ""
	@echo "For generator-specific operations, use the unified tool directly:"
	@echo "  $$ $(GENERATE_CMD) generate keybindings"
	@echo "  $$ $(GENERATE_CMD) generate i18n"
	@echo "  $$ $(GENERATE_CMD) generate assets"
	@echo "  $$ $(GENERATE_CMD) check"
	@echo "  $$ $(GENERATE_CMD) list"

generate:
	@echo "Running all generators via unified entrypoint..."
	$(GENERATE_CMD) generate

check: check-generators check-vendor

check-generators:
	@echo "Checking generated files via unified entrypoint..."
	$(GENERATE_CMD) check

check-vendor:
	@echo "Checking vendor directory..."
	go mod vendor && git diff --exit-code vendor/ || (\
		echo "Vendor directory is out of sync. Run 'make vendor' and commit changes." && exit 1 \
	)

build:
	go build $(GOFLAGS) -o lazydocker

test:
	bash ./test.sh

lint:
	golangci-lint run

fmt:
	find . ! -path "./vendor/*" -name "*.go" -exec gofmt -s -w {} \;

vendor:
	go mod vendor

clean:
	rm -f lazydocker
	rm -rf dist/

hooks: install-hooks

install-hooks:
	@echo "Installing git hooks..."
	@cp scripts/hooks/pre-commit .git/hooks/pre-commit
	@chmod +x .git/hooks/pre-commit
	@echo "Git hooks installed successfully!"
