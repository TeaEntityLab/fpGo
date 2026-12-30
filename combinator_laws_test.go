package fpgo

import (
	"math/rand"
	"reflect"
	"testing"
	"testing/quick"
)

func TestCombinatorDifferential(t *testing.T) {
	for _, tc := range []struct {
		name string
		law  interface{}
	}{
		{"MaybeIdentity", maybeIdentityLaw},
		{"PrefixState", prefixStateLaw},
		{"PartitionMap", partitionMapLaw},
		{"ZipWith", zipWithLaw},
		{"Unfold", unfoldLaw},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := quick.Check(tc.law, &quick.Config{Rand: rand.New(rand.NewSource(6))}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestCombinatorBoundaries(t *testing.T) {
	for _, data := range [][]byte{nil, {}, {0}, {0, 1, 0, 255, 2}} {
		for stop := 0; stop <= len(data); stop++ {
			if !prefixStateLaw(data, stop) {
				t.Fatalf("prefix state: data %v, stop %d", data, stop)
			}
		}
		for _, limit := range []int{-1, 0, 1, len(data), len(data) + 1} {
			if !unfoldLaw(data, limit) {
				t.Fatalf("unfold: data %v, limit %d", data, limit)
			}
		}
		for _, pivot := range []byte{0, 1, 255} {
			if !partitionMapLaw(data, pivot) {
				t.Fatalf("partition: data %v, pivot %d", data, pivot)
			}
		}
		for _, other := range [][]byte{nil, {1, 2}, data} {
			if !zipWithLaw(data, other) || !zipWithLaw(other, data) {
				t.Fatalf("zip: %v and %v", data, other)
			}
		}
	}
}

// Right identity includes typed nil. Left identity requires a present input,
// but the callback itself may produce an absent value.
func maybeIdentityLaw(n int, absent bool) bool {
	unit := func(v interface{}) MaybeDef { return Maybe.Just(v) }
	p := &n
	if absent {
		p = nil
	}
	m := unit(p)
	right := m.FlatMap(unit)
	if right.IsPresent() == absent || (!absent && right.Unwrap() != p) {
		return false
	}
	bind := func(v interface{}) MaybeDef {
		if *v.(*int) < 0 {
			return unit((*int)(nil))
		}
		return unit(v)
	}
	left, direct := MaybeFlatMap(unit(&n), bind), bind(&n)
	return left.IsPresent() == direct.IsPresent() && left.Unwrap() == direct.Unwrap()
}

// An order-sensitive recurrence exposes dropped, repeated and reordered steps.
func prefixStateLaw(data []byte, stop int) bool {
	items := lawInput(data)
	step := func(s interface{}, v interface{}) interface{} { return s.(int)*31 + int(v.(byte)) }
	scan := Scan(step, 7, items...)
	end, before := MapAccum(func(s interface{}, v interface{}) (interface{}, interface{}) {
		return step(s, v), s
	}, 7, items...)
	if len(scan) != len(data)+1 || scan[0] != 7 || before == nil || len(before) != len(data) {
		return false
	}
	cut := int(uint(stop) % uint(len(data)+1)) // len(data) means no early stop
	want, partial, visits := 7, 7, 0
	for i, v := range data {
		if before[i] != want {
			return false
		}
		want = 31*want + int(v)
		if scan[i+1] != want {
			return false
		}
		if i <= cut {
			partial, visits = want, i+1
		}
	}
	calls := 0
	got := ReduceWhile(func(s interface{}, v interface{}) (interface{}, bool) {
		calls++
		return step(s, v), calls <= cut
	}, 7, items...)
	return end == want && got == partial && calls == visits
}

func partitionMapLaw(data []byte, pivot byte) bool {
	left, right := []interface{}{}, []interface{}{}
	for _, v := range data {
		if v <= pivot {
			left = append(left, -int(v))
		} else {
			right = append(right, ^v)
		}
	}
	calls := 0
	a, b := PartitionMap(func(v interface{}) (interface{}, interface{}, bool) {
		calls++
		x := v.(byte)
		return -int(x), ^x, x <= pivot
	}, lawInput(data)...)
	if calls != len(data) || !reflect.DeepEqual(a, left) || !reflect.DeepEqual(b, right) {
		return false
	}
	_ = append(a, 99)
	return reflect.DeepEqual(b, right)
}

func zipWithLaw(a, b []byte) bool {
	calls := 0
	got, err := ZipWith(func(x, y interface{}) interface{} {
		calls++
		return int(x.(byte))<<8 | int(y.(byte))
	}, lawInput(a), lawInput(b))
	if len(a) == 0 || len(b) == 0 {
		return got == nil && err == ErrZipEmptyList && calls == 0
	}
	if len(a) != len(b) {
		return got == nil && err == ErrZipLengthMismatch && calls == 0
	}
	if err != nil || len(got) != len(a) || calls != len(a) {
		return false
	}
	for i, v := range a {
		if got[i] != int(v)*256+int(b[i]) {
			return false
		}
	}
	return true
}

func unfoldLaw(data []byte, limit int) bool {
	calls := 0
	got := Unfold(func(state interface{}) (interface{}, interface{}, bool) {
		calls++
		i := state.(int)
		if i >= len(data) {
			return i, byte(99), false
		}
		return i + 1, data[i], true
	}, 0, limit)
	n := limit
	if n < 0 {
		n = 0
	}
	wantCalls := n
	if n > len(data) {
		n, wantCalls = len(data), len(data)+1
	}
	if got == nil || len(got) != n || calls != wantCalls {
		return false
	}
	for i, v := range got {
		if v != data[i] {
			return false
		}
	}
	return true
}
