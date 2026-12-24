func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	hm_s := make(map[rune]int, len(s))
	hm_t := make(map[rune]int, len(t))

	for _, val := range s {
		hm_s[val]++
	}

	for _, val := range t {
		hm_t[val]++
	}

	return maps.Equal(hm_s, hm_t)
}
