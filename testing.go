package stf

import "testing"

// Ends the test after an error
func Require[V comparable](t *testing.T, actual, expected V, message ...string) {
	t.Helper()

	if expected == actual {
		return
	}

	if len(message) == 0 {
		t.Fatalf("expected %#v, actual %#v", expected, actual)
	}

	t.Fatalf("%v: expected %#v, actual %#v", message[0], expected, actual)
}

// Continues the test after an error
func Assert[V comparable](t *testing.T, actual, expected V, message ...string) {
	t.Helper()

	if expected == actual {
		return
	}

	if len(message) == 0 {
		t.Errorf("expected %#v, actual %#v", expected, actual)
		return
	}

	t.Errorf("%v: expected %#v, actual %#v", message[0], expected, actual)
	return
}
