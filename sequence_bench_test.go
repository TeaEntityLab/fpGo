package fpgo

import (
	"errors"
	"testing"
)

func BenchmarkSequence(b *testing.B) {
	input := make([]interface{}, 256)
	for i := range input {
		input[i] = i
	}
	failure := errors.New("stop")
	for _, tc := range []struct {
		name string
		stop int
	}{{"early", 7}, {"full", len(input)}} {
		step := func(s, n interface{}) (interface{}, error) {
			if n.(int) == tc.stop {
				return nil, failure
			}
			return s.(int) + n.(int), nil
		}
		b.Run("TryReduce/"+tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				combValue, combErr = TryReduce(step, 0, input...)
			}
		})
		b.Run("TryReduce/"+tc.name+"/loop", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				var state interface{} = 0
				var err error
				for _, n := range input {
					state, err = step(state, n)
					if err != nil {
						break
					}
				}
				combValue, combErr = state, err
			}
		})
		before := func(n interface{}) bool { return n.(int) < tc.stop }
		atStop := func(n interface{}) bool { return n.(int) >= tc.stop }
		b.Run("Span/"+tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				combSlice, combOther = Span(before, input...)
			}
		})
		b.Run("Break/"+tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				combSlice, combOther = Break(atStop, input...)
			}
		})
		b.Run("SplitLoop/"+tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				j := 0
				for j < len(input) && before(input[j]) {
					j++
				}
				combSlice, combOther = input[:j:j], input[j:]
			}
		})
		generate := func(n interface{}) (interface{}, interface{}, bool) { return n.(int) + 1, n, n.(int) < tc.stop }
		b.Run("Unfold/"+tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				combSlice = Unfold(generate, 0, len(input))
			}
		})
		b.Run("Unfold/"+tc.name+"/preallocatedLoop", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				out := make([]interface{}, 0, len(input))
				var state interface{} = 0
				for len(out) < len(input) {
					next, v, ok := generate(state)
					if !ok {
						break
					}
					out = append(out, v)
					state = next
				}
				combSlice = out
			}
		})
	}
	b.Run("Intersperse/exact", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			combSlice = Intersperse(0, input...)
		}
	})
	b.Run("Intersperse/appendLoop", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			out := make([]interface{}, 0, 2*len(input)-1)
			for j, n := range input {
				if j != 0 {
					out = append(out, 0)
				}
				out = append(out, n)
			}
			combSlice = out
		}
	})
}
