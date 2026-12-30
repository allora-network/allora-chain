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
