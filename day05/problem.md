# Day 5: Valid Parentheses

Given a string `s` containing just the characters `(`, `)`, `{`, `}`, `[`
and `]`, return `true` if the string is valid, and `false` otherwise.

A string is valid if:

1. Every opening bracket is closed by a bracket of the same type.
2. Brackets are closed in the correct order.
3. Every closing bracket has a corresponding opening bracket.

## Example

```text
Input:  s = "()[]{}"
Output: true

Input:  s = "(]"
Output: false
```

## Constraints

- `1 <= len(s) <= 10^4`
- `s` consists only of the characters `()[]{}`.

## Implement

```go
func isValid(s string) bool
```

Hint: push opening brackets onto a stack. For each closing bracket, the top
of the stack must be its matching opener.
