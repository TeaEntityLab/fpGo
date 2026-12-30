package fpgo

// TryReduce folds from the left. On the first error it returns nil and the
// original error, not a partial result. Empty input returns initial.
func TryReduce(fn func(interface{}, interface{}) (interface{}, error), initial interface{}, input ...interface{}) (interface{}, error) {
	state := initial
	for _, v := range input {
		next, err := fn(state, v)
		if err != nil {
			return nil, err
		}
		state = next
	}
	return state, nil
}

// Span splits before the first element for which match is false. Both slices
// view input; writes are shared, but appending cannot overwrite other elements.
func Span(match Predicate, input ...interface{}) ([]interface{}, []interface{}) {
	return splitPrefix(match, false, input)
}

// Break is like Span but splits before the first element for which match is true.
func Break(match Predicate, input ...interface{}) ([]interface{}, []interface{}) {
	return splitPrefix(match, true, input)
}

func splitPrefix(match Predicate, stop bool, input []interface{}) ([]interface{}, []interface{}) {
	i := 0
	for i < len(input) && match(input[i]) != stop {
		i++
	}
	return input[:i:i], input[i:len(input):len(input)]
}

// Unfold emits at most limit values, threading the next state into each step.
// A false flag stops without emitting that step. A non-positive limit skips fn.
func Unfold(fn func(interface{}) (next, value interface{}, ok bool), initial interface{}, limit int) []interface{} {
	out := []interface{}{}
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
			out = make([]interface{}, 0, hint)
		}
		out = append(out, value)
		state = next
	}
	return out
}

// Intersperse returns a fresh slice with sep between consecutive elements.
func Intersperse(sep interface{}, input ...interface{}) []interface{} {
	if len(input) == 0 {
		return []interface{}{}
	}
	out := make([]interface{}, 2*len(input)-1)
	out[0] = input[0]
	for i := 1; i < len(input); i++ {
		out[2*i-1], out[2*i] = sep, input[i]
	}
	return out
}
