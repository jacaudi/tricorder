package fixture

// Reset empties m; clearloop wants clear(m).
func Reset(m map[string]int) {
	for k := range m {
		delete(m, k)
	}
}

// Wipe zeroes buf; clearloop wants clear(buf[:]).
func Wipe(buf *[16]byte) {
	for i := range buf {
		buf[i] = 0
	}
}
