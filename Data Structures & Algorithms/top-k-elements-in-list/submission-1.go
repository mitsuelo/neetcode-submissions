func topKFrequent(nums []int, k int) []int {
	counter := make(map[int]int, len(nums))
	freq := make([][]int, len(nums) + 1)

	for _, v := range nums {
		counter[v]++
	}

	for val, cnt := range counter {
		freq[cnt] = append(freq[cnt], val)
	}

	res := []int{}
	for i := len(freq) - 1; i > 0; i-- {
		for _, val := range freq[i] {
			res = append(res, val)
			if len(res) == k {
				return res
			}			
		}
	}
	return res
}
