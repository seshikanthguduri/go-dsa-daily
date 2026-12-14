package main

import "testing"

func TestFib(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{0, 0},
		{1, 1},
		{2, 1},
		{3, 2},
		{6, 8},
		{10, 55},
		{20, 6765},
		{40, 102334155},
	}
	for _, tt := range tests {
		if got := fib(tt.n); got != tt.want {
			t.Errorf("fib(%d) = %d, want %d", tt.n, got, tt.want)
		}
	}
}
