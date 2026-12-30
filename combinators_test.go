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
	fallback := func() int { calls++; return 42 }
	assert.Equal(t, 0, MaybeOrElse(JustGenerics(0), fallback))
	assert.Zero(t, calls)
	assert.Equal(t, 42, MaybeOrElse(nil, fallback))
	assert.Equal(t, 1, calls)

	convert := func(n *int) MaybeDef[string] {
		return JustGenerics(strconv.Itoa(*n))
	}
	for _, m := range []MaybeDef[*int]{nil, JustGenerics((*int)(nil))} {
		out := MaybeFlatMap(m, convert)
		assert.False(t, out.IsPresent())
		assert.Equal(t, "missing", out.Or("missing"))
	}
	zero := 0
	assert.Equal(t, "0", MaybeFlatMap(JustGenerics(&zero), convert).Unwrap())
	absent := MaybeFlatMap(JustGenerics(0), func(int) MaybeDef[*int] {
		return JustGenerics((*int)(nil))
	})
	assert.Same(t, &zero, MaybeOrElse(absent, func() *int { return &zero }))
}

func TestCombinatorMapAccum(t *testing.T) {
	offset := func(pos int, word string) (int, string) {
		return pos + len(word), strconv.Itoa(pos) + ":" + word
	}
	end, labels := MapAccum(offset, 3, "go", "", "fp")
	assert.Equal(t, 7, end)
	assert.Equal(t, []string{"3:go", "5:", "5:fp"}, labels)
	end, labels = MapAccum(offset, 3)
	assert.Equal(t, 3, end)
	assert.Equal(t, []string{}, labels)
}

func TestCombinatorZipWith(t *testing.T) {
	calls := 0
	pair := func(a []byte, b int) string {
		calls++
		return string(a) + strconv.Itoa(b)
	}
	keys := [][]byte{{'a'}, {'a'}, {'b'}}
	for _, tc := range []struct {
		a   [][]byte
		b   []int
		err error
	}{
		{nil, nil, ErrZipEmptyList}, {nil, []int{1}, ErrZipEmptyList},
		{keys, nil, ErrZipEmptyList}, {keys, []int{1}, ErrZipLengthMismatch},
		{keys[:1], []int{1, 2}, ErrZipLengthMismatch},
	} {
		out, err := ZipWith(pair, tc.a, tc.b)
		assert.Same(t, tc.err, err)
		assert.Nil(t, out)
	}
	assert.Zero(t, calls)
	out, err := ZipWith(pair, keys, []int{2, 0, 2})
	assert.NoError(t, err)
	assert.Equal(t, []string{"a2", "a0", "b2"}, out)
	assert.Equal(t, 3, calls)
}

func TestCombinatorPartitionMap(t *testing.T) {
	var visited []string
	parse := func(s string) (int, string, bool) {
		visited = append(visited, s)
		n, err := strconv.Atoi(s)
		return n, s, err == nil
	}
	input := []string{"x", "0", "y", "2", "2", "z"}
	valid, invalid := PartitionMap(parse, input...)
	assert.Equal(t, input, visited)
	assert.Equal(t, []int{0, 2, 2}, valid)
	assert.Equal(t, []string{"x", "y", "z"}, invalid)
	valid, invalid = PartitionMap(parse)
	assert.Equal(t, []int{}, valid)
	assert.Equal(t, []string{}, invalid)
	left, right := PartitionMap(func(n int) (*int, *int, bool) { return nil, nil, n == 0 }, 1, 0)
	assert.Equal(t, []*int{nil}, left)
	assert.Equal(t, []*int{nil}, right)
}

func TestCombinatorStateAndPartitionLaws(t *testing.T) {
	law := func(input []int, seed int) bool {
		end, before := MapAccum(func(s, n int) (int, int) { return s + n, s }, seed, input...)
		scan := Scan(func(s, n int) int { return s + n }, seed, input...)
		if end != scan[len(input)] || !assert.ObjectsAreEqual(before, scan[:len(input)]) {
			return false
		}
		even := func(n int) bool { return n%2 == 0 }
		a, b := PartitionMap(func(n int) (int, int, bool) { return n, n, even(n) }, input...)
		want := Partition(even, input...)
		return assert.ObjectsAreEqual(a, want[0]) && assert.ObjectsAreEqual(b, want[1])
	}
	if err := quick.Check(law, &quick.Config{Rand: rand.New(rand.NewSource(2))}); err != nil {
		t.Fatal(err)
	}
}

func TestCombinatorPartialMapping(t *testing.T) {
	var visited []string
	parse := func(s string) (int, bool) {
		visited = append(visited, s)
		n, err := strconv.Atoi(s)
		return n, err == nil
	}
	input := []string{"bad", "0", "7", "7"}
	assert.Equal(t, []int{0, 7, 7}, FilterMap(parse, input...))
	assert.Equal(t, input, visited)
	visited = nil
	first, ok := FindMap(parse, input...)
	assert.True(t, ok)
	assert.Zero(t, first)
	assert.Equal(t, []string{"bad", "0"}, visited)

	keepNil := func(int) (*int, bool) { return nil, true }
	assert.Equal(t, []*int{nil}, FilterMap(keepNil, 1))
	ptr, ok := FindMap(keepNil, 1)
	assert.True(t, ok)
	assert.Nil(t, ptr)
	miss := func(int) (string, bool) { return "discard", false }
	assert.Equal(t, []string{}, FilterMap(miss, 1, 2))
	value, ok := FindMap(miss, 1, 2)
	assert.False(t, ok)
	assert.Equal(t, "", value)
}

func TestCombinatorFilterMapChangingDensity(t *testing.T) {
	input := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
	var visited []int
	got := FilterMap(func(n int) (string, bool) {
		visited = append(visited, n)
		return strconv.Itoa(n), n == 0 || n >= 7
	}, input...)
	assert.Equal(t, []string{"0", "7", "8", "9", "10", "11"}, got)
	assert.Equal(t, input, visited)
}

func TestCombinatorTryMap(t *testing.T) {
	values, err := TryMap(strconv.Atoi, "0", "-3", "1")
	assert.NoError(t, err)
	assert.Equal(t, []int{0, -3, 1}, values)

	failure := errors.New("invalid")
	var visited []int
	result, err := TryMap(func(n int) (string, error) {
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
	got := ReduceWhile(func(sum, n int) (int, bool) {
		visited = append(visited, n)
		return sum + n, sum+n < 3
	}, 0, 1, 2, 4)
	assert.Equal(t, 3, got)
	assert.Equal(t, []int{1, 2}, visited)
	assert.Equal(t, []string{"x", "x1", "x12"}, Scan(func(s string, n int) string {
		return s + strconv.Itoa(n)
	}, "x", 1, 2))
}

func TestCombinatorEmpty(t *testing.T) {
	unexpected := func(int) (int, bool) { panic("unexpected call") }
	assert.Equal(t, []int{}, FilterMap(unexpected))
	value, ok := FindMap(unexpected)
	assert.False(t, ok)
	assert.Zero(t, value)
	values, err := TryMap(strconv.Atoi)
	assert.NoError(t, err)
	assert.Equal(t, []int{}, values)
	assert.Equal(t, 42, ReduceWhile(func(int, int) (int, bool) { panic("unexpected call") }, 42))
	assert.Equal(t, []int{42}, Scan(func(int, int) int { panic("unexpected call") }, 42))
}

func TestCombinatorLaws(t *testing.T) {
	pick := func(n int) (int, bool) { return n / 2, n%2 == 0 }
	step := func(acc, n int) int { return acc - n }
	law := func(input []int, seed int) bool {
		all := FilterMap(pick, input...)
		first, found := FindMap(pick, input...)
		if found != (len(all) > 0) || (found && first != all[0]) {
			return false
		}
		scan := Scan(step, seed, input...)
		fold := Reduce(step, seed, input...)
		full := ReduceWhile(func(acc, n int) (int, bool) { return step(acc, n), true }, seed, input...)
		return len(scan) == len(input)+1 && scan[0] == seed && scan[len(input)] == fold && full == fold
	}
	if err := quick.Check(law, &quick.Config{Rand: rand.New(rand.NewSource(1))}); err != nil {
		t.Fatal(err)
	}
}
