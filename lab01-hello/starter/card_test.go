package main

import "testing"

func TestBuildCard(t *testing.T) {
	tests := []struct {
		name   string
		nameIn string
		age    int
		height float64
		want   string
	}{
		{"alice", "Alice", 25, 165.5, "Name: Alice\nAge: 25\nHeight: 165.5 cm"},
		{"bob", "Bob", 30, 180.0, "Name: Bob\nAge: 30\nHeight: 180.0 cm"},
		{"empty name", "", 0, 0, "Name: \nAge: 0\nHeight: 0.0 cm"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := BuildCard(tc.nameIn, tc.age, tc.height)
			if got != tc.want {
				t.Errorf("BuildCard(%q, %d, %v) =\n%q\nwant\n%q", tc.nameIn, tc.age, tc.height, got, tc.want)
			}
		})
	}
}
