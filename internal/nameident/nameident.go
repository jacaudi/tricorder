package nameident

import (
	"strings"
	"unicode"
)

// Words splits name at case changes and underscores. A run of upper-case
// letters is one word, except that its last letter starts the next word
// when a lower-case letter follows (HTTPServer: HTTP, Server). Digits stay
// with the word before them, and a digit followed by an upper-case letter
// ends the word (s3Dest: s3, Dest).
func Words(name string) []string {
	var words []string
	for part := range strings.SplitSeq(name, "_") {
		words = appendCamel(words, []rune(part))
	}
	return words
}

// appendCamel appends the words of r, which holds no underscore.
func appendCamel(words []string, r []rune) []string {
	start := 0
	for i := 1; i < len(r); i++ {
		if startsWord(r, i) {
			words = append(words, string(r[start:i]))
			start = i
		}
	}
	if start < len(r) {
		words = append(words, string(r[start:]))
	}
	return words
}

// startsWord reports whether a word starts at r[i], for i > 0.
func startsWord(r []rune, i int) bool {
	if !unicode.IsUpper(r[i]) {
		return false
	}
	if !unicode.IsUpper(r[i-1]) {
		return true // fooBar, or a digit then an upper-case letter
	}
	return i+1 < len(r) && unicode.IsLower(r[i+1]) // HTTPServer
}
