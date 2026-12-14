package main

import (
	"reflect"
	"testing"
)

func buildList(vals []int) *ListNode {
	var head *ListNode
	for i := len(vals) - 1; i >= 0; i-- {
		head = &ListNode{Val: vals[i], Next: head}
	}
	return head
}

func listToSlice(head *ListNode) []int {
	out := []int{}
	for n := head; n != nil; n = n.Next {
		out = append(out, n.Val)
	}
	return out
}

func TestReverseList(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"five nodes", []int{1, 2, 3, 4, 5}, []int{5, 4, 3, 2, 1}},
		{"two nodes", []int{1, 2}, []int{2, 1}},
		{"single node", []int{1}, []int{1}},
		{"empty", []int{}, []int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := listToSlice(reverseList(buildList(tt.in)))
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("reverseList(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}
