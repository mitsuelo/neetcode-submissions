func hasDuplicate(nums []int) bool {
	n := make(map[int]struct{}, len(nums))
    for _, val := range nums {
		if _, ex := n[val]; ex {
			return true
		}
		n[val] = struct{}{}
	}
	return false
}
