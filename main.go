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
	"unicode"
)

func main() {
	input := "1E (hex) files were added"
	fmt.Println(hexToDecimal(input))

	sentence := "It has been 10 (bin) years"
	fmt.Println(binToDecimal(sentence))

	case1 := "Ready, set, go (up,2) !"
	fmt.Println(upperN(case1))

	case2 := "Ready, Hit The GYM (low,2)"
	fmt.Println(lowerN(case2))

	case3 := "Welcome to the Brooklyn bridge (cap,2)"
	fmt.Println(capN(case3))

	article := "There it was. A amazing rock!"
	fmt.Println(articleAToAn(article))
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
func upperN(s string) string {
	words := strings.Fields(s)
	results := []string{}

	for i := 0; i < len(words); i++ {

		// when the flag is (up)
		if words[i] == "(up)" && len(results) > 0 {
			results[len(results)-1] = strings.ToUpper(results[len(results)-1])
			continue // skip flag
		}

		// when flag is (up,n)
		if strings.HasPrefix(words[i], "(up,") && strings.HasSuffix(words[i], ")") {
			flagStr := strings.TrimSuffix(strings.TrimPrefix(words[i], "(up,"), ")")
			num, err := strconv.Atoi(flagStr)
			if err != nil {
				continue
			}
			start := len(results) - num
			// check to handle panic index out of range
			if start < 0 {
				start = 0
			}
			for j := start; j < len(results); j++ {
				results[j] = strings.ToUpper(results[j])
			}
			continue // skip flag
		}
		// add the normal words back to the slice
		results = append(results, words[i])
	}
	return strings.Join(results, " ")
}

func lowerN(s string) string {
	words := strings.Fields(s)
	results := []string{}

	for i := 0; i < len(words); i++ {

		// when the flag is (low)
		if words[i] == "(low)" && len(results) > 0 {
			results[len(results)-1] = strings.ToLower(results[len(results)-1])
			continue // skip flag
		}

		// when flag is (low,n)
		if strings.HasPrefix(words[i], "(low,") && strings.HasSuffix(words[i], ")") {
			flagStr := strings.TrimSuffix(strings.TrimPrefix(words[i], "(low,"), ")")
			num, err := strconv.Atoi(flagStr)
			if err != nil {
				continue
			}
			start := len(results) - num
			// check to handle panic index out of range
			if start < 0 {
				start = 0
			}
			for j := start; j < len(results); j++ {
				results[j] = strings.ToLower(results[j])
			}
			continue // skip flag
		}
		// add the normal words back to the slice
		results = append(results, words[i])
	}
	return strings.Join(results, " ")
}

func capitalizeN(word string, n int) string {
	if word == "" || n <= 0 {
		return word
	}

	runes := []rune(word)
	if n > len(runes) {
		n = len(runes)
	}

	for i := 0; i < n; i++ {
		runes[i] = unicode.ToUpper(runes[i])
	}

	return string(runes)
}

func capN(s string) string {
	words := strings.Fields(s)
	result := make([]string, 0, len(words))

	for i := 0; i < len(words); i++ {
		// Skip cap tokens themselves
		if strings.HasPrefix(words[i], "(cap") {
			continue
		}

		// Check next token for (cap) or (cap,n)
		if i+1 < len(words) && strings.HasPrefix(words[i+1], "(cap") {
			n := 1 // default

			token := strings.Trim(words[i+1], "()") // "cap" or "cap,3"
			parts := strings.Split(token, ",")

			if len(parts) == 2 {
				if val, err := strconv.Atoi(parts[1]); err == nil {
					n = val
				}
			}

			result = append(result, capitalizeN(words[i], n))
		} else {
			result = append(result, words[i])
		}
	}

	return strings.Join(result, " ")
}

// handle the change of article a to an where necessarry
func articleAToAn(s string) string {
	words := strings.Fields(s)
	for i := 0; i < len(words)-1; i++ {
		current := words[i]
		next := words[i+1]

		if strings.EqualFold(current, "a") && startswithVowel(next) {
			if current == "A" {
				words[i] = "An"
			} else {
				words[i] = "an"
			}
		}
	}
	return strings.Join(words, " ")
}

func startswithVowel(word string) bool {
	for _, r := range word {
		if unicode.IsLetter(r) {
			return strings.ContainsRune("aeiouhAEIOUH", r)
		}
	}
	return false
}
