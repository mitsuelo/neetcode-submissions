func groupAnagrams(strs []string) [][]string {
	hm := make(map[[26]int][]string)

	for _, str := range strs {
		var count [26]int

		for _, ch := range str {
			count[ch - 'a']++
		}
		hm[count] = append(hm[count], str)
	}

	var res [][]string
	for _, gr := range hm {
		res = append(res, gr)
	}

	return res
}
