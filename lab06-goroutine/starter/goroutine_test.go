package main

import (
	"sort"
	"testing"
	"time"
)

func TestSumSquares(t *testing.T) {
	in := []int{1, 2, 3, 4, 5}
	want := 1 + 4 + 9 + 16 + 25
	if got := SumSquaresSerial(in); got != want {
		t.Errorf("serial = %d, want %d", got, want)
	}
	if got := SumSquaresParallel(in); got != want {
		t.Errorf("parallel = %d, want %d", got, want)
	}
}

func TestPipeline(t *testing.T) {
	got := Sum(square(gen(1, 2, 3, 4)))
	want := 1 + 4 + 9 + 16
	if got != want {
		t.Errorf("pipeline = %d, want %d", got, want)
	}
}

func TestRunWorkers(t *testing.T) {
	jobs := []int{1, 2, 3, 4, 5, 6, 7, 8}
	results := RunWorkers(3, jobs, func(x int) int { return x * 10 })
	if len(results) != len(jobs) {
		t.Fatalf("len(results) = %d, want %d", len(results), len(jobs))
	}
	sort.Ints(results)
	want := []int{10, 20, 30, 40, 50, 60, 70, 80}
	for i, v := range results {
		if v != want[i] {
			t.Errorf("results[%d] = %d, want %d", i, v, want[i])
		}
	}
}

func TestWaitOrTimeout(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 42
	v, ok := WaitOrTimeout(ch, 100*time.Millisecond)
	if !ok || v != 42 {
		t.Errorf("got (%d, %v), want (42, true)", v, ok)
	}

	empty := make(chan int)
	v, ok = WaitOrTimeout(empty, 20*time.Millisecond)
	if ok || v != 0 {
		t.Errorf("timeout: got (%d, %v), want (0, false)", v, ok)
	}
}
