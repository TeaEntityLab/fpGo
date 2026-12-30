package fpgo

import (
	"errors"
	"math/rand"
	"strconv"
	"testing"
	"testing/quick"

	"github.com/stretchr/testify/assert"
)

func TestSequenceTryReduce(t *testing.T) {
	stop := errors.New("invalid digit")
	var visited []string
	parse := func(acc interface{}, word interface{}) (interface{}, error) {
		s := word.(string)
		visited = append(visited, s)
		digit, err := strconv.Atoi(s)
		if err != nil {
			return -1, stop
		}
		return acc.(int)*10 + digit, nil
	}
	empty, err := TryReduce(parse, 7)
	assert.NoError(t, err)
	assert.Equal(t, 7, empty)
	got, err := TryReduce(parse, 7, "0", "3", "bad", "4")
	assert.Same(t, stop, err)
	assert.Nil(t, got)
	assert.Equal(t, []string{"0", "3", "bad"}, visited)
	got, err = TryReduce(parse, 7, "0", "3")
	assert.NoError(t, err)
	assert.Equal(t, 703, got)
}

func TestSequencePrefixViews(t *testing.T) {
	for _, tc := range []struct {
		name  string
		split func(Predicate, ...interface{}) ([]interface{}, []interface{})
		stop  bool
	}{{"Span", Span, false}, {"Break", Break, true}} {
		t.Run(tc.name, func(t *testing.T) {
			var visited []interface{}
			match := func(v interface{}) bool {
				visited = append(visited, v)
				return (v == 0) == tc.stop
			}
			a, b := tc.split(match)
			assert.Nil(t, a)
			assert.Nil(t, b)
			backing := []interface{}{1, 2, 0, 3, 99}
			a, b = tc.split(match, backing[:4]...)
			assert.Equal(t, []interface{}{1, 2, 0}, visited)
			assert.Equal(t, []interface{}{1, 2}, a)
			assert.Equal(t, []interface{}{0, 3}, b)
			a[1], b[0] = 8, 9
			_ = append(a, 77)
			_ = append(b, 88)
			assert.Equal(t, []interface{}{1, 8, 9, 3, 99}, backing)
			a, b = tc.split(match, 0, 1)
			assert.Empty(t, a)
			assert.Equal(t, []interface{}{0, 1}, b)
			a, b = tc.split(match, 1, 2)
			assert.Equal(t, []interface{}{1, 2}, a)
			assert.Empty(t, b)
		})
	}
}

func TestSequenceUnfold(t *testing.T) {
	calls := 0
	step := func(v interface{}) (interface{}, interface{}, bool) {
		calls++
		n := v.(int)
		return n + 1, strconv.Itoa(n), n < 3
	}
	for _, limit := range []int{-1, 0} {
		assert.Equal(t, []interface{}{}, Unfold(step, 0, limit))
	}
	assert.Zero(t, calls)
	assert.Equal(t, []interface{}{}, Unfold(step, 3, 10))
	assert.Equal(t, 1, calls)
	calls = 0
	assert.Equal(t, []interface{}{"0", "1", "2"}, Unfold(step, 0, int(^uint(0)>>1)))
	assert.Equal(t, 4, calls)
	calls = 0
	repeat := func(v interface{}) (interface{}, interface{}, bool) {
		calls++
		if calls > 3 {
			t.Fatal("exceeded limit")
		}
		return v, nil, true
	}
	assert.Equal(t, []interface{}{nil, nil, nil}, Unfold(repeat, 0, 3))
	assert.Equal(t, 3, calls)
}

func TestSequenceIntersperse(t *testing.T) {
	assert.Equal(t, []interface{}{}, Intersperse(0))
	input := []interface{}{1, 1, 2}
	one := Intersperse(0, input[:1]...)
	one[0] = 7
	out := Intersperse(0, input...)
	assert.Equal(t, []interface{}{1, 0, 1, 0, 2}, out)
	out[2] = 9
	assert.Equal(t, []interface{}{1, 1, 2}, input)
}

func TestSequenceLaws(t *testing.T) {
	law := func(values []int, seed int) bool {
		input := make([]interface{}, len(values))
		for i, v := range values {
			input[i] = v
		}
		sub := func(s, n interface{}) interface{} { return s.(int) - n.(int) }
		got, err := TryReduce(func(s, n interface{}) (interface{}, error) { return sub(s, n), nil }, seed, input...)
		if err != nil || got != Reduce(sub, seed, input...) {
			return false
		}
		less := func(n interface{}) bool { return n.(int) < seed }
		a, b := Span(less, input...)
		x, y := Break(func(n interface{}) bool { return !less(n) }, input...)
		if !assert.ObjectsAreEqual(a, x) || !assert.ObjectsAreEqual(b, y) || len(a)+len(b) != len(input) {
			return false
		}
		reversed := Reverse(input...)
		doubled := Reverse(reversed...)
		mapped := Map(func(n interface{}) interface{} { return n }, input...)
		return assert.ObjectsAreEqual(input, doubled) && assert.ObjectsAreEqual(input, mapped)
	}
	if err := quick.Check(law, &quick.Config{Rand: rand.New(rand.NewSource(3))}); err != nil {
		t.Fatal(err)
	}
}
