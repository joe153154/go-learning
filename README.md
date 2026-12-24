# Go 學習紀錄

從零開始學習 Go 的練習與筆記。我原本熟悉 Python 和 C#，所以會以對照的方式理解 Go 的語法與設計。

## 學習目標

- 熟悉 Go 的語法與慣用寫法
- 理解 Go 的錯誤處理與並行模型
- 最終完成一個推論服務的 API gateway

## 學習進度

- [x] **01 基礎**：變數、迴圈、函式、error、slice
- [ ] **02 資料結構**：struct、method、map
- [ ] **03 工程化**：拆分 package、讀寫檔案、單元測試
- [ ] **04 並行**：goroutine、channel
- [ ] **05 網路服務**：`net/http`、JSON

## 執行方式

需要先安裝 [Go](https://go.dev/dl/)。

```bash
git clone https://github.com/joe153154/go-learning.git
cd go-learning
go run ./01-basics
```

## 01 基礎：分數分析

給定一組瑕疵分數與門檻值，計算平均分數，並找出 NG（分數 ≥ 門檻）的數量與分數。如果沒有資料，則回傳 error。

輸出範例：

```text
總分平均: 0.54
NG數量: 2
filterNG 的結果: [0.85 0.91]
```

### 學習筆記

| 主題 | Python | Go |
|---|---|---|
| 宣告變數 | `x = 10` | `x := 10` |
| 走訪資料 | `for i, s in enumerate(scores):` | `for i, s := range scores {` |
| 加入元素 | `result.append(s)` | `result = append(result, s)` |
| 錯誤處理 | `raise` / `try` / `except` | 回傳 `error`，用 `if err != nil` 檢查 |
| 對外公開 | 慣例上以 `_` 開頭表示私有 | 首字大寫才能被其他 package 使用 |

踩過的坑：

- `Println` 不處理 `%.2f` 等格式符號，要用 `Printf`。
- 整數用 `%d`，小數用 `%.2f`；輸出出現 `%!` 代表格式與型別不合。
- 函式有回傳值時，一定要寫回傳型別。
- 要先檢查 `err`，再使用其他回傳值。