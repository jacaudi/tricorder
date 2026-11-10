package a

// Exported is exported, so an external test package may implement it.
type Exported interface {
	GetExported() int // want `^GetExported has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`
}

type account struct{ owner string }

func GetOwner() string { return "" } // want `^GetOwner has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

func getName() string { return "" } // want `^getName has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

func get_x() int { return 0 } // want `^get_x has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

func Get2() int { return 0 } // want `^Get2 has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

func Get_Name() int { return 0 } // want `^Get_Name has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

func GetÉtat() int { return 0 } // want `^GetÉtat has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

// Pointer and value receivers are both methods.
func (a *account) GetOwner() string { return a.owner } // want `^GetOwner has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

func (a account) getOwner() string { return a.owner } // want `^getOwner has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

// A generic function and the method of a generic type are reported too.
func GetItem[T any](v T) T { return v } // want `^GetItem has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

type box[T any] struct{ v T }

func (b box[T]) GetValue() T { return b.v } // want `^GetValue has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

// A name that is only Get or get, or whose Get is not followed by an
// upper-case letter, a digit or an underscore, is not a getter name.
func Get() int { return 0 }

func get() int { return 0 }

func Getter() int { return 0 }

func Getaway() int { return 0 }

func getaway() int { return 0 }

func Getx() int { return 0 }

func (account) Get() int { return 0 }

func (account) Owner() string { return "" }

// A name containing Get elsewhere is not a prefix.
func TargetGetName() int { return 0 }

func Budget() int { return 0 }

// Rulings: a function literal is not a function declaration, and neither is a
// field of function type, so none of these is reported.
var GetLiteral = func() int { return 0 }

type handlers struct {
	GetField func() int
}

func literals() {
	getLocal := func() int { return 0 }
	_ = getLocal()
	_ = func() int { return 0 }
}

// An anonymous interface is not a named interface type declaration.
func useAnonymous(x interface{ GetAnonymous() int }) int { return x.GetAnonymous() }

type holder struct {
	src interface{ GetHeld() int }
}
