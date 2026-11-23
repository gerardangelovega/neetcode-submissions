func canPlaceFlowers(flowerbed []int, n int) bool {
	res := 0
	for i := 0; i < len(flowerbed); i++ {
		if !check(flowerbed, i) { continue }
		flowerbed[i] = 1
		res++
	}
	return res >= n
}

func check(flowerbed []int, index int) bool {
	left, right := max(index-1, 0), min(index+1, len(flowerbed)-1)
	if flowerbed[index] == 1 { return false }
	if left == index && right == index { return true }
	if left == index { return flowerbed[right] == 0 }
	if right == index { return flowerbed[left] == 0 }
	return flowerbed[left] == 0 && flowerbed[right] == 0
}