package main

import "time"

// WaitOrTimeout returns (value, true) if a value arrives on ch within d.
// Otherwise it returns (0, false).
func WaitOrTimeout(ch <-chan int, d time.Duration) (int, bool) {
	// TODO: select { case v := <-ch: ...; case <-time.After(d): ... }
	return 0, false
}
