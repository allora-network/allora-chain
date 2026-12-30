package maprangetest

// Test files are excluded from maprange findings, even when they range over a
// map directly.
func mapRangeInTestFile() {
	m := map[string]int{"a": 1, "b": 2}
	for k, v := range m {
		_, _ = k, v
	}
}
