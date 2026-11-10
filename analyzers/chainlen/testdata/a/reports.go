package a

import "time"

func pointer() {
	_ = New(). // want `builder chain of 7 calls; split it into statements of at most six calls \(go-standards §5\.2\)`
			A().
			A().
			A().
			A().
			A().
			A()
}

// Build, the last call, may return anything and counts.
func ends() X {
	return New(). // want `builder chain of 7 calls`
			A().
			A().
			A().
			A().
			A().
			Build()
}

func value() string {
	return V{}.A().A().A().A().A().A().Build() // want `builder chain of 7 calls`
}

// The count is of calls, and a longer chain says so.
func long() {
	_ = New().A().A().A().A().A().A().A().A().A() // want `builder chain of 10 calls`
}

// A chain that continues past Build is reported once, at its first call, and
// counts the calls up to Build.
func pastBuild() string {
	return New().A().A().A().A().A().Build().String() // want `builder chain of 7 calls`
}

func otherBuilder() {
	_ = NewC().D().D().D().D().D().D() // want `builder chain of 7 calls`
}

// A method on a variable starts a chain too.
func fromVariable(b *B) {
	b.A().A().A().A().A().A().A() // want `builder chain of 7 calls`
}

// Any named type counts, not only a type called Builder.
func std() {
	_ = time.Now().Add(1).Add(1).Add(1).Add(1).Add(1).Add(1) // want `builder chain of 7 calls`
}

func iface() {
	_ = NewI().M().M().M().M().M().M() // want `builder chain of 7 calls`
}

// A conversion is not a call of the chain.
func conversion() {
	_ = V(V{}).A().A().A().A().A().A().A() // want `builder chain of 7 calls`
}

// A parenthesised link is still a link.
func parens() {
	_ = (New().A().A().A()).A().A().A().A() // want `builder chain of 8 calls`
}

// The chain in an argument is reported on its own.
func argument(f func(*B)) {
	f(New().A().A().A().A().A().A()) // want `builder chain of 7 calls`
}

// An inner chain and an outer one are two expressions.
func nested() {
	_ = New().A().A().A().A().A().n + New().A().A().A().A().A().A().n // want `builder chain of 7 calls`
}

// A builtin is not a call of the chain.
func builtin() {
	_ = new(B).A().A().A().A().A().A().A() // want `builder chain of 7 calls`
}

// A type parameter is the same type all along.
func typeParam[T interface{ A() T }](t T) {
	_ = t.A().A().A().A().A().A().A() // want `builder chain of 7 calls`
}

// A parenthesised callee is still a call.
func parenCallee() {
	_ = (New().A().A().A().A().A().A)() // want `builder chain of 7 calls`
}
