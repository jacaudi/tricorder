package a

// An interface written inline in a signature, field, variable or constraint is
// not a named declaration; none is checked.
func takes(x interface{ Do() }) {}

func returns() interface{ Do() } { return nil }

type holder struct {
	f interface{ Do() }
}

var inline interface{ Do() }

type constrained[T interface{ Do() }] struct{ v T }

func constrain[T interface{ Do() }](v T) {}

// A local type declaration is a named declaration.
func local() {
	type Doing interface { // want `^one-method interface Doing is not named with -er; name it with an agent noun built from its method Do \(Effective Go: interface names\)$`
		Do()
	}

	type Doer interface{ Do() }

	type (
		Walking interface { // want `^one-method interface Walking is not named with -er; name it with an agent noun built from its method Walk \(Effective Go: interface names\)$`
			Walk()
		}
		Walker interface{ Walk() }
	)

	type Both interface {
		Do()
		Walk()
	}

	var _ Doing
	var _ Doer
	var _ Walking
	var _ Walker
	var _ Both
}

// A literal inside a function literal is found too.
var fn = func() {
	type Flying interface { // want `^one-method interface Flying is not named with -er; name it with an agent noun built from its method Fly \(Effective Go: interface names\)$`
		Fly()
	}
}
