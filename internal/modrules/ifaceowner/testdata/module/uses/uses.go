// Package uses has interfaces beside two implementations, each used inside the
// package as something other than a result: a parameter, a field, a variable,
// an element, a function-typed parameter or an embedded interface.
package uses

// ParamI is a parameter of an exported function.
type ParamI interface{ DoParam() }

// FieldI is a struct field.
type FieldI interface{ DoField() }

// VarI is a package variable.
type VarI interface{ DoVar() }

// LocalI is a local variable.
type LocalI interface{ DoLocal() }

// SliceI is the element of a slice parameter.
type SliceI interface{ DoSlice() }

// MapI is the element of a map field.
type MapI interface{ DoMap() }

// FuncI is the parameter of a function-typed parameter.
type FuncI interface{ DoFunc() }

// EmbedI is embedded in another interface.
type EmbedI interface{ DoEmbed() }

// Both embeds EmbedI.
type Both interface {
	EmbedI
	DoBoth()
}

type a struct{}

func (a) DoParam() {}
func (a) DoField() {}
func (a) DoVar()   {}
func (a) DoLocal() {}
func (a) DoSlice() {}
func (a) DoMap()   {}
func (a) DoFunc()  {}
func (a) DoEmbed() {}
func (a) DoBoth()  {}

type b struct{}

func (b) DoParam() {}
func (b) DoField() {}
func (b) DoVar()   {}
func (b) DoLocal() {}
func (b) DoSlice() {}
func (b) DoMap()   {}
func (b) DoFunc()  {}
func (b) DoEmbed() {}
func (b) DoBoth()  {}

// UseParam takes a ParamI.
func UseParam(p ParamI) { p.DoParam() }

// Holder holds a FieldI and a map of MapI.
type Holder struct {
	F FieldI
	M map[string]MapI
}

// V is a package variable of type VarI.
var V VarI = a{}

// UseLocal declares a LocalI variable.
func UseLocal() {
	var l LocalI = b{}
	l.DoLocal()
}

// UseBoth takes a Both.
func UseBoth(b Both) { b.DoBoth() }

// UseSlice takes a slice of SliceI.
func UseSlice(s []SliceI) { _ = s }

// UseFunc takes a function that takes a FuncI.
func UseFunc(f func(FuncI)) { _ = f }
