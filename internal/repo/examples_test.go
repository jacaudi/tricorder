package repo

import (
	"encoding/json"
	"reflect"
	"testing"
)

// TestExampleMCPJSONParses holds docs/examples/mcp.json to the generic MCP client form
// that starts tricorder mcp over stdio.
func TestExampleMCPJSONParses(t *testing.T) {
	type server struct {
		Command string   `json:"command"`
		Args    []string `json:"args"`
	}
	var got struct {
		MCPServers map[string]server `json:"mcpServers"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "docs/examples/mcp.json")), &got); err != nil {
		t.Fatalf("parse docs/examples/mcp.json: %v", err)
	}
	if want := map[string]server{"tricorder": {"tricorder", []string{"mcp"}}}; !reflect.DeepEqual(got.MCPServers, want) {
		t.Errorf("mcpServers = %+v, want %+v", got.MCPServers, want)
	}
}
