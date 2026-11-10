// Package hidden mentions its interfaces only where no client can reach them.
package hidden

// ViaFunc is a parameter of an unexported function.
type ViaFunc interface{ A() }

// ViaVar is the type of an unexported variable.
type ViaVar interface{ A() }

// ViaField is the type of an unexported field.
type ViaField interface{ A() }

// ViaMethod is a parameter of an unexported method.
type ViaMethod interface{ A() }

// ViaGenericType constrains an unexported generic type.
type ViaGenericType interface{ A() }

// ViaGenericFunc constrains an unexported generic function.
type ViaGenericFunc interface{ A() }

// ViaBody is used inside an exported function's body.
type ViaBody interface{ A() }

func viaFunc(ViaFunc) {}

var viaVar ViaVar

// Holder has an unexported field.
type Holder struct{ f ViaField }

func (Holder) viaMethod(ViaMethod) {}

type generic[T ViaGenericType] struct{}

func genericFunc[T ViaGenericFunc](T) {}

// Body uses ViaBody inside its body.
func Body() {
	fn := func(w ViaBody) { _ = w }
	_ = fn
}

// ViaEmbed is embedded in an unexported interface.
type ViaEmbed interface{ A() }

type embedder interface{ ViaEmbed }

// SelfRef names itself in its own method and is used by useSelf alone: its own
// declaration does not put it in the API.
type SelfRef interface{ Next() SelfRef }

func useSelf(SelfRef) {}
