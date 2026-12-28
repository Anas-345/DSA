package main

import (
	"fmt"
	"sort"
)

func threeSum(nums []int) [][]int {
	triplets := [][]int{}
	sort.Ints(nums)
	for i := 0; i < len(nums); i++ {
		if i > 0 && nums[i] == nums[i-1] {
			continue
		}
		start, end := i+1, len(nums)-1
		for start < end {
			sum := nums[i] + nums[start] + nums[end]
			if sum == 0 {
				triplet := []int{nums[i], nums[start], nums[end]}
				if start > i+1 && nums[start] == nums[start-1] {
					start++
				} else if end < (len(nums)-1) && nums[end] == nums[end+1] {
					end--
				} else {

					triplets = append(triplets, triplet)
					fmt.Println("Triplet")
					fmt.Println(nums[i], " ", nums[start], " ", nums[end])
					start++
				}
			} else if sum > 0 {
				end--
			} else {
				start++
			}
		}
	}
	return triplets
}

func main() {
	nums := []int{-1, 0, 1, 2, -1, -4}
	fmt.Println(threeSum(nums))
}
