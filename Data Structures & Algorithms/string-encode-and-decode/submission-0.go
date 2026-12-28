type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	var res []string
	for _, s := range strs {
		res = append(res, strconv.Itoa(len(s)), "#", s)
	}
	return strings.Join(res, "")
}

func (s *Solution) Decode(encoded string) []string {
	if encoded == "" {
		return []string{}
	}
	var res []string
	i := 0

	for i < len(encoded) {
		j := i
		for encoded[j] != '#' {
			j++
		}
		length, _ := strconv.Atoi(encoded[i:j])
		res = append(res, encoded[j + 1 : j + 1 + length])
		i = j + 1 + length
	}
	return res
}
