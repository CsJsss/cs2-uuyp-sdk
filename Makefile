.DEFAULT_GOAL := help
unexport REQABLE_TOKEN
export PATH := $(CURDIR)/.tools/node-bin:$(CURDIR)/.tools/bin:$(CURDIR)/node_modules/.bin:$(PATH)
UV_RUN := uv run --locked --isolated --managed-python
GEN ?= $(UV_RUN) openapi-generator-cli
PYTHON ?= $(UV_RUN) python
SPEC = openapi.yaml
FLAGS = -i $(SPEC) --global-property apiTests=false,modelTests=false,apiDocs=false,modelDocs=false

.PHONY: help setup validate go ts generate lint fmt test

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

ts: validate ## Generate the TypeScript SDK in generated/typescript-fetch/.
	$(GEN) generate $(FLAGS) -g typescript-fetch -o generated/typescript-fetch --additional-properties=npmName=uuyp-sdk,npmVersion=0.2.0,hideGenerationTimestamp=true

generate: export GENERATOR_NAME := $(value TARGET)
generate: validate ## Run a named generator. Example: make generate TARGET=python
	@case "$$GENERATOR_NAME" in ''|[!a-zA-Z0-9]*|*[!a-zA-Z0-9_-]*) echo 'Usage: make generate TARGET=python' >&2; exit 1;; esac
	$(GEN) generate $(FLAGS) -g "$$GENERATOR_NAME" -o "generated/$$GENERATOR_NAME"

##@ Development

lint: ## Check Python code and formatting with Ruff.
	$(UV_RUN) ruff check scripts tests
	$(UV_RUN) ruff format --check scripts tests

fmt: ## Format Python code and apply Ruff fixes.
	$(UV_RUN) ruff format scripts tests
	$(UV_RUN) ruff check --fix scripts tests

test: lint ## Lint, regenerate and test both SDKs in a temporary directory.
	$(UV_RUN) python scripts/test_sdk.py
