package modalias_test

import (
	"fmt"
	"go/token"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"github.com/jacaudi/tricorder/internal/modcheck"
	"github.com/jacaudi/tricorder/internal/modrules/modalias"
)

// report runs modalias over the fixture module under testdata.
func report(t *testing.T) (*modcheck.Module, []modcheck.Finding) {
	t.Helper()
	m, err := modcheck.Load(t.Context(), filepath.Join("testdata", "module"), nil)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	findings, err := modcheck.Report(m, []modcheck.Rule{modalias.New()}, nil)
	if err != nil {
		t.Fatalf("Report: %v", err)
	}
	return m, findings
}

// at renders a position as file:line:col, the file relative to the module's
// working directory.
func at(t *testing.T, m *modcheck.Module, pos token.Position) string {
	t.Helper()
	rel, err := filepath.Rel(m.WorkDir, pos.Filename)
	if err != nil {
		t.Fatalf("relative path of %s: %v", pos.Filename, err)
	}
	return fmt.Sprintf("%s:%d:%d", filepath.ToSlash(rel), pos.Line, pos.Column)
}

// message is design §5.3's message as an anchored regexp. lib is the library's
// directory under lib/, alias this spec's name and others the text after "as".
func message(lib, alias, others string) string {
	return fmt.Sprintf(`^%s is imported as %s here and as %s elsewhere in the module; `+
		`use one name \(Google style: import renaming\)$`,
		regexp.QuoteMeta(`"fixture/modalias/lib/`+lib+`"`), regexp.QuoteMeta(alias), regexp.QuoteMeta(others))
}

// related is one related location: file:line:col and the alias it names.
type related struct{ pos, alias string }

type want struct {
	name    string
	pos     string // file:line:col of the import spec, as printed
	message string // anchored regexp
	related []related
}

// TestReportsAPathRenamedDifferentlyAcrossThePackages lists every finding of
// the fixture module, with the related locations each carries (every other
// remaining spec of the path, in position order). Every spec the table leaves
// out is a case that must not report: lib/same (one alias everywhere);
// lib/dflt (a default name, an alias equal to the package's name and one
// rename: one rename alias only); lib/blank (_ and . imports are not renames,
// one rename alias); lib/gen (the second alias is in a generated file);
// lib/within (c1 renames it twice, which importalias reports, so only c2's
// spec remains); lib/mixed's mx spec (importalias reports it as an unneeded
// rename, so the remaining my and mz decide and the messages never name mx);
// lib/vari (v1 renames it in a file and differently in its in-package test,
// which importalias reports only in the test variant, and v2 renames it
// alone: the removal takes every variant's reports); lib/lnrem (r1's k1 spec
// sits in a //line region and importalias reports it, which the removal must
// match by the unadjusted key, so r2's k3 stands alone).
func TestReportsAPathRenamedDifferentlyAcrossThePackages(t *testing.T) {
	tests := []want{
		{
			"two_packages_two_aliases_one_other_alias", "c1/c1.go:13:2", message("two", "ta", "tb"),
			[]related{{"c2/c2.go:12:2", "tb"}},
		},
		{
			"two_packages_two_aliases_the_other_way", "c2/c2.go:12:2", message("two", "tb", "ta"),
			[]related{{"c1/c1.go:13:2", "ta"}},
		},
		{
			"three_aliases_two_others_joined_with_and", "c1/c1.go:12:2", message("tri", "rc", "ra and rb"),
			[]related{{"c2/c2.go:11:2", "ra"}, {"c3/c3.go:12:2", "rb"}},
		},
		{
			"three_aliases_second", "c2/c2.go:11:2", message("tri", "ra", "rb and rc"),
			[]related{{"c1/c1.go:12:2", "rc"}, {"c3/c3.go:12:2", "rb"}},
		},
		{
			"three_aliases_third", "c3/c3.go:12:2", message("tri", "rb", "ra and rc"),
			[]related{{"c1/c1.go:12:2", "rc"}, {"c2/c2.go:11:2", "ra"}},
		},
		{
			"four_aliases_three_others_joined_with_commas_and_and", "c1/c1.go:9:2", message("many", "m1", "m2, m3 and m4"),
			[]related{{"a/adjusted.go:50:2", "m4"}, {"c2/c2.go:8:2", "m2"}, {"c3/c3.go:8:2", "m3"}},
		},
		{
			"four_aliases_second", "c2/c2.go:8:2", message("many", "m2", "m1, m3 and m4"),
			[]related{{"a/adjusted.go:50:2", "m4"}, {"c1/c1.go:9:2", "m1"}, {"c3/c3.go:8:2", "m3"}},
		},
		{
			"four_aliases_third", "c3/c3.go:8:2", message("many", "m3", "m1, m2 and m4"),
			[]related{{"a/adjusted.go:50:2", "m4"}, {"c1/c1.go:9:2", "m1"}, {"c2/c2.go:8:2", "m2"}},
		},
		{
			"four_aliases_the_position_is_the_one_a_line_directive_prints", "a/adjusted.go:50:2", message("many", "m4", "m1, m2 and m3"),
			[]related{{"c1/c1.go:9:2", "m1"}, {"c2/c2.go:8:2", "m2"}, {"c3/c3.go:8:2", "m3"}},
		},
		{
			"the_same_alias_in_two_packages_names_the_other_alias_once", "c1/c1.go:7:2", message("dup", "d1", "d2"),
			[]related{{"c2/c2.go:7:2", "d1"}, {"c3/c3.go:7:2", "d2"}},
		},
		{
			"the_same_alias_in_two_packages_second", "c2/c2.go:7:2", message("dup", "d1", "d2"),
			[]related{{"c1/c1.go:7:2", "d1"}, {"c3/c3.go:7:2", "d2"}},
		},
		{
			"the_one_different_alias_names_the_shared_one_once", "c3/c3.go:7:2", message("dup", "d2", "d1"),
			[]related{{"c1/c1.go:7:2", "d1"}, {"c2/c2.go:7:2", "d1"}},
		},
		{
			"a_spec_importalias_reports_is_removed_first", "c2/c2.go:9:2", message("mixed", "my", "mz"),
			[]related{{"c3/c3.go:9:2", "mz"}},
		},
		{
			"a_spec_importalias_reports_is_removed_first_the_other_way", "c3/c3.go:9:2", message("mixed", "mz", "my"),
			[]related{{"c2/c2.go:9:2", "my"}},
		},
		{
			"a_test_file_is_considered", "c1/c1_test.go:6:2", message("tf", "t1", "t2 and t3"),
			[]related{{"c2/x_test.go:6:2", "t2"}, {"c3/c3.go:11:2", "t3"}},
		},
		{
			"an_external_test_package_is_considered", "c2/x_test.go:6:2", message("tf", "t2", "t1 and t3"),
			[]related{{"c1/c1_test.go:6:2", "t1"}, {"c3/c3.go:11:2", "t3"}},
		},
		{
			"a_production_file_names_the_test_files_aliases", "c3/c3.go:11:2", message("tf", "t3", "t1 and t2"),
			[]related{{"c1/c1_test.go:6:2", "t1"}, {"c2/x_test.go:6:2", "t2"}},
		},
		{
			"files_claiming_one_printed_position_are_two_specs", "a/lined.go:7:2", message("lined", "l1", "l2"),
			[]related{{"a/lined.go:7:2", "l2"}},
		},
		{
			"files_claiming_one_printed_position_are_two_specs_other", "a/lined.go:7:2", message("lined", "l2", "l1"),
			[]related{{"a/lined.go:7:2", "l1"}},
		},
	}
	m, findings := report(t)
	// A finding matches a row by its printed position and message: two specs
	// can print at one position (a //line directive), so position alone is not a key.
	used := make([]bool, len(findings))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			i := slices.IndexFunc(findings, func(f modcheck.Finding) bool {
				return at(t, m, f.Pos) == tt.pos && regexp.MustCompile(tt.message).MatchString(f.Message)
			})
			if i < 0 {
				t.Fatalf("no finding at %s matching %s", tt.pos, tt.message)
			}
			used[i] = true
			f := findings[i]
			if f.Rule != "modalias" {
				t.Errorf("finding %s has rule %q, want modalias", tt.pos, f.Rule)
			}
			var rel []related
			for _, r := range f.Related {
				rel = append(rel, related{at(t, m, r.Pos), r.Message})
			}
			var wantRel []related
			for _, r := range tt.related {
				wantRel = append(wantRel, related{r.pos, "imported as " + r.alias})
			}
			if !slices.Equal(rel, wantRel) {
				t.Errorf("finding %s related = %v, want %v", tt.pos, rel, wantRel)
			}
		})
	}
	for i, f := range findings {
		if !used[i] {
			t.Errorf("unexpected finding %s: %s", at(t, m, f.Pos), f.Message)
		}
	}
}
