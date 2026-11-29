func hasDuplicate(nums []int) bool {
    m := map[int]bool{}

	for _, num := range nums {
		_, exists := m[num]

		if exists {
			return true
		}

		m[num] = true
	}
	return false
}
