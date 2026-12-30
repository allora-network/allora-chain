BRANCH := $(shell git rev-parse --abbrev-ref HEAD)
COMMIT := $(shell git log -1 --format='%H')

# Keep GOOS visible to the cgo default below without exporting a cross-build
# target to host-side tools. Build targets export it target-specifically.
GOOS ?= $(shell go env GOOS)
HOST_OS ?= $(shell uname -s)
HOST_GOOS := $(shell go env GOHOSTOS)
HOST_GOARCH := $(shell go env GOHOSTARCH)

# Native macOS builds use cgo for the Keychain keyring backend and Ledger
# hardware-wallet support. Every other host/target combination defaults to a
# static, cgo-free build. An explicit CGO_ENABLED value always wins.
ifeq ($(HOST_OS)/$(GOOS),Darwin/darwin)
CGO_ENABLED ?= 1
else
CGO_ENABLED ?= 0
endif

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

# Ledger is available only for native, cgo-enabled builds. OpenBSD is
# excluded because its Ledger support is disabled.
LEDGER_ENABLED ?= true
LEDGER_EFFECTIVE := false
ifeq ($(LEDGER_ENABLED),true)
ifneq ($(CGO_ENABLED),0)
ifneq ($(HOST_OS),OpenBSD)
LEDGER_EFFECTIVE := true
endif
endif
endif

# process build tags
build_tags = netgo pebbledb
ifeq ($(LEDGER_EFFECTIVE),true)
	build_tags += ledger
endif
build_tags += $(BUILD_TAGS)
build_tags := $(strip $(build_tags))

# Windows validates the Ledger toolchain at parse time so the recipe below does
# not need to feed cmd.exe POSIX shell syntax.
ifeq ($(OS),Windows_NT)
ifeq ($(LEDGER_EFFECTIVE),true)
GCCEXE = $(shell where gcc.exe 2> NUL)
ifeq ($(GCCEXE),)
$(error gcc.exe not installed for ledger support, please install or set LEDGER_ENABLED=false)
endif
endif
endif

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
BUILD_OUTPUT ?= $(BUILDDIR)/

PROTO_LINT_PATHS ?= x/emissions/proto x/mint/proto

###########
# Install #
###########

all: install

# Ledger toolchain validation runs at recipe time, after the build target's
# target-specific CGO_ENABLED value is in scope. Windows uses a cmd.exe-safe
# recipe and validates gcc.exe at parse time; POSIX validation stays here.
ifeq ($(OS),Windows_NT)
check-ledger-toolchain:
	@if "$(LEDGER_ENABLED)"=="false" (exit /b 0) else if "$(LEDGER_EFFECTIVE)"=="true" (exit /b 0) else if "$(CGO_ENABLED)"=="0" (echo warning: LEDGER_ENABLED=true requires cgo; building without Ledger support ^(set CGO_ENABLED=1 to enable^)) else (echo warning: OpenBSD detected, disabling ledger support (https://github.com/cosmos/cosmos-sdk/issues/1988))
else
check-ledger-toolchain:
	@if [ "$(LEDGER_EFFECTIVE)" = "true" ]; then \
		command -v gcc >/dev/null 2>&1 || { echo "gcc not installed for ledger support, please install or set LEDGER_ENABLED=false" >&2; exit 1; }; \
	elif [ "$(LEDGER_ENABLED)" = "true" ]; then \
		if [ "$(CGO_ENABLED)" = "0" ]; then \
			echo "warning: LEDGER_ENABLED=true requires cgo; building without Ledger support (set CGO_ENABLED=1 to enable)" >&2; \
		elif [ "$(HOST_OS)" = "OpenBSD" ]; then \
			echo "warning: OpenBSD detected, disabling ledger support (https://github.com/cosmos/cosmos-sdk/issues/1988)" >&2; \
		fi; \
	fi
endif

install: export GOOS := $(GOOS)
install: export CGO_ENABLED := $(CGO_ENABLED)
install: check-ledger-toolchain
install:
	# @echo "--> ensure dependencies have not been modified"
	# @go mod verify
	# @go mod tidy
	# @echo "--> installing allorad"
	@go install $(BUILD_FLAGS) -mod=readonly ./cmd/allorad

init:
	./scripts/init.sh

build: export GOOS := $(GOOS)
build: export CGO_ENABLED := $(CGO_ENABLED)
build: check-ledger-toolchain
build:
	mkdir -p $(BUILDDIR)/
	GOWORK=off go build -mod=readonly  $(BUILD_FLAGS) -o $(BUILD_OUTPUT) github.com/allora-network/allora-chain/cmd/allorad

build-local-edits: export GOOS := $(GOOS)
build-local-edits: export CGO_ENABLED := $(CGO_ENABLED)
build-local-edits: check-ledger-toolchain
build-local-edits:
	mkdir -p $(BUILDDIR)/
	go build -mod=readonly  $(BUILD_FLAGS) -o $(BUILD_OUTPUT) github.com/allora-network/allora-chain/cmd/allorad

PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64

build-all-platforms: $(addprefix build-platform/,$(PLATFORMS))

# Each sub-make parses its own command line with cgo disabled and Ledger off,
# so cross-builds skip host GCC checks without affecting other goals in the
# invoking make. Platform targets are independent for parallel scheduling.
build-platform/%:
	$(MAKE) build CGO_ENABLED=0 LEDGER_ENABLED=false \
		GOOS=$(word 1,$(subst /, ,$*)) \
		GOARCH=$(word 2,$(subst /, ,$*)) \
		BUILD_TAGS="$(filter-out ledger,$(BUILD_TAGS))" \
		BUILD_OUTPUT=$(BUILDDIR)/allora-chain_$(BUILD_VERSION)_$(subst /,_,$*)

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

.PHONY: all install build build-local-edits build-all-platforms check-ledger-toolchain lint build-maprange-linter maprange duplicate-routes
