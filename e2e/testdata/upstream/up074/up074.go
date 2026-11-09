// Package up074 shows a large interface and an exported interface used only internally.
package up074

// Repo is a storage API with too many methods.
type Repo interface { // UP-74: more than five methods
	Get(key string) string
	Put(key, value string)
	Delete(key string)
	List() []string
	Len() int
	Close() error
}

// Walker visits nodes; only this package uses it.
type Walker interface { // UP-74: exported but only used internally
	Walk(node string)
}

type recorder struct {
	seen []string
}

func (r *recorder) Walk(node string) { r.seen = append(r.seen, node) }

func visit(w Walker, nodes []string) {
	for _, n := range nodes {
		w.Walk(n)
	}
}

// Visited returns nodes in visit order.
func Visited(nodes []string) []string {
	r := &recorder{}
	visit(r, nodes)
	return r.seen
}

// Count returns the number of keys in r.
func Count(r Repo) int { return r.Len() }

type printer struct {
	out []string
}

func (p *printer) Walk(node string) { p.out = append(p.out, "visit "+node) }

// Printed returns nodes in visit order, prefixed for display.
func Printed(nodes []string) []string {
	p := &printer{}
	visit(p, nodes)
	return p.out
}
