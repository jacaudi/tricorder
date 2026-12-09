package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"runtime/debug"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
	"go.uber.org/goleak"
)

const waitFor = 5 * time.Second

// newTestRoot is newRootCmd running tricorder mcp. A root command with no arguments
// set parses os.Args[1:], which here are the arguments of the test binary.
func newTestRoot() *cobra.Command {
	cmd := newRootCmd()
	cmd.SetArgs([]string{"mcp"})
	return cmd
}

// isolateConfig keeps a test's config resolution off the caller's: every
// TRICORDER_* key empty (Viper reads an empty variable as unset) and the working
// directory a fresh one, which holds no config file. It returns that directory.
func isolateConfig(t *testing.T) string {
	t.Helper()
	for _, key := range []string{"TRICORDER_MCP_ADDR", "TRICORDER_MCP_DRAIN", "TRICORDER_MODULE_TAGS", "TRICORDER_MODULE_DISABLE", "TRICORDER_MODULE_FORMAT"} {
		t.Setenv(key, "")
	}
	dir := t.TempDir()
	t.Chdir(dir)
	return dir
}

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
		{"findings", errFindings, 1},
		{"wrapped-findings", fmt.Errorf("check: %w", errFindings), 1},
		{"usage-error-in-json-mode", jsonModeError{usageError{errors.New("bad flag")}}, 2},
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
	tests := []struct {
		name string
		env  map[string]string
		args []string
	}{
		{"root-argument", nil, []string{"extra"}},
		{"root-unknown-flag", nil, []string{"--bogus"}},
		{"version-argument", nil, []string{"version", "extra"}},
		{"mcp-argument", nil, []string{"mcp", "extra"}},
		{"module-unknown-flag", nil, []string{"module", "--bogus"}},
		{"module-json-and-another-format", nil, []string{"module", "--json", "--format", "sarif"}},
		{"module-format-from-env", map[string]string{"TRICORDER_MODULE_FORMAT": "xml"}, []string{"module"}},
		{"mcp-addr-from-env", map[string]string{"TRICORDER_MCP_ADDR": "0"}, []string{"mcp"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateConfig(t)
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			cmd := newRootCmd()
			cmd.SetArgs(tt.args)
			cmd.SetOut(io.Discard)
			cmd.SetErr(io.Discard)
			err := cmd.ExecuteContext(t.Context())
			if got := exitCode(err); got != 2 {
				t.Errorf("tricorder %v: exitCode = %d (error %v), want 2", tt.args, got, err)
			}
		})
	}
}

// An unknown subcommand is a usage error that suggests the close ones as cobra does.
func TestUnknownSubcommandIsUsageError(t *testing.T) {
	tests := []struct {
		arg, want string // want is stderr, exactly
	}{
		{"bogus", "tricorder: unexpected argument \"bogus\"; tricorder takes no arguments\n"},
		{"modul", "tricorder: unexpected argument \"modul\"; tricorder takes no arguments\n\nDid you mean this?\n\tmodule\n\n"},
		{"moduel", "tricorder: unexpected argument \"moduel\"; tricorder takes no arguments\n\nDid you mean this?\n\tmodule\n\n"},
	}
	for _, tt := range tests {
		t.Run(tt.arg, func(t *testing.T) {
			var stderr bytes.Buffer
			cmd := newRootCmd()
			cmd.SetArgs([]string{tt.arg})
			cmd.SetOut(io.Discard)
			cmd.SetErr(&stderr)
			if got := exitCode(execute(t.Context(), cmd)); got != 2 {
				t.Errorf("tricorder %s: exitCode = %d, want 2", tt.arg, got)
			}
			if stderr.String() != tt.want {
				t.Errorf("stderr = %q, want %q", stderr.String(), tt.want)
			}
		})
	}
}

// help prints what --help prints for a known topic, and an unknown topic is a usage error.
func TestHelpCommand(t *testing.T) {
	run := func(args ...string) (code int, stdout, stderr string) {
		var out, errOut bytes.Buffer
		cmd := newRootCmd()
		cmd.SetArgs(args)
		cmd.SetOut(&out)
		cmd.SetErr(&errOut)
		return exitCode(execute(t.Context(), cmd)), out.String(), errOut.String()
	}
	tests := []struct {
		args   []string
		code   int
		same   []string // the arguments whose stdout stdout must equal; nil for none
		stderr string
	}{
		{[]string{"help"}, 0, []string{"--help"}, ""},
		{[]string{"help", "module"}, 0, []string{"module", "--help"}, ""},
		{[]string{"help", "bogus"}, 2, nil, "tricorder: unknown help topic \"bogus\"\n"},
		{[]string{"help", "module", "extra"}, 2, nil, "tricorder: unknown help topic \"module extra\"\n"},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			code, stdout, stderr := run(tt.args...)
			want := ""
			if tt.same != nil {
				_, want, _ = run(tt.same...)
			}
			if code != tt.code || stdout != want || stderr != tt.stderr {
				t.Errorf("tricorder %v: exit %d, stdout %q, stderr %q; want exit %d, stdout %q, stderr %q", tt.args, code, stdout, stderr, tt.code, want, tt.stderr)
			}
		})
	}
}

// skillsProbe lists the skills over a connected session: the three shipped skills,
// each with a SKILL.md that reads back, from a server that reports the release.
func skillsProbe(t *testing.T, cs *mcp.ClientSession) {
	t.Helper()
	if _, ok := cs.InitializeResult().Capabilities.Extensions["io.modelcontextprotocol/skills"]; !ok {
		t.Errorf("capabilities = %+v, want the skills extension", cs.InitializeResult().Capabilities)
	}
	if got, want := cs.InitializeResult().ServerInfo.Version, currentVersion().Version; got != want {
		t.Errorf("serverInfo.version = %q, want the release %q", got, want)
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
	isolateConfig(t)
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	var stderr bytes.Buffer
	cmd := newTestRoot()
	cmd.SetIn(inR)
	cmd.SetOut(outW)
	cmd.SetErr(&stderr)
	done := make(chan error, 1)
	go func() {
		done <- cmd.ExecuteContext(t.Context())
		_ = outW.Close() //nolint:errcheck // io.PipeWriter.Close always returns nil, and this goroutine may outlive the test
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
// so it retries until the server listens. Keep-alives are off: with them a connection
// dialed for a request that another, freed connection served sits unused in the pool,
// and Server.Shutdown waits until such a connection is over 5 s old before it closes
// it, past waitFor (commit 05f4881).
func connectHTTP(ctx context.Context, t *testing.T, client *mcp.Client, addr string) *mcp.ClientSession {
	t.Helper()
	hc := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: waitFor}
	var cs *mcp.ClientSession
	var err error
	for deadline := time.Now().Add(waitFor); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if cs, err = client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: "http://" + addr + "/mcp", HTTPClient: hc, MaxRetries: -1}, nil); err == nil {
			return cs
		}
	}
	t.Fatalf("connect: %v", err)
	return nil
}

func TestStreamableHTTPSessionAndGracefulShutdown(t *testing.T) {
	defer goleak.VerifyNone(t)
	isolateConfig(t)
	addr := freeAddr(t)
	t.Setenv(addrEnv, addr)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var stdout bytes.Buffer
	cmd := newTestRoot()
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
		if err := c.Close(); err != nil {
			t.Error(err)
		}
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
	isolateConfig(t)
	t.Setenv(addrEnv, "not-a-port")
	cmd := newTestRoot()
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	err := cmd.ExecuteContext(t.Context())
	if err == nil || !strings.Contains(err.Error(), addrEnv) { //nolint:tricorder // errstrcmp: the message must name the variable to fix
		t.Fatalf("error = %v, want one naming %s", err, addrEnv)
	}
	if got := exitCode(err); got != 2 {
		t.Errorf("exitCode = %d, want 2: a bad address is a usage error", got)
	}
}

func TestDrainNegativeIsUsageError(t *testing.T) {
	isolateConfig(t)
	t.Setenv("TRICORDER_MCP_DRAIN", "-1s")
	cmd := newTestRoot()
	cmd.SetIn(strings.NewReader("")) // were the value accepted, stdio would end at once on EOF
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	err := cmd.ExecuteContext(t.Context())
	if want := "TRICORDER_MCP_DRAIN (mcp.drain)"; err == nil || !strings.Contains(err.Error(), want) { //nolint:tricorder // errstrcmp: the message must name the variable to fix
		t.Fatalf("error = %v, want one naming %s", err, want)
	}
	if got := exitCode(err); got != 2 {
		t.Errorf("exitCode = %d, want 2: a negative drain is a usage error", got)
	}
}

func TestAddrInUseFailsFast(t *testing.T) {
	ln, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := ln.Close(); err != nil {
			t.Error(err)
		}
	}()
	isolateConfig(t)
	t.Setenv(addrEnv, ln.Addr().String())
	cmd := newTestRoot()
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	err = cmd.ExecuteContext(t.Context())
	if !errors.Is(err, syscall.EADDRINUSE) {
		t.Errorf("error = %v, want one wrapping EADDRINUSE", err)
	}
}

// TestStdioStopsOnSignal covers SIGINT or SIGTERM over stdio: the client still
// holds the pipe, and the server must stop anyway.
func TestStdioStopsOnSignal(t *testing.T) {
	defer goleak.VerifyNone(t)
	isolateConfig(t)
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var stderr bytes.Buffer
	cmd := newTestRoot()
	cmd.SetIn(inR)
	cmd.SetOut(outW)
	cmd.SetErr(&stderr)
	done := make(chan error, 1)
	go func() {
		done <- cmd.ExecuteContext(ctx)
		_ = outW.Close() //nolint:errcheck // io.PipeWriter.Close always returns nil; the process's exit closes stdout, and the client's Close waits for that EOF
	}()

	cs, err := newSkillsClient(t).Connect(ctx, &mcp.IOTransport{Reader: outR, Writer: inW}, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() {
		if err := cs.Close(); err != nil {
			t.Error(err)
		}
	})
	cancel()
	if err := waitDone(t, done); err != nil {
		t.Errorf("the server stopped with %v on a signal, want nil", err)
	}
	// A signal is a clean stop: nothing on stderr may say ERROR.
	if strings.Contains(stderr.String(), `"level":"ERROR"`) {
		t.Errorf("stderr = %q, want no ERROR record after a clean signal stop", stderr.String())
	}
	// A desktop process sets no memory limit (Go GC guide, "Suggested uses").
	if strings.Contains(stderr.String(), `"msg":"memory limit"`) {
		t.Errorf("stderr = %q, want no memory limit event over stdio", stderr.String())
	}
}

// A failure is reported once (go-standards §6.3): as {"message": ...} on stdout when
// the command that ran is in JSON mode, and as "tricorder: <error>" on stderr
// otherwise. Cobra's own "Error:" line and usage text are silenced.
func TestExecuteReportsAFailureOnce(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string // stderr, exactly
		wantMsg string // the "message" of the JSON on stdout; "" for none
	}{
		{"root-usage-error", []string{"extra"}, "tricorder: unexpected argument \"extra\"; tricorder takes no arguments\n", ""},
		{"unknown-flag", []string{"--bogus"}, "tricorder: unknown flag: --bogus\n", ""},
		{"mcp-usage-error", []string{"mcp", "extra"}, "tricorder: unexpected argument \"extra\"; tricorder mcp takes no arguments\n", ""},
		{"version-usage-error", []string{"version", "extra"}, "tricorder: unexpected argument \"extra\"; tricorder version takes no arguments\n", ""},
		{"version-usage-error-in-json-mode", []string{"version", "--json", "extra"}, "", `unexpected argument "extra"; tricorder version takes no arguments`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			cmd := newRootCmd()
			cmd.SetArgs(tt.args)
			cmd.SetOut(&stdout)
			cmd.SetErr(&stderr)
			err := execute(t.Context(), cmd)
			if got := exitCode(err); got != 2 {
				t.Errorf("exitCode = %d (error %v), want 2", got, err)
			}
			if got := stderr.String(); got != tt.wantErr {
				t.Errorf("stderr = %q, want %q", got, tt.wantErr)
			}
			if tt.wantMsg == "" {
				if stdout.Len() != 0 {
					t.Errorf("stdout = %q, want none", stdout.String())
				}
				return
			}
			var got struct {
				Message string `json:"message"`
			}
			if err := json.Unmarshal(stdout.Bytes(), &got); err != nil || got.Message != tt.wantMsg {
				t.Errorf("stdout = %q (%v), want a JSON object with message %q", stdout.String(), err, tt.wantMsg)
			}
		})
	}
}

// Over HTTP stdout is the event stream (twelve-factor XI): a failure that stops the
// server is an Error event there, once, with the exit status still non-zero, and
// nothing goes to stderr. That holds for a GOMEMLIMIT failure too, which stops the
// server before its memory limit event; a listen failure comes after that event.
func TestHTTPFatalErrorIsAnErrorEvent(t *testing.T) {
	tests := []struct {
		name         string
		automemlimit string // "" leaves it unset
		wantErr      string // in the Error event
		wantMemLimit bool   // the memory limit event precedes the failure
	}{
		{"listen", "", "address already in use", true},
		{"memory-limit", "lots", "cannot parse AUTOMEMLIMIT: lots", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ln, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := ln.Close(); err != nil {
					t.Error(err)
				}
			}()
			isolateConfig(t)
			t.Setenv(addrEnv, ln.Addr().String())
			t.Setenv("GOMEMLIMIT", "")
			setAutoMemLimit(t, tt.automemlimit)
			t.Cleanup(func() { debug.SetMemoryLimit(math.MaxInt64) })
			var stdout, stderr bytes.Buffer
			cmd := newTestRoot()
			cmd.SetOut(&stdout)
			cmd.SetErr(&stderr)
			err = execute(t.Context(), cmd)
			if got := exitCode(err); got != 1 {
				t.Errorf("exitCode = %d (error %v), want 1", got, err)
			}
			if stderr.Len() != 0 {
				t.Errorf("stderr = %q, want none: the event stream carries the failure", stderr.String())
			}
			var errorEvents int
			var memLimit bool
			for line := range strings.Lines(stdout.String()) {
				var rec struct {
					Level     string `json:"level"`
					Msg       string `json:"msg"`
					Error     string `json:"error"`
					Transport string `json:"transport"`
				}
				if err := json.Unmarshal([]byte(line), &rec); err != nil {
					t.Errorf("stdout line %q is not JSON: %v", line, err)
					continue
				}
				memLimit = memLimit || rec.Msg == "memory limit"
				if rec.Level == "ERROR" {
					errorEvents++
					if !strings.Contains(rec.Error, tt.wantErr) || rec.Transport != "http" {
						t.Errorf("error event = %+v, want %q on the http transport", rec, tt.wantErr)
					}
				}
			}
			if errorEvents != 1 {
				t.Errorf("stdout = %q, want exactly one Error event", stdout.String())
			}
			if memLimit != tt.wantMemLimit {
				t.Errorf("stdout = %q, want a memory limit event: %t", stdout.String(), tt.wantMemLimit)
			}
		})
	}
}
