package a

import (
	"io"

	"a/other"
)

type jar interface{ Cookies() []string }

type sealed interface{ isSealed() }

type pool[T any] interface{ Get() T }

type multi[K comparable, V any] interface{ Get(K) V }

type options struct{ n int }

type writer = io.Writer

// CookieJar is exported: the carve-out's form.
type CookieJar interface{ Cookies() []string }

type Client struct {
	Jar     jar             // want `^exported field Client.Jar has unexported interface type jar; export the interface \(go-standards §12 carve-out, §1\)$`
	Ptr     *jar            // want `exported field Client.Ptr has unexported interface type jar`
	Jars    []jar           // want `exported field Client.Jars has unexported interface type jar`
	Fixed   [2]jar          // want `exported field Client.Fixed has unexported interface type jar`
	ByName  map[string]jar  // want `exported field Client.ByName has unexported interface type jar`
	Updates chan jar        // want `exported field Client.Updates has unexported interface type jar`
	Kind    sealed          // want `exported field Client.Kind has unexported interface type sealed`
	Pool    pool[int]       // want `exported field Client.Pool has unexported interface type pool`
	Multi   multi[int, jar] // want `exported field Client.Multi has unexported interface type multi`
	A, B    jar             // want `exported field Client.A has unexported interface type jar` `exported field Client.B has unexported interface type jar`
	Paren   (jar)           // want `exported field Client.Paren has unexported interface type jar`
	PParen  *(jar)          // want `exported field Client.PParen has unexported interface type jar`
	Out     writer          // want `exported field Client.Out has unexported interface type writer`
	Options struct {
		Inner *jar // want `exported field Client.Options.Inner has unexported interface type jar`
		inner jar
	}
	Good   CookieJar   // exported interface
	W      io.Writer   // another package's interface
	O      other.Iface // another package's interface
	Err    error       // predeclared
	V      any         // predeclared
	Opts   options     // unexported, but not an interface
	Keys   map[jar]int // a map key is not looked through
	hidden jar         // unexported field
	jar                // embedded
	Hook   func(j jar) // known miss: a func-typed field's signature
}

type client struct {
	Jar jar // unexported struct type
}

type Box[t jar] struct {
	V t // type parameter, not the interface
}

// Default is a known miss: a package-level var is not a field.
var Default jar
