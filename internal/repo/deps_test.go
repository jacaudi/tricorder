package repo

import (
	"go/build"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

var codeSpan = regexp.MustCompile("`([^`]+)`")

// TestBannedTableCoversDepguard checks that every pkg: of a depguard deny list
// in config/golangci.yml has a row in the Banned libraries table of
// go-standards §10.2, and every row not marked planned has a pkg:, so the table
// and the config cannot drift.
func TestBannedTableCoversDepguard(t *testing.T) {
	var cfg struct {
		Linters struct {
			Settings struct {
				Depguard struct {
					Rules map[string]struct {
						Deny []struct {
							Pkg string `yaml:"pkg"`
						} `yaml:"deny"`
					} `yaml:"rules"`
				} `yaml:"depguard"`
			} `yaml:"settings"`
		} `yaml:"linters"`
	}
	if err := yaml.Unmarshal([]byte(readFile(t, "config/golangci.yml")), &cfg); err != nil {
		t.Fatalf("parse config/golangci.yml: %v", err)
	}
	banned := bannedLibraries(t, readFile(t, standardsDoc))
	denied := map[string]bool{}
	for name, rule := range cfg.Linters.Settings.Depguard.Rules {
		for _, d := range rule.Deny {
			// depguard matches a prefix: log$ is exactly log, github.com/swaggo/ the swaggo tree.
			pkg := strings.TrimSuffix(strings.TrimSuffix(d.Pkg, "$"), "/")
			denied[pkg] = true
			if _, ok := banned[pkg]; !ok {
				t.Errorf("depguard rule %s denies %q, which has no row in the Banned libraries table of %s", name, d.Pkg, standardsDoc)
			}
		}
	}
	if len(denied) == 0 {
		t.Fatal("config/golangci.yml has no depguard deny entries")
	}
	for lib, planned := range banned {
		if !planned && !denied[lib] {
			t.Errorf("the Banned libraries table of %s lists %q, which no depguard rule in config/golangci.yml denies; deny it or mark the row planned", standardsDoc, lib)
		}
	}
}

// TestBannedRowsNameApprovedReplacement checks that the replacement column of
// every row of the Banned libraries table of go-standards §10.2 names an
// approved replacement: a standard-library package (alone or qualifying an
// identifier, as in fmt.Errorf) or a library with a row in the Allowed
// libraries table of §10.1. A row in idiomOnly may instead cite sections of
// the standard, each of which must exist.
func TestBannedRowsNameApprovedReplacement(t *testing.T) {
	doc := readFile(t, standardsDoc)
	allowed := map[string]bool{}
	for _, line := range tableLines(t, doc, "### 10.1 Allowed Libraries") {
		for _, m := range codeSpan.FindAllStringSubmatch(strings.Split(line, "|")[1], -1) {
			allowed[m[1]] = true
		}
	}
	sections := sectionNumbers(doc)
	// The first two lines are the header and its separator.
	for _, line := range tableLines(t, doc, "### 10.2 Banned Libraries")[2:] {
		lib, replacement, ok := bannedRowCells(line)
		if !ok {
			t.Errorf("the Banned libraries table of %s has a row with no replacement cell: %q", standardsDoc, line)
			continue
		}
		if !replacementApproved(lib, replacement, allowed, sections) {
			t.Errorf("the Banned libraries row for %s names no approved replacement (a standard-library package, an Allowed libraries row, or for an idiomOnly row an existing section) in %q", strings.TrimSpace(lib), strings.TrimSpace(replacement))
		}
	}
}

func TestBannedRowCells(t *testing.T) {
	tests := []struct {
		name, line, wantLib, wantReplacement string
		wantOK                               bool
	}{
		{"full_row", "| `log` | Logging | `log/slog` | Go release | Active |\n", " `log` ", " `log/slog` ", true},
		{"no_replacement_cell", "| `log` | Logging\n", "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lib, replacement, ok := bannedRowCells(tt.line)
			if lib != tt.wantLib || replacement != tt.wantReplacement || ok != tt.wantOK {
				t.Errorf("bannedRowCells(%q) = %q, %q, %v, want %q, %q, %v", tt.line, lib, replacement, ok, tt.wantLib, tt.wantReplacement, tt.wantOK)
			}
		})
	}
}

// bannedRowCells returns the library and replacement cells of a Banned
// libraries table line, ok false when it has no replacement cell.
func bannedRowCells(line string) (lib, replacement string, ok bool) {
	cells := strings.Split(line, "|")
	if len(cells) < 4 {
		return "", "", false
	}
	return cells[1], cells[3], true
}

func TestReplacementApproved(t *testing.T) {
	sections := map[string]bool{"16": true}
	tests := []struct {
		name, lib, replacement string
		want                   bool
	}{
		{"listed_section_exists", "`go.uber.org/dig`", "manual constructor wiring (§16)", true},
		{"listed_section_missing", "`go.uber.org/dig`", "manual constructor wiring (§99)", false},
		{"unlisted_section_only", "`github.com/samber/mo`", "a pattern (§16)", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := replacementApproved(tt.lib, tt.replacement, nil, sections); got != tt.want {
				t.Errorf("replacementApproved(%q, %q) = %v, want %v", tt.lib, tt.replacement, got, tt.want)
			}
		})
	}
}

// idiomOnly lists the banned libraries whose replacement may be a pattern this
// standard specifies by section, each with why no library replaces it.
var idiomOnly = map[string]string{
	"go.uber.org/dig": "no library exists; the standard is a pattern: pass dependencies to constructors",
}

var sectionRef = regexp.MustCompile(`§(\d+(?:\.\d+)?)`)

// replacementApproved reports whether replacement, the replacement cell of the
// Banned row whose library cell is lib, names a standard-library package or an
// allowed library or, for a row in idiomOnly, only sections that are keys of
// sections.
func replacementApproved(lib, replacement string, allowed, sections map[string]bool) bool {
	if slices.ContainsFunc(codeSpan.FindAllStringSubmatch(replacement, -1), func(m []string) bool {
		return allowed[m[1]] || isStdlib(m[1])
	}) {
		return true
	}
	m := codeSpan.FindStringSubmatch(lib)
	if len(m) < 2 || idiomOnly[m[1]] == "" {
		return false
	}
	refs := sectionRef.FindAllStringSubmatch(replacement, -1)
	return len(refs) > 0 && !slices.ContainsFunc(refs, func(r []string) bool { return !sections[r[1]] })
}

// sectionNumbers returns the first word of each of doc's headings, a trailing
// dot trimmed: 16 for "## 16. Open Questions", 10.2 for "### 10.2 Banned".
func sectionNumbers(doc string) map[string]bool {
	numbers := map[string]bool{}
	for _, title := range markdownHeadings(doc) {
		first, _, _ := strings.Cut(title, " ")
		numbers[strings.TrimSuffix(first, ".")] = true
	}
	return numbers
}

// isStdlib reports whether span is a standard-library package path, or one
// qualifying an identifier (fmt.Errorf, errors.Join). Commands such as cmd/go
// are not packages a program imports.
func isStdlib(span string) bool {
	dir, last := path.Split(span)
	last, _, _ = strings.Cut(last, ".")
	pkg, err := build.Default.Import(dir+last, "", 0)
	return err == nil && pkg.Goroot && !pkg.IsCommand()
}

// bannedLibraries returns the code spans in the first cell of each row of the
// doc's Banned libraries table, a trailing /* trimmed, each mapped to whether
// its row is marked planned.
func bannedLibraries(t *testing.T, doc string) map[string]bool {
	t.Helper()
	banned := map[string]bool{}
	for _, line := range tableLines(t, doc, "### 10.2 Banned Libraries") {
		planned := strings.Contains(line, "planned")
		for _, m := range codeSpan.FindAllStringSubmatch(strings.Split(line, "|")[1], -1) {
			banned[strings.TrimSuffix(m[1], "/*")] = planned
		}
	}
	if len(banned) == 0 {
		t.Fatalf("the Banned libraries table of %s names no library", standardsDoc)
	}
	return banned
}

// tableLines returns the lines of the first table under heading in doc, its
// header and separator lines first.
func tableLines(t *testing.T, doc, heading string) []string {
	t.Helper()
	_, section, ok := strings.Cut(doc, "\n"+heading+"\n")
	if !ok {
		t.Fatalf("%s has no %s heading", standardsDoc, heading)
	}
	var table []string
	for line := range strings.Lines(section) {
		if !strings.HasPrefix(line, "|") {
			if table != nil {
				break
			}
			continue
		}
		table = append(table, line)
	}
	if len(table) < 3 {
		t.Fatalf("%s has no table with rows under %s", standardsDoc, heading)
	}
	return table
}
