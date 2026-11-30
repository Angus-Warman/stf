package stf

// A if true, B if false, equivalent to "condition ? a : b"
func Ternary[T any](condition bool, a, b T) T {
	if condition {
		return a
	}

	return b
}
