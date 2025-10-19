package main

import (
	"fmt"
	"os"
)

func isVowel(r rune) bool {
	switch r {
	case 'a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U':
		return true
	default:
		return false
	}
}

func mirrorVowels(s string) string {
	runes := []rune(s)
	var vowelIndices []int
	var vowels []rune

	for i, r := range runes {
		if isVowel(r) {
			vowelIndices = append(vowelIndices, i)
			vowels = append(vowels, r)
		}
	}

	numVowels := len(vowels)
	if numVowels == 0 {
		return s
	}

	for j := 0; j < numVowels; j++ {
		originalIndex := vowelIndices[j]
		reversedVowel := vowels[numVowels-1-j]
		runes[originalIndex] = reversedVowel
	}

	return string(runes)
}

func main() {
	args := os.Args[1:]

	if len(args) < 1 {
		fmt.Println()
		return
	}

	result := ""
	for i, arg := range args {
		if i > 0 {
			result += " "
		}
		result += mirrorVowels(arg)
	}

	fmt.Println(result)
}
