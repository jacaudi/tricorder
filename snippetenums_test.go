package tricorder

import (
	"encoding/json"
	"testing"

	"github.com/jacaudi/tricorder/docs/proposed/snippets/core"
	"github.com/jacaudi/tricorder/docs/proposed/snippets/health"
)

// TestSnippetEnumsMarshalAsNames proves go-standards §4.2 in its own reference
// code: the snippets' iota enums marshal to their names, as values and as map
// keys (Phase 3 design §10.4, §10.5).
func TestSnippetEnumsMarshalAsNames(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  string
	}{
		{name: "health_state", value: health.Ready, want: `"ready"`},
		{name: "validation_issue_type", value: core.MissingDependency, want: `"missing_dependency"`},
		{name: "lifecycle_status_stub", value: core.Active, want: `"active"`},
		{name: "map_key", value: map[health.State]health.State{health.Ready: health.Draining}, want: `{"ready":"draining"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.value)
			if err != nil {
				t.Fatalf("json.Marshal(%v) error = %v", tt.value, err)
			}
			if string(got) != tt.want {
				t.Errorf("json.Marshal(%v) = %s, want %s", tt.value, got, tt.want)
			}
		})
	}
}

// TestSnippetEnumsRejectBadText proves the snippets' text methods reject an
// out-of-range value and an unknown name (go-standards §4.2).
func TestSnippetEnumsRejectBadText(t *testing.T) {
	tests := []struct {
		name string
		run  func() error
	}{
		{name: "marshal_out_of_range_state", run: func() error {
			_, err := json.Marshal(health.State(99))
			return err
		}},
		{name: "marshal_out_of_range_issue_type", run: func() error {
			_, err := json.Marshal(core.ValidationIssueType(99))
			return err
		}},
		{name: "unmarshal_unknown_state", run: func() error {
			var s health.State
			return json.Unmarshal([]byte(`"bogus"`), &s)
		}},
		{name: "unmarshal_unknown_issue_type", run: func() error {
			var v core.ValidationIssueType
			return json.Unmarshal([]byte(`"bogus"`), &v)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.run(); err == nil {
				t.Errorf("%s: error = nil, want an error", tt.name)
			}
		})
	}
}
