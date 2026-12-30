package fpgo

// MaybeOrElse unwraps m, evaluating fallback only for a nil or absent Maybe.
func MaybeOrElse[T any](m MaybeDef[T], fallback func() T) T {
	if m == nil || !m.IsPresent() {
		return fallback()
	}
	return m.Unwrap()
}

// MaybeFlatMap chains a possibly different result type without nesting Maybes.
// A nil or absent input skips fn and produces an absent result.
func MaybeFlatMap[T, R any](m MaybeDef[T], fn func(T) MaybeDef[R]) MaybeDef[R] {
	if m == nil || !m.IsPresent() {
		return someDef[R]{isNil: true}
	}
	return fn(m.Unwrap())
}

// MapAccum threads state from left to right and collects one output per step.
// Empty input returns initial and a non-nil empty slice.
func MapAccum[T, S, R any](fn func(S, T) (S, R), initial S, input ...T) (S, []R) {
	state := initial
	result := make([]R, len(input))
	for i, v := range input {
		state, result[i] = fn(state, v)
	}
	return state, result
}

// ZipWith combines pairs by position, retaining duplicates. Like Zip, it
// rejects empty inputs before checking lengths, without calling fn on error.
func ZipWith[A, B, R any](fn func(A, B) R, a []A, b []B) ([]R, error) {
	if len(a) == 0 || len(b) == 0 {
		return nil, ErrZipEmptyList
	}
	if len(a) != len(b) {
		return nil, ErrZipLengthMismatch
	}
	result := make([]R, len(a))
	for i, v := range a {
		result[i] = fn(v, b[i])
	}
	return result, nil
}

// PartitionMap calls fn once per input, keeping its left value on true and
// its right value on false. Both slices are non-nil and preserve input order.
func PartitionMap[T, L, R any](fn func(T) (left L, right R, useLeft bool), input ...T) ([]L, []R) {
	left, right := []L{}, []R{}
	// Reserve half on first use, not a full buffer for each output type.
	half := (len(input) + 1) / 2
	for _, v := range input {
		l, r, useLeft := fn(v)
		if useLeft {
			if len(left) == 0 {
				left = make([]L, 0, half)
			}
			left = append(left, l)
		} else {
			if len(right) == 0 {
				right = make([]R, 0, half)
			}
			right = append(right, r)
		}
	}
	return left, right
}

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
