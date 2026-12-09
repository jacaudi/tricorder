package skillserver

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func newHTTPServer(t *testing.T) *httptest.Server {
	t.Helper()
	ts := httptest.NewServer(HTTPHandler(newTestServer(t, specFS()), nil))
	t.Cleanup(ts.Close)
	return ts
}

func TestStreamableHTTPSession(t *testing.T) {
	ts := newHTTPServer(t)
	c := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "v0"}, nil)
	registerSkillMethods(t, c)
	cs, err := c.Connect(t.Context(), &mcp.StreamableClientTransport{Endpoint: ts.URL}, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() {
		if err := cs.Close(); err != nil {
			t.Error(err)
		}
	})

	if _, ok := cs.InitializeResult().Capabilities.Extensions[extensionID]; !ok {
		t.Errorf("server/discover capabilities = %+v, want the skills extension", cs.InitializeResult().Capabilities)
	}
	list, err := call(t, cs, "skills/list", rawParams{})
	if err != nil {
		t.Fatalf("skills/list: %v", err)
	}
	if entries, _ := list["skills"].([]any); len(entries) != 1 {
		t.Errorf("skills/list = %v, want one skill", list)
	}
	got, err := call(t, cs, "skills/get", rawParams{URI: "skill://pdf-processing/SKILL.md"})
	if err != nil {
		t.Fatalf("skills/get: %v", err)
	}
	if !reflect.DeepEqual(got["skill"], mustJSON(t, pdfEntryJSON)) {
		t.Errorf("skills/get skill = %v, want %s", got["skill"], pdfEntryJSON)
	}
	res, err := cs.ReadResource(t.Context(), &mcp.ReadResourceParams{URI: "skill://pdf-processing/templates/invoice.md"})
	if err != nil {
		t.Fatalf("resources/read: %v", err)
	}
	if res.Contents[0].Text != invoiceMD {
		t.Errorf("resources/read text = %q, want %q", res.Contents[0].Text, invoiceMD)
	}
}

// newPost builds one request the way the specification shows it, with the per-request
// metadata of protocol 2026-07-28.
func newPost(t *testing.T, ts *httptest.Server, method, extraParams string) *http.Request {
	t.Helper()
	body := `{"jsonrpc":"2.0","id":4,"method":"` + method + `","params":{` + extraParams + `"_meta":{
		"io.modelcontextprotocol/protocolVersion":"2026-07-28",
		"io.modelcontextprotocol/clientInfo":{"name":"ExampleClient","version":"1.0.0"},
		"io.modelcontextprotocol/clientCapabilities":{}}}}`
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, ts.URL, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Mcp-Protocol-Version", "2026-07-28")
	req.Header.Set("Mcp-Method", method)
	if method == "resources/read" {
		req.Header.Set("Mcp-Name", "skill://pdf-processing/SKILL.md")
	}
	return req
}

// post sends newPost's request and returns the response and its decoded message.
func post(t *testing.T, ts *httptest.Server, method, extraParams string) (status int, sessionID string, msg map[string]any) {
	t.Helper()
	resp, err := ts.Client().Do(newPost(t, ts, method, extraParams))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck // read-only
	if err := json.NewDecoder(resp.Body).Decode(&msg); err != nil {
		t.Fatalf("%s: decode: %v", method, err)
	}
	return resp.StatusCode, resp.Header.Get("Mcp-Session-Id"), msg
}

// TestStreamableHTTPWire holds every result that carries cache fields to the base
// protocol's CacheableResult: resultType complete, ttlMs and cacheScope, and no
// session header from a stateless server.
func TestStreamableHTTPWire(t *testing.T) {
	ts := newHTTPServer(t)
	tests := []struct {
		name   string
		method string
		params string
	}{
		{"discover", "server/discover", ""},
		{"skills-list", "skills/list", ""},
		{"skills-get", "skills/get", `"uri":"skill://pdf-processing/SKILL.md",`},
		{"resources-list", "resources/list", ""},
		{"resources-read", "resources/read", `"uri":"skill://pdf-processing/SKILL.md",`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, sessionID, msg := post(t, ts, tt.method, tt.params)
			if status != http.StatusOK {
				t.Fatalf("status = %d, want 200: %v", status, msg)
			}
			if id := sessionID; id != "" {
				t.Errorf("Mcp-Session-Id = %q, want none from a stateless server", id)
			}
			r, _ := msg["result"].(map[string]any)
			if msg["id"] != float64(4) || r["resultType"] != "complete" || r["ttlMs"] != float64(300000) || r["cacheScope"] != "public" {
				t.Errorf("response = %v, want id 4, resultType complete, ttlMs 300000, cacheScope public", msg)
			}
		})
	}
}

func TestStreamableHTTPUnknownSkillIsInvalidParams(t *testing.T) {
	ts := newHTTPServer(t)
	_, _, msg := post(t, ts, "skills/get", `"uri":"skill://acme/billing/chargebacks/SKILL.md",`)
	errObj, _ := msg["error"].(map[string]any)
	if errObj["code"] != float64(-32602) || errObj["message"] != "No skill is served at skill://acme/billing/chargebacks/SKILL.md" {
		t.Errorf("response = %v, want the specification's -32602 error", msg)
	}
}

// The base protocol's Streamable HTTP section requires a server to validate Origin:
// a request that carries an invalid one is answered 403. A client that is not a
// browser sends no Origin and is served.
func TestStreamableHTTPValidatesOrigin(t *testing.T) {
	ts := newHTTPServer(t)
	tests := []struct {
		name   string
		header string
		value  string
		want   int
	}{
		{"no-origin-is-a-non-browser-client", "", "", http.StatusOK},
		{"same-origin", "Origin", ts.URL, http.StatusOK},
		{"cross-origin", "Origin", "https://evil.example", http.StatusForbidden},
		{"cross-site-fetch-metadata", "Sec-Fetch-Site", "cross-site", http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := newPost(t, ts, "skills/list", "")
			if tt.header != "" {
				req.Header.Set(tt.header, tt.value)
			}
			resp, err := ts.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close() //nolint:errcheck // read-only
			if resp.StatusCode != tt.want {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.want)
			}
		})
	}
}
