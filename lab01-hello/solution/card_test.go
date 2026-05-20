package main

import "testing"

func TestBuildCard(t *testing.T) {
	got := BuildCard("Alice", 25, 165.5)
	want := "Name: Alice\nAge: 25\nHeight: 165.5 cm"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
