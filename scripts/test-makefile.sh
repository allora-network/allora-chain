#!/bin/sh
# Regression checks for Makefile shell selection and host-tool environment.
# Run from any directory; set MAKE to exercise a non-default make binary.
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
make_bin=${MAKE:-make}
real_go=$(command -v go)
host_goos=$("$real_go" env GOHOSTOS)
host_goarch=$("$real_go" env GOHOSTARCH)
host_go_env="go-env GOOS=$host_goos GOARCH=$host_goarch"

# Pick a target that differs from the host in both components so the
# assertions do not accidentally accept a host-tool invocation as foreign.
cross_goos=linux
if [ "$cross_goos" = "$host_goos" ]; then
	cross_goos=windows
fi
cross_goarch=amd64
if [ "$cross_goarch" = "$host_goarch" ]; then
	cross_goarch=arm64
fi
foreign_go_env="go-env GOOS=$cross_goos GOARCH=$cross_goarch"

tmpdir=$(mktemp -d)
trap 'rm -rf "$tmpdir"' EXIT HUP INT TERM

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

run_make() {
	"$make_bin" --no-print-directory -C "$ROOT" "$@"
}

run_make_with_path() {
	path_override=$1
	shift
	PATH="$path_override" "$make_bin" --no-print-directory -C "$ROOT" "$@"
}

run_make_with_env() {
	path_override=$1
	goos_override=$2
	goarch_override=$3
	shift 3
	PATH="$path_override" GOOS="$goos_override" GOARCH="$goarch_override" \
		"$make_bin" --no-print-directory -C "$ROOT" "$@"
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
for posix_shell in /bin/sh /bin/bash /usr/bin/sh.exe sh.exe SH.EXE Sh.Exe \
	'C:\Program Files\Git\usr\bin\sh.exe'; do
	capture_make run_make -n OS=Windows_NT SHELL="$posix_shell" \
		HOST_OS=Linux CGO_ENABLED=1 LEDGER_ENABLED=true check-ledger-toolchain
	assert_make_succeeded "POSIX shell selection ($posix_shell)"
	assert_contains "$make_output" "command -v gcc" \
		"Windows host with $posix_shell uses POSIX gcc validation"
	assert_not_contains "$make_output" "where gcc.exe" \
		"Windows host with $posix_shell does not use cmd.exe validation"
done

for cmd_shell in cmd CMD cmd.exe CMD.EXE 'C:\Windows\System32\cmd.exe'; do
	capture_make run_make -n OS=Windows_NT SHELL="$cmd_shell" \
		HOST_OS=Windows CGO_ENABLED=1 LEDGER_ENABLED=true check-ledger-toolchain
	assert_make_succeeded "cmd.exe shell selection ($cmd_shell)"
	assert_contains "$make_output" "where gcc.exe" \
		"Windows host with $cmd_shell uses cmd.exe gcc validation"
	assert_not_contains "$make_output" "command -v gcc" \
		"Windows host with $cmd_shell does not use POSIX validation"
done

# Native Windows make can default SHELL to a bare sh.exe even though recipes
# run through cmd.exe. Set SHELL from a makefile to give it a file origin.
native_shell_wrapper=$tmpdir/native-windows-shell.mk
cat >"$native_shell_wrapper" <<'EOF'
SHELL := sh.exe
include Makefile
EOF
capture_make run_make -n -f "$native_shell_wrapper" OS=Windows_NT \
	HOST_OS=Windows CGO_ENABLED=1 LEDGER_ENABLED=true check-ledger-toolchain
assert_make_succeeded "native Windows sh.exe fallback"
assert_contains "$make_output" "where gcc.exe" \
	"native Windows make's default-origin sh.exe uses cmd.exe gcc validation"
assert_not_contains "$make_output" "command -v gcc" \
	"native Windows make's default-origin sh.exe does not use POSIX validation"

capture_make run_make -n OS=Windows_NT 'SHELL=C:\Windows\System32\cmd.exe' \
	HOST_OS=Windows CGO_ENABLED=0 LEDGER_ENABLED=true check-ledger-toolchain
assert_make_succeeded "cmd.exe warning generation"
assert_contains "$make_output" "^(set CGO_ENABLED=1 to enable^)" \
	"cmd.exe warning escapes parentheses for the recipe shell"
assert_contains "$make_output" "1>&2" \
	"cmd.exe cgo warning redirects to stderr"

capture_make run_make -n OS=Windows_NT 'SHELL=C:\Windows\System32\cmd.exe' \
	HOST_OS=OpenBSD CGO_ENABLED=1 LEDGER_ENABLED=true check-ledger-toolchain
assert_make_succeeded "cmd.exe OpenBSD warning generation"
assert_contains "$make_output" "OpenBSD detected" \
	"cmd.exe OpenBSD warning is emitted"
assert_contains "$make_output" "1>&2" \
	"cmd.exe OpenBSD warning redirects to stderr"

# OpenBSD hosts and targets must both exclude Ledger, and the OpenBSD warning
# must win over the cgo opt-in hint when cgo is disabled.
for openbsd_host in Linux OpenBSD; do
	if [ "$openbsd_host" = OpenBSD ]; then
		openbsd_goos=linux
	else
		openbsd_goos=openbsd
	fi
	for openbsd_cgo in 0 1; do
		capture_make run_make -n HOST_OS="$openbsd_host" GOOS="$openbsd_goos" \
			GOARCH=amd64 CGO_ENABLED="$openbsd_cgo" LEDGER_ENABLED=true build
		assert_make_succeeded \
			"OpenBSD Ledger exclusion ($openbsd_host/$openbsd_goos cgo=$openbsd_cgo)"
		assert_contains "$make_output" "OpenBSD detected, disabling ledger support" \
			"$openbsd_host/$openbsd_goos cgo=$openbsd_cgo emits the OpenBSD warning"
		assert_not_contains "$make_output" '-tags "netgo pebbledb ledger"' \
			"$openbsd_host/$openbsd_goos cgo=$openbsd_cgo omits the Ledger build tag"
		if [ "$openbsd_cgo" = 0 ]; then
			assert_not_contains "$make_output" "set CGO_ENABLED=1 to enable" \
				"$openbsd_host/$openbsd_goos cgo=0 omits the cgo opt-in hint"
		fi
	done
done

# Host-side Go tools must not inherit a cross-build GOOS/GOARCH command-line
# override. The generated recipes must also be valid when cmd.exe is SHELL.
capture_make run_make -n GOOS="$cross_goos" GOARCH="$cross_goarch" lint
assert_make_succeeded "lint command generation"
assert_not_contains "$make_output" "GOOS=$cross_goos GOARCH=$cross_goarch go" \
	"lint has no POSIX-only environment assignment prefix"
assert_contains "$make_output" "lint-host" \
	"lint delegates to the host-tool recipe"

capture_make run_make -n GOOS="$cross_goos" GOARCH="$cross_goarch" duplicate-routes
assert_make_succeeded "duplicate-routes command generation"
assert_not_contains "$make_output" "GOOS=$cross_goos GOARCH=$cross_goarch go" \
	"duplicate-routes has no POSIX-only environment assignment prefix"
assert_contains "$make_output" "duplicate-routes-host" \
	"duplicate-routes delegates to the host-tool recipe"

capture_make run_make -n GOOS="$cross_goos" GOARCH="$cross_goarch" \
	build-maprange-linter maprange duplicate-routes
assert_make_succeeded "host-tool command generation"
assert_not_contains "$make_output" "GOOS=$cross_goos GOARCH=$cross_goarch go" \
	"maprange has no POSIX-only environment assignment prefix"
assert_contains "$make_output" \
	"build-maprange-linter-host GOOS=$host_goos GOARCH=$host_goarch CGO_ENABLED=1" \
	"build-maprange-linter invokes its host helper on one cmd-safe line"
assert_contains "$make_output" \
	"maprange-host GOOS=$host_goos GOARCH=$host_goarch CGO_ENABLED=1" \
	"maprange invokes its host helper on one cmd-safe line"

# Every cross-build sub-make must disable cgo and Ledger.
capture_make run_make -n BUILDDIR="$tmpdir/build-matrix" build-all-platforms
assert_make_succeeded "cross-build matrix generation"
assert_contains "$make_output" "CGO_ENABLED=0" \
	"cross-build matrix disables cgo"
assert_contains "$make_output" "LEDGER_ENABLED=false" \
	"cross-build matrix disables Ledger"
assert_not_contains "$make_output" '-tags "netgo pebbledb ledger"' \
	"cross-build matrix omits the Ledger build tag"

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

capture_make run_make_with_path "$tmpdir/bin:$PATH" -s \
	GOOS="$cross_goos" GOARCH="$cross_goarch" lint
assert_make_succeeded "lint host environment"
assert_contains "$make_output" "$host_go_env" \
	"lint runs Go tools for the host"
assert_not_contains "$make_output" "$foreign_go_env" \
	"lint ignores a cross-build GOOS command-line override"

capture_make run_make_with_path "$tmpdir/bin:$PATH" -s \
	GOOS="$cross_goos" GOARCH="$cross_goarch" duplicate-routes
assert_make_succeeded "duplicate-routes host environment"
assert_contains "$make_output" "$host_go_env" \
	"duplicate-routes runs Go tools for the host"
assert_not_contains "$make_output" "$foreign_go_env" \
	"duplicate-routes ignores the complete foreign GOOS/GOARCH pair"

capture_make run_make_with_env "$tmpdir/bin:$PATH" "$cross_goos" "$cross_goarch" \
	-s lint
assert_make_succeeded "lint host environment from environment"
assert_contains "$make_output" "$host_go_env" \
	"lint ignores a cross-build GOOS environment override"
assert_not_contains "$make_output" "$foreign_go_env" \
	"lint ignores the complete foreign GOOS/GOARCH pair"

# Build targets still honor the requested target platform.
capture_make run_make_with_path "$tmpdir/bin:$PATH" -s \
	GOOS="$cross_goos" GOARCH="$cross_goarch" CGO_ENABLED=0 \
	LEDGER_ENABLED=false BUILDDIR="$tmpdir/build" \
	BUILD_OUTPUT="$tmpdir/allorad" build
assert_make_succeeded "cross-build environment"
assert_contains "$make_output" \
	"go-env GOOS=$cross_goos GOARCH=$cross_goarch CGO_ENABLED=0" \
	"build preserves the requested cross-build target and cgo-free setting"

if [ "$failures" -ne 0 ]; then
	printf '%s\n' "$failures Makefile regression check(s) failed" >&2
	exit 1
fi

printf '%s\n' "Makefile regression checks passed"
