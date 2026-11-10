package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/mod/semver"
)

// keeps reports whether skill-directory entry name is not an upstream file and survives
// a copy: the Apache-2.0 text, the provenance note this program writes, and the
// references go generate writes (internal/gen/mgg).
func keeps(name string) bool {
	switch name {
	case "LICENSE", "PROVENANCE.md", "references":
		return true
	}
	return false
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "mggsync:", err)
		os.Exit(1)
	}
}

// run reads the skill directory go generate passes (see skills.go) and copies into it
// from the plugin cache of the machine's Claude Code.
// ponytail: the default cache path only; add a flag if Claude Code's plugins live elsewhere.
func run() error {
	if len(os.Args) != 2 {
		return errors.New("usage: mggsync <use-modern-go skill directory>")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	return copyNewest(filepath.Join(home, ".claude", "plugins", "cache", "goland-claude-marketplace", "modern-go-guidelines"), os.Args[1])
}

// copyNewest replaces everything in skill but the entries it keeps with the files of the
// newest plugin version under cache (<cache>/<version>/skills/use-modern-go), and
// rewrites skill's PROVENANCE.md. A file upstream drops disappears here; the executable
// bit of a script is kept. Nothing is touched unless a plugin is found.
func copyNewest(cache, skill string) error {
	entries, err := os.ReadDir(cache)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	var version string
	for _, e := range entries {
		src := filepath.Join(cache, e.Name(), "skills", "use-modern-go", "SKILL.md")
		if _, err := os.Stat(src); err != nil || !semver.IsValid("v"+e.Name()) {
			continue
		}
		if version == "" || semver.Compare("v"+e.Name(), "v"+version) > 0 {
			version = e.Name()
		}
	}
	if version == "" {
		return fmt.Errorf("no use-modern-go skill under %s: install the modern-go-guidelines plugin", cache)
	}
	src := filepath.Join(cache, version, "skills", "use-modern-go")

	var copied []string
	err = fs.WalkDir(os.DirFS(src), ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			copied = append(copied, "`"+p+"`")
		}
		return err
	})
	if err != nil {
		return err
	}
	if err := clean(skill); err != nil {
		return err
	}
	if err := os.CopyFS(skill, os.DirFS(src)); err != nil {
		return err
	}
	cliVersion, err := os.ReadFile(filepath.Join(skill, "scripts", "VERSION")) //nolint:gosec // G304: the path is the go:generate directive's own argument
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(skill, "PROVENANCE.md"), []byte(provenance(version, strings.TrimSpace(string(cliVersion)), copied)), 0o600) //nolint:gosec // G703: the path is the go:generate directive's own argument
}

// clean removes everything in skill but the entries it keeps.
func clean(skill string) error {
	entries, err := os.ReadDir(skill)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	for _, e := range entries {
		if !keeps(e.Name()) {
			if err := os.RemoveAll(filepath.Join(skill, e.Name())); err != nil { //nolint:gosec // G703: the path is the go:generate directive's own argument
				return err
			}
		}
	}
	return nil
}

func provenance(pluginVersion, cliVersion string, copied []string) string {
	return "# Provenance\n\n" +
		"This directory is a copy of the `use-modern-go` skill of JetBrains' `go-modern-guidelines`\n" +
		"plugin, vendored so go-tricorder serves it beside its own skills (Apache-2.0 §4).\n\n" +
		"- Upstream: https://github.com/JetBrains/go-modern-guidelines, `plugin/skills/use-modern-go/`\n" +
		"- Plugin version: " + pluginVersion + "\n" +
		"- CLI version (`scripts/VERSION`): " + cliVersion + "\n" +
		"- Copied from the plugin, unmodified, byte for byte: " + strings.Join(copied, ", ") + "\n" +
		"- Added here, not upstream files: `LICENSE` (the upstream Apache-2.0 text), this file, and\n" +
		"  `references/`, which `go generate ./...` writes from the CLI's `list` and `explain` output\n" +
		"  by running the skill's own `scripts/run-tool.sh` (`internal/gen/mgg`).\n" +
		"- License: Apache-2.0, in `LICENSE`.\n" +
		"- NOTICE: the upstream repository had no NOTICE file when this was vendored (checked\n" +
		"  2026-11-10). If it adds one, copy it here (Apache-2.0 §4(d)).\n" +
		"- Refresh: `go generate ./...` on a machine with the plugin installed runs `internal/gen/mggsync`,\n" +
		"  which re-copies the files above from the newest installed plugin and rewrites this file, and\n" +
		"  then regenerates `references/`. CI skips that step: `go generate -skip mggsync ./...`.\n"
}
