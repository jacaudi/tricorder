package fixture

type Shape struct {
	name string
	err  error
}

func (b *Shape) Named(n string) *Shape {
	b.name = n
	return b
}

func (b *Shape) Build() string { return b.name }
