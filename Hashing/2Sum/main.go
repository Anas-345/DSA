package main

import (
	"fmt"
)

func twoSum(nums []int, target int) []int {
	hashMap := make(map[int]int)
	for i := 0; i < len(nums); i++ {
		secondValue := target - nums[i]
		value, exist := hashMap[secondValue]
		if exist {
			return []int{i, value}
		}
		hashMap[nums[i]] = i
	}
	return []int{}
}

func main() {
	nums := []int{2, 7, 11, 15}
	target := 9
	fmt.Println(twoSum(nums, target))
}
