package a

import (
	"runtime"
	"sync"
)

// Two wrappers share one Once.
var (
	sharedOnce sync.Once
	shared     *Config
)

func SharedA() *Config {
	sharedOnce.Do(func() { shared = load() })
	return shared
}

func SharedB() { sharedOnce.Do(func() {}) }

// An exported Once, or an exported result variable, can be used elsewhere.
var ExportedOnce sync.Once

func Exp() { ExportedOnce.Do(func() {}) }

var (
	expValOnce sync.Once
	ExpVal     *Config
)

func GetExpVal() *Config {
	expValOnce.Do(func() { ExpVal = load() })
	return ExpVal
}

// The result variable is read elsewhere.
var (
	readOnce sync.Once
	readBack *Config
)

func ReadOnce() *Config {
	readOnce.Do(func() { readBack = load() })
	return readBack
}

func Peek() bool { return readBack != nil }

// The result variable has an initial value the Once might not overwrite.
var (
	initValOnce sync.Once
	initVal     = &Config{N: 1}
)

func InitVal() *Config {
	initValOnce.Do(func() {
		if false {
			initVal = load()
		}
	})
	return initVal
}

// The Once has an initial value, or its address is taken.
var (
	litOnce = sync.Once{}
	ptrOnce sync.Once
)

func Lit() { litOnce.Do(func() {}) }

func Ptr() {
	use(&ptrOnce)
	ptrOnce.Do(func() {})
}

func use(*sync.Once) {}

// The wrapper has an extra statement, a parameter, a named result, three
// results, or a second statement that is not return of variables.
var (
	extraOnce, afterOnce, paramOnce, namedOnce, threeOnce, callOnce sync.Once
	namedVal, threeA, threeB, threeC, callVal                       *Config
)

func Extra() {
	setup()
	extraOnce.Do(func() {})
}

func After() int {
	afterOnce.Do(func() {})
	return 1
}

func Param(n int) { paramOnce.Do(func() { _ = n }) }

func Named() (c *Config) {
	namedOnce.Do(func() { namedVal = load() })
	return namedVal
}

func Three() (*Config, *Config, *Config) {
	threeOnce.Do(func() { threeA, threeB, threeC = load(), load(), load() })
	return threeA, threeB, threeC
}

func Call() *Config {
	callOnce.Do(func() { callVal = load() })
	return callVal.self()
}

func (c *Config) self() *Config { return c }

// The result variable's type differs from the result type.
var (
	typeOnce sync.Once
	typeVal  *Config
)

func Type() any {
	typeOnce.Do(func() { typeVal = load() })
	return typeVal
}

// A named function passed to Do.
var namedFnOnce sync.Once

func NamedFn() { namedFnOnce.Do(setup) }

// A method is not a package-level function.
type Svc struct{}

var methodOnce sync.Once

func (Svc) Start() { methodOnce.Do(func() {}) }

// sync.Once struct fields, pointers and embedding are never reported (D139).
type Client struct {
	closeOnce sync.Once
	err       error
	errOnce   sync.Once
}

func (c *Client) Close() { c.closeOnce.Do(func() {}) }

func (c *Client) Err() error {
	c.errOnce.Do(func() { c.err = nil })
	return c.err
}

type Holder struct{ once *sync.Once }

func (h *Holder) Run() { h.once.Do(func() {}) }

type Embedded struct{ sync.Once }

func (e *Embedded) Run() { e.Do(func() {}) }

var (
	ptrVar  = new(sync.Once)
	nilOnce *sync.Once
)

func PtrVar() { ptrVar.Do(func() {}) }

func NilOnce() { nilOnce.Do(func() {}) }

// A package-level function literal is not a declared function, and a
// package-level Once is not local to a literal.
var (
	varOnce    sync.Once
	pkgLitOnce sync.Once
)

var viaVar = func() {
	varOnce.Do(func() {})
}

func pkgOnceLocalLit() func() {
	return func() {
		pkgLitOnce.Do(func() {})
	}
}

// A bare return, or a statement after the return.
var bareOnce, deadOnce sync.Once

func Bare() {
	bareOnce.Do(func() {})
	return
}

var deadVal *Config

func Dead() *Config {
	deadOnce.Do(func() { deadVal = load() })
	return deadVal
	panic("unreachable")
}

// A Do literal that calls runtime.Goexit: the Once* functions turn it into
// panic(nil).
var exitOnce sync.Once

func exitOnly() { exitOnce.Do(func() { runtime.Goexit() }) }

// init and a generic function: neither can become a package-level
// sync.OnceFunc variable. A generic wrapper shares its Once across every
// instantiation.
var (
	pkgInitOnce sync.Once
	genericOnce sync.Once
)

func init() { pkgInitOnce.Do(func() { setup() }) }

func Generic[T any]() { genericOnce.Do(func() {}) }
