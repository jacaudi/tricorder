// Package up102 shows file ordering violations.
package up102

// Name returns the name of w.
func (w *Widget) Name() string { // UP-102: method declared before its type
	return w.name
}

// Widget is a thing.
type Widget struct {
	name string
}

// Gadget is another thing.
type Gadget struct {
	size int
}

// Size returns the size of g.
func (g *Gadget) Size() int {
	return g.size
}

// Rename renames w.
func (w *Widget) Rename(name string) { // UP-102: methods not grouped by receiver
	w.name = name
}

// NewWidget builds a Widget.
func NewWidget(name string) *Widget { // UP-102: constructor not directly after its type
	return &Widget{name: name}
}

func double(n int) int { // UP-102: unexported func before exported func
	return n * 2
}

// Twice doubles n.
func Twice(n int) int {
	return double(n)
}

// Max is a limit.
const Max = 3 // UP-102: const after funcs
