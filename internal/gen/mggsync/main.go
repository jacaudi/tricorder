package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/mod/semver"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "mggsync:", err)
		os.Exit(1)
	}
}

// run reads the skill directory `task skills:sync` passes and copies into it from the
// plugin cache of the machine's Claude Code.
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

// copyNewest replaces the files of skill with those of the newest plugin version under
// cache (<cache>/<version>/skills/use-modern-go), keeps skill's references/ and, unless
// the plugin ships one, its LICENSE, and rewrites PROVENANCE.md. A file upstream drops
// disappears here; the executable bit of a script is kept. The new tree is built beside
// skill and swapped in at the end, so a failure leaves skill as it was.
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

	copied, err := digests(src)
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(skill), ".mggsync-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp) //nolint:errcheck // best effort: after a successful swap tmp is gone, after a failure it is a leftover of a run that already reports its error
	if err := build(tmp, src, skill, version, copied); err != nil {
		return err
	}
	return swap(tmp, skill)
}

// digests returns "`<path>` <sha256>" for every file of the plugin's skill directory, in
// path order, and refuses a directory that ships a NOTICE file: Apache-2.0 §4(d) would
// have us carry it, and PROVENANCE.md says there is none.
func digests(src string) ([]string, error) {
	var got []string
	err := fs.WalkDir(os.DirFS(src), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if strings.HasPrefix(strings.ToUpper(d.Name()), "NOTICE") {
			return fmt.Errorf("%s ships a NOTICE file (%s): copy it into the skill and teach mggsync to carry it (Apache-2.0 §4(d))", src, p)
		}
		data, err := os.ReadFile(filepath.Join(src, filepath.FromSlash(p))) //nolint:gosec // G304: the path is under the plugin cache directory
		if err != nil {
			return err
		}
		got = append(got, fmt.Sprintf("%#q %x", p, sha256.Sum256(data)))
		return nil
	})
	return got, err
}

// build writes the new skill tree into the empty directory tmp: the plugin's files at src,
// then what the skill keeps of its own (references/, and LICENSE if the plugin has none),
// then PROVENANCE.md.
func build(tmp, src, skill, pluginVersion string, copied []string) error {
	if err := os.CopyFS(tmp, os.DirFS(src)); err != nil {
		return err
	}
	if err := os.CopyFS(filepath.Join(tmp, "references"), os.DirFS(filepath.Join(skill, "references"))); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	license := filepath.Join(tmp, "LICENSE")
	if _, err := os.Stat(license); errors.Is(err, fs.ErrNotExist) { //nolint:gosec // G703: the path is under the temporary directory beside the skill directory argument
		data, err := os.ReadFile(filepath.Join(skill, "LICENSE")) //nolint:gosec // G304: the path is the command-line argument
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err == nil {
			if err := os.WriteFile(license, data, 0o600); err != nil { //nolint:gosec // G703: the path is under the temporary directory
				return err
			}
		}
	}
	cliVersion, err := os.ReadFile(filepath.Join(tmp, "scripts", "VERSION")) //nolint:gosec // G304: the path is under the temporary directory
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(tmp, "PROVENANCE.md"), []byte(provenance(pluginVersion, strings.TrimSpace(string(cliVersion)), copied)), 0o600); err != nil { //nolint:gosec // G703: the path is under the temporary directory
		return err
	}
	return os.Chmod(tmp, 0o750) //nolint:gosec // G302: a directory, like the ones the repository's tests create
}

// swap puts tmp in place of skill, putting skill back if that fails.
func swap(tmp, skill string) error {
	old := filepath.Join(filepath.Dir(skill), "."+filepath.Base(skill)+".old")
	if err := os.RemoveAll(old); err != nil { //nolint:gosec // G703: the path is beside the skill directory argument
		return err
	}
	moved := true
	if err := os.Rename(skill, old); errors.Is(err, fs.ErrNotExist) { //nolint:gosec // G703: the paths are the skill directory argument and its sibling
		moved = false
	} else if err != nil {
		return err
	}
	if err := os.Rename(tmp, skill); err != nil { //nolint:gosec // G703: the paths are the skill directory argument and its sibling
		if moved {
			err = errors.Join(err, os.Rename(old, skill)) //nolint:gosec // G703: the paths are the skill directory argument and its sibling
		}
		return err
	}
	return os.RemoveAll(old) //nolint:gosec // G703: the path is beside the skill directory argument
}

// provenance renders PROVENANCE.md. Its "Copied" list is what internal/repo's
// TestVerbatimFilesMatchProvenance recomputes, so keep the "  - `<path>` <sha256>" form.
func provenance(pluginVersion, cliVersion string, copied []string) string {
	return "# Provenance\n\n" +
		"This directory is a copy of the `use-modern-go` skill of JetBrains' `go-modern-guidelines`\n" +
		"plugin, vendored so go-tricorder serves it beside its own skills (Apache-2.0 §4).\n\n" +
		"- Upstream: https://github.com/JetBrains/go-modern-guidelines, `plugin/skills/use-modern-go/`\n" +
		"- Plugin version: " + pluginVersion + "\n" +
		"- CLI version (`scripts/VERSION`): " + cliVersion + "\n" +
		"- Copied from the plugin, unmodified, byte for byte, with the sha256 of each:\n" +
		"  - " + strings.Join(copied, "\n  - ") + "\n" +
		"- Added here, not upstream files: `LICENSE` (the Apache-2.0 text; the plugin's own, listed above, if it ships\n" +
		"  one), this file, and `references/`, which `go generate ./...` writes from the CLI's `list` and\n" +
		"  `explain` output by running the skill's own `scripts/run-tool.sh` (`internal/gen/mgg`).\n" +
		"- License: Apache-2.0, in `LICENSE`.\n" +
		"- NOTICE: the plugin's skill directory ships no NOTICE file; `mggsync` fails if it does, so this\n" +
		"  holds for the version above. `mggsync` sees only the plugin cache, not the upstream repository\n" +
		"  root; check that for a NOTICE when taking a new version.\n" +
		"- Refresh: `task skills:sync` (`internal/gen/mggsync`) re-copies the files above from the newest\n" +
		"  installed plugin and rewrites this file; it needs the plugin in Claude Code's plugin cache and is\n" +
		"  not part of `go generate`. Then run `go generate ./...` to regenerate `references/`.\n"
}
