package main

import "fmt"

func spiralOrder(matrix [][]int) []int {
	arr := make([]int, 0)
	top, left, bottom, right := 0, 0, len(matrix)-1, len(matrix[0])-1
	row, col, direction := 0, 0, "right"
	for len(arr) < len(matrix)*len(matrix[0]) {
		arr = append(arr, matrix[row][col])
		newDirection := currentDirection(row, col, direction, right, left, bottom, top)
		if newDirection != direction {
			switch direction {
			case "right":
				top++
			case "bottom":
				right--
			case "left":
				bottom--
			case "top":
				left++
			}
			direction = newDirection
		}
		switch direction {
		case "right":
			col++
		case "left":
			col--
		case "bottom":
			row++
		case "top":
			row--
		}
	}
	return arr
}
func currentDirection(row int, col int, direction string, right int, left int, bottom int, top int) string {
	if direction == "right" && right == col {
		return "bottom"
	} else if direction == "bottom" && bottom == row {
		return "left"
	} else if direction == "left" && left == col {
		return "top"
	} else if direction == "top" && top == row {
		return "right"
	}
	return direction
}

func main() {
	matrix := [][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
	fmt.Println(spiralOrder(matrix))
}
