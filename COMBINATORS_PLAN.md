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

## 第三階段：序列控制

| 操作 | 適用情境 | 回傳與停止條件 |
| --- | --- | --- |
| `TryReduce(fn, initial, input...)` | 邊解析邊累計，不建立中間 slice | `fn(state, item)` 回傳下一個狀態與錯誤。空輸入回傳初始值與 nil。首次失敗立即回傳狀態型別的零值（非泛型版為 nil）與原錯誤，不復原已發生的副作用 |
| `Span(match, input...)` | 取出開頭連續符合條件的資料 | 在第一個不符合的元素之前切開 |
| `Break(match, input...)` | 找出欄位分隔符號 | 在第一個符合的元素之前切開，分隔符號留在右側 |
| `Unfold(fn, initial, limit)` | 從初始狀態產生有限序列 | `fn(state)` 回傳 `(下一個狀態, 輸出值, 是否產生)`。遇到 false 不收錄該筆；達到上限不再呼叫。上限小於或等於零時不執行回呼 |
| `Intersperse(sep, input...)` | 在資料項目之間插入分隔值 | 不加頭尾分隔值；即使只有一筆也不共用輸入陣列 |

`Span` 和 `Break` 只檢查到切點，找不到切點時整段留在左側。兩側共用輸入的底層陣列，修改元素會影響原資料，但兩側容量都限制在各自的長度，`append` 不會覆寫相鄰資料。nil 輸入會得到兩個 nil。若只想保留很短的一段，又不想留住整個底層陣列，可用 `DuplicateSlice` 複製。

`Unfold` 會先產生完整結果再回傳。上限只限制回呼次數，不保證回呼本身會結束。`Unfold` 和 `Intersperse` 的空結果都是非 nil 空 slice。

### 驗收與量測

- 兩分支：`go test -mod=mod -race -run 'TestSequence|TestCombinator' .`。檢查錯誤身分、短路次數、切點和共用陣列行為，並驗證 `TryReduce` 成功時等同 `Reduce`、`Span(p)` 等同 `Break(!p)`、恆等映射與反轉兩次的結果不變。
- 僅泛型分支：`go test -mod=mod -run '^$' -fuzz '^FuzzSequence$' -fuzztime=3s -parallel=2 .`。以任意位元組測試分隔位置、插入與還原，以及 `FindMap` 與 `FilterMap` 的一致性。
- 兩分支：`go test -mod=mod -run '^$' -bench '^BenchmarkSequence$' -benchmem -benchtime=30ms -cpu=1 -count=5 .`。以 256 筆輸入比較提前停止與完整走訪；`Unfold` 的手寫對照組預先配置整個上限的容量，以呈現短序列與長序列的取捨。

## 第四階段：函式定律、性質測試與模糊測試

把常見的等價改寫當成測試案例，不自動改寫使用者的程式。下列性質都有前提：例如 `Filter` 會重新編排索引，依賴索引的判斷式不一定能合併；有副作用的回呼也可能因走訪順序改變而產生不同結果。

| 範圍 | 驗證方式 |
| --- | --- |
| `Map`、`Pipe`、`Compose` | 以先加再乘的結果為準，對照單次映射與兩種串接順序 |
| `Filter`、`Reject`、`Partition` | 純粹依值篩選時，重複篩選不改變結果；連續兩次篩選等同取交集。分流兩側須逐項符合原順序，包含重複值 |
| `Distinct` | 對位元組序列保留第一次出現的順序，重複去重結果不變；不把此測試推廣到 `NaN` |
| `Maybe` | 恆等映射保留有值或缺值狀態；比較 `FlatMap` 的兩種結合順序，檢查缺值、途中轉為缺值以及備援函式的呼叫次數 |
| `TryMap`、`TryReduce` | 用第一個指定值的位置核對停止次數、錯誤身分與失敗回傳值；無錯誤時逐項核對轉換結果及總和 |

### 驗收與量測

- 兩分支使用固定亂數種子與邊界案例：`go test -mod=mod -race -run '^Test(FunctionalLaws|MaybeLaws)$' .`。
- 泛型分支可再執行 `go test -mod=mod -run '^$' -fuzz '^FuzzFunctionalLaws$' -fuzztime=3s -parallel=2 .`。這個目標沿用四組位元組序列性質，每筆輸入上限為 4,096 個位元組。`Maybe` 另以整數與空指標驗證，不依賴原生模糊測試。
- `go test -mod=mod -run '^$' -bench '^BenchmarkFunctionalLaws$' -benchmem -benchtime=30ms -cpu=1 -count=5 .`。用 0 到 255 的位元組比較兩次與一次映射、兩次與一次篩選、分別篩選與單次分流、先轉換再累計與直接累計。最後一組分開量測第八筆失敗和全部成功。這些比較只適用於相同輸入與回呼，不能推論所有型別或工作負載都會加速。

<a id="phase-5"></a>
## 第五階段：發行前回歸與版本相容性

分別使用 Go 1.18.10 與目前穩定版，在專案根目錄執行：

```sh
go version
go vet -mod=mod ./...
go test -mod=mod -count=1 ./...
go test -mod=mod -race -count=1 -covermode=atomic -coverprofile=coverage.txt ./...
GOFLAGS=-mod=mod go tool cover -func=coverage.txt
sh testdata/release/check.sh local
```

確認根套件、`network`、`worker` 均通過，並逐一檢視 `combinators.go` 和 `sequence.go` 的未覆蓋路徑。外部使用測試會在暫存模組串接 `TryMap` 與 `Scan`，核對每一步的累計值，再編譯兩個子套件。`local` 以 `replace` 指向工作目錄；發布後改用 `sh testdata/release/check.sh v2.7.0` 驗證指定版本，不用本機原始碼替代。

以目前穩定版在低負載時依序量測兩分支：`go test -mod=mod -run '^$' -bench '^Benchmark(Combinators|Composition|Sequence|FunctionalLaws)$' -benchmem -benchtime=30ms -cpu=1 -count=5 .`。比較中位數與配置量，不以單次耗時作為發行門檻。

## 第六階段：函式定律與分支差異測試

兩分支用相同的固定亂數種子與邊界案例，分別對照手寫迴圈或位元組查表結果：

- `Maybe`：有值時檢查左單位律；右單位律也涵蓋帶型別的空指標。
- `Scan`、`MapAccum`、`ReduceWhile`：用順序會影響結果的運算核對每個前綴、停止當下的累積值及回呼次數。
- `PartitionMap`、`ZipWith`、`Unfold`：檢查兩側順序、追加元素的獨立性、無效配對不呼叫回呼，以及產生上限與提前停止的差異。
- `Difference`、`Intersection`：展開零組輸入時應回傳非 `nil` 空切片。三組輸入以第一組的出現順序去重，對照另外兩組的成員資格，涵蓋 255、256、257 筆的邊界。

```sh
go test -mod=mod -race -run '^Test(Combinator|Set|LargeSet|Difference|Intersection)' .
go test -mod=mod -run '^$' -bench '^BenchmarkSetOperations$' -benchmem -benchtime=30ms -cpu=1 -count=5 .
```

基準以 255、256、512 筆部分重疊的位元組比較掃描與查表的耗時和配置量。兩側各有 192 個不同值、其中 128 個重疊，不代表其他型別或命中率的結果。

在 `generics` 根目錄用 Go 1.18 以上執行下列命令。第一行以暫存模組同時引用兩份本機原始碼，比對 15 個組合函式在共同 `interface{}` 輸入下的結果，不改動任一分支的 `go.mod`。請把路徑換成 `non_generic` 工作目錄。

```sh
sh testdata/parity/check.sh /path/to/non_generic
for target in MaybeLaws MapAccum PartitionMap ZipWith Unfold SetOperations; do
    go test -mod=mod -run '^$' -fuzz "^Fuzz${target}$" -fuzztime=3s -parallel=2 . || exit 1
done
```

<a id="phase-7"></a>
## 第七階段：找出配置成本與短路時機

兩分支依序執行相同的工作負載。輸入建立與非泛型分支的輸入裝箱不計時，回呼內的轉換與結果裝箱則計入。每組只改變一個條件，不把不同工作量的耗時當作加速比。

```sh
go test -mod=mod -run '^$' -bench '^BenchmarkWorkload$' -benchmem -benchtime=20ms -cpu=1 -count=5 .
```

| 子基準 | 固定條件與變因 | 判讀方式 |
| --- | --- | --- |
| `Size` | 0、1、8、64、256、4,096、65,536 個整數 | `FilterMap` 全捨棄或全保留；`TryMap` 首筆失敗或全部成功。空輸入沒有首筆失敗案例 |
| `Keep` | 10,000 筆，精確保留 0%、1%、50%、99%、100% | 比較 `FilterMap`、先篩選再映射與從空切片逐步擴充的迴圈。`PartitionMap` 同時保留兩側，另看分流不均的成本 |
| `Stop` | 4,096 筆，停止索引為 0、2,048、4,095 或不停 | 分別量測搜尋、累積、整數原樣回傳與十進位解析。只有 `TryMapParse` 和 `ParseLoop` 使用相同解析回呼與錯誤規則 |
| `Payload` | 4,096 筆，位元組、整數、字串、32 位元組結構或指標 | `FilterMap` 原樣回傳，分別全捨棄與全保留。指標和字串不複製所指資料 |

以每個案例的 `ns/op`、`B/op`、`allocs/op` 中位數判讀。`B/op` 是每次操作配置的總量，不是操作結束後仍存活的記憶體。可用 `-bench '^BenchmarkWorkload$/^Stop$/^first$/^TryMap$'` 單獨重測。

### 最佳化候選（Go 1.26.2，darwin/arm64，Apple M3）

- `TryMap`：65,536 筆整數首筆就失敗，仍和全部成功一樣配置 524,288 B/op。優先比較首筆成功才配置結果的做法，確認不重複呼叫回呼，也不拖慢成功路徑。
- `PartitionMap`：10,000 筆整數平均分流配置 81,920 B/op，1:99 分流則配置 311,296 B/op。調整預留容量時，須同時檢查兩端極端分布與不同大小的輸出型別。
- `FilterMap`：只保留 1% 時，逐步擴充的迴圈配置 1,984 B/op，低於預留整份的 81,920 B/op；全保留時卻升至 357,568 B/op。不能只看稀疏輸入就全面改用逐步擴充。

<a id="phase-8"></a>
## 第八階段：減少提前失敗、稀疏結果與偏斜分流的配置

對照 `f16f95c`，使用相同的第七階段輸入與下列補充案例。Go 1.26.2、Apple M3，單 CPU，各跑五次取中位數。耗時受主機負載影響，以下比較每次操作配置的位元組數，不保證加速。

| 案例 | 原本 B/op | 調整後 B/op |
| --- | ---: | ---: |
| `TryMap` 65,536 筆整數，第一筆失敗 | 524,288 | 0 |
| `TryMap` 同上，全部成功 | 524,288 | 524,288 |
| `FilterMap` 10,000 筆，均勻保留 1% | 81,920 | 3,200 |
| `FilterMap` 同上，全保留 | 81,920 | 81,920 |
| `PartitionMap` 10,000 筆整數，1:99 或 99:1 | 311,296 | 163,840 |
| `PartitionMap` 同上，平均分流 | 81,920 | 81,920 |

`FilterMap` 依前兩次命中的間距預估容量。只保留前 100 筆仍配置 81,920 B/op，只保留最後 100 筆降至 896 B/op。若保留索引 0 和 100 至 9,999，低估容量會多擴充一次，總計 85,120 B/op。全保留也不一定更快。容量不是 API 保證；回呼仍由左至右各執行一次。

`PartitionMapWidths` 左側為位元組、右側為 32 位元組陣列。左側占 1% 時由 1,021,184 降至 488,704 B/op，占 99% 時則由 197,504 降至 179,456 B/op。比較分流比例時也要考慮兩側元素大小。

```sh
go test -mod=mod -run '^$' -bench '^Benchmark(MappingOrder|PartitionMapWidths)$' -benchmem -benchtime=12ms -cpu=1 -count=5 .
```
