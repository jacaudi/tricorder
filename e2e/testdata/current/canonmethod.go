package fixture

// Valve holds a position.
type Valve struct{ open bool }

func (v *Valve) Close() { v.open = false } // canonical name, non-canonical signature
