# Lab 06 — Goroutine 與 Channel

## 目標

- 用 `go` 啟動 goroutine
- 用 channel 傳資料（unbuffered / buffered 的差別）
- `close` channel、`for v := range ch` 走訪
- `select` 多路接收與 timeout
- `sync.WaitGroup` 等待一群 goroutine 結束
- 用 `go test -race` 找競態（race condition）

## 前置知識

- Lab 05 完成
- 知道什麼是「並行」與「並發」（concurrency vs parallelism）的差別

## 任務

### Task 1：並行 vs 串行（`parallel.go`）

實作 `SumSquaresParallel(nums []int) int`：

- 把 nums 切成兩半，分別在兩個 goroutine 計算「平方和」
- 用 channel 把結果送回主 goroutine
- 加總後回傳

也實作對照組 `SumSquaresSerial(nums []int) int`，單純 for loop。

兩者結果必須相同。

### Task 2：Pipeline（`pipeline.go`）

實作三階段 pipeline：

```
gen → square → sum
```

- `gen(nums ...int) <-chan int`：將 nums 一個個送進 channel，送完關閉
- `square(in <-chan int) <-chan int`：把每個值平方後送出，輸入關閉時關閉輸出
- `Sum(in <-chan int) int`：把所有值加總並回傳

最後 `Sum(square(gen(1, 2, 3, 4)))` 應該得到 `1+4+9+16 = 30`。

### Task 3：Worker Pool（`pool.go`）

實作 `RunWorkers(workers int, jobs []int, work func(int) int) []int`：

- 啟動 `workers` 個 worker goroutine
- 把 `jobs` 依序發給 worker（用一個 jobs channel）
- worker 對每個 job 呼叫 `work(job)`，把結果送回 results channel
- 主 goroutine 收齊所有結果後回傳

注意：**最終回傳的順序不保證**（worker 是並行的），測試會排序後比對。

提示：用 `sync.WaitGroup` 等所有 worker 結束，再 `close(results)`。

### Task 4：Select 與 timeout（`timeout.go`）

實作 `WaitOrTimeout(ch <-chan int, d time.Duration) (int, bool)`：

- 在 `d` 之內從 `ch` 收到值 → 回傳 `(value, true)`
- 超時 → 回傳 `(0, false)`

用 `select { case v := <-ch: ...; case <-time.After(d): ... }`。

## 驗收

```bash
cd starter
go test ./...
go test -race ./...   # 一定要過！
```

## 延伸思考

- goroutine 為什麼比 OS thread 便宜？M:N 排程是什麼？
- channel 是「傳值」還是「傳參考」？傳 slice 進 channel 安全嗎？
- 為什麼 Go 強調「Don't communicate by sharing memory; share memory by communicating」？
- 什麼情況下 `sync.Mutex` 比 channel 更合適？
- 你的 `RunWorkers` 如果輸入是 1000 萬筆 jobs 會怎樣？buffered channel 該設多大？
