package a

func plain() {
	panic("x") // want `panic: not recovered`
}

func recoversItself() {
	defer func() { _ = recover() }()
	panic("x") // want `panic: recovered`
}

func recoversDirectly() {
	_ = recover()
	panic("x") // want `panic: recovered`
}

// The deferred literal recovers and panics again: the panic is inside a
// recovering function.
func rethrows() {
	defer func() {
		if r := recover(); r != nil {
			panic(r) // want `panic: recovered`
		}
	}()
}

// The walk passes through a literal that does not recover to the declaration
// that does.
func throughLiteral() {
	defer func() { _ = recover() }()
	func() {
		func() {
			panic("x") // want `panic: recovered`
		}()
	}()
}

// The walk stops at the declaration: a recover in another function does not
// count.
func otherFunction() {
	panic("x") // want `panic: not recovered`
}

// A recover in a sibling literal is not in any function around the panic.
var siblings = []func(){
	func() { _ = recover() },
	func() { panic("x") }, // want `panic: not recovered`
}

// A package-level literal has no declaration around it.
var packageLevel = func() {
	defer func() { _ = recover() }()
	panic("x") // want `panic: recovered`
}

var packageLevelPlain = func() {
	panic("x") // want `panic: not recovered`
}

type T struct{}

func (T) method() {
	defer func() { _ = recover() }()
	panic("x") // want `panic: recovered`
}

func shadowedRecover() {
	recover := func() any { return nil }
	_ = recover()
	panic("x") // want `panic: not recovered`
}

func shadowedPanic() {
	panic := func(string) {}
	panic("a local func, not the builtin")
}

func parenthesised() {
	defer func() { _ = (recover)() }()
	(panic)("x") // want `panic: recovered`
}
