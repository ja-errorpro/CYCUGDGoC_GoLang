package main

import (
	"fmt"
	"math"
	"testing"
)

func TestRectangle(t *testing.T) {
	r := Rectangle{Width: 3, Height: 4}
	if r.Area() != 12 {
		t.Errorf("area = %v, want 12", r.Area())
	}
	if r.Perimeter() != 14 {
		t.Errorf("perimeter = %v, want 14", r.Perimeter())
	}
}

func TestCircle(t *testing.T) {
	c := Circle{Radius: 1}
	if math.Abs(c.Area()-math.Pi) > 1e-9 {
		t.Errorf("area = %v, want %v", c.Area(), math.Pi)
	}
	if math.Abs(c.Perimeter()-2*math.Pi) > 1e-9 {
		t.Errorf("perimeter = %v, want %v", c.Perimeter(), 2*math.Pi)
	}
}

func TestBankAccount(t *testing.T) {
	a := &BankAccount{Owner: "Alice"}

	if err := a.Deposit(100); err != nil || a.Balance != 100 {
		t.Errorf("Deposit(100) -> balance=%v err=%v", a.Balance, err)
	}
	if err := a.Deposit(-10); err == nil {
		t.Errorf("Deposit(-10) expected error")
	}
	if err := a.Withdraw(40); err != nil || a.Balance != 60 {
		t.Errorf("Withdraw(40) -> balance=%v err=%v", a.Balance, err)
	}
	if err := a.Withdraw(1000); err == nil {
		t.Errorf("Withdraw(1000) expected overdraft error")
	}
	if err := a.Withdraw(-1); err == nil {
		t.Errorf("Withdraw(-1) expected negative error")
	}

	want := "Alice: $60.00"
	if got := fmt.Sprint(*a); got != want {
		t.Errorf("String = %q, want %q", got, want)
	}
}

func TestPerson(t *testing.T) {
	p := Person{
		Name:    "Bob",
		Age:     30,
		Address: Address{City: "Taipei", Country: "Taiwan"},
	}
	// embedded fields should be reachable directly
	if p.City != "Taipei" {
		t.Errorf("p.City = %q, want Taipei", p.City)
	}
	want := "Bob, 30, Taipei, Taiwan"
	if got := p.FullInfo(); got != want {
		t.Errorf("FullInfo = %q, want %q", got, want)
	}
}
