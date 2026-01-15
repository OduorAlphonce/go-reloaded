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

	case1 := "Ready, set, go (up) !"
	fmt.Println(ToUpperN(case1))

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
func ToUpperN(s string) string {
	words := strings.Fields(s)

	for i := 0; i < len(words); i++ {

		// when the flag is (up)
		if words[i] == "(up)" && i > 0 {
			words[i-1] = strings.ToUpper(words[i-1])
			continue
		}

		// when the flag is (up,n)
		if strings.HasPrefix(words[i], "(up") {
			// check if the next word exist
			if i+1 >= len(words) {
				continue
			}

			sections := strings.Split(words[i+1], ")")
			if len(sections) == 0 {
				continue
			}
			num, err := strconv.Atoi(strings.TrimSpace(sections[0]))
			if err != nil {
				continue
			}
			start := i - num
			// check to handle panic index out of range
			if start < 0 {
				start = 0
			}
			for j := start; j < i; j++ {
				words[j] = strings.ToUpper(words[j])
			}
		}
	}
	return strings.Join(words, " ")
}
