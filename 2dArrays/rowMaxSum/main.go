package main

import "fmt"

func main() {
	matrix := [][]int{
		{1, 2, 3},
		{4, 3, 2},
		{5, 1, 1},
	}
	highestRowSum := 0

	for i := 0; i < 3; i++ {
		rowSum := 0
		for j := 0; j < 3; j++ {
			rowSum += matrix[i][j]
		}
		if rowSum > highestRowSum {
			highestRowSum = rowSum
		}
	}
	fmt.Println(highestRowSum)
}
