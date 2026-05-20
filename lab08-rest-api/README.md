# Lab 08 — RESTful API（TODO List）

## 目標

整合前面所有 Labs 的概念，做一個能跑的 TODO List REST API：

- Struct + JSON tag → 用 `encoding/json` 編解碼
- Interface（`Storage`）→ 業務邏輯不綁定特定儲存實作
- Pointer receiver → in-memory 實作要修改狀態
- Goroutine + `sync.RWMutex` → in-memory storage 並發安全
- `net/http` 1.22 + middleware → 路由與錯誤統一處理
- `context` + `signal.Notify` → graceful shutdown

## 前置知識

- Lab 07 完成
- 知道 HTTP method 與 status code 的常見對應（200/201/204/400/404/500）

## 規格

### 資料模型

```go
type Todo struct {
    ID    int    `json:"id"`
    Title string `json:"title"`
    Done  bool   `json:"done"`
}
```

### Endpoints

| Method | Path | 用途 | Body | 成功 status |
|---|---|---|---|---|
| POST | `/todos` | 建立 | `{"title":"..."}` | 201 |
| GET | `/todos` | 列出全部 | — | 200 |
| GET | `/todos/{id}` | 取單筆 | — | 200 |
| PUT | `/todos/{id}` | 更新（整筆） | `{"title":"...","done":true}` | 200 |
| DELETE | `/todos/{id}` | 刪除 | — | 204 |

錯誤情境：

- 不存在 → 404
- Body 解析失敗或 `title` 空字串 → 400
- 內部錯誤 → 500

### 架構分層

```
handler (HTTP)  ── 只負責解析 request、呼叫 service、寫 response
   │
   ▼
service (純 Go) ── 業務規則（這個 lab 很薄，主要 delegate 給 storage）
   │
   ▼
storage (interface) ── Create / List / Get / Update / Delete
   │
   ▼
in-memory impl (sync.RWMutex)
```

`Storage` 是個 interface，未來想換 SQLite / Postgres 都不用改 handler。

### Graceful shutdown

- 用 `signal.NotifyContext(ctx, os.Interrupt)` 取得會在 Ctrl-C 取消的 context
- 呼叫 `server.Shutdown(shutdownCtx)`，最多等 5 秒讓現有請求結束

## 驗收

```bash
cd starter
go test ./...
```

跑起 server：

```bash
go run .
```

手動驗證（另一個視窗）：

```bash
curl -X POST localhost:8080/todos -d '{"title":"learn Go"}'
curl localhost:8080/todos
curl -X PUT  localhost:8080/todos/1 -d '{"title":"learn Go","done":true}'
curl -X DELETE localhost:8080/todos/1
curl -i localhost:8080/todos/999     # should be 404
```

## 延伸思考

- 為什麼 `Storage` 是介面而不是 struct？把它換成檔案系統實作（每次 mutation 寫一份 JSON）會有多少行 handler 需要改？
- 並發測試：100 個 goroutine 同時打 POST，最後 `List` 看得到 100 筆嗎？少了會怎樣？
- 想想看 `PUT /todos/{id}` 跟 `PATCH /todos/{id}` 的語義差別。如果要支援「只更新 done」要怎麼設計 body？
- 想做認證怎麼加？應該加在 handler 還是 middleware？
- 怎麼加上分頁（`GET /todos?limit=10&offset=20`）？
