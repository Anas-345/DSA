package main

import "fmt"

func findMissingAndRepeatedValues(grid [][]int) []int {
	hashMap := make(map[int]int)
	n := len(grid)
	var repeatedValue int
	sum := 0
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			value, exists := hashMap[grid[i][j]]
			if exists {
				hashMap[grid[i][j]] = value + 1
				repeatedValue = grid[i][j]
			} else {
				hashMap[grid[i][j]] = 1
				sum += grid[i][j]
			}
		}
	}
	sqN := n * n
	expectedSum := (sqN * (sqN + 1)) / 2
	missingValue := expectedSum - sum
	return []int{repeatedValue, missingValue}
}

func main() {
	grid := [][]int{{1, 3}, {2, 2}}
	fmt.Println(findMissingAndRepeatedValues(grid))
}
