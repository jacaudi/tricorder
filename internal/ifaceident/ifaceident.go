package ifaceident

import (
	"go/ast"
	"go/types"
	"iter"
)

// Foreign reports whether fn is a method whose name and signature, receiver
// excluded, match a method of an exported package-level interface type
// declared in a package pkg imports directly, so fn's signature is fixed by
// that interface rather than by fn's own package. The interface's method set
// counts, so a method of an interface it embeds matches too, wherever that
// interface is declared. For a generic interface, fn matches when the
// interface's type parameters can be bound to fn's types, each to one type
// that satisfies its constraint (see unify and instantiates).
func Foreign(pkg *types.Package, fn *types.Func) bool {
	if fn.Signature().Recv() == nil {
		return false
	}
	for _, imp := range pkg.Imports() {
		if matches(imp.Scope(), fn, true) {
			return true
		}
	}
	return false
}

// Local reports whether fn is a method whose name and signature, receiver
// excluded, match a method of a package-level interface type declared in pkg
// itself, exported or not, so fn's signature is fixed by that interface. The
// interface's method set counts, as it does for Foreign, and so do its type
// parameters.
func Local(pkg *types.Package, fn *types.Func) bool {
	return fn.Signature().Recv() != nil && matches(pkg.Scope(), fn, false)
}

// LocalMethods yields the method of each interface type declared at package
// level in pkg that fn, a method, matches by name and signature, receiver
// excluded; Local holds exactly when it yields one. The method set counts, so a
// method an interface embeds is yielded as the embedded interface's own, and so
// do type parameters, as for Foreign.
func LocalMethods(pkg *types.Package, fn *types.Func) iter.Seq[*types.Func] {
	if fn.Signature().Recv() == nil {
		return func(func(*types.Func) bool) {}
	}
	return matched(pkg.Scope(), fn, false)
}

// Fixed reports whether fn's name and signature are fixed by something other
// than fn's own package: an interface the package imports declares them
// (Foreign), or fn is a concrete method and an interface declared in the
// package does (Local), or fn is a concrete method that overrides a method of
// the same name and signature promoted from one of its receiver's embedded
// fields, so renaming it would still compile, through the promoted method, and
// silently drop the override. Local is not asked of an interface's own method,
// which it would always match against its own declaration, so the interface
// that declares a method is where that method's name is judged.
func Fixed(pkg *types.Package, fn *types.Func) bool {
	if Foreign(pkg, fn) {
		return true
	}
	recv := fn.Signature().Recv()
	if recv == nil || types.IsInterface(recv.Type()) {
		return false
	}
	return Local(pkg, fn) || overrides(recv.Type(), fn)
}

// overrides reports whether fn, a method of the receiver type recv (T or *T),
// has the name and signature of a method promoted to recv from an embedded
// field, at any depth. The lookup is addressable, so a pointer-receiver method
// of an embedded value counts.
func overrides(recv types.Type, fn *types.Func) bool {
	if ptr, ok := types.Unalias(recv).(*types.Pointer); ok {
		recv = ptr.Elem()
	}
	st, ok := recv.Underlying().(*types.Struct)
	if !ok {
		return false
	}
	for field := range st.Fields() {
		if !field.Embedded() {
			continue
		}
		obj, _, _ := types.LookupFieldOrMethod(field.Type(), true, fn.Pkg(), fn.Name())
		if m, ok := obj.(*types.Func); ok && types.Identical(m.Type(), fn.Type()) {
			return true
		}
	}
	return false
}

// matches reports whether a method of an interface type declared at package
// level in sc has fn's name and signature, receiver excluded. With
// exportedOnly, an interface whose name is not exported is skipped.
func matches(sc *types.Scope, fn *types.Func, exportedOnly bool) bool {
	for range matched(sc, fn, exportedOnly) {
		return true
	}
	return false
}

// matched yields, once per interface type declared at package level in sc
// (exported ones only with exportedOnly), the method of its method set that has
// fn's name and signature, receiver excluded. A method an interface embeds is
// the embedded interface's own, so two interfaces can yield the same method.
func matched(sc *types.Scope, fn *types.Func, exportedOnly bool) iter.Seq[*types.Func] {
	return func(yield func(*types.Func) bool) {
		for _, name := range sc.Names() {
			obj, ok := sc.Lookup(name).(*types.TypeName)
			if !ok || exportedOnly && !obj.Exported() {
				continue
			}
			iface, ok := obj.Type().Underlying().(*types.Interface)
			if !ok {
				continue
			}
			generic, _ := obj.Type().(*types.Named)
			for m := range iface.Methods() {
				if m.Name() == fn.Name() && sameSignature(m.Type(), fn.Type(), generic) {
					if !yield(m) {
						return
					}
					break
				}
			}
		}
	}
}

// sameSignature reports whether the interface method type want has fn's type
// got, receivers ignored. iface is the named interface that declares want, or
// nil.
func sameSignature(want, got types.Type, iface *types.Named) bool {
	if iface == nil || iface.TypeParams().Len() == 0 {
		// Identical ignores receivers.
		return types.Identical(want, got)
	}
	b := binder{params: iface.TypeParams(), bound: make(map[*types.TypeParam]types.Type)}
	return b.unify(want, got) && b.instantiates(iface)
}

// binder unifies an interface method's signature with an implementer's, binding
// each type parameter of the interface to one type.
type binder struct {
	params *types.TypeParamList
	bound  map[*types.TypeParam]types.Type
}

// instantiates reports whether iface instantiates with the bound types: each
// satisfies its parameter's constraint (Go spec: Instantiations). With a
// parameter left unbound, there is nothing to check, and the match stands.
func (b binder) instantiates(iface *types.Named) bool {
	args := make([]types.Type, b.params.Len())
	for i := range args {
		arg, ok := b.bound[b.params.At(i)]
		if !ok {
			return true
		}
		args[i] = arg
	}
	_, err := types.Instantiate(nil, iface, args, true)
	return err == nil
}

// unify reports whether got is want with each of the interface's type
// parameters replaced by one type, the same everywhere the parameter occurs.
// It walks the shapes that can hold a type parameter (see shape); anything else
// must be identical.
func (b binder) unify(want, got types.Type) bool {
	want, got = types.Unalias(want), types.Unalias(got)
	if tp, ok := want.(*types.TypeParam); ok && tp.Index() < b.params.Len() && b.params.At(tp.Index()) == tp {
		if prev, ok := b.bound[tp]; ok {
			return types.Identical(prev, got)
		}
		b.bound[tp] = got
		return true
	}
	wantKind, wantParts, ok := shape(want)
	if !ok {
		return types.Identical(want, got)
	}
	gotKind, gotParts, _ := shape(got)
	if wantKind != gotKind {
		return false
	}
	for i := range wantParts {
		if !b.unify(wantParts[i], gotParts[i]) {
			return false
		}
	}
	return true
}

// kind names the form of a type and the data besides its component types that
// must be equal for two types of that form to unify.
type kind struct {
	name       string
	n, m       int64        // an array's length; a channel's direction; a signature's parameter and result counts
	variadic   bool         // a signature's
	typeOrigin *types.Named // a generic named type's origin
}

// shape splits t into its kind and its component types, which unify pairwise
// when the kinds are equal. ok is false for a type with no component
// that can hold a type parameter. Two types of equal kind have as many
// components.
func shape(t types.Type) (k kind, parts []types.Type, ok bool) {
	switch t := t.(type) {
	case *types.Pointer:
		return kind{name: "pointer"}, []types.Type{t.Elem()}, true
	case *types.Slice:
		return kind{name: "slice"}, []types.Type{t.Elem()}, true
	case *types.Array:
		return kind{name: "array", n: t.Len()}, []types.Type{t.Elem()}, true
	case *types.Map:
		return kind{name: "map"}, []types.Type{t.Key(), t.Elem()}, true
	case *types.Chan:
		return kind{name: "chan", n: int64(t.Dir())}, []types.Type{t.Elem()}, true
	case *types.Signature:
		for v := range t.Params().Variables() {
			parts = append(parts, v.Type())
		}
		for v := range t.Results().Variables() {
			parts = append(parts, v.Type())
		}
		return kind{name: "func", n: int64(t.Params().Len()), m: int64(t.Results().Len()), variadic: t.Variadic()}, parts, true
	case *types.Named:
		for arg := range t.TypeArgs().Types() {
			parts = append(parts, arg)
		}
		return kind{name: "named", typeOrigin: t.Origin()}, parts, true
	}
	return kind{}, nil, false
}

// Declared yields the name of every function and method declared in f, and of
// every method of a named interface type declaration anywhere in f (D213),
// in source order. An embedded interface has no method name of its own; its
// methods are yielded where it is declared. A function literal, a field of
// function type and an interface written inline in a signature or field are
// not declarations, and yield nothing.
func Declared(f *ast.File) iter.Seq[*ast.Ident] {
	return func(yield func(*ast.Ident) bool) {
		more := true
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				more = more && yield(n.Name)
			case *ast.TypeSpec:
				iface, ok := n.Type.(*ast.InterfaceType)
				if !ok {
					break
				}
				for _, m := range iface.Methods.List {
					if len(m.Names) == 1 && more {
						more = yield(m.Names[0])
					}
				}
			}
			return more
		})
	}
}
