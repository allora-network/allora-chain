BRANCH := $(shell git rev-parse --abbrev-ref HEAD)
COMMIT := $(shell git log -1 --format='%H')

# Keep GOOS visible to the cgo default below without exporting a cross-build
# target to host-side tools. Build targets export it target-specifically.
GOOS ?= $(shell go env GOOS)
HOST_GOOS := $(shell go env GOHOSTOS)
HOST_GOARCH := $(shell go env GOHOSTARCH)

# Native macOS builds use cgo for the Keychain keyring backend and Ledger
# hardware-wallet support. Every other host/target combination defaults to a
# static, cgo-free build. An explicit CGO_ENABLED value always wins.
ifeq ($(shell uname -s)/$(GOOS),Darwin/darwin)
CGO_ENABLED ?= 1
else
CGO_ENABLED ?= 0
endif
export CGO_ENABLED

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

# build-all-platforms is always non-Ledger. Set this before the Ledger
# conditional below so it also skips the host GCC checks; a command-line
# LEDGER_ENABLED value cannot re-enable them for this goal.
ifneq ($(filter build-all-platforms,$(MAKECMDGOALS)),)
override LEDGER_ENABLED := false
override BUILD_TAGS := $(filter-out ledger,$(BUILD_TAGS))
endif

# process build tags
LEDGER_ENABLED ?= true
build_tags = netgo
build_tags += pebbledb
ifeq ($(LEDGER_ENABLED),true)
	ifeq ($(CGO_ENABLED),0)
$(warning LEDGER_ENABLED=true requires cgo; building without Ledger support (set CGO_ENABLED=1 to enable))
	else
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
endif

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

PROTO_LINT_PATHS ?= x/emissions/proto x/mint/proto

###########
# Install #
###########

all: install

install: export GOOS := $(GOOS)
install:
	# @echo "--> ensure dependencies have not been modified"
	# @go mod verify
	# @go mod tidy
	# @echo "--> installing allorad"
	@go install $(BUILD_FLAGS) -mod=readonly ./cmd/allorad

init:
	./scripts/init.sh

build: export GOOS := $(GOOS)
build:
	mkdir -p $(BUILDDIR)/
	GOWORK=off go build -mod=readonly  $(BUILD_FLAGS) -o $(BUILDDIR)/ github.com/allora-network/allora-chain/cmd/allorad

build-local-edits: export GOOS := $(GOOS)
build-local-edits:
	mkdir -p $(BUILDDIR)/
	go build -mod=readonly  $(BUILD_FLAGS) -o $(BUILDDIR)/ github.com/allora-network/allora-chain/cmd/allorad

# Cross-builds are always cgo-free, including when invoked from a native macOS
# host. Ledger is disabled for this goal before the tag/GCC checks above.
build-all-platforms: override CGO_ENABLED := 0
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
	@GOOS=$(HOST_GOOS) GOARCH=$(HOST_GOARCH) go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run --timeout=10m
	@GOOS=$(HOST_GOOS) GOARCH=$(HOST_GOARCH) go run ./linter/check-defer-close .
	@GOOS=$(HOST_GOOS) GOARCH=$(HOST_GOARCH) go run ./linter/fuzz-transitions
	@GOOS=$(HOST_GOOS) GOARCH=$(HOST_GOARCH) go run ./linter/duplicate_routes $(PROTO_LINT_PATHS)

build-maprange-linter:
	@echo "--> Buiding maprange linter"
	cd linter/maprange && GOOS=$(HOST_GOOS) GOARCH=$(HOST_GOARCH) CGO_ENABLED=1 go build -o bin/maprange.so -buildmode=plugin maprange.go

maprange: build-maprange-linter
	@echo "--> Running maprange linter"
	@GOOS=$(HOST_GOOS) GOARCH=$(HOST_GOARCH) CGO_ENABLED=1 go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run --timeout=10m --config linter/maprange/.golangci-maprange.yml

duplicate-routes:
	@echo "--> Running duplicate route linter"
	@GOOS=$(HOST_GOOS) GOARCH=$(HOST_GOARCH) go run ./linter/duplicate_routes $(PROTO_LINT_PATHS)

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

.PHONY: all install build build-local-edits build-all-platforms lint build-maprange-linter maprange duplicate-routes
