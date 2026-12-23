func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	hm_s := make(map[rune]int, len(s))
	hm_t := make(map[rune]int, len(t))

	for _, char := range s {
		hm_s[char]++
	}

	for _, char := range t {
		hm_t[char]++
	}

	for key, val := range hm_s {
		if hm_t[key] != val {
			return false
		}
	}
	return true
}
