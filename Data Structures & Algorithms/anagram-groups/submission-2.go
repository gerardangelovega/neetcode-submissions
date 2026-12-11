func groupAnagrams(strs []string) [][]string {
	a := make(map[[26]int][]int)
	for i, str := range strs {
		key := [26]int{}
		for j := 0; j < len(str); j++ { key[str[j]-97]++ }
		a[key] = append(a[key], i)
	}
	res := [][]string{}
	for _, v := range a {
		group := []string{}
		for _, i := range v {
			group = append(group, strs[i])
		}
		res = append(res, group)
	}
	return res
}
