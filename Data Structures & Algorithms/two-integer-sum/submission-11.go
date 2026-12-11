func twoSum(nums []int, target int) []int {
	cmp := make(map[int]int)
	for i, num := range nums { cmp[target-num] = i }
	for i, num := range nums { 
		if nums[cmp[num]] + num == target && cmp[num] != i { 
			return []int{ i, cmp[num] }
		} 
	}
	return []int{}
}