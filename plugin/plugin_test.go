package plugin

import (
	"strconv"
	"strings"
	"testing"

	"github.com/golangci/plugin-module-register/register"

	"github.com/jacaudi/tricorder/internal/analyzers/libloglevel"
)

func TestNewAcceptsMissingSettings(t *testing.T) {
	p, err := New(nil)
	if err != nil {
		t.Fatalf("New(nil) error = %v, want nil", err)
	}
	if got := p.GetLoadMode(); got != register.LoadModeTypesInfo {
		t.Errorf("GetLoadMode() = %q, want %q", got, register.LoadModeTypesInfo)
	}
	if _, err := p.BuildAnalyzers(); err != nil {
		t.Errorf("BuildAnalyzers() error = %v, want nil", err)
	}
}

func TestNewRejectsUnknownSettingsKey(t *testing.T) {
	_, err := New(map[string]any{"disabel": []any{"ctxname"}})
	if err == nil {
		t.Fatal(`New({"disabel": ...}) error = nil, want an error`)
	}
	if !strings.Contains(err.Error(), "disabel") { //nolint:tricorder // errstrcmp: the message text is the contract under test
		t.Errorf("New error = %q, want it to name the unknown key", err)
	}
}

func TestBuildAnalyzersSetsApplication(t *testing.T) {
	for _, want := range []bool{true, false} {
		p, err := New(map[string]any{"application": want})
		if err != nil {
			t.Fatalf("New error = %v, want nil", err)
		}
		if _, err := p.BuildAnalyzers(); err != nil {
			t.Fatalf("BuildAnalyzers() error = %v, want nil", err)
		}
		if got := libloglevel.Analyzer.Flags.Lookup("application").Value.String(); got != strconv.FormatBool(want) {
			t.Errorf("application %v: libloglevel flag = %s, want %v", want, got, want)
		}
	}
}

func TestBuildAnalyzersRejectsUnknownRule(t *testing.T) {
	p, err := New(map[string]any{"disable": []any{"nosuchrule"}})
	if err != nil {
		t.Fatalf("New error = %v, want nil", err)
	}
	if _, err := p.BuildAnalyzers(); err == nil {
		t.Error("BuildAnalyzers() error = nil, want an error for an unknown rule")
	}
}

func TestPluginIsRegistered(t *testing.T) {
	if _, err := register.GetPlugin(Name); err != nil {
		t.Errorf("register.GetPlugin(%q) error = %v, want the plugin registered by init", Name, err)
	}
}
