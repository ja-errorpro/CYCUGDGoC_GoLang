package main

// RunWorkers spawns `workers` goroutines that consume `jobs`,
// each applying `work` and sending the result back.
// The returned slice contains all results (order is not guaranteed).
func RunWorkers(workers int, jobs []int, work func(int) int) []int {
	// TODO: jobs channel, results channel, sync.WaitGroup
	return nil
}
