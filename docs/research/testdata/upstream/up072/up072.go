// Package up072 shows a compile-time interface assertion with a non-zero-value RHS.
package up072

import "fmt"

// Handler names a handler.
type Handler struct {
	Name string
}

// String returns the handler name.
func (h *Handler) String() string { return h.Name }

var _ fmt.Stringer = &Handler{} // UP-72: RHS is not the zero value (*Handler)(nil)
