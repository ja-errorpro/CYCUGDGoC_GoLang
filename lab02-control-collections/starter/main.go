package main

import "fmt"

func main() {
	fmt.Println(FizzBuzz(15))
	fmt.Println(CountLetters("Hello, Go!"))
	fmt.Println(Reverse([]int{1, 2, 3, 4, 5}))
	m, ok := Max([]int{3, 1, 4, 1, 5, 9, 2, 6})
	fmt.Println(m, ok)
}
