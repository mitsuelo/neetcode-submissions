func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}
	
	sRunes, tRunes := []rune(s), []rune(t)

	// сортировка слайсов рун в алфавитном порядке
	sort.Slice(sRunes, func(i, j int) bool {
		return sRunes[i] < sRunes[j]
	})
	sort.Slice(tRunes, func(i, j int) bool {
		return tRunes[i] < tRunes[j]
	})

	// сравнение каждого элемента слайсов
	for i := range sRunes {
		if sRunes[i] != tRunes[i] {
			return false
		}
	}
	return true
}
