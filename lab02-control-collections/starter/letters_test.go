package main

import (
	"reflect"
	"testing"
)

func TestCountLetters(t *testing.T) {
	tests := []struct {
		in   string
		want map[rune]int
	}{
		{"", map[rune]int{}},
		{"abc", map[rune]int{'a': 1, 'b': 1, 'c': 1}},
		{"Go go!", map[rune]int{'G': 1, 'o': 2, 'g': 1}},
		{"a b c 1 2 3", map[rune]int{'a': 1, 'b': 1, 'c': 1}},
	}
	for _, tc := range tests {
		got := CountLetters(tc.in)
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("CountLetters(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
