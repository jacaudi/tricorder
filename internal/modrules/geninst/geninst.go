package geninst

import (
	"fmt"
	"go/types"
	"slices"
	"strings"

	"github.com/jacaudi/tricorder/internal/modcheck"
)

// New returns the geninst rule.
func New() modcheck.Rule {
	return modcheck.Rule{
		Name: "geninst",
		Doc: `reports a generic declaration that the module instantiates with one type list only

Google style (generics): do not write generics with only one instantiation; if
one type is instantiated in practice, write the code for that type without
generics, and add type parameters when a second type appears.

Reported at the declaration's name: a package-level function with type
parameters, a generic type, or a method with its own type parameters (Go 1.27),
declared in a non-test file, when its own name is unexported or it is declared
in a non-importable package (an internal path element, or package main), and
the module instantiates it with exactly one distinct list of type arguments. A
method is judged by its own name, never its receiver's: an exported method of
an unexported type is reachable from other modules through an exported
constructor or embedding. The instantiations are every one in the module,
inferred ones, test files and generated files included, compared as type
strings with full package paths; a list of several type arguments counts once.
The identity instantiation, every argument being the declaration's own type
parameter at its own position (a recursive call f[T], the receiver Box[T] of a
method), is not counted.

Not reported: exported generics in importable packages (exported generic
methods there included, whatever their receiver type); generics declared in
test files; a generic with no instantiation; and a generic with an
instantiation that mentions a type parameter other than as the identity: its
own in another order or shape (Pair[V, K] or Pair[K, K] inside Pair's methods,
f[B, A] inside f), another generic's, or a type built from one (a type declared
in a generic function's body). The instantiations then depend on the callers,
and writing the generic for one list would not compile.

Known false positives: two function-local types with the same name in one
package print alike, so two instantiations can read as one. Suppress with
//tricorder:ignore geninst // <why>.

Known misses: a nested module (its own go.mod) inside an internal tree can
instantiate the generic unseen, since only the main module is loaded; two
instantiations that differ only by an alias name read as two lists; a generic
alias is not judged.`,
		Run: run,
	}
}

// generic is one declaration the rule judges and what the module does with it.
type generic struct {
	obj   types.Object      // *types.Func or *types.TypeName
	lists map[string]string // type-argument list, with package paths -> as the message prints it
	open  bool              // an instance's arguments hold another declaration's type parameter
}

func run(m *modcheck.Module) []modcheck.Finding {
	gens, own := declarations(m)
	for _, pkg := range m.Pkgs {
		for id, inst := range pkg.TypesInfo.Instances {
			origin := originOf(pkg.TypesInfo.Uses[id])
			if origin == nil {
				continue
			}
			key := m.Key(origin.Pos())
			if g := gens[key]; g != nil {
				g.record(m, own[key], slices.Collect(inst.TypeArgs.Types()))
			}
		}
	}
	var findings []modcheck.Finding
	for _, g := range gens {
		if g.open || len(g.lists) != 1 {
			continue
		}
		var list string
		for _, shown := range g.lists {
			list = shown
		}
		findings = append(findings, modcheck.Finding{
			Pos: m.Fset.Position(g.obj.Pos()),
			Message: fmt.Sprintf("generic %[1]s is instantiated only with %[2]s in the module; "+
				"write it for %[2]s and add type parameters when a second type appears (Google style: generics)",
				describe(g.obj), list),
		})
	}
	return findings
}

// declarations returns the generics to judge, by declaration key, and for every
// generic declaration of the module the keys of its own type parameters. A
// type's own are its type parameters and the receiver type parameters of every
// method of it, whichever file declares the method: a method in a _test.go file
// exists only in the test variant, which Defs yields it from.
func declarations(m *modcheck.Module) (gens map[string]*generic, own map[string]map[string]bool) {
	gens, own = map[string]*generic{}, map[string]map[string]bool{}
	addOwn := func(decl types.Object, tps *types.TypeParamList) {
		key := m.Key(decl.Pos())
		if own[key] == nil {
			own[key] = map[string]bool{}
		}
		for tp := range tps.TypeParams() {
			own[key][m.Key(tp.Obj().Pos())] = true
		}
	}
	for _, obj := range m.Defs() {
		switch obj := obj.(type) {
		case *types.Func:
			sig := obj.Signature()
			if recv := receiverBase(sig); recv != nil {
				addOwn(recv.Obj(), sig.RecvTypeParams())
			}
			if sig.TypeParams().Len() > 0 {
				addOwn(obj, sig.TypeParams())
				if judged(m, obj) {
					gens[m.Key(obj.Pos())] = &generic{obj: obj, lists: map[string]string{}}
				}
			}
		case *types.TypeName:
			named, ok := obj.Type().(*types.Named)
			if ok && named.TypeParams().Len() > 0 {
				addOwn(obj, named.TypeParams())
				if judged(m, obj) {
					gens[m.Key(obj.Pos())] = &generic{obj: obj, lists: map[string]string{}}
				}
			}
		}
	}
	return gens, own
}

// judged reports whether D244 judges the declaration: in a non-test file, and
// not part of the API of an importable package, which other modules can
// instantiate.
func judged(m *modcheck.Module, obj types.Object) bool {
	return !m.InTestFile(obj.Pos()) && (!obj.Exported() || !m.Importable(obj.Pkg()))
}

// originOf returns the generic declaration an instantiated identifier denotes:
// the origin of an instantiated function or method, or of an instantiated
// named type. It returns nil for anything else.
func originOf(obj types.Object) types.Object {
	switch obj := obj.(type) {
	case *types.Func:
		return obj.Origin()
	case *types.TypeName:
		if named, ok := obj.Type().(*types.Named); ok {
			return named.Obj() // for an instance, the origin's name
		}
	}
	return nil
}

// receiverBase returns the named type a method is declared on, with its
// pointer and type arguments removed, or nil for a function.
func receiverBase(sig *types.Signature) *types.Named {
	recv := sig.Recv()
	if recv == nil {
		return nil
	}
	t := types.Unalias(recv.Type()) // T, *T or an alias of either (type P = *T)
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	named, _ := types.Unalias(t).(*types.Named)
	return named
}

// record adds one instantiation of g, with the type arguments args. The
// identity instantiation, every argument being g's own type parameter at its
// own position (own holds their keys), is the declaration naming itself
// (Box[T] in a method of Box, f[T] in f) and does not count. Any other
// instantiation that mentions a type parameter, g's own in another order or
// shape (Pair[V, K]) or another generic's, instantiates g with types the module
// does not fix, so g is not judged: advice to write it for one list would not
// compile. A list is counted once however often, wherever and in whichever
// package variant it is written.
func (g *generic) record(m *modcheck.Module, own map[string]bool, args []types.Type) {
	if isIdentity(m, own, args) {
		return
	}
	for _, arg := range args {
		if len(typeParamsIn(arg, map[*types.Named]bool{})) > 0 {
			g.open = true
			return
		}
	}
	g.lists[typeList(args, nil)] = typeList(args, func(p *types.Package) string {
		if p.Path() == g.obj.Pkg().Path() {
			return ""
		}
		return p.Name()
	})
}

// isIdentity reports whether argument i of args is, for every i, the i-th type
// parameter of the declaration (own holds the keys of those it declares).
func isIdentity(m *modcheck.Module, own map[string]bool, args []types.Type) bool {
	for i, arg := range args {
		tp, ok := arg.(*types.TypeParam)
		if !ok || tp.Index() != i || !own[m.Key(tp.Obj().Pos())] {
			return false
		}
	}
	return true
}

// typeParamsIn returns the type parameters mentioned inside t. It enters a
// named type declared in a function body: in a generic function such a type
// is built from the function's type parameters. A package-level type holds
// none, so those are not entered, which keeps the walk out of the type graphs
// of other packages (the scope of a nil package, error's, is the universe, the
// parent of error). seen ends the walk of a recursive local type.
func typeParamsIn(t types.Type, seen map[*types.Named]bool) []*types.TypeParam {
	if tp, ok := t.(*types.TypeParam); ok {
		return []*types.TypeParam{tp}
	}
	inside := modcheck.Children(t)
	if n, ok := t.(*types.Named); ok && !seen[n] && n.Obj().Parent() != n.Obj().Pkg().Scope() {
		seen[n] = true
		inside = append(inside, n.Underlying())
	}
	var out []*types.TypeParam
	for _, c := range inside {
		out = append(out, typeParamsIn(c, seen)...)
	}
	return out
}

// typeList prints a type-argument list: one argument as itself, several as
// [a, b]. A nil qualifier writes every package by its full path.
func typeList(args []types.Type, qualifier types.Qualifier) string {
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = types.TypeString(a, qualifier)
	}
	list := strings.Join(parts, ", ")
	if len(args) > 1 {
		list = "[" + list + "]"
	}
	return list
}

// describe names a declaration as the message does: func f, type T or
// method T.f, T being the receiver's base type name.
func describe(obj types.Object) string {
	switch obj := obj.(type) {
	case *types.TypeName:
		return "type " + obj.Name()
	case *types.Func:
		if recv := receiverBase(obj.Signature()); recv != nil {
			return "method " + recv.Obj().Name() + "." + obj.Name()
		}
	}
	return "func " + obj.Name()
}
