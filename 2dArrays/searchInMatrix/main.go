package main

import "fmt"

func searchMatrix(matrix [][]int, target int) bool {
	outerStart, outerEnd := 0, len(matrix)-1
	for outerStart <= outerEnd {
		outerMid := int((outerStart + outerEnd) / 2)
		if matrix[outerMid][0] > target {
			outerEnd = outerMid - 1
		} else if matrix[outerMid][len(matrix[outerMid])-1] < target {
			outerStart = outerMid + 1
		} else {
			innerStart, innerEnd := 0, len(matrix[outerMid])-1
			for innerStart <= innerEnd {
				mid := int((innerStart + innerEnd) / 2)
				if matrix[outerMid][mid] == target {
					return true
				} else if matrix[outerMid][mid] > target {
					innerEnd = mid - 1
				} else {
					innerStart = mid + 1
				}
			}
			return false
		}
	}
	return false
}

func main() {
	matrix := [][]int{{1, 3, 5, 7}, {10, 11, 16, 20}, {23, 30, 34, 60}}
	target := 3
	fmt.Println(searchMatrix(matrix, target))
}
