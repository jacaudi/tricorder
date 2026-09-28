// Package up002 shows inconsistent receiver names.
package up002

// Widget is a fixture type.
type Widget struct{ n int }

// Size returns the size.
func (w *Widget) Size() int { return w.n }

// Grow increments the size.
func (wd *Widget) Grow() { wd.n++ } // UP-2: receiver name differs from Size's
