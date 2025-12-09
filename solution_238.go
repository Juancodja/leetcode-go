package main

func productExceptSelf(nums []int) []int {
	sol := make([]int, len(nums))
	prod := 1

	for i := range nums {
		sol[i] = prod
		prod *= nums[i]
	}
	prod = 1
	for i := len(nums) - 1; i >= 0; i-- {
		sol[i] *= prod
		prod *= nums[i]
	}
	return sol
}
