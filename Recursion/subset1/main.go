package main

import "fmt"

func printSubsets(arr []int, ans []int, i int) {
	if i == len(arr) {
		fmt.Println(ans)
		return
	}
	ans = append(ans, arr[i])
	printSubsets(arr, ans, i+1)
	ans = ans[:len(ans)-1]
	printSubsets(arr, ans, i+1)
}

func main() {
	arr := []int{1, 2, 3}
	ans := []int{}
	printSubsets(arr, ans, 0)

}
