package fpgo

import (
	"errors"
	"math/rand"
	"strconv"
	"testing"
	"testing/quick"

	"github.com/stretchr/testify/assert"
)

func TestCombinatorMaybe(t *testing.T) {
	calls := 0
	fallback := func() interface{} { calls++; return 42 }
	assert.Equal(t, 0, MaybeOrElse(Maybe.Just(0), fallback))
	assert.Zero(t, calls)
	assert.Equal(t, 42, MaybeOrElse(nil, fallback))
	assert.Equal(t, 1, calls)

	convert := func(n interface{}) MaybeDef {
		return Maybe.Just(strconv.Itoa(*n.(*int)))
	}
	for _, m := range []MaybeDef{nil, None, Maybe.Just((*int)(nil))} {
		out := MaybeFlatMap(m, convert)
		assert.False(t, out.IsPresent())
		assert.Equal(t, "missing", out.Or("missing"))
	}
	zero := 0
	assert.Equal(t, "0", MaybeFlatMap(Maybe.Just(&zero), convert).Unwrap())
	absent := MaybeFlatMap(Maybe.Just(0), func(interface{}) MaybeDef { return None })
	assert.Same(t, &zero, MaybeOrElse(absent, func() interface{} { return &zero }))
}

func TestCombinatorMapAccum(t *testing.T) {
	offset := func(pos, word interface{}) (interface{}, interface{}) {
		return pos.(int) + len(word.(string)), strconv.Itoa(pos.(int)) + ":" + word.(string)
	}
	end, labels := MapAccum(offset, 3, "go", "", "fp")
	assert.Equal(t, 7, end)
	assert.Equal(t, []interface{}{"3:go", "5:", "5:fp"}, labels)
	end, labels = MapAccum(offset, 3)
	assert.Equal(t, 3, end)
	assert.Equal(t, []interface{}{}, labels)
}

func TestCombinatorZipWith(t *testing.T) {
	calls := 0
	pair := func(a, b interface{}) interface{} {
		calls++
		return string(a.([]byte)) + strconv.Itoa(b.(int))
	}
	keys := []interface{}{[]byte("a"), []byte("a"), []byte("b")}
	for _, tc := range []struct {
		a, b []interface{}
		err  error
	}{
		{nil, nil, ErrZipEmptyList}, {nil, []interface{}{1}, ErrZipEmptyList},
		{keys, nil, ErrZipEmptyList}, {keys, []interface{}{1}, ErrZipLengthMismatch},
		{keys[:1], []interface{}{1, 2}, ErrZipLengthMismatch},
	} {
		out, err := ZipWith(pair, tc.a, tc.b)
		assert.Same(t, tc.err, err)
		assert.Nil(t, out)
	}
	assert.Zero(t, calls)
	out, err := ZipWith(pair, keys, []interface{}{2, 0, 2})
	assert.NoError(t, err)
	assert.Equal(t, []interface{}{"a2", "a0", "b2"}, out)
	assert.Equal(t, 3, calls)
}

func TestCombinatorPartitionMap(t *testing.T) {
	var visited []interface{}
	parse := func(s interface{}) (interface{}, interface{}, bool) {
		visited = append(visited, s)
		n, err := strconv.Atoi(s.(string))
		return n, s, err == nil
	}
	input := []interface{}{"x", "0", "y", "2", "2", "z"}
	valid, invalid := PartitionMap(parse, input...)
	assert.Equal(t, input, visited)
	assert.Equal(t, []interface{}{0, 2, 2}, valid)
	_ = append(valid, 99) // Appending to the left must not overwrite the right.
	assert.Equal(t, []interface{}{"x", "y", "z"}, invalid)
	valid, invalid = PartitionMap(parse)
	assert.Equal(t, []interface{}{}, valid)
	assert.Equal(t, []interface{}{}, invalid)
	left, right := PartitionMap(func(n interface{}) (interface{}, interface{}, bool) { return nil, nil, n == 0 }, 1, 0)
	assert.Equal(t, []interface{}{nil}, left)
	assert.Equal(t, []interface{}{nil}, right)
}

func TestCombinatorStateAndPartitionLaws(t *testing.T) {
	law := func(values []int, seed int) bool {
		input := make([]interface{}, len(values))
		for i, n := range values {
			input[i] = n
		}
		add := func(s, n interface{}) interface{} { return s.(int) + n.(int) }
		end, before := MapAccum(func(s, n interface{}) (interface{}, interface{}) { return add(s, n), s }, seed, input...)
		scan := Scan(add, seed, input...)
		if end != scan[len(input)] || !assert.ObjectsAreEqual(before, scan[:len(input)]) {
			return false
		}
		even := func(n interface{}) bool { return n.(int)%2 == 0 }
		a, b := PartitionMap(func(n interface{}) (interface{}, interface{}, bool) { return n, n, even(n) }, input...)
		want := Partition(even, input...)
		return assert.ObjectsAreEqual(a, want[0]) && assert.ObjectsAreEqual(b, want[1])
	}
	if err := quick.Check(law, &quick.Config{Rand: rand.New(rand.NewSource(2))}); err != nil {
		t.Fatal(err)
	}
}

func TestCombinatorPartialMapping(t *testing.T) {
	var visited []interface{}
	parse := func(s interface{}) (interface{}, bool) {
		visited = append(visited, s)
		n, err := strconv.Atoi(s.(string))
		return n, err == nil
	}
	input := []interface{}{"bad", "0", "7", "7"}
	assert.Equal(t, []interface{}{0, 7, 7}, FilterMap(parse, input...))
	assert.Equal(t, input, visited)
	visited = nil
	first, ok := FindMap(parse, input...)
	assert.True(t, ok)
	assert.Equal(t, 0, first)
	assert.Equal(t, []interface{}{"bad", "0"}, visited)

	keepNil := func(interface{}) (interface{}, bool) { return nil, true }
	assert.Equal(t, []interface{}{nil}, FilterMap(keepNil, 1))
	ptr, ok := FindMap(keepNil, 1)
	assert.True(t, ok)
	assert.Nil(t, ptr)
	miss := func(interface{}) (interface{}, bool) { return "discard", false }
	assert.Equal(t, []interface{}{}, FilterMap(miss, 1, 2))
	value, ok := FindMap(miss, 1, 2)
	assert.False(t, ok)
	assert.Nil(t, value)
}

func TestCombinatorFilterMapChangingDensity(t *testing.T) {
	input := []interface{}{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
	var visited []interface{}
	got := FilterMap(func(v interface{}) (interface{}, bool) {
		visited = append(visited, v)
		n := v.(int)
		return strconv.Itoa(n), n == 0 || n >= 7
	}, input...)
	assert.Equal(t, []interface{}{"0", "7", "8", "9", "10", "11"}, got)
	assert.Equal(t, input, visited)
}

func TestCombinatorTryMap(t *testing.T) {
	values, err := TryMap(func(s interface{}) (interface{}, error) {
		return strconv.Atoi(s.(string))
	}, "0", "-3", "1")
	assert.NoError(t, err)
	assert.Equal(t, []interface{}{0, -3, 1}, values)

	failure := errors.New("invalid")
	var visited []int
	result, err := TryMap(func(v interface{}) (interface{}, error) {
		n := v.(int)
		visited = append(visited, n)
		if n < 0 {
			return "discard", failure
		}
		return strconv.Itoa(n), nil
	}, 1, -2, 3)
	assert.Nil(t, result)
	assert.Same(t, failure, err)
	assert.Equal(t, []int{1, -2}, visited)
}

func TestCombinatorFolds(t *testing.T) {
	var visited []int
	got := ReduceWhile(func(sum, n interface{}) (interface{}, bool) {
		visited = append(visited, n.(int))
		next := sum.(int) + n.(int)
		return next, next < 3
	}, 0, 1, 2, 4)
	assert.Equal(t, 3, got)
	assert.Equal(t, []int{1, 2}, visited)
	assert.Equal(t, []interface{}{"x", "x1", "x12"}, Scan(func(s, n interface{}) interface{} {
		return s.(string) + strconv.Itoa(n.(int))
	}, "x", 1, 2))
}

func TestCombinatorEmpty(t *testing.T) {
	unexpected := func(interface{}) (interface{}, bool) { panic("unexpected call") }
	assert.Equal(t, []interface{}{}, FilterMap(unexpected))
	value, ok := FindMap(unexpected)
	assert.False(t, ok)
	assert.Nil(t, value)
	values, err := TryMap(func(interface{}) (interface{}, error) { panic("unexpected call") })
	assert.NoError(t, err)
	assert.Equal(t, []interface{}{}, values)
	assert.Equal(t, 42, ReduceWhile(func(interface{}, interface{}) (interface{}, bool) { panic("unexpected call") }, 42))
	assert.Equal(t, []interface{}{42}, Scan(func(interface{}, interface{}) interface{} { panic("unexpected call") }, 42))
}

func TestCombinatorLaws(t *testing.T) {
	pick := func(n interface{}) (interface{}, bool) { return n.(int) / 2, n.(int)%2 == 0 }
	step := func(acc, n interface{}) interface{} { return acc.(int) - n.(int) }
	law := func(values []int, seed int) bool {
		input := make([]interface{}, len(values))
		for i, value := range values {
			input[i] = value
		}
		all := FilterMap(pick, input...)
		first, found := FindMap(pick, input...)
		if found != (len(all) > 0) || (found && first != all[0]) {
			return false
		}
		scan := Scan(step, seed, input...)
		fold := Reduce(step, seed, input...)
		full := ReduceWhile(func(acc, n interface{}) (interface{}, bool) { return step(acc, n), true }, seed, input...)
		return len(scan) == len(input)+1 && scan[0] == seed && scan[len(input)] == fold && full == fold
	}
	if err := quick.Check(law, &quick.Config{Rand: rand.New(rand.NewSource(1))}); err != nil {
		t.Fatal(err)
	}
}
