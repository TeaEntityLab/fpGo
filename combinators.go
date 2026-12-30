package fpgo

// FilterMap maps input from left to right, keeping only results marked true.
// It returns a non-nil empty slice if no values are kept.
func FilterMap(fn func(interface{}) (interface{}, bool), input ...interface{}) []interface{} {
	result := make([]interface{}, 0, len(input))
	for _, v := range input {
		if mapped, keep := fn(v); keep {
			result = append(result, mapped)
		}
	}
	return result
}

// FindMap stops at the first result marked true, or returns the zero value and false.
func FindMap(fn func(interface{}) (interface{}, bool), input ...interface{}) (interface{}, bool) {
	for _, v := range input {
		if mapped, ok := fn(v); ok {
			return mapped, true
		}
	}
	return nil, false
}

// TryMap maps input in order, returning nil and the first error on failure.
// Empty input succeeds with a non-nil empty slice.
func TryMap(fn func(interface{}) (interface{}, error), input ...interface{}) ([]interface{}, error) {
	result := make([]interface{}, len(input))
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
func ReduceWhile(fn func(interface{}, interface{}) (interface{}, bool), initial interface{}, input ...interface{}) interface{} {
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
func Scan(fn ReducerFunctor, initial interface{}, input ...interface{}) []interface{} {
	result := make([]interface{}, len(input)+1)
	result[0] = initial
	for i, v := range input {
		result[i+1] = fn(result[i], v)
	}
	return result
}
