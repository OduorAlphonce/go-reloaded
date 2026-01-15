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

	// input := "Ready, set, go (up) !"
	// fmt.Println(IsUpperN(input))

	// sentence := "I should stop SHOUTING(low)"
	// fmt.Println(IsLowerN(sentence))
}

// bin function replaces the previous word with the binary value
func binToDecimal(s string) string {
	words := strings.Fields(s)
	result := make([]string, 0, len(words))

	for i := 0; i < len(words); i++ {
		if words[i] == "(bin)" {
			continue
		}
		// convert current word if next word is a flag
		if i+1 < len(words) && words[i+1] == "(bin)" {
			dec, err := strconv.ParseInt(words[i], 2, 64)
			if err == nil {
				result = append(result, fmt.Sprintf("%d", dec))
			} else {
				// fallback for invalid bin
				result = append(result, words[i])
			}
			continue
		}
		result = append(result, words[i])
	}
	return strings.Join(result, " ")
}

// hex function replaces the previous word with the hexadecimal value
// still need to terminate the flag
func hexToDecimal(s string) string {
	words := strings.Fields(s)
	result := make([]string, 0, len(words))
	for i := 0; i < len(words); i++ {
		// skip the flag
		if words[i] == "(hex)" {
			continue
		}
		// convert current word if next word is a flag
		if i+1 < len(words) && words[i+1] == "(hex)" {
			dec, err := strconv.ParseInt(words[i], 16, 64)
			if err == nil {
				result = append(result, fmt.Sprintf("%d", dec))
			} else {
				// fallback for invalid hex
				result = append(result, words[i])
			}
			continue
		}
		result = append(result, words[i])
	}
	return strings.Join(result, " ")
}

// function that emcapsulates both the up flag and the integer position of the words before the flag
