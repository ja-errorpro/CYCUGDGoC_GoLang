# Lab 05 — Interface 與錯誤處理

## 目標

- 理解 Go 的 **隱式介面實作**（duck typing）
- 用 interface 寫**多型**程式（同一段呼叫端，可換不同實作）
- type assertion (`v, ok := x.(T)`) 與 type switch
- 自訂 `error` 型別（實作 `Error() string`）
- 錯誤包裝（`fmt.Errorf("...: %w", err)`）與 `errors.Is` / `errors.As`

## 前置知識

- Lab 04 完成

## 任務

### Task 1：Shape interface（`shapes.go`）

定義介面：

```go
type Shape interface {
    Area() float64
}
```

提供兩個實作：

```go
type Rectangle struct { Width, Height float64 }
type Circle    struct { Radius float64 }
```

然後實作純函式：

```go
func TotalArea(shapes []Shape) float64
```

回傳所有形狀面積總和。注意：**`TotalArea` 不需要知道有哪些具體型別**，這就是 interface 的價值。

### Task 2：Logger interface（`logger.go`）

```go
type Logger interface {
    Log(msg string)
}
```

提供兩個實作：

- `ConsoleLogger`：呼叫 `Log` 時印到一個 `io.Writer`（從 `NewConsoleLogger(w io.Writer)` 注入，**不要寫死 `os.Stdout`**）。
- `MemoryLogger`：把所有訊息存進切片，提供 `Messages() []string` 讓測試讀取。

> 為什麼 ConsoleLogger 要注入 writer？因為這樣測試可以傳 `bytes.Buffer` 進去檢查輸出 — 這也是 Lab 07 寫 HTTP 測試會用到的觀念。

### Task 3：自訂錯誤與 `errors.As`（`errors.go`）

實作：

```go
type NotFoundError struct { Key string }
```

讓它實作 `error` 介面。然後寫一個 `Lookup(m map[string]string, key string) (string, error)`：

- 找到回傳 `(value, nil)`
- 找不到回傳 `("", &NotFoundError{Key: key})` 包裝過後的 error（用 `fmt.Errorf("lookup failed: %w", &NotFoundError{Key: key})`）

呼叫端要能用 `errors.As` 取出原始型別：

```go
var nfe *NotFoundError
if errors.As(err, &nfe) {
    fmt.Println("missing key:", nfe.Key)
}
```

## 驗收

```bash
cd starter
go test ./...
```

## 延伸思考

- Go 的 interface 為什麼是隱式實作？跟 Java/C# 的 `implements` 差在哪？實務上有什麼好處與壞處？
- 為什麼空 interface `any` 不該到處用？什麼時候才合理？
- `errors.Is` vs `errors.As` 各自用於什麼情境？
- 看 `io.Writer`、`io.Reader`、`fmt.Stringer` 這些標準介面，注意它們有多小（只有 1 個方法）。為什麼 Go 偏好小介面？
