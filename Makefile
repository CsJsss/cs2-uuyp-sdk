.DEFAULT_GOAL := help
unexport REQABLE_TOKEN
export PATH := $(CURDIR)/.tools/bin:$(PATH)
UV_RUN := uv run --locked --isolated --managed-python
GEN ?= $(UV_RUN) openapi-generator-cli
PYTHON ?= $(UV_RUN) python
SPEC = openapi.yaml
FLAGS = -i $(SPEC) --global-property apiTests=false,modelTests=false,apiDocs=false,modelDocs=false

.PHONY: help setup validate go lint fmt test

##@ General

help: ## Display this help.
	@awk 'BEGIN { FS = ":.*## "; printf "\nUsage:\n  make \033[36m<target>\033[0m\n" } \
		/^##@ / { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } \
		/^[a-zA-Z_0-9-]+:.*## / { printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

##@ Setup

setup: ## Install development tools and dependencies.
	sh scripts/setup.sh

##@ SDK Generation

validate: ## Validate the OpenAPI specification.
	$(GEN) validate -i $(SPEC)

go: validate ## Generate the Go SDK in generated/go/.
	$(GEN) generate $(FLAGS) -g go -o generated/go --additional-properties=withGoMod=false,packageName=uuyp,packageVersion=0.2.0,disallowAdditionalPropertiesIfNotPresent=false,hideGenerationTimestamp=true
	$(PYTHON) scripts/go_operations.py
	gofmt -w generated/go/*.go

##@ Development

lint: ## Check Python code and formatting with Ruff.
	$(UV_RUN) ruff check scripts tests
	$(UV_RUN) ruff format --check scripts tests

fmt: ## Format Go and Python sources and apply Ruff fixes.
ifeq ($(STAGED),1)
	git diff --cached --name-only --diff-filter=ACMR -z -- '*.go' ':!generated/**' | xargs -0 -r gofmt -w
	git diff --cached --name-only --diff-filter=ACMR -z -- '*.py' | xargs -0 -r $(UV_RUN) ruff check --fix --
	git diff --cached --name-only --diff-filter=ACMR -z -- '*.py' | xargs -0 -r $(UV_RUN) ruff format --
else
	gofmt -w sdk examples tests
	$(UV_RUN) ruff check --fix scripts tests
	$(UV_RUN) ruff format scripts tests
endif

test: lint ## Check generated Go sources and run the SDK tests.
	$(UV_RUN) python scripts/test_sdk.py
	GOWORK=off GOTOOLCHAIN=local GOPROXY=off go test ./...
	GOWORK=off GOTOOLCHAIN=local GOPROXY=off go run ./examples/account
