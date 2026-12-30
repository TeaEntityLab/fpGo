package fpgo

import (
	"bytes"
	"errors"
	"math/rand"
	"reflect"
	"testing"
	"testing/quick"
)

func TestMaybeLaws(t *testing.T) {
	law := func(n int, absent bool) bool {
		value := &n
		if absent {
			value = nil
		}
		m := JustGenerics(value)
		calls := 0
		half := func(p *int) MaybeDef[*int] {
			calls++
			if *p%2 != 0 {
				return JustGenerics((*int)(nil))
			}
			x := *p / 2
			return JustGenerics(&x)
		}
		nonnegative := func(p *int) MaybeDef[*int] {
			calls++
			if *p < 0 {
				return JustGenerics((*int)(nil))
			}
			return JustGenerics(p)
		}
		id := m.Map(func(p *int) *int { calls++; return p })
		left := m.FlatMap(half).FlatMap(nonnegative)
		right := MaybeFlatMap(m, func(p *int) MaybeDef[*int] {
			return MaybeFlatMap(half(p), nonnegative)
		})
		if id.Unwrap() != value || id.IsPresent() == absent {
			return false
		}
		// Map runs once and each association runs half once. Only even
		// inputs reach nonnegative in the two associations.
		wantCalls := 0
		if !absent {
			wantCalls = 3
			if n%2 == 0 {
				wantCalls += 2
			}
		}
		if calls != wantCalls {
			return false
		}
		present := !absent && n%2 == 0 && n >= 0
		if left.IsPresent() != present || right.IsPresent() != present {
			return false
		}
		fallbacks := 0
		got := MaybeOrElse(right, func() *int { fallbacks++; return &n })
		if !present {
			return got == &n && fallbacks == 1
		}
		return fallbacks == 0 && *got == n/2 && *left.Unwrap() == n/2
	}
	if !law(0, false) || !law(0, true) {
		t.Fatal("present zero and absence must be distinct")
	}
	if err := quick.Check(law, &quick.Config{Rand: rand.New(rand.NewSource(5))}); err != nil {
		t.Fatal(err)
	}
}

func TestFunctionalLaws(t *testing.T) {
	for _, tc := range []struct {
		name string
		law  func([]byte, byte) bool
	}{
		{"MapComposition", mapCompositionLaw},
		{"StableSelection", selectionLaw},
		{"StableDistinct", distinctLaw},
		{"FirstError", firstErrorLaw},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Exercise boundaries that uniform random bytes rarely reach.
			for _, data := range [][]byte{nil, {}, {0}, {1, 0, 1, 255, 0}, {255, 255, 255}} {
				for _, pivot := range []byte{0, 1, 255} {
					if !tc.law(data, pivot) {
						t.Fatalf("input %v, pivot %d", data, pivot)
					}
				}
			}
			if err := quick.Check(tc.law, &quick.Config{Rand: rand.New(rand.NewSource(4))}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func mapCompositionLaw(data []byte, shift byte) bool {
	input := data
	add := func(v byte) byte { return v + shift }
	double := func(v byte) byte { return v * 2 }
	addAll := func(xs ...byte) []byte { return Map(add, xs...) }
	doubleAll := func(xs ...byte) []byte { return Map(double, xs...) }
	want := make([]byte, len(input))
	for i, v := range data {
		want[i] = (v + shift) * 2
	}
	fused := Map(func(v byte) byte { return double(add(v)) }, input...)
	return reflect.DeepEqual(fused, want) &&
		reflect.DeepEqual(Pipe(addAll, doubleAll)(input...), want) &&
		reflect.DeepEqual(Compose(doubleAll, addAll)(input...), want)
}

// Idempotence requires a value-only predicate: filtering changes indices.
func selectionLaw(data []byte, pivot byte) bool {
	input := data
	keep := func(v byte, _ int) bool { return v < pivot }
	yes, no := []byte{}, []byte{}
	for _, v := range data {
		if v < pivot {
			yes = append(yes, v)
		} else {
			no = append(no, v)
		}
	}
	filtered := Filter(keep, input...)
	even := func(v byte, _ int) bool { return v%2 == 0 }
	fused := Filter(func(v byte, _ int) bool { return v < pivot && v%2 == 0 }, input...)
	if !reflect.DeepEqual(fused, Filter(even, filtered...)) {
		return false
	}
	parts := Partition(func(v byte) bool { return v < pivot }, input...)
	return reflect.DeepEqual(filtered, yes) && reflect.DeepEqual(Filter(keep, filtered...), yes) &&
		reflect.DeepEqual(Reject(keep, input...), no) && reflect.DeepEqual(parts, [][]byte{yes, no})
}

func distinctLaw(data []byte, mask byte) bool {
	// Restrict the key space to generate collisions even on short inputs.
	input := make([]byte, len(data))
	want := []byte{}
	var seen [256]bool
	for i, v := range data {
		key := v & mask
		input[i] = key
		if !seen[key] {
			want = append(want, key)
			seen[key] = true
		}
	}
	once := Distinct(input...)
	return reflect.DeepEqual(once, want) && reflect.DeepEqual(Distinct(once...), want)
}

func firstErrorLaw(data []byte, stop byte) bool {
	input := data
	failure := errors.New("stop")
	calls := 0
	convert := func(v byte) (byte, error) {
		calls++
		if v == stop {
			return byte(99), failure
		}
		return v ^ 0x55, nil
	}
	cut := bytes.IndexByte(data, stop)
	mapped, mapErr := TryMap(convert, input...)
	mapCalls := calls
	calls = 0
	total, reduceErr := TryReduce(func(acc, v byte) (byte, error) {
		n, err := convert(v)
		if err != nil {
			return byte(99), err
		}
		return acc + n, nil
	}, byte(7), input...)
	if cut >= 0 {
		return mapErr == failure && reduceErr == failure && mapped == nil && total == 0 && mapCalls == cut+1 && calls == cut+1
	}
	if mapErr != nil || reduceErr != nil || mapCalls != len(data) || calls != len(data) || len(mapped) != len(data) {
		return false
	}
	want := byte(7)
	for i, v := range data {
		if mapped[i] != v^0x55 {
			return false
		}
		want += v ^ 0x55
	}
	return total == want
}
