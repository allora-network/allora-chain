package main

import (
	"os"
	"os/exec"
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

func TestNewAnalyzerUsesFreshState(t *testing.T) {
	first := newAnalyzer()
	second := newAnalyzer()
	require.NotSame(t, first, second)

	require.NoError(t, first.Flags.Set("patch", "first.patch"))
	require.Equal(t, "first.patch", first.Flags.Lookup("patch").Value.String())
	require.Empty(t, second.Flags.Lookup("patch").Value.String())

	pluginAnalyzers, err := New(nil)
	require.NoError(t, err)
	require.Len(t, pluginAnalyzers, 1)
	require.NotSame(t, Analyzer, pluginAnalyzers[0])
	require.Empty(t, pluginAnalyzers[0].Flags.Lookup("patch").Value.String())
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

func TestParseAddedLinesStripsTimestampMetadata(t *testing.T) {
	patch := "diff --git a/foo.go b/foo.go\n" +
		"--- a/foo.go\t2026-01-02 03:04:05 +0000\n" +
		"+++ b/foo.go\t2026-01-02 03:04:05 +0000\n" +
		"@@ -0,0 +1,1 @@\n" +
		"+package foo\n"

	added, err := parseAddedLines(patch)
	require.NoError(t, err)
	require.Equal(t, []lineRange{{start: 1, end: 1}}, added[pathKey("foo.go")])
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

	state := new(analyzerState)
	state.patchPath = patchPath
	_, err := state.loadAddedLines()
	require.Error(t, err)
	require.Contains(t, err.Error(), "parse patch")
	require.Contains(t, err.Error(), "hunk header")
}

func TestLoadAddedLinesCachesResultsAndErrors(t *testing.T) {
	dir := t.TempDir()
	patchPath := filepath.Join(dir, "patch")
	firstPatch := "diff --git a/foo.go b/foo.go\n" +
		"--- a/foo.go\n" +
		"+++ b/foo.go\n" +
		"@@ -0,0 +1,1 @@\n" +
		"+package foo\n"
	secondPatch := "diff --git a/foo.go b/foo.go\n" +
		"--- a/foo.go\n" +
		"+++ b/foo.go\n" +
		"@@ -0,0 +9,1 @@\n" +
		"+package foo\n"

	state := new(analyzerState)
	state.patchPath = patchPath
	require.NoError(t, os.WriteFile(patchPath, []byte(firstPatch), 0o600))
	first, err := state.loadAddedLines()
	require.NoError(t, err)
	require.Equal(t, []lineRange{{start: 1, end: 1}}, first[pathKey("foo.go")])

	// Rewriting the same path must not change the cached result.
	require.NoError(t, os.WriteFile(patchPath, []byte(secondPatch), 0o600))
	second, err := state.loadAddedLines()
	require.NoError(t, err)
	require.Equal(t, first, second)

	badPatchPath := filepath.Join(dir, "bad.patch")
	badState := new(analyzerState)
	badState.patchPath = badPatchPath
	require.NoError(t, os.WriteFile(badPatchPath, []byte("@@ not a hunk header\n"), 0o600))
	_, firstErr := badState.loadAddedLines()
	require.Error(t, firstErr)

	// Errors are cached too: fixing the file does not change the result.
	require.NoError(t, os.WriteFile(badPatchPath, []byte(firstPatch), 0o600))
	_, secondErr := badState.loadAddedLines()
	require.Error(t, secondErr)
	require.Equal(t, firstErr.Error(), secondErr.Error())
}

func TestParseAddedLinesRejectsGarbage(t *testing.T) {
	_, err := parseAddedLines("this is not a diff\n")
	require.Error(t, err)
	require.Contains(t, err.Error(), "unrecognized patch content")
}

func TestParseAddedLinesRejectsMetadataWithoutDiffSection(t *testing.T) {
	_, err := parseAddedLines("index 1111111..2222222 100644\n")
	require.Error(t, err)
	require.Contains(t, err.Error(), "no recognized diff section")
}

func TestParseAddedLinesAcceptsEmptyPatch(t *testing.T) {
	for _, patch := range []string{"", "\n", "  \n\t\n"} {
		added, err := parseAddedLines(patch)
		require.NoError(t, err)
		require.Empty(t, added)
	}
}

func TestParseAddedLinesAcceptsStandardMetadata(t *testing.T) {
	patch := `diff --git a/old.go b/new.go
old mode 100644
new mode 100755
similarity index 90%
rename from old.go
rename to new.go
diff --git a/a.go b/b.go
similarity index 100%
copy from a.go
copy to b.go
diff --git a/image.png b/image.png
index 1111111..2222222 100644
Binary files a/image.png and b/image.png differ
`

	added, err := parseAddedLines(patch)
	require.NoError(t, err)
	require.Empty(t, added)
}

func TestParseAddedLinesRejectsStrayHunkLines(t *testing.T) {
	header := "diff --git a/foo.go b/foo.go\n" +
		"--- a/foo.go\n" +
		"+++ b/foo.go\n" +
		"@@ -0,0 +1,1 @@\n" +
		"+one\n"

	for _, stray := range []string{"+two", " context", "-removed", `\ stray`} {
		_, err := parseAddedLines(header + stray + "\n")
		require.Error(t, err, "stray line %q", stray)
		require.Contains(t, err.Error(), "outside a hunk", "stray line %q", stray)
	}
}

func TestParseAddedLinesRequiresDestinationHeader(t *testing.T) {
	patch := `diff --git a/foo.go b/foo.go
--- a/foo.go
@@ -1 +1 @@
-old
+new
`

	_, err := parseAddedLines(patch)
	require.Error(t, err)
	require.Contains(t, err.Error(), "destination")
}

func TestParseAddedLinesDeletedDestination(t *testing.T) {
	patch := `diff --git a/foo.go b/foo.go
deleted file mode 100644
--- a/foo.go
+++ /dev/null
@@ -1,2 +0,0 @@
-package foo
-
`

	added, err := parseAddedLines(patch)
	require.NoError(t, err)
	require.Empty(t, added)
}

func TestParseAddedLinesDeletedDestinationRejectsNewCount(t *testing.T) {
	patch := `diff --git a/foo.go b/foo.go
deleted file mode 100644
--- a/foo.go
+++ /dev/null
@@ -1 +1 @@
-old
+new
`

	_, err := parseAddedLines(patch)
	require.Error(t, err)
	require.Contains(t, err.Error(), "deleted destination")
}

func TestParseAddedLinesDeletedDestinationRejectsAddedLine(t *testing.T) {
	patch := `diff --git a/foo.go b/foo.go
deleted file mode 100644
--- a/foo.go
+++ /dev/null
@@ -1,0 +0,0 @@
+new
`

	_, err := parseAddedLines(patch)
	require.Error(t, err)
	require.Contains(t, err.Error(), "deleted destination")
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

func TestMapRangePatchHelperDisablesColor(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not available")
	}

	repo := t.TempDir()
	home := t.TempDir()
	gitEnv := append(os.Environ(),
		"HOME="+home,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_PAGER=cat",
		"PAGER=cat",
		"GIT_CONFIG_COUNT=1",
		"GIT_CONFIG_KEY_0=color.ui",
		"GIT_CONFIG_VALUE_0=always",
	)

	runGit := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = gitEnv
		output, err := cmd.CombinedOutput()
		require.NoError(t, err, string(output))
		return string(output)
	}

	writeFile := func(name, contents string) {
		t.Helper()
		require.NoError(t, os.WriteFile(filepath.Join(repo, name), []byte(contents), 0o600))
	}

	runGit("init", "-q")
	runGit("config", "user.email", "test@example.com")
	runGit("config", "user.name", "Test")
	runGit("config", "commit.gpgsign", "false")
	writeFile("file.go", "package sample\n\nfunc f() {\n\toldCall()\n}\n")
	runGit("add", "file.go")
	runGit("commit", "-q", "-m", "initial")
	writeFile("file.go", "package sample\n\nfunc f() {\n\tnewCall()\n}\n")
	writeFile("untracked file.go", "package sample\n\nfunc g() {}\n")

	// Prove the forced-color setup actually makes git emit ANSI escapes.
	require.Contains(t, runGit("diff", "--unified=0", "HEAD"), "\x1b[")

	patchPath := filepath.Join(t.TempDir(), "out", "maprange.patch")
	cmd := exec.Command(filepath.Join(linterDir(t), "maprange-patch.sh"), patchPath) //nolint:gosec // G204: the helper path is fixed and the patch path is a temp dir.
	cmd.Dir = repo
	cmd.Env = append(gitEnv, "MAPRANGE_BASE=HEAD")
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, string(output))

	patch, err := os.ReadFile(patchPath)
	require.NoError(t, err)
	require.NotContains(t, string(patch), "\x1b[")
	require.Contains(t, string(patch), "+++ b/file.go")
	require.Contains(t, string(patch), "untracked file.go")
}

func linterDir(t *testing.T) string {
	t.Helper()

	_, testFilename, _, ok := runtime.Caller(0)
	require.True(t, ok)
	return filepath.Dir(testFilename)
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
