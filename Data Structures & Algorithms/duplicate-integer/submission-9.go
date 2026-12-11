func hasDuplicate(nums []int) bool {
	freq := make(map[int]struct{})
	for _, num := range nums {
		_, e := freq[num];
		if e { return true }
		freq[num] = struct{}{}
	}
	return false
}