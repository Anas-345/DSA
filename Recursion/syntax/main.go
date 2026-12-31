package main

import "fmt"

func printNumbers(n int) {
	if n == 1 {
		fmt.Println(n)
		return
	}
	printNumbers(n - 1)
	fmt.Println(n)
}

func main() {
	printNumbers(5)
}
