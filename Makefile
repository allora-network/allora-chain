BRANCH := $(shell git rev-parse --abbrev-ref HEAD)
COMMIT := $(shell git log -1 --format='%H')

# Keep GOOS visible to the conditionals below, but do not export it globally:
# host-side tools must not inherit a cross-build target. Build targets export
# GOOS target-specifically, and host tool commands pin both GOOS=$(HOST_GOOS)
# and GOARCH=$(HOST_GOARCH).
GOOS ?= $(shell go env GOOS)
HOST_GOOS := $(shell go env GOHOSTOS)
HOST_GOARCH := $(shell go env GOHOSTARCH)

# cgo is no longer needed for wasm, but native macOS builds still need it for
# the Keychain keyring backend and Ledger hardware-wallet support. Cross-builds
# and non-Darwin hosts default to a static, portable cgo-free build. Set
# CGO_ENABLED=0 explicitly on macOS to opt out of Keychain/Ledger support.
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

# process build tags
LEDGER_ENABLED ?= true
build_tags = netgo
ifeq ($(LEDGER_ENABLED),true)
	ifeq ($(CGO_ENABLED),0)
	ledger_cgo_warning := $(warning LEDGER_ENABLED=true requires cgo; building without Ledger support (set CGO_ENABLED=1 to enable))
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
		ledger_openbsd_warning := $(warning OpenBSD detected, disabling ledger support (https://github.com/cosmos/cosmos-sdk/issues/1988))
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

BUILD_FLAGS := -tags "$(build_tags)" -ldflags '$(ldflags)'
BUILDDIR ?= $(CURDIR)/build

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

# Cross-builds must stay cgo-free even on a native macOS host. Recurse into
# `build` with CGO_ENABLED=0, LEDGER_ENABLED=false, and an explicit GOOS so
# each sub-make drops the ledger tag from BUILD_FLAGS.
build-all-platforms: export LEDGER_ENABLED := false
build-all-platforms:
	$(MAKE) build CGO_ENABLED=0 GOOS=linux GOARCH=amd64 BUILDDIR=$(BUILDDIR)/linux-amd64
	$(MAKE) build CGO_ENABLED=0 GOOS=linux GOARCH=arm64 BUILDDIR=$(BUILDDIR)/linux-arm64
	$(MAKE) build CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 BUILDDIR=$(BUILDDIR)/darwin-amd64
	$(MAKE) build CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 BUILDDIR=$(BUILDDIR)/darwin-arm64
	$(MAKE) build CGO_ENABLED=0 GOOS=windows GOARCH=amd64 BUILDDIR=$(BUILDDIR)/windows-amd64
	$(MAKE) build CGO_ENABLED=0 GOOS=windows GOARCH=arm64 BUILDDIR=$(BUILDDIR)/windows-arm64

lint:
	@echo "--> Running linter"
	@GOOS=$(HOST_GOOS) GOARCH=$(HOST_GOARCH) go run github.com/golangci/golangci-lint/cmd/golangci-lint@v1.60.3 run --timeout=10m
	@GOOS=$(HOST_GOOS) GOARCH=$(HOST_GOARCH) go run ./cmd/check-defer-close .

build-maprange-linter:
	@echo "--> Buiding maprange linter"
	# Go plugins must be built for the host that loads them and require cgo, so
	# pin GOOS/GOARCH to the host and keep CGO_ENABLED=1 for cross-build runs.
	GOOS=$(HOST_GOOS) GOARCH=$(HOST_GOARCH) CGO_ENABLED=1 go build -o linter/bin/maprange.so -buildmode=plugin linter/maprange.go

maprange: build-maprange-linter
	@echo "--> Running maprange linter"
	# golangci-lint loads the maprange plugin into its own process, so the host
	# must be built for the host OS/architecture with cgo enabled as well.
	@GOOS=$(HOST_GOOS) GOARCH=$(HOST_GOARCH) CGO_ENABLED=1 go run github.com/golangci/golangci-lint/cmd/golangci-lint@v1.60.3 run --timeout=10m --config linter/.golangci-maprange.yml

.PHONY: all install build build-all-platforms lint build-maprange-linter maprange
