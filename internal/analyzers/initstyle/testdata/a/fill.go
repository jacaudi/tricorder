package a

// EG-D3: new(T) or &T{} filled field by field.

type config struct {
	name string
	port int
	inner
}

type inner struct{ debug bool }

func fillNew() *config {
	c := new(config) // want `^c is built with new\(config\) and then filled field by field; set the fields in one composite literal \(Effective Go: composite literals\)$`
	c.name = "x"
	c.port = 8080
	return c
}

func fillLit() *config {
	c := &config{} // want `^c is built with &config\{\} and then filled field by field; set the fields in one composite literal \(Effective Go: composite literals\)$`
	c.name = "x"
	return c
}

func fillVarNew() *config {
	var c = new(config) // want `^c is built with new\(config\) and then filled field by field`
	c.port = 1
	return c
}

func fillVarLit() *config {
	var c = &config{} // want `^c is built with &config\{\} and then filled field by field`
	c.port = 1
	return c
}

type pair[T any] struct{ a, b T }

func fillGeneric() *pair[int] {
	p := new(pair[int]) // want `^p is built with new\(pair\[int\]\) and then filled field by field`
	p.a = 1
	return p
}

type node struct {
	val  int
	next *node
}

// The assignments before one whose right-hand side names the variable still
// fold into the literal.
func selfAfter() *node {
	n := new(node) // want `^n is built with new\(node\) and then filled field by field`
	n.val = 1
	n.next = n
	return n
}

func inCase(k int) *config {
	switch k {
	case 1:
		c := new(config) // want `^c is built with new\(config\)`
		c.port = k
		return c
	}
	return nil
}

// Not reported.

func selfFirst() *node {
	n := new(node)
	n.next = n
	n.val = 1
	return n
}

func selfInClosure() *node {
	n := new(node)
	n.val = func() int { return n.val }()
	return n
}

func promoted() *config {
	c := new(config)
	c.debug = true // promoted from inner: a composite literal cannot key it
	return c
}

func throughField() *config {
	c := new(config)
	c.inner.debug = true
	return c
}

func notDirectlyFollowed() *config {
	c := new(config)
	println()
	c.name = "x"
	return c
}

func nonEmpty() *config {
	c := &config{name: "x"}
	c.port = 1
	return c
}

func notStruct() *int {
	p := new(int)
	*p = 1
	return p
}

func groupedFill() *config {
	var (
		c = new(config)
	)
	c.name = "x"
	return c
}

func typedFill() *config {
	var c *config = new(config)
	c.name = "x"
	return c
}

func opAssign() *config {
	c := new(config)
	c.port += 1
	return c
}

// Protobuf messages declare ProtoReflect, on *T as generated code does, or on T.
type message struct{ id int }

func (*message) ProtoReflect() {}

type valueMessage struct{ id int }

func (valueMessage) ProtoReflect() {}

func proto() (*message, *valueMessage) {
	m := new(message)
	m.id = 1
	v := &valueMessage{}
	v.id = 2
	return m, v
}
