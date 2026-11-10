package fixture

type builder struct{}

func newBuilder() *builder { return &builder{} }

func (b *builder) with() *builder { return b }

func chainlen() *builder {
	return newBuilder().with().with().with().with().with().with()
}
