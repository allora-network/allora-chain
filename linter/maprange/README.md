# maprange

`maprange` reports `for ... range` statements whose range expression is a map.
Map iteration order is non-deterministic, so a finding usually means the loop
needs a deterministic order: collect the keys, sort them, then range over the
sorted slice, or make the suppression explicit.

The analyzer is a separate Go module in `linter/maprange/`. The supported lint
path builds it as a standalone binary; the same package still exposes
`Analyzer`, `AnalyzerPlugin`, and `New` for golangci-lint's plugin API.

## Running it

From the repository root:

```
make maprange
```

That target builds `build/maprange` from `linter/maprange/`, asks
`maprange-patch.sh` to create a zero-context patch, and runs the analyzer with
`./...`. `make lint` runs this gate after the other custom linters, and CI runs
it as the `maprange` step in the `custom-linters` job.

Only findings on added lines are reported. By default the patch base is
`refs/remotes/origin/HEAD` (the repository default branch, `origin/dev` here),
falling back to `origin/dev` when `origin/HEAD` cannot be resolved. Set
`MAPRANGE_BASE` to use a different commit or ref:

```
make maprange MAPRANGE_BASE=origin/dev
```

`MAPRANGE_BASE_MODE` defaults to `merge-base`, which compares against the merge
base of `MAPRANGE_BASE` and `HEAD`. `direct` diffs against the named commit
itself; CI uses it for push events with `github.event.before`. The helper fails
when the requested base or merge base cannot be resolved rather than silently
shrinking the checked patch.

On an initial push, including a new `release-*` branch, `github.event.before`
is empty or all zeros. CI then uses `MAPRANGE_BASE=origin/dev` with
`MAPRANGE_BASE_MODE=merge-base`, so the gate checks only the commits that differ
from dev instead of treating the whole tree as newly added.

Set `MAPRANGE_BASE_FETCH=true` to let the helper fetch a requested base that is
not present locally from `origin`, then validate the fetched commit. CI enables
this for the maprange step so a force-pushed `github.event.before` commit can
still be recovered when it is available on the remote.

To audit the whole tree, including pre-existing findings, build the analyzer
and run it without `-patch`:

```
make build-maprange
./build/maprange ./...
```

## Suppressing a finding

Use either `//maprange:ignore` or golangci-lint's `//nolint` syntax. A trailing
directive applies only to its own line; a standalone directive applies to the
line immediately after its comment group.

```
keys := make([]string, 0, len(m))
//maprange:ignore only membership is checked; order does not matter
for k := range m {
    keys = append(keys, k)
}

for k := range m { //nolint:maprange // order is irrelevant
    _ = k
}
```

The nolint forms that suppress maprange are:

- `//nolint` and `//nolint // reason`
- `//nolint:all`
- `//nolint:maprange`, including comma-separated lists such as
  `//nolint:errcheck,maprange`

A nolint directive for another linter (for example, `//nolint:errcheck`) does
not suppress maprange. Test files (`*_test.go`) and files with the standard
`// Code generated ... DO NOT EDIT.` header are excluded entirely.

## Plugin alternative

`make build-maprange-linter` builds `linter/maprange/bin/maprange.so` from the
nested module. `linter/maprange/.golangci-maprange.yml` enables that plugin.
The standalone path is less sensitive to toolchain and `x/tools` differences
between this module and a golangci-lint binary, so it is the path used by
`make lint` and CI.

## Tests

```
cd linter/maprange
go test ./... -count=1
```

The analyzer testdata lives in `linter/maprange/testdata/src/maprangetest/`.