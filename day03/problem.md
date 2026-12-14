# Day 3: Valid Palindrome

Given a string `s`, return `true` if it is a palindrome after converting all
uppercase letters to lowercase and removing all non-alphanumeric characters.
Return `false` otherwise.

## Example

```text
Input:  s = "A man, a plan, a canal: Panama"
Output: true

Input:  s = "race a car"
Output: false
```

## Constraints

- `1 <= len(s) <= 2 * 10^5`
- `s` consists only of printable ASCII characters.

## Implement

```go
func isPalindrome(s string) bool
```

Hint: two pointers, one at each end, skipping non-alphanumeric characters
and comparing case-insensitively. O(n) time, O(1) extra space.
