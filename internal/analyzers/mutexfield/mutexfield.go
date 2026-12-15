package mutexfield

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports a named *sync.Mutex or *sync.RWMutex struct field.
var Analyzer = &analysis.Analyzer{
	Name: "mutexfield",
	Doc: `reports a named struct field of type *sync.Mutex or *sync.RWMutex; use a value mutex

Named (not embedded) struct field of type *sync.Mutex or *sync.RWMutex → a
value sync.Mutex / sync.RWMutex. Known false positive (design §7.7): a lock
deliberately shared between structs; suppress with //nolint:tricorder //
mutexfield: <why>

(Uber: zero-value mutexes are valid)`,
	URL: rulesurl.TR("mutexfield"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			if st, ok := n.(*ast.StructType); ok {
				check(pass, st)
			}
			return true
		})
	}
	return nil, nil
}

// check reports each named field of st whose type is a pointer to
// sync.Mutex or sync.RWMutex. An embedded field has no names, so it is
// skipped.
func check(pass *analysis.Pass, st *ast.StructType) {
	for _, field := range st.Fields.List {
		name, ok := mutex(pass.TypesInfo.TypeOf(field.Type))
		if !ok {
			continue
		}
		for _, id := range field.Names {
			pass.Reportf(id.Pos(), "field %s is a *sync.%s; use a value (sync.%[2]s), whose zero value is ready, and pass the struct by pointer (Uber: zero-value mutexes are valid)", id.Name, name)
		}
	}
}

// mutex returns Mutex or RWMutex, and true, when t is *sync.Mutex or
// *sync.RWMutex, looking through aliases.
func mutex(t types.Type) (string, bool) {
	ptr, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return "", false
	}
	for _, name := range []string{"Mutex", "RWMutex"} {
		if typeident.Is(ptr.Elem(), "sync", name) {
			return name, true
		}
	}
	return "", false
}
