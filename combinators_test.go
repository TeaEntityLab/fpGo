package fpgo

import (
	"errors"
	"math/rand"
	"strconv"
	"testing"
	"testing/quick"

	"github.com/stretchr/testify/assert"
)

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
