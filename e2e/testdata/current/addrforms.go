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
