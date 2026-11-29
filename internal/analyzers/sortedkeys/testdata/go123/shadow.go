package a

// A local slices or maps shadows a package the message names: still
// reported, as modernize does (D5).
func localSlices(m map[string]int) []string {
	slices := 0
	_ = slices
	var keys []string
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	return keys
}

func localMaps(m map[string]int) []string {
	maps := 0
	_ = maps
	var keys []string
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	return keys
}
