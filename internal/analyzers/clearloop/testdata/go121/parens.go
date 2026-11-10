package a

// Operands are printed without their parentheses, as every rule does.
func parenthesised(m map[string]int, s []int) {
	for k := range (m) { // want `^loop deletes every key of m one at a time; use clear\(m\) \(Go 1.21\)$`
		delete(m, k)
	}
	for i := 0; i < len((s)); i++ { // want `^loop zeroes every element of s one at a time; use clear\(s\) \(Go 1.21\)$`
		s[i] = 0
	}
}
