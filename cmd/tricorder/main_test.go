package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
)

// isolateConfig keeps a test's config resolution off the caller's: every
// TRICORDER_* key empty (Viper reads an empty variable as unset) and the working
// directory a fresh one, which holds no config file. It returns that directory.
func isolateConfig(t *testing.T) string {
	t.Helper()
	for _, key := range []string{"TRICORDER_MODULE_TAGS", "TRICORDER_MODULE_DISABLE", "TRICORDER_MODULE_FORMAT"} {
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
		{"module-unknown-flag", nil, []string{"module", "--bogus"}},
		{"module-json-and-another-format", nil, []string{"module", "--json", "--format", "sarif"}},
		{"module-format-from-env", map[string]string{"TRICORDER_MODULE_FORMAT": "xml"}, []string{"module"}},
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

// The root offers the module and version commands and nothing else of its own.
func TestRootHasOnlyModuleAndVersion(t *testing.T) {
	var names []string
	for _, c := range newRootCmd().Commands() {
		if n := c.Name(); n != "help" && n != "completion" {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{"module", "version"}) {
		t.Errorf("root commands = %q, want [module version]", names)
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
