package main

import (
	"math"
	"testing"
)

func TestCelsiusToFahrenheit(t *testing.T) {
	tests := []struct {
		c, want float64
	}{
		{0, 32},
		{100, 212},
		{-40, -40},
		{25, 77},
	}
	for _, tc := range tests {
		got := CelsiusToFahrenheit(tc.c)
		if math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("CelsiusToFahrenheit(%v) = %v, want %v", tc.c, got, tc.want)
		}
	}
}
