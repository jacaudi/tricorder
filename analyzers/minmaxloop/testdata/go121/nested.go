package a

// Loops inside a closure and a case clause are found like any other.
func nestedMax(s []int, op int) func() int {
	switch op {
	case 1:
		m := s[0] // want `use slices.Max\(s\)`
		for _, v := range s {
			m = max(m, v)
		}
		_ = m
	}
	return func() int {
		m := s[0] // want `use slices.Min\(s\)`
		for _, v := range s {
			if v < m {
				m = v
			}
		}
		return m
	}
}
