package main

import "fmt"

func main() {
	r := Rectangle{Width: 3, Height: 4}
	fmt.Println("Area:", r.Area(), "Perim:", r.Perimeter())

	a := &BankAccount{Owner: "Alice"}
	_ = a.Deposit(100)
	_ = a.Withdraw(40)
	fmt.Println(a)

	p := Person{Name: "Bob", Age: 30, Address: Address{City: "Taipei", Country: "Taiwan"}}
	fmt.Println(p.FullInfo())
}
