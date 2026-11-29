package skillserver

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	// extensionID names the MCP Skills extension in the server's capabilities.
	extensionID = "io.modelcontextprotocol/skills"

	// resultComplete is the resultType the extension requires on skills/list and skills/get.
	resultComplete = "complete"

	// The skills never change while the process runs, so every client may cache an
	// answer; the entries and files are only as stale as the binary.
	cacheTTLMs = 300_000
	cacheScope = "public"
)

// listParams are the params of skills/list. The server issues no cursor, so any
// cursor a client sends is invalid.
type listParams struct {
	mcp.ParamsBase

	Cursor string `json:"cursor,omitempty"`
}

// getParams are the params of skills/get.
type getParams struct {
	mcp.ParamsBase

	URI string `json:"uri"`
}

// listResult is the result of skills/list.
type listResult struct {
	mcp.ResultBase
	mcp.Cacheable

	ResultType string       `json:"resultType"`
	Skills     []skillEntry `json:"skills"`
}

// getResult is the result of skills/get.
type getResult struct {
	mcp.ResultBase
	mcp.Cacheable

	ResultType string     `json:"resultType"`
	Skill      skillEntry `json:"skill"`
}

// New returns an MCP server that serves the skills in fsys: each top-level
// directory of fsys is one skill. It reads and checks every skill before it
// returns, and an invalid one is an error.
func New(fsys fs.FS, version string, logger *slog.Logger) (*mcp.Server, error) {
	c, err := newCatalog(fsys)
	if err != nil {
		return nil, fmt.Errorf("load skills: %w", err)
	}
	caps := &mcp.ServerCapabilities{Resources: &mcp.ResourceCapabilities{}}
	caps.AddExtension(extensionID, nil)
	srv := mcp.NewServer(&mcp.Implementation{Name: "tricorder-mcp", Version: version}, &mcp.ServerOptions{
		Instructions: c.instructions(),
		Logger:       logger,
		Capabilities: caps,
		SetCacheable: func(_ context.Context, _ mcp.Request, cc *mcp.Cacheable) {
			cc.TTLMs, cc.CacheScope = cacheTTLMs, cacheScope
		},
	})
	c.addResources(srv)
	if err := mcp.AddReceivingCustomMethod(srv, "skills/list", c.list); err != nil {
		return nil, fmt.Errorf("register skills/list: %w", err)
	}
	if err := mcp.AddReceivingCustomMethod(srv, "skills/get", c.get); err != nil {
		return nil, fmt.Errorf("register skills/get: %w", err)
	}
	return srv, nil
}

// HTTPHandler serves srv over Streamable HTTP, statelessly: a request carries
// everything the server needs, so any replica can answer it and a restart loses
// nothing. Responses are plain JSON, which curl and every client read. The handler
// logs its transport errors to logger, which may be nil to log none.
//
// It validates Origin, as the base protocol requires of a Streamable HTTP server: a
// state-changing request whose Origin or Sec-Fetch-Site marks it cross-origin gets
// 403, and one with neither header (a client that is not a browser) is served.
// http.CrossOriginProtection wraps the handler because the SDK deprecates its own
// StreamableHTTPOptions.CrossOriginProtection in favour of exactly that.
func HTTPHandler(srv *mcp.Server, logger *slog.Logger) http.Handler {
	h := mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return srv },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true, Logger: logger},
	)
	return http.NewCrossOriginProtection().Handler(h)
}

// instructions point a model at the SKILL.md of each skill (the extension's
// "Pointer from Server Instructions").
func (c *catalog) instructions() string {
	var b strings.Builder
	b.WriteString("go-tricorder's Agent Skills. Read the SKILL.md of the skill you need; the files it links are served beside it.")
	for _, s := range c.skills {
		fmt.Fprintf(&b, "\n- %s: %s", s.URI, s.Frontmatter["description"])
	}
	return b.String()
}

// addResources serves every file of every skill as a resource.
func (c *catalog) addResources(srv *mcp.Server) {
	for _, s := range c.skills {
		for _, r := range s.Resources {
			res := &mcp.Resource{
				URI:      r.URI,
				Name:     strings.TrimPrefix(r.URI, skillScheme),
				MIMEType: c.files[r.URI].mimeType,
				Size:     r.Size,
			}
			if r.URI == s.URI {
				res.Name, _ = s.Frontmatter["name"].(string)
				res.Description, _ = s.Frontmatter["description"].(string)
			}
			srv.AddResource(res, c.read)
		}
	}
}

// read answers resources/read for a registered file; the SDK answers any other URI
// with -32602 before it gets here. A file that is not valid UTF-8 goes out as a blob,
// because JSON would alter it and the digest covers the raw bytes.
func (c *catalog) read(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	uri := req.Params.URI
	f := c.files[uri]
	contents := &mcp.ResourceContents{URI: uri, MIMEType: f.mimeType}
	switch {
	case len(f.data) == 0:
		// The SDK omits an empty text and a nil blob; an empty blob keeps the item valid.
		contents.Blob = []byte{} //nolint:revive // enforce-slice-style: a nil blob is omitted from the JSON, the empty non-nil one is not
	case utf8.Valid(f.data):
		contents.Text = string(f.data)
	default:
		contents.Blob = f.data
	}
	return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{contents}}, nil
}

// list answers skills/list with every skill in one page.
// ponytail: no cursors, three skills fit one response; page the list when a catalog outgrows one.
func (c *catalog) list(_ context.Context, _ *mcp.ServerSession, p *listParams) (*listResult, error) {
	if p != nil && p.Cursor != "" {
		return nil, invalidParamsf("invalid cursor %q: this server returns every skill in one page", p.Cursor)
	}
	return &listResult{
		Cacheable:  mcp.Cacheable{TTLMs: cacheTTLMs, CacheScope: cacheScope},
		ResultType: resultComplete,
		Skills:     c.skills,
	}, nil
}

// get answers skills/get: the params name the SKILL.md of a skill this server serves.
func (c *catalog) get(_ context.Context, _ *mcp.ServerSession, p *getParams) (*getResult, error) {
	var uri string
	if p != nil {
		uri = p.URI
	}
	if uri == "" {
		return nil, invalidParamsf("uri is required: name the SKILL.md of the skill to get")
	}
	for _, s := range c.skills {
		if s.URI == uri {
			return &getResult{
				Cacheable:  mcp.Cacheable{TTLMs: cacheTTLMs, CacheScope: cacheScope},
				ResultType: resultComplete,
				Skill:      s,
			}, nil
		}
	}
	return nil, invalidParamsf("No skill is served at %s", uri)
}

// invalidParamsf is the -32602 error the extension requires for an unknown skill.
func invalidParamsf(format string, args ...any) error {
	return &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: fmt.Sprintf(format, args...)}
}
