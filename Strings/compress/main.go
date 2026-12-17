package main

import (
	"fmt"
	"strconv"
)

func compress(chars []byte) int {
	if len(chars) < 2 {
		return 1
	}
	k, repeat, char := 0, 1, byte(' ')
	for i := 0; i < len(chars); i++ {
		if chars[i] == char {
			repeat++
		} else {
			if repeat > 1 {
				for _, dig := range strconv.Itoa(repeat) {
					chars[k] = byte(dig)
					k++
				}
			}
			char = chars[i]
			chars[k] = char
			repeat = 1
			k++
		}
	}
	if repeat > 1 {
		for _, dig := range strconv.Itoa(repeat) {
			chars[k] = byte(dig)
			k++
		}
	}
	chars = chars[:k]
	return len(chars)
}

func main() {
	chars := []byte{'a', 'a', 'b', 'b', 'c', 'c', 'c'}
	fmt.Println(compress(chars))
}
