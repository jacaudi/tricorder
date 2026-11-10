package modcheck

import (
	"go/types"
	"testing"
)

// Every exported interface of the exported package is named in the exported API
// one way each (testdata/api/exported), except the two nothing names; every
// one of hidden is named only where no client reaches it.
func TestInExportedAPI(t *testing.T) {
	// Visitor and Embedder name other interfaces; nothing names them.
	unnamed := map[string]bool{"Visitor": true, "Embedder": true}
	m := load(t, "api")
	seen := map[string]int{}
	for _, obj := range m.Defs() {
		tn, ok := obj.(*types.TypeName)
		if !ok || !m.ExportedInterface(tn) {
			continue
		}
		var want bool
		switch tn.Pkg().Path() {
		case "fixture/api/exported":
			want = !unnamed[tn.Name()]
		case "fixture/api/hidden":
		default:
			continue
		}
		seen[tn.Pkg().Name()]++
		if got := inExportedAPI(tn); got != want {
			t.Errorf("inExportedAPI(%s.%s) = %v, want %v", tn.Pkg().Name(), tn.Name(), got, want)
		}
	}
	// A guard against the fixtures loading empty.
	if seen["exported"] != 40 || seen["hidden"] != 9 {
		t.Errorf("judged %d interfaces of exported and %d of hidden, want 40 and 9", seen["exported"], seen["hidden"])
	}
}

// LocalOnly is localiface's whole condition: own-package references only, at
// least one, outside the exported API, and singleimpl not reporting it while
// singleimpl runs.
func TestLocalOnly(t *testing.T) {
	tests := []struct {
		name          string
		pkg           string
		disableSingle bool
		want          bool
	}{
		{name: "used_inside_the_package_only", pkg: "own", want: true},
		{name: "no_reference_at_all", pkg: "unused"},
		{name: "in_the_exported_api", pkg: "inapi"},
		{name: "another_package_references_it", pkg: "shared"},
		{name: "singleimpl_reports_it", pkg: "deferral"},
		{name: "singleimpl_disabled", pkg: "deferral", disableSingle: true, want: true},
	}
	m := load(t, "localonly")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m.disabled = map[string]bool{"singleimpl": tt.disableSingle}
			iface := typeNamed(t, m, "fixture/localonly/"+tt.pkg, "Walker")
			if got := m.LocalOnly(iface); got != tt.want {
				t.Errorf("LocalOnly(%s.Walker) = %v, want %v", tt.pkg, got, tt.want)
			}
		})
	}
}
