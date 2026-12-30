package fpgo

import (
	"errors"
	"runtime"
	"strconv"
	"testing"
)

// Vary one dimension at a time. Inputs and callbacks are built outside the
// timed sub-benchmarks; all branches observe the same values and order.
func BenchmarkWorkload(b *testing.B) {
	b.Run("Size", benchmarkSize)
	b.Run("Keep", benchmarkKeep)
	b.Run("Stop", benchmarkStop)
	b.Run("Payload", benchmarkPayloads)
}

func benchmarkSize(b *testing.B) {
	failure := errors.New("stop")
	for _, n := range []int{0, 1, 8, 64, 256, 4096, 65536} {
		input := make([]int, n)
		for i := range input {
			input[i] = i
		}
		size := strconv.Itoa(n) + "/"
		for _, tc := range []struct {
			name string
			keep bool
		}{{"none", false}, {"all", true}} {
			pick := func(v int) (int, bool) { return v, tc.keep }
			b.Run(size+"FilterMap/"+tc.name, func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					combSlice = FilterMap(pick, input...)
				}
			})
		}
		for _, tc := range []struct {
			name string
			stop int
		}{{"first", 0}, {"success", -1}} {
			if n == 0 && tc.stop == 0 {
				continue // no first element
			}
			convert := func(v int) (int, error) {
				if v == tc.stop {
					return 0, failure
				}
				return v, nil
			}
			b.Run(size+"TryMap/"+tc.name, func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					combSlice, combErr = TryMap(convert, input...)
				}
			})
		}
	}
}

func benchmarkKeep(b *testing.B) {
	// Multiplication by 37 permutes each block of 100, giving exact rates.
	input := make([]int, 10000)
	for i := range input {
		input[i] = i * 37 % 100
	}
	for _, rate := range []int{0, 1, 50, 99, 100} {
		prefix := strconv.Itoa(rate) + "/"
		keep := func(v int, _ int) bool { return v < rate }
		inc := func(v int) int { return v + 1 }
		pick := func(v int) (int, bool) { return inc(v), keep(v, 0) }
		split := func(v int) (int, int, bool) { return inc(v), v, keep(v, 0) }
		b.Run(prefix+"FilterMap", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				combSlice = FilterMap(pick, input...)
			}
		})
		b.Run(prefix+"FilterThenMap", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				combSlice = Map(inc, Filter(keep, input...)...)
			}
		})
		b.Run(prefix+"GrowLoop", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				out := []int{}
				for _, v := range input {
					if x, ok := pick(v); ok {
						out = append(out, x)
					}
				}
				combSlice = out
			}
		})
		b.Run(prefix+"PartitionMap", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				combSlice, combOther = PartitionMap(split, input...)
			}
		})
	}
}

// Contrast clustered matches with the evenly spaced Keep workloads.
func BenchmarkMappingOrder(b *testing.B) {
	input := make([]int, 10000)
	for i := range input {
		input[i] = i
	}
	for _, tc := range []struct {
		name string
		keep func(int) bool
	}{
		{"front", func(i int) bool { return i < 100 }},
		{"back", func(i int) bool { return i >= 9900 }},
		{"denseTail", func(i int) bool { return i == 0 || i >= 100 }},
	} {
		pick := func(v int) (int, bool) { return v, tc.keep(v) }
		b.Run(tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				combSlice = FilterMap(pick, input...)
			}
		})
	}
}

func BenchmarkPartitionMapWidths(b *testing.B) {
	input := make([]int, 10000)
	for i := range input {
		input[i] = i * 37 % 100
	}
	type record [4]uint64
	for _, rate := range []int{1, 50, 99} {
		split := func(v int) (byte, record, bool) {
			return byte(v), record{uint64(v)}, v < rate
		}
		b.Run(strconv.Itoa(rate), func(b *testing.B) {
			var left []byte
			var right []record
			for i := 0; i < b.N; i++ {
				left, right = PartitionMap(split, input...)
			}
			runtime.KeepAlive(left)
			runtime.KeepAlive(right)
		})
	}
}

func benchmarkStop(b *testing.B) {
	const size = 4096
	input := make([]int, size)
	for i := range input {
		input[i] = i
	}
	failure := errors.New("stop")
	for _, tc := range []struct {
		name string
		stop int
	}{{"first", 0}, {"middle", size / 2}, {"last", size - 1}, {"never", -1}} {
		words := make([]string, size)
		for i := range words {
			words[i] = strconv.Itoa(i)
		}
		if tc.stop >= 0 {
			words[tc.stop] = "bad"
		}
		find := func(v int) (int, bool) { return v, v == tc.stop }
		convert := func(v int) (int, error) {
			if v == tc.stop {
				return 0, failure
			}
			return v, nil
		}
		step := func(s, v int) (int, bool) { return s + v, v != tc.stop }
		fold := func(s, v int) (int, error) {
			if v == tc.stop {
				return 0, failure
			}
			return s + v, nil
		}
		parse := func(v string) (int, error) { return strconv.Atoi(v) }
		b.Run(tc.name+"/FindMap", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				combValue, combOK = FindMap(find, input...)
			}
		})
		b.Run(tc.name+"/ReduceWhile", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				combValue = ReduceWhile(step, 0, input...)
			}
		})
		b.Run(tc.name+"/TryReduce", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				combValue, combErr = TryReduce(fold, 0, input...)
			}
		})
		b.Run(tc.name+"/TryMap", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				combSlice, combErr = TryMap(convert, input...)
			}
		})
		b.Run(tc.name+"/TryMapParse", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				combSlice, combErr = TryMap(parse, words...)
			}
		})
		b.Run(tc.name+"/ParseLoop", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				out := make([]int, len(words))
				var err error
				for j, word := range words {
					out[j], err = parse(word)
					if err != nil {
						out = nil
						break
					}
				}
				combSlice, combErr = out, err
			}
		})
	}
}

func benchmarkPayloads(b *testing.B) {
	const size = 4096
	type record struct{ fields [4]uint64 }
	bytes := make([]byte, size)
	ints := make([]int, size)
	words := make([]string, size)
	records := make([]record, size)
	pointers := make([]*record, size)
	for i := range ints {
		bytes[i], ints[i], words[i] = byte(i), i, strconv.Itoa(i)
		r := record{fields: [4]uint64{uint64(i)}}
		records[i], pointers[i] = r, &r
	}
	benchmarkPayload(b, "byte", bytes)
	benchmarkPayload(b, "int", ints)
	benchmarkPayload(b, "string", words)
	benchmarkPayload(b, "record32", records)
	benchmarkPayload(b, "pointer", pointers)
}

// Pass values through unchanged to isolate result storage from conversion.
func benchmarkPayload[T any](b *testing.B, name string, input []T) {
	for _, tc := range []struct {
		name string
		keep bool
	}{{"none", false}, {"all", true}} {
		pick := func(v T) (T, bool) { return v, tc.keep }
		b.Run(name+"/"+tc.name, func(b *testing.B) {
			var result []T
			for i := 0; i < b.N; i++ {
				result = FilterMap(pick, input...)
			}
			runtime.KeepAlive(result)
		})
	}
}
