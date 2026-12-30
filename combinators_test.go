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
