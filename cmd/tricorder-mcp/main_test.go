package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"runtime/debug"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/goleak"
)

const waitFor = 5 * time.Second

func TestExitCode(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"success", nil, 0},
		{"failure", errors.New("boom"), 1},
		{"usage-error", usageError{errors.New("bad args")}, 2},
		{"wrapped-usage-error", errors.Join(errors.New("ctx"), usageError{errors.New("bad args")}), 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := exitCode(tt.err); got != tt.want {
				t.Errorf("exitCode(%v) = %d, want %d", tt.err, got, tt.want)
			}
		})
	}
}

func TestUsageErrorsExitWithTwo(t *testing.T) {
	for _, args := range [][]string{{"extra"}, {"--bogus"}, {"version", "extra"}} {
		cmd := newRootCmd()
		cmd.SetArgs(args)
		cmd.SetOut(io.Discard)
		cmd.SetErr(io.Discard)
		err := cmd.ExecuteContext(t.Context())
		if got := exitCode(err); got != 2 {
			t.Errorf("tricorder-mcp %v: exitCode = %d (error %v), want 2", args, got, err)
		}
	}
}

func setVersion(t *testing.T, v, c, d string) {
	t.Helper()
	oldV, oldC, oldD := version, commit, date
	version, commit, date = v, c, d
	t.Cleanup(func() { version, commit, date = oldV, oldC, oldD })
}

func TestVersionCommand(t *testing.T) {
	setVersion(t, "v1.2.3", "abc1234", "2026-01-02T03:04:05Z")
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"text", []string{"version"}, "tricorder-mcp v1.2.3 (commit abc1234, built 2026-01-02T03:04:05Z)\n"},
		{"json", []string{"version", "--json"}, "{\n  \"message\": \"tricorder-mcp v1.2.3\",\n  \"version\": \"v1.2.3\",\n  \"commit\": \"abc1234\",\n  \"date\": \"2026-01-02T03:04:05Z\"\n}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			cmd := newRootCmd()
			cmd.SetArgs(tt.args)
			cmd.SetOut(&out)
			cmd.SetErr(io.Discard)
			if err := cmd.ExecuteContext(t.Context()); err != nil {
				t.Fatalf("execute: %v", err)
			}
			if got := out.String(); got != tt.want {
				t.Errorf("output = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestWithBuildInfo(t *testing.T) {
	info := func(version string, settings ...debug.BuildSetting) *debug.BuildInfo {
		return &debug.BuildInfo{Main: debug.Module{Version: version}, Settings: settings}
	}
	vcs := []debug.BuildSetting{{Key: "vcs.revision", Value: "abc123"}, {Key: "vcs.time", Value: "2026-11-08T10:00:00Z"}}
	defaults := versionInfo{"dev", "unknown", "unknown"}
	tests := []struct {
		name string
		from versionInfo
		info *debug.BuildInfo
		want versionInfo
	}{
		{"ldflags-win", versionInfo{"v1.2.3", "def456", "2026-01-01"}, info("v9.9.9", vcs...), versionInfo{"v1.2.3", "def456", "2026-01-01"}},
		{"the-build-info-fills-the-defaults", defaults, info("v0.5.0", vcs...), versionInfo{"v0.5.0", "abc123", "2026-11-08T10:00:00Z"}},
		{"a-devel-build-keeps-dev", defaults, info("(devel)", vcs...), versionInfo{"dev", "abc123", "2026-11-08T10:00:00Z"}},
		{"an-empty-main-version-keeps-dev", defaults, info("", vcs...), versionInfo{"dev", "abc123", "2026-11-08T10:00:00Z"}},
		{"no-vcs-settings", defaults, info("v0.5.0"), versionInfo{"v0.5.0", "unknown", "unknown"}},
		{"no-build-info", defaults, nil, defaults},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.from.withBuildInfo(tt.info); got != tt.want {
				t.Errorf("withBuildInfo = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// skillsProbe lists the skills over a connected session: the three shipped skills,
// each with a SKILL.md that reads back.
func skillsProbe(t *testing.T, cs *mcp.ClientSession) {
	t.Helper()
	if _, ok := cs.InitializeResult().Capabilities.Extensions["io.modelcontextprotocol/skills"]; !ok {
		t.Errorf("capabilities = %+v, want the skills extension", cs.InitializeResult().Capabilities)
	}
	res, err := mcp.CallCustomMethod[*listParams, *listResult](t.Context(), cs, "skills/list", &listParams{})
	if err != nil {
		t.Fatalf("skills/list: %v", err)
	}
	var uris []string
	for _, s := range res.Skills {
		uris = append(uris, s.URI)
	}
	want := "skill://go-standards/SKILL.md skill://tricorder-lint/SKILL.md skill://use-modern-go/SKILL.md"
	if got := strings.Join(uris, " "); got != want {
		t.Fatalf("skills = %q, want %q", got, want)
	}
	read, err := cs.ReadResource(t.Context(), &mcp.ReadResourceParams{URI: uris[1]})
	if err != nil || !strings.HasPrefix(read.Contents[0].Text, "---\nname: tricorder-lint\n") {
		t.Errorf("read %s = %+v, %v", uris[1], read, err)
	}
}

type listParams struct{ mcp.ParamsBase }

type listResult struct {
	mcp.ResultBase

	Skills []struct {
		URI string `json:"uri"`
	} `json:"skills"`
}

func newSkillsClient(t *testing.T) *mcp.Client {
	t.Helper()
	c := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "v0"}, nil)
	if err := mcp.AddSendingCustomMethod[*listParams, *listResult](c, "skills/list"); err != nil {
		t.Fatal(err)
	}
	return c
}

func waitDone(t *testing.T, done <-chan error) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(waitFor):
		t.Fatal("the server did not stop")
		return nil
	}
}

func TestStdioSession(t *testing.T) {
	defer goleak.VerifyNone(t)
	t.Setenv(addrEnv, "")
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	var stderr bytes.Buffer
	cmd := newRootCmd()
	cmd.SetIn(inR)
	cmd.SetOut(outW)
	cmd.SetErr(&stderr)
	done := make(chan error, 1)
	go func() {
		done <- cmd.ExecuteContext(t.Context())
		_ = outW.Close()
	}()

	cs, err := newSkillsClient(t).Connect(t.Context(), &mcp.IOTransport{Reader: outR, Writer: inW}, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	skillsProbe(t, cs)
	// A client ends a stdio session by closing the server's stdin.
	if err := cs.Close(); err != nil {
		t.Logf("client close: %v", err)
	}
	if err := waitDone(t, done); err != nil {
		t.Errorf("the server stopped with %v after its client left", err)
	}
	// Stdout carries only protocol frames; the logs go to stderr.
	if !strings.Contains(stderr.String(), `"transport":"stdio"`) {
		t.Errorf("stderr = %q, want a JSON log line naming the stdio transport", stderr.String())
	}
}

func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	return addr
}

// connectHTTP connects client to the server on addr. The server starts in a goroutine,
// so it retries until the server listens.
func connectHTTP(ctx context.Context, t *testing.T, client *mcp.Client, addr string) *mcp.ClientSession {
	t.Helper()
	var cs *mcp.ClientSession
	var err error
	for deadline := time.Now().Add(waitFor); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if cs, err = client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: "http://" + addr + "/mcp", MaxRetries: -1}, nil); err == nil {
			return cs
		}
	}
	t.Fatalf("connect: %v", err)
	return nil
}

func TestStreamableHTTPSessionAndGracefulShutdown(t *testing.T) {
	defer goleak.VerifyNone(t)
	addr := freeAddr(t)
	t.Setenv(addrEnv, addr)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var stdout bytes.Buffer
	cmd := newRootCmd()
	cmd.SetOut(&stdout)
	cmd.SetErr(io.Discard)
	done := make(chan error, 1)
	go func() { done <- cmd.ExecuteContext(ctx) }()

	cs := connectHTTP(ctx, t, newSkillsClient(t), addr)
	skillsProbe(t, cs)
	if err := cs.Close(); err != nil {
		t.Logf("client close: %v", err)
	}

	cancel() // what the first SIGINT or SIGTERM does
	if err := waitDone(t, done); err != nil {
		t.Errorf("shutdown returned %v, want nil", err)
	}
	if c, err := (&net.Dialer{Timeout: time.Second}).DialContext(t.Context(), "tcp", addr); err == nil {
		_ = c.Close()
		t.Error("the listener still accepts connections after shutdown")
	}
	// Stdout is the event stream: one JSON object per line.
	for line := range strings.Lines(stdout.String()) {
		rec := make(map[string]any)
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Errorf("stdout line %q is not JSON: %v", line, err)
		}
	}
	if strings.Contains(stdout.String(), "server connecting") {
		t.Errorf("stdout = %q, want none of the SDK's per-request Info lines", stdout.String())
	}
	if !strings.Contains(stdout.String(), `"addr":"`+addr+`"`) {
		t.Errorf("stdout = %q, want a log line naming %s", stdout.String(), addr)
	}
}

func TestBadAddrFailsBeforeServing(t *testing.T) {
	t.Setenv(addrEnv, "not-a-port")
	cmd := newRootCmd()
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	err := cmd.ExecuteContext(t.Context())
	if err == nil || !strings.Contains(err.Error(), addrEnv) { //nolint:tricorder // errstrcmp: the message must name the variable to fix
		t.Fatalf("error = %v, want one naming %s", err, addrEnv)
	}
	if got := exitCode(err); got != 1 {
		t.Errorf("exitCode = %d, want 1", got)
	}
}

func TestAddrInUseFailsFast(t *testing.T) {
	ln, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	t.Setenv(addrEnv, ln.Addr().String())
	cmd := newRootCmd()
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	if err := cmd.ExecuteContext(t.Context()); err == nil {
		t.Error("the server started on an address that is in use")
	}
}

// TestStdioStopsOnSignal covers SIGINT or SIGTERM over stdio: the client still
// holds the pipe, and the server must stop anyway. It has no goleak check, unlike
// TestStdioSession: the SDK's reader goroutine blocks on the pipe the client still
// holds and outlives the server after a signal (confirmed, go-sdk v1.8.0), so
// VerifyNone would fail here for a goroutine this repository does not own.
func TestStdioStopsOnSignal(t *testing.T) {
	t.Setenv(addrEnv, "")
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var stderr bytes.Buffer
	cmd := newRootCmd()
	cmd.SetIn(inR)
	cmd.SetOut(outW)
	cmd.SetErr(&stderr)
	done := make(chan error, 1)
	go func() { done <- cmd.ExecuteContext(ctx) }()

	cs, err := newSkillsClient(t).Connect(ctx, &mcp.IOTransport{Reader: outR, Writer: inW}, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	cancel()
	if err := waitDone(t, done); err != nil {
		t.Errorf("the server stopped with %v on a signal, want nil", err)
	}
	// A signal is a clean stop: nothing on stderr may say ERROR.
	if strings.Contains(stderr.String(), `"level":"ERROR"`) {
		t.Errorf("stderr = %q, want no ERROR record after a clean signal stop", stderr.String())
	}
}
