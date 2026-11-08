package a

import "io"

// Reading is a one-method interface not named with -er.
type Reading interface { // want `^one-method interface Reading is not named with -er; name it with an agent noun built from its method Read \(Effective Go: interface names\)$`
	Read(p []byte) (int, error)
}

// Role nouns in the std style are reported (D153).
type FS interface { // want `^one-method interface FS is not named with -er; name it with an agent noun built from its method Open \(Effective Go: interface names\)$`
	Open(name string) error
}

type Source interface { // want `^one-method interface Source is not named with -er; name it with an agent noun built from its method Uint64 \(Effective Go: interface names\)$`
	Uint64() uint64
}

type Clock interface { // want `^one-method interface Clock is not named with -er; name it with an agent noun built from its method Now \(Effective Go: interface names\)$`
	Now() int64
}

// An unexported interface and an unexported method are checked too.
type sink interface { // want `^one-method interface sink is not named with -er; name it with an agent noun built from its method write \(Effective Go: interface names\)$`
	write()
}

// A name ending in er or or is an agent noun, whatever its method is called.
type Reader interface{ Read(p []byte) (int, error) }

type Closer interface{ Close() error }

type Actor interface{ Act() }

type Sensor interface{ Sense() int }

type IDGenerator interface{ Next() string }

type opener interface{ Open() }

// The method need not be the stem of the name.
type Handler interface{ Serve() }

// The suffix is case-sensitive: an upper-case ER or OR ends an initialism or
// an all-capitals name, not an agent noun, so it is reported.
type HTTPHandlER interface { // want `^one-method interface HTTPHandlER is not named with -er; name it with an agent noun built from its method Serve \(Effective Go: interface names\)$`
	Serve()
}

type XOR interface { // want `^one-method interface XOR is not named with -er; name it with an agent noun built from its method Apply \(Effective Go: interface names\)$`
	Apply()
}

// A name that merely contains er or or is not an agent noun.
type Orbit interface { // want `^one-method interface Orbit is not named with -er; name it with an agent noun built from its method Step \(Effective Go: interface names\)$`
	Step()
}

// error itself ends in or, so a name like it is not reported.
type Error interface {
	Error() string
}

// A group of declarations is checked spec by spec.
type (
	Peeking interface { // want `^one-method interface Peeking is not named with -er; name it with an agent noun built from its method Peek \(Effective Go: interface names\)$`
		Peek() byte
	}

	Peeker interface{ Peek() byte }
)

// Anything but exactly one method is not reported.
type Empty interface{}

type Both interface {
	Read(p []byte) (int, error)
	Close() error
}

type Three interface {
	A()
	B()
	C()
}

// An embedded interface is an element, so the interface has no single method.
type Wrapping interface {
	io.Closer
}

type WrappingAndOne interface {
	io.Closer
	Extra()
}

type LocalEmbed interface {
	Reading
}

// A type term or a union is not a method.
type Number interface {
	~int | ~string
}

type Stringy interface {
	~string
	Text() string
}

type Marker interface {
	comparable
	Mark()
}

// A defined type or an alias of a named interface is judged where that
// interface is declared.
type Named Reading

type Renamed = Reading

type RenamedReader = Reader

// A generic interface is checked by its name, whatever its type parameters.
type Producing[T any] interface { // want `^one-method interface Producing is not named with -er; name it with an agent noun built from its method Produce \(Effective Go: interface names\)$`
	Produce() T
}

type Producer[T any] interface{ Produce() T }

type Pair[K comparable, V any] interface { // want `^one-method interface Pair is not named with -er; name it with an agent noun built from its method Entry \(Effective Go: interface names\)$`
	Entry() (K, V)
}

// An alias of an interface literal is a named declaration too (Ruling).
type Aliasing = interface { // want `^one-method interface Aliasing is not named with -er; name it with an agent noun built from its method Alias \(Effective Go: interface names\)$`
	Alias()
}

type Aliaser = interface{ Alias() }

type AliasTwo = interface {
	Alias()
	Other()
}

type AliasEmpty = interface{}

type AliasEmbed = interface {
	Reading
}
