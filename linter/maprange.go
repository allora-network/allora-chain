package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/types"
	"strings"
	"sync"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/singlechecker"
)

const ignoreDirective = "maprange:ignore"

var Analyzer = newAnalyzer()

var AnalyzerPlugin = map[string]*analysis.Analyzer{
	"maprange": Analyzer,
}

type analyzerState struct {
	patchPath string
	once      sync.Once
	added     map[string][]lineRange
	err       error
}

func newAnalyzer() *analysis.Analyzer {
	state := new(analyzerState)
	analyzer := &analysis.Analyzer{
		Name:             "maprange",
		Doc:              "check for range loops over maps",
		Run:              state.run,
		URL:              "",
		Flags:            flag.FlagSet{Usage: nil},
		RunDespiteErrors: false,
		Requires:         nil,
		ResultType:       nil,
		FactTypes:        nil,
	}
	analyzer.Flags.StringVar(&state.patchPath, "patch", "", "path to a unified diff; only map ranges on added lines are reported")
	return analyzer
}

// New implements golangci-lint's plugin constructor contract.
//
//nolint:unparam // The plugin API requires the error return.
func New(_ any) ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{newAnalyzer()}, nil
}

// main allows the analyzer to run on its own with `go run ./linter ./...`.
// It stays a package main with AnalyzerPlugin/New so golangci-lint can still
// load it as a plugin through linter/.golangci-maprange.yml.
func main() {
	singlechecker.Main(Analyzer)
}

func (s *analyzerState) run(pass *analysis.Pass) (interface{}, error) {
	addedLines, err := s.loadAddedLines()
	if err != nil {
		return nil, err
	}

	for _, file := range pass.Files {
		filename := pass.Fset.PositionFor(file.Pos(), false).Filename
		if strings.HasSuffix(filename, "_test.go") || ast.IsGenerated(file) {
			continue
		}

		ignored, err := ignoredMapRangeLines(file, pass)
		if err != nil {
			return nil, err
		}

		ast.Inspect(file, func(n ast.Node) bool {
			rangeStmt, ok := n.(*ast.RangeStmt)
			if !ok {
				return true
			}

			exprType := pass.TypesInfo.TypeOf(rangeStmt.X)
			if exprType == nil {
				return true
			}

			if _, ok := exprType.Underlying().(*types.Map); ok {
				line := pass.Fset.PositionFor(rangeStmt.Pos(), false).Line
				if _, ok := ignored[line]; ok {
					return true
				}
				if s.patchPath != "" && !isAddedLine(addedLines, filename, line) {
					return true
				}
				pass.Reportf(rangeStmt.Pos(), "range over map detected, which can be non-deterministic")
			}

			return true
		})
	}
	return nil, nil //nolint:nilnil
}

// ignoredMapRangeLines returns the lines containing map ranges that carry a
// //maprange:ignore directive. A trailing directive applies only to its own
// line; a standalone directive applies to the line after its comment group.
func ignoredMapRangeLines(file *ast.File, pass *analysis.Pass) (map[int]struct{}, error) {
	ignored := make(map[int]struct{})

	hasDirective := false
	for _, commentGroup := range file.Comments {
		for _, comment := range commentGroup.List {
			if isIgnoreDirective(comment.Text) {
				hasDirective = true
				break
			}
		}
		if hasDirective {
			break
		}
	}
	if !hasDirective {
		return ignored, nil
	}

	filename := pass.Fset.PositionFor(file.Pos(), false).Filename
	contents, err := pass.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("read %q: %w", filename, err)
	}
	lines := strings.Split(string(contents), "\n")

	for _, commentGroup := range file.Comments {
		groupEndLine := pass.Fset.PositionFor(commentGroup.End(), false).Line
		for _, comment := range commentGroup.List {
			if !isIgnoreDirective(comment.Text) {
				continue
			}

			pos := pass.Fset.PositionFor(comment.Pos(), false)
			standalone, err := isStandaloneCommentLine(lines, pos.Line, pos.Column, pos.Filename)
			if err != nil {
				return nil, err
			}

			if standalone {
				ignored[groupEndLine+1] = struct{}{}
				continue
			}

			ignored[pos.Line] = struct{}{}
		}
	}

	return ignored, nil
}

// isStandaloneCommentLine reports whether only whitespace precedes the comment
// on its source line. A comment trailing another statement must not suppress a
// different range on the next line.
func isStandaloneCommentLine(lines []string, line, column int, filename string) (bool, error) {
	if line < 1 || line > len(lines) {
		return false, fmt.Errorf("comment line %d is outside %q", line, filename)
	}

	text := lines[line-1]
	if column < 1 || column-1 > len(text) {
		return false, fmt.Errorf("comment column %d is outside line %d of %q", column, line, filename)
	}

	return strings.TrimSpace(text[:column-1]) == "", nil
}

func isIgnoreDirective(comment string) bool {
	if !strings.HasPrefix(comment, "//") {
		return false
	}

	fields := strings.Fields(strings.TrimSpace(strings.TrimPrefix(comment, "//")))
	return len(fields) > 0 && fields[0] == ignoreDirective
}
