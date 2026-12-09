package skillserver

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/jacaudi/tricorder/internal/skills"
)

// The skills/list entry the MCP Skills extension publishes for pdfSkillMD and its
// templates ("Example Message Flow").
const pdfEntryJSON = `{
  "uri": "skill://pdf-processing/SKILL.md",
  "frontmatter": {"name": "pdf-processing", "description": "Extract, fill, and assemble PDF documents"},
  "resources": [
    {"uri": "skill://pdf-processing/SKILL.md", "digest": "sha256:99b737495721155ece826d57521e2d66141ebdc1344a400487481ea2642ab19e", "size": 151},
    {"uri": "skill://pdf-processing/templates/invoice.md", "digest": "sha256:61f4ea6d2c75fde1b4977219e7e3107d491c3c26aefb6686e84d6281c088d9ee", "size": 29},
    {"uri": "skill://pdf-processing/templates/purchase-order.md", "digest": "sha256:f2ff774b1737ff3dec81c47946f9976f18a1a9f69dda0a81f22eabd95173c158", "size": 35}
  ]
}`

// rawParams carries the params of both skills/ methods.
type rawParams struct {
	mcp.ParamsBase

	URI    string `json:"uri,omitempty"`
	Cursor string `json:"cursor,omitempty"`
}

// rawResult keeps the result exactly as it arrived on the wire.
type rawResult struct {
	mcp.ResultBase

	body map[string]any
}

func (r *rawResult) UnmarshalJSON(b []byte) error { return json.Unmarshal(b, &r.body) }

// newClient connects a client that can call skills/list and skills/get to srv over
// an in-memory transport, the stdio transport's framing without a process.
func newClient(t *testing.T, srv *mcp.Server) *mcp.ClientSession {
	t.Helper()
	ct, st := mcp.NewInMemoryTransports()
	ss, err := srv.Connect(t.Context(), st, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	t.Cleanup(func() {
		if err := ss.Close(); err != nil {
			t.Error(err)
		}
	})
	c := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "v0"}, nil)
	registerSkillMethods(t, c)
	cs, err := c.Connect(t.Context(), ct, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() {
		if err := cs.Close(); err != nil {
			t.Error(err)
		}
	})
	return cs
}

func registerSkillMethods(t *testing.T, c *mcp.Client) {
	t.Helper()
	for _, m := range []string{"skills/list", "skills/get"} {
		if err := mcp.AddSendingCustomMethod[*rawParams, *rawResult](c, m); err != nil {
			t.Fatalf("register %s: %v", m, err)
		}
	}
}

func call(t *testing.T, cs *mcp.ClientSession, method string, p rawParams) (map[string]any, error) {
	t.Helper()
	res, err := mcp.CallCustomMethod[*rawParams, *rawResult](t.Context(), cs, method, &p)
	if err != nil {
		return nil, err
	}
	return res.body, nil
}

func newTestServer(t *testing.T, fsys fs.FS) *mcp.Server {
	t.Helper()
	srv, err := New(fsys, "v0.0.0-test", nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return srv
}

func mustJSON(t *testing.T, s string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatalf("bad test JSON: %v", err)
	}
	return v
}

func TestDiscoverDeclaresTheSkillsExtension(t *testing.T) {
	cs := newClient(t, newTestServer(t, specFS()))
	init := cs.InitializeResult()
	if init.Capabilities.Resources == nil {
		t.Error("capabilities.resources is missing; the extension requires it")
	}
	got, ok := init.Capabilities.Extensions["io.modelcontextprotocol/skills"]
	if !ok {
		t.Fatalf("extensions = %v, want io.modelcontextprotocol/skills", init.Capabilities.Extensions)
	}
	if m, isMap := got.(map[string]any); !isMap || len(m) != 0 {
		t.Errorf("extension settings = %v, want {} (no directoryRead)", got)
	}
	if !strings.Contains(init.Instructions, "skill://pdf-processing/SKILL.md") {
		t.Errorf("instructions = %q, want the SKILL.md URI", init.Instructions)
	}
}

func TestSkillsListReturnsEntriesWithCachingFields(t *testing.T) {
	cs := newClient(t, newTestServer(t, specFS()))
	got, err := call(t, cs, "skills/list", rawParams{})
	if err != nil {
		t.Fatalf("skills/list: %v", err)
	}
	delete(got, "_meta") // the SDK adds the server info that the base protocol puts in every result
	want := map[string]any{
		"resultType": "complete",
		"skills":     []any{mustJSON(t, pdfEntryJSON)},
		"ttlMs":      float64(300000),
		"cacheScope": "public",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("skills/list result = %v, want %v", got, want)
	}
}

func TestSkillsGetReturnsTheEntry(t *testing.T) {
	cs := newClient(t, newTestServer(t, specFS()))
	got, err := call(t, cs, "skills/get", rawParams{URI: "skill://pdf-processing/SKILL.md"})
	if err != nil {
		t.Fatalf("skills/get: %v", err)
	}
	delete(got, "_meta") // as for skills/list
	want := map[string]any{
		"resultType": "complete",
		"skill":      mustJSON(t, pdfEntryJSON),
		"ttlMs":      float64(300000),
		"cacheScope": "public",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("skills/get result = %v, want %v", got, want)
	}
}

func TestSkillsMethodsRejectWithInvalidParams(t *testing.T) {
	cs := newClient(t, newTestServer(t, specFS()))
	tests := []struct {
		name   string
		method string
		params rawParams
	}{
		{"get-unknown-skill", "skills/get", rawParams{URI: "skill://acme/billing/chargebacks/SKILL.md"}},
		{"get-a-supporting-file", "skills/get", rawParams{URI: "skill://pdf-processing/templates/invoice.md"}},
		{"get-a-skill-directory", "skills/get", rawParams{URI: "skill://pdf-processing"}},
		{"get-without-a-uri", "skills/get", rawParams{}},
		{"list-with-a-cursor-never-issued", "skills/list", rawParams{Cursor: "bogus"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := call(t, cs, tt.method, tt.params)
			je, ok := errors.AsType[*jsonrpc.Error](err)
			if !ok || je.Code != jsonrpc.CodeInvalidParams {
				t.Fatalf("error = %v, want a -32602 JSON-RPC error", err)
			}
			if tt.name == "get-unknown-skill" && !strings.Contains(je.Message, tt.params.URI) {
				t.Errorf("message = %q, want it to name %s", je.Message, tt.params.URI)
			}
			if tt.name == "get-without-a-uri" && !strings.Contains(je.Message, "uri is required") {
				t.Errorf("message = %q, want it to say uri is required", je.Message)
			}
		})
	}
}

func TestResourcesReadServesEveryFileWithItsDigest(t *testing.T) {
	cs := newClient(t, newTestServer(t, specFS()))
	got, err := call(t, cs, "skills/get", rawParams{URI: "skill://pdf-processing/SKILL.md"})
	if err != nil {
		t.Fatalf("skills/get: %v", err)
	}
	var entry skillEntry
	b, err := json.Marshal(got["skill"])
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &entry); err != nil {
		t.Fatal(err)
	}
	for _, r := range entry.Resources {
		res, err := cs.ReadResource(t.Context(), &mcp.ReadResourceParams{URI: r.URI})
		if err != nil {
			t.Errorf("read %s: %v", r.URI, err)
			continue
		}
		if len(res.Contents) != 1 {
			t.Errorf("read %s: %d contents, want 1", r.URI, len(res.Contents))
			continue
		}
		data := []byte(res.Contents[0].Text)
		sum := sha256.Sum256(data)
		if d := "sha256:" + hex.EncodeToString(sum[:]); d != r.Digest {
			t.Errorf("%s digest = %s, manifest says %s", r.URI, d, r.Digest)
		}
		if int64(len(data)) != r.Size {
			t.Errorf("%s size = %d, manifest says %d", r.URI, len(data), r.Size)
		}
		if want := "text/markdown"; res.Contents[0].MIMEType != want {
			t.Errorf("%s mimeType = %q, want %q", r.URI, res.Contents[0].MIMEType, want)
		}
	}
}

func TestResourcesReadUnknownIsInvalidParams(t *testing.T) {
	cs := newClient(t, newTestServer(t, specFS()))
	_, err := cs.ReadResource(t.Context(), &mcp.ReadResourceParams{URI: "skill://pdf-processing/missing.md"})
	if je, ok := errors.AsType[*jsonrpc.Error](err); !ok || je.Code != jsonrpc.CodeInvalidParams {
		t.Errorf("error = %v, want a -32602 JSON-RPC error", err)
	}
}

func TestResourcesListNamesEverySkillFile(t *testing.T) {
	cs := newClient(t, newTestServer(t, specFS()))
	res, err := cs.ListResources(t.Context(), nil)
	if err != nil {
		t.Fatalf("resources/list: %v", err)
	}
	got := map[string]*mcp.Resource{}
	for _, r := range res.Resources {
		got[r.URI] = r
	}
	if len(got) != 3 {
		t.Fatalf("resources/list = %d resources, want 3: %v", len(got), got)
	}
	md := got["skill://pdf-processing/SKILL.md"]
	if md == nil || md.Name != "pdf-processing" || md.Description != "Extract, fill, and assemble PDF documents" || md.MIMEType != "text/markdown" {
		t.Errorf("SKILL.md resource = %+v, want the frontmatter name and description and text/markdown", md)
	}
}

func TestResourcesReadSendsNonUTF8AsABlob(t *testing.T) {
	blob := []byte{0xff, 0xfe, 0x00}
	fsys := fstest.MapFS{
		"bin/SKILL.md": {Data: []byte("---\nname: bin\ndescription: d\n---\n")},
		"bin/data.bin": {Data: blob},
	}
	cs := newClient(t, newTestServer(t, fsys))
	res, err := cs.ReadResource(t.Context(), &mcp.ReadResourceParams{URI: "skill://bin/data.bin"})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if got := res.Contents[0]; got.Text != "" || !bytes.Equal(got.Blob, blob) {
		t.Errorf("contents = %+v, want the raw bytes as a blob", got)
	}
	// text/plain would tell a host these bytes are text; they are not.
	if got, want := res.Contents[0].MIMEType, "application/octet-stream"; got != want {
		t.Errorf("contents mimeType = %q, want %q", got, want)
	}
	list, err := cs.ListResources(t.Context(), nil)
	if err != nil {
		t.Fatalf("resources/list: %v", err)
	}
	for _, r := range list.Resources {
		if r.URI == "skill://bin/data.bin" && r.MIMEType != "application/octet-stream" {
			t.Errorf("resources/list mimeType = %q, want application/octet-stream", r.MIMEType)
		}
	}
}

func TestNewRejectsAnInvalidSkill(t *testing.T) {
	if _, err := New(fstest.MapFS{"a/readme.md": {Data: []byte("x")}}, "v0", nil); err == nil {
		t.Error("New accepted a directory without SKILL.md")
	}
}

// TestEmbeddedSkillsAreServedCompletely holds the shipped skills to the extension's
// rules: every embedded file is in exactly one manifest, and reading it returns the
// bytes the manifest describes.
func TestEmbeddedSkillsAreServedCompletely(t *testing.T) {
	cs := newClient(t, newTestServer(t, skills.FS))
	got, err := call(t, cs, "skills/list", rawParams{})
	if err != nil {
		t.Fatalf("skills/list: %v", err)
	}
	var list struct {
		Skills []skillEntry `json:"skills"`
	}
	b, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &list); err != nil {
		t.Fatal(err)
	}
	var names []string
	listed := map[string]bool{}
	for _, s := range list.Skills {
		name, _ := s.Frontmatter["name"].(string)
		names = append(names, name)
		for _, r := range s.Resources {
			if listed[r.URI] {
				t.Errorf("%s is listed twice", r.URI)
			}
			listed[r.URI] = true
		}
	}
	if want := []string{"go-standards", "tricorder-lint", "use-modern-go"}; !reflect.DeepEqual(names, want) {
		t.Errorf("skills = %v, want %v", names, want)
	}
	embedded := 0
	err = fs.WalkDir(skills.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		embedded++
		if !listed["skill://"+p] {
			t.Errorf("%s is embedded but in no manifest", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if embedded != len(listed) {
		t.Errorf("manifests list %d files, %d are embedded", len(listed), embedded)
	}
	for uri := range listed {
		res, err := cs.ReadResource(t.Context(), &mcp.ReadResourceParams{URI: uri})
		if err != nil {
			t.Errorf("read %s: %v", uri, err)
			continue
		}
		want, err := fs.ReadFile(skills.FS, strings.TrimPrefix(uri, "skill://"))
		if err != nil {
			t.Errorf("read embedded %s: %v", uri, err)
			continue
		}
		got := res.Contents[0]
		data := append([]byte(got.Text), got.Blob...) // one of the two is empty
		if !bytes.Equal(data, want) {
			t.Errorf("%s: resources/read returned %d bytes that differ from the %d embedded", uri, len(data), len(want))
		}
	}
}

// TestEmbeddedSkillsCarryTheReleaseVersion is #1's proof: skills/get returns our skills
// with license MIT and metadata.version at the release .github/.release-please-manifest.json holds.
func TestEmbeddedSkillsCarryTheReleaseVersion(t *testing.T) {
	data, err := os.ReadFile("../../.github/.release-please-manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest map[string]string
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatalf("parse .github/.release-please-manifest.json: %v", err)
	}
	cs := newClient(t, newTestServer(t, skills.FS))
	for _, uri := range []string{"skill://tricorder-lint/SKILL.md", "skill://go-standards/SKILL.md"} {
		got, err := call(t, cs, "skills/get", rawParams{URI: uri})
		if err != nil {
			t.Errorf("skills/get %s: %v", uri, err)
			continue
		}
		skill, _ := got["skill"].(map[string]any)
		fm, _ := skill["frontmatter"].(map[string]any)
		meta, _ := fm["metadata"].(map[string]any)
		t.Logf("%s: license %v, metadata.version %v", uri, fm["license"], meta["version"])
		if fm["license"] != "MIT" {
			t.Errorf("%s: license = %v, want MIT", uri, fm["license"])
		}
		if meta["version"] != manifest["."] {
			t.Errorf("%s: metadata.version = %v, want the release %s", uri, meta["version"], manifest["."])
		}
	}
}

func TestResourcesReadMIMETypes(t *testing.T) {
	fsys := fstest.MapFS{
		"a/SKILL.md":        {Data: []byte("---\nname: a\ndescription: d\n---\n")},
		"a/notes.md":        {Data: []byte("# notes\n")},
		"a/scripts/run.sh":  {Data: []byte("#!/bin/sh\n")},
		"a/scripts/run.ps1": {Data: []byte("Write-Output hi\n")},
		"a/scripts/VERSION": {Data: []byte("v1\n")},
		"a/LICENSE":         {Data: []byte("Apache\n")},
	}
	cs := newClient(t, newTestServer(t, fsys))
	for uri, want := range map[string]string{
		"skill://a/SKILL.md":        "text/markdown",
		"skill://a/notes.md":        "text/markdown",
		"skill://a/scripts/run.sh":  "text/x-shellscript",
		"skill://a/scripts/run.ps1": "text/plain",
		"skill://a/scripts/VERSION": "text/plain",
		"skill://a/LICENSE":         "text/plain",
	} {
		res, err := cs.ReadResource(t.Context(), &mcp.ReadResourceParams{URI: uri})
		if err != nil {
			t.Errorf("read %s: %v", uri, err)
			continue
		}
		if got := res.Contents[0].MIMEType; got != want {
			t.Errorf("%s mimeType = %q, want %q", uri, got, want)
		}
	}
}

// A contents item must carry text or a blob. The SDK omits an empty text and a nil
// blob, so a zero-byte file goes out as an empty blob.
func TestResourcesReadAnEmptyFileCarriesABlob(t *testing.T) {
	fsys := fstest.MapFS{
		"e/SKILL.md": {Data: []byte("---\nname: e\ndescription: d\n---\n")},
		"e/empty":    {Data: nil},
	}
	c, err := newCatalog(fsys)
	if err != nil {
		t.Fatalf("newCatalog: %v", err)
	}
	res, err := c.read(t.Context(), &mcp.ReadResourceRequest{Params: &mcp.ReadResourceParams{URI: "skill://e/empty"}})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	wire, err := json.Marshal(res.Contents[0])
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(wire), `{"uri":"skill://e/empty","mimeType":"text/plain","blob":""}`; got != want {
		t.Errorf("contents on the wire = %s, want %s", got, want)
	}
}
