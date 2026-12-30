# SPDX-FileCopyrightText: Contributors to the Gardener project
#
# SPDX-License-Identifier: Apache-2.0

REPO_ROOT                                  := $(shell dirname $(realpath $(lastword $(MAKEFILE_LIST))))
VERSION                                    := $(shell cat VERSION)
REGISTRY                                   ?= europe-docker.pkg.dev/gardener-project/snapshots/gardener
FLUENT_BIT_PLUGIN_IMAGE_REPOSITORY         := $(REGISTRY)/fluent-bit-plugin
FLUENT_BIT_OUTPUT_IMAGE_REPOSITORY         := $(REGISTRY)/fluent-bit-output
TUNE2FS_IMAGE_REPOSITORY                   := $(REGISTRY)/tune2fs
EVENT_LOGGER_IMAGE_REPOSITORY              := $(REGISTRY)/event-logger
EFFECTIVE_VERSION                          := $(VERSION)-$(shell git rev-parse --short HEAD)
SRC_DIRS                                   := $(shell go list -f '{{.Dir}}' $(REPO_ROOT)/...)
LD_FLAGS                                   := -s -w $(shell $(REPO_ROOT)/hack/get-build-ld-flags.sh)
BUILD_PLATFORM                             ?= $(shell uname -s | tr '[:upper:]' '[:lower:]')
BUILD_ARCH                                 ?= $(shell uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')
GOCMD                                      ?= go
SRC_ROOT                                   := $(shell git rev-parse --show-toplevel)
TOOLS_MOD_DIR                              := $(SRC_ROOT)/tools
TOOLS_MOD_FILE                             := $(TOOLS_MOD_DIR)/go.mod
GO_TOOL                                    := $(GOCMD) tool -modfile $(TOOLS_MOD_FILE)

GCI_OPT                                    ?= -s standard -s default -s "prefix($(shell go list -m))" --skip-generated

ifneq ($(strip $(shell git status --porcelain 2>/dev/null)),)
	EFFECTIVE_VERSION := $(EFFECTIVE_VERSION)-dirty
endif
IMAGE_TAG                                  := $(EFFECTIVE_VERSION)

# project folder structure
TOOLS_DIR                                  := $(REPO_ROOT)/tools
TOOLS_MODFILE                              := $(TOOLS_DIR)/go.mod
export PATH := $(abspath $(TOOLS_DIR)):$(PATH)

.DEFAULT_GOAL := all
all: tidy fmt gci plugin event-logger lint

#################################################################
# Build targets                                                 #
#################################################################

.PHONY: plugin
plugin: tidy
	@echo "Building $@ for $(BUILD_PLATFORM)/$(BUILD_ARCH)"
	@GOOS=$(BUILD_PLATFORM) \
		GOARCH=$(BUILD_ARCH) \
		go build -buildmode=c-shared \
		-o $(REPO_ROOT)/build/output_plugin.so \
	  	-ldflags="$(LD_FLAGS)" \
		./cmd/fluent-bit-output-plugin

.PHONY: event-logger
event-logger: tidy
	@echo "Building $@ for $(BUILD_PLATFORM)/$(BUILD_ARCH)"
	@GOOS=$(BUILD_PLATFORM) \
		GOARCH=$(BUILD_ARCH) \
		CGO_ENABLED=0 GO111MODULE=on \
		go build \
		-o $(REPO_ROOT)/build/event-logger \
		-ldflags="$(LD_FLAGS)" \
		$(REPO_ROOT)/cmd/event-logger

.PHONY: copy
copy: tidy
	@echo "Building $@ for $(BUILD_PLATFORM)/$(BUILD_ARCH)"
	@GOOS=$(BUILD_PLATFORM) \
		GOARCH=$(BUILD_ARCH) \
		CGO_ENABLED=0 GO111MODULE=on \
		go build \
		-o $(REPO_ROOT)/build/copy \
		-ldflags="$(LD_FLAGS)" \
		$(REPO_ROOT)/cmd/copy

#################################################################
# Container images build targets                                 #
#################################################################
.PHONY: docker-images
docker-images:
	@BUILD_ARCH=$(BUILD_ARCH) \
		$(REPO_ROOT)/hack/docker-image-build.sh "fluent-bit-plugin" \
		$(FLUENT_BIT_PLUGIN_IMAGE_REPOSITORY) $(IMAGE_TAG)

	@BUILD_ARCH=$(BUILD_ARCH) \
		$(REPO_ROOT)/hack/docker-image-build.sh "fluent-bit-output" \
		$(FLUENT_BIT_OUTPUT_IMAGE_REPOSITORY) $(IMAGE_TAG)

	@BUILD_ARCH=$(BUILD_ARCH) \
		$(REPO_ROOT)/hack/docker-image-build.sh "event-logger" \
		$(EVENT_LOGGER_IMAGE_REPOSITORY) $(IMAGE_TAG) $(EFFECTIVE_VERSION)

	@BUILD_ARCH=$(BUILD_ARCH) \
		$(REPO_ROOT)/hack/docker-image-build.sh "tune2fs" \
		$(TUNE2FS_IMAGE_REPOSITORY) $(IMAGE_TAG)

.PHONY: docker-push
docker-push:
	@$(REPO_ROOT)/hack/docker-image-push.sh "fluent-bit-plugin" \
	$(FLUENT_BIT_PLUGIN_IMAGE_REPOSITORY) $(IMAGE_TAG)

	@$(REPO_ROOT)/hack/docker-image-push.sh "event-logger" \
	$(EVENT_LOGGER_IMAGE_REPOSITORY) $(IMAGE_TAG) $(EFFECTIVE_VERSION)

	@$(REPO_ROOT)/hack/docker-image-push.sh "tune2fs" \
    $(TUNE2FS_IMAGE_REPOSITORY) $(IMAGE_TAG)

#################################################################
# Code check targets                                            #
#################################################################

.PHONY: tidy
tidy:
	@go mod tidy
	@cd $(TOOLS_DIR) && go mod tidy

.PHONY: check
check: tidy fmt gci

.PHONY: fmt
fmt: tidy
	@echo "Running fmt..."
	@go tool -modfile=$(TOOLS_MODFILE) golangci-lint fmt \
	 	--config=$(REPO_ROOT)/.golangci.yaml \
		$(SRC_DIRS)

.PHONY: gci
gci: tidy
	@echo "Running gci..."
	@go tool -modfile=$(TOOLS_MODFILE) gci write $(GCI_OPT) $(SRC_DIRS)

.PHONY: lint
lint: tidy
	@echo "Running lint..."
	 @go tool -modfile=$(TOOLS_MODFILE) golangci-lint run \
	 	--config=$(REPO_ROOT)/.golangci.yaml \
		$(SRC_DIRS)

.PHONY: test
test: tidy
	@go tool -modfile=$(TOOLS_MODFILE) gotestsum $(REPO_ROOT)/pkg/... --v --ginkgo.v --ginkgo.no-color
	@go tool -modfile=$(TOOLS_MODFILE) gotestsum $(REPO_ROOT)/tests/plugin
	@go tool -modfile=$(TOOLS_MODFILE) gotestsum --format standard-verbose -- $(REPO_ROOT)/tests/config -- -v --ginkgo.v --ginkgo.no-color

.PHONY: e2e-tests
e2e-tests: tidy
	@KIND_PATH=$(shell go tool -modfile=$(TOOLS_MODFILE) -n kind) go tool -modfile=$(TOOLS_MODFILE) gotestsum --format standard-verbose $(REPO_ROOT)/tests/e2e

.PHONY: check-go-fix
check-go-fix: tidy
	@echo "Running go fix..."
	@go fix $(SRC_DIRS)/...
	@if [ -n "$$(git status --porcelain $(SRC_DIRS))" ]; then \
		echo "Error: go fix produced changes. Please run 'go fix ./...' and commit the changes."; \
		git --no-pager diff; \
		exit 1; \
	fi

.PHONY: govulncheck
govulncheck:
	@findings=$$( $(GO_TOOL) govulncheck -json ./... | \
		jq -r '.finding | select(.trace[0].module and .fixed_version) | "\(.osv):\(.trace[0].module)@\(.fixed_version)"' | \
		sort -u ); \
	if [[ -n "$$findings" ]]; then \
		echo "Fixable vulnerabilities found:"; \
		echo "$$findings"; \
		exit 1; \
	fi

.PHONY: update-dependencies
update-dependencies:
	@$(GOCMD) get go@latest toolchain@latest
	@$(GOCMD) get -u ./...
	@$(GOCMD) mod tidy
	@cd $(TOOLS_DIR) && $(GOCMD) get go@latest toolchain@latest
	@cd $(TOOLS_DIR) && $(GOCMD) get -u ./...
	@cd $(TOOLS_DIR) && $(GOCMD) mod tidy
	@GO_VERSION=$$(awk '/^go /{print $$2}' go.mod) && sed -i -E "s|^(FROM golang:)[0-9.]+|\1$$GO_VERSION|" Dockerfile
	@FLB_VERSION=$$(curl -sfL "https://hub.docker.com/v2/repositories/fluent/fluent-bit/tags?page_size=100" | \
		jq -r '.results[].name' | \
		grep -E '^[0-9]+\.[0-9]+\.[0-9]+$$' | \
		sort -V | \
		tail -n 1) && \
		echo "Pinning fluent-bit to $$FLB_VERSION" && \
		sed -i -E "s|(fluent-operator/fluent-bit:)v?[0-9]+\.[0-9]+\.[0-9]+|\1$$FLB_VERSION|" Dockerfile && \
		sed -i -E "s|(fluent-operator/fluent-bit:)v?[0-9]+\.[0-9]+\.[0-9]+|\1v$$FLB_VERSION|" tests/config/testdata/Dockerfile tests/e2e/main_test.go

.PHONY: verify
verify: check check-go-fix test e2e-tests

.PHONY: sast
sast:
	@$(REPO_ROOT)/hack/sast.sh

.PHONY: sast-report
sast-report:
	@$(REPO_ROOT)/hack/sast.sh --gosec-report true

.PHONY: add-license-headers
add-license-headers: tidy
	@$(REPO_ROOT)/hack/add-license-header.sh

.PHONY: clean
clean:
	@rm -rf $(REPO_ROOT)/build
