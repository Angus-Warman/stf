package stf

import (
	"cmp"
	"errors"
	"slices"
)

func SliceConvert[I any, O any](input []I, converter func(I) O) []O {
	output := make([]O, len(input))

	for i, inputValue := range input {
		output[i] = converter(inputValue)
	}

	return output
}

func SliceConvertE[I any, O any](input []I, converter func(I) (O, error)) ([]O, error) {
	output := []O{}
	errs := []error{}

	for _, inputValue := range input {
		outputValue, err := converter(inputValue)

		if err != nil {
			errs = append(errs, err)
		} else {
			output = append(output, outputValue)
		}
	}

	var err error

	if len(errs) > 0 {
		err = errors.Join(errs...)
	}

	return output, err
}

func SliceTryConvert[I any, O any](slice []I, converter func(I) (O, bool)) []O {
	output := []O{}

	for _, inputValue := range slice {
		outputValue, ok := converter(inputValue)

		if !ok {
			continue
		}

		output = append(output, outputValue)
	}

	return output
}

func SliceFilter[T any](input []T, isPermitted func(T) bool) []T {
	output := []T{}

	for _, inputValue := range input {
		if isPermitted(inputValue) {
			output = append(output, inputValue)
		}
	}

	return output
}

func SliceGetFirst[T any](input []T, isPermitted func(T) bool) (T, bool) {
	var zero T

	for _, value := range input {
		if isPermitted(value) {
			return value, true
		}
	}

	return zero, false
}

func SliceCheckAll[T any](input []T, isPermitted func(T) bool) bool {
	for _, value := range input {
		if !isPermitted(value) {
			return false
		}
	}

	return true
}

func SliceCheckAny[T any](input []T, isPermitted func(T) bool) bool {
	return slices.ContainsFunc(input, isPermitted)
}

func SliceCheckNone[T any](input []T, isPermitted func(T) bool) bool {
	return !slices.ContainsFunc(input, isPermitted)
}

func SliceSplit[T any](slice []T, inLeft func(T) bool) (left, right []T) {
	left = make([]T, 0, len(slice))
	right = make([]T, 0, len(slice))
	for _, v := range slice {
		if inLeft(v) {
			left = append(left, v)
		} else {
			right = append(right, v)
		}
	}
	return
}

func SliceToMap[K comparable, V any](slice []V, property func(V) K) map[K]V {
	result := make(map[K]V)
	for _, v := range slice {
		key := property(v)
		result[key] = v
	}
	return result
}

func SliceToGroups[T any, K comparable](slice []T, property func(T) K) map[K][]T {
	result := make(map[K][]T)
	for _, v := range slice {
		key := property(v)
		result[key] = append(result[key], v)
	}
	return result
}

func SliceToChunks[T any](slice []T, numChunks int) [][]T {
	if numChunks < 1 {
		return [][]T{}
	}

	chunks := make([][]T, numChunks)
	avgChunkSize := len(slice) / numChunks    // Most chunks will be this size
	numLargerChunks := len(slice) % numChunks // This many chunks will be one larger

	start := 0
	for i := range numChunks {
		end := start + avgChunkSize
		if i < numLargerChunks {
			end++
		}
		chunks[i] = slice[start:end]
		start = end
	}

	return chunks
}

// Stable, mutates
func SliceSortBy[T any, K cmp.Ordered](slice []T, property func(T) K) {
	slices.SortStableFunc(slice, func(a, b T) int {
		return cmp.Compare(property(a), property(b))
	})
}

// Stable, returns copy
func SliceSortedBy[T any, K cmp.Ordered](slice []T, property func(T) K) []T {
	return slices.SortedStableFunc(slices.Values(slice), func(a, b T) int {
		return cmp.Compare(property(a), property(b))
	})
}
