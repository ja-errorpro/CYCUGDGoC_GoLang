package main

// SumSquaresSerial: sum of x*x for x in nums, single goroutine.
func SumSquaresSerial(nums []int) int {
	// TODO: trivial for-loop
	return 0
}

// SumSquaresParallel: same result, but split into two halves and run each half
// in its own goroutine. Use a channel to collect partial sums.
func SumSquaresParallel(nums []int) int {
	// TODO: split, launch 2 goroutines, sum via channel
	return 0
}
