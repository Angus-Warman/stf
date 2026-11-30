package stf

import (
	"math"
	"reflect"
)

// A if true, B if false, equivalent to "condition ? a : b"
func Ternary[T any](condition bool, a, b T) T {
	if condition {
		return a
	}

	return b
}

// Equivalent to a ?? b
func OrDefault[T any](a, b T) T {
	if Truthy(a) {
		return a
	}

	return b
}

// Truthy reports whether v is "truthy":
//   - nil, false, zero numbers (and NaN), and empty strings are falsy
//   - slices, maps, arrays, and channels are truthy only if non-empty
//   - pointers, interfaces, and funcs are truthy only if non-nil
//   - structs are always truthy
func Truthy(v any) bool {
	if v == nil {
		return false
	}

	maxDepth := 100

	return truthyValue(reflect.ValueOf(v), maxDepth)
}

func truthyValue(rv reflect.Value, depth int) bool {
	if depth == 0 {
		return false
	}

	switch rv.Kind() {
	case reflect.Bool:
		return rv.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int() != 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return rv.Uint() != 0
	case reflect.Float32, reflect.Float64:
		f := rv.Float()
		return f != 0 && !math.IsNaN(f)
	case reflect.Complex64, reflect.Complex128:
		return rv.Complex() != 0
	case reflect.String, reflect.Slice, reflect.Map, reflect.Array, reflect.Chan:
		return rv.Len() > 0
	case reflect.Func, reflect.UnsafePointer:
		return !rv.IsNil()
	case reflect.Pointer, reflect.Interface:
		if rv.IsNil() {
			return false
		}
		return truthyValue(rv.Elem(), depth-1)
	case reflect.Struct:
		return true
	default:
		return true
	}
}

func Falsey(value any) bool {
	return !Truthy(value)
}
