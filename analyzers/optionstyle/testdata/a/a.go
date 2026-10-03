package a

import "a/other"

type config struct{ n int }

// Option is a func option type.
type Option func(*config)

// ErrOption is a func option type with an error result.
type ErrOption func(*config) error

// IfaceOption is an interface option type.
type IfaceOption interface{ apply(*config) }

// marker carries the one unexported method; EmbedOption's method set is that
// method alone.
type marker interface{ apply(*config) }

// EmbedOption is an interface option type through an embedded interface.
type EmbedOption interface{ marker }

// GenOption is a generic func type: its declared parameter *T is not a
// pointer to a struct, so it is not an option type.
type GenOption[T any] func(*T)

// OptAlias is an alias of an option type.
type OptAlias = Option

// Not option types.
type (
	ValOption  func(config)
	TwoParams  func(*config, int)
	BoolResult func(*config) bool
	PtrInt     func(*int)
	Exported   interface{ Apply(*config) }
	TwoMethods interface {
		apply(*config)
		check(*config)
	}
	NoParamIface interface{ apply() }
	Empty        any
)

// cfgPtr and intPtr are aliases of pointer types: the checks look through them.
type (
	cfgPtr           = *config
	AliasParamOption func(cfgPtr)
	intPtr           = *int
)

func With2(n int) Option { return nil }

func WithPeer(p *other.Peer) Option { return nil }

func WithPtrs(ps ...*int) Option { return nil }

func SetName(name string) Option { return nil } // want `option SetName implies mutation after construction; name it WithName \(go-standards §5\.1\)`

func Name(name string) Option { return nil } // want `option Name is not named With…; name it WithName \(go-standards §5\.1\)`

func Setup(n int) Option { return nil } // want `option Setup is not named With…; name it WithSetup \(go-standards §5\.1\)`

func Set(n int) Option { return nil } // want `option Set is not named With…; name it WithSet \(go-standards §5\.1\)`

func WithoutTLS(n int) Option { return nil } // want `option WithoutTLS is not named With…; name it WithWithoutTLS \(go-standards §5\.1\)`

func Retries(n int) ErrOption { return nil } // want `option Retries is not named With…; name it WithRetries`

func Level(n int) IfaceOption { return nil } // want `option Level is not named With…; name it WithLevel`

func Embedded(n int) EmbedOption { return nil } // want `option Embedded is not named With…; name it WithEmbedded`

func Aliased(n int) OptAlias { return nil } // want `option Aliased is not named With…; name it WithAliased`

func Verbose() Option { return nil } // want `option Verbose is not named With…; name it WithVerbose` `option Verbose takes no value; take one, as in WithFailFast\(enable bool\) \(Google Go style: variadic options\)`

func WithDebug() Option { return nil } // want `option WithDebug takes no value`

type Mode int

func WithLimit(n *int) Option { return nil } // want `option WithLimit takes a pointer to int; take the value \(go-standards §5\.1\)`

func WithMode(m *Mode) Option { return nil } // want `option WithMode takes a pointer to Mode; take the value`

func WithErr(e *error) Option { return nil } // want `option WithErr takes a pointer to error; take the value`

func WithDouble(c **config) Option { return nil } // want `option WithDouble takes a pointer to \*config; take the value`

func WithAny[T any](v *T) Option { return nil } // want `option WithAny takes a pointer to T; take the value`

func WithBoth(a, b *int) Option { return nil } // want `option WithBoth takes a pointer to int` `option WithBoth takes a pointer to int`

func WithUnnamed(*int) Option { return nil } // want `option WithUnnamed takes a pointer to int`

func Remote() other.Option { return nil }

func Generic() GenOption[config] { return nil }

func withHidden() Option { return nil }

func (c *config) Clone() Option { return nil }

func MakeVal() ValOption        { return nil }
func MakeTwo() TwoParams        { return nil }
func MakeBool() BoolResult      { return nil }
func MakePtrInt() PtrInt        { return nil }
func MakeExp() Exported         { return nil }
func MakeTwoM() TwoMethods      { return nil }
func MakeNoParam() NoParamIface { return nil }
func MakeEmpty() Empty          { return nil }
func Pair() (Option, error)     { return nil, nil }

func Through(n int) AliasParamOption { return nil } // want `option Through is not named With…; name it WithThrough \(go-standards §5\.1\)`

func WithAliasPtr(p intPtr) Option { return nil } // want `option WithAliasPtr takes a pointer to int; take the value \(go-standards §5\.1\)`

// WithSplit's parameter is on its own line, so the report must be at the
// parameter, not at the function's name.
func WithSplit(
	n *int, // want `option WithSplit takes a pointer to int; take the value \(go-standards §5\.1\)`
) Option {
	return nil
}
