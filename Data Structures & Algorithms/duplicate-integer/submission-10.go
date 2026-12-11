func hasDuplicate(nums []int) bool {
	res := make(map[int]struct{})
	for _, num := range nums {
		if _, e := res[num]; e { return true } else { res[num] = struct{}{} }
	}
	return false
}