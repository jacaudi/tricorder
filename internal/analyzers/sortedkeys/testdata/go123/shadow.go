package a

// A local slices or maps takes the name the suggestion would write.
func localSlices(m map[string]int) []string {
	slices := 0
	_ = slices
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func localMaps(m map[string]int) []string {
	maps := 0
	_ = maps
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
