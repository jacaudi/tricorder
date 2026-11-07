package timeunit

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports an integer or float with no unit in its name that holds a
// duration or a Unix time.
var Analyzer = &analysis.Analyzer{
	Name: "timeunit",
	Doc: `reports an integer or float with no unit in its name that is scaled into a time.Duration or passed to time.Unix

Integer or float field, parameter, variable or named constant (not
time.Duration) whose name's last camel-case word is not a unit of time (ms,
Sec, minutes …; a run of capitals is one word, as in timeoutMS, or the part
after its last underscore, as in TIMEOUT_MS), converted with time.Duration(x)
and scaled by a constant (time.Duration(x) * time.Second, time.Duration(x *
c); period message) or passed first to time.Unix, time.UnixMilli or
time.UnixMicro (instant message, naming the Sec, Ms or Us suffix) →
time.Duration or time.Time, or the unit in the name at an external boundary.
Reported once at the declaration when it is in the package; a field or
package-level variable of another package of the same module is reported once
per package at its first conversion, naming the declaration; constants of
other packages, declarations of other modules, and every other package when
the module path is unknown are skipped. Constants of a const block that uses
iota, loop variables and variables assigned from a time.Time's Unix* methods
(revive epoch-naming) are skipped; _test.go files included. Known false
positives (D153): a wire or SQL field whose name is fixed elsewhere; a count
used as a scale (time.Duration(attempt) * time.Second); a field of a defined
type whose name carries the unit (type Seconds int), since only the
declaration's own name is checked; a field declared in a generated file of
another package; suppress with //nolint:tricorder // timeunit: <why>, for
another package's declaration at each converting package's conversion

(Uber: use time to handle time)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-timeunit",
	Run: run,
}

type checker struct {
	pass *analysis.Pass
	skip map[types.Object]bool // declarations left alone even when they flow
	seen map[types.Object]bool // declarations whose first flow has been met
}

func run(pass *analysis.Pass) (any, error) {
	c := &checker{pass: pass, skip: skipped(pass), seen: map[types.Object]bool{}}
	info := pass.TypesInfo
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.BinaryExpr: // time.Duration(x) * c, either way round
				if n.Op == token.MUL {
					c.scaled(n.X, n.Y)
					c.scaled(n.Y, n.X)
				}
			case *ast.CallExpr:
				if arg, ok := duration(info, n); ok { // time.Duration(x * c), either way round
					if m, ok := strip(info, arg).(*ast.BinaryExpr); ok && m.Op == token.MUL {
						c.scaledBy(m.X, m.Y, n)
						c.scaledBy(m.Y, m.X, n)
					}
				} else if unit := instant(info, n); unit != "" && len(n.Args) > 0 {
					c.flow(n.Args[0], n, unit)
				}
			}
			return true
		})
	}
	return nil, nil
}

// scaled records the flow of x's operand into a period when x is a
// time.Duration conversion and by is a constant.
func (c *checker) scaled(x, by ast.Expr) {
	if conv, ok := ast.Unparen(x).(*ast.CallExpr); ok {
		if arg, ok := duration(c.pass.TypesInfo, conv); ok {
			c.scaledBy(arg, by, conv)
		}
	}
}

// scaledBy records the flow of x into conv, a period, when by is a constant.
func (c *checker) scaledBy(x, by ast.Expr, conv *ast.CallExpr) {
	if c.pass.TypesInfo.Types[by].Value != nil {
		c.flow(x, conv, "")
	}
}

// flow reports the declaration e names, through parentheses and numeric
// conversions, the first time it flows into conv: unit is "" for a period,
// or the suffix an instant's name would take (Sec, Ms or Us). A declaration
// in this package is reported where it is declared; a field or package-level
// variable of another package of this module, at conv.
func (c *checker) flow(e ast.Expr, conv *ast.CallExpr, unit string) {
	obj := object(c.pass.TypesInfo, e)
	if obj == nil || c.seen[obj] || c.skip[obj] || hasUnit(obj.Name()) {
		return
	}
	t := types.Default(obj.Type())
	b, ok := t.Underlying().(*types.Basic)
	if !ok || b.Info()&(types.IsInteger|types.IsFloat) == 0 || typeident.Is(t, "time", "Duration") {
		return
	}
	c.seen[obj] = true
	typ := types.TypeString(t, types.RelativeTo(c.pass.Pkg))
	if obj.Pkg() == c.pass.Pkg {
		c.pass.Reportf(obj.Pos(), "%s", message(obj.Name(), obj.Name(), typ, unit))
		return
	}
	// A constant of another package may belong to an iota block, which only
	// that package's syntax shows, so it is skipped.
	if v, ok := obj.(*types.Var); ok && c.sameModule(v.Pkg()) {
		c.pass.Reportf(conv.Pos(), "%s", message(c.declared(v), v.Name(), typ, unit))
	}
}

// message is the report for a declaration printed as name, whose bare name
// is short, of type typ, flowing into a period (unit "") or an instant.
func message(name, short, typ, unit string) string {
	if unit == "" {
		return fmt.Sprintf("%s holds a duration as %s with no unit in its name; use time.Duration, or at an external boundary name the unit (%sMs, %sSec) (Uber: use time to handle time)", name, typ, short, short)
	}
	return fmt.Sprintf("%s holds a Unix time as %s with no unit in its name; use time.Time, or at an external boundary name the unit (%s%s) (Uber: use time to handle time)", name, typ, short, unit)
}

// sameModule reports whether pkg belongs to the pass's module. When the
// module or its path is unknown, as in GOPATH mode, no package does.
func (c *checker) sameModule(pkg *types.Package) bool {
	m := c.pass.Module
	if m == nil || m.Path == "" {
		return false
	}
	return pkg.Path() == m.Path || strings.HasPrefix(pkg.Path(), m.Path+"/")
}

// declared names v, a field or package-level variable of another package, as
// pkg.T.f, T the struct type that declares the field f, or as pkg.v, followed
// by the base name and line of the file that declares it.
func (c *checker) declared(v *types.Var) string {
	name := v.Pkg().Name() + "."
	if v.IsField() {
		if owner := owner(v); owner != "" {
			name += owner + "."
		}
	}
	p := c.pass.Fset.Position(v.Pos())
	return fmt.Sprintf("%s%s (declared in %s:%d)", name, v.Name(), filepath.Base(p.Filename), p.Line)
}

// owner returns the name of the package-level struct type that declares the
// field v, or "" for a field of an unnamed struct.
func owner(v *types.Var) string {
	sc := v.Pkg().Scope()
	for _, name := range sc.Names() {
		tn, ok := sc.Lookup(name).(*types.TypeName)
		if !ok || tn.IsAlias() {
			continue
		}
		if st, ok := tn.Type().Underlying().(*types.Struct); ok {
			for f := range st.Fields() {
				if f == v {
					return name
				}
			}
		}
	}
	return ""
}

// object returns the variable, field or named constant that e names, through
// parentheses and numeric conversions, as an identifier or a selector. A
// field of an instantiated generic struct is returned as its origin, so a
// field whose type is a type parameter is no integer.
func object(info *types.Info, e ast.Expr) types.Object {
	var id *ast.Ident
	switch e := strip(info, e).(type) {
	case *ast.Ident:
		id = e
	case *ast.SelectorExpr:
		id = e.Sel
	default:
		return nil
	}
	switch obj := info.Uses[id].(type) {
	case *types.Var:
		return obj.Origin()
	case *types.Const:
		return obj
	}
	return nil
}

// strip returns e without its parentheses and its conversions to integer or
// float types (int64(n)): the converted value is what flows.
func strip(info *types.Info, e ast.Expr) ast.Expr {
	for {
		e = ast.Unparen(e)
		call, ok := e.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 || !info.Types[call.Fun].IsType() {
			return e
		}
		b, ok := info.Types[call.Fun].Type.Underlying().(*types.Basic)
		if !ok || b.Info()&(types.IsInteger|types.IsFloat) == 0 {
			return e
		}
		e = call.Args[0]
	}
}

// duration returns the operand of call when call converts it to
// time.Duration.
func duration(info *types.Info, call *ast.CallExpr) (ast.Expr, bool) {
	tv := info.Types[call.Fun]
	if len(call.Args) != 1 || !tv.IsType() || !typeident.Is(tv.Type, "time", "Duration") {
		return nil, false
	}
	return call.Args[0], true
}

// instant returns the suffix that names the unit of call's first argument
// when call is time.Unix (Sec), time.UnixMilli (Ms) or time.UnixMicro (Us),
// and "" otherwise.
func instant(info *types.Info, call *ast.CallExpr) string {
	switch objident.PkgFunc(info, call, "time") {
	case "Unix":
		return "Sec"
	case "UnixMilli":
		return "Ms"
	case "UnixMicro":
		return "Us"
	}
	return ""
}

// skipped returns the declarations left alone even when they flow: the
// constants of a const block that uses iota, the variables a for or range
// statement declares, and the variables assigned from a time.Time's Unix,
// UnixMilli, UnixMicro or UnixNano, which revive epoch-naming reports. Every
// file counts, generated ones included.
func skipped(pass *analysis.Pass) map[types.Object]bool {
	s := &skipper{info: pass.TypesInfo, skip: map[types.Object]bool{}}
	for _, f := range pass.Files {
		ast.Inspect(f, s.visit)
	}
	return s.skip
}

type skipper struct {
	info *types.Info
	skip map[types.Object]bool
}

func (s *skipper) visit(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.GenDecl:
		s.iotaBlock(n)
	case *ast.ValueSpec:
		for i, name := range n.Names {
			if len(n.Values) == len(n.Names) && epoch(s.info, n.Values[i]) {
				s.mark(name)
			}
		}
	case *ast.AssignStmt:
		for i, lhs := range n.Lhs {
			if len(n.Rhs) == len(n.Lhs) && epoch(s.info, n.Rhs[i]) {
				s.mark(lhs)
			}
		}
	case *ast.ForStmt:
		if init, ok := n.Init.(*ast.AssignStmt); ok && init.Tok == token.DEFINE {
			s.mark(init.Lhs...)
		}
	case *ast.RangeStmt:
		if n.Tok == token.DEFINE {
			s.mark(n.Key, n.Value)
		}
	}
	return true
}

// iotaBlock skips every constant of decl when it is a const block that uses
// iota.
func (s *skipper) iotaBlock(decl *ast.GenDecl) {
	if decl.Tok != token.CONST || !usesIota(s.info, decl) {
		return
	}
	for _, spec := range decl.Specs {
		if vs, ok := spec.(*ast.ValueSpec); ok {
			for _, name := range vs.Names {
				s.mark(name)
			}
		}
	}
}

// mark skips the objects of the identifiers among es; a field selector or a
// range's missing key or value is none.
func (s *skipper) mark(es ...ast.Expr) {
	for _, e := range es {
		if id, ok := e.(*ast.Ident); ok && s.info.ObjectOf(id) != nil {
			s.skip[s.info.ObjectOf(id)] = true
		}
	}
}

// usesIota reports whether the const declaration decl mentions iota.
func usesIota(info *types.Info, decl *ast.GenDecl) bool {
	found := false
	ast.Inspect(decl, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok && objident.Predeclared(info, e, "iota") {
			found = true
		}
		return !found
	})
	return found
}

// epoch reports whether e calls a time.Time's Unix, UnixMilli, UnixMicro or
// UnixNano method.
func epoch(info *types.Info, e ast.Expr) bool {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return false
	}
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok {
		return false
	}
	switch fn.FullName() {
	case "(time.Time).Unix", "(time.Time).UnixMilli", "(time.Time).UnixMicro", "(time.Time).UnixNano":
		return true
	}
	return false
}

// hasUnit reports whether name's last word, compared without case, names a
// unit of time.
func hasUnit(name string) bool {
	switch strings.ToLower(lastWord(name)) {
	case
		"ns", "nano", "nanos", "nanosecond", "nanoseconds", "nsec",
		"us", "micro", "micros", "microsecond", "microseconds", "usec",
		"ms", "msec", "milli", "millis", "millisecond", "milliseconds",
		"sec", "secs", "second", "seconds",
		"min", "mins", "minute", "minutes",
		"hour", "hours", "day", "days":
		return true
	}
	return false
}

// lastWord returns name's last camel-case word, after its last underscore: a
// trailing run of capitals (timeoutMS), or a trailing lowercase run with the
// capital before it (timeoutSec). A one-word name is its own last word.
func lastWord(name string) string {
	if i := strings.LastIndexByte(name, '_'); i >= 0 && i < len(name)-1 {
		name = name[i+1:]
	}
	rs := []rune(name)
	i := len(rs)
	for i > 0 && !unicode.IsUpper(rs[i-1]) {
		i--
	}
	switch {
	case i == len(rs): // a trailing run of capitals
		for i > 0 && unicode.IsUpper(rs[i-1]) {
			i--
		}
	case i > 0: // the capital that starts the lowercase run
		i--
	}
	return string(rs[i:])
}
