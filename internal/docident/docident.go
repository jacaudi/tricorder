package docident

import "go/ast"

// Of returns spec's doc comment: the spec's own, or its declaration's
// when the spec has none, as go/doc/reader.go readType does for types.
// spec is an *ast.TypeSpec or *ast.ValueSpec; for values it gives the
// comment a reader sees above the name, which go/doc's readValue (decl
// only) can drop.
func Of(gd *ast.GenDecl, spec ast.Spec) *ast.CommentGroup {
	var own *ast.CommentGroup
	switch s := spec.(type) {
	case *ast.TypeSpec:
		own = s.Doc
	case *ast.ValueSpec:
		own = s.Doc
	case *ast.ImportSpec: // same own-doc-then-declaration rule as types and values
		own = s.Doc
	}
	if own != nil {
		return own
	}
	return gd.Doc
}
