# Go 入門課程 Labs

本課程從 Hello World 出發，帶你走過 Go 的核心語法、型別系統、並行模型，最後完成一個 RESTful API。

## 環境需求

- Go 1.22 或以上（Lab 07 使用 1.22 才支援的 `ServeMux` 路徑變數）
- 任意編輯器，建議 VS Code + Go 擴充套件
- Git（選用）

## Lab 列表

| Lab | 主題 | 核心技能 |
|---|---|---|
| [00](./lab00-setup) | 環境準備 | `go mod`、`go run`、`go test` |
| [01](./lab01-hello) | Hello World 與基礎型別 | `fmt`、變數、常數 |
| [02](./lab02-control-collections) | 控制流程與集合 | `if`/`for`/`switch`、slice、map |
| [03](./lab03-functions) | Function | 多回傳值、closure、defer |
| [04](./lab04-struct) | Struct 與 Method | receiver、embedding |
| [05](./lab05-interface) | Interface 與錯誤處理 | 隱式實作、`errors.Is/As` |
| [06](./lab06-goroutine) | Goroutine 與 Channel | `go`、channel、`select`、`sync` |
| [07](./lab07-http) | HTTP Server 基礎 | `net/http`、路由、middleware |
| [08](./lab08-rest-api) | RESTful API | CRUD、分層、graceful shutdown |
| [09](./lab09-vibe-coding) | Vibe Coding：AI 助手做 Web App | Prompt 設計、AI 輸出審查、整合應用 |

## 每個 Lab 的資料夾結構

Lab 01–08：

```
labXX-name/
├── README.md      ← 任務說明
├── starter/       ← 起手程式碼，含 TODO 註記，從這裡開始寫
└── solution/      ← 完整解答，請在自己寫完之後再參考
```

`starter/` 內已附 `*_test.go`，只要在 `starter/` 目錄下執行 `go test ./...` 即可驗收。

Lab 09（Vibe Coding）結構不同：

```
lab09-vibe-coding/
├── README.md              ← 工作流程與學習目標
├── spec/                  ← 產品規格與 prompt 範例
├── checklist.md           ← AI 輸出審查 checklist
└── reference-solution/    ← 參考實作（做完再對照）
```

## 學習建議

1. 一個 Lab 平均 90–120 分鐘，依序完成不要跳關。
2. 看到 `// TODO:` 就是你要寫程式的地方。
3. 遇到卡關先看 README 的「提示」段，再去翻 `solution/`。
4. 完成後跑 `go test ./...`，全綠才算過關。
