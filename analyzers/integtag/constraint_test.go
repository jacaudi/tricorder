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
		{name: "the_tag_alone", line: "//go:build integration", want: true},
		{name: "and_another_tag", line: "//go:build integration && linux", want: true},
		{name: "and_a_negated_tag", line: "//go:build integration && !windows", want: true},
		{name: "or_another_tag", line: "//go:build integration || e2e", want: false},
		{name: "another_tag_only", line: "//go:build !windows", want: false},
		{name: "the_tag_negated", line: "//go:build !integration", want: false},
		{name: "the_tag_in_both_branches", line: "//go:build (integration && linux) || (integration && darwin)", want: true},
		{name: "twelve_other_tags_are_evaluated", line: manyTags(12), want: false},
		{name: "thirteen_other_tags_are_not_evaluated", line: manyTags(13), want: true},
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
		{name: "no_build_line", src: "package a\n", want: false},
		{name: "build_line_requires_the_tag", src: "//go:build integration\n\npackage a\n", want: true},
		{name: "build_line_after_other_comments", src: "// Copyright.\n\n//go:build integration\n\n// Package a.\npackage a\n", want: true},
		{name: "build_line_does_not_require_the_tag", src: "//go:build !windows\n\npackage a\n", want: false},
		{name: "build_line_after_the_package_clause", src: "package a\n\n//go:build integration\n", want: false},
		{name: "legacy_+build_line_only", src: "// +build integration\n\npackage a\n", want: false},
		{name: "build_line_inside_a_block_comment", src: "/*\n//go:build integration\n*/\n\npackage a\n", want: false},
		{name: "build_line_that_does_not_parse", src: "//go:build integration &&\n\npackage a\n", want: true},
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
