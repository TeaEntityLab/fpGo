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
	// Start each side at half. Only one side can outgrow that share.
	half := len(input)/2 + len(input)%2
	for _, v := range input {
		l, r, useLeft := fn(v)
		if useLeft {
			if len(left) == cap(left) {
				left = growPartition(left, half, len(input)-len(right))
			}
			left = append(left, l)
		} else {
			if len(right) == cap(right) {
				right = growPartition(right, half, len(input)-len(left))
			}
			right = append(right, r)
		}
	}
	return left, right
}

func growPartition[T any](side []T, half, limit int) []T {
	if len(side) == 0 && half < limit {
		limit = half
	}
	// On overflow, even sending every remaining item here fits.
	out := make([]T, len(side), limit)
	copy(out, side)
	return out
}

// FilterMap maps input from left to right, keeping only results marked true.
// It returns a non-nil empty slice if no values are kept.
func FilterMap[T, R any](fn func(T) (R, bool), input ...T) []R {
	// Keep the first match locally until we have a spacing estimate.
	var first R
	firstIndex := -1
	for i, v := range input {
		mapped, keep := fn(v)
		if !keep {
			continue
		}
		if firstIndex < 0 {
			first, firstIndex = mapped, i
			continue
		}

		tail := input[i+1:]
		skipped := i - firstIndex - 1
		result := make([]R, 2, 2+len(tail)/(1+skipped/4))
		result[0], result[1] = first, mapped
		if cap(result) < 2+len(tail) {
			return filterMapSparse(fn, tail, result)
		}
		for _, item := range tail {
			if x, ok := fn(item); ok {
				result = append(result, x)
			}
		}
		return result
	}
	if firstIndex >= 0 {
		return []R{first}
	}
	return []R{}
}

// A wide initial gap suggests sparse output. If the tail turns dense,
// grow once to the maximum remaining size instead of repeatedly copying.
func filterMapSparse[T, R any](fn func(T) (R, bool), tail []T, result []R) []R {
	for i, v := range tail {
		if x, ok := fn(v); ok {
			if len(result) == cap(result) {
				out := make([]R, len(result), len(result)+(len(tail)-i))
				copy(out, result)
				result = out
			}
			result = append(result, x)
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
	if len(input) == 0 {
		return []R{}, nil
	}
	first, err := fn(input[0])
	if err != nil {
		return nil, err
	}
	result := make([]R, len(input))
	result[0] = first
	for i := 1; i < len(input); i++ {
		mapped, err := fn(input[i])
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
