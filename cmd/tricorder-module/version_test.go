package main

import (
	"runtime/debug"
	"testing"
)

func TestVersionText(t *testing.T) {
	res := run(t, fixture("clean"), "version")
	v := currentVersion()
	want := "tricorder-module " + v.Version + " (commit " + v.Commit + ", built " + v.Date + ")\n"
	if res.stdout != want || res.stderr != "" || res.code != 0 {
		t.Errorf("version: stdout %q, stderr %q, exit code %d; want %q, nothing and 0", res.stdout, res.stderr, res.code, want)
	}
}

func TestVersionJSON(t *testing.T) {
	res := run(t, fixture("clean"), "version", "--json")
	var got map[string]string
	decode(t, res.stdout, &got)
	v := currentVersion()
	want := map[string]string{
		"message": "tricorder-module " + v.Version,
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
	matches(t, "stdout", res.stdout, `^\{\n  "message": "tricorder-module .*",\n  "version": ".*",\n  "commit": ".*",\n  "date": ".*"\n\}\n$`)
	if res.stderr != "" || res.code != 0 {
		t.Errorf("stderr = %q, exit code = %d, want nothing and 0", res.stderr, res.code)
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
		{"ldflags_win", versionInfo{"v1.2.3", "def456", "2026-01-01"}, info("v9.9.9", vcs...), versionInfo{"v1.2.3", "def456", "2026-01-01"}},
		{"the_build_info_fills_the_defaults", defaults, info("v0.5.0", vcs...), versionInfo{"v0.5.0", "abc123", "2026-11-08T10:00:00Z"}},
		{"a_devel_build_keeps_dev", defaults, info("(devel)", vcs...), versionInfo{"dev", "abc123", "2026-11-08T10:00:00Z"}},
		{"an_empty_main_version_keeps_dev", defaults, info("", vcs...), versionInfo{"dev", "abc123", "2026-11-08T10:00:00Z"}},
		{"no_vcs_settings", defaults, info("v0.5.0"), versionInfo{"v0.5.0", "unknown", "unknown"}},
		{"no_build_info", defaults, nil, defaults},
	}
	for _, tt := range tests {
		if got := tt.from.withBuildInfo(tt.info); got != tt.want {
			t.Errorf("%s: withBuildInfo = %+v, want %+v", tt.name, got, tt.want)
		}
	}
}
