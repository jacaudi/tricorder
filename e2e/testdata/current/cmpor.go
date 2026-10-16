package fixture

// Port returns port, or 8080 when it is zero; cmpor wants cmp.Or.
func Port(port int) int {
	if port == 0 {
		port = 8080
	}
	return port
}
