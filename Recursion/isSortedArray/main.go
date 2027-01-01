package main

import "fmt"

func isSorted(arr []int, n int) bool {
	if n == 0 {
		return true
	}
	if arr[n] >= arr[n-1] {
		return true && isSorted(arr, n-1)
	}
	return false
}

func main() {
	arr := []int{1, 3, 3, 4}
	fmt.Println(isSorted(arr, len(arr)-1))
}
