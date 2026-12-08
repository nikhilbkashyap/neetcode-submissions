func twoSum(nums []int, target int) []int {
	for i:= range nums {
		j:=i+1
		for j< len(nums) {
			if nums[i]+nums[j]==target {
				return []int{i,j}
			}
			j++
		}
		i++
	}
	return nil
}