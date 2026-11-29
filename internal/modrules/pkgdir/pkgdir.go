package pkgdir

import (
	"slices"
	"strings"

	"github.com/jacaudi/tricorder/internal/modcheck"
)

// New returns the pkgdir rule.
func New() modcheck.Rule {
	return modcheck.Rule{
		Name: "pkgdir",
		Doc: `reports a package whose path in the module has a generic pkg element

Personal Go standards §2: "Library code lives in named domain packages (core/,
sdk/, engine/), not a generic pkg/. Name the package after what it does." The
revive package-naming rule only forbids a package named pkg in a directory
with another name.

Reported once per package, at the package clause of its doc.go (else of its
first non-generated file), when a path element below the module path is pkg,
at any depth: internal/pkg/ counts too. The module path's own elements do not.

Known false positives: §2 allows a justified variation. Suppress with
//tricorder:ignore pkgdir // <why>.`,
		Run: run,
	}
}

func run(m *modcheck.Module) []modcheck.Finding {
	var findings []modcheck.Finding
	for p := range m.Plain() {
		rel := m.RelPath(p.PkgPath)
		if !slices.Contains(strings.Split(rel, "/"), "pkg") {
			continue
		}
		if pos, ok := m.Clause(p); ok {
			findings = append(findings, modcheck.Finding{
				Pos:     pos,
				Message: "package path " + rel + " has a generic pkg element; name the directory after what its package does (go-standards §2)",
			})
		}
	}
	return findings
}
