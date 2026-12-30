package fpgo

import (
	"errors"
	"testing"
)

var (
	combSlice []interface{}
	combValue interface{}
	combOK    bool
	combErr   error
)

func BenchmarkCombinators(b *testing.B) {
	input := make([]interface{}, 256)
	for i := range input {
		input[i] = i + 1
	}
	even := func(n interface{}) (interface{}, bool) { return n.(int) * 2, n.(int)%2 == 0 }
	b.Run("FilterMap/fused", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			combSlice = FilterMap(even, input...)
		}
	})
	b.Run("FilterMap/composed", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			kept := Filter(func(n interface{}, _ int) bool { return n.(int)%2 == 0 }, input...)
			combSlice = Map(func(n interface{}) interface{} { return n.(int) * 2 }, kept...)
		}
	})
	b.Run("FilterMap/loop", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			out := make([]interface{}, 0, len(input))
			for _, n := range input {
				if v, ok := even(n); ok {
					out = append(out, v)
				}
			}
			combSlice = out
		}
	})

	failure := errors.New("stop")
	for _, tc := range []struct {
		name string
		stop int
	}{{"early", 8}, {"full", 257}} {
		find := func(n interface{}) (interface{}, bool) { return n.(int) * 2, n.(int) == tc.stop }
		try := func(n interface{}) (interface{}, error) {
			if n.(int) == tc.stop {
				return 0, failure
			}
			return n.(int) * 2, nil
		}
		step := func(sum, n interface{}) (interface{}, bool) { return sum.(int) + n.(int), n.(int) != tc.stop }
		b.Run("FindMap/"+tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				combValue, combOK = FindMap(find, input...)
			}
		})
		b.Run("FindMap/"+tc.name+"/loop", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				var value interface{}
				var found bool
				for _, n := range input {
					if v, ok := find(n); ok {
						value, found = v, true
						break
					}
				}
				combValue, combOK = value, found
			}
		})
		b.Run("TryMap/"+tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				combSlice, combErr = TryMap(try, input...)
			}
		})
		b.Run("TryMap/"+tc.name+"/loop", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				out := make([]interface{}, len(input))
				var err error
				for j, n := range input {
					out[j], err = try(n)
					if err != nil {
						out = nil
						break
					}
				}
				combSlice, combErr = out, err
			}
		})
		b.Run("ReduceWhile/"+tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				combValue = ReduceWhile(step, 0, input...)
			}
		})
		b.Run("ReduceWhile/"+tc.name+"/loop", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				var sum interface{} = 0
				for _, n := range input {
					var more bool
					sum, more = step(sum, n)
					if !more {
						break
					}
				}
				combValue = sum
			}
		})
	}

	add := func(sum, n interface{}) interface{} { return sum.(int) + n.(int) }
	b.Run("Scan/fold", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			combSlice = Scan(add, 0, input...)
		}
	})
	b.Run("Scan/loop", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			out := make([]interface{}, len(input)+1)
			out[0] = 0
			for j, n := range input {
				out[j+1] = add(out[j], n)
			}
			combSlice = out
		}
	})
}
