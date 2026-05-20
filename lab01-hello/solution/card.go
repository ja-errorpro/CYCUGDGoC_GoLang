package main

import "fmt"

func BuildCard(name string, age int, height float64) string {
	return fmt.Sprintf("Name: %s\nAge: %d\nHeight: %.1f cm", name, age, height)
}
