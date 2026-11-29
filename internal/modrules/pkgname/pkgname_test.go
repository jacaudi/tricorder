package pkgname

import (
	"slices"
	"testing"

	"github.com/jacaudi/tricorder/internal/modcheck"
	"github.com/jacaudi/tricorder/internal/modcheck/modchecktest"
)

// TestReportsAPackageItsImportersShadow checks the fixture module's one
// finding, with every declaration as a related location: a local, a parameter,
// a result, a range variable, a type-switch guard (once, however many
// clauses) and a local in the external test package. Not reported: user (only
// a field and a method carry its name), count's own parameter (count does not
// import itself), other's locals (other imports neither), tool (package main,
// though its external test package imports it and declares main), and ign (a
// //tricorder:ignore directive).
func TestReportsAPackageItsImportersShadow(t *testing.T) {
	want := []string{
		"count/doc.go:2:1: package count has the name its importers give variables (6 declarations); " +
			"rename it so that its clients can keep the name (Google style: package names, shadowing)",
		"\ta/a.go:20:2: variable count",
		"\ta/a.go:25:12: variable count",
		"\ta/a.go:28:16: variable count",
		"\ta/a.go:32:6: variable count",
		"\ta/a.go:39:9: variable count",
		"\tcount/count_test.go:11:2: variable count",
		"tally/doc.go:2:1: package tally has the name its importers give variables (1 declaration); " +
			"rename it so that its clients can keep the name (Google style: package names, shadowing)",
		"\tb/b.go:19:2: variable tally",
	}
	m, findings := modchecktest.Report(t, "module", []modcheck.Rule{New()})
	var got []string
	for _, f := range findings {
		if f.Rule != "pkgname" {
			t.Errorf("finding %+v: want rule pkgname", f)
		}
		got = append(got, modchecktest.At(t, m, f.Pos)+": "+f.Message)
		for _, r := range f.Related {
			got = append(got, "\t"+modchecktest.At(t, m, r.Pos)+": "+r.Message)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("findings:\n%q\nwant:\n%q", got, want)
	}
}
