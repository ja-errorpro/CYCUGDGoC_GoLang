# Lab 01 — Hello World 與基礎型別

## 目標

- 認識 Go 程式的最小骨架（`package`、`import`、`func main`）
- 掌握三種變數宣告：`var`、`:=`、`const`
- 熟悉基本型別：`int`、`float64`、`string`、`bool`
- 學會 `fmt.Printf` 的常見格式化動詞（`%d`、`%s`、`%f`、`%v`、`%T`）
- 從標準輸入讀取使用者資料

## 前置知識

- Lab 00 已完成

## 任務

切到 `starter/` 目錄，實作裡面有 `// TODO:` 的部分，使 `go test ./...` 全綠。

### Task 1：個人名片（`card.go`）

實作 `BuildCard(name string, age int, height float64) string`，回傳格式：

```
Name: <name>
Age: <age>
Height: <height with 1 decimal place> cm
```

例如 `BuildCard("Alice", 25, 165.5)` 必須回傳：

```
Name: Alice
Age: 25
Height: 165.5 cm
```

### Task 2：溫度轉換（`temp.go`）

實作 `CelsiusToFahrenheit(c float64) float64`，公式：`F = C * 9/5 + 32`。

回傳的 float64 不需要四捨五入，由呼叫端決定如何顯示。

### Task 3：互動程式（`main.go`）

完成 `main.go`，行為如下：

1. 印出 `Enter your name:`，讀一行字串
2. 印出 `Enter your age:`，讀一個整數
3. 印出 `Enter your height (cm):`，讀一個浮點數
4. 把三個值丟給 `BuildCard`，把結果印出
5. 接著印出當天攝氏 25 度等於華氏幾度（呼叫 `CelsiusToFahrenheit(25)`，用 `%.2f` 印出）

提示：

```go
reader := bufio.NewReader(os.Stdin)
line, _ := reader.ReadString('\n')
line = strings.TrimSpace(line)
```

整數可用 `strconv.Atoi(line)`，浮點數可用 `strconv.ParseFloat(line, 64)`。

## 驗收

```bash
cd starter
go test ./...
```

`main.go` 的互動行為請自行 `go run .` 測試。

## 延伸思考

- `var x int = 0` 和 `x := 0` 何時用哪個？在套件層級（`func` 之外）可以用 `:=` 嗎？
- 為什麼 Go 不允許「宣告但沒使用」的變數？這跟 Python / JS 有什麼不同？
- `const` 和 `var` 有什麼差別？為什麼 `const` 不能用 `:=`？
- 試試看把 `int` 和 `float64` 直接相加會發生什麼？怎麼解決？
