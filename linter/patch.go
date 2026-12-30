package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

var hunkHeaderPattern = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@(?: .*)?$`)

type lineRange struct {
	start int
	end   int
}

type patchParseResult struct {
	once  sync.Once
	added map[string][]lineRange
	err   error
}

// patchParseCache keeps a patch from being read and parsed once per package.
// The analyzer runs the same patch for every package, so cache both successful
// parses and failures for the life of the process.
var patchParseCache sync.Map

// loadAddedLines parses a unified diff into the line ranges each file added.
// When no patch is configured it returns an empty map, meaning every line is
// in scope. Results and errors are cached by path.
func loadAddedLines(path string) (map[string][]lineRange, error) {
	if path == "" {
		return map[string][]lineRange{}, nil
	}

	cached, _ := patchParseCache.LoadOrStore(path, new(patchParseResult))
	result, ok := cached.(*patchParseResult)
	if !ok {
		return nil, fmt.Errorf("unexpected patch cache entry type %T", cached)
	}

	result.once.Do(func() {
		contents, err := os.ReadFile(path)
		if err != nil {
			result.err = fmt.Errorf("read patch %q: %w", path, err)
			return
		}

		result.added, result.err = parseAddedLines(string(contents))
		if result.err != nil {
			result.err = fmt.Errorf("parse patch %q: %w", path, result.err)
		}
	})

	return result.added, result.err
}

// parseAddedLines walks a unified diff as a state machine. Hunk headers are
// only recognized outside hunk bodies, and only `+` lines inside a hunk body
// count as added; context lines advance the new-file line without being
// recorded.
func parseAddedLines(patch string) (map[string][]lineRange, error) {
	added := make(map[string][]lineRange)

	var (
		currentFile        string
		destinationSeen    bool
		destinationDeleted bool
		inHunk             bool
		oldRemaining       int
		newRemaining       int
		newLine            int
	)

	for lineIndex, line := range strings.Split(patch, "\n") {
		lineNumber := lineIndex + 1

		if inHunk && oldRemaining == 0 && newRemaining == 0 {
			inHunk = false
		}

		if inHunk {
			if strings.HasPrefix(line, `\`) {
				// "\ No newline at end of file" markers do not consume
				// lines from either side of the diff.
				continue
			}

			if line == "" {
				// Be liberal about blank context lines that lost their
				// leading space, but only when both sides have room.
				if oldRemaining > 0 && newRemaining > 0 {
					oldRemaining--
					newRemaining--
					newLine++
					continue
				}
				return nil, fmt.Errorf("line %d: unexpected empty line in hunk for %q", lineNumber, currentFile)
			}

			switch line[0] {
			case '+':
				if destinationDeleted {
					return nil, fmt.Errorf("line %d: deleted destination cannot have added lines", lineNumber)
				}
				if newRemaining == 0 {
					return nil, fmt.Errorf("line %d: too many added lines in hunk for %q", lineNumber, currentFile)
				}
				if currentFile != "" {
					added[currentFile] = appendAddedLine(added[currentFile], newLine)
				}
				newLine++
				newRemaining--
			case '-':
				if oldRemaining == 0 {
					return nil, fmt.Errorf("line %d: too many removed lines in hunk for %q", lineNumber, currentFile)
				}
				oldRemaining--
			case ' ':
				if destinationDeleted {
					return nil, fmt.Errorf("line %d: deleted destination cannot have context lines", lineNumber)
				}
				if oldRemaining == 0 || newRemaining == 0 {
					return nil, fmt.Errorf("line %d: too many context lines in hunk for %q", lineNumber, currentFile)
				}
				oldRemaining--
				newRemaining--
				newLine++
			default:
				return nil, fmt.Errorf("line %d: malformed hunk line %q", lineNumber, line)
			}
			continue
		}

		switch {
		case strings.HasPrefix(line, "diff --git "):
			// A new file section starts here. The following +++ header
			// supplies the destination state; resetting avoids attributing
			// a hunk to the previous file if metadata is missing.
			currentFile = ""
			destinationSeen = false
			destinationDeleted = false
		case strings.HasPrefix(line, "--- "):
			// The old-file header starts a new file section. The matching
			// +++ header must supply the destination before any hunk.
			currentFile = ""
			destinationSeen = false
			destinationDeleted = false
		case strings.HasPrefix(line, "+++ "):
			// Git separates the path from optional timestamp metadata with
			// a tab. Do not trim other whitespace: spaces are valid in paths.
			path := strings.TrimPrefix(line, "+++ ")
			path = strings.TrimSuffix(path, "\r")
			path = strings.TrimSuffix(path, "\t")
			destinationSeen = true
			if path == "/dev/null" {
				currentFile = ""
				destinationDeleted = true
				continue
			}
			if unquoted, err := strconv.Unquote(path); err == nil {
				path = unquoted
			}
			currentFile = pathKey(strings.TrimPrefix(path, "b/"))
			destinationDeleted = false
		case destinationSeen && destinationDeleted && strings.HasPrefix(line, "+"):
			return nil, fmt.Errorf("line %d: deleted destination cannot have added lines", lineNumber)
		case strings.HasPrefix(line, "@@"):
			matches := hunkHeaderPattern.FindStringSubmatch(line)
			if matches == nil {
				return nil, fmt.Errorf("line %d: malformed or unsupported hunk header %q", lineNumber, line)
			}
			if !destinationSeen {
				return nil, fmt.Errorf("line %d: hunk header appears before a +++ destination header", lineNumber)
			}

			if _, err := strconv.Atoi(matches[1]); err != nil {
				return nil, fmt.Errorf("line %d: invalid old start in hunk header %q: %w", lineNumber, line, err)
			}

			newStart, err := strconv.Atoi(matches[3])
			if err != nil {
				return nil, fmt.Errorf("line %d: invalid new start in hunk header %q: %w", lineNumber, line, err)
			}

			oldCount, err := parseHunkCount(matches[2])
			if err != nil {
				return nil, fmt.Errorf("line %d: invalid old count in hunk header %q: %w", lineNumber, line, err)
			}

			newCount, err := parseHunkCount(matches[4])
			if err != nil {
				return nil, fmt.Errorf("line %d: invalid new count in hunk header %q: %w", lineNumber, line, err)
			}

			if destinationDeleted && newCount > 0 {
				return nil, fmt.Errorf("line %d: deleted destination cannot have a new-line count", lineNumber)
			}

			oldRemaining = oldCount
			newRemaining = newCount
			newLine = newStart
			inHunk = true
		}
	}

	if inHunk && (oldRemaining != 0 || newRemaining != 0) {
		return nil, fmt.Errorf("patch ended with an incomplete hunk for %q", currentFile)
	}

	return added, nil
}

func parseHunkCount(text string) (int, error) {
	if text == "" {
		return 1, nil
	}
	return strconv.Atoi(text)
}

// appendAddedLine coalesces only truly consecutive new-file line numbers.
func appendAddedLine(ranges []lineRange, line int) []lineRange {
	if len(ranges) > 0 {
		last := &ranges[len(ranges)-1]
		if last.end+1 == line {
			last.end = line
			return ranges
		}
	}

	return append(ranges, lineRange{start: line, end: line})
}

func isAddedLine(added map[string][]lineRange, filename string, line int) bool {
	for _, r := range added[pathKey(filename)] {
		if line >= r.start && line <= r.end {
			return true
		}
	}
	return false
}

// pathKey makes analyzer filenames and diff paths comparable regardless of
// whether either one is absolute or relative to the working directory.
func pathKey(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return filepath.Clean(path)
	}

	cwd, err := os.Getwd()
	if err != nil {
		return filepath.Clean(abs)
	}

	rel, err := filepath.Rel(cwd, abs)
	if err != nil {
		return filepath.Clean(abs)
	}

	return filepath.Clean(rel)
}
