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

# Resolve symlinks (macOS /var -> /private/var) before comparing the patch
# path with the worktree, so a tracked file cannot be truncated through an
# absolute path that only textually misses the repo prefix.
resolve_path() {
    local path="$1" dir base
    dir="$(dirname "$path")"
    base="$(basename "$path")"
    if [[ -d "$dir" ]]; then
        printf '%s/%s\n' "$(cd "$dir" && pwd -P)" "$base"
    else
        printf '%s\n' "$path"
    fi
}
repo_root="$(resolve_path "$repo_root")"

path_is_unsafe() {
    local path="$1" abs rel
    abs="$(resolve_path "$path")"
    rel=""
    case "$abs" in
        "$repo_root"/*) rel="${abs#"$repo_root"/}" ;;
        /*) ;;
        *) rel="$abs" ;;
    esac
    [[ -L "$path" ]] && return 0
    [[ "$path" == *.go ]] && return 0
    [[ -n "$rel" ]] && git ls-files --error-unmatch -- "$rel" >/dev/null 2>&1
}

if path_is_unsafe "$patch_path"; then
    echo "maprange: patch path must not name a symlinked, Go source, or tracked file." >&2
    exit 2
fi

base_mode="${MAPRANGE_BASE_MODE:-merge-base}"
case "$base_mode" in
    merge-base|direct)
        ;;
    *)
        echo "maprange: invalid MAPRANGE_BASE_MODE '${base_mode}' (expected 'merge-base' or 'direct')." >&2
        exit 2
        ;;
esac

base="${MAPRANGE_BASE:-}"
if [[ -z "$base" ]]; then
    if [[ "$base_mode" == "direct" ]]; then
        echo "maprange: MAPRANGE_BASE_MODE=direct requires MAPRANGE_BASE to be set." >&2
        exit 2
    fi
    if git rev-parse --verify --quiet "refs/remotes/origin/HEAD^{commit}" >/dev/null 2>&1; then
        base="refs/remotes/origin/HEAD"
    elif git rev-parse --verify --quiet "refs/remotes/origin/dev^{commit}" >/dev/null 2>&1; then
        base="refs/remotes/origin/dev"
    elif [[ "${MAPRANGE_BASE_FETCH:-false}" == "true" ]]; then
        base="origin/dev"
    else
        echo "maprange: MAPRANGE_BASE is not set and neither refs/remotes/origin/HEAD nor refs/remotes/origin/dev resolves; set MAPRANGE_BASE explicitly." >&2
        exit 2
    fi
fi

base_exists() {
    git rev-parse --verify --quiet "${1}^{commit}" >/dev/null 2>&1 ||
        git rev-parse --verify --quiet "${1}^{tree}" >/dev/null 2>&1
}

requested_base="$base"
if ! base_exists "$base" && [[ "${MAPRANGE_BASE_FETCH:-false}" == "true" ]]; then
    fetch_ref="${base#origin/}"
    fetch_ref="${fetch_ref#refs/remotes/origin/}"
    echo "maprange: base '${base}' is not available locally; fetching '${fetch_ref}' from origin." >&2
    if ! git fetch --no-tags origin "$fetch_ref"; then
        echo "maprange: failed to fetch base '${fetch_ref}' from origin." >&2
        exit 2
    fi
    if ! base_exists "$base"; then
        # A one-off fetch may only update FETCH_HEAD rather than the
        # remote-tracking ref. Pin the base to that exact fetched commit.
        if ! fetched_base="$(git rev-parse --verify --quiet "FETCH_HEAD^{commit}")"; then
            echo "maprange: base '${requested_base}' still does not resolve after fetching '${fetch_ref}' from origin." >&2
            exit 2
        fi
        base="$fetched_base"
    fi
fi

if ! base_exists "$base"; then
    echo "maprange: MAPRANGE_BASE '${requested_base}' does not resolve to a commit." >&2
    exit 2
fi

if [[ "$base_mode" == "direct" ]]; then
    # Push events use the before SHA directly. A force-pushed before SHA can
    # be non-ancestral, and a merge base would widen the patch to older code.
    diff_base="$base"
else
    if ! merge_base="$(git merge-base "$base" HEAD 2>/dev/null)"; then
        echo "maprange: cannot compute a merge base between MAPRANGE_BASE '${base}' and HEAD." >&2
        exit 2
    fi
    if [[ -z "$merge_base" ]]; then
        echo "maprange: empty merge base between MAPRANGE_BASE '${base}' and HEAD." >&2
        exit 2
    fi
    diff_base="$merge_base"
fi

patch_dir="$(dirname "$patch_path")"
mkdir -p "$patch_dir"

# mv treats a directory destination as a request to move the temporary patch
# inside it, leaving the requested path uncreated while reporting success.
if [[ -d "$patch_path" ]]; then
    echo "maprange: patch path must not name a directory." >&2
    exit 2
fi

# Write both temporary files in the destination directory so the final mv is
# atomic. A failure leaves any pre-existing patch untouched.
tmp_patch=""
untracked_list=""
cleanup() {
    if [[ -n "$tmp_patch" ]]; then
        rm -f "$tmp_patch"
    fi
    if [[ -n "$untracked_list" ]]; then
        rm -f "$untracked_list"
    fi
}
trap cleanup EXIT

tmp_patch="$(mktemp "${patch_dir%/}/.maprange-patch.XXXXXX")"
untracked_list="$(mktemp "${patch_dir%/}/.maprange-untracked.XXXXXX")"

if ! git ls-files -s -z -- '*.go' > "$untracked_list"; then
    echo "maprange: failed to list tracked Go files." >&2
    exit 1
fi
while IFS= read -r -d '' entry; do
    mode="${entry%% *}"
    path="${entry#*$'\t'}"
    if [[ "$mode" == "120000" || -L "$path" ]]; then
        echo "maprange: tracked Go symlink '${path}' is not supported; replace it with a regular file." >&2
        exit 2
    fi
done < "$untracked_list"

if ! git diff --no-ext-diff --no-textconv --no-color --text --no-renames --unified=0 --src-prefix=a/ --dst-prefix=b/ "$diff_base" -- '*.go' > "$tmp_patch"; then
    echo "maprange: failed to diff tracked files against '${diff_base}'." >&2
    exit 1
fi

if ! git ls-files --others --exclude-standard -z -- '*.go' > "$untracked_list"; then
    echo "maprange: failed to list untracked Go files." >&2
    exit 1
fi

while IFS= read -r -d '' file; do
    if [[ -L "$file" ]]; then
        echo "maprange: untracked Go symlink '${file}' is not supported; replace it with a regular file." >&2
        exit 2
    fi
    status=0
    git diff --no-ext-diff --no-textconv --no-color --text --unified=0 --src-prefix=a/ --dst-prefix=b/ --no-index -- /dev/null "$file" >> "$tmp_patch" || status=$?
    if [[ $status -ne 0 && $status -ne 1 ]]; then
        echo "maprange: git diff --no-index failed for '${file}' (status ${status})." >&2
        exit "$status"
    fi
done < "$untracked_list"

if ! mv -f -- "$tmp_patch" "$patch_path"; then
    echo "maprange: failed to move the completed patch into place." >&2
    exit 1
fi
tmp_patch=""