package tricorder

import (
	"encoding"
	"encoding/json"
	"reflect"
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
		name string
		give string
		dst  any // a pointer to the zero value json.Unmarshal fills
		want any
	}{
		{name: "health_state", give: `"draining"`, dst: new(health.State), want: health.Draining},
		{name: "validation_issue_type", give: `"missing_dependency"`, dst: new(core.ValidationIssueType), want: core.MissingDependency},
		{name: "lifecycle_status_stub", give: `"destroying"`, dst: new(core.LifecycleStatus), want: core.Destroying},
		{name: "map_key", give: `{"ready":"draining"}`, dst: &map[health.State]health.State{}, want: map[health.State]health.State{health.Ready: health.Draining}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := json.Unmarshal([]byte(tt.give), tt.dst); err != nil {
				t.Fatalf("json.Unmarshal(%s) error = %v", tt.give, err)
			}
			if got := reflect.ValueOf(tt.dst).Elem().Interface(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("json.Unmarshal(%s) decoded %v, want %v", tt.give, got, tt.want)
			}
		})
	}
}

// TestSnippetEnumsRejectBadText proves the snippets' text methods reject an
// out-of-range value and an unknown name with their own errors (go-standards
// §4.2), not a generic encoding/json type error.
func TestSnippetEnumsRejectBadText(t *testing.T) {
	marshals := []struct {
		name    string
		give    any
		wantErr string
	}{
		{name: "marshal_out_of_range_state", give: health.State(99), wantErr: "invalid state 99"},
		{name: "marshal_out_of_range_issue_type", give: core.ValidationIssueType(99), wantErr: "invalid validation issue type 99"},
		{name: "marshal_out_of_range_stub", give: core.LifecycleStatus(99), wantErr: "invalid lifecycle status 99"},
	}
	for _, tt := range marshals {
		t.Run(tt.name, func(t *testing.T) {
			_, err := json.Marshal(tt.give)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) { //nolint:tricorder // errstrcmp: the message text is the contract under test
				t.Errorf("json.Marshal(%v) error = %v, want one containing %q", tt.give, err, tt.wantErr)
			}
		})
	}
	unmarshals := []struct {
		name    string
		dst     encoding.TextUnmarshaler
		wantErr string
	}{
		{name: "unmarshal_unknown_state", dst: new(health.State), wantErr: `unknown state "bogus"`},
		{name: "unmarshal_unknown_issue_type", dst: new(core.ValidationIssueType), wantErr: `unknown validation issue type "bogus"`},
		{name: "unmarshal_unknown_stub", dst: new(core.LifecycleStatus), wantErr: `unknown lifecycle status "bogus"`},
	}
	for _, tt := range unmarshals {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.dst.UnmarshalText([]byte("bogus"))
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) { //nolint:tricorder // errstrcmp: the message text is the contract under test
				t.Errorf("UnmarshalText(\"bogus\") error = %v, want one containing %q", err, tt.wantErr)
			}
		})
	}
}
