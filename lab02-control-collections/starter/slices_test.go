package main

import (
	"reflect"
	"testing"
)

func TestReverse(t *testing.T) {
	in := []int{1, 2, 3, 4, 5}
	want := []int{5, 4, 3, 2, 1}
	got := Reverse(in)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Reverse = %v, want %v", got, want)
	}
	// input must not be mutated
	if !reflect.DeepEqual(in, []int{1, 2, 3, 4, 5}) {
		t.Errorf("input was mutated: %v", in)
	}
}

func TestMax(t *testing.T) {
	tests := []struct {
		in     []int
		want   int
		wantOk bool
	}{
		{nil, 0, false},
		{[]int{}, 0, false},
		{[]int{42}, 42, true},
		{[]int{3, 1, 4, 1, 5, 9, 2, 6}, 9, true},
		{[]int{-3, -1, -7}, -1, true},
	}
	for _, tc := range tests {
		got, ok := Max(tc.in)
		if ok != tc.wantOk {
			t.Errorf("Max(%v) ok = %v, want %v", tc.in, ok, tc.wantOk)
		}
		if ok && got != tc.want {
			t.Errorf("Max(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
