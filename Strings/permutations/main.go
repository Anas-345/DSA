package main

import (
	"fmt"
)

func checkInclusion(s1 string, s2 string) bool {
	freq := [26]int{0}
	windowSize := len(s1)
	for _, v := range s1 {
		freq[v-'a']++
	}

	for i := 0; i < len(s2); i++ {
		windowIdx, idx := 0, i
		windowFreq := [26]int{0}
		for windowIdx < windowSize && idx < len(s2) {
			windowFreq[s2[idx]-'a']++
			windowIdx++
			idx++
		}

		if isFreqSame(freq, windowFreq) {
			return true
		}
	}

	return false
}

func isFreqSame(freq [26]int, windowFreq [26]int) bool {
	for i := 0; i < 26; i++ {
		if freq[i] != windowFreq[i] {
			return false
		}
	}
	return true
}

func main() {
	s1 := "ab"
	s2 := "eidbaooo"

	fmt.Println(checkInclusion(s1, s2))
}
