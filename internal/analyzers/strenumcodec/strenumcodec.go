package strenumcodec

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports custom JSON codecs and an unpaired MarshalText declared on
// string enums.
var Analyzer = &analysis.Analyzer{
	Name: "strenumcodec",
	Doc: `reports a string enum that declares MarshalJSON, UnmarshalJSON or a MarshalText without UnmarshalText

(go-standards §4.3)`,
	URL: rulesurl.TR("strenumcodec"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	files := scope.Files(pass, false)
	enums := stringEnums(pass, files)
	for _, f := range files {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Recv == nil {
				continue
			}
			tn := receiverType(pass, fd)
			if tn == nil || !enums[tn] {
				continue
			}
			switch fd.Name.Name {
			case "MarshalJSON":
				pass.Reportf(fd.Name.Pos(), "string enum %s declares MarshalJSON; a string enum already marshals as its value, so delete it (go-standards §4.3)", tn.Name())
			case "MarshalText":
				// encoding's interfaces come in pairs, and flag.TextVar takes a TextMarshaler default.
				if obj, _, _ := types.LookupFieldOrMethod(types.NewPointer(tn.Type()), false, nil, "UnmarshalText"); obj == nil || scope.IsTestFilename(pass.Fset.Position(obj.Pos()).Filename) {
					pass.Reportf(fd.Name.Pos(), "string enum %s declares MarshalText without UnmarshalText; a string enum already marshals as its value, so add MarshalText only beside an UnmarshalText, to pair with it for flag.TextVar (go-standards §4.3)", tn.Name())
				}
			case "UnmarshalJSON":
				pass.Reportf(fd.Name.Pos(), "string enum %s declares UnmarshalJSON; validate in UnmarshalText, which encoding/json, viper's TextUnmarshallerHookFunc and flag.TextVar all call (go-standards §4.3)", tn.Name())
			}
		}
	}
	return nil, nil
}

// stringEnums returns the package-local named string types with at least two
// package-level constants in files. A type named Secret is never one,
// whatever its constants: its MarshalJSON and MarshalText redact the value
// (go-standards §15.2, design D92).
func stringEnums(pass *analysis.Pass, files []*ast.File) map[*types.TypeName]bool {
	counts := map[*types.TypeName]int{}
	for _, f := range files {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for _, name := range vs.Names {
					if tn := localStringType(pass, name); tn != nil {
						counts[tn]++
					}
				}
			}
		}
	}
	enums := map[*types.TypeName]bool{}
	for tn, n := range counts {
		if n >= 2 && tn.Name() != typeident.SecretName {
			enums[tn] = true
		}
	}
	return enums
}

// localStringType returns the type name of the constant declared by name
// when its type is a named string type declared in the package under
// analysis.
func localStringType(pass *analysis.Pass, name *ast.Ident) *types.TypeName {
	c, ok := pass.TypesInfo.Defs[name].(*types.Const)
	if !ok {
		return nil
	}
	named, ok := types.Unalias(c.Type()).(*types.Named)
	if !ok || named.Obj().Pkg() != pass.Pkg {
		return nil
	}
	basic, ok := named.Underlying().(*types.Basic)
	if !ok || basic.Info()&types.IsString == 0 {
		return nil
	}
	return named.Obj()
}

// receiverType returns the named type a method is declared on, looking
// through a pointer receiver.
func receiverType(pass *analysis.Pass, fd *ast.FuncDecl) *types.TypeName {
	fn, ok := pass.TypesInfo.Defs[fd.Name].(*types.Func)
	if !ok {
		return nil
	}
	recv := fn.Signature().Recv()
	if recv == nil {
		return nil
	}
	named, _ := typeident.ReceiverBase(recv.Type())
	if named == nil {
		return nil
	}
	return named.Obj()
}
