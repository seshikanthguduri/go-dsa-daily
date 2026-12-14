package main

import "testing"

func TestIsValid(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		{"single pair", "()", true},
		{"all types", "()[]{}", true},
		{"mismatched", "(]", false},
		{"wrong order", "([)]", false},
		{"nested", "{[]}", true},
		{"unclosed", "(", false},
		{"extra closer", ")", false},
		{"long valid", "(([]){})", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValid(tt.s); got != tt.want {
				t.Errorf("isValid(%q) = %v, want %v", tt.s, got, tt.want)
			}
		})
	}
}
