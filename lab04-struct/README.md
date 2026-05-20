# Lab 04 — Struct 與 Method

## 目標

- 定義 struct、初始化（位置式 / 命名式 / 零值）
- 為 struct 加上 method
- 區分 **value receiver** 與 **pointer receiver**，知道何時用哪個
- Struct embedding（組合勝過繼承）
- Struct tag 與 JSON 互轉

## 前置知識

- Lab 03 完成
- 知道 struct 是「值型別」

## 任務

### Task 1：Rectangle / Circle（`shapes.go`）

定義兩個 struct：

```go
type Rectangle struct { Width, Height float64 }
type Circle    struct { Radius float64 }
```

為它們各自實作：

- `Area() float64`
- `Perimeter() float64`

要求：用 **value receiver**（這些結構小，且方法不修改狀態）。
`Circle` 的圓周率用 `math.Pi`。

### Task 2：BankAccount（`account.go`）

```go
type BankAccount struct { Owner string; Balance float64 }
```

實作：

- `(*BankAccount) Deposit(amount float64) error`：存款，金額 < 0 回傳錯誤
- `(*BankAccount) Withdraw(amount float64) error`：提款，金額 < 0 或 超過餘額回傳錯誤
- `(BankAccount) String() string`：實作 `fmt.Stringer`，格式 `"<Owner>: $<Balance with 2 decimals>"`

要求：`Deposit` 與 `Withdraw` **必須**用 pointer receiver（會修改狀態）。

### Task 3：Embedding（`person.go`）

```go
type Address struct { City, Country string }
type Person  struct { Name string; Age int; Address } // Address 直接 embed
```

實作 `(Person) FullInfo() string`，格式：

```
<Name>, <Age>, <City>, <Country>
```

並且要可以直接寫 `p.City` 而不是 `p.Address.City`（embedding 的好處）。

## 驗收

```bash
cd starter
go test ./...
```

## 延伸思考

- 什麼時候用 value receiver、什麼時候用 pointer receiver？
  - 一個 rule of thumb：要修改狀態、struct 大、或為了一致性 → pointer
- 為什麼 `String()` 用 value receiver、`Deposit` 用 pointer receiver？把它們互換會發生什麼？
- Embedding 是不是「繼承」？跟 Java/C++ 的繼承差在哪？
- 寫一個 `Rectangle` 變數的零值（zero value）是什麼？需要顯式初始化嗎？
