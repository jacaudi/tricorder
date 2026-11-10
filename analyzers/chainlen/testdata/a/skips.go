package a

// Six calls is the limit, and Build counts.
func six() {
	_ = New().A().A().A().A().A()
}

func sixBuild() X {
	return New().A().A().A().A().Build()
}

// A different type in the middle is not a builder chain.
func mixed() {
	_ = New().A().A().A().ToC().D().D().D()
}

// A value result after a pointer receiver is another type.
func valueAfterPointer() {
	_ = New().A().A().A().AV().Val().Val().Val()
}

// A chain that changes type before its last call is not a builder chain; the
// calls on the product are not counted.
func product() {
	_ = New().Build().Next().Next().Next().Next().Next().Next()
}

// Statements that save the builder are what the rule asks for.
func split() X {
	b := New().A().A().A()
	b = b.A().A().A()
	return b.A().Build()
}

// Calls in arguments are not part of the chain.
func args() {
	_ = New().With(New().A().A().A().A()).A().A().A()
}

// Field function values are not methods.
type holder struct{ f func() holder }

func fields(h holder) {
	_ = h.f().f().f().f().f().f().f().f()
}
