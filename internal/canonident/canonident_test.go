package canonident

import (
	"go/types"
	"testing"
)

func TestSignature(t *testing.T) {
	tests := []struct {
		name string
		want string // "" means no canonical signature
	}{
		{name: "Read", want: "func([]byte) (int, error)"},
		{name: "Write", want: "func([]byte) (int, error)"},
		{name: "Close", want: "func() error"},
		{name: "Flush", want: "func() error"},
		{name: "String", want: "func() string"},
		{name: "ToString"},
		{name: "read"},
		{name: "ReadAll"},
		{name: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sig := Signature(tt.name)
			if tt.want == "" {
				if sig != nil {
					t.Errorf("Signature(%q) = %s, want nil", tt.name, sig)
				}
				return
			}
			if sig == nil {
				t.Fatalf("Signature(%q) = nil, want %s", tt.name, tt.want)
			}
			if got := types.TypeString(sig, nil); got != tt.want {
				t.Errorf("Signature(%q) = %s, want %s", tt.name, got, tt.want)
			}
		})
	}
}

// A result of a different type, or a variadic parameter, is not the canonical signature.
func TestSignatureIsStrict(t *testing.T) {
	bytes := types.NewSlice(types.Universe.Lookup("byte").Type())
	str := types.Typ[types.String]
	intT := types.Typ[types.Int]
	errT := types.Universe.Lookup("error").Type()
	tests := []struct {
		name     string
		variadic bool
		params   []types.Type
		results  []types.Type
		want     bool
	}{
		{name: "same_with_names", params: []types.Type{bytes}, results: []types.Type{intT, errT}, want: true},
		{name: "string_param", params: []types.Type{str}, results: []types.Type{intT, errT}},
		{name: "no_results", params: []types.Type{bytes}},
		{name: "variadic", variadic: true, params: []types.Type{bytes}, results: []types.Type{intT, errT}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := types.Identical(Signature("Write"), sigOf(tt.variadic, tt.params, tt.results))
			if got != tt.want {
				t.Errorf("Identical = %t, want %t", got, tt.want)
			}
		})
	}
}

func sigOf(variadic bool, params, results []types.Type) *types.Signature {
	vars := func(prefix string, ts []types.Type) *types.Tuple {
		var vs []*types.Var
		for i, typ := range ts {
			vs = append(vs, types.NewVar(0, nil, prefix+string(rune('a'+i)), typ))
		}
		return types.NewTuple(vs...)
	}
	return types.NewSignatureType(nil, nil, nil, vars("p", params), vars("r", results), variadic)
}
