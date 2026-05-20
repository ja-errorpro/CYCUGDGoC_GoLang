package main

import "sync"

func RunWorkers(workers int, jobs []int, work func(int) int) []int {
	jobsCh := make(chan int)
	resultsCh := make(chan int, len(jobs))

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobsCh {
				resultsCh <- work(j)
			}
		}()
	}

	go func() {
		for _, j := range jobs {
			jobsCh <- j
		}
		close(jobsCh)
	}()

	go func() {
		wg.Wait()
		close(resultsCh)
	}()

	out := make([]int, 0, len(jobs))
	for r := range resultsCh {
		out = append(out, r)
	}
	return out
}
