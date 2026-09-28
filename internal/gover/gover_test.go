package gover

import (
	"go/ast"
	"go/types"
	"testing"

	"golang.org/x/tools/go/analysis"
)

func TestAtLeast(t *testing.T) {
	tests := []struct {
		name string
		fv   string
		gate string
		want bool
	}{
		{name: "empty_version_never_passes", fv: "", gate: "go1.19", want: false},
		{name: "equal_language_version", fv: "go1.26", gate: "go1.26", want: true},
		{name: "patch_version_satisfies_language_gate", fv: "go1.26.0", gate: "go1.26", want: true},
		{name: "later_patch_satisfies_gate", fv: "go1.27.1", gate: "go1.26", want: true},
		{name: "below_gate", fv: "go1.18", gate: "go1.19", want: false},
		{name: "above_gate", fv: "go1.27", gate: "go1.24", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := AtLeast(tt.fv, tt.gate); got != tt.want {
				t.Errorf("AtLeast(%q, %q) = %v, want %v", tt.fv, tt.gate, got, tt.want)
			}
		})
	}
}

func TestFileAtLeastWithoutRecordedVersion(t *testing.T) {
	file := &ast.File{}
	tests := []struct {
		name string
		pass *analysis.Pass
	}{
		{name: "nil_types_info", pass: &analysis.Pass{}},
		{name: "missing_entry", pass: &analysis.Pass{TypesInfo: &types.Info{FileVersions: map[*ast.File]string{}}}},
		{name: "empty_entry", pass: &analysis.Pass{TypesInfo: &types.Info{FileVersions: map[*ast.File]string{file: ""}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if FileAtLeast(tt.pass, file, "go1.19") {
				t.Errorf("FileAtLeast(%s) = true, want false", tt.name)
			}
		})
	}
}
