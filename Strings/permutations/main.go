package main

import (
	"fmt"
	"slices"
	"strings"
)

func checkInclusion(s1 string, s2 string) bool {
	for i := 0; i < len(s1); i++ {
		for j := 0; j < len(s2); j++ {
			if s1[i] == s2[j] {
				if j+len(s1) <= len(s2) {
					isFound := true
					subStr := []byte(s2[j:(j + len(s1))])
					for k := 0; k < len(s1); k++ {
						idx := strings.Index(string(subStr), string(s1[k]))
						if idx == -1 {
							isFound = false
							break
						}
						subStr = slices.Delete(subStr, idx, idx+1)
					}
					if isFound {
						return true
					}
				}
			}
		}
	}
	return false
}

func main() {
	s1 := "hello"
	s2 := "ooolleoooleh"

	fmt.Println(checkInclusion(s1, s2))
}
