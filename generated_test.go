package tricorder

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
)

var update = flag.Bool("update", false, "rewrite the generated analyzer table in RULES.md")

const (
	rulesPath = "RULES.md"
	trSection = "tr-table"
)

// TestRulesTableIsCurrent makes Analyzer.Doc the one place a rule's description
// is written: the RULES.md analyzer table is rebuilt from All(). After a rule or
// a Doc changes, run `go test -run TestRulesTableIsCurrent -update .` and review
// the diff.
func TestRulesTableIsCurrent(t *testing.T) {
	doc := readFile(t, rulesPath)
	got, err := rewriteSection(doc, trSection, func(current string) (string, error) {
		return trTable(All(), current)
	})
	if err != nil {
		t.Fatalf("%s: %v", rulesPath, err)
	}
	if got == doc {
		return
	}
	if !*update {
		t.Fatalf("%s: the %q section is stale; run `go test -run TestRulesTableIsCurrent -update .`, review the diff and commit it", rulesPath, trSection)
	}
	if err := os.WriteFile(rulesPath, []byte(got), 0o600); err != nil { //nolint:tricorder // testrelpath: -update rewrites the checked-in RULES.md, which is the golden file
		t.Fatalf("write %s: %v", rulesPath, err)
	}
}

// TestDocTitlesAreOneSentence holds every Doc to the go/analysis shape: a title
// of one sentence on one line, then a blank line and any detail. The title is
// what the RULES.md table shows.
func TestDocTitlesAreOneSentence(t *testing.T) {
	for _, a := range All() {
		if problem := titleProblem(title(a)); problem != "" {
			t.Errorf("rule %s: the Doc title %s; keep it to one sentence on one line and put the rest after a blank line", a.Name, problem)
		}
	}
}

func TestTitleProblem(t *testing.T) {
	tests := []struct {
		name  string
		title string
		want  string
	}{
		{name: "one sentence", title: "reports a bidirectional channel parameter used in only one direction", want: ""},
		{name: "ends with a full stop", title: "reports a panic in library code.", want: ""},
		{name: "dots inside names and ellipses", title: "suggests fmt.Appendf over []byte(fmt.Sprintf(...)) and append(b, s...)", want: ""},
		{name: "question mark inside quotes", title: `reports an error string ending in "?", or a wrap`, want: ""},
		{name: "two sentences", title: "reports a panic. Use an error instead", want: "has more than one sentence"},
		{name: "two sentences with a question", title: "is it a panic? Use an error", want: "has more than one sentence"},
		{name: "newline", title: "reports a panic\nin library code", want: "runs over more than one line"},
		{name: "empty", title: "", want: "is empty"},
		{name: "pipe", title: "reports a | b", want: "contains a pipe, which would split the table cell"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := titleProblem(tt.title); got != tt.want {
				t.Errorf("titleProblem(%q) = %q, want %q", tt.title, got, tt.want)
			}
		})
	}
}

// sentenceBreak is a full stop, question mark or exclamation mark followed by
// white space: dots inside names (slices.Clone), ellipses before a closing
// bracket and a mark inside quotes do not match.
var sentenceBreak = regexp.MustCompile(`[.!?]\s`)

// titleProblem returns what is wrong with a Doc title, or "" if it is one
// non-empty sentence on one line with no table-breaking pipe.
func titleProblem(title string) string {
	switch {
	case title == "":
		return "is empty"
	case strings.Contains(title, "\n"):
		return "runs over more than one line"
	case sentenceBreak.MatchString(title):
		return "has more than one sentence"
	case strings.Contains(title, "|"):
		return "contains a pipe, which would split the table cell"
	}
	return ""
}

func TestRewriteSection(t *testing.T) {
	const begin, end = "<!-- BEGIN GENERATED: x -->\n", "<!-- END GENERATED: x -->\n"
	tests := []struct {
		name        string
		doc         string
		want        string
		wantCurrent string
		wantErr     bool
	}{
		{
			name:        "replaces the body and keeps the text around it",
			doc:         "before\n" + begin + "\nold\n\n" + end + "after\n",
			want:        "before\n" + begin + "\nnew\n\n" + end + "after\n",
			wantCurrent: "old",
		},
		{name: "no begin marker", doc: "text\n" + end, wantErr: true},
		{name: "no end marker", doc: begin + "\nold\n", wantErr: true},
		{name: "end before begin", doc: end + begin, wantErr: true},
		{name: "begin twice", doc: begin + end + begin + end, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotCurrent string
			got, err := rewriteSection(tt.doc, "x", func(current string) (string, error) {
				gotCurrent = current
				return "new", nil
			})
			if (err != nil) != tt.wantErr {
				t.Fatalf("rewriteSection error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want || gotCurrent != tt.wantCurrent {
				t.Errorf("rewriteSection = %q (render saw %q), want %q (render saw %q)", got, gotCurrent, tt.want, tt.wantCurrent)
			}
		})
	}
}

func TestRewriteSectionPassesRenderErrorOn(t *testing.T) {
	boom := errors.New("boom")
	_, err := rewriteSection("<!-- BEGIN GENERATED: x -->\n<!-- END GENERATED: x -->\n", "x", func(string) (string, error) {
		return "", boom
	})
	if !errors.Is(err, boom) {
		t.Errorf("rewriteSection error = %v, want it to wrap the render error", err)
	}
}

// rewriteSection returns doc with the body of its name section replaced by
// what render makes of the current body.
func rewriteSection(doc, name string, render func(current string) (string, error)) (string, error) {
	begin, end := "<!-- BEGIN GENERATED: "+name+" -->\n", "<!-- END GENERATED: "+name+" -->\n"
	if strings.Count(doc, begin) != 1 || strings.Count(doc, end) != 1 {
		return "", fmt.Errorf("want exactly one %q line and one %q line", strings.TrimSpace(begin), strings.TrimSpace(end))
	}
	before, rest, _ := strings.Cut(doc, begin)
	current, after, found := strings.Cut(rest, end)
	if !found {
		return "", fmt.Errorf("%q comes after %q", strings.TrimSpace(begin), strings.TrimSpace(end))
	}
	body, err := render(strings.Trim(current, "\n"))
	if err != nil {
		return "", fmt.Errorf("section %s: %w", name, err)
	}
	return before + begin + "\n" + body + "\n\n" + end + after, nil
}

// title is the one-sentence description of a rule: the part of its Doc before
// the first blank line (the go/analysis convention); the rest is detail.
func title(a *analysis.Analyzer) string {
	t, _, _ := strings.Cut(a.Doc, "\n\n")
	return strings.TrimSpace(t)
}

// trHeader opens the RULES.md analyzer table; the columns are the six every
// RULES.md table has.
const trHeader = "| ID | Rule | Source(s) | Enforced by | Status | Phase |\n|---|---|---|---|---|---|\n"

// trRowID matches the first cell of an analyzer row and captures the rule ID.
var trRowID = regexp.MustCompile(`^<a id="tr-([^"]+)"></a>`)

// trTable renders the RULES.md analyzer table from all, in All() order. The ID,
// Rule (the Doc summary) and Enforced by cells come from the analyzer. Source(s),
// Status and Phase are not derivable from code, so they carry over from the row
// the section already holds for the rule; a rule with no row is an error.
func trTable(all []*analysis.Analyzer, current string) (string, error) {
	hand := map[string][]string{}
	for line := range strings.Lines(current) {
		cells := strings.Split(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(line), "| "), " |"), " | ")
		m := trRowID.FindStringSubmatch(cells[0])
		if m == nil {
			continue
		}
		if len(cells) != 6 {
			return "", fmt.Errorf("the row for %s has %d cells, want 6", m[1], len(cells))
		}
		hand[m[1]] = cells
	}
	var rows, missing []string
	for _, a := range all {
		cells, ok := hand[a.Name]
		if !ok {
			missing = append(missing, a.Name)
			continue
		}
		rows = append(rows, "| "+strings.Join([]string{
			`<a id="tr-` + a.Name + `"></a>TR-` + a.Name,
			title(a),
			cells[2],
			"tricorder `" + a.Name + "`",
			cells[4],
			cells[5],
		}, " | ")+" |")
	}
	if len(missing) > 0 {
		return "", fmt.Errorf("no row for %s: add one to the table with its Source(s), Status and Phase cells; the other cells are generated", strings.Join(missing, ", "))
	}
	return trHeader + strings.Join(rows, "\n"), nil
}

func fakeAnalyzers(docs ...string) []*analysis.Analyzer {
	var all []*analysis.Analyzer
	for i := 0; i < len(docs); i += 2 {
		all = append(all, &analysis.Analyzer{Name: docs[i], Doc: docs[i+1]})
	}
	return all
}

func TestTRTable(t *testing.T) {
	current := trHeader +
		"| <a id=\"tr-alpha\"></a>TR-alpha | stale text | go-standards §1 | tricorder `alpha` | ENFORCED | P1 |\n" +
		"| <a id=\"tr-beta\"></a>TR-beta | stale text | go-standards §2 | tricorder `beta` | PARTIAL | P3 |\n" +
		"| <a id=\"tr-gone\"></a>TR-gone | removed rule | — | tricorder `gone` | ENFORCED | P1 |"
	tests := []struct {
		name    string
		all     []*analysis.Analyzer
		current string
		want    string
		wantErr string
	}{
		{
			name:    "description from Doc, hand cells kept, order from All",
			all:     fakeAnalyzers("beta", "reports beta", "alpha", "reports alpha"),
			current: current,
			want: trHeader +
				"| <a id=\"tr-beta\"></a>TR-beta | reports beta | go-standards §2 | tricorder `beta` | PARTIAL | P3 |\n" +
				"| <a id=\"tr-alpha\"></a>TR-alpha | reports alpha | go-standards §1 | tricorder `alpha` | ENFORCED | P1 |",
		},
		{
			name:    "only the title of a Doc with detail after a blank line",
			all:     fakeAnalyzers("alpha", "reports alpha\n\nlonger text"),
			current: current,
			want: trHeader +
				"| <a id=\"tr-alpha\"></a>TR-alpha | reports alpha | go-standards §1 | tricorder `alpha` | ENFORCED | P1 |",
		},
		{
			name:    "a rule without a row",
			all:     fakeAnalyzers("alpha", "reports alpha", "newrule", "reports new"),
			current: current,
			wantErr: "newrule",
		},
		{
			name:    "a row with the wrong cell count",
			all:     fakeAnalyzers("alpha", "reports alpha"),
			current: trHeader + "| <a id=\"tr-alpha\"></a>TR-alpha | only | four | cells |",
			wantErr: "alpha",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := trTable(tt.all, tt.current)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) { //nolint:tricorder // errstrcmp: the message must name the rule
					t.Fatalf("trTable error = %v, want one naming %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("trTable error = %v, want nil", err)
			}
			if got != tt.want {
				t.Errorf("trTable =\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}
