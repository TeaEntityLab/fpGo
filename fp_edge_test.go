package fpgo

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReduceIndexed(t *testing.T) {
	result := ReduceIndexed(func(acc, val interface{}, i int) interface{} {
		a, _ := Maybe.Just(acc).ToInt()
		v, _ := Maybe.Just(val).ToInt()
		return a + v + i
	}, 0, 1, 2, 3)
	assert.Equal(t, 9, result)
}

func TestPtrOf(t *testing.T) {
	val := 42
	ptr := PtrOf(val)
	assert.NotNil(t, ptr)
	assert.Equal(t, 42, *ptr)
}

func TestCurryParam1ForSlice1(t *testing.T) {
	fn := func(a interface{}, b []interface{}) interface{} {
		ai, _ := Maybe.Just(a).ToInt()
		bi, _ := Maybe.Just(b[0]).ToInt()
		return ai + bi
	}
	curried := CurryParam1ForSlice1(fn, 10)
	assert.Equal(t, 11, curried(1))
}

func TestMakeNumericReturnForSliceParamReturnBool1(t *testing.T) {
	fn := func(v []interface{}) bool { return len(v) > 0 }
	wrapped := MakeNumericReturnForSliceParamReturnBool1(fn)
	assert.Equal(t, []interface{}{1}, wrapped(1, 2, 3))
	assert.Equal(t, []interface{}{0}, wrapped())
}

func TestComposeIdentity(t *testing.T) {
	assert.Nil(t, Compose()())
	assert.Equal(t, []interface{}{1, 2, 3}, Compose()(1, 2, 3))
}

func TestPipeIdentity(t *testing.T) {
	assert.Nil(t, Pipe()())
	assert.Equal(t, []interface{}{1, 2, 3}, Pipe()(1, 2, 3))
}

func TestDropBranches(t *testing.T) {
	assert.Equal(t, []interface{}{1, 2, 3}, Drop(0, 1, 2, 3))
	assert.Equal(t, []interface{}{3}, Drop(2, 1, 2, 3))
	assert.Equal(t, []interface{}{}, Drop(5, 1, 2))
}

func TestDropLastBranches(t *testing.T) {
	assert.Equal(t, []interface{}{1, 2}, DropLast(0, 1, 2))
	assert.Equal(t, []interface{}{1}, DropLast(2, 1, 2, 3))
	assert.Equal(t, []interface{}{}, DropLast(3, 1, 2))
}

func TestMergeBranches(t *testing.T) {
	assert.Equal(t, map[interface{}]interface{}{}, Merge(nil, nil))
	assert.Equal(t, map[interface{}]interface{}{"b": 2}, Merge(nil, map[interface{}]interface{}{"b": 2}))
	assert.Equal(t, map[interface{}]interface{}{"a": 1}, Merge(map[interface{}]interface{}{"a": 1}, nil))
	result := Merge(map[interface{}]interface{}{"a": 1}, map[interface{}]interface{}{"a": 2, "b": 3})
	assert.Equal(t, 2, result["a"])
	assert.Equal(t, 3, result["b"])
}

func TestTakeBranches(t *testing.T) {
	assert.Equal(t, []interface{}{1, 2, 3}, Take(0, 1, 2, 3))
	assert.Equal(t, []interface{}{1, 2, 3}, Take(10, 1, 2, 3))
	assert.Equal(t, []interface{}{1, 2}, Take(2, 1, 2, 3))
}

func TestIntersectionBranches(t *testing.T) {
	var nilInput [][]interface{}
	assert.Equal(t, []interface{}{}, Intersection(nilInput...))
	assert.Equal(t, []interface{}{1, 2, 3}, Intersection([]interface{}{1, 2, 2, 3}))
	assert.Equal(t, []interface{}{2, 3}, Intersection(
		[]interface{}{1, 2, 3, 4},
		[]interface{}{2, 3, 5},
	))
}

func TestIsEqualMapRequiresPresentKeys(t *testing.T) {
	zero := map[interface{}]interface{}{1: 0}
	assert.False(t, IsEqualMap(zero, map[interface{}]interface{}{2: 0}))
	assert.True(t, IsEqualMap(zero, map[interface{}]interface{}{1: 0}))
	assert.False(t, IsEqualMap(nil, map[interface{}]interface{}{}))
	assert.False(t, IsEqualMap(map[interface{}]interface{}{}, map[interface{}]interface{}{}))
}

func TestIsEqualMapNaNIsNotEqual(t *testing.T) {
	values := map[interface{}]interface{}{1: math.NaN()}
	assert.False(t, IsEqualMap(values, values))
	keys := map[interface{}]interface{}{math.NaN(): 1}
	assert.False(t, IsEqualMap(keys, keys))
}

func TestLargeSetOperationsKeepOrderAndDeduplicate(t *testing.T) {
	first, second, third := make([]interface{}, 256), make([]interface{}, 256), make([]interface{}, 256)
	for i := range first {
		first[i], second[i], third[i] = 9, 99, 98
	}
	copy(first, []interface{}{9, 4, 2, 4, 6, 7, 3, 1, 8})
	copy(second, []interface{}{4, 7, 7, 6, 1, 2})
	copy(third, []interface{}{7, 4, 4, 9, 5, 1})
	assert.Equal(t, []interface{}{3, 8}, Difference(first, second, third))
	assert.Equal(t, []interface{}{4, 7, 1}, Intersection(first, second, third))
	assert.Nil(t, Difference(first, first))
	assert.Nil(t, Intersection(first, nil, second))
}

func TestLargeSetOperationsPreserveNonReflexiveKeys(t *testing.T) {
	first, second := make([]interface{}, 256), make([]interface{}, 256)
	nan := math.NaN()
	copy(first, []interface{}{nan, 3, nan, 4})
	copy(second, []interface{}{nan, 3})
	result := Difference(first, second)
	if assert.Len(t, result, 3) {
		assert.True(t, math.IsNaN(result[0].(float64)))
		assert.True(t, math.IsNaN(result[1].(float64)))
		assert.Equal(t, 4, result[2])
	}
	assert.Equal(t, []interface{}{3, nil}, Intersection(first, second))
}

func TestLargeSetOperationsKeepMixedTypeComparisonSemantics(t *testing.T) {
	type key struct{ value interface{} }
	first, second := make([]interface{}, 256), make([]interface{}, 256)
	for i := range first {
		first[i], second[i] = key{7}, 9
	}
	second[0] = []int{1}
	second[1] = key{[]int{1}}
	assert.Equal(t, []interface{}{key{7}}, Difference(first, second))
	assert.Nil(t, Intersection(first, second))

	first[0] = []int{2}
	assert.Panics(t, func() { Difference(first, second) })
	assert.Panics(t, func() { Intersection(first, second) })
}

func TestLargeSetOperationsIgnoreIncomparableRightTypes(t *testing.T) {
	first, second := make([]interface{}, 256), make([]interface{}, 256)
	for i := range first {
		first[i], second[i] = 7, 9
	}
	second[0] = []int{1}
	second[1] = struct{ value interface{} }{[]int{1}}

	assert.Equal(t, []interface{}{7}, Difference(first, second))
	assert.Nil(t, Intersection(first, second))
}

func TestComposeAndPipeApplyInOrder(t *testing.T) {
	add := func(n int) func(...interface{}) []interface{} {
		return func(s ...interface{}) []interface{} { return append(s, n) }
	}
	assert.Equal(t, []interface{}{0, 3, 2, 1}, Compose(add(1), add(2), add(3))(0))
	assert.Equal(t, []interface{}{0, 1, 2, 3}, Pipe(add(1), add(2), add(3))(0))
	assert.Equal(t, []interface{}{7}, Compose()(7))
	assert.Equal(t, []interface{}{7}, Pipe()(7))
}

func TestPartitionResultsAreIndependent(t *testing.T) {
	parts := Partition(func(v interface{}) bool { return v.(int)%2 == 0 }, 1, 2, 3, 4, 5, 6, 7)
	evens, odds := parts[0], parts[1]
	assert.Equal(t, []interface{}{2, 4, 6}, evens)
	assert.Equal(t, []interface{}{1, 3, 5, 7}, odds)
	evens = append(evens, 100)
	assert.Equal(t, []interface{}{1, 3, 5, 7}, odds, "appending to one group must not overwrite the other")
	assert.Equal(t, [][]interface{}{{}, {}}, Partition(func(interface{}) bool { return true }))
}

func TestDedupeAndDropEqKeepNilForEmptyResults(t *testing.T) {
	assert.Nil(t, Dedupe())
	assert.Nil(t, DropEq(1, 1, 1))
	assert.Equal(t, []interface{}{1, 2, 1}, Dedupe(1, 1, 2, 2, 1))
	assert.Equal(t, []interface{}{2, 3}, DropEq(1, 1, 2, 3, 1))
}
