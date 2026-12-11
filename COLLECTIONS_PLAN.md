# 集合底層實作：採用計畫

## 目標與限制

減少 `fpGo` 的重複掃描與複製，不改公開 API、既有行為、版本標籤或 `go.mod`。`generics` 保留 Go 1.18 宣告，`non_generic` 保留現有非泛型 API 與 Go 1.14 宣告；這不代表既有程式已通過舊工具鏈驗證。

## 取捨

- **不引入 `golang.org/x/exp/collection`。** 查閱的[上游版本 `b1bff2ab1152`](https://github.com/golang/exp/tree/b1bff2ab1152/collection) 要求 Go 1.27，API 仍在實驗階段。`set.Set` 底層仍是 `map[T]struct{}`，適合借用成員查詢做法，不值得為此新增依賴。
- **不換 `MapSetDef` 或 `StreamSetDef` 的表示法。** 它們不是純鍵集合：值和 `AsMap()` 的別名關係都可被呼叫端觀察。`sorted` 和 `hashed` 分別留給有持續排序／範圍查詢或自訂等價關係的需求。Queue 不在本次範圍內。
- **不為標準庫調高 Go 下限。** 若日後另行調高，Go 1.21 的 `maps`／`slices` 值得逐項替換；注意 fpGo 對空值、穩定排序及所有權的約定。Go 1.23 的 `maps.Keys`／`Values` 傳回 iterator，不宜直接取代目前預先配置的 slice。

## 第一批：保持相容的簡化

| 工作 | 改動 | 驗收 |
| --- | --- | --- |
| `IsEqualMap`（`fp.go`） | 逐鍵查詢第二張 map，使用存在旗標區分缺鍵與零值；預期平均為線性，不配置中間集合。 | 同鍵同值為 `true`；空／nil、鍵數不同、同鍵異值與缺鍵但值為零均為 `false`。泛型版保留 `NaN != NaN`。 |
| `Stream.Concat`（`stream.go`、泛型分支的 `streamForInterface.go`） | 直接交由現有 `Concat` 配置新結果，省略 `ToArray` 中間副本。`Append` 沿用同一路徑。 | 無參數時回傳接收者；傳入一個以上的 slice 即產生獨立結果，含 `nil`／空 slice。結果維持順序，寫入任何一方都不會改到另一方的 slice 元素。這是淺複製。 |

在 `generics` 驗證 `IsEqualMap`、`Concat`、`Append` 及 HTTP interceptor 呼叫端後，提交並以 fast-forward 推送 `origin/generics`。確認遠端 SHA，再把同一組合約移植到 `non_generic` 並驗證。只推送本次指定的分支，不移動或推送 tags；必要時用 `git revert` 回復已公開的提交，不改寫歷史。

## 下一階段：量到效益再換演算法

比較 `Difference`／`Intersection` 的現有掃描與原生 map 查詢表。用 `-benchmem` 比較小、中型輸入，涵蓋高／低命中率；沒有量測前不預設查詢表更快。保留第一個 slice 的順序及去重規則、`Minus` 的重複值、`nil` 與非 nil 空結果的區別。`interface{}` 版本先查清不可比較的動態型別與 `NaN` 行為，避免把原本不會當作 map 鍵的輸入改成會 panic。
