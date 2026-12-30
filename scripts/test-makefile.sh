#!/bin/sh
# Regression checks for Makefile shell selection and host-tool environment.
# Run from any directory; set MAKE to exercise a non-default make binary.
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
MAKE=${MAKE:-make}
make_args="--no-print-directory -C $ROOT"
failures=0
make_output=
make_status=0

fail() {
	printf 'FAIL: %s\n' "$1" >&2
	failures=$((failures + 1))
}

capture_make() {
	make_status=0
	make_output=$("$@" 2>&1) || make_status=$?
}

assert_make_succeeded() {
	if [ "$make_status" -ne 0 ]; then
		fail "$1 (make exited $make_status: $make_output)"
	fi
}

assert_contains() {
	haystack=$1
	needle=$2
	message=$3
	if ! printf '%s\n' "$haystack" | grep -F -- "$needle" >/dev/null 2>&1; then
		fail "$message (missing: $needle)"
	fi
}

assert_not_contains() {
	haystack=$1
	needle=$2
	message=$3
	if printf '%s\n' "$haystack" | grep -F -- "$needle" >/dev/null 2>&1; then
		fail "$message (unexpected: $needle)"
	fi
}

# Windows_NT describes the host OS, not the shell that executes recipes.
for posix_shell in /bin/sh /bin/bash 'C:\Program Files\Git\usr\bin\sh.exe'; do
	capture_make $MAKE $make_args -n OS=Windows_NT SHELL="$posix_shell" \
		HOST_OS=Linux CGO_ENABLED=1 LEDGER_ENABLED=true check-ledger-toolchain
	assert_make_succeeded "POSIX shell selection ($posix_shell)"
	assert_contains "$make_output" "command -v gcc" \
		"Windows host with $posix_shell uses POSIX gcc validation"
	assert_not_contains "$make_output" "where gcc.exe" \
		"Windows host with $posix_shell does not use cmd.exe validation"
done

capture_make $MAKE $make_args -n OS=Windows_NT 'SHELL=C:\Windows\System32\cmd.exe' \
	HOST_OS=Windows CGO_ENABLED=1 LEDGER_ENABLED=true check-ledger-toolchain
assert_make_succeeded "cmd.exe shell selection"
assert_contains "$make_output" "where gcc.exe" \
	"Windows host with cmd.exe uses cmd.exe gcc validation"
assert_not_contains "$make_output" "command -v gcc" \
	"Windows host with cmd.exe does not use POSIX validation"

capture_make $MAKE $make_args -n OS=Windows_NT 'SHELL=C:\Windows\System32\cmd.exe' \
	HOST_OS=Windows CGO_ENABLED=0 LEDGER_ENABLED=true check-ledger-toolchain
assert_make_succeeded "cmd.exe warning generation"
assert_contains "$make_output" "^(set CGO_ENABLED=1 to enable^)" \
	"cmd.exe warning escapes parentheses for the recipe shell"

# Host-side Go tools must not inherit a cross-build GOOS/GOARCH command-line
# override. The generated recipes must also be valid when cmd.exe is SHELL.
capture_make $MAKE $make_args -n GOOS=linux GOARCH=arm64 lint
assert_make_succeeded "lint command generation"
assert_not_contains "$make_output" "GOOS=linux GOARCH=arm64 go" \
	"lint has no POSIX-only environment assignment prefix"
assert_contains "$make_output" "lint-host" \
	"lint delegates to the host-tool recipe"

capture_make $MAKE $make_args -n GOOS=linux GOARCH=arm64 duplicate-routes
assert_make_succeeded "duplicate-routes command generation"
assert_not_contains "$make_output" "GOOS=linux GOARCH=arm64 go" \
	"duplicate-routes has no POSIX-only environment assignment prefix"
assert_contains "$make_output" "duplicate-routes-host" \
	"duplicate-routes delegates to the host-tool recipe"

capture_make $MAKE $make_args -n GOOS=linux GOARCH=arm64 \
	build-maprange-linter maprange duplicate-routes
assert_make_succeeded "host-tool command generation"
assert_not_contains "$make_output" "GOOS=linux GOARCH=arm64 go" \
	"maprange has no POSIX-only environment assignment prefix"

# Every cross-build sub-make must disable cgo and Ledger.
capture_make $MAKE $make_args -n build-all-platforms
assert_make_succeeded "cross-build matrix generation"
assert_contains "$make_output" "CGO_ENABLED=0" \
	"cross-build matrix disables cgo"
assert_contains "$make_output" "LEDGER_ENABLED=false" \
	"cross-build matrix disables Ledger"
assert_not_contains "$make_output" '-tags "netgo pebbledb ledger"' \
	"cross-build matrix omits the Ledger build tag"

real_go=$(command -v go)
host_goos=$(go env GOHOSTOS)
host_goarch=$(go env GOHOSTARCH)
tmpdir=$(mktemp -d)
trap 'rm -rf "$tmpdir"' EXIT HUP INT TERM
mkdir -p "$tmpdir/bin"
cat >"$tmpdir/bin/go" <<EOF
#!/bin/sh
if [ "\${1-}" = env ]; then
	"$real_go" "\$@"
	exit \$?
fi
printf 'go-env GOOS=%s GOARCH=%s CGO_ENABLED=%s\n' "\${GOOS-}" "\${GOARCH-}" "\${CGO_ENABLED-}"
EOF
chmod +x "$tmpdir/bin/go"

capture_make env PATH="$tmpdir/bin:$PATH" $MAKE $make_args -s \
	GOOS=linux GOARCH=arm64 lint
assert_make_succeeded "lint host environment"
assert_contains "$make_output" "go-env GOOS=$host_goos GOARCH=$host_goarch" \
	"lint runs Go tools for the host"
assert_not_contains "$make_output" "go-env GOOS=linux" \
	"lint ignores a cross-build GOOS command-line override"

capture_make env PATH="$tmpdir/bin:$PATH" $MAKE $make_args -s \
	GOOS=linux GOARCH=arm64 duplicate-routes
assert_make_succeeded "duplicate-routes host environment"
assert_contains "$make_output" "go-env GOOS=$host_goos GOARCH=$host_goarch" \
	"duplicate-routes runs Go tools for the host"

capture_make env PATH="$tmpdir/bin:$PATH" GOOS=linux GOARCH=arm64 \
	$MAKE $make_args -s lint
assert_make_succeeded "lint host environment from environment"
assert_contains "$make_output" "go-env GOOS=$host_goos GOARCH=$host_goarch" \
	"lint ignores a cross-build GOOS environment override"

# Build targets still honor the requested target platform.
capture_make env PATH="$tmpdir/bin:$PATH" $MAKE $make_args -s GOOS=windows \
	GOARCH=amd64 CGO_ENABLED=0 LEDGER_ENABLED=false \
	BUILD_OUTPUT="$tmpdir/allorad" build
assert_make_succeeded "cross-build environment"
assert_contains "$make_output" "go-env GOOS=windows GOARCH=amd64 CGO_ENABLED=0" \
	"build preserves the requested cross-build target and cgo-free setting"

if [ "$failures" -ne 0 ]; then
	printf '%s\n' "$failures Makefile regression check(s) failed" >&2
	exit 1
fi

printf '%s\n' "Makefile regression checks passed"
