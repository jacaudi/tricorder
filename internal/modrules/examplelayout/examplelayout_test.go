package examplelayout

import (
	"slices"
	"testing"

	"github.com/jacaudi/tricorder/internal/modcheck"
	"github.com/jacaudi/tricorder/internal/modcheck/modchecktest"
)

// TestReportsAnExampleOutOfLayout lists every finding of the fixture module.
// examples/nested has a type error that no load sees, because its go.mod makes
// it a module of its own. Not reported: examples/good (package main with a
// README), examples/good/inner (below an example), examples/data (no Go
// package), the package in examples/ itself, examples/nested/inner/go.mod
// (inside the reported nested module), a go.mod under testdata/ or a
// directory starting with . or _ (the go command ignores them), and
// examples/ign (a //tricorder:ignore directive). examples/lowerreadme has a
// readme.md, which is not README.md even on a case-insensitive file system.
func TestReportsAnExampleOutOfLayout(t *testing.T) {
	const (
		nested   = " makes a nested module, which go build, go test and go vet ./... skip; delete it to keep the example in the main module (go-standards §2, §11.4)"
		notMain  = " is not package main; an example is a runnable program (go-standards §2, §11.4)"
		noReadme = " has no README.md; add a short one saying what it demonstrates (go-standards §11.4)"
	)
	want := []string{
		"examples/both/doc.go:2:1: example examples/both" + noReadme,
		"examples/both/doc.go:2:1: example examples/both" + notMain,
		"examples/good/sub/go.mod:1:1: examples/good/sub/go.mod" + nested,
		"examples/lib/doc.go:2:1: example examples/lib" + notMain,
		"examples/lowerreadme/main.go:1:1: example examples/lowerreadme" + noReadme,
		"examples/nested/go.mod:1:1: examples/nested/go.mod" + nested,
		"examples/noreadme/main.go:1:1: example examples/noreadme" + noReadme,
	}
	m, findings := modchecktest.Report(t, "module", []modcheck.Rule{New()})
	var got []string
	for _, f := range findings {
		if f.Rule != "examplelayout" || len(f.Related) != 0 {
			t.Errorf("finding %+v: want rule examplelayout and no related location", f)
		}
		got = append(got, modchecktest.At(t, m, f.Pos)+": "+f.Message)
	}
	if !slices.Equal(got, want) {
		t.Errorf("findings:\n%q\nwant:\n%q", got, want)
	}
}

// A go.mod in examples/ itself makes every example part of a nested module.
func TestReportsAGoModInExamples(t *testing.T) {
	m, findings := modchecktest.Report(t, "rootmod", []modcheck.Rule{New()})
	var got []string
	for _, f := range findings {
		got = append(got, modchecktest.At(t, m, f.Pos)+": "+f.Message)
	}
	want := []string{"examples/go.mod:1:1: examples/go.mod makes a nested module, which go build, go test and go vet ./... skip; " +
		"delete it to keep the example in the main module (go-standards §2, §11.4)"}
	if !slices.Equal(got, want) {
		t.Errorf("findings:\n%q\nwant:\n%q", got, want)
	}
}
