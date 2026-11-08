package printfname

import (
	"errors"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/printf"

	"github.com/jacaudi/tricorder/internal/ifaceident"
	"github.com/jacaudi/tricorder/internal/objident"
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
signature promoted from an embedded field, which the method overrides. A
function or method is also skipped when the advised name (its own followed by
f) is already declared, so following the advice never fails to compile: in the
package scope or as a file's import for a function, or as a field or method,
promoted ones included, of the receiver type for a method (D135).

Known false positive (D153): a function whose name is chosen to match something
outside the package, such as a plugin's exported symbol; suppress with
//nolint:tricorder // printfname: <why>.

(Uber: naming printf style functions)`,
	URL:      "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-printfname",
	Requires: []*analysis.Analyzer{printf.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	res, ok := pass.ResultOf[printf.Analyzer].(*printf.Result)
	if !ok {
		return nil, errors.New("printf analyzer result missing")
	}
	for _, f := range scope.Files(pass, true) {
		for name := range ifaceident.Declared(f) {
			fn, ok := pass.TypesInfo.Defs[name].(*types.Func)
			if !ok || strings.HasSuffix(name.Name, "f") {
				continue
			}
			if kind := res.Kind(fn); kind != printf.KindPrintf && kind != printf.KindErrorf {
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

// taken reports whether fn's advised name, its own followed by f, is already
// declared where fn is: for a function, as objident.Collides finds it (in the
// package, a file's imports or a nested scope), or, for a method, as a field or
// method of the receiver type, promoted ones included.
func taken(pkg *types.Package, fn *types.Func) bool {
	name := fn.Name() + "f"
	if recv := fn.Signature().Recv(); recv != nil {
		obj, _, _ := types.LookupFieldOrMethod(recv.Type(), true, pkg, name)
		return obj != nil
	}
	return objident.Collides(pkg, fn, name)
}
