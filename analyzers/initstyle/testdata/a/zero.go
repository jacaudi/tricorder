package a

// UP-86: an empty struct or array literal for a zero value.

type point struct{ x, y int }

func origin() point {
	p := point{} // want `^p := point\{\} spells out the zero value; declare var p point \(Uber: use var for zero-value structs\)$`
	return p
}

func originVar() point {
	var p = point{} // want `^var p = point\{\} spells out the zero value; declare var p point \(Uber: use var for zero-value structs\)$`
	return p
}

func array() [3]int {
	a := [3]int{} // want `^a := \[3\]int\{\} spells out the zero value; declare var a \[3\]int`
	return a
}

func anonymous() struct{} {
	s := struct{}{} // want `^s := struct\{\}\{\} spells out the zero value; declare var s struct\{\}`
	return s
}

func genericZero() pair[string] {
	p := pair[string]{} // want `^p := pair\[string\]\{\} spells out the zero value; declare var p pair\[string\]`
	return p
}

func inLoop(n int) {
	for range n {
		p := point{} // want `^p := point\{\} spells out the zero value`
		_ = p
	}
}

// Not reported.

var zero = point{}

func notReportedZero() {
	m := map[string]int{}
	s := []int{}
	p := point{x: 1}
	e := [...]int{} // var e [...]int does not compile
	p1, p2 := point{}, point{}
	var t point = point{}
	var (
		g = point{}
	)
	if q := (point{}); q.x == 0 {
		_ = q
	}
	_, _, _, _, _, _, _, _ = m, s, p, e, p1, p2, t, g
}
