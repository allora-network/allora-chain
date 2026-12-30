BRANCH := $(shell git rev-parse --abbrev-ref HEAD)
COMMIT := $(shell git log -1 --format='%H')

# don't override user values
ifeq (,$(VERSION))
  VERSION := $(shell git describe --exact-match 2>/dev/null)
  # if VERSION is empty, then populate it with branch's name and raw commit hash
  ifeq (,$(VERSION))
    VERSION := $(BRANCH)-$(COMMIT)
  endif
endif

# Sanitized version for filenames: strip leading v, replace / with -
BUILD_VERSION := $(subst /,-,$(VERSION:v%=%))

# process build tags
LEDGER_ENABLED ?= true
build_tags = netgo
ifeq ($(LEDGER_ENABLED),true)
	ifeq ($(OS),Windows_NT)
	GCCEXE = $(shell where gcc.exe 2> NUL)
	ifeq ($(GCCEXE),)
		$(error gcc.exe not installed for ledger support, please install or set LEDGER_ENABLED=false)
	else
		build_tags += ledger
	endif
	else
	UNAME_S = $(shell uname -s)
	ifeq ($(UNAME_S),OpenBSD)
		$(warning OpenBSD detected, disabling ledger support (https://github.com/cosmos/cosmos-sdk/issues/1988))
	else
		GCC = $(shell command -v gcc 2> /dev/null)
		ifeq ($(GCC),)
			$(error gcc not installed for ledger support, please install or set LEDGER_ENABLED=false)
		else
			build_tags += ledger
		endif
	endif
	endif
endif

build_tags += pebbledb
build_tags += $(BUILD_TAGS)
build_tags := $(strip $(build_tags))

whitespace :=
whitespace += $(whitespace)
comma := ,
build_tags_comma_sep := $(subst $(whitespace),$(comma),$(build_tags))

# Update the ldflags with the app, client & server names
ldflags = -X github.com/cosmos/cosmos-sdk/version.Name=allora \
	-X github.com/cosmos/cosmos-sdk/version.AppName=allorad \
	-X github.com/cosmos/cosmos-sdk/version.Version=$(VERSION) \
	-X github.com/cosmos/cosmos-sdk/version.Commit=$(COMMIT) \
	-X "github.com/cosmos/cosmos-sdk/version.BuildTags=$(build_tags_comma_sep)"

ldflags += $(LDFLAGS)
ldflags := $(strip $(ldflags))

gcflags = all=-N -l

ifeq ($(DEBUG),true)
	BUILD_FLAGS := -tags "$(build_tags)" -ldflags '$(ldflags)' -gcflags '$(gcflags)'
else
	BUILD_FLAGS := -tags "$(build_tags)" -ldflags '$(ldflags)'
endif
BUILDDIR ?= $(CURDIR)/build

MAPRANGE_BIN := $(abspath $(BUILDDIR))/maprange
MAPRANGE_PATCH ?= $(abspath $(BUILDDIR))/maprange.patch

# The maprange gate checks only lines added relative to this base. The helper
# defaults to origin/HEAD (origin/dev in this repository), then origin/dev.
export MAPRANGE_BASE
export MAPRANGE_BASE_MODE
export MAPRANGE_BASE_FETCH

PROTO_LINT_PATHS ?= x/emissions/proto x/mint/proto

###########
# Install #
###########

all: install

install:
	# @echo "--> ensure dependencies have not been modified"
	# @go mod verify
	# @go mod tidy
	# @echo "--> installing allorad"
	@go install $(BUILD_FLAGS) -mod=readonly ./cmd/allorad

init:
	./scripts/init.sh

build:
	mkdir -p $(BUILDDIR)/
	GOWORK=off go build -mod=readonly  $(BUILD_FLAGS) -o $(BUILDDIR)/ github.com/allora-network/allora-chain/cmd/allorad

build-local-edits:
	mkdir -p $(BUILDDIR)/
	go build -mod=readonly  $(BUILD_FLAGS) -o $(BUILDDIR)/ github.com/allora-network/allora-chain/cmd/allorad

build-all-platforms:
	mkdir -p $(BUILDDIR)/
	GOOS=linux GOARCH=amd64 GOWORK=off go build -mod=readonly  $(BUILD_FLAGS) -o $(BUILDDIR)/allora-chain_$(BUILD_VERSION)_linux_amd64 github.com/allora-network/allora-chain/cmd/allorad
	GOOS=linux GOARCH=arm64 GOWORK=off go build -mod=readonly  $(BUILD_FLAGS) -o $(BUILDDIR)/allora-chain_$(BUILD_VERSION)_linux_arm64 github.com/allora-network/allora-chain/cmd/allorad
	GOOS=darwin GOARCH=amd64 GOWORK=off go build -mod=readonly  $(BUILD_FLAGS) -o $(BUILDDIR)/allora-chain_$(BUILD_VERSION)_darwin_amd64 github.com/allora-network/allora-chain/cmd/allorad
	GOOS=darwin GOARCH=arm64 GOWORK=off go build -mod=readonly  $(BUILD_FLAGS) -o $(BUILDDIR)/allora-chain_$(BUILD_VERSION)_darwin_arm64 github.com/allora-network/allora-chain/cmd/allorad
	GOOS=windows GOARCH=amd64 GOWORK=off go build -mod=readonly  $(BUILD_FLAGS) -o $(BUILDDIR)/allora-chain_$(BUILD_VERSION)_windows_amd64 github.com/allora-network/allora-chain/cmd/allorad
	GOOS=windows GOARCH=arm64 GOWORK=off go build -mod=readonly  $(BUILD_FLAGS) -o $(BUILDDIR)/allora-chain_$(BUILD_VERSION)_windows_arm64 github.com/allora-network/allora-chain/cmd/allorad

lint:
	@echo "--> Running linter"
	@go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run --timeout=10m
	@go run ./linter/check-defer-close .
	@go run ./linter/fuzz-transitions
	@go run ./linter/duplicate_routes $(PROTO_LINT_PATHS)
	@$(MAKE) maprange

build-maprange:
	@echo "--> Building standalone maprange analyzer"
	@mkdir -p "$(dir $(MAPRANGE_BIN))"
	cd linter/maprange && go build -o "$(MAPRANGE_BIN)" .

build-maprange-linter:
	@echo "--> Building maprange linter plugin"
	@mkdir -p linter/maprange/bin
	cd linter/maprange && go build -o bin/maprange.so -buildmode=plugin .

maprange: build-maprange
	@echo "--> Running maprange linter"
	@linter/maprange/maprange-patch.sh "$(MAPRANGE_PATCH)"
	@"$(MAPRANGE_BIN)" -patch "$(MAPRANGE_PATCH)" ./...

duplicate-routes:
	@echo "--> Running duplicate route linter"
	@go run ./linter/duplicate_routes $(PROTO_LINT_PATHS)

# Outside the repo so a later image build and workspace uploads do not pick the logs up.
# .dockerignore already excludes /test/localnet/; this keeps the logs out of the tree entirely.
INTEGRATION_LOG_DIR ?= $(patsubst %/,%,$(or $(TMPDIR),/tmp))/allora-integration-logs

.PHONY: integration-test
integration-test:
	@echo "--> Running tests"
	@status=0; \
	LOCALNET_RESET=true bash test/local_testnet_l1.sh || exit 1; \
	INTEGRATION=TRUE RPC_MODE=RoundRobin RPC_URLS=http://localhost:26657,http://localhost:26658,http://localhost:26659 \
		go test -count=1 -timeout 30m -run '^TestExternalTestSuite$$' ./test/integration/ -v || status=1; \
	bash test/collect_validator_diagnostics.sh "$(INTEGRATION_LOG_DIR)/first-chain"; \
	echo "First chain's validator logs: $(INTEGRATION_LOG_DIR)/first-chain"; \
	LOCALNET_RESET=true LOCALNET_REUSE_IMAGE=true bash test/local_testnet_l1.sh || exit 1; \
	INTEGRATION=TRUE RPC_MODE=RoundRobin RPC_URLS=http://localhost:26657,http://localhost:26658,http://localhost:26659 \
		go test -count=1 -timeout 30m -run '^TestExternalMultiTestSuite$$' ./test/integration/ -v || status=1; \
	exit $$status

.PHONY: all install build lint build-maprange build-maprange-linter maprange duplicate-routes
