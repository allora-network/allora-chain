package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var hunkHeaderPattern = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,(\d+))? @@`)

type lineRange struct {
	start int
	end   int
}

// loadAddedLines parses a unified diff into the line ranges each file added.
// When no patch is configured it returns an empty map, meaning every line is
// in scope.
func loadAddedLines(path string) (map[string][]lineRange, error) {
	if path == "" {
		return map[string][]lineRange{}, nil
	}

	contents, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return parseAddedLines(string(contents)), nil
}

func parseAddedLines(patch string) map[string][]lineRange {
	added := make(map[string][]lineRange)
	var currentFile string

	for _, line := range strings.Split(patch, "\n") {
		switch {
		case strings.HasPrefix(line, "+++ "):
			path := strings.TrimSpace(strings.TrimPrefix(line, "+++ "))
			if path == "/dev/null" {
				currentFile = ""
				continue
			}
			if unquoted, err := strconv.Unquote(path); err == nil {
				path = unquoted
			}
			currentFile = pathKey(strings.TrimPrefix(path, "b/"))
		case strings.HasPrefix(line, "@@ "):
			if currentFile == "" {
				continue
			}

			matches := hunkHeaderPattern.FindStringSubmatch(line)
			if matches == nil {
				continue
			}

			start, err := strconv.Atoi(matches[1])
			if err != nil {
				continue
			}

			count := 1
			if matches[2] != "" {
				count, err = strconv.Atoi(matches[2])
				if err != nil {
					continue
				}
			}
			if count == 0 {
				continue
			}

			added[currentFile] = append(added[currentFile], lineRange{start: start, end: start + count - 1})
		}
	}

	return added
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
