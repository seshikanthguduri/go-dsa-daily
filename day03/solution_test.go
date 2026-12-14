package main

import "testing"

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		{"classic", "A man, a plan, a canal: Panama", true},
		{"not palindrome", "race a car", false},
		{"empty after cleaning", " ", true},
		{"digits", "0P", false},
		{"simple", "madam", true},
		{"mixed case", "No 'x' in Nixon", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isPalindrome(tt.s); got != tt.want {
				t.Errorf("isPalindrome(%q) = %v, want %v", tt.s, got, tt.want)
			}
		})
	}
}
