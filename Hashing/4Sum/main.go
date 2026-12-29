package main

import (
	"fmt"
	"sort"
)

func fourSum(nums []int, target int) [][]int {
	quadralets := [][]int{}
	sort.Ints(nums)
	for outerStart := 0; outerStart < len(nums)-3; outerStart++ {
		if outerStart > 0 && nums[outerStart] == nums[outerStart-1] {
			continue
		}
		for outerEnd := len(nums) - 1; outerEnd > outerStart+2; outerEnd-- {
			if outerEnd < len(nums)-1 && nums[outerEnd] == nums[outerEnd+1] {
				continue
			}
			start, end := outerStart+1, outerEnd-1
			for start < end {
				sum := nums[outerStart] + nums[start] + nums[end] + nums[outerEnd]
				if sum == target {
					quadralet := []int{nums[outerStart], nums[start], nums[end], nums[outerEnd]}
					if start > outerStart+1 && nums[start] == nums[start-1] {
						start++
					} else if end < outerEnd-1 && nums[end] == nums[end+1] {
						end--
					} else {
						quadralets = append(quadralets, quadralet)
						start++
						end--
					}
				} else if sum > target {
					end--
				} else {
					start++
				}
			}
		}
	}
	return quadralets
}

func main() {
	nums := []int{2, 2, 2, 2, 2}
	target := 8
	fmt.Println(fourSum(nums, target))
}
