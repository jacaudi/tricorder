package a

import (
	"errors"
	"fmt"

	"a/other"
)

type local struct{}

func (local) Sprintf(string) string { return "" }

// Sprintf has the name of fmt's function, in this package.
func Sprintf(string) string { return "" }

func packageFunctions(err error, s fmt.Stringer) {
	_ = fmt.Sprintf("x")       // want `^fmt Sprintf$`
	_ = (fmt.Sprintf)("x")     // want `^fmt Sprintf$`
	_ = other.Sprintf("x")     // want `^a/other Sprintf$`
	_ = other.Generic[int](1)  // want `^a/other Generic$`
	_ = other.Generic("x")     // want `^a/other Generic$`
	_ = Sprintf("x")           // want `^neither$`
	_ = local{}.Sprintf("x")   // want `^neither$`
	_ = other.T{}.Sprintf("x") // want `^neither$`
	_ = s.String()             // want `^neither$`
	_ = err.Error()            // want `^neither$`
	_ = errors.New("x")        // want `^neither$`
	held := fmt.Sprintf
	_ = held("x")       // want `^neither$`
	_ = string(rune(1)) // want `^neither$` `^neither$`
}

func builtins(list []int) []int {
	list = append(list, 1)       // want `^builtin append$`
	list = (append)(list, 2)     // want `^builtin append$`
	_ = len(list)                // want `^neither$`
	defer func() { recover() }() // want `^neither$` `^builtin recover$`
	if len(list) > 3 {           // want `^neither$`
		(panic)("too long") // want `^builtin panic$`
	}
	panic("unreachable") // want `^builtin panic$`
}

func shadowed() {
	panic := func(string) {}
	panic("not the builtin") // want `^neither$`
	recover := func() any { return nil }
	_ = recover() // want `^neither$`
}

const (
	first  = iota     // want `^iota$`
	second = (iota)   // want `^not iota$`
	third  = iota + 1 // want `^not iota$`
	fourth = 4        // want `^not iota$`
)

func shadowedIota() int {
	const iota = 7     // want `^not iota$`
	const local = iota // want `^not iota$`
	return local + first + second + third + fourth
}
