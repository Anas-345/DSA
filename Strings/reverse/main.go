package main

import "fmt"

func reverseString(s []byte) []byte {
	start, end := 0, (len(s) - 1)
	for start <= end {
		temp := s[start]
		s[start] = s[end]
		s[end] = temp
		start++
		end--
	}
	return s
}

func main() {
	s := []byte{'h', 'e', 'l', 'l', 'o'}
	fmt.Printf("%c", reverseString(s))
}
