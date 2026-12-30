package main

import "fmt"

func subarraySum(nums []int, k int) int {
	subarrayCount := 0
	hashMap := make(map[int]int)
	hashMap[0] = 1
	sum := 0
	for i := 0; i < len(nums); i++ {
		sum += nums[i]
		val, ok := hashMap[sum]

		reqSum := sum - k
		if val, ok := hashMap[reqSum]; ok {
			subarrayCount += val
		}
		if ok {
			hashMap[sum] = val + 1
		} else {
			hashMap[sum] = 1
		}
	}
	return subarrayCount
}

func main() {
	nums := []int{1, 1, 1}
	k := 2
	fmt.Println(subarraySum(nums, k))
}
