package cmdlayout

import (
	"slices"
	"testing"

	"github.com/jacaudi/tricorder/internal/modcheck"
	"github.com/jacaudi/tricorder/internal/modcheck/modchecktest"
)

// TestReportsAMainPackageOutsideCmd lists every finding of the fixture module.
// Not reported: cmd/good, docs/snippets/cmd/server (any directory whose parent
// is cmd), tools/gen, internal/helper and examples/demo (not released
// binaries), lib (not package main), and cmd/ign (a //tricorder:ignore
// directive).
func TestReportsAMainPackageOutsideCmd(t *testing.T) {
	const (
		notInCmd = " is not at cmd/<binary>/; move it to cmd/<binary>/main.go (go-standards §2, §6)"
		noMainGo = " has no main.go that declares func main; declare func main in main.go (go-standards §6)"
	)
	want := []string{
		"bin/tool/main.go:1:1: main package example.com/app/bin/tool" + notInCmd,
		"cmd/deep/x/main.go:1:1: main package example.com/app/cmd/deep/x" + notInCmd,
		"cmd/nomain/main.go:1:1: main package example.com/app/cmd/nomain" + noMainGo,
		"cmd/runfile/doc.go:2:1: main package example.com/app/cmd/runfile" + noMainGo,
		"main.go:1:1: main package example.com/app" + notInCmd,
	}
	m, findings := modchecktest.Report(t, "module", []modcheck.Rule{New()})
	var got []string
	for _, f := range findings {
		if f.Rule != "cmdlayout" || len(f.Related) != 0 {
			t.Errorf("finding %+v: want rule cmdlayout and no related location", f)
		}
		got = append(got, modchecktest.At(t, m, f.Pos)+": "+f.Message)
	}
	if !slices.Equal(got, want) {
		t.Errorf("findings:\n%q\nwant:\n%q", got, want)
	}
}
