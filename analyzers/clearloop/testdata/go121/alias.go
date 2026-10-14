package a

// KeySet and Grid are aliases: the map and slice forms see through them.
type (
	KeySet = map[string]bool
	Grid   = []int
)

func resetSet(m KeySet) {
	for k := range m { // want `^loop deletes every key of m one at a time; use clear\(m\) \(Go 1.21\)$`
		delete(m, k)
	}
}

func zeroGrid(g Grid) {
	for i := range g { // want `^loop zeroes every element of g one at a time; use clear\(g\) \(Go 1.21\)$`
		g[i] = 0
	}
}
