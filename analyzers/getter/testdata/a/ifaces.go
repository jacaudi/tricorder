package a

// Source is a named interface; its method is reported once, here.
type Source interface {
	GetData() int // want `^GetData has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`
	Close()
	get_mixed() string // want `^get_mixed has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`
}

// file implements Source; its methods are not reported, the interface's are.
type file struct{}

func (*file) GetData() int { return 0 }

func (file) get_mixed() string { return "" }

func (file) Close() {}

// A value receiver and a pointer receiver both match.
type memory struct{}

func (memory) GetData() int { return 0 }

// other has the same name but another signature, which no interface fixes.
type other struct{}

func (other) GetData(n int) int { return n } // want `^GetData has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

// A function is never fixed by an interface.
func GetData() int { return 0 } // want `^GetData has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

// An unexported interface fixes its implementers too.
type sink interface {
	getSink() int // want `^getSink has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`
}

type sinkImpl struct{}

func (sinkImpl) getSink() int { return 0 }

// An interface alias is a named declaration.
type Alias = interface {
	GetAliased() int // want `^GetAliased has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`
}

type aliased struct{}

func (aliased) GetAliased() int { return 0 }

// A generic interface and a constraint with methods are named too.
type Producer[T any] interface {
	GetProduct() T // want `^GetProduct has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`
}

type Number interface {
	~int
	GetNumber() int // want `^GetNumber has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`
}

// A method whose signature mentions no type parameter is fixed by a
// non-generic interface even on a generic type.
type counter interface {
	GetCount() int // want `^GetCount has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`
}

type tally[T any] struct{ n T }

func (tally[T]) GetCount() int { return 0 }

// A local interface type is a named declaration as well.
func local() {
	type scoped interface {
		GetScoped() int // want `^GetScoped has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`
	}
}

// Embedding: the method is reported once, where it is declared, and the
// interface that embeds it declares nothing of its own to report.
type inner interface {
	GetEmbedded() int // want `^GetEmbedded has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`
}

type outer interface {
	inner
	Other() int
}

// viaOuter implements GetEmbedded, which only the embedded interface declares.
type viaOuter struct{}

func (viaOuter) GetEmbedded() int { return 0 }

func (viaOuter) Other() int { return 0 }

// A struct embedding another carries its methods without declaring them.
type wrapper struct{ account }

// Known gap (D153): a method whose signature mentions its type's parameters is
// not matched against a generic interface, whose parameters are its own.
type produced[T any] struct{ v T }

func (p produced[T]) GetProduct() T { return p.v } // want `^GetProduct has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`
