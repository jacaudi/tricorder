package fixture

import "sort"

// Names returns the keys of m in order; sortedkeys wants slices.Sorted.
func Names(m map[string]int) []string {
	var names []string
	for name := range m {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
