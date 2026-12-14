# Day 2: Valid Anagram

Given two strings `s` and `t`, return `true` if `t` is an anagram of `s`,
and `false` otherwise.

An anagram uses exactly the same characters, each the same number of times,
in any order.

## Example

```text
Input:  s = "anagram", t = "nagaram"
Output: true

Input:  s = "rat", t = "car"
Output: false
```

## Constraints

- `1 <= len(s), len(t) <= 5 * 10^4`
- `s` and `t` consist of lowercase English letters.

## Implement

```go
func isAnagram(s string, t string) bool
```

Hint: count character frequencies. If the lengths differ, the answer is
immediately false.
