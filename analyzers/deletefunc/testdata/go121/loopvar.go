package a

// Below Go 1.22 one k and one v serve every iteration, so a closure that
// mentions either is skipped.

func closureMentionsKey(m map[string]int) {
	for k, v := range m {
		if v > 0 && func() bool { return len(k) > 3 }() {
			delete(m, k)
		}
	}
}

func closureMentionsValue(m map[string]int) {
	for k, v := range m {
		if len(k) > 3 && func() bool { return v > 0 }() {
			delete(m, k)
		}
	}
}

// A closure that mentions neither is fine.
func closureMentionsNeither(m map[string]int, limit int) {
	for k := range m { // want `use maps\.DeleteFunc\(m, <predicate>\)`
		if len(k) > func() int { return limit }() {
			delete(m, k)
		}
	}
}
