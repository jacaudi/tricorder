package sigchan

import (
	"go/ast"
	"go/types"
	"testing"
)

func TestStructOfUntyped(t *testing.T) {
	if st := structOf(&types.Info{}, &ast.CompositeLit{}); st != nil {
		t.Errorf("structOf(untyped literal) = %v, want nil", st)
	}
}
