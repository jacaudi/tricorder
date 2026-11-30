package repo

import (
	"regexp"
	"strings"
	"testing"

	"sigs.k8s.io/yaml"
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
							Pkg string `json:"pkg"`
						} `json:"deny"`
					} `json:"rules"`
				} `json:"depguard"`
			} `json:"settings"`
		} `json:"linters"`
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

// bannedLibraries returns the code spans in the first cell of each row of the
// doc's Banned libraries table, a trailing /* trimmed, each mapped to whether
// its row is marked planned.
func bannedLibraries(t *testing.T, doc string) map[string]bool {
	t.Helper()
	_, table, ok := strings.Cut(doc, "\n### 10.2 Banned libraries\n")
	if !ok {
		t.Fatalf("%s has no ### 10.2 Banned libraries heading", standardsDoc)
	}
	banned := map[string]bool{}
	inTable := false
	for line := range strings.Lines(table) {
		if !strings.HasPrefix(line, "|") {
			if inTable {
				break
			}
			continue
		}
		inTable = true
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
