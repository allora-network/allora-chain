package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var hunkHeaderPattern = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@(?: .*)?$`)

type lineRange struct {
	start int
	end   int
}

type fileState struct {
	currentFile        string
	oldHeaderSeen      bool
	destinationSeen    bool
	destinationDeleted bool
}

type hunkHeader struct {
	oldCount int
	newStart int
	newCount int
}

type patchParser struct {
	added          map[string][]lineRange
	file           fileState
	sawDiffSection bool
}

// loadAddedLines parses the configured patch once per analyzer instance. An
// empty patch path leaves every line in scope.
func (s *analyzerState) loadAddedLines() (map[string][]lineRange, error) {
	if s.patchPath == "" {
		return map[string][]lineRange{}, nil
	}

	s.once.Do(func() {
		contents, err := os.ReadFile(s.patchPath)
		if err != nil {
			s.err = fmt.Errorf("read patch %q: %w", s.patchPath, err)
			return
		}

		s.added, s.err = parseAddedLines(string(contents))
		if s.err != nil {
			s.err = fmt.Errorf("parse patch %q: %w", s.patchPath, s.err)
		}
	})

	return s.added, s.err
}

// parseAddedLines walks a unified diff in two stages: file metadata lines and
// complete hunks. Only `+` lines inside a hunk body count as added; context
// lines advance the new-file line without being recorded.
func parseAddedLines(patch string) (map[string][]lineRange, error) {
	if strings.TrimSpace(patch) == "" {
		return map[string][]lineRange{}, nil
	}

	parser := new(patchParser)
	parser.added = make(map[string][]lineRange)
	lines := strings.Split(patch, "\n")

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		lineNumber := i + 1

		if strings.HasPrefix(line, "@@") {
			parser.sawDiffSection = true
			header, err := parseHunkHeader(line, lineNumber)
			if err != nil {
				return nil, err
			}
			if !parser.file.destinationSeen {
				return nil, fmt.Errorf("line %d: hunk header appears before a +++ destination header", lineNumber)
			}
			if parser.file.destinationDeleted && header.newCount > 0 {
				return nil, fmt.Errorf("line %d: deleted destination cannot have a new-line count", lineNumber)
			}

			ranges, nextLine, err := parseHunkBody(lines, i+1, header, parser.file)
			if err != nil {
				return nil, err
			}
			parser.addRanges(ranges)
			i = nextLine - 1
			continue
		}

		if err := parser.parseMetadataLine(line, lineNumber); err != nil {
			return nil, err
		}
	}

	if !parser.sawDiffSection {
		return nil, fmt.Errorf("no recognized diff section found")
	}

	return parser.added, nil
}

// parseMetadataLine handles file-level unified-diff metadata. Hunk headers are
// consumed by parseAddedLines before this is called. Unknown or out-of-place
// content is rejected so malformed patches fail closed.
func (p *patchParser) parseMetadataLine(line string, lineNumber int) error {
	line = strings.TrimSuffix(line, "\r")
	if line == "" {
		return nil
	}

	switch {
	case strings.HasPrefix(line, "diff --git "):
		// A new file section starts here. The following --- and +++ headers
		// supply the source and destination state.
		p.file = fileState{} //nolint:exhaustruct // Zero value resets per-file state.
		p.sawDiffSection = true
	case strings.HasPrefix(line, "--- "):
		// The old-file header starts a new file section. The matching +++
		// header must supply the destination before any hunk.
		p.file = fileState{} //nolint:exhaustruct // Zero value resets per-file state.
		p.file.oldHeaderSeen = true
		p.sawDiffSection = true
	case strings.HasPrefix(line, "+++ "):
		if !p.file.oldHeaderSeen {
			return fmt.Errorf("line %d: destination header appears before a --- old-file header", lineNumber)
		}

		// Git separates the path from optional timestamp metadata with a
		// tab. Do not trim other whitespace: spaces are valid in paths.
		path := parseDiffPath(strings.TrimPrefix(line, "+++ "))
		p.file.oldHeaderSeen = false
		p.file.destinationSeen = true
		p.sawDiffSection = true
		if path == "/dev/null" {
			p.file.currentFile = ""
			p.file.destinationDeleted = true
			return nil
		}
		if unquoted, err := strconv.Unquote(path); err == nil {
			path = unquoted
		}
		p.file.currentFile = pathKey(strings.TrimPrefix(path, "b/"))
		p.file.destinationDeleted = false
	case p.file.destinationSeen && p.file.destinationDeleted && strings.HasPrefix(line, "+"):
		return fmt.Errorf("line %d: deleted destination cannot have added lines", lineNumber)
	case strings.HasPrefix(line, `\ No newline at end of file`):
		return nil
	case strings.HasPrefix(line, "Binary files ") && strings.HasSuffix(line, " differ"):
		p.sawDiffSection = true
		return nil
	case isGitMetadataLine(line):
		return nil
	case strings.HasPrefix(line, "+"),
		strings.HasPrefix(line, "-"),
		strings.HasPrefix(line, " "),
		strings.HasPrefix(line, `\`):
		return fmt.Errorf("line %d: unexpected diff content outside a hunk: %q", lineNumber, line)
	default:
		return fmt.Errorf("line %d: unrecognized patch content %q", lineNumber, line)
	}

	return nil
}

// isGitMetadataLine reports whether line is standard git file-level metadata
// that does not affect the added-line ranges.
func isGitMetadataLine(line string) bool {
	switch {
	case strings.HasPrefix(line, "index "),
		strings.HasPrefix(line, "old mode "),
		strings.HasPrefix(line, "new mode "),
		strings.HasPrefix(line, "new file mode "),
		strings.HasPrefix(line, "deleted file mode "),
		strings.HasPrefix(line, "similarity index "),
		strings.HasPrefix(line, "dissimilarity index "),
		strings.HasPrefix(line, "rename from "),
		strings.HasPrefix(line, "rename to "),
		strings.HasPrefix(line, "copy from "),
		strings.HasPrefix(line, "copy to "):
		return true
	}
	return false
}

// parseDiffPath strips the tab-delimited timestamp metadata git can append to
// file header paths.
func parseDiffPath(path string) string {
	path = strings.TrimSuffix(path, "\r")
	if tab := strings.IndexByte(path, '\t'); tab >= 0 {
		path = path[:tab]
	}
	return path
}

func parseHunkHeader(line string, lineNumber int) (hunkHeader, error) {
	matches := hunkHeaderPattern.FindStringSubmatch(line)
	if matches == nil {
		return hunkHeader{oldCount: 0, newStart: 0, newCount: 0}, fmt.Errorf("line %d: malformed or unsupported hunk header %q", lineNumber, line)
	}

	if _, err := strconv.Atoi(matches[1]); err != nil {
		return hunkHeader{oldCount: 0, newStart: 0, newCount: 0}, fmt.Errorf("line %d: invalid old start in hunk header %q: %w", lineNumber, line, err)
	}

	newStart, err := strconv.Atoi(matches[3])
	if err != nil {
		return hunkHeader{oldCount: 0, newStart: 0, newCount: 0}, fmt.Errorf("line %d: invalid new start in hunk header %q: %w", lineNumber, line, err)
	}

	oldCount, err := parseHunkCount(matches[2])
	if err != nil {
		return hunkHeader{oldCount: 0, newStart: 0, newCount: 0}, fmt.Errorf("line %d: invalid old count in hunk header %q: %w", lineNumber, line, err)
	}

	newCount, err := parseHunkCount(matches[4])
	if err != nil {
		return hunkHeader{oldCount: 0, newStart: 0, newCount: 0}, fmt.Errorf("line %d: invalid new count in hunk header %q: %w", lineNumber, line, err)
	}

	return hunkHeader{oldCount: oldCount, newStart: newStart, newCount: newCount}, nil
}

// parseHunkBody consumes one complete hunk starting at lines[start]. It owns
// the old/new counters and returns the added new-file intervals plus the index
// of the first line after the hunk.
func parseHunkBody(lines []string, start int, header hunkHeader, file fileState) ([]lineRange, int, error) {
	var added []lineRange
	oldRemaining := header.oldCount
	newRemaining := header.newCount
	newLine := header.newStart

	for i := start; i < len(lines); i++ {
		if oldRemaining == 0 && newRemaining == 0 {
			return added, i, nil
		}

		line := lines[i]
		lineNumber := i + 1

		if strings.HasPrefix(line, `\`) {
			// "\ No newline at end of file" markers do not consume lines
			// from either side of the diff.
			continue
		}

		if line == "" {
			// Be liberal about blank context lines that lost their leading
			// space, but only when both sides have room.
			if oldRemaining > 0 && newRemaining > 0 {
				oldRemaining--
				newRemaining--
				newLine++
				continue
			}
			return nil, 0, fmt.Errorf("line %d: unexpected empty line in hunk for %q", lineNumber, file.currentFile)
		}

		switch line[0] {
		case '+':
			if file.destinationDeleted {
				return nil, 0, fmt.Errorf("line %d: deleted destination cannot have added lines", lineNumber)
			}
			if newRemaining == 0 {
				return nil, 0, fmt.Errorf("line %d: too many added lines in hunk for %q", lineNumber, file.currentFile)
			}
			added = appendAddedLine(added, newLine)
			newLine++
			newRemaining--
		case '-':
			if oldRemaining == 0 {
				return nil, 0, fmt.Errorf("line %d: too many removed lines in hunk for %q", lineNumber, file.currentFile)
			}
			oldRemaining--
		case ' ':
			if file.destinationDeleted {
				return nil, 0, fmt.Errorf("line %d: deleted destination cannot have context lines", lineNumber)
			}
			if oldRemaining == 0 || newRemaining == 0 {
				return nil, 0, fmt.Errorf("line %d: too many context lines in hunk for %q", lineNumber, file.currentFile)
			}
			oldRemaining--
			newRemaining--
			newLine++
		default:
			return nil, 0, fmt.Errorf("line %d: malformed hunk line %q", lineNumber, line)
		}
	}

	if oldRemaining != 0 || newRemaining != 0 {
		return nil, 0, fmt.Errorf("patch ended with an incomplete hunk for %q", file.currentFile)
	}

	return added, len(lines), nil
}

func (p *patchParser) addRanges(ranges []lineRange) {
	if p.file.currentFile == "" {
		return
	}

	for _, r := range ranges {
		p.added[p.file.currentFile] = appendAddedRange(p.added[p.file.currentFile], r)
	}
}

func parseHunkCount(text string) (int, error) {
	if text == "" {
		return 1, nil
	}
	return strconv.Atoi(text)
}

// appendAddedLine coalesces only truly consecutive new-file line numbers.
func appendAddedLine(ranges []lineRange, line int) []lineRange {
	return appendAddedRange(ranges, lineRange{start: line, end: line})
}

func appendAddedRange(ranges []lineRange, r lineRange) []lineRange {
	if len(ranges) > 0 {
		last := &ranges[len(ranges)-1]
		if last.end+1 == r.start {
			last.end = r.end
			return ranges
		}
	}

	return append(ranges, r)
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
