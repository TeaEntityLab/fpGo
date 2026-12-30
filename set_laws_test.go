package fpgo

import (
	"bytes"
	"math/rand"
	"reflect"
	"testing"
	"testing/quick"
)

func TestSetEmptyExpansion(t *testing.T) {
	// An empty outer slice supplies zero sets, not one empty set.
	for _, lists := range [][][]byte{nil, {}} {
		if got := Difference(lists...); got == nil || len(got) != 0 {
			t.Fatalf("Difference with no sets: %#v", got)
		}
		if got := Intersection(lists...); got == nil || len(got) != 0 {
			t.Fatalf("Intersection with no sets: %#v", got)
		}
	}
	if got := IntersectionForInterface([][]interface{}{}...); got == nil || len(got) != 0 {
		t.Fatalf("IntersectionForInterface with no sets: %#v", got)
	}
}

// A byte membership table is independent of both the scan and the map index.
func setOperationsLaw(first, second, third []byte) bool {
	var membership [256]byte
	for _, v := range second {
		membership[v] |= 1
	}
	for _, v := range third {
		membership[v] |= 2
	}
	var difference, intersection []byte
	for _, v := range first {
		switch membership[v] {
		case 0:
			difference = append(difference, v)
		case 3:
			intersection = append(intersection, v)
		}
		membership[v] = 4 // already emitted or excluded
	}
	a, b, c := first, second, third
	return reflect.DeepEqual(Difference(a, b, c), difference) &&
		reflect.DeepEqual(Intersection(a, b, c), intersection)
}

func TestSetOperationsLaw(t *testing.T) {
	for _, size := range []int{255, 256, 257} {
		a := bytes.Repeat([]byte{3, 1, 7, 0, 3, 5, 9, 4}, 33)[:size]
		b := bytes.Repeat([]byte{5, 3, 1, 1}, 65)[:size]
		for _, c := range [][]byte{nil, {1, 3, 4, 3}, b} {
			if !setOperationsLaw(a, b, c) || !setOperationsLaw(a, c, b) {
				t.Fatalf("set order or membership changed at size %d, third length %d", size, len(c))
			}
		}
	}
	if err := quick.Check(setOperationsLaw, &quick.Config{Rand: rand.New(rand.NewSource(6))}); err != nil {
		t.Fatal(err)
	}
}
