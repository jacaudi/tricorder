package fixture

import "fmt"

// blankvarHandler names a handler.
type blankvarHandler struct{ name string }

func (h *blankvarHandler) String() string { return h.name }

// The assertion builds a value; blankvar wants (*blankvarHandler)(nil).
var _ fmt.Stringer = &blankvarHandler{}
