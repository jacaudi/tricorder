package a

// An alias of a predeclared interface adds nothing (branch 1).
type value = any // want `^type value = any is an alias of a predeclared interface and adds nothing; use any directly \(Google style: type aliases\)$`

type failure = error // want `^type failure = error is an alias of a predeclared interface and adds nothing; use error directly \(Google style: type aliases\)$`

type key = comparable // want `^type key = comparable is an alias of a predeclared interface and adds nothing; use comparable directly \(Google style: type aliases\)$`

// An alias of an interface literal, or of an interface of this package, is
// better a defined interface type (branch 2).
type closer = interface{ Close() error } // want `^type closer = interface\{Close\(\) error\} is an alias; declare the interface as a defined type, type closer interface\{Close\(\) error\} \(Google style: type aliases\)$`

type anything = interface{} // want `^type anything = interface\{\} is an alias; declare the interface as a defined type, type anything interface\{\} \(Google style: type aliases\)$`

// Store is an interface of this package.
type Store interface{ Get(k string) string }

type store = Store // want `^type store = Store is an alias; declare the interface as a defined type, type store Store \(Google style: type aliases\)$`

// Getter is a generic interface of this package.
type Getter[T any] interface{ Get() T }

type intGetter = Getter[int] // want `^type intGetter = Getter\[int\] is an alias; declare the interface as a defined type, type intGetter Getter\[int\] \(Google style: type aliases\)$`

// An alias of this package's alias of an interface aliases an interface
// too.
type viaAlias = value // want `^type viaAlias = value is an alias; declare the interface as a defined type, type viaAlias value \(Google style: type aliases\)$`

// An alias of another predeclared type gives no type safety (branch 3).
type ID = string // want `^type ID = string is an alias, so ID gives no type safety over string; declare a defined type, type ID string, which then needs explicit conversions where a string is passed and is a different type to type switches, %T and reflection \(Google style: type aliases\)$`

type count = int // want `^type count = int is an alias, so count gives no type safety over int`

type octet = byte // want `^type octet = byte is an alias, so octet gives no type safety over byte`

type char = rune // want `^type char = rune is an alias, so char gives no type safety over rune`

type flag = (bool) // want `^type flag = \(bool\) is an alias, so flag gives no type safety over \(bool\)`

// A generic alias prints with its type parameter list as written.
type label[T any] = string // want `^type label\[T any\] = string is an alias, so label\[T any\] gives no type safety over string; declare a defined type, type label\[T any\] string,`

// An alias of an unnamed type literal other than a pointer (branch 4).
type names = []string // want `^type names = \[\]string is an alias; declare a defined type, type names \[\]string, for which \[\]string values still assign, but \[\]names, map elements and func signatures become distinct types, as do type switches, %T and reflection \(Google style: type aliases\)$`

type grid = [3][3]int // want `^type grid = \[3\]\[3\]int is an alias; declare a defined type, type grid \[3\]\[3\]int,`

type index = map[string]int // want `^type index = map\[string\]int is an alias; declare a defined type, type index map\[string\]int,`

type handler = func(int) error // want `^type handler = func\(int\) error is an alias; declare a defined type, type handler func\(int\) error,`

type events = <-chan int // want `^type events = <-chan int is an alias; declare a defined type, type events <-chan int,`

type point = struct{ x, y int } // want `^type point = struct\{x, y int\} is an alias; declare a defined type, type point struct\{x, y int\},`

type Set[T comparable] = map[T]struct{} // want `^type Set\[T comparable\] = map\[T\]struct\{\} is an alias; declare a defined type, type Set\[T comparable\] map\[T\]struct\{\}, for which map\[T\]struct\{\} values still assign, but \[\]Set\[T comparable\],`

type Pair[K comparable, V any] = struct { // want `^type Pair\[K comparable, V any\] = struct\{key K; val V\} is an alias; declare a defined type,`
	key K
	val V
}

// A source text longer than 40 characters prints as an ellipsis.
type wide = struct{ first, second, third, fourth string } // want `^type wide = … is an alias; declare a defined type, type wide …, for which … values still assign,`

// An alias of a named type of this package (branch 5).

// Config is a defined type of this package.
type Config struct{ name string }

type Settings = Config // want `^type Settings = Config aliases a type of this package; use Config, or mark the alias // Deprecated: when it serves a migration \(Google style: type aliases\)$`

// An alias of this package's alias names a type of this package too.
type settings = Settings // want `^type settings = Settings aliases a type of this package; use Settings,`

// List is a generic type of this package.
type List[T any] []T

type Ints = List[int] // want `^type Ints = List\[int\] aliases a type of this package; use List\[int\],`

type Vec[T any] = List[T] // want `^type Vec\[T any\] = List\[T\] aliases a type of this package; use List\[T\],`

// A defined pointer type of this package is a named type, not a pointer
// literal.
type ref *Config

type cref = ref // want `^type cref = ref aliases a type of this package; use ref,`

// Each alias of a group is judged on its own, and the group's doc is not
// the doc of any of its specs.

// Deprecated: the group's doc is not a spec's when the group has two.
type (
	first  = string // want `^type first = string is an alias, so first gives no type safety`
	second = Config // want `^type second = Config aliases a type of this package`
)

// Local aliases are reported, a type parameter's included.
func local() {
	type word = string // want `^type word = string is an alias, so word gives no type safety`
	var w word
	_ = w
}

func generic[T any](v T) T {
	type elem = T // want `^type elem = T aliases a type of this package; use T,`
	var e elem = v
	return e
}
