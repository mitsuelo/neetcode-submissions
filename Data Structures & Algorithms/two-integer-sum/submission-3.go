func twoSum(nums []int, target int) []int {
    prevMap := make(map[int]int)

	for i, val := range nums {
		diff := target - val
		j, found := prevMap[diff]

		if found {
			return []int{j, i}
		}
		prevMap[val] = i
	}
	return []int{}
}
