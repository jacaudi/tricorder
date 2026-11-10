package tricorder

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jacaudi/tricorder/internal/analyzers"

	"github.com/jacaudi/tricorder/internal/modcheck"
	"github.com/jacaudi/tricorder/internal/modrules"
)

var update = flag.Bool("update", false, "rewrite the generated files: the tr-table and tm-table tables in RULES.md, and the copies under skills/*/references/")

const rulesPath = "RULES.md"

// table is one generated RULES.md table: the rules of one family, rendered by
// ruleTable.
type table struct {
	section    string // the marker name: <!-- BEGIN GENERATED: <section> -->
	prefix     string // the ID prefix: TR-<rule>, anchor tr-<rule>
	enforcedBy string // the Enforced by cell, followed by the rule's name
}

// ruleDoc is what a table renders of a rule: its name and its Doc.
type ruleDoc struct{ name, doc string }

var (
	trTable = table{section: "tr-table", prefix: "TR", enforcedBy: "tricorder"}
	tmTable = table{section: "tm-table", prefix: "TM", enforcedBy: "tricorder-module"}
)

// analyzerDocs are the plugin's analyzers, in All() order.
func analyzerDocs() []ruleDoc {
	var docs []ruleDoc
	for _, a := range analyzers.All() {
		docs = append(docs, ruleDoc{a.Name, a.Doc})
	}
	return docs
}

// moduleDocs are tricorder-module's rules, in modrules.All() order.
func moduleDocs() []ruleDoc {
	var docs []ruleDoc
	for _, r := range modrules.All() {
		docs = append(docs, ruleDoc{r.Name, r.Doc})
	}
	return docs
}

// TestRulesTableIsCurrent makes Analyzer.Doc and Rule.Doc the one place a
// rule's description is written: the RULES.md analyzer table is rebuilt from
// All() and the tricorder-module table from modrules.All(). After a rule or a
// Doc changes, run `go test -run TestRulesTableIsCurrent -update .` and review
// the diff.
func TestRulesTableIsCurrent(t *testing.T) {
	doc := readFile(t, rulesPath)
	got, stale, err := renderTables(doc)
	if err != nil {
		t.Fatalf("%s: %v", rulesPath, err)
	}
	if len(stale) == 0 {
		return
	}
	if !*update {
		t.Fatalf("%s: the %s section(s) are stale; run `go test -run TestRulesTableIsCurrent -update .`, review the diff and commit it", rulesPath, strings.Join(stale, ", "))
	}
	if err := os.WriteFile(rulesPath, []byte(got), 0o600); err != nil { //nolint:tricorder // testrelpath: -update rewrites the checked-in RULES.md, which is the golden file
		t.Fatalf("write %s: %v", rulesPath, err)
	}
}

// TestSARIFHelpURIsAreRulesAnchors ties two places that write one contract:
// the fragment of each rule's SARIF helpUri (sarif.go) and the anchor the
// RULES.md tm-table renders for it. A helpUri that names no anchor is a dead
// link in GitHub code scanning.
func TestSARIFHelpURIsAreRulesAnchors(t *testing.T) {
	m, err := modcheck.Load(t.Context(), filepath.Join("testdata", "sarif"), nil)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if _, err := modcheck.Report(m, modrules.All(), nil); err != nil {
		t.Fatalf("Report: %v", err)
	}
	var buf bytes.Buffer
	if err := modcheck.Write(&buf, m, nil, modcheck.FormatSARIF, "test"); err != nil {
		t.Fatalf("Write: %v", err)
	}
	var log struct {
		Runs []struct {
			Tool struct {
				Driver struct {
					Rules []struct {
						ID      string `json:"id"`
						HelpURI string `json:"helpUri"`
					} `json:"rules"`
				} `json:"driver"`
			} `json:"tool"`
		} `json:"runs"`
	}
	if err := json.Unmarshal(buf.Bytes(), &log); err != nil {
		t.Fatalf("SARIF is not JSON: %v", err)
	}
	if len(log.Runs) != 1 {
		t.Fatalf("SARIF has %d runs, want 1", len(log.Runs))
	}
	helpURI := map[string]string{}
	for _, r := range log.Runs[0].Tool.Driver.Rules {
		helpURI[r.ID] = r.HelpURI
	}
	doc := readFile(t, rulesPath)
	for _, r := range modrules.All() {
		_, fragment, ok := strings.Cut(helpURI[r.Name], "#")
		if !ok {
			t.Errorf("rule %s: helpUri %q has no fragment", r.Name, helpURI[r.Name])
			continue
		}
		if !strings.Contains(doc, `id="`+fragment+`"`) {
			t.Errorf("rule %s: helpUri fragment %q is not an id=%q anchor in %s", r.Name, fragment, fragment, rulesPath)
		}
	}
}

// renderTables returns doc with every generated table rebuilt, and the
// names of the sections that changed.
func renderTables(doc string) (string, []string, error) {
	got := doc
	var stale []string
	for _, tt := range []struct {
		table table
		rules []ruleDoc
	}{{trTable, analyzerDocs()}, {tmTable, moduleDocs()}} {
		next, err := rewriteSection(got, tt.table.section, func(current string) (string, error) {
			return ruleTable(tt.table, tt.rules, current)
		})
		if err != nil {
			return "", nil, err
		}
		if next != got {
			stale = append(stale, tt.table.section)
		}
		got = next
	}
	return got, stale, nil
}

// TestDocTitlesAreOneSentence holds every Doc, the analyzers' and the
// module-wide rules', to the go/analysis shape: a title of one sentence on one
// line, then a blank line and any detail. The title is what the RULES.md table
// shows.
func TestDocTitlesAreOneSentence(t *testing.T) {
	for _, r := range append(analyzerDocs(), moduleDocs()...) {
		if problem := titleProblem(modcheck.Title(r.doc)); problem != "" {
			t.Errorf("rule %s: the Doc title %s; keep it to one sentence on one line and put the rest after a blank line", r.name, problem)
		}
	}
}

func TestTitleProblem(t *testing.T) {
	tests := []struct {
		name  string
		title string
		want  string
	}{
		{name: "one_sentence", title: "reports a bidirectional channel parameter used in only one direction", want: ""},
		{name: "ends_with_a_full_stop", title: "reports a panic in library code.", want: ""},
		{name: "dots_inside_names_and_ellipses", title: "suggests fmt.Appendf over []byte(fmt.Sprintf(...)) and append(b, s...)", want: ""},
		{name: "question_mark_inside_quotes", title: `reports an error string ending in "?", or a wrap`, want: ""},
		{name: "two_sentences", title: "reports a panic. Use an error instead", want: "has more than one sentence"},
		{name: "two_sentences_with_a_question", title: "is it a panic? Use an error", want: "has more than one sentence"},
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
			name:        "replaces_the_body_and_keeps_the_text_around_it",
			doc:         "before\n" + begin + "\nold\n\n" + end + "after\n",
			want:        "before\n" + begin + "\nnew\n\n" + end + "after\n",
			wantCurrent: "old",
		},
		{name: "no_begin_marker", doc: "text\n" + end, wantErr: true},
		{name: "no_end_marker", doc: begin + "\nold\n", wantErr: true},
		{name: "end_before_begin", doc: end + begin, wantErr: true},
		{name: "begin_twice", doc: begin + end + begin + end, wantErr: true},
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

// tableHeader opens every generated RULES.md table; the columns are the six
// every RULES.md table has.
const tableHeader = "| ID | Rule | Source(s) | Enforced by | Status | Phase |\n|---|---|---|---|---|---|\n"

// anchor returns the lower-case prefix of the table's row anchors: tr-<rule>
// for the TR- table, tm-<rule> for the TM- table.
func (tb table) anchor() string { return strings.ToLower(tb.prefix) + "-" }

// ruleTable renders a generated RULES.md table from rules, in their order. The
// ID, Rule (the title of the Doc) and Enforced by cells come from the rule.
// Source(s), Status and Phase are not derivable from code, so they carry over
// from the row the section already holds for the rule; a rule with no row is
// an error.
func ruleTable(tb table, rules []ruleDoc, current string) (string, error) {
	rowID := regexp.MustCompile(`^<a id="` + tb.anchor() + `([^"]+)"></a>`)
	hand := map[string][]string{}
	for line := range strings.Lines(current) {
		cells := strings.Split(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(line), "| "), " |"), " | ")
		m := rowID.FindStringSubmatch(cells[0])
		if m == nil {
			continue
		}
		if len(cells) != 6 {
			return "", fmt.Errorf("the row for %s has %d cells, want 6", m[1], len(cells))
		}
		hand[m[1]] = cells
	}
	var rows, missing []string
	for _, r := range rules {
		cells, ok := hand[r.name]
		if !ok {
			missing = append(missing, r.name)
			continue
		}
		rows = append(rows, "| "+strings.Join([]string{
			`<a id="` + tb.anchor() + r.name + `"></a>` + tb.prefix + "-" + r.name,
			modcheck.Title(r.doc),
			cells[2],
			tb.enforcedBy + " `" + r.name + "`",
			cells[4],
			cells[5],
		}, " | ")+" |")
	}
	if len(missing) > 0 {
		return "", fmt.Errorf("no row for %s: add one to the table with its Source(s), Status and Phase cells; the other cells are generated", strings.Join(missing, ", "))
	}
	return tableHeader + strings.Join(rows, "\n"), nil
}

func fakeRules(docs ...string) []ruleDoc {
	var all []ruleDoc
	for i := 0; i < len(docs); i += 2 {
		all = append(all, ruleDoc{docs[i], docs[i+1]})
	}
	return all
}

func TestRuleTable(t *testing.T) {
	current := tableHeader +
		"| <a id=\"tr-alpha\"></a>TR-old | stale text | go-standards §1 | tricorder `stale` | ENFORCED | P1 |\n" +
		"| <a id=\"tr-beta\"></a>TR-older | stale text | go-standards §2 | tricorder `staler` | PARTIAL | P3 |\n" +
		"| <a id=\"tr-gone\"></a>TR-gone | removed rule | — | tricorder `gone` | ENFORCED | P1 |"
	currentTM := tableHeader +
		"| <a id=\"tm-alpha\"></a>TM-old | stale text | go-standards §1 | tricorder-module `stale` | ENFORCED | P6 |\n" +
		"| <a id=\"tm-gone\"></a>TM-gone | removed rule | — | tricorder-module `gone` | ENFORCED | P6 |"
	tests := []struct {
		name    string
		table   table
		rules   []ruleDoc
		current string
		want    string
		wantErr string
	}{
		{
			name:    "description_from_Doc,_hand_cells_kept,_order_from_the_rules",
			table:   trTable,
			rules:   fakeRules("beta", "reports beta", "alpha", "reports alpha"),
			current: current,
			want: tableHeader +
				"| <a id=\"tr-beta\"></a>TR-beta | reports beta | go-standards §2 | tricorder `beta` | PARTIAL | P3 |\n" +
				"| <a id=\"tr-alpha\"></a>TR-alpha | reports alpha | go-standards §1 | tricorder `alpha` | ENFORCED | P1 |",
		},
		{
			name:    "only_the_title_of_a_Doc_with_detail_after_a_blank_line",
			table:   trTable,
			rules:   fakeRules("alpha", "reports alpha\n\nlonger text"),
			current: current,
			want: tableHeader +
				"| <a id=\"tr-alpha\"></a>TR-alpha | reports alpha | go-standards §1 | tricorder `alpha` | ENFORCED | P1 |",
		},
		{
			name:    "a_rule_without_a_row",
			table:   trTable,
			rules:   fakeRules("alpha", "reports alpha", "newrule", "reports new"),
			current: current,
			wantErr: "newrule",
		},
		{
			name:    "a_row_with_the_wrong_cell_count",
			table:   trTable,
			rules:   fakeRules("alpha", "reports alpha"),
			current: tableHeader + `| <a id="tr-alpha"></a>TR-alpha | only | four | cells |`,
			wantErr: "alpha",
		},
		{
			name:    "the_module_table_has_its_own_prefix,_anchor_and_enforcing_command",
			table:   tmTable,
			rules:   fakeRules("alpha", "reports alpha\n\nlonger text"),
			current: currentTM,
			want: tableHeader +
				"| <a id=\"tm-alpha\"></a>TM-alpha | reports alpha | go-standards §1 | tricorder-module `alpha` | ENFORCED | P6 |",
		},
		{
			name:    "a_row_of_the_other_family_is_not_this_tables",
			table:   tmTable,
			rules:   fakeRules("alpha", "reports alpha"),
			current: current,
			wantErr: "alpha",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ruleTable(tt.table, tt.rules, tt.current)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) { //nolint:tricorder // errstrcmp: the message must name the rule
					t.Fatalf("ruleTable error = %v, want one naming %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ruleTable error = %v, want nil", err)
			}
			if got != tt.want {
				t.Errorf("ruleTable =\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}

func TestRenderTablesNamesTheStaleSections(t *testing.T) {
	doc := readFile(t, rulesPath)
	tests := []struct {
		name string
		doc  string
		want []string
	}{
		{name: "current", doc: doc, want: nil},
		{name: "a_stale_module_row", doc: strings.Replace(doc, "</a>TM-singleimpl | ", "</a>TM-singleimpl | stale ", 1), want: []string{"tm-table"}},
		{name: "a_stale_analyzer_row", doc: strings.Replace(doc, "</a>TR-ctxname | ", "</a>TR-ctxname | stale ", 1), want: []string{"tr-table"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.doc == doc && tt.name != "current" {
				t.Fatal("the test row was not found, so nothing is stale")
			}
			_, got, err := renderTables(tt.doc)
			if err != nil {
				t.Fatalf("renderTables error = %v, want nil", err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("renderTables stale sections = %q, want %q", got, tt.want)
			}
		})
	}
}
