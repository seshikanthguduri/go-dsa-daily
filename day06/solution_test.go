package main

import "testing"

func TestSearch(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		target int
		want   int
	}{
		{"found middle", []int{-1, 0, 3, 5, 9, 12}, 9, 4},
		{"not found", []int{-1, 0, 3, 5, 9, 12}, 2, -1},
		{"first element", []int{-1, 0, 3, 5, 9, 12}, -1, 0},
		{"last element", []int{-1, 0, 3, 5, 9, 12}, 12, 5},
		{"single found", []int{5}, 5, 0},
		{"single missing", []int{5}, -5, -1},
		{"below range", []int{1, 2, 3}, 0, -1},
		{"above range", []int{1, 2, 3}, 4, -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := search(tt.nums, tt.target); got != tt.want {
				t.Errorf("search(%v, %d) = %d, want %d", tt.nums, tt.target, got, tt.want)
			}
		})
	}
}
