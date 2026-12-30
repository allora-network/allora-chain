BRANCH := $(shell git rev-parse --abbrev-ref HEAD)
COMMIT := $(shell git log -1 --format='%H')

# Keep GOOS visible to the cgo default below without exporting a cross-build
# target to host-side tools. Build targets export it target-specifically.
GOOS ?= $(shell go env GOOS)
HOST_OS ?= $(shell uname -s)
HOST_GOOS := $(shell go env GOHOSTOS)
HOST_GOARCH := $(shell go env GOHOSTARCH)

# OS identifies the host platform, not the shell that executes recipes. Git
# Bash and MSYS provide a POSIX shell even on Windows, so use cmd.exe syntax
# only when the actual recipe shell is cmd.exe (or make's Windows default).
RECIPE_SHELL := posix
ifeq ($(OS),Windows_NT)
SHELL_PATH := $(subst \,/,$(subst ",,$(strip $(SHELL))))
SHELL_BASENAME := $(notdir $(SHELL_PATH))
shell_name_lc = $(subst C,c,$(subst M,m,$(subst D,d,$(subst S,s,$(subst H,h,$(subst E,e,$(subst X,x,$1)))))))
SHELL_PATH_LC := $(call shell_name_lc,$(SHELL_PATH))
SHELL_BASENAME_LC := $(call shell_name_lc,$(SHELL_BASENAME))
ifeq ($(SHELL_PATH),)
RECIPE_SHELL := cmd
else ifeq ($(SHELL_PATH_LC),sh.exe)
# A caller-selected bare sh.exe is MSYS/Cygwin's POSIX shell. When it comes
# from make itself, it is the native Windows cmd.exe fallback.
ifeq ($(filter command line environment environment override,$(origin SHELL)),)
RECIPE_SHELL := cmd
endif
else ifneq ($(filter cmd cmd.exe,$(SHELL_BASENAME_LC)),)
RECIPE_SHELL := cmd
endif
endif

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

# Ledger is available only for cgo-enabled builds. OpenBSD hosts and targets
# are excluded because Ledger support is disabled there.
LEDGER_ENABLED ?= true
LEDGER_EFFECTIVE := false
ifeq ($(LEDGER_ENABLED),true)
ifneq ($(CGO_ENABLED),0)
ifeq ($(filter OpenBSD openbsd,$(HOST_OS) $(GOOS)),)
LEDGER_EFFECTIVE := true
endif
endif
endif

# Resolve the Ledger toolchain action once. The recipe below only needs to
# render this policy for the active shell; it must not make feature decisions
# after BUILD_FLAGS has already been expanded.
LEDGER_TOOLCHAIN_ACTION := none
ifeq ($(LEDGER_EFFECTIVE),true)
LEDGER_TOOLCHAIN_ACTION := check-gcc
else ifeq ($(LEDGER_ENABLED),true)
ifneq ($(filter OpenBSD openbsd,$(HOST_OS) $(GOOS)),)
LEDGER_TOOLCHAIN_ACTION := warn-openbsd
else ifeq ($(CGO_ENABLED),0)
LEDGER_TOOLCHAIN_ACTION := warn-cgo
endif
endif

# process build tags
build_tags = netgo pebbledb
ifeq ($(LEDGER_EFFECTIVE),true)
	build_tags += ledger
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
BUILD_OUTPUT ?= $(BUILDDIR)/

PROTO_LINT_PATHS ?= x/emissions/proto x/mint/proto

###########
# Install #
###########

all: install

# Ledger toolchain validation runs only when a build invokes it. The action is
# resolved once; only the command syntax depends on the active recipe shell.
# There is no parse-time compiler lookup, so unrelated goals do not need GCC.
ifeq ($(RECIPE_SHELL),cmd)
LEDGER_GCC_CHECK := where gcc.exe >NUL 2>&1 || (echo gcc.exe not installed for ledger support, please install or set LEDGER_ENABLED=false 1>&2 & exit 1)
LEDGER_WARN_CGO := echo warning: LEDGER_ENABLED=true requires cgo; building without Ledger support ^(set CGO_ENABLED=1 to enable^) 1>&2
LEDGER_WARN_OPENBSD := echo warning: OpenBSD detected, disabling ledger support - see https://github.com/cosmos/cosmos-sdk/issues/1988 1>&2
else
LEDGER_GCC_CHECK := command -v gcc >/dev/null 2>&1 || { echo "gcc not installed for ledger support, please install or set LEDGER_ENABLED=false" >&2; exit 1; }
LEDGER_WARN_CGO := echo "warning: LEDGER_ENABLED=true requires cgo; building without Ledger support (set CGO_ENABLED=1 to enable)" >&2
LEDGER_WARN_OPENBSD := echo "warning: OpenBSD detected, disabling ledger support (https://github.com/cosmos/cosmos-sdk/issues/1988)" >&2
endif

ifeq ($(LEDGER_TOOLCHAIN_ACTION),check-gcc)
check-ledger-toolchain:
	@$(LEDGER_GCC_CHECK)
else ifeq ($(LEDGER_TOOLCHAIN_ACTION),warn-cgo)
check-ledger-toolchain:
	@$(LEDGER_WARN_CGO)
else ifeq ($(LEDGER_TOOLCHAIN_ACTION),warn-openbsd)
check-ledger-toolchain:
	@$(LEDGER_WARN_OPENBSD)
else
check-ledger-toolchain:
	@exit 0
endif

install build build-local-edits: export GOOS := $(GOOS)
install build build-local-edits: export CGO_ENABLED := $(CGO_ENABLED)
install build build-local-edits: check-ledger-toolchain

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
	GOWORK=off go build -mod=readonly  $(BUILD_FLAGS) -o $(BUILD_OUTPUT) github.com/allora-network/allora-chain/cmd/allorad

build-local-edits:
	mkdir -p $(BUILDDIR)/
	go build -mod=readonly  $(BUILD_FLAGS) -o $(BUILD_OUTPUT) github.com/allora-network/allora-chain/cmd/allorad

PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64

build-all-platforms: $(addprefix build-platform/,$(PLATFORMS))

# Each sub-make parses its own command line with cgo disabled and Ledger off,
# so cross-builds skip host GCC checks without affecting other goals in the
# invoking make. Platform targets are independent for parallel scheduling.
.PHONY: FORCE
build-platform/%: FORCE
	$(MAKE) build CGO_ENABLED=0 LEDGER_ENABLED=false \
		GOOS=$(word 1,$(subst /, ,$*)) \
		GOARCH=$(word 2,$(subst /, ,$*)) \
		BUILD_TAGS="$(filter-out ledger,$(BUILD_TAGS))" \
		BUILD_OUTPUT=$(BUILDDIR)/allora-chain_$(BUILD_VERSION)_$(subst /,_,$*)

# Host-side tools run in a sub-make with host GOOS/GOARCH command-line values.
# Command-line variables are exported by make to the helper recipes on every
# shell, avoiding POSIX-only `VAR=value command` prefixes on cmd.exe and
# preventing a cross-build command line from leaking into host tools.
lint:
	@$(MAKE) --no-print-directory lint-host GOOS=$(HOST_GOOS) GOARCH=$(HOST_GOARCH)

lint-host:
	@echo "--> Running linter"
	@go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run --timeout=10m
	@go run ./linter/check-defer-close .
	@go run ./linter/fuzz-transitions
	@go run ./linter/duplicate_routes $(PROTO_LINT_PATHS)

build-maprange-linter:
	@$(MAKE) --no-print-directory build-maprange-linter-host GOOS=$(HOST_GOOS) GOARCH=$(HOST_GOARCH) CGO_ENABLED=1

build-maprange-linter-host:
	@echo "--> Buiding maprange linter"
	cd linter/maprange && go build -o bin/maprange.so -buildmode=plugin maprange.go

maprange: build-maprange-linter
	@$(MAKE) --no-print-directory maprange-host GOOS=$(HOST_GOOS) GOARCH=$(HOST_GOARCH) CGO_ENABLED=1

maprange-host:
	@echo "--> Running maprange linter"
	@go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run --timeout=10m --config linter/maprange/.golangci-maprange.yml

duplicate-routes:
	@$(MAKE) --no-print-directory duplicate-routes-host GOOS=$(HOST_GOOS) GOARCH=$(HOST_GOARCH)

duplicate-routes-host:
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

.PHONY: all install build build-local-edits build-all-platforms check-ledger-toolchain lint lint-host build-maprange-linter build-maprange-linter-host maprange maprange-host duplicate-routes duplicate-routes-host
