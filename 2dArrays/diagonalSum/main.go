package main

import "fmt"

func main() {
	matrix := [][]int{
		{1, 2, 3, 4},
		{5, 6, 7, 8},
		{9, 10, 11, 12},
		{13, 14, 15, 16},
	}
	i, j := 0, len(matrix)-1
	primaryDiagonalSum, secondaryDiagonalSum := 0, 0
	for i < len(matrix) {
		primaryDiagonalSum += matrix[i][i]
		secondaryDiagonalSum += matrix[i][j]
		i++
		j--
	}

	fmt.Println("Primary Diagonal sum: ", primaryDiagonalSum)
	fmt.Println("Secondary Diagonal sum: ", secondaryDiagonalSum)
}
