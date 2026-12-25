func topKFrequent(nums []int, k int) []int {
	hm := make(map[int]int, len(nums))

	// заполняем мапу частотой повторений каждого элемента nums
	for _, v := range nums {
		hm[v]++
	}
	
	pairs := make([][2]int, len(hm))

	for val, freq := range hm {
		pairs = append(pairs, [2]int{freq, val})
	}

	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i][0] > pairs[j][0]
	})

	result := make([]int, k)
	for i := 0; i < k; i++ {
		result[i] = pairs[i][1]
	}

	return result
}
