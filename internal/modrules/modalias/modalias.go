package modalias

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"maps"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"

	"github.com/jacaudi/tricorder/internal/analyzers/importalias"
	"github.com/jacaudi/tricorder/internal/modcheck"
	"github.com/jacaudi/tricorder/internal/objident"
)

// New returns the modalias rule.
func New() modcheck.Rule {
	return modcheck.Rule{
		Name: "modalias",
		Doc: `reports an import path that different packages of the module rename differently

Google style (import renaming): "Try to be consistent by always using the same
local name for the same imported package." The tricorder importalias analyzer
checks that within one package; this rule checks it across the module.

Reported at each import spec: when the renames of one import path that remain
use two or more different aliases, every remaining spec of that path is
reported, naming the other aliases (sorted), and each other remaining spec is a
related location, so the message does not grow with the module. A rename is an
import whose local name differs from the imported package's own name (D207); a
default name, an alias equal to the package's name, _ and . are not renames.
Files are every non-generated file of the module, test files and external test
packages included. A spec that importalias reports is removed first: the
analyzer is run over the module's packages, and the specs it reports (an
inconsistency inside one package, an unneeded rename, a missing pkg suffix) are
left out of the comparison.

Not reported: default names; generated files; specs importalias reports; an
import path renamed one way everywhere (one alias, however many packages).

Known false positives: a file where the other alias is already taken, by
another import or a declaration, so "use one name" cannot be followed there.
Suppress with //tricorder:ignore modalias // <why>.

Known misses: specs importalias reports are removed from its raw output, so in
a repo that disables importalias in the plugin, or suppresses it on a line,
those specs are reported by neither rule. The removal is the union over a
package and its test variant: a rename that only the plain package judges
unneeded (the one declaration that justifies it is in a _test.go file) is
removed too, though golangci-lint, which keeps only the test variant, does not
report it, so a disagreement with another package's alias can go unreported.`,
		Run: run,
	}
}

// spec is one renamed import spec the rule compares.
type spec struct {
	pos   token.Position // as printed
	alias string
}

func run(m *modcheck.Module) []modcheck.Finding {
	var findings []modcheck.Finding
	byPath := renamedSpecs(m)
	for _, path := range slices.Sorted(maps.Keys(byPath)) {
		specs := byPath[path]
		distinct := map[string]bool{}
		for _, s := range specs {
			distinct[s.alias] = true
		}
		if len(distinct) < 2 {
			continue
		}
		slices.SortFunc(specs, func(a, b spec) int {
			return cmp.Or(
				cmp.Compare(a.pos.Filename, b.pos.Filename),
				cmp.Compare(a.pos.Line, b.pos.Line),
				cmp.Compare(a.pos.Column, b.pos.Column),
			)
		})
		for i, s := range specs {
			var others []string
			var related []modcheck.Related
			for j, o := range specs {
				if i == j {
					continue
				}
				related = append(related, modcheck.Related{Pos: o.pos, Message: "imported as " + o.alias})
				if o.alias != s.alias {
					others = append(others, o.alias)
				}
			}
			slices.Sort(others)
			others = slices.Compact(others)
			findings = append(findings, modcheck.Finding{
				Pos: s.pos,
				Message: fmt.Sprintf("%q is imported as %s here and as %s elsewhere in the module; "+
					"use one name (Google style: import renaming)", path, s.alias, joinAliases(others)),
				Related: related,
			})
		}
	}
	return findings
}

// renamedSpecs returns the renamed import specs of the module's non-generated
// files by import path, each spec once however many variants type-check it,
// without the specs importalias reports (D243).
func renamedSpecs(m *modcheck.Module) map[string][]spec {
	drop := reportedByImportalias(m)
	byPath := map[string][]spec{}
	seen := map[string]bool{}
	for _, pkg := range m.Pkgs {
		for _, f := range pkg.Syntax {
			if ast.IsGenerated(f) {
				continue
			}
			for _, s := range f.Imports {
				pn := objident.ImportName(pkg.TypesInfo, s)
				if pn == nil || !objident.Renamed(pn) {
					continue
				}
				// One spec is one position, however many variants type-check it.
				key := m.Key(s.Pos())
				if seen[key] || drop[key] {
					continue
				}
				seen[key] = true
				path := pn.Imported().Path()
				byPath[path] = append(byPath[path], spec{m.Fset.Position(s.Pos()), pn.Name()})
			}
		}
	}
	return byPath
}

// joinAliases joins sorted aliases the way the message reads: "a", "a and b",
// "a, b and c".
func joinAliases(a []string) string {
	last := len(a) - 1
	if last == 0 {
		return a[0]
	}
	return strings.Join(a[:last], ", ") + " and " + a[last]
}

// reportedByImportalias returns the declaration keys of the import specs the
// importalias analyzer reports over the module's packages (D243). A spec seen
// in a package and in its test variant has one key.
func reportedByImportalias(m *modcheck.Module) map[string]bool {
	graph, err := checker.Analyze([]*analysis.Analyzer{importalias.Analyzer}, m.Pkgs, nil)
	if err != nil {
		// Analyze fails only when analysis.Validate rejects the analyzers, and
		// importalias.Analyzer is valid (no Requires, no facts): this cannot happen,
		// and dropping it would hide a broken invariant.
		panic(fmt.Sprintf("modalias: running importalias after a successful load (D243): %v", err)) //nolint:tricorder // libpanic: invariant, see the comment above
	}
	drop := map[string]bool{}
	for _, act := range graph.Roots {
		if act.Err != nil {
			// importalias's run always returns a nil error, and Load type-checked every
			// package, so no action fails either.
			panic(fmt.Sprintf("modalias: importalias failed on %s after a successful load (D243): %v", act.Package, act.Err)) //nolint:tricorder // libpanic: invariant, importalias returns a nil error
		}
		for _, d := range act.Diagnostics {
			drop[m.Key(d.Pos)] = true
		}
	}
	return drop
}
