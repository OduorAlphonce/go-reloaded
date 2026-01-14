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
