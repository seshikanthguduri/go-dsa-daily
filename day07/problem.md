# Day 7: Fibonacci with Memoization

The Fibonacci numbers form the sequence `0, 1, 1, 2, 3, 5, 8, ...` where each
number is the sum of the two before it. Given `n`, return the nth Fibonacci
number, `F(n)`.

## Example

```text
Input:  n = 6
Output: 8

Input:  n = 10
Output: 55
```

## Constraints

- `0 <= n <= 40`

## Implement

```go
func fib(n int) int
```

## Notes on complexity

The naive recursion `fib(n) = fib(n-1) + fib(n-2)` recomputes the same
subproblems over and over: it makes O(2^n) calls and uses O(n) stack space.

Memoization stores each computed value in a map or slice, so every
subproblem is solved once: O(n) time and O(n) space.

Implement it with a memo. Afterwards, try the iterative two-variable
version and note how it drops the space to O(1).
