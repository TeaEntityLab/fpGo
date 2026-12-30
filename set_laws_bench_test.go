package fpgo

import (
	"strconv"
	"testing"
)

// Keep duplicates and overlap comparable on both sides of the index threshold.
func BenchmarkSetOperations(b *testing.B) {
	for _, size := range []int{255, 256, 512} {
		first, second := make([]byte, size), make([]byte, size)
		for i := range first {
			first[i], second[i] = byte(i%192), byte(i%192+64)
		}
		a, other := lawInput(first), lawInput(second)
		b.Run("Difference/"+strconv.Itoa(size), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				lawLeft = Difference(a, other)
			}
		})
		b.Run("Intersection/"+strconv.Itoa(size), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				lawLeft = Intersection(a, other)
			}
		})
	}
}
