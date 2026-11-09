package objident

import (
	"go/ast"
	"go/types"
)

// ImportName returns the package name the import spec s binds in its file, or
// nil when it binds none: a blank import, a dot import, or a spec info does not
// resolve.
func ImportName(info *types.Info, s *ast.ImportSpec) *types.PkgName {
	var obj types.Object
	if s.Name != nil {
		obj = info.Defs[s.Name]
	} else {
		obj = info.Implicits[s]
	}
	pn, _ := obj.(*types.PkgName)
	if pn == nil || pn.Name() == "_" || pn.Name() == "." {
		return nil
	}
	return pn
}

// Renamed reports whether the name pn binds differs from the imported
// package's own name (D207): a default name and an alias equal to the
// package's name are not renames.
func Renamed(pn *types.PkgName) bool {
	return pn.Name() != pn.Imported().Name()
}
