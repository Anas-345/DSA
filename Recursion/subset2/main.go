package main

import "fmt"

func subsets(nums []int) [][]int {
	result := [][]int{}
	ans := []int{}
	subsetsHelper(nums, ans, 0, &result)
	return result
}

func subsetsHelper(nums []int, ans []int, i int, result *[][]int) {
	if i == len(nums) {
		ansCopy := append([]int{}, ans...)
		*result = append(*result, ansCopy)
		return
	}
	ans = append(ans, nums[i])
	subsetsHelper(nums, ans, i+1, result)
	ans = ans[:len(ans)-1]
	subsetsHelper(nums, ans, i+1, result)
}

func main() {
	nums := []int{1, 2, 3}
	fmt.Println(subsets(nums))
}
