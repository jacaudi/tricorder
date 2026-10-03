package typeident

import (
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
