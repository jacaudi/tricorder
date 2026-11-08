package dirident

import (
	"go/ast"
	"slices"
)

// Go reports whether any of groups holds a //go:<name> directive, such as
// //go:embed or //go:linkname. A comment is read as ast.ParseDirective reads
// it, as go/build does: //go:name, then a space or end, with the arguments
// after it. A nil group holds none.
func Go(name string, groups ...*ast.CommentGroup) bool {
	return slices.ContainsFunc(groups, func(cg *ast.CommentGroup) bool {
		return cg != nil && slices.ContainsFunc(cg.List, func(c *ast.Comment) bool {
			d, ok := ast.ParseDirective(c.Pos(), c.Text)
			return ok && d.Tool == "go" && d.Name == name
		})
	})
}
