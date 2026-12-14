package main

import "testing"

func TestIsAnagram(t *testing.T) {
	tests := []struct {
		name string
		s, t string
		want bool
	}{
		{"basic", "anagram", "nagaram", true},
		{"not anagram", "rat", "car", false},
		{"same string", "listen", "listen", true},
		{"different lengths", "ab", "aab", false},
		{"repeated letters", "aacc", "ccac", false},
		{"single char", "a", "a", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isAnagram(tt.s, tt.t); got != tt.want {
				t.Errorf("isAnagram(%q, %q) = %v, want %v", tt.s, tt.t, got, tt.want)
			}
		})
	}
}
