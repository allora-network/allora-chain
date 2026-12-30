#!/usr/bin/env bash
# Build the added-line patch consumed by the maprange analyzer.
set -euo pipefail

if [[ $# -gt 1 ]]; then
    echo "usage: $0 [patch-path]" >&2
    exit 2
fi

patch_path="${1:-build/maprange.patch}"

repo_root="$(git rev-parse --show-toplevel 2>/dev/null)" || {
    echo "maprange: not inside a git repository." >&2
    exit 2
}
cd "$repo_root"

base="${MAPRANGE_BASE:-}"
if [[ -z "$base" ]]; then
    if git rev-parse --verify --quiet "origin/main^{commit}" >/dev/null 2>&1; then
        base="origin/main"
    else
        echo "maprange: MAPRANGE_BASE is not set and origin/main is not resolvable; set MAPRANGE_BASE explicitly." >&2
        exit 2
    fi
fi

if ! git rev-parse --verify --quiet "${base}^{commit}" >/dev/null 2>&1; then
    echo "maprange: MAPRANGE_BASE '${base}' does not resolve to a commit." >&2
    exit 2
fi

if ! merge_base="$(git merge-base "$base" HEAD 2>/dev/null)"; then
    echo "maprange: cannot compute a merge base between MAPRANGE_BASE '${base}' and HEAD." >&2
    exit 2
fi
if [[ -z "$merge_base" ]]; then
    echo "maprange: empty merge base between MAPRANGE_BASE '${base}' and HEAD." >&2
    exit 2
fi

mkdir -p "$(dirname "$patch_path")"
untracked_list="${patch_path}.untracked"
trap 'rm -f "$untracked_list"' EXIT

if ! git diff --no-ext-diff --unified=0 --src-prefix=a/ --dst-prefix=b/ "$merge_base" -- '*.go' > "$patch_path"; then
    echo "maprange: failed to diff tracked files against '${merge_base}'." >&2
    exit 1
fi

if ! git ls-files --others --exclude-standard -z -- '*.go' > "$untracked_list"; then
    echo "maprange: failed to list untracked Go files." >&2
    exit 1
fi

while IFS= read -r -d '' file; do
    status=0
    git diff --no-ext-diff --unified=0 --src-prefix=a/ --dst-prefix=b/ --no-index -- /dev/null "$file" >> "$patch_path" || status=$?
    if [[ $status -ne 0 && $status -ne 1 ]]; then
        echo "maprange: git diff --no-index failed for '${file}' (status ${status})." >&2
        exit "$status"
    fi
done < "$untracked_list"