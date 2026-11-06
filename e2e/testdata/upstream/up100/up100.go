// Package up100 shows naked returns and needless named results.
package up100

import "strings"

// Node is a tree node.
type Node struct {
	parent *Node
}

// Parent returns the parent node.
func (n *Node) Parent() (node *Node) { // UP-100: result name repeats the type
	return n.parent
}

// Split splits n in two.
func Split(n int) (lo, hi int) { // UP-100: results named only to allow a naked return
	lo = n / 2
	hi = n - lo
	return
}

// Stats summarizes s.
func Stats(s string) (words, upper int) {
	fields := strings.Fields(s)
	words = len(fields)
	trimmed := strings.TrimSpace(s)
	lower := strings.ToLower(trimmed)
	title := strings.ToTitle(trimmed)
	parts := strings.Split(lower, ",")
	joined := strings.Join(parts, ";")
	count := strings.Count(joined, ";")
	repl := strings.ReplaceAll(title, " ", "_")
	prefix := strings.HasPrefix(repl, "A")
	suffix := strings.HasSuffix(repl, "Z")
	idx := strings.Index(repl, "_")
	last := strings.LastIndex(repl, "_")
	contains := strings.Contains(lower, "x")
	upper = strings.Count(s, strings.ToUpper(s))
	if prefix {
		upper++
	}
	if suffix {
		upper += 2
	}
	if contains {
		words += idx
	}
	words += last
	words += count
	b := strings.Builder{} //nolint:tricorder // initstyle: incidental, not UP-86 evidence
	b.WriteString(joined)
	words += b.Len()
	words -= len(joined)
	words -= idx
	return // UP-100: naked return in a long function
}
