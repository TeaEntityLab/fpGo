package fpgo

import (
	"bytes"
	"testing"
)

func FuzzFunctionalLaws(f *testing.F) {
	f.Add([]byte{}, byte(0))
	f.Add([]byte{0, 1, 0, 255}, byte(0))
	f.Add([]byte{255, 2, 1, 2, 255}, byte(1))
	f.Add([]byte{1, 2, 3, 4}, byte(4))
	f.Add(bytes.Repeat([]byte{1, 3, 7, 31}, 128), byte(255))
	f.Fuzz(func(t *testing.T, data []byte, pivot byte) {
		if len(data) > 4096 {
			t.Skip()
		}
		if !mapCompositionLaw(data, pivot) {
			t.Fatal("Map fusion or Pipe/Compose order changed")
		}
		if !selectionLaw(data, pivot) {
			t.Fatal("filtering or partitioning changed membership or order")
		}
		if !distinctLaw(data, pivot) {
			t.Fatal("Distinct must keep first occurrences in order")
		}
		if !firstErrorLaw(data, pivot) {
			t.Fatal("TryMap or TryReduce disagrees with the first error position")
		}
	})
}
