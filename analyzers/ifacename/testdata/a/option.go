package a

type options struct{ n int }

// Option is Uber's functional-option interface: its unexported method seals
// the set of options, so there is no agent noun to build from it.
type Option interface{ apply(*options) }

type withN int

func (n withN) apply(o *options) { o.n = int(n) }

// A one-method interface that is not an option shape is still reported: an
// exported method, a pointer to a non-struct, a value parameter.
type Applying interface{ Apply(*options) } // want `^one-method interface Applying is not named with -er; name it with an agent noun built from its method Apply \(Effective Go: interface names\)$`

type Setting interface{ set(*int) } // want `^one-method interface Setting is not named with -er; name it with an agent noun built from its method set \(Effective Go: interface names\)$`

type Valued interface{ value(options) } // want `^one-method interface Valued is not named with -er; name it with an agent noun built from its method value \(Effective Go: interface names\)$`

// A local option interface is exempt too.
func localOption() {
	type localOpts struct{}
	type Opt interface{ apply(*localOpts) }
	var _ Opt
}
