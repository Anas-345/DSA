package main

import "fmt"

func recursiveBinarySearch(nums []int, st int, end int, target int) bool {
	mid := int((st + end) / 2)
	if st > end {
		return false
	}
	if nums[mid] == target {
		return true
	}
	if nums[mid] > target {
		return recursiveBinarySearch(nums, st, mid-1, target)
	} else {
		return recursiveBinarySearch(nums, mid+1, end, target)
	}
}

func main() {
	nums := []int{1, 2, 3, 4, 5, 6}
	fmt.Println(recursiveBinarySearch(nums, 0, len(nums)-1, 5))
}
