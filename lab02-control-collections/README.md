# Lab 02 — 控制流程與集合

## 目標

- 熟悉 `if`（含初始化語句）、`for`（三種寫法）、`switch`（含 `fallthrough`）
- 區分 Array 與 Slice 的差別（值語意 vs 參考語意、`len` vs `cap`）
- 操作 Slice：`append`、`make`、切片表達式 `s[a:b]`
- 操作 Map：宣告、增刪查、`for k, v := range m`
- 寫 **table-driven test**（Go 業界慣例）

## 前置知識

- Lab 01 完成
- 知道 `func`、`var`、基本型別

## 任務

### Task 1：FizzBuzz（`fizzbuzz.go`）

實作 `FizzBuzz(n int) []string`，回傳長度為 `n` 的字串陣列：

- 索引 `i`（從 1 開始）若是 3 的倍數 → `"Fizz"`
- 若是 5 的倍數 → `"Buzz"`
- 若同時是 3 和 5 → `"FizzBuzz"`
- 否則 → 該數字的字串形式（例如 `"1"`）

例：`FizzBuzz(5)` → `["1","2","Fizz","4","Buzz"]`

要求：用 `switch` 而非一連串 `if-else`。

### Task 2：字母統計（`letters.go`）

實作 `CountLetters(s string) map[rune]int`，計算字串中**每個字母**（區分大小寫）出現次數。空白與標點符號忽略。

例：`CountLetters("Go go!")` → `{'G':1, 'o':2, 'g':1}`

提示：`unicode.IsLetter(r)` 判斷字元；用 `for _, r := range s` 走訪 rune。

### Task 3：Slice 工具（`slices.go`）

實作兩個函式：

- `Reverse(nums []int) []int`：回傳反轉後的**新** slice，**不能修改原 slice**
- `Max(nums []int) (int, bool)`：回傳最大值；若 `nums` 為空，第二個回傳值為 `false`

## 驗收

```bash
cd starter
go test ./...
```

## 延伸思考

- `var s []int` 和 `s := []int{}` 和 `s := make([]int, 0)` 有什麼差？哪一個是 `nil`？
- 為什麼 `Max` 要回傳第二個 `bool`？跟 Java 的 `Optional` 或 Python 的 `None` 有什麼差？
- Map 走訪的順序是固定的嗎？實際跑跑看你會發現……
- `append` 何時會配置新的底層陣列？跟 `cap` 的關係是什麼？
