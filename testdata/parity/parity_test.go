package parity

import (
	"errors"
	"math/rand"
	"reflect"
	"testing"

	v1 "github.com/TeaEntityLab/fpGo"
	v2 "github.com/TeaEntityLab/fpGo/v2"
)

// Instantiate v2 on the shared interface domain. Compare actual outputs,
// including nil vs empty slices, without serializing away dynamic types.
func TestCombinatorParity(t *testing.T) {
	rng := rand.New(rand.NewSource(6))
	values := []any{nil, (*int)(nil), 0, -1, 2, "", "go", []byte{0, 1}}
	for _, size := range []int{0, 1, 2, 7, 64, 255, 256, 257} {
		xs := make([]any, size)
		for i := range xs {
			xs[i] = values[rng.Intn(len(values))]
		}
		check := func(name string, a, b any) {
			t.Helper()
			if !reflect.DeepEqual(a, b) {
				t.Fatalf("%s, size %d: v1=%#v v2=%#v", name, size, a, b)
			}
		}
		for _, x := range xs {
			one := v1.MaybeFlatMap(v1.Maybe.Just(x), func(v any) v1.MaybeDef { return v1.Maybe.Just(v) })
			two := v2.MaybeFlatMap(v2.JustGenerics(x), func(v any) v2.MaybeDef[any] { return v2.JustGenerics(v) })
			fallback := func() any { return "missing" }
			check("MaybeFlatMap", one.IsPresent(), two.IsPresent())
			check("MaybeOrElse", v1.MaybeOrElse(one, fallback), v2.MaybeOrElse(two, fallback))
		}
		pick := func(x any) (any, bool) { n, ok := x.(int); return n * 2, ok }
		check("FilterMap", v1.FilterMap(pick, xs...), v2.FilterMap(pick, xs...))
		x, ok1 := v1.FindMap(pick, xs...)
		y, ok2 := v2.FindMap(pick, xs...)
		check("FindMap", []any{x, ok1}, []any{y, ok2})
		split := func(x any) (any, any, bool) { n, ok := pick(x); return n, x, ok }
		a, b := v1.PartitionMap(split, xs...)
		c, d := v2.PartitionMap(split, xs...)
		check("PartitionMap", [][]any{a, b}, [][]any{c, d})
		isInt := func(x any) bool { _, ok := x.(int); return ok }
		a, b = v1.Span(isInt, xs...)
		c, d = v2.Span(isInt, xs...)
		check("Span", [][]any{a, b}, [][]any{c, d})
		a, b = v1.Break(isInt, xs...)
		c, d = v2.Break(isInt, xs...)
		check("Break", [][]any{a, b}, [][]any{c, d})
		check("Intersperse", v1.Intersperse(nil, xs...), v2.Intersperse[any](nil, xs...))
		step := func(s, x any) any { n, _ := x.(int); return s.(int)*3 + n }
		var seed any = 7
		check("Scan", v1.Scan(step, seed, xs...), v2.Scan(step, seed, xs...))
		accum := func(s, x any) (any, any) { return step(s, x), s }
		u, us := v1.MapAccum(accum, seed, xs...)
		v, vs := v2.MapAccum(accum, seed, xs...)
		check("MapAccum", []any{u, us}, []any{v, vs})
		until := func(s, x any) (any, bool) { return step(s, x), x != nil }
		check("ReduceWhile", v1.ReduceWhile(until, seed, xs...), v2.ReduceWhile(until, seed, xs...))
		generate := func(s any) (any, any, bool) {
			i := s.(int)
			if i == size {
				return i, nil, false
			}
			return i + 1, xs[i], true
		}
		check("Unfold", v1.Unfold(generate, 0, size+1), v2.Unfold(generate, any(0), size+1))
		failure := errors.New("nil")
		convert := func(x any) (any, error) {
			if x == nil {
				return nil, failure
			}
			return x, nil
		}
		m1, e1 := v1.TryMap(convert, xs...)
		m2, e2 := v2.TryMap(convert, xs...)
		check("TryMap", []any{m1, e1}, []any{m2, e2})
		fold := func(s, x any) (any, error) { _, err := convert(x); return step(s, x), err }
		r1, e1 := v1.TryReduce(fold, seed, xs...)
		r2, e2 := v2.TryReduce(fold, seed, xs...)
		check("TryReduce", []any{r1, e1}, []any{r2, e2})
		pair := func(x, y any) any { return [2]any{x, y} }
		for _, ys := range [][]any{nil, values, xs} {
			z1, e1 := v1.ZipWith(pair, xs, ys)
			z2, e2 := v2.ZipWith(pair, xs, ys)
			check("ZipWith", []any{z1, e1}, []any{z2, e2})
		}
	}
}
