func hasDuplicate(nums []int) bool {
    m := map[int]int{}

	for _, num := range(nums) {
		m[num]++

		if m[num] > 1 {
			return true
		}
	}
	return false
}
