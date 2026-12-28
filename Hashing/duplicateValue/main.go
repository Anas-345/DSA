package main

import "fmt"

func findDuplicate(nums []int) int {
	hashMap := make(map[int]bool)
	for i := 0; i < len(nums); i++ {
		_, exists := hashMap[nums[i]]
		if exists {
			return nums[i]
		}
		hashMap[nums[i]] = true
	}
	return 0
}

func main() {
	nums := []int{1, 3, 4, 2, 2}
	fmt.Println(findDuplicate(nums))
}
