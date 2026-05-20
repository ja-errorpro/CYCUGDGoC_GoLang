package main

import "fmt"

func main() {
	fmt.Println(Sum(square(gen(1, 2, 3, 4))))
	fmt.Println(SumSquaresParallel([]int{1, 2, 3, 4, 5}))
}
