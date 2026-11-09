package modcheck_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jacaudi/tricorder/internal/modcheck"
)

var update = flag.Bool("update", false, "rewrite the golden files under testdata/golden")

// golden compares got with testdata/golden/name, rewriting it under -update.
func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", "golden", name)
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o600); err != nil {
			t.Fatalf("write golden %s: %v", path, err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden %s (run with -update to create it): %v", path, err)
	}
	if got != string(want) {
		t.Errorf("output differs from %s; run with -update after reviewing the change by hand.\ngot:\n%s\nwant:\n%s", path, got, want)
	}
}

// u.go line 3 is `var _ = "é𝄞x"`: before the x sit 9 bytes of code, é (2
// bytes, 1 UTF-16 unit) and 𝄞 (4 bytes, 2 units). The x is at byte column 16,
// at code-point column 12 and at UTF-16 column 13, so the three differ.
const (
	xByteCol  = 16
	xUTF16Col = 13
)

// outputFindings reports, from u.go and v.go of the output fixture, a plain
// finding and one with three related locations: a message holding the three
// characters SARIF escapes in a link, one in another file, and one on the
// line with the wide characters.
func outputFindings(m *modcheck.Module) []modcheck.Rule {
	at := func(file string, line, col int) token.Position {
		return token.Position{Filename: filepath.Join(m.Root, file), Line: line, Column: col}
	}
	return []modcheck.Rule{
		fixedRule("demo",
			modcheck.Finding{Pos: at("u.go", 1, 1), Message: "plain"},
			modcheck.Finding{
				Pos:     at("u.go", 3, xByteCol),
				Message: `a "quoted" <tag> & more; fix it`,
				Related: []modcheck.Related{
					{Pos: at("u.go", 5, 5), Message: `other [one] \ here`},
					{Pos: at("v.go", 3, 5), Message: "second"},
					{Pos: at("u.go", 3, xByteCol), Message: "same line"},
				},
			},
		),
		fixedRule("quiet"), // registered but disabled: still in the SARIF rule list
	}
}

// written loads the output fixture from dir, reports outputFindings and writes
// them in format.
func written(t *testing.T, dir, format string) string {
	t.Helper()
	m, err := modcheck.Load(t.Context(), filepath.Join("testdata", dir), nil)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	findings, err := modcheck.Report(m, outputFindings(m), []string{"quiet"})
	if err != nil {
		t.Fatalf("Report: %v", err)
	}
	var buf bytes.Buffer
	if err := modcheck.Write(&buf, m, findings, format, "v1.2.3"); err != nil {
		t.Fatalf("Write(%s): %v", format, err)
	}
	return buf.String()
}

func TestWriteText(t *testing.T) {
	want := `u.go:1:1: demo: plain (tricorder-module)
u.go:3:16: demo: a "quoted" <tag> & more; fix it (tricorder-module)
	u.go:5:5: other [one] \ here
	v.go:3:5: second
	u.go:3:16: same line
`
	if got := written(t, "output", modcheck.FormatText); got != want {
		t.Errorf("text = %q, want %q", got, want)
	}
}

func TestWriteTextPathsAreRelativeToTheWorkingDirectory(t *testing.T) {
	want := `../u.go:1:1: demo: plain (tricorder-module)
../u.go:3:16: demo: a "quoted" <tag> & more; fix it (tricorder-module)
	../u.go:5:5: other [one] \ here
	../v.go:3:5: second
	../u.go:3:16: same line
`
	if got := written(t, filepath.Join("output", "sub"), modcheck.FormatText); got != want {
		t.Errorf("text from a subdirectory = %q, want %q", got, want)
	}
}

type jsonReport struct {
	Message  string `json:"message"`
	Findings []struct {
		Path    string `json:"path"`
		Line    int    `json:"line"`
		Column  int    `json:"column"`
		Rule    string `json:"rule"`
		Message string `json:"message"`
		Related []struct {
			Path    string `json:"path"`
			Line    int    `json:"line"`
			Column  int    `json:"column"`
			Message string `json:"message"`
		} `json:"related"`
	} `json:"findings"`
}

func TestWriteJSON(t *testing.T) {
	out := written(t, "output", modcheck.FormatJSON)
	golden(t, "output.json", out)

	var got jsonReport
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out)
	}
	if got.Message != "2 findings" || len(got.Findings) != 2 {
		t.Fatalf(`message = %q with %d findings, want "2 findings" with 2`, got.Message, len(got.Findings))
	}
	f := got.Findings[1]
	if f.Path != "u.go" || f.Line != 3 || f.Column != xByteCol || f.Rule != "demo" {
		t.Errorf("finding = %+v, want u.go:3:%d demo (the byte column, not UTF-16)", f, xByteCol)
	}
	if len(f.Related) != 3 || f.Related[1].Path != "v.go" || f.Related[1].Message != "second" {
		t.Errorf("related = %+v, want three, the second in v.go", f.Related)
	}
	if len(got.Findings[0].Related) != 0 {
		t.Errorf("a finding without related locations has related %+v", got.Findings[0].Related)
	}
	if !strings.Contains(out, "<tag> &") {
		t.Errorf("JSON escapes HTML characters in messages:\n%s", out)
	}
	if !strings.HasPrefix(out, "{\n  \"message\": ") {
		t.Errorf("JSON is not indented by two spaces:\n%s", out)
	}
}

func TestWriteEmpty(t *testing.T) {
	m := load(t, "output")
	findings, err := modcheck.Report(m, []modcheck.Rule{fixedRule("demo")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		format string
		want   *regexp.Regexp
	}{
		{modcheck.FormatText, regexp.MustCompile(`^$`)},
		{modcheck.FormatJSON, regexp.MustCompile(`^\{\n\s+"message": "0 findings",\n\s+"findings": \[\]\n\}\n$`)},
		{modcheck.FormatSARIF, regexp.MustCompile(`"results": \[\]`)},
	}
	for _, tt := range tests {
		t.Run(tt.format, func(t *testing.T) {
			var buf bytes.Buffer
			if err := modcheck.Write(&buf, m, findings, tt.format, "v1.2.3"); err != nil {
				t.Fatal(err)
			}
			if !tt.want.MatchString(buf.String()) {
				t.Errorf("empty %s output = %q, want it to match %s", tt.format, buf.String(), tt.want)
			}
		})
	}
}

func TestWriteJSONMessageCountsFindings(t *testing.T) {
	m := load(t, "output")
	one := modcheck.Finding{Pos: token.Position{Filename: filepath.Join(m.Root, "u.go"), Line: 1, Column: 1}, Message: "x"}
	findings, err := modcheck.Report(m, []modcheck.Rule{fixedRule("demo", one)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := modcheck.Write(&buf, m, findings, modcheck.FormatJSON, ""); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `"message": "1 findings"`) {
		t.Errorf("one finding is not reported as %q:\n%s", "1 findings", buf.String())
	}
}

func TestWriteRejectsAnUnknownFormat(t *testing.T) {
	m := load(t, "output")
	if err := modcheck.Write(&bytes.Buffer{}, m, nil, "yaml", ""); err == nil || !regexp.MustCompile(`^unknown output format "yaml"; use one of: text, json, sarif$`).MatchString(err.Error()) {
		t.Errorf("Write(yaml) = %v, want unknown output format", err)
	}
}

type sarifRegion struct {
	StartLine   int `json:"startLine"`
	StartColumn int `json:"startColumn"`
}

type sarifPhysical struct {
	ArtifactLocation struct {
		URI       string `json:"uri"`
		URIBaseID string `json:"uriBaseId"`
	} `json:"artifactLocation"`
	Region sarifRegion `json:"region"`
}

type sarifLog struct {
	Schema  string `json:"$schema"`
	Version string `json:"version"`
	Runs    []struct {
		ColumnKind string `json:"columnKind"`
		Tool       struct {
			Driver struct {
				Name           string `json:"name"`
				Version        string `json:"version"`
				InformationURI string `json:"informationUri"`
				Rules          []struct {
					ID               string `json:"id"`
					ShortDescription struct {
						Text string `json:"text"`
					} `json:"shortDescription"`
					HelpURI string `json:"helpUri"`
				} `json:"rules"`
			} `json:"driver"`
		} `json:"tool"`
		Results []struct {
			RuleID  string `json:"ruleId"`
			Level   string `json:"level"`
			Message struct {
				Text string `json:"text"`
			} `json:"message"`
			Suppressions json.RawMessage `json:"suppressions"`
			Locations    []struct {
				PhysicalLocation sarifPhysical `json:"physicalLocation"`
			} `json:"locations"`
			RelatedLocations []struct {
				ID               int           `json:"id"`
				PhysicalLocation sarifPhysical `json:"physicalLocation"`
				Message          struct {
					Text string `json:"text"`
				} `json:"message"`
			} `json:"relatedLocations"`
		} `json:"results"`
	} `json:"runs"`
}

func TestWriteSARIF(t *testing.T) {
	out := written(t, "output", modcheck.FormatSARIF)
	golden(t, "output.sarif", out)

	var log sarifLog
	if err := json.Unmarshal([]byte(out), &log); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out)
	}
	if log.Version != "2.1.0" || !strings.HasSuffix(log.Schema, "sarif-schema-2.1.0.json") || len(log.Runs) != 1 {
		t.Fatalf("log = version %q schema %q with %d runs, want 2.1.0, the 2.1.0 schema and one run", log.Version, log.Schema, len(log.Runs))
	}
	run := log.Runs[0]
	if run.ColumnKind != "utf16CodeUnits" {
		t.Errorf("columnKind = %q, want utf16CodeUnits", run.ColumnKind)
	}
	d := run.Tool.Driver
	if d.Name != "tricorder-module" || d.Version != "v1.2.3" || d.InformationURI != "https://github.com/jacaudi/tricorder" {
		t.Errorf("driver = %q %q %q, want tricorder-module v1.2.3 and the repository URL", d.Name, d.Version, d.InformationURI)
	}
	var ids []string
	for _, r := range d.Rules {
		ids = append(ids, r.ID)
		switch r.ID {
		case "demo":
			if r.ShortDescription.Text != "demo reports fixed findings." || r.HelpURI != "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tm-demo" {
				t.Errorf("rule demo = %q %q, want its Doc title and the RULES.md anchor", r.ShortDescription.Text, r.HelpURI)
			}
		case "ignore":
			if r.ShortDescription.Text == "" || r.HelpURI != "" {
				t.Errorf("rule ignore = %q %q, want a description and no help URI", r.ShortDescription.Text, r.HelpURI)
			}
		}
	}
	if want := []string{"demo", "quiet", "ignore"}; !slices.Equal(ids, want) {
		t.Errorf("rule ids = %q, want every registry rule, disabled ones too, then ignore: %q", ids, want)
	}

	if len(run.Results) != 2 {
		t.Fatalf("%d results, want 2", len(run.Results))
	}
	for i, r := range run.Results {
		if r.RuleID != "demo" || r.Level != "warning" || string(r.Suppressions) != "[]" {
			t.Errorf("result %d = %q level %q suppressions %s, want demo, warning and []", i, r.RuleID, r.Level, r.Suppressions)
		}
	}
	// The column is UTF-16 code units: 13, where the byte column is 16.
	r := run.Results[1]
	loc := r.Locations[0].PhysicalLocation
	if loc.ArtifactLocation.URI != "u.go" || loc.ArtifactLocation.URIBaseID != "%SRCROOT%" || loc.Region != (sarifRegion{3, xUTF16Col}) {
		t.Errorf("location = %+v, want u.go under %%SRCROOT%% at 3:%d", loc, xUTF16Col)
	}
	if got := run.Results[0].Locations[0].PhysicalLocation.Region; got != (sarifRegion{1, 1}) {
		t.Errorf("plain finding at %+v, want 1:1", got)
	}
	if len(run.Results[0].RelatedLocations) != 0 {
		t.Error("a finding without related locations has relatedLocations")
	}

	wantText := "a \"quoted\" <tag> & more; fix it\n" +
		"\t[other \\[one\\] \\\\ here](1)\n" +
		"\t[second](2)\n" +
		"\t[same line](3)"
	if r.Message.Text != wantText {
		t.Errorf("message.text = %q, want %q", r.Message.Text, wantText)
	}
	wantRel := []struct {
		id     int
		uri    string
		region sarifRegion
		text   string
	}{
		{1, "u.go", sarifRegion{5, 5}, `other [one] \ here`},
		{2, "v.go", sarifRegion{3, 5}, "second"},
		{3, "u.go", sarifRegion{3, xUTF16Col}, "same line"},
	}
	if len(r.RelatedLocations) != len(wantRel) {
		t.Fatalf("%d related locations, want %d", len(r.RelatedLocations), len(wantRel))
	}
	linked := map[int]bool{}
	for _, m := range regexp.MustCompile(`(?m)^\t\[.*\]\((\d+)\)$`).FindAllStringSubmatch(r.Message.Text, -1) {
		var id int
		if err := json.Unmarshal([]byte(m[1]), &id); err != nil {
			t.Fatal(err)
		}
		linked[id] = true
	}
	for i, w := range wantRel {
		g := r.RelatedLocations[i]
		if g.ID != w.id || g.PhysicalLocation.ArtifactLocation.URI != w.uri || g.PhysicalLocation.Region != w.region || g.Message.Text != w.text {
			t.Errorf("related %d = id %d %s %+v %q, want id %d %s %+v %q", i, g.ID, g.PhysicalLocation.ArtifactLocation.URI, g.PhysicalLocation.Region, g.Message.Text, w.id, w.uri, w.region, w.text)
		}
		if !linked[g.ID] {
			t.Errorf("related location %d has no embedded link in message.text", g.ID)
		}
	}
}

func TestWriteSARIFPathsAreRelativeToTheModuleRoot(t *testing.T) {
	var log sarifLog
	if err := json.Unmarshal([]byte(written(t, filepath.Join("output", "sub"), modcheck.FormatSARIF)), &log); err != nil {
		t.Fatal(err)
	}
	if got := log.Runs[0].Results[0].Locations[0].PhysicalLocation.ArtifactLocation.URI; got != "u.go" {
		t.Errorf("uri from a subdirectory = %q, want u.go, relative to the module root", got)
	}
}

func TestWriteJSONPathsAreRelativeToTheWorkingDirectory(t *testing.T) {
	var got jsonReport
	if err := json.Unmarshal([]byte(written(t, filepath.Join("output", "sub"), modcheck.FormatJSON)), &got); err != nil {
		t.Fatal(err)
	}
	f := got.Findings[1]
	if f.Path != "../u.go" || f.Related[1].Path != "../v.go" {
		t.Errorf("paths from a subdirectory = %q and %q, want ../u.go and ../v.go", f.Path, f.Related[1].Path)
	}
}

func TestWriteTextSortsByPrintedPath(t *testing.T) {
	// Run from output/sub, v.go prints as ../v.go and sub/sub.go as sub.go:
	// ../v.go sorts first, though the absolute path of sub/sub.go sorts before
	// v.go.
	m, err := modcheck.Load(t.Context(), filepath.Join("testdata", "output", "sub"), nil)
	if err != nil {
		t.Fatal(err)
	}
	at := func(file string) token.Position {
		return token.Position{Filename: filepath.Join(m.Root, file), Line: 1, Column: 1}
	}
	rule := fixedRule("demo",
		modcheck.Finding{Pos: at(filepath.Join("sub", "sub.go")), Message: "b"},
		modcheck.Finding{Pos: at("v.go"), Message: "a"},
	)
	findings, err := modcheck.Report(m, []modcheck.Rule{rule}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := modcheck.Write(&buf, m, findings, modcheck.FormatText, ""); err != nil {
		t.Fatal(err)
	}
	const want = "../v.go:1:1: demo: a (tricorder-module)\nsub.go:1:1: demo: b (tricorder-module)\n"
	if got := buf.String(); got != want {
		t.Errorf("text = %q, want %q", got, want)
	}
}

func TestWriteSARIFNeverFailsOnAPosition(t *testing.T) {
	m := load(t, "output")
	at := func(file string, line, col int) token.Position {
		return token.Position{Filename: filepath.Join(m.Root, file), Line: line, Column: col}
	}
	// A //line directive can name a file that does not exist, give no column,
	// or leave a position past the end of the file.
	rule := fixedRule("demo",
		modcheck.Finding{Pos: at("missing.y", 3, 0), Message: "no file, no column"},
		modcheck.Finding{Pos: at("missing.y", 4, 5), Message: "no file", Related: []modcheck.Related{{Pos: at("u.go", 3, 0), Message: "no column"}}},
		modcheck.Finding{Pos: at("u.go", 3, 0), Message: "no column"},
		modcheck.Finding{Pos: at("u.go", 99, 7), Message: "no such line"},
	)
	findings, err := modcheck.Report(m, []modcheck.Rule{rule}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := modcheck.Write(&buf, m, findings, modcheck.FormatSARIF, ""); err != nil {
		t.Fatalf("Write(sarif) = %v, want no error", err)
	}
	var log sarifLog
	if err := json.Unmarshal(buf.Bytes(), &log); err != nil {
		t.Fatal(err)
	}
	// The byte column stands in where the line cannot be read; a column below 1
	// is omitted, because SARIF columns start at 1.
	wantRegions := []sarifRegion{{3, 0}, {4, 5}, {3, 0}, {99, 7}}
	results := log.Runs[0].Results
	if len(results) != len(wantRegions) {
		t.Fatalf("%d results, want %d", len(results), len(wantRegions))
	}
	for i, w := range wantRegions {
		if got := results[i].Locations[0].PhysicalLocation.Region; got != w {
			t.Errorf("result %d region = %+v, want %+v", i, got, w)
		}
	}
	if got := results[1].RelatedLocations[0].PhysicalLocation.Region; got != (sarifRegion{3, 0}) {
		t.Errorf("related region = %+v, want line 3 with no column", got)
	}
	if strings.Contains(buf.String(), `"startColumn": 0`) {
		t.Errorf("a column below 1 is written as startColumn 0:\n%s", buf.String())
	}
}

func TestEncodeJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := modcheck.EncodeJSON(&buf, map[string]string{"message": "<a> & b"}); err != nil {
		t.Fatal(err)
	}
	if want := "{\n  \"message\": \"<a> & b\"\n}\n"; buf.String() != want {
		t.Errorf("EncodeJSON = %q, want %q: two-space indent, <, > and & as written", buf.String(), want)
	}
}

func TestFormatsListsWhatWriteRenders(t *testing.T) {
	want := []string{modcheck.FormatText, modcheck.FormatJSON, modcheck.FormatSARIF}
	if got := modcheck.Formats(); !slices.Equal(got, want) {
		t.Errorf("Formats() = %q, want %q", got, want)
	}
	m := load(t, "output")
	for _, format := range modcheck.Formats() {
		if err := modcheck.Write(&bytes.Buffer{}, m, nil, format, ""); err != nil {
			t.Errorf("Write(%s) = %v, but Formats() lists it", format, err)
		}
	}
}
