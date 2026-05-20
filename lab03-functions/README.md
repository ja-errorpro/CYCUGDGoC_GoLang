# Lab 03 — Function

## 目標

- 多回傳值與命名回傳值
- Variadic 參數 `...int`
- 函式作為一等公民（first-class function）
- Closure（閉包）
- `defer` 的執行順序（LIFO）
- 自訂 `error` 與檢查

## 前置知識

- Lab 02 完成
- 對 `error` 的基本概念（Lab 01 已經看過 `strconv.Atoi` 的第二個回傳值）

## 任務

### Task 1：`Divide(a, b int) (int, error)`（`divide.go`）

- 正常情況回傳 `a / b, nil`
- 當 `b == 0` 時回傳 `0, errors.New("divide by zero")`

### Task 2：`Sum(nums ...int) int`（`sum.go`）

不定數量參數加總。`Sum()` 應回傳 `0`。

要驗證能像下面這樣呼叫：

```go
Sum(1, 2, 3)             // 6
Sum([]int{4, 5, 6}...)   // 15
Sum()                    // 0
```

### Task 3：Counter 工廠（`counter.go`）

實作 `NewCounter() func() int`，每次呼叫回傳的函式都會把計數 +1 並回傳新的值。**不同次 `NewCounter()` 呼叫之間互不影響**（每個 counter 有獨立狀態）。

```go
c1 := NewCounter()
c1() // 1
c1() // 2
c2 := NewCounter()
c2() // 1 （不會被 c1 影響）
c1() // 3
```

提示：closure 捕捉的是 **變數**，不是值。

### Task 4：`defer` 與檔案（`file.go`）

實作 `ReadFirstLine(path string) (string, error)`：

- 用 `os.Open` 打開檔案
- 用 `defer` 確保檔案會被關閉
- 用 `bufio.Scanner` 讀第一行回傳
- 任何階段出錯都要把 error 包裝後回傳（`fmt.Errorf("read first line: %w", err)`）

### Task 5：`defer` 執行順序（`order.go`）

實作 `DeferOrder() []string`，函式內部要 `defer` 將 `"a"`, `"b"`, `"c"` 依序 append 到一個切片，使**回傳結果為 `["c","b","a"]`**。

提示：`defer` 是 LIFO（後進先出），且 `defer` 抓的是當下的引數值。

## 驗收

```bash
cd starter
go test ./...
```

## 延伸思考

- 為什麼 Go 的錯誤用回傳值而不是 exception？哪些情境下哪個比較好？
- `defer f(x)` 何時決定 `x` 的值？是在 `defer` 那一行還是函式結束時？
- closure 為什麼能跨呼叫保留狀態？背後的記憶體在哪？
- `Sum(nums ...int)` 內部的 `nums` 實際型別是什麼？
