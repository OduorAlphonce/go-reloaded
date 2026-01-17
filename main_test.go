package main

import "testing"

// helper to run the full pipeline
func runTests(input string) string {
	out := input
	out = hexToDecimal(out)
	out = binToDecimal(out)
	out = upperN(out)
	out = lowerN(out)
	out = capN(out)
	out = articleAToAn(out)
	out = fixQuotes(out)
	out = formatPunctuation(out)
	return out
}

func TestGoReloaded(t *testing.T) {
	tests := []struct {
		name   string
	    input  string
		output string
	}{
		{
			name:   "hex conversion",
			input:  "1E (hex) files were added",
			output: "30 files were added",
		},
		{
			name:   "binary conversion",
			input:  "It has been 10 (bin) years",
			output: "It has been 2 years",
		},
		{
			name:   "uppercase single word",
			input:  "Ready, set, go (up) !",
			output: "Ready, set, GO!",
		},
		{
			name:   "uppercase multiple words",
			input:  "This is so exciting (up, 2)",
			output: "This is SO EXCITING",
		},
		{
			name:   "lowercase flag",
			input:  "I should stop SHOUTING (low)",
			output: "I should stop shouting",
		},
		{
			name:   "capitalization flag",
			input:  "Welcome to the Brooklyn bridge (cap)",
			output: "Welcome to the Brooklyn Bridge",
		},
		{
			name:   "punctuation spacing",
			input:  "I was sitting over there ,and then BAMM !!",
			output: "I was sitting over there, and then BAMM!!",
		},
		{
			name:   "grouped punctuation",
			input:  "I was thinking ... You were right",
			output: "I was thinking... You were right",
		},
		{
			name:   "article a to an lowercase",
			input:  "There it was. a amazing rock!",
			output: "There it was. an amazing rock!",
		},
		{
			name:   "article A to An uppercase",
			input:  "There it was. A amazing rock!",
			output: "There it was. An amazing rock!",
		},
		{
			name:   "single quoted word",
			input:  "I am exactly how they describe me: ' awesome '",
			output: "I am exactly how they describe me: 'awesome'",
		},
		{
			name:   "quoted sentence",
			input:  "As Elton John said: ' I am the most well-known homosexual in the world '",
			output: "As Elton John said: 'I am the most well-known homosexual in the world'",
		},
		{
			name:   "mixed flags and punctuation",
			input:  "wow !! this is 101 (bin) percent amazing (up,2) !",
			output: "wow!! this is 5 percent AMAZING!",
		},
		{
			name : "hex and bin test",
			input : "I have to pack 101 (bin) outfits. Packed 1a (hex) just to be sure",
			output : "I have to pack 5 outfits. Packed 26 just to be sure",
		},
	}

	for _, tabletest := range tests {
		t.Run(tabletest.name, func(t *testing.T) {
			got := runTests(tabletest.input)
			if got != tabletest.output {
				t.Errorf(
					"\nInput:    %q\nExpected: %q\nGot:      %q",
					tabletest.input,
					tabletest.output,
					got,
				)
			}
		})
	}
}