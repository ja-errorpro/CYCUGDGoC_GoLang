package main

// gen pushes nums into a channel and closes it.
func gen(nums ...int) <-chan int {
	// TODO
	return nil
}

// square reads from in, sends squared values, closes output when input closes.
func square(in <-chan int) <-chan int {
	// TODO
	return nil
}

// Sum drains the channel and returns the total.
func Sum(in <-chan int) int {
	// TODO
	return 0
}
