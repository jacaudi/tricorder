# go-tricorder Phase 3, slice 3a: enums, security, panics — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development
> (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use
> checkbox (`- [ ]`) syntax for tracking.

**Goal:** Land slice 3a of Phase 3: two shared helpers, six new tricorder analyzers
(`cobravar`, `enumtext`, `strenumcodec`, `srvtimeout`, `secretfield`, `libpanic`), the
go-standards text they need, and the RULES.md rows that prove them.

**Architecture:**
- **Helpers (design D65).** `internal/enumident` takes over `enumstringer`'s D30 iota-enum
  detection. `internal/cobraident` single-sources the cobra command type and its handler fields;
  `cobrarune` switches to it.
- **Text (design §10, D72).** One script applies every slice-3a wording change to
  `docs/proposed/`, the snippets, RULES.md, the README, the Phase 1 design and one forbidigo
  message. It runs before the analyzers, so go-tricorder's own lint stays at 0.
- **Analyzers (design §5).** Each is one `analyzers/<rule>/` package plus one line in `All()`
  (Phase 1 §4.1). Each lands with:
  - its analysistest data;
  - its `e2e/testdata/current/` fixture and golden lines;
  - its RULES.md rows;
  - the upstream-golden update, with the design §9.2 suppressions.

**Tech Stack:**
- Go 1.27.1 host toolchain; the module targets `go 1.26.0`.
- `golang.org/x/tools v0.50.0`.
- golangci-lint v2.14.0, built as `bin/custom-gcl` with the tricorder plugin.
- Task 3.53.1, jq, and `uvx python` (for the two edit scripts).

**Spec:** docs/designs/2026-09-28-go-tricorder-phase3-design.md

> **For Claude:** REQUIRED EXECUTION WORKFLOW (follow in order):
> 1. `superpowers:using-git-worktrees` — the worktree already exists; verify it, never create a second
> 2. `superpowers:subagent-driven-development` — one builder per task (batched where SDD says so), a fresh critic per task
> 3. `superpowers:test-driven-development` — every builder
> 4. `superpowers:verification-before-completion` — every task
> 5. Per-task review is SDD's own `task-reviewer-prompt.md` (built in)
> 6. After all tasks: whole-branch review by `sr-eng-review` (automatic; see the feature-workflow skill, Phase 4)
> 7. `superpowers:finishing-a-development-branch` — executes the run contract
>
> Skills carry their own model and effort settings. Do not override them; the feature-workflow
> skill's routing table is the only place a model is chosen.

> **For the controller:** SDD's `scripts/task-brief` extracts only a task's own section.
> - Paste this plan's **Global Constraints** section verbatim, including the churn script, into
>   every builder, critic and re-review dispatch.
> - For Task 10, also paste **Slice done criteria**.
> - At the handoff, show jacaudi the D72 go-standards diff: run
>   `rtk proxy git -C ~/src/github/go-tricorder diff main...feat/go-tricorder-phase3a -- docs/proposed`
>   before the merge.

**Run contract:** (verbatim from the design, §14, with `<x>` = `a`; agreed with jacaudi 2026-09-28)
- **Integration:** (a) merge locally into `main` when green, then remove the worktree.
- **Base branch:** `main`. Each slice forks from `main` after the previous slice has merged (D57).
- **Remote / forge:** none. `git remote get-url origin` prints "No such remote 'origin'", so there is no push and no PR.
- **Ownership:** github.com/jacaudi/tricorder (the intended path) is owned by the user; moot for option (a).
- **Direct push to base branch:** never.
- **Branch / worktree:** `feat/go-tricorder-phase3a` at `.worktrees/feat/go-tricorder-phase3a`.
- **Sanctioned test command:** `task ci`. The detector's first match is `task test`; `ci` is the full gate, as in Phase 2.
- **Sanctioned environment:** host toolchain (Go 1.27.1, task 3.53.1, git 2.50.1). There is no `.devcontainer/`.
- **New dependencies:** none in the root module. Test-only: `e2e/testdata/current/go.mod` gains `github.com/stretchr/testify v1.12.1` in slice 3c (§11.1).
- **Outside the worktree:** read-only churn copies of stormglass, fleet-cli and diyddns, made in the session scratchpad from the D58 commits. Never write to those repos, and never run their tasks. `~/.config/reference/` and `~/.claude/` are never written; D72 needs jacaudi's yes before any copy to `~/.config/reference/`.
- **Network:** allowed for `golangci-lint custom`, module downloads and `govulncheck`.
- **Boundaries:** 8 h wall clock per run; dispatch cap 6 × tasks + 6; 2 h without a task completing.
- **Between slices:** each run ends with its handoff (the Rulings list and the D72 go-standards diff). jacaudi starts the next slice's session.

## Global Constraints

These apply to every task. The per-task briefs repeat none of them, so read this section first.

- **Worktree.** `WT` is `~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a`.
  - Every relative path in this plan is relative to `$WT`.
  - When you create or edit a file with an editing tool, give it the absolute path under `$WT`.
  - Write only inside `$WT`. The one exception is the scratch directory
    `/tmp/go-tricorder-phase3a/`, for the two edit scripts, the churn script and the
    churn copies.
- **How every shell command is written.** Your shell does not start in `$WT`, and shell state
  (the directory, variables) does not survive between separate commands.
  - Every `Run:` block starts with the two lines `# raw output` and `cd <absolute $WT>`, then puts
    one command per line, each prefixed with `rtk proxy`. A command with a pipe is wrapped as
    `rtk proxy sh -c "…"`. Blocks never join commands with `;` or `&&`.
  - Copy each block exactly as written.
  - Why: on this machine the RTK shell hook (rtk 0.50.0) rewrites **every line** of a command
    that starts with `go`, `git`, `grep`, `ls`, `wc`, `task` and similar into a compressed
    summary. For example, `go test` prints `Go test: 1 passed` instead of `ok  	<package>`. The
    hook leaves a line that starts with `rtk proxy` unchanged, and `rtk proxy` runs its command
    raw, so every `Expected:` in this plan is the raw output (verified by the plan gate and again
    before this revision).
- **Expected output.**
  - `Expected:` quotes what the command prints.
  - Leading and trailing spaces on a line are not significant: `wc -l` pads its numbers.
  - "Contains" means the line appears somewhere in the output.
- **Pins.**
  - The root `go.mod` stays `go 1.26.0`. Its direct requires are exactly
    `golang.org/x/tools v0.50.0` and `github.com/golangci/plugin-module-register v0.1.2`;
    `pins_test.go` enforces this.
  - Add no dependency anywhere in this slice.
- **golangci-lint.**
  - Always run `bin/custom-gcl` (golangci-lint v2.14.0 plus tricorder), never a stock
    `golangci-lint`.
  - `task go:gcl:build` rebuilds it when Go sources change. That needs the network: it clones
    golangci-lint. `task ci` runs it too.
- **Commits.**
  - Every task lands as exactly one commit (design D73), plus any fix-round commits.
  - Every commit is SSH-signed through the global git config. Never pass
    `-c commit.gpgsign=false`, `--no-gpg-sign` or `--no-verify`.
  - If signing fails with "the signing agent: failed to fill whole buffer", retry once. If it fails
    again, report BLOCKED.
  - After every commit, `git cat-file -p HEAD | grep -c '^gpgsig '` must print `1`.
  - Every commit message ends with exactly this trailer line:
    `Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>`.
    This line wins over any attribution your own harness suggests; do not add a second one, and
    add no other trailer.
  - No `https://claude.ai/code/session_` link anywhere in a commit message.
- **Tests first.** Every task shows its failing test before the implementation (TDD).
- **Golden files.**
  - `e2e/testdata/upstream/expected.txt` is only ever written by
    `go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update`.
    Never hand-edit it.
  - `e2e/testdata/current/expected.txt` is hand-maintained. Each task gives its full new content;
    replace the whole file with it.
- **Config.** This slice changes `config/golangci.yml` in one place only: Task 3's forbidigo
  message. Never enable revive `string-format`, `gofumpt`, `gci`, `funcorder`, `decorder`, revive
  `bare-return` or revive `argument-limit` (argument-limit belongs to slice 3d).
- **Go style.** The code in this plan already follows the Go 1.26 modern-Go guidelines and lints
  clean under `config/golangci.yml`. Type it exactly; change it only where a step tells you to.
- **Done.** Every task ends with `task ci` passing: `fmt:check`, `tidy:check`, `lint`, `vuln`,
  `test`, `floor:check` and `e2e`.
- **Churn (design D58, §11.2).** The run contract's "session scratchpad" for this run is the
  fixed directory `/tmp/go-tricorder-phase3a/churn/`, because a builder has no access to
  the brainstorming session's scratchpad path.
  - Churn is measured only with `/tmp/go-tricorder-phase3a/churn.sh`, whose content is
    below. Before each use, write the file with an editing tool (overwrite if present); it is the
    same file every time.
  - It lints `git archive` copies at pinned commits, so the corpus repos are only ever read.
  - Compare only the per-rule count with the task's `Expected:`, never the totals.

```bash
#!/usr/bin/env bash
# churn.sh WT RULE [LINTER] prints, for each Phase 3 churn corpus (design D58),
# the total findings and the findings of one rule, linting a read-only copy
# made with git archive at the pinned commit. LINTER defaults to tricorder.
set -euo pipefail
wt=$1
rule=$2
linter=${3:-tricorder}
root=/tmp/go-tricorder-phase3a/churn
mkdir -p "$root"
for spec in stormglass:github/stormglass:aef62c4 fleet-cli:gitlab/fleet-cli:b06d236 diyddns:github/diyddns:0d476ac; do
	name=${spec%%:*}
	rest=${spec#*:}
	repo=${rest%%:*}
	commit=${rest##*:}
	copy=$root/$name
	if [ ! -d "$copy" ]; then
		partial=$(mktemp -d "$root/$name.partial.XXXXXX")
		git -C "$HOME/src/$repo" archive "$commit" | tar -x -C "$partial"
		mv "$partial" "$copy"
	fi
	out=$root/$name.json
	rm -f "$out"
	cache=$(mktemp -d "$root/cache.XXXXXX")
	status=0
	(cd "$copy" && GOLANGCI_LINT_CACHE=$cache "$wt/bin/custom-gcl" run --output.json.path "$out" --show-stats=false -c "$wt/config/golangci.yml" ./... >/dev/null 2>&1) || status=$?
	rm -rf "$cache"
	if [ "$status" -gt 1 ] || [ ! -s "$out" ]; then
		echo "$name: custom-gcl failed with exit $status" >&2
		exit 1
	fi
	total=$(jq '.Issues | length' "$out")
	count=$(jq --arg l "$linter" --arg p "$rule: " '[.Issues[] | select(.FromLinter == $l and (.Text | startswith($p)))] | length' "$out")
	echo "$name total=$total $rule=$count"
done
```

- **Starting or resuming a task.**
  - A fresh dispatch of a task starts with this check:
    ```bash
    # raw output
    cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
    rtk proxy git status --porcelain
    ```
    Expected: no output. If it prints anything, report BLOCKED with that output. Never discard
    or stash changes.
  - A re-dispatch that carries a controller ruling to resume skips that check. The ruling names
    the step to resume from and lists the steps already applied. Continue from the named step,
    and never re-run an already-applied edit script or "insert"/"replace" step.
  - A fix round after a critic's review edits on top of the task's commit and adds a new commit.
    It never re-runs the task's edit scripts or insert/replace steps.
- **Failure and rollback.**
  - If a step's `Expected:` does not match, do not change fixtures, hand-edit the upstream
    golden, or edit RULES.md beyond the step's text to force a match. Report the actual output;
    the controller rules on it against the spec.
  - **One exception, from the design (§9.2):** an unpredicted new upstream-golden line that is
    not the task's evidence gets the same suppression as the predicted ones. Append
    ` //nolint:tricorder // <rule>: incidental, not UP-<n> evidence` to the reported line,
    where `<n>` is the fixture directory's number without leading zeros. Then re-run
    `rtk proxy task go:gcl:build` and
    `rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update`
    (each as its own line in a Run block that starts with `# raw output` and `cd $WT`), and list
    the line in your report. A new line that looks like genuine evidence for its own row
    is a design defect: report it, never suppress it.
  - **A reported line that already ends in a comment.** Appending a nolint after an existing
    `// …` comment makes it part of that comment, and it suppresses nothing. Instead, move the
    existing comment's text behind the nolint's explanation, so the line reads
    `<code> //nolint:tricorder // <rule>: incidental; <original comment text without its //>`
    (design §9.2). None of this plan's predicted lines ends in a comment.
  - If `task ci` fails after a task's changes, fix only within that task's files. If the failure
    is elsewhere, report BLOCKED with the failing command's output.
  - `git revert` of a task's commits undoes it. Never force-push; there is no remote.

## File structure

| File | Task | Responsibility |
|---|---|---|
| `internal/enumident/{doc,enumident,enumident_test}.go`, `internal/enumident/testdata/a/*` | 1 | D30 sequential-iota detection, and its tests |
| `analyzers/enumstringer/enumstringer.go` | 1 | Calls `enumident.EnumType` |
| `internal/cobraident/{doc,cobraident,cobraident_test}.go`, `internal/cobraident/testdata/src/**` | 2 | Cobra command type, handler fields, handler bodies |
| `analyzers/cobrarune/cobrarune.go` | 2 | Calls `cobraident.IsCommand` |
| `docs/proposed/go-standards.md`, `docs/proposed/12-factor-go-mapping.md`, `docs/proposed/snippets/{core,health}/*.go`, `config/golangci.yml`, `RULES.md`, `README.md`, `docs/designs/2026-09-27-go-tricorder-design.md` | 3 | Slice-3a text (design §10.1–§10.5, §10.7, §10.8, §9.5, §12) |
| `analyzers/<rule>/**` | 4–9 | One analyzer per task |
| `tricorder.go` | 4–9 | One import and one `All()` line per analyzer |
| `e2e/testdata/current/<rule>.go`, `e2e/testdata/current/expected.txt` | 4–9 | The `current/` fixture and its golden |
| `e2e/testdata/upstream/up039/up039.go`, `up077/up077.go` | 9, 5 | Design §9.2 suppressions |
| `e2e/testdata/upstream/expected.txt` | 9 | Upstream golden (+3 lines, 214 → 217) |
| `RULES.md` | 3–9 | TR, GS, SR, EG and UP rows (design §9) |
| `docs/roadmap.md`, `README.md` | 10 | Slice-3a status, Phase 5 additions, rule count |

**Plan-level rulings.** These are recorded here so that no builder has to decide them. Each one
that diverges from the design's wording says so; the slice handoff lists them for jacaudi.
- **`enumident` is a verbatim move.** `EnumType` keeps `enumstringer`'s code unchanged, including
  its caller-side `gd.Tok != token.CONST` check. A non-const `GenDecl` already yields nil:
  - a `type` declaration's first spec is not a `ValueSpec`;
  - a `var` declaration's first value can never be `iota`, so `isSequentialIota` rejects it.

  The test fixture's `var` and `type` declarations prove it.
- **`enumident`'s test is an analysistest fixture.** Design §5.0 calls it "a table test". It is
  one: the fixture is the table, with one case per D30 shape, `enumstringer`'s alias case
  included. analysistest is used because `EnumType` needs a type-checked `*analysis.Pass`.
- **Test layout** follows design D91. Stdlib-only analyzers use a module-layout
  `testdata/a/go.mod`, and analyzers with third-party stubs use GOPATH `testdata/src/...`. New
  helper and root tests sit in the package they test.
- **Fix rounds add commits.** Design D73's "one commit per task" is the task's own commit; a fix
  round after a critic's review adds a signed commit on top, so the review loop can diff the fix
  (SDD). Never amend or squash.
- **Churn numbers in commit bodies** are the task's `Expected:` values. If the measured values
  differ, report them; the controller rules on it, and the commit body then carries the measured
  numbers.
- **`expected.txt` replacements carry no `Kind:` mark.** Tasks 4–9 replace
  `e2e/testdata/current/expected.txt` wholesale, but each replacement only adds lines, as a
  registry entry does (Phase 1 D42(8)).
- **Churn surprises are named in the commit bodies.** Two of diyddns's three `libpanic` hits are
  in the test-support package `internal/oidc/oidctest`, and they are kept (D87).
- **`secretfield` has no `reflect`.** It reads the `mapstructure` tag key with a small string
  check (`hasTagKey`), because depguard's `library-no-reflect` list bans `reflect` in every
  non-test file outside `cmd/`.
- **`secretfield` file layout.** The analyzer is split into four files, one per check plus the
  entry point (`secretfield.go`, `unexported.go`, `percentp.go`, `config.go`), because a single
  file was hard to review.
- **The D59 note goes on Phase 3's `viperdefault` item** (Task 10), per design D90.
- **UP-19's Phase 5 wording moves in Task 10**, per design D89. Design §12 says slice 3d adds UP-19's call-site
  clause to Phase 5, but Phase 5 already lists "`Must*` naming and call sites (UP-19)". Since
  `libpanic` enforces the naming clause from this slice on, Task 10 rewrites that entry to the
  call-site clause alone. Slice 3d has nothing left to add for UP-19.
- **Verified before writing.** Every file in this plan was built in a scratch copy of `main` at
  `c07659a`. The branch base, `df5dc4d`, differs from it only in the design document. With all ten tasks applied, `task ci` passed there, the upstream golden had 217
  lines, and the churn numbers below were measured.

## Plan gate 1 dispositions

Plan gate 1 (sr-eng-review, on `e824def`) reproduced all ten tasks: `task ci` passed after each
one, the golden reached 217, and churn matched. Its findings, and what this revision did:

| Finding | Disposition |
|---|---|
| B1: the RTK hook (rtk 0.50.0) rewrites every line of a Run block, so `go test`'s `Expected:` never appears | Every command line is now `rtk proxy …`, and pipes are `rtk proxy sh -c "…"`. The Global Constraints text is corrected. Verified: `rtk rewrite` leaves such a block unchanged, and `rtk proxy go test` prints the raw `ok  	…` / `FAIL` lines |
| B2: `libpanic`'s package-level initializer exemption can never fire | jacaudi: dropped (design D85). A panicking package-level IIFE is reported, and the fixture proves it (`var pattern = func() … { … panic … }()`) |
| S1: Task 3 has no red step | Task 3 now starts with `snippetenums_test.go`, which fails on the pre-edit snippets (`json.Marshal(ready) = 1`) and passes after |
| S2: the failure rule omits design §9.2's "line already ends in a comment" rule | Added to Global Constraints, Failure and rollback |
| S3: missing negative cases | Added: `cobravar` struct field, map and func; `enumtext` computed unit and a `package main` enum (D86), with the single-method wants anchored on `;`; `strenumcodec` codec in a `_test.go`; `srvtimeout` assignment after construction; `secretfield` suffixes `hash`/`sealed`/`ref`/`uri`/`path`/`endpoint`/`env`, `%*p`, a non-constant format, a `*Secret` field and an embedded config field; `enumident` alias and `var` declarations |
| S4: undocumented divergences | Recorded under Plan-level rulings: `enumident` verbatim move and test form, test layout, D59 note placement, the churn scratch path. GS-34/GS-49 cells now match design §9.4 verbatim. `secretfield` now checks embedded fields, as design §5.5 says ("each of its fields") |
| S5: churn surprises unexplained | stormglass's `enumtext` hit is gone (D86: `package main` skipped). The `oidctest` `libpanic` hits are kept (D87) and named in Task 9's commit body |
| Minors | `churn.sh` extracts to a temp directory and moves it into place, with its cache under the scratch root; `EnumType`'s redundant guard is removed (a verbatim move); the README layout block is realigned for `internal/cobraident/`; the RULES header reads "A (…), B (…) and C (…)"; `srvtimeout` drops its unreachable positional branch; `looksSecret` uses `slices.ContainsFunc`; the shared recover walk for slice 3c is D88 |

Re-verified after the revision, on the scratch copy: all ten tasks applied, `task ci` exit 0,
golden 217, churn equal to every `Expected:`.

---

### Task 1: `internal/enumident` extracted from `enumstringer` (design §5.0, D65)

Kind: refactor

**Files:**
- Create: `internal/enumident/doc.go`, `internal/enumident/enumident.go`, `internal/enumident/enumident_test.go`, `internal/enumident/testdata/a/go.mod`, `internal/enumident/testdata/a/a.go`
- Modify: `analyzers/enumstringer/enumstringer.go`

**A/B note for the controller:** this refactor intends no behaviour change. `enumstringer`
reports exactly what it did before; its existing tests are the proof.

**Interfaces:**
- Consumes: nothing.
- Produces, in package `github.com/jacaudi/tricorder/internal/enumident`:
  - `enumident.EnumType(pass *analysis.Pass, gd *ast.GenDecl) *types.TypeName`, which returns the
    enum's type name for a sequential iota group of at least two constants of one package-local
    named integer type, and nil otherwise.

- [ ] **Step 1: Write the failing test.** Create `internal/enumident/enumident_test.go`:

```go
package enumident

import (
	"go/ast"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportEnums reports every type EnumType finds, so analysistest can check
// the D30 detection directly. It passes every GenDecl, so the fixture's var
// and type declarations prove EnumType ignores them.
var reportEnums = &analysis.Analyzer{
	Name: "reportenums",
	Doc:  "reports every sequential iota enum type enumident.EnumType finds",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			for _, decl := range f.Decls {
				gd, ok := decl.(*ast.GenDecl)
				if !ok {
					continue
				}
				if tn := EnumType(pass, gd); tn != nil {
					pass.Reportf(tn.Pos(), "enum %s", tn.Name())
				}
			}
		}
		return nil, nil
	},
}

func TestEnumType(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportEnums, "./...")
}
```

Create `internal/enumident/testdata/a/go.mod`:

```
module a

go 1.26
```

Create `internal/enumident/testdata/a/a.go`:

```go
package a

import "time"

type Status int // want `enum Status`

const (
	Active Status = iota
	Destroying
)

type Phase uint8 // want `enum Phase`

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
	_           = iota
	KB ByteSize = 1 << (10 * iota)
	MB
)

type Unit int

const (
	UnitA Unit = 1 << (10 * (iota + 1))
	UnitB
)

type Single int

const OnlyOne Single = iota

type Port int

const (
	HTTP  Port = 80
	HTTPS Port = 443
)

type Name string

const (
	Alpha Name = "alpha"
	Beta  Name = "beta"
)

const (
	Short time.Duration = iota
	Long
)

type Mode int // want `enum Mode`

type modeAlias = Mode

const (
	ModeA modeAlias = iota
	ModeB
)

var VarA, VarB Status = 0, 1
```

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy go test -count=1 ./internal/enumident/
```
Expected: a failure whose output contains `no non-test Go files` and `FAIL`.

- [ ] **Step 3: Implement the package.** Create `internal/enumident/doc.go`:

```go
// Package enumident detects sequential iota enum types (design D30), for the
// analyzers that check them.
package enumident
```

Create `internal/enumident/enumident.go`:

```go
package enumident

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

// EnumType returns the enum's type name when gd is a sequential iota group
// (first value exactly iota or iota + <int literal>) of at least two
// constants of one package-local named integer type. Otherwise nil.
func EnumType(pass *analysis.Pass, gd *ast.GenDecl) *types.TypeName {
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
```

- [ ] **Step 4: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy go test -count=1 ./internal/enumident/
```
Expected: `ok  	github.com/jacaudi/tricorder/internal/enumident`.

- [ ] **Step 5: Switch `enumstringer` to the helper.** Replace the whole of
`analyzers/enumstringer/enumstringer.go` with:

```go
package enumstringer

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/enumident"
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
			tn := enumident.EnumType(pass, gd)
			if tn == nil || reported[tn] || hasString(tn) {
				continue
			}
			reported[tn] = true
			pass.Reportf(tn.Pos(), "enum type %s has no String method; implement fmt.Stringer (go-standards §4.2)", tn.Name())
		}
	}
	return nil, nil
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

- [ ] **Step 6: Run the enumstringer tests and the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy go test -count=1 ./analyzers/enumstringer/ ./internal/enumident/
rtk proxy task ci
```
Expected: both packages print `ok`, and `task ci` exits 0: its last line contains
`ok  	github.com/jacaudi/tricorder/e2e`, and no line contains `task: Failed to run task`.

- [ ] **Step 7: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy git add internal/enumident analyzers/enumstringer/enumstringer.go
rtk proxy git commit -m "refactor(enumident): extract enumstringer's D30 iota enum detection" -m "Phase 3 design D65: enumtext needs the same detection, so it moves to internal/enumident. enumstringer's behaviour is unchanged." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `refactor(enumident): extract enumstringer's D30 iota enum detection`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 2: `internal/cobraident`, and `cobrarune` on it (design §5.0, D65)

Kind: refactor

**Files:**
- Create: `internal/cobraident/doc.go`, `internal/cobraident/cobraident.go`, `internal/cobraident/cobraident_test.go`, `internal/cobraident/testdata/src/github.com/spf13/cobra/cobra.go`, `internal/cobraident/testdata/src/helpers/helpers.go`, `internal/cobraident/testdata/src/a/a.go`
- Modify: `analyzers/cobrarune/cobrarune.go`

**A/B note for the controller:** this refactor intends no behaviour change. `cobrarune`'s
`isCommand` becomes `cobraident.IsCommand`, which is the same `typeident.IsOrPtr` call.

**Interfaces:**
- Consumes: `typeident.IsOrPtr` (existing).
- Produces, in package `github.com/jacaudi/tricorder/internal/cobraident`:
  - `cobraident.IsCommand(t types.Type) bool`
  - `cobraident.IsHandlerField(name string) bool`
  - `cobraident.Handlers(pass *analysis.Pass, files []*ast.File) []*ast.BlockStmt`

  Slice 3b's `cobraout` and `cobractx` use `Handlers`.

- [ ] **Step 1: Write the failing test.** Create `internal/cobraident/cobraident_test.go`:

```go
package cobraident

import (
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportHandlers reports the opening brace of every body Handlers returns,
// so analysistest can check the resolution and the deduplication.
var reportHandlers = &analysis.Analyzer{
	Name: "reporthandlers",
	Doc:  "reports every handler body cobraident.Handlers finds",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, body := range Handlers(pass, pass.Files) {
			pass.Reportf(body.Lbrace, "handler")
		}
		return nil, nil
	},
}

func TestHandlers(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), reportHandlers, "a")
}

func TestIsHandlerField(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{name: "Run", want: true},
		{name: "RunE", want: true},
		{name: "PreRun", want: true},
		{name: "PreRunE", want: true},
		{name: "PostRun", want: true},
		{name: "PostRunE", want: true},
		{name: "PersistentPreRun", want: true},
		{name: "PersistentPreRunE", want: true},
		{name: "PersistentPostRun", want: true},
		{name: "PersistentPostRunE", want: true},
		{name: "ValidArgsFunction", want: false},
		{name: "Use", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsHandlerField(tt.name); got != tt.want {
				t.Errorf("IsHandlerField(%q) = %t, want %t", tt.name, got, tt.want)
			}
		})
	}
}
```

Create `internal/cobraident/testdata/src/github.com/spf13/cobra/cobra.go`:

```go
// Package cobra is a minimal stub of github.com/spf13/cobra for tests.
package cobra

// Command mirrors the cobra.Command fields the helpers inspect.
type Command struct {
	Use                string
	Run                func(cmd *Command, args []string)
	RunE               func(cmd *Command, args []string) error
	PreRunE            func(cmd *Command, args []string) error
	PersistentPreRunE  func(cmd *Command, args []string) error
	PersistentPostRunE func(cmd *Command, args []string) error
	ValidArgsFunction  func(cmd *Command, args []string) []string
}
```

Create `internal/cobraident/testdata/src/helpers/helpers.go`:

```go
// Package helpers declares a handler in another package, which Handlers skips.
package helpers

import "github.com/spf13/cobra"

// Run is a handler declared outside the package under analysis.
func Run(cmd *cobra.Command, args []string) error { return nil }
```

Create `internal/cobraident/testdata/src/a/a.go`:

```go
package a

import (
	"helpers"

	"github.com/spf13/cobra"
)

type app struct{}

func (app) run(cmd *cobra.Command, args []string) error { // want `handler`
	return nil
}

func shared(cmd *cobra.Command, args []string) error { // want `handler`
	return nil
}

func newRootCmd() *cobra.Command {
	var a app
	return &cobra.Command{
		Use:               "root",
		RunE:              a.run,
		PersistentPreRunE: shared,
		PreRunE: func(cmd *cobra.Command, args []string) error { // want `handler`
			return nil
		},
		PersistentPostRunE: helpers.Run,
		ValidArgsFunction: func(cmd *cobra.Command, args []string) []string {
			return nil
		},
	}
}

func newSubCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "sub"}
	cmd.RunE = shared
	cmd.Run = func(cmd *cobra.Command, args []string) {} // want `handler`
	return cmd
}

type other struct{ RunE func() error }

func notCobra() {
	o := other{RunE: func() error { return nil }}
	o.RunE = nil
	_ = o
}
```

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy go test -count=1 ./internal/cobraident/
```
Expected: a failure whose output contains `no non-test Go files` and `FAIL`.

- [ ] **Step 3: Implement the package.** Create `internal/cobraident/doc.go`:

```go
// Package cobraident identifies cobra commands and their handler functions,
// for the analyzers that check them.
package cobraident
```

Create `internal/cobraident/cobraident.go`:

```go
package cobraident

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/typeident"
)

// IsCommand reports whether t is cobra.Command or *cobra.Command.
func IsCommand(t types.Type) bool {
	return typeident.IsOrPtr(t, "github.com/spf13/cobra", "Command")
}

// IsHandlerField reports whether name is a cobra.Command field that holds a
// handler function.
func IsHandlerField(name string) bool {
	switch name {
	case "Run", "RunE",
		"PreRun", "PreRunE",
		"PostRun", "PostRunE",
		"PersistentPreRun", "PersistentPreRunE",
		"PersistentPostRun", "PersistentPostRunE":
		return true
	default:
		return false
	}
}

// Handlers returns the bodies of the handler functions set on cobra commands
// in files, each once, in the order they are found. A handler is a function
// literal, or a function or method declared in files, assigned to a handler
// field in a cobra.Command literal or by x.<Field> = v. Handlers declared in
// other packages are skipped.
func Handlers(pass *analysis.Pass, files []*ast.File) []*ast.BlockStmt {
	decls := funcDecls(pass, files)
	seen := map[*ast.BlockStmt]bool{}
	var bodies []*ast.BlockStmt
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			for _, v := range handlerValues(pass, n) {
				body := handlerBody(pass, decls, v)
				if body != nil && !seen[body] {
					seen[body] = true
					bodies = append(bodies, body)
				}
			}
			return true
		})
	}
	return bodies
}

// funcDecls maps each function and method declared in files to its
// declaration.
func funcDecls(pass *analysis.Pass, files []*ast.File) map[*types.Func]*ast.FuncDecl {
	decls := map[*types.Func]*ast.FuncDecl{}
	for _, f := range files {
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			if fn, ok := pass.TypesInfo.Defs[fd.Name].(*types.Func); ok {
				decls[fn] = fd
			}
		}
	}
	return decls
}

// handlerValues returns the values n assigns to cobra.Command handler
// fields: the handler keys of a command literal, or the right-hand sides of
// x.<Field> = v assignments to a command.
func handlerValues(pass *analysis.Pass, n ast.Node) []ast.Expr {
	var values []ast.Expr
	switch n := n.(type) {
	case *ast.CompositeLit:
		if !IsCommand(pass.TypesInfo.TypeOf(n)) {
			return nil
		}
		for _, elt := range n.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			if key, ok := kv.Key.(*ast.Ident); ok && IsHandlerField(key.Name) {
				values = append(values, kv.Value)
			}
		}
	case *ast.AssignStmt:
		if len(n.Lhs) != len(n.Rhs) {
			return nil
		}
		for i, lhs := range n.Lhs {
			sel, ok := lhs.(*ast.SelectorExpr)
			if ok && IsHandlerField(sel.Sel.Name) && IsCommand(pass.TypesInfo.TypeOf(sel.X)) {
				values = append(values, n.Rhs[i])
			}
		}
	}
	return values
}

// handlerBody returns the body of the function v denotes, or nil when v is
// not a function literal or a function declared in decls.
func handlerBody(pass *analysis.Pass, decls map[*types.Func]*ast.FuncDecl, v ast.Expr) *ast.BlockStmt {
	var id *ast.Ident
	switch v := ast.Unparen(v).(type) {
	case *ast.FuncLit:
		return v.Body
	case *ast.Ident:
		id = v
	case *ast.SelectorExpr:
		id = v.Sel
	default:
		return nil
	}
	fn, ok := pass.TypesInfo.Uses[id].(*types.Func)
	if !ok {
		return nil
	}
	if fd, ok := decls[fn.Origin()]; ok {
		return fd.Body
	}
	return nil
}
```

- [ ] **Step 4: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy go test -count=1 ./internal/cobraident/
```
Expected: `ok  	github.com/jacaudi/tricorder/internal/cobraident`.

- [ ] **Step 5: Switch `cobrarune` to the helper.** Replace the whole of
`analyzers/cobrarune/cobrarune.go` with:

```go
package cobrarune

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/cobraident"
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
	if !cobraident.IsCommand(pass.TypesInfo.TypeOf(lit)) {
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
		if cobraident.IsCommand(pass.TypesInfo.TypeOf(sel.X)) {
			pass.Reportf(sel.Pos(), message)
		}
	}
}
```

- [ ] **Step 6: Run the cobrarune tests and the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy go test -count=1 ./analyzers/cobrarune/ ./internal/cobraident/
rtk proxy task ci
```
Expected: both packages print `ok`, and `task ci` exits 0, with no `task: Failed to run task` line.

- [ ] **Step 7: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy git add internal/cobraident analyzers/cobrarune/cobrarune.go
rtk proxy git commit -m "refactor(cobraident): single-source the cobra command type and handler fields" -m "Phase 3 design D65: cobravar, persistflag, cobrahelp, cobraout and cobractx need the same cobra.Command identity, and cobraout/cobractx need its handler bodies. cobrarune now calls cobraident.IsCommand; its behaviour is unchanged." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `refactor(cobraident): single-source the cobra command type and handler fields`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 3: Slice-3a text (design §10.1–§10.5, §10.7, §10.8, §9.5, §12)

**Files:**
- Create: `snippetenums_test.go`
- Modify: `docs/proposed/go-standards.md`, `docs/proposed/12-factor-go-mapping.md`,
  `docs/proposed/snippets/core/errors.go`, `docs/proposed/snippets/core/zz_stubs.go`,
  `docs/proposed/snippets/health/health.go`, `config/golangci.yml`, `RULES.md`, `README.md`,
  `docs/designs/2026-09-27-go-tricorder-design.md`

**Interfaces:**
- Consumes: nothing.
- Produces: the enum text pairs on `ValidationIssueType`, `health.State` and the
  `LifecycleStatus` stub. Task 5's `enumtext` depends on them, so that go-tricorder's own lint
  stays at 0.

**Test note:** the observable behaviour this task adds is the snippets' new `MarshalText` and
`UnmarshalText` methods. `snippetenums_test.go` proves them, and it goes red first. It lives in
the root package because `docs_test.go` requires `doc:begin`/`doc:end` markers in every snippet
`.go` file except `doc.go` and `zz_stubs.go`. The document text itself is proven by
`TestSnippetsAppearVerbatimInProposedStandards`.

- [ ] **Step 1: Write the failing test.** Create `snippetenums_test.go`:

```go
package tricorder

import (
	"encoding/json"
	"testing"

	"github.com/jacaudi/tricorder/docs/proposed/snippets/core"
	"github.com/jacaudi/tricorder/docs/proposed/snippets/health"
)

// TestSnippetEnumsMarshalAsNames proves go-standards §4.2 in its own reference
// code: the snippets' iota enums marshal to their names, as values and as map
// keys (Phase 3 design §10.4, §10.5).
func TestSnippetEnumsMarshalAsNames(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  string
	}{
		{name: "health_state", value: health.Ready, want: `"ready"`},
		{name: "validation_issue_type", value: core.MissingDependency, want: `"missing_dependency"`},
		{name: "lifecycle_status_stub", value: core.Active, want: `"active"`},
		{name: "map_key", value: map[health.State]health.State{health.Ready: health.Draining}, want: `{"ready":"draining"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.value)
			if err != nil {
				t.Fatalf("json.Marshal(%v) error = %v", tt.value, err)
			}
			if string(got) != tt.want {
				t.Errorf("json.Marshal(%v) = %s, want %s", tt.value, got, tt.want)
			}
		})
	}
}

// TestSnippetEnumsRejectBadText proves the snippets' text methods reject an
// out-of-range value and an unknown name (go-standards §4.2).
func TestSnippetEnumsRejectBadText(t *testing.T) {
	tests := []struct {
		name string
		run  func() error
	}{
		{name: "marshal_out_of_range_state", run: func() error {
			_, err := json.Marshal(health.State(99))
			return err
		}},
		{name: "marshal_out_of_range_issue_type", run: func() error {
			_, err := json.Marshal(core.ValidationIssueType(99))
			return err
		}},
		{name: "unmarshal_unknown_state", run: func() error {
			var s health.State
			return json.Unmarshal([]byte(`"bogus"`), &s)
		}},
		{name: "unmarshal_unknown_issue_type", run: func() error {
			var v core.ValidationIssueType
			return json.Unmarshal([]byte(`"bogus"`), &v)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.run(); err == nil {
				t.Errorf("%s: error = nil, want an error", tt.name)
			}
		})
	}
}
```

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy go test -count=1 -run 'TestSnippetEnums' .
```
Expected: `FAIL`. The output contains
`json.Marshal(ready) = 1, want "ready"` and `json.Marshal(map[ready:draining]) = {"1":2}, want {"ready":"draining"}`.
This is the int wire format that §4.2 forbids.

- [ ] **Step 3: Write the edit script.** With an editing tool, create
`/tmp/go-tricorder-phase3a/task3_edits.py` with exactly this content:

```python
"""Phase 3 slice 3a, Task 3: apply the design §10 text edits exactly once each.

Run from the repository root. All edits are staged in memory first. Each one
requires its anchor exactly once and its new text not yet present; if any edit
fails, no file is written, so a second run or a drifted file changes nothing.
"""
import pathlib
import sys

errors = []
staged = {}


def text(path):
    if path not in staged:
        staged[path] = pathlib.Path(path).read_text()
    return staged[path]


def edit(path, old, new):
    s = text(path)
    n = s.count(old)
    if n != 1:
        errors.append(f"{path}: anchor found {n} times, want 1:\n{old[:120]!r}")
        return
    if new in s:
        errors.append(f"{path}: new text already present (already applied?):\n{new[:120]!r}")
        return
    staged[path] = s.replace(old, new, 1)


GS = "docs/proposed/go-standards.md"

# §10.1 §4.2 iota enums.
edit(GS,
"- Implement `MarshalJSON` / `UnmarshalJSON` if the type appears in serialized output. JSON must use the string form, not the int.\n",
"- Implement `encoding.TextMarshaler` and `encoding.TextUnmarshaler` (`MarshalText` / `UnmarshalText`), not `MarshalJSON` / `UnmarshalJSON`. One pair is used by `encoding/json` for values and map keys (so also by `sigs.k8s.io/yaml`, which goes through JSON), by both slog handlers, by `flag.TextVar` / `pflag.TextVar`, and by Viper through §10's `TextUnmarshallerHookFunc`. Every encoding carries the name, never the int. Exported iota enums always implement both (enforced by tricorder `enumtext`). `MarshalText` rejects values outside the declared range, and `UnmarshalText` rejects unknown names; see [Appendix A](#appendix-a-iota-enum-reference).\n"
"- Adding the pair to an enum that is already serialized changes its wire format from the int to the name. Data stored as ints needs a migration, during which `UnmarshalText` may also accept the decimal form.\n")

# §10.2 §4.3 string enums.
edit(GS,
"String enums marshal to JSON correctly by default — do not add custom `MarshalJSON` / `UnmarshalJSON` unless you need to reject unknown values on decode.",
"String enums marshal correctly by default in every encoding — do not add `MarshalText` or `MarshalJSON`. Add `UnmarshalText` only when decoding must reject unknown values.")
edit(GS,
"- Do **not** implement `MarshalJSON` / `UnmarshalJSON` unless the type needs custom validation during deserialization.\n",
"- Do **not** implement `MarshalText`, `MarshalJSON` or `UnmarshalJSON` (enforced by tricorder `strenumcodec`). Validate with `UnmarshalText`, which `encoding/json`, Viper's `TextUnmarshallerHookFunc` (§10) and `flag.TextVar` all call.\n")

# §10.3 Appendix A (4-space indentation, as the document's appendix code uses).
edit(GS,
"package core\n\nimport \"context\"\n",
"package core\n\nimport (\n    \"context\"\n    \"fmt\"\n)\n")
edit(GS,
"\n// Mutability describes how a field can be changed after creation.\n",
"""
// MarshalText encodes the status as its name, so every encoding carries the
// string form (§4.2).
func (s LifecycleStatus) MarshalText() ([]byte, error) {
    if s < StatusUnknown || s > Tainted {
        return nil, fmt.Errorf("invalid lifecycle status %d", int(s))
    }
    return []byte(s.String()), nil
}

// UnmarshalText decodes a status name and rejects unknown names.
func (s *LifecycleStatus) UnmarshalText(text []byte) error {
    for c := range Tainted + 1 {
        if c.String() == string(text) {
            *s = c
            return nil
        }
    }
    return fmt.Errorf("unknown lifecycle status %q", text)
}

// Mutability describes how a field can be changed after creation.
""")
edit(GS,
"\n// ResourceRef is a reference to a resource by type and name.\n",
"""
// MarshalText encodes the mutability as its name (§4.2).
func (m Mutability) MarshalText() ([]byte, error) {
    if m < Mutable || m > Computed {
        return nil, fmt.Errorf("invalid mutability %d", int(m))
    }
    return []byte(m.String()), nil
}

// UnmarshalText decodes a mutability name and rejects unknown names.
func (m *Mutability) UnmarshalText(text []byte) error {
    for c := range Computed + 1 {
        if c.String() == string(text) {
            *m = c
            return nil
        }
    }
    return fmt.Errorf("unknown mutability %q", text)
}

// ResourceRef is a reference to a resource by type and name.
""")

# §10.4 Appendix B: document text and snippet (tabs; the snippet region is pinned verbatim).
VALIDATION_PAIR = """// MarshalText encodes the issue type as its name, so every encoding carries
// the string form (§4.2).
func (t ValidationIssueType) MarshalText() ([]byte, error) {
\tif t < CyclicDependency || t > InvalidConfiguration {
\t\treturn nil, fmt.Errorf("invalid validation issue type %d", int(t))
\t}
\treturn []byte(t.String()), nil
}

// UnmarshalText decodes an issue type name and rejects unknown names.
func (t *ValidationIssueType) UnmarshalText(text []byte) error {
\tfor c := range InvalidConfiguration + 1 {
\t\tif c.String() == string(text) {
\t\t\t*t = c
\t\t\treturn nil
\t\t}
\t}
\treturn fmt.Errorf("unknown validation issue type %q", text)
}

"""
ANCHOR_B = "// Error lists every issue, one per line when there is more than one.\n"
edit(GS, ANCHOR_B, VALIDATION_PAIR + ANCHOR_B)
edit("docs/proposed/snippets/core/errors.go", ANCHOR_B, VALIDATION_PAIR + ANCHOR_B)

edit("docs/proposed/snippets/core/zz_stubs.go", "package core\n", "package core\n\nimport \"fmt\"\n")
STUB = "docs/proposed/snippets/core/zz_stubs.go"
stub = text(STUB)
if "func (s LifecycleStatus) MarshalText" in stub:
    errors.append("zz_stubs.go already has MarshalText")
else:
    staged[STUB] = stub.rstrip("\n") + ("""

// MarshalText encodes the status as its name.
func (s LifecycleStatus) MarshalText() ([]byte, error) {
\tif s < StatusUnknown || s > Destroying {
\t\treturn nil, fmt.Errorf("invalid lifecycle status %d", int(s))
\t}
\treturn []byte(s.String()), nil
}

// UnmarshalText decodes a status name and rejects unknown names.
func (s *LifecycleStatus) UnmarshalText(text []byte) error {
\tfor c := range Destroying + 1 {
\t\tif c.String() == string(text) {
\t\t\t*s = c
\t\t\treturn nil
\t\t}
\t}
\treturn fmt.Errorf("unknown lifecycle status %q", text)
}
""")

# §10.5 §13 health snippet: document text and snippet.
STATE_PAIR = """// MarshalText encodes the state as its name, so every encoding carries the
// string form (§4.2).
func (s State) MarshalText() ([]byte, error) {
\tif s < Starting || s > Stopped {
\t\treturn nil, fmt.Errorf("invalid state %d", int(s))
\t}
\treturn []byte(s.String()), nil
}

// UnmarshalText decodes a state name and rejects unknown names.
func (s *State) UnmarshalText(text []byte) error {
\tfor c := range Stopped + 1 {
\t\tif c.String() == string(text) {
\t\t\t*s = c
\t\t\treturn nil
\t\t}
\t}
\treturn fmt.Errorf("unknown state %q", text)
}

"""
ANCHOR_H = "// Checker serves liveness and readiness probes from the current State.\n"
edit(GS, ANCHOR_H, STATE_PAIR + ANCHOR_H)
edit("docs/proposed/snippets/health/health.go", ANCHOR_H, STATE_PAIR + ANCHOR_H)

# §10.7 §10 Viper pattern.
edit(GS,
"**Viper pattern (file + env).** Use a `viper.New()` instance in `cmd/`, never the global `viper.*` functions (forbidigo), and pass the typed struct down:",
"**Viper pattern (file + env).** Use a viper instance in `cmd/`, created with `viper.NewWithOptions(viper.ExperimentalBindStruct())`, never the global `viper.*` functions (forbidigo), and pass the typed struct down:")
edit(GS,
"```go\nv := viper.New()\n",
"```go\n// ExperimentalBindStruct makes Unmarshal read every struct key from the environment, even\n// one with no default; plain viper.New() silently drops env-only keys (verified, v1.21.0).\nv := viper.NewWithOptions(viper.ExperimentalBindStruct())\n")
edit(GS,
"v.SetDefault(\"port\", 8080)       // every key needs a default or BindEnv:\nv.SetDefault(\"db.host\", \"\")      // AutomaticEnv + Unmarshal silently drops unknown keys\n",
"v.SetDefault(\"port\", 8080) // defaults only for keys that have one\n")
edit(GS,
"\nPrecedence is flags, then environment, then the config file, then defaults.\n",
"\n`ExperimentalBindStruct` is marked experimental upstream (introduced in v1.18, a runtime option since v1.20). If a release renames or removes it, the build fails loudly; the `viper_bind_struct` build tag enables the same behaviour. Keep one config test that sets an env-only nested key (no default, no config file) and asserts it decodes, so a change in behaviour also fails loudly.\n\nPrecedence is flags, then environment, then the config file, then defaults.\n")

# §10.8 §4.5, §13.1, §15.2.
edit(GS,
"Return errors instead. (Effective Go #panic agrees that \"real library functions should avoid panic\".)",
"Return errors instead. (Enforced by tricorder `libpanic`; a function that recovers the panic itself is exempt.) Google's best practices also allow panics for internal invariants and API misuse (`panic(\"unreachable\")`); this standard does not exempt them automatically. Mark a genuine invariant with `//nolint:tricorder // libpanic: invariant <why>`. (Effective Go #panic agrees that \"real library functions should avoid panic\".)")
edit(GS,
"```\n\n### 13.2 Health check state machine\n",
"```\n\nKeep all four timeouts on every `http.Server` (tricorder `srvtimeout`). A handler that streams, or accepts a large upload, extends its own deadline with `http.NewResponseController(w).SetWriteDeadline(time.Time{})` or `SetReadDeadline`, instead of the server dropping the timeout for everyone.\n\n### 13.2 Health check state machine\n")
edit(GS,
"(planned tricorder rule `secretfield`, which should also flag `%p` on a `Secret`).\n",
"(tricorder `secretfield`, which also flags `%p` on a `Secret`, and a `string` or `[]byte` field in a config struct — one with `mapstructure` tags — whose name says password, secret, token, API key, private key or credential).\n\n"
"gosec G117 reports an exported `Secret` field when its struct is JSON- or YAML-marshaled, even though `Secret.MarshalJSON` redacts it, because G117 checks for a marshaler only on the outer type. Suppress it on the marshal call: `//nolint:gosec // G117: Secret redacts itself`.\n")

# D77: the 12-factor mapping.
TF = "docs/proposed/12-factor-go-mapping.md"
edit(TF,
"A `viper.New()` instance: `SetEnvPrefix()` + `SetEnvKeyReplacer()` + `AutomaticEnv()`, a `SetDefault()` for **every** key, optional config file, `Unmarshal()` → typed struct. Validate at startup, fail fast.",
"A viper instance (`viper.NewWithOptions(viper.ExperimentalBindStruct())`): `SetEnvPrefix()` + `SetEnvKeyReplacer()` + `AutomaticEnv()`, a `SetDefault()` for keys that have a default, optional config file, `Unmarshal()` → typed struct. Validate at startup, fail fast.")
edit(TF,
"- **III. Config** — Go has no built-in config framework. Use a Viper instance with env-var binding and typed structs, and give every key a `SetDefault` (or `BindEnv`): `AutomaticEnv` + `Unmarshal` silently drops env-only keys Viper does not already know (verified on v1.21.0). Validate all required values at startup (§15.3) — a misconfigured service should never start.",
"- **III. Config** — Go has no built-in config framework. Use a Viper instance created with `viper.NewWithOptions(viper.ExperimentalBindStruct())`, env-var binding and typed structs; with BindStruct, `Unmarshal` reads every struct key from the environment even without a default (plain `viper.New()` silently drops env-only keys; verified on v1.21.0). Validate all required values at startup (§15.3) — a misconfigured service should never start.")
edit(TF,
"    v := viper.New() // never the global viper.* functions\n",
"    v := viper.NewWithOptions(viper.ExperimentalBindStruct()) // never the global viper.* functions; BindStruct keeps env-only keys\n")
edit(TF,
"    // Every key needs a default (or BindEnv), or APP_* overrides are silently dropped.\n    v.SetDefault(\"port\", 8080)\n    v.SetDefault(\"database_url\", \"\")\n    v.SetDefault(\"api_key\", \"\")\n    v.SetDefault(\"log_level\", \"info\")\n",
"    // Defaults only for keys that have one; BindStruct already reads env-only keys.\n    v.SetDefault(\"port\", 8080)\n    v.SetDefault(\"log_level\", \"info\")\n")

# D77: the forbidigo global-viper message.
edit("config/golangci.yml",
"          msg: use a viper.New() instance, not global viper state (go-standards §10, D13)\n",
"          msg: use a viper instance (viper.NewWithOptions), not global viper state (go-standards §10, D13)\n")

# §9.5 RULES.md header, GS-27, GS-34, GS-49.
edit("RULES.md",
"`docs/designs/2026-09-27-go-tricorder-design.md` (D1–D42)\nand `docs/designs/2026-09-28-go-tricorder-phase2-design.md` (D43–D56).\n",
"`docs/designs/2026-09-27-go-tricorder-design.md` (D1–D42),\n`docs/designs/2026-09-28-go-tricorder-phase2-design.md` (D43–D56) and\n`docs/designs/2026-09-28-go-tricorder-phase3-design.md` (D57–D91).\n")
edit("RULES.md",
"| forbidigo `^slog\\.(Info\\\\|Warn\\\\|Error)(Context)?$` and `^slog\\.Logger\\.…`, with `cmd/` excluded | PARTIAL | P3 |\n",
"| forbidigo `^slog\\.(Info\\\\|Warn\\\\|Error)(Context)?$` and `^slog\\.Logger\\.…`, with `cmd/` excluded | PARTIAL | P5 |\n")
edit("RULES.md",
"| GS-34 | goleak in packages that start goroutines | go-standards §8.6 | — | GAP | P3 |\n",
"| GS-34 | goleak in packages that start goroutines | go-standards §8.6 | goleak runs at test time; external test packages make it undecidable per package (D64) | NOT-STATIC | — |\n")
edit("RULES.md",
"| GS-49 | Every goroutine can be shut down | go-standards §13 | goleak at runtime (§8.6) | GAP | P3 |\n",
"| GS-49 | Every goroutine can be shut down | go-standards §13 | — (see UP-61's P5 heuristic; runtime goleak §8.6) | GAP | P5 |\n")

# §12 README layout list and the Phase 1 design D42(1) amendment.
edit("README.md",
"""  analyzers/<rule>/   one go/analysis analyzer per rule
  internal/gover/     Go-version gate for idiom rules
  internal/scope/     which files a rule inspects (generated files never; tests per rule)
  internal/typeident/ named-type identity through aliases
  tricorder.go        All(): the registry; Select(): All minus disabled rules
  plugin/             golangci-lint module plugin "tricorder"
  config/             golangci.yml baseline, custom-gcl.yml template, fleet-floor snapshot
  e2e/                end-to-end tests through the real custom binary
  RULES.md            every rule: source, enforcer, status
  docs/               design, roadmap, research, proposed reference-doc corrections
""",
"""  analyzers/<rule>/    one go/analysis analyzer per rule
  internal/gover/      Go-version gate for idiom rules
  internal/scope/      which files a rule inspects (generated files never; tests per rule)
  internal/typeident/  named-type identity through aliases
  internal/enumident/  sequential iota enum detection (design D30)
  internal/cobraident/ cobra command and handler identification
  tricorder.go         All(): the registry; Select(): All minus disabled rules
  plugin/              golangci-lint module plugin "tricorder"
  config/              golangci.yml baseline, custom-gcl.yml template, fleet-floor snapshot
  e2e/                 end-to-end tests through the real custom binary
  RULES.md             every rule: source, enforcer, status
  docs/                design, roadmap, research, proposed reference-doc corrections
""")
P1 = "docs/designs/2026-09-27-go-tricorder-design.md"
edit(P1,
"Analyzers depend only on `x/tools`, `internal/gover`, `internal/scope` and `internal/typeident` (D42; Phase 2 D43), never on each other.",
"Analyzers depend only on `x/tools`, `internal/gover`, `internal/scope`, `internal/typeident`, `internal/enumident` and `internal/cobraident` (D42; Phase 2 D43; Phase 3 D65), never on each other.")
edit(P1,
"(amended by Phase 2 D43) `internal/typeident`.",
"(amended by Phase 2 D43 and Phase 3 D65) `internal/typeident`, `internal/enumident` and `internal/cobraident`.")
edit(P1,
"  internal/typeident/          named-type identity through aliases (Phase 2 D43)\n",
"  internal/typeident/          named-type identity through aliases (Phase 2 D43)\n  internal/enumident/          sequential iota enum detection, D30 (Phase 3 D65)\n  internal/cobraident/         cobra command and handler identification (Phase 3 D65)\n")

if errors:
    print("\n".join(errors), file=sys.stderr)
    print("task3 edits NOT applied: no file was written", file=sys.stderr)
    sys.exit(1)
for path, content in staged.items():
    pathlib.Path(path).write_text(content)
print(f"task3 edits applied to {len(staged)} files")
```

- [ ] **Step 4: Apply the edits**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy uvx python /tmp/go-tricorder-phase3a/task3_edits.py
rtk proxy git diff --stat
```
Expected: `task3 edits applied to 9 files`, then a stat listing exactly these 9 files:
- `README.md`, `RULES.md`, `config/golangci.yml`;
- `docs/designs/2026-09-27-go-tricorder-design.md`;
- `docs/proposed/12-factor-go-mapping.md`, `docs/proposed/go-standards.md`;
- `docs/proposed/snippets/core/errors.go`, `docs/proposed/snippets/core/zz_stubs.go`,
  `docs/proposed/snippets/health/health.go`.

If it prints `task3 edits NOT applied`, report BLOCKED with the output. The script writes nothing
in that case.

- [ ] **Step 5: Run the tests and the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy go test -count=1 -run 'TestSnippet' .
rtk proxy task ci
```
Expected: `ok  	github.com/jacaudi/tricorder`, then `task ci` exits 0, and its output contains no `task: Failed to run task` line.

- [ ] **Step 6: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy git add snippetenums_test.go README.md RULES.md config/golangci.yml docs/designs/2026-09-27-go-tricorder-design.md docs/proposed
rtk proxy git commit -m "docs(standards): slice-3a go-standards text, snippets and rows" -m "Phase 3 design §10: TextMarshaler enums (§4.2, Appendices A and B, §13 health; snippetenums_test.go proves the snippets), string enums (§4.3), libpanic (§4.5), srvtimeout (§13.1), secretfield and G117 (§15.2), and the Viper BindStruct pattern (§10, 12-factor mapping, forbidigo message). RULES.md header, GS-27/GS-34/GS-49; README and Phase 1 design list the new internal packages (D65)." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `docs(standards): slice-3a go-standards text, snippets and rows`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 4: `cobravar` (design §5.1; GS-19)

**Files:**
- Create: `analyzers/cobravar/doc.go`, `analyzers/cobravar/cobravar.go`, `analyzers/cobravar/cobravar_test.go`, `analyzers/cobravar/testdata/src/a/a.go`, `analyzers/cobravar/testdata/src/a/a_test.go`, `analyzers/cobravar/testdata/src/github.com/spf13/cobra/cobra.go`, `e2e/testdata/current/cobravar.go`
- Modify: `tricorder.go`, `e2e/testdata/current/expected.txt`, `RULES.md`

**Interfaces:**
- Consumes: `cobraident.IsCommand` (Task 2), `scope.Files`.
- Produces: `cobravar.Analyzer` (name `cobravar`).

- [ ] **Step 1: Write the failing test.** Create `analyzers/cobravar/cobravar_test.go`:

```go
package cobravar_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/cobravar"
)

func TestCobravar(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), cobravar.Analyzer, "a")
}
```

Create `analyzers/cobravar/testdata/src/github.com/spf13/cobra/cobra.go`:

```go
// Package cobra is a minimal stub of github.com/spf13/cobra for tests.
package cobra

// Command mirrors the cobra.Command fields the fixtures set.
type Command struct {
	Use  string
	RunE func(cmd *Command, args []string) error
}
```

Create `analyzers/cobravar/testdata/src/a/a.go`:

```go
package a

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{Use: "root"} // want `package-level cobra command var rootCmd; build it in a newXxxCmd\(\) constructor`

var valueCmd cobra.Command // want `package-level cobra command var valueCmd`

var (
	firstCmd, secondCmd = &cobra.Command{}, &cobra.Command{} // want `var firstCmd` `var secondCmd`
)

type cmdAlias = cobra.Command

var aliasCmd *cmdAlias // want `package-level cobra command var aliasCmd`

var _ = &cobra.Command{Use: "blank"}

var allCmds []*cobra.Command

var useName = "root"

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{Use: useName}
	return cmd
}

type app struct {
	root *cobra.Command
}

var byName map[string]*cobra.Command

var newCmd func() *cobra.Command
```

Create `analyzers/cobravar/testdata/src/a/a_test.go`. analysistest loads it, and the rule must
skip it:

```go
package a

import "github.com/spf13/cobra"

var testCmd = &cobra.Command{Use: "test"}
```

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy go test -count=1 ./analyzers/cobravar/
```
Expected: a failure whose output contains `no non-test Go files` and `FAIL`.

- [ ] **Step 3: Implement.** Create `analyzers/cobravar/doc.go`:

```go
// Package cobravar reports a package-level cobra.Command variable
// (go-standards §6).
package cobravar
```

Create `analyzers/cobravar/cobravar.go`:

```go
package cobravar

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/cobraident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports package-level variables of type cobra.Command or
// *cobra.Command.
var Analyzer = &analysis.Analyzer{
	Name: "cobravar",
	Doc:  "reports a package-level cobra.Command variable (go-standards §6)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-cobravar",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.VAR {
				continue
			}
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for _, name := range vs.Names {
					obj := pass.TypesInfo.Defs[name]
					if name.Name == "_" || obj == nil || !cobraident.IsCommand(obj.Type()) {
						continue
					}
					pass.Reportf(name.Pos(), "package-level cobra command var %s; build it in a newXxxCmd() constructor (go-standards §6)", name.Name)
				}
			}
		}
	}
	return nil, nil
}
```

- [ ] **Step 4: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy go test -count=1 ./analyzers/cobravar/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/cobravar`.

- [ ] **Step 5: Register it, add its fixture, golden line and RULES rows.**
1. In `tricorder.go`:
   - insert the import line `	"github.com/jacaudi/tricorder/analyzers/cobravar"` directly
     after the line `	"github.com/jacaudi/tricorder/analyzers/cobrarune"`;
   - insert `		cobravar.Analyzer,` directly after `		cobrarune.Analyzer,`.
2. Create `e2e/testdata/current/cobravar.go`:

```go
package fixture

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{Use: "root"}
```

3. Replace the whole of `e2e/testdata/current/expected.txt` with:

```
benchloop: gated_test.go:6
chandir: chan.go:3
cobrarune: cobra.go:8
cobravar: cobravar.go:5
ctxname: ctx.go:5
ctxname: ctx.go:9
enumstringer: enum.go:4
httptimeout: net.go:9
newval: gated.go:7
nogoinctor: ctor.go:8
sprintfbytes: gated.go:11
tlsfloor: net.go:10
```

4. In `RULES.md`, insert this row directly above the line that starts
   `| <a id="tr-ctxname"></a>TR-ctxname |`:

```
| <a id="tr-cobravar"></a>TR-cobravar | Package-level `cobra.Command` / `*cobra.Command` var → build it in a `newXxxCmd()` constructor | go-standards §6; Phase 3 design §5.1 | tricorder `cobravar` | ENFORCED | P3 |
```

5. In `RULES.md`, replace the line

```
| GS-19 | `newXxxCmd()`, no global `var cmd` | go-standards §6 | gochecknoglobals (lost if `cmd/` is excluded) | PARTIAL | P3 |
```

   with

```
| GS-19 | `newXxxCmd()`, no global `var cmd` | go-standards §6 | tricorder `cobravar` | ENFORCED | P3 |
```

- [ ] **Step 6: Run the gate and check the golden**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected: `214 e2e/testdata/upstream/expected.txt`. `cobravar` fires on no upstream fixture,
so the golden is unchanged. If `task ci` fails in `TestUpstreamCatalogueMatchesExpected`, apply
the Global Constraints' failure rule.

- [ ] **Step 7: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy bash /tmp/go-tricorder-phase3a/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a cobravar
```
Expected: three lines ending `cobravar=0`, for stormglass, fleet-cli and diyddns.

- [ ] **Step 8: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy git add analyzers/cobravar tricorder.go e2e/testdata/current/cobravar.go e2e/testdata/current/expected.txt RULES.md
rtk proxy git commit -m "feat(cobravar): report package-level cobra.Command vars" -m "Phase 3 design §5.1; GS-19 now ENFORCED. Churn: stormglass 0, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(cobravar): report package-level cobra.Command vars`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 5: `enumtext` (design §5.2; GS-6; D62, D78, D86)

**Files:**
- Create: `analyzers/enumtext/doc.go`, `analyzers/enumtext/enumtext.go`, `analyzers/enumtext/enumtext_test.go`, `analyzers/enumtext/testdata/a/go.mod`, `analyzers/enumtext/testdata/a/a.go`, `analyzers/enumtext/testdata/a/a_test.go`, `analyzers/enumtext/testdata/a/cmd/tool/main.go`, `e2e/testdata/current/enumtext.go`
- Modify: `tricorder.go`, `e2e/testdata/current/expected.txt`, `RULES.md`, `e2e/testdata/upstream/up077/up077.go`

**Interfaces:**
- Consumes: `enumident.EnumType` (Task 1), `scope.Files`.
- Produces: `enumtext.Analyzer` (name `enumtext`).

- [ ] **Step 1: Write the failing test.** Create `analyzers/enumtext/enumtext_test.go`:

```go
package enumtext_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/enumtext"
)

func TestEnumtext(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), enumtext.Analyzer, "./...")
}
```

Create `analyzers/enumtext/testdata/a/go.mod`:

```
module a

go 1.26
```

Create `analyzers/enumtext/testdata/a/a.go`:

```go
package a

type Status int // want `iota enum Status lacks MarshalText and UnmarshalText; implement encoding.TextMarshaler and TextUnmarshaler`

const (
	Active Status = iota
	Destroying
)

type Level int // want `iota enum Level lacks UnmarshalText;`

const (
	Low Level = iota + 1
	High
)

func (l Level) MarshalText() ([]byte, error) { return []byte("level"), nil }

type Mode int // want `iota enum Mode lacks MarshalText;`

const (
	Read Mode = iota
	Write
)

func (m *Mode) MarshalText() ([]byte, error) { return []byte("mode"), nil }

func (m *Mode) UnmarshalText([]byte) error { return nil }

type Shape int // want `iota enum Shape lacks MarshalText;`

const (
	Circle Shape = iota
	Square
)

func (s Shape) MarshalText() string { return "shape" }

func (s *Shape) UnmarshalText([]byte) error { return nil }

type Color int // want `iota enum Color lacks MarshalText and UnmarshalText`

const (
	Red Color = iota
	Green
)

func (c Color) MarshalJSON() ([]byte, error) { return []byte(`"color"`), nil }

type Phase int

const (
	Starting Phase = iota
	Running
)

func (p Phase) MarshalText() ([]byte, error) { return []byte("phase"), nil }

func (p *Phase) UnmarshalText([]byte) error { return nil }

type state int

const (
	idle state = iota
	busy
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
```

Create `analyzers/enumtext/testdata/a/a_test.go`:

```go
package a

type TestOnly int

const (
	First TestOnly = iota
	Second
)
```

Create `analyzers/enumtext/testdata/a/cmd/tool/main.go`. The rule skips `package main`
(design D86):

```go
package main

import "fmt"

// Mode is a flag value that nothing else can import.
type Mode int

const (
	Fast Mode = iota
	Safe
)

func main() { fmt.Println(Fast, Safe) }
```

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy go test -count=1 ./analyzers/enumtext/
```
Expected: a failure whose output contains `no non-test Go files` and `FAIL`.

- [ ] **Step 3: Implement.** Create `analyzers/enumtext/doc.go`:

```go
// Package enumtext reports an exported iota enum outside package main that
// does not implement encoding.TextMarshaler and encoding.TextUnmarshaler
// (go-standards §4.2).
package enumtext
```

Create `analyzers/enumtext/enumtext.go`:

```go
package enumtext

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/enumident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports exported sequential iota enums that lack MarshalText or
// UnmarshalText.
var Analyzer = &analysis.Analyzer{
	Name: "enumtext",
	Doc:  "reports an exported iota enum without MarshalText and UnmarshalText (go-standards §4.2)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-enumtext",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Name() == "main" {
		return nil, nil // nothing can import package main, so "exported" says nothing there
	}
	reported := map[*types.TypeName]bool{}
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			tn := enumident.EnumType(pass, gd)
			if tn == nil || !tn.Exported() || reported[tn] {
				continue
			}
			reported[tn] = true
			if missing := missingMethods(tn); missing != "" {
				pass.Reportf(tn.Pos(), "iota enum %s lacks %s; implement encoding.TextMarshaler and TextUnmarshaler so every encoding carries the name (go-standards §4.2)", tn.Name(), missing)
			}
		}
	}
	return nil, nil
}

// missingMethods names the text methods tn lacks: MarshalText in its value
// method set and UnmarshalText in its pointer method set. It returns "" when
// both are present.
func missingMethods(tn *types.TypeName) string {
	marshal := hasMethod(types.NewMethodSet(tn.Type()), tn.Pkg(), "MarshalText", isMarshalText)
	unmarshal := hasMethod(types.NewMethodSet(types.NewPointer(tn.Type())), tn.Pkg(), "UnmarshalText", isUnmarshalText)
	switch {
	case !marshal && !unmarshal:
		return "MarshalText and UnmarshalText"
	case !marshal:
		return "MarshalText"
	case !unmarshal:
		return "UnmarshalText"
	default:
		return ""
	}
}

// hasMethod reports whether mset has a method name whose signature satisfies
// ok.
func hasMethod(mset *types.MethodSet, pkg *types.Package, name string, ok func(*types.Signature) bool) bool {
	sel := mset.Lookup(pkg, name)
	if sel == nil {
		return false
	}
	sig, isSig := sel.Type().(*types.Signature)
	return isSig && ok(sig)
}

// isMarshalText reports whether sig is func() ([]byte, error).
func isMarshalText(sig *types.Signature) bool {
	return sig.Params().Len() == 0 && sig.Results().Len() == 2 &&
		isByteSlice(sig.Results().At(0).Type()) && isError(sig.Results().At(1).Type())
}

// isUnmarshalText reports whether sig is func([]byte) error.
func isUnmarshalText(sig *types.Signature) bool {
	return sig.Params().Len() == 1 && sig.Results().Len() == 1 &&
		isByteSlice(sig.Params().At(0).Type()) && isError(sig.Results().At(0).Type())
}

func isByteSlice(t types.Type) bool {
	return types.Identical(t, types.NewSlice(types.Typ[types.Byte]))
}

func isError(t types.Type) bool {
	return types.Identical(t, types.Universe.Lookup("error").Type())
}
```

- [ ] **Step 4: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy go test -count=1 ./analyzers/enumtext/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/enumtext`.

- [ ] **Step 5: Register it, add its fixture, golden lines, RULES rows and the §9.2 suppression.**
1. In `tricorder.go`:
   - insert `	"github.com/jacaudi/tricorder/analyzers/enumtext"` directly after
     `	"github.com/jacaudi/tricorder/analyzers/enumstringer"`;
   - insert `		enumtext.Analyzer,` directly after `		enumstringer.Analyzer,`.
2. Create `e2e/testdata/current/enumtext.go`:

```go
package fixture

// Mode is an access mode.
type Mode int

const (
	Read Mode = iota
	Write
)

// String returns the mode's name.
func (m Mode) String() string {
	if m == Write {
		return "write"
	}
	return "read"
}
```

3. Replace the whole of `e2e/testdata/current/expected.txt` with the content below. It includes
   the incidental `enumtext: enum.go:4`: the existing `State` enum is exported and lacks the pair,
   and design §11.1 keeps such lines.

```
benchloop: gated_test.go:6
chandir: chan.go:3
cobrarune: cobra.go:8
cobravar: cobravar.go:5
ctxname: ctx.go:5
ctxname: ctx.go:9
enumstringer: enum.go:4
enumtext: enum.go:4
enumtext: enumtext.go:4
httptimeout: net.go:9
newval: gated.go:7
nogoinctor: ctor.go:8
sprintfbytes: gated.go:11
tlsfloor: net.go:10
```

4. In `RULES.md`, insert this row directly above the line that starts
   `| <a id="tr-httptimeout"></a>TR-httptimeout |`:

```
| <a id="tr-enumtext"></a>TR-enumtext | Exported sequential iota enum outside `package main` without `MarshalText` / `UnmarshalText` | go-standards §4.2; D62, D78, D86; Phase 3 design §5.2 | tricorder `enumtext` | ENFORCED | P3 |
```

5. In `RULES.md`, replace the line

```
| GS-6 | iota enum marshals to its string form in JSON | go-standards §4.2 | — (musttag only checks tags) | GAP | P3 |
```

   with

```
| GS-6 | Exported iota enum implements `encoding.TextMarshaler`/`TextUnmarshaler` (its name in every encoding) | go-standards §4.2 | tricorder `enumtext` — missing: unexported enums (their serialization is not visible) | PARTIAL | — |
```

6. **Design §9.2 suppression.** In `e2e/testdata/upstream/up077/up077.go`, line 5 reads
   `type Color int`. Change it to:

```go
type Color int //nolint:tricorder // enumtext: incidental, not UP-77 evidence
```

- [ ] **Step 6: Run the gate and check the golden**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected: `214 e2e/testdata/upstream/expected.txt`. The only upstream hit, `up077.go:5`, is
suppressed. go-tricorder's own lint stays at 0, because Task 3 added the pair to every exported
iota enum in `docs/proposed/snippets`.

- [ ] **Step 7: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy bash /tmp/go-tricorder-phase3a/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a enumtext
```
Expected: `stormglass … enumtext=0`, `fleet-cli … enumtext=3`, `diyddns … enumtext=4`.

- [ ] **Step 8: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy git add analyzers/enumtext tricorder.go e2e/testdata/current/enumtext.go e2e/testdata/current/expected.txt RULES.md e2e/testdata/upstream/up077/up077.go
rtk proxy git commit -m "feat(enumtext): report exported iota enums without MarshalText/UnmarshalText" -m "Phase 3 design §5.2, D62, D78, D86 (package main skipped); GS-6 now PARTIAL (unexported enums). up077's hit is suppressed as incidental (design §9.2). Churn: stormglass 0, fleet-cli 3, diyddns 4." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(enumtext): report exported iota enums without MarshalText/UnmarshalText`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 6: `strenumcodec` (design §5.3; GS-8; D71)

**Files:**
- Create: `analyzers/strenumcodec/doc.go`, `analyzers/strenumcodec/strenumcodec.go`, `analyzers/strenumcodec/strenumcodec_test.go`, `analyzers/strenumcodec/testdata/a/go.mod`, `analyzers/strenumcodec/testdata/a/a.go`, `analyzers/strenumcodec/testdata/a/a_test.go`, `e2e/testdata/current/strenumcodec.go`
- Modify: `tricorder.go`, `e2e/testdata/current/expected.txt`, `RULES.md`

**Interfaces:**
- Consumes: `scope.Files`.
- Produces: `strenumcodec.Analyzer` (name `strenumcodec`).

- [ ] **Step 1: Write the failing test.** Create `analyzers/strenumcodec/strenumcodec_test.go`:

```go
package strenumcodec_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/strenumcodec"
)

func TestStrenumcodec(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), strenumcodec.Analyzer, "./...")
}
```

Create `analyzers/strenumcodec/testdata/a/go.mod`:

```
module a

go 1.26
```

Create `analyzers/strenumcodec/testdata/a/a.go`:

```go
package a

import "errors"

type Env string

const (
	EnvDev  Env = "dev"
	EnvProd Env = "prod"
)

func (e Env) MarshalJSON() ([]byte, error) { return []byte(`"` + string(e) + `"`), nil } // want `string enum Env declares MarshalJSON; a string enum already marshals as its value, so delete it`

func (e *Env) UnmarshalJSON([]byte) error { return nil } // want `string enum Env declares UnmarshalJSON; validate in UnmarshalText`

type Region string

const (
	RegionEast Region = "east"
	RegionWest Region = "west"
)

func (r *Region) MarshalText() ([]byte, error) { return []byte(*r), nil } // want `string enum Region declares MarshalText`

func (r *Region) UnmarshalText(text []byte) error {
	switch Region(text) {
	case RegionEast, RegionWest:
		*r = Region(text)
		return nil
	default:
		return errors.New("unknown region")
	}
}

type Secret string

const DefaultSecret Secret = "none"

func (s Secret) MarshalJSON() ([]byte, error) { return []byte(`"****"`), nil }

type Name string

func (n Name) MarshalText() ([]byte, error) { return []byte(n), nil }

type Status int

const (
	Active Status = iota
	Stopped
)

func (s Status) MarshalJSON() ([]byte, error) { return []byte(`"status"`), nil }

type Tier string

const TierGold Tier = "gold"

func (t Tier) MarshalText() ([]byte, error) { return []byte(t), nil }
```

Create `analyzers/strenumcodec/testdata/a/a_test.go`. Its constant gives `Tier` a second
constant, but only in a test file, so `Tier` is still not an enum:

```go
package a

const TierSilver Tier = "silver"

func (r Region) MarshalJSON() ([]byte, error) { return []byte(`"region"`), nil }
```

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy go test -count=1 ./analyzers/strenumcodec/
```
Expected: a failure whose output contains `no non-test Go files` and `FAIL`.

- [ ] **Step 3: Implement.** Create `analyzers/strenumcodec/doc.go`:

```go
// Package strenumcodec reports a string enum that declares MarshalJSON,
// MarshalText or UnmarshalJSON (go-standards §4.3).
package strenumcodec
```

Create `analyzers/strenumcodec/strenumcodec.go`:

```go
package strenumcodec

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports custom JSON and text codecs declared on string enums.
var Analyzer = &analysis.Analyzer{
	Name: "strenumcodec",
	Doc:  "reports a string enum that declares MarshalJSON, MarshalText or UnmarshalJSON (go-standards §4.3)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-strenumcodec",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	files := scope.Files(pass, false)
	enums := stringEnums(pass, files)
	for _, f := range files {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Recv == nil {
				continue
			}
			tn := receiverType(pass, fd)
			if tn == nil || !enums[tn] {
				continue
			}
			switch fd.Name.Name {
			case "MarshalJSON", "MarshalText":
				pass.Reportf(fd.Name.Pos(), "string enum %s declares %s; a string enum already marshals as its value, so delete it (go-standards §4.3)", tn.Name(), fd.Name.Name)
			case "UnmarshalJSON":
				pass.Reportf(fd.Name.Pos(), "string enum %s declares UnmarshalJSON; validate in UnmarshalText, which encoding/json, viper's TextUnmarshallerHookFunc and flag.TextVar all call (go-standards §4.3)", tn.Name())
			}
		}
	}
	return nil, nil
}

// stringEnums returns the package-local named string types with at least two
// package-level constants in files.
func stringEnums(pass *analysis.Pass, files []*ast.File) map[*types.TypeName]bool {
	counts := map[*types.TypeName]int{}
	for _, f := range files {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for _, name := range vs.Names {
					if tn := localStringType(pass, name); tn != nil {
						counts[tn]++
					}
				}
			}
		}
	}
	enums := map[*types.TypeName]bool{}
	for tn, n := range counts {
		if n >= 2 {
			enums[tn] = true
		}
	}
	return enums
}

// localStringType returns the type name of the constant declared by name
// when its type is a named string type declared in the package under
// analysis.
func localStringType(pass *analysis.Pass, name *ast.Ident) *types.TypeName {
	c, ok := pass.TypesInfo.Defs[name].(*types.Const)
	if !ok {
		return nil
	}
	named, ok := types.Unalias(c.Type()).(*types.Named)
	if !ok || named.Obj().Pkg() != pass.Pkg {
		return nil
	}
	basic, ok := named.Underlying().(*types.Basic)
	if !ok || basic.Info()&types.IsString == 0 {
		return nil
	}
	return named.Obj()
}

// receiverType returns the named type a method is declared on, looking
// through a pointer receiver.
func receiverType(pass *analysis.Pass, fd *ast.FuncDecl) *types.TypeName {
	fn, ok := pass.TypesInfo.Defs[fd.Name].(*types.Func)
	if !ok {
		return nil
	}
	recv := fn.Signature().Recv()
	if recv == nil {
		return nil
	}
	t := types.Unalias(recv.Type())
	if ptr, ok := t.(*types.Pointer); ok {
		t = types.Unalias(ptr.Elem())
	}
	named, ok := t.(*types.Named)
	if !ok {
		return nil
	}
	return named.Obj()
}
```

- [ ] **Step 4: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy go test -count=1 ./analyzers/strenumcodec/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/strenumcodec`.

- [ ] **Step 5: Register it, add its fixture, golden line and RULES rows.**
1. In `tricorder.go`:
   - insert `	"github.com/jacaudi/tricorder/analyzers/strenumcodec"` directly after
     `	"github.com/jacaudi/tricorder/analyzers/sprintfbytes"`;
   - insert `		strenumcodec.Analyzer,` directly after `		sprintfbytes.Analyzer,`.
2. Create `e2e/testdata/current/strenumcodec.go`:

```go
package fixture

// Env is a deployment environment.
type Env string

const (
	EnvDev  Env = "dev"
	EnvProd Env = "prod"
)

// MarshalJSON writes the environment's name.
func (e Env) MarshalJSON() ([]byte, error) { return []byte(`"` + string(e) + `"`), nil }
```

3. Replace the whole of `e2e/testdata/current/expected.txt` with:

```
benchloop: gated_test.go:6
chandir: chan.go:3
cobrarune: cobra.go:8
cobravar: cobravar.go:5
ctxname: ctx.go:5
ctxname: ctx.go:9
enumstringer: enum.go:4
enumtext: enum.go:4
enumtext: enumtext.go:4
httptimeout: net.go:9
newval: gated.go:7
nogoinctor: ctor.go:8
sprintfbytes: gated.go:11
strenumcodec: strenumcodec.go:12
tlsfloor: net.go:10
```

4. In `RULES.md`, insert this row directly above the line that starts
   `| <a id="tr-tlsfloor"></a>TR-tlsfloor |`:

```
| <a id="tr-strenumcodec"></a>TR-strenumcodec | String enum declares `MarshalJSON`, `MarshalText` or `UnmarshalJSON` | go-standards §4.3; D71; Phase 3 design §5.3 | tricorder `strenumcodec` | ENFORCED | P3 |
```

5. In `RULES.md`, replace the line

```
| GS-8 | String enum: Stringer, and no custom Marshal/UnmarshalJSON | go-standards §4.3 | — (Stringer part removed by D21) | GAP | P3 |
```

   with

```
| GS-8 | String enum: no custom `MarshalText`/`MarshalJSON`/`UnmarshalJSON`; `UnmarshalText` only to validate | go-standards §4.3 | tricorder `strenumcodec` | ENFORCED | P3 |
```

- [ ] **Step 6: Run the gate and check the golden**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected: `214 e2e/testdata/upstream/expected.txt`.

- [ ] **Step 7: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy bash /tmp/go-tricorder-phase3a/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a strenumcodec
```
Expected: three lines ending `strenumcodec=0`.

- [ ] **Step 8: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy git add analyzers/strenumcodec tricorder.go e2e/testdata/current/strenumcodec.go e2e/testdata/current/expected.txt RULES.md
rtk proxy git commit -m "feat(strenumcodec): report custom JSON/text codecs on string enums" -m "Phase 3 design §5.3, D71; GS-8 now ENFORCED. Churn: stormglass 0, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(strenumcodec): report custom JSON/text codecs on string enums`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 7: `srvtimeout` (design §5.4; GS-52, SR-4; D83)

**Files:**
- Create: `analyzers/srvtimeout/doc.go`, `analyzers/srvtimeout/srvtimeout.go`, `analyzers/srvtimeout/srvtimeout_test.go`, `analyzers/srvtimeout/testdata/a/go.mod`, `analyzers/srvtimeout/testdata/a/a.go`, `analyzers/srvtimeout/testdata/a/a_test.go`, `e2e/testdata/current/srvtimeout.go`
- Modify: `tricorder.go`, `e2e/testdata/current/expected.txt`, `RULES.md`

**Interfaces:**
- Consumes: `typeident.IsOrPtr`, `scope.Files`.
- Produces: `srvtimeout.Analyzer` (name `srvtimeout`).

- [ ] **Step 1: Write the failing test.** Create `analyzers/srvtimeout/srvtimeout_test.go`:

```go
package srvtimeout_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/srvtimeout"
)

func TestSrvtimeout(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), srvtimeout.Analyzer, "./...")
}
```

Create `analyzers/srvtimeout/testdata/a/go.mod`:

```
module a

go 1.26
```

Create `analyzers/srvtimeout/testdata/a/a.go`:

```go
package a

import (
	"net/http"
	"time"
)

var idle = 2 * time.Minute

func servers(h http.Handler) []*http.Server {
	return []*http.Server{
		{
			Addr:              ":8080",
			Handler:           h,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       10 * time.Second,
			WriteTimeout:      10 * time.Second,
			IdleTimeout:       idle,
		},
		{Addr: ":8081"}, // want `http.Server without ReadHeaderTimeout, ReadTimeout, WriteTimeout, IdleTimeout; set ReadHeaderTimeout, ReadTimeout, WriteTimeout and IdleTimeout`
		{ReadHeaderTimeout: time.Second, ReadTimeout: time.Second}, // want `http.Server without WriteTimeout, IdleTimeout;`
		{
			ReadHeaderTimeout: time.Second,
			ReadTimeout:       time.Second,
			WriteTimeout:      0, // want `WriteTimeout <= 0 leaves it unset \(0 falls back to ReadTimeout or no limit; negative disables it\); set a positive duration`
			IdleTimeout:       -1, // want `IdleTimeout <= 0 leaves it unset`
		},
		&http.Server{}, // want `http.Server without ReadHeaderTimeout, ReadTimeout, WriteTimeout, IdleTimeout;`
	}
}

type server = http.Server

func aliased() *server { return &server{Addr: ":9"} } // want `http.Server without ReadHeaderTimeout`

type other struct{ ReadTimeout time.Duration }

func notServer() other { return other{} }

func assignedLater() *http.Server {
	srv := &http.Server{ // want `http.Server without ReadHeaderTimeout, ReadTimeout, WriteTimeout, IdleTimeout;`
		Addr: ":9090",
	}
	srv.ReadHeaderTimeout = time.Second
	srv.ReadTimeout = time.Second
	srv.WriteTimeout = time.Second
	srv.IdleTimeout = time.Second
	return srv
}
```

Create `analyzers/srvtimeout/testdata/a/a_test.go`:

```go
package a

import "net/http"

func testServer() *http.Server { return &http.Server{} }
```

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy go test -count=1 ./analyzers/srvtimeout/
```
Expected: a failure whose output contains `no non-test Go files` and `FAIL`.

- [ ] **Step 3: Implement.** Create `analyzers/srvtimeout/doc.go`:

```go
// Package srvtimeout reports an http.Server literal that does not set all four
// timeouts (go-standards §13.1).
package srvtimeout
```

Create `analyzers/srvtimeout/srvtimeout.go`:

```go
package srvtimeout

import (
	"go/ast"
	"go/constant"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports http.Server composite literals with a missing or
// non-positive timeout.
var Analyzer = &analysis.Analyzer{
	Name: "srvtimeout",
	Doc:  "reports an http.Server literal that does not set ReadHeaderTimeout, ReadTimeout, WriteTimeout and IdleTimeout (go-standards §13.1)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-srvtimeout",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		ast.Inspect(f, func(n ast.Node) bool {
			if lit, ok := n.(*ast.CompositeLit); ok && typeident.IsOrPtr(pass.TypesInfo.TypeOf(lit), "net/http", "Server") {
				check(pass, lit)
			}
			return true
		})
	}
	return nil, nil
}

// timeoutFields returns the http.Server timeouts every literal must set, in
// the order the missing ones are listed.
func timeoutFields() []string {
	return []string{"ReadHeaderTimeout", "ReadTimeout", "WriteTimeout", "IdleTimeout"}
}

func check(pass *analysis.Pass, lit *ast.CompositeLit) {
	set := map[string]bool{}
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue // http.Server has unexported fields, so another package cannot write it positionally
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			continue
		}
		set[key.Name] = true
		if !isTimeoutField(key.Name) {
			continue
		}
		if v := pass.TypesInfo.Types[kv.Value].Value; v != nil && constant.Sign(v) <= 0 {
			pass.Reportf(key.Pos(), "%s <= 0 leaves it unset (0 falls back to ReadTimeout or no limit; negative disables it); set a positive duration (go-standards §13.1)", key.Name)
		}
	}
	var missing []string
	for _, name := range timeoutFields() {
		if !set[name] {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		pass.Reportf(lit.Pos(), "http.Server without %s; set ReadHeaderTimeout, ReadTimeout, WriteTimeout and IdleTimeout (go-standards §13.1)", strings.Join(missing, ", "))
	}
}

// isTimeoutField reports whether name is one of timeoutFields.
func isTimeoutField(name string) bool {
	switch name {
	case "ReadHeaderTimeout", "ReadTimeout", "WriteTimeout", "IdleTimeout":
		return true
	default:
		return false
	}
}
```

- [ ] **Step 4: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy go test -count=1 ./analyzers/srvtimeout/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/srvtimeout`.

- [ ] **Step 5: Register it, add its fixture, golden line and RULES rows.**
1. In `tricorder.go`:
   - insert `	"github.com/jacaudi/tricorder/analyzers/srvtimeout"` directly after
     `	"github.com/jacaudi/tricorder/analyzers/sprintfbytes"`;
   - insert `		srvtimeout.Analyzer,` directly after `		sprintfbytes.Analyzer,`.

   Both go before the `strenumcodec` lines Task 6 added.
2. Create `e2e/testdata/current/srvtimeout.go`:

```go
package fixture

import "net/http"

func newServer() *http.Server { return &http.Server{Addr: ":8080"} }
```

3. Replace the whole of `e2e/testdata/current/expected.txt` with:

```
benchloop: gated_test.go:6
chandir: chan.go:3
cobrarune: cobra.go:8
cobravar: cobravar.go:5
ctxname: ctx.go:5
ctxname: ctx.go:9
enumstringer: enum.go:4
enumtext: enum.go:4
enumtext: enumtext.go:4
httptimeout: net.go:9
newval: gated.go:7
nogoinctor: ctor.go:8
sprintfbytes: gated.go:11
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
tlsfloor: net.go:10
```

4. In `RULES.md`, insert this row directly above the line that starts
   `| <a id="tr-strenumcodec"></a>TR-strenumcodec |`:

```
| <a id="tr-srvtimeout"></a>TR-srvtimeout | `http.Server` literal without all four timeouts, or with one set ≤ 0 | go-standards §13.1; D83; Phase 3 design §5.4 | tricorder `srvtimeout` | ENFORCED | P3 |
```

5. In `RULES.md`, replace the line

```
| GS-52 | Server timeouts / graceful shutdown | go-standards §13.1 | gosec G112/G114; `srvtimeout` planned | PARTIAL | P3 |
```

   with

```
| GS-52 | Server timeouts / graceful shutdown | go-standards §13.1 | gosec G112/G114; tricorder `srvtimeout` (the graceful-shutdown sequence is not statically checkable: noted, not counted) | ENFORCED | P3 |
```

6. In `RULES.md`, in the row that starts `| SR-4 |`, replace the text

```
| gosec G112 (read side); `srvtimeout` planned for Write/Idle; go-standards §13.1 snippet sets all timeouts | PARTIAL | P3 (`srvtimeout`) |
```

   with

```
| gosec G112; tricorder `srvtimeout` — missing: `MaxHeaderBytes` (not required by go-standards; the 1 MB default is safe) | PARTIAL | — |
```

- [ ] **Step 6: Run the gate and check the golden**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected: `214 e2e/testdata/upstream/expected.txt`.

- [ ] **Step 7: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy bash /tmp/go-tricorder-phase3a/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a srvtimeout
```
Expected: `stormglass … srvtimeout=0`, `fleet-cli … srvtimeout=0`, `diyddns … srvtimeout=1`.

- [ ] **Step 8: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy git add analyzers/srvtimeout tricorder.go e2e/testdata/current/srvtimeout.go e2e/testdata/current/expected.txt RULES.md
rtk proxy git commit -m "feat(srvtimeout): report http.Server literals without all four timeouts" -m "Phase 3 design §5.4, D83; GS-52 now ENFORCED, SR-4 PARTIAL (MaxHeaderBytes). Churn: stormglass 0, fleet-cli 0, diyddns 1." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(srvtimeout): report http.Server literals without all four timeouts`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 8: `secretfield` (design §5.5; D40, D60)

**Files:**
- Create: `analyzers/secretfield/doc.go`, `analyzers/secretfield/secretfield.go`, `analyzers/secretfield/unexported.go`, `analyzers/secretfield/percentp.go`, `analyzers/secretfield/config.go`, `analyzers/secretfield/secretfield_test.go`, `analyzers/secretfield/testdata/a/go.mod`, `analyzers/secretfield/testdata/a/a.go`, `analyzers/secretfield/testdata/a/a_test.go`, `analyzers/secretfield/testdata/a/bsecret/bsecret.go`, `e2e/testdata/current/secretfield.go`
- Modify: `tricorder.go`, `e2e/testdata/current/expected.txt`, `RULES.md`

**Interfaces:**
- Consumes: `typeident.Is`, `scope.Files`, `golang.org/x/tools/go/types/typeutil.Callee`.
- Produces: `secretfield.Analyzer` (name `secretfield`).

- [ ] **Step 1: Write the failing test.** Create `analyzers/secretfield/secretfield_test.go`:

```go
package secretfield_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/secretfield"
)

func TestSecretfield(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), secretfield.Analyzer, "./...")
}
```

Create `analyzers/secretfield/testdata/a/go.mod`:

```
module a

go 1.26
```

Create `analyzers/secretfield/testdata/a/bsecret/bsecret.go`:

```go
// Package bsecret declares a []byte Secret, whose %p prints an address.
package bsecret

// Secret holds sensitive bytes.
type Secret []byte
```

Create `analyzers/secretfield/testdata/a/a.go`:

```go
package a

import (
	"fmt"
	"io"
	"log/slog"
	"os"

	"a/bsecret"
)

type Secret string

func (s Secret) Format(f fmt.State, _ rune) { _, _ = io.WriteString(f, "****") }

func (s Secret) LogValue() slog.Value { return slog.StringValue("****") }

type client struct { // want `struct client holds a Secret in unexported field token; fmt and slog bypass its redaction, so implement Format and LogValue on client`
	addr  string
	token Secret
}

type safeClient struct {
	token *Secret
}

func (c safeClient) Format(f fmt.State, _ rune) { _, _ = io.WriteString(f, "safeClient") }

func (c safeClient) LogValue() slog.Value { return slog.StringValue("safeClient") }

type ptrClient struct { // want `struct ptrClient holds a Secret in unexported field key`
	key Secret
}

func (c *ptrClient) Format(f fmt.State, _ rune) { _, _ = io.WriteString(f, "ptrClient") }

func (c *ptrClient) LogValue() slog.Value { return slog.StringValue("ptrClient") }

type halfClient struct { // want `struct halfClient holds a Secret in unexported field key`
	key Secret
}

func (c halfClient) Format(f fmt.State, _ rune) { _, _ = io.WriteString(f, "halfClient") }

func (c halfClient) LogValue() string { return "halfClient" }

type Exposed struct {
	Token Secret
}

type ptrSecretClient struct { // want `struct ptrSecretClient holds a Secret in unexported field key`
	key *Secret
}

func percentP(s Secret, b bsecret.Secret, name string) {
	fmt.Printf("%p\n", s)                       // want `%p prints a Secret's raw value; use %v`
	_ = fmt.Sprintf("%v and %p", name, s)       // want `%p prints a Secret's raw value`
	_, _ = fmt.Fprintf(os.Stdout, "%-8p|\n", s) // want `%p prints a Secret's raw value`
	fmt.Printf("%p\n", b)
	fmt.Printf("%p\n", &s)
	fmt.Printf("%v\n", s)
	fmt.Printf("%%p %v\n", s)
	fmt.Printf("%[1]p\n", s)
	fmt.Printf("%*p\n", 8, s)
	format := "%p\n"
	fmt.Printf(format, s)
	args := []any{s}
	fmt.Printf("%p\n", args...)
}

type Config struct {
	Port          int    `mapstructure:"port"`
	Password      string `mapstructure:"password"` // want `config field Password looks like a secret; make it a Secret`
	APIKey        string // want `config field APIKey looks like a secret`
	ClientSecret  []byte `mapstructure:"client_secret"` // want `config field ClientSecret looks like a secret`
	apiToken      string // want `config field apiToken looks like a secret`
	TokenURL      string `mapstructure:"token_url"`
	PasswordFile  string `mapstructure:"password_file"`
	SecretName    string `mapstructure:"secret_name"`
	TokenID       string `mapstructure:"token_id"`
	TokenTTL      int    `mapstructure:"token_ttl"`
	DBPassword    Secret `mapstructure:"db_password"`
	PasswordHash  string `mapstructure:"password_hash"`
	TokenSealed   string `mapstructure:"token_sealed"`
	SecretRef     string `mapstructure:"secret_ref"`
	TokenURI      string `mapstructure:"token_uri"`
	SecretPath    string `mapstructure:"secret_path"`
	TokenEndpoint string `mapstructure:"token_endpoint"`
	APIKeyEnv     string `mapstructure:"api_key_env"`
	APIToken             // want `config field APIToken looks like a secret`
}

// APIToken is an embedded string field; it is checked by its type name.
type APIToken string

type Form struct {
	Password string `json:"password"`
}
```

Create `analyzers/secretfield/testdata/a/a_test.go`:

```go
package a

type testClient struct {
	token Secret
}

type TestConfig struct {
	Password string `mapstructure:"password"`
}
```

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy go test -count=1 ./analyzers/secretfield/
```
Expected: a failure whose output contains `no non-test Go files` and `FAIL`.

- [ ] **Step 3: Implement.** Create `analyzers/secretfield/doc.go`:

```go
// Package secretfield reports ways a Secret escapes its redaction: a struct
// holding one in an unexported field without its own Format and LogValue,
// %p on a Secret, and a config field that looks like a secret but is a plain
// string (go-standards §15.2).
package secretfield
```

Create `analyzers/secretfield/secretfield.go`:

```go
package secretfield

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports Secret leaks through fmt and slog, and config fields that
// should be Secrets.
var Analyzer = &analysis.Analyzer{
	Name: "secretfield",
	Doc:  "reports Secret values that bypass redaction, and secret-named plain config fields (go-standards §15.2)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-secretfield",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, spec := range gd.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok || ts.Assign.IsValid() {
					continue
				}
				tn, ok := pass.TypesInfo.Defs[ts.Name].(*types.TypeName)
				if !ok {
					continue
				}
				checkUnexportedSecret(pass, tn)
				checkConfigFields(pass, tn)
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				checkPercentP(pass, call)
			}
			return true
		})
	}
	return nil, nil
}

// isSecret reports whether t is a named type called Secret whose underlying
// type is string or []byte.
func isSecret(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	return ok && named.Obj().Name() == "Secret" && (isString(named) || isByteSlice(named))
}

// isString reports whether t's underlying type is string.
func isString(t types.Type) bool {
	basic, ok := t.Underlying().(*types.Basic)
	return ok && basic.Kind() == types.String
}

// isByteSlice reports whether t's underlying type is []byte.
func isByteSlice(t types.Type) bool {
	return types.Identical(t.Underlying(), types.NewSlice(types.Typ[types.Byte]))
}
```

Create `analyzers/secretfield/unexported.go`:

```go
package secretfield

import (
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/typeident"
)

// checkUnexportedSecret reports a struct type holding a Secret in an
// unexported field when its value method set lacks Format or LogValue: fmt
// and slog cannot reach the field's own redacting methods.
func checkUnexportedSecret(pass *analysis.Pass, tn *types.TypeName) {
	st, ok := tn.Type().Underlying().(*types.Struct)
	if !ok {
		return
	}
	var field *types.Var
	for f := range st.Fields() {
		if f.Exported() {
			continue
		}
		t := types.Unalias(f.Type())
		if ptr, ok := t.(*types.Pointer); ok {
			t = ptr.Elem()
		}
		if isSecret(t) {
			field = f
			break
		}
	}
	if field == nil {
		return
	}
	mset := types.NewMethodSet(tn.Type())
	if hasFormat(mset, tn.Pkg()) && hasLogValue(mset, tn.Pkg()) {
		return
	}
	pass.Reportf(tn.Pos(), "struct %s holds a Secret in unexported field %s; fmt and slog bypass its redaction, so implement Format and LogValue on %s (go-standards §15.2)", tn.Name(), field.Name(), tn.Name())
}

// hasFormat reports whether mset has Format(fmt.State, rune).
func hasFormat(mset *types.MethodSet, pkg *types.Package) bool {
	sig := methodSig(mset, pkg, "Format")
	return sig != nil && sig.Params().Len() == 2 && sig.Results().Len() == 0 &&
		typeident.Is(sig.Params().At(0).Type(), "fmt", "State") &&
		types.Identical(sig.Params().At(1).Type(), types.Typ[types.Rune])
}

// hasLogValue reports whether mset has LogValue() slog.Value.
func hasLogValue(mset *types.MethodSet, pkg *types.Package) bool {
	sig := methodSig(mset, pkg, "LogValue")
	return sig != nil && sig.Params().Len() == 0 && sig.Results().Len() == 1 &&
		typeident.Is(sig.Results().At(0).Type(), "log/slog", "Value")
}

// methodSig returns the signature of method name in mset, or nil.
func methodSig(mset *types.MethodSet, pkg *types.Package, name string) *types.Signature {
	sel := mset.Lookup(pkg, name)
	if sel == nil {
		return nil
	}
	sig, _ := sel.Type().(*types.Signature)
	return sig
}
```

Create `analyzers/secretfield/percentp.go`:

```go
package secretfield

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// formatIndex returns the format argument's index for the fmt functions this
// rule checks, or -1.
func formatIndex(name string) int {
	switch name {
	case "Printf", "Sprintf", "Errorf":
		return 0
	case "Fprintf", "Appendf":
		return 1
	default:
		return -1
	}
}

// checkPercentP reports a string-underlying Secret consumed by a %p verb in
// a constant fmt format: fmt handles %p before calling Format and prints the
// raw value.
func checkPercentP(pass *analysis.Pass, call *ast.CallExpr) {
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != "fmt" || call.Ellipsis.IsValid() {
		return
	}
	fi := formatIndex(fn.Name())
	if fi < 0 || fi >= len(call.Args) {
		return
	}
	format := pass.TypesInfo.Types[call.Args[fi]].Value
	if format == nil || format.Kind() != constant.String {
		return
	}
	verbs, ok := parseVerbs(constant.StringVal(format))
	if !ok {
		return
	}
	for i, verb := range verbs {
		ai := fi + 1 + i
		if ai >= len(call.Args) {
			return
		}
		if verb == 'p' && isStringSecret(pass.TypesInfo.TypeOf(call.Args[ai])) {
			pass.Reportf(call.Args[ai].Pos(), "%%p prints a Secret's raw value; use %%v (go-standards §15.2)")
		}
	}
}

// isStringSecret reports whether t is a Secret whose underlying type is
// string; %p on a []byte Secret or a pointer prints an address instead.
func isStringSecret(t types.Type) bool {
	return t != nil && isSecret(t) && isString(t)
}

// parseVerbs returns the verb of each argument-consuming directive in
// format, in order. It returns false when format uses an explicit argument
// index or a * width or precision, which this rule does not follow.
func parseVerbs(format string) ([]rune, bool) {
	var verbs []rune
	rs := []rune(format)
	for i := 0; i < len(rs); i++ {
		if rs[i] != '%' {
			continue
		}
		i++
		for i < len(rs) && strings.ContainsRune("+-# 0.123456789", rs[i]) {
			i++
		}
		if i >= len(rs) {
			return verbs, true
		}
		switch rs[i] {
		case '%':
			continue
		case '*', '[':
			return nil, false
		}
		verbs = append(verbs, rs[i])
	}
	return verbs, true
}
```

Create `analyzers/secretfield/config.go`:

```go
package secretfield

import (
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// secretWords are the lower-cased name fragments that mark a secret.
func secretWords() []string {
	return []string{"password", "passwd", "secret", "token", "apikey", "privatekey", "credential"}
}

// locationSuffixes are the lower-cased name endings that mark a secret's
// location or digest rather than its value (TokenURL, PasswordFile).
func locationSuffixes() []string {
	return []string{"hash", "sealed", "id", "ref", "url", "uri", "path", "file", "name", "endpoint", "env"}
}

// checkConfigFields reports string or []byte fields, embedded ones included,
// with secret-like names in a struct that carries mapstructure tags, which
// marks it as config decoded from files and the environment.
func checkConfigFields(pass *analysis.Pass, tn *types.TypeName) {
	st, ok := tn.Type().Underlying().(*types.Struct)
	if !ok || !hasMapstructureTag(st) {
		return
	}
	for f := range st.Fields() {
		if isSecret(f.Type()) || (!isString(f.Type()) && !isByteSlice(f.Type())) {
			continue
		}
		if looksSecret(f.Name()) {
			pass.Reportf(f.Pos(), "config field %s looks like a secret; make it a Secret (go-standards §15.2)", f.Name())
		}
	}
}

// hasMapstructureTag reports whether any field of st has a mapstructure tag.
func hasMapstructureTag(st *types.Struct) bool {
	for i := range st.NumFields() {
		if hasTagKey(st.Tag(i), "mapstructure") {
			return true
		}
	}
	return false
}

// hasTagKey reports whether the struct tag has key, in the conventional
// key:"value" form. It matches the key only at the start of the tag or after
// a space, so "xmapstructure" is not "mapstructure". (reflect.StructTag would
// do this, but depguard keeps reflect out of library code, go-standards §5.4.)
func hasTagKey(tag, key string) bool {
	for field := range strings.FieldsSeq(tag) {
		if strings.HasPrefix(field, key+`:"`) {
			return true
		}
	}
	return false
}

// looksSecret reports whether a field name contains a secret word and does
// not end in a location suffix.
func looksSecret(name string) bool {
	lower := strings.ToLower(name)
	if slices.ContainsFunc(locationSuffixes(), func(suffix string) bool { return strings.HasSuffix(lower, suffix) }) {
		return false
	}
	return slices.ContainsFunc(secretWords(), func(word string) bool { return strings.Contains(lower, word) })
}
```

- [ ] **Step 4: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy go test -count=1 ./analyzers/secretfield/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/secretfield`.

- [ ] **Step 5: Register it, add its fixture, golden line and TR row.**
1. In `tricorder.go`:
   - insert `	"github.com/jacaudi/tricorder/analyzers/secretfield"` directly after
     `	"github.com/jacaudi/tricorder/analyzers/nogoinctor"`;
   - insert `		secretfield.Analyzer,` directly after `		nogoinctor.Analyzer,`.
2. Create `e2e/testdata/current/secretfield.go`. The struct is named `apiClient` because
   `current/net.go` already declares a func `client`, and a clash would be a type error that
   blanks every finding (Phase 2 D52):

```go
package fixture

// Secret holds a sensitive string.
type Secret string

type apiClient struct {
	token Secret
}

func newAPIClient(s Secret) apiClient { return apiClient{token: s} }
```

3. Replace the whole of `e2e/testdata/current/expected.txt` with:

```
benchloop: gated_test.go:6
chandir: chan.go:3
cobrarune: cobra.go:8
cobravar: cobravar.go:5
ctxname: ctx.go:5
ctxname: ctx.go:9
enumstringer: enum.go:4
enumtext: enum.go:4
enumtext: enumtext.go:4
httptimeout: net.go:9
newval: gated.go:7
nogoinctor: ctor.go:8
secretfield: secretfield.go:6
sprintfbytes: gated.go:11
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
tlsfloor: net.go:10
```

4. In `RULES.md`, insert this row directly above the line that starts
   `| <a id="tr-sprintfbytes"></a>TR-sprintfbytes |`. `secretfield` has no GS row (design §9.5):

```
| <a id="tr-secretfield"></a>TR-secretfield | `Secret` in an unexported field of a struct without `Format`/`LogValue`; `%p` on a string `Secret`; secret-named plain field in a `mapstructure` config struct | go-standards §15.2; D40, D60; Phase 3 design §5.5 | tricorder `secretfield` | ENFORCED | P3 |
```

- [ ] **Step 6: Run the gate and check the golden**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected: `214 e2e/testdata/upstream/expected.txt`.

- [ ] **Step 7: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy bash /tmp/go-tricorder-phase3a/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a secretfield
```
Expected: `stormglass … secretfield=0`, `fleet-cli … secretfield=0`, `diyddns … secretfield=2`
(diyddns `SecretKey` and `ClientSecret`).

- [ ] **Step 8: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy git add analyzers/secretfield tricorder.go e2e/testdata/current/secretfield.go e2e/testdata/current/expected.txt RULES.md
rtk proxy git commit -m "feat(secretfield): report Secret redaction bypasses and plain secret config fields" -m "Phase 3 design §5.5, D40, D60: unexported Secret fields without Format/LogValue, %p on a string Secret, and secret-named string/[]byte fields in mapstructure config structs. Churn: stormglass 0, fleet-cli 0, diyddns 2." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(secretfield): report Secret redaction bypasses and plain secret config fields`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 9: `libpanic` (design §5.6; UP-47, UP-19, EG-ER6; D79, D85, D87)

**Files:**
- Create: `analyzers/libpanic/doc.go`, `analyzers/libpanic/libpanic.go`, `analyzers/libpanic/libpanic_test.go`, `analyzers/libpanic/testdata/a/go.mod`, `analyzers/libpanic/testdata/a/a.go`, `analyzers/libpanic/testdata/a/a_test.go`, `analyzers/libpanic/testdata/a/cmd/tool/main.go`, `analyzers/libpanic/testdata/a/footest/footest.go`, `e2e/testdata/current/libpanic.go`
- Modify: `tricorder.go`, `e2e/testdata/current/expected.txt`, `RULES.md`, `e2e/testdata/upstream/up039/up039.go`, `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `scope.Files`, `ast.PreorderStack` (Go 1.25+).
- Produces: `libpanic.Analyzer` (name `libpanic`).

- [ ] **Step 1: Write the failing test.** Create `analyzers/libpanic/libpanic_test.go`:

```go
package libpanic_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/libpanic"
)

func TestLibpanic(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), libpanic.Analyzer, "./...")
}
```

Create `analyzers/libpanic/testdata/a/go.mod`:

```
module a

go 1.26
```

Create `analyzers/libpanic/testdata/a/a.go`:

```go
package a

import (
	"errors"
	"regexp"
	"strconv"
)

func Parse(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err) // want `panic in library code; return an error, or move it into a Must\* function`
	}
	return n
}

func MustParse(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

func mustCompile(s string) *regexp.Regexp {
	re, err := regexp.Compile(s)
	if err != nil {
		panic(err)
	}
	return re
}

func Must2(err error) {
	if err != nil {
		panic(err)
	}
}

func Mustard() {
	panic("not a Must function") // want `panic in library code`
}

func Compile(s string) (n int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = errors.New("compile failed")
		}
	}()
	if s == "" {
		panic("empty")
	}
	return len(s), nil
}

func helper(s string) int {
	if s == "" {
		panic("empty") // want `panic in library code`
	}
	return len(s)
}

func Guard(f func()) {
	defer func() {
		if r := recover(); r != nil {
			panic(r)
		}
	}()
	f()
}

func init() {
	if _, err := strconv.Atoi("1"); err != nil {
		panic(err)
	}
}

var pattern = func() *regexp.Regexp {
	re, err := regexp.Compile("a+")
	if err != nil {
		panic(err) // want `panic in library code`
	}
	return re
}()

var compiled = regexp.MustCompile("b+")

var lazy = func() int {
	panic("called later") // want `panic in library code`
}

func unreachable(n int) int {
	switch n {
	case 0:
		return 0
	default:
		panic("unreachable") // want `panic in library code`
	}
}

type T struct{}

func (T) MustGet() int { panic("method Must is exempt") }
```

Create `analyzers/libpanic/testdata/a/a_test.go`:

```go
package a

func testHelper() { panic("tests are testpanic's concern") }
```

Create `analyzers/libpanic/testdata/a/cmd/tool/main.go`:

```go
package main

func main() { panic("main may panic") }
```

Create `analyzers/libpanic/testdata/a/footest/footest.go`. A test-support package that is not a
`_test.go` file is still reported (design D87):

```go
// Package footest is a test-support package: importable, shipped code that is
// not a _test.go file, so its panics are reported (design D87).
package footest

// Fail stops a fake server.
func Fail() { panic("fake failure") } // want `panic in library code`
```

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy go test -count=1 ./analyzers/libpanic/
```
Expected: a failure whose output contains `no non-test Go files` and `FAIL`.

- [ ] **Step 3: Implement.** Create `analyzers/libpanic/doc.go`:

```go
// Package libpanic reports a panic in library code outside Must* functions
// and functions that recover it (go-standards §4.5).
package libpanic
```

Create `analyzers/libpanic/libpanic.go`:

```go
package libpanic

import (
	"go/ast"
	"go/types"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports panics in non-main, non-test code.
var Analyzer = &analysis.Analyzer{
	Name: "libpanic",
	Doc:  "reports a panic in library code outside Must* and recovering functions (go-standards §4.5)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-libpanic",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Name() == "main" {
		return nil, nil
	}
	for _, f := range scope.Files(pass, false) {
		ast.PreorderStack(f, nil, func(n ast.Node, stack []ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if ok && isBuiltin(pass, call, "panic") && !exempt(pass, stack) {
				pass.Reportf(call.Pos(), "panic in library code; return an error, or move it into a Must* function (go-standards §4.5)")
			}
			return true
		})
	}
	return nil, nil
}

// exempt reports whether a panic under stack is allowed: in a Must* or init
// function, or in any enclosing function that calls recover.
func exempt(pass *analysis.Pass, stack []ast.Node) bool {
	for _, n := range stack {
		switch fn := n.(type) {
		case *ast.FuncDecl:
			if isMust(fn.Name.Name) || (fn.Recv == nil && fn.Name.Name == "init") || callsBuiltin(pass, fn.Body, "recover") {
				return true
			}
		case *ast.FuncLit:
			if callsBuiltin(pass, fn.Body, "recover") {
				return true
			}
		}
	}
	return false
}

// isMust reports whether name is Must or must, or starts with either followed
// by an upper-case letter or a digit.
func isMust(name string) bool {
	rest, ok := strings.CutPrefix(name, "Must")
	if !ok {
		rest, ok = strings.CutPrefix(name, "must")
	}
	if !ok {
		return false
	}
	if rest == "" {
		return true
	}
	r, _ := utf8.DecodeRuneInString(rest)
	return unicode.IsUpper(r) || unicode.IsDigit(r)
}

// callsBuiltin reports whether node contains a call to the named builtin.
func callsBuiltin(pass *analysis.Pass, node ast.Node, name string) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && isBuiltin(pass, call, name) {
			found = true
		}
		return !found
	})
	return found
}

// isBuiltin reports whether call calls the named builtin function.
func isBuiltin(pass *analysis.Pass, call *ast.CallExpr, name string) bool {
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	return ok && pass.TypesInfo.Uses[id] == types.Universe.Lookup(name)
}
```

- [ ] **Step 4: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy go test -count=1 ./analyzers/libpanic/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/libpanic`.

- [ ] **Step 5: Register it, add its fixture, golden lines, RULES rows and the §9.2 suppression.**
1. In `tricorder.go`:
   - insert `	"github.com/jacaudi/tricorder/analyzers/libpanic"` directly after
     `	"github.com/jacaudi/tricorder/analyzers/httptimeout"`;
   - insert `		libpanic.Analyzer,` directly after `		httptimeout.Analyzer,`.
2. Create `e2e/testdata/current/libpanic.go`:

```go
package fixture

func parse(s string) int {
	if s == "" {
		panic("empty")
	}
	return len(s)
}
```

3. Replace the whole of `e2e/testdata/current/expected.txt` with:

```
benchloop: gated_test.go:6
chandir: chan.go:3
cobrarune: cobra.go:8
cobravar: cobravar.go:5
ctxname: ctx.go:5
ctxname: ctx.go:9
enumstringer: enum.go:4
enumtext: enum.go:4
enumtext: enumtext.go:4
httptimeout: net.go:9
libpanic: libpanic.go:5
newval: gated.go:7
nogoinctor: ctor.go:8
secretfield: secretfield.go:6
sprintfbytes: gated.go:11
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
tlsfloor: net.go:10
```

4. In `RULES.md`, insert this row directly above the line that starts
   `| <a id="tr-newval"></a>TR-newval |`:

```
| <a id="tr-libpanic"></a>TR-libpanic | `panic` in library code outside `Must*`, `init` and recovering functions | go-standards §4.5; D36, D79, D85, D87; Phase 3 design §5.6 | tricorder `libpanic` | ENFORCED | P3 |
```

5. In `RULES.md`, replace the line

```
| EG-ER6 | Libraries avoid panic | Effective Go #panic | go-standards §4.5 (proposed, D36); `libpanic` analyzer planned | GAP | P3 |
```

   with

```
| EG-ER6 | Libraries avoid panic | Effective Go #panic | tricorder `libpanic` | ENFORCED | P3 |
```

6. In `RULES.md`, in the row that starts `| UP-19 |`, replace the text

```
| — (`Must*` naming and call sites; open conflict: validate at first use) | GAP | P5 |
```

   with

```
| tricorder `libpanic` (a panicking function must be named `Must*`) — missing: `Must*` call sites only at init or in tests (P5; the §5.4 validate-at-first-use conflict is still open) | PARTIAL | P5 |
```

7. In `RULES.md`, in the row that starts `| UP-47 |`, replace the text

```
| — (library panics: `libpanic`, D36) | GAP | P3 |
```

   with

```
| tricorder `libpanic` (`Must*` functions, recovering functions and `init()` functions (gochecknoinits reports those) are exempt; a helper whose panic its caller recovers needs a justified nolint) | ENFORCED | P3 |
```

8. **Design §9.2 suppression.** In `e2e/testdata/upstream/up039/up039.go`, line 57 reads
   `		panic("up039: negative input")` (two tabs). Change it to:

```go
		panic("up039: negative input") //nolint:tricorder // libpanic: incidental, not UP-39 evidence
```

9. Regenerate the upstream golden:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
```
Expected: the last line starts with `ok  	github.com/jacaudi/tricorder/e2e`, and the block exits 0.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected:
- the diff adds exactly these three lines and removes none:
  - `+tricorder/libpanic up019/up019.go:10`
  - `+tricorder/libpanic up047/up047.go:10`
  - `+tricorder/libpanic up047/up047.go:22`
- `wc -l` prints `217`.

- [ ] **Step 6: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line. `TestUpstreamStatusMatchesEvidence` passes: UP-19 (PARTIAL) and
UP-47 (ENFORCED) now have golden lines.

- [ ] **Step 7: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy bash /tmp/go-tricorder-phase3a/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a libpanic
```
Expected: `stormglass … libpanic=0`, `fleet-cli … libpanic=1`, `diyddns … libpanic=3`.

- [ ] **Step 8: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy git add analyzers/libpanic tricorder.go e2e/testdata/current/libpanic.go e2e/testdata/current/expected.txt RULES.md e2e/testdata/upstream/up039/up039.go e2e/testdata/upstream/expected.txt
rtk proxy git commit -m "feat(libpanic): report panics in library code" -m "Phase 3 design §5.6, D79, D85, D87: Must*, init and recovering functions are exempt. UP-47 and EG-ER6 now ENFORCED, UP-19 PARTIAL; the upstream golden gains 3 lines (214 -> 217), and up039's hit is suppressed as incidental (design §9.2). Churn: stormglass 0, fleet-cli 1, diyddns 3 (two in the test-support package internal/oidc/oidctest, kept per D87)." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(libpanic): report panics in library code`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 10: Slice-3a closing: roadmap and README (design §12)

**Files:**
- Modify: `docs/roadmap.md`, `README.md`

**Interfaces:**
- Consumes: nothing.
- Produces: nothing.

**Test note:** documentation only, with no observable behaviour (design §11.1 does not apply).
The proof is the script's all-or-nothing guard and `task ci`.

- [ ] **Step 1: Write the edit script.** With an editing tool, create
`/tmp/go-tricorder-phase3a/task10_edits.py` with exactly this content:

```python
"""Phase 3 slice 3a, Task 10: roadmap and README closing edits.

Run from the repository root. All edits are staged in memory first. Each one
requires its anchor exactly once and its new text not yet present; if any edit
fails, no file is written.
"""
import pathlib
import sys

errors = []
staged = {}


def text(path):
    if path not in staged:
        staged[path] = pathlib.Path(path).read_text()
    return staged[path]


def edit(path, old, new):
    s = text(path)
    n = s.count(old)
    if n != 1:
        errors.append(f"{path}: anchor found {n} times, want 1:\n{old[:120]!r}")
        return
    if new in s:
        errors.append(f"{path}: new text already present (already applied?):\n{new[:120]!r}")
        return
    staged[path] = s.replace(old, new, 1)


RM = "docs/roadmap.md"
edit(RM,
"## Phase 3: Remaining go-standards gaps\n\nThese come from `coverage.md`'s GAP and PARTIAL rows.\n",
"## Phase 3: Remaining go-standards gaps\n\n"
"These come from `coverage.md`'s GAP and PARTIAL rows.\n\n"
"**Status:** designed in `docs/designs/2026-09-28-go-tricorder-phase3-design.md` (D57–D91) and\n"
"run as four slices, 3a–3d, each with its own plan and local merge.\n"
"- **Slice 3a done** (`docs/plans/2026-09-28-go-tricorder-phase3a-implementation.md`):\n"
"  `internal/enumident` and `internal/cobraident`; the analyzers `cobravar`, `enumtext`,\n"
"  `strenumcodec`, `srvtimeout`, `secretfield` and `libpanic`; the go-standards §4.2, §4.3,\n"
"  §4.5, §10, §13 and §15.2 text and the 12-factor mapping's Viper pattern.\n")
edit(RM,
"  overrides are silently dropped (confirmed on v1.21.0). Decide in the brainstorm whether\n"
"  static analysis can match struct `mapstructure` tags to defaults reliably.\n",
"  overrides are silently dropped (confirmed on v1.21.0). Decide in the brainstorm whether\n"
"  static analysis can match struct `mapstructure` tags to defaults reliably.\n"
"  **Declined (Phase 3 D59):** go-standards §10 creates the instance with\n"
"  `viper.NewWithOptions(viper.ExperimentalBindStruct())`, which keeps env-only keys by\n"
"  construction.\n")
edit(RM,
"`Must*` naming and call\n  sites (UP-19; open conflict: validate at first use);",
"`Must*` call sites\n  (UP-19; the naming clause is enforced by `libpanic` since Phase 3; open conflict: validate\n  at first use);")
edit(RM,
"fire-and-forget goroutines (UP-61);",
"fire-and-forget goroutines (UP-61, which\n  also covers GS-49's goroutine exits);")
edit(RM,
"- `typednilerr`: never return a typed-nil pointer as an `error`.",
"- **Logging:** library code that logs at Info or above, beyond what forbidigo's slog patterns\n"
"  already catch (GS-27; Phase 3 D64).\n"
"- `typednilerr`: never return a typed-nil pointer as an `error`.")
edit(RM,
"  - iota enums in serialized types implement JSON marshaling to the string form (§4.2);\n"
"  - string enums don't implement custom Marshal/UnmarshalJSON unless validating (§4.3).\n",
"  - exported iota enums implement `MarshalText`/`UnmarshalText` (§4.2; D62, D78, D86);\n"
"  - string enums declare no `MarshalText`/`MarshalJSON`/`UnmarshalJSON`, only `UnmarshalText`\n"
"    to validate (§4.3; D71).\n")
edit(RM,
"- **Security:** `secretfield`: a struct holding a `Secret` in an unexported field must\n"
"  implement `String`, `GoString` and `LogValue` (design D40; the leak was verified). Also\n"
"  consider flagging string fields named like secrets that aren't `Secret` (low confidence;\n"
"  decide in this phase's brainstorm).\n",
"- **Security:** `secretfield`: a struct holding a `Secret` in an unexported field must\n"
"  implement `Format` and `LogValue` (design D40); `%p` on a string `Secret`; and secret-named\n"
"  `string`/`[]byte` fields in `mapstructure` config structs (D60).\n")

edit("README.md",
"The ten tricorder rules are listed in `RULES.md`",
"The sixteen tricorder rules are listed in `RULES.md`")

if errors:
    print("\n".join(errors), file=sys.stderr)
    print("task10 edits NOT applied: no file was written", file=sys.stderr)
    sys.exit(1)
for path, content in staged.items():
    pathlib.Path(path).write_text(content)
print(f"task10 edits applied to {len(staged)} files")
```

- [ ] **Step 2: Apply it**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy uvx python /tmp/go-tricorder-phase3a/task10_edits.py
rtk proxy git diff --stat
```
Expected: `task10 edits applied to 2 files`, and a stat listing `README.md` and
`docs/roadmap.md`.

- [ ] **Step 3: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

- [ ] **Step 4: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
rtk proxy git add docs/roadmap.md README.md
rtk proxy git commit -m "docs(roadmap): mark Phase 3 slice 3a done" -m "Slice 3a status and links; viperdefault declined (D59); Phase 5 gains GS-27 and GS-49, and UP-19 keeps only its call-site clause. README: sixteen rules." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `docs(roadmap): mark Phase 3 slice 3a done`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

## Slice done criteria (design §11.3)

Run after Task 10, on the branch. Criterion 1 is repeated on the merged result in the main
checkout during finishing (run contract (a)).

1. **Gate.**
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
   rtk proxy task ci
   ```
   Expected: exit 0, and no `task: Failed to run task` line.
2. **Unit tests.**
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
   rtk proxy go test -count=1 ./analyzers/... ./internal/...
   ```
   Expected: every line starts with `ok  ` or `?   `, and none with `FAIL`.
3. **e2e, three times in a row, and the golden size.**
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
   rtk proxy go test -tags e2e -count=1 ./e2e
   rtk proxy go test -tags e2e -count=1 ./e2e
   rtk proxy go test -tags e2e -count=1 ./e2e
   rtk proxy wc -l e2e/testdata/upstream/expected.txt
   ```
   Expected: three lines starting `ok  	github.com/jacaudi/tricorder/e2e`, then
   `217 e2e/testdata/upstream/expected.txt`.
4. **RULES.md rows** (design §9, slice 3a).
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
   rtk proxy grep -cE '^[|] <a id=.tr-(cobravar|enumtext|libpanic|secretfield|srvtimeout|strenumcodec).></a>' RULES.md
   rtk proxy grep -cE '^[|] (GS-(6|8|19|52)|SR-4|EG-ER6|UP-(19|47)) [|].*tricorder `(cobravar|enumtext|strenumcodec|srvtimeout|libpanic)`' RULES.md
   rtk proxy grep -cE '^[|] GS-(27|34|49) [|].*[|] (PARTIAL [|] P5|NOT-STATIC [|] —|GAP [|] P5) [|]' RULES.md
   ```
   Expected: `6`, then `8`, then `3`.
5. **Config.**
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3a
   rtk proxy bin/custom-gcl config verify -c config/golangci.yml
   rtk proxy task floor:check
   ```
   Expected: `config verify` prints nothing and exits 0; `floor:check` prints `ok` for all 10
   items.

## Parked gate findings

Minor findings from plan gate 2, deliberately not changed:
- **Churn totals are not compared.** diyddns's total drifts by a few findings between runs (790
  vs 789 on unchanged code). Per-rule counts are exact, and a corpus that failed to type-check
  would fail the script, because `custom-gcl` would exit above 1 or write no JSON.
- **`enumtext`'s float `ByteSize` fixture** is excluded by the integer check, not by the
  computed-unit check. `enumident`'s own fixture covers the integer computed-unit path.
- **"`wc -l` prints `214`"** style: `Expected:` values now quote the full `wc` output line.
- **The churn directory is shared across sessions.** Slices run serially, and copies are
  byte-identical archives of pinned commits.
