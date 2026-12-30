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

const (
	emptyBlobSHA1       = "e69de29bb2d1d6434b8b29ae775ad8c2e48c5391"
	emptyBlobSHA256     = "473a0f4c3be8a93681a267e3b1e9a7dcda1185436fe141f7749120a303721813b4"
	minBlobAbbreviation = 4
)

type lineRange struct {
	start int
	end   int
}

type sectionPhase int

const (
	sectionNone sectionPhase = iota
	sectionMetadataPending
	sectionMetadataOnly
	sectionOldHeaderSeen
	sectionDestinationSeen
	sectionHunkComplete
)

type pendingMetadata int

const (
	pendingNone       pendingMetadata = 0
	pendingOldMode    pendingMetadata = 1 << 0
	pendingRenameFrom pendingMetadata = 1 << 1
	pendingCopyFrom   pendingMetadata = 1 << 2
)

type metadataKind int

const (
	metadataNone metadataKind = iota
	metadataIndex
	metadataOldMode
	metadataNewMode
	metadataNewFileMode
	metadataDeletedFileMode
	metadataSimilarityIndex
	metadataDissimilarityIndex
	metadataRenameFrom
	metadataRenameTo
	metadataCopyFrom
	metadataCopyTo
)

type fileState struct {
	currentFile        string
	phase              sectionPhase
	destinationDeleted bool
	pending            pendingMetadata
	newFile            bool
	destinationBlob    string
	contentSeen        bool
}

type hunkHeader struct {
	oldCount int
	newStart int
	newCount int
}

type patchParser struct {
	added map[string][]lineRange
	paths *pathNormalizer
	file  fileState
}

// initialize loads the patch ranges and path root once per analyzer instance.
// An empty patch path leaves every line in scope.
func (s *analyzerState) initialize() {
	s.once.Do(func() {
		if s.patchPath == "" {
			s.added = map[string][]lineRange{}
			return
		}

		s.paths, s.err = newPathNormalizer()
		if s.err != nil {
			return
		}

		contents, err := os.ReadFile(s.patchPath)
		if err != nil {
			s.err = fmt.Errorf("read patch %q: %w", s.patchPath, err)
			return
		}

		s.added, s.err = parseAddedLinesWithPaths(s.paths, string(contents))
		if s.err != nil {
			s.err = fmt.Errorf("parse patch %q: %w", s.patchPath, s.err)
		}
	})
}

// parseAddedLinesWithPaths walks a unified diff in two stages: file metadata
// lines and complete hunks. Only `+` lines inside a hunk body count as added;
// context lines advance the new-file line without being recorded.
//
// The caller supplies one captured path root, so patch paths and analyzer
// filenames share a normalization base.
func parseAddedLinesWithPaths(paths *pathNormalizer, patch string) (map[string][]lineRange, error) {
	if strings.TrimSpace(patch) == "" {
		return map[string][]lineRange{}, nil
	}

	parser := new(patchParser)
	parser.added = make(map[string][]lineRange)
	parser.paths = paths
	lines := strings.Split(patch, "\n")

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		lineNumber := i + 1

		if strings.HasPrefix(line, "@@") {
			header, err := parseHunkHeader(line, lineNumber)
			if err != nil {
				return nil, err
			}
			if !parser.file.hasDestination() {
				return nil, fmt.Errorf("line %d: hunk header appears before a +++ destination header", lineNumber)
			}
			if parser.file.destinationDeleted && header.newCount > 0 {
				return nil, fmt.Errorf("line %d: deleted destination cannot have a new-line count", lineNumber)
			}

			ranges, nextLine, err := parseHunkBody(lines, i+1, header, parser.file)
			if err != nil {
				return nil, err
			}
			parser.file.phase = sectionHunkComplete
			parser.file.contentSeen = true
			parser.addRanges(ranges)
			i = nextLine - 1
			continue
		}

		if err := parser.parseMetadataLine(line, lineNumber); err != nil {
			return nil, err
		}
	}

	if parser.file.phase == sectionNone {
		return nil, fmt.Errorf("no recognized diff section found")
	}
	if err := parser.file.validateComplete(); err != nil {
		return nil, fmt.Errorf("patch ended with an incomplete file section: %w", err)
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

	metadata := classifyMetadata(line)
	switch {
	case strings.HasPrefix(line, "diff --git "):
		// A new file section starts here. The following --- and +++ headers
		// supply the source and destination state. A section that ends after
		// its header (or only metadata that does not describe a complete
		// change) is truncated, not an empty diff.
		if p.file.phase != sectionNone {
			if err := p.file.validateComplete(); err != nil {
				return fmt.Errorf("line %d: previous diff section is incomplete: %w", lineNumber, err)
			}
		}
		p.file = fileState{phase: sectionMetadataPending} //nolint:exhaustruct // Zero value resets per-file state.
	case strings.HasPrefix(line, "--- "):
		// A second textual header before the previous section reaches a
		// destination/hunk means the previous section was truncated.
		if p.file.phase == sectionOldHeaderSeen || p.file.phase == sectionDestinationSeen {
			return fmt.Errorf("line %d: previous diff section is incomplete", lineNumber)
		}
		if (p.file.phase == sectionMetadataPending || p.file.phase == sectionMetadataOnly) &&
			p.file.pending != pendingNone {
			return fmt.Errorf("line %d: textual header follows an unfinished metadata pair", lineNumber)
		}
		if p.file.phase == sectionMetadataOnly {
			// "--- /dev/null" continues a new-file section; any other old path
			// starts a new section, so the previous one must be complete.
			oldPath := parseDiffPath(strings.TrimPrefix(line, "--- "))
			if oldPath != "/dev/null" {
				if err := p.file.validateComplete(); err != nil {
					return fmt.Errorf("line %d: previous diff section is incomplete: %w", lineNumber, err)
				}
			}
		}
		// The old-file header starts a new file section. The matching +++
		// header must supply the destination before any hunk.
		p.file = fileState{phase: sectionOldHeaderSeen} //nolint:exhaustruct // Zero value resets per-file state.
	case strings.HasPrefix(line, "+++ "):
		if p.file.phase != sectionOldHeaderSeen {
			return fmt.Errorf("line %d: destination header appears before a --- old-file header", lineNumber)
		}

		// Git separates the path from optional timestamp metadata with a
		// tab. Do not trim other whitespace: spaces are valid in paths.
		path := parseDiffPath(strings.TrimPrefix(line, "+++ "))
		p.file.phase = sectionDestinationSeen
		if path == "/dev/null" {
			p.file.currentFile = ""
			p.file.destinationDeleted = true
			return nil
		}
		if unquoted, err := strconv.Unquote(path); err == nil {
			path = unquoted
		}
		p.file.currentFile = p.paths.key(strings.TrimPrefix(path, "b/"))
		p.file.destinationDeleted = false
	case p.file.hasDestination() && p.file.destinationDeleted && strings.HasPrefix(line, "+"):
		return fmt.Errorf("line %d: deleted destination cannot have added lines", lineNumber)
	case line == `\ No newline at end of file`:
		return nil
	case strings.HasPrefix(line, "Binary files ") && strings.HasSuffix(line, " differ"):
		switch p.file.phase {
		case sectionNone, sectionMetadataPending, sectionMetadataOnly:
			if p.file.pending != pendingNone {
				return fmt.Errorf("line %d: binary marker follows an unfinished metadata pair", lineNumber)
			}
			p.file.phase = sectionMetadataOnly
			p.file.contentSeen = true
			return nil
		default:
			return fmt.Errorf("line %d: binary marker is not allowed after textual headers", lineNumber)
		}
	case metadata != metadataNone:
		if err := p.file.applyMetadata(metadata, line); err != nil {
			return fmt.Errorf("line %d: %w", lineNumber, err)
		}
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

// hasDestination reports whether the section has a destination header,
// including after it has consumed a hunk.
func (f fileState) hasDestination() bool {
	return f.phase == sectionDestinationSeen || f.phase == sectionHunkComplete
}

// validateComplete reports whether the current file section has everything a
// valid diff needs: a consumed hunk for a textual section, or a complete
// metadata-only change (mode, rename, copy, empty file, or binary). A pending
// metadata pair makes the section incomplete even if another pair completed.
//
// A metadata-only new-file section is complete only when its destination blob
// is the empty blob. Without that proof, a section that stops after
// "new file mode" and a nonempty index line is a truncated nonempty file, not
// an empty-file creation.
func (f fileState) validateComplete() error {
	if f.pending != pendingNone {
		return fmt.Errorf("unfinished metadata pair")
	}

	switch f.phase {
	case sectionHunkComplete:
		return nil
	case sectionMetadataOnly:
		if !f.newFile || f.contentSeen {
			return nil
		}
		if f.destinationBlob == "" {
			return fmt.Errorf("new file section has no content and no index destination blob")
		}
		if !isEmptyBlob(f.destinationBlob) {
			return fmt.Errorf("new file section has no content but destination blob %q is not the empty blob", f.destinationBlob)
		}
		return nil
	default:
		return fmt.Errorf("missing file content")
	}
}

// isEmptyBlob reports whether hash is a Git abbreviation of the empty blob.
// Both SHA-1 and SHA-256 repositories use the same minimum abbreviation length
// as Git, four hexadecimal characters.
func isEmptyBlob(hash string) bool {
	hash = strings.ToLower(hash)
	if len(hash) < minBlobAbbreviation || len(hash) > len(emptyBlobSHA256) {
		return false
	}
	if !isHex(hash) {
		return false
	}

	return strings.HasPrefix(emptyBlobSHA1, hash) || strings.HasPrefix(emptyBlobSHA256, hash)
}

// classifyMetadata recognizes git's file-level metadata lines. Classifying once
// keeps the recognized line set in a single place.
func classifyMetadata(line string) metadataKind {
	switch {
	case strings.HasPrefix(line, "index "):
		return metadataIndex
	case strings.HasPrefix(line, "old mode "):
		return metadataOldMode
	case strings.HasPrefix(line, "new mode "):
		return metadataNewMode
	case strings.HasPrefix(line, "new file mode "):
		return metadataNewFileMode
	case strings.HasPrefix(line, "deleted file mode "):
		return metadataDeletedFileMode
	case strings.HasPrefix(line, "similarity index "):
		return metadataSimilarityIndex
	case strings.HasPrefix(line, "dissimilarity index "):
		return metadataDissimilarityIndex
	case strings.HasPrefix(line, "rename from "):
		return metadataRenameFrom
	case strings.HasPrefix(line, "rename to "):
		return metadataRenameTo
	case strings.HasPrefix(line, "copy from "):
		return metadataCopyFrom
	case strings.HasPrefix(line, "copy to "):
		return metadataCopyTo
	default:
		return metadataNone
	}
}

// applyMetadata validates one metadata line and updates the pending-pair
// state. Metadata is only meaningful in a metadata-only section; once textual
// headers start, any metadata line is a malformed patch.
func (f *fileState) applyMetadata(kind metadataKind, line string) error {
	switch f.phase {
	case sectionNone:
		return fmt.Errorf("metadata line appears outside a diff section")
	case sectionMetadataPending, sectionMetadataOnly:
		// Metadata is allowed here.
	default:
		return fmt.Errorf("metadata line is not allowed after textual headers")
	}

	switch kind {
	case metadataIndex:
		if f.destinationBlob != "" {
			return fmt.Errorf("duplicate index metadata")
		}
		destination, err := parseIndexDestination(line)
		if err != nil {
			return err
		}
		f.destinationBlob = destination
		return nil
	case metadataSimilarityIndex, metadataDissimilarityIndex:
		return nil
	case metadataOldMode:
		if f.pending&pendingOldMode != 0 {
			return fmt.Errorf("duplicate old mode metadata")
		}
		f.pending |= pendingOldMode
		f.phase = sectionMetadataPending
	case metadataNewMode:
		if f.pending&pendingOldMode == 0 {
			return fmt.Errorf("new mode metadata appears without old mode")
		}
		f.pending &^= pendingOldMode
		f.updateMetadataPhase()
	case metadataNewFileMode, metadataDeletedFileMode:
		if f.pending != pendingNone || f.phase == sectionMetadataOnly {
			return fmt.Errorf("file mode metadata appears out of order")
		}
		if kind == metadataNewFileMode {
			f.newFile = true
		}
		f.phase = sectionMetadataOnly
	case metadataRenameFrom:
		if f.pending&pendingRenameFrom != 0 {
			return fmt.Errorf("duplicate rename-from metadata")
		}
		f.pending |= pendingRenameFrom
		f.phase = sectionMetadataPending
	case metadataRenameTo:
		if f.pending&pendingRenameFrom == 0 {
			return fmt.Errorf("rename-to metadata appears without rename-from")
		}
		f.pending &^= pendingRenameFrom
		f.updateMetadataPhase()
	case metadataCopyFrom:
		if f.pending&pendingCopyFrom != 0 {
			return fmt.Errorf("duplicate copy-from metadata")
		}
		f.pending |= pendingCopyFrom
		f.phase = sectionMetadataPending
	case metadataCopyTo:
		if f.pending&pendingCopyFrom == 0 {
			return fmt.Errorf("copy-to metadata appears without copy-from")
		}
		f.pending &^= pendingCopyFrom
		f.updateMetadataPhase()
	default:
		return fmt.Errorf("unrecognized metadata")
	}

	return nil
}

// updateMetadataPhase promotes a metadata-only section to complete only when
// every started mode/rename/copy pair has been closed.
func (f *fileState) updateMetadataPhase() {
	if f.pending == pendingNone {
		f.phase = sectionMetadataOnly
		return
	}

	f.phase = sectionMetadataPending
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

// parseIndexDestination extracts the destination blob from an index metadata
// line. Both blob IDs must be Git-style hexadecimal object names; anything else
// is malformed and fails closed.
func parseIndexDestination(line string) (string, error) {
	rest := strings.TrimPrefix(line, "index ")
	if space := strings.IndexByte(rest, ' '); space >= 0 {
		rest = rest[:space]
	}

	oldBlob, newBlob, found := strings.Cut(rest, "..")
	if !found || !isBlobID(oldBlob) || !isBlobID(newBlob) {
		return "", fmt.Errorf("malformed index metadata %q", line)
	}

	return newBlob, nil
}

func isBlobID(text string) bool {
	return len(text) >= minBlobAbbreviation && len(text) <= len(emptyBlobSHA256) && isHex(text)
}

func isHex(text string) bool {
	for _, char := range text {
		switch {
		case char >= '0' && char <= '9':
		case char >= 'a' && char <= 'f':
		case char >= 'A' && char <= 'F':
		default:
			return false
		}
	}

	return text != ""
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

		line := strings.TrimSuffix(lines[i], "\r")
		lineNumber := i + 1

		if line == `\ No newline at end of file` {
			// The exact no-newline marker does not consume lines from either
			// side of the diff.
			continue
		}

		if line == "" {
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

func isAddedLine(paths *pathNormalizer, added map[string][]lineRange, filename string, line int) bool {
	for _, r := range added[paths.key(filename)] {
		if line >= r.start && line <= r.end {
			return true
		}
	}
	return false
}

// pathNormalizer resolves patch paths and analyzer filenames against one
// captured working directory. Keeping both sides as cleaned absolute paths
// avoids an absolute/relative round-trip changing the match.
type pathNormalizer struct {
	root string
}

func newPathNormalizer() (*pathNormalizer, error) {
	root, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("get working directory for patch paths: %w", err)
	}

	return &pathNormalizer{root: filepath.Clean(root)}, nil
}

func (p *pathNormalizer) key(path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}

	return filepath.Join(p.root, path)
}
