func groupAnagrams(strs []string) [][]string {
	hm := make(map[string][]string)

	for _, str := range strs {
		sortedStr := sortStr(str)
		hm[sortedStr] = append(hm[sortedStr], str)
	}

	var res [][]string
	for _, gr := range hm {
		res = append(res, gr)
	}
	return res
}
func sortStr(s string) string {
	chrs := []rune(s)
	sort.Slice(chrs, func(i, j int) bool {
		return chrs[i] < chrs[j]
	})
	return string(chrs)
}

