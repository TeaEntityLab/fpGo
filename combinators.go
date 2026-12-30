package fpgo

// FilterMap maps input from left to right, keeping only results marked true.
// It returns a non-nil empty slice if no values are kept.
func FilterMap[T, R any](fn func(T) (R, bool), input ...T) []R {
	result := make([]R, 0, len(input))
	for _, v := range input {
		if mapped, keep := fn(v); keep {
			result = append(result, mapped)
		}
	}
	return result
}

// FindMap stops at the first result marked true, or returns the zero value and false.
func FindMap[T, R any](fn func(T) (R, bool), input ...T) (R, bool) {
	for _, v := range input {
		if mapped, ok := fn(v); ok {
			return mapped, true
		}
	}
	var zero R
	return zero, false
}

// TryMap maps input in order, returning nil and the first error on failure.
// Empty input succeeds with a non-nil empty slice.
func TryMap[T, R any](fn func(T) (R, error), input ...T) ([]R, error) {
	result := make([]R, len(input))
	for i, v := range input {
		mapped, err := fn(v)
		if err != nil {
			return nil, err
		}
		result[i] = mapped
	}
	return result, nil
}

// ReduceWhile folds from the left. A false flag stops the fold and retains
// the accumulator returned by that step. Empty input returns initial.
func ReduceWhile[T, R any](fn func(R, T) (R, bool), initial R, input ...T) R {
	acc := initial
	for _, v := range input {
		next, more := fn(acc, v)
		if !more {
			return next
		}
		acc = next
	}
	return acc
}

// Scan returns initial followed by each successive left-fold result.
// Accumulator values are not deep-copied.
func Scan[T, R any](fn ReducerFunctor[T, R], initial R, input ...T) []R {
	result := make([]R, len(input)+1)
	result[0] = initial
	for i, v := range input {
		result[i+1] = fn(result[i], v)
	}
	return result
}
