# Lab 07 — HTTP Server 基礎

## 目標

- 使用 `net/http` 標準函式庫起一個 HTTP server
- 認識 `http.Handler` 與 `http.HandlerFunc`
- 使用 **Go 1.22 新版 ServeMux** 的 method + path 語法（`GET /users/{id}`）
- 寫 middleware（logging、panic recovery）
- 用 `net/http/httptest` 寫 handler 單元測試

## 前置知識

- Lab 05（interface）完成 — `http.Handler` 是個 interface
- 對 HTTP 基本概念（method、status code、header）有印象

## 任務

### Task 1：基本 endpoints（`handlers.go`）

實作以下 handler 函式（簽章為 `func(http.ResponseWriter, *http.Request)`）：

| Endpoint | 行為 |
|---|---|
| `GET /ping` | 回 `pong\n`（純文字，status 200） |
| `GET /hello` | 取 query 參數 `name`（沒有就 `"world"`），回 `Hello, <name>!\n` |
| `GET /users/{id}` | 取路徑參數 `id`，回 `user id = <id>\n` |

`/users/{id}` 必須用 Go 1.22 的 `r.PathValue("id")` 取值。

### Task 2：Router（`router.go`）

實作 `NewRouter() http.Handler`，將上面三個 endpoint 註冊到一個 `*http.ServeMux`，並回傳。

註冊範例：

```go
mux := http.NewServeMux()
mux.HandleFunc("GET /ping", pingHandler)
```

### Task 3：Middleware（`middleware.go`）

實作兩個 middleware：

```go
func LoggingMiddleware(logger *log.Logger, next http.Handler) http.Handler
func RecoveryMiddleware(next http.Handler) http.Handler
```

- `LoggingMiddleware`：在請求處理前後記錄 `method path status duration`
  - 因為 `http.ResponseWriter` 不會主動告訴你 status code，需要包一層 `responseWriter` 攔截 `WriteHeader`
- `RecoveryMiddleware`：用 `defer recover()` 接住 panic，回 500 而不是讓 server 整個爆掉

### Task 4：組裝 main（`main.go`）

```
NewRouter() → RecoveryMiddleware → LoggingMiddleware → ListenAndServe(":8080")
```

執行 `go run .`，用瀏覽器或 curl 測試：

```bash
curl http://localhost:8080/ping
curl http://localhost:8080/hello?name=Alice
curl http://localhost:8080/users/42
```

## 驗收

```bash
cd starter
go test ./...
```

測試使用 `httptest.NewRecorder()`，**不會真的開 port**。

## 延伸思考

- 為什麼 `http.HandlerFunc` 是一個 type 而不是 interface？它怎麼讓函式滿足 `http.Handler`？
- middleware 的洋蔥模型：請求進 → 出 中間經過幾層？順序是怎麼決定的？
- Go 1.22 之前要做路徑參數，社群慣用 `gorilla/mux`、`chi` 等套件，為什麼？看你的程式碼能不能不依賴它們？
- 為什麼 `LoggingMiddleware` 需要包一層自訂的 `responseWriter`？
