# Day 1: Two Sum

Given an array of integers `nums` and an integer `target`, return the indices
of the two numbers that add up to `target`.

Assume exactly one solution exists. The same element may not be used twice.
The answer may be returned in any order.

## Example

```text
Input:  nums = [2, 7, 11, 15], target = 9
Output: [0, 1]
```

## Constraints

- `2 <= len(nums) <= 10^4`
- `-10^9 <= nums[i] <= 10^9`
- `-10^9 <= target <= 10^9`

## Implement

```go
func twoSum(nums []int, target int) []int
```

Hint: store each value's index in a hash map as you scan, and check whether
`target - nums[i]` is already in the map. That gives an O(n) solution.
