package modcheck

import (
	"encoding/json"
	"fmt"
	"go/token"
	"io"
	"strings"
)

// The output formats Write renders (D237).
const (
	FormatText  = "text"
	FormatJSON  = "json"
	FormatSARIF = "sarif"
)

// Formats returns the output formats Write renders, in the order help lists them.
func Formats() []string { return []string{FormatText, FormatJSON, FormatSARIF} }

// ToolName names tricorder module's findings: the suffix of a text finding and
// SARIF's tool.driver.name. It keeps the old binary's name so finding output and
// SARIF stay stable across the move to cmd/tricorder.
const ToolName = "tricorder-module"

// Write renders findings, as Report returned them, to w in the given format:
// text, JSON or SARIF 2.1.0 (D237, D252). version is the tool version SARIF
// names in tool.driver.version; the other formats ignore it. Text and JSON
// paths are relative to the working directory, SARIF's to the module root.
func Write(w io.Writer, m *Module, findings []Finding, format, version string) error { //nolint:tricorder // strenum: format is the --format flag's value, which Write validates
	switch format {
	case FormatText:
		return writeText(w, m, findings)
	case FormatJSON:
		return writeJSON(w, m, findings)
	case FormatSARIF:
		return writeSARIF(w, m, findings, version)
	}
	return fmt.Errorf("unknown output format %q; use one of: %s", format, strings.Join(Formats(), ", "))
}

// where prints pos as path:line:col with the path relative to the working
// directory.
func (m *Module) where(pos token.Position) string {
	return fmt.Sprintf("%s:%d:%d", m.relTo(m.WorkDir, pos.Filename), pos.Line, pos.Column)
}

// writeText writes one line per finding, then one tab-indented line per
// related location.
func writeText(w io.Writer, m *Module, findings []Finding) error {
	var b strings.Builder
	for _, f := range findings {
		fmt.Fprintf(&b, "%s: %s: %s (%s)\n", m.where(f.Pos), f.Rule, f.Message, ToolName)
		for _, r := range f.Related {
			fmt.Fprintf(&b, "\t%s: %s\n", m.where(r.Pos), r.Message)
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

type jsonRelated struct {
	Path    string `json:"path"`
	Line    int    `json:"line"`
	Column  int    `json:"column"`
	Message string `json:"message"`
}

type jsonFinding struct {
	Path    string        `json:"path"`
	Line    int           `json:"line"`
	Column  int           `json:"column"`
	Rule    string        `json:"rule"`
	Message string        `json:"message"`
	Related []jsonRelated `json:"related,omitempty"`
}

type jsonReport struct {
	Message  string        `json:"message"`
	Findings []jsonFinding `json:"findings"`
}

// writeJSON writes the findings as one JSON object; findings is [], never
// null, when there are none.
func writeJSON(w io.Writer, m *Module, findings []Finding) error {
	out := jsonReport{Message: fmt.Sprintf("%d findings", len(findings)), Findings: make([]jsonFinding, 0, len(findings))}
	for _, f := range findings {
		jf := jsonFinding{
			Path: m.relTo(m.WorkDir, f.Pos.Filename), Line: f.Pos.Line, Column: f.Pos.Column,
			Rule: f.Rule, Message: f.Message,
		}
		for _, r := range f.Related {
			jf.Related = append(jf.Related, jsonRelated{
				Path: m.relTo(m.WorkDir, r.Pos.Filename), Line: r.Pos.Line, Column: r.Pos.Column, Message: r.Message,
			})
		}
		out.Findings = append(out.Findings, jf)
	}
	return EncodeJSON(w, out)
}

// EncodeJSON writes v as JSON indented by two spaces, with <, > and & left as
// written: messages hold <rule> and the like. It is the one JSON wire format of
// the command: Write and the command's failure and version output all use it.
func EncodeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}
