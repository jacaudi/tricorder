package a

// B is a pointer builder: A returns the receiver's type.
type B struct{ n int }

func New() *B { return &B{} }

func (b *B) A() *B { b.n++; return b }

// AV returns the value, not the pointer: another type.
func (b *B) AV() B { return *b }

func (b B) Val() B { return b }

func (b *B) With(o *B) *B { return b }

func (b *B) ToC() *C { return &C{} }

func (b *B) Build() X { return X{} }

// C is another pointer builder.
type C struct{}

func NewC() *C { return &C{} }

func (c *C) D() *C { return c }

func (c *C) Build() int { return 0 }

// V is a value builder.
type V struct{ n int }

func (v V) A() V { v.n++; return v }

func (v V) Build() string { return "" }

// X is a product with a method.
type X struct{}

func (X) String() string { return "" }

func (X) Next() X { return X{} }

// I is an interface builder.
type I interface {
	M() I
	Done() bool
}

func NewI() I { return nil }
