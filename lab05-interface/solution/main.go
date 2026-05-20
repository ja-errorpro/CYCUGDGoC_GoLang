package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	shapes := []Shape{Rectangle{3, 4}, Circle{Radius: 5}}
	fmt.Println("total area:", TotalArea(shapes))

	var l Logger = NewConsoleLogger(os.Stdout)
	l.Log("hello, interfaces")

	_, err := Lookup(map[string]string{}, "x")
	var nfe *NotFoundError
	if errors.As(err, &nfe) {
		fmt.Println("missing key:", nfe.Key)
	}
}
