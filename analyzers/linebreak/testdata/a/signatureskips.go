package a

import "fmt"

type iface interface {
	method(a int,
		b int)
}

type funcType func(a int,
	b int)

func oneLine(a, b int) (c int, err error) {
	if a > b {
		fmt.Println(
			"body lines are not the signature",
			a, b,
		)
	}
	return
}

func generic[T any, U any](t T, u U) {}

// A single unparenthesised result has no list, even if its type spans lines.
func structResult() struct {
	X int
} {
	return struct{ X int }{}
}

func literals() {
	// A function literal's signature is not a declaration.
	f := func(a int,
		b int) int {
		return a + b
	}
	// A call site is not a declaration.
	_ = f(1,
		2)
}
