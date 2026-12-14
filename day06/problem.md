# Day 6: Binary Search

Given an array of integers `nums` sorted in ascending order and an integer
`target`, return the index of `target` if it is in `nums`, or `-1` if it is
not.

The solution must run in O(log n) time.

## Example

```text
Input:  nums = [-1, 0, 3, 5, 9, 12], target = 9
Output: 4

Input:  nums = [-1, 0, 3, 5, 9, 12], target = 2
Output: -1
```

## Constraints

- `1 <= len(nums) <= 10^4`
- `-10^4 < nums[i], target < 10^4`
- All values in `nums` are unique and sorted in ascending order.

## Implement

```go
func search(nums []int, target int) int
```

## Variant to try next

Search insert position: if `target` is not found, return the index where it
would be inserted to keep the array sorted. Notice that when the loop ends,
the left pointer already holds that index. Add `searchInsert` with the same
signature and a few tests of your own.
