package main

import "unicode"

func CountLetters(s string) map[rune]int {
	m := map[rune]int{}
	for _, r := range s {
		if unicode.IsLetter(r) {
			m[r]++
		}
	}
	return m
}
