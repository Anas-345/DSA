package main

import "fmt"

func isValidChar(a byte) bool {
	if (a >= 65 && a <= 90) || (a >= 97 && a <= 122) || (a >= 48 && a <= 57) {
		return true
	}
	return false
}

func lowerCase(a byte) byte {
	if a >= 65 && a <= 90 {
		return a + 32
	}
	return a
}

func isPalindrome(s string) bool {
	start, end := 0, (len(s) - 1)
	for start < end {
		if !isValidChar(s[start]) {
			start++
			continue
		}
		if !isValidChar(s[end]) {
			end--
			continue
		}
		startChar := lowerCase(s[start])
		endChar := lowerCase(s[end])
		if startChar != endChar {
			return false
		}
		start++
		end--
	}
	return true
}

func main() {
	s := " "
	fmt.Println(isPalindrome(s))
}
