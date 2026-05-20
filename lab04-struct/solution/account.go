package main

import (
	"errors"
	"fmt"
)

type BankAccount struct {
	Owner   string
	Balance float64
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount < 0 {
		return errors.New("deposit: amount must be non-negative")
	}
	a.Balance += amount
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount < 0 {
		return errors.New("withdraw: amount must be non-negative")
	}
	if amount > a.Balance {
		return fmt.Errorf("withdraw: insufficient funds (balance %.2f, requested %.2f)", a.Balance, amount)
	}
	a.Balance -= amount
	return nil
}

func (a BankAccount) String() string {
	return fmt.Sprintf("%s: $%.2f", a.Owner, a.Balance)
}
