package main

func Reverse(nums []int) []int {
	n := len(nums)
	out := make([]int, n)
	for i, v := range nums {
		out[n-1-i] = v
	}
	return out
}

func Max(nums []int) (int, bool) {
	if len(nums) == 0 {
		return 0, false
	}
	m := nums[0]
	for _, v := range nums[1:] {
		if v > m {
			m = v
		}
	}
	return m, true
}
