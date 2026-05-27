GOFLAGS ?= -mod=vendor

.PHONY: build test generate-config generate-docs generate-all config-check check-codebase

build:
	go build -o lazydocker .

test:
	bash ./test.sh

generate-config:
	go run ./scripts/config-generator/main.go generate-config

generate-docs:
	go run ./scripts/config-generator/main.go generate-docs

generate-all:
	go run ./scripts/config-generator/main.go generate-all

config-check:
	go run ./scripts/config-generator/main.go generate-all && git diff --exit-code config/config.yml docs/Config.md || (echo "Config files or docs are out of sync. Run 'make generate-all' locally and commit the changes" && exit 1)

check-codebase:
	go run scripts/cheatsheet/main.go check
	make config-check
	go mod vendor && git diff --exit-code || (echo "Unexpected change to vendor directory. Run 'go mod vendor' locally and commit the changes" && exit 1)
