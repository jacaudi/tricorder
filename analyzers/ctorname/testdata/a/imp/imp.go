package imp

import New "strings"

// Imp is the package's type.
type Imp struct{ s string }

// Upper uses the import named New.
func (i *Imp) Upper() string { return New.ToUpper(i.s) }
