# fpGo 組合函式計畫

## 第一階段：把常見迴圈變成可組合的函式

從 [Lean 4 的 List](https://github.com/leanprover/lean4/blob/v4.19.0/src/Init/Data/List/Basic.lean) 和 Haskell 的 [mapMaybe](https://github.com/ghc/ghc/blob/ghc-9.10.1-release/libraries/ghc-internal/src/GHC/Internal/Data/Maybe.hs) 與 [traverse](https://github.com/ghc/ghc/blob/ghc-9.10.1-release/libraries/ghc-internal/src/GHC/Internal/Data/Traversable.hs) 借用操作語意，不移植型別系統。維持 fpGo 函式在前、輸入在後的呼叫方式。兩分支的行為相同，`generics` 使用獨立的輸入與輸出型別，`non_generic` 使用 `interface{}`。不增加依賴、不提高 Go 版本下限，也不擴充既有介面。

| 操作 | 回呼 | 回傳與停止條件 | 空輸入 |
| --- | --- | --- | --- |
| `FilterMap` | `T → (R, keep)` | 按順序收集 `keep` 為真的值，包含零值與 nil | 非 nil 空 slice |
| `FindMap` | `T → (R, ok)` | 第一個成功的 `(值, true)`；全未命中同空輸入 | `(R 的零值, false)` |
| `TryMap` | `T → (R, error)` | 全部成功才回傳結果；首次錯誤回傳 `nil` 與原錯誤，不回復已發生的副作用 | 非 nil 空 slice 與 `nil` 錯誤 |
| `ReduceWhile` | `(R, T) → (R, more)` | 先更新累積值，`more` 為假就回傳該值 | 初始值 |
| `Scan` | `(R, T) → R` | 第一項為初始值，接著依序收集每一步的累積值，共 `n+1` 項 | 只含初始值 |

所有操作都由左至右，同步執行，每個走訪到的元素只呼叫一次回呼。結果是淺複製；若累積值是可變的指標或 map，`Scan` 不會自動保存深層快照。

### 使用情境

同一批字串 `"bad", "0", "7"`，以十進位整數解析：容許略過錯誤用 `FilterMap` 得到 `[0, 7]`；只要第一筆成功用 `FindMap` 得到 `(0, true)`；要求全部合法用 `TryMap`，第一筆即停止。以 `0` 起算累加 `[1, 2, 4]`，`Scan` 得到 `[0, 1, 3, 7]`，`ReduceWhile` 若在總和達到 `3` 時停止，結果是 `3` 而不是 `1`。

### 驗收與量測

- 測試空輸入、零值、重複值、不同輸入與輸出型別、錯誤身分及停止後的回呼次數。兩分支使用相同案例。
- 對純函式檢查 [Lean 的 `head?_filterMap` 性質](https://github.com/leanprover/lean4/blob/v4.19.0/src/Init/Data/List/Find.lean#L106)：`FindMap` 等於安全取得 `FilterMap` 的第一項。`Scan` 最後一項與永遠繼續的 `ReduceWhile` 都應等於 `Reduce`。
- 執行 `go test -mod=mod -race -run 'TestCombinator' .` 與 `go vet -mod=mod .`。
- 執行 `go test -mod=mod -run '^$' -bench '^BenchmarkCombinators$' -benchmem -cpu=1 -count=5 .`。比較手寫迴圈，另以 `Filter` 再 `Map` 對照融合操作。輸入建立不計時，分開觀察短路與完整走訪。比較相同分支的耗時與配置量，不假設回呼比迴圈快。

## 第二階段：延遲備援、狀態與分流

| 操作 | 回呼 | 結果 |
| --- | --- | --- |
| `MaybeOrElse(m, fallback)` | `() → T` | 有值就直接取出，包含零值；`m` 為 nil 或缺值時才呼叫一次備援函式 |
| `MaybeFlatMap(m, fn)` | `T → MaybeDef[R]` | 有值就直接回傳回呼的結果，不再包一層；nil 或缺值時跳過回呼，保留缺值 |
| `MapAccum(fn, initial, input...)` | `(S, T) → (S, R)` | 回傳最後的狀態與每一步的輸出；空輸入回傳初始狀態與非 nil 空 slice |
| `ZipWith(fn, a, b)` | `(A, B) → R` | 按位置配對，保留重複值。任一側為空回傳 `ErrZipEmptyList`，其餘長度不等回傳 `ErrZipLengthMismatch`；失敗時結果為 nil，不執行回呼 |
| `PartitionMap(fn, input...)` | `T → (L, R, useLeft)` | 每筆只呼叫一次，為真取左值，為假取右值。兩側各自保留順序，沒有元素的一側是非 nil 空 slice |

例如，解析 `"3", "bad", "0"` 時，`PartitionMap` 可同時取得整數 `[3, 0]` 和無法解析的原文 `["bad"]`。`ZipWith` 沿用 `Zip` 的錯誤規則，不會默默截短輸入。`MapAccum` 的輸出不必和狀態同型別，也不會像 `Scan` 一樣多放一筆初始值。

### 驗收與量測

- 沿用第一階段的測試與靜態檢查。以 `Scan` 比對 `MapAccum` 的累積順序，以 `Partition` 比對兩側順序，並驗證缺值、零值、重複值及短路行為。
- `go test -mod=mod -run '^$' -bench '^BenchmarkComposition$' -benchmem -benchtime=30ms -cpu=1 -count=5 .`
- 分別量測有值與缺值的 `Maybe`、手寫迴圈與組合函式，以及平均分流和全在左側的 `PartitionMap`。泛型版的兩側可用不同型別，分布不均時可能需要擴充 slice；非泛型版共用一個底層陣列，限制左側容量，避免附加元素時覆寫右側。

## 後續候選

有實際用途再加入 `Unfold`、`Span`、`Break`、`TryReduce`、`Intersperse`。先界定無限產生、slice 共用與失敗回傳的行為。每批都附帶性質測試與基準。泛型分支可再加入原生 fuzzing；不為此改動非泛型分支的工具鏈。
