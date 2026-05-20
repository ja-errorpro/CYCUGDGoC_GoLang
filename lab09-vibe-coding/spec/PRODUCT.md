# 產品規格：短網址服務

## 一句話描述

使用者貼上長網址，系統回傳一個短網址；訪問短網址會 302 跳轉到原始長網址。

## User Story

1. 我是訪客，打開 `/`，看到一個輸入框
2. 我把 `https://example.com/very/long/url?with=params` 貼進去，按「縮網址」
3. 頁面顯示縮好的短網址，例如 `http://localhost:8080/aB3xY9`
4. 我點那個短網址，瀏覽器跳轉到原始長網址
5. 我把短網址分享給朋友，朋友也能用

## 功能需求

### 後端 API

| Method | Path | 用途 | Request body | Success | Failure |
|---|---|---|---|---|---|
| POST | `/api/shorten` | 縮網址 | `{"url":"https://..."}` | 201 + `{"code":"aB3xY9","short_url":"http://host/aB3xY9"}` | 400（URL 無效） |
| GET | `/{code}` | 跳轉到原網址 | — | 302 Found + `Location:` header | 404 |
| GET | `/api/links` | 列出全部（除錯用） | — | 200 + `[{"code":"...","url":"..."}]` | — |
| GET | `/` | 前端頁面 | — | 200 + HTML | — |

### 短碼規則

- 長度 6
- 字元集：`a-z`、`A-Z`、`0-9`（62 進制，足夠數十億組合）
- 同一個長網址縮兩次，可以回傳相同或不同短碼皆可（**設計選擇，要在 README 寫清楚**）
- 衝突時必須重試

### URL 驗證

最低標準：
- 必須以 `http://` 或 `https://` 開頭
- 用 `net/url.Parse` 解析失敗 → 400

### 儲存

- In-memory（用 map + `sync.RWMutex`）
- 結束程式資料消失沒關係（這是 lab）

## 非功能需求

- 必須能 `go run .` 直接跑起來，**不依賴任何第三方套件**
- 前端是單一靜態 HTML 檔（用 `//go:embed` 或 `http.ServeFile` 均可）
- 必須通過 `go test -race ./...`
- 必須能用 Ctrl-C 優雅關閉（graceful shutdown，最多等 5 秒）

## 不需要做的事（拒絕 scope creep）

- ❌ 使用者帳號 / 登入
- ❌ 自訂短碼
- ❌ 統計點擊次數
- ❌ Database / Redis
- ❌ Docker / 部署
- ❌ 任何前端框架（React/Vue/...）

> 這些都是「之後可以加」的延伸，但本 Lab 範圍內不做，避免迷失。
