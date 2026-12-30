package fpgo

import (
	"errors"
	"testing"
)

var (
	lawLeft, lawRight []byte
	lawSum            byte
)

// Compare equivalent expressions on pure callbacks. Byte arithmetic wraps
// identically on both branches and avoids per-result integer boxing costs.
func BenchmarkFunctionalLaws(b *testing.B) {
	input := make([]byte, 256)
	for i := range input {
		input[i] = byte(i)
	}
	add := func(v byte) byte { return v + 7 }
	double := func(v byte) byte { return v * 2 }
	combined := func(v byte) byte { return double(add(v)) }
	b.Run("Map/twoPass", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			lawLeft = Map(double, Map(add, input...)...)
		}
	})
	b.Run("Map/fused", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			lawLeft = Map(combined, input...)
		}
	})
	low := func(v byte, _ int) bool { return v < 128 }
	even := func(v byte, _ int) bool { return v%2 == 0 }
	both := func(v byte, _ int) bool { return low(v, 0) && even(v, 0) }
	b.Run("Filter/twoPass", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			lawLeft = Filter(even, Filter(low, input...)...)
		}
	})
	b.Run("Filter/fused", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			lawLeft = Filter(both, input...)
		}
	})
	b.Run("Split/filterReject", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			lawLeft, lawRight = Filter(even, input...), Reject(even, input...)
		}
	})
	isEven := func(v byte) bool { return even(v, 0) }
	b.Run("Split/partition", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			parts := Partition(isEven, input...)
			lawLeft, lawRight = parts[0], parts[1]
		}
	})
	failure := errors.New("stop")
	sum := func(s, v byte) byte { return s + v }
	for _, tc := range []struct {
		name string
		stop int
	}{{"early", 7}, {"full", 256}} {
		convert := func(v byte) (byte, error) {
			if int(v) == tc.stop {
				return byte(99), failure
			}
			return v ^ 0x55, nil
		}
		step := func(s, v byte) (byte, error) {
			n, err := convert(v)
			if err != nil {
				return 0, err
			}
			return sum(s, n), nil
		}
		b.Run("Try/"+tc.name+"/mapThenReduce", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				mapped, err := TryMap(convert, input...)
				if err != nil {
					lawSum, combErr = 0, err
					continue
				}
				lawSum, combErr = Reduce(sum, byte(7), mapped...), nil
			}
		})
		b.Run("Try/"+tc.name+"/tryReduce", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				lawSum, combErr = TryReduce(step, byte(7), input...)
			}
		})
	}
}
