func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	// нулевой массив на 26 элементов (англ. алфавит) 
	count := [26]int{}

	// находим местоположение каждого символа из строк в алфавите
	// если элементы есть в обоих строках, то они взаимоуничтожаются
	for i, _ := range s {
		count[s[i]-'a']++
		count[t[i]-'a']--
	}

	// если массив не нулевой, то это не анаграммы
	for _, v := range count {
		if v != 0 {
			return false
		}
	}
	return true
}
