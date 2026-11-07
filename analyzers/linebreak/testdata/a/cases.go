package a

type point2 struct{ x, y int }

func cases(n int, s any, p point2, ch chan int) {
	switch n {
	case 1, // want `case list continues from the case line; keep it on one line, or put every expression on its own indented line \(Google style: conditionals and loops\)`
		2:
	case 3, 4, // want `case list continues from the case line`
		5:
	}
	switch s.(type) {
	case int, // want `case list continues from the case line`
		string:
	}
}

func caseSkips(n int, p point2, ch chan int) {
	switch n {
	case 1, 2:
	case
		3,
		4:
	case
		5, 6:
	case 7:
	default:
	}
	// A single expression that spans lines is not a list.
	switch p {
	case point2{
		x: 1,
		y: 2,
	}:
	}
	// The last expression starts on the case line; only its literal continues.
	switch p {
	case point2{x: 1}, point2{
		x: 2,
	}:
	}
	// A communication clause has no expression list.
	select {
	case ch <- 1:
	case <-ch:
	}
}
