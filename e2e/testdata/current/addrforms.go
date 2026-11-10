package fixture

type addrPoint struct{ x, y int }

// addrLiteral declares p only to take its address; newval wants &addrPoint{1, 2}.
func addrLiteral() *addrPoint {
	p := addrPoint{1, 2}
	return &p
}

// addrZero declares p only to take its address; newval wants new(addrPoint).
func addrZero() *addrPoint {
	var p addrPoint
	return &p
}

// addrKeyed is a keyed literal; newval wants &addrPoint{x: 1, y: 2}.
func addrKeyed() *addrPoint {
	p := addrPoint{x: 1, y: 2}
	return &p
}

// addrCase declares n in a case clause; newval wants new(30).
func addrCase(op int) *int {
	switch op {
	case 1:
		n := 30
		return &n
	}
	return nil
}
