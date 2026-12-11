func isAnagram(s string, t string) bool {
	if len(s) != len(t) { return false }
	c := make(map[byte]int)
	for i := 0; i < len(s); i++ { c[s[i]]++ }
	for i := 0; i < len(t); i++ { if c[t[i]] == 0 { return false } else { c[t[i]]-- }}
	return true
}
