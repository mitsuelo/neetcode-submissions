func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	sl_s := []byte(s)
	sl_t := []byte(t)

	sort.Slice(sl_s, func(i, j int) bool {
		return sl_s[i] < sl_s[j]
	})
	sort.Slice(sl_t, func(i, j int) bool {
		return sl_t[i] < sl_t[j]
	})

	return string(sl_s) == string(sl_t)
}
