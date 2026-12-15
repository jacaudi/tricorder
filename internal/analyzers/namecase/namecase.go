package namecase

import (
	"go/ast"
	"go/types"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/ifaceident"
	"github.com/jacaudi/tricorder/internal/nameident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a k-prefixed constant name and a misspelt DDoS, gRPC or iOS.
var Analyzer = &analysis.Analyzer{
	Name: "namecase",
	Doc: `reports a k-prefixed constant name and a DDoS, gRPC or iOS initialism in the wrong case

Every identifier a declaration introduces is checked, exported or not: constants,
variables, functions, methods, types, type parameters, struct fields, interface
methods, parameters, results, receivers, locals, range variables, a type switch's
variable and labels. Embedded fields take their name from the type, import
names are not renamed here, and a method that satisfies an imported interface
(ifaceident.Foreign) is skipped, since its name is fixed there. Test files are
checked; generated files are not.

A constant named k or K, an upper-case letter, then a lower-case letter
(kMaxSize, KMaxUsersPergroup) has a k prefix → one diagnostic at the name. KB,
K8s and Kind are not reported.

A name with a word run (nameident.Words, so DDoS is D, Do, S) that spells ddos in
any case but DDoS, and is not ddos as the first word of an unexported name, is
reported with the first such run, written as DDoS (ddos at the start of an
unexported name). A name that is unexported and starts with grpc or ios followed
by an upper-case letter or nothing (grpcServer, iosVersion) is reported, written
gRPC or iOS. The diagnostic names the misspelt word as written and the whole name
corrected, and a name can carry both. Exported gRPC and iOS forms (GrpcServer,
IosVersion) are revive var-naming's, whose initialisms include DB, IOS and GRPC.

Known false positive (D153): a kilo unit constant such as KHz or KBps; suppress
with //nolint:tricorder // namecase: <why>.

(Google style: constant names; Google style: initialisms)`,
	URL: rulesurl.TR("namecase"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.Ident:
				if obj := pass.TypesInfo.Defs[n]; declared(pass.Pkg, obj) {
					_, isConst := obj.(*types.Const)
					check(pass, n, isConst)
				}
			case *ast.TypeSwitchStmt:
				// go/types records the symbolic variable of a type switch only
				// per clause, never in Defs.
				if as, ok := n.Assign.(*ast.AssignStmt); ok {
					if id, ok := as.Lhs[0].(*ast.Ident); ok {
						check(pass, id, false)
					}
				}
			}
			return true
		})
	}
	return nil, nil
}

// declared reports whether obj is a name its author chose: not a package
// name, which the import rules judge, not an embedded field, which takes the
// name of its type, and not a method an imported interface fixes.
func declared(pkg *types.Package, obj types.Object) bool {
	switch obj := obj.(type) {
	case nil, *types.PkgName:
		return false
	case *types.Var:
		return !obj.Embedded()
	case *types.Func:
		return !ifaceident.Foreign(pkg, obj)
	}
	return true
}

// check reports id's name for each clause it breaks.
func check(pass *analysis.Pass, id *ast.Ident, isConst bool) {
	name := id.Name
	if isConst && hasKPrefix(name) {
		pass.Reportf(id.Pos(), "constant %s has a k prefix; use MixedCaps without it (Google style: constant names)", name)
	}
	if spelled, fixed, ok := misspeltDDoS(name); ok {
		pass.Reportf(id.Pos(), "%s spells %s; write %s (Google style: initialisms)", name, spelled, fixed)
	}
	if spelled, fixed, ok := misspeltUnexported(name); ok {
		pass.Reportf(id.Pos(), "%s spells %s; write %s (Google style: initialisms)", name, spelled, fixed)
	}
}

// hasKPrefix reports whether name is k or K, an upper-case letter, then a
// lower-case letter.
func hasKPrefix(name string) bool {
	r := []rune(name)
	return len(r) >= 3 && (r[0] == 'k' || r[0] == 'K') && unicode.IsUpper(r[1]) && unicode.IsLower(r[2])
}

// misspeltDDoS finds the first run of name's words that spells ddos in any
// case but the right one: DDoS, or ddos as the first word of an unexported
// name. It returns the run as written and name with that run corrected.
func misspeltDDoS(name string) (spelled, fixed string, ok bool) {
	const ddos = "ddos"
	words := nameident.Words(name)
	// Words drops underscores, so locate each word in name.
	starts := make([]int, len(words))
	pos := 0
	for i, w := range words {
		pos += strings.Index(name[pos:], w)
		starts[i] = pos
		pos += len(w)
	}
	for i := range words {
		// ddos is right as the first word of an unexported name; DDoS anywhere.
		want := "DDoS"
		if i == 0 && !ast.IsExported(name) {
			want = ddos
		}
		for j := i; j < len(words); j++ {
			run := strings.Join(words[i:j+1], "")
			if !strings.EqualFold(run, ddos) || run == "DDoS" || run == want {
				continue
			}
			start, end := starts[i], starts[j]+len(words[j])
			return name[start:end], name[:start] + want + name[end:], true
		}
	}
	return "", "", false
}

// misspeltUnexported reports an unexported name that starts with grpc or ios
// followed by an upper-case letter or the end, with the name corrected.
func misspeltUnexported(name string) (spelled, fixed string, ok bool) {
	for _, p := range [...]struct{ lower, want string }{{"grpc", "gRPC"}, {"ios", "iOS"}} {
		rest, found := strings.CutPrefix(name, p.lower)
		if !found {
			continue
		}
		if r, _ := utf8.DecodeRuneInString(rest); rest == "" || unicode.IsUpper(r) {
			return p.lower, p.want + rest, true
		}
	}
	return "", "", false
}
