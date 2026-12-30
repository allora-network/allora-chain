# Custom linters

## maprange

`maprange` reports `for ... range` statements whose range expression is a map.
Map iteration order is non-deterministic, so a finding usually means the loop
needs a deterministic order (for example, collect the keys, sort them, then
range over the sorted slice) or an explicit suppression.

### Running it

`make lint` runs `make maprange`, and CI runs the `maprange` job in
`.github/workflows/golangci-lint.yml`.

To avoid failing on the map ranges that predate this check, `make maprange`
only reports findings on lines added relative to `MAPRANGE_BASE`. The base is
`origin/main` when that ref is resolvable; otherwise `MAPRANGE_BASE` must be
set explicitly. `linter/maprange-patch.sh` validates the base (and the merge
base in `merge-base` mode), and fails rather than silently reducing coverage
to `HEAD`:

```
make maprange MAPRANGE_BASE=origin/dev
```

The helper builds a zero-context patch for tracked and untracked Go files and
passes it to the analyzer. CI uses the same helper with two base modes:

- Pull requests use `MAPRANGE_BASE_MODE=merge-base` against
  `origin/<base_ref>`, so only the PR's changes are checked.
- Pushes use `MAPRANGE_BASE_MODE=direct` against the event's `before` SHA. A
  force-pushed `before` SHA can be non-ancestral, and diffing directly avoids
  widening the patch to an older merge base.

An initial push has no `before` SHA, so the job falls back to the merge base
with `origin/<default branch>` in `merge-base` mode. If that default base
cannot be resolved or fetched, the job fails instead of silently skipping
coverage.

To audit the whole tree, including pre-existing findings:

```
go run ./linter ./...
```

The analyzer runs directly instead of as a golangci-lint plugin. A Go plugin
must be compiled with the same Go toolchain and `x/tools` version as
`golangci-lint`; this repo's linter uses a newer `x/tools` than golangci-lint
v1.60.3, so the plugin path is fragile. `make build-maprange-linter` and
`linter/.golangci-maprange.yml` remain available for the plugin path. The
config's `bin/maprange.so` is resolved relative to the config file's
directory, so it points at `linter/bin/maprange.so`. Actually loading the
plugin still requires a golangci-lint build with the same `x/tools` version;
v1.60.3 uses an older one than this repo, so the standalone analyzer is what
CI runs.

### Suppressing a finding

Add `//maprange:ignore` on the `for` line or on the line immediately above it.
Use it when the iteration is intentionally order-insensitive, typically
because the loop only collects keys that are sorted before use:

```go
	keys := make([]string, 0, len(m))
	//maprange:ignore keys are sorted before use
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
```

Test files (`*_test.go`) and generated files with the standard
`// Code generated ... DO NOT EDIT.` header are excluded from findings.

### Tests

```
go test ./linter/...
```

The testdata lives in `linter/testdata/src/maprangetest/`.