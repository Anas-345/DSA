package main

import "fmt"

func fibonacci(n int) int {
	if n == 0 || n == 1 {
		return n
	}
	fib := fibonacci(n-1) + fibonacci(n-2)
	return fib
}

func main() {
	fmt.Println(fibonacci(50))
}
