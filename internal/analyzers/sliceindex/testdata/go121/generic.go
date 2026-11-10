package a

// NameList is an alias; T is a type parameter. slices.Index accepts both:
// its element type only has to be comparable.
type NameList = []string

func indexT[T comparable](s []T, x T) int {
	for i, v := range s { // want `^loop returns the index of the first element of s equal to x, or -1; use slices.Index\(s, x\) \(Go 1.21\)$`
		if v == x {
			return i
		}
	}
	return -1
}

func indexAlias(s NameList, x string) int {
	for i, v := range s { // want `use slices.Index\(s, x\)`
		if v == x {
			return i
		}
	}
	return -1
}
