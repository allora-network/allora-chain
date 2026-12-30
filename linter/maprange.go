package main

import (
	"flag"
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/singlechecker"
)

const ignoreDirective = "maprange:ignore"

var patchPath string

func init() {
	Analyzer.Flags.StringVar(&patchPath, "patch", "", "path to a unified diff; only map ranges on added lines are reported")
}

var AnalyzerPlugin = map[string]*analysis.Analyzer{
	"maprange": Analyzer,
}

var Analyzer = &analysis.Analyzer{
	Name:             "maprange",
	Doc:              "check for range loops over maps",
	Run:              run,
	URL:              "",
	Flags:            flag.FlagSet{Usage: nil},
	RunDespiteErrors: false,
	Requires:         nil,
	ResultType:       nil,
	FactTypes:        nil,
}

func New(conf any) ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{Analyzer}, nil
}

// main allows the analyzer to run on its own with `go run ./linter ./...`.
// It stays a package main with AnalyzerPlugin/New so golangci-lint can still
// load it as a plugin through linter/.golangci-maprange.yml.
func main() {
	singlechecker.Main(Analyzer)
}

func run(pass *analysis.Pass) (interface{}, error) {
	addedLines, err := loadAddedLines(patchPath)
	if err != nil {
		return nil, err
	}

	for _, file := range pass.Files {
		filename := pass.Fset.PositionFor(file.Pos(), false).Filename
		if strings.HasSuffix(filename, "_test.go") {
			continue
		}

		ignored := ignoredMapRangeLines(file, pass)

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
				if patchPath != "" && !isAddedLine(addedLines, filename, line) {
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
// //maprange:ignore directive. The directive may trail the range statement or
// sit on the line immediately above it.
func ignoredMapRangeLines(file *ast.File, pass *analysis.Pass) map[int]struct{} {
	ignored := make(map[int]struct{})
	for _, commentGroup := range file.Comments {
		for _, comment := range commentGroup.List {
			if !isIgnoreDirective(comment.Text) {
				continue
			}

			startLine := pass.Fset.PositionFor(comment.Pos(), false).Line
			endLine := pass.Fset.PositionFor(comment.End(), false).Line
			ignored[startLine] = struct{}{}
			ignored[endLine+1] = struct{}{}
		}
	}
	return ignored
}

func isIgnoreDirective(comment string) bool {
	if !strings.HasPrefix(comment, "//") {
		return false
	}

	fields := strings.Fields(strings.TrimSpace(strings.TrimPrefix(comment, "//")))
	return len(fields) > 0 && fields[0] == ignoreDirective
}
