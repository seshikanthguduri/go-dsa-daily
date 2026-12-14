# Day 4: Reverse a Singly Linked List

Given the head of a singly linked list, reverse the list and return the
new head.

## Example

```text
Input:  head = [1, 2, 3, 4, 5]
Output: [5, 4, 3, 2, 1]
```

## Constraints

- The number of nodes is in the range `[0, 5000]`.
- `-5000 <= Node.Val <= 5000`

## Implement

The node type is already defined in `solution.go`:

```go
type ListNode struct {
	Val  int
	Next *ListNode
}

func reverseList(head *ListNode) *ListNode
```

Hint: walk the list with three pointers (prev, curr, next) and flip each
`Next` pointer as you go. Try the recursive version afterwards and compare.
