package a

type point struct{ x, y int }

// The composite-literal and zero-value forms need no Go 1.26: &T{...} and
// new(T) have always compiled, so they are reported below the new(expr) gate.

func literal() *point {
	p := point{1, 2}
	return &p // want `^p is declared only to take its address; use &point\{1, 2\} \(Effective Go: composite literals\)$`
}

func zero() *point {
	var p point
	return &p // want `^p is declared only to take its address; use new\(point\) \(Google style: declaring variables with zero values\)$`
}
