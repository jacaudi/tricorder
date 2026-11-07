package a

type recv struct{}

func afterFirst(a int, // want `signature of afterFirst is broken across lines; keep it on one line \(Google style: function formatting\)`
	b int) int {
	return a + b
}

func afterParen( // want `signature of afterParen is broken across lines`
	a int) int {
	return a
}

func beforeClose(a int, // want `signature of beforeClose is broken across lines`
) int {
	return a
}

func results() (a int, // want `signature of results is broken across lines`
	err error) {
	return
}

func typeParams[T any, // want `signature of typeParams is broken across lines`
	U any](t T, u U) {
}

func (r recv) method(a int, // want `signature of method is broken across lines`
	b int) {
}

func inlineStruct(p struct { // want `signature of inlineStruct is broken across lines`
	X int
}) {
}

func inlineInterface(p interface { // want `signature of inlineInterface is broken across lines`
	M()
}) {
}

// One diagnostic per declaration, however many lists are broken.
func everyList[T any, // want `signature of everyList is broken across lines`
	U any](a T, // not a second diagnostic
	b U) (c int, // not a third
	err error) {
	return
}
