package fpgo

import (
	"bytes"
	"testing"
)

func FuzzMaybeLaws(f *testing.F) {
	f.Add(0, true)
	f.Add(0, false)
	f.Add(-1, false)
	f.Fuzz(func(t *testing.T, n int, absent bool) {
		if !maybeIdentityLaw(n, absent) {
			t.Fatal("Maybe binding changed presence or pointer identity")
		}
	})
}

func FuzzMapAccum(f *testing.F) {
	f.Add([]byte{}, 0)
	f.Add([]byte{3, 0, 1}, 0)
	f.Add([]byte{3, 0, 1}, 2)
	f.Add([]byte{3, 0, 1}, 3)
	f.Fuzz(func(t *testing.T, data []byte, stop int) {
		if len(data) > 4096 {
			t.Skip()
		}
		if !prefixStateLaw(data, stop) {
			t.Fatal("Scan, MapAccum or ReduceWhile disagrees with the prefix loop")
		}
	})
}

func FuzzPartitionMap(f *testing.F) {
	f.Add([]byte{}, byte(0))
	f.Add([]byte{3, 1, 1, 2}, byte(1))
	f.Add(bytes.Repeat([]byte{1}, 257), byte(0))
	f.Add(bytes.Repeat([]byte{1}, 257), byte(255))
	f.Fuzz(func(t *testing.T, data []byte, pivot byte) {
		if len(data) > 4096 {
			t.Skip()
		}
		if !partitionMapLaw(data, pivot) {
			t.Fatal("PartitionMap changed routing, order, call count or append isolation")
		}
	})
}

func FuzzZipWith(f *testing.F) {
	f.Add([]byte{}, []byte{1})
	f.Add([]byte{1, 1}, []byte{3, 4})
	f.Add([]byte{1, 1}, []byte{3})
	f.Fuzz(func(t *testing.T, a, b []byte) {
		if len(a) > 4096 || len(b) > 4096 {
			t.Skip()
		}
		if !zipWithLaw(a, b) || !zipWithLaw(b, a) {
			t.Fatal("ZipWith changed pair order, error precedence or callback count")
		}
	})
}

func FuzzUnfold(f *testing.F) {
	f.Add([]byte{1}, -1)
	f.Add([]byte{}, 0)
	f.Add([]byte{0, 255}, 2)
	f.Add(bytes.Repeat([]byte{7}, 65), 66)
	f.Fuzz(func(t *testing.T, data []byte, limit int) {
		if len(data) > 4096 {
			t.Skip()
		}
		if !unfoldLaw(data, limit) {
			t.Fatal("Unfold changed output or stopped at the wrong step")
		}
	})
}

func FuzzSetOperations(f *testing.F) {
	f.Add([]byte{}, []byte{}, []byte{})
	f.Add([]byte{2, 1, 0, 2}, []byte{1, 2}, []byte{2})
	f.Add(bytes.Repeat([]byte{1, 2, 3, 0}, 64), bytes.Repeat([]byte{2, 3}, 128), []byte{3, 3, 1})
	f.Fuzz(func(t *testing.T, a, b, c []byte) {
		if len(a) > 4096 || len(b) > 4096 || len(c) > 4096 {
			t.Skip()
		}
		if !setOperationsLaw(a, b, c) {
			t.Fatal("Difference or Intersection disagrees with byte membership")
		}
	})
}
