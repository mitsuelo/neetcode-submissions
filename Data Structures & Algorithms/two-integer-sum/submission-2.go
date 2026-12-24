func twoSum(nums []int, target int) []int {
    hm := make(map[int]int, len(nums))
	
	for i, val := range nums {
		// hm[ключ(элемент)] = значение(индекс)
		// {2: 0, 5: 1, 8: 2, ...}
		hm[val] = i
	}

	// снова итерируемся по nums
	for i, val := range nums {
		// находим для каждого val число которое необходимо добавить
		// для получения target
		diff := target - val
		// смотрим в мапе это число и получаем индекс и true/false
		j, found := hm[diff]

		// если true && j не там же где и i возвращаем оба индекса
		if found && j != i {
			return []int{i, j}
		}
	}
	return []int{}
}
