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

## 後續候選（尚未納入第一階段）

1. **組合能力**：`MaybeOrElse` 延遲備援、`MaybeFlatMap` 跨型別串接、`MapAccum` 同時產出狀態與結果。設計 `ZipWith` 時先決定長度不等的處理方式；`PartitionMap` 需確認兩側型別與配置成本。
2. **序列控制**：有實際用途再加入 `Unfold`、`Span`、`Break`、`TryReduce`、`Intersperse`。先界定無限產生、slice 共用與失敗回傳的行為。
3. **持續驗證**：每批都附帶性質測試與基準。泛型分支可再加入原生 fuzzing；不為此改動非泛型分支的工具鏈。
