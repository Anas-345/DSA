package main

import (
	"fmt"
	"strings"
)

func reverseWords(s string) string {
	str := strings.Fields(s)
	fmt.Println(str)
	start, end := 0, (len(str) - 1)
	for start < end {
		temp := str[start]
		str[start] = str[end]
		str[end] = temp
		start++
		end--
	}
	return strings.Join(str, " ")
}

func main() {
	s := "  hello world  "
	fmt.Println(reverseWords(s))
}
