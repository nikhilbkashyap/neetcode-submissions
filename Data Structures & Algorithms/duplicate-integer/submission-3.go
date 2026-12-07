func hasDuplicate(nums []int) bool {
    
	m:= make(map[int]int)
	 for i:= range nums {
		m[nums[i]]++
	 }
	for _,v:= range m {
		if v>1 {
			return true
		}
	}
	return false
}
