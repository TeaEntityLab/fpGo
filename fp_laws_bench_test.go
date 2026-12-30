package fpgo

import (
	"errors"
	"testing"
)

var (
	lawLeft, lawRight []interface{}
	lawSum            interface{}
)

// Compare equivalent expressions on pure callbacks. Byte arithmetic wraps
// identically on both branches and avoids per-result integer boxing costs.
func BenchmarkFunctionalLaws(b *testing.B) {
	input := make([]interface{}, 256)
	for i := range input {
		input[i] = byte(i)
	}
	add := func(v interface{}) interface{} { return v.(byte) + 7 }
	double := func(v interface{}) interface{} { return v.(byte) * 2 }
	combined := func(v interface{}) interface{} { return double(add(v)) }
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
	low := func(v interface{}, _ int) bool { return v.(byte) < 128 }
	even := func(v interface{}, _ int) bool { return v.(byte)%2 == 0 }
	both := func(v interface{}, _ int) bool { return low(v, 0) && even(v, 0) }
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
	isEven := func(v interface{}) bool { return even(v, 0) }
	b.Run("Split/partition", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			parts := Partition(isEven, input...)
			lawLeft, lawRight = parts[0], parts[1]
		}
	})
	failure := errors.New("stop")
	sum := func(s, v interface{}) interface{} { return s.(byte) + v.(byte) }
	for _, tc := range []struct {
		name string
		stop int
	}{{"early", 7}, {"full", 256}} {
		convert := func(v interface{}) (interface{}, error) {
			if int(v.(byte)) == tc.stop {
				return byte(99), failure
			}
			return v.(byte) ^ 0x55, nil
		}
		step := func(s, v interface{}) (interface{}, error) {
			n, err := convert(v)
			if err != nil {
				return nil, err
			}
			return sum(s, n), nil
		}
		b.Run("Try/"+tc.name+"/mapThenReduce", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				mapped, err := TryMap(convert, input...)
				if err != nil {
					lawSum, combErr = nil, err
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
