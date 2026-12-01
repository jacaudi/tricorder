package main

import (
	"bytes"
	"io"
	"runtime/debug"
	"testing"
)

func TestVersionText(t *testing.T) {
	res := runIn(t, fixture("clean"), "version")
	v := currentVersion()
	want := "tricorder " + v.Version + " (commit " + v.Commit + ", built " + v.Date + ")\n"
	if res.stdout != want || res.stderr != "" || res.code != 0 {
		t.Errorf("version: stdout %q, stderr %q, exit code %d; want %q, nothing and 0", res.stdout, res.stderr, res.code, want)
	}
}

func TestVersionJSON(t *testing.T) {
	res := runIn(t, fixture("clean"), "version", "--json")
	var got map[string]string
	decode(t, res.stdout, &got)
	v := currentVersion()
	want := map[string]string{
		"message": "tricorder " + v.Version,
		"version": v.Version,
		"commit":  v.Commit,
		"date":    v.Date,
	}
	if len(got) != len(want) {
		t.Errorf("version --json = %v, want exactly the keys of %v", got, want)
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("version --json %s = %q, want %q", k, got[k], w)
		}
	}
	matches(t, "stdout", res.stdout, `^\{\n  "message": "tricorder .*",\n  "version": ".*",\n  "commit": ".*",\n  "date": ".*"\n\}\n$`)
	if res.stderr != "" || res.code != 0 {
		t.Errorf("stderr = %q, exit code = %d, want nothing and 0", res.stderr, res.code)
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
		{"text", []string{"version"}, "tricorder v1.2.3 (commit abc1234, built 2026-01-02T03:04:05Z)\n"},
		{"json", []string{"version", "--json"}, "{\n  \"message\": \"tricorder v1.2.3\",\n  \"version\": \"v1.2.3\",\n  \"commit\": \"abc1234\",\n  \"date\": \"2026-01-02T03:04:05Z\"\n}\n"},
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
