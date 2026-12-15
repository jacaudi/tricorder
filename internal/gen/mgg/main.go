package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	// goVersion is the newest Go version the CLI's list command knows (v0.1.1 prints
	// the same guidelines for 1.28), so the list holds every guideline it has.
	goVersion = "1.27"

	// futureGoVersion is far past any real Go release. If its list holds an id goVersion's
	// lacks, the CLI has grown guidelines for a Go version newer than goVersion.
	futureGoVersion = "9.99"

	beginMarker = "<!-- BEGIN GENERATED -->"
	endMarker   = "<!-- END GENERATED -->"

	module = "github.com/JetBrains/go-modern-guidelines"

	// skillDir is the use-modern-go skill's directory inside the module.
	skillDir = "plugin/skills/use-modern-go"

	// A commit on JetBrains' go-modern-guidelines main; the CLI version it installs is in
	// agent-plugin/use-modern-go.lock.json. Renovate proposes a bump monthly (the annotation below),
	// and ./hack/regenerate.sh regenerates the files built from it.
	// renovate: datasource=git-refs depName=https://github.com/JetBrains/go-modern-guidelines currentValue=main
	skillCommit = "40781f167719913666fe2a7dc1c77ea6f256df0a"
)

// versionPattern is what the skill's scripts/VERSION must hold.
var versionPattern = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

// cli runs the CLI with args and returns what it prints. Tests substitute a fake.
type cli func(args ...string) (string, error)

// goRunArgs is the go command line that runs the CLI at version.
func goRunArgs(version string, args ...string) []string {
	return append([]string{"run", module + "@" + version}, args...)
}

// goRun is the real CLI: go run at version, built from Go's checksum-verified module cache.
func goRun(ctx context.Context, version string) cli {
	return func(args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, "go", goRunArgs(version, args...)...) //nolint:gosec // G204: the arguments are our own constants and the ids the CLI itself lists
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return "", fmt.Errorf("go run %s@%s %s: %s: %w", module, version, strings.Join(args, " "), strings.TrimSpace(stderr.String()), err)
		}
		return string(out), nil
	}
}

// downloader fetches the module at ref into the module cache and reports the commit it
// resolved to and the directory it is in. Tests substitute a fake.
type downloader func(ref string) (commit, dir string, err error)

// goModDownload is the real downloader: go mod download, whose result Go verifies against
// the checksum database.
func goModDownload(ctx context.Context) downloader {
	return func(ref string) (string, string, error) {
		cmd := exec.CommandContext(ctx, "go", "mod", "download", "-json", module+"@"+ref) //nolint:gosec // G204: the module is a constant and the ref is skillCommit
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return "", "", fmt.Errorf("go mod download %s@%s: %s: %w", module, ref, strings.TrimSpace(stderr.String()), err)
		}
		var info struct {
			Dir    string `json:"Dir"`
			Origin struct {
				Hash string `json:"Hash"`
			} `json:"Origin"`
		}
		if err := json.Unmarshal(out, &info); err != nil {
			return "", "", fmt.Errorf("go mod download %s@%s: %w", module, ref, err)
		}
		return info.Origin.Hash, info.Dir, nil
	}
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "mgg:", err)
		os.Exit(1)
	}
}

// run reads the two paths go generate passes (see doc.go) and generates.
func run() error {
	if len(os.Args) != 3 {
		return errors.New("usage: mgg <modern-go-guidelines.md> <use-modern-go.lock.json>")
	}
	ctx := context.Background()
	return generate(func(version string) cli { return goRun(ctx, version) }, goModDownload(ctx), os.Args[1], os.Args[2])
}

// skillLock is agent-plugin/use-modern-go.lock.json: what the OpenCode plugin downloads
// and checks.
type skillLock struct {
	Version string            `json:"version"`
	Commit  string            `json:"commit"`
	Dir     string            `json:"dir"`
	Files   map[string]string `json:"files"`
}

// generate downloads the module at skillCommit, takes the CLI version from the skill's
// scripts/VERSION, and rewrites the generated block of the standards document from that
// CLI's list and the lock file from the skill's files. Its output depends on nothing but
// skillCommit, so a second run changes nothing.
func generate(newCLI func(version string) cli, download downloader, standards, lock string) error {
	commit, dir, err := download(skillCommit)
	if err != nil {
		return err
	}
	if commit != skillCommit {
		return fmt.Errorf("the module resolved to commit %s, not skillCommit %s", commit, skillCommit)
	}
	skill := filepath.Join(dir, filepath.FromSlash(skillDir))
	data, err := os.ReadFile(filepath.Join(skill, "scripts", "VERSION")) //nolint:gosec // G304: the directory is the module cache's
	if err != nil {
		return err
	}
	version := strings.TrimSpace(string(data))
	if !versionPattern.MatchString(version) {
		return fmt.Errorf("scripts/VERSION holds %q, want a version like v0.1.1", version)
	}
	run := newCLI(version)
	// go run builds the version asked for, so this only guards a CLI that misreports itself.
	reported, err := run("--version")
	if err != nil {
		return err
	}
	if reported = strings.TrimSpace(reported); reported != version {
		return fmt.Errorf("the CLI reports %q but scripts/VERSION names %q", reported, version)
	}
	list, err := run("list", "--go-version", goVersion)
	if err != nil {
		return err
	}
	for line := range strings.Lines(list) {
		if line = strings.TrimSpace(line); line != "" && !strings.Contains(line, ": ") {
			return fmt.Errorf("the CLI's list has a line that is not <id>: <summary>: %q", line)
		}
	}
	future, err := run("list", "--go-version", futureGoVersion)
	if err != nil {
		return err
	}
	if missing := newIDs(list, future); len(missing) > 0 {
		return fmt.Errorf("the CLI lists %s for Go %s but not for Go %s: raise goVersion in internal/gen/mgg/main.go", strings.Join(missing, ", "), futureGoVersion, goVersion)
	}
	if err := writeStandards(standards, version, list); err != nil {
		return err
	}
	return writeLock(lock, version, skill)
}

// newIDs returns the ids list2 has and list1 lacks, both being CLI list output.
func newIDs(list1, list2 string) []string {
	ids := func(list string) (ids []string) {
		for line := range strings.Lines(list) {
			if id, _, ok := strings.Cut(strings.TrimSpace(line), ": "); ok {
				ids = append(ids, id)
			}
		}
		return ids
	}
	have := ids(list1)
	return slices.DeleteFunc(ids(list2), func(id string) bool { return slices.Contains(have, id) })
}

// writeStandards rewrites what sits between the markers of the standards document:
// the CLI's list, verbatim.
func writeStandards(path, cliVersion, list string) error {
	data, err := os.ReadFile(path) //nolint:gosec // G304: the path is the go:generate directive's own argument
	if err != nil {
		return err
	}
	before, rest, found := strings.Cut(string(data), beginMarker+"\n")
	if !found {
		return fmt.Errorf("%s: no %s line", path, beginMarker)
	}
	_, after, found := strings.Cut(rest, endMarker+"\n")
	if !found {
		return fmt.Errorf("%s: no %s line after %s", path, endMarker, beginMarker)
	}
	block := beginMarker + "\n" +
		"Generated by tricorder's internal/gen/mgg from JetBrains' go-modern-guidelines CLI " + cliVersion + ", the version JetBrains' use-modern-go skill at " + skillCommit[:12] + " installs.\n" +
		"The CLI's `list --go-version " + goVersion + "` prints:\n\n" +
		"```text\n" + strings.TrimSpace(list) + "\n```\n" + endMarker + "\n"
	return os.WriteFile(path, []byte(before+block+after), 0o600) //nolint:gosec // G703: the path is the go:generate directive's own argument
}

// writeLock writes the lock file: the sha256 of every regular file under the skill
// directory, keyed by its slash-separated path relative to it.
func writeLock(path, version, skill string) error {
	files := map[string]string{}
	err := filepath.WalkDir(skill, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		data, err := os.ReadFile(p) //nolint:gosec // G304: p is under the module cache's skill directory
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(skill, p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		files[filepath.ToSlash(rel)] = hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		return err
	}
	out, err := json.MarshalIndent(skillLock{Version: version, Commit: skillCommit, Dir: skillDir, Files: files}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil { //nolint:gosec // G703: the path is the go:generate directive's own argument
		return err
	}
	return os.WriteFile(path, append(out, '\n'), 0o600) //nolint:gosec // G703: the path is the go:generate directive's own argument
}
