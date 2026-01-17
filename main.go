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
	"os"
	"strconv"
	"strings"
	"unicode"
)

func main() {
	// input := "1E (hex) files were added"
	// fmt.Println(hexToDecimal(input))

	// sentence := "It has been 10 (bin) years"
	// fmt.Println(binToDecimal(sentence))

	// case1 := "Ready, set, go (up,2) !"
	// fmt.Println(upperN(case1))

	// case2 := "Ready, Hit The GYM (low,2)"
	// fmt.Println(lowerN(case2))

	// case3 := "Welcome to the Brooklyn bridge (cap)"
	// fmt.Println(capN(case3))

	// article := "There it was. A amazing rock!"
	// fmt.Println(articleAToAn(article))

	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . <sample.txt> <result.txt>")
		return
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println(err)
		return
	}

	text := string(data)
	text = processFormatters(text)
	text = articleAtoAn(text)
	text = formatPunctuation(text)
	text = fixQuotes(text)

	err = os.WriteFile(os.Args[2], []byte(text), 0o644)
	if err != nil {
		fmt.Println(err)
	}
}

/* =========== CORE LOGIC ============= */

// ADDED  a formatting function to handle all test case and remove duplication
func processFormatters(s string) string {
	words := strings.Fields(s)
	for i := 0; i < len(words); i++ {
		word := words[i]

		// Handle (hex) and (bin)
		if word == "(hex)" && i > 0 {
			val, err := strconv.ParseInt(words[i-1], 16, 64)
			if err == nil {
				words[i-1] = fmt.Sprintf("%d", val)
				words = append(words[:i], words[i+1:]...)
				i--
			}
		} else if word == "(bin)" && i > 0 {
			val, err := strconv.ParseInt(words[i-1], 2, 64)
			if err == nil {
				words[i-1] = fmt.Sprintf("%d", val)
				words = append(words[:i], words[i+1:]...)
				i--
			}
		} else if strings.HasPrefix(word, "(up") || strings.HasPrefix(word, "(low") || strings.HasPrefix(word, "(cap") {
			// Handle (up, n), (low, n), (cap, n) or (up), etc.
			flag := ""
			n := 1

			if strings.Contains(word, ",") {
				// Case: (up, 2)
				flag = word[1:strings.Index(word, ",")]
				numberStr := ""
				if i+1 < len(words) {
					numberStr = strings.Trim(words[i+1], ")")
					if val, err := strconv.Atoi(numberStr); err == nil {
						n = val
						// Remove the number part from slice
						words = append(words[:i+1], words[i+2:]...)
					}
				}
			} else {
				// Case: (up)
				flag = strings.Trim(word, "()")
			}

			// Apply transformation to N preceding words
			applyToN(&words, i-1, n, flag)
			// Remove the flag part from slice
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}
	return strings.Join(words, " ")
}

func applyToN(words *[]string, startIdx int, n int, flag string) {
	count := 0
	for j := startIdx; j >= 0 && count < n; j-- {
		switch flag {
		case "up":
			(*words)[j] = strings.ToUpper((*words)[j])
		case "low":
			(*words)[j] = strings.ToLower((*words)[j])
		case "cap":
			(*words)[j] = capitalize((*words)[j])
		}
		count++
	}
}

func capitalize(s string) string {
	if s == "" {
		return ""
	}
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	// Usually, capitalization lowercase the rest
	for i := 1; i < len(runes); i++ {
		runes[i] = unicode.ToLower(runes[i])
	}
	return string(runes)
}

/* =========== Atrciles A to An ========= */

// handle the change of article a to an where necessarry
func articleAtoAn(s string) string {
	words := strings.Fields(s)
	vowels := "aeiouAEIOU"
	for i := 0; i < len(words)-1; i++ {
		word := strings.ToLower(words[i])
		nextWord := words[i+1]
		if (word == "a" || word == "an") && strings.ContainsRune(vowels, rune(nextWord[0])) {
			if words[i] == "A" || words[i] == "a" {
				if unicode.IsUpper(rune(words[i][0])) {
					words[i] = "An"
				} else {
					words[i] = "an"
				}
			}
		} else if (word == "an") && !strings.ContainsRune(vowels, rune(nextWord[0])) {
			if unicode.IsUpper(rune(words[i][0])) {
				words[i] = "A"
			} else {
				words[i] = "a"
			}
		}
	}
	return strings.Join(words, " ")
}

/* ========== Punctuation ========= */

// function to remove extra spaces so that no space between word

func formatPunctuation(s string) string {
	puncs := ".,!?:;"
	// Close gaps before punctuation: "word ." -> "word."
	for _, p := range puncs {
		strP := string(p)
		s = strings.ReplaceAll(s, " "+strP, strP)
	}
	// Ensure gap after punctuation: "word.word" -> "word. word"
	// and fix multiple punctuations like "word..."
	result := ""
	characters := []rune(s)
	for i := 0; i < len(characters); i++ {
		result += string(characters[i])
		if strings.ContainsRune(puncs, characters[i]) {
			if i+1 < len(characters) && !strings.ContainsRune(puncs, characters[i+1]) && characters[i+1] != ' ' {
				result += " "
			}
		}
	}
	return strings.Join(strings.Fields(result), " ")
}

/* ======= Quotes ======== */

// fix single quote situations

func fixQuotes(s string) string {
	words := strings.Fields(s)
	opening := true
	for i := 0; i < len(words); i++ {
		if words[i] == "'" {
			if opening {
				// Move quote to the next word
				if i+1 < len(words) {
					words[i+1] = "'" + words[i+1]
					words = append(words[:i], words[i+1:]...)
					opening = false
				}
			} else {
				// Move quote to previous word
				if i-1 >= 0 {
					words[i-1] = words[i-1] + "'"
					words = append(words[:i], words[i+1:]...)
					i--
					opening = true
				}
			}
		}
	}
	return strings.Join(words, " ")
}
