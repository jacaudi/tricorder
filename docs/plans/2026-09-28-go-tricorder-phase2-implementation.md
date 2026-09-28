# go-tricorder Phase 2: Map the Upstream Catalogue — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development
> (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use
> checkbox (`- [ ]`) syntax for tracking.

**Goal:** Give every one of the 124 upstream style rules (`RULES.md` UP rows) a proven status,
backed by a committed e2e fixture suite that fails CI on drift. Close the gaps that existing
golangci-lint settings can close. Extract `internal/typeident` first.

**Architecture:**
- **`internal/typeident`** replaces five copies of a named-type check in the analyzers.
- **The upstream suite** is a fixture module with one package per UP row. Task 2 moves it from
  `docs/research/testdata/upstream/` to `e2e/testdata/upstream/`.
  - The e2e test lints a temporary copy of it with the full baseline config and a fresh cache,
    then compares the result with a `linter[/rule] path:line` golden (`expected.txt`).
  - A second test ties every RULES.md UP-row status to that evidence.
- **Config batch A** adds the approved settings. It moves the 23 listed rows to their final
  cells; 22 of them change, since UP-107's cells are the same in both tables.

**Tech Stack:**
- Go 1.27.1 host toolchain; the module targets `go 1.26.0`.
- `golang.org/x/tools v0.50.0`.
- golangci-lint v2.14.0, built as `bin/custom-gcl` with the tricorder plugin.
- Task 3.51.1, yq v4.53.2, jq 1.7.1, yamllint.
- `uvx python` for one generator script.

**Spec:** docs/designs/2026-09-28-go-tricorder-phase2-design.md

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

**Run contract:** (verbatim from the design, §12; agreed with jacaudi 2026-09-28)
- **Integration:** (a) merge locally into `main` when green, then remove the worktree.
- **Base branch:** `main`.
- **Remote / forge:** none. `git remote get-url origin` prints "No such remote", so there is no push and no PR.
- **Ownership:** github.com/jacaudi/tricorder (the intended path) is owned by the user; moot for option (a).
- **Direct push to base branch:** never.
- **Branch / worktree:** `feat/go-tricorder-phase2` at `.worktrees/feat/go-tricorder-phase2`.
- **Sanctioned test command:** `task ci`.
- **Sanctioned environment:** host toolchain (Go 1.27.1, task 3.51.1, yq v4.53.2). There is no `.devcontainer/`.
- **New dependencies:** none in the root module. The testdata module `e2e/testdata/upstream/` requires `github.com/spf13/cobra v1.10.2`, `github.com/spf13/pflag v1.0.9`, `github.com/stretchr/testify v1.12.1`, `github.com/google/go-cmp v0.7.0`, `google.golang.org/protobuf v1.36.12` and `sigs.k8s.io/yaml v1.6.0`, with indirects.
- **Outside the worktree:** read-only churn runs in `~/src/github/stormglass` (never write, never run its tasks). `~/.config/reference/` and `~/.claude/` are never written.
- **Network:** allowed for `golangci-lint custom`, module downloads and `govulncheck`.
- **Boundaries:** 8 h wall clock; dispatch cap 6 × tasks + 6; 2 h without a task completing.
- **Worktree after merge:** remove it.

## Global Constraints

These apply to every task. The per-task briefs repeat none of them, so read this section first.

- **Worktree.** `WT` is `~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2`.
  - Every relative path in this plan is relative to `$WT`.
  - When you edit a file with an editing tool, give it the absolute path under `$WT`.
  - Write only inside `$WT`. The one exception is Task 4's scratch directory
    `${TMPDIR:-/tmp}/go-tricorder-phase2-churn`.
- **How every shell command is written.** Your shell does not start in `$WT`, and shell state
  (the directory, variables) does not survive between separate commands.
  - Every `Run:` block therefore starts with the two lines `# raw output` and `cd <absolute $WT>`.
  - A block then puts one command per line and never joins commands with `;` or `&&`.
  - Copy each block exactly as written.
  - Why: the RTK shell hook splits a command on `;` and `&&`, and rewrites each part that
    starts with `go test`, `grep`, `ls`, `git`, `yamllint` and similar into a compressed
    summary. A part whose first word is `#` is left alone.
  - The one allowed `&&` is inside the stormglass subshells of Task 4, `(cd … && "$WT/bin/custom-gcl" …)`.
    It is safe because the part after `&&` starts with `"$WT/bin/custom-gcl"`, which is not
    rewritten.
  - `task …` commands are never rewritten, but they still need the `cd` line.
- **Expected output.**
  - `Expected:` quotes what the command prints.
  - Leading and trailing spaces on a line are not significant: `wc -l` and `uniq -c` pad their
    numbers.
  - "Contains" means the line appears somewhere in the output.
- **Pins.**
  - The root `go.mod` stays `go 1.26.0`. Its direct requires are exactly
    `golang.org/x/tools v0.50.0` and `github.com/golangci/plugin-module-register v0.1.2`;
    `pins_test.go` enforces this.
  - Add no root dependency.
- **golangci-lint.**
  - Always run `bin/custom-gcl` (golangci-lint v2.14.0 plus tricorder), never a stock
    `golangci-lint`.
  - `task go:gcl:build` rebuilds it when Go sources change. That needs the network: it clones
    golangci-lint.
- **Commits.**
  - Every commit is SSH-signed through the global git config. Never pass
    `-c commit.gpgsign=false`, `--no-gpg-sign` or `--no-verify`.
  - If signing fails with "the signing agent: failed to fill whole buffer", retry once. If it fails
    again, report BLOCKED.
  - After every commit, `git cat-file -p HEAD | grep -c '^gpgsig '` must print `1`.
  - Every commit message ends with exactly this trailer line:
    `Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>`.
    This line wins over any attribution your own harness suggests; do not add a second one.
  - No `https://claude.ai/code/session_` link anywhere in a commit message.
- **Tests first.** Every task shows its failing test before the implementation (TDD).
- **Golden file.**
  - `e2e/testdata/upstream/expected.txt` is only ever written by
    `go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update`.
  - Never hand-edit it.
- **Config conventions.**
  - Every group of settings added to `config/golangci.yml` gets a YAML head comment on the line
    directly above it, naming its UP row(s) and source. Never use an inline comment.
  - `task floor:check` must pass all 10 items.
  - Never enable revive `string-format` (design D54: it races).
  - Never enable `gofumpt`, `gci`, `funcorder`, `decorder`, revive `bare-return` or revive
    `argument-limit` (design D49, D50).
- **Go style.** The code in this plan already follows the Go 1.26 modern-Go guidelines. Change
  it only where a step tells you to.
- **Done.** Every task ends with `task ci` passing: `fmt:check`, `tidy:check`, `lint`, `vuln`,
  `test`, `floor:check` and `e2e`.
- **stormglass is read-only.**
  - It is only ever the working directory of a `bin/custom-gcl run`.
  - Before and after each run, `git -C ~/src/github/stormglass status --porcelain | wc -l`
    must print `0`. If it doesn't, report BLOCKED with that output, and never touch stormglass.
- **Starting or resuming a task.**
  - A fresh dispatch of a task starts with this check:
    ```bash
    # raw output
    cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
    git status --porcelain
    ```
    Expected: no output. If it prints anything, report BLOCKED with that output. Never discard
    or stash changes.
  - A re-dispatch that carries a controller ruling to resume skips that check. The ruling names
    the step to resume from and lists the steps already applied. Continue from the named step,
    and never re-run an already-applied append, `git mv` or "replace X with Y" step.
  - A fix round after a critic's review edits on top of the task's commit and adds a new commit.
    It never re-runs the task's append, `git mv` or "replace X with Y" steps, and never re-runs
    Task 4 Step 1.
- **Failure and rollback.**
  - If a step's `Expected:` does not match, do not change fixtures, hand-edit `expected.txt`,
    or edit the cell tables in `docs/research/upstream-probe.md` to force a match. Report the
    actual output; the controller rules on it against the spec.
  - If `task ci` fails after a task's changes, fix only within that task's files. If the failure
    is elsewhere, report BLOCKED with the failing command's output.
  - Each task lands as one commit plus any fix-round commits. `git revert` of those commits
    undoes it. Never force-push; there is no remote.

## File structure

| File | Task | Responsibility |
|---|---|---|
| `internal/typeident/doc.go` | 1 | Package doc only |
| `internal/typeident/typeident.go` | 1 | `Is`, `IsOrPtr` |
| `internal/typeident/typeident_test.go` | 1 | Table test over types built with go/types |
| `analyzers/{tlsfloor,httptimeout,cobrarune,ctxname,benchloop}/<name>.go` | 1 | Use `typeident` |
| `analyzers/benchloop/testdata/go124/a_test.go` | 1 | Alias-parameter case |
| `docs/designs/2026-09-27-go-tricorder-design.md`, `README.md` | 1 | D42(1) amendment and package list |
| `e2e/testdata/upstream/**` | 2 | Fixture module (`git mv` from `docs/research/testdata/upstream`) |
| `e2e/testdata/upstream/expected.txt` | 2, 4 | Golden, written by `-update` |
| `e2e/e2e_test.go` | 2, 3 | Helpers and golden test (2); status invariant (3) |
| `docs/research/upstream-probe.md`, `docs/designs/2026-09-28-go-tricorder-phase2-design.md` | 2 | Point at the new fixture location |
| `RULES.md` | 3, 4 | UP rows, header, status definition, M2 rows |
| `tricorder_test.go` | 3 | URL-anchor tests |
| `config/golangci.yml` | 4 | Batch A settings |
| `docs/roadmap.md` | 5 | Phase results and gap lists |

**Plan-level rulings** (recorded here so no builder has to decide them):
- Task 5 also changes the roadmap's Phase 1 header to "(done 2026-09-28)". The git log
  confirms that Phase 1 was merged.
- The Phase 1 design amendment writes "(Phase 2 D43)" rather than "(D43)", because the Phase 1
  design has its own D-numbers.
- Task 2 is `Kind: rewrite`, not "new" as in design §9, because it replaces the whole of the
  existing `e2e/e2e_test.go`. That adds one blind A/B dispatch.
- The RULES.md status-values text and header sentence (Task 3 Step 4) reword design §5.3's
  quoted text for readability. Their meaning is unchanged, and the plan's text is the one to
  use.
- Task 4's commit message quotes the measured stormglass total. Everything else in it is
  literal.

## Parked gate findings

Plan gate round 1 (`sr-eng-review`, 2026-09-28) raised these Minor findings. Their resolutions:
- **Padded output.** Resolved by the "Expected output" rule in Global Constraints, and by
  normalising `uniq -c` output with `awk '{print $2, $1}'`.
- **Scratch directory.** The exception is now written into Global Constraints.
- **Hardcoded "+31" in the Task 4 commit message.** Task 4 Step 6 now says to use the measured
  total.
- **Invariant gaps** (duplicate UP rows; one problem reported per row). Duplicates are now
  reported, and the directory check no longer shares the status `switch`. Only the status and
  evidence checks share it, and they are mutually exclusive.
- **Undocumented wording changes** (the Phase 1 header; "(Phase 2 D43)"). Both are recorded
  as plan-level rulings above.
- **benchloop's second alias form** (`type PB = *testing.B`). Added to the Task 1 A/B note.
- **Dangling Evidence link in the design after the move.** Fixed in Task 2 Step 6.
- **revive `package-naming` depends on the file count.** Recorded as a maintenance note in
  Task 5.
- **Where `missingAnchors` goes in Task 3 Step 7.** It now says "append to the end of the
  file"; Go does not care about declaration order.
- **The `git status` claim in Task 2 Step 1.** The command is now in the Run block.
- **What to do if the stormglass pre-check fails.** Global Constraints now say to report
  BLOCKED.
- Round 2 raised further items. The `gofmt` scope (Task 1 Step 6), the resume rule, the `main`
  baseline, the `&&` exception and the stormglass HEAD check are fixed as above.
- This section sits before Task 1 so that SDD's `task-brief` does not pull it into Task 5's
  brief.

---

### Task 1: `internal/typeident` and the five callers (design §4, D43)

Kind: refactor

**Files:**
- Create: `internal/typeident/doc.go`, `internal/typeident/typeident.go`, `internal/typeident/typeident_test.go`
- Modify: `analyzers/tlsfloor/tlsfloor.go`, `analyzers/httptimeout/httptimeout.go`, `analyzers/cobrarune/cobrarune.go`, `analyzers/ctxname/ctxname.go`, `analyzers/benchloop/benchloop.go`, `analyzers/benchloop/testdata/go124/a_test.go`, `docs/designs/2026-09-27-go-tricorder-design.md`, `README.md`

**A/B note for the controller:** the blind A/B critic's brief must name this refactor's one
intended behaviour change, so the critic does not score it as a regression. benchloop now
recognises a benchmark whose parameter type is spelled through an alias: the pointer's element
(`type B = testing.B; func BenchmarkX(b *B)`) or the pointer itself
(`type PB = *testing.B; func BenchmarkX(b PB)`). The other four analyzers keep identical
behaviour.

**Interfaces:**
- Consumes: nothing.
- Produces, in package `github.com/jacaudi/tricorder/internal/typeident`:
  - `typeident.Is(t types.Type, path, name string) bool`
  - `typeident.IsOrPtr(t types.Type, path, name string) bool`

- [ ] **Step 1: Write the failing test.** Create `internal/typeident/typeident_test.go`:

```go
package typeident

import (
	"go/token"
	"go/types"
	"testing"
)

func TestIsAndIsOrPtr(t *testing.T) {
	ctxPkg := types.NewPackage("context", "context")
	ctx := types.NewNamed(types.NewTypeName(token.NoPos, ctxPkg, "Context", nil), types.NewInterfaceType(nil, nil), nil)
	other := types.NewNamed(types.NewTypeName(token.NoPos, types.NewPackage("example.com/ctx", "ctx"), "Context", nil), types.NewInterfaceType(nil, nil), nil)
	cancel := types.NewNamed(types.NewTypeName(token.NoPos, ctxPkg, "CancelFunc", nil), types.NewSignatureType(nil, nil, nil, nil, nil, false), nil)
	alias := types.NewAlias(types.NewTypeName(token.NoPos, types.NewPackage("example.com/a", "a"), "Ctx", nil), ctx)
	aliasOfPtr := types.NewAlias(types.NewTypeName(token.NoPos, types.NewPackage("example.com/a", "a"), "CtxPtr", nil), types.NewPointer(ctx))

	tests := []struct {
		name        string
		typ         types.Type
		wantIs      bool
		wantIsOrPtr bool
	}{
		{name: "named", typ: ctx, wantIs: true, wantIsOrPtr: true},
		{name: "alias", typ: alias, wantIs: true, wantIsOrPtr: true},
		{name: "pointer", typ: types.NewPointer(ctx), wantIs: false, wantIsOrPtr: true},
		{name: "pointer_to_alias", typ: types.NewPointer(alias), wantIs: false, wantIsOrPtr: true},
		{name: "alias_of_pointer", typ: aliasOfPtr, wantIs: false, wantIsOrPtr: true},
		{name: "pointer_to_pointer", typ: types.NewPointer(types.NewPointer(ctx)), wantIs: false, wantIsOrPtr: false},
		{name: "other_path", typ: other, wantIs: false, wantIsOrPtr: false},
		{name: "other_name", typ: cancel, wantIs: false, wantIsOrPtr: false},
		{name: "basic", typ: types.Typ[types.Int], wantIs: false, wantIsOrPtr: false},
		{name: "universe_error", typ: types.Universe.Lookup("error").Type(), wantIs: false, wantIsOrPtr: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Is(tt.typ, "context", "Context"); got != tt.wantIs {
				t.Errorf("Is(%s) = %t, want %t", tt.typ, got, tt.wantIs)
			}
			if got := IsOrPtr(tt.typ, "context", "Context"); got != tt.wantIsOrPtr {
				t.Errorf("IsOrPtr(%s) = %t, want %t", tt.typ, got, tt.wantIsOrPtr)
			}
		})
	}
}
```

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
go test -count=1 ./internal/typeident/
```
Expected: a build failure whose output contains `undefined: Is`, `undefined: IsOrPtr` and
`FAIL	github.com/jacaudi/tricorder/internal/typeident [build failed]`.

- [ ] **Step 3: Implement the package.** Create `internal/typeident/doc.go`:

```go
// Package typeident identifies named types by import path and type name,
// looking through type aliases.
package typeident
```

Create `internal/typeident/typeident.go`. It has no package doc comment; that lives only in
`doc.go`:

```go
package typeident

import "go/types"

// Is reports whether t, after unaliasing, is the named type path.name.
func Is(t types.Type, path, name string) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == path && obj.Name() == name
}

// IsOrPtr reports whether t is path.name or a pointer to it, looking
// through aliases on both sides of the pointer.
func IsOrPtr(t types.Type, path, name string) bool {
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		t = ptr.Elem()
	}
	return Is(t, path, name)
}
```

- [ ] **Step 4: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
go test -count=1 -v ./internal/typeident/
```
Expected: the output contains `--- PASS: TestIsAndIsOrPtr` and ten `--- PASS` subtest lines,
one each for `named`, `alias`, `pointer`, `pointer_to_alias`, `alias_of_pointer`,
`pointer_to_pointer`, `other_path`, `other_name`, `basic` and `universe_error`. The last line
starts with `ok  	github.com/jacaudi/tricorder/internal/typeident`.

- [ ] **Step 5: Add the failing benchloop alias case.** Append this to the end of
`analyzers/benchloop/testdata/go124/a_test.go`:

```go

// B spells the benchmark parameter through an alias (design D43).
type B = testing.B

func BenchmarkAliasParam(b *B) {
	for range b.N { // want `b.N loop lets the compiler drop the measured code`
		work()
	}
}
```

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
go test -count=1 ./analyzers/benchloop/
```
Expected:
- The output contains `--- FAIL: TestBenchloop`.
- It contains a line with `a_test.go:74: no diagnostic was reported matching`.
- It ends with `FAIL`.

- [ ] **Step 6: Switch the five analyzers to `typeident`.** Make exactly these edits.

`analyzers/tlsfloor/tlsfloor.go`:
- In the import block, delete the line `	"go/types"`.
- After the line `	"github.com/jacaudi/tricorder/internal/scope"`, add the line
  `	"github.com/jacaudi/tricorder/internal/typeident"`.
- Replace `isNamed(pass.TypesInfo.TypeOf(lit), "crypto/tls", "Config")` with
  `typeident.IsOrPtr(pass.TypesInfo.TypeOf(lit), "crypto/tls", "Config")`.
- Delete the whole `isNamed` function and its two-line doc comment, which runs from
  `// isNamed reports whether t, or the type t points to, is path.name. An elided` to the
  function's closing `}`. The file must then end with the closing `}` of `check` and one
  newline.

`analyzers/httptimeout/httptimeout.go` gets the same four edits. Here the call
`isNamed(pass.TypesInfo.TypeOf(lit), "net/http", "Client")` becomes
`typeident.IsOrPtr(pass.TypesInfo.TypeOf(lit), "net/http", "Client")`.

`analyzers/ctxname/ctxname.go`:
- In the import block, delete `	"go/types"`.
- After `	"github.com/jacaudi/tricorder/internal/scope"`, add
  `	"github.com/jacaudi/tricorder/internal/typeident"`.
- Replace `if !isContext(pass.TypesInfo.TypeOf(field.Type)) {` with
  `if !typeident.Is(pass.TypesInfo.TypeOf(field.Type), "context", "Context") {`.
- Delete the whole `func isContext(t types.Type) bool { … }` at the end of the file. The file
  must then end with the closing `}` of `check` and one newline.

`analyzers/cobrarune/cobrarune.go` keeps its `"go/types"` import:
- After `	"github.com/jacaudi/tricorder/internal/scope"`, add
  `	"github.com/jacaudi/tricorder/internal/typeident"`.
- Replace the whole `isCommand` function, with its doc comment, by:

```go
// isCommand reports whether t is cobra.Command or *cobra.Command.
func isCommand(t types.Type) bool {
	return typeident.IsOrPtr(t, "github.com/spf13/cobra", "Command")
}
```

`analyzers/benchloop/benchloop.go`:
- After `	"github.com/jacaudi/tricorder/internal/scope"`, add
  `	"github.com/jacaudi/tricorder/internal/typeident"`.
- In `benchParam`, replace these lines:

```go
	ptr, ok := pass.TypesInfo.TypeOf(params[0].Type).(*types.Pointer)
	if !ok {
		return nil
	}
	named, ok := ptr.Elem().(*types.Named)
	if !ok || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != "testing" || named.Obj().Name() != "B" {
		return nil
	}
```

with:

```go
	ptr, ok := types.Unalias(pass.TypesInfo.TypeOf(params[0].Type)).(*types.Pointer)
	if !ok || !typeident.Is(ptr.Elem(), "testing", "B") {
		return nil
	}
```

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
gofmt -l internal/typeident analyzers/tlsfloor/tlsfloor.go analyzers/httptimeout/httptimeout.go analyzers/cobrarune/cobrarune.go analyzers/ctxname/ctxname.go analyzers/benchloop/benchloop.go
```
Expected: no output. (The check names only the files this task writes: several analysistest
fixtures under `analyzers/*/testdata/` are deliberately unaligned and are left alone.)

- [ ] **Step 7: Run all unit tests**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
go test -count=1 ./... 2>&1 | grep -v 'no test files'
```
Expected: no line contains `FAIL`. There is one `ok` line for each of these 14 packages:
- `github.com/jacaudi/tricorder`
- `…/plugin`
- `…/internal/gover`
- `…/internal/typeident`
- `…/analyzers/benchloop`, `chandir`, `cobrarune`, `ctxname`, `enumstringer`, `httptimeout`,
  `newval`, `nogoinctor`, `sprintfbytes`, `tlsfloor`

- [ ] **Step 8: Amend the Phase 1 design (D43) and the README.**

`docs/designs/2026-09-27-go-tricorder-design.md` gets three edits:
- In the D42 row, replace
  ``so analyzers depend on x/tools, `internal/gover` and `internal/scope`.``
  with
  ``so analyzers depend on x/tools, `internal/gover`, `internal/scope` and (amended by Phase 2 D43) `internal/typeident`.``
- After the line
  `  internal/scope/              which files a rule inspects: generated never, tests per rule (D42)`,
  insert the line
  `  internal/typeident/          named-type identity through aliases (Phase 2 D43)`.
- Replace
  ``Analyzers depend only on `x/tools`, `internal/gover` and `internal/scope` (D42), never on each other.``
  with
  ``Analyzers depend only on `x/tools`, `internal/gover`, `internal/scope` and `internal/typeident` (D42; Phase 2 D43), never on each other.``

`README.md` gets one edit: after the line
`  internal/scope/     which files a rule inspects (generated files never; tests per rule)`,
insert the line
`  internal/typeident/ named-type identity through aliases`.

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
grep -c 'typeident' docs/designs/2026-09-27-go-tricorder-design.md README.md
```
Expected: `docs/designs/2026-09-27-go-tricorder-design.md:3` and `README.md:1`.

- [ ] **Step 9: Run the full gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
task ci
```
Expected: exit status 0.
- `go:gcl:build` runs `golangci-lint custom` once, because the Go sources changed.
- `lint` prints `0 issues.`.
- `floor:check` prints `ok   1` through `ok   10`.
- The output contains `ok  	github.com/jacaudi/tricorder/e2e`.

- [ ] **Step 10: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
git add internal/typeident analyzers docs/designs/2026-09-27-go-tricorder-design.md README.md
git commit -q -F - <<'EOF'
refactor: share named-type identity in internal/typeident (D43)

Replace the five named-type checks in tlsfloor, httptimeout, cobrarune,
ctxname and benchloop with typeident.Is / IsOrPtr. benchloop now looks
through aliases of *testing.B (new analysistest case). Amends Phase 1
D42(1) to allow the package.

Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>
EOF
git cat-file -p HEAD | grep -c '^gpgsig '
git status --porcelain
```
Expected: `1`, then nothing.

---

### Task 2: The upstream coverage suite and its golden (design §5.1–5.2, D45, D52, D55)

Kind: rewrite

**Files:**
- Move: `docs/research/testdata/upstream/` → `e2e/testdata/upstream/` (`git mv`, contents unchanged)
- Modify: `e2e/e2e_test.go` (replaced by the full content below), `docs/research/upstream-probe.md`, `docs/designs/2026-09-28-go-tricorder-phase2-design.md`
- Create: `e2e/testdata/upstream/expected.txt` (written by `-update`)

**A/B note for the controller:** the new `e2e/e2e_test.go` is a superset of the old one. The
six existing tests are unchanged except for two things:
- `lint` now delegates to the new `lintDir`.
- Every lint run gets a fresh `GOLANGCI_LINT_CACHE` (design D55). This is intended, not a
  regression.

The binary-missing hint also changes from `task gcl:build` to `task go:gcl:build`, which is
the task's real name.

**Interfaces:**
- Consumes: `bin/custom-gcl`, built by `task go:gcl:build`.
- Produces, in package `e2e` (build tag `e2e`), for Task 3:
  - `repoPath(t *testing.T, parts ...string) string`
  - `lintDir(t *testing.T, dir, config string, extra ...string) outcome`
  - `copyModule(t *testing.T, name string) string`
  - `ruleLines(r report, prefix string) []string`
  - the file `e2e/testdata/upstream/expected.txt`
  - imports already present: `fmt`, `os`, `regexp`, `slices`, `strings`

- [ ] **Step 1: Move the fixture module**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
git mv docs/research/testdata/upstream e2e/testdata/upstream
ls e2e/testdata
git status --porcelain -- e2e docs/research | grep -v '^R ' | wc -l
```
Expected: the four lines `current`, `go118`, `musttag` and `upstream`, then `0`: every change
is a rename. `git mv` may leave an empty `docs/research/testdata/` directory behind. Git does
not track empty directories, so leave it.

- [ ] **Step 2: Write the failing golden test.** Replace the whole of `e2e/e2e_test.go` with:

```go
//go:build e2e

package e2e

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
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

var update = flag.Bool("update", false, "rewrite e2e/testdata/upstream/expected.txt")

var disableLine = regexp.MustCompile(`(?m)^(\s*)disable: \[\]$`)

// ruleIDLinters emit a stable "<rule>: " message prefix (design D45).
var ruleIDLinters = []string{"revive", "gocritic", "staticcheck", "gosec", "tricorder", "govet", "modernize", "perfsprint", "iface"}

var ruleIDPrefix = regexp.MustCompile(`^([A-Za-z0-9-]+): `)

// nestedUpstream is the fixture module nested in upstream/ (design D52).
const nestedUpstream = "up124"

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
	return lintDir(t, repoPath(t, "e2e", "testdata", fixture), config, extra...)
}

// lintDir runs bin/custom-gcl in dir with the given config and a fresh
// cache, so no result cached by an earlier run can pass (design D55).
func lintDir(t *testing.T, dir, config string, extra ...string) outcome {
	t.Helper()
	bin := repoPath(t, "bin", "custom-gcl")
	if _, err := os.Stat(bin); err != nil {
		t.Fatalf("custom binary missing (run task go:gcl:build): %v", err)
	}
	args := append([]string{"run", "--output.json.path", "stdout", "--show-stats=false", "-c", config}, extra...)
	args = append(args, "./...")
	cmd := exec.CommandContext(t.Context(), bin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOLANGCI_LINT_CACHE="+t.TempDir())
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

// copyModule copies e2e/testdata/<name> into a temporary directory and returns
// it. Some linters skip paths under testdata, so the copy is linted the way a
// consumer's code is (design D55).
func copyModule(t *testing.T, name string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(repoPath(t, "e2e", "testdata", name))); err != nil {
		t.Fatalf("copy the %s fixture module: %v", name, err)
	}
	return dir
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

// ruleLines renders every finding as "<linter>[/<rule>] <prefix><file>:<line>",
// sorted, keeping duplicates (design D45).
func ruleLines(r report, prefix string) []string {
	lines := make([]string, 0, len(r.Issues))
	for _, is := range r.Issues {
		id := is.FromLinter
		if m := ruleIDPrefix.FindStringSubmatch(is.Text); m != nil && slices.Contains(ruleIDLinters, is.FromLinter) {
			id += "/" + m[1]
		}
		lines = append(lines, fmt.Sprintf("%s %s%s:%d", id, prefix, is.Pos.Filename, is.Pos.Line))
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

// upstreamLines lints a copy of the upstream fixture module and its nested
// up124 module with the full baseline config and returns the golden lines.
func upstreamLines(t *testing.T) []string {
	t.Helper()
	dir := copyModule(t, "upstream")
	config := repoPath(t, "config", "golangci.yml")
	outer := lintDir(t, dir, config)
	nested := lintDir(t, filepath.Join(dir, nestedUpstream), config)
	if outer.exit != 1 || nested.exit != 1 {
		t.Fatalf("exit = %d (upstream) and %d (%s), want 1 (findings) for both\nstderr:\n%s%s", outer.exit, nested.exit, nestedUpstream, outer.stderr, nested.stderr)
	}
	lines := append(ruleLines(outer.report, ""), ruleLines(nested.report, nestedUpstream+"/")...)
	slices.Sort(lines)
	return lines
}

func TestUpstreamCatalogueMatchesExpected(t *testing.T) {
	got := upstreamLines(t)
	golden := repoPath(t, "e2e", "testdata", "upstream", "expected.txt")
	if *update {
		if err := os.WriteFile(golden, []byte(strings.Join(got, "\n")+"\n"), 0o600); err != nil {
			t.Fatalf("write the golden file: %v", err)
		}
		return
	}
	data, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("read the golden file (create it with -update): %v", err)
	}
	want := strings.Split(strings.TrimSpace(string(data)), "\n")
	if !slices.Equal(got, want) {
		t.Errorf("upstream findings differ from the golden file; review, then rerun with -update\ngot:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
```

- [ ] **Step 3: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
task go:gcl:build
go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected
```
Expected: the output contains `read the golden file (create it with -update): open` and
`e2e/testdata/upstream/expected.txt: no such file or directory`, and ends with `FAIL`.

- [ ] **Step 4: Write the golden and check it**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
wc -l < e2e/testdata/upstream/expected.txt
grep -c '^typecheck up124/up124.go:1$' e2e/testdata/upstream/expected.txt
grep -c 'revive/package-directory-mismatch up012/foo/foo.go:2' e2e/testdata/upstream/expected.txt
cut -d' ' -f2 e2e/testdata/upstream/expected.txt | cut -d/ -f1 | sort -u | wc -l
```
Expected: a line starting with `ok  	github.com/jacaudi/tricorder/e2e`, then `163`, `1`, `1`
and `61`. These mean:
- the golden has 163 lines;
- it has the nested `up124` line;
- it has the UP-12 line, which exists only because the test lints a copy outside `testdata`
  (D55);
- 61 fixture directories carry evidence (the 28 ENFORCED and 33 PARTIAL rows at baseline).

If the first count is not `163`, do not edit fixtures or the golden. The fixtures and config
are fixed inputs, so a different count means the environment differs. Run the block below and
report BLOCKED with its output:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
git status --porcelain -- e2e docs/research | grep -v '^R '
git log -1 --format=%h
bin/custom-gcl version
head -20 e2e/testdata/upstream/expected.txt
```

- [ ] **Step 5: Run the whole e2e suite three times (stability)**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
go test -tags e2e -count=1 ./e2e
go test -tags e2e -count=1 ./e2e
go test -tags e2e -count=1 ./e2e
```
Expected: three lines, each starting with `ok  	github.com/jacaudi/tricorder/e2e`.

- [ ] **Step 6: Point the docs at the new location.**

In `docs/research/upstream-probe.md`, replace these two lines:
```
> The fixture module is `docs/research/testdata/upstream/`. The `testdata` segment keeps it
> out of the root `./...` and `fmt`. Phase 2 Task 2 moves it to `e2e/testdata/upstream/`.
```
with:
```
> The fixture module now lives at `e2e/testdata/upstream/` (Phase 2 Task 2 moved it from
> `docs/research/testdata/upstream/`), pinned by `expected.txt` and the e2e suite.
```

In `docs/designs/2026-09-28-go-tricorder-phase2-design.md`, replace these two lines:
```
**Evidence:** [`docs/research/upstream-probe.md`](../research/upstream-probe.md) and its
fixture module [`docs/research/testdata/upstream/`](../research/testdata/upstream/). The
```
with:
```
**Evidence:** [`docs/research/upstream-probe.md`](../research/upstream-probe.md) and its
fixture module, now [`e2e/testdata/upstream/`](../../e2e/testdata/upstream/) (moved there from
`docs/research/testdata/upstream/` by Task 2). The
```

- [ ] **Step 7: Run the full gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
task ci
```
Expected: exit status 0. `lint` prints `0 issues.`, and the output contains
`ok  	github.com/jacaudi/tricorder/e2e`.

- [ ] **Step 8: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
git add -A e2e docs/research docs/designs
git commit -q -F - <<'EOF'
test(e2e): upstream catalogue coverage suite with a linter/rule golden

Move the Phase 2 probe fixtures (one package per RULES.md UP row) into
e2e/testdata/upstream and pin their findings under the full baseline
config in expected.txt (D45). The suite lints a temp copy with a fresh
cache (D55); up124 is a nested module (D52).

Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>
EOF
git cat-file -p HEAD | grep -c '^gpgsig '
git status --porcelain
```
Expected: `1`, then nothing.

---

### Task 3: RULES.md mapping, the status invariant, M2 and URL anchors (design §5.3, D46, D53)

**Files:**
- Modify: `e2e/e2e_test.go` (add the `strconv` import and append the invariant), `RULES.md`, `tricorder_test.go`

**Interfaces:**
- Consumes (Task 2): `repoPath`, `e2e/testdata/upstream/expected.txt`, and the imports `fmt`,
  `os`, `regexp`, `slices` and `strings`.
- Consumes (repo):
  - `readFile(t *testing.T, path string) string`, defined in `pins_test.go` (package
    `tricorder`);
  - `All()`.
- Produces: `TestUpstreamStatusMatchesEvidence`. Task 4 relies on it to force its RULES.md row
  moves.

- [ ] **Step 1: Write the failing invariant test.**

In `e2e/e2e_test.go`, add `"strconv"` to the import block between `"slices"` and `"strings"`.
Then append this block to the end of the file:

```go

// upstreamRow matches a RULES.md row for an upstream rule, UP-<n>.
var upstreamRow = regexp.MustCompile(`^\| UP-(\d+) \|`)

// upstreamStatuses reports, per status, whether the row needs golden
// evidence in its fixture directory (design D46).
var upstreamStatuses = map[string]bool{
	"ENFORCED":   true,
	"PARTIAL":    true,
	"GAP":        false,
	"DECLINED":   false,
	"NOT-STATIC": false,
}

// upstreamRowStatuses maps each fixture directory (up001 …) to the Status
// cell of its RULES.md row, the second-to-last cell, and reports duplicate rows.
func upstreamRowStatuses(t *testing.T) (map[string]string, []string) {
	t.Helper()
	data, err := os.ReadFile(repoPath(t, "RULES.md"))
	if err != nil {
		t.Fatalf("read RULES.md: %v", err)
	}
	rows := map[string]string{}
	var duplicates []string
	for line := range strings.SplitSeq(string(data), "\n") {
		m := upstreamRow.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		n, err := strconv.Atoi(m[1])
		if err != nil {
			t.Fatalf("parse %q: %v", m[0], err)
		}
		dir := fmt.Sprintf("up%03d", n)
		if _, seen := rows[dir]; seen {
			duplicates = append(duplicates, dir+": duplicate RULES.md row")
		}
		cells := strings.Split(line, " | ")
		rows[dir] = cells[len(cells)-2]
	}
	return rows, duplicates
}

// upstreamEvidence counts golden lines per fixture directory.
func upstreamEvidence(t *testing.T) map[string]int {
	t.Helper()
	data, err := os.ReadFile(repoPath(t, "e2e", "testdata", "upstream", "expected.txt"))
	if err != nil {
		t.Fatalf("read the golden file: %v", err)
	}
	counts := map[string]int{}
	for line := range strings.SplitSeq(strings.TrimSpace(string(data)), "\n") {
		_, location, _ := strings.Cut(line, " ")
		dir, _, _ := strings.Cut(location, "/")
		counts[dir]++
	}
	return counts
}

// upstreamDirs lists the fixture directories under e2e/testdata/upstream.
func upstreamDirs(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(repoPath(t, "e2e", "testdata", "upstream"))
	if err != nil {
		t.Fatalf("read the upstream fixture module: %v", err)
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), "up") {
			dirs = append(dirs, e.Name())
		}
	}
	return dirs
}

func TestUpstreamStatusMatchesEvidence(t *testing.T) {
	rows, problems := upstreamRowStatuses(t)
	evidence := upstreamEvidence(t)
	dirs := upstreamDirs(t)
	if len(rows) != 124 {
		problems = append(problems, fmt.Sprintf("RULES.md has %d UP rows, want 124", len(rows)))
	}
	for _, dir := range dirs {
		if _, ok := rows[dir]; !ok {
			problems = append(problems, dir+": fixture directory has no RULES.md row")
		}
	}
	for dir, status := range rows {
		if !slices.Contains(dirs, dir) {
			problems = append(problems, dir+": RULES.md row has no fixture directory")
		}
		needsEvidence, known := upstreamStatuses[status]
		switch {
		case !known:
			problems = append(problems, fmt.Sprintf("%s: status %q is not one of ENFORCED, PARTIAL, GAP, DECLINED, NOT-STATIC", dir, status))
		case needsEvidence && evidence[dir] == 0:
			problems = append(problems, fmt.Sprintf("%s: %s but no golden line", dir, status))
		case !needsEvidence && evidence[dir] > 0:
			problems = append(problems, fmt.Sprintf("%s: %s but %d golden lines", dir, status, evidence[dir]))
		}
	}
	slices.Sort(problems)
	if len(problems) > 0 {
		t.Errorf("RULES.md statuses disagree with the upstream evidence:\n%s", strings.Join(problems, "\n"))
	}
	t.Logf("checked %d UP rows against %d fixture directories", len(rows), len(dirs))
}
```

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
go test -tags e2e -count=1 ./e2e -run TestUpstreamStatusMatchesEvidence 2>&1 | grep -c 'is not one of'
go test -tags e2e -count=1 ./e2e -run TestUpstreamStatusMatchesEvidence 2>&1 | grep -m1 'up001'
```
Expected: `124`, then
`        up001: status "UNMAPPED" is not one of ENFORCED, PARTIAL, GAP, DECLINED, NOT-STATIC`.

- [ ] **Step 3: Write the 124 UP rows from the probe document.**

The cells have one source: the "RULES.md cells" tables in `docs/research/upstream-probe.md`.
This script rewrites the last three cells (`Enforced by | Status | Phase`) of every UP row and
leaves `ID`, `Rule` and `Source(s)` untouched. The `task3` argument uses the **Task 3 cells**
table for its 23 rows and the **Final cells** table for the other 101.

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
uvx python - task3 <<'EOF'
import re, sys
stage = sys.argv[1]  # "task3" or "final"
doc = open("docs/research/upstream-probe.md").read()
def table(title):
    sec = doc.split(title, 1)[1]
    rows = {}
    for line in sec.splitlines()[1:]:
        if line.startswith("### ") or line.startswith("## "):
            break
        m = re.match(r"^\| (UP-\d+) \| (.*) \| (ENFORCED|PARTIAL|GAP|DECLINED|NOT-STATIC) \| (\S+) \|$", line)
        if m:
            rows[m.group(1)] = (m.group(2), m.group(3), m.group(4))
    return rows
final = table("### Final cells (after Task 4)")
task3 = table("### Task 3 cells for the 23 rows that Task 4 changes")
assert len(final) == 124, len(final)
assert len(task3) == 23, len(task3)
cells = dict(final)
if stage == "task3":
    cells.update(task3)
out = []
for line in open("RULES.md").read().splitlines():
    m = re.match(r"^\| (UP-\d+) \| ", line)
    if m:
        parts = line.split(" | ")
        assert len(parts) >= 6, line
        e, s, p = cells[m.group(1)]
        line = " | ".join(parts[:3] + [e, s, p + " |"])
    out.append(line)
open("RULES.md", "w").write("\n".join(out) + "\n")
EOF
grep -c '| UNMAPPED |' RULES.md
grep -c '^| UP-[0-9]* |' RULES.md
```
Expected: the script prints nothing, then `0`, then `124`.

- [ ] **Step 4: Edit the RULES.md header, status definition and M2 rows.** Make exactly these
replacements in `RULES.md`.

Replace:
```
**Status values:** `ENFORCED` · `PARTIAL` (what is missing is noted)
```
with:
```
**Status values:** `ENFORCED` (every statically checkable clause is reported; clauses no static
check can judge are noted, not counted) · `PARTIAL` (what is missing is noted)
```

Replace:
```
## Upstream style-guide rules (Phase 2 maps these)

Sources: Go Code Review Comments, Go Test Comments, Go Doc Comments, Effective Go, the Google Go Style Guide and the Uber Go Style Guide; anchors are in `docs/research/upstream-rules.md`.
```
with:
```
## Upstream style-guide rules (mapped in Phase 2)

Sources: Go Code Review Comments, Go Test Comments, Go Doc Comments, Effective Go, the Google Go Style Guide and the Uber Go Style Guide; anchors are in `docs/research/upstream-rules.md`.

The evidence for `UP-n` is `e2e/testdata/upstream/up<NNN>/`, pinned by `e2e/testdata/upstream/expected.txt` and `TestUpstreamStatusMatchesEvidence`; a golden update that removes a line under an ENFORCED row re-statuses that row in the same commit. The mapping is documented in `docs/research/upstream-probe.md`.
```

Replace:
```
| GS-63 | `fmt.Appendf` | modern-go-guidelines Go 1.19 | tricorder `sprintfbytes` | ENFORCED | P1 |
```
with:
```
| GS-63 | `fmt.Appendf` | modern-go-guidelines Go 1.19 | tricorder `sprintfbytes` — missing: spread-argument `fmt.Sprint*(format, args...)` calls (P4) | PARTIAL | P4 |
```

Replace:
```
| GS-83 | `b.Loop()` | modern-go-guidelines Go 1.24 | tricorder `benchloop` | ENFORCED | P1 |
```
with:
```
| GS-83 | `b.Loop()` | modern-go-guidelines Go 1.24 | tricorder `benchloop` (the three `b.N` loop forms; deliberately skips loops that call `StopTimer`/`StartTimer`/`ResetTimer`) — missing: benchmarks where `b.N` also appears outside the loop (P4) | PARTIAL | P4 |
```

Replace:
```
| GS-86 | `new(expr)` | modern-go-guidelines Go 1.26 | tricorder `newval` + modernize `newexpr` | ENFORCED | P1 |
```
with:
```
| GS-86 | `new(expr)` | modern-go-guidelines Go 1.26 | tricorder `newval` (compile-time constant initializers only); modernize `newexpr` (`func f(x T) *T { return &x }` helpers only) — missing: non-constant values and other `&tmp` forms (P4) | PARTIAL | P4 |
```

Replace:
```
| EG-D2 | `new(expr)` | Effective Go #allocation_new | tricorder `newval` + modernize `newexpr` | ENFORCED | P1 |
```
with:
```
| EG-D2 | `new(expr)` | Effective Go #allocation_new | tricorder `newval` (compile-time constant initializers only); modernize `newexpr` (`func f(x T) *T { return &x }` helpers only) — missing: non-constant values and other `&tmp` forms (P4) | PARTIAL | P4 |
```

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
grep -c 'UNMAPPED' RULES.md
grep -c '| PARTIAL | P4 |' RULES.md
```
Expected: `1`, which is only the status-definition line, then `4`.

- [ ] **Step 5: Run the invariant to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
go test -tags e2e -count=1 -v ./e2e -run TestUpstreamStatusMatchesEvidence
```
Expected: the output contains `checked 124 UP rows against 124 fixture directories` and
`--- PASS: TestUpstreamStatusMatchesEvidence`. The last line starts with
`ok  	github.com/jacaudi/tricorder/e2e`.

- [ ] **Step 6: Write the failing anchor tests.** In `tricorder_test.go`, change the import
block to:

```go
import (
	"regexp"
	"slices"
	"strings"
	"testing"
)
```

and append this to the end of the file:

```go

func TestMissingAnchors(t *testing.T) {
	rules := `| <a id="tr-ctxname"></a>TR-ctxname | … |`
	tests := []struct {
		name  string
		names []string
		want  []string
	}{
		{name: "present", names: []string{"ctxname"}, want: nil},
		{name: "absent", names: []string{"chandir"}, want: []string{"chandir"}},
		{name: "prefix_only", names: []string{"ctx"}, want: []string{"ctx"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := missingAnchors(rules, tt.names); !slices.Equal(got, tt.want) {
				t.Errorf("missingAnchors(%q) = %q, want %q", tt.names, got, tt.want)
			}
		})
	}
}

func TestAnalyzerURLsHaveRulesAnchors(t *testing.T) {
	var names []string
	for _, a := range All() {
		if want := "RULES.md#tr-" + a.Name; !strings.HasSuffix(a.URL, want) {
			t.Errorf("rule %s URL = %q, want it to end in %q", a.Name, a.URL, want)
		}
		names = append(names, a.Name)
	}
	if missing := missingAnchors(readFile(t, "RULES.md"), names); len(missing) > 0 {
		t.Errorf("RULES.md lacks the anchors for %q", missing)
	}
}
```

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
go test -count=1 -run Anchor .
```
Expected: a build failure that contains `undefined: missingAnchors`.

- [ ] **Step 7: Implement `missingAnchors`.** Append this to the end of `tricorder_test.go`:

```go

// missingAnchors returns the rule names whose RULES.md anchor
// <a id="tr-<name>"></a> does not appear in rules.
func missingAnchors(rules string, names []string) []string {
	var missing []string
	for _, name := range names {
		if !strings.Contains(rules, `<a id="tr-`+name+`"></a>`) {
			missing = append(missing, name)
		}
	}
	return missing
}
```

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
go test -count=1 -run Anchor -v .
```
Expected: the output contains `--- PASS: TestMissingAnchors` and
`--- PASS: TestAnalyzerURLsHaveRulesAnchors`, and the last line starts with
`ok  	github.com/jacaudi/tricorder`.

- [ ] **Step 8: Run the full gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
task ci
```
Expected: exit status 0. `lint` prints `0 issues.`, and the output contains
`ok  	github.com/jacaudi/tricorder/e2e`.

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
git add RULES.md e2e/e2e_test.go tricorder_test.go
git commit -q -F - <<'EOF'
docs(rules): map all 124 upstream rows with an evidence invariant

Every RULES.md UP row gets a proven status, its linters and the phase
that owns what is missing (cells from docs/research/upstream-probe.md).
TestUpstreamStatusMatchesEvidence ties each status to the golden (D46).
M2: new(expr), fmt.Appendf and b.Loop rows become PARTIAL; a test ties
each analyzer URL to its RULES.md anchor (D53).

Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>
EOF
git cat-file -p HEAD | grep -c '^gpgsig '
git status --porcelain
```
Expected: `1`, then nothing.

---

### Task 4: Config batch A (design §7, D48, D49)

**Files:**
- Modify: `config/golangci.yml`, `e2e/testdata/upstream/expected.txt` (via `-update`), `RULES.md` (22 changed lines: the 23 listed rows, minus UP-107, whose cells do not change)

**Interfaces:**
- Consumes (Task 3): `TestUpstreamStatusMatchesEvidence`, and the generator script from
  Task 3 Step 3 (repeated below with the argument `final`).
- Produces: the final config, the final golden (215 lines), and the final RULES.md UP rows.

- [ ] **Step 1: Record the churn baseline (read-only).**

This step reads the baseline config from `main`. Task 4 never changes `main`, so the baseline
stays right even if the step is re-run.

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
WT=~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
S="${TMPDIR:-/tmp}/go-tricorder-phase2-churn"
rm -rf "$S"
mkdir -p "$S"
git show main:config/golangci.yml > "$S/before.yml"
git -C ~/src/github/stormglass status --porcelain | wc -l
git -C ~/src/github/stormglass rev-parse --short HEAD
(cd ~/src/github/stormglass && "$WT/bin/custom-gcl" run --output.json.path stdout --show-stats=false -c "$S/before.yml" ./... 2>/dev/null | jq -r '.Issues[] | "\(.FromLinter) \(.Pos.Filename):\(.Pos.Line) \(.Text)"' | sort > "$S/sg-before.txt")
wc -l < "$S/sg-before.txt"
bin/custom-gcl run --output.json.path stdout --show-stats=false ./... 2>/dev/null | jq '.Issues | length'
```
Expected:
- `0`: stormglass is clean.
- `aef62c4`: stormglass's HEAD.
- The stormglass finding count: `439` at `aef62c4`. If the HEAD differs, record whatever it
  prints. If the count is `0`, the run failed: report BLOCKED.
- `0` for go-tricorder.

- [ ] **Step 2: Add the settings, which makes the golden fail.** Make exactly these six edits
to `config/golangci.yml`.

Edit 1. Replace:
```yaml
    # banned calls (§7, §10, §15.1; D13, D37)
    - forbidigo
    # go-tricorder's own analyzers
    - tricorder
```
with:
```yaml
    # banned calls (§7, §10, §15.1; D13, D37)
    - forbidigo
    # upstream catalogue (Phase 2 D48, D49): importas UP-21 (GB#protocol-buffer-messages-and-stubs),
    # embeddedstructfieldcheck UP-57/UP-76 (U#embedding-in-structs), perfsprint UP-109
    # (U#prefer-strconv-over-fmt), godot UP-27 (CRC#comment-sentences; defaults: period only).
    - importas
    - embeddedstructfieldcheck
    - perfsprint
    - godot
    # go-tricorder's own analyzers
    - tricorder
```

Edit 2. Replace:
```yaml
        # fleet floor
        - name: var-naming
        - name: package-comments
```
with:
```yaml
        # fleet floor
        # UP-5 (GD#initialisms): DDoS, iOS and gRPC keep one case, plus DB (Phase 2 D48).
        - name: var-naming
          arguments:
            - []
            - [DB, DDOS, IOS, GRPC]
        - name: package-comments
```

Edit 3. Replace:
```yaml
        - name: package-directory-mismatch
        - name: blank-imports
```
with:
```yaml
        - name: package-directory-mismatch
        - name: blank-imports
        # upstream catalogue (Phase 2 D48); the RULES.md UP row is named on each rule.
        # UP-1 (CRC#receiver-names): receiver names are one or two letters.
        - name: receiver-naming
          arguments:
            - max-length: 2
        # UP-10 (GD#package-names): no uninformative package names.
        - name: package-naming
          arguments:
            - check-extra-bad-name: true
              user-defined-bad-names: [utility, helper, lib, model, testhelper]
        # UP-21 (GD#import-renaming): import aliases follow package-name rules.
        - name: import-alias-naming
        # UP-22 (CRC#imports): no alias that repeats the package name.
        - name: redundant-import-alias
        # UP-69 (U#top-level-variable-declarations): omit a type the expression already has.
        - name: var-declaration
        # UP-78 (U#use-time-to-handle-time): Unix-time variables name their unit.
        - name: epoch-naming
        # UP-86, UP-87 (GD#nil-slices): nil slices, not []T{} or make([]T, 0).
        - name: enforce-slice-style
          arguments:
            - nil
        # UP-103 (U#reduce-nesting): at most five nested control blocks.
        - name: max-control-nesting
          arguments:
            - 5
```

Edit 4. Replace:
```yaml
        - name: (*github.com/spf13/viper.Viper).UnmarshalKey
          tag: mapstructure
          arg-pos: 1
```
with:
```yaml
        - name: (*github.com/spf13/viper.Viper).UnmarshalKey
          tag: mapstructure
          arg-pos: 1
        # UP-79 (U#use-field-tags-in-marshaled-structs): the next two entries cover the YAML
        # library go-standards §10 names, which reads json tags.
        - name: sigs.k8s.io/yaml.Marshal
          tag: json
          arg-pos: 0
        - name: sigs.k8s.io/yaml.Unmarshal
          tag: json
          arg-pos: 1
```

Edit 5. Replace:
```yaml
            - pkg: github.com/spf13/cobra
              desc: commands live in cmd/ (go-standards §6)
```
with:
```yaml
            - pkg: github.com/spf13/cobra
              desc: commands live in cmd/ (go-standards §6)
        # UP-68 (GD#flags): flags are defined only in package main; examples/ holds package main programs (D24).
        flags-in-main-only:
          files:
            - "!$test"
            - "!**/cmd/**"
            - "!**/examples/**"
          deny:
            - pkg: flag$
              desc: flags are defined only in package main (GD#flags)
            - pkg: github.com/spf13/pflag
              desc: flags are defined only in package main (GD#flags)
```

Edit 6. Replace:
```yaml
        - pattern: ^http\.(Handle|HandleFunc)$
          msg: "use an explicit http.ServeMux (Effective Go #web_server)"
```
with:
```yaml
        - pattern: ^http\.(Handle|HandleFunc)$
          msg: "use an explicit http.ServeMux (Effective Go #web_server)"
        # UP-64 (U#use-gouberorgatomic): modernize atomictypes skips exported fields; this catches the calls.
        - pattern: ^atomic\.(Add|And|Or|Load|Store|Swap|CompareAndSwap)(Int32|Int64|Uint32|Uint64|Uintptr)$
          msg: use the typed atomics such as atomic.Int64 (U#use-gouberorgatomic)

    # UP-21 (GB#protocol-buffer-messages-and-stubs): proto packages keep their pb suffix as the alias.
    importas:
      alias:
        - pkg: ^(.*/)?(\w+pb)$
          alias: ${2}

    # UP-57 (U#zero-value-mutexes-are-valid): no embedded mutexes; the default empty-line check covers UP-76.
    embeddedstructfieldcheck:
      forbid-mutex: true

    # UP-109 (U#prefer-strconv-over-fmt); errorf is off because verb-free fmt.Errorf is allowed (C08).
    perfsprint:
      errorf: false
```

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
bin/custom-gcl config verify -c config/golangci.yml
echo "verify exit $?"
sh scripts/floor-check.sh | tail -1
yamllint -s config/golangci.yml
echo "yamllint exit $?"
bin/custom-gcl run ./... 2>&1 | tail -1
go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected 2>&1 | tail -1
```
Expected, in order:
- `verify exit 0`
- `ok   10 every added exclusion rule and path carries a deviation: head comment`
- `yamllint exit 0`
- `0 issues.` (go-tricorder stays clean)
- `FAIL`, because the golden is now stale

- [ ] **Step 3: Update the golden, then watch the invariant fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
wc -l < e2e/testdata/upstream/expected.txt
go test -tags e2e -count=1 ./e2e -run TestUpstreamStatusMatchesEvidence 2>&1 | grep ' but ' | sed 's/^ *//' | sort
```
Expected: a line starting with `ok  	github.com/jacaudi/tricorder/e2e`, then `215`, then
exactly these 11 lines:
```
up010: GAP but 12 golden lines
up021: GAP but 2 golden lines
up022: GAP but 1 golden lines
up068: GAP but 2 golden lines
up069: GAP but 1 golden lines
up076: GAP but 2 golden lines
up078: GAP but 1 golden lines
up086: GAP but 1 golden lines
up087: GAP but 1 golden lines
up103: GAP but 1 golden lines
up109: GAP but 3 golden lines
```

- [ ] **Step 4: Move the 23 rows to their final cells.** Run the Task 3 Step 3 script again,
with the argument `final` in place of `task3`. The script body is the same:

```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
uvx python - final <<'EOF'
import re, sys
stage = sys.argv[1]  # "task3" or "final"
doc = open("docs/research/upstream-probe.md").read()
def table(title):
    sec = doc.split(title, 1)[1]
    rows = {}
    for line in sec.splitlines()[1:]:
        if line.startswith("### ") or line.startswith("## "):
            break
        m = re.match(r"^\| (UP-\d+) \| (.*) \| (ENFORCED|PARTIAL|GAP|DECLINED|NOT-STATIC) \| (\S+) \|$", line)
        if m:
            rows[m.group(1)] = (m.group(2), m.group(3), m.group(4))
    return rows
final = table("### Final cells (after Task 4)")
task3 = table("### Task 3 cells for the 23 rows that Task 4 changes")
assert len(final) == 124, len(final)
assert len(task3) == 23, len(task3)
cells = dict(final)
if stage == "task3":
    cells.update(task3)
out = []
for line in open("RULES.md").read().splitlines():
    m = re.match(r"^\| (UP-\d+) \| ", line)
    if m:
        parts = line.split(" | ")
        assert len(parts) >= 6, line
        e, s, p = cells[m.group(1)]
        line = " | ".join(parts[:3] + [e, s, p + " |"])
    out.append(line)
open("RULES.md", "w").write("\n".join(out) + "\n")
EOF
grep '^| UP-[0-9]* |' RULES.md | awk -F' [|] ' '{print $(NF-1)}' | sort | uniq -c | awk '{print $2, $1}'
```
Expected: exactly these five lines:
```
DECLINED 13
ENFORCED 38
GAP 38
NOT-STATIC 1
PARTIAL 34
```

- [ ] **Step 5: Run the final-state checks (design §10, criterion 3)**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
go test -tags e2e -count=1 ./e2e -run TestUpstream
go test -tags e2e -count=1 ./e2e -run TestUpstream
go test -tags e2e -count=1 ./e2e -run TestUpstream
go test -tags e2e -count=1 -v ./e2e -run TestUpstreamStatusMatchesEvidence 2>&1 | grep -c 'checked 124 UP rows against 124 fixture directories'
wc -l < e2e/testdata/upstream/expected.txt
```
Expected: three lines starting with `ok  	github.com/jacaudi/tricorder/e2e`, then `1`, then
`215`.

- [ ] **Step 6: Measure churn after the change (read-only), and record it**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
WT=~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
S="${TMPDIR:-/tmp}/go-tricorder-phase2-churn"
(cd ~/src/github/stormglass && "$WT/bin/custom-gcl" run --output.json.path stdout --show-stats=false -c "$WT/config/golangci.yml" ./... 2>/dev/null | jq -r '.Issues[] | "\(.FromLinter) \(.Pos.Filename):\(.Pos.Line) \(.Text)"' | sort > "$S/sg-after.txt")
comm -13 "$S/sg-before.txt" "$S/sg-after.txt" | awk '{r=$1} r=="revive" {split($3,a,":"); r=r"/"a[1]} {print r}' | sort | uniq -c | awk '{print $2, $1}'
comm -13 "$S/sg-before.txt" "$S/sg-after.txt" | wc -l
git -C ~/src/github/stormglass status --porcelain | wc -l
```
Expected at stormglass `aef62c4`, the five lines:
```
embeddedstructfieldcheck 2
godot 13
revive/enforce-slice-style 9
revive/epoch-naming 5
revive/import-alias-naming 2
```
then `31`, then `0`.
- If any single setting adds more than 20, report BLOCKED and name it. The churn rule would
  require its own commit, and the design measured ≤ 13.
- If the numbers differ, that is not a failure while every setting stays ≤ 20. This is true
  whether stormglass's HEAD printed in Step 1 is still `aef62c4` or not. Record the actual numbers, and use the actual total in the commit
  message below in place of `31`.

Put the per-linter counts and the total in the task report.

- [ ] **Step 7: Run the full gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
task ci
```
Expected: exit status 0.
- `lint` prints `0 issues.`.
- `floor:check` prints `ok   10`.
- The output contains `ok  	github.com/jacaudi/tricorder/e2e`.

- [ ] **Step 8: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
git add config/golangci.yml e2e/testdata/upstream/expected.txt RULES.md
git commit -q -F - <<'EOF'
feat(config): close upstream-catalogue gaps with existing linters (batch A)

Enable importas, embeddedstructfieldcheck, perfsprint and godot, add
revive receiver-naming, package-naming, import-alias-naming,
redundant-import-alias, var-declaration, epoch-naming,
enforce-slice-style and max-control-nesting, extend var-naming,
musttag, depguard (flag/pflag outside cmd/ and examples/) and
forbidigo (raw atomics). Churn: stormglass +31, go-tricorder +0
(no setting over 20). RULES.md rows and the golden move with it.

Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>
EOF
git cat-file -p HEAD | grep -c '^gpgsig '
git status --porcelain
```
Expected: `1`, then nothing.

---

### Task 5: Roadmap (design §8.3)

**Files:**
- Modify: `docs/roadmap.md`

**Interfaces:**
- Consumes: the final RULES.md rows from Task 4.
- Produces: nothing code-facing.

This task changes documentation only, so it has no observable behaviour. Its test is the
coverage check in Step 1, which fails before the edits and passes after them.

- [ ] **Step 1: Run the coverage check to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
uvx python - <<'EOF'
import re
rm = open("docs/roadmap.md").read()
miss = []
for l in open("RULES.md"):
    m = re.match(r"^\| (UP-\d+) \| .* \| (P[356]) \|$", l.rstrip())
    if m and not re.search(re.escape(m.group(1)) + r"\b", rm):
        miss.append(m.group(1))
print(len(miss), "missing")
EOF
```
Expected: `70 missing`. That is every P3, P5 and P6 row: 5 P3, 63 P5 and 2 P6.

- [ ] **Step 2: Apply the roadmap edits.** Make exactly these replacements in
`docs/roadmap.md`.

Replace `## Phase 1: Foundation plus first batch (designed; next up)` with
`## Phase 1: Foundation plus first batch (done 2026-09-28)`.

Replace:
```
## Phase 2: Map the upstream catalogue

Most of the upstream catalogue is probably already covered by revive, staticcheck, gocritic and
vet, but that hasn't been proven.
```
with:
```
## Phase 2: Map the upstream catalogue (done 2026-09-28)

Most of the upstream catalogue is probably already covered by revive, staticcheck, gocritic and
vet, but that hasn't been proven.

**Result** (design `docs/designs/2026-09-28-go-tricorder-phase2-design.md`, evidence
`docs/research/upstream-probe.md`): the 124 UP rows are 38 ENFORCED, 34 PARTIAL, 38 GAP,
13 DECLINED and 1 NOT-STATIC, each pinned by `e2e/testdata/upstream/` and
`TestUpstreamStatusMatchesEvidence`. The GAP rows and missing PARTIAL clauses are listed in
Phases 3, 5 and 6 below.
```

Replace:
```
3. Enable or tune any existing linter settings that close gaps. Examples: the revive rules
   `receiver-naming`, `error-strings` and `bare-return` (`var-naming`, `indent-error-flow` and
   `unexported-return` are already on via the fleet floor); staticcheck ST1003/ST1016; gocritic
   checkers. **Churn rule**
```
with:
```
3. Enable or tune any existing linter settings that close gaps. The settings enabled are in
   the Phase 2 design (D48, D49); revive `bare-return` stays off (D37), and revive
   `string-format` is not used (D54). **Churn rule**
```

Replace:
```
- **Panics:** `libpanic`: no `panic` in non-main, non-test code outside `Must*` functions and
  panic-to-error functions (design D36; Effective Go #panic).
```
with:
```
- **Panics:** `libpanic`: no `panic` in non-main, non-test code outside `Must*` functions and
  panic-to-error functions (design D36; Effective Go #panic).
- **From the Phase 2 mapping** (RULES.md rows with Phase `P3`):
  - UP-47: library panics (the `libpanic` item above);
  - UP-48: no `panic` in tests; use `t.Fatal`/`t.FailNow`;
  - UP-117: `t.Fatal` inside a range loop that is not inside `t.Run`;
  - UP-54: cobra `RunE` uses `cmd.Context()`, not `context.Background()` (with the Cobra rules;
    go-standards §13.1's `main` legitimately calls `Background`);
  - UP-83: argument count and option values (open conflict: builders vs option structs).
```

Replace:
```
- Candidate: `slices.Clone` / `bytes.Clone`, no auto-fix, because the upstream fix isn't
  nil-preserving. Decide in this phase's brainstorm.
```
with:
```
- Candidate: `slices.Clone` / `bytes.Clone`, no auto-fix, because the upstream fix isn't
  nil-preserving. Decide in this phase's brainstorm.
- Missing forms of the Phase 1 idiom rules (RULES.md GS-63, GS-83, GS-86, EG-D2; Phase 2
  D53): spread-argument `fmt.Sprint*(format, args...)` for `fmt.Appendf`; benchmarks where
  `b.N` also appears outside the loop; `new(expr)` for non-constant values and other `&tmp`
  forms.
```

Replace:
```
These are the GAP rows produced by Phase 2. Likely candidates, to confirm in P2:
- no `Get` prefix on getters;
- `Must*` naming;
- subtest names without spaces;
- got-before-want in failure messages;
- `%q` instead of `'%s'`;
- flags defined only in `main`;
- `typednilerr`: never return a typed-nil pointer as an `error`. No existing linter catches it
```
with:
```
These are the gaps confirmed by the Phase 2 probe: every RULES.md UP row with Phase `P5`,
grouped by theme (GAP rows and the missing clauses of PARTIAL rows). Revive `string-format`
could have covered several of them but races (Phase 2 D54), so they need analyzers.
- **Naming:** getters without `Get` (UP-6); one-method interfaces named `-er` (UP-7);
  canonical method names and signatures (UP-8); plural package names (UP-11); constructor
  `NewT` → `New` (UP-13); names that repeat a receiver, param, result or variable type
  (UP-14, UP-15); a package named like a common variable (UP-17); `Must*` naming and call
  sites (UP-19; open conflict: validate at first use); value-returning printf wrappers ending
  in `f` (UP-20); receiver `me` and abbreviation (UP-1); the `k` constant prefix (UP-4).
- **Imports:** alias consistency across files and the `pkg` suffix on collisions (UP-21);
  aliases with no collision (UP-22); commented blank imports in libraries (UP-24).
- **Doc comments:** "reports whether" without "or not" (UP-29); `@deprecated` and mid-paragraph
  deprecation notices (UP-30); `MARKER(uid):` notes (UP-31); command-form `package main`
  comments (UP-28); `Example*` in non-test files (UP-33).
- **Errors:** trailing `?` in error strings (UP-34); concrete error result types (UP-38, with
  `typednilerr` below); in-band `-1`/`""` sentinels (UP-40); "failed to"/"error" filler
  (UP-41); `%w` at the end except for sentinel categories (UP-42); errors compared by string
  (UP-43); log and return (UP-44, `logandreturn` below); exit once in `main` (UP-49).
- **Context and concurrency:** custom context types (UP-53); a ctx param without an `error`
  result (UP-55); `*sync.Mutex` fields (UP-57); copying values with pointer-only methods
  (UP-58); pointer receivers on map types (UP-59); fire-and-forget goroutines (UP-61);
  `t.Fatal` inside `wg.Go`/`errgroup.Go` closures (UP-62); `Lock()` without `defer Unlock()`
  (UP-65).
- **Types and API shape:** `*string` params only dereferenced (UP-71); zero-value RHS in
  `var _ I = …` (UP-72); exported test doubles outside `<pkg>test` (UP-73); int durations and
  unit-less time names (UP-78); type aliases outside migration (UP-81); copying slices and maps
  at boundaries (UP-84).
- **Declarations and control flow:** `var x = v` inside funcs (UP-85); `x := T{}` for structs
  (UP-86); `s == nil` emptiness tests (UP-87); zero-value fields in keyed literals (UP-90);
  brace placement (UP-91); const/var/type grouping (UP-93); the same variable assigned in both
  branches (UP-94); scope reducible with if-init (UP-95); raw strings to avoid escapes
  (UP-96); a named constant on the left of `==` (UP-97); line-broken signatures, conditions and
  case lists (UP-98); a result name that repeats its type (UP-100).
- **Strings and fmt:** `%q` instead of `'%s'` outside `fmt.Sprintf` (UP-106); a format held in
  a non-const variable (UP-107); `Fprintf` with nothing to format (UP-108); `[]byte("const")`
  inside loops (UP-110).
- **Tests:** got before want, got/want wording, name the function (UP-115); table rows
  identified by index (UP-116); whole-struct comparison (UP-120, low priority); subtest names
  without spaces, slashes or escapes (UP-121); branching bools or func fields in test tables
  (UP-123).
- `typednilerr`: never return a typed-nil pointer as an `error`. No existing linter catches it
```

Replace:
```
(Removed from this list because existing linters cover them: printf wrappers ending in `f`
(`goprintffuncname`), test helpers calling `t.Helper()` (`thelper`), exiting with pending defers
(gocritic `exitAfterDefer`), and goroutines in `init()` (`gochecknoinits`).)
```
with:
```
(Removed from this list because existing linters cover them: printf wrappers ending in `f`
(`goprintffuncname`, for wrappers without results), test helpers calling `t.Helper()`
(`thelper`), exiting with pending defers (gocritic `exitAfterDefer`), goroutines in `init()`
(`gochecknoinits`), and flags defined only in `main` (depguard `flags-in-main-only`, Phase 2).)
```

Replace:
```
- Revisit any other rule that needs a whole-program view (for example, generics with a single
  instantiation, from Google's decisions). Low priority.
```
with:
```
- Revisit any other rule that needs a whole-program view (for example, generics with a single
  instantiation, from Google's decisions: RULES.md UP-82). Low priority.
- An exported interface used only inside its own package (RULES.md UP-74's missing clause).
```

Replace:
```
- **Adding a rule:** update `RULES.md` in the same commit as the analyzer.
```
with:
```
- **Adding a rule:** update `RULES.md` in the same commit as the analyzer.
- **Upstream golden:** after a golangci-lint bump or a config change, run
  `go test -tags e2e ./e2e -run TestUpstreamCatalogueMatchesExpected -update` and review the
  `e2e/testdata/upstream/expected.txt` diff. A removed line under an ENFORCED row re-statuses
  that row in the same commit (Phase 2 D46). Keep each package-name fixture directory
  (`up009/*`, `up010/*`, `up012/foo`) to a single `.go` file: revive `package-naming` reports
  once per directory, on whichever file it reaches first.
- **revive `string-format`:** do not enable it while its data race is unfixed upstream
  (`rule/string_format.go`, Phase 2 D54).
```

- [ ] **Step 3: Run the coverage check to verify it passes**

Run the Step 1 block again. Expected: `0 missing`.

- [ ] **Step 4: Run the full gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
task ci
```
Expected: exit status 0.

- [ ] **Step 5: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase2
git add docs/roadmap.md
git commit -q -F - <<'EOF'
docs(roadmap): record Phase 2 results and the P3/P4/P5/P6 gap lists

Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>
EOF
git cat-file -p HEAD | grep -c '^gpgsig '
git status --porcelain
```
Expected: `1`, then nothing.
