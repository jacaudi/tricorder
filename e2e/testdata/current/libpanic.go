package fixture

func parse(s string) int {
	if s == "" {
		panic("empty")
	}
	return len(s)
}
