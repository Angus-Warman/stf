package stf

import (
	"math"
	"testing"
)

func TestTruthy(t *testing.T) {
	var nilSlice []int
	var nilMap map[string]int
	var nilPtr *int
	var nilFunc func()
	var nilErr error
	var nilChan chan int

	zero := 0
	one := 1
	emptyStr := ""
	f := false
	emptySlice := []int{}
	fullSlice := []int{1}
	ptr_zero := &zero
	emptyChan := make(chan int)
	bufChan := make(chan int, 1)
	bufChan <- 1

	tests := []struct {
		name string
		in   interface{}
		want bool
	}{
		{"true", true, true},
		{"false", false, false},
		{"string zero char", "0", true},
		{"string false", "false", true},
		{"string space", " ", true},
		{"int8 zero", int8(0), false},
		{"int8 nonzero", int8(5), true},
		{"int64 zero", int64(0), false},
		{"int64 negative", int64(-9), true},
		{"uint zero", uint(0), false},
		{"uint nonzero", uint(7), true},
		{"uint8 zero", uint8(0), false},
		{"uintptr zero", uintptr(0), false},
		{"float32 zero", float32(0), false},
		{"float64 nonzero", 0.1, true},
		{"float negative", -0.5, true},
		{"float NaN", math.NaN(), false},
		{"float +Inf", math.Inf(1), true},
		{"float -Inf", math.Inf(-1), true},
		{"negative zero", math.Copysign(0, -1), false},
		{"complex zero", complex(0, 0), false},
		{"complex nonzero", complex(0, 1), true},
		{"nil slice", nilSlice, false},
		{"nil map", nilMap, false},
		{"nil pointer", nilPtr, false},
		{"nil func", nilFunc, false},
		{"nil error", nilErr, false},
		{"nil chan", nilChan, false},
		{"empty non-nil slice", []int{}, false},
		{"slice of zero values", []int{0}, true}, // length, not contents
		{"map with false value", map[string]bool{"a": false}, true},
		{"empty array", [0]int{}, false},
		{"array", [2]int{0, 0}, true},
		{"empty chan", emptyChan, false}, // len() == 0
		{"buffered chan with item", bufChan, true},
		{"pointer to zero", &zero, false}, // non-nil falsey if pointee is zero
		{"func", func() {}, true},
		{"empty struct", struct{}{}, true},
		{"zero-valued struct", struct{ A int }{}, true},
		{"pointer to struct", &struct{}{}, true},
		{"pointer to nonzero int", &one, true},
		{"pointer to empty string", &emptyStr, false},
		{"pointer to false", &f, false},
		{"pointer to empty slice", &emptySlice, false},
		{"pointer to nonempty slice", &fullSlice, true},
		{"pointer to pointer to zero", &ptr_zero, false},
		{"nil pointer to pointer", (**int)(nil), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			Assert(t, Truthy(tt.in), tt.want)
		})
	}
}

func TestTruthyInfiniteLoop(t *testing.T) {
	var i any
	i = &i
	Assert(t, Truthy(i), false)
}
