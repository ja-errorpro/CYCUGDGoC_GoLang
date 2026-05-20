package main

import "fmt"

type Address struct {
	City, Country string
}

type Person struct {
	Name string
	Age  int
	Address
}

func (p Person) FullInfo() string {
	return fmt.Sprintf("%s, %d, %s, %s", p.Name, p.Age, p.City, p.Country)
}
