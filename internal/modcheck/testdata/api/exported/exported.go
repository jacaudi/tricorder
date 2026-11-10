// Package exported mentions each of its interfaces in the exported API, one way
// each, and uses none of them anywhere else.
package exported

// Function signatures.

// FuncParam is a parameter of an exported function.
type FuncParam interface{ A() }

// FuncResult is a result of an exported function.
type FuncResult interface{ A() }

// Inferred is the inferred type of an exported variable.
type Inferred interface{ A() }

// Variable is the type of an exported variable.
type Variable interface{ A() }

func TakesParam(FuncParam) {}

func ReturnsResult() FuncResult { return nil }

func makeInferred() Inferred { return nil }

var (
	Var      Variable
	InferVar = makeInferred()
)

// Fields.

// FieldType is the type of an exported field.
type FieldType interface{ A() }

// PromotedField is the type of an exported field of an embedded type.
type PromotedField interface{ A() }

// EmbeddedField is embedded in an exported struct.
type EmbeddedField interface{ Embedded() }

// Holder has an exported field.
type Holder struct{ F FieldType }

type embedded struct{ P PromotedField }

// Outer promotes the exported field of an unexported type.
type Outer struct{ embedded }

// Embeds has an exported embedded field.
type Embeds struct{ EmbeddedField }

// Opts is an exported alias of an unnamed struct.
type Opts = struct{ W OptsField }

// OptsField is the field of an exported alias of an unnamed struct.
type OptsField interface{ A() }

// Methods.

// MethodValue is a parameter of an exported method of T.
type MethodValue interface{ A() }

// MethodPointer is a parameter of an exported method of *T.
type MethodPointer interface{ A() }

// MethodPromoted is a parameter of an exported method of an embedded type.
type MethodPromoted interface{ A() }

// ViaConstructor is a parameter of an exported method of an unexported type.
type ViaConstructor interface{ A() }

// GenericMethod is a parameter of an exported method of an exported generic.
type GenericMethod interface{ A() }

// T has exported methods of both receiver kinds.
type T struct{}

func (T) Value(MethodValue) {}

func (*T) Pointer(MethodPointer) {}

type base struct{}

func (base) Promoted(MethodPromoted) {}

// Derived promotes an exported method of an unexported type.
type Derived struct{ base }

type impl struct{}

func (impl) Visit(ViaConstructor) {}

// New returns an unexported type.
func New() impl { return impl{} }

// Box is a generic struct.
type Box[V any] struct{ Val V }

func (Box[V]) Put(GenericMethod) {}

// Interfaces.

// InMethod is a parameter of an exported interface's method.
type InMethod interface{ A() }

// InEmbedded is embedded in an exported interface.
type InEmbedded interface{ A() }

// Visitor names an interface in a method.
type Visitor interface{ Visit(InMethod) }

// Embedder embeds an interface.
type Embedder interface{ InEmbedded }

// Constraints.

// FuncConstraint constrains an exported generic function.
type FuncConstraint interface{ A() }

// TypeConstraint constrains an exported generic type.
type TypeConstraint interface{ A() }

// AliasConstraint constrains an exported generic alias.
type AliasConstraint interface{ A() }

// InUnion is a term of a constraint's type set.
type InUnion interface{ A() }

func Constrained[X FuncConstraint](X) {}

// Gen is a generic type.
type Gen[X TypeConstraint] struct{}

// GenAlias is a generic alias.
type GenAlias[X AliasConstraint] = []X

func InTypeSet[X ~[]InUnion](X) {}

// Composites, each the type of an exported variable.

// InSlice is the element of a slice.
type InSlice interface{ A() }

// InArray is the element of an array.
type InArray interface{ A() }

// InPointer is the element of a pointer.
type InPointer interface{ A() }

// InMapValue is the value of a map.
type InMapValue interface{ A() }

// InMapKey is the key of a map.
type InMapKey interface{ A() }

// InChan is the element of a channel.
type InChan interface{ A() }

// InFuncParam is a parameter of a function type.
type InFuncParam interface{ A() }

// InFuncResult is a result of a function type.
type InFuncResult interface{ A() }

// InTypeArg is a type argument.
type InTypeArg interface{ A() }

// InStruct is the field of an unnamed struct type.
type InStruct interface{ A() }

// InAnonymous is a parameter of an unnamed interface type's method.
type InAnonymous interface{ A() }

var (
	Slice       []InSlice
	Array       [2]InArray
	Pointer     *InPointer
	MapValue    map[string]InMapValue
	MapKey      map[InMapKey]bool
	Chan        chan InChan
	FuncParam2  func(InFuncParam)
	FuncResult2 func() InFuncResult
	Boxed       Box[InTypeArg]
	Struct      struct{ F InStruct }
	Anonymous   interface{ M(InAnonymous) }
)

// Aliases.

// AliasTarget is named through an exported alias in a signature.
type AliasTarget interface{ A() }

// Renamed is an alias of an interface.
type Renamed = AliasTarget

func TakesRenamed(Renamed) {}

// Recursive types, which the walk must leave.

// InRecursive is a field of a self-referential type.
type InRecursive interface{ A() }

// InMutual is a field of one of two types that refer to each other.
type InMutual interface{ A() }

// Node refers to itself.
type Node struct {
	Next *Node
	W    InRecursive
}

// Left and Right refer to each other.
type Left struct {
	R *Right
	W InMutual
}

// Right refers to Left.
type Right struct{ L *Left }

// Sort has a constraint that names its own type parameter.
func Sort[X interface{ Less(X) bool }](x []X) {}

// Defined types whose underlying type is not a struct or an interface.

// InDefinedFunc is a parameter and a result of a defined function type.
type InDefinedFunc interface{ A() }

// InDefinedSlice is the element of a defined slice type.
type InDefinedSlice interface{ A() }

// InDefinedMap is the value of a defined map type.
type InDefinedMap interface{ A() }

// InDefinedConstraint is the element of a defined slice type that constrains
// a generic function.
type InDefinedConstraint interface{ A() }

// Middleware is a defined function type.
type Middleware func(InDefinedFunc) InDefinedFunc

// Walkers is a defined slice type.
type Walkers []InDefinedSlice

// Registry is a defined map type.
type Registry map[string]InDefinedMap

// Elems is a defined slice type used as a constraint.
type Elems []InDefinedConstraint

func Use(Middleware) {}

func All() Walkers { return nil }

var Default Registry

func Collect[X Elems](X) {}

// Promotion through an unexported generic type.

// PromotedGeneric is a type argument of an embedded unexported generic type.
type PromotedGeneric interface{ A() }

type gbox[T any] struct{ V T }

// OuterGeneric promotes the exported field V of gbox[PromotedGeneric].
type OuterGeneric struct{ gbox[PromotedGeneric] }
