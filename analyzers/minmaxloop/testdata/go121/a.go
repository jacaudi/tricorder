package a

type Level int

type Levels []Level

type Stats struct{ vals []int }

func maxTail(s []int) int {
	m := s[0] // want `loop scans s for its maximum; use slices\.Max\(s\), which panics on an empty slice as s\[0\] does \(Go 1\.21\)`
	for _, v := range s[1:] {
		if v > m {
			m = v
		}
	}
	return m
}

func maxWhole(s []int) int {
	m := s[0] // want `use slices\.Max\(s\)`
	for _, v := range s {
		if v > m {
			m = v
		}
	}
	return m
}

func minTail(s []int) int {
	m := s[0] // want `loop scans s for its minimum; use slices\.Min\(s\), which panics on an empty slice as s\[0\] does \(Go 1\.21\)`
	for _, v := range s[1:] {
		if v < m {
			m = v
		}
	}
	return m
}

// Every spelling of the comparison, with the element on either side.
func comparisons(s []int) (a, b, c, d, e, f, g, h int) {
	a = s[0] // want `use slices\.Max\(s\)`
	for _, v := range s {
		if v >= a {
			a = v
		}
	}
	b = s[0] // want `use slices\.Max\(s\)`
	for _, v := range s {
		if b < v {
			b = v
		}
	}
	c = s[0] // want `use slices\.Max\(s\)`
	for _, v := range s {
		if c <= v {
			c = v
		}
	}
	d = s[0] // want `use slices\.Min\(s\)`
	for _, v := range s {
		if v <= d {
			d = v
		}
	}
	e = s[0] // want `use slices\.Min\(s\)`
	for _, v := range s {
		if e > v {
			e = v
		}
	}
	f = s[0] // want `use slices\.Min\(s\)`
	for _, v := range s {
		if f >= v {
			f = v
		}
	}
	return
}

// The builtin form is what modernize minmax produces from the if form.
func builtins(s []int) (a, b, c, d int) {
	a = s[0] // want `use slices\.Max\(s\)`
	for _, v := range s[1:] {
		a = max(a, v)
	}
	b = s[0] // want `use slices\.Max\(s\)`
	for _, v := range s {
		b = max(v, b)
	}
	c = s[0] // want `use slices\.Min\(s\)`
	for _, v := range s[1:] {
		c = min(c, v)
	}
	d = s[0] // want `use slices\.Min\(s\)`
	for _, v := range s {
		d = min(v, d)
	}
	return
}

func elementTypes(strs []string, lv Levels, bs []byte, us []uint64, st *Stats) (string, Level, byte, uint64, int) {
	a := strs[0] // want `use slices\.Max\(strs\)`
	for _, v := range strs[1:] {
		if v > a {
			a = v
		}
	}
	b := lv[0] // want `use slices\.Min\(lv\)`
	for _, v := range lv[1:] {
		if v < b {
			b = v
		}
	}
	c := bs[0] // want `use slices\.Max\(bs\)`
	for _, v := range bs {
		if v > c {
			c = v
		}
	}
	d := us[0] // want `use slices\.Max\(us\)`
	for _, v := range us {
		d = max(d, v)
	}
	e := st.vals[0] // want `use slices\.Max\(st\.vals\)`
	for _, v := range st.vals[1:] {
		if v > e {
			e = v
		}
	}
	return a, b, c, d, e
}

// A seed assigned with = to an existing variable is the same pattern.
func assignedSeed(s []int) int {
	var m int
	m = s[0] // want `use slices\.Max\(s\)`
	for _, v := range s {
		if v > m {
			m = v
		}
	}
	return m
}

func nested(s []int, ok bool) int {
	if ok {
		m := s[0] // want `use slices\.Max\(s\)`
		for _, v := range s[1:] {
			if v > m {
				m = v
			}
		}
		return m
	}
	return 0
}

// Parentheses around the slice are looked through.
func parens(s []int) int {
	m := (s)[0] // want `use slices\.Max\(s\)`
	for _, v := range (s)[1:] {
		if (v) > (m) {
			m = v
		}
	}
	return m
}
