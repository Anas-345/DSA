package main

import "fmt"

func countPrimes(n int) int {
	isPrime := make([]bool, n+1)
	for i := 2; i < n; i++ {
		isPrime[i] = true
	}
	count := 0
	for i := 2; i < n; i++ {
		if isPrime[i] {
			count++
			for j := i * 2; j < n; j += i {
				isPrime[j] = false
			}
		}
	}
	return count
}

func main() {
	n := 10
	fmt.Println(countPrimes(n))
}
