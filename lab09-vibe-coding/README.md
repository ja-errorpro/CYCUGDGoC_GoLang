# Lab 09 — Vibe Coding：用 AI 助手做出實用 Web App

## 什麼是 Vibe Coding

> Vibe Coding = 用自然語言描述意圖，由 AI 助手生成程式碼，人類負責**審查、修正、組合**。

這不是「全交給 AI」，而是改變開發節奏：

| 傳統流程 | Vibe Coding 流程 |
|---|---|
| 想 → 寫 → 跑 → 改 | 想 → 描述 → AI 寫 → **審查** → 改/再描述 → 跑 → 改 |

關鍵是 **審查（review）** 這一步。前 8 個 Lab 學會的 Go 語法、interface、並發、HTTP 知識，在這裡用來判斷 AI 生成的程式碼是否**正確、安全、慣用（idiomatic）**。

## 本 Lab 任務

用 **Gemini Code Assist** 或 **VSCode GitHub Copilot** 從零打造一個 **「短網址服務」（URL Shortener）** Web App，要求：

- 後端用 Go（`net/http` 標準函式庫）
- 內含 in-memory 儲存
- 提供前端 HTML 頁面（一個輸入框 + 一個結果區，純 HTML/JS 即可）
- 可以實際用瀏覽器操作

完整規格見 [`spec/PRODUCT.md`](./spec/PRODUCT.md)。

## 學習目標

1. 學會把模糊需求拆成可餵給 AI 的精確 prompt
2. 培養「審查 AI 輸出」的習慣（不是 copy-paste）
3. 體驗從規格到可運行 Web App 的完整流程
4. 把前 8 個 Lab 學的東西用來判斷 AI 寫的對不對

## 推薦工具

二擇一即可：

### A. Gemini Code Assist（免費）

- VSCode Marketplace 安裝 `Gemini Code Assist`
- 用 Google 帳號登入
- 側邊欄打開 Chat，可以選取程式碼問問題、要求生成

### B. GitHub Copilot

- VSCode Marketplace 安裝 `GitHub Copilot` + `GitHub Copilot Chat`
- 學生方案：在 <https://education.github.com> 認證後可免費使用
- 用 `Ctrl+I`（行內提問）或側邊 Chat

## 工作流程（Workflow）

照這個順序做，每一步都要做：

### Step 1：閱讀規格（10 分鐘）

打開 [`spec/PRODUCT.md`](./spec/PRODUCT.md)，把規格看完。**不要急著問 AI**。

問自己：
- 哪些 endpoint？回傳什麼？
- 短碼怎麼產生？衝突怎麼辦？
- 我要先做哪一塊？

### Step 2：用 AI 起骨架（20 分鐘）

打開 [`spec/PROMPTS.md`](./spec/PROMPTS.md) 學會「怎麼問 AI」。然後用下面這類 prompt 開始：

> 我要用 Go 1.22 標準函式庫 `net/http` 寫一個短網址服務。請先給我 `main.go` 骨架，包含 server 啟動與 graceful shutdown。先不要實作 handler，留 TODO 即可。

逐次餵 prompt：
1. main + graceful shutdown
2. Storage interface + in-memory 實作
3. handlers（建立短網址、redirect、列表）
4. 前端 HTML 頁面（一個 form）

### Step 3：審查（**最重要**，25 分鐘）

打開 [`checklist.md`](./checklist.md)，逐項對 AI 給你的程式碼打勾：

- [ ] 編譯過嗎？
- [ ] 有 race condition 嗎？（`go test -race`）
- [ ] error 都有處理嗎？
- [ ] 短碼生成有衝突檢查嗎？
- [ ] 並發安全嗎？
- [ ] 有沒有用到第三方套件？是否必要？

**發現問題就回 prompt 問 AI 修**，不要自己默默改 — 練習怎麼描述問題給 AI。

### Step 4：手動測試（15 分鐘）

```bash
go run .
```

瀏覽器打開 <http://localhost:8080>，做以下測試：

1. 貼一個長網址 → 拿到短碼 → 用短網址連回去確實 redirect
2. 同樣的長網址貼兩次 → 應該都能用（拿到的短碼可以一樣或不同，但都要能用）
3. 亂打一個不存在的短碼 → 404
4. F12 看 Network，POST `/api/shorten` 的 status code 是 201

### Step 5：寫測試（20 分鐘）

請 AI 幫你寫 `*_test.go`，至少涵蓋：

- `POST /api/shorten` 正常路徑
- `GET /{code}` 正常 redirect 與 404
- 並發建立 100 個短網址不會衝突

**注意：AI 寫的測試常常會「測自己」（assert 跟實作一樣的東西），請手動檢查 assertion 是否有意義。**

### Step 6：跟參考實作比對（10 分鐘）

完成後，再去看 [`reference-solution/`](./reference-solution)。比較：

- 你的程式碼結構跟參考實作差多少？
- 哪些設計選擇不同？為什麼？
- 你的版本有沒有 bug 是參考實作避開的？

⚠️ **不要在 Step 1–5 偷看 reference-solution**，那是給你做完再回頭對照用的。

## 驗收

- [ ] 跟著上面 6 步走完，沒跳關
- [ ] 你的 Web App 可以在瀏覽器實際使用
- [ ] 至少 3 個測試是綠的（POST / redirect / 404）
- [ ] 能跟同學用 **2 分鐘** 解釋：哪一段是你寫的、哪一段是 AI 寫的、為什麼你接受/拒絕 AI 的建議

## 重要原則

1. **不要關掉腦子**：AI 寫得越快，越容易跳過「這真的對嗎？」這一步。
2. **小步驟，多輪對話**：一次只請 AI 做一件事，不要塞「幫我做一個完整的短網址服務」這種巨型 prompt。
3. **學會反駁 AI**：AI 給的方案不是最終答案。試著問「為什麼選這個？有其他做法嗎？」
4. **看不懂的程式碼不要交差**：不懂的地方就請 AI 解釋，理解了再保留。

## 延伸思考

- AI 生成的程式碼 IP / 授權是誰的？你公司允許嗎？
- 如果你今天是面試官，怎麼分辨候選人是「會用 AI」還是「離開 AI 就不會寫」？
- 三年後 vibe coding 比例會占 80%、50%、20% 還是 5%？你會怎麼準備自己？
- 把這個 Lab 08 的 TODO 服務改用 vibe coding 做一次，速度差多少？品質差多少？
