package a

import "errors"

// Out is the value the builders below construct.
type Out struct{ name string }

// errList is an alias, so a field of this type is a []error field.
type errList = []error

// --- flag 1: an error field, and Build does not return error ---

// ErrField records errors in an error field; chain methods use a pointer
// receiver, Build a pointer receiver.
type ErrField struct {
	out Out
	err error
}

func (b *ErrField) Name(n string) *ErrField {
	if n == "" {
		b.err = errors.New("empty name")
	}
	b.out.name = n
	return b
}

func (b *ErrField) Build() Out { return b.out } // want `builder ErrField records errors but Build does not return one; return \(Out, error\) from Build \(go-standards §5\.2\)`

// ErrsField records errors in a []error field; its chain uses value
// receivers and returns the value type, and Build returns two results.
type ErrsField struct {
	out  Out
	errs []error
}

func (b ErrsField) Name(n string) ErrsField { b.out.name = n; return b }

func (b ErrsField) Build() (Out, int) { return b.out, len(b.errs) } // want `builder ErrsField records errors but Build does not return one; return \(Out, int, error\) from Build \(go-standards §5\.2\)`

// aliasErrs is unexported, and its field's type is an alias of []error.
type aliasErrs struct {
	out  Out
	errs errList
}

func (b *aliasErrs) Name(n string) *aliasErrs { b.out.name = n; return b }

func (b *aliasErrs) Build() {} // want `builder aliasErrs records errors but Build does not return one; return \(error\) from Build \(go-standards §5\.2\)`

// Embedded embeds error, so it has a field of type error.
type Embedded struct {
	error
	out Out
}

func (b *Embedded) Name(n string) *Embedded { b.out.name = n; return b }

func (b *Embedded) Build() Out { return b.out } // want `builder Embedded records errors but Build does not return one`

// Generic is a generic builder with a value-receiver Build.
type Generic[T any] struct {
	v   T
	err error
}

func (b *Generic[T]) Set(v T) *Generic[T] { b.v = v; return b }

func (b Generic[T]) Build() T { return b.v } // want `builder Generic records errors but Build does not return one`

// Staged's Build takes a parameter, as go-standards §5.3's Build(stack)
// does; only its last result is compared with error.
type Staged struct {
	out Out
	err error
}

func (b *Staged) Name(n string) *Staged { b.out.name = n; return b }

func (b *Staged) Build(stage string) Out { return b.out } // want `builder Staged records errors but Build does not return one; return \(Out, error\) from Build`

// AliasB is reached through aliases: its chain method returns an alias of
// *AliasB, and Build's receiver is a pointer to an alias of AliasB.
type AliasB struct {
	out Out
	err error
}

type (
	aliasB    = AliasB
	aliasBPtr = *AliasB
)

func (b *AliasB) Name(n string) aliasBPtr { b.out.name = n; return b }

func (b *aliasB) Build() Out { return b.out } // want `builder AliasB records errors but Build does not return one; return \(Out, error\) from Build \(go-standards §5\.2\)`

// --- flag 2: a chain method returns (T or *T, error) ---

// ChainPtr returns (*ChainPtr, error) mid-chain.
type ChainPtr struct{ out Out }

func (b *ChainPtr) Name(n string) (*ChainPtr, error) { // want `builder method Name returns an error mid-chain; record it in the builder and return it from Build \(go-standards §5\.2\)`
	if n == "" {
		return nil, errors.New("empty name")
	}
	b.out.name = n
	return b, nil
}

func (b *ChainPtr) Build() (Out, error) { return b.out, nil }

// ChainValue returns (ChainValue, error) mid-chain, beside a clean chain
// method.
type ChainValue struct{ out Out }

func (b ChainValue) Tag(string) ChainValue { return b }

func (b ChainValue) Name(n string) (ChainValue, error) { b.out.name = n; return b, nil } // want `builder method Name returns an error mid-chain`

func (b ChainValue) Build() Out { return b.out }

// Both has an error field, a Build without error, and an erroring chain
// method: both flags.
type Both struct {
	out Out
	err error
}

func (b *Both) Name(n string) (*Both, error) { b.out.name = n; return b, b.err } // want `builder method Name returns an error mid-chain`

func (b *Both) Build() Out { return b.out } // want `builder Both records errors but Build does not return one`

// --- not reported ---

// Sticky is go-standards §5.2's pattern: an error field and Build returning
// (T, error).
type Sticky struct {
	out Out
	err error
}

func (b *Sticky) Name(n string) *Sticky { b.out.name = n; return b }

func (b *Sticky) Build() (Out, error) { return b.out, b.err }

// Clean has no error field and a chain that cannot fail.
type Clean struct{ out Out }

func (b *Clean) Name(n string) *Clean { b.out.name = n; return b }

func (b *Clean) Build() Out { return b.out }

// NoBuild has an error field and an erroring chain method, but no Build.
type NoBuild struct {
	out Out
	err error
}

func (b *NoBuild) Name(n string) (*NoBuild, error) { b.out.name = n; return b, b.err }

func (b *NoBuild) Finish() Out { return b.out }

// NoChain has an error field and Build, but no method returning NoChain.
type NoChain struct {
	out Out
	err error
}

func (b *NoChain) SetName(n string) { b.out.name = n }

func (b *NoChain) Build() Out { return b.out }

// NotFirst's only method returning NoFirst returns it second, so it is not
// a chain method.
type NotFirst struct {
	out Out
	err error
}

func (b *NotFirst) Name(n string) (int, *NotFirst) { b.out.name = n; return 0, b }

func (b *NotFirst) Build() Out { return b.out }

// ErrPtr's field is a *error, not an error.
type ErrPtr struct {
	out Out
	err *error
}

func (b *ErrPtr) Name(n string) *ErrPtr { b.out.name = n; return b }

func (b *ErrPtr) Build() Out { return b.out }

// Errs is a named slice type: a field of this type is not a []error field.
type Errs []error

// NamedErrs records errors in an Errs field, which does not count.
type NamedErrs struct {
	out  Out
	errs Errs
}

func (b *NamedErrs) Name(n string) *NamedErrs { b.out.name = n; return b }

func (b *NamedErrs) Build() Out { return b.out }

// MyErr is a concrete error type.
type MyErr struct{}

func (*MyErr) Error() string { return "my error" }

// ConcreteErr's field has a concrete error type, which does not count.
type ConcreteErr struct {
	out Out
	err *MyErr
}

func (b *ConcreteErr) Name(n string) *ConcreteErr { b.out.name = n; return b }

func (b *ConcreteErr) Build() Out { return b.out }

// IfaceChain's other method returns an interface, so it is not a chain
// method and IfaceChain is not a builder.
type IfaceChain struct {
	out Out
	err error
}

func (b *IfaceChain) Name(n string) any { b.out.name = n; return b }

func (b *IfaceChain) Build() Out { return b.out }

// List is not a struct, so it is not a builder.
type List []string

func (l List) Add(s string) (List, error) { return append(l, s), nil }

func (l List) Build() []string { return l }

// buildBase gives Promoted a Build by embedding.
type buildBase struct{ out Out }

func (b buildBase) Build() Out { return b.out }

// Promoted declares a chain method and gets Build only by embedding; only
// declared methods count, so it is not a builder.
type Promoted struct {
	buildBase
	err error
}

func (p *Promoted) Name(n string) *Promoted { p.out.name = n; return p }

// Wide's chain methods return two values that are not (Wide, error), or
// three values; only exactly (T or *T, error) is reported.
type Wide struct{ out Out }

func (b *Wide) Count() (*Wide, int) { return b, 0 }

func (b *Wide) Check() (*Wide, int, error) { return b, 0, nil }

func (b *Wide) Mixed() (*Wide, error, int) { return b, nil, 0 }

func (b *Wide) Build() (Out, error) { return b.out, nil }
