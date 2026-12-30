package fpgo

// MaybeOrElse unwraps m, evaluating fallback only for a nil or absent Maybe.
func MaybeOrElse(m MaybeDef, fallback func() interface{}) interface{} {
	if m == nil || !m.IsPresent() {
		return fallback()
	}
	return m.Unwrap()
}

// MaybeFlatMap chains a possibly different result type without nesting Maybes.
// A nil or absent input skips fn and produces an absent result.
func MaybeFlatMap(m MaybeDef, fn func(interface{}) MaybeDef) MaybeDef {
	if m == nil {
		return None
	}
	if !m.IsPresent() {
		return m
	}
	return fn(m.Unwrap())
}

// MapAccum threads state from left to right and collects one output per step.
// Empty input returns initial and a non-nil empty slice.
func MapAccum(fn func(interface{}, interface{}) (interface{}, interface{}), initial interface{}, input ...interface{}) (interface{}, []interface{}) {
	state := initial
	result := make([]interface{}, len(input))
	for i, v := range input {
		state, result[i] = fn(state, v)
	}
	return state, result
}

// ZipWith combines pairs by position, retaining duplicates. Like Zip, it
// rejects empty inputs before checking lengths, without calling fn on error.
func ZipWith(fn func(interface{}, interface{}) interface{}, a, b []interface{}) ([]interface{}, error) {
	if len(a) == 0 || len(b) == 0 {
		return nil, ErrZipEmptyList
	}
	if len(a) != len(b) {
		return nil, ErrZipLengthMismatch
	}
	result := make([]interface{}, len(a))
	for i, v := range a {
		result[i] = fn(v, b[i])
	}
	return result, nil
}

// PartitionMap calls fn once per input, keeping its left value on true and
// its right value on false. Both slices are non-nil and preserve input order.
func PartitionMap(fn func(interface{}) (left, right interface{}, useLeft bool), input ...interface{}) ([]interface{}, []interface{}) {
	// As in Partition, fill opposite ends and cap the left slice at the split.
	buf := make([]interface{}, len(input))
	front, back := 0, len(input)
	for _, v := range input {
		l, r, useLeft := fn(v)
		if useLeft {
			buf[front] = l
			front++
		} else {
			back--
			buf[back] = r
		}
	}
	right := buf[back:]
	for i, j := 0, len(right)-1; i < j; i, j = i+1, j-1 {
		right[i], right[j] = right[j], right[i]
	}
	return buf[:front:front], right
}

// FilterMap maps input from left to right, keeping only results marked true.
// It returns a non-nil empty slice if no values are kept.
func FilterMap(fn func(interface{}) (interface{}, bool), input ...interface{}) []interface{} {
	// Keep the first match locally until we have a spacing estimate.
	var first interface{}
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
		result := make([]interface{}, 2, 2+len(tail)/(1+skipped/4))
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
		return []interface{}{first}
	}
	return []interface{}{}
}

// A wide initial gap suggests sparse output. If the tail turns dense,
// grow once to the maximum remaining size instead of repeatedly copying.
func filterMapSparse(fn func(interface{}) (interface{}, bool), tail, result []interface{}) []interface{} {
	for i, v := range tail {
		if x, ok := fn(v); ok {
			if len(result) == cap(result) {
				out := make([]interface{}, len(result), len(result)+(len(tail)-i))
				copy(out, result)
				result = out
			}
			result = append(result, x)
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
	if len(input) == 0 {
		return []interface{}{}, nil
	}
	first, err := fn(input[0])
	if err != nil {
		return nil, err
	}
	result := make([]interface{}, len(input))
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
