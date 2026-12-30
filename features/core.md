# Feature: core

`source_commit: 608f9c4` · `last_verified_at: 2026-12-30` · `verification_status: passed`

User goal: Optional/Maybe semantics, Rx-like MonadIO, Publisher pub/sub,
fp function helpers, pattern matching.

## Preconditions

- Repo root; `go test -mod=mod` works (VERIFY.md → Launch, Doctor).
- No server, no network, no secrets — pure in-process library.

## Entry points

| Area | Files | Test files |
| --- | --- | --- |
| Maybe/Optional + conversions | `maybe.go` | `maybe_test.go`, `maybe_conversion_consistency_test.go` |
| MonadIO (Rx-like) | `monadIO.go` | `monadIO_test.go` |
| Publisher | `publisher.go` | `publisher_test.go` |
| fp functions + pattern matching | `fp.go` | `fp_test.go`, `fp_edge_test.go` |
| Mapping + folds | `combinators.go` | `combinators_test.go`, `combinators_bench_test.go` |
| Sequence control | `sequence.go` | `sequence_test.go`, `sequence_fuzz_test.go`, `sequence_bench_test.go` |
| Functional laws | `fp.go`, `maybe.go`, `combinators.go`, `sequence.go` | `fp_laws_test.go`, `fp_laws_fuzz_test.go`, `fp_laws_bench_test.go` |
| Differential checks | `fp.go`, `combinators.go`, `sequence.go` | `combinator_laws_test.go`, `combinator_laws_fuzz_test.go`, `set_laws_test.go`, `set_laws_bench_test.go`, `testdata/parity/` |
| Combinator workload matrix | `combinators.go`, `sequence.go` | `workload_bench_test.go` |

## Drive

```bash
go test -mod=mod -v -run 'TestMaybe|TestJust|TestOr|TestLet|TestIs|TestNone|TestFlat|TestCast|TestClone|TestSome|TestTo' .
go test -mod=mod -v -run 'TestMonadIO|TestAtomBool' .
go test -mod=mod -v -run 'TestPublisher' .
go test -mod=mod -v -run '^TestCombinator' .
go test -mod=mod -v -run '^TestSequence|^FuzzSequence$' .
go test -mod=mod -v -run '^(TestFunctionalLaws|TestMaybeLaws|FuzzFunctionalLaws)$' .
go test -mod=mod -v -run '^Test(Set|LargeSet|Difference|Intersection)|^Fuzz(MaybeLaws|MapAccum|PartitionMap|ZipWith|Unfold|SetOperations)$' .
go test -mod=mod -v -run 'TestCompose|TestPipe|TestFPFunctions|TestTrampoline|TestConcat|TestReject|TestMapIndexed|TestReduceIndexed|TestFlattenAndPrepend|TestPartition|TestSplitEvery|TestVariadic|TestCurry|TestComp|TestPatternMatching|TestZipErrors|TestPMap|TestDefProduct|TestNilTypeMatches|TestMergeForInterface|TestMinusForInterface|TestKeysForInterface|TestValuesForInterface|TestDistinctForInterface|TestExistsForInterface|TestIntersection' .
```

## Observable outcomes

- `Maybe.Just(1).IsPresent()` → true; `Maybe.Just(nil).IsPresent()` → **false**
  (Just(nil) is present-as-nil: `IsNil()` true, `IsPresent()` false). Typed
  nils of any nilable kind (ptr/slice/map/chan/func) are also absent.
- `Maybe.Just(nil).Or(3)` → 3; `Maybe.Just(1).Or(3)` → 1.
- `m.Let(fn)` runs fn only when present. `Map`/`FlatMap` short-circuit the
  same way — fn never receives a nil. `MaybeMap(m, T->R)` crosses types
  (interface methods cannot declare type params) and preserves absence. The
  `Maybe` namespace var itself is an absent Maybe (`Maybe.Or(x)` → x).
- MonadIO `SubscribeOn(h)` schedules the effect; `ObserveOn(h)` schedules
  OnNext delivery (Rx convention).
- MonadIO `Just(1).FlatMap(f).Subscribe(...)` delivers mapped values via OnNext.
- Publisher: `Publish` fans out to subscribers; unsubscribe during publish is safe.
- `FindMap` stops at the first value `FilterMap` would keep, including zero.
  `TryMap` returns no partial slice on error. `ReduceWhile` includes the stopping
  step; `Scan` starts with the seed and ends with the `Reduce` result.
- `MaybeOrElse` skips the fallback for present values. `MaybeFlatMap` preserves
  absence across types. `MapAccum` emits one output per step. `ZipWith` uses
  `Zip` errors before mapping any pairs. `PartitionMap` keeps the left result
  on true and the right on false, preserving order on both sides.
- `TryReduce` stops at the first error and discards partial results. `Span`
  splits before the first false and `Break` before the first true, returning
  capacity-limited views. `Unfold` emits at most the specified limit and skips
  the stopping step. `Intersperse` inserts separators only between items.
- For pure byte transformations, `Pipe` and reversed `Compose` agree with
  a single `Map`. Value-only filters compose; `Partition` preserves both
  groups' order. `Distinct` keeps first occurrences. `TryMap` and `TryReduce`
  stop at the same first error. Regrouping `Maybe` binds preserves absence
  and does not evaluate skipped callbacks.
- Expanding zero sets into `Difference`, `Intersection` or `IntersectionForInterface`
  returns a non-nil empty slice. For multiple byte sets, compare first-occurrence
  order and membership with an independent lookup table on both sides of the
  indexing threshold.
- fp: `Compose`/`Pipe` ordering, `Distinct`, `Intersection`, `PMap` (concurrent;
  default worker count is bounded by NumCPU×8, override via `PMapOption`).
- `InCaseOfRegex` precompiles the pattern at construction; an invalid pattern
  never matches. `MatchFor` panics only when no pattern matches — design an
  `Otherwise` arm; non-`CompData` structs and nil pointers no longer panic
  inside pattern dispatch.

## Failure paths

- `Just(nil)` treated as "present" → the nil-vs-empty distinction is broken.
- `Or` returning the fallback when a value exists → extraction inverted.
- Conversion guards (`TestNegativeSignedToUnsignedRejected`,
  `TestPositiveOverflowGuardsReturnError`) → overflow/negative rejection broken.
- Publisher publish to nil subscriber or during unsubscribe → deadlock/panic.

## Evidence

- `go test -v` output per regex above.
- For conversions, the consistency test file is the oracle — do not weaken it.
- For composition costs: `go test -mod=mod -run '^$' -bench '^BenchmarkComposition$' -benchmem -benchtime=30ms -cpu=1 -count=5 .`.
- For sequence laws: `go test -mod=mod -run '^$' -fuzz '^FuzzSequence$' -fuzztime=3s -parallel=2 .`.
- For sequence costs: `go test -mod=mod -run '^$' -bench '^BenchmarkSequence$' -benchmem -benchtime=30ms -cpu=1 -count=5 .`.
- For byte properties: `go test -mod=mod -run '^$' -fuzz '^FuzzFunctionalLaws$' -fuzztime=3s -parallel=2 .`.
- For equivalent pipelines: `go test -mod=mod -run '^$' -bench '^BenchmarkFunctionalLaws$' -benchmem -benchtime=30ms -cpu=1 -count=5 .`.
- For direct v1/v2 comparison, the six additional fuzz targets and set benchmarks,
  see [phase 6](../COMBINATORS_PLAN.md#第六階段函式定律與分支差異測試).
- For size, selectivity, stop position and element type, run the
  [phase 7 matrix](../COMBINATORS_PLAN.md#phase-7) separately on each branch.
- For clustered matches and unequal partition widths, see
  [phase 8](../COMBINATORS_PLAN.md#phase-8).
