package main

func SumSquaresSerial(nums []int) int {
	total := 0
	for _, n := range nums {
		total += n * n
	}
	return total
}

func SumSquaresParallel(nums []int) int {
	mid := len(nums) / 2
	ch := make(chan int, 2)
	go func() { ch <- SumSquaresSerial(nums[:mid]) }()
	go func() { ch <- SumSquaresSerial(nums[mid:]) }()
	return <-ch + <-ch
}
