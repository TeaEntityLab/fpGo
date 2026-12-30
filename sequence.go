package fpgo

// TryReduce folds from the left. On the first error it returns the zero value
// and the original error, not a partial result. Empty input returns initial.
func TryReduce[T, S any](fn func(S, T) (S, error), initial S, input ...T) (S, error) {
	state := initial
	for _, v := range input {
		next, err := fn(state, v)
		if err != nil {
			var zero S
			return zero, err
		}
		state = next
	}
	return state, nil
}

// Span splits before the first element for which match is false. Both slices
// view input; writes are shared, but appending cannot overwrite other elements.
func Span[T any](match Predicate[T], input ...T) ([]T, []T) {
	return splitPrefix(match, false, input)
}

// Break is like Span but splits before the first element for which match is true.
func Break[T any](match Predicate[T], input ...T) ([]T, []T) {
	return splitPrefix(match, true, input)
}

func splitPrefix[T any](match Predicate[T], stop bool, input []T) ([]T, []T) {
	i := 0
	for i < len(input) && match(input[i]) != stop {
		i++
	}
	return input[:i:i], input[i:len(input):len(input)]
}

// Unfold emits at most limit values, threading the next state into each step.
// A false flag stops without emitting that step. A non-positive limit skips fn.
func Unfold[S, T any](fn func(S) (next S, value T, ok bool), initial S, limit int) []T {
	out := []T{}
	state := initial
	for i := 0; i < limit; i++ {
		next, value, ok := fn(state)
		if !ok {
			break
		}
		if i == 0 {
			// The limit is a ceiling, not a promise of that many results.
			hint := limit
			if hint > 64 {
				hint = 64
			}
			out = make([]T, 0, hint)
		}
		out = append(out, value)
		state = next
	}
	return out
}

// Intersperse returns a fresh slice with sep between consecutive elements.
func Intersperse[T any](sep T, input ...T) []T {
	if len(input) == 0 {
		return []T{}
	}
	out := make([]T, 2*len(input)-1)
	out[0] = input[0]
	for i := 1; i < len(input); i++ {
		out[2*i-1], out[2*i] = sep, input[i]
	}
	return out
}
