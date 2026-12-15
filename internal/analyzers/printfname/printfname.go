package printfname

import (
	"errors"
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/printf"

	"github.com/jacaudi/tricorder/internal/ifaceident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a printf or errorf wrapper whose name does not end in f.
var Analyzer = &analysis.Analyzer{
	Name: "printfname",
	Doc: `reports a printf wrapper whose name does not end in f

A function or method declaration, or a method of a named interface type
declaration, that printf's analyzer classifies as a printf or errorf wrapper
(printf.Result.Kind; print wrappers have no format and are not reported) and
whose name does not end in f → one diagnostic at the name. The classification is
printf's, so wrappers with results and wrappers whose format parameter is not
named format are found, as are wrappers of wrappers. Function literals assigned
to variables are not declarations and are not checked. Test files are checked;
generated files are not.

A method whose name and signature something else fixes is skipped
(ifaceident.Fixed): an interface declared in an imported package, for a
concrete method an interface declared in the package, so the violation is
reported once, at the interface (D213), and a method of the same name and
signature promoted from an embedded field, which the method overrides. printf
classifies an interface's method only in a go1.26 file and only when the package
assigns an implementer to the interface, so a method of a named interface is
also reported when a concrete method of the package that the interface fixes
(ifaceident.LocalMethods) is a wrapper; each interface method is reported once,
a method an interface embeds where it is declared. A function or method is also
skipped when the advised name (its own followed by f, or for a trailing F the
name with a lower-case f) is already declared, so following the advice never
fails to compile: as objident.Collides finds it for a function (in the package,
a file's imports or a nested scope), or as a field or method, promoted ones
included, of the receiver type for a method (D135).

Known false positive (D153): a function whose name is chosen to match something
outside the package, such as a plugin's exported symbol; suppress with
//nolint:tricorder // printfname: <why>.

(Uber: naming printf style functions)`,
	URL:      rulesurl.TR("printfname"),
	Requires: []*analysis.Analyzer{printf.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	res, ok := pass.ResultOf[printf.Analyzer].(*printf.Result)
	if !ok {
		return nil, errors.New("printf analyzer result missing")
	}
	files := scope.Files(pass, true)
	implemented := implementedBy(pass, res, files)
	for _, f := range files {
		for name := range ifaceident.Declared(f) {
			fn, ok := pass.TypesInfo.Defs[name].(*types.Func)
			if !ok || name.Name == "_" || strings.HasSuffix(name.Name, "f") || !wrapper(res, fn) && !implemented[fn] {
				continue
			}
			if ifaceident.Fixed(pass.Pkg, fn) || taken(pass.Pkg, fn) {
				continue
			}
			pass.Reportf(name.Pos(), "%s is a printf wrapper; end its name with f (Uber: naming printf style functions)", name.Name)
		}
	}
	return nil, nil
}

// wrapper reports whether printf classifies fn as a printf or errorf wrapper.
// A print wrapper has no format, so its name has no f to end in.
func wrapper(res *printf.Result, fn *types.Func) bool {
	kind := res.Kind(fn)
	return kind == printf.KindPrintf || kind == printf.KindErrorf
}

// taken reports whether fn's advised name, its own followed by f, is already
// declared where fn is: for a function, as objident.Collides finds it (in the
// package, a file's imports or a nested scope), or, for a method, as a field or
// method of the receiver type, promoted ones included. A trailing F counts as
// the f, so LogF is also checked against Logf.
func taken(pkg *types.Package, fn *types.Func) bool {
	names := []string{fn.Name() + "f"}
	if stem, ok := strings.CutSuffix(fn.Name(), "F"); ok {
		names = append(names, stem+"f")
	}
	for _, name := range names {
		if recv := fn.Signature().Recv(); recv != nil {
			if obj, _, _ := types.LookupFieldOrMethod(recv.Type(), true, pkg, name); obj != nil {
				return true
			}
		} else if objident.Collides(pkg, fn, name) {
			return true
		}
	}
	return false
}

// implementedBy returns the methods of the package's named interfaces that a
// wrapper declared in files, a method the interface fixes, implements.
// printf classifies an interface's method only in a go1.26 file and only when
// the package assigns an implementer to the interface; a concrete wrapper that
// an interface fixes is skipped by run, so without this the violation would be
// reported nowhere.
func implementedBy(pass *analysis.Pass, res *printf.Result, files []*ast.File) map[*types.Func]bool {
	implemented := map[*types.Func]bool{}
	for _, f := range files {
		for name := range ifaceident.Declared(f) {
			fn, ok := pass.TypesInfo.Defs[name].(*types.Func)
			if !ok || !wrapper(res, fn) {
				continue
			}
			for m := range ifaceident.LocalMethods(pass.Pkg, fn) {
				implemented[m] = true
			}
		}
	}
	return implemented
}
