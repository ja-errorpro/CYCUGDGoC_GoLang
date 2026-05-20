package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestDivide(t *testing.T) {
	q, err := Divide(10, 3)
	if err != nil || q != 3 {
		t.Errorf("Divide(10,3) = %d, %v; want 3, nil", q, err)
	}
	_, err = Divide(1, 0)
	if err == nil {
		t.Errorf("Divide(1, 0) expected error, got nil")
	}
}

func TestSum(t *testing.T) {
	tests := []struct {
		in   []int
		want int
	}{
		{nil, 0},
		{[]int{}, 0},
		{[]int{1, 2, 3}, 6},
		{[]int{-1, 1}, 0},
	}
	for _, tc := range tests {
		got := Sum(tc.in...)
		if got != tc.want {
			t.Errorf("Sum(%v) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestNewCounter(t *testing.T) {
	c1 := NewCounter()
	if c1() != 1 || c1() != 2 {
		t.Errorf("c1 should produce 1, 2")
	}
	c2 := NewCounter()
	if c2() != 1 {
		t.Errorf("c2 should start at 1, not be affected by c1")
	}
	if c1() != 3 {
		t.Errorf("c1 should resume at 3")
	}
}

func TestReadFirstLine(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "in.txt")
	if err := os.WriteFile(p, []byte("first\nsecond\n"), 0644); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFirstLine(p)
	if err != nil || got != "first" {
		t.Errorf("ReadFirstLine = %q, %v; want \"first\", nil", got, err)
	}

	_, err = ReadFirstLine(filepath.Join(dir, "missing.txt"))
	if err == nil {
		t.Errorf("expected error for missing file")
	}
}

func TestDeferOrder(t *testing.T) {
	got := DeferOrder()
	want := []string{"c", "b", "a"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("DeferOrder = %v, want %v", got, want)
	}
}
