package a

import (
	"fmt"
	"regexp"
)

// Quoted escapes its quotes.
const Quoted = "say \"hello\"" // want `string literal escapes quotes or backslashes; use a raw string literal \(Uber: use raw string literals to avoid escaping\)`

// Path escapes its backslashes.
const Path = "C:\\temp\\file" // want `string literal escapes quotes or backslashes; use a raw string literal`

// Both escapes quotes and backslashes.
const Both = "a \"b\" c:\\d" // want `string literal escapes quotes or backslashes`

// Digits is a pattern a raw string writes without doubling.
var Digits = regexp.MustCompile("^\\d+$") // want `string literal escapes quotes or backslashes`

type pair struct{ Text string }

func inFunction(n int) pair {
	fmt.Println("he said \"hi\"") // want `string literal escapes quotes or backslashes`
	switch n {
	case 1:
		return pair{Text: "one \"1\""} // want `string literal escapes quotes or backslashes`
	}
	if text := "two \"2\""; n == 2 { // want `string literal escapes quotes or backslashes`
		return pair{Text: text}
	}
	return pair{}
}

// Quote is a lone escaped quote that no verb touches.
const Quote = "\"" // want `string literal escapes quotes or backslashes`

// Sentence has a quote after a verb, not before one.
var Sentence = fmt.Sprintf("%d \"items\"", 3) // want `string literal escapes quotes or backslashes`

// Doubled is two backslashes: one escape pair each.
const Doubled = "\\\\" // want `string literal escapes quotes or backslashes`

// A literal that ends in an escaped backslash and is followed by more.
var Trailing = "dir\\" + "file" // want `string literal escapes quotes or backslashes`

// AfterVerb has its escaped quote after the verb, with none before it.
var AfterVerb = fmt.Sprintf("x=%s\"", "v") // want `string literal escapes quotes or backslashes`
