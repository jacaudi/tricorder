package plugin

import (
	"strings"
	"testing"

	"github.com/golangci/plugin-module-register/register"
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
