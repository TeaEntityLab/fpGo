package fpgo

import (
	"errors"
	"strconv"
	"testing"
)

var (
	combSlice []int
	combValue int
	combOK    bool
	combErr   error
	combOther []int
	combMaybe MaybeDef[int]
)

func BenchmarkComposition(b *testing.B) {
	present := JustGenerics(1)
	missing := MaybeFlatMap(JustGenerics((*int)(nil)), func(p *int) MaybeDef[int] { return JustGenerics(*p) })
	fallback := func() int { return len(strconv.Itoa(12345)) }
	double := func(n int) MaybeDef[int] { return JustGenerics(n * 2) }
	for _, tc := range []struct {
		name string
		m    MaybeDef[int]
	}{{"present", present}, {"missing", missing}} {
		b.Run("MaybeOrElse/"+tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				combValue = MaybeOrElse(tc.m, fallback)
			}
		})
		b.Run("OrEager/"+tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				combValue = tc.m.Or(fallback())
			}
		})
		b.Run("MaybeFlatMap/"+tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				combMaybe = MaybeFlatMap(tc.m, double)
			}
		})
	}

	input := make([]int, 256)
	for i := range input {
		input[i] = i
	}
	step := func(s, n int) (int, int) { return s + n, s }
	b.Run("MapAccum/fused", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			combValue, combSlice = MapAccum(step, 0, input...)
		}
	})
	b.Run("MapAccum/loop", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			s, out := 0, make([]int, len(input))
			for j, n := range input {
				s, out[j] = step(s, n)
			}
			combValue, combSlice = s, out
		}
	})
	add := func(a, b int) int { return a + b }
	b.Run("ZipWith/pairs", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			combSlice, combErr = ZipWith(add, input, input)
		}
	})
	b.Run("ZipWith/loop", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			out := make([]int, len(input))
			for j, n := range input {
				out[j] = add(n, input[j])
			}
			combSlice = out
		}
	})
	inc := func(n int) int { return n + 1 }
	dec := func(n int) int { return n - 1 }
	for _, tc := range []struct {
		name string
		mask int
	}{{"balanced", 1}, {"allLeft", 0}} {
		left := func(n int) bool { return n&tc.mask == 0 }
		split := func(n int) (int, int, bool) {
			if left(n) {
				return inc(n), 0, true
			}
			return 0, dec(n), false
		}
		b.Run("PartitionMap/"+tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				combSlice, combOther = PartitionMap(split, input...)
			}
		})
		b.Run("PartitionThenMap/"+tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				parts := Partition(left, input...)
				combSlice, combOther = Map(inc, parts[0]...), Map(dec, parts[1]...)
			}
		})
	}
}

func BenchmarkCombinators(b *testing.B) {
	input := make([]int, 256)
	for i := range input {
		input[i] = i + 1
	}
	even := func(n int) (int, bool) { return n * 2, n%2 == 0 }
	b.Run("FilterMap/fused", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			combSlice = FilterMap(even, input...)
		}
	})
	b.Run("FilterMap/composed", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			kept := Filter(func(n, _ int) bool { return n%2 == 0 }, input...)
			combSlice = Map(func(n int) int { return n * 2 }, kept...)
		}
	})
	b.Run("FilterMap/loop", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			out := make([]int, 0, len(input))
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
		find := func(n int) (int, bool) { return n * 2, n == tc.stop }
		try := func(n int) (int, error) {
			if n == tc.stop {
				return 0, failure
			}
			return n * 2, nil
		}
		step := func(sum, n int) (int, bool) { return sum + n, n != tc.stop }
		b.Run("FindMap/"+tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				combValue, combOK = FindMap(find, input...)
			}
		})
		b.Run("FindMap/"+tc.name+"/loop", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				var value int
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
				out := make([]int, len(input))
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
				sum := 0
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

	add := func(sum, n int) int { return sum + n }
	b.Run("Scan/fold", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			combSlice = Scan(add, 0, input...)
		}
	})
	b.Run("Scan/loop", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			out := make([]int, len(input)+1)
			for j, n := range input {
				out[j+1] = add(out[j], n)
			}
			combSlice = out
		}
	})
}
