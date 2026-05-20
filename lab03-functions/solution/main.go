package main

import "fmt"

func main() {
	q, err := Divide(10, 3)
	fmt.Println(q, err)
	fmt.Println(Sum(1, 2, 3, 4, 5))
	c := NewCounter()
	fmt.Println(c(), c(), c())
	fmt.Println(DeferOrder())
}
