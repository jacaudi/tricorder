package pkgdir

import (
	"slices"
	"testing"

	"github.com/jacaudi/tricorder/internal/modcheck"
	"github.com/jacaudi/tricorder/internal/modcheck/modchecktest"
)

// TestReportsAPkgPathElement lists every finding of the fixture module, whose
// path example.com/pkg/mod has a pkg element of its own. Not reported: the
// module root, pkgs and mypkg (not a pkg element), pkg/foo's external test
// package (one finding per package), pkg/ign (a //tricorder:ignore directive).
// pkg/gen is reported at its first non-generated file, pkg/docfirst at its
// doc.go.
func TestReportsAPkgPathElement(t *testing.T) {
	const tail = " has a generic pkg element; name the directory after what its package does (go-standards §2)"
	want := []string{
		"internal/pkg/doc.go:2:1: package path internal/pkg" + tail,
		"pkg/doc.go:2:1: package path pkg" + tail,
		"pkg/docfirst/doc.go:2:1: package path pkg/docfirst" + tail,
		"pkg/foo/foo.go:1:1: package path pkg/foo" + tail,
		"pkg/gen/b.go:1:1: package path pkg/gen" + tail,
	}
	m, findings := modchecktest.Report(t, "module", []modcheck.Rule{New()})
	var got []string
	for _, f := range findings {
		if f.Rule != "pkgdir" || len(f.Related) != 0 {
			t.Errorf("finding %+v: want rule pkgdir and no related location", f)
		}
		got = append(got, modchecktest.At(t, m, f.Pos)+": "+f.Message)
	}
	if !slices.Equal(got, want) {
		t.Errorf("findings:\n%q\nwant:\n%q", got, want)
	}
}
