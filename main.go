package main

/*
1. Writing one script with every function in main.go
2. figuring out the bin functions and hex functions
3. functions for caps , upper case and lowercase
4. how to hadle punctuations
5. how to access flags in brackets
*/

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	input := "1E (hex) files were added"
	fmt.Println(hexToDecimal(input))

	sentence := "It has been 10 (bin) years"
	fmt.Println(binToDecimal(sentence))
}

// bin function replaces the previous word with the binary value
func binToDecimal(s string) string {
	word := strings.Fields(s)
	for i := 0; i < len(word); i++ {
		if word[i] == "(bin)" && i > 0 {
			binStr := word[i-1]
			decNum, err := strconv.ParseInt(binStr, 2, 64)
			if err == nil {
				word[i-1] = fmt.Sprintf("%d", decNum)
			}
		}
	}
	return strings.Join(word, " ")
}

// hex function replaces the previous word with the hexadecimal value
// still need to terminate the flag
func hexToDecimal(s string) string {
	words := strings.Fields(s)
	for i := 0; i < len(words); i++ {
		if words[i] == "(hex)" && i > 0 {
			hexStr := words[i-1]
			decNum, err := strconv.ParseInt(hexStr, 16, 64)
			if err == nil {
				words[i-1] = fmt.Sprintf("%d", decNum)
			}
		}
	}

	return strings.Join(words, " ")
}

// function that emcapsulates both the up flag and the integer position of the words before the flag
func IsUpperN(s string) string {
	words := strings.Fields(s)
	// result := []string{}

	for i := 0; i < len(words); i++ {
		// condition for when the flag argument is only one
		if strings.HasPrefix(words[i], "(up)") {
			start := i - 1
			for j := start; j < i; j++ {
				words[j] = strings.ToUpper(s)
			}
		}

		// condition for when the flag arguments are more than one i.e (up,2)
		if strings.HasPrefix(words[i+1], "(up,") {
			sections := strings.Split(words[i+1], ")")
			if len(sections) >= 2 {
				num, err := strconv.Atoi(strings.TrimSuffix(sections[0], " "))
				if err == nil {
					start := i - num
					for j := start; j < i; i++ {
						words[j] = strings.ToUpper(s)
					}
				}
			}

		}
	}
	return strings.Join(words, " ")
}

func IsLowerN(s string) string {
	words := strings.Fields(s)

	for i := 0; i < len(words); i++ {
		if strings.HasPrefix(words[i], "(low)") {
			start := i - 1
			for j := start; j < i; j++ {
				words[j] = strings.ToLower(s)
			}
		}
		if strings.HasPrefix(words[i+1], "(up,") {
			sections := strings.Split(words[i+1], ")")
			if len(sections) >= 2 {
				num, err := strconv.Atoi(strings.TrimSuffix(words[i+1], " "))
				if err == nil {
					start := i - num
					for j := start; j < i; j++ {
						words[j] = strings.ToLower(s)
					}
				}
			}
		}
	}
	return strings.Join(words, " ")
}
