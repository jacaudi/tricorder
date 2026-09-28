# go-tricorder Phase 1 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build go-tricorder Phase 1: a golangci-lint v2 module plugin (`tricorder`, 10 analyzers) plus a baseline config, rule catalogue, end-to-end harness, and proposed reference-doc corrections, with `task ci` green.

**Architecture:** One go/analysis package per rule under `analyzers/`, registered in `All()` in `tricorder.go`; `plugin/` exposes them to golangci-lint as the single linter `tricorder`. `config/golangci.yml` enables maintained linters for everything they already enforce and adds `tricorder` for the gaps; it is a superset of the github-actions-align fleet floor. A Task-based CI contract (`task ci`) runs format, tidy, lint through the custom binary, govulncheck, race tests, the floor check, and the e2e suite.

**Tech Stack:** Go 1.26.0 module (toolchain Go 1.27.1), golang.org/x/tools v0.50.0 (go/analysis, analysistest), github.com/golangci/plugin-module-register v0.1.2, golangci-lint v2.14.0 via `golangci-lint custom`, Task 3.51.1, yq v4.53.2, shellcheck, yamllint, govulncheck.

**Spec:** docs/designs/2026-09-27-go-tricorder-design.md

> **For Claude:** REQUIRED EXECUTION WORKFLOW (follow in order):
> 1. `superpowers:using-git-worktrees` — the worktree already exists; verify it, never create a second
> 2. `superpowers:subagent-driven-development` — one builder per task (batched where SDD says so), a fresh critic per task
> 3. `superpowers:test-driven-development` — every builder
> 4. `superpowers:verification-before-completion` — every task
> 5. Per-task review is SDD's own `task-reviewer-prompt.md` (built in)
> 6. After all tasks: whole-branch review by `sr-eng-review` (automatic; see the feature-workflow skill, Phase 4)
> 7. `superpowers:finishing-a-development-branch` — executes the run contract
>
> Skills carry their own model and effort settings. Do not override them; the feature-workflow skill's routing table is the only place a model is chosen.

**Run contract:**

- **Integration:** (a) merge locally into `main` when green, then remove the worktree.
- **Base branch:** `main`.
- **Remote / forge:** none. The repo has no remote (`git remote get-url origin` → "No such remote"), so there is no push and no PR.
- **Ownership:** github.com/jacaudi/tricorder (the intended path) is owned by the user. It is moot for option (a).
- **Direct push to base branch:** never.
- **Branch / worktree:** `feat/go-tricorder-phase1` at `.worktrees/feat/go-tricorder-phase1`.
- **Sanctioned test command:** `task test`. Task 1 creates the taskfile; before it exists, use `go test ./...`.
- **Sanctioned environment:** host toolchain (Go 1.27.1, task 3.51.1, yq v4.53.2). There is no `.devcontainer/`.
- **New dependencies:** only with a present requirement, pinned, and named in the report. Expected: `golang.org/x/tools v0.50.0`, `github.com/golangci/plugin-module-register v0.1.2`. The e2e fixture modules (in `testdata/`, outside the main module) may require `github.com/spf13/cobra v1.10.2` and `github.com/spf13/viper v1.21.0`.
- **Reference-doc corrections (§9):** builders write the corrected full files to `docs/proposed/` in the worktree and never touch `~/.config/reference/`. After the run, the controller shows the user the diff and applies it only on an explicit yes (D8).
- **Network:** allowed for `golangci-lint custom` (clones golangci-lint v2.14.0), module downloads, `govulncheck` and the modern-go CLI.
- **Boundaries:** 8 h wall clock; dispatch cap 6 × tasks + 6; 2 h without a task completing.
- **Worktree after merge:** remove it.


## Global Constraints

- **Where you may write:** only inside the worktree root `.worktrees/feat/go-tricorder-phase1` (every command runs there unless a step says `cd`), the Go, Task and golangci-lint caches those tools manage themselves, and temporary files a step creates with `mktemp` and deletes in the same step. Everything else, including `~/.config/reference/` and `~/.claude/`, is read-only.
- **Code is verbatim:** every file's content is given in full below and was verified in a prototype (`task ci` green). Create files exactly as shown and apply edits exactly as given; do not reformat, rename, or "improve" them. If a command's output differs from `Expected:`, stop and report BLOCKED with the full output.
- **Go:** the `go` directive is `go 1.26.0`. Direct requires are exactly `golang.org/x/tools v0.50.0` and `github.com/golangci/plugin-module-register v0.1.2` (design §4.4); `go mod tidy` adds indirect requires (`golang.org/x/mod v0.41.0`, `golang.org/x/sync v0.23.0`). Never add another direct dependency.
- **golangci-lint:** v2.14.0, built with `golangci-lint custom` into `bin/custom-gcl`. Lint and format only through `bin/custom-gcl` (design D25); the stock binary cannot load the config.
- **Versions verified on the host (macOS, BSD tools):** go 1.27.1, golangci-lint 2.13.2 (used only to run `golangci-lint custom`), task 3.51.1, yq v4.53.2, shellcheck, yamllint, govulncheck. `sed -i ''` is the BSD form and is correct here.
- **Run commands exactly as the plan's `bash` blocks show them, including the first comment line.** On this host an RTK hook rewrites commands such as `go test`, `grep` and `git status` into compressed forms whose output differs from `Expected:`. A command whose text starts with a comment line is passed through unchanged (checked with `rtk hook check`), so every command block starts with `# raw output: …`.
- **Network:** allowed only for `go get`/`go mod tidy` module downloads, `golangci-lint custom` (clones golangci-lint v2.14.0), govulncheck, and the use-modern-go CLI.
- **TDD:** each task writes its test first, runs it and sees it fail for the stated reason, then implements. Paste the failing and passing output in the report. Tasks 16 and 17 state their exemption.
- **Commits:** one commit per task with the message given, ending with the trailer `Co-Authored-By: Claude <noreply@anthropic.com>`. Commits are SSH-signed by the user's git config: never pass `-c commit.gpgsign=false`, `--no-gpg-sign`, or `--no-verify`. If signing fails or hangs, stop and report BLOCKED. Never push. Never amend a previous task's commit.
- **No `//nolint` additions** beyond those in the given files.
- **Reference docs:** corrected versions go only to `docs/proposed/`; the controller applies them to `~/.config/reference/` after the run, and only on the user's explicit yes (design D8, §12).

## Rulings

Plan-level rulings are recorded in the design as **D42** (plan gate 1, `docs/research/plan-gate-1.md`): `internal/scope`, `scripts/`, the fourth snippet `secret`, the shared fixture package name, `task ci` running `e2e`, key-level report positions for `httptimeout`/`tlsfloor`, `%q` in the §13.2 snippet, registry edits as additive (no `Kind:` mark), and the Viper `DecodeHook`. D40 was revised by the same gate.

## File map

| Path | Task | Responsibility |
|---|---|---|
| `go.mod`, `go.sum`, `.gitignore`, `.yamllint.yml`, `taskfile.yml`, `.taskfiles/*.yml` | 1 | module, pins, task contract |
| `internal/gover/`, `internal/scope/` | 1 | version gate; file selection |
| `doc.go`, `tricorder.go`, `tricorder_test.go`, `plugin/`, `.custom-gcl.yml` | 2 (3–12 add registry lines) | registry, `Select`, golangci plugin |
| `analyzers/<rule>/` | 3–12 | one rule each |
| `config/`, `.golangci.yml` (symlink), `pins_test.go`, `scripts/floor-check.sh` | 13 | baseline config, pins, floor check |
| `e2e/` | 14 | end-to-end harness and fixtures |
| `docs/proposed/snippets/`, `docs/proposed/go-standards.md`, `docs_test.go` | 15 | lint-clean standards code, D8 proof |
| `docs/proposed/12-factor-go-mapping.md`, `docs/proposed/modern-go-guidelines.md`, `scripts/mgg-snapshot.sh` | 16 | proposed reference docs |
| `RULES.md`, `README.md` | 17 | rule catalogue, docs, final `task ci` |

---

### Task 1: Module skeleton, task contract, version gate and file scope

**Files:**
- Create: `go.mod`, `go.sum`, `.gitignore`, `.yamllint.yml`, `taskfile.yml`, `.taskfiles/repo.yml`, `.taskfiles/go.yml`, `.taskfiles/tricorder.yml`
- Create: `internal/gover/doc.go`, `internal/gover/gover.go`, `internal/gover/gover_test.go`
- Create: `internal/scope/doc.go`, `internal/scope/scope.go`

**Interfaces:**
- Produces: `gover.FileAtLeast(pass *analysis.Pass, file *ast.File, gate string) bool`; `gover.AtLeast(fv, gate string) bool`; `scope.Files(pass *analysis.Pass, tests bool) []*ast.File`; `scope.IsTestFile(pass *analysis.Pass, f *ast.File) bool`. Task names `task test`, `task go:gcl:build`, `task lint`, `task ci`.

- [ ] **Step 1: Create the module**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go mod init github.com/jacaudi/tricorder && go mod edit -go=1.26.0 && go get golang.org/x/tools@v0.50.0 && grep '^go ' go.mod
```

Expected: `go: added golang.org/x/tools v0.50.0`, then `go 1.26.0`.

- [ ] **Step 2: Create the repo files**


Create `.gitignore`:

```text
bin/
.task/
```

Create `.yamllint.yml` (copied verbatim from the github-actions-align template):

```yaml
# Fleet baseline, tuned for Actions workflows and Helm YAML. Rationale: github-actions-align/templates/README.md#yamllintyml
extends: default

rules:
  document-start:
    present: false

  line-length: disable

  truthy:
    allowed-values: ['true', 'false', 'yes', 'no', 'on', 'off']
    check-keys: false

  comments:
    min-spaces-from-content: 1

  indentation:
    spaces: 2
    indent-sequences: true

  empty-lines:
    max-end: 1

ignore: |
  .worktrees/
  node_modules/
  vendor/
  charts/
  # Helm chart templates are Go templates, not YAML — `{{- if }}` is a hard
  # syntax error to yamllint. `helm lint` + `helm template` cover them instead.
  templates/
```

Create `taskfile.yml`:

```yaml
# THE CI CONTRACT (github-actions-align): `task ci` is what CI runs and what you run locally.
version: '3'

includes:
  repo:
    taskfile: .taskfiles/repo.yml
  go:
    taskfile: .taskfiles/go.yml
  tricorder:
    taskfile: .taskfiles/tricorder.yml
    flatten: true

tasks:
  default:
    desc: List all tasks
    cmds:
      - task --list

  ci:
    desc: Everything CI runs. Run this before pushing.
    cmds:
      - task: repo:ci
      - task: go:ci
      - task: floor:check
      - task: e2e

  lint:
    desc: Static checks only
    cmds:
      - task: repo:ci
      - task: go:lint

  test:
    desc: Tests only
    cmds:
      - task: go:test

  build:
    desc: Build artefacts
    cmds:
      - task: go:build
```

Create `.taskfiles/repo.yml` (verbatim from the github-actions-align template):

```yaml
# Cross-cutting repo checks; each is a no-op when its subject is absent. Rationale: github-actions-align/templates/README.md#repoyml
version: '3'

tasks:
  ci:
    desc: All repo-level checks
    cmds:
      - task: actions
      - task: yaml
      - task: docker
      - task: helm

  actions:
    desc: Lint GitHub Actions workflows (only when they changed)
    cmds:
      - task: actions:local-refs
      - |
        set -eu
        [ -d .github/workflows ] || { echo "no workflows — skipping actionlint"; exit 0; }
        base="${BASE_REF:-HEAD~1}"
        if git rev-parse --verify --quiet "${base}" >/dev/null; then
          if [ -z "$(git diff --name-only "${base}" HEAD -- .github/workflows)" ]; then
            echo "no workflow changes since ${base} — skipping actionlint"
            exit 0
          fi
        fi
        command -v actionlint >/dev/null \
          || { echo "actionlint not installed: go install github.com/rhysd/actionlint/cmd/actionlint@latest" >&2; exit 1; }
        actionlint

  actions:local-refs:
    desc: "Assert every local `uses:` reference actually exists"
    cmds:
      # `find -print0 | xargs -0` and NOT a bare `*.yml *.yaml` glob pair: when one
      # glob has no match, awk dies on the literal argument, 2>/dev/null hides it,
      # and the pipe swallows the status — so an all-.yaml repo silently passed.
      - |
        set -eu
        [ -d .github/workflows ] || exit 0
        files=$(find .github/workflows -type f \( -name '*.yml' -o -name '*.yaml' \))
        [ -n "${files}" ] || { echo "no workflow files — nothing to check"; exit 0; }
        fail=0
        # shellcheck disable=SC2086  # deliberate word split over the file list
        refs=$(awk '/uses:[[:space:]]*\.\//{
                 sub(/.*uses:[[:space:]]*/,""); sub(/[[:space:]]*#.*/,""); sub(/[[:space:]]*$/,""); print
               }' ${files} | sort -u)
        for ref in ${refs}; do
          case "${ref}" in
            *.yml|*.yaml)
              [ -f "${ref#./}" ] || { echo "MISSING workflow: ${ref}"; fail=1; } ;;
            *)
              d="${ref#./}"
              if [ ! -f "${d}/action.yml" ] && [ ! -f "${d}/action.yaml" ]; then
                echo "MISSING action:   ${ref} (no action.yml)"; fail=1
              fi ;;
          esac
        done
        [ "${fail}" = "0" ] || { echo "::error::a local uses: reference points at nothing"; exit 1; }
        echo "local uses: references ok"

  yaml:
    desc: yamllint, when a config is present
    cmds:
      # yamllint, NOT `uvx yamllint` — yamllint ships on the runner and uv does not.
      - |
        set -eu
        if [ ! -f .yamllint.yml ] && [ ! -f .yamllint.yaml ]; then
          echo "no .yamllint config — skipping"; exit 0
        fi
        command -v yamllint >/dev/null \
          || { echo "yamllint not installed: uv tool install yamllint" >&2; exit 1; }
        yamllint .

  docker:
    desc: hadolint every Dockerfile
    cmds:
      - |
        set -eu
        files=$(find . -name 'Dockerfile*' -not -path './.git/*' -not -path '*/node_modules/*' -not -path '*/vendor/*')
        [ -n "${files}" ] || { echo "no Dockerfile — skipping hadolint"; exit 0; }
        command -v hadolint >/dev/null \
          || { echo "hadolint not installed: brew install hadolint" >&2; exit 1; }
        echo "${files}" | xargs hadolint

  chart:deps:
    desc: Register classic dependency repos and build chart dependencies
    cmds:
      # Single source of truth for dependency resolution — ci-chart.yml calls this
      # too. Without it `helm template` fails once the vendored .tgz is deleted, as
      # the migration instructs.
      - |
        set -eu
        for c in $(find . -name Chart.yaml -not -path './.git/*' -not -path '*/charts/*'); do
          d=$(dirname "${c}")
          count=$(yq '.dependencies | length // 0' "${c}")
          [ "${count}" -gt 0 ] || continue
          i=0
          while [ "${i}" -lt "${count}" ]; do
            name=$(yq ".dependencies[${i}].name" "${c}")
            repo=$(yq ".dependencies[${i}].repository" "${c}")
            case "${repo}" in
              oci://*|""|null) : ;;
              *) echo "helm repo add ${name} ${repo}"; helm repo add "${name}" "${repo}" >/dev/null ;;
            esac
            i=$((i + 1))
          done
          echo "helm dependency build ${d}"
          helm dependency build "${d}"   # build, NOT update — honours Chart.lock
        done

  helm:
    desc: helm lint + template, when a chart is present
    cmds:
      - task: chart:deps
      - |
        set -eu
        charts=$(find . -name Chart.yaml -not -path './.git/*' -not -path '*/charts/*')
        [ -n "${charts}" ] || { echo "no chart — skipping helm lint"; exit 0; }
        command -v helm >/dev/null \
          || { echo "helm not installed: brew install helm" >&2; exit 1; }
        for c in ${charts}; do
          d=$(dirname "${c}")
          echo "linting ${d}"
          helm lint "${d}"
          helm template release-test "${d}" >/dev/null
        done
```

Create `.taskfiles/go.yml`:

```yaml
# Go module — checks fail on drift, never fix it. From the github-actions-align template with one
# deliberate deviation (design D25): lint and fmt run through bin/custom-gcl, the golangci-lint
# binary built with the tricorder plugin, because the stock binary cannot load it.
version: '3'

tasks:
  ci:
    desc: All Go checks
    cmds:
      - task: fmt:check
      - task: tidy:check
      - task: lint
      - task: vuln
      - task: test

  gcl:build:
    desc: Build bin/custom-gcl (golangci-lint + tricorder) when its inputs change
    sources:
      - .custom-gcl.yml
      - go.mod
      - go.sum
      - '**/*.go'
      - exclude: '**/testdata/**'
      - exclude: 'e2e/**'
      - exclude: 'docs/**'
    generates:
      - bin/custom-gcl
    cmds:
      # Clones golangci-lint over the network; sources/generates skip it when nothing changed.
      - golangci-lint custom

  lint:
    desc: golangci-lint with the tricorder plugin
    deps: [gcl:build]
    cmds:
      - bin/custom-gcl run

  fmt:
    desc: Format Go sources
    deps: [gcl:build]
    cmds:
      - bin/custom-gcl fmt

  fmt:check:
    desc: Fail if sources are unformatted
    deps: [gcl:build]
    cmds:
      - bin/custom-gcl fmt --diff

  tidy:check:
    desc: Fail if go.mod/go.sum are not tidy
    cmds:
      - go mod tidy -diff   # -diff exits non-zero; a bare `tidy` MUTATES go.mod in CI

  vuln:
    desc: Scan dependencies for known vulnerabilities
    cmds:
      - |
        set -eu
        command -v govulncheck >/dev/null \
          || { echo "govulncheck not installed: go install golang.org/x/vuln/cmd/govulncheck@latest" >&2; exit 1; }
        govulncheck ./...

  test:
    desc: Run tests with the race detector
    cmds:
      - go test ./... -race

  build:
    desc: Build binaries into ./bin/
    cmds:
      - go build -o bin/ ./...
```

Create `.taskfiles/tricorder.yml`:

```yaml
# go-tricorder's own tasks; included with flatten: true, so they run as `task e2e` etc.
version: '3'

tasks:
  e2e:
    desc: End-to-end tests through bin/custom-gcl (design §10.2)
    deps: [go:gcl:build]
    cmds:
      - go test -tags e2e -count=1 ./e2e/...

  floor:check:
    desc: Assert config/golangci.yml is a superset of the fleet floor (design §8.1)
    cmds:
      - sh scripts/floor-check.sh

  docs:mgg:
    desc: Regenerate docs/proposed/modern-go-guidelines.md from the use-modern-go CLI (design §9.1)
    cmds:
      - sh scripts/mgg-snapshot.sh
```

- [ ] **Step 3: Write the failing test**


Create `internal/gover/gover_test.go`:

```go
package gover

import (
	"go/ast"
	"go/types"
	"testing"

	"golang.org/x/tools/go/analysis"
)

func TestAtLeast(t *testing.T) {
	tests := []struct {
		name string
		fv   string
		gate string
		want bool
	}{
		{name: "empty_version_never_passes", fv: "", gate: "go1.19", want: false},
		{name: "equal_language_version", fv: "go1.26", gate: "go1.26", want: true},
		{name: "patch_version_satisfies_language_gate", fv: "go1.26.0", gate: "go1.26", want: true},
		{name: "later_patch_satisfies_gate", fv: "go1.27.1", gate: "go1.26", want: true},
		{name: "below_gate", fv: "go1.18", gate: "go1.19", want: false},
		{name: "above_gate", fv: "go1.27", gate: "go1.24", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := AtLeast(tt.fv, tt.gate); got != tt.want {
				t.Errorf("AtLeast(%q, %q) = %v, want %v", tt.fv, tt.gate, got, tt.want)
			}
		})
	}
}

func TestFileAtLeastWithoutRecordedVersion(t *testing.T) {
	file := &ast.File{}
	tests := []struct {
		name string
		pass *analysis.Pass
	}{
		{name: "nil_types_info", pass: &analysis.Pass{}},
		{name: "missing_entry", pass: &analysis.Pass{TypesInfo: &types.Info{FileVersions: map[*ast.File]string{}}}},
		{name: "empty_entry", pass: &analysis.Pass{TypesInfo: &types.Info{FileVersions: map[*ast.File]string{file: ""}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if FileAtLeast(tt.pass, file, "go1.19") {
				t.Errorf("FileAtLeast(%s) = true, want false", tt.name)
			}
		})
	}
}
```

- [ ] **Step 4: Run it to see it fail**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test ./internal/gover/
```

Expected: FAIL — build failure `undefined: AtLeast` / `undefined: FileAtLeast` (no package source yet).

- [ ] **Step 5: Implement**


Create `internal/gover/doc.go`:

```go
// Package gover gates analyzer diagnostics on a file's Go language version.
package gover
```

Create `internal/gover/gover.go`:

```go
package gover

import (
	"go/ast"
	"go/version"

	"golang.org/x/tools/go/analysis"
)

// FileAtLeast reports whether file's Go language version is at least gate.
// gate must be a bare language version such as "go1.26".
// A file with no recorded version, or an empty one, never passes: the
// analyzer stays silent rather than suggest an idiom the module may not
// support.
func FileAtLeast(pass *analysis.Pass, file *ast.File, gate string) bool {
	if pass.TypesInfo == nil {
		return false
	}
	fv, ok := pass.TypesInfo.FileVersions[file]
	if !ok {
		return false
	}
	return AtLeast(fv, gate)
}

// AtLeast reports whether the Go version fv is at least the language
// version gate. An empty fv never passes. Patch components of fv are
// ignored, so "go1.26.3" satisfies "go1.26".
func AtLeast(fv, gate string) bool {
	if fv == "" {
		return false
	}
	return version.Compare(version.Lang(fv), gate) >= 0
}
```

Create `internal/scope/doc.go`:

```go
// Package scope selects the files an analyzer inspects: generated files
// are always skipped, and test files only when a rule asks for them.
package scope
```

Create `internal/scope/scope.go`:

```go
package scope

import (
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Files returns the pass's files an analyzer should inspect. Generated
// files are always excluded. Files ending in _test.go are included only
// when tests is true.
func Files(pass *analysis.Pass, tests bool) []*ast.File {
	files := make([]*ast.File, 0, len(pass.Files))
	for _, f := range pass.Files {
		if ast.IsGenerated(f) {
			continue
		}
		if !tests && IsTestFile(pass, f) {
			continue
		}
		files = append(files, f)
	}
	return files
}

// IsTestFile reports whether f is a _test.go file.
func IsTestFile(pass *analysis.Pass, f *ast.File) bool {
	return strings.HasSuffix(pass.Fset.Position(f.Package).Filename, "_test.go")
}
```

- [ ] **Step 6: Run the tests to see them pass**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go mod tidy && task test
```

Expected: `ok  github.com/jacaudi/tricorder/internal/gover`; `internal/scope` reports `[no test files]`; exit 0.


- [ ] **Step 7: Commit**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
git add go.mod go.sum .gitignore .yamllint.yml taskfile.yml .taskfiles internal
git commit -m "build: module skeleton, task contract, version gate and file scope

Co-Authored-By: Claude <noreply@anthropic.com>"
```
Expected: exit 0, and `git log -1 --format=%s` prints `build: module skeleton, task contract, version gate and file scope`. If `git commit` fails or waits on signing (the user's SSH signing runs through the signing agent), stop and report BLOCKED with the output. Never disable signing and never use `--no-verify`.


---

### Task 2: Registry, rule selection and the golangci-lint plugin

**Files:**
- Create: `doc.go`, `tricorder.go`, `tricorder_test.go`, `plugin/doc.go`, `plugin/plugin.go`, `plugin/plugin_test.go`, `.custom-gcl.yml`

**Interfaces:**
- Produces: `tricorder.All() []*analysis.Analyzer`; `tricorder.Select(disable []string) ([]*analysis.Analyzer, error)` (unknown name → error containing `unknown rule "<name>"` and `valid rules: ` followed by the registered names); `plugin.Name = "tricorder"`; `plugin.Settings` (one field, `Disable []string` with JSON key `disable`); `plugin.New(conf any) (register.LinterPlugin, error)`. Tasks 3–12 each add one import and one `All()` entry.

- [ ] **Step 1: Add the plugin dependency**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go get github.com/golangci/plugin-module-register@v0.1.2
```

Expected: `go: added github.com/golangci/plugin-module-register v0.1.2`

- [ ] **Step 2: Write the failing tests**


Create `tricorder_test.go`:

```go
package tricorder

import (
	"regexp"
	"strings"
	"testing"
)

var ruleID = regexp.MustCompile(`^[a-z]+$`)

func TestAllRuleIDsAreUniqueAndWellFormed(t *testing.T) {
	seen := map[string]bool{}
	for _, a := range All() {
		if !ruleID.MatchString(a.Name) {
			t.Errorf("rule ID %q does not match %s", a.Name, ruleID)
		}
		if seen[a.Name] {
			t.Errorf("rule ID %q is registered twice", a.Name)
		}
		seen[a.Name] = true
		if a.Doc == "" {
			t.Errorf("rule %q has an empty Doc", a.Name)
		}
	}
}

func TestSelectWithoutDisableReturnsAll(t *testing.T) {
	got, err := Select(nil)
	if err != nil {
		t.Fatalf("Select(nil) error = %v, want nil", err)
	}
	if len(got) != len(All()) {
		t.Errorf("Select(nil) returned %d analyzers, want %d", len(got), len(All()))
	}
}

func TestSelectRejectsUnknownRule(t *testing.T) {
	_, err := Select([]string{"nosuchrule"})
	if err == nil {
		t.Fatal("Select([nosuchrule]) error = nil, want an error")
	}
	if !strings.Contains(err.Error(), `unknown rule "nosuchrule"`) {
		t.Errorf("Select([nosuchrule]) error = %q, want it to name the unknown rule", err)
	}
}
```

Create `plugin/plugin_test.go`:

```go
package plugin

import (
	"strings"
	"testing"

	"github.com/golangci/plugin-module-register/register"
)

func TestNewAcceptsMissingSettings(t *testing.T) {
	p, err := New(nil)
	if err != nil {
		t.Fatalf("New(nil) error = %v, want nil", err)
	}
	if got := p.GetLoadMode(); got != register.LoadModeTypesInfo {
		t.Errorf("GetLoadMode() = %q, want %q", got, register.LoadModeTypesInfo)
	}
	if _, err := p.BuildAnalyzers(); err != nil {
		t.Errorf("BuildAnalyzers() error = %v, want nil", err)
	}
}

func TestNewRejectsUnknownSettingsKey(t *testing.T) {
	_, err := New(map[string]any{"disabel": []any{"ctxname"}})
	if err == nil {
		t.Fatal(`New({"disabel": ...}) error = nil, want an error`)
	}
	if !strings.Contains(err.Error(), "disabel") {
		t.Errorf("New error = %q, want it to name the unknown key", err)
	}
}

func TestBuildAnalyzersRejectsUnknownRule(t *testing.T) {
	p, err := New(map[string]any{"disable": []any{"nosuchrule"}})
	if err != nil {
		t.Fatalf("New error = %v, want nil", err)
	}
	if _, err := p.BuildAnalyzers(); err == nil {
		t.Error("BuildAnalyzers() error = nil, want an error for an unknown rule")
	}
}

func TestPluginIsRegistered(t *testing.T) {
	if _, err := register.GetPlugin(Name); err != nil {
		t.Errorf("register.GetPlugin(%q) error = %v, want the plugin registered by init", Name, err)
	}
}
```

- [ ] **Step 3: Run them to see them fail**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test . ./plugin/
```

Expected: FAIL — build failures (`undefined: All`, `undefined: Select`, `undefined: New`, `undefined: Name`).

- [ ] **Step 4: Implement**


Create `doc.go`:

```go
// Package tricorder is the registry of go-tricorder's analyzers: custom
// go/analysis rules that codify the go-standards gaps no maintained linter
// covers. The plugin package exposes them to golangci-lint as the single
// linter "tricorder".
package tricorder
```

Create `tricorder.go` (no analyzers yet; Tasks 3–12 register them):

```go
package tricorder

import (
	"fmt"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// All returns every tricorder analyzer, one per rule. Adding a rule means
// adding one line here; no other analyzer changes.
func All() []*analysis.Analyzer {
	return []*analysis.Analyzer{}
}

// Select returns All minus the analyzers named in disable. Every name in
// disable must be a known rule ID; an unknown name is an error that lists
// the valid IDs, so a typo fails loudly instead of silently enabling a rule.
func Select(disable []string) ([]*analysis.Analyzer, error) {
	all := All()
	valid := make([]string, 0, len(all))
	for _, a := range all {
		valid = append(valid, a.Name)
	}
	for _, name := range disable {
		if !slices.Contains(valid, name) {
			slices.Sort(valid)
			return nil, fmt.Errorf("tricorder: unknown rule %q in disable; valid rules: %s", name, strings.Join(valid, ", "))
		}
	}
	selected := make([]*analysis.Analyzer, 0, len(all))
	for _, a := range all {
		if !slices.Contains(disable, a.Name) {
			selected = append(selected, a)
		}
	}
	return selected, nil
}
```

Create `plugin/doc.go`:

```go
// Package plugin registers go-tricorder's analyzers with golangci-lint's
// module plugin system under the linter name "tricorder". golangci-lint
// custom blank-imports this package; registration happens in init.
package plugin
```

Create `plugin/plugin.go`:

```go
package plugin

import (
	"fmt"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder"
)

// Name is the linter name golangci-lint reports for every tricorder rule.
const Name = "tricorder"

// Settings is the tricorder block under linters.settings.custom.tricorder.settings.
type Settings struct {
	// Disable lists rule IDs to switch off. An unknown ID is an error.
	Disable []string `json:"disable"`
}

//nolint:gochecknoinits // module plugins register only via package init; golangci-lint custom blank-imports this package (go-standards §5.4, D26)
func init() {
	register.Plugin(Name, New)
}

// New decodes the plugin settings and returns the tricorder linter plugin.
//
//nolint:ireturn // signature fixed by register.NewPlugin (D28)
func New(conf any) (register.LinterPlugin, error) {
	settings, err := register.DecodeSettings[Settings](conf)
	if err != nil {
		return nil, fmt.Errorf("tricorder: decode settings: %w", err)
	}
	return &linterPlugin{settings: settings}, nil
}

type linterPlugin struct {
	settings Settings
}

// BuildAnalyzers returns every tricorder analyzer except the disabled ones.
func (p *linterPlugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	analyzers, err := tricorder.Select(p.settings.Disable)
	if err != nil {
		return nil, fmt.Errorf("build analyzers: %w", err)
	}
	return analyzers, nil
}

// GetLoadMode requests full type information; every rule needs it.
func (p *linterPlugin) GetLoadMode() string {
	return register.LoadModeTypesInfo
}
```

Create `.custom-gcl.yml`:

```yaml
version: v2.14.0
name: custom-gcl
destination: ./bin
plugins:
  - module: github.com/jacaudi/tricorder
    import: github.com/jacaudi/tricorder/plugin
    path: .
```

- [ ] **Step 5: Run the tests to see them pass**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go mod tidy && task test
```

Expected: `ok` for `github.com/jacaudi/tricorder`, `internal/gover`, `plugin`; exit 0.

- [ ] **Step 6: Build the custom binary**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
task go:gcl:build && bin/custom-gcl version
```

Expected: exit 0 and a version line starting `golangci-lint has version v2.14.0-custom-gcl`. (`golangci-lint custom` needs network access.)


- [ ] **Step 7: Commit**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
git add doc.go tricorder.go tricorder_test.go plugin .custom-gcl.yml go.mod go.sum
git commit -m "feat: analyzer registry, rule selection and tricorder plugin

Co-Authored-By: Claude <noreply@anthropic.com>"
```
Expected: exit 0, and `git log -1 --format=%s` prints `feat: analyzer registry, rule selection and tricorder plugin`. If `git commit` fails or waits on signing (the user's SSH signing runs through the signing agent), stop and report BLOCKED with the output. Never disable signing and never use `--no-verify`.


---

### Task 3: Analyzer `ctxname`

**Files:**
- Create: `analyzers/ctxname/ctxname_test.go`, `analyzers/ctxname/testdata/a/a.go`, `analyzers/ctxname/testdata/a/a_test.go`, `analyzers/ctxname/testdata/a/gen.go`, `analyzers/ctxname/testdata/a/go.mod`, `analyzers/ctxname/doc.go`, `analyzers/ctxname/ctxname.go`
- Modify: `tricorder.go` (additive: one import line and one `All()` entry) and `tricorder_test.go` (append two tests that need a registered rule); `go.mod`, `go.sum` (`go mod tidy` adds what analysistest needs)

**Interfaces:**
- Consumes: `scope.Files` from Task 1.
- Produces: `ctxname.Analyzer *analysis.Analyzer` with `Name: "ctxname"`; it flags a `context.Context` parameter not named `ctx` (design §6.2).

- [ ] **Step 1: Write the failing test and its fixtures**


Create `analyzers/ctxname/ctxname_test.go`:

```go
package ctxname_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/ctxname"
)

func TestCtxname(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), ctxname.Analyzer, "./...")
}
```

Create `analyzers/ctxname/testdata/a/a.go`:

```go
package a

import "context"

func good(ctx context.Context) {}

func blank(_ context.Context) {}

func unnamed(context.Context) {}

func bad(c context.Context) {} // want `context.Context parameter "c" is not named ctx`

func badSecond(n int, parent context.Context) {} // want `context.Context parameter "parent" is not named ctx`

func two(a, b context.Context) {}

type T struct{}

func (T) method(c context.Context) {} // want `context.Context parameter "c" is not named ctx`

var lit = func(c context.Context) {} // want `context.Context parameter "c" is not named ctx`

func shadow(ctx context.Context) {
	f := func(ctx context.Context) {}
	f(ctx)
}

type iface interface {
	Do(c context.Context)
}

type fn func(c context.Context)

type aliasCtx = context.Context

func viaAlias(c aliasCtx) {} // want `context.Context parameter "c" is not named ctx`
```

Create `analyzers/ctxname/testdata/a/a_test.go`:

```go
package a

import "context"

func helper(c context.Context) {} // want `context.Context parameter "c" is not named ctx`
```

Create `analyzers/ctxname/testdata/a/gen.go`:

```go
// Code generated for tests; proves generated files are skipped. DO NOT EDIT.

package a

import "context"

func generated(c context.Context) {}
```

Create `analyzers/ctxname/testdata/a/go.mod`:

```text
module a

go 1.26
```

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go mod tidy && grep -c 'golang.org/x/sync v0.23.0 // indirect\|golang.org/x/mod v0.41.0 // indirect' go.mod
```

Expected: `2` — the analysistest test pulls in `go/packages`, which needs these indirect requires in go.mod and go.sum.


- [ ] **Step 2: Run it to see it fail**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test ./analyzers/ctxname/
```

Expected: FAIL — build failure (`no non-test Go files` or `undefined: ctxname.Analyzer`).

- [ ] **Step 3: Implement**


Create `analyzers/ctxname/doc.go`:

```go
// Package ctxname reports a context.Context parameter that is not named ctx
// (go-standards §13).
package ctxname
```

Create `analyzers/ctxname/ctxname.go`:

```go
package ctxname

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a function whose single context.Context parameter is
// named something other than ctx.
var Analyzer = &analysis.Analyzer{
	Name: "ctxname",
	Doc:  "reports a context.Context parameter not named ctx (go-standards §13)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-ctxname",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			switch fn := n.(type) {
			case *ast.FuncDecl:
				check(pass, fn.Type)
			case *ast.FuncLit:
				check(pass, fn.Type)
			}
			return true
		})
	}
	return nil, nil
}

func check(pass *analysis.Pass, ft *ast.FuncType) {
	var ctxParams []*ast.Ident
	unnamed := 0
	for _, field := range ft.Params.List {
		if !isContext(pass.TypesInfo.TypeOf(field.Type)) {
			continue
		}
		if len(field.Names) == 0 {
			unnamed++
			continue
		}
		ctxParams = append(ctxParams, field.Names...)
	}
	if len(ctxParams)+unnamed != 1 || len(ctxParams) != 1 {
		return
	}
	name := ctxParams[0]
	if name.Name == "ctx" || name.Name == "_" {
		return
	}
	pass.Reportf(name.Pos(), "context.Context parameter %q is not named ctx; rename it ctx (go-standards §13)", name.Name)
}

func isContext(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named) // aliases of context.Context count too
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == "context" && obj.Name() == "Context"
}
```

- [ ] **Step 4: Run the test to see it pass**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test ./analyzers/ctxname/
```

Expected: `ok  github.com/jacaudi/tricorder/analyzers/ctxname`

- [ ] **Step 5: Register the analyzer**

In `tricorder.go`, make these two exact edits (each old text occurs exactly once):


Edit 1 — replace:

```go
	"golang.org/x/tools/go/analysis"
)
```

with:

```go
	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/analyzers/ctxname"
)
```


Edit 2 — replace:

```go
	return []*analysis.Analyzer{}
```

with:

```go
	return []*analysis.Analyzer{
		ctxname.Analyzer,
	}
```


Append this to the end of `tricorder_test.go` (after the last `}`, with one blank line before it). These two are characterization tests of Task 2's `Select`: they need a registered rule, so they arrive now and pass immediately. That is expected, not a TDD violation:

```go
func TestSelectDisablesNamedRule(t *testing.T) {
	got, err := Select([]string{"ctxname"})
	if err != nil {
		t.Fatalf("Select([ctxname]) error = %v, want nil", err)
	}
	if len(got) != len(All())-1 {
		t.Errorf("Select([ctxname]) returned %d analyzers, want %d", len(got), len(All())-1)
	}
	for _, a := range got {
		if a.Name == "ctxname" {
			t.Error("Select([ctxname]) still includes ctxname")
		}
	}
}

func TestSelectErrorListsValidRules(t *testing.T) {
	_, err := Select([]string{"nosuchrule"})
	if err == nil || !strings.Contains(err.Error(), "valid rules: ") || !strings.Contains(err.Error(), "ctxname") {
		t.Errorf("Select([nosuchrule]) error = %v, want it to list the valid rules, including ctxname", err)
	}
}
```


Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
gofmt -l tricorder.go; grep -cE '^[[:space:]]+[a-z]+\.Analyzer,$' tricorder.go; go test ./... && go vet ./...
```

Expected: gofmt prints nothing; the count is `1`; every package `ok` (or `[no test files]`), vet prints nothing; exit 0.


- [ ] **Step 6: Commit**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
git add analyzers/ctxname tricorder.go tricorder_test.go go.mod go.sum
git commit -m "feat(analyzers): add ctxname rule

Co-Authored-By: Claude <noreply@anthropic.com>"
```
Expected: exit 0, and `git log -1 --format=%s` prints `feat(analyzers): add ctxname rule`. If `git commit` fails or waits on signing (the user's SSH signing runs through the signing agent), stop and report BLOCKED with the output. Never disable signing and never use `--no-verify`.


---

### Task 4: Analyzer `cobrarune`

**Files:**
- Create: `analyzers/cobrarune/cobrarune_test.go`, `analyzers/cobrarune/testdata/src/a/a.go`, `analyzers/cobrarune/testdata/src/github.com/spf13/cobra/cobra.go`, `analyzers/cobrarune/doc.go`, `analyzers/cobrarune/cobrarune.go`
- Modify: `tricorder.go` (additive: one import line and one `All()` entry)

**Interfaces:**
- Consumes: `scope.Files` from Task 1.
- Produces: `cobrarune.Analyzer *analysis.Analyzer` with `Name: "cobrarune"`; it flags `cobra.Command` `Run` instead of `RunE` (design §6.1).

- [ ] **Step 1: Write the failing test and its fixtures**


Create `analyzers/cobrarune/cobrarune_test.go`:

```go
package cobrarune_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/cobrarune"
)

func TestCobrarune(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), cobrarune.Analyzer, "a")
}
```

Create `analyzers/cobrarune/testdata/src/a/a.go`:

```go
package a

import "github.com/spf13/cobra"

func newGoodCmd() *cobra.Command {
	return &cobra.Command{
		Use:    "good",
		RunE:   func(cmd *cobra.Command, args []string) error { return nil },
		PreRun: func(cmd *cobra.Command, args []string) {},
	}
}

func newBadCmd() *cobra.Command {
	return &cobra.Command{
		Use: "bad",
		Run: func(cmd *cobra.Command, args []string) {}, // want `Run swallows errors; use RunE`
	}
}

func valueLiteral() cobra.Command {
	return cobra.Command{Run: nil} // want `Run swallows errors; use RunE`
}

func assigned() {
	cmd := &cobra.Command{}
	cmd.Run = func(cmd *cobra.Command, args []string) {} // want `Run swallows errors; use RunE`
	cmd.RunE = func(cmd *cobra.Command, args []string) error { return nil }
}

type other struct{ Run func() }

func notCobra() {
	o := other{Run: func() {}}
	o.Run = nil
	_ = o
}

type cmdAlias = cobra.Command

func aliased() *cmdAlias { return &cmdAlias{Run: nil} } // want `Run swallows errors; use RunE`
```

Create `analyzers/cobrarune/testdata/src/github.com/spf13/cobra/cobra.go`:

```go
// Package cobra is a minimal stub of github.com/spf13/cobra for tests.
package cobra

// Command mirrors the cobra.Command fields the analyzer inspects.
type Command struct {
	Use     string
	Run     func(cmd *Command, args []string)
	RunE    func(cmd *Command, args []string) error
	PreRun  func(cmd *Command, args []string)
	PreRunE func(cmd *Command, args []string) error
}
```

- [ ] **Step 2: Run it to see it fail**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test ./analyzers/cobrarune/
```

Expected: FAIL — build failure (`no non-test Go files` or `undefined: cobrarune.Analyzer`).

- [ ] **Step 3: Implement**


Create `analyzers/cobrarune/doc.go`:

```go
// Package cobrarune reports a cobra.Command that sets Run instead of RunE
// (go-standards §6).
package cobrarune
```

Create `analyzers/cobrarune/cobrarune.go`:

```go
package cobrarune

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

const message = "Run swallows errors; use RunE and return the error (go-standards §6)"

// Analyzer reports cobra.Command values that set Run instead of RunE.
var Analyzer = &analysis.Analyzer{
	Name: "cobrarune",
	Doc:  "reports a cobra.Command that sets Run instead of RunE (go-standards §6)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-cobrarune",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CompositeLit:
				checkLiteral(pass, n)
			case *ast.AssignStmt:
				checkAssign(pass, n)
			}
			return true
		})
	}
	return nil, nil
}

func checkLiteral(pass *analysis.Pass, lit *ast.CompositeLit) {
	if !isCommand(pass.TypesInfo.TypeOf(lit)) {
		return
	}
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if key, ok := kv.Key.(*ast.Ident); ok && key.Name == "Run" {
			pass.Reportf(key.Pos(), message)
		}
	}
}

func checkAssign(pass *analysis.Pass, as *ast.AssignStmt) {
	for _, lhs := range as.Lhs {
		sel, ok := lhs.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Run" {
			continue
		}
		if isCommand(pass.TypesInfo.TypeOf(sel.X)) {
			pass.Reportf(sel.Pos(), message)
		}
	}
}

// isCommand reports whether t is cobra.Command or *cobra.Command.
func isCommand(t types.Type) bool {
	t = types.Unalias(t)
	if ptr, ok := t.(*types.Pointer); ok {
		t = types.Unalias(ptr.Elem())
	}
	named, ok := t.(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == "github.com/spf13/cobra" && obj.Name() == "Command"
}
```

- [ ] **Step 4: Run the test to see it pass**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test ./analyzers/cobrarune/
```

Expected: `ok  github.com/jacaudi/tricorder/analyzers/cobrarune`

- [ ] **Step 5: Register the analyzer**

In `tricorder.go`, make these two exact edits (each old text occurs exactly once):


Edit 1 — replace:

```go
	"github.com/jacaudi/tricorder/analyzers/ctxname"
```

with:

```go
	"github.com/jacaudi/tricorder/analyzers/cobrarune"
	"github.com/jacaudi/tricorder/analyzers/ctxname"
```


Edit 2 — replace:

```go
		ctxname.Analyzer,
```

with:

```go
		cobrarune.Analyzer,
		ctxname.Analyzer,
```


Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
gofmt -l tricorder.go; grep -cE '^[[:space:]]+[a-z]+\.Analyzer,$' tricorder.go; go test ./... && go vet ./...
```

Expected: gofmt prints nothing; the count is `2`; every package `ok` (or `[no test files]`), vet prints nothing; exit 0.


- [ ] **Step 6: Commit**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
git add analyzers/cobrarune tricorder.go
git commit -m "feat(analyzers): add cobrarune rule

Co-Authored-By: Claude <noreply@anthropic.com>"
```
Expected: exit 0, and `git log -1 --format=%s` prints `feat(analyzers): add cobrarune rule`. If `git commit` fails or waits on signing (the user's SSH signing runs through the signing agent), stop and report BLOCKED with the output. Never disable signing and never use `--no-verify`.


---

### Task 5: Analyzer `chandir`

**Files:**
- Create: `analyzers/chandir/chandir_test.go`, `analyzers/chandir/testdata/a/a.go`, `analyzers/chandir/testdata/a/go.mod`, `analyzers/chandir/doc.go`, `analyzers/chandir/chandir.go`
- Modify: `tricorder.go` (additive: one import line and one `All()` entry)

**Interfaces:**
- Consumes: `scope.Files` from Task 1.
- Produces: `chandir.Analyzer *analysis.Analyzer` with `Name: "chandir"`; it flags a bidirectional channel parameter used in one direction (design §6.3).

- [ ] **Step 1: Write the failing test and its fixtures**


Create `analyzers/chandir/chandir_test.go`:

```go
package chandir_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/chandir"
)

func TestChandir(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), chandir.Analyzer, "./...")
}
```

Create `analyzers/chandir/testdata/a/a.go`:

```go
package a

func producer(out chan int) { // want `channel parameter out is only sent on; declare it chan<- int`
	out <- 1
	close(out)
}

func consumer(in chan string) int { // want `channel parameter in is only received from; declare it <-chan string`
	n := 0
	for range in {
		n++
	}
	v := <-in
	_ = v
	return n + len(in)
}

func selecting(in chan int, done chan struct{}) { // want `channel parameter in is only received from` `channel parameter done is only received from`
	select {
	case <-in:
	case <-done:
	}
}

func both(c chan int) {
	c <- 1
	<-c
}

func directional(out chan<- int, in <-chan int) {
	out <- <-in
}

func passedOn(c chan int) { producer(c) }

func unused(c chan int) {}

func lenOnly(c chan int) int { return len(c) }

func captured(c chan int) {
	go func() { c <- 1 }()
}

func forced(c chan int) { c <- 1 }

var handler func(chan int) = forced

type T struct{}

func (T) Push(c chan int) { c <- 1 } // want `channel parameter c is only sent on`

func usesT() { T{}.Push(nil) }

type Node struct{ Next *Node }

func (n Node) walk(c chan *Node) { c <- n.Next } // want `channel parameter c is only sent on; declare it chan<- \*Node`

type intChan = chan int

func viaAlias(out intChan) { out <- 1 } // want `channel parameter out is only sent on; declare it chan<- int`

type Box[T any] struct{}

func (Box[T]) Put(c chan T) {
	var z T
	c <- z
}

var boxPut func(chan int) = Box[int]{}.Put

type pusher struct{}

func (pusher) Send(c chan int) pusher { // want `channel parameter c is only sent on; declare it chan<- int`
	c <- 1
	return pusher{}
}

func (pusher) Wait() {}

func chained(c chan int) { pusher{}.Send(c).Wait() }

func gen[T any](c chan T) { // want `channel parameter c is only sent on; declare it chan<- T`
	var z T
	c <- z
}

func useGen(c chan int) { gen[int](c) }
```

Create `analyzers/chandir/testdata/a/go.mod`:

```text
module a

go 1.26
```

- [ ] **Step 2: Run it to see it fail**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test ./analyzers/chandir/
```

Expected: FAIL — build failure (`no non-test Go files` or `undefined: chandir.Analyzer`).

- [ ] **Step 3: Implement**


Create `analyzers/chandir/doc.go`:

```go
// Package chandir reports a bidirectional channel parameter that is only sent
// on or only received from (go-standards §13).
package chandir
```

Create `analyzers/chandir/chandir.go`:

```go
package chandir

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports chan T parameters used in only one direction.
var Analyzer = &analysis.Analyzer{
	Name: "chandir",
	Doc:  "reports a bidirectional channel parameter used in only one direction (go-standards §13)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-chandir",
	Run:  run,
}

type usage struct{ sends, recvs, other int }

func run(pass *analysis.Pass) (any, error) {
	// Value uses are collected from every file, generated ones included: a
	// function referenced only from generated code still has a forced signature.
	asValue := funcsUsedAsValues(pass, pass.Files)
	for _, f := range scope.Files(pass, true) {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || asValue[pass.TypesInfo.Defs[fn.Name]] {
				continue
			}
			checkFunc(pass, fn)
		}
	}
	return nil, nil
}

// funcsUsedAsValues returns the declared functions and methods referenced
// anywhere other than as the callee of a call: their signatures may be
// forced by a func type, so the parameter direction is not theirs to change.
// Uses are keyed by Origin so a use of an instantiated generic function or
// method matches its declaration.
func funcsUsedAsValues(pass *analysis.Pass, files []*ast.File) map[types.Object]bool {
	callees := map[*ast.Ident]bool{}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if id := calleeName(call.Fun); id != nil {
					callees[id] = true
				}
			}
			return true
		})
	}
	used := map[types.Object]bool{}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok || callees[id] {
				return true
			}
			if fn, ok := pass.TypesInfo.Uses[id].(*types.Func); ok {
				used[fn.Origin()] = true
			}
			return true
		})
	}
	return used
}

// calleeName returns the identifier naming the called function in f(),
// pkg.F(), x.M(), f[T]() and x.M[T](), looking through parentheses.
func calleeName(fun ast.Expr) *ast.Ident {
	fun = ast.Unparen(fun)
	switch idx := fun.(type) {
	case *ast.IndexExpr:
		fun = ast.Unparen(idx.X)
	case *ast.IndexListExpr:
		fun = ast.Unparen(idx.X)
	}
	if sel, ok := fun.(*ast.SelectorExpr); ok {
		return sel.Sel
	}
	id, _ := fun.(*ast.Ident)
	return id
}

func checkFunc(pass *analysis.Pass, fn *ast.FuncDecl) {
	for _, field := range fn.Type.Params.List {
		ch, ok := types.Unalias(pass.TypesInfo.TypeOf(field.Type)).(*types.Chan)
		if !ok || ch.Dir() != types.SendRecv {
			continue
		}
		for _, name := range field.Names {
			obj := pass.TypesInfo.Defs[name]
			if obj == nil || name.Name == "_" {
				continue
			}
			u := classify(pass, fn.Body, obj)
			if u.other > 0 || (u.sends == 0) == (u.recvs == 0) {
				continue
			}
			elem := types.TypeString(ch.Elem(), types.RelativeTo(pass.Pkg))
			if u.sends > 0 {
				pass.Reportf(name.Pos(), "channel parameter %s is only sent on; declare it chan<- %s (go-standards §13)", name.Name, elem)
			} else {
				pass.Reportf(name.Pos(), "channel parameter %s is only received from; declare it <-chan %s (go-standards §13)", name.Name, elem)
			}
		}
	}
}

// classify counts how obj is used in body. Any use it cannot place as a send,
// a receive, or a neutral len/cap counts as other.
func classify(pass *analysis.Pass, body *ast.BlockStmt, obj types.Object) usage {
	var u usage
	var stack []ast.Node
	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if id, ok := n.(*ast.Ident); ok && pass.TypesInfo.Uses[id] == obj {
			place(pass, &u, id, stack)
		}
		stack = append(stack, n)
		return true
	})
	return u
}

func place(pass *analysis.Pass, u *usage, id *ast.Ident, stack []ast.Node) {
	for _, anc := range stack {
		if _, ok := anc.(*ast.FuncLit); ok {
			u.other++ // captured by a closure: direction unknown
			return
		}
	}
	switch parent := stack[len(stack)-1].(type) {
	case *ast.SendStmt:
		if parent.Chan == id {
			u.sends++
			return
		}
	case *ast.UnaryExpr:
		if parent.Op == token.ARROW {
			u.recvs++
			return
		}
	case *ast.RangeStmt:
		if parent.X == id {
			u.recvs++
			return
		}
	case *ast.CallExpr:
		if b, ok := pass.TypesInfo.Uses[calleeIdent(parent)].(*types.Builtin); ok && len(parent.Args) == 1 {
			switch b.Name() {
			case "close":
				u.sends++
				return
			case "len", "cap":
				return
			}
		}
	}
	u.other++
}

func calleeIdent(call *ast.CallExpr) *ast.Ident {
	id, _ := ast.Unparen(call.Fun).(*ast.Ident)
	return id
}
```

- [ ] **Step 4: Run the test to see it pass**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test ./analyzers/chandir/
```

Expected: `ok  github.com/jacaudi/tricorder/analyzers/chandir`

- [ ] **Step 5: Register the analyzer**

In `tricorder.go`, make these two exact edits (each old text occurs exactly once):


Edit 1 — replace:

```go
	"github.com/jacaudi/tricorder/analyzers/cobrarune"
```

with:

```go
	"github.com/jacaudi/tricorder/analyzers/chandir"
	"github.com/jacaudi/tricorder/analyzers/cobrarune"
```


Edit 2 — replace:

```go
		cobrarune.Analyzer,
```

with:

```go
		chandir.Analyzer,
		cobrarune.Analyzer,
```


Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
gofmt -l tricorder.go; grep -cE '^[[:space:]]+[a-z]+\.Analyzer,$' tricorder.go; go test ./... && go vet ./...
```

Expected: gofmt prints nothing; the count is `3`; every package `ok` (or `[no test files]`), vet prints nothing; exit 0.


- [ ] **Step 6: Commit**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
git add analyzers/chandir tricorder.go
git commit -m "feat(analyzers): add chandir rule

Co-Authored-By: Claude <noreply@anthropic.com>"
```
Expected: exit 0, and `git log -1 --format=%s` prints `feat(analyzers): add chandir rule`. If `git commit` fails or waits on signing (the user's SSH signing runs through the signing agent), stop and report BLOCKED with the output. Never disable signing and never use `--no-verify`.


---

### Task 6: Analyzer `httptimeout`

**Files:**
- Create: `analyzers/httptimeout/httptimeout_test.go`, `analyzers/httptimeout/testdata/a/a.go`, `analyzers/httptimeout/testdata/a/a_test.go`, `analyzers/httptimeout/testdata/a/go.mod`, `analyzers/httptimeout/doc.go`, `analyzers/httptimeout/httptimeout.go`
- Modify: `tricorder.go` (additive: one import line and one `All()` entry)

**Interfaces:**
- Consumes: `scope.Files` from Task 1.
- Produces: `httptimeout.Analyzer *analysis.Analyzer` with `Name: "httptimeout"`; it flags an `http.Client` literal without `Timeout` (design §6.4, D42).

- [ ] **Step 1: Write the failing test and its fixtures**


Create `analyzers/httptimeout/httptimeout_test.go`:

```go
package httptimeout_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/httptimeout"
)

func TestHttptimeout(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), httptimeout.Analyzer, "./...")
}
```

Create `analyzers/httptimeout/testdata/a/a.go`:

```go
package a

import (
	"net/http"
	"time"
)

var timeout = 5 * time.Second

func clients() []*http.Client {
	return []*http.Client{
		{Timeout: 30 * time.Second},
		{Timeout: timeout},
		{}, // want `http.Client without a Timeout`
		{Transport: http.DefaultTransport}, // want `http.Client without a Timeout`
		{Timeout: 0}, // want `http.Client without a Timeout`
		&http.Client{}, // want `http.Client without a Timeout`
	}
}

type client = http.Client

func aliased() *client { return &client{} } // want `http.Client without a Timeout`
```

Create `analyzers/httptimeout/testdata/a/a_test.go`:

```go
package a

import "net/http"

var testClient = &http.Client{}
```

Create `analyzers/httptimeout/testdata/a/go.mod`:

```text
module a

go 1.26
```

- [ ] **Step 2: Run it to see it fail**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test ./analyzers/httptimeout/
```

Expected: FAIL — build failure (`no non-test Go files` or `undefined: httptimeout.Analyzer`).

- [ ] **Step 3: Implement**


Create `analyzers/httptimeout/doc.go`:

```go
// Package httptimeout reports an http.Client literal without a Timeout
// (go-standards §15.1).
package httptimeout
```

Create `analyzers/httptimeout/httptimeout.go`:

```go
package httptimeout

import (
	"go/ast"
	"go/constant"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

const message = "http.Client without a Timeout waits forever on a stalled server; set Timeout (go-standards §15.1)"

// Analyzer reports http.Client composite literals with no or a zero Timeout.
var Analyzer = &analysis.Analyzer{
	Name: "httptimeout",
	Doc:  "reports an http.Client literal without a Timeout (go-standards §15.1)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-httptimeout",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		ast.Inspect(f, func(n ast.Node) bool {
			if lit, ok := n.(*ast.CompositeLit); ok && isNamed(pass.TypesInfo.TypeOf(lit), "net/http", "Client") {
				check(pass, lit)
			}
			return true
		})
	}
	return nil, nil
}

func check(pass *analysis.Pass, lit *ast.CompositeLit) {
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return // positional literal: vet composites reports it; nothing to judge here
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok || key.Name != "Timeout" {
			continue
		}
		if v := pass.TypesInfo.Types[kv.Value].Value; v != nil && constant.Sign(v) == 0 {
			pass.Reportf(key.Pos(), message)
		}
		return
	}
	pass.Reportf(lit.Pos(), message)
}

// isNamed reports whether t, or the type t points to, is path.name. An elided
// literal inside []*T{...} has type *T.
func isNamed(t types.Type, path, name string) bool {
	t = types.Unalias(t)
	if ptr, ok := t.(*types.Pointer); ok {
		t = types.Unalias(ptr.Elem())
	}
	named, ok := t.(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == path && obj.Name() == name
}
```

- [ ] **Step 4: Run the test to see it pass**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test ./analyzers/httptimeout/
```

Expected: `ok  github.com/jacaudi/tricorder/analyzers/httptimeout`

- [ ] **Step 5: Register the analyzer**

In `tricorder.go`, make these two exact edits (each old text occurs exactly once):


Edit 1 — replace:

```go
	"github.com/jacaudi/tricorder/analyzers/ctxname"
```

with:

```go
	"github.com/jacaudi/tricorder/analyzers/ctxname"
	"github.com/jacaudi/tricorder/analyzers/httptimeout"
```


Edit 2 — replace:

```go
		ctxname.Analyzer,
```

with:

```go
		ctxname.Analyzer,
		httptimeout.Analyzer,
```


Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
gofmt -l tricorder.go; grep -cE '^[[:space:]]+[a-z]+\.Analyzer,$' tricorder.go; go test ./... && go vet ./...
```

Expected: gofmt prints nothing; the count is `4`; every package `ok` (or `[no test files]`), vet prints nothing; exit 0.


- [ ] **Step 6: Commit**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
git add analyzers/httptimeout tricorder.go
git commit -m "feat(analyzers): add httptimeout rule

Co-Authored-By: Claude <noreply@anthropic.com>"
```
Expected: exit 0, and `git log -1 --format=%s` prints `feat(analyzers): add httptimeout rule`. If `git commit` fails or waits on signing (the user's SSH signing runs through the signing agent), stop and report BLOCKED with the output. Never disable signing and never use `--no-verify`.


---

### Task 7: Analyzer `tlsfloor`

**Files:**
- Create: `analyzers/tlsfloor/tlsfloor_test.go`, `analyzers/tlsfloor/testdata/a/a.go`, `analyzers/tlsfloor/testdata/a/a_test.go`, `analyzers/tlsfloor/testdata/a/go.mod`, `analyzers/tlsfloor/doc.go`, `analyzers/tlsfloor/tlsfloor.go`
- Modify: `tricorder.go` (additive: one import line and one `All()` entry)

**Interfaces:**
- Consumes: `scope.Files` from Task 1.
- Produces: `tlsfloor.Analyzer *analysis.Analyzer` with `Name: "tlsfloor"`; it flags a `tls.Config` whose `MinVersion` is missing or below TLS 1.3 (design §6.5, D42).

- [ ] **Step 1: Write the failing test and its fixtures**


Create `analyzers/tlsfloor/tlsfloor_test.go`:

```go
package tlsfloor_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/tlsfloor"
)

func TestTlsfloor(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), tlsfloor.Analyzer, "./...")
}
```

Create `analyzers/tlsfloor/testdata/a/a.go`:

```go
package a

import "crypto/tls"

func configs(v uint16) []*tls.Config {
	return []*tls.Config{
		{MinVersion: tls.VersionTLS13},
		{MinVersion: v},
		{}, // want `tls.Config allows TLS below 1.3`
		{ServerName: "example.com"}, // want `tls.Config allows TLS below 1.3`
		{MinVersion: tls.VersionTLS12}, // want `tls.Config allows TLS below 1.3`
		{MinVersion: 0x0303}, // want `tls.Config allows TLS below 1.3`
	}
}

type tlsConf = tls.Config

func aliased() *tlsConf { return &tlsConf{} } // want `tls.Config allows TLS below 1.3`
```

Create `analyzers/tlsfloor/testdata/a/a_test.go`:

```go
package a

import "crypto/tls"

var testConfig = &tls.Config{InsecureSkipVerify: true}
```

Create `analyzers/tlsfloor/testdata/a/go.mod`:

```text
module a

go 1.26
```

- [ ] **Step 2: Run it to see it fail**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test ./analyzers/tlsfloor/
```

Expected: FAIL — build failure (`no non-test Go files` or `undefined: tlsfloor.Analyzer`).

- [ ] **Step 3: Implement**


Create `analyzers/tlsfloor/doc.go`:

```go
// Package tlsfloor reports a tls.Config whose MinVersion is missing or below
// TLS 1.3 (go-standards §15.1, D22).
package tlsfloor
```

Create `analyzers/tlsfloor/tlsfloor.go`:

```go
package tlsfloor

import (
	"crypto/tls"
	"go/ast"
	"go/constant"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

const message = "tls.Config allows TLS below 1.3; set MinVersion: tls.VersionTLS13, or justify a downgrade with //nolint:tricorder // tlsfloor: <why> (go-standards §15.1)"

// Analyzer reports tls.Config literals whose MinVersion is missing or a
// constant below TLS 1.3.
var Analyzer = &analysis.Analyzer{
	Name: "tlsfloor",
	Doc:  "reports a tls.Config whose MinVersion is missing or below TLS 1.3 (go-standards §15.1)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-tlsfloor",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		ast.Inspect(f, func(n ast.Node) bool {
			if lit, ok := n.(*ast.CompositeLit); ok && isNamed(pass.TypesInfo.TypeOf(lit), "crypto/tls", "Config") {
				check(pass, lit)
			}
			return true
		})
	}
	return nil, nil
}

func check(pass *analysis.Pass, lit *ast.CompositeLit) {
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return // positional literal: vet composites reports it
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok || key.Name != "MinVersion" {
			continue
		}
		v := pass.TypesInfo.Types[kv.Value].Value
		if v == nil {
			return // not a constant: cannot judge statically
		}
		if n, ok := constant.Uint64Val(v); ok && n < tls.VersionTLS13 {
			pass.Reportf(key.Pos(), message)
		}
		return
	}
	pass.Reportf(lit.Pos(), message)
}

// isNamed reports whether t, or the type t points to, is path.name. An elided
// literal inside []*T{...} has type *T.
func isNamed(t types.Type, path, name string) bool {
	t = types.Unalias(t)
	if ptr, ok := t.(*types.Pointer); ok {
		t = types.Unalias(ptr.Elem())
	}
	named, ok := t.(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == path && obj.Name() == name
}
```

- [ ] **Step 4: Run the test to see it pass**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test ./analyzers/tlsfloor/
```

Expected: `ok  github.com/jacaudi/tricorder/analyzers/tlsfloor`

- [ ] **Step 5: Register the analyzer**

In `tricorder.go`, make these two exact edits (each old text occurs exactly once):


Edit 1 — replace:

```go
	"github.com/jacaudi/tricorder/analyzers/httptimeout"
```

with:

```go
	"github.com/jacaudi/tricorder/analyzers/httptimeout"
	"github.com/jacaudi/tricorder/analyzers/tlsfloor"
```


Edit 2 — replace:

```go
		httptimeout.Analyzer,
```

with:

```go
		httptimeout.Analyzer,
		tlsfloor.Analyzer,
```


Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
gofmt -l tricorder.go; grep -cE '^[[:space:]]+[a-z]+\.Analyzer,$' tricorder.go; go test ./... && go vet ./...
```

Expected: gofmt prints nothing; the count is `5`; every package `ok` (or `[no test files]`), vet prints nothing; exit 0.


- [ ] **Step 6: Commit**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
git add analyzers/tlsfloor tricorder.go
git commit -m "feat(analyzers): add tlsfloor rule

Co-Authored-By: Claude <noreply@anthropic.com>"
```
Expected: exit 0, and `git log -1 --format=%s` prints `feat(analyzers): add tlsfloor rule`. If `git commit` fails or waits on signing (the user's SSH signing runs through the signing agent), stop and report BLOCKED with the output. Never disable signing and never use `--no-verify`.


---

### Task 8: Analyzer `enumstringer`

**Files:**
- Create: `analyzers/enumstringer/enumstringer_test.go`, `analyzers/enumstringer/testdata/a/a.go`, `analyzers/enumstringer/testdata/a/go.mod`, `analyzers/enumstringer/doc.go`, `analyzers/enumstringer/enumstringer.go`
- Modify: `tricorder.go` (additive: one import line and one `All()` entry)

**Interfaces:**
- Consumes: `scope.Files` from Task 1.
- Produces: `enumstringer.Analyzer *analysis.Analyzer` with `Name: "enumstringer"`; it flags a sequential iota enum without `String()` (design §6.6).

- [ ] **Step 1: Write the failing test and its fixtures**


Create `analyzers/enumstringer/enumstringer_test.go`:

```go
package enumstringer_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/enumstringer"
)

func TestEnumstringer(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), enumstringer.Analyzer, "./...")
}
```

Create `analyzers/enumstringer/testdata/a/a.go`:

```go
package a

type Status int // want `enum type Status has no String method`

const (
	Active Status = iota
	Destroying
	Abandoned
)

type Level int

const (
	Low Level = iota + 1
	High
)

func (l Level) String() string { return "level" }

type Phase uint8 // want `enum type Phase has no String method`

const (
	Starting Phase = iota + 1
	Running
)

type Flag uint

const (
	FlagA Flag = 1 << iota
	FlagB
)

type ByteSize float64

const (
	KB ByteSize = 1 << (10 * (iota + 1))
	MB
)

type Port int

const (
	HTTP  Port = 80
	HTTPS Port = 443
)

type Color string

const (
	Red   Color = "red"
	Green Color = "green"
)

type Single int

const (
	OnlyOne Single = iota
)

type PtrString int // want `enum type PtrString has no String method`

const (
	P1 PtrString = iota
	P2
)

func (p *PtrString) String() string { return "p" }

type Mode int // want `enum type Mode has no String method`

type modeAlias = Mode

const (
	ModeA modeAlias = iota
	ModeB
)
```

Create `analyzers/enumstringer/testdata/a/go.mod`:

```text
module a

go 1.26
```

- [ ] **Step 2: Run it to see it fail**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test ./analyzers/enumstringer/
```

Expected: FAIL — build failure (`no non-test Go files` or `undefined: enumstringer.Analyzer`).

- [ ] **Step 3: Implement**


Create `analyzers/enumstringer/doc.go`:

```go
// Package enumstringer reports an iota enum type without a String method
// (go-standards §4.2; D21, D30).
package enumstringer
```

Create `analyzers/enumstringer/enumstringer.go`:

```go
package enumstringer

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports integer types declared as a sequential iota enum that do
// not implement fmt.Stringer.
var Analyzer = &analysis.Analyzer{
	Name: "enumstringer",
	Doc:  "reports an iota enum type without a String method (go-standards §4.2)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-enumstringer",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	reported := map[*types.TypeName]bool{}
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			tn := enumType(pass, gd)
			if tn == nil || reported[tn] || hasString(tn) {
				continue
			}
			reported[tn] = true
			pass.Reportf(tn.Pos(), "enum type %s has no String method; implement fmt.Stringer (go-standards §4.2)", tn.Name())
		}
	}
	return nil, nil
}

// enumType returns the enum's type name when gd is a sequential iota group
// (first value exactly iota or iota + <int literal>) of at least two
// constants of one package-local named integer type. Otherwise nil.
func enumType(pass *analysis.Pass, gd *ast.GenDecl) *types.TypeName {
	if len(gd.Specs) == 0 {
		return nil
	}
	first, ok := gd.Specs[0].(*ast.ValueSpec)
	if !ok || len(first.Names) == 0 || len(first.Values) == 0 || !isSequentialIota(pass, first.Values[0]) {
		return nil
	}
	named := localIntegerType(pass, first.Names[0])
	if named == nil || countOfType(pass, gd, named) < 2 {
		return nil
	}
	return named.Obj()
}

// localIntegerType returns the named integer type of the constant declared by
// name, when that type is declared in the package under analysis.
func localIntegerType(pass *analysis.Pass, name *ast.Ident) *types.Named {
	c, ok := pass.TypesInfo.Defs[name].(*types.Const)
	if !ok {
		return nil
	}
	named, ok := types.Unalias(c.Type()).(*types.Named)
	if !ok || named.Obj().Pkg() != pass.Pkg {
		return nil
	}
	basic, ok := named.Underlying().(*types.Basic)
	if !ok || basic.Info()&types.IsInteger == 0 {
		return nil
	}
	return named
}

// countOfType counts the constants in gd whose type is named.
func countOfType(pass *analysis.Pass, gd *ast.GenDecl, named *types.Named) int {
	count := 0
	for _, spec := range gd.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		for _, name := range vs.Names {
			if obj := pass.TypesInfo.Defs[name]; obj != nil && types.Identical(obj.Type(), named) {
				count++
			}
		}
	}
	return count
}

// isSequentialIota reports whether e is exactly iota or iota + <int literal>.
func isSequentialIota(pass *analysis.Pass, e ast.Expr) bool {
	if isIota(pass, e) {
		return true
	}
	bin, ok := e.(*ast.BinaryExpr)
	if !ok || bin.Op != token.ADD || !isIota(pass, bin.X) {
		return false
	}
	lit, ok := bin.Y.(*ast.BasicLit)
	return ok && lit.Kind == token.INT
}

func isIota(pass *analysis.Pass, e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && pass.TypesInfo.Uses[id] == types.Universe.Lookup("iota")
}

// hasString reports whether the type's value method set has String() string.
func hasString(tn *types.TypeName) bool {
	sel := types.NewMethodSet(tn.Type()).Lookup(tn.Pkg(), "String")
	if sel == nil {
		return false
	}
	sig, ok := sel.Type().(*types.Signature)
	if !ok || sig.Params().Len() != 0 || sig.Results().Len() != 1 {
		return false
	}
	return types.Identical(sig.Results().At(0).Type(), types.Typ[types.String])
}
```

- [ ] **Step 4: Run the test to see it pass**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test ./analyzers/enumstringer/
```

Expected: `ok  github.com/jacaudi/tricorder/analyzers/enumstringer`

- [ ] **Step 5: Register the analyzer**

In `tricorder.go`, make these two exact edits (each old text occurs exactly once):


Edit 1 — replace:

```go
	"github.com/jacaudi/tricorder/analyzers/ctxname"
```

with:

```go
	"github.com/jacaudi/tricorder/analyzers/ctxname"
	"github.com/jacaudi/tricorder/analyzers/enumstringer"
```


Edit 2 — replace:

```go
		ctxname.Analyzer,
```

with:

```go
		ctxname.Analyzer,
		enumstringer.Analyzer,
```


Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
gofmt -l tricorder.go; grep -cE '^[[:space:]]+[a-z]+\.Analyzer,$' tricorder.go; go test ./... && go vet ./...
```

Expected: gofmt prints nothing; the count is `6`; every package `ok` (or `[no test files]`), vet prints nothing; exit 0.


- [ ] **Step 6: Commit**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
git add analyzers/enumstringer tricorder.go
git commit -m "feat(analyzers): add enumstringer rule

Co-Authored-By: Claude <noreply@anthropic.com>"
```
Expected: exit 0, and `git log -1 --format=%s` prints `feat(analyzers): add enumstringer rule`. If `git commit` fails or waits on signing (the user's SSH signing runs through the signing agent), stop and report BLOCKED with the output. Never disable signing and never use `--no-verify`.


---

### Task 9: Analyzer `nogoinctor`

**Files:**
- Create: `analyzers/nogoinctor/nogoinctor_test.go`, `analyzers/nogoinctor/testdata/a/a.go`, `analyzers/nogoinctor/testdata/a/cmd/tool/main.go`, `analyzers/nogoinctor/testdata/a/eg.go`, `analyzers/nogoinctor/testdata/a/go.mod`, `analyzers/nogoinctor/testdata/a/xsync/errgroup/errgroup.go`, `analyzers/nogoinctor/testdata/a/xsync/go.mod`, `analyzers/nogoinctor/doc.go`, `analyzers/nogoinctor/nogoinctor.go`
- Modify: `tricorder.go` (additive: one import line and one `All()` entry)

**Interfaces:**
- Consumes: `scope.Files` from Task 1.
- Produces: `nogoinctor.Analyzer *analysis.Analyzer` with `Name: "nogoinctor"`; it flags goroutines started in `New*` functions and `Build` methods (design §6.8).

- [ ] **Step 1: Write the failing test and its fixtures**


Create `analyzers/nogoinctor/nogoinctor_test.go`:

```go
package nogoinctor_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/nogoinctor"
)

func TestNogoinctor(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), nogoinctor.Analyzer, "./...")
}
```

Create `analyzers/nogoinctor/testdata/a/a.go`:

```go
package a

import (
	"sync"
	"time"
)

type Worker struct{ wg sync.WaitGroup }

func NewWorker() *Worker {
	w := &Worker{}
	go w.loop() // want `NewWorker starts a goroutine; expose Start`
	return w
}

func NewPool() *Worker {
	w := &Worker{}
	w.wg.Go(w.loop) // want `NewPool starts a goroutine via sync.WaitGroup.Go`
	return w
}

func newTimer() *time.Timer {
	return time.AfterFunc(time.Second, func() {}) // want `newTimer starts a goroutine via time.AfterFunc`
}

func NewLazy() func() {
	return func() { go func() {}() }
}

func Newsletter() { go func() {}() }

func (w *Worker) Start() { go w.loop() }

type Builder struct{}

func (b *Builder) Build() *Worker {
	w := &Worker{}
	go w.loop() // want `Build starts a goroutine`
	return w
}

func Build() { go func() {}() }

type Factory struct{}

func (Factory) NewWorker() { go func() {}() }

func (w *Worker) loop() {}
```

Create `analyzers/nogoinctor/testdata/a/cmd/tool/main.go`:

```go
package main

func NewServer() { go func() {}() }

func main() { NewServer() }
```

Create `analyzers/nogoinctor/testdata/a/eg.go`:

```go
package a

import "golang.org/x/sync/errgroup"

func NewGroup() *errgroup.Group {
	g := &errgroup.Group{}
	g.Go(func() error { return nil }) // want `NewGroup starts a goroutine via errgroup.Group.Go`
	return g
}
```

Create `analyzers/nogoinctor/testdata/a/go.mod`:

```text
module a

go 1.26

require golang.org/x/sync v0.0.0

replace golang.org/x/sync => ./xsync
```

Create `analyzers/nogoinctor/testdata/a/xsync/errgroup/errgroup.go`:

```go
// Package errgroup is a minimal offline stub of golang.org/x/sync/errgroup for tests.
package errgroup

// Group mirrors errgroup.Group.
type Group struct{}

// Go mirrors errgroup.Group.Go.
func (g *Group) Go(f func() error) {}
```

Create `analyzers/nogoinctor/testdata/a/xsync/go.mod`:

```text
module golang.org/x/sync

go 1.26
```

- [ ] **Step 2: Run it to see it fail**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test ./analyzers/nogoinctor/
```

Expected: FAIL — build failure (`no non-test Go files` or `undefined: nogoinctor.Analyzer`).

- [ ] **Step 3: Implement**


Create `analyzers/nogoinctor/doc.go`:

```go
// Package nogoinctor reports goroutines started directly inside a library
// constructor or Build method (go-standards §13, §5.2).
package nogoinctor
```

Create `analyzers/nogoinctor/nogoinctor.go`:

```go
package nogoinctor

import (
	"go/ast"
	"go/types"
	"regexp"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

// constructorName matches NewFoo, New2, New_x and lowercase newFoo; the bare
// name New is checked separately so that a function named new is not matched.
var constructorName = regexp.MustCompile(`^[Nn]ew[A-Z0-9_]`)

// Analyzer reports goroutines started directly in New* functions and Build methods.
var Analyzer = &analysis.Analyzer{
	Name: "nogoinctor",
	Doc:  "reports goroutines started directly in a library constructor or Build method (go-standards §13)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-nogoinctor",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Name() == "main" {
		return nil, nil
	}
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || !inScope(fn) {
				continue
			}
			check(pass, fn)
		}
	}
	return nil, nil
}

// inScope reports whether fn is a New* function (no receiver) or a method named Build.
func inScope(fn *ast.FuncDecl) bool {
	if fn.Recv == nil {
		return fn.Name.Name == "New" || constructorName.MatchString(fn.Name.Name)
	}
	return fn.Name.Name == "Build"
}

func check(pass *analysis.Pass, fn *ast.FuncDecl) {
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false // work defined here runs later, not in the constructor
		case *ast.GoStmt:
			pass.Reportf(n.Pos(), "%s starts a goroutine; expose Start(ctx)/Stop() instead (go-standards §13)", fn.Name.Name)
		case *ast.CallExpr:
			if what := spawner(pass, n); what != "" {
				pass.Reportf(n.Pos(), "%s starts a goroutine via %s; expose Start(ctx)/Stop() instead (go-standards §13)", fn.Name.Name, what)
			}
		}
		return true
	})
}

// spawner names the goroutine-starting call, or returns "".
func spawner(pass *analysis.Pass, call *ast.CallExpr) string {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	fn, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Func)
	if !ok || fn.Pkg() == nil {
		return ""
	}
	switch fn.FullName() {
	case "(*sync.WaitGroup).Go":
		return "sync.WaitGroup.Go"
	case "(*golang.org/x/sync/errgroup.Group).Go":
		return "errgroup.Group.Go"
	case "time.AfterFunc":
		return "time.AfterFunc"
	}
	return ""
}
```

- [ ] **Step 4: Run the test to see it pass**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test ./analyzers/nogoinctor/
```

Expected: `ok  github.com/jacaudi/tricorder/analyzers/nogoinctor`

- [ ] **Step 5: Register the analyzer**

In `tricorder.go`, make these two exact edits (each old text occurs exactly once):


Edit 1 — replace:

```go
	"github.com/jacaudi/tricorder/analyzers/httptimeout"
```

with:

```go
	"github.com/jacaudi/tricorder/analyzers/httptimeout"
	"github.com/jacaudi/tricorder/analyzers/nogoinctor"
```


Edit 2 — replace:

```go
		httptimeout.Analyzer,
```

with:

```go
		httptimeout.Analyzer,
		nogoinctor.Analyzer,
```


Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
gofmt -l tricorder.go; grep -cE '^[[:space:]]+[a-z]+\.Analyzer,$' tricorder.go; go test ./... && go vet ./...
```

Expected: gofmt prints nothing; the count is `7`; every package `ok` (or `[no test files]`), vet prints nothing; exit 0.


- [ ] **Step 6: Commit**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
git add analyzers/nogoinctor tricorder.go
git commit -m "feat(analyzers): add nogoinctor rule

Co-Authored-By: Claude <noreply@anthropic.com>"
```
Expected: exit 0, and `git log -1 --format=%s` prints `feat(analyzers): add nogoinctor rule`. If `git commit` fails or waits on signing (the user's SSH signing runs through the signing agent), stop and report BLOCKED with the output. Never disable signing and never use `--no-verify`.


---

### Task 10: Analyzer `newval`

**Files:**
- Create: `analyzers/newval/newval_test.go`, `analyzers/newval/testdata/go125/a.go`, `analyzers/newval/testdata/go125/go.mod`, `analyzers/newval/testdata/go126/a.go`, `analyzers/newval/testdata/go126/a.go.golden`, `analyzers/newval/testdata/go126/go.mod`, `analyzers/newval/doc.go`, `analyzers/newval/newval.go`
- Modify: `tricorder.go` (additive: one import line and one `All()` entry)

**Interfaces:**
- Consumes: `scope.Files, gover.FileAtLeast` from Task 1.
- Produces: `newval.Analyzer *analysis.Analyzer` with `Name: "newval"`; it flags `x := <constant>; … &x` and fixes literal cases to `new(<literal>)` (design §6.7).

- [ ] **Step 1: Write the failing test and its fixtures**


Create `analyzers/newval/newval_test.go`:

```go
package newval_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/newval"
)

func TestNewval(t *testing.T) {
	analysistest.RunWithSuggestedFixes(t, filepath.Join(analysistest.TestData(), "go126"), newval.Analyzer, "./...")
}

func TestNewvalBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go125"), newval.Analyzer, "./...")
}
```

Create `analyzers/newval/testdata/go125/a.go`:

```go
package a

func belowGate() *int {
	timeout := 30
	return &timeout
}
```

Create `analyzers/newval/testdata/go125/go.mod`:

```text
module a

go 1.25
```

Create `analyzers/newval/testdata/go126/a.go`:

```go
package a

import "time"

type Config struct {
	Timeout *int
	Name    *string
	Delay   *time.Duration
	Debug   *bool
}

const limit = 10

func literals() Config {
	timeout := 30
	name := "svc"
	return Config{Timeout: &timeout, Name: &name} // want `timeout is declared only to take its address; use new\(30\)` `name is declared only to take its address; use new\("svc"\)`
}

func negative() *int {
	n := -1
	return &n // want `n is declared only to take its address; use new\(-1\)`
}

func namedConstant() Config {
	d := time.Second
	on := true
	return Config{Delay: &d, Debug: &on} // want `d is declared only to take its address; use new\(time.Second\)` `on is declared only to take its address; use new\(true\)`
}

func loop() []*int {
	var ps []*int
	x := 0
	for range 3 {
		ps = append(ps, &x)
	}
	return ps
}

func closure() func() *int {
	x := 0
	return func() *int { return &x }
}

func withGoto() []*int {
	var ps []*int
	x := 0
again:
	ps = append(ps, &x)
	if len(ps) < 3 {
		goto again
	}
	return ps
}

func shadowedNew() *int {
	new := func(int) *int { return nil }
	x := 1
	_ = new
	return &x
}

func shadowedIdent() *int {
	x := limit
	if limit := 20; limit > 0 {
		return &x
	}
	return nil
}

func nonConstant() *time.Time {
	start := time.Now()
	return &start
}

func usedTwice() *int {
	x := 1
	_ = x
	return &x
}

func sharedLine() (*int, int) {
	x := 30; y := 2
	return &x, y // want `x is declared only to take its address; use new\(30\)`
}

func reassignedSource(n int) *int {
	x := n
	n = 2
	_ = n
	return &x
}

func side() {}

func commentBefore() *int {
	/* note
	*/ x := 30
	side()
	return &x // want `x is declared only to take its address; use new\(30\)`
}

func commentAfter() *int {
	x := 40 /* note
	*/
	side()
	return &x // want `x is declared only to take its address; use new\(40\)`
}
```

Create `analyzers/newval/testdata/go126/a.go.golden`:

```go
package a

import "time"

type Config struct {
	Timeout *int
	Name    *string
	Delay   *time.Duration
	Debug   *bool
}

const limit = 10

func literals() Config {
	return Config{Timeout: new(30), Name: new("svc")} // want `timeout is declared only to take its address; use new\(30\)` `name is declared only to take its address; use new\("svc"\)`
}

func negative() *int {
	return new(-1) // want `n is declared only to take its address; use new\(-1\)`
}

func namedConstant() Config {
	d := time.Second
	on := true
	return Config{Delay: &d, Debug: &on} // want `d is declared only to take its address; use new\(time.Second\)` `on is declared only to take its address; use new\(true\)`
}

func loop() []*int {
	var ps []*int
	x := 0
	for range 3 {
		ps = append(ps, &x)
	}
	return ps
}

func closure() func() *int {
	x := 0
	return func() *int { return &x }
}

func withGoto() []*int {
	var ps []*int
	x := 0
again:
	ps = append(ps, &x)
	if len(ps) < 3 {
		goto again
	}
	return ps
}

func shadowedNew() *int {
	new := func(int) *int { return nil }
	x := 1
	_ = new
	return &x
}

func shadowedIdent() *int {
	x := limit
	if limit := 20; limit > 0 {
		return &x
	}
	return nil
}

func nonConstant() *time.Time {
	start := time.Now()
	return &start
}

func usedTwice() *int {
	x := 1
	_ = x
	return &x
}

func sharedLine() (*int, int) {
	x := 30; y := 2
	return &x, y // want `x is declared only to take its address; use new\(30\)`
}

func reassignedSource(n int) *int {
	x := n
	n = 2
	_ = n
	return &x
}

func side() {}

func commentBefore() *int {
	/* note
	*/ x := 30
	side()
	return &x // want `x is declared only to take its address; use new\(30\)`
}

func commentAfter() *int {
	x := 40 /* note
	*/
	side()
	return &x // want `x is declared only to take its address; use new\(40\)`
}
```

Create `analyzers/newval/testdata/go126/go.mod`:

```text
module a

go 1.26
```

- [ ] **Step 2: Run it to see it fail**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test ./analyzers/newval/
```

Expected: FAIL — build failure (`no non-test Go files` or `undefined: newval.Analyzer`).

- [ ] **Step 3: Implement**


Create `analyzers/newval/doc.go`:

```go
// Package newval reports a variable declared only to take its address, which
// Go 1.26 new(expr) replaces (modern-go-guidelines; design §6.7).
package newval
```

Create `analyzers/newval/newval.go`:

```go
package newval

import (
	"bytes"
	"go/ast"
	"go/printer"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/scope"
)

const gate = "go1.26"

// Analyzer reports x := <constant>; ... &x where new(<constant>) is equivalent.
var Analyzer = &analysis.Analyzer{
	Name: "newval",
	Doc:  "reports a variable declared only to take its address; use new(expr) (Go 1.26)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-newval",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		if !gover.FileAtLeast(pass, f, gate) {
			continue
		}
		for _, decl := range f.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil && !hasLabel(fn.Body) {
				checkFunc(pass, f, fn.Body)
			}
		}
	}
	return nil, nil
}

// hasLabel reports whether body contains a labeled statement (condition 4:
// a backward goto could re-run &x).
func hasLabel(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if _, ok := n.(*ast.LabeledStmt); ok {
			found = true
		}
		return !found
	})
	return found
}

type candidate struct {
	stmt *ast.AssignStmt
	obj  types.Object
	uses []*ast.Ident
}

func checkFunc(pass *analysis.Pass, f *ast.File, body *ast.BlockStmt) {
	cands := candidates(pass, body)
	if len(cands) == 0 {
		return
	}
	parents := recordUses(pass, body, cands)
	for _, c := range cands {
		if len(c.uses) != 1 {
			continue // condition 1: exactly one reference
		}
		anc := parents[c.uses[0]]
		addr, ok := anc[len(anc)-1].(*ast.UnaryExpr)
		if !ok || addr.Op != token.AND {
			continue
		}
		if !sameIteration(anc, c.stmt) || !resolvesSame(pass, c.stmt.Rhs[0], addr.Pos()) {
			continue
		}
		report(pass, f, c, addr)
	}
}

// candidates returns x := <constant> declarations in body, keyed by x.
func candidates(pass *analysis.Pass, body *ast.BlockStmt) map[types.Object]*candidate {
	cands := map[types.Object]*candidate{}
	ast.Inspect(body, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok || as.Tok != token.DEFINE || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
			return true
		}
		id, ok := as.Lhs[0].(*ast.Ident)
		if !ok || id.Name == "_" {
			return true
		}
		obj := pass.TypesInfo.Defs[id]
		if obj == nil || pass.TypesInfo.Types[as.Rhs[0]].Value == nil {
			return true // not a new variable, or not a compile-time constant
		}
		cands[obj] = &candidate{stmt: as, obj: obj}
		return true
	})
	return cands
}

// recordUses appends each reference to a candidate to its uses and returns
// the ancestor stack of every such reference.
func recordUses(pass *analysis.Pass, body *ast.BlockStmt, cands map[types.Object]*candidate) map[*ast.Ident][]ast.Node {
	var stack []ast.Node
	parents := map[*ast.Ident][]ast.Node{}
	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if id, ok := n.(*ast.Ident); ok {
			if c := cands[pass.TypesInfo.Uses[id]]; c != nil {
				c.uses = append(c.uses, id)
				parents[id] = slices.Clone(stack)
			}
		}
		stack = append(stack, n)
		return true
	})
	return parents
}

// sameIteration implements condition 2: no loop or closure lies between the
// declaration's block and the &x, so &x runs at most once per declaration.
func sameIteration(anc []ast.Node, decl *ast.AssignStmt) bool {
	start := -1
	for i, n := range anc {
		if b, ok := n.(*ast.BlockStmt); ok && slices.Contains(b.List, ast.Stmt(decl)) {
			start = i
		}
	}
	if start < 0 {
		return false
	}
	for _, n := range anc[start+1:] {
		switch n.(type) {
		case *ast.ForStmt, *ast.RangeStmt, *ast.FuncLit:
			return false
		}
	}
	return true
}

// resolvesSame implements conditions 3 and 5: new is the builtin at pos, and
// every identifier in expr resolves to the same object there as at its
// declaration.
func resolvesSame(pass *analysis.Pass, expr ast.Expr, pos token.Pos) bool {
	sc := pass.Pkg.Scope().Innermost(pos)
	if sc == nil {
		return false
	}
	if _, obj := sc.LookupParent("new", pos); obj != types.Universe.Lookup("new") {
		return false
	}
	ok := true
	ast.Inspect(expr, func(n ast.Node) bool {
		if sel, isSel := n.(*ast.SelectorExpr); isSel {
			ast.Inspect(sel.X, func(m ast.Node) bool { return checkIdent(pass, sc, m, pos, &ok) })
			return false
		}
		return checkIdent(pass, sc, n, pos, &ok)
	})
	return ok
}

func checkIdent(pass *analysis.Pass, sc *types.Scope, n ast.Node, pos token.Pos, ok *bool) bool {
	id, isIdent := n.(*ast.Ident)
	if !isIdent {
		return true
	}
	want := pass.TypesInfo.Uses[id]
	if want == nil {
		return true
	}
	if _, got := sc.LookupParent(id.Name, pos); got != want {
		*ok = false
	}
	return true
}

func report(pass *analysis.Pass, f *ast.File, c *candidate, addr *ast.UnaryExpr) {
	src := nodeText(pass.Fset, c.stmt.Rhs[0])
	d := analysis.Diagnostic{
		Pos:     addr.Pos(),
		End:     addr.End(),
		Message: c.obj.Name() + " is declared only to take its address; use new(" + src + ") (Go 1.26)",
	}
	if isLiteral(c.stmt.Rhs[0]) {
		if start, end, ok := lineRange(pass.Fset, f, c.stmt); ok {
			d.SuggestedFixes = []analysis.SuggestedFix{{
				Message: "replace with new(" + src + ")",
				TextEdits: []analysis.TextEdit{
					{Pos: addr.Pos(), End: addr.End(), NewText: []byte("new(" + src + ")")},
					{Pos: start, End: end},
				},
			}}
		}
	}
	pass.Report(d)
}

// isLiteral reports whether e is a basic literal, optionally with unary + or -.
func isLiteral(e ast.Expr) bool {
	if u, ok := e.(*ast.UnaryExpr); ok && (u.Op == token.SUB || u.Op == token.ADD) {
		e = u.X
	}
	_, ok := e.(*ast.BasicLit)
	return ok
}

// lineRange returns the byte range of the whole line(s) holding stmt, when
// stmt is alone on them, so deleting it leaves no blank indented line.
func lineRange(fset *token.FileSet, f *ast.File, stmt ast.Stmt) (start, end token.Pos, ok bool) {
	tf := fset.File(stmt.Pos())
	if tf == nil {
		return token.NoPos, token.NoPos, false
	}
	first := tf.Line(stmt.Pos())
	last := tf.Line(stmt.End())
	if last >= tf.LineCount() || !aloneOnLines(tf, f, stmt) {
		return token.NoPos, token.NoPos, false
	}
	start = tf.LineStart(first)
	end = tf.LineStart(last + 1)
	for _, n := range f.Comments {
		if n.Pos() < end && n.End() > start {
			return token.NoPos, token.NoPos, false // keep comments touching the line(s)
		}
	}
	return start, end, true
}

// aloneOnLines reports whether stmt shares none of its lines with a sibling
// statement or with its block's braces, so deleting those lines removes only stmt.
func aloneOnLines(tf *token.File, f *ast.File, stmt ast.Stmt) bool {
	var block *ast.BlockStmt
	ast.Inspect(f, func(n ast.Node) bool {
		if b, ok := n.(*ast.BlockStmt); ok && slices.Contains(b.List, stmt) {
			block = b
		}
		return block == nil
	})
	if block == nil {
		return false
	}
	first, last := tf.Line(stmt.Pos()), tf.Line(stmt.End())
	if tf.Line(block.Lbrace) == first || tf.Line(block.Rbrace) == last {
		return false
	}
	i := slices.Index(block.List, stmt)
	if i > 0 && tf.Line(block.List[i-1].End()) == first {
		return false
	}
	return i+1 == len(block.List) || tf.Line(block.List[i+1].Pos()) != last
}

func nodeText(fset *token.FileSet, n ast.Node) string {
	var buf bytes.Buffer
	if err := printer.Fprint(&buf, fset, n); err != nil {
		return "expr"
	}
	return buf.String()
}
```

- [ ] **Step 4: Run the test to see it pass**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test ./analyzers/newval/
```

Expected: `ok  github.com/jacaudi/tricorder/analyzers/newval`

- [ ] **Step 5: Register the analyzer**

In `tricorder.go`, make these two exact edits (each old text occurs exactly once):


Edit 1 — replace:

```go
	"github.com/jacaudi/tricorder/analyzers/httptimeout"
```

with:

```go
	"github.com/jacaudi/tricorder/analyzers/httptimeout"
	"github.com/jacaudi/tricorder/analyzers/newval"
```


Edit 2 — replace:

```go
		httptimeout.Analyzer,
```

with:

```go
		httptimeout.Analyzer,
		newval.Analyzer,
```


Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
gofmt -l tricorder.go; grep -cE '^[[:space:]]+[a-z]+\.Analyzer,$' tricorder.go; go test ./... && go vet ./...
```

Expected: gofmt prints nothing; the count is `8`; every package `ok` (or `[no test files]`), vet prints nothing; exit 0.


- [ ] **Step 6: Commit**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
git add analyzers/newval tricorder.go
git commit -m "feat(analyzers): add newval rule

Co-Authored-By: Claude <noreply@anthropic.com>"
```
Expected: exit 0, and `git log -1 --format=%s` prints `feat(analyzers): add newval rule`. If `git commit` fails or waits on signing (the user's SSH signing runs through the signing agent), stop and report BLOCKED with the output. Never disable signing and never use `--no-verify`.


---

### Task 11: Analyzer `benchloop`

**Files:**
- Create: `analyzers/benchloop/benchloop_test.go`, `analyzers/benchloop/testdata/go123/a.go`, `analyzers/benchloop/testdata/go123/a_test.go`, `analyzers/benchloop/testdata/go123/go.mod`, `analyzers/benchloop/testdata/go124/a.go`, `analyzers/benchloop/testdata/go124/a_test.go`, `analyzers/benchloop/testdata/go124/go.mod`, `analyzers/benchloop/doc.go`, `analyzers/benchloop/benchloop.go`
- Modify: `tricorder.go` (additive: one import line and one `All()` entry)

**Interfaces:**
- Consumes: `scope.Files, scope.IsTestFile, gover.FileAtLeast` from Task 1.
- Produces: `benchloop.Analyzer *analysis.Analyzer` with `Name: "benchloop"`; it suggests `b.Loop()` for `b.N` loops, no fix (design §6.9).

- [ ] **Step 1: Write the failing test and its fixtures**


Create `analyzers/benchloop/benchloop_test.go`:

```go
package benchloop_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/benchloop"
)

func TestBenchloop(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go124"), benchloop.Analyzer, "./...")
}

func TestBenchloopBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go123"), benchloop.Analyzer, "./...")
}
```

Create `analyzers/benchloop/testdata/go123/a.go`:

```go
package a

func work() int { return 1 }
```

Create `analyzers/benchloop/testdata/go123/a_test.go`:

```go
package a

import "testing"

func BenchmarkClassic(b *testing.B) {
	for i := 0; i < b.N; i++ {
		work()
	}
}
```

Create `analyzers/benchloop/testdata/go123/go.mod`:

```text
module a

go 1.23
```

Create `analyzers/benchloop/testdata/go124/a.go`:

```go
package a

func work() int { return 1 }
```

Create `analyzers/benchloop/testdata/go124/a_test.go`:

```go
package a

import "testing"

func BenchmarkClassic(b *testing.B) {
	for i := 0; i < b.N; i++ { // want `b.N loop lets the compiler drop the measured code`
		work()
	}
}

func BenchmarkRange(b *testing.B) {
	for range b.N { // want `b.N loop lets the compiler drop the measured code`
		work()
	}
}

func BenchmarkIndexUsed(b *testing.B) {
	s := make([]int, 8)
	for i := 0; i < b.N; i++ {
		s[i%8] = work()
	}
}

func BenchmarkTimer(b *testing.B) {
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		work()
		b.StartTimer()
	}
}

func BenchmarkTwoLoops(b *testing.B) {
	for range b.N {
		work()
	}
	for range b.N {
		work()
	}
}

func BenchmarkReportsN(b *testing.B) {
	for range b.N {
		work()
	}
	b.ReportMetric(float64(b.N), "ops")
}

func BenchmarkInClosure(b *testing.B) {
	b.Run("sub", func(b *testing.B) {
		for range b.N {
			work()
		}
	})
}

func BenchmarkAlready(b *testing.B) {
	for b.Loop() {
		work()
	}
}

func BenchmarkRangeAssign(b *testing.B) {
	var i int
	for i = range b.N {
		work()
	}
	_ = i
}
```

Create `analyzers/benchloop/testdata/go124/go.mod`:

```text
module a

go 1.24
```

- [ ] **Step 2: Run it to see it fail**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test ./analyzers/benchloop/
```

Expected: FAIL — build failure (`no non-test Go files` or `undefined: benchloop.Analyzer`).

- [ ] **Step 3: Implement**


Create `analyzers/benchloop/doc.go`:

```go
// Package benchloop suggests b.Loop for benchmark loops over b.N (Go 1.24;
// D7: reported without an auto-fix).
package benchloop
```

Create `analyzers/benchloop/benchloop.go`:

```go
package benchloop

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/scope"
)

const gate = "go1.24"

// Analyzer suggests for b.Loop() { ... } in place of a b.N loop.
var Analyzer = &analysis.Analyzer{
	Name: "benchloop",
	Doc:  "suggests b.Loop() for a benchmark loop over b.N (Go 1.24; no auto-fix, D7)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-benchloop",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		if !scope.IsTestFile(pass, f) || !gover.FileAtLeast(pass, f, gate) {
			continue
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "Benchmark") {
				continue
			}
			checkBenchmark(pass, fn)
		}
	}
	return nil, nil
}

func checkBenchmark(pass *analysis.Pass, fn *ast.FuncDecl) {
	b := benchParam(pass, fn)
	if b == nil || countBN(pass, fn.Body, b) != 1 || callsMethod(pass, fn.Body, b, "Loop") {
		return // conditions 2 and 5
	}
	for _, stmt := range fn.Body.List { // condition 1: directly in the body
		if loop, ok := bnLoop(pass, stmt, b); ok && !callsTimer(pass, loop, b) {
			pass.Reportf(stmt.Pos(), "%s.N loop lets the compiler drop the measured code and reruns setup; use for %s.Loop() { ... } (Go 1.24). It can skew nanosecond-scale benchmarks: suppress those with //nolint:tricorder // benchloop: <why>", b.Name(), b.Name())
		}
	}
}

// benchParam returns the benchmark's *testing.B parameter object.
func benchParam(pass *analysis.Pass, fn *ast.FuncDecl) types.Object {
	params := fn.Type.Params.List
	if len(params) != 1 || len(params[0].Names) != 1 {
		return nil
	}
	ptr, ok := pass.TypesInfo.TypeOf(params[0].Type).(*types.Pointer)
	if !ok {
		return nil
	}
	named, ok := ptr.Elem().(*types.Named)
	if !ok || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != "testing" || named.Obj().Name() != "B" {
		return nil
	}
	return pass.TypesInfo.Defs[params[0].Names[0]]
}

// isBN reports whether e is b.N for the benchmark parameter b.
func isBN(pass *analysis.Pass, e ast.Expr, b types.Object) bool {
	sel, ok := ast.Unparen(e).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "N" {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && pass.TypesInfo.Uses[id] == b
}

func countBN(pass *analysis.Pass, body *ast.BlockStmt, b types.Object) int {
	n := 0
	ast.Inspect(body, func(node ast.Node) bool {
		if e, ok := node.(ast.Expr); ok && isBN(pass, e, b) {
			n++
			return false
		}
		return true
	})
	return n
}

// bnLoop recognizes condition 3's loop shapes, with an unused index, and
// returns the loop body.
func bnLoop(pass *analysis.Pass, stmt ast.Stmt, b types.Object) (*ast.BlockStmt, bool) {
	switch loop := stmt.(type) {
	case *ast.ForStmt:
		return bnFor(pass, loop, b)
	case *ast.RangeStmt:
		return bnRange(pass, loop, b)
	}
	return nil, false
}

// bnFor matches for i := 0; i < b.N; i++ with i unused in the body.
func bnFor(pass *analysis.Pass, loop *ast.ForStmt, b types.Object) (*ast.BlockStmt, bool) {
	cond, ok := loop.Cond.(*ast.BinaryExpr)
	if !ok || cond.Op != token.LSS || !isBN(pass, cond.Y, b) {
		return nil, false
	}
	i, ok := cond.X.(*ast.Ident)
	if !ok || !initsZero(loop.Init, i) || !incs(loop.Post, i) || usesObj(pass, loop.Body, pass.TypesInfo.Uses[i]) {
		return nil, false
	}
	return loop.Body, true
}

// bnRange matches for range b.N and for i := range b.N with i unused in the
// body; an assigned outer index (for i = range b.N) is not condition 3's shape.
func bnRange(pass *analysis.Pass, loop *ast.RangeStmt, b types.Object) (*ast.BlockStmt, bool) {
	if !isBN(pass, loop.X, b) || loop.Value != nil || (loop.Key != nil && loop.Tok != token.DEFINE) {
		return nil, false
	}
	if id, ok := loop.Key.(*ast.Ident); ok && id.Name != "_" && usesObj(pass, loop.Body, pass.TypesInfo.Defs[id]) {
		return nil, false
	}
	return loop.Body, true
}

func initsZero(init ast.Stmt, i *ast.Ident) bool {
	as, ok := init.(*ast.AssignStmt)
	if !ok || as.Tok != token.DEFINE || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
		return false
	}
	lhs, ok := as.Lhs[0].(*ast.Ident)
	lit, isLit := as.Rhs[0].(*ast.BasicLit)
	return ok && lhs.Name == i.Name && isLit && lit.Value == "0"
}

func incs(post ast.Stmt, i *ast.Ident) bool {
	inc, ok := post.(*ast.IncDecStmt)
	if !ok || inc.Tok != token.INC {
		return false
	}
	id, ok := inc.X.(*ast.Ident)
	return ok && id.Name == i.Name
}

func usesObj(pass *analysis.Pass, body *ast.BlockStmt, obj types.Object) bool {
	if obj == nil {
		return false
	}
	used := false
	ast.Inspect(body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && pass.TypesInfo.Uses[id] == obj {
			used = true
		}
		return !used
	})
	return used
}

// callsTimer implements condition 4 (golang/go#74967).
func callsTimer(pass *analysis.Pass, body *ast.BlockStmt, b types.Object) bool {
	return callsMethod(pass, body, b, "StopTimer") || callsMethod(pass, body, b, "StartTimer") || callsMethod(pass, body, b, "ResetTimer")
}

func callsMethod(pass *analysis.Pass, body *ast.BlockStmt, b types.Object, name string) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return !found
		}
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == name {
			if id, ok := sel.X.(*ast.Ident); ok && pass.TypesInfo.Uses[id] == b {
				found = true
			}
		}
		return !found
	})
	return found
}
```

- [ ] **Step 4: Run the test to see it pass**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test ./analyzers/benchloop/
```

Expected: `ok  github.com/jacaudi/tricorder/analyzers/benchloop`

- [ ] **Step 5: Register the analyzer**

In `tricorder.go`, make these two exact edits (each old text occurs exactly once):


Edit 1 — replace:

```go
	"github.com/jacaudi/tricorder/analyzers/chandir"
```

with:

```go
	"github.com/jacaudi/tricorder/analyzers/benchloop"
	"github.com/jacaudi/tricorder/analyzers/chandir"
```


Edit 2 — replace:

```go
		chandir.Analyzer,
```

with:

```go
		benchloop.Analyzer,
		chandir.Analyzer,
```


Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
gofmt -l tricorder.go; grep -cE '^[[:space:]]+[a-z]+\.Analyzer,$' tricorder.go; go test ./... && go vet ./...
```

Expected: gofmt prints nothing; the count is `9`; every package `ok` (or `[no test files]`), vet prints nothing; exit 0.


- [ ] **Step 6: Commit**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
git add analyzers/benchloop tricorder.go
git commit -m "feat(analyzers): add benchloop rule

Co-Authored-By: Claude <noreply@anthropic.com>"
```
Expected: exit 0, and `git log -1 --format=%s` prints `feat(analyzers): add benchloop rule`. If `git commit` fails or waits on signing (the user's SSH signing runs through the signing agent), stop and report BLOCKED with the output. Never disable signing and never use `--no-verify`.


---

### Task 12: Analyzer `sprintfbytes`

**Files:**
- Create: `analyzers/sprintfbytes/sprintfbytes_test.go`, `analyzers/sprintfbytes/testdata/go118/a.go`, `analyzers/sprintfbytes/testdata/go118/go.mod`, `analyzers/sprintfbytes/testdata/go119/a.go`, `analyzers/sprintfbytes/testdata/go119/a.go.golden`, `analyzers/sprintfbytes/testdata/go119/go.mod`, `analyzers/sprintfbytes/doc.go`, `analyzers/sprintfbytes/sprintfbytes.go`
- Modify: `tricorder.go` (additive: one import line and one `All()` entry)

**Interfaces:**
- Consumes: `scope.Files, gover.FileAtLeast` from Task 1.
- Produces: `sprintfbytes.Analyzer *analysis.Analyzer` with `Name: "sprintfbytes"`; it suggests `fmt.Append*` over `[]byte(fmt.Sprint*(…))`, no auto-fix (D7; design §6.10).

- [ ] **Step 1: Write the failing test and its fixtures**


Create `analyzers/sprintfbytes/sprintfbytes_test.go`:

```go
package sprintfbytes_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/sprintfbytes"
)

func TestSprintfbytes(t *testing.T) {
	analysistest.RunWithSuggestedFixes(t, filepath.Join(analysistest.TestData(), "go119"), sprintfbytes.Analyzer, "./...")
}

func TestSprintfbytesBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go118"), sprintfbytes.Analyzer, "./...")
}
```

Create `analyzers/sprintfbytes/testdata/go118/a.go`:

```go
package a

import "fmt"

func belowGate(n int) []byte {
	return []byte(fmt.Sprintf("n=%d", n))
}
```

Create `analyzers/sprintfbytes/testdata/go118/go.mod`:

```text
module a

go 1.18
```

Create `analyzers/sprintfbytes/testdata/go119/a.go`:

```go
package a

import (
	"fmt"
	"io"
)

type Bytes []byte

func forms(w io.Writer, name string, n int) ([]byte, []byte, []byte, Bytes) {
	buf := []byte("hdr:")
	buf = append(buf, []byte(fmt.Sprintf("name=%s", name))...) // want `appending fmt.Sprintf output builds a throwaway string; use fmt.Appendf\(buf, ...\)`
	buf = append(buf, fmt.Sprint(n)...)                         // want `appending fmt.Sprint output builds a throwaway string; use fmt.Append\(buf, ...\)`
	raw := []byte(fmt.Sprintf("n=%d", n))                       // want `\[\]byte\(fmt.Sprintf\(...\)\) builds a throwaway string; use fmt.Appendf\(nil, ...\)`
	w.Write([]byte(fmt.Sprintf("n=%d", n)))
	var named Bytes
	named = append(named, fmt.Sprintln(n)...) // want `appending fmt.Sprintln output builds a throwaway string; use fmt.Appendln\(named, ...\)`
	plain := []byte(name)
	return buf, raw, plain, named
}
```

Create `analyzers/sprintfbytes/testdata/go119/a.go.golden`:

```go
package a

import (
	"fmt"
	"io"
)

type Bytes []byte

func forms(w io.Writer, name string, n int) ([]byte, []byte, []byte, Bytes) {
	buf := []byte("hdr:")
	buf = append(buf, []byte(fmt.Sprintf("name=%s", name))...) // want `appending fmt.Sprintf output builds a throwaway string; use fmt.Appendf\(buf, ...\)`
	buf = append(buf, fmt.Sprint(n)...)                         // want `appending fmt.Sprint output builds a throwaway string; use fmt.Append\(buf, ...\)`
	raw := []byte(fmt.Sprintf("n=%d", n))                       // want `\[\]byte\(fmt.Sprintf\(...\)\) builds a throwaway string; use fmt.Appendf\(nil, ...\)`
	w.Write([]byte(fmt.Sprintf("n=%d", n)))
	var named Bytes
	named = append(named, fmt.Sprintln(n)...) // want `appending fmt.Sprintln output builds a throwaway string; use fmt.Appendln\(named, ...\)`
	plain := []byte(name)
	return buf, raw, plain, named
}
```

Create `analyzers/sprintfbytes/testdata/go119/go.mod`:

```text
module a

go 1.19
```

- [ ] **Step 2: Run it to see it fail**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test ./analyzers/sprintfbytes/
```

Expected: FAIL — build failure (`no non-test Go files` or `undefined: sprintfbytes.Analyzer`).

- [ ] **Step 3: Implement**


Create `analyzers/sprintfbytes/doc.go`:

```go
// Package sprintfbytes suggests fmt.Appendf over []byte(fmt.Sprintf(...))
// (Go 1.19; D7, D34).
package sprintfbytes
```

Create `analyzers/sprintfbytes/sprintfbytes.go`:

```go
package sprintfbytes

import (
	"bytes"
	"go/ast"
	"go/printer"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/scope"
)

const gate = "go1.19"

// appendFor returns the fmt.Append* counterpart of a fmt.Sprint* function.
func appendFor(sprint string) string {
	switch sprint {
	case "fmt.Sprintf":
		return "fmt.Appendf"
	case "fmt.Sprint":
		return "fmt.Append"
	case "fmt.Sprintln":
		return "fmt.Appendln"
	}
	return ""
}

// Analyzer suggests fmt.Append* in place of converting fmt.Sprint* output to bytes.
var Analyzer = &analysis.Analyzer{
	Name: "sprintfbytes",
	Doc:  "suggests fmt.Appendf over []byte(fmt.Sprintf(...)) (Go 1.19; D7)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-sprintfbytes",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		if !gover.FileAtLeast(pass, f, gate) {
			continue
		}
		skip := map[ast.Node]bool{}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if isWriteCall(call) {
				skip[ast.Unparen(call.Args[0])] = true // D34: QF1012 and preferFprint cover w.Write([]byte(fmt.Sprintf(...)))
			}
			if isBuiltin(pass, call, "append") {
				checkAppend(pass, call, skip)
				return true
			}
			if !skip[call] {
				checkConversion(pass, call)
			}
			return true
		})
	}
	return nil, nil
}

// isWriteCall reports whether call is x.Write(arg) with exactly one argument.
func isWriteCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "Write" && len(call.Args) == 1
}

// checkAppend handles form 1: append(b, []byte(fmt.Sprintf(...))...) and
// append(b, fmt.Sprintf(...)...). No fix (D7): upstream removed the
// fmt.Appendf rewrite (golang/go#77581).
func checkAppend(pass *analysis.Pass, call *ast.CallExpr, skip map[ast.Node]bool) {
	if len(call.Args) != 2 || !call.Ellipsis.IsValid() {
		return
	}
	arg := ast.Unparen(call.Args[1])
	skip[arg] = true
	inner := arg
	if conv, ok := byteConversion(pass, arg); ok {
		inner = conv
	}
	if name, ok := sprintCall(pass, inner); ok {
		pass.Report(analysis.Diagnostic{
			Pos:     call.Pos(),
			End:     call.End(),
			Message: "appending " + name + " output builds a throwaway string; use " + appendFor(name) + "(" + text(pass.Fset, call.Args[0]) + ", ...) (Go 1.19)",
		})
	}
}

// checkConversion handles form 2: any other []byte(fmt.Sprintf(...)). No fix:
// []byte("") is non-nil while fmt.Appendf(nil, "") is nil (golang/go#77557).
func checkConversion(pass *analysis.Pass, call *ast.CallExpr) {
	inner, ok := byteConversion(pass, call)
	if !ok {
		return
	}
	if name, ok := sprintCall(pass, inner); ok {
		pass.Reportf(call.Pos(), "[]byte(%s(...)) builds a throwaway string; use %s(nil, ...) (Go 1.19)", name, appendFor(name))
	}
}

// byteConversion returns x when e is the conversion []byte(x).
func byteConversion(pass *analysis.Pass, e ast.Expr) (ast.Expr, bool) {
	call, ok := e.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return nil, false
	}
	tv, ok := pass.TypesInfo.Types[call.Fun]
	if !ok || !tv.IsType() || !types.Identical(tv.Type, types.NewSlice(types.Typ[types.Byte])) {
		return nil, false
	}
	return ast.Unparen(call.Args[0]), true
}

// sprintCall returns the qualified name when e calls fmt.Sprint*.
func sprintCall(pass *analysis.Pass, e ast.Expr) (string, bool) {
	call, ok := e.(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() {
		return "", false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	fn, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != "fmt" {
		return "", false
	}
	name := "fmt." + fn.Name()
	if appendFor(name) == "" {
		return "", false
	}
	return name, true
}

func isBuiltin(pass *analysis.Pass, call *ast.CallExpr, name string) bool {
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok {
		return false
	}
	b, ok := pass.TypesInfo.Uses[id].(*types.Builtin)
	return ok && b.Name() == name
}

func text(fset *token.FileSet, n ast.Node) string {
	var buf bytes.Buffer
	if err := printer.Fprint(&buf, fset, n); err != nil {
		return "expr"
	}
	return buf.String()
}
```

- [ ] **Step 4: Run the test to see it pass**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test ./analyzers/sprintfbytes/
```

Expected: `ok  github.com/jacaudi/tricorder/analyzers/sprintfbytes`

- [ ] **Step 5: Register the analyzer**

In `tricorder.go`, make these two exact edits (each old text occurs exactly once):


Edit 1 — replace:

```go
	"github.com/jacaudi/tricorder/analyzers/nogoinctor"
```

with:

```go
	"github.com/jacaudi/tricorder/analyzers/nogoinctor"
	"github.com/jacaudi/tricorder/analyzers/sprintfbytes"
```


Edit 2 — replace:

```go
		nogoinctor.Analyzer,
```

with:

```go
		nogoinctor.Analyzer,
		sprintfbytes.Analyzer,
```


Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
gofmt -l tricorder.go; grep -cE '^[[:space:]]+[a-z]+\.Analyzer,$' tricorder.go; go test ./... && go vet ./...
```

Expected: gofmt prints nothing; the count is `10`; every package `ok` (or `[no test files]`), vet prints nothing; exit 0.


- [ ] **Step 6: Commit**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
git add analyzers/sprintfbytes tricorder.go
git commit -m "feat(analyzers): add sprintfbytes rule

Co-Authored-By: Claude <noreply@anthropic.com>"
```
Expected: exit 0, and `git log -1 --format=%s` prints `feat(analyzers): add sprintfbytes rule`. If `git commit` fails or waits on signing (the user's SSH signing runs through the signing agent), stop and report BLOCKED with the output. Never disable signing and never use `--no-verify`.


---

### Task 13: Baseline config, pins, fleet-floor check and self-lint

**Files:**
- Create: `pins_test.go`, `config/golangci.yml`, `config/fleet-floor.golangci.yml`, `config/custom-gcl.yml`, `scripts/floor-check.sh`, `.golangci.yml` (symlink to `config/golangci.yml`)

**Interfaces:**
- Consumes: all 10 analyzers registered (Tasks 3–12); the `bin/custom-gcl` build (Task 2).
- Produces: `config/golangci.yml` with the single e2e marker line `          disable: []` (exactly one match of `^\s*disable: \[\]$`, used by Task 14); the `readFile(t, path) string` test helper in package `tricorder` (used by Task 15); `task floor:check`.

- [ ] **Step 1: Write the failing test**


Create `pins_test.go`:

```go
package tricorder

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// These pins move together (design §4.4): golangci-lint v2.14.0 is built on
// x/tools v0.50.0, and the plugin must never require a newer x/tools than
// the host binary, or it silently overrides the host's version.
const (
	golangciVersion = "v2.14.0"
	xtoolsVersion   = "v0.50.0"
	pluginImport    = "github.com/jacaudi/tricorder/plugin"
)

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func TestGolangciVersionPinned(t *testing.T) {
	want := regexp.MustCompile(`(?m)^version: ` + regexp.QuoteMeta(golangciVersion) + `$`)
	for _, path := range []string{".custom-gcl.yml", "config/custom-gcl.yml"} {
		if !want.MatchString(readFile(t, path)) {
			t.Errorf("%s does not pin golangci-lint %s", path, golangciVersion)
		}
	}
}

func TestConsumerTemplateImportsPlugin(t *testing.T) {
	want := regexp.MustCompile(`(?m)^\s+import: ` + regexp.QuoteMeta(pluginImport) + `$`)
	if !want.MatchString(readFile(t, "config/custom-gcl.yml")) {
		t.Errorf("config/custom-gcl.yml does not import %s", pluginImport)
	}
}

// requireLine matches a require directive in either go.mod form: a single
// line ("require mod v1.2.3") or an entry inside a require ( ... ) block.
var requireLine = regexp.MustCompile(`^(?:require\s+|\s+)(\S+) (v\S+)(\s*//.*)?$`)

// directRequires returns "module version" for each non-indirect require.
func directRequires(gomod string) []string {
	var direct []string
	for line := range strings.SplitSeq(gomod, "\n") {
		m := requireLine.FindStringSubmatch(line)
		if len(m) != 4 || strings.Contains(m[3], "indirect") {
			continue
		}
		direct = append(direct, m[1]+" "+m[2])
	}
	return direct
}

func TestDirectRequiresParsesBothForms(t *testing.T) {
	gomod := "module m\n\ngo 1.26.0\n\nrequire golang.org/x/tools v0.50.0\n\nrequire (\n\tgithub.com/a/b v1.0.0\n\tgolang.org/x/mod v0.41.0 // indirect\n)\n"
	want := []string{"golang.org/x/tools v0.50.0", "github.com/a/b v1.0.0"}
	if got := directRequires(gomod); !slices.Equal(got, want) {
		t.Errorf("directRequires() = %q, want %q", got, want)
	}
}

func TestGoModPins(t *testing.T) {
	direct := directRequires(readFile(t, "go.mod"))
	want := []string{"github.com/golangci/plugin-module-register v0.1.2", "golang.org/x/tools " + xtoolsVersion}
	slices.Sort(direct)
	if !slices.Equal(direct, want) {
		t.Errorf("go.mod direct requires = %q, want exactly %q (design §4.4)", direct, want)
	}
}
```

- [ ] **Step 2: Run it to see it fail**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test -count=1 -run 'Pin|Consumer|GoMod|DirectRequires' .
```

Expected: FAIL — `TestGolangciVersionPinned` and `TestConsumerTemplateImportsPlugin` fail with `read … custom-gcl.yml: open …: no such file or directory`; `TestDirectRequiresParsesBothForms` and `TestGoModPins` pass.

- [ ] **Step 3: Create the configs and the floor check**


Create `config/golangci.yml` (the forbidigo viper pattern is one line; copy it exactly):

```yaml
# go-tricorder baseline: codifies go-standards (~/.config/reference/go-standards.md).
# A superset of the github-actions-align fleet floor (config/fleet-floor.golangci.yml, D12);
# every deviation from the floor carries a "deviation:" head comment (task floor:check).
# Needs the custom binary built from .custom-gcl.yml; stock golangci-lint cannot load the
# tricorder plugin. Consumers: set goimports local-prefixes to your module path.
version: "2"

run:
  timeout: 5m
  tests: true
  allow-parallel-runners: true
  # Paths relative to the go.mod directory, so symlinked or relocated configs keep
  # path exclusions and editor paths correct (D33).
  relative-path-mode: gomod
  # Lint files behind these build tags too (samber review; gate 2 m11).
  build-tags:
    - integration
    - e2e

linters:
  default: none
  enable:
    # fleet floor
    - bodyclose
    - dupl
    - errcheck
    - errorlint
    - gocritic
    - gocyclo
    - gosec
    - govet
    - ineffassign
    - misspell
    - modernize
    - nolintlint
    - prealloc
    - revive
    - staticcheck
    - unconvert
    - unparam
    - unused
    # docs (go-standards §11.2)
    - godoclint
    # tests (§8)
    - usetesting
    - testifylint
    - thelper
    - testableexamples
    # errors (§4.4)
    - errname
    - nilerr
    - forcetypeassert
    # enums (§4.2)
    - exhaustive
    - iotamixing
    # globals, init (§5.4; D26)
    - gochecknoglobals
    - gochecknoinits
    # dependencies (§3, §10)
    - depguard
    - gomoddirectives
    # interfaces (§12)
    - interfacebloat
    - ireturn
    - iface
    # context and concurrency (§13)
    - containedctx
    - contextcheck
    - noctx
    - fatcontext
    # logging and tracing (§7, §14)
    - sloglint
    - spancheck
    # databases (samber review)
    - sqlclosecheck
    - rowserrcheck
    # naming and receivers (Effective Go, samber review)
    - goprintffuncname
    - recvcheck
    - nakedret
    # marshaling (samber review)
    - musttag
    # banned calls (§7, §10, §15.1; D13, D37)
    - forbidigo
    # go-tricorder's own analyzers
    - tricorder

  settings:
    # go-tricorder's analyzers (design §4.3). Keep the `disable: []` line bare: e2e rewrites it.
    custom:
      tricorder:
        type: module
        description: go-tricorder standards analyzers
        original-url: github.com/jacaudi/tricorder
        settings:
          disable: []

    # go-standards §8.5 minimum set; fieldalignment and shadow are noise for this codebase style.
    govet:
      enable-all: true
      disable:
        - fieldalignment
        - shadow

    # go-standards §8.5; includes naming (ST1003), doc (ST1000/ST1020) and quick fixes (QF1012).
    staticcheck:
      checks:
        - all

    # go-standards §8.5; Effective Go idioms (ifElseChain, typeSwitchVar, deferInLoop, exitAfterDefer).
    gocritic:
      enable-all: true
      # whyNoLint duplicates nolintlint.
      disabled-checks:
        - unnamedResult
        - hugeParam
        - whyNoLint

    # fleet floor.
    gocyclo:
      min-complexity: 15

    errcheck:
      # Never discard an error with _ (Effective Go #blank_assign; D38).
      check-blank: true

    # go-standards §4.4: %w wrapping, errors.Is/As instead of == and type assertions.
    errorlint:
      asserts: true
      comparison: true
      errorf: true

    # go-standards §8.5: every //nolint names its linter and says why.
    nolintlint:
      require-explanation: true
      require-specific: true

    gosec:
      # errcheck covers unhandled errors, and better (fleet floor).
      excludes:
        - G104

    # go-standards §3, §4.4, §11.2, §13; fleet floor rules first.
    revive:
      rules:
        # fleet floor
        - name: var-naming
        - name: package-comments
        - name: exported
        - name: error-return
        - name: error-naming
        - name: indent-error-flow
        - name: unexported-return
        - name: comment-spacings
        - name: import-shadowing
        # go-standards
        - name: context-as-argument
        - name: context-keys-type
        - name: error-strings
        - name: errorf
        - name: use-any
        - name: use-slices-sort
        - name: use-waitgroup-go
        - name: unsecure-url-scheme
        # upstream conflict defaults (design §5)
        - name: dot-imports
        - name: deep-exit
        # Effective Go (D37)
        - name: superfluous-else
        - name: confusing-results
        - name: defer
        - name: package-directory-mismatch
        - name: blank-imports

    # go-standards §11.2: every exported symbol and package documented.
    godoclint:
      default: basic
      enable:
        - require-doc
        - require-pkg-doc

    # go-standards §4.2: enum switches list every value.
    exhaustive:
      default-signifies-exhaustive: false

    interfacebloat:
      # §12: more than five methods needs splitting.
      max: 5

    ireturn:
      # stdlib allows returning hash.Hash32, io.Reader and friends (D36).
      allow:
        - anon
        - error
        - empty
        - stdlib
        - generic

    # go-standards §12: interfaces at the consumer, no duplicates, no single-use exports.
    iface:
      enable:
        - identical
        - unused
        - opaque

    gomoddirectives:
      # §3: no local replace directives.
      replace-local: false

    # go-standards §8.1: t.TempDir, t.Context.
    usetesting:
      os-temp-dir: true
      context-background: true
      context-todo: true

    sloglint:
      # §14.2 *Context variants when ctx is in scope; §7 no package-level loggers.
      context: scope
      no-global: all
      static-msg: true
      key-naming-case: snake
      forbidden-keys:
        - password
        - passwd
        - secret
        - token
        - api_key
        - apikey
        - authorization
        - cookie
        - ssn
        - credit_card

    # go-standards §14: spans are ended and error paths set status (samber review).
    spancheck:
      checks:
        - end
        - set-status

    musttag:
      # D13: viper decodes into structs via mapstructure tags.
      functions:
        - name: (*github.com/spf13/viper.Viper).Unmarshal
          tag: mapstructure
          arg-pos: 0
        - name: (*github.com/spf13/viper.Viper).UnmarshalKey
          tag: mapstructure
          arg-pos: 1

    # go-standards §7, §9.3, §10, §16; samber review bans (design §8).
    depguard:
      rules:
        banned:
          list-mode: lax
          deny:
            - pkg: github.com/sirupsen/logrus
              desc: use log/slog (go-standards §7)
            - pkg: github.com/rs/zerolog
              desc: use log/slog (go-standards §7)
            - pkg: log$
              desc: use log/slog (go-standards §7; Effective Go, D37)
            - pkg: github.com/labstack/echo
              desc: use Huma (go-standards §10)
            - pkg: github.com/gin-gonic/gin
              desc: use Huma (go-standards §10)
            - pkg: github.com/gofiber/fiber
              desc: fasthttp, non-stdlib handlers; use Huma (go-standards §10)
            - pkg: github.com/swaggo/
              desc: Huma generates OpenAPI (go-standards §10)
            - pkg: github.com/mattn/go-sqlite3
              desc: cgo; use modernc.org/sqlite (go-standards §9.3)
            - pkg: gopkg.in/yaml
              desc: use sigs.k8s.io/yaml (go-standards §10)
            - pkg: github.com/golang/mock
              desc: prefer hand-written fakes (go-standards §8.4)
            - pkg: go.uber.org/mock
              desc: prefer hand-written fakes (go-standards §8.4)
            - pkg: math/rand$
              desc: use math/rand/v2 (samber review)
            - pkg: go.uber.org/dig
              desc: manual constructors and functional options (go-standards §16, D20)
            - pkg: go.uber.org/fx
              desc: manual constructors and functional options (go-standards §16, D20)
            - pkg: github.com/samber/lo
              desc: stdlib slices/maps (go-standards §10)
            - pkg: github.com/samber/mo
              desc: use (T, error) (go-standards §4.4)
            - pkg: github.com/samber/ro
              desc: stdlib iterators and channels (go-standards §10)
            - pkg: github.com/samber/oops
              desc: fmt.Errorf with %w (go-standards §4.4)
            - pkg: github.com/pkg/errors
              desc: fmt.Errorf with %w and errors.Is/As (go-standards §4.4)
            - pkg: go.uber.org/automaxprocs
              desc: GOMAXPROCS is cgroup-aware since Go 1.25
            - pkg: golang.org/x/crypto/sha3
              desc: crypto/sha3 is in the stdlib since Go 1.24
            - pkg: golang.org/x/crypto/hkdf
              desc: crypto/hkdf is in the stdlib since Go 1.24
            - pkg: golang.org/x/crypto/pbkdf2
              desc: crypto/pbkdf2 is in the stdlib since Go 1.24
            - pkg: github.com/hashicorp/go-multierror
              desc: use errors.Join (go-standards §15.3)
            - pkg: go.uber.org/multierr
              desc: use errors.Join (go-standards §15.3)
        library-no-reflect:
          files:
            - "!$test"
            - "!**/cmd/**"
          deny:
            - pkg: reflect
              desc: no reflection-driven config injection (go-standards §5.4)
        cli-config-in-cmd-only:
          files:
            - "!$test"
            - "!**/cmd/**"
          deny:
            - pkg: github.com/spf13/viper
              desc: config is loaded in cmd/ and passed down (go-standards §6, D13)
            - pkg: github.com/spf13/cobra
              desc: commands live in cmd/ (go-standards §6)

    # go-standards §6, §7, §10, §15.1; Effective Go (D37). analyze-types resolves import aliases.
    forbidigo:
      analyze-types: true
      forbid:
        - pattern: ^http\.DefaultClient$
          msg: build an *http.Client with timeouts (go-standards §15.1)
        - pattern: ^http\.(Get|Head|Post|PostForm)$
          msg: uses http.DefaultClient (go-standards §15.1)
        - pattern: ^slog\.(Info|Warn|Error)(Context)?$
          msg: library code must not log at Info+ (go-standards §7)
        - pattern: ^slog\.Logger\.(Info|Warn|Error)(Context)?$
          msg: library code must not log at Info+ (go-standards §7)
        - pattern: ^cobra\.Command\.PersistentFlags$
          msg: prefer cmd.Flags(); persistent only for --json, --verbose, --config, --log-format (go-standards §6, §7)
        - pattern: ^viper\.(AddConfigPath|AddRemoteProvider|AddSecureRemoteProvider|AllKeys|AllowEmptyEnv|AllSettings|AutomaticEnv|BindEnv|BindFlagValue|BindFlagValues|BindPFlag|BindPFlags|ConfigFileUsed|Debug|DebugTo|Get|GetBool|GetDuration|GetEnvPrefix|GetFloat64|GetInt|GetInt32|GetInt64|GetIntSlice|GetSizeInBytes|GetString|GetStringMap|GetStringMapString|GetStringMapStringSlice|GetStringSlice|GetTime|GetUint|GetUint16|GetUint32|GetUint64|GetUint8|GetViper|InConfig|IsSet|MergeConfig|MergeConfigMap|MergeInConfig|MustBindEnv|OnConfigChange|ReadConfig|ReadInConfig|ReadRemoteConfig|RegisterAlias|Reset|SafeWriteConfig|SafeWriteConfigAs|Set|SetConfigFile|SetConfigName|SetConfigPermissions|SetConfigType|SetDefault|SetEnvKeyReplacer|SetEnvPrefix|SetFs|SetOptions|SetTypeByDefaultValue|Sub|Unmarshal|UnmarshalExact|UnmarshalKey|WatchConfig|WatchRemoteConfig|WriteConfig|WriteConfigAs|WriteConfigTo)$
          msg: use a viper.New() instance, not global viper state (go-standards §10, D13)
        - pattern: ^runtime\.NumCPU$
          msg: "use runtime.GOMAXPROCS(0) (Effective Go #parallel)"
        - pattern: ^os\.Is(NotExist|Exist|Permission|Timeout)$
          msg: "use errors.Is(err, fs.ErrNotExist) etc. (Effective Go #blank_assign)"
        - pattern: ^http\.(Handle|HandleFunc)$
          msg: "use an explicit http.ServeMux (Effective Go #web_server)"

  exclusions:
    generated: lax
    rules:
      - path: _test\.go
        linters:
          - gocyclo
          - dupl
          - gosec
          - errcheck
          - unparam
          - prealloc
      # deviation: binaries hold the version/commit/date vars injected by -ldflags (go-standards §9.2).
      - path: (^|/)cmd/
        linters:
          - gochecknoglobals
      # deviation: binaries may log at any level (go-standards §7).
      - path: (^|/)cmd/
        linters:
          - forbidigo
        text: must not log at Info
      # deviation: tests may use package-level fixtures and banned helpers.
      - path: _test\.go
        linters:
          - forbidigo
          - gochecknoglobals
      # deviation: godoclint require-doc flags TestXxx functions (design §8).
      - path: _test\.go
        linters:
          - godoclint
      # deviation: dot imports stay allowed in tests (design §5); text pins it to that rule only.
      - path: _test\.go
        linters:
          - revive
        text: "^dot-imports: "
      # deviation: var Analyzer is the go/analysis idiom; inert in consumer repos (D27).
      - path: ^analyzers/
        linters:
          - gochecknoglobals
        text: ^Analyzer is a global variable
    # deviation: examples$ is linted (design D24; go-standards §8.3 "a broken example is a broken release").
    paths:
      - third_party$
      - builtin$

issues:
  max-issues-per-linter: 0
  max-same-issues: 0
  uniq-by-line: false

formatters:
  enable:
    - gofmt
    - goimports
  settings:
    goimports:
      # Consumers: set to your module path (design §5, D31).
      local-prefixes:
        - github.com/jacaudi/tricorder
  exclusions:
    generated: lax
    # deviation: examples$ is formatted too (design D24).
    paths:
      - third_party$
      - builtin$
```

Create `config/fleet-floor.golangci.yml`:

```yaml
# Snapshot of the github-actions-align fleet lint floor
# (~/.claude/skills/github-actions-align/templates/lint/.golangci.yml), copied verbatim
# on 2026-09-27. config/golangci.yml must stay a superset of it (design D12, §8.1).
# Fleet baseline, golangci-lint v2 schema. A floor, not a ceiling. Rationale: github-actions-align/templates/README.md#golangciyml
version: "2"

run:
  timeout: 5m
  tests: true
  allow-parallel-runners: true

linters:
  default: none
  enable:
    - bodyclose
    - dupl
    - errcheck
    - errorlint
    - gocritic
    - gocyclo
    - gosec
    - govet
    - ineffassign
    - misspell
    - modernize
    - nolintlint
    - prealloc
    - revive
    - staticcheck
    - unconvert
    - unparam
    - unused

  settings:
    revive:
      rules:
        - name: var-naming
        - name: package-comments
        - name: exported
        - name: error-return
        - name: error-naming
        - name: indent-error-flow
        - name: unexported-return
        - name: comment-spacings
        - name: import-shadowing
    gocyclo:
      min-complexity: 15
    errorlint:
      asserts: true
      comparison: true
      errorf: true
    nolintlint:
      require-explanation: true
      require-specific: true
    gosec:
      excludes:
        - G104  # errcheck covers unhandled errors, and better

  exclusions:
    generated: lax
    rules:
      - path: _test\.go
        linters: [gocyclo, dupl, gosec, errcheck, unparam, prealloc]
    paths:
      - third_party$
      - builtin$
      - examples$

issues:
  max-issues-per-linter: 0
  max-same-issues: 0
  # MIGRATION RATCHET — uncomment when adopting this baseline on code that
  # predates it. Reports only issues in code changed since the merge base, so the
  # standard applies going forward without blocking the migration on existing
  # debt. Valid in the v2 schema.
  #
  # Measure before deciding: a repo with no prior lint config can surface well
  # over a hundred findings, and `golangci-lint run --fix` resolves NONE of them
  # (tested). See the full debt any time with:
  #   golangci-lint run --new-from-merge-base=""
  # new-from-merge-base: origin/main

formatters:
  enable:
    - gofmt
    - goimports
  exclusions:
    generated: lax
    paths:
      - third_party$
      - builtin$
      - examples$
```

Create `config/custom-gcl.yml`:

```yaml
# Consumer template: copy to .custom-gcl.yml, then `golangci-lint custom` builds bin/custom-gcl.
# version v0.1.0 is go-tricorder's planned first tag; it resolves once the module is published
# (roadmap: Fleet integration). Keep `version:` below in step with go-tricorder's pins.
version: v2.14.0
name: custom-gcl
destination: ./bin
plugins:
  - module: github.com/jacaudi/tricorder
    import: github.com/jacaudi/tricorder/plugin
    version: v0.1.0
```

Create `scripts/floor-check.sh`:

```sh
#!/bin/sh
# Assert config/golangci.yml is a superset of the fleet lint floor (design §8.1).
# FLOOR and CONFIG override the default paths (used by the negative test).
set -eu

FLOOR="${FLOOR:-config/fleet-floor.golangci.yml}"
CONFIG="${CONFIG:-config/golangci.yml}"
export FLOOR CONFIG
fail=0

command -v yq >/dev/null || { echo "yq (v4) not installed: brew install yq" >&2; exit 1; }

check() { # $1 = item label, $2 = yq expression that prints "true" when the item holds
	result=$(yq -n "$2")
	if [ "${result}" != "true" ]; then
		echo "FAIL ${1}"
		fail=1
	else
		echo "ok   ${1}"
	fi
}

# Item 1 also rejects a floor linter listed in linters.disable: golangci-lint
# accepts a linter in both lists and disables it.
check "1 every floor linter enabled" \
	'(((load(env(FLOOR)).linters.enable) - (load(env(CONFIG)).linters.enable)) | length == 0) and (((load(env(CONFIG)).linters.disable // []) - ((load(env(CONFIG)).linters.disable // []) - load(env(FLOOR)).linters.enable)) | length == 0)'
check "2 every floor revive rule present" \
	'([load(env(FLOOR)).linters.settings.revive.rules[].name] - [load(env(CONFIG)).linters.settings.revive.rules[].name]) | length == 0'
check "3 every floor formatter enabled" \
	'((load(env(FLOOR)).formatters.enable) - (load(env(CONFIG)).formatters.enable)) | length == 0'
check "4 gocyclo min-complexity no looser than the floor" \
	'load(env(CONFIG)).linters.settings.gocyclo.["min-complexity"] <= load(env(FLOOR)).linters.settings.gocyclo.["min-complexity"]'
check "5 errorlint and nolintlint checks on" \
	'(load(env(CONFIG)).linters.settings.errorlint.asserts == true) and (load(env(CONFIG)).linters.settings.errorlint.comparison == true) and (load(env(CONFIG)).linters.settings.errorlint.errorf == true) and (load(env(CONFIG)).linters.settings.nolintlint.["require-explanation"] == true) and (load(env(CONFIG)).linters.settings.nolintlint.["require-specific"] == true)'
check "6 gosec excludes within the floor's" \
	'((load(env(CONFIG)).linters.settings.gosec.excludes // []) - (load(env(FLOOR)).linters.settings.gosec.excludes)) | length == 0'
check "7 issue caps off" \
	'(load(env(CONFIG)).issues.["max-issues-per-linter"] == 0) and (load(env(CONFIG)).issues.["max-same-issues"] == 0)'
check "8 examples\$ linted and formatted; other floor paths kept" \
	'(((load(env(FLOOR)).linters.exclusions.paths - ["examples$"]) - load(env(CONFIG)).linters.exclusions.paths) | length == 0) and (((load(env(FLOOR)).formatters.exclusions.paths - ["examples$"]) - load(env(CONFIG)).formatters.exclusions.paths) | length == 0) and ((load(env(CONFIG)).linters.exclusions.paths | contains(["examples$"])) | not) and ((load(env(CONFIG)).formatters.exclusions.paths | contains(["examples$"])) | not)'
check "9 run.tests on; generated exclusions lax" \
	'(load(env(CONFIG)).run.tests == true) and (load(env(CONFIG)).linters.exclusions.generated == "lax") and (load(env(CONFIG)).formatters.exclusions.generated == "lax")'
check "10 every added exclusion rule and path carries a deviation: head comment" \
	'([(load(env(CONFIG)).linters.exclusions.rules - load(env(FLOOR)).linters.exclusions.rules)[] | head_comment | test("(?m)^deviation:")] | all) and ([(load(env(CONFIG)).linters.exclusions.paths - load(env(FLOOR)).linters.exclusions.paths)[] | head_comment | test("(?m)^deviation:")] | all) and ([(load(env(CONFIG)).formatters.exclusions.paths - load(env(FLOOR)).formatters.exclusions.paths)[] | head_comment | test("(?m)^deviation:")] | all)'

[ "${fail}" = "0" ] || { echo "config/golangci.yml is not a superset of the fleet floor" >&2; exit 1; }
```

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
chmod +x scripts/floor-check.sh && ln -s config/golangci.yml .golangci.yml && ls -l .golangci.yml
```

Expected: `.golangci.yml -> config/golangci.yml`

- [ ] **Step 4: Run the pin tests to see them pass**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test -count=1 -run 'Pin|Consumer|GoMod|DirectRequires' .
```

Expected: `ok  github.com/jacaudi/tricorder`

- [ ] **Step 5: Validate the config both ways (design §8)**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
task go:gcl:build && bin/custom-gcl config verify; echo "verify=$?"
```

Expected: `verify=0`

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
shellcheck scripts/floor-check.sh && yamllint . && task floor:check
```

Expected: shellcheck and yamllint print nothing; floor:check prints ten `ok   <n> …` lines, items 1–10; exit 0.

- [ ] **Step 6: Prove floor:check catches each violation**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
N=$(mktemp)
for mut in '.linters.enable -= ["dupl"]' '.linters.disable = ["dupl"]' '.linters.settings.nolintlint.["require-specific"] = false' '.issues.["max-same-issues"] = 3' '.run.tests = false' '.linters.exclusions.paths += ["examples$"]' '.linters.exclusions.rules += [{"path":"x","linters":["revive"]}]' '.linters.settings.gocyclo.["min-complexity"] = 30' '.linters.exclusions.paths += ["internal$"]' '.formatters.exclusions.paths += ["internal$"]'; do
  yq "$mut" config/golangci.yml > "$N"
  echo "$mut -> $(CONFIG="$N" sh scripts/floor-check.sh 2>&1 | grep FAIL | cut -c1-7 | tr '\n' ' ')"
done
rm -f "$N"
```
Expected, one line per mutation: `dupl` → `FAIL 1`; `disable = ["dupl"]` → `FAIL 1`; `require-specific` → `FAIL 5`; `max-same-issues` → `FAIL 7`; `run.tests` → `FAIL 9`; `examples$` → `FAIL 8`; uncommented rule → `FAIL 10`; `min-complexity` → `FAIL 4`; linters `internal$` → `FAIL 10`; formatters `internal$` → `FAIL 10`. No other FAIL appears.

- [ ] **Step 7: Self-lint go-tricorder**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
task lint
```

Expected: the last lint line is `0 issues.`; exit 0.


- [ ] **Step 8: Commit**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
git add pins_test.go config scripts/floor-check.sh .golangci.yml
git commit -m "feat(config): baseline golangci config, pins and fleet-floor check

Co-Authored-By: Claude <noreply@anthropic.com>"
```
Expected: exit 0, and `git log -1 --format=%s` prints `feat(config): baseline golangci config, pins and fleet-floor check`. If `git commit` fails or waits on signing (the user's SSH signing runs through the signing agent), stop and report BLOCKED with the output. Never disable signing and never use `--no-verify`.


---

### Task 14: End-to-end harness

**Files:**
- Create: `e2e/doc.go`, `e2e/e2e_test.go`, `e2e/testdata/current/{go.mod,chan.go,cobra.go,ctor.go,ctx.go,enum.go,gated.go,gated_test.go,net.go,expected.txt}`, `e2e/testdata/go118/{go.mod,control.go,gated.go,gated_test.go}`, `e2e/testdata/musttag/{go.mod,cmd.go}` (plus each fixture's `go.sum` from `go mod tidy`)

**Interfaces:**
- Consumes: `tricorder.All()`; `bin/custom-gcl`; `config/golangci.yml` and its `disable: []` marker (Task 13).
- Produces: `task e2e` (6 tests, build tag `e2e`).

- [ ] **Step 1: Write the harness and fixtures**


Create `e2e/doc.go`:

```go
// Package e2e runs the custom golangci-lint binary against fixture modules to
// prove the tricorder plugin end to end. Its tests need the e2e build tag and
// bin/custom-gcl (task e2e builds it).
package e2e
```

Create `e2e/e2e_test.go`:

```go
//go:build e2e

package e2e

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jacaudi/tricorder"
)

type issue struct {
	FromLinter string `json:"FromLinter"`
	Text       string `json:"Text"`
	Pos        struct {
		Filename string `json:"Filename"`
		Line     int    `json:"Line"`
	} `json:"Pos"`
}

type report struct {
	Issues []issue `json:"Issues"`
}

type outcome struct {
	report report
	stderr string
	exit   int
}

var disableLine = regexp.MustCompile(`(?m)^(\s*)disable: \[\]$`)

func repoPath(t *testing.T, parts ...string) string {
	t.Helper()
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	return filepath.Join(append([]string{root}, parts...)...)
}

// lint runs bin/custom-gcl in the fixture module dir with the given config.
func lint(t *testing.T, fixture, config string, extra ...string) outcome {
	t.Helper()
	bin := repoPath(t, "bin", "custom-gcl")
	if _, err := os.Stat(bin); err != nil {
		t.Fatalf("custom binary missing (run task gcl:build): %v", err)
	}
	args := append([]string{"run", "--output.json.path", "stdout", "--show-stats=false", "-c", config}, extra...)
	args = append(args, "./...")
	cmd := exec.CommandContext(t.Context(), bin, args...)
	cmd.Dir = repoPath(t, "e2e", "testdata", fixture)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	exit := 0
	if err := cmd.Run(); err != nil {
		exitErr, ok := errors.AsType[*exec.ExitError](err)
		if !ok {
			t.Fatalf("run %s: %v", bin, err)
		}
		exit = exitErr.ExitCode()
	}
	var r report
	if stdout.Len() > 0 {
		if err := json.NewDecoder(&stdout).Decode(&r); err != nil {
			t.Fatalf("decode JSON output: %v\nstderr:\n%s", err, stderr.String())
		}
	}
	return outcome{report: r, stderr: stderr.String(), exit: exit}
}

// tricorderLines renders tricorder findings as sorted "<rule>: <file>:<line>".
func tricorderLines(r report) []string {
	var lines []string
	for _, is := range r.Issues {
		if is.FromLinter != "tricorder" {
			continue
		}
		rule, _, _ := strings.Cut(is.Text, ": ")
		lines = append(lines, fmt.Sprintf("%s: %s:%d", rule, is.Pos.Filename, is.Pos.Line))
	}
	slices.Sort(lines)
	return lines
}

func readExpected(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile(repoPath(t, "e2e", "testdata", "current", "expected.txt"))
	if err != nil {
		t.Fatalf("read expected.txt: %v", err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

// configWithDisable writes a copy of config/golangci.yml whose tricorder
// disable list is value, and returns its path.
func configWithDisable(t *testing.T, value string) string {
	t.Helper()
	data, err := os.ReadFile(repoPath(t, "config", "golangci.yml"))
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	if n := len(disableLine.FindAll(data, -1)); n != 1 {
		t.Fatalf("config has %d lines matching %s, want exactly 1", n, disableLine)
	}
	path := filepath.Join(t.TempDir(), "golangci.yml")
	patched := disableLine.ReplaceAll(data, []byte("${1}disable: "+value))
	if err := os.WriteFile(path, patched, 0o600); err != nil {
		t.Fatalf("write patched config: %v", err)
	}
	return path
}

func count(lines []string, rule string) int {
	n := 0
	for _, l := range lines {
		if strings.HasPrefix(l, rule+": ") {
			n++
		}
	}
	return n
}

func TestCurrentFixtureMatchesExpected(t *testing.T) {
	out := lint(t, "current", repoPath(t, "config", "golangci.yml"), "--enable-only", "tricorder")
	if out.exit != 1 {
		t.Fatalf("exit = %d, want 1 (findings)\nstderr:\n%s", out.exit, out.stderr)
	}
	got := tricorderLines(out.report)
	want := readExpected(t)
	if !slices.Equal(got, want) {
		t.Errorf("tricorder findings differ from expected.txt\ngot:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, a := range tricorder.All() {
		if count(got, a.Name) == 0 {
			t.Errorf("rule %s never fired on the current fixture", a.Name)
		}
	}
}

func TestDisableRemovesExactlyThatRule(t *testing.T) {
	baseOut := lint(t, "current", repoPath(t, "config", "golangci.yml"), "--enable-only", "tricorder")
	out := lint(t, "current", configWithDisable(t, "[cobrarune]"), "--enable-only", "tricorder")
	if baseOut.exit != 1 || out.exit != 1 {
		t.Fatalf("exit = %d without disable, %d with it; want 1 (findings) for both\nstderr:\n%s%s", baseOut.exit, out.exit, baseOut.stderr, out.stderr)
	}
	base := tricorderLines(baseOut.report)
	if count(base, "cobrarune") == 0 {
		t.Fatal("cobrarune never fired without disable, so disabling it proves nothing") // positive control
	}
	var want []string
	for _, l := range base {
		if !strings.HasPrefix(l, "cobrarune: ") {
			want = append(want, l)
		}
	}
	if got := tricorderLines(out.report); !slices.Equal(got, want) {
		t.Errorf("with disable: [cobrarune]\ngot:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestDisableUnknownRuleFails(t *testing.T) {
	out := lint(t, "current", configWithDisable(t, "[nosuchrule]"), "--enable-only", "tricorder")
	if out.exit != 3 {
		t.Errorf("exit = %d, want 3 for an unknown rule", out.exit)
	}
	if !strings.Contains(out.stderr, `unknown rule "nosuchrule"`) {
		t.Errorf("stderr does not name the unknown rule:\n%s", out.stderr)
	}
}

func TestNolintSemantics(t *testing.T) {
	out := lint(t, "current", repoPath(t, "config", "golangci.yml"), "--enable-only", "tricorder")
	got := tricorderLines(out.report)
	if slices.Contains(got, "ctxname: ctx.go:7") {
		t.Error("//nolint:tricorder did not suppress the ctxname finding on ctx.go:7")
	}
	if !slices.Contains(got, "ctxname: ctx.go:9") {
		t.Error("//nolint:ctxname unexpectedly suppressed the finding on ctx.go:9")
	}
	if !strings.Contains(out.stderr, "Found unknown linters in //nolint directives: ctxname") {
		t.Errorf("stderr lacks the unknown-linter warning for //nolint:ctxname:\n%s", out.stderr)
	}
}

func TestVersionGateWithPositiveControl(t *testing.T) {
	for _, name := range []string{"gated.go", "gated_test.go"} {
		cur, err := os.ReadFile(repoPath(t, "e2e", "testdata", "current", name))
		if err != nil {
			t.Fatalf("read current/%s: %v", name, err)
		}
		old, err := os.ReadFile(repoPath(t, "e2e", "testdata", "go118", name))
		if err != nil {
			t.Fatalf("read go118/%s: %v", name, err)
		}
		if !bytes.Equal(cur, old) {
			t.Errorf("go118/%s is not byte-identical to current/%s", name, name)
		}
	}
	got := tricorderLines(lint(t, "go118", repoPath(t, "config", "golangci.yml"), "--enable-only", "tricorder").report)
	for _, gated := range []string{"benchloop", "sprintfbytes", "newval"} {
		if n := count(got, gated); n != 0 {
			t.Errorf("gated rule %s fired %d times on a go 1.18 module, want 0", gated, n)
		}
	}
	for _, control := range []string{"ctxname", "cobrarune"} {
		if count(got, control) == 0 {
			t.Errorf("positive control %s did not fire on the go118 fixture; did tricorder load?", control)
		}
	}
}

func TestMusttagCoversViperMethods(t *testing.T) {
	out := lint(t, "musttag", repoPath(t, "config", "golangci.yml"))
	for _, is := range out.report.Issues {
		if is.FromLinter == "musttag" {
			return
		}
	}
	t.Errorf("no musttag finding on (*viper.Viper).Unmarshal of an untagged struct; stderr:\n%s", out.stderr)
}
```

Create `e2e/testdata/current/go.mod`:

```text
module example.com/current

go 1.27

require github.com/spf13/cobra v1.10.2
```

Create `e2e/testdata/current/chan.go`:

```go
package fixture

func produce(out chan int) {
	out <- 1
	close(out)
}
```

Create `e2e/testdata/current/cobra.go`:

```go
package fixture

import "github.com/spf13/cobra"

func newRootCmd() *cobra.Command {
	return &cobra.Command{
		Use: "root",
		Run: func(cmd *cobra.Command, args []string) {},
	}
}
```

Create `e2e/testdata/current/ctor.go`:

```go
package fixture

// Worker runs a loop.
type Worker struct{}

func NewWorker() *Worker {
	w := &Worker{}
	go w.loop()
	return w
}

func (w *Worker) loop() {}
```

Create `e2e/testdata/current/ctx.go`:

```go
package fixture

import "context"

func handle(c context.Context) error { return c.Err() }

func suppressed(c context.Context) error { return c.Err() } //nolint:tricorder // ctxname: e2e proves tricorder-level suppression

func wrongName(c context.Context) error { return c.Err() } //nolint:ctxname // e2e proves a rule-level name does not suppress
```

Create `e2e/testdata/current/enum.go`:

```go
package fixture

// State is a lifecycle state.
type State int

const (
	Starting State = iota
	Ready
)
```

Create `e2e/testdata/current/gated.go`:

```go
package fixture

import "fmt"

func timeout() *int {
	t := 30
	return &t
}

func render(n int) []byte {
	return []byte(fmt.Sprintf("n=%d", n))
}
```

Create `e2e/testdata/current/gated_test.go`:

```go
package fixture

import "testing"

func BenchmarkRender(b *testing.B) {
	for i := 0; i < b.N; i++ {
		render(1)
	}
}
```

Create `e2e/testdata/current/net.go`:

```go
package fixture

import (
	"crypto/tls"
	"net/http"
)

func client() *http.Client {
	return &http.Client{
		Transport: &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}},
	}
}
```

Create `e2e/testdata/go118/go.mod`:

```text
module example.com/go118

go 1.18

require github.com/spf13/cobra v1.10.2
```

Create `e2e/testdata/go118/control.go`:

```go
package fixture

import (
	"context"

	"github.com/spf13/cobra"
)

func handle(c context.Context) error { return c.Err() }

func newRootCmd() *cobra.Command {
	return &cobra.Command{Use: "root", Run: func(cmd *cobra.Command, args []string) {}}
}
```

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
cp e2e/testdata/current/gated.go e2e/testdata/current/gated_test.go e2e/testdata/go118/ && cmp e2e/testdata/current/gated.go e2e/testdata/go118/gated.go && cmp e2e/testdata/current/gated_test.go e2e/testdata/go118/gated_test.go && echo identical
```

Expected: `identical` (both fixtures use `package fixture`, so the copies are byte-identical, design §10.2).


Create `e2e/testdata/musttag/go.mod`:

```text
module example.com/musttag

go 1.27

require github.com/spf13/viper v1.21.0
```

Create `e2e/testdata/musttag/cmd.go`:

```go
package musttag

import "github.com/spf13/viper"

type settings struct {
	Port int
}

func load() (settings, error) {
	var s settings
	v := viper.New()
	err := v.Unmarshal(&s)
	return s, err
}
```

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
for d in current go118 musttag; do (cd e2e/testdata/$d && go mod tidy) || exit 1; done; grep '^go ' e2e/testdata/go118/go.mod
```

Expected: exit 0; each fixture now has a `go.sum`; the go118 line is still `go 1.18`.

- [ ] **Step 2: Run the suite to see it fail**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
task e2e
```

Expected: FAIL in `TestCurrentFixtureMatchesExpected` with `read expected.txt: open …/e2e/testdata/current/expected.txt: no such file or directory`; the other five tests PASS.

- [ ] **Step 3: Record the expected findings**


Create `e2e/testdata/current/expected.txt`:

```text
benchloop: gated_test.go:6
chandir: chan.go:3
cobrarune: cobra.go:8
ctxname: ctx.go:5
ctxname: ctx.go:9
enumstringer: enum.go:4
httptimeout: net.go:9
newval: gated.go:7
nogoinctor: ctor.go:8
sprintfbytes: gated.go:11
tlsfloor: net.go:10
```

- [ ] **Step 4: Run the suite to see it pass**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test -tags e2e -count=1 -v ./e2e/ | grep -- '--- '
```

Expected: six `--- PASS` lines: `TestCurrentFixtureMatchesExpected`, `TestDisableRemovesExactlyThatRule`, `TestDisableUnknownRuleFails`, `TestNolintSemantics`, `TestVersionGateWithPositiveControl`, `TestMusttagCoversViperMethods`. Then `task e2e` exits 0.

- [ ] **Step 5: Lint including the e2e build tag**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
task lint
```

Expected: `0 issues.`


- [ ] **Step 6: Commit**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
git add e2e
git commit -m "test(e2e): end-to-end harness through the custom binary

Co-Authored-By: Claude <noreply@anthropic.com>"
```
Expected: exit 0, and `git log -1 --format=%s` prints `test(e2e): end-to-end harness through the custom binary`. If `git commit` fails or waits on signing (the user's SSH signing runs through the signing agent), stop and report BLOCKED with the output. Never disable signing and never use `--no-verify`.


---

### Task 15: Lint-clean standards snippets and the proposed go-standards

**Files:**
- Create: `docs_test.go`, `docs/proposed/snippets/cmd/server/doc.go`, `docs/proposed/snippets/cmd/server/main.go`, `docs/proposed/snippets/health/doc.go`, `docs/proposed/snippets/health/health.go`, `docs/proposed/snippets/core/doc.go`, `docs/proposed/snippets/core/zz_stubs.go`, `docs/proposed/snippets/core/errors.go`, `docs/proposed/snippets/secret/doc.go`, `docs/proposed/snippets/secret/secret.go`, `docs/proposed/go-standards.md`

**Interfaces:**
- Consumes: the `readFile` helper from `pins_test.go` (Task 13); the lint baseline.
- Produces: the D8 proof (design §10.5): each snippet's region appears verbatim in `docs/proposed/go-standards.md`.

- [ ] **Step 1: Write the failing test**


Create `docs_test.go`:

```go
package tricorder

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const (
	snippetsDir    = "docs/proposed/snippets"
	proposedStdDoc = "docs/proposed/go-standards.md"
	beginMarker    = "// doc:begin"
	endMarker      = "// doc:end"
)

var goFence = regexp.MustCompile("(?s)```go\n(.*?)\n```")

// TestSnippetsAppearVerbatimInProposedStandards proves design D8: the code
// shown in the proposed go-standards is the code that compiles and lints clean.
func TestSnippetsAppearVerbatimInProposedStandards(t *testing.T) {
	var blocks []string
	for _, m := range goFence.FindAllStringSubmatch(readFile(t, proposedStdDoc), -1) {
		blocks = append(blocks, m[1])
	}
	checked := 0
	err := filepath.WalkDir(snippetsDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() || !strings.HasSuffix(name, ".go") || name == "doc.go" || name == "zz_stubs.go" {
			return nil
		}
		checked++
		region, err := snippetRegion(readFile(t, path))
		if err != nil {
			t.Errorf("%s: %v", path, err)
			return nil
		}
		for _, b := range blocks {
			if strings.Contains(b, region) {
				return nil
			}
		}
		t.Errorf("%s: its doc:begin/doc:end region is not in any go block of %s", path, proposedStdDoc)
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", snippetsDir, err)
	}
	if checked == 0 {
		t.Fatalf("no snippet files found under %s", snippetsDir)
	}
}

// snippetRegion returns the text between the file's single doc:begin and
// doc:end lines, with leading and trailing blank lines trimmed. Markers match
// only as whole lines, and the region must hold code.
func snippetRegion(text string) (string, error) {
	begin, end := "\n"+beginMarker+"\n", "\n"+endMarker+"\n"
	if strings.Count(text, beginMarker) != 1 || strings.Count(text, endMarker) != 1 ||
		!strings.Contains(text, begin) || !strings.Contains(text, end) {
		return "", fmt.Errorf("want exactly one %q line and one %q line", beginMarker, endMarker)
	}
	_, after, _ := strings.Cut(text, begin)
	region, _, found := strings.Cut("\n"+after, end)
	region = strings.Trim(region, "\n")
	if !found || region == "" {
		return "", fmt.Errorf("want code between %q and %q, in that order", beginMarker, endMarker)
	}
	return region, nil
}

// TestSnippetRegionRejectsMalformedMarkers keeps the D8 proof from passing
// vacuously: an empty region is contained in every go block.
func TestSnippetRegionRejectsMalformedMarkers(t *testing.T) {
	for name, text := range map[string]string{
		"marker with trailing text": "package p\n\n// doc:begin (shown in §15.2)\nfunc F() {}\n// doc:end\n",
		"empty region":              "package p\n\n// doc:begin\n// doc:end\n",
		"end before begin":          "package p\n\n// doc:end\nfunc F() {}\n// doc:begin\n",
	} {
		if region, err := snippetRegion(text); err == nil {
			t.Errorf("%s: got region %q, want an error", name, region)
		}
	}
	if region, err := snippetRegion("package p\n\n// doc:begin\n\nfunc F() {}\n\n// doc:end\n"); err != nil || region != "func F() {}" {
		t.Errorf("well-formed: got %q, %v; want %q, nil", region, err, "func F() {}")
	}
}
```

- [ ] **Step 2: Run it to see it fail**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test -count=1 -run TestSnippets .
```

Expected: FAIL — `read docs/proposed/go-standards.md: open docs/proposed/go-standards.md: no such file or directory`.

- [ ] **Step 3: Create the snippets**


Create `docs/proposed/snippets/cmd/server/doc.go`:

```go
// Command server is go-standards §13.1's graceful-shutdown reference
// implementation, kept compilable and lint-clean (design §9.2 item 5).
package main
```

Create `docs/proposed/snippets/cmd/server/main.go`:

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// doc:begin

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	// Pass the real TracerProvider.Shutdown / MeterProvider.Shutdown here;
	// a no-op keeps this example free of OpenTelemetry dependencies.
	shutdown := func(context.Context) error { return nil }
	if err := run(context.Background(), logger, shutdown); err != nil {
		logger.Error("server stopped with error", "error", err)
		os.Exit(1)
	}
}

// run serves HTTP until SIGINT or SIGTERM, then drains in-flight requests.
func run(ctx context.Context, logger *slog.Logger, shutdown func(context.Context) error) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(2 * time.Second):
			if _, err := w.Write([]byte("done")); err != nil {
				logger.WarnContext(r.Context(), "write response", "error", err)
			}
		case <-r.Context().Done():
		}
	})

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.InfoContext(ctx, "server starting", "addr", srv.Addr)
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
		logger.InfoContext(ctx, "shutdown signal received")
	}
	stop() // restore default signal handling: a second SIGINT/SIGTERM kills a stuck drain

	// ctx is already cancelled here. WithoutCancel keeps its values but not its
	// cancellation, so the drain gets its full grace period.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown server: %w", err)
	}
	if err := shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("flush telemetry: %w", err)
	}
	logger.InfoContext(shutdownCtx, "server stopped gracefully")
	return nil
}

// doc:end
```

Create `docs/proposed/snippets/health/doc.go`:

```go
// Package health is go-standards §13.2's health-check state machine, kept
// compilable and lint-clean (design §9.2 item 5).
package health
```

Create `docs/proposed/snippets/health/health.go`:

```go
package health

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

// doc:begin

// State is the service lifecycle state that health probes report.
type State int

const (
	// Starting means the service is initializing and not yet serving.
	Starting State = iota
	// Ready means the service accepts traffic.
	Ready
	// Draining means the service is shutting down and rejects new traffic.
	Draining
	// Stopped means the service has stopped.
	Stopped
)

// String returns the state's name.
func (s State) String() string {
	switch s {
	case Starting:
		return "starting"
	case Ready:
		return "ready"
	case Draining:
		return "draining"
	case Stopped:
		return "stopped"
	default:
		return "unknown"
	}
}

// Checker serves liveness and readiness probes from the current State.
type Checker struct {
	state atomic.Int64
}

// Set records the current state.
func (c *Checker) Set(s State) { c.state.Store(int64(s)) }

// Current returns the current state.
func (c *Checker) Current() State { return State(c.state.Load()) }

// LivenessHandler reports 503 once the service has stopped; it checks no dependencies.
func (c *Checker) LivenessHandler(w http.ResponseWriter, _ *http.Request) {
	c.respond(w, c.Current() != Stopped)
}

// ReadinessHandler reports 503 unless the service is Ready.
func (c *Checker) ReadinessHandler(w http.ResponseWriter, _ *http.Request) {
	c.respond(w, c.Current() == Ready)
}

func (c *Checker) respond(w http.ResponseWriter, healthy bool) {
	if !healthy {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	if _, err := fmt.Fprintf(w, `{"status":%q}`, c.Current()); err != nil {
		return // the probe client went away; there is no one left to tell
	}
}

// doc:end
```

Create `docs/proposed/snippets/core/doc.go`:

```go
// Package core holds go-standards Appendix B's structured errors, kept
// compilable and lint-clean (design §9.2 item 5).
package core
```

Create `docs/proposed/snippets/core/zz_stubs.go`:

```go
package core

// ResourceRef is Appendix A's reference to a resource by type and name,
// stubbed here so Appendix B compiles.
type ResourceRef struct {
	Type string
	Name string
}

// String returns "type.name".
func (r ResourceRef) String() string { return r.Type + "." + r.Name }

// LifecycleStatus is Appendix A's resource lifecycle state.
type LifecycleStatus int

const (
	// StatusUnknown is the zero value: an unset status is never mistaken for a real one.
	StatusUnknown LifecycleStatus = iota
	// Active indicates the resource is actively managed.
	Active
	// Destroying indicates the resource is scheduled for deletion.
	Destroying
)

// String returns the status name.
func (s LifecycleStatus) String() string {
	switch s {
	case StatusUnknown:
		return "unknown"
	case Active:
		return "active"
	case Destroying:
		return "destroying"
	default:
		return "unknown"
	}
}
```

Create `docs/proposed/snippets/core/errors.go`:

```go
package core

import (
	"fmt"
	"strings"
)

// doc:begin

// OperationError represents a failure during a resource operation.
type OperationError struct {
	Resource  ResourceRef
	Operation string // "create", "read", "update", "delete"
	Cause     error
}

// Error describes the failed operation and its cause.
func (e *OperationError) Error() string {
	return fmt.Sprintf("%s failed for %s: %v", e.Operation, e.Resource, e.Cause)
}

// Unwrap returns the underlying cause for errors.Is and errors.As.
func (e *OperationError) Unwrap() error { return e.Cause }

// LifecycleError represents an invalid state transition.
type LifecycleError struct {
	Resource      ResourceRef
	CurrentStatus LifecycleStatus
	TargetStatus  LifecycleStatus
	Reason        string
}

// Error describes the rejected transition.
func (e *LifecycleError) Error() string {
	return fmt.Sprintf("lifecycle error for %s: cannot transition from %s to %s: %s",
		e.Resource, e.CurrentStatus, e.TargetStatus, e.Reason)
}

// ValidationError collects multiple validation issues.
type ValidationError struct {
	Issues []ValidationIssue
}

// ValidationIssue describes a single validation problem.
type ValidationIssue struct {
	Resource *ResourceRef
	Type     ValidationIssueType
	Message  string
}

// ValidationIssueType categorizes validation issues.
type ValidationIssueType int

const (
	// CyclicDependency means resources depend on each other in a cycle.
	CyclicDependency ValidationIssueType = iota
	// MissingDependency means a referenced resource does not exist.
	MissingDependency
	// DuplicateResource means two resources share a type and name.
	DuplicateResource
	// InvalidReference means a reference cannot be resolved.
	InvalidReference
	// InvalidConfiguration means a resource's configuration is invalid.
	InvalidConfiguration
)

// String returns a string representation of the issue type.
func (t ValidationIssueType) String() string {
	switch t {
	case CyclicDependency:
		return "cyclic_dependency"
	case MissingDependency:
		return "missing_dependency"
	case DuplicateResource:
		return "duplicate_resource"
	case InvalidReference:
		return "invalid_reference"
	case InvalidConfiguration:
		return "invalid_configuration"
	default:
		return "unknown"
	}
}

// Error lists every issue, one per line when there is more than one.
func (e *ValidationError) Error() string {
	if len(e.Issues) == 0 {
		return "validation error: no issues specified"
	}
	if len(e.Issues) == 1 {
		issue := e.Issues[0]
		if issue.Resource != nil {
			return fmt.Sprintf("validation error for %s: [%s] %s",
				issue.Resource, issue.Type, issue.Message)
		}
		return fmt.Sprintf("validation error: [%s] %s", issue.Type, issue.Message)
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "validation error: %d issues found:\n", len(e.Issues))
	for i, issue := range e.Issues {
		if issue.Resource != nil {
			fmt.Fprintf(&sb, "  %d. %s: [%s] %s", i+1, issue.Resource, issue.Type, issue.Message)
		} else {
			fmt.Fprintf(&sb, "  %d. [%s] %s", i+1, issue.Type, issue.Message)
		}
		if i < len(e.Issues)-1 {
			sb.WriteString("\n")
		}
	}
	return sb.String()
}

// doc:end
```

Create `docs/proposed/snippets/secret/doc.go`:

```go
// Package secret is go-standards §15.2's redacting Secret type, kept
// compilable and lint-clean (design D40).
package secret
```

Create `docs/proposed/snippets/secret/secret.go`:

```go
package secret

import (
	"fmt"
	"io"
	"log/slog"
)

// doc:begin

// Secret holds a sensitive string and redacts it in fmt, slog, JSON and text output.
type Secret string

// String redacts the value for %s and %v.
func (s Secret) String() string { return "****" }

// Format redacts the value for every fmt verb except %p, including %#v, %d
// and %x. fmt handles %p before calling Format and prints the raw value.
func (s Secret) Format(f fmt.State, _ rune) {
	if _, err := io.WriteString(f, "****"); err != nil {
		return // fmt.State offers no way to report a write error
	}
}

// LogValue redacts the value in slog output.
func (s Secret) LogValue() slog.Value { return slog.StringValue("****") }

// MarshalJSON redacts the value in JSON.
func (s Secret) MarshalJSON() ([]byte, error) { return []byte(`"****"`), nil }

// MarshalText redacts the value in text encodings.
func (s Secret) MarshalText() ([]byte, error) { return []byte("****"), nil }

// Expose returns the real value. Call it only where the secret is consumed
// (an API client, a TLS config); the name keeps those call sites grep-able.
func (s Secret) Expose() string { return string(s) }

// doc:end
```

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go build ./docs/... && task lint
```

Expected: build prints nothing; lint ends with `0 issues.`

- [ ] **Step 4: Create the proposed go-standards**

This is `~/.config/reference/go-standards.md` with every correction from design §9.2 applied (Makefile → taskfile, D13–D42 text, the lint-clean §13.1/§13.2/§15.2/Appendix B code from the snippets above, the changelog row). Create it with exactly this content:


Create `docs/proposed/go-standards.md`:

````markdown
# Go Coding Standards

A coding standards document for Go code across platform projects. This is a living document — refine as patterns evolve.

The audience is human engineers and AI agents working together. Standards optimize for **clarity, consistency, and discoverability** over cleverness.

**Companion reference:** [Modern Go Guidelines](modern-go-guidelines.md) — version-specific idioms from Go 1.0 through 1.26. Always use modern alternatives when available for the project's target version.

---

## My Toolchain Preferences

**Existing projects: follow their established patterns.** Before writing code in an existing project, check `go.mod` for dependency choices, read 2-3 existing test files for testing patterns, and grep for the logging library in use. Match what you find, not what this table says.

These preferences apply to greenfield work:

### Standard (base — applies to all project types)

| Concern | Standard | Notes |
|---------|----------|-------|
| **CLI** | Cobra | All CLI tools |
| **Logging (small)** | `log/slog` | Simple services, CLI tools; use `charmbracelet/log` as slog handler for styled CLI output |
| **Logging (large)** | Zap | Exception, not a default: only with a benchmark showing slog is the bottleneck (§7) |
| **Config** | Viper | `viper.New()` instance, file + env, `SetDefault` for every key (§10) |
| **Linting** | golangci-lint + go-tricorder plugin | Custom binary built by `golangci-lint custom`; baseline `config/golangci.yml` (§8.5) |
| **Build** | Task (`taskfile.yml`, lowercase) | github-actions-align contract: `task ci` runs everything CI runs; `build`, `test`, `lint` |
| **Testing** | stdlib `testing` | Table-driven tests preferred |
| **Errors** | `fmt.Errorf("%w", err)` | stdlib wrapping |

### SDKs & Services (Standard +)

| Concern | Standard | Notes |
|---------|----------|-------|
| **HTTP (SDKs)** | stdlib `net/http` only | Zero deps — consumers inject `*http.Client` |
| **HTTP (services)** | [Huma](https://huma.rocks/) | Code-first OpenAPI 3.1; use `humago` adapter (stdlib) for simple routing, `humachi` adapter (chi) when route groups or layered middleware are needed; built-in Scalar renderer |
| **API Docs** | [Scalar](https://scalar.com/) | Dark theme; use `scalar-go` for non-Huma services |

**HTTP decision tree:**
- Writing an SDK or library others import → stdlib `net/http` only, no router deps
- Writing a service with simple routing → Huma + `humago` (stdlib adapter)
- Writing a service with complex routing/middleware → Huma + `humachi` (chi adapter)
- All services produce an OpenAPI spec. Huma is always the service framework.
- chi is only used as an adapter underneath Huma, not standalone
- Avoid echo/gin — framework lock-in, non-stdlib handler signatures

### TUIs (Standard +)

| Concern | Standard | Notes |
|---------|----------|-------|
| **Framework** | [Bubble Tea](https://github.com/charmbracelet/bubbletea) | Elm-architecture TUI framework |
| **Components** | [Bubbles](https://github.com/charmbracelet/bubbles) | Inputs, spinners, progress bars for Bubble Tea |
| **Styling** | [Lip Gloss](https://github.com/charmbracelet/lipgloss) | Terminal styling and layout; works standalone for CLIs or with Bubble Tea for TUIs |

---

## 1. Guiding Principles

These are the load-bearing values. When a rule below conflicts with one of these, the principle wins and the rule needs revision.

- **Convention over magic.** Predictable layouts and naming beat clever DSLs. A new engineer (or agent) should be able to find things by guessing.
- **A little copy is better than a little dependency.** Copy a 20-line helper before adding a transitive dependency tree. Pin dependencies you do take.
- **Batteries included.** A module ships with sane defaults, working examples, and a CLI (where applicable) so users can be productive in under five minutes.
- **Design for humans.** A consumer should not need to read the implementation to use the package. Public APIs are self-documenting.
- **Design for AI agents.** JSON output modes, structured help text, actionable error messages. Agents are first-class users.
- **Compile-time over runtime.** Use Go's type system to make invalid states unrepresentable. Prefer named types and enums over stringly-typed APIs.
- **Test-driven design is mandatory.** Tests describe intended behavior; code conforms to tests, not the other way around.

---

## 2. Project Layout

All projects follow a consistent top-level layout. Variations are allowed but must be justified.

```
<project>/
  cmd/<binary>/        # main.go entry points, one dir per binary
  internal/            # non-exported packages (only consumed by this project)
  <domain>/            # exported library code (e.g. core/, sdk/, engine/)
  examples/<name>/     # runnable example programs (package main) inside the main module
  docs/                # design docs, ADRs, supplementary documentation
  testdata/            # golden files, fixtures, sample inputs
  taskfile.yml         # lowercase; the github-actions-align CI contract (`task ci`)
  .taskfiles/          # repo.yml, go.yml (included by taskfile.yml)
  README.md            # 1-sentence hook + Quick Start + link to examples
  .claude/CLAUDE.md    # (optional) agent-specific guidance, separate from README
  go.mod
  .goreleaser.yml      # if the project ships binaries
```

**Rules:**

- Library code lives in named domain packages (`core/`, `sdk/`, `engine/`), **not** a generic `pkg/`. Name the package after what it does.
- `internal/` is for code that has no business being imported by other projects. Default to `internal/` when unsure — it's easier to promote later than to demote.
- API usage is shown by testable `ExampleXxx` functions in the external `foo_test` package (§8.1). Larger runnable programs live in `examples/<name>/` as `package main` **inside the main module** — no nested `go.mod`, so no `replace` directive is ever needed (§3) and `go test ./...` builds them.
- Every project has a lowercase `taskfile.yml` (plus `.taskfiles/`) implementing the github-actions-align contract: `task ci` runs everything CI runs, and `build`, `test`, `lint` exist. CI invokes `task ci` — do not duplicate logic in CI scripts.

---

## 3. Modules & Packages

- **Module path**: use your organization's canonical path (e.g. `github.com/acme/project`). Standalone tools may use a shorter path, but must document why in their README.
- **No local `replace` directives** in committed `go.mod` files. Use `go.work` for multi-module development locally; never ship a `replace` directive pointing at a local path.
- **Package names** are short, lowercase, no underscores or camelCase. `infralib/core`, not `infraLib/Core`.
- **Go directive policy.** Pin the `go` directive to the lowest `1.N.0` your dependencies allow and raise it only when the code or a dependency needs a newer version. Version-gated linters key off it. After a toolchain bump, run `go fix ./...` and review the diff.
- **Packages namespace constants and types.** A constant `core.LifecycleStatus` is preferred over a free-floating `CoreLifecycleStatus`. Let the package name carry the prefix.

---

## 4. Types & Constants

### 4.1 Strong typing over strings

Wrap string constants in named types so the compiler catches misuse.

```go
// Good
type Environment string

const (
    EnvDev  Environment = "dev"
    EnvProd Environment = "prod"
)

func Deploy(env Environment) error { ... }

// Bad
func Deploy(env string) error { ... }  // anyone can pass "porduction"
```

### 4.2 Iota enums

Use `iota` with a named `int` type when values are opaque identifiers with no meaningful string representation at the declaration site. See [Appendix A](#appendix-a-iota-enum-reference) for the full reference implementation.

```go
type LifecycleStatus int

const (
    Active LifecycleStatus = iota
    Destroying
    Abandoned
    Tainted
)

func (s LifecycleStatus) String() string { ... }  // always implement Stringer
```

**Rules for iota enums:**

- **The zero value is a meaningful default or an explicit `Unknown`.** A zero struct field must never silently read as a real state: `var e Entry` should not mean `Active`.
- Implement `fmt.Stringer` (enforced by tricorder `enumstringer` for sequential iota groups).
- Implement `MarshalJSON` / `UnmarshalJSON` if the type appears in serialized output. JSON must use the string form, not the int.
- Group related constants in a single `const ( ... )` block with the type declared on the first entry.
- Computed units are not sequential enums; write them without a bare `iota` line so `iotamixing` accepts them: `KB ByteSize = 1 << (10 * (iota + 1))`.

### 4.3 String enums

Use a named `string` type (§4.1) when the underlying value is meaningful and stable (API identifiers, config keys, wire-format values). String enums marshal to JSON correctly by default — do not add custom `MarshalJSON` / `UnmarshalJSON` unless you need to reject unknown values on decode.

**Rules for string enums:**

- Do **not** implement `MarshalJSON` / `UnmarshalJSON` unless the type needs custom validation during deserialization.
- Group related constants in a single `const ( ... )` block, same as iota enums.

### 4.4 Errors

- **Wrap with context using `%w`**: `fmt.Errorf("load state from %s: %w", path, err)`. Wrapped errors must remain checkable via `errors.Is` / `errors.As`.
- **Sentinel errors are exported as `ErrFoo`** when callers need to branch on them: `var ErrNotFound = errors.New("not found")`.
- **Validation errors are structured types** so they can be marshaled to JSON for agent consumers. See [Appendix B](#appendix-b-structured-errors) for the reference implementation.
- **Error messages are actionable**: state what failed, what was expected, and (when possible) what to do about it.
- **`%v` at a deliberate public boundary.** `%w` is the default. When an exported API must not leak its internal error chain, wrap with `%v` and mark it: `//nolint:errorlint // hide internal chain`.
- **Classify once, at the boundary.** Turn internal errors into an HTTP status, exit code, or condition in one `errors.Is`/`errors.As` switch at the edge, not throughout business logic.
- **Return errors, not in-band values.** Use an extra `error` or `ok` result, never `-1`/`""` sentinels.
- **Never discard an error with `_`** (errcheck `check-blank`). For writes, join the close error: `defer func() { err = errors.Join(err, f.Close()) }()`. For read-only closes: `defer f.Close() //nolint:errcheck // read-only`.
- **Handle an error once**: either log it or return it, never both.

```go
// Bad
return fmt.Errorf("invalid input")

// Good
return fmt.Errorf("validate cluster name %q: must match [a-z0-9-]{1,63}, got %d chars", name, len(name))
```

### 4.5 Panics and recover

- **No `panic` in library code** except `Must*` functions, which exist for compile-time-known inputs (`regexp.MustCompile`) and are called at package initialization or in tests. Return errors instead. (Effective Go #panic agrees that "real library functions should avoid panic".)
- **No blanket `recover()`.** Recovering a panic leaves corrupted state and held locks behind; Google's guide calls net/http's handler recovery "a historical mistake". Two uses are allowed: converting an internal panic to an error inside one package (Effective Go's `regexp` pattern, never exposing the panic), and log-then-re-panic.
- **Re-panic with the original value**: `pe, ok := e.(Error); if !ok { panic(e) }`, not an unchecked type assertion (forcetypeassert).
- Effective Go #recover shows a server recovering failed goroutines; this standard deliberately does not (D20, D36).

---

## 5. Constructors & Builders

Three patterns are blessed. Pick based on the use case.

### 5.1 Functional options (for configurable services)

Use when a struct has many optional fields and you want a minimal default constructor. See [Appendix C](#appendix-c-functional-options) for the full reference implementation.

```go
type Scheduler struct { ... }

type SchedulerOption func(*Scheduler)

func WithQueue(q *Queue) SchedulerOption {
    return func(s *Scheduler) { s.queue = q }
}

func NewScheduler(opts ...SchedulerOption) *Scheduler {
    s := &Scheduler{queue: NewQueue()}  // sane defaults
    for _, opt := range opts {
        opt(s)
    }
    return s
}
```

**Rules:**

- The zero-arg call (`NewScheduler()`) must produce a working instance with sane defaults.
- Options are named `WithFoo`, never `SetFoo` (which implies post-construction mutation).
- Options take values, not pointers, unless the value is meant to be shared/mutable.

### 5.2 Fluent builder (for resource graphs / declarative trees)

Use when constructing a tree-shaped value that reads naturally as a chain. See [Appendix D](#appendix-d-fluent-builder) for the reference implementation.

```go
deploy := workload.NewDeployment("myapp").
    Image(image).
    Replicas(3).
    Port("http", 8080).
    Build()
```

**Rules:**

- `New*` returns the builder; `Build()` returns the constructed value. Builders are one-shot — do not reuse a builder after `Build()`.
- Method chains end at the same indent level. If a chain exceeds ~6 calls, split into multiple statements.
- Defaults are applied at `New*` time; `Build()` only finalizes.

### 5.3 Composable builders (for tree-shaped configs with progressive disclosure)

Use when a config has independently-configurable sub-structures (subnet groups, node groups, pipeline stages) that compose into a parent. Sub-builders own their own concerns; the parent just assembles them. See [Appendix E](#appendix-e-composable-builder) for full examples.

```go
// Sub-builders: each concern is independently configured
system := eks.NodeGroup("system").
    InstanceType("m6i.large").
    InAZCount(2).
    MinSize(2).MaxSize(4).
    Tag("workload", "system")

app := eks.NodeGroup("app").
    InstanceType("m6i.xlarge").
    InAZCount(4).
    MinSize(4).MaxSize(20).
    Tag("workload", "application")

// Parent builder: composes sub-builders
_, err := eks.NewCluster("my-cluster").
    InRegion(regions.USWest2).
    WithVPC(vpcOut).
    WithNodeGroup(system).
    WithNodeGroup(app).
    WithAddon(eks.CoreDNS).
    Build(stack)
```

**Rules:**

1. **Smallest valid config first.** The simplest constructor call + one or two required methods must produce a working result. Every feature after that is opt-in.
2. **Sub-builders for tree nodes.** When a config has repeated or complex sub-structures, each gets its own constructor + fluent chain. The parent accepts the finished sub-builder via `With*` or `Add*`.
3. **Constructors encode domain constraints.** If a value is always the same, the constructor sets it — don't make the user pass it. (e.g., a `NonroutableGroup` constructor always sets the fixed CIDR; a `PublicGroup` constructor always sets IGW routing.)
4. **Explicit over magical.** `.InAZs("a", "b")` over auto-detection. Named constants over raw strings. If a reader can't tell what a line does without checking the implementation, it's too magical.
5. **Adding features doesn't change existing lines.** New capability = new line appended, not existing lines modified. This is what makes configs reviewable in PRs.

### 5.4 What to avoid

- **No reflection-driven config injection** for public APIs. The compiler should know the field exists.
- **No global singletons** unless absolutely required (process-wide logging is the only blessed example). Pass dependencies explicitly.
- **No `init()` functions** (gochecknoinits, everywhere including `cmd/`). Validate configuration in `run()` at startup (§15.3), build lookup tables with pure `var x = f()` expressions, and wire flags through Cobra. Effective Go treats `init` as normal for verifying program state; this standard does not, because `init` runs on import, inside tests, and hides failures. **The single exception** is a golangci-lint module plugin's registration, which golangci-lint only triggers by blank-importing the package: exactly one `init()` containing only `register.Plugin(...)`, with `//nolint:gochecknoinits // module plugins register only via package init`.
- **Make the zero value useful.** Design types so `var t T` is ready to use (like `sync.Mutex` or `bytes.Buffer`) or clearly invalid, never subtly wrong.
- **No constructors that return `(T, error)` for compile-time-known inputs**. If all inputs are constants or simple literals and validation is trivial, validate at first use. If validation is expensive, name it `Validate()` and let callers invoke it. When inputs come from runtime sources (files, environment variables, user input), returning `(T, error)` from `New*` is correct and expected.

---

## 6. CLI Tools (Cobra)

All CLIs use [Cobra](https://github.com/spf13/cobra). Conventions:

- **Root command** lives in `cmd/<binary>/main.go`. Subcommand definitions live in sibling files (`plan.go`, `apply.go`).
- **Each subcommand is built by a `newXxxCmd()` function** returning `*cobra.Command`. No global `var cmd = ...` declarations.
- **Flag scope**: prefer per-command `cmd.Flags()` over `PersistentFlags()`. Only use persistent flags for truly global concerns (`--json`, `--verbose`, `--config`, `--log-format`).
- **Flag names**: long form is kebab-case (`--dry-run`), short form is single character only when the meaning is obvious (`-v` for verbose, `-h` for help).
- **Required flags** use `cmd.MarkFlagRequired("name")`. Don't manually validate "required" flags in `RunE`.
- **`RunE`, never `Run`.** Return errors (tricorder `cobrarune`).
- **Handlers write through the command:** `cmd.OutOrStdout()` / `cmd.ErrOrStderr()`, never `os.Stdout`/`os.Stderr`, so tests capture output with `SetOut`/`SetErr`.
- **`main.go` is wiring only**: parse config, build the logger, construct dependencies, run, translate the top-level error into an exit code. Business logic lives in `internal/`.
- **Subcommands, reconcilers and code generators are idempotent**: running one twice with the same input leaves the same state, with no accumulating side effects.

### 6.1 JSON output mode

Every command that produces structured output supports `--json`:

```go
if jsonOutput {
    enc := json.NewEncoder(cmd.OutOrStdout())
    enc.SetIndent("", "  ")
    return enc.Encode(result)
}
// human-readable output, also to cmd.OutOrStdout()
```

- JSON output is pretty-printed with two-space indent.
- JSON shapes are versioned implicitly via SemVer of the binary. Breaking changes to JSON output are breaking changes to the API.
- JSON output includes a top-level `message` field where helpful, so agents get both structured data and human-readable context.

### 6.2 Help text

- `Short` is one line, sentence case, no trailing period. Shown in command lists.
- `Long` is a full paragraph, includes 1–2 example invocations.
- `Example` is a multiline block with realistic usage. Agents read this.

```go
&cobra.Command{
    Use:   "apply",
    Short: "Apply a plan to reach the desired state",
    Long:  "Apply executes the plan produced by `infra plan`...",
    Example: "  infra apply --json\n  infra apply --plan-file=plan.json",
}
```

### 6.3 Errors and exit codes

- The root command sets `SilenceUsage: true`: a runtime error is not a usage error.
- With `--json`, also set `SilenceErrors: true` and have `main` print the error exactly once, as JSON, so agents get one machine-readable failure.
- `main` maps the returned error to the process exit code (0 success, 1 failure, 2 usage error) with one `errors.Is`/`errors.As` switch (§4.4).

---

## 7. Logging

**Standardize on `log/slog`** (Go 1.21+) for structured logging. Do not introduce zerolog or logrus to new projects.

For high-throughput services where allocation-free logging is a measured requirement, `go.uber.org/zap` is permitted. Document the benchmark justification in the project README or an ADR. When zap is used, use `zapslog.NewHandler` to bridge it behind the `slog.Handler` interface so library code remains slog-native.

- Loggers are passed explicitly via constructor options or context. No package-level loggers in library code.
- CLI binaries set the default logger in `main()` based on flags (`--verbose`, `--log-format=json|text`).
- Log levels: `Debug` for tracing, `Info` for milestones, `Warn` for recoverable issues, `Error` for failures. **Library code does not log at `Info` or above** — return errors and let the caller decide.

**Migration:** Existing projects that do not yet use `slog` should adopt it incrementally. Start with new packages and CLI entry points. Existing logging can be wrapped behind an `slog.Handler` adapter rather than rewritten in one pass.

---

## 8. Testing

Test-driven design is **mandatory**. The cycle is: write the test, watch it fail, write the code, watch it pass, refactor.

**You do not write tests to conform to existing code. You write code that conforms to tests.** When this rule feels inconvenient, it is doing its job.

### 8.1 Conventions

- Test files live next to the code: `foo.go` and `foo_test.go` in the same package. **Exception:** `ExampleXxx` functions go in the external `foo_test` package with an `// Output:` comment (testableexamples), because they prove the public API and render with the package qualifier on pkg.go.dev.
- Run tests with the race detector: `go test -race ./...` (§9.3 explains the cgo exception).
- Integration tests use the `_integration_test.go` suffix and a `//go:build integration` tag. Run with `go test -tags integration ./...`; a repo with integration tests adds a `test-integration` task to `.taskfiles/go.yml` that runs exactly that.
- Use **table-driven tests** for any function with more than one input/output case. See [Appendix F](#appendix-f-table-driven-tests) for the reference implementation.
- Use `t.TempDir()` for filesystem fixtures. Never write to the repo working directory from tests.
- Golden files live in `testdata/` and are updated via a `-update` flag on the test binary.

### 8.2 Assertion library

`github.com/stretchr/testify` is permitted but not required. Within a single package, be consistent. Do not mix testify and stdlib assertions in the same test file.

### 8.3 Examples are tested

Every example is compiled by CI: `ExampleXxx` functions run with `go test`, and `examples/<name>/` programs live inside the main module, so `go build ./...` and `task ci` cover them (the lint baseline does not exclude `examples/`).

A broken example is a broken release.

### 8.4 Test doubles

Prefer interface-based fakes over mock-generation libraries. A hand-written fake that implements the interface is easier to read, debug, and maintain than generated mock expectations.

If a mock library is needed for complex interaction verification, standardize on one per project. Do not mix mock libraries in the same codebase.

Integration tests (tagged `//go:build integration`) hit real services. Unit tests use fakes or in-memory implementations. Do not mock the database in integration tests.

### 8.5 Linting

**`golangci-lint` with the go-tricorder plugin** is the standard linter for all projects. Every project includes `.golangci.yml` (copied from go-tricorder's `config/golangci.yml`, a superset of the github-actions-align fleet floor) and `.custom-gcl.yml` (copied from `config/custom-gcl.yml`).

- `golangci-lint custom` builds `bin/custom-gcl`, golangci-lint with the tricorder analyzers. The stock binary cannot load this config (`plugin "tricorder" not found`); point editors at `bin/custom-gcl` too.
- `task lint` builds the binary when its inputs change and runs `bin/custom-gcl run`. CI fails on lint violations.
- Disable linters intentionally, with a comment, not by omitting them. A tricorder rule can be switched off per repo with `disable: [<rule>]` in its settings.
- No `//nolint` without a specific linter and a justifying comment (nolintlint). Tricorder rules are suppressed only as `//nolint:tricorder // <rule>: <why>`; `//nolint:<rule>` does not work.

---

### 8.6 Leak detection and fuzzing

- **Goroutine leaks.** In packages that start goroutines, tests that exercise them end with `defer goleak.VerifyNone(t)`, or the package's `TestMain` calls `goleak.VerifyTestMain(m)` (`go.uber.org/goleak`). A leak is a failing test, not a warning.
- **Fuzzing.** Parsers, decoders, and anything that reads untrusted bytes get a `FuzzXxx(f *testing.F)` seeded from the table-test inputs. Run `go test -fuzz=FuzzXxx -fuzztime=30s` locally before merging; keep `testdata/fuzz/` committed so CI replays the corpus as regular tests.
- **Snapshots** of large structured output (rendered templates, generated manifests) are golden files per §8.1: compared from `testdata/`, regenerated only with the explicit `-update` flag, never silently in CI.

## 9. Build & Release

### 9.1 Versioning

- **SemVer** for all git tags: `v1.2.3`. No `v` prefix variations, no date-based tags.
- Pre-releases use `-rc.N` / `-beta.N` suffixes: `v1.2.0-rc.1`.
- A tag is a release. Once pushed, never re-tag.

### 9.2 Version injection

Every binary embeds version info via `-ldflags`. See [Appendix G](#appendix-g-version-injection-taskfile) for the reference taskfile.

```yaml
vars:
  VERSION: {sh: git describe --tags --always --dirty}
  COMMIT: {sh: git rev-parse --short HEAD}
  DATE: {sh: date -u +%Y-%m-%dT%H:%M:%SZ}
  LDFLAGS: -X main.version={{.VERSION}} -X main.commit={{.COMMIT}} -X main.date={{.DATE}}
```

`main.go` declares:

```go
var (
    version = "dev"
    commit  = "unknown"
    date    = "unknown"
)
```

Every binary exposes a `version` subcommand that prints these in both text and `--json` form.

### 9.3 CGO

**`CGO_ENABLED=0` by default.** Use pure-Go alternatives:

- SQLite → `modernc.org/sqlite` (not `mattn/go-sqlite3`)
- Crypto → stdlib `crypto/*` first
- DNS → stdlib resolver

CGO is permitted only when there is no pure-Go alternative for a hard requirement. Adding CGO requires explicit justification in a commit message or ADR.

**Exception: the race detector.** `go test -race` requires cgo on linux (`go: -race requires cgo`). Race-enabled test runs set `CGO_ENABLED=1`; built and released binaries stay `CGO_ENABLED=0`.

**Containers:** services set `GOMEMLIMIT` (about 85% of the container memory limit) so the GC reclaims before the cgroup OOM-kills the process. `GOMAXPROCS` needs nothing: it respects cgroup CPU limits since Go 1.25.

### 9.4 Cross-compilation

All binaries must cross-compile to at least `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64` without code changes. If a feature breaks cross-compilation, gate it with build tags.

---

## 10. Dependencies

- **Default to the standard library.** If you can do it with `net/http` and `encoding/json`, do.
- **Justify each new direct dependency** in the PR description: what does it provide that we can't do in 50 lines?
- **Run `go mod tidy`** before every commit that touches `go.mod`.
- **No vendored directories** in committed code. Use Go modules.
- **Pin major versions** in `go.mod`. Update intentionally via Renovate/Dependabot, not on a whim.

Dependencies blessed for projects (use these before introducing alternatives):

| Need | Choice |
|---|---|
| CLI | `github.com/spf13/cobra` |
| Config | `github.com/spf13/viper` (file + env; see below) |
| Logging | `log/slog` (stdlib); `go.uber.org/zap` for high-throughput (see §7) |
| Testing | `github.com/stretchr/testify` (optional) |
| Linting | `github.com/golangci/golangci-lint` |
| YAML | `sigs.k8s.io/yaml` (k8s-compatible) |
| SQLite | `modernc.org/sqlite` |
| HTTP client | stdlib `net/http` |
| HTTP services | `github.com/danielgtaylor/huma/v2` with `humago` (stdlib) or `humachi` (chi) adapter — all services produce an OpenAPI 3.1 spec |
| API docs renderer | [Scalar](https://scalar.com/) (dark theme) — built in to Huma; use `scalar-go` for non-Huma services |
| K8s client | `k8s.io/client-go` |

**Viper pattern (file + env).** Use a `viper.New()` instance in `cmd/`, never the global `viper.*` functions (forbidigo), and pass the typed struct down:

```go
v := viper.New()
v.SetEnvPrefix("APP")
v.SetEnvKeyReplacer(strings.NewReplacer(".", "_")) // APP_DB_HOST overrides db.host
v.AutomaticEnv()
v.SetDefault("port", 8080)       // every key needs a default or BindEnv:
v.SetDefault("db.host", "")      // AutomaticEnv + Unmarshal silently drops unknown keys
v.SetConfigName("config")
v.AddConfigPath(".")
if err := v.ReadInConfig(); err != nil {
    if _, notFound := errors.AsType[viper.ConfigFileNotFoundError](err); !notFound {
        return nil, fmt.Errorf("read config: %w", err)
    }
}
var cfg Config // mapstructure tags on every field (musttag)
// TextUnmarshallerHookFunc decodes typed values such as slog.Level from strings like "info";
// without it Unmarshal fails on them. mapstructure is github.com/go-viper/mapstructure/v2.
hook := viper.DecodeHook(mapstructure.ComposeDecodeHookFunc(
    mapstructure.TextUnmarshallerHookFunc(),
    mapstructure.StringToTimeDurationHookFunc(),
    mapstructure.StringToSliceHookFunc(","), // DecodeHook replaces Viper's defaults; keep APP_HOSTS=a,b → [a b]
))
if err := v.Unmarshal(&cfg, hook); err != nil {
    return nil, fmt.Errorf("decode config: %w", err)
}
return &cfg, cfg.Validate() // report every problem at once with errors.Join (§15.3)
```

Precedence is flags, then environment, then the config file, then defaults.

`golang.org/x/*` packages (`x/sync`, `x/text`, `x/crypto`, etc.) are treated as near-stdlib. They do not require the same justification bar as third-party dependencies, but should still be imported intentionally — not speculatively.

**HTTP decision tree:**

- Writing a service with simple routing → Huma + `humago` adapter (stdlib).
- Writing a service with complex routing/middleware → Huma + `humachi` adapter (chi).
- All services produce an OpenAPI spec. Huma is always the service framework.
- chi is only used as an adapter underneath Huma, not as a standalone router.
- Avoid echo/gin — framework lock-in, non-stdlib handler signatures.

---

## 11. Documentation

### 11.1 README.md

Every project's README opens with:

1. **One-sentence hook**: what is this and why does it exist?
2. **Quick Start**: a copy-pasteable example that produces a visible result in <30 seconds.
3. **Prerequisites**: Go version, required tools, environment setup.
4. **Link to `examples/`** for more.
5. **Architecture overview** with a diagram (ASCII or linked image).
6. **Installation / build** instructions.
7. **Contributing** pointer.

See [Appendix H](#appendix-h-readme-template) for a reference README structure.

### 11.2 Godoc

- Every exported symbol has a doc comment.
- Doc comments start with the symbol name: `// NewScheduler creates...`, not `// Creates a...`.
- Package-level docs live in a `doc.go` file in the package.
- Comments explain non-obvious constraints (a hidden invariant, why a workaround exists); they never narrate what the code says or describe the change that introduced it — that belongs in the commit message.
- Prefer a short name plus a doc comment over a long name that tries to be its own documentation.

### 11.3 CLAUDE.md (agent guidance)

Projects that are actively worked on by AI agents include a `CLAUDE.md` at `.claude/CLAUDE.md`. It covers:

- Architecture quirks and gotchas not obvious from the code.
- Build / test invocations specific to this project.
- Common pitfalls (e.g. "the `apply` step is not idempotent if X").
- Pointers to where to find domain context.

CLAUDE.md is **agent-facing** and may be more verbose than the README. Keep it accurate — stale agent docs are worse than no docs. The `.claude/` directory keeps all agent-related configuration (settings, skills, hooks) in one place.

### 11.4 Examples

`examples/` is documentation. Every major feature has a runnable example. Each example:

- Lives inside the main module as `package main` (no nested `go.mod`).
- Has a short README explaining what it demonstrates.
- Is buildable and (where applicable) executable via `go run ./examples/<name>`.

---

## 12. Interfaces

- **Define interfaces at the consumer site**, not alongside the implementation. The package that calls `Read()` defines the `Reader` it needs; the implementation just satisfies it.
- **Keep interfaces small.** One to three methods is ideal. If an interface has more than five methods, it probably needs splitting.
- **Accept interfaces, return structs.** Functions accept the narrowest interface they need and return concrete types. This keeps call sites flexible and return values discoverable. **Carve-out:** returning a *standard-library* interface (`hash.Hash32`, `io.Reader`, `cipher.Block`) from a constructor is fine when the concrete type exists only to implement it (Effective Go #generality); `ireturn` allows `stdlib`.
- **Embedding** an exported type in an exported struct makes every promoted method permanent public API. Prefer a named field unless the promotion is the point (Effective Go allows it; Uber discourages it).
- A compile-time assertion `var _ I = (*T)(nil)` is allowed but not required; add one only when nothing else in the package checks the conversion.
- **Do not export an interface if only one implementation exists within the same module.** Extract the interface when a second consumer appears, not before.

---

## 13. Concurrency

- **`context.Context` is the first parameter**, named `ctx`. Never store a context in a struct field.
- **Respect cancellation.** Check `ctx.Err()` in loops and before expensive operations. Propagate the context to downstream calls.
- **Do not use `context.Value` for function parameters.** That is what functional options and explicit arguments are for. Reserve context values for cross-cutting concerns (request IDs, trace spans).
- **Use `golang.org/x/sync/errgroup`** for bounded concurrent work with error propagation. Prefer `errgroup` over manually managing goroutines and channels.
- **Every goroutine has a shutdown path.** If you launch it, you must be able to stop it. Use context cancellation, done channels, or `errgroup` — never fire-and-forget.
- **Channel direction in signatures.** Functions that only send use `chan<- T`; functions that only receive use `<-chan T`. Never pass a bidirectional channel when a directional one suffices.
- **No goroutines in library constructors.** If a library needs background work, make it explicit: `Start(ctx)` / `Stop()` or accept a context that controls the lifetime.

### 13.1 Graceful shutdown pattern

Every network service must shut down gracefully. Serve with an explicit `http.ServeMux`, never `http.DefaultServeMux` (forbidigo). The correct sequence:

```
Signal received
  1. Mark NOT READY          (readiness probe → 503)
  2. Wait drain delay        (LBs observe probe, deregister)
  3. Stop listener           (reject new connections)
  4. Drain in-flight         (existing requests complete)
  5. Cancel background work  (workers finish current item)
  6. Wait for completion     (bounded by grace period)
  7. Exit
```

Reference implementation (stdlib only; compiled and lint-checked in go-tricorder's `docs/proposed/snippets/cmd/server`). The shutdown context comes from `context.WithoutCancel(ctx)`: the signal context is already cancelled when shutdown starts, and a timeout derived from it drops in-flight requests.

```go
func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	// Pass the real TracerProvider.Shutdown / MeterProvider.Shutdown here;
	// a no-op keeps this example free of OpenTelemetry dependencies.
	shutdown := func(context.Context) error { return nil }
	if err := run(context.Background(), logger, shutdown); err != nil {
		logger.Error("server stopped with error", "error", err)
		os.Exit(1)
	}
}

// run serves HTTP until SIGINT or SIGTERM, then drains in-flight requests.
func run(ctx context.Context, logger *slog.Logger, shutdown func(context.Context) error) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(2 * time.Second):
			if _, err := w.Write([]byte("done")); err != nil {
				logger.WarnContext(r.Context(), "write response", "error", err)
			}
		case <-r.Context().Done():
		}
	})

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.InfoContext(ctx, "server starting", "addr", srv.Addr)
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
		logger.InfoContext(ctx, "shutdown signal received")
	}
	stop() // restore default signal handling: a second SIGINT/SIGTERM kills a stuck drain

	// ctx is already cancelled here. WithoutCancel keeps its values but not its
	// cancellation, so the drain gets its full grace period.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown server: %w", err)
	}
	if err := shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("flush telemetry: %w", err)
	}
	logger.InfoContext(shutdownCtx, "server stopped gracefully")
	return nil
}
```

### 13.2 Health check state machine

For Kubernetes deployments, readiness transitions to "not ready" before draining begins, giving load balancers time to deregister:

```go
// State is the service lifecycle state that health probes report.
type State int

const (
	// Starting means the service is initializing and not yet serving.
	Starting State = iota
	// Ready means the service accepts traffic.
	Ready
	// Draining means the service is shutting down and rejects new traffic.
	Draining
	// Stopped means the service has stopped.
	Stopped
)

// String returns the state's name.
func (s State) String() string {
	switch s {
	case Starting:
		return "starting"
	case Ready:
		return "ready"
	case Draining:
		return "draining"
	case Stopped:
		return "stopped"
	default:
		return "unknown"
	}
}

// Checker serves liveness and readiness probes from the current State.
type Checker struct {
	state atomic.Int64
}

// Set records the current state.
func (c *Checker) Set(s State) { c.state.Store(int64(s)) }

// Current returns the current state.
func (c *Checker) Current() State { return State(c.state.Load()) }

// LivenessHandler reports 503 once the service has stopped; it checks no dependencies.
func (c *Checker) LivenessHandler(w http.ResponseWriter, _ *http.Request) {
	c.respond(w, c.Current() != Stopped)
}

// ReadinessHandler reports 503 unless the service is Ready.
func (c *Checker) ReadinessHandler(w http.ResponseWriter, _ *http.Request) {
	c.respond(w, c.Current() == Ready)
}

func (c *Checker) respond(w http.ResponseWriter, healthy bool) {
	if !healthy {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	if _, err := fmt.Fprintf(w, `{"status":%q}`, c.Current()); err != nil {
		return // the probe client went away; there is no one left to tell
	}
}
```

---

## 14. Observability

### 14.1 Trace-correlated logging

Wrap any `slog.Handler` to inject `trace_id` and `span_id` from context into every log record. This enables joining logs and traces in backends like Grafana/Loki:

```go
type TraceHandler struct {
	inner slog.Handler
}

func NewTraceHandler(inner slog.Handler) *TraceHandler {
	return &TraceHandler{inner: inner}
}

func (h *TraceHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}

func (h *TraceHandler) Handle(ctx context.Context, rec slog.Record) error {
	sc := trace.SpanContextFromContext(ctx)
	if sc.IsValid() {
		rec.AddAttrs(
			slog.String("trace_id", sc.TraceID().String()),
			slog.String("span_id", sc.SpanID().String()),
		)
	}
	return h.inner.Handle(ctx, rec)
}

func (h *TraceHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &TraceHandler{inner: h.inner.WithAttrs(attrs)}
}

func (h *TraceHandler) WithGroup(name string) slog.Handler {
	return &TraceHandler{inner: h.inner.WithGroup(name)}
}
```

### 14.2 Conventions

- **Metrics:** Use OpenTelemetry with a Prometheus exporter. Expose `/metrics` on a separate port (not mixed with application traffic).
- **Tracing:** Use W3C TraceContext propagation. One span per inbound request. Pass `ctx` to all downstream calls so spans nest correctly.
- **Health endpoints:** `/healthz` (liveness — process alive, no dep checks) and `/readyz` (readiness — all deps reachable). See §13.2.
- **Structured logs:** Always log through the injected logger's `…Context` methods (`logger.InfoContext(ctx, ...)`) so trace IDs propagate (sloglint `context: scope`). Never the package-level `slog.Info`/`slog.InfoContext` (sloglint `no-global: all`, §7).

---

## 15. Security

- **Validate at system boundaries.** User input, API responses, file contents, and environment variables are untrusted. Validate and sanitize before use. Internal function calls between packages within the same module do not need redundant validation.
- **No secrets in code or config files.** Use environment variables or a secret manager. Never commit `.env` files, credentials, or API keys.
- **TLS for all network communication.** Default to TLS; require explicit opt-out (with justification) for plaintext.
- **`gosec` runs in CI** as part of the golangci-lint configuration (see §8.5). Do not suppress `gosec` findings without a justifying comment.
- **Dependency auditing.** Run `govulncheck` as part of CI. Address findings before release.
- **Error messages do not leak internals.** User-facing errors are actionable (see §4.4). Internal details (stack traces, file paths, SQL queries) go to logs, not to the caller.

### 15.1 Secure HTTP client defaults

Every HTTP client must have explicit timeouts and a TLS floor. The zero-arg constructor below is safe for production use:

```go
func NewSecureClient() *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				MinVersion: tls.VersionTLS13,
			},
			DialContext: (&net.Dialer{
				Timeout:   5 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			TLSHandshakeTimeout:   5 * time.Second,
			ResponseHeaderTimeout: 10 * time.Second,
			IdleConnTimeout:       90 * time.Second,
			MaxIdleConns:          100,
			MaxIdleConnsPerHost:   10,
			MaxConnsPerHost:       25,
			ForceAttemptHTTP2:     true,
		},
	}
}
```

Never use `http.DefaultClient` in production — it has no timeouts.

TLS 1.3 is the floor (tricorder `tlsfloor`). A legacy endpoint that genuinely needs TLS 1.2 gets a visible, justified exception: `//nolint:tricorder // tlsfloor: <endpoint> needs 1.2`.

### 15.2 Secret type pattern

Prevent accidental secret exposure in logs, JSON, and fmt output with a named type:

```go
// Secret holds a sensitive string and redacts it in fmt, slog, JSON and text output.
type Secret string

// String redacts the value for %s and %v.
func (s Secret) String() string { return "****" }

// Format redacts the value for every fmt verb except %p, including %#v, %d
// and %x. fmt handles %p before calling Format and prints the raw value.
func (s Secret) Format(f fmt.State, _ rune) {
	if _, err := io.WriteString(f, "****"); err != nil {
		return // fmt.State offers no way to report a write error
	}
}

// LogValue redacts the value in slog output.
func (s Secret) LogValue() slog.Value { return slog.StringValue("****") }

// MarshalJSON redacts the value in JSON.
func (s Secret) MarshalJSON() ([]byte, error) { return []byte(`"****"`), nil }

// MarshalText redacts the value in text encodings.
func (s Secret) MarshalText() ([]byte, error) { return []byte("****"), nil }

// Expose returns the real value. Call it only where the secret is consumed
// (an API client, a TLS config); the name keeps those call sites grep-able.
func (s Secret) Expose() string { return string(s) }
```

`String` alone is not enough (verified): `%#v` printed `"hunter2"` and `%d` printed `%!d(main.Secret=hunter2)`. `Format` covers every fmt verb except `%p`, and `LogValue` covers slog. Two gaps remain that no method on `Secret` can close. **`%p` bypasses `Format`:** fmt handles the verb before calling any method and prints `%!p(main.Secret=hunter2)` (verified), and `go vet` stays silent because `Secret` implements `fmt.Formatter`, so never format a `Secret` with `%p`. **fmt cannot call methods on unexported struct fields**, so a struct holding a `Secret` in an unexported field leaks it through `%v`, `%+v`, `%#v` and slog. Such a struct must implement `Format` and `LogValue` itself (planned tricorder rule `secretfield`, which should also flag `%p` on a `Secret`).

Use `Expose()` only when passing the value to an API client or TLS config. The name is intentional — it is grep-able in code review.

### 15.3 Fail-fast secret validation

Validate all required secrets at startup. Report all missing secrets in one error so operators fix everything in one deploy cycle:

```go
func validateSecrets(dbURL, apiKey Secret) error {
	var missing []error
	if dbURL.Expose() == "" {
		missing = append(missing, errors.New("DATABASE_URL is required"))
	}
	if apiKey.Expose() == "" {
		missing = append(missing, errors.New("API_KEY is required"))
	}
	return errors.Join(missing...)
}
```

---

## 16. Open Questions / Inconsistencies to Resolve

These are real inconsistencies that may exist across projects. The standards above pick a direction, but existing code may not yet match.

- **Logging framework**: resolved — §7 as written (adopt slog incrementally; zap only with a benchmark).
- **Dependency injection style**: resolved — manual constructors plus functional options (§5.1). DI containers (`go.uber.org/dig`, `go.uber.org/fx`) are banned by depguard: they are reflection-driven (§5.4) and defer misconfiguration past startup.
- **CLI flag inheritance**: resolved — per-command flags; persistent only for `--json`, `--verbose`, `--config`, `--log-format` (§6).
- **Module paths**: standardize on a single convention; eliminate local `replace` directives.
- **JSON output coverage**: audit all CLIs for `--json` support completeness.

---

## 17. Changelog

| Date | Change | Author |
|---|---|---|
| 2026-05-11 | Initial draft | — |
| 2026-05-11 | Review: split string/iota enums (§4.2-4.3), add zap carve-out (§7), add test doubles and linting (§8.4-8.5), expand deps table (§10), add interfaces (§12), concurrency (§13), security (§14), clarify constructor error returns (§5.3), add README prerequisites (§11.1) | — |
| 2026-09-27 | go-tricorder alignment: taskfile contract replaces Makefile; linting via golangci-lint + go-tricorder; zero-value enum rule; `%v` boundary exception; panics and recover (§4.5); no `init()`; Cobra output and exit codes (§6.3); Example funcs in `_test` packages; race tests need cgo; Viper file + env pattern; examples inside the main module; §13.1/§13.2/Appendix B code made lint-clean; Secret redaction fixed; §16 closed | go-tricorder design D11–D40 |

---
---

# Appendices — Reference Implementations

These appendices contain generic reference implementations for the patterns described throughout the standards. They demonstrate the conventions in a self-contained way.

---

## Appendix A: Iota Enum Reference

**Referenced by:** §4.2 (iota enums), §3 (package namespacing)

This shows the core types for a resource management library: interfaces, iota enums with Stringer, and value types.

```go
package core

import "context"

// Resource is the base interface for all managed resources.
type Resource interface {
    // Type returns the resource type identifier (e.g., "compute_instance").
    Type() string
    // Name returns the unique name of this resource within its type.
    Name() string
}

// ResourceWithFields exposes displayable fields for plan output.
type ResourceWithFields interface {
    Resource
    // Fields returns field name -> value pairs for display.
    // Sensitive fields should be redacted (e.g., "****").
    Fields() map[string]any
}

// Reconciler defines the CRUD lifecycle for a managed resource.
type Reconciler interface {
    Create(ctx context.Context) (id string, err error)
    Read(ctx context.Context, id string) (any, error)
    Update(ctx context.Context, id string) (string, error)
    Delete(ctx context.Context, id string) error
}

// ReconcilerWithValidate adds static validation before operations.
type ReconcilerWithValidate interface {
    Reconciler
    Validate(ctx context.Context) error
}

// LifecycleStatus represents the current lifecycle state of a resource.
type LifecycleStatus int

const (
    // StatusUnknown is the zero value: an unset status is never mistaken for a real one (§4.2).
    StatusUnknown LifecycleStatus = iota
    // Active indicates the resource is actively managed.
    Active
    // Destroying indicates the resource is scheduled for deletion.
    Destroying
    // Abandoned indicates the resource is unmanaged but not deleted.
    Abandoned
    // Tainted indicates the resource should be recreated.
    Tainted
)

// String returns the string representation of a LifecycleStatus.
func (s LifecycleStatus) String() string {
    switch s {
    case StatusUnknown:
        return "unknown"
    case Active:
        return "active"
    case Destroying:
        return "destroying"
    case Abandoned:
        return "abandoned"
    case Tainted:
        return "tainted"
    default:
        return "unknown"
    }
}

// Mutability describes how a field can be changed after creation.
type Mutability int

const (
    // Mutable fields can be updated in-place.
    Mutable Mutability = iota
    // Immutable fields require resource replacement to change.
    Immutable
    // Computed fields are set by the provider, not the user.
    Computed
)

// String returns the string representation of a Mutability.
func (m Mutability) String() string {
    switch m {
    case Mutable:
        return "mutable"
    case Immutable:
        return "immutable"
    case Computed:
        return "computed"
    default:
        return "unknown"
    }
}

// ResourceRef is a reference to a resource by type and name.
type ResourceRef struct {
    Type string
    Name string
}

// String returns "type.name" for display.
func (r ResourceRef) String() string {
    return r.Type + "." + r.Name
}

// Edge represents a dependency between two resources.
type Edge struct {
    From ResourceRef
    To   ResourceRef
}

// Inventory tracks managed resources and their provider-assigned IDs.
type Inventory struct {
    Resources map[ResourceRef]InventoryEntry
}

// InventoryEntry represents a single resource in the inventory.
type InventoryEntry struct {
    ID     string
    Status LifecycleStatus
}

// NewInventory creates a new empty Inventory.
func NewInventory() *Inventory {
    return &Inventory{
        Resources: make(map[ResourceRef]InventoryEntry),
    }
}
```

---

## Appendix B: Structured Errors

**Referenced by:** §4.4 (errors)

This shows a family of typed errors: operation errors with `Unwrap()` for chaining, lifecycle errors, and structured validation errors suitable for JSON marshaling.

```go
package core

import (
	"fmt"
	"strings"
)

// OperationError represents a failure during a resource operation.
type OperationError struct {
	Resource  ResourceRef
	Operation string // "create", "read", "update", "delete"
	Cause     error
}

// Error describes the failed operation and its cause.
func (e *OperationError) Error() string {
	return fmt.Sprintf("%s failed for %s: %v", e.Operation, e.Resource, e.Cause)
}

// Unwrap returns the underlying cause for errors.Is and errors.As.
func (e *OperationError) Unwrap() error { return e.Cause }

// LifecycleError represents an invalid state transition.
type LifecycleError struct {
	Resource      ResourceRef
	CurrentStatus LifecycleStatus
	TargetStatus  LifecycleStatus
	Reason        string
}

// Error describes the rejected transition.
func (e *LifecycleError) Error() string {
	return fmt.Sprintf("lifecycle error for %s: cannot transition from %s to %s: %s",
		e.Resource, e.CurrentStatus, e.TargetStatus, e.Reason)
}

// ValidationError collects multiple validation issues.
type ValidationError struct {
	Issues []ValidationIssue
}

// ValidationIssue describes a single validation problem.
type ValidationIssue struct {
	Resource *ResourceRef
	Type     ValidationIssueType
	Message  string
}

// ValidationIssueType categorizes validation issues.
type ValidationIssueType int

const (
	// CyclicDependency means resources depend on each other in a cycle.
	CyclicDependency ValidationIssueType = iota
	// MissingDependency means a referenced resource does not exist.
	MissingDependency
	// DuplicateResource means two resources share a type and name.
	DuplicateResource
	// InvalidReference means a reference cannot be resolved.
	InvalidReference
	// InvalidConfiguration means a resource's configuration is invalid.
	InvalidConfiguration
)

// String returns a string representation of the issue type.
func (t ValidationIssueType) String() string {
	switch t {
	case CyclicDependency:
		return "cyclic_dependency"
	case MissingDependency:
		return "missing_dependency"
	case DuplicateResource:
		return "duplicate_resource"
	case InvalidReference:
		return "invalid_reference"
	case InvalidConfiguration:
		return "invalid_configuration"
	default:
		return "unknown"
	}
}

// Error lists every issue, one per line when there is more than one.
func (e *ValidationError) Error() string {
	if len(e.Issues) == 0 {
		return "validation error: no issues specified"
	}
	if len(e.Issues) == 1 {
		issue := e.Issues[0]
		if issue.Resource != nil {
			return fmt.Sprintf("validation error for %s: [%s] %s",
				issue.Resource, issue.Type, issue.Message)
		}
		return fmt.Sprintf("validation error: [%s] %s", issue.Type, issue.Message)
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "validation error: %d issues found:\n", len(e.Issues))
	for i, issue := range e.Issues {
		if issue.Resource != nil {
			fmt.Fprintf(&sb, "  %d. %s: [%s] %s", i+1, issue.Resource, issue.Type, issue.Message)
		} else {
			fmt.Fprintf(&sb, "  %d. [%s] %s", i+1, issue.Type, issue.Message)
		}
		if i < len(e.Issues)-1 {
			sb.WriteString("\n")
		}
	}
	return sb.String()
}
```

---

## Appendix C: Functional Options

**Referenced by:** §5.1 (functional options)

This shows a scheduler with functional options: sane defaults, `With*` option functions, and a zero-arg constructor that produces a working instance.

```go
package core

// ReconcilerFactory creates a reconciler for a given resource.
type ReconcilerFactory func(ref ResourceRef, resource Resource) (Reconciler, bool)

// Scheduler coordinates resource operations with dependency ordering.
type Scheduler struct {
    inventory *Inventory
    factory   ReconcilerFactory
}

// SchedulerOption configures a Scheduler.
type SchedulerOption func(*Scheduler)

// WithInventory sets the inventory for the scheduler.
func WithInventory(inv *Inventory) SchedulerOption {
    return func(s *Scheduler) {
        s.inventory = inv
    }
}

// WithReconcilerFactory sets a custom reconciler factory.
func WithReconcilerFactory(factory ReconcilerFactory) SchedulerOption {
    return func(s *Scheduler) {
        s.factory = factory
    }
}

// NewScheduler creates a new Scheduler with the given options.
// The zero-arg call produces a working instance with sane defaults.
func NewScheduler(opts ...SchedulerOption) *Scheduler {
    s := &Scheduler{
        inventory: NewInventory(),
    }
    for _, opt := range opts {
        opt(s)
    }
    return s
}

// Inventory returns the scheduler's inventory.
func (s *Scheduler) Inventory() *Inventory {
    return s.inventory
}
```

---

## Appendix D: Fluent Builder

**Referenced by:** §5.2 (fluent builder)

This shows a deployment builder: `New*` returns the builder, method calls configure it, and `Build()` finalizes.

```go
package workload

// Deployment represents a container deployment specification.
type Deployment struct {
    name     string
    image    string
    replicas int
    ports    map[string]int
}

// DeploymentBuilder constructs a Deployment via a fluent API.
type DeploymentBuilder struct {
    d Deployment
}

// NewDeployment starts building a deployment with the given name.
func NewDeployment(name string) *DeploymentBuilder {
    return &DeploymentBuilder{
        d: Deployment{
            name:     name,
            replicas: 1,
            ports:    make(map[string]int),
        },
    }
}

// Image sets the container image.
func (b *DeploymentBuilder) Image(image string) *DeploymentBuilder {
    b.d.image = image
    return b
}

// Replicas sets the desired replica count.
func (b *DeploymentBuilder) Replicas(n int) *DeploymentBuilder {
    b.d.replicas = n
    return b
}

// Port adds a named port mapping.
func (b *DeploymentBuilder) Port(name string, port int) *DeploymentBuilder {
    b.d.ports[name] = port
    return b
}

// Build returns the constructed Deployment. The builder should not be reused.
func (b *DeploymentBuilder) Build() Deployment {
    return b.d
}
```

---

## Appendix E: Composable Builder

**Referenced by:** §5.3 (composable builders)

The composable builder pattern addresses configs with tree-shaped structure: a parent config that composes independently-configured sub-structures. The key properties are progressive disclosure (simplest config first, features opt-in) and additive modification (new features = new lines, not changed lines).

### Minimal config — two lines, working VPC

```go
nonroute := network.NonroutableGroup(routes.NAT).InAZs("a", "b")
public := network.PublicGroup("100.64.0.0/20").InAZs("a", "b")

_, err := network.NewConfig("my-vpc").
    InEnvironment("dev").
    InRegion(regions.USWest2).
    WithNonroutable(nonroute).
    WithPublic(public).
    Build(stack)
```

`NonroutableGroup` encodes the domain constraint (always `10.255.0.0/16`). `PublicGroup` encodes its constraint (always IGW routing). The user decides only what matters: route mode and AZs.

### Adding features incrementally

Start from the minimal config. Each feature is one more line — nothing moves, nothing breaks:

```go
// Sub-builders: each concern is independently configured
private := network.Group("10.188.42.0/26", routes.None).
    InAZs("a", "b").
    Tag("NetworkGroup", "private").
    Tag("private", "true")

nonroute := network.NonroutableGroup(routes.None).
    InAZCount(4).
    Tag("NetworkGroup", "nonroute")

// Parent builder: composes sub-builders, each feature is one line
_, err := network.NewConfig("my-vpc").
    InEnvironment("production").
    InRegion(regions.USWest2).
    WithPrivate(private).
    WithNonroutable(nonroute).
    WithPrivateNAT("10.0.0.0/8").
    WithGatewayEndpoints("nonroute", endpoints.S3).
    MergeTags(map[string]string{"Team": "platform"}).
    Build(stack)
```

### Sub-builders for repeated structures

When the parent has multiple instances of the same kind (node groups, pipeline stages), each instance gets its own sub-builder. The parent doesn't know or care about the sub-builder's internals:

```go
system := eks.NodeGroup("system").
    InstanceType("m6i.large").
    InAZCount(2).
    MinSize(2).MaxSize(4).
    Tag("workload", "system")

app := eks.NodeGroup("app").
    InstanceType("m6i.xlarge").
    InAZCount(4).
    MinSize(4).MaxSize(20).
    Tag("workload", "application")

_, err := eks.NewCluster("my-cluster").
    InRegion(regions.USWest2).
    WithVPC(vpcOut).
    WithNodeGroup(system).
    WithNodeGroup(app).
    WithAddon(eks.CoreDNS).
    WithAddon(eks.VPCCni).
    Build(stack)
```

Adding a third node group is one variable definition + one `WithNodeGroup()` line. No existing lines change.

### Pattern summary

| Concern | How it's handled |
|---------|-----------------|
| Required values | Constructor parameters: `Group(cidr, mode)`, `NewCluster(name)` |
| Domain constraints | Specialized constructors: `NonroutableGroup()` always sets the CIDR, `PublicGroup()` always sets IGW |
| Optional per-node config | Fluent methods on sub-builder: `.InAZs()`, `.Tag()`, `.MinSize()` |
| Composition | Parent `With*`/`Add*` methods accept finished sub-builders |
| Cross-cutting config | Parent methods after composition: `.MergeTags()`, `.WithPrivateNAT()` |
| Finalization | `.Build(stack)` validates and produces the result |

---

## Appendix F: Table-Driven Tests

**Referenced by:** §8.1 (testing conventions)

This shows the table-driven test pattern for a `MergeConfigs` function: test cases as a slice of structs, iterated with `t.Run` for clear subtests.

```go
package config

import (
    "testing"
)

func TestMergeConfigs(t *testing.T) {
    tests := []struct {
        name     string
        base     map[string]string
        override map[string]string
        want     map[string]string
    }{
        {
            name:     "empty base and override",
            base:     nil,
            override: nil,
            want:     map[string]string{},
        },
        {
            name:     "override wins on conflict",
            base:     map[string]string{"key": "base"},
            override: map[string]string{"key": "override"},
            want:     map[string]string{"key": "override"},
        },
        {
            name:     "disjoint keys are merged",
            base:     map[string]string{"a": "1"},
            override: map[string]string{"b": "2"},
            want:     map[string]string{"a": "1", "b": "2"},
        },
        {
            name:     "nil override preserves base",
            base:     map[string]string{"key": "value"},
            override: nil,
            want:     map[string]string{"key": "value"},
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := MergeConfigs(tt.base, tt.override)
            if len(got) != len(tt.want) {
                t.Fatalf("MergeConfigs() returned %d entries, want %d", len(got), len(tt.want))
            }
            for k, want := range tt.want {
                if got[k] != want {
                    t.Errorf("MergeConfigs()[%q] = %q, want %q", k, got[k], want)
                }
            }
        })
    }
}
```

---

## Appendix G: Version Injection Taskfile

**Referenced by:** §9.2 (version injection)

This shows `.taskfiles/go.yml` build and test tasks (github-actions-align contract) with `-ldflags` version injection, `-trimpath`, and the race detector.

```yaml
version: '3'

vars:
  BINARY: infra
  VERSION: {sh: git describe --tags --always --dirty}
  COMMIT: {sh: git rev-parse --short HEAD}
  DATE: {sh: date -u +%Y-%m-%dT%H:%M:%SZ}

tasks:
  build:
    desc: Build the binary into ./bin/
    env:
      CGO_ENABLED: '0'
    cmds:
      - go build -trimpath -ldflags "-X main.version={{.VERSION}} -X main.commit={{.COMMIT}} -X main.date={{.DATE}}" -o bin/{{.BINARY}} ./cmd/{{.BINARY}}

  test:
    desc: Run tests with the race detector (needs cgo on linux, §9.3)
    env:
      CGO_ENABLED: '1'
    cmds:
      - go test ./... -race

  lint:
    desc: golangci-lint with the tricorder plugin (§8.5)
    cmds:
      - bin/custom-gcl run
```

---

## Appendix H: README Template

**Referenced by:** §11.1 (README structure)

This shows the recommended README structure with all seven sections.

```markdown
# projectname

One-sentence description of what this project does and why it exists.

## Quick Start

\`\`\`bash
go install github.com/acme/projectname/cmd/projectname@latest
projectname init --name my-stack
projectname plan
projectname apply
\`\`\`

## Prerequisites

- Go 1.22+
- golangci-lint (for development)
- Docker (for integration tests)

## Examples

See [`examples/`](./examples/) for runnable examples:

- [`examples/basic/`](./examples/basic/) — minimal setup
- [`examples/advanced/`](./examples/advanced/) — multi-resource with dependencies

## Architecture

\`\`\`
cmd/projectname/     CLI entry point
  core/              Types, interfaces, scheduler
  internal/planner/  Plan computation
  internal/executor/ Plan execution with dependency ordering
\`\`\`

## Installation

\`\`\`bash
go install github.com/acme/projectname/cmd/projectname@latest
\`\`\`

Or build from source:

\`\`\`bash
task build
\`\`\`

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md) for development setup and guidelines.
```
````

- [ ] **Step 5: Run the test to see it pass, and prove it catches drift**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
go test -count=1 -run TestSnippets -v .
```

Expected: `--- PASS: TestSnippetsAppearVerbatimInProposedStandards`

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
B=$(mktemp)
cp docs/proposed/go-standards.md "$B"
sed -i '' 's/ReadHeaderTimeout: 5 \* time.Second,/ReadHeaderTimeout: 6 * time.Second,/' docs/proposed/go-standards.md
go test -count=1 -run TestSnippets . ; cp "$B" docs/proposed/go-standards.md
cmp "$B" docs/proposed/go-standards.md && echo restored; rm -f "$B"
```
Expected: the test FAILs naming `docs/proposed/snippets/cmd/server/main.go: its doc:begin/doc:end region is not in any go block`; then `restored`.


- [ ] **Step 6: Commit**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
git add docs_test.go docs/proposed/snippets docs/proposed/go-standards.md
git commit -m "docs(proposed): lint-clean standards snippets and corrected go-standards

Co-Authored-By: Claude <noreply@anthropic.com>"
```
Expected: exit 0, and `git log -1 --format=%s` prints `docs(proposed): lint-clean standards snippets and corrected go-standards`. If `git commit` fails or waits on signing (the user's SSH signing runs through the signing agent), stop and report BLOCKED with the output. Never disable signing and never use `--no-verify`.


---

### Task 16: Proposed 12-factor mapping and the modern-Go snapshot

**Files:**
- Create: `docs/proposed/12-factor-go-mapping.md`, `docs/proposed/modern-go-guidelines.md`, `scripts/mgg-snapshot.sh`

**Interfaces:**
- Consumes: the use-modern-go CLI under `~/.claude/plugins/cache/goland-claude-marketplace/modern-go-guidelines/*/skills/use-modern-go/scripts/run-tool.sh` (read and executed, never modified).
- Produces: `task docs:mgg`.

**TDD:** there is no Go code here. The generator's red/green check is Step 2 (empty block: count `0`) then Step 3 (generated: count ≥ `50`).

- [ ] **Step 1: Create the 12-factor mapping**


Create `docs/proposed/12-factor-go-mapping.md`:

````markdown
# 12-Factor App → Go Mapping

**Companion to:** [The Twelve-Factor App](12-factor-app.md) | [Go Coding Standards](go-standards.md)

This maps each factor to its idiomatic Go implementation using the blessed toolchain from the coding standards.

---

## Mapping Table

| Factor | Principle | Go Implementation | Standards Reference |
|--------|-----------|-------------------|---------------------|
| **I. Codebase** | One codebase tracked in VCS | `go.mod` defines the module; monorepo or single-repo both work | §3 (Modules) |
| **II. Dependencies** | Explicitly declare and isolate | `go.mod` + `go.sum` — deterministic, reproducible, vendorable | §3, §10 (Dependencies) |
| **III. Config** | Store config in the environment | A `viper.New()` instance: `SetEnvPrefix()` + `SetEnvKeyReplacer()` + `AutomaticEnv()`, a `SetDefault()` for **every** key, optional config file, `Unmarshal()` → typed struct. Validate at startup, fail fast. | §10 (Viper), §15.3 |
| **IV. Backing Services** | Treat as attached resources | Define an interface (`type Store interface{...}`), inject via constructor. Connection string from env var (`DATABASE_URL`). | §12 (Interfaces), §5 (Constructors) |
| **V. Build/Release/Run** | Strictly separate stages | Multi-stage Dockerfile: `go build` → scratch/distroless. `-ldflags` version injection. | §9 (Build & Release), Appendix G |
| **VI. Processes** | Execute as stateless processes | No in-process session state. Use Redis/DB for shared state. Go's value semantics help — no hidden mutable globals. | §5.4 (no global singletons) |
| **VII. Port Binding** | Export services via port binding | `net/http` is a self-contained server — no external container needed. Bind port via env var (`PORT`). | §15.1 (HTTP defaults) |
| **VIII. Concurrency** | Scale out via the process model | Goroutines handle internal concurrency; horizontal scaling via K8s replicas handles external. Both coexist. | §13 (Concurrency) |
| **IX. Disposability** | Fast startup, graceful shutdown | `signal.NotifyContext` → mark draining → drain delay → `Server.Shutdown(ctx)` | §13.1, §13.2 |
| **X. Dev/Prod Parity** | Keep environments similar | Same binary in all environments. Devcontainers for local dev. Config differences only via env vars. | §9.3 (CGO_ENABLED=0) |
| **XI. Logs** | Treat as event streams | `slog` → JSON → stdout. No file writes, no log rotation in-process. Collector handles aggregation. | §7 (Logging), §14 (Observability) |
| **XII. Admin Processes** | Run as one-off processes | Compile migrations into the binary as a Cobra subcommand. Run as K8s Job or initContainer. | §6 (CLI Tools) |

---

## Alignment Notes

**Frictionless in Go (language/toolchain handles it naturally):**

- **I. Codebase** — `go.mod` is the single source of truth for module identity.
- **II. Dependencies** — Go modules provide hermetic builds without extra tooling.
- **V. Build/Release/Run** — Static binaries (`CGO_ENABLED=0`) produce a single artifact. No runtime framework to install.
- **VII. Port Binding** — `net/http` is a complete server; no Tomcat/uWSGI/Passenger equivalent needed.
- **XI. Logs** — `slog` writes structured JSON to stdout by default. No log-routing framework required.

**Requires deliberate pattern choices:**

- **III. Config** — Go has no built-in config framework. Use a Viper instance with env-var binding and typed structs, and give every key a `SetDefault` (or `BindEnv`): `AutomaticEnv` + `Unmarshal` silently drops env-only keys Viper does not already know (verified on v1.21.0). Validate all required values at startup (§15.3) — a misconfigured service should never start.
- **IV. Backing Services** — Define interfaces at the consumer site (§12). Accept connection strings from environment. Swap implementations without code changes.
- **IX. Disposability** — Requires explicit signal handling and ordered shutdown (§13.1). Go does not provide this automatically.

**One tension point:**

- **VIII. Concurrency** — The 12-factor model prescribes horizontal process scaling exclusively. Go adds an internal concurrency dimension via goroutines. Both apply: goroutines for in-process parallelism, K8s replicas for horizontal scaling. They are complementary, not contradictory. Use `errgroup` (§13) for bounded internal concurrency; rely on the orchestrator for scaling out.

---

## Quick Reference: Config Pattern

```go
// Typed config struct — env vars override the optional config file.
type Config struct {
    Port        int        `mapstructure:"port"`
    DatabaseURL Secret     `mapstructure:"database_url"`
    APIKey      Secret     `mapstructure:"api_key"`
    LogLevel    slog.Level `mapstructure:"log_level"`
}

func LoadConfig() (*Config, error) {
    v := viper.New() // never the global viper.* functions
    v.SetEnvPrefix("APP")
    v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
    v.AutomaticEnv()

    // Every key needs a default (or BindEnv), or APP_* overrides are silently dropped.
    v.SetDefault("port", 8080)
    v.SetDefault("database_url", "")
    v.SetDefault("api_key", "")
    v.SetDefault("log_level", "info")

    v.SetConfigName("config")
    v.AddConfigPath(".")
    if err := v.ReadInConfig(); err != nil {
        if _, notFound := errors.AsType[viper.ConfigFileNotFoundError](err); !notFound {
            return nil, fmt.Errorf("read config: %w", err)
        }
    }

    var cfg Config
    // slog.Level decodes from "info" only through the TextUnmarshaler hook
    // (mapstructure is github.com/go-viper/mapstructure/v2).
    hook := viper.DecodeHook(mapstructure.ComposeDecodeHookFunc(
        mapstructure.TextUnmarshallerHookFunc(),
        mapstructure.StringToTimeDurationHookFunc(),
        mapstructure.StringToSliceHookFunc(","), // DecodeHook replaces Viper's defaults
    ))
    if err := v.Unmarshal(&cfg, hook); err != nil {
        return nil, fmt.Errorf("decode config: %w", err)
    }
    if err := validateSecrets(cfg.DatabaseURL, cfg.APIKey); err != nil { // go-standards §15.3
        return nil, err
    }
    return &cfg, nil
}
```

## Quick Reference: Disposability Pattern

The reference implementation is go-standards §13.1 (compiled and lint-checked in go-tricorder's
`docs/proposed/snippets/cmd/server`). Its essentials:

- `signal.NotifyContext` for SIGINT/SIGTERM, and `stop()` right after the first signal so a
  second one force-kills a stuck drain.
- An `http.Server` with `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout` and
  `MaxHeaderBytes`, serving an explicit `ServeMux`.
- `ListenAndServe` errors other than `http.ErrServerClosed` reach `run` through a channel; no
  fire-and-forget goroutine.
- The shutdown context is `context.WithTimeout(context.WithoutCancel(ctx), grace)`: the signal
  context is already cancelled, and a timeout derived from it drops in-flight requests.

## Quick Reference: Admin Process Pattern

```go
// cmd/myservice/main.go
func main() {
    root := &cobra.Command{Use: "myservice"}
    root.AddCommand(serveCmd())
    root.AddCommand(migrateCmd()) // same binary, different entry point
    if err := root.Execute(); err != nil {
        os.Exit(1) // Cobra already printed the error
    }
}

// Run as: myservice migrate --direction up
// In K8s: initContainer runs "myservice migrate" before the main container starts.
```
````

- [ ] **Step 2: Create the modern-Go document with an empty generated block, and the generator**


Create `docs/proposed/modern-go-guidelines.md`:

```markdown
# Modern Go Guidelines

The source of truth is the **use-modern-go CLI** (JetBrains `modern-go-guidelines` plugin), which
agents run before editing Go code. This file is a dated snapshot of its guidance for offline
reading, plus the local deltas that go-standards and go-tricorder apply on top. Do not edit the
generated block by hand: run `task docs:mgg` in go-tricorder to refresh it (design D29).

<!-- BEGIN GENERATED -->
<!-- END GENERATED -->

## Local deltas

- **`b.Loop()` (Go 1.24).** Prefer it for benchmark loops. go-tricorder's `benchloop` reports a
  `b.N` loop with **no auto-fix** (design D7). Do not convert a loop that calls `b.StopTimer`,
  `b.StartTimer` or `b.ResetTimer` (golang/go#74967), and keep `b.N` for nanosecond-scale
  benchmarks, where `b.Loop` overhead skews results; suppress those with
  `//nolint:tricorder // benchloop: <why>`.
- **`fmt.Appendf` (Go 1.19).** go-tricorder's `sprintfbytes` reports `[]byte(fmt.Sprintf(...))`
  without an auto-fix: upstream removed that rewrite (golang/go#77581), and the nil semantics
  differ (golang/go#77557). When the bytes go straight to a writer, prefer `fmt.Fprintf(w, ...)`.
  The append form `append(b, fmt.Sprintf(...)...)` is reported suggesting `fmt.Appendf(b, ...)`,
  also without a fix.
- **`time.Tick` (Go 1.23).** Unreferenced tickers are only collected when the main module's
  `go.mod` says `go 1.23` or later.
- **`new(expr)` (Go 1.26).** go-tricorder's `newval` reports `x := <constant>; ... &x` and
  auto-fixes literal cases.
```

Create `scripts/mgg-snapshot.sh`:

```sh
#!/bin/sh
# Regenerate docs/proposed/modern-go-guidelines.md's generated block from the
# use-modern-go CLI (design §9.1, D29). Only the block between the markers changes.
set -eu

OUT="docs/proposed/modern-go-guidelines.md"
GO_VERSION="${GO_VERSION:-1.27}"
CACHE="${HOME}/.claude/plugins/cache/goland-claude-marketplace/modern-go-guidelines"

tool=$(find "${CACHE}" -path '*/skills/use-modern-go/scripts/run-tool.sh' 2>/dev/null | sort -V | tail -1)
[ -n "${tool}" ] || { echo "use-modern-go CLI not found under ${CACHE}" >&2; exit 1; }
plugin_version=$(basename "$(dirname "$(dirname "$(dirname "$(dirname "${tool}")")")")")

block=$(mktemp)
trap 'rm -f "${block}"' EXIT
{
	echo "<!-- BEGIN GENERATED -->"
	echo "Generated $(date -u +%Y-%m-%d) by \`task docs:mgg\` from the use-modern-go CLI"
	echo "(modern-go-guidelines plugin ${plugin_version}), \`list --go-version ${GO_VERSION}\`."
	echo "Run \`explain <id>\` on that CLI for the details and examples of one guideline."
	echo
	echo '```text'
	sh "${tool}" list --go-version "${GO_VERSION}"
	echo '```'
	echo "<!-- END GENERATED -->"
} > "${block}"

[ -f "${OUT}" ] || { echo "${OUT} missing; create it with the markers first" >&2; exit 1; }
awk -v block="${block}" '
	/^<!-- BEGIN GENERATED -->$/ { while ((getline line < block) > 0) print line; skip = 1; next }
	/^<!-- END GENERATED -->$/ { skip = 0; next }
	!skip { print }
' "${OUT}" > "${OUT}.tmp"
mv "${OUT}.tmp" "${OUT}"
echo "regenerated ${OUT} (plugin ${plugin_version}, Go ${GO_VERSION})"
```

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
chmod +x scripts/mgg-snapshot.sh && shellcheck scripts/mgg-snapshot.sh; grep -c '^[a-z_0-9]*: ' docs/proposed/modern-go-guidelines.md || true
```

Expected: shellcheck prints nothing; the count is `0` (the block is empty before generation).

- [ ] **Step 3: Generate the snapshot**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
task docs:mgg && grep -c '^[a-z_0-9]*: ' docs/proposed/modern-go-guidelines.md && grep -c 'json_omitzero:\|testing_b_loop:\|strings_bytes_cut_last:' docs/proposed/modern-go-guidelines.md
```

Expected: `regenerated docs/proposed/modern-go-guidelines.md (plugin 1.1.1, Go 1.27)`; the first count is at least `50` (54 on 2026-09-27); the second count is `3`. If the printed plugin version differs from 1.1.1, keep going and report the version.

- [ ] **Step 4: Prove regeneration touches only the generated block**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
M=$(mktemp)
cp docs/proposed/modern-go-guidelines.md "$M"
task docs:mgg
diff "$M" docs/proposed/modern-go-guidelines.md; echo "diff=$?"; rm -f "$M"
grep -c '^## Local deltas' docs/proposed/modern-go-guidelines.md
```
Expected: `diff=0` on the same UTC day (only the dated header line can change across midnight); then `1`.


- [ ] **Step 5: Commit**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
git add docs/proposed/12-factor-go-mapping.md docs/proposed/modern-go-guidelines.md scripts/mgg-snapshot.sh
git commit -m "docs(proposed): 12-factor mapping and generated modern-Go snapshot

Co-Authored-By: Claude <noreply@anthropic.com>"
```
Expected: exit 0, and `git log -1 --format=%s` prints `docs(proposed): 12-factor mapping and generated modern-Go snapshot`. If `git commit` fails or waits on signing (the user's SSH signing runs through the signing agent), stop and report BLOCKED with the output. Never disable signing and never use `--no-verify`.


---

### Task 17: Rule catalogue, README and the full CI gate

**Files:**
- Create: `RULES.md`, `README.md`

**Interfaces:**
- Consumes: everything above. The analyzers' `URL` fields point at `RULES.md#tr-<rule>`; the `TR-` rows carry those anchors.
- Produces: the Phase 1 deliverable with `task ci` green.

**TDD:** `RULES.md` and `README.md` have no executable behavior; their checks are the Step 1 counts, the Step 3 marker count, and the Step 4 `task ci`.

- [ ] **Step 1: Create the rule catalogue**


Create `RULES.md`:

```markdown
# go-tricorder rules

The codified standard: every rule go-tricorder's lint setup knows about, where it comes from, what
enforces it, and its status. Generated on 2026-09-27 from the verified research in
`docs/research/` and the decisions in `docs/designs/2026-09-27-go-tricorder-design.md` (D1–D41).
Update a row in the same commit as the analyzer or config change that moves it (roadmap,
Maintenance).

**Status values:** `ENFORCED` · `PARTIAL` (what is missing is noted) · `GAP` (no enforcement yet;
the phase column says when) · `NOT-STATIC` (not checkable by go/analysis; standards text, CI, or
the repo-structure checker) · `DECLINED` (deliberately not enforced; decision cited) ·
`UNMAPPED` (upstream rule not yet proven against the baseline; Phase 2).

**ID prefixes:** `TR-` go-tricorder analyzers · `GS-` go-standards and modern-Go rows
(`coverage.md` order) · `SR-` samber-review additions (`samber-review.md` §3 `#`) · `EG-` Effective
Go practices (`effective-go-audit.md` §5 IDs) · `UP-` upstream style-guide rules
(`upstream-rules.md` order) · `C` upstream conflicts.

Suppress a tricorder rule only with `//nolint:tricorder // <rule>: <why>`; `//nolint:<rule>` does
not work. A repo can switch a rule off with `disable: [<rule>]` in the plugin settings.

## go-tricorder analyzers

| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-benchloop"></a>TR-benchloop | Suggest `for b.Loop()` over a `b.N` loop (no auto-fix) | modern-go-guidelines Go 1.24; D7; design §6.9 | tricorder `benchloop` | ENFORCED | P1 |
| <a id="tr-chandir"></a>TR-chandir | Bidirectional channel parameter used in one direction → `chan<-` / `<-chan` | go-standards §13; Google best practices #channel-direction; design §6.3 | tricorder `chandir` | ENFORCED | P1 |
| <a id="tr-cobrarune"></a>TR-cobrarune | `cobra.Command` sets `Run` instead of `RunE` | go-standards §6; design §6.1 | tricorder `cobrarune` | ENFORCED | P1 |
| <a id="tr-ctxname"></a>TR-ctxname | `context.Context` parameter not named `ctx` | go-standards §13; design §6.2 | tricorder `ctxname` | ENFORCED | P1 |
| <a id="tr-enumstringer"></a>TR-enumstringer | Sequential iota enum type without `String()` | go-standards §4.2; D21, D30; design §6.6 | tricorder `enumstringer` | ENFORCED | P1 |
| <a id="tr-httptimeout"></a>TR-httptimeout | `http.Client` literal without `Timeout` | go-standards §15.1; design §6.4 | tricorder `httptimeout` | ENFORCED | P1 |
| <a id="tr-newval"></a>TR-newval | `x := <constant>; … &x` → `new(<constant>)` (auto-fix for literals) | modern-go-guidelines Go 1.26; design §6.7 | tricorder `newval` | ENFORCED | P1 |
| <a id="tr-nogoinctor"></a>TR-nogoinctor | Goroutine started in a `New*` function or `Build` method | go-standards §13, §5.2; design §6.8 | tricorder `nogoinctor` | ENFORCED | P1 |
| <a id="tr-sprintfbytes"></a>TR-sprintfbytes | `[]byte(fmt.Sprintf(…))` / `append(b, fmt.Sprintf(…)...)` → `fmt.Append*` (no auto-fix, D7) | modern-go-guidelines Go 1.19; D7, D34; design §6.10 | tricorder `sprintfbytes` | ENFORCED | P1 |
| <a id="tr-tlsfloor"></a>TR-tlsfloor | `tls.Config` `MinVersion` missing or below TLS 1.3 | go-standards §15.1; D22; design §6.5 | tricorder `tlsfloor` | ENFORCED | P1 |

## go-standards and modern-Go rules

| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| GS-1 | No local `replace` | go-standards §3 | gomoddirectives `replace-local:false` | ENFORCED | P1 (baseline) |
| GS-2 | Package names: no underscores | go-standards §3 | staticcheck ST1003 | ENFORCED | P1 (baseline) |
| GS-3 | Package name carries the prefix (no stutter) | go-standards §3 | revive `exported` | ENFORCED | P1 (baseline) |
| GS-4 | Named types instead of `string` params | go-standards §4.1 | — | GAP | unscheduled |
| GS-5 | iota enum implements Stringer | go-standards §4.2 | tricorder `enumstringer` | ENFORCED | P1 |
| GS-6 | iota enum marshals to its string form in JSON | go-standards §4.2 | — (musttag only checks tags) | GAP | P3 |
| GS-7 | Grouped const block, type on first entry | go-standards §4.2/4.3 | iotamixing; staticcheck SA9004 | PARTIAL | unscheduled |
| GS-8 | String enum: Stringer, and no custom Marshal/UnmarshalJSON | go-standards §4.3 | — (Stringer part removed by D21) | GAP | P3 |
| GS-9 | Enum switches are exhaustive (supports §1) | go-standards §4 | exhaustive | ENFORCED | P1 (baseline) |
| GS-10 | Wrap errors with `%w` | go-standards §4.4 | errorlint `errorf` | ENFORCED | P1 (baseline) |
| GS-11 | No `==` or type assertions on errors | go-standards §4.4 | errorlint `comparison`/`asserts` | ENFORCED | P1 (baseline) |
| GS-12 | Sentinels named `ErrFoo`; error types named `XxxError` | go-standards §4.4 | errname, revive `error-naming`, ST1012 | ENFORCED | P1 (baseline) |
| GS-13 | Actionable error messages | go-standards §4.4 | revive `error-strings`/ST1005 (format only) | PARTIAL | unscheduled |
| GS-14 | Options named `WithFoo`, never `SetFoo` | go-standards §5.1 | — | GAP | P3 |
| GS-15 | Options take values, not pointers | go-standards §5.1 | — | GAP | P3 |
| GS-16 | Builder chains ≤ ~6 calls | go-standards §5.2 | — | GAP | unscheduled |
| GS-17 | No reflection-driven config | go-standards §5.4 | depguard bans `reflect` outside tests and `cmd/` | PARTIAL | unscheduled |
| GS-18 | No global singletons | go-standards §5.4 | gochecknoglobals, gochecknoinits | ENFORCED | P1 (baseline) |
| GS-19 | `newXxxCmd()`, no global `var cmd` | go-standards §6 | gochecknoglobals (lost if `cmd/` is excluded) | PARTIAL | P3 |
| GS-20 | `Flags()` rather than `PersistentFlags()` | go-standards §6 | forbidigo `^cobra\.Command\.PersistentFlags$` | PARTIAL | P3 |
| GS-21 | Kebab-case long flags, 1-char short flags | go-standards §6 | — | GAP | P3 |
| GS-22 | `RunE`, never `Run` | go-standards §6 | tricorder `cobrarune` | ENFORCED | P1 |
| GS-23 | Cobra `Short`/`Long`/`Example` format | go-standards §6.2 | — | GAP | P3 |
| GS-24 | `--json` mode, 2-space indent, `message` field | go-standards §6.1 | — | NOT-STATIC | — |
| GS-25 | No logrus/zerolog/echo/gin/mattn-sqlite/yaml.v*/gomock | go-standards §7, 9.3, 10 | depguard deny list | ENFORCED | P1 (baseline) |
| GS-26 | No package-level loggers | go-standards §7 | sloglint `no-global:all`, gochecknoglobals | ENFORCED | P1 (baseline) |
| GS-27 | Library code doesn't log at Info or above | go-standards §7 | forbidigo `^slog\.(Info\\|Warn\\|Error)(Context)?$` and `^slog\.Logger\.…`, with `cmd/` excluded | PARTIAL | P3 |
| GS-28 | `*_integration_test.go` has `//go:build integration` | go-standards §8.1 | — | GAP | P3 |
| GS-29 | `t.TempDir`; never write to the repo from tests | go-standards §8.1 | usetesting (MkdirTemp, CreateTemp, Chdir) | PARTIAL | unscheduled |
| GS-30 | Test file next to code, same package | go-standards §8.1 | — | GAP | unscheduled |
| GS-31 | Don't mix testify and stdlib asserts in one file | go-standards §8.2 | — (testifylint only checks testify usage) | GAP | P3 |
| GS-32 | Fakes over mock libraries; one mock library | go-standards §8.4 | depguard | PARTIAL | unscheduled |
| GS-33 | `//nolint` must name a linter and explain why | go-standards §8.5, 15 | nolintlint `require-explanation`/`require-specific` | ENFORCED | P1 (baseline) |
| GS-34 | goleak in packages that start goroutines | go-standards §8.6 | — | GAP | P3 |
| GS-35 | `version`/`commit`/`date` vars in main | go-standards §9.2 | — | GAP | P3 |
| GS-36 | No cgo (`import "C"`) | go-standards §9.3 | repo-structure checker (`go list -f '{{.CgoFiles}}'`) | NOT-STATIC | repo checker |
| GS-37 | Every exported symbol has a doc comment | go-standards §11.2 | revive `exported`, godoclint `require-doc` | ENFORCED | P1 (baseline) |
| GS-38 | Doc comment starts with the name | go-standards §11.2 | revive, ST1020/ST1021, godoclint `start-with-name` | ENFORCED | P1 (baseline) |
| GS-39 | Package doc exists (in `doc.go`) | go-standards §11.2 | godoclint `require-pkg-doc`, revive `package-comments`; nothing checks the `doc.go` file name | PARTIAL | unscheduled |
| GS-40 | Interfaces defined where they're used | go-standards §12 | iface `unused`/`opaque` | PARTIAL | unscheduled |
| GS-41 | ≤ 5 methods per interface | go-standards §12 | interfacebloat `max:5` | ENFORCED | P1 (baseline) |
| GS-42 | Accept interfaces, return structs | go-standards §12 | ireturn | ENFORCED | P1 (baseline) |
| GS-43 | No exported interface with a single implementation in the module | go-standards §12 | iface `opaque` (one package only) | PARTIAL | P6 |
| GS-44 | ctx is the first parameter | go-standards §13 | revive `context-as-argument` | ENFORCED | P1 (baseline) |
| GS-45 | ctx parameter is named `ctx` | go-standards §13 | tricorder `ctxname` | ENFORCED | P1 |
| GS-46 | No context stored in a struct | go-standards §13 | containedctx | ENFORCED | P1 (baseline) |
| GS-47 | Pass ctx down; respect cancellation | go-standards §13 | contextcheck, noctx, fatcontext (`ctx.Err()` in loops is not checked) | PARTIAL | unscheduled |
| GS-48 | `context.Value` not used for parameters | go-standards §13 | revive `context-keys-type`/SA1029 (key type only) | PARTIAL | unscheduled |
| GS-49 | Every goroutine can be shut down | go-standards §13 | goleak at runtime (§8.6) | GAP | P3 |
| GS-50 | Channel direction in signatures | go-standards §13 | tricorder `chandir` | ENFORCED | P1 |
| GS-51 | No goroutines in `New*` constructors | go-standards §13 | tricorder `nogoinctor` | ENFORCED | P1 |
| GS-52 | Server timeouts / graceful shutdown | go-standards §13.1 | gosec G112/G114; `srvtimeout` planned | PARTIAL | P3 |
| GS-53 | `slog.*Context` wherever ctx is in scope | go-standards §14.2 | sloglint `context: scope` | ENFORCED | P1 (baseline) |
| GS-54 | No hard-coded secrets | go-standards §15 | gosec G101 | PARTIAL | unscheduled |
| GS-55 | TLS for all network traffic | go-standards §15 | gosec G402, revive `unsecure-url-scheme` | PARTIAL | unscheduled |
| GS-56 | TLS 1.3 minimum | go-standards §15.1 | tricorder `tlsfloor` | ENFORCED | P1 |
| GS-57 | Never use `http.DefaultClient` / `http.Get` | go-standards §15.1 | forbidigo, noctx | ENFORCED | P1 (baseline) |
| GS-58 | `http.Client` sets a Timeout | go-standards §15.1 | tricorder `httptimeout` | ENFORCED | P1 |
| GS-59 | `time.Since` / `time.Until` | modern-go-guidelines Go 1.0/1.8 | staticcheck S1012/S1024 | ENFORCED | P1 (baseline) |
| GS-60 | `errors.Is` | modern-go-guidelines Go 1.13 | errorlint | ENFORCED | P1 (baseline) |
| GS-61 | `any` | modern-go-guidelines Go 1.18 | modernize `any`, revive `use-any` | ENFORCED | P1 (baseline) |
| GS-62 | `strings.Cut` / `bytes.Cut` | modern-go-guidelines Go 1.18 | stringscut | ENFORCED | P1 (baseline) |
| GS-63 | `fmt.Appendf` | modern-go-guidelines Go 1.19 | tricorder `sprintfbytes` | ENFORCED | P1 |
| GS-64 | `atomic.Int32` etc. | modern-go-guidelines Go 1.19 | atomictypes | ENFORCED | P1 (baseline) |
| GS-65 | `slices.Clone` / `bytes.Clone` | modern-go-guidelines Go 1.20/1.21 | — (upstream fix not nil-preserving) | GAP | P4 (candidate) |
| GS-66 | `CutPrefix` | modern-go-guidelines Go 1.20 | stringscutprefix | ENFORCED | P1 (baseline) |
| GS-67 | `min` / `max` | modern-go-guidelines Go 1.21 | minmax | ENFORCED | P1 (baseline) |
| GS-68 | `clear` | modern-go-guidelines Go 1.21 | — | GAP | P4 |
| GS-69 | `slices.Contains` | modern-go-guidelines Go 1.21 | slicescontains | ENFORCED | P1 (baseline) |
| GS-70 | `slices.Index` / `IndexFunc` | modern-go-guidelines Go 1.21 | — | GAP | P4 |
| GS-71 | `slices.Sort` / `SortFunc` | modern-go-guidelines Go 1.21 | slicessort (basic types), revive `use-slices-sort` (custom sorts) | ENFORCED | P1 (baseline) |
| GS-72 | `slices.Max`/`Min` loops, `slices.Reverse` | modern-go-guidelines Go 1.21 | — | GAP | P4 |
| GS-73 | `maps.Copy` / `maps.Clone` | modern-go-guidelines Go 1.21 | mapsloop | ENFORCED | P1 (baseline) |
| GS-74 | `maps.DeleteFunc`, `sync.OnceFunc`/`OnceValue` | modern-go-guidelines Go 1.21 | — | GAP | P4 |
| GS-75 | Range over int | modern-go-guidelines Go 1.22 | rangeint | ENFORCED | P1 (baseline) |
| GS-76 | Loop-variable copy | modern-go-guidelines Go 1.22 | forvar, copyloopvar | ENFORCED | P1 (baseline) |
| GS-77 | `cmp.Or` | modern-go-guidelines Go 1.22 | — | GAP | P4 |
| GS-78 | `reflect.TypeFor` | modern-go-guidelines Go 1.22 | reflecttypefor | ENFORCED | P1 (baseline) |
| GS-79 | `slices.Collect(maps.Keys)` / `slices.Sorted` | modern-go-guidelines Go 1.23 | — | GAP | P4 |
| GS-80 | `time.Tick` allowed | modern-go-guidelines Go 1.23 | SA1015 only fires below Go 1.23 | ENFORCED | P1 (baseline) |
| GS-81 | `t.Context()` | modern-go-guidelines Go 1.24 | testingcontext, usetesting | ENFORCED | P1 (baseline) |
| GS-82 | `omitzero` | modern-go-guidelines Go 1.24 | modernize omitzero (time.Time and struct fields only) | PARTIAL | unscheduled |
| GS-83 | `b.Loop()` | modern-go-guidelines Go 1.24 | tricorder `benchloop` | ENFORCED | P1 |
| GS-84 | `SplitSeq` / `FieldsSeq` | modern-go-guidelines Go 1.24 | stringsseq | ENFORCED | P1 (baseline) |
| GS-85 | `wg.Go` | modern-go-guidelines Go 1.25 | waitgroupgo, revive `use-waitgroup-go` | ENFORCED | P1 (baseline) |
| GS-86 | `new(expr)` | modern-go-guidelines Go 1.26 | tricorder `newval` + modernize `newexpr` | ENFORCED | P1 |
| GS-87 | `errors.AsType` | modern-go-guidelines Go 1.26 | errorsastype | ENFORCED | P1 (baseline) |
| GS-88 | `strings.CutLast` | modern-go-guidelines Go 1.27 | modernize `stringscut` (x/tools v0.50.0 via golangci-lint v2.14.0) | ENFORCED | P1 |

## samber-review additions

| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| SR-1 | Close response bodies and `sql.Rows`/`Stmt`; check `rows.Err()`; never return nil when `err != nil`; flag ineffectual assignments | samber/cc-skills-golang `security SKILL.md:125; database SKILL.md:43,162; lint assets` | `bodyclose`, `sqlclosecheck`, `rowserrcheck`, `nilerr`, `ineffassign` (baseline, design §8) | ENFORCED | P1 (baseline) |
| SR-2 | Formatting is checked at all | samber/cc-skills-golang `lint assets `formatters:`` | formatters `gofmt` + `goimports` (fleet floor, kept in the baseline) | ENFORCED | P1 (baseline) |
| SR-3 | Test helpers call `t.Helper()`; printf wrappers end in `f` | samber/cc-skills-golang `lint assets (`thelper`); naming functions-methods.md:37` | `thelper`, `goprintffuncname` (baseline) | ENFORCED | P1 (baseline) |
| SR-4 | HTTP servers set `ReadHeaderTimeout`, Read, Write, Idle timeouts and `MaxHeaderBytes` | samber/cc-skills-golang `security network.md:97; perf io-networking.md:64` | gosec G112 (read side); `srvtimeout` planned for Write/Idle; go-standards §13.1 snippet sets all timeouts | PARTIAL | P3 (`srvtimeout`) |
| SR-5 | Never return a typed-nil pointer as `error` | samber/cc-skills-golang `safety SKILL.md:12; common-go-bugs.md:67` | — (`typednilerr` planned) | GAP | P5 (`typednilerr`) |
| SR-6 | Cobra handlers write through `cmd.OutOrStdout()`/`ErrOrStderr()`; root sets `SilenceUsage`; exit-code contract 0/1/2 via a typed error decoded once in `main` | samber/cc-skills-golang `cobra SKILL.md:74,130; cli SKILL.md:151` | — (`cobraout` planned); go-standards §6, §6.3 (proposed) | GAP | P3 (`cobraout`) |
| SR-7 | `go test -race` in the `test` task and in CI | samber/cc-skills-golang `testing SKILL.md:36; CI test.yml:45` | `.taskfiles/go.yml` `test` runs `go test ./... -race`; go-standards §9.3 cgo exception (D19) | NOT-STATIC | taskfile `test` (`-race`) |
| SR-8 | Comma-ok type assertions; consistent receiver kinds; tagged marshaled structs; examples have `// Output:` | samber/cc-skills-golang `structs-interfaces SKILL.md:157,225,247; testing examples.md` | `forcetypeassert`, `recvcheck`, `musttag`, `testableexamples` (baseline) | ENFORCED | P1 (baseline) |
| SR-9 | depguard additions | samber/cc-skills-golang `modernize versions.md; DI; libraries.md` | depguard deny list (baseline, design §8) | ENFORCED | P1 (baseline) |
| SR-10 | `append(b, fmt.Sprintf(…)...)` → `fmt.Appendf(b, …)` | samber/cc-skills-golang `modernize versions.md:552` | tricorder `sprintfbytes` (no auto-fix, D7) | ENFORCED | P1 (`sprintfbytes`) |
| SR-11 | Don't reuse a parent-bound `assert.New(t)` inside `t.Run` closures (failures are misattributed; subtest shows PASS) | samber/cc-skills-golang `testing SKILL.md:121` | — (planned P3 test rule) | GAP | P3 |
| SR-12 | Spans are ended and error paths set status; no PII keys in logs; snake_case log keys | samber/cc-skills-golang `observability tracing.md:140; logging.md:196` | `spancheck` `checks: [end, set-status]`; sloglint `forbidden-keys`, `key-naming-case: snake` (baseline) | ENFORCED | P1 (baseline) |
| SR-13 | Config: `viper.New()` decoded into a typed struct in `cmd/`; no global `viper.*`; viper and cobra imported only under `cmd/` | samber/cc-skills-golang `viper SKILL.md:149` | forbidigo global-viper pattern + depguard `cli-config-in-cmd-only` (baseline) | ENFORCED | P1 (baseline) |
| SR-14 | Lint integration-tagged files | samber/cc-skills-golang `derived from gopls settings.md:24` | `run.build-tags: [integration, e2e]` (baseline) | ENFORCED | P1 (baseline) |
| SR-15 | Add to roadmap P5: `logandreturn` (upstream-rules.md:79; not in the P5 list today), `regexpinfunc` (SA6000 only covers loops; gochecknoglobals exempts regexp globals, verified). Extend spec §6.8 `nogoinctor` to builder `Build()` (samber-hot `.WithJanitor().Build()`; §5.2 "Build() only finalizes"). | samber/cc-skills-golang `error-handling ref :14; common-go-bugs.md:802; samber-hot SKILL.md:71` | — (`logandreturn`, `regexpinfunc` planned; `nogoinctor` covers `Build()`) | GAP | P5 |
| SR-16 | Doc-only additions | samber/cc-skills-golang `various` | go-standards text (proposed) | NOT-STATIC | go-standards text |

## Effective Go practices

Source: https://go.dev/doc/effective_go (anchors below). `DECLINED` rows are conflicts resolved in favor of go-standards (D36–D40) or advice outdated by modern Go; see `docs/research/effective-go-audit.md`.

| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| EG-F1 | gofmt everything; don't work around it | Effective Go #formatting | Floor formatters gofmt+goimports ([M] `control.go:55`) | ENFORCED | P1 (baseline) |
| EG-F2 | Align field comments | Effective Go #formatting | gofmt (`gf/a.go` diff) | ENFORCED | P1 (baseline) |
| EG-F3 | Tabs | Effective Go #formatting | gofmt | ENFORCED | P1 (baseline) |
| EG-F4 | No line limit; wrap with an extra tab | Effective Go #formatting | Design §5: lll off (agrees) | NOT-STATIC | — |
| EG-F5 | No parens in control clauses; spacing shows precedence | Effective Go #formatting | gofmt removes `(x > 0)`, keeps `x<<8 + y<<16` | ENFORCED | P1 (baseline) |
| EG-C1 | Line comments are the norm | Effective Go #commentary | — | NOT-STATIC | — |
| EG-C2 | Block comments to disable code | Effective Go #commentary | #9 | DECLINED | — |
| EG-C3 | Doc comments precede top-level declarations | Effective Go #commentary | revive exported, godoclint, §11.2 | ENFORCED | P1 (baseline) |
| EG-N1 | Lowercase single-word package names | Effective Go #package-names | ST1003 (`badpkg_name`, `mixedPkg`) | ENFORCED | P1 (baseline) |
| EG-N2 | Package name = directory | Effective Go #package-names | revive `package-directory-mismatch` (D37) | ENFORCED | P1 (baseline) |
| EG-N3 | Short names; don't pre-worry about collisions | Effective Go #package-names | §3 | NOT-STATIC | — |
| EG-N4 | No dot imports except tests | Effective Go #package-names | ST1001 (exempts tests, `st1001.go:65`) + revive dot-imports (`names.go:5`) | ENFORCED | P1 (baseline) |
| EG-N5 | Use the package name to avoid repetition | Effective Go #package-names | revive stutter (`names.go:36`), §3 | ENFORCED | P1 (baseline) |
| EG-N6 | Sole type's constructor is `New` | Effective Go #package-names | GAP #11 | GAP | P5 |
| EG-N7 | Long names ≠ readable; prefer doc comments | Effective Go #package-names | Could go in go-standards | NOT-STATIC | — |
| EG-N8 | No `Get` prefix | Effective Go #Getters | GAP #1 | GAP | P5 |
| EG-N9 | Setter `SetX` | Effective Go #Getters | Compatible with §5.1 | NOT-STATIC | — |
| EG-N10 | One-method interface named with `-er` | Effective Go #interface-names | Low value | GAP | P5 |
| EG-N11 | Canonical method names and signatures | Effective Go #interface-names | GAP #2 | GAP | P5 |
| EG-N12 | MixedCaps | Effective Go #mixed-caps | revive var-naming, ST1003 (`names.go:41`) | ENFORCED | P1 (baseline) |
| EG-S1 | No semicolons; one statement per line | Effective Go #semicolons | gofmt splits `a := 1; b := 2` | ENFORCED | P1 (baseline) |
| EG-S2 | Brace on the same line | Effective Go #semicolons | Compiler + gofmt | ENFORCED | P1 (baseline) |
| EG-CS1 | Multi-line if bodies | Effective Go #if | gofmt | ENFORCED | P1 (baseline) |
| EG-CS2 | if/switch init statement scopes locals | Effective Go #if | Keep `noinlineerr` off (it bans this) | NOT-STATIC | — |
| EG-CS3 | No else after return | Effective Go #if | revive indent-error-flow (`control.go:9`) | ENFORCED | P1 (baseline) |
| EG-CS4 | …after break/continue/goto | Effective Go #if | revive `superfluous-else` (D37) | ENFORCED | P1 (baseline) |
| EG-CS5 | Guard clauses; success path runs down the page | Effective Go #if | indent-error-flow, partial; revive early-return is available | ENFORCED | P1 (baseline) |
| EG-CS6 | `:=` redeclaration and scope | Effective Go #redeclaration | govet `shadow` deliberately disabled in the baseline | NOT-STATIC | — |
| EG-CS7 | Three for forms; prefer range | Effective Go #for | modernize rangeint (`control.go:67`) | ENFORCED | P1 (baseline) |
| EG-CS8 | Drop unused range variables | Effective Go #for | gofmt simplify (default true, `formatters_settings.go:5`) + S1005 (`control.go:55,58`) | ENFORCED | P1 (baseline) |
| EG-CS9 | range over string yields runes | Effective Go #for | — | NOT-STATIC | — |
| EG-CS10 | Parallel assignment (reverse) | Effective Go #for | slices.Reverse; GAP | DECLINED | — |
| EG-CS11 | if-else chain → switch | Effective Go #switch | gocritic ifElseChain (`control.go:42`) | ENFORCED | P1 (baseline) |
| EG-CS12 | Comma-separated cases, no fallthrough | Effective Go #switch | — | NOT-STATIC | — |
| EG-CS13 | Labeled break out of a loop | Effective Go #switch | SA4011 + S1023 (`control.go:87`) | ENFORCED | P1 (baseline) |
| EG-CS14 | Type switch with binding | Effective Go #type_switch | gocritic typeSwitchVar + S1034 (`control.go:95`) | ENFORCED | P1 (baseline) |
| EG-FN1 | Multiple returns instead of in-band errors or out-pointers | Effective Go #multiple-returns | Belongs in §4.4 | NOT-STATIC | — |
| EG-FN2 | Named results as documentation | Effective Go #named-results | revive `confusing-results` (D37) | ENFORCED | P1 (baseline) |
| EG-FN3 | Naked returns | Effective Go #named-results | `nakedret` (D37) | ENFORCED | P1 (baseline) |
| EG-FN4 | Defer Unlock/Close near acquisition | Effective Go #defer | bodyclose/sqlclosecheck cover HTTP/SQL only; GAP #7 | GAP | P5 |
| EG-FN5 | `defer f.Close()` | Effective Go #defer | #5 | DECLINED | — |
| EG-FN6 | Defer semantics (args evaluated at defer, LIFO) | Effective Go #defer | gocritic deferInLoop flags EG's own loop (`functions.go:97`) | ENFORCED | P1 (baseline) |
| EG-FN7 | `defer un(trace())` idiom | Effective Go #defer | — | NOT-STATIC | — |
| EG-FN8 | Manual read loop | Effective Go #defer | os.ReadFile | DECLINED | — |
| EG-D1 | Make the zero value useful | Effective Go #allocation_new | go-standards §5.4 (proposed): make the zero value useful | NOT-STATIC | — |
| EG-D2 | `new(expr)` | Effective Go #allocation_new | tricorder `newval` + modernize `newexpr` | ENFORCED | P1 |
| EG-D3 | Composite literal over `new` + assignments | Effective Go #composite_literals | GAP #9 | GAP | P5 |
| EG-D4 | Returning the address of a local is fine | Effective Go #composite_literals | — | NOT-STATIC | — |
| EG-D5 | Keyed fields when omitting | Effective Go #composite_literals | vet composites for imported types (D31); local positional allowed | ENFORCED | P1 (baseline) |
| EG-D6 | `new(T)` ≡ `&T{}` | Effective Go #composite_literals | Design §5 not enforced (agrees) | NOT-STATIC | — |
| EG-D7 | Index-keyed array/slice/map literals | Effective Go #composite_literals | — | NOT-STATIC | — |
| EG-D8 | `make` only for slice/map/chan; no `new([]T)` | Effective Go #allocation_make | Only QF1011 fired (`data.go:36`) | GAP | P5 |
| EG-D9 | Omit redundant make capacity | Effective Go #allocation_make | S1019 (`data.go:37`) | ENFORCED | P1 (baseline) |
| EG-D10 | Slices, not pointers to arrays | Effective Go #arrays | — | NOT-STATIC | — |
| EG-D11 | Slice bounds as Read limit | Effective Go #slices | — | NOT-STATIC | — |
| EG-D12 | Use append's result | Effective Go #append | SA4006/ineffassign (`data.go:64`), gocritic appendAssign | ENFORCED | P1 (baseline) |
| EG-D13 | 2-D allocation strategies | Effective Go #two_dimensional_slices | — | NOT-STATIC | — |
| EG-D14 | Comma-ok for map presence | Effective Go #maps | — | NOT-STATIC | — |
| EG-D15 | delete is safe on a missing key | Effective Go #maps | S1033 (`data.go:69`) | ENFORCED | P1 (baseline) |
| EG-D16 | Verbs match argument types | Effective Go #printing | vet printf, SA5009 (`data.go:99`) | ENFORCED | P1 (baseline) |
| EG-D17 | `%v` / `%+v` / `%#v` / `%T` semantics | Effective Go #printing | #2 (Secret leak) | DECLINED | — |
| EG-D18 | `String()` for custom formatting | Effective Go #printing | §4.2; tricorder enumstringer (int enums, D21) | ENFORCED | P1 (baseline) |
| EG-D19 | Value receiver for String | Effective Go #printing | GAP #6 | GAP | P5 |
| EG-D20 | No recursive Sprintf in String | Effective Go #printing | vet printf (`data.go:78`) | ENFORCED | P1 (baseline) |
| EG-D21 | Forward variadics with `v...` | Effective Go #printing | vet printf (`data.go:94`) | ENFORCED | P1 (baseline) |
| EG-D22 | `...interface{}` | Effective Go #printing | → any; modernize/revive enforce | DECLINED | — |
| EG-D23 | Hand-written Min | Effective Go #printing | → min / slices.Min | DECLINED | — |
| EG-D24 | `append(x, y...)` | Effective Go #append | Compiler | NOT-STATIC | — |
| EG-D25 | "append must be built in" (no generics) | Effective Go #append | Generics, 1.18 | DECLINED | — |
| EG-I1 | iota enumerators | Effective Go #constants | §4.2; exhaustive | NOT-STATIC | — |
| EG-I2 | ByteSize `_ = iota` block | Effective Go #constants | #6 | DECLINED | — |
| EG-I3 | String on scalar types | Effective Go #constants | tricorder `enumstringer` | ENFORCED | P1 |
| EG-I4 | Package vars from runtime expressions | Effective Go #variables | #8 | DECLINED | — |
| EG-I5 | init() for setup, log.Fatal, flags | Effective Go #init | #1 | DECLINED | — |
| EG-M1 | Methods on any named type | Effective Go #pointers_vs_values | — | NOT-STATIC | — |
| EG-M2 | Pointer receiver to mutate | Effective Go #pointers_vs_values | SA4005 (`initmeth.go:68`); recvcheck for mixed kinds (`:53`) | ENFORCED | P1 (baseline) |
| EG-M3 | Match standard interface signatures (Write) | Effective Go #pointers_vs_values | vet stdmethods is partial | NOT-STATIC | — |
| EG-IF1 | Small interfaces named after the method | Effective Go #interfaces | interfacebloat max 5 (§12) | ENFORCED | P1 (baseline) |
| EG-IF2 | One type, several interfaces | Effective Go #interfaces | — | NOT-STATIC | — |
| EG-IF3 | Conversion to reach a method set (sort.IntSlice) | Effective Go #conversions | → slices.Sort | DECLINED | — |
| EG-IF4 | Avoid O(N²) string building | Effective Go #conversions | modernize stringsbuilder (`data.go:127`) | ENFORCED | P1 (baseline) |
| EG-IF5 | Mix concrete and interface cases in a type switch | Effective Go #interface_conversions | — | NOT-STATIC | — |
| EG-IF6 | Comma-ok assertions | Effective Go #interface_conversions | forcetypeassert (`ifaces.go:19`) | ENFORCED | P1 (baseline) |
| EG-IF7 | If-else assertion chain → type switch | Effective Go #interface_conversions | gocritic typeAssertChain (`ifaces.go:23`) | ENFORCED | P1 (baseline) |
| EG-IF8 | Return the interface, hide the type | Effective Go #generality | #3 | DECLINED | — |
| EG-IF9 | Compose through interfaces (Block → Stream) | Effective Go #generality | Matches §12 "accept interfaces" | NOT-STATIC | — |
| EG-IF10 | Methods on func/chan/int types (HandlerFunc) | Effective Go #interface_methods | — | NOT-STATIC | — |
| EG-IF11 | Protect shared counters | Effective Go #interface_methods | `-race` at runtime (D19) | NOT-STATIC | — |
| EG-B1 | `_` for irrelevant values | Effective Go #blank_assign | — | NOT-STATIC | — |
| EG-B2 | Never discard errors | Effective Go #blank_assign | errcheck `check-blank` (D38) | ENFORCED | P1 (baseline) |
| EG-B3 | Delete debug placeholders | Effective Go #blank_unused | GAP #8 | GAP | P5 |
| EG-B4 | Blank import for side effects only | Effective Go #blank_import | revive `blank-imports` (D37) | ENFORCED | P1 (baseline) |
| EG-B5 | Runtime `_, ok := v.(I)` check | Effective Go #blank_implements | — | NOT-STATIC | — |
| EG-B6 | Compile-time assertion only when needed | Effective Go #blank_implements | #11 (weak) | DECLINED | — |
| EG-B7 | `os.IsNotExist` | Effective Go #blank_assign | forbidigo `^os\.Is…` (D37) | ENFORCED | P1 (baseline) |
| EG-E1 | Interface embedding | Effective Go #embedding | Appendix A uses it | NOT-STATIC | — |
| EG-E2 | Struct embedding to promote methods | Effective Go #embedding | Allowed, not enforced; go-standards §12 notes promoted methods become public API (D39) | NOT-STATIC | — |
| EG-E3 | Embed `*log.Logger` | Effective Go #embedding | #10 | DECLINED | — |
| EG-E4 | Embedded field name = type name | Effective Go #embedding | — | NOT-STATIC | — |
| EG-E5 | Name-conflict rules | Effective Go #embedding | — | NOT-STATIC | — |
| EG-E6 | Named, not embedded, mutex | Effective Go #allocation_new | gocritic exposedSyncMutex (`ifaces.go:96`) | ENFORCED | P1 (baseline) |
| EG-CC1 | Share by communicating; mutex is OK | Effective Go #sharing | Not a conflict with §13 | NOT-STATIC | — |
| EG-CC2 | Goroutine completion signalling | Effective Go #goroutines | §13 no fire-and-forget; §8.6 goleak | NOT-STATIC | — |
| EG-CC3 | Closures and loop variables | Effective Go #goroutines | modernize forvar; 1.22 | ENFORCED | P1 (baseline) |
| EG-CC4 | Buffered channel as semaphore | Effective Go #channels | §13 errgroup (SetLimit) | NOT-STATIC | — |
| EG-CC5 | Bound goroutine creation | Effective Go #channels | §13 | NOT-STATIC | — |
| EG-CC6 | Worker pool over a channel | Effective Go #channels | tricorder `chandir` (flags `handle(queue chan *Request)`) | ENFORCED | P1 |
| EG-CC6b | `quit chan bool` | Effective Go #channels | GAP #12 | GAP | P5 |
| EG-CC7 | Channels of channels | Effective Go #chan_of_chan | — | NOT-STATIC | — |
| EG-CC8 | GOMAXPROCS(0) | Effective Go #parallel | forbidigo `^runtime\.NumCPU$` (D37) | ENFORCED | P1 (baseline) |
| EG-CC9 | Concurrency ≠ parallelism | Effective Go #parallel | — | NOT-STATIC | — |
| EG-CC10 | Leaky-buffer free list | Effective Go #leaky_buffer | sync.Pool note | NOT-STATIC | — |
| EG-ER1 | Return detailed errors | Effective Go #errors | §4.4 | NOT-STATIC | — |
| EG-ER2 | Custom error types with context | Effective Go #errors | §4.4 / Appendix B; errname enforces naming | NOT-STATIC | — |
| EG-ER3 | Expose wrapped Err (Unwrap) | Effective Go #errors | GAP #3 | GAP | P5 |
| EG-ER4 | Error strings name their origin | Effective Go #errors | §4.4 "actionable"; heuristic only | NOT-STATIC | — |
| EG-ER5 | Inspect errors by assertion | Effective Go #errors | errorlint enforces errors.As/Is | DECLINED | — |
| EG-ER6 | Libraries avoid panic | Effective Go #panic | go-standards §4.5 (proposed, D36); `libpanic` analyzer planned | GAP | P3 |
| EG-ER7 | Panic in init if setup fails | Effective Go #panic | #1 | DECLINED | — |
| EG-ER8 | Recover in server goroutines | Effective Go #recover | #4 | DECLINED | — |
| EG-ER9 | recover only works in a defer | Effective Go #recover | revive `defer` (D37) | ENFORCED | P1 (baseline) |
| EG-ER10 | Internal panic → error; never expose panics | Effective Go #recover | go-standards §4.5 (proposed): internal panic → error, never exposed (D36) | NOT-STATIC | — |
| EG-ER11 | Re-panic via unchecked assertion | Effective Go #recover | #7 | DECLINED | — |
| EG-ER12 | A method named `error` is fine | Effective Go #recover | — | NOT-STATIC | — |
| EG-W1 | `flag` globals in main | Effective Go #web_server | §6 Cobra; gochecknoglobals is excluded under `cmd/` | NOT-STATIC | — |
| EG-W2 | ListenAndServe with no timeouts or graceful stop | Effective Go #web_server | gosec G114 (`main.go:18`); §13.1 | ENFORCED | P1 (baseline) |
| EG-W3 | DefaultServeMux | Effective Go #web_server | forbidigo `^http\.(Handle\\|HandleFunc)$` (D37) | ENFORCED | P1 (baseline) |
| EG-W4 | Ignored `templ.Execute` error | Effective Go #web_server | errcheck (`main.go:26`) | ENFORCED | P1 (baseline) |
| EG-W5 | html/template auto-escaping | Effective Go #web_server | — | NOT-STATIC | — |
| EG-W6 | chart.apis.google.com over http | Effective Go #web_server | 404; scheme not caught | DECLINED | — |
| EG-W7 | `log.Fatal` only in main | Effective Go #web_server | revive deep-exit | ENFORCED | P1 (baseline) |
| EG-W8 | `log` vs slog | Effective Go #web_server | depguard `log$` (D37) | ENFORCED | P1 (baseline) |

## Upstream style-guide rules (Phase 2 maps these)

Sources: Go Code Review Comments, Go Test Comments, Go Doc Comments, Effective Go, the Google Go Style Guide and the Uber Go Style Guide; anchors are in `docs/research/upstream-rules.md`.

| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| UP-1 | Receiver name is short (1–2 letters), abbreviates the type, is never `this`/`self`/`me`, and is never `_` (omit it if unused) | CRC#receiver-names, GD#receiver-names | — (candidate: FuncDecl.Recv ident: denylist, length, `_`) | UNMAPPED | P2 |
| UP-2 | Receiver name is the same across all methods of a type | CRC#receiver-names, GD#receiver-names, DC#func | — (candidate: Group methods by receiver's named type; compare names) | UNMAPPED | P2 |
| UP-3 | MixedCaps, no underscores in identifiers (exempt: Test/Benchmark/Example funcs in `_test.go`; cgo/syscall) | EG#mixed-caps, GG#mixedcaps, GD#underscores, CRC#mixed-caps, U#function-names | — (candidate: Declared idents containing `_`) | UNMAPPED | P2 |
| UP-4 | No ALL_CAPS or `k`-prefixed constant names | CRC#mixed-caps, GG#mixedcaps, GD#constant-names | — (candidate: Const ident regex `^[A-Z0-9_]*_` or `^k[A-Z]`) | UNMAPPED | P2 |
| UP-5 | Initialisms keep one case (URL, ID, HTTP, DB; DDoS, iOS and gRPC per GD's table); generated protobuf code is exempt | CRC#initialisms, GD#initialisms | — (candidate: Split ident into words, match against initialism list) | UNMAPPED | P2 |
| UP-6 | No `Get` prefix on getters (exception: HTTP GET) | EG#Getters, GD#getters, GB#naming-conventions | — (candidate: Func/method `^Get[A-Z]`, 0 params, ≥1 result) | UNMAPPED | P2 |
| UP-7 | One-method interfaces named with `-er` | EG#interface-names | — (candidate: 1-method interface whose name ≠ method+"er") | UNMAPPED | P2 |
| UP-8 | Canonical method names and signatures (`String` not `ToString`; `Read`/`Write`/`Close`/`Flush`/`String` only with canonical signatures) | EG#interface-names | — (candidate: Method-name denylist plus signature compare (vet stdmethods skips these)) | UNMAPPED | P2 |
| UP-9 | Package name is lowercase letters/digits only: no `_`, no mixedCaps (`_test` excepted) | EG#package-names, GD#package-names, U#package-names | — (candidate: ast.File.Name) | UNMAPPED | P2 |
| UP-10 | No uninformative package names: util, utility, common, misc, helper, shared, lib, api, types, interfaces, model, testhelper | CRC#package-names, GD#package-names, GB#util-packages, U#package-names | — (candidate: Denylist) | UNMAPPED | P2 |
| UP-11 | Package name not plural | U#package-names | — (candidate: Trailing-`s` heuristic plus allowlist) | UNMAPPED | P2 |
| UP-12 | Package name equals the last import-path element (and the directory) | EG#package-names, U#import-aliasing | — (candidate: `types.Package.Name()` vs `path.Base` (strip `/vN`)) | UNMAPPED | P2 |
| UP-13 | No stutter with the package name (`chubby.ChubbyFile`, `widget.NewWidget` → `New`) | CRC#package-names, EG#package-names, GD#repetitive-with-package, GB#avoid-repetition | — (candidate: Exported name has package name as prefix) | UNMAPPED | P2 |
| UP-14 | Method name doesn't repeat the receiver type; function name doesn't repeat param/result names | GB#avoid-repetition | — (candidate: Substring match on name vs receiver/param/result types) | UNMAPPED | P2 |
| UP-15 | Variable name doesn't repeat its type (`nameString`, `primaryProject *Project`) | GD#repetitive-with-type | — (candidate: Ident suffix matches type name) | UNMAPPED | P2 |
| UP-16 | Don't shadow predeclared identifiers (`len`, `error`, `new`, `string`, …) | U#avoid-using-built-in-names | — (candidate: Declared name found in `types.Universe`) | UNMAPPED | P2 |
| UP-17 | Local variables don't shadow imported package names (`url`, `path`); package names avoid common variable names | GB#shadowing, GD#package-names | — (candidate: Local name == imported package name in scope) | UNMAPPED | P2 |
| UP-18 | Error variables prefixed `Err`/`err`; error types end in `Error` | U#error-naming | — (candidate: Package-level var of type `error`; types implementing `error`) | UNMAPPED | P2 |
| UP-19 | Functions that stop the program on error are named `Must*`, and are called only at package init or in tests | GD#must-functions | — (candidate: Call-site location of `Must*`; name of funcs that panic on error) | UNMAPPED | P2 |
| UP-20 | Printf-style wrappers have names ending in `f` | U#naming-printf-style-functions | — (candidate: Func with `(format string, args ...any)` that forwards to a `*printf` call) | UNMAPPED | P2 |
| UP-21 | Renamed-import local names follow package-name rules and are the same across files; proto imports use a `pb` suffix; collisions use a `pkg` suffix (`urlpkg`) | GD#import-renaming, GB#protocol-buffer-messages-and-stubs | — (candidate: ImportSpec.Name checks plus per-package alias map) | UNMAPPED | P2 |
| UP-22 | Rename imports only to resolve a collision (or when the package name doesn't match the path) | CRC#imports, GD#import-renaming, U#import-aliasing | — (candidate: Alias present, no collision, alias == pkg name) | UNMAPPED | P2 |
| UP-23 | Import groups separated by blank lines, stdlib first (Uber: 2 groups; Google: std / other / proto / side-effect) | CRC#imports, U#import-group-ordering, GD#import-grouping | — (candidate: Group ImportSpecs by blank lines, classify each group) | UNMAPPED | P2 |
| UP-24 | Blank imports only in `package main` or tests (exception: `embed` with `//go:embed`) | CRC#import-blank, GD#import-blank-import-_, EG#blank_import | — (candidate: Name `_`, package not main, file not `_test.go`) | UNMAPPED | P2 |
| UP-25 | No dot imports | CRC#import-dot, EG#package-names, GD#import-dot-import- | — (candidate: Name `.`) | UNMAPPED | P2 |
| UP-26 | Every exported top-level name has a doc comment | CRC#doc-comments, GD#doc-comments, DC (intro) | — (candidate: Exported decl with nil Doc) | UNMAPPED | P2 |
| UP-27 | Doc comment begins with the symbol name, is a full sentence, and ends with a period | CRC#comment-sentences, GD#doc-comments, GD#comment-sentences, DC#type, DC#func | — (candidate: First word(s) and last character of Doc text) | UNMAPPED | P2 |
| UP-28 | Package comment: exactly one file has it, adjacent to the `package` clause, starts with "Package <name>"; for `main` it starts with the capitalized command name | CRC#package-comments, GD#package-comments, DC#package, DC#cmd | — (candidate: Per-package scan of File.Doc) | UNMAPPED | P2 |
| UP-29 | Functions returning bool are documented with "reports whether", without "or not" | DC#func | — (candidate: Regex on Doc of single-bool-result funcs) | UNMAPPED | P2 |
| UP-30 | Deprecation notice is a paragraph starting exactly `Deprecated: ` | DC#deprecations | — (candidate: Detect `DEPRECATED` / `Deprecated.` / `@deprecated` variants) | UNMAPPED | P2 |
| UP-31 | Headings use `# ` syntax; notes use `MARKER(uid):` with MARKER of 2+ uppercase letters; no accidental code blocks (indented wrapped lines); no nested lists | DC#headings, DC#notes, DC#mistakes | — (candidate: Parse with go/doc/comment; flag 1-line Code blocks inside prose) | UNMAPPED | P2 |
| UP-32 | Wrap long comment lines (80–100 common; no fixed number) | GD#comment-line-length | — (candidate: Comment line width over a configurable threshold) | UNMAPPED | P2 |
| UP-33 | Runnable `Example*` funcs belong in `_test.go` files; new packages should have examples | GD#examples, CRC#examples | — (candidate: `func Example*` in non-test file; package with no Example) | UNMAPPED | P2 |
| UP-34 | Error strings not capitalized (unless proper noun, acronym or exported name) and no trailing punctuation | CRC#error-strings, GD#error-strings | — (candidate: Constant string arg of `errors.New` / `fmt.Errorf`) | UNMAPPED | P2 |
| UP-35 | Error strings identify their origin (`"image: unknown format"`) | EG#errors | — (candidate: Prefix heuristic) | UNMAPPED | P2 |
| UP-36 | Don't discard errors with `_`; Google allows it only with a comment explaining why | CRC#handle-errors, GD#handle-errors, EG#blank_assign | — (candidate: Error-typed result assigned to `_`, or an ExprStmt call that returns an error) | UNMAPPED | P2 |
| UP-37 | `error` is the last result | GD#returning-errors | — (candidate: Result tuple where `error` is not last) | UNMAPPED | P2 |
| UP-38 | Exported funcs return the `error` interface, not a concrete error type | GD#returning-errors | — (candidate: Exported result type implements error but isn't `error`) | UNMAPPED | P2 |
| UP-39 | No `else` after an if-block that ends in return/break/continue/goto/panic | CRC#indent-error-flow, GD#indent-error-flow, EG#if, U#reduce-nesting | — (candidate: IfStmt with terminating body and non-nil Else) | UNMAPPED | P2 |
| UP-40 | Use an extra bool/error result instead of in-band sentinels (-1, "") | CRC#in-band-errors, GD#in-band-errors | — (candidate: Returns of -1 or "" alongside failure paths) | UNMAPPED | P2 |
| UP-41 | No "failed to" / "error" filler in wrap context | U#error-wrapping, GB#adding-information-to-errors | — (candidate: `fmt.Errorf` format prefix regex) | UNMAPPED | P2 |
| UP-42 | Put `%w` at the end (`": %w"`), except when wrapping a sentinel as a category | GB#placement-of-w-in-errors, GB#sentinel-error-placement | — (candidate: `%w` position in format; is the arg a package-level error var) | UNMAPPED | P2 |
| UP-43 | Don't distinguish errors by their string | GB#error-structure, TC#test-error-semantics, GD#test-error-semantics | — (candidate: `err.Error() ==` or `strings.Contains(err.Error(), …)`) | UNMAPPED | P2 |
| UP-44 | Handle an error once: don't log and also return it | U#handle-errors-once, GB#logging-errors | — (candidate: In an `if err != nil` block: a log call using err plus `return …err`) | UNMAPPED | P2 |
| UP-45 | Static message → `errors.New`, not `fmt.Errorf` without verbs | U#error-types | — (candidate: `fmt.Errorf` with a constant, verb-free format and no args) | UNMAPPED | P2 |
| UP-46 | Use comma-ok type assertions | U#handle-type-assertion-failures | — (candidate: Single-value TypeAssertExpr outside a type switch) | UNMAPPED | P2 |
| UP-47 | No panic for normal error handling or in libraries (init / `Must*` / internal panic-recover excepted); panics must not escape the package | CRC#dont-panic, GD#dont-panic, EG#panic, EG#recover, U#dont-panic, GB#when-to-panic | — (candidate: `panic()` in a non-main package outside init/`Must*`; exported func with no recover) | UNMAPPED | P2 |
| UP-48 | In tests, use `t.Fatal`/`t.FailNow`, not panic | U#dont-panic | — (candidate: `panic()` in `_test.go` Test funcs) | UNMAPPED | P2 |
| UP-49 | `os.Exit` / `log.Fatal*` only in `main()`, and at most once there (the `run()` pattern) | U#exit-in-main, U#exit-once | — (candidate: Call sites outside `main.main`; count inside it) | UNMAPPED | P2 |
| UP-50 | Don't exit in a function that has pending defers (they are skipped) | U#exit-in-main, GB#cleanup (cites GoTip #110) | — (candidate: Func containing both `defer` and `os.Exit`/`log.Fatal`) | UNMAPPED | P2 |
| UP-51 | `ctx context.Context` is the first parameter; test helpers use ctx, then t, then the rest | CRC#contexts, GD#contexts, GD#test-helpers | — (candidate: Parameter index of `context.Context` / `testing.TB`) | UNMAPPED | P2 |
| UP-52 | No `context.Context` struct fields, including option structs (exemption: signature forced by an interface) | CRC#contexts, GD#contexts, GB#option-structure | — (candidate: Field type is `context.Context`) | UNMAPPED | P2 |
| UP-53 | No custom context types, and no interfaces other than `context.Context` in signatures | CRC#contexts, GD#custom-contexts | — (candidate: Params of named types embedding or wrapping Context) | UNMAPPED | P2 |
| UP-54 | No `context.Background()` mid-callchain in libraries; tests use `t.Context()`; cobra uses `cmd.Context()` | GD#contexts, GB#complex-command-line-interfaces | — (candidate: `Background`/`TODO` calls in non-main funcs that have a ctx in scope, and in Test funcs) | UNMAPPED | P2 |
| UP-55 | A func taking ctx should usually return `error` | GD#returning-errors | — (candidate: Has a ctx param but no error result) | UNMAPPED | P2 |
| UP-56 | Channel buffer size is 0 or 1 | U#channel-size-is-one-or-none | — (candidate: `make(chan T, n)` where n is not constant 0 or 1) | UNMAPPED | P2 |
| UP-57 | Don't embed `sync.Mutex`/`RWMutex` (even in unexported types); no `*sync.Mutex` fields | U#zero-value-mutexes-are-valid, U#embedding-in-structs | — (candidate: Embedded or pointer field of a sync lock type) | UNMAPPED | P2 |
| UP-58 | Don't copy locks, or values whose methods are on `*T` (e.g. `bytes.Buffer`) | CRC#copying, GD#copying | — (candidate: [vet copylocks] for locks; extend to types with pointer-only method sets) | UNMAPPED | P2 |
| UP-59 | Pointer receiver when the struct has a mutex or the method mutates it; no pointer receivers on map/func/chan types; don't mix pointer and value receivers | CRC#receiver-type, GD#receiver-type | — (candidate: Receiver kind vs underlying type; mixed kinds per type ([vet copylocks] covers the mutex case)) | UNMAPPED | P2 |
| UP-60 | No goroutines in `init()` | U#no-goroutines-in-init | — (candidate: GoStmt inside `func init`) | UNMAPPED | P2 |
| UP-61 | Every goroutine has an obvious exit and a way to wait (WaitGroup, done chan, ctx); prefer synchronous APIs | CRC#goroutine-lifetimes, GD#goroutine-lifetimes, U#dont-fire-and-forget-goroutines, CRC#synchronous-functions | — (candidate: `go` stmt with no WaitGroup / done / ctx in the closure) | UNMAPPED | P2 |
| UP-62 | No `t.Fatal`/`FailNow` from spawned goroutines | GB#dont-call-tfatal-from-separate-goroutines | — (candidate: [vet testinggoroutine]) | UNMAPPED | P2 |
| UP-63 | Specify channel direction on parameters | GB#channel-direction | — (candidate: Bidirectional chan param that is only sent to or only received from) | UNMAPPED | P2 |
| UP-64 | Typed atomics instead of raw `atomic.AddInt32`-style calls on plain ints | U#use-gouberorgatomic | — (candidate: Calls to sync/atomic function-style APIs) | UNMAPPED | P2 |
| UP-65 | `defer` for cleanup (Unlock, Close) | U#defer-to-clean-up | — (candidate: `Lock()` / `Open` without a matching defer in the same func) | UNMAPPED | P2 |
| UP-66 | Avoid `init()`; when used, keep it deterministic: no env, I/O, `os.Args` or working directory | U#avoid-init | — (candidate: `func init` present; calls to `os.Getenv`/`Open`, `net.*`, `os.Args` inside it) | UNMAPPED | P2 |
| UP-67 | Avoid mutable globals (including func vars); libraries shouldn't export behaviour-controlling package vars | U#avoid-mutable-globals, GB#global-state | — (candidate: Package-level vars assigned inside funcs; exported non-const vars) | UNMAPPED | P2 |
| UP-68 | Flags defined only in `package main` | GD#flags | — (candidate: `flag.String` / `Int` / `Var` / … calls in a non-main package) | UNMAPPED | P2 |
| UP-69 | Top-level `var`: omit the type when it matches the expression | U#top-level-variable-declarations | — (candidate: ValueSpec Type identical to the Value's type) | UNMAPPED | P2 |
| UP-70 | Unexported globals prefixed `_` (conflicts with GD#underscores) | U#prefix-unexported-globals-with-_ | — (candidate: Unexported package-level var/const without `_`) | UNMAPPED | P2 |
| UP-71 | No pointers to interfaces; don't pass `*string` just to save bytes | U#pointers-to-interfaces, CRC#pass-values, GD#pass-values | — (candidate: `*I` where I is an interface; pointer param only ever dereferenced) | UNMAPPED | P2 |
| UP-72 | Interface assertion `var _ I = (*T)(nil)` uses a zero-value RHS | U#verify-interface-compliance | — (candidate: RHS form check) | UNMAPPED | P2 |
| UP-73 | Accept interfaces, return concrete types; no producer-side interfaces "for mocking"; don't export test doubles | CRC#interfaces, GD#interfaces, GB#avoid-unnecessary-interfaces, GB#designing-effective-interfaces | — (candidate: Exported func returns a same-package interface (non-error) with one implementor in the package) | UNMAPPED | P2 |
| UP-74 | Keep interfaces small, and unexported if only used internally | GD#interfaces, GB#interface-ownership-and-visibility | — (candidate: Method count threshold; exported interface referenced only in its own package) | UNMAPPED | P2 |
| UP-75 | Don't embed types in exported structs | U#avoid-embedding-types-in-public-structs | — (candidate: Exported struct with an embedded field) | UNMAPPED | P2 |
| UP-76 | Embedded fields first, followed by a blank line | U#embedding-in-structs | — (candidate: Field order and line positions) | UNMAPPED | P2 |
| UP-77 | Enums start at `iota + 1` unless zero is the meaningful default | U#start-enums-at-one | — (candidate: Typed const block whose first value is bare `iota`) | UNMAPPED | P2 |
| UP-78 | Use `time.Duration`/`time.Time` for time; if an int is unavoidable, put the unit in the name | U#use-time-to-handle-time | — (candidate: int/float params or fields named `*timeout*`, `*interval*`, `*delay*` with no unit suffix) | UNMAPPED | P2 |
| UP-79 | Tag fields of marshaled structs | U#use-field-tags-in-marshaled-structs | — (candidate: Structs reaching `json`/`yaml` Marshal/Unmarshal with exported, untagged fields) | UNMAPPED | P2 |
| UP-80 | Use `any`, not `interface{}` | GD#use-any | — (candidate: Empty InterfaceType) | UNMAPPED | P2 |
| UP-81 | Type aliases only for migration | GD#type-aliases | — (candidate: TypeSpec with `=`) | UNMAPPED | P2 |
| UP-82 | Don't write generics with only one instantiation | GD#generics | — (candidate: Whole-program instantiation count) | UNMAPPED | P2 |
| UP-83 | Many params → option struct or functional options (Uber: ≥3 args); options take a value (`FailFast(bool)`) | U#functional-options, GB#function-argument-lists, GB#variadic-options | — (candidate: Param-count threshold on exported funcs) | UNMAPPED | P2 |
| UP-84 | Copy slices/maps at API boundaries | U#copy-slices-and-maps-at-boundaries | — (candidate: Param slice/map stored to a field; field returned from an exported method) | UNMAPPED | P2 |
| UP-85 | `:=` for explicit non-zero initialization in funcs | U#local-variable-declarations, GB#initialization | — (candidate: DeclStmt `var x = v` inside a func) | UNMAPPED | P2 |
| UP-86 | Zero values via `var x T`, not `x := T{}` / `[]T{}` (JSON `[]` exception) | CRC#declaring-empty-slices, U#use-var-for-zero-value-structs, GB#declaring-variables-with-zero-values, GD#nil-slices | — (candidate: Empty CompositeLit in `:=`) | UNMAPPED | P2 |
| UP-87 | Return `nil`, not `[]T{}`; test emptiness with `len(s) == 0`, not `s == nil` | U#nil-is-a-valid-slice, GD#nil-slices | — (candidate: ReturnStmt with empty slice literal; `slice == nil` BinaryExpr) | UNMAPPED | P2 |
| UP-88 | `&T{}` rather than `new(T)`; `make` for empty maps | U#initializing-struct-references, U#initializing-maps | — (candidate: `new(struct)` calls; empty map literals) | UNMAPPED | P2 |
| UP-89 | Keyed struct literals (Google: required for types from other packages) | GD#field-names, U#use-field-names-to-initialize-structs, GB#use-field-names-in-struct-literals | — (candidate: [vet composites] for imported types; extend to local types) | UNMAPPED | P2 |
| UP-90 | Omit zero-value fields in keyed literals (test tables excepted) | U#omit-zero-value-fields-in-structs, GD#zero-value-fields | — (candidate: KeyValue with a zero literal) | UNMAPPED | P2 |
| UP-91 | Closing brace of a multi-line literal on its own line; cuddled braces only in limited cases | GD#matching-braces, GD#cuddled-braces | — (candidate: Rbrace line vs last element line) | UNMAPPED | P2 |
| UP-92 | Omit repeated type names in slice/map literals | GD#repeated-type-names | — (candidate: `gofmt -s` simplification applies) | UNMAPPED | P2 |
| UP-93 | Group adjacent related const/var/type/import declarations | U#group-similar-declarations | — (candidate: Consecutive single-spec GenDecls) | UNMAPPED | P2 |
| UP-94 | Same variable assigned in both branches → default value plus a single `if` | U#unnecessary-else | — (candidate: If/else where both bodies assign the same var) | UNMAPPED | P2 |
| UP-95 | Reduce variable scope (if-init) without adding nesting | U#reduce-scope-of-variables | — (candidate: Var used only inside the following `if`) | UNMAPPED | P2 |
| UP-96 | Raw strings to avoid escaping; backticks for multi-line constants | U#use-raw-string-literals-to-avoid-escaping, GB#constant-strings | — (candidate: BasicLit containing `\"` / `\\`, or `"\n"` concatenations) | UNMAPPED | P2 |
| UP-97 | No Yoda conditions (constant on the left) | GD#conditionals-and-loops | — (candidate: `==`/`!=` with a literal/const on the LHS) | UNMAPPED | P2 |
| UP-98 | Don't line-break `if` conditions, function signatures or `switch`/`case` lines | GD#conditionals-and-loops, GD#function-formatting, GD#indentation-confusion | — (candidate: Node spans multiple lines before `{`) | UNMAPPED | P2 |
| UP-99 | No redundant unlabeled `break` at the end of a `switch` case | GD#switch-and-break | — (candidate: Last stmt of a CaseClause is a bare break) | UNMAPPED | P2 |
| UP-100 | Naked returns only in short funcs; don't name results just for naked returns or when the name repeats the type | CRC#named-result-parameters, CRC#naked-returns, GD#named-result-parameters | — (candidate: Bare ReturnStmt in func over N lines; result name == lower(type)) | UNMAPPED | P2 |
| UP-101 | Naked bool arguments are unclear (see conflicts for the fix) | U#avoid-naked-parameters | — (candidate: Bool literal call args) | UNMAPPED | P2 |
| UP-102 | File order: types/const/var, then exported funcs; constructor after its type; methods grouped by receiver | U#function-grouping-and-ordering | — (candidate: Declaration order per file) | UNMAPPED | P2 |
| UP-103 | Limit nesting depth | U#reduce-nesting | — (candidate: Block depth over a threshold) | UNMAPPED | P2 |
| UP-104 | gofmt-clean | GG#formatting, CRC#gofmt, EG#formatting | — (candidate: `format.Source` diff) | UNMAPPED | P2 |
| UP-105 | Line length (Uber: soft limit 99) | U#avoid-overly-long-lines | — (candidate: Column count) | UNMAPPED | P2 |
| UP-106 | Use `%q` rather than `'%s'` or `"\"%s\""` | GD#use-q | — (candidate: Format-string regex) | UNMAPPED | P2 |
| UP-107 | Format strings are constants | U#format-strings-outside-printf | — (candidate: [vet printf] (non-constant format)) | UNMAPPED | P2 |
| UP-108 | Use the non-`f` variant when there's nothing to format | GD#logging | — (candidate: `*f` call with a verb-free constant format and no args) | UNMAPPED | P2 |
| UP-109 | `strconv` over `fmt` for primitive conversions | U#prefer-strconv-over-fmt | — (candidate: `fmt.Sprint(x)` / `Sprintf("%d", x)` with a basic-typed arg) | UNMAPPED | P2 |
| UP-110 | Don't repeat `[]byte("const")` conversions in loops | U#avoid-repeated-string-to-byte-conversions | — (candidate: Conversion of a const string inside a `for`) | UNMAPPED | P2 |
| UP-111 | `strings.Builder` for piecemeal building; `fmt.Fprintf` to writers | GB#prefer-stringsbuilder-for-constructing-a-string-piecemeal, GB#prefer-fmtsprintf-when-formatting | — (candidate: `s +=` inside a loop; `w.Write([]byte(fmt.Sprintf(…)))`) | UNMAPPED | P2 |
| UP-112 | Capacity hints for `make` | U#prefer-specifying-container-capacity, GB#size-hints | — (candidate: `make` without cap followed by an append loop over a known length) | UNMAPPED | P2 |
| UP-113 | `crypto/rand`, not `math/rand` (or `/v2`), for keys | CRC#crypto-rand, GD#cryptorand | — (candidate: math/rand used in funcs/vars named key/token/secret/nonce) | UNMAPPED | P2 |
| UP-114 | No assertion libraries or third-party test frameworks | TC#assert-libraries, GD#assertion-libraries, GD#use-package-testing | — (candidate: Import-path denylist (testify, gomega, …)) | UNMAPPED | P2 |
| UP-115 | Failure message: got before want, using "got/want" (not expected/actual), and name the function: `F(%v) = %v, want %v` | CRC#useful-test-failures, TC#got-before-want, TC#identify-the-function, GD#got-before-want, GD#identify-the-function | — (candidate: `t.Errorf` format regex and argument order) | UNMAPPED | P2 |
| UP-116 | Don't identify table rows by index | TC#identify-the-input, GD#identifying-the-row | — (candidate: Range index var among Errorf args) | UNMAPPED | P2 |
| UP-117 | Keep going: `t.Error` + `continue` in non-subtest loops; `t.Fatal` only for setup or inside `t.Run` | TC#keep-going, GD#keep-going, GB#terror-vs-tfatal | — (candidate: `t.Fatal*` inside a range loop that isn't inside a `t.Run` closure) | UNMAPPED | P2 |
| UP-118 | Helpers that take `testing.TB` and report failures call `t.Helper()` | TC#mark-test-helpers, GD#test-helpers | — (candidate: Non-Test func calling `Error`/`Fatal` without `t.Helper()`) | UNMAPPED | P2 |
| UP-119 | `cmp.Equal`/`cmp.Diff`, not `reflect.DeepEqual`; diffs carry a `(-want +got)` legend | TC#equality-comparison-and-diffs, TC#print-diffs, GD#equality-comparison-and-diffs, GD#print-diffs | — (candidate: `reflect.DeepEqual` in tests; `cmp.Diff` result formatted without a legend) | UNMAPPED | P2 |
| UP-120 | Compare full structs, not field by field; don't compare serialized bytes | TC#compare-full-structures, TC#compare-stable-results, GD#full-structure-comparisons | — (candidate: Multiple `got.F != want.F`; string compare on `json.Marshal` output) | UNMAPPED | P2 |
| UP-121 | Subtest names have no spaces, slashes or non-printing characters | TC#choose-human-readable-subtest-names, GD#subtest-names | — (candidate: Literal first arg of `t.Run`) | UNMAPPED | P2 |
| UP-122 | Table-test conventions: `tests`, `tt`, `give`/`want` | U#test-tables | — (candidate: Identifier names) | UNMAPPED | P2 |
| UP-123 | No conditional logic or func-typed fields in test tables (one `shouldErr` is OK) | U#test-tables, GD#table-driven-tests, TC#table-driven-tests-vs-multiple-test-functions | — (candidate: Table struct with func fields or several branching bools) | UNMAPPED | P2 |
| UP-124 | Same-package tests don't import the package under test | GD#tests-in-the-same-package | — (candidate: `_test.go` in package foo importing foo) | UNMAPPED | P2 |

## Upstream conflicts

| ID | Conflict | Resolution |
|---|---|---|
| C01 | `_` prefix on unexported globals | Not enforced (design §5) |
| C02 | Line length | Not enforced; `lll` off (design §5) |
| C03 | Import groups | goimports `local-prefixes` = module: std / third-party / local (D31) |
| C04 | Dot imports | Banned except in `_test.go` (revive `dot-imports`, design §5) |
| C05 | Constructors returning interfaces | Return structs (go-standards §12, ireturn); stdlib-interface carve-out (D36) |
| C06 | Compile-time interface assertions | Allowed, not required (D31) |
| C07 | Naked bool arguments | Not enforced (design §5) |
| C08 | `&T{}` vs `new(T)`, map literal vs `make`, `errors.New` vs verb-free `fmt.Errorf` | Not enforced (design §5) |
| C09 | Capacity hints | `prealloc` in simple cases (D14) |
| C10 | `%w` default | `%w` default; `%v` at a deliberate public boundary (D16) |
| C11 | Assertion libraries | testify allowed, one style per file (D23) |
| C12 | Where to exit | `os.Exit`/`log.Fatal` only in `main` (revive `deep-exit`) |
| C13 | `init()` | No `init()` except plugin registration (D26, D36) |
| C14 | `recover` | No blanket `recover()` (D20, D36) |
| C15 | Doc comment first word | Doc comments start with the symbol name (go-standards §11.2) |
| C16 | Keyed literals | Keyed literals for other packages' types only (vet `composites`, D31) |
| C17 | Weaker conflicts | Channel size not enforced; underscores in test package names not enforced (D31) |
```

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
grep -c '^| <a id="tr-' RULES.md && grep -cE '^\| (TR|GS|SR|EG|UP)-' RULES.md && grep -c '^| C[0-9][0-9] ' RULES.md
```

Expected: `10`, `360`, `17`.

- [ ] **Step 2: Create the README**


Create `README.md` (BUILD_COLD and BUILD_WARM are replaced in Step 3):

````markdown
# go-tricorder

A golangci-lint plugin and baseline config that scan Go code for drift from personal Go standards,
modern Go idioms, and the upstream idiomatic-Go canon.

## Quick Start

In the repository you want to lint. `config/custom-gcl.yml` fetches go-tricorder `v0.1.0`, which
resolves once the module is published; until then, replace its `version: v0.1.0` line with
`path: <absolute path to your go-tricorder checkout>`.

```bash
cp <go-tricorder>/config/custom-gcl.yml .custom-gcl.yml
cp <go-tricorder>/config/golangci.yml .golangci.yml   # then set goimports local-prefixes to your module
golangci-lint custom                                   # builds bin/custom-gcl
bin/custom-gcl run ./...
```

Point your editor's golangci-lint integration at `bin/custom-gcl`. The stock `golangci-lint`
binary cannot load this config: it fails with `plugin "tricorder" not found`.

## Prerequisites

- Go 1.26 or later (the module's `go` directive is 1.26.0; developed on Go 1.27.1).
- golangci-lint v2 on `PATH`, to run `golangci-lint custom`. It builds golangci-lint v2.14.0
  with the plugin, and clones golangci-lint over the network on every build.
- [Task](https://taskfile.dev) 3.x, yq v4, and govulncheck for `task ci`.

## Examples

`e2e/testdata/current/` is a fixture module on which every rule fires once, with the expected
findings in `e2e/testdata/current/expected.txt`. The corrected go-standards code examples live in
`docs/proposed/snippets/`.

## Architecture

```
go-tricorder/
  analyzers/<rule>/   one go/analysis analyzer per rule
  internal/gover/     Go-version gate for idiom rules
  internal/scope/     which files a rule inspects (generated files never; tests per rule)
  tricorder.go        All(): the registry; Select(): All minus disabled rules
  plugin/             golangci-lint module plugin "tricorder"
  config/             golangci.yml baseline, custom-gcl.yml template, fleet-floor snapshot
  e2e/                end-to-end tests through the real custom binary
  RULES.md            every rule: source, enforcer, status
  docs/               design, roadmap, research, proposed reference-doc corrections
```

The baseline enables maintained linters for the rules they already enforce and adds the
`tricorder` plugin only for the gaps. See `RULES.md` for which is which, and
`docs/designs/2026-09-27-go-tricorder-design.md` for why.

## Rules and suppression

The ten tricorder rules are listed in `RULES.md` under "go-tricorder analyzers". golangci-lint
reports all of them as the linter `tricorder`, with the rule ID as a message prefix:

```
file.go:7:2: cobrarune: Run swallows errors; use RunE and return the error (go-standards §6) (tricorder)
```

- **Suppress one finding:** `//nolint:tricorder // <rule>: <why>`. This silences every tricorder
  rule on that node. `//nolint:<rule>` does not work: golangci-lint warns "unknown linters" and
  keeps the finding.
- **Suppress one rule by text:** `linters.exclusions.rules: [{linters: [tricorder], text: "^<rule>: "}]`.
- **Switch a rule off for a repo:** `disable: [<rule>]` under
  `linters.settings.custom.tricorder.settings`. An unknown rule name fails the run (exit 3).

## Installation

Build the custom binary from this repository:

```bash
task go:gcl:build   # bin/custom-gcl; rebuilt only when .custom-gcl.yml, go.mod, go.sum or Go sources change
```

Measured `golangci-lint custom` build times (Go 1.27.1, Apple Silicon):

| Build | Command | Time |
|---|---|---|
| Cold | `GOCACHE=$(mktemp -d) golangci-lint custom` | BUILD_COLD |
| Warm | `golangci-lint custom` | BUILD_WARM |

## Contributing

- `task ci` runs everything CI runs: format, tidy, lint (through `bin/custom-gcl`), govulncheck,
  race-enabled tests, the fleet-floor superset check, and the end-to-end suite.
- A new rule is a new `analyzers/<rule>/` package plus one line in `All()` in `tricorder.go`, and
  its row in `RULES.md`, all in one commit.
- Bumping golangci-lint moves `.custom-gcl.yml`, `config/custom-gcl.yml`, the `x/tools`
  requirement in `go.mod` and the constants in `pins_test.go` together (`docs/roadmap.md`,
  Maintenance).
````

- [ ] **Step 3: Measure the build times and record them**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
C=$(mktemp -d); rm -f bin/custom-gcl; /usr/bin/time -p env GOCACHE="$C" golangci-lint custom 2>&1 | grep '^real'; rm -rf "$C"; /usr/bin/time -p golangci-lint custom 2>&1 | grep '^real'
```

Expected: two lines `real <seconds>`, the cold one first.

Replace `BUILD_COLD` in `README.md` with the first number followed by ` s` (for example `12.2 s`) and `BUILD_WARM` with the second (for example `5.8 s`), rounded to one decimal. Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
grep -c 'BUILD_' README.md || true
```

Expected: `0`

- [ ] **Step 4: Run the whole CI contract**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
task ci
```

Expected: exit 0. In the output: `bin/custom-gcl fmt --diff` prints nothing; `go mod tidy -diff` prints nothing; lint `0 issues.`; `No vulnerabilities found.`; every test package `ok`; floor:check items 1–10 `ok`; `ok  github.com/jacaudi/tricorder/e2e`.

- [ ] **Step 5: Confirm only the new files are uncommitted**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
git status --short
```

Expected: exactly `?? README.md` and `?? RULES.md`.


- [ ] **Step 6: Commit**

Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
git add RULES.md README.md
git commit -m "docs: rule catalogue and README

Co-Authored-By: Claude <noreply@anthropic.com>"
```
Expected: exit 0, and `git log -1 --format=%s` prints `docs: rule catalogue and README`. If `git commit` fails or waits on signing (the user's SSH signing runs through the signing agent), stop and report BLOCKED with the output. Never disable signing and never use `--no-verify`.


Run:
```bash
# raw output: this first line keeps the host's RTK hook from rewriting the command
git status --short; git log --oneline main..HEAD | wc -l
```

Expected: `git status` prints nothing; the count is at least `19` (the plan and its revision, plus 17 task commits; fix rounds add more).

---

## After the run (controller, attended — not a task)

1. Show the user `diff -u ~/.config/reference/go-standards.md docs/proposed/go-standards.md`, and the same for `modern-go-guidelines.md` and `12-factor-go-mapping.md`. Apply each only on an explicit yes (design D8, §10.5).
2. Execute the run contract: merge `feat/go-tricorder-phase1` locally into `main`, then remove the worktree.
