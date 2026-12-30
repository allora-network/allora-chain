package maprangetest

import "sort"

func testMapRange() {
	// This should trigger the linter
	m := map[string]int{"a": 1, "b": 2}
	for k, v := range m { // want "range over map detected, which can be non-deterministic"
		_ = k
		_ = v
	}
}

func testNoMapRange() {
	s := []string{"a", "b", "c"}
	for i, v := range s {
		_ = i
		_ = v
	}
}

func testEmptyMapRange() {
	m := map[string]int{}
	for k, v := range m { // want "range over map detected, which can be non-deterministic"
		_ = k
		_ = v
	}
}

func testSortedMapRangeWithDirective() {
	m := map[string]int{"a": 1, "b": 2}
	keys := make([]string, 0, len(m))
	//maprange:ignore only keys are collected here; they are sorted below
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		_ = k
	}
}

func testMapRangeWithTrailingDirective() {
	m := map[string]int{"a": 1, "b": 2}
	for range m { //maprange:ignore the range body does not observe iteration order
	}
}

func testTrailingDirectiveDoesNotLeakToNextLine() {
	m := map[string]int{"a": 1, "b": 2}
	for range m { //maprange:ignore the outer loop's order is irrelevant
		for k := range m { // want "range over map detected, which can be non-deterministic"
			_ = k
		}
	}
}

func testIndentedStandaloneDirective() {
	m := map[string]int{"a": 1, "b": 2}
	if len(m) > 0 {
		//maprange:ignore the range body does not observe iteration order
		for k := range m {
			_ = k
		}
	}
}

func testMultilineStandaloneDirectiveGroup() {
	m := map[string]int{"a": 1, "b": 2}
	keys := make([]string, 0, len(m))
	//maprange:ignore only keys are collected here;
	// they are sorted below before use.
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		_ = k
	}
}

func testNoLintStandaloneSuppressions() {
	m := map[string]int{"a": 1, "b": 2}

	//nolint:maprange // standalone with a reason
	for k := range m {
		_ = k
	}

	//nolint:errcheck,maprange // comma-separated linter list
	for k := range m {
		_ = k
	}

	//nolint:errcheck, maprange // whitespace after a comma
	for k := range m {
		_ = k
	}

	//nolint:all // all linters
	for k := range m {
		_ = k
	}

	//nolint // bare directive
	for k := range m {
		_ = k
	}
}

func testNoLintTrailingSuppressions() {
	m := map[string]int{"a": 1, "b": 2}

	for k := range m { //nolint:maprange // trailing with a reason
		_ = k
	}

	for k := range m { //nolint:errcheck,maprange // trailing linter list
		_ = k
	}

	for k := range m { //nolint:all // trailing all linters
		_ = k
	}

	for k := range m { //nolint // trailing bare directive
		_ = k
	}
}

func testNoLintStandaloneCommentGroup() {
	m := map[string]int{"a": 1, "b": 2}

	//nolint:maprange only keys are collected here;
	// the keys are sorted before use.
	for k := range m {
		_ = k
	}
}

func testNoLintTrailingDirectiveDoesNotLeakToNextLine() {
	m := map[string]int{"a": 1, "b": 2}
	for range m { //nolint:maprange the outer loop's order is irrelevant
		for k := range m { // want "range over map detected, which can be non-deterministic"
			_ = k
		}
	}
}

func testNoLintForAnotherLinterDoesNotSuppress() {
	m := map[string]int{"a": 1, "b": 2}
	//nolint:errcheck // maprange is not in this linter list
	for k := range m { // want "range over map detected, which can be non-deterministic"
		_ = k
	}
}
