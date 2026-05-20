# AI 輸出審查 Checklist

每收到一段 AI 寫的 Go 程式碼，**逐項打勾**才允許進入下一步。

## 一、基本可運行

- [ ] `go build ./...` 沒錯誤
- [ ] `go vet ./...` 沒警告
- [ ] `go run .` 能起 server，按 Ctrl-C 能優雅關閉
- [ ] 沒有 unused import / unused variable

## 二、語意正確

- [ ] 每個 handler 的 HTTP status code 跟規格一致（POST 用 201、redirect 用 302、刪除用 204、找不到 404）
- [ ] JSON 欄位名稱跟規格一致（snake_case vs camelCase）
- [ ] 短碼長度 = 6、字元集 = `[a-zA-Z0-9]`
- [ ] URL 驗證有實作（`http://` / `https://` 開頭）

## 三、並發安全

- [ ] 有共享狀態的地方有 `sync.Mutex` 或 `sync.RWMutex`
- [ ] `go test -race ./...` 通過
- [ ] 短碼衝突有重試邏輯（不是「祈禱不會撞到」）

## 四、錯誤處理

- [ ] 沒有不該被忽略的 `_ = ...`
- [ ] 對外的 error 訊息**不洩漏內部細節**（不要把 SQL/檔案路徑直接吐回去）
- [ ] 找不到資源回 404 而不是 500

## 五、第三方依賴

- [ ] `go.mod` 的 `require` 區段是空的（本 Lab 規定只用標準函式庫）
- [ ] 如果 AI 強推第三方套件（gorilla/mux、gin、echo），請它改用 `net/http`

## 六、Go 慣用法

- [ ] 變數命名是 `camelCase`，匯出名字是 `PascalCase`
- [ ] error 變數叫 `err`，不叫 `e` 或 `error`
- [ ] receiver 名稱短而一致（同一型別所有方法用同樣的 receiver 名）
- [ ] 沒有「Java 化」的過度抽象（`AbstractFactoryServiceImpl`...）
- [ ] interface 是「動詞 + er」（`Shortener`、`Storer`），而非 `IFoo`

## 七、安全

- [ ] 短碼用 `crypto/rand` 而非 `math/rand`
- [ ] 沒有 `panic` 留在 production path（panic 用 recovery middleware 接住）
- [ ] redirect 的 URL 直接用使用者輸入時，有檢查過 scheme（避免 `javascript:` 等）

## 八、測試

- [ ] 有測試
- [ ] 測試斷言有意義（不是「assert 跟實作 copy-paste」）
- [ ] 並發測試會跑 `-race`
- [ ] 測試名稱清楚（`TestShorten_RejectsInvalidURL` 優於 `TestShorten2`）

## 九、可讀性

- [ ] 每個檔案職責單一（main / storage / handlers 分開）
- [ ] 沒有不必要的註解（程式自己會說話的不需要再講一遍）
- [ ] 有的註解都是在說 **why**，不是 **what**

## 十、最重要的

- [ ] **我能跟同學解釋每一行為什麼這樣寫**

如果有任何一行你回答不出「為什麼這樣寫」，回 AI 問：
> 第 X 行為什麼這樣寫？有更簡單的寫法嗎？
