package a

import "math"

func sentinelSeeds(s []int) (int, int, int) {
	a := 0
	for _, v := range s {
		if v > a {
			a = v
		}
	}
	b := math.MinInt
	for _, v := range s {
		if v > b {
			b = v
		}
	}
	var c int
	for _, v := range s {
		c = max(c, v)
	}
	return a, b, c
}

func otherSeeds(s, other []int, i int) (int, int, int, int, int) {
	a := s[1]
	for _, v := range s[1:] {
		if v > a {
			a = v
		}
	}
	b := s[len(s)-1]
	for _, v := range s {
		if v > b {
			b = v
		}
	}
	c := s[i]
	for _, v := range s {
		if v > c {
			c = v
		}
	}
	d := other[0] // the seed is not from the scanned slice
	for _, v := range s {
		if v > d {
			d = v
		}
	}
	e := s[0] + 1
	for _, v := range s {
		if v > e {
			e = v
		}
	}
	return a, b, c, d, e
}

func otherRanges(s, other []int, n int) (int, int, int, int) {
	a := s[0]
	for _, v := range other {
		if v > a {
			a = v
		}
	}
	b := s[0]
	for _, v := range s[2:] {
		if v > b {
			b = v
		}
	}
	c := s[0]
	for _, v := range s[:n] {
		if v > c {
			c = v
		}
	}
	d := s[0]
	for _, v := range s[1:n] {
		if v > d {
			d = v
		}
	}
	return a, b, c, d
}

// NaN: a float scan keeps the seed when a NaN is compared, and slices.Max
// propagates NaN.
func floats(f []float64, g []float32, h []Celsius) (float64, float32, Celsius) {
	a := f[0]
	for _, v := range f {
		if v > a {
			a = v
		}
	}
	b := g[0]
	for _, v := range g[1:] {
		b = max(b, v)
	}
	c := h[0]
	for _, v := range h {
		if v < c {
			c = v
		}
	}
	return a, b, c
}

type Celsius float64

type point struct{ x, y int }

func notOrdered(ps []point, bs [][]byte, cs []complex128) point {
	m := ps[0]
	for _, v := range ps {
		if v.x > m.x { // picks the struct by one field
			m = v
		}
	}
	return m
}

func notDirect(s []int) (int, int, int) {
	a := s[0]
	for _, v := range s {
		if v > a+1 {
			a = v
		}
	}
	b := s[0]
	for _, v := range s {
		if v*2 > b {
			b = v
		}
	}
	c := s[0]
	for _, v := range s {
		c = max(c, v+1)
	}
	return a, b, c
}

func biggerBody(s []int) (int, int) {
	idx := 0
	m := s[0]
	for _, v := range s {
		if v > m {
			m = v
			idx++
		}
	}
	n := s[0]
	for _, v := range s {
		if v > n {
			n = v
		}
		println(v)
	}
	return m, idx + n
}

func wrongAssignment(s []int) (int, int, int) {
	other := 0
	a := s[0]
	for _, v := range s {
		if v > a {
			other = v
		}
	}
	b := s[0]
	for _, v := range s {
		if v > b {
			b = 0
		}
	}
	c := s[0]
	for _, v := range s {
		if v > c {
			c = c
		}
	}
	return a + other, b, c
}

func withElse(s []int) int {
	m := s[0]
	for _, v := range s {
		if v > m {
			m = v
		} else {
			println(v)
		}
	}
	return m
}

func withInit(s []int) int {
	n := 0
	m := s[0]
	for _, v := range s {
		if n++; v > m {
			m = v
		}
	}
	return m
}

func gap(s []int) int {
	m := s[0]
	println("scanning")
	for _, v := range s {
		if v > m {
			m = v
		}
	}
	return m
}

func indexLoops(s []int) (int, int) {
	m := s[0]
	for i := 1; i < len(s); i++ {
		if s[i] > m {
			m = s[i]
		}
	}
	n := s[0]
	for i := range s {
		if s[i] > n {
			n = s[i]
		}
	}
	return m, n
}

func assignedLoopVar(s []int) int {
	m := s[0]
	var v int
	for _, v = range s {
		if v > m {
			m = v
		}
	}
	return m
}

func keyUsed(s []int) (int, int) {
	m := s[0]
	best := 0
	for i, v := range s {
		if v > m {
			m = v
			best = i
		}
	}
	return m, best
}

func shadowedBuiltin(s []int) int {
	max := func(a, b int) int { return a }
	m := s[0]
	for _, v := range s {
		m = max(m, v)
	}
	return m
}

func threeArgs(s []int) int {
	m := s[0]
	for _, v := range s {
		m = max(m, v, 3)
	}
	return m
}

func array(a [3]int) int {
	m := a[0]
	for _, v := range a {
		if v > m {
			m = v
		}
	}
	return m
}

func impureSlice(get func() []int) int {
	m := get()[0]
	for _, v := range get() {
		if v > m {
			m = v
		}
	}
	return m
}

func interfaceAccumulator(s []int) any {
	var m any
	m = s[0]
	for _, v := range s {
		if v > m.(int) {
			m = v
		}
	}
	return m
}

func mapValues(m map[int]int) int {
	best := m[0]
	for _, v := range m {
		if v > best {
			best = v
		}
	}
	return best
}

func stringRange(str string) rune {
	m := rune(str[0])
	for _, v := range str {
		if v > m {
			m = v
		}
	}
	return m
}

func mixedDirection(s []int) int {
	m := s[0]
	for _, v := range s {
		if v > m {
			m = v
		}
		if v < m {
			m = v
		}
	}
	return m
}
