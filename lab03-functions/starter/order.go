package main

// DeferOrder must return []string{"c", "b", "a"} by using deferred calls
// that append "a", "b", "c" in that order.
func DeferOrder() []string {
	out := []string{}
	// TODO: defer three appends so the final order is c, b, a
	return out
}
