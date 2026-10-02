package integtag

import (
	"go/build/constraint"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

// manyTags returns "integration || t1 || ... || tn": n tags beside
// integration, none of which requires it.
func manyTags(n int) string {
	var sb strings.Builder
	sb.WriteString("//go:build integration")
	for i := range n {
		sb.WriteString(" || t")
		sb.WriteByte(byte('a' + i))
	}
	return sb.String()
}

func TestRequiresTag(t *testing.T) {
	tests := []struct {
		name string
		line string
		want bool
	}{
		{name: "the tag alone", line: "//go:build integration", want: true},
		{name: "and another tag", line: "//go:build integration && linux", want: true},
		{name: "and a negated tag", line: "//go:build integration && !windows", want: true},
		{name: "or another tag", line: "//go:build integration || e2e", want: false},
		{name: "another tag only", line: "//go:build !windows", want: false},
		{name: "the tag negated", line: "//go:build !integration", want: false},
		{name: "the tag in both branches", line: "//go:build (integration && linux) || (integration && darwin)", want: true},
		{name: "twelve other tags are evaluated", line: manyTags(12), want: false},
		{name: "thirteen other tags are not evaluated", line: manyTags(13), want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expr, err := constraint.Parse(tt.line)
			if err != nil {
				t.Fatalf("constraint.Parse(%q): %v", tt.line, err)
			}
			if got := requiresTag(expr, "integration"); got != tt.want {
				t.Errorf("requiresTag(%q, %q) = %t, want %t", tt.line, "integration", got, tt.want)
			}
		})
	}
}

func TestConstrained(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want bool
	}{
		{name: "no build line", src: "package a\n", want: false},
		{name: "build line requires the tag", src: "//go:build integration\n\npackage a\n", want: true},
		{name: "build line after other comments", src: "// Copyright.\n\n//go:build integration\n\n// Package a.\npackage a\n", want: true},
		{name: "build line does not require the tag", src: "//go:build !windows\n\npackage a\n", want: false},
		{name: "build line after the package clause", src: "package a\n\n//go:build integration\n", want: false},
		{name: "legacy +build line only", src: "// +build integration\n\npackage a\n", want: false},
		{name: "build line inside a block comment", src: "/*\n//go:build integration\n*/\n\npackage a\n", want: false},
		{name: "build line that does not parse", src: "//go:build integration &&\n\npackage a\n", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := parser.ParseFile(token.NewFileSet(), "x_integration_test.go", tt.src, parser.ParseComments)
			if err != nil {
				t.Fatalf("parser.ParseFile: %v", err)
			}
			if got := constrained(f); got != tt.want {
				t.Errorf("constrained() = %t, want %t for:\n%s", got, tt.want, tt.src)
			}
		})
	}
}
