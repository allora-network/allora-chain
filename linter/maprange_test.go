package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestMapRangeLinter(t *testing.T) {
	testdataDir := testdataDir(t)
	analysistest.Run(t, testdataDir, Analyzer, "maprangetest")
}

func testdataDir(t *testing.T) string {
	t.Helper()

	_, testFilename, _, ok := runtime.Caller(1)
	if !ok {
		require.Fail(t, "unable to get current test filename")
	}

	return filepath.Join(filepath.Dir(testFilename), "testdata")
}

func TestParseAddedLines(t *testing.T) {
	patch := `diff --git a/x/emissions/keeper/keeper.go b/x/emissions/keeper/keeper.go
index 1111111..2222222 100644
--- a/x/emissions/keeper/keeper.go
+++ b/x/emissions/keeper/keeper.go
@@ -10,0 +11,2 @@
+	for k := range first {
+		_ = k
@@ -20,3 +23,0 @@
-	old line
-	old line
-	old line
@@ -30,3 +32,3 @@
 context line one
-	old
+	new
 context line two
diff --git a/x/emissions/keeper/new.go b/x/emissions/keeper/new.go
new file mode 100644
index 0000000..3333333
--- /dev/null
+++ b/x/emissions/keeper/new.go
@@ -0,0 +1,3 @@
+package keeper
+
+func newFile() {}
diff --git a/x/emissions/keeper/deleted.go b/x/emissions/keeper/deleted.go
deleted file mode 100644
index 4444444..0000000
--- a/x/emissions/keeper/deleted.go
+++ /dev/null
@@ -1,2 +0,0 @@
-	package keeper
-
`

	added, err := parseAddedLines(patch)
	require.NoError(t, err)

	keeperPath := pathKey("x/emissions/keeper/keeper.go")
	require.Equal(t, []lineRange{{start: 11, end: 12}, {start: 33, end: 33}}, added[keeperPath])
	require.Equal(t, []lineRange{{start: 1, end: 3}}, added[pathKey("x/emissions/keeper/new.go")])
	require.NotContains(t, added, pathKey("x/emissions/keeper/deleted.go"))

	// Context lines in the mixed hunk are unchanged, not added.
	require.False(t, isAddedLine(added, "x/emissions/keeper/keeper.go", 32))
	require.True(t, isAddedLine(added, "x/emissions/keeper/keeper.go", 33))
	require.False(t, isAddedLine(added, "x/emissions/keeper/keeper.go", 34))
}

func TestParseAddedLinesAddedSourceStartingWithPlusPlus(t *testing.T) {
	patch := `diff --git a/foo.go b/foo.go
--- a/foo.go
+++ b/foo.go
@@ -1,0 +2,2 @@
+++ this is added source text, not a file header
+after
@@ -10,0 +12,1 @@
+last
`

	added, err := parseAddedLines(patch)
	require.NoError(t, err)

	fooPath := pathKey("foo.go")
	require.Equal(t, []lineRange{{start: 2, end: 3}, {start: 12, end: 12}}, added[fooPath])
	require.NotContains(t, added, pathKey("this is added source text, not a file header"))
}

func TestParseAddedLinesPreservesWhitespaceInPaths(t *testing.T) {
	patch := "diff --git a/dir with spaces/file.go b/dir with spaces/file.go\n" +
		"--- /dev/null\n" +
		"+++ b/dir with spaces/file.go\t\n" +
		"@@ -0,0 +1,1 @@\n" +
		"+package file\n"

	added, err := parseAddedLines(patch)
	require.NoError(t, err)
	require.Equal(t, []lineRange{{start: 1, end: 1}}, added[pathKey("dir with spaces/file.go")])
}

func TestParseAddedLinesNoNewlineMarkers(t *testing.T) {
	patch := `diff --git a/foo.go b/foo.go
--- a/foo.go
+++ b/foo.go
@@ -1 +1 @@
-old
\ No newline at end of file
+new
\ No newline at end of file
`

	added, err := parseAddedLines(patch)
	require.NoError(t, err)
	require.Equal(t, []lineRange{{start: 1, end: 1}}, added[pathKey("foo.go")])
}

func TestParseAddedLinesMalformedHunkHeader(t *testing.T) {
	patch := `--- a/foo.go
+++ b/foo.go
@@ -1,2 +1,2
`

	_, err := parseAddedLines(patch)
	require.Error(t, err)
	require.Contains(t, err.Error(), "hunk header")
}

func TestLoadAddedLinesPropagatesParseError(t *testing.T) {
	patchPath := filepath.Join(t.TempDir(), "bad.patch")
	require.NoError(t, os.WriteFile(patchPath, []byte("@@ not a hunk header\n"), 0o600))

	_, err := loadAddedLines(patchPath)
	require.Error(t, err)
	require.Contains(t, err.Error(), "parse patch")
	require.Contains(t, err.Error(), "hunk header")
}

func TestIsAddedLine(t *testing.T) {
	added := map[string][]lineRange{
		pathKey("x/emissions/keeper/keeper.go"): {{start: 11, end: 12}, {start: 32, end: 32}},
	}

	require.True(t, isAddedLine(added, "x/emissions/keeper/keeper.go", 11))
	require.True(t, isAddedLine(added, "x/emissions/keeper/keeper.go", 12))
	require.True(t, isAddedLine(added, "x/emissions/keeper/keeper.go", 32))
	require.False(t, isAddedLine(added, "x/emissions/keeper/keeper.go", 13))
	require.False(t, isAddedLine(added, "x/emissions/keeper/other.go", 11))
}

func TestIsIgnoreDirective(t *testing.T) {
	for _, comment := range []string{
		"//maprange:ignore",
		"// maprange:ignore",
		"//maprange:ignore keys are sorted before use",
	} {
		require.True(t, isIgnoreDirective(comment), comment)
	}

	for _, comment := range []string{
		"// maprange:ignored",
		"// maprange:ignore-all",
		"//nolint:maprange",
		"/* maprange:ignore */",
		"// some other comment",
	} {
		require.False(t, isIgnoreDirective(comment), comment)
	}
}
