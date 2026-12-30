func productExceptSelf(nums []int) []int {
	n := len(nums)
	output := slices.Repeat([]int{1}, n)
	pref := 1
	suff := 1

	for i, num := range nums {
		output[i] = pref
		pref *= num
	}

	for i := len(nums) - 1; i >= 0; i-- {
		output[i] *= suff
		suff *= nums[i]
	}

	return output
}