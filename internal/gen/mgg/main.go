package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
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
)

// cli runs the CLI with args and returns what it prints. Tests substitute a fake.
type cli func(args ...string) (string, error)

// wrapper is the real CLI: JetBrains' own scripts/run-tool.sh in the skill directory,
// which installs the CLI version named by scripts/VERSION into
// ~/.cache/go-modern-guidelines on its first run (it needs the network and a Go
// toolchain then) and execs it.
func wrapper(ctx context.Context, skill string) cli {
	script := filepath.Join(skill, "scripts", "run-tool.sh")
	return func(args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, "sh", append([]string{script}, args...)...) //nolint:gosec // G204: the script is the skill's own, and the arguments are our own constants and the ids the CLI itself lists
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return "", fmt.Errorf("sh %s %s: %s: %w", script, strings.Join(args, " "), strings.TrimSpace(stderr.String()), err)
		}
		return string(out), nil
	}
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "mgg:", err)
		os.Exit(1)
	}
}

// run reads the two paths go generate passes (see skills.go) and generates.
func run() error {
	if len(os.Args) != 3 {
		return errors.New("usage: mgg <use-modern-go skill directory> <modern-go-guidelines.md>")
	}
	return generate(wrapper(context.Background(), os.Args[1]), os.Args[1], os.Args[2])
}

// guideline is one entry of the CLI's list, with the Go version its explain output
// says it applies from.
type guideline struct{ id, summary, since, explain string }

// sinceLine finds the version in the explain output's "  Since: Go 1.19" line.
var sinceLine = regexp.MustCompile(`(?m)^\s+Since: Go (\d+\.\d+)\s*$`)

// generate writes the skill's references/guidelines.md and references/<id>.md for
// every guideline run lists, deletes the other .md files there, and rewrites the
// generated block of the standards document from the same list. Its output depends on
// nothing but the CLI's and the skill's scripts/VERSION, so a second run changes
// nothing.
func generate(run cli, skill, standards string) error {
	version, err := os.ReadFile(filepath.Join(skill, "scripts", "VERSION")) //nolint:gosec // G304: the path is the go:generate directive's own argument
	if err != nil {
		return err
	}
	cliVersion := strings.TrimSpace(string(version))
	// The wrapper runs whatever binary the environment points it at (GO_MODERN_GUIDELINES_DEV
	// names a dev build), so check it is the version scripts/VERSION names before stamping
	// that version on everything written.
	reported, err := run("--version")
	if err != nil {
		return err
	}
	if reported = strings.TrimSpace(reported); reported != cliVersion {
		return fmt.Errorf("the CLI reports %q but scripts/VERSION names %q: unset GO_MODERN_GUIDELINES_DEV or fix the installed binary", reported, cliVersion)
	}
	list, err := run("list", "--go-version", goVersion)
	if err != nil {
		return err
	}
	future, err := run("list", "--go-version", futureGoVersion)
	if err != nil {
		return err
	}
	if missing := newIDs(list, future); len(missing) > 0 {
		return fmt.Errorf("the CLI lists %s for Go %s but not for Go %s: raise goVersion in internal/gen/mgg/main.go", strings.Join(missing, ", "), futureGoVersion, goVersion)
	}
	var guidelines []guideline
	for line := range strings.Lines(list) {
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		id, summary, ok := strings.Cut(line, ": ")
		if !ok {
			return fmt.Errorf("list line %q is not <id>: <summary>", line)
		}
		explain, err := run("explain", id)
		if err != nil {
			return err
		}
		m := sinceLine.FindStringSubmatch(explain)
		if m == nil {
			return fmt.Errorf(`explain %s prints no "Since: Go <version>" line`, id)
		}
		guidelines = append(guidelines, guideline{id, summary, m[1], strings.TrimSpace(explain)})
	}
	if err := writeReferences(filepath.Join(skill, "references"), cliVersion, guidelines); err != nil {
		return err
	}
	return writeStandards(standards, cliVersion, list)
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

// provenance is the first line of every generated file.
func provenance(cliVersion, command string) string {
	return "Generated by go generate from go-modern-guidelines " + cliVersion + ", `" + command + "`."
}

func writeReferences(dir, cliVersion string, guidelines []guideline) error {
	if err := os.MkdirAll(dir, 0o750); err != nil { //nolint:gosec // G703: the path is the go:generate directive's own argument
		return err
	}
	var index strings.Builder
	index.WriteString("# Modern Go guidelines\n\n" + provenance(cliVersion, "list --go-version "+goVersion) + " Do not edit.\n\n" +
		"Newest Go version first. A guideline applies when the Go version of the code (go.mod's `go` directive)\n" +
		"is at least the version shown. Read a guideline's file for its details and before/after examples.\n\n")
	files := map[string]string{}
	for _, g := range guidelines {
		// ]\( renders as ]( but keeps errors.AsType[T](err) from being a link to err.
		fmt.Fprintf(&index, "- [%s](references/%s.md), Go %s+: %s\n", g.id, g.id, g.since, strings.ReplaceAll(g.summary, "](", `]\(`))
		files[g.id+".md"] = "# " + g.id + "\n\n" + provenance(cliVersion, "explain "+g.id) + " Do not edit.\n\n```text\n" + g.explain + "\n```\n"
	}
	files["guidelines.md"] = index.String()

	stale, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return err
	}
	for _, path := range stale {
		if _, kept := files[filepath.Base(path)]; !kept {
			if err := os.Remove(path); err != nil { //nolint:gosec // G703: the path is the go:generate directive's own argument
				return err
			}
		}
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil { //nolint:gosec // G703: the path is the go:generate directive's own argument
			return err
		}
	}
	return nil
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
	block := beginMarker + "\n" + provenance(cliVersion, "list --go-version "+goVersion) + "\n" +
		"The details and examples of each guideline are in the use-modern-go skill's references/<id>.md.\n\n" +
		"```text\n" + strings.TrimSpace(list) + "\n```\n" + endMarker + "\n"
	return os.WriteFile(path, []byte(before+block+after), 0o600) //nolint:gosec // G703: the path is the go:generate directive's own argument
}
