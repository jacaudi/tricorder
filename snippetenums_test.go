package tricorder

import (
	"encoding/json"
	"fmt"
	"maps"
	"strings"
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

// TestSnippetEnumsUnmarshalNames proves the snippets' UnmarshalText decodes
// each name, as a value and as a map key (go-standards §4.2).
func TestSnippetEnumsUnmarshalNames(t *testing.T) {
	tests := []struct {
		name  string
		check func() error
	}{
		{name: "health_state", check: func() error {
			var s health.State
			if err := json.Unmarshal([]byte(`"draining"`), &s); err != nil {
				return err
			}
			if s != health.Draining {
				return fmt.Errorf("decoded %v, want %v", s, health.Draining)
			}
			return nil
		}},
		{name: "validation_issue_type", check: func() error {
			var v core.ValidationIssueType
			if err := json.Unmarshal([]byte(`"missing_dependency"`), &v); err != nil {
				return err
			}
			if v != core.MissingDependency {
				return fmt.Errorf("decoded %v, want %v", v, core.MissingDependency)
			}
			return nil
		}},
		{name: "lifecycle_status_stub", check: func() error {
			var s core.LifecycleStatus
			if err := json.Unmarshal([]byte(`"destroying"`), &s); err != nil {
				return err
			}
			if s != core.Destroying {
				return fmt.Errorf("decoded %v, want %v", s, core.Destroying)
			}
			return nil
		}},
		{name: "map_key", check: func() error {
			var m map[health.State]health.State
			if err := json.Unmarshal([]byte(`{"ready":"draining"}`), &m); err != nil {
				return err
			}
			if want := map[health.State]health.State{health.Ready: health.Draining}; !maps.Equal(m, want) {
				return fmt.Errorf("decoded %v, want %v", m, want)
			}
			return nil
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.check(); err != nil {
				t.Error(err)
			}
		})
	}
}

// TestSnippetEnumsRejectBadText proves the snippets' text methods reject an
// out-of-range value and an unknown name with their own errors (go-standards
// §4.2), not a generic encoding/json type error.
func TestSnippetEnumsRejectBadText(t *testing.T) {
	tests := []struct {
		name    string
		run     func() error
		wantErr string
	}{
		{name: "marshal_out_of_range_state", run: func() error {
			_, err := json.Marshal(health.State(99))
			return err
		}, wantErr: "invalid state 99"},
		{name: "marshal_out_of_range_issue_type", run: func() error {
			_, err := json.Marshal(core.ValidationIssueType(99))
			return err
		}, wantErr: "invalid validation issue type 99"},
		{name: "marshal_out_of_range_stub", run: func() error {
			_, err := json.Marshal(core.LifecycleStatus(99))
			return err
		}, wantErr: "invalid lifecycle status 99"},
		{name: "unmarshal_unknown_state", run: func() error {
			var s health.State
			return s.UnmarshalText([]byte("bogus"))
		}, wantErr: `unknown state "bogus"`},
		{name: "unmarshal_unknown_issue_type", run: func() error {
			var v core.ValidationIssueType
			return v.UnmarshalText([]byte("bogus"))
		}, wantErr: `unknown validation issue type "bogus"`},
		{name: "unmarshal_unknown_stub", run: func() error {
			var s core.LifecycleStatus
			return s.UnmarshalText([]byte("bogus"))
		}, wantErr: `unknown lifecycle status "bogus"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.run()
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) { //nolint:tricorder // errstrcmp: the message text is the contract under test
				t.Errorf("error = %v, want one containing %q", err, tt.wantErr)
			}
		})
	}
}
