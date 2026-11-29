package typeident

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestIsAndIsOrPtr(t *testing.T) {
	ctxPkg := types.NewPackage("context", "context")
	ctx := types.NewNamed(types.NewTypeName(token.NoPos, ctxPkg, "Context", nil), types.NewInterfaceType(nil, nil), nil)
	other := types.NewNamed(types.NewTypeName(token.NoPos, types.NewPackage("example.com/ctx", "ctx"), "Context", nil), types.NewInterfaceType(nil, nil), nil)
	cancel := types.NewNamed(types.NewTypeName(token.NoPos, ctxPkg, "CancelFunc", nil), types.NewSignatureType(nil, nil, nil, nil, nil, false), nil)
	alias := types.NewAlias(types.NewTypeName(token.NoPos, types.NewPackage("example.com/a", "a"), "Ctx", nil), ctx)
	aliasOfPtr := types.NewAlias(types.NewTypeName(token.NoPos, types.NewPackage("example.com/a", "a"), "CtxPtr", nil), types.NewPointer(ctx))

	tests := []struct {
		name        string
		typ         types.Type
		wantIs      bool
		wantIsOrPtr bool
	}{
		{name: "named", typ: ctx, wantIs: true, wantIsOrPtr: true},
		{name: "alias", typ: alias, wantIs: true, wantIsOrPtr: true},
		{name: "pointer", typ: types.NewPointer(ctx), wantIs: false, wantIsOrPtr: true},
		{name: "pointer_to_alias", typ: types.NewPointer(alias), wantIs: false, wantIsOrPtr: true},
		{name: "alias_of_pointer", typ: aliasOfPtr, wantIs: false, wantIsOrPtr: true},
		{name: "pointer_to_pointer", typ: types.NewPointer(types.NewPointer(ctx)), wantIs: false, wantIsOrPtr: false},
		{name: "other_path", typ: other, wantIs: false, wantIsOrPtr: false},
		{name: "other_name", typ: cancel, wantIs: false, wantIsOrPtr: false},
		{name: "basic", typ: types.Typ[types.Int], wantIs: false, wantIsOrPtr: false},
		{name: "universe_error", typ: types.Universe.Lookup("error").Type(), wantIs: false, wantIsOrPtr: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Is(tt.typ, "context", "Context"); got != tt.wantIs {
				t.Errorf("Is(%s) = %t, want %t", tt.typ, got, tt.wantIs)
			}
			if got := IsOrPtr(tt.typ, "context", "Context"); got != tt.wantIsOrPtr {
				t.Errorf("IsOrPtr(%s) = %t, want %t", tt.typ, got, tt.wantIsOrPtr)
			}
			if got := IsContext(tt.typ); got != tt.wantIs {
				t.Errorf("IsContext(%s) = %t, want %t", tt.typ, got, tt.wantIs)
			}
		})
	}
}

func TestIsError(t *testing.T) {
	errType := types.Universe.Lookup("error").Type()
	pkg := types.NewPackage("example.com/e", "e")
	alias := types.NewAlias(types.NewTypeName(token.NoPos, pkg, "Err", nil), errType)
	named := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "MyErr", nil), errType.Underlying(), nil)

	tests := []struct {
		name string
		typ  types.Type
		want bool
	}{
		{name: "error", typ: errType, want: true},
		{name: "alias", typ: alias, want: true},
		{name: "named_error_underlying", typ: named, want: false},
		{name: "pointer", typ: types.NewPointer(errType), want: false},
		{name: "basic", typ: types.Typ[types.String], want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsError(tt.typ); got != tt.want {
				t.Errorf("IsError(%s) = %t, want %t", tt.typ, got, tt.want)
			}
		})
	}
}

// checkSource type-checks src, a package with no imports, for the tests that
// need declared methods.
func checkSource(t *testing.T, src string) *types.Package {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "src.go", src, 0)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	pkg, err := new(types.Config).Check("p", fset, []*ast.File{f}, nil)
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	return pkg
}

func TestImplementsErrorAndNillable(t *testing.T) {
	pkg := checkSource(t, `package p

type ValErr struct{}

func (ValErr) Error() string { return "" }

type PtrErr struct{}

func (*PtrErr) Error() string { return "" }

type MapErr map[string]int

func (MapErr) Error() string { return "" }

type Plain struct{}

type Iface interface{ Error() string }

type Fn func()

type Generic[T any] struct{ v T }
`)
	named := func(name string) types.Type { return pkg.Scope().Lookup(name).Type() }
	generic, ok := named("Generic").(*types.Named)
	if !ok {
		t.Fatalf("Generic is %T, want *types.Named", named("Generic"))
	}
	tparam := generic.TypeParams().At(0)
	tests := []struct {
		name         string
		typ          types.Type
		wantImpl     bool
		wantNillable bool
	}{
		{name: "value_receiver", typ: named("ValErr"), wantImpl: true, wantNillable: false},
		{name: "pointer_to_value_receiver", typ: types.NewPointer(named("ValErr")), wantImpl: true, wantNillable: true},
		{name: "pointer_receiver_value", typ: named("PtrErr"), wantImpl: true, wantNillable: false},
		{name: "pointer_receiver_pointer", typ: types.NewPointer(named("PtrErr")), wantImpl: true, wantNillable: true},
		{name: "map_error", typ: named("MapErr"), wantImpl: true, wantNillable: true},
		{name: "plain", typ: named("Plain"), wantImpl: false, wantNillable: false},
		{name: "plain_pointer", typ: types.NewPointer(named("Plain")), wantImpl: false, wantNillable: true},
		{name: "interface", typ: named("Iface"), wantImpl: true, wantNillable: false},
		{name: "error", typ: types.Universe.Lookup("error").Type(), wantImpl: true, wantNillable: false},
		{name: "func", typ: named("Fn"), wantImpl: false, wantNillable: true},
		{name: "slice", typ: types.NewSlice(types.Typ[types.Int]), wantImpl: false, wantNillable: true},
		{name: "chan", typ: types.NewChan(types.SendRecv, types.Typ[types.Int]), wantImpl: false, wantNillable: true},
		{name: "type_param", typ: tparam, wantImpl: false, wantNillable: false},
		{name: "basic", typ: types.Typ[types.String], wantImpl: false, wantNillable: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ImplementsError(tt.typ); got != tt.wantImpl {
				t.Errorf("ImplementsError(%s) = %t, want %t", tt.typ, got, tt.wantImpl)
			}
			if got := Nillable(tt.typ); got != tt.wantNillable {
				t.Errorf("Nillable(%s) = %t, want %t", tt.typ, got, tt.wantNillable)
			}
		})
	}
}

func TestMakeKind(t *testing.T) {
	pkg := checkSource(t, `package p

type Names []string

type Generic[S ~[]int] struct{ v S }
`)
	generic, ok := pkg.Scope().Lookup("Generic").Type().(*types.Named)
	if !ok {
		t.Fatal("Generic is not a *types.Named")
	}
	tests := []struct {
		name string
		typ  types.Type
		want string
	}{
		{name: "slice", typ: types.NewSlice(types.Typ[types.Int]), want: "slice"},
		{name: "named_slice", typ: pkg.Scope().Lookup("Names").Type(), want: "slice"},
		{name: "map", typ: types.NewMap(types.Typ[types.String], types.Typ[types.Int]), want: "map"},
		{name: "chan", typ: types.NewChan(types.RecvOnly, types.Typ[types.Int]), want: "chan"},
		{name: "type_param", typ: generic.TypeParams().At(0), want: ""},
		{name: "array", typ: types.NewArray(types.Typ[types.Int], 2), want: ""},
		{name: "pointer_to_slice", typ: types.NewPointer(types.NewSlice(types.Typ[types.Int])), want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MakeKind(tt.typ); got != tt.want {
				t.Errorf("MakeKind(%s) = %q, want %q", tt.typ, got, tt.want)
			}
		})
	}
}

func TestReceiverBase(t *testing.T) {
	pkg := checkSource(t, `package p

type T struct{}

type A = T

type P = *T

func (T) Value()    {}
func (*T) Pointer() {}
func (A) Alias()    {}
func (*A) AliasPtr() {}
func (P) PtrAlias() {}

type Box[E any] struct{ v E }

func (*Box[E]) Generic() {}
`)
	recv := func(typeName, method string) types.Type {
		obj, _, _ := types.LookupFieldOrMethod(types.NewPointer(pkg.Scope().Lookup(typeName).Type()), false, pkg, method)
		fn, ok := obj.(*types.Func)
		if !ok {
			t.Fatalf("%s.%s not found", typeName, method)
		}
		return fn.Signature().Recv().Type()
	}
	tests := []struct {
		name      string
		typ       types.Type
		wantBase  string
		wantAlias string
	}{
		{name: "value", typ: recv("T", "Value"), wantBase: "T"},
		{name: "pointer", typ: recv("T", "Pointer"), wantBase: "T"},
		{name: "alias", typ: recv("T", "Alias"), wantBase: "T", wantAlias: "A"},
		{name: "pointer_to_alias", typ: recv("T", "AliasPtr"), wantBase: "T", wantAlias: "A"},
		{name: "alias_of_pointer", typ: recv("T", "PtrAlias"), wantBase: "T", wantAlias: "P"},
		{name: "generic_origin", typ: recv("Box", "Generic"), wantBase: "Box"},
		{name: "pointer_to_pointer", typ: types.NewPointer(types.NewPointer(pkg.Scope().Lookup("T").Type()))},
		{name: "basic", typ: types.Typ[types.Int]},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base, alias := ReceiverBase(tt.typ)
			var gotBase, gotAlias string
			if base != nil {
				if base.Origin() != base {
					t.Errorf("ReceiverBase(%s) = %s, want the generic origin", tt.typ, base)
				}
				gotBase = base.Obj().Name()
			}
			if alias != nil {
				gotAlias = alias.Obj().Name()
			}
			if gotBase != tt.wantBase || gotAlias != tt.wantAlias {
				t.Errorf("ReceiverBase(%s) = %q, %q, want %q, %q", tt.typ, gotBase, gotAlias, tt.wantBase, tt.wantAlias)
			}
		})
	}
}
