# Lab 00 — 環境準備

## 目標

- 安裝 Go 1.22 或以上版本
- 學會 `go mod init` 建立模組
- 學會 `go run`、`go build`、`go test` 三個最常用指令
- 看懂 `go.mod` 在做什麼

## 前置知識

無，這是第零課。

## 任務

### Task 1：安裝 Go

到 <https://go.dev/dl/> 下載安裝對應作業系統的版本，安裝後在終端機執行：

```bash
go version
```

預期輸出類似 `go version go1.22.x ...`，如果版本低於 1.22，請更新。

### Task 2：建立你的第一個模組

任意位置建立資料夾 `hello-go`，進入後執行：

```bash
mkdir hello-go
cd hello-go
go mod init example.com/hello-go
```

打開 `go.mod` 看內容，理解三件事：
1. `module` 行：模組名稱（通常是 Git repo 路徑，這裡用範例網域）
2. `go` 行：使用的 Go 版本
3. 之後新增第三方套件時，會出現 `require` 區塊

### Task 3：寫一支可執行程式

在 `hello-go/` 內新增 `main.go`：

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Go!")
}
```

然後執行：

```bash
go run .
```

預期輸出 `Hello, Go!`。

### Task 4：編譯成執行檔

```bash
go build .
```

Windows 會產生 `hello-go.exe`，macOS/Linux 會產生 `hello-go`。直接執行該檔案應該也看到 `Hello, Go!`。

## 驗收

在你的 `hello-go/` 目錄下，三個指令都能成功：

- [ ] `go version` 顯示 1.22 以上
- [ ] `go run .` 印出 `Hello, Go!`
- [ ] `go build .` 產生執行檔且能執行

## 延伸思考

- `go run` 和 `go build` 的差別是什麼？什麼情況用哪個？
- 為什麼 Go 規定可執行程式必須是 `package main` 且有 `func main()`？
- `go mod init` 後面的「模組名稱」可以隨便取嗎？發布到 GitHub 後要怎麼命名？
