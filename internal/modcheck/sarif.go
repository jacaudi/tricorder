package modcheck

import (
	"bytes"
	"fmt"
	"go/token"
	"io"
	"net/url"
	"strings"
	"unicode/utf16"

	"github.com/jacaudi/tricorder/internal/rulesurl"
)

const (
	sarifSchema = "https://docs.oasis-open.org/sarif/sarif/v2.1.0/errata01/os/schemas/sarif-schema-2.1.0.json"
	repoURL     = "https://github.com/jacaudi/tricorder"
	// ignoreTitle is the ignore rule's description: it has no registry entry.
	ignoreTitle = "reports a //tricorder:ignore directive that names no rule, gives no reason or names an unknown rule."
)

type sarifText struct {
	Text string `json:"text"`
}

type sarifPhysical struct {
	ArtifactLocation struct {
		URI       string `json:"uri"`
		URIBaseID string `json:"uriBaseId"`
	} `json:"artifactLocation"`
	Region struct {
		StartLine   int `json:"startLine"`
		StartColumn int `json:"startColumn,omitzero"`
	} `json:"region"`
}

type sarifLocation struct {
	ID               int           `json:"id,omitzero"`
	PhysicalLocation sarifPhysical `json:"physicalLocation"`
	Message          sarifText     `json:"message,omitzero"`
}

type sarifResult struct {
	RuleID           string          `json:"ruleId"`
	Level            string          `json:"level"`
	Message          sarifText       `json:"message"`
	Locations        []sarifLocation `json:"locations"`
	RelatedLocations []sarifLocation `json:"relatedLocations,omitempty"`
	// Suppressions is always the empty array, never null or absent: SARIF reads
	// that as "not suppressed" (staticcheck emits it too).
	Suppressions [0]struct{} `json:"suppressions"`
}

type sarifRule struct {
	ID               string    `json:"id"`
	ShortDescription sarifText `json:"shortDescription"`
	HelpURI          string    `json:"helpUri,omitempty"`
}

type sarifRun struct {
	Tool struct {
		Driver struct {
			Name           string      `json:"name"`
			Version        string      `json:"version"`
			InformationURI string      `json:"informationUri"`
			Rules          []sarifRule `json:"rules"`
		} `json:"driver"`
	} `json:"tool"`
	ColumnKind string        `json:"columnKind"`
	Results    []sarifResult `json:"results"`
}

type sarifLog struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}

// writeSARIF writes one SARIF 2.1.0 log with one run: the registry's rules and
// ignore, then a result per finding (D237, D252).
func writeSARIF(w io.Writer, m *Module, findings []Finding, version string) error {
	run := sarifRun{ColumnKind: "utf16CodeUnits", Results: make([]sarifResult, 0, len(findings))}
	run.Tool.Driver.Name = ToolName
	run.Tool.Driver.Version = version
	run.Tool.Driver.InformationURI = repoURL
	for _, r := range m.rules {
		run.Tool.Driver.Rules = append(run.Tool.Driver.Rules, sarifRule{
			ID:               r.Name,
			ShortDescription: sarifText{r.Title()},
			HelpURI:          rulesurl.TM(r.Name),
		})
	}
	run.Tool.Driver.Rules = append(run.Tool.Driver.Rules, sarifRule{ID: ruleIgnore, ShortDescription: sarifText{ignoreTitle}})
	for _, f := range findings {
		run.Results = append(run.Results, m.sarifResult(f))
	}
	return EncodeJSON(w, sarifLog{Schema: sarifSchema, Version: "2.1.0", Runs: []sarifRun{run}})
}

// sarifResult converts a finding. GitHub code scanning and the VS Code SARIF
// viewer do not show relatedLocations, so each related location is also linked
// from the message, on its own line (SARIF 2.1.0 §3.11.6, as staticcheck does).
func (m *Module) sarifResult(f Finding) sarifResult {
	res := sarifResult{RuleID: f.Rule, Level: "warning", Locations: []sarifLocation{m.sarifLocation(f.Pos)}}
	var text strings.Builder
	text.WriteString(f.Message)
	escape := strings.NewReplacer(`\`, `\\`, `[`, `\[`, `]`, `\]`)
	for i, r := range f.Related {
		rl := m.sarifLocation(r.Pos)
		rl.ID = i + 1 // ids start at 1: 0 would be dropped as a zero value
		rl.Message = sarifText{r.Message}
		res.RelatedLocations = append(res.RelatedLocations, rl)
		fmt.Fprintf(&text, "\n\t[%s](%d)", escape.Replace(r.Message), rl.ID)
	}
	res.Message = sarifText{text.String()}
	return res
}

// sarifLocation converts pos: the file relative to the module root, the
// column from Go's byte column to UTF-16 code units, the unit columnKind
// names. It never fails: a position is only a hint, and the output must not
// depend on the file it names being readable.
func (m *Module) sarifLocation(pos token.Position) sarifLocation {
	var loc sarifLocation
	loc.PhysicalLocation.ArtifactLocation.URI = (&url.URL{Path: m.relTo(m.Root, pos.Filename)}).String()
	loc.PhysicalLocation.ArtifactLocation.URIBaseID = "%SRCROOT%"
	loc.PhysicalLocation.Region.StartLine = pos.Line
	loc.PhysicalLocation.Region.StartColumn = m.utf16Column(pos)
	return loc
}

// utf16Column converts pos.Column, a 1-based byte column, to a 1-based count
// of UTF-16 code units, reading the source line from the file on disk. A
// column below 1 (a //line directive without one) is 0, which the output
// omits, since SARIF columns start at 1. When the line cannot be read (the
// file is missing, or shorter than the line) the byte column stands in.
func (m *Module) utf16Column(pos token.Position) int {
	if pos.Column < 1 {
		return 0
	}
	src, err := m.source(pos.Filename)
	if err != nil {
		return pos.Column
	}
	line := src
	for n := pos.Line; n > 1; n-- {
		_, rest, ok := bytes.Cut(line, []byte("\n"))
		if !ok {
			return pos.Column
		}
		line = rest
	}
	line, _, _ = bytes.Cut(line, []byte("\n"))
	prefix := line[:min(pos.Column-1, len(line))]
	return 1 + len(utf16.Encode([]rune(string(prefix))))
}
