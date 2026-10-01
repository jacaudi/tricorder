# go-tricorder Phase 3, slice 3b: Cobra rules and D92 — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development
> (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use
> checkbox (`- [ ]`) syntax for tracking.

**Goal:** Land slice 3b of Phase 3: the `strenumcodec` `Secret` guard (D92), three shared helpers,
five new tricorder analyzers (`flagname`, `persistflag`, `cobrahelp`, `cobraout`, `cobractx`),
the go-standards text they need, and the RULES.md rows that prove them.

**Architecture:**
- **Fix (design D92, D98).** `strenumcodec` never treats a type named `Secret` as a string enum.
  The name lives once, in `typeident.SecretName`, which `secretfield` uses too.
- **Helpers (design §6.0, D94, D96).** Each lands in the task of its first consumer.
  - `internal/constident` reads a constant string or the constant `true` from an expression, for
    `flagname`, `persistflag`, `cobrahelp` and `cobraout`.
  - `internal/flagident` single-sources "which call defines a pflag flag", for `flagname` and
    `persistflag`.
  - `internal/varident` single-sources "the one value a local variable is assigned", for
    `persistflag` and `cobraout`.
- **`cobraident.Handlers` (design D97)** returns outermost handler bodies only, so `cobraout` and
  `cobractx` walk each returned body and see every statement once.
- **Analyzers (design §6).** Each is one `analyzers/<rule>/` package plus one line in `All()`
  (Phase 1 §4.1). Each lands with:
  - its analysistest data;
  - its `e2e/testdata/current/` fixture and golden lines;
  - its RULES.md rows;
  - the upstream-golden check, with the design §9.2 suppression where one is predicted.
- **Config (design §6.2).** `persistflag` replaces the forbidigo `PersistentFlags` pattern, which
  is removed in the same commit.
- **Text (design §10.9, §10.13, §10.14, §12).** One script applies the closing wording to
  `docs/proposed/`, the roadmap, the README, the Phase 1 design and the RULES.md header.

**Tech Stack:**
- Go 1.27.1 host toolchain; the module targets `go 1.26.0`.
- `golang.org/x/tools v0.50.0`.
- golangci-lint v2.14.0, built as `bin/custom-gcl` with the tricorder plugin.
- Task 3.53.1, jq, and `uvx python` (for the edit script).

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
> - For Task 6, also paste **Slice done criteria**. The controller runs those criteria itself after
>   Task 6's review is clean; the builder does not.
> - **The final whole-branch review (owner's instruction, 2026-09-30).** In addition to the usual
>   integration review, instruct the reviewer to verify every decision (design D92–D102 and this
>   plan's rulings) and every factual claim in the branch against Go best practice and industry
>   standards, with sources, and to list what it could not verify.
> - At the handoff, show jacaudi the D72 go-standards diff: run
>   `rtk proxy git -C ~/src/github/go-tricorder diff main...feat/go-tricorder-phase3b -- docs/proposed`
>   before the merge.

**Run contract:** (verbatim from the design, §14, with `<x>` = `b`; agreed with jacaudi 2026-09-28)
- **Integration:** (a) merge locally into `main` when green, then remove the worktree.
- **Base branch:** `main`. Each slice forks from `main` after the previous slice has merged (D57).
- **Remote / forge:** none. `git remote get-url origin` prints "No such remote 'origin'", so there is no push and no PR.
- **Ownership:** github.com/jacaudi/tricorder (the intended path) is owned by the user; moot for option (a).
- **Direct push to base branch:** never.
- **Branch / worktree:** `feat/go-tricorder-phase3b` at `.worktrees/feat/go-tricorder-phase3b`.
- **Sanctioned test command:** `task ci`. The detector's first match is `task test`; `ci` is the full gate, as in Phase 2.
- **Sanctioned environment:** host toolchain (Go 1.27.1, task 3.53.1, git 2.50.1). There is no `.devcontainer/`.
- **New dependencies:** none in the root module. Test-only: `e2e/testdata/current/go.mod` gains `github.com/stretchr/testify v1.12.1` in slice 3c (§11.1).
- **Outside the worktree:** read-only churn copies of stormglass, fleet-cli and diyddns, made in the session scratchpad from the D58 commits. Never write to those repos, and never run their tasks. `~/.config/reference/` and `~/.claude/` are never written; D72 needs jacaudi's yes before any copy to `~/.config/reference/`.
- **Network:** allowed for `golangci-lint custom`, module downloads and `govulncheck`.
- **Boundaries:** 8 h wall clock per run; dispatch cap 6 × tasks + 6; 2 h without a task completing.
- **Between slices:** each run ends with its handoff (the Rulings list and the D72 go-standards diff). jacaudi starts the next slice's session.

## Global Constraints

These apply to every task. The per-task briefs repeat none of them, so read this section first.

- **Worktree.** `WT` is `~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b`.
  - Every relative path in this plan is relative to `$WT`.
  - When you create or edit a file with an editing tool, give it the absolute path under `$WT`.
  - Write only inside `$WT`. The one exception is the scratch directory
    `/tmp/go-tricorder-phase3b/`, for the edit script, the churn script, the churn
    copies and the fresh lint caches.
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
    raw, so every `Expected:` in this plan is the raw output.
- **Expected output.**
  - `Expected:` quotes what the command prints.
  - Leading and trailing spaces on a line are not significant: `wc -l` pads its numbers.
  - "Contains" means the line appears somewhere in the output.
- **Pins.**
  - The root `go.mod` stays `go 1.26.0`. Its direct requires are exactly
    `golang.org/x/tools v0.50.0` and `github.com/golangci/plugin-module-register v0.1.2`;
    `pins_test.go` enforces this.
  - Add no dependency anywhere in this slice. The cobra and pflag packages under each
    `testdata/src/github.com/spf13/` are hand-written stubs, not dependencies.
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
- **Tests first.** Every task that changes behaviour shows its failing test before the
  implementation (TDD). Task 6 is documentation only; its Test note says what proves it.
- **Golden files.**
  - `e2e/testdata/upstream/expected.txt` is only ever written by
    `go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update`.
    Never hand-edit it.
  - `e2e/testdata/current/expected.txt` is hand-maintained. Each task gives its full new content;
    replace the whole file with it.
- **Config.** This slice changes `config/golangci.yml` in one task only: Task 2 removes the
  forbidigo `PersistentFlags` entry and updates the comment above the forbidigo settings. Never
  enable revive `string-format`, `gofumpt`, `gci`, `funcorder`, `decorder`, revive `bare-return`
  or revive `argument-limit` (argument-limit belongs to slice 3d).
- **Analyzer boundaries (design D65, D94).** An analyzer imports only `golang.org/x/tools`, the
  standard library and
  `internal/{gover,scope,typeident,enumident,cobraident,flagident,varident,constident}`.
  It never imports another analyzer.
- **Go style.** The code in this plan already follows the Go 1.26 modern-Go guidelines and lints
  clean under `config/golangci.yml`. Type it exactly; change it only where a step tells you to.
- **Done.** Every task ends with `task ci` passing: `fmt:check`, `tidy:check`, `lint`, `vuln`,
  `test`, `floor:check` and `e2e`. Tasks 0–5 also run the self-lint once more on a fresh cache,
  and so does a fix round that changes Go code:
  `rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3b/lint-cache.XXXXXX) bin/custom-gcl run"`,
  which must print `0 issues.`.
- **Churn (design D58, §11.2).** The run contract's "session scratchpad" for this run is the
  fixed directory `/tmp/go-tricorder-phase3b/churn/`, because a builder has no access to
  the planning session's scratchpad path.
  - Churn is measured only with `/tmp/go-tricorder-phase3b/churn.sh`, whose content is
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
root=/tmp/go-tricorder-phase3b/churn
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
    cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
    rtk proxy git status --porcelain
    ```
    Expected: no output. If it prints anything, report BLOCKED with that output. Never discard
    or stash changes.
  - A re-dispatch that carries a controller ruling to resume skips that check. The ruling names
    the step to resume from and lists the steps already applied. Continue from the named step,
    and never re-run an already-applied edit script or "insert"/"replace" step.
  - A fix round after a critic's review edits on top of the task's commit and adds a new commit.
    It never re-runs the task's edit script or insert/replace steps.
- **Failure and rollback.**
  - If a step's `Expected:` does not match, do not change fixtures, hand-edit the upstream
    golden, or edit RULES.md beyond the step's text to force a match. Report the actual output;
    the controller rules on it against the spec.
  - **One exception, from the design (§9.2):** an unpredicted new upstream-golden line that is
    not the task's evidence gets the same suppression as the predicted one. Append
    ` //nolint:tricorder // <rule>: incidental, not UP-<n> evidence` to the reported line,
    where `<n>` is the fixture directory's number without leading zeros. Then re-run
    `rtk proxy task go:gcl:build` and
    `rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update`
    (each as its own line in a Run block that starts with `# raw output` and `cd $WT`), and run
    `rtk proxy task ci` again. Add the edited fixture file, which is
    `e2e/testdata/upstream/<the path in the golden line>`, to the task's `git add` line, and list
    the line in your report. A new line that looks like genuine evidence for its own row
    is a design defect: report it, never suppress it.
  - **A reported line that already ends in a comment.** Appending a nolint after an existing
    `// …` comment makes it part of that comment, and it suppresses nothing. Instead, move the
    existing comment's text behind the nolint's explanation, so the line reads
    `<code> //nolint:tricorder // <rule>: incidental; <original comment text without its //>`
    (design §9.2). This plan's one predicted line (Task 3) does not end in a comment.
  - If `task ci` fails after a task's changes, fix only within that task's files. If the failure
    is elsewhere, report BLOCKED with the failing command's output.
  - `git revert` of a task's commits undoes it. Never force-push; there is no remote.

## File structure

| File | Task | Responsibility |
|---|---|---|
| `analyzers/strenumcodec/strenumcodec.go`, `analyzers/strenumcodec/testdata/a/secret/secret.go` | 0 | The D92 `Secret` guard and its fixture |
| `internal/typeident/typeident.go`, `analyzers/secretfield/secretfield.go` | 0 | `typeident.SecretName` and its second user (D98) |
| `internal/constident/{doc,constident,constident_test}.go`, `internal/constident/testdata/a/*` | 1 | Constant reads (design §6.0, D96), and their tests |
| `internal/flagident/{doc,flagident,flagident_test}.go`, `internal/flagident/testdata/src/**` | 1 | The pflag definer rule (design §6.0), and its tests |
| `internal/varident/{doc,varident,varident_test}.go`, `internal/varident/testdata/a/*` | 2 | The only-assignment lookup (design §6.0), and its tests |
| `analyzers/<rule>/**` | 1–5 | One analyzer per task |
| `tricorder.go` | 1–5 | One import and one `All()` line per analyzer |
| `e2e/testdata/current/<rule>.go`, `e2e/testdata/current/expected.txt` | 1–5 | The `current/` fixture and its golden |
| `config/golangci.yml` | 2 | The forbidigo `PersistentFlags` entry is removed |
| `e2e/testdata/upstream/up054/cmd/up054.go` | 3 | Design §9.2 suppression |
| `internal/cobraident/cobraident.go`, `internal/cobraident/testdata/src/a/a.go` | 4 | `Handlers` returns outermost bodies (D97); its godoc names what it skips |
| `e2e/testdata/upstream/expected.txt` | 5 | Upstream golden (+1 line, 217 → 218) |
| `RULES.md` | 0–6 | TR, GS, SR and UP rows (design §9); the header's decision range |
| `docs/proposed/go-standards.md`, `docs/proposed/12-factor-go-mapping.md`, `docs/roadmap.md`, `README.md`, `docs/designs/2026-09-27-go-tricorder-design.md` | 6 | Slice-3b text (design §10.9, §10.13, §10.14, §12) |

**Plan-level rulings.** These are recorded here so that no builder has to decide them. Each one
that reads the design's wording one particular way says so; the slice handoff lists them for jacaudi.
The behaviour questions the two plan gates raised are design decisions now (D96–D102), not
rulings.
- **The helpers land with their first consumer** (design D94, D96). `internal/constident` and
  `internal/flagident` are built in Task 1 and `internal/varident` in Task 2, each with its own
  red and green step before the analyzer's. The slice keeps design §4.2's seven tasks, and each
  task is still one commit (D73).
- **Test layout** follows design D91. Analyzers and helpers with cobra or pflag stubs use GOPATH
  `testdata/src/...`; the stdlib-only `varident` and `constident` use a module-layout
  `testdata/a/go.mod`, as `strenumcodec` already does. Helper tests sit in the package they
  test; analyzer tests are external `<rule>_test` packages.
- **Red-step text.** An in-package helper test fails to compile with `undefined: <Func>`. An
  external analyzer test fails with `no non-test Go files`. Both are the same reason: the code
  under test does not exist yet.
- **No task is a rewrite.** Task 0 edits a few lines of three existing files. Task 4 changes
  `cobraident.Handlers` as D97 decides, by adding one function and one call. Every
  `expected.txt` replacement only adds lines, as a registry entry does (Phase 1 D42(8)). No task
  carries a `Kind:` mark, so no blind A/B runs in this slice.
- **Task 0's fixture is a new package**, `testdata/a/secret`. The existing one-constant `Secret`
  in `testdata/a/a.go` stays: it proves the two-constant floor. The new package's `Token` type has
  the same shape as its `Secret` and is reported, which proves the guard is by name only.
- **`flagname`'s pattern is a package-level `regexp` variable.** It is design §6.1's pattern,
  quoted. gochecknoglobals accepts a variable initialised by `regexp.MustCompile`, so it needs no
  exclusion (the plan gate confirmed lint stays at 0 issues).
- **`varident.SoleValue` gives up on a variable whose address is taken** (`&v`) in the body: a
  write through the pointer is an assignment the walk cannot see. Design §6.0 is silent on it;
  this is the conservative reading (it reports less, never more), found by plan gate 3.
- **`cobraout`'s constructor `F`** is declared in the package's non-test files (a function or a
  method, design D101). Each of its return statements returns exactly one expression. `var x = e`
  counts as a defining assignment, as `:=` and `=` do (design §6.0, `SoleValue`).
- **`cobraout` treats a literal that is called directly as unresolvable**
  (`(&cobra.Command{…}).Execute()`): design §6.4 resolves a call or an identifier, and "anything
  else is unresolvable".
- **`cobrahelp` reports "at the literal" as `lit.Pos()`**, as `httptimeout` and `srvtimeout` do.
  A `Short` that both ends with a period and starts lower-case gets both reports.
- **Generic handlers (carried from the slice-3a final review).** `cobraident.Handlers` skips an
  explicitly instantiated generic function (`RunE: h[T]`), as design §5.0's "anything else is
  skipped" says. Task 4 states it in the godoc and proves it with a fixture case.
- **Task 3 regenerates the golden twice,** in design §11.1(4)'s order: once to see `cobrahelp`'s
  incidental line, then again after the §9.2 suppression.
- **`cobraout`'s `current/` fixture fires both checks,** a handler write and an unsilenced
  `Execute`, so `expected.txt` gains two `cobraout` lines.
- **The forbidigo head comment loses `§6`** in Task 2. With the `PersistentFlags` entry gone, no
  forbidigo message cites go-standards §6.
- **Design §10.9's "gains … at its end"** is applied before the bullet's final period, as §6's
  existing `cobrarune` bullet reads ("Return errors (tricorder `cobrarune`).").
- **The RULES.md header and the roadmap's status line say `D57–D102`** after Task 6, the design's
  current decision range. Design §9.5's "closing tasks touch no RULES.md row" still holds: the
  header is not a row.
- **TR Source cells** follow design §9.5's form. `cobractx`'s names Google's guides, which are
  its source, in the abbreviations RULES.md already uses (`GD#contexts`,
  `GB#complex-command-line-interfaces`), and go-standards §6, which gains its bullet in Task 6.
- **Fix rounds add commits.** Design D73's "one commit per task" is the task's own commit; a fix
  round after a critic's review adds a signed commit on top, so the review loop can diff the fix
  (SDD). Never amend or squash.
- **Churn numbers in commit bodies** are the task's `Expected:` values. If the measured values
  differ, report them; the controller rules on it, and the commit body then carries the measured
  numbers. `cobrahelp` measures 0 / 14 / 5 against the design's estimate of 0 / ≤ 27 / 7.
- **Verified before writing.** Every file in this plan was built in a scratch copy of `main` at
  `653814a`, which is also the branch base. With all seven tasks applied, `task ci` passed
  there, the upstream golden had 218 lines, and the churn numbers below were measured. The plan
  text was then generated from those files and replayed, step by step, on a second clean clone;
  the replayed tree is identical to the scratch copy.

## Plan gate 1 dispositions

Plan gate 1 (sr-eng-review, on the plan's first revision) reproduced all seven tasks in its own
clone: every red
step failed as stated, `task ci` passed after each task, the golden went 217 → 218, churn
matched, and all 21 insert and replace anchors were unique. Its findings, and what this revision
did:

| Finding | Disposition |
|---|---|
| B1: `cobraout`'s `notReported` fixture set `SilenceUsage` in its own body, which exempted every other case in it; three wrong analyzers still passed | The assignment case moved to its own function (`setInCaller`), and a mixed-return constructor (`mixed`) was added. All three mutants now fail the test |
| B2: `varident.SoleValue` followed a package-level variable, against design §6.2's "a local variable" | `SoleValue` returns nil for a package-level variable (design §6.0 now says so). Fixtures: `global = 2; probe(global)` in `varident`, and the `shared` flag set in `persistflag` |
| S1: two checks tested the receiver expression's type, not the selected member | `persistflag` resolves the `PersistentFlags` callee again, so a call through an embedding struct is reported. `cobraout` compares the assigned selector with `cobra.Command`'s `SilenceUsage` field object. Fixtures: `promoted`, `setThroughWrapper`, `setOnLookalike` |
| S2: behaviour rulings would merge before jacaudi saw them | jacaudi decided them before execution: design D99 (`cobraout`'s function `C`; `persistflag`'s enclosing function). The remaining rulings above are readings the gate classed as legitimate, or recorded additions |
| S3: five design-specified branches had no proving fixture | One fixture each: `fs.Bool(three())` and `pflag.Other{}.Bool(…)` in `flagident`; `ranged`, `multi` and `summed` in `varident`; `registeredThroughVariable` in `persistflag`. Each mutant now fails |
| S4: duplicated code | jacaudi decided: design D96 (`internal/constident`), D97 (`cobraident.Handlers` returns outermost bodies) and D98 (`typeident.SecretName`) |
| Minors | TR-cobractx's Source cell names go-standards §6; Task 6 says to overwrite the script if present; the controller note says who runs the done criteria; the pflag `Lookup` and cobra `ValidArgsFunction` stubs mirror the real signatures; `stdStream`'s unreachable `IsField` check and `returnedLits`' discarded appends are gone; the `h[T]` godoc claim has a fixture; `cobraout`'s `current/` fixture fires both checks; Task 3 follows design §11.1(4)'s order. The hand-synced README rule count is parked below |

## Plan gate 2 dispositions

Plan gate 2 (sr-eng-review, on the gate-1 revision) replayed all seven tasks again from the plan
text: every `Expected:` matched, all 34 anchors were unique, and its tree was identical to the
author's. It verified every gate-1 disposition, ran about 150 mutants, and found:

| Finding | Disposition |
|---|---|
| B1: `varident.SoleValue` followed a parameter, or a variable of an enclosing function, that the body reassigns once | Design D100: `SoleValue` follows only a variable declared in the body it searches. Fixtures: `assignedParam`, `namedResult` and the `inner` literal parameter in `varident`; `addTo` in `persistflag`; `reassignedParameter` and `reassignedOuterVariable` in `cobraout` |
| S1: `task lint` reuses a cache keyed on package sources, so a new analyzer may not run on unchanged packages | Tasks 0–5 and the done criteria run the self-lint again on a fresh `GOLANGCI_LINT_CACHE`; it prints `0 issues.` |
| S2: nine surviving mutants | One fixture each: `os/exec`'s `child.Stdout` and `os.Stdout.WriteString` in `cobraout`'s `writes`; `atInit`, `loudWithHandler` and a two-line `ExecuteContext` in `silence`; `valued` and `accumulated` in `varident`; `hiddenShort` and `lookalike` in `cobrahelp`; multi-line definers in `flagname` and `persistflag`. Each mutant now fails |
| S3: two type-resolved readings were new and unseen | jacaudi approved them, with the method constructor: design D101 |
| S4: `cobrahelp` on a literal whose `Long` and `Example` are assigned afterwards | jacaudi decided: design D102 (reported; a documented false positive with a nolint escape). Fixture: `lateHelp` |
| Minors | The TDD constraint names the documentation-only exception; the done criteria say who runs them; the stale commit reference is gone; the failure rule adds the fixture to `git add`; Task 3's last block has its `Run:` label. The rest are parked below |

## Plan gate 3 dispositions

Plan gate 3 (sr-eng-review, scoped to the gate-2 revision) found no Blocking issue: 26 mutants
and 60 adversarial inputs against `SoleValue` and its two consumers held, every gate-2 disposition
was verified, and the plan's 56 `Create` blocks were byte-identical to the verified files. jacaudi
had said to proceed after this gate. Its findings, and what this revision did:

| Finding | Disposition |
|---|---|
| S1: `varident`'s own test did not pin D100's "variable of an enclosing function" shape | The test analyzer also checks `probeIn(x)` against the body of the function literal around it; fixture `outerVariable` |
| S2: `cobraout`'s `returnedLit` had no named-result or bare-return case | Fixtures `namedBare` and `namedExplicit` (not reported) |
| S3: three non-equivalent mutants from gate 2's suite still survived | Fixtures `asRunner` (an `Execute` on a non-command interface), `setByTupleAssignment` and the bodyless `implementedElsewhere` |
| Minors | The fresh lint cache goes under the scratch directory, and the Done constraint quotes the command; done criterion 1 runs the lint in its own block; the failure rule names the fixture path and re-runs `task ci`; `(pf).Bool`, `(fromCall).Execute()` and `return (cmd)` have fixtures; `persistflag`'s dead nil guard is gone; `SoleValue` gives up on a variable whose address is taken (fixture `addressTaken`); Task 2's and Task 4's commit bodies cite D100 and D101 |

Re-verified after this revision: all seven tasks replayed on a clean clone at `653814a`,
`task ci` exit 0 after each, a fresh-cache self-lint at `0 issues.`, golden 218, churn equal to
every `Expected:`.

---

### Task 0: `strenumcodec` skips a type named `Secret` (design D92, D98, §5.3)

**Files:**
- Create: `analyzers/strenumcodec/testdata/a/secret/secret.go`
- Modify: `internal/typeident/typeident.go`, `analyzers/strenumcodec/strenumcodec.go`, `analyzers/secretfield/secretfield.go`, `RULES.md`

**Interfaces:**
- Consumes: nothing.
- Produces:
  - `typeident.SecretName`, an untyped string constant with the value `"Secret"`.
  - `strenumcodec.Analyzer` keeps its name and messages; it stops reporting methods of a type
    named exactly `Secret`. `secretfield.Analyzer` behaves exactly as before.

- [ ] **Step 1: Write the failing test.**

The existing test, `analyzers/strenumcodec/strenumcodec_test.go`, already loads every
package under `testdata/a` (`"./..."`). Add a package to it. Create
`analyzers/strenumcodec/testdata/a/secret/secret.go`:

```go
// Package secret holds a redacting Secret that has two constants (design D92).
package secret

type Secret string

const (
	None    Secret = ""
	Default Secret = "changeme"
)

func (s Secret) MarshalJSON() ([]byte, error) { return []byte(`"****"`), nil }

func (s Secret) MarshalText() ([]byte, error) { return []byte("****"), nil }

func (s *Secret) UnmarshalJSON(data []byte) error {
	*s = Secret(data)
	return nil
}

type Token string

const (
	TokenNone    Token = ""
	TokenDefault Token = "changeme"
)

func (t Token) MarshalText() ([]byte, error) { return []byte("****"), nil } // want `string enum Token declares MarshalText`
```

`Secret` has two constants and three codec methods, and must not be reported. `Token` has
the same shape under another name, and must be.

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy go test -count=1 ./analyzers/strenumcodec/
```
Expected: a failure whose output contains `unexpected diagnostic: string enum Secret declares MarshalJSON` and `FAIL`.

- [ ] **Step 3: Implement: one name, used by both analyzers.**

1. In `internal/typeident/typeident.go`, replace the line

```
import "go/types"
```

   with

```
import "go/types"

// SecretName is the name of go-standards §15.2's redacting type. Analyzers
// recognise that type by this name, in any package.
const SecretName = "Secret"
```

2. In `analyzers/strenumcodec/strenumcodec.go`, make three edits:

   - insert `	"github.com/jacaudi/tricorder/internal/typeident"` directly after the line `	"github.com/jacaudi/tricorder/internal/scope"`
     (in the import block);

   - replace the two comment lines above `func stringEnums`

```
// stringEnums returns the package-local named string types with at least two
// package-level constants in files.
```

   with

```
// stringEnums returns the package-local named string types with at least two
// package-level constants in files. A type named Secret is never one,
// whatever its constants: its MarshalJSON and MarshalText redact the value
// (go-standards §15.2, design D92).
```

   - in `stringEnums`, replace the line

```
		if n >= 2 {
```

   with

```
		if n >= 2 && tn.Name() != typeident.SecretName {
```

3. In `analyzers/secretfield/secretfield.go`, make two edits:

   - insert `	"github.com/jacaudi/tricorder/internal/typeident"` directly after the line `	"github.com/jacaudi/tricorder/internal/scope"`
     (in the import block);

   - in `isSecret`, replace the line

```
	return ok && named.Obj().Name() == "Secret" && (isString(named) || isByteSlice(named))
```

   with

```
	return ok && named.Obj().Name() == typeident.SecretName && (isString(named) || isByteSlice(named))
```

- [ ] **Step 4: Run the tests to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy go test -count=1 ./analyzers/strenumcodec/ ./analyzers/secretfield/ ./internal/typeident/
```
Expected: three lines, each starting with `ok  	github.com/jacaudi/tricorder/`, for
`analyzers/strenumcodec`, `analyzers/secretfield` and `internal/typeident`. `secretfield`'s
existing tests prove its behaviour is unchanged.

- [ ] **Step 5: Update the RULES.md row.**

In `RULES.md`, in the row that starts `| <a id="tr-strenumcodec"></a>TR-strenumcodec |`,
replace the text

```
| go-standards §4.3; D71; Phase 3 design §5.3 |
```

   with

```
| go-standards §4.3; D71, D92; Phase 3 design §5.3 |
```

- [ ] **Step 6: Run the gate and check the golden**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3b/lint-cache.XXXXXX) bin/custom-gcl run"
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected: `0 issues.` (the self-lint again on a fresh cache: `task lint` reuses a cache keyed on
package sources, so only a fresh one proves the new code runs on every package), then
`217 e2e/testdata/upstream/expected.txt`. The guard only removes findings, and no upstream fixture has a `Secret` string enum, so the golden is unchanged.

- [ ] **Step 7: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy bash /tmp/go-tricorder-phase3b/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b strenumcodec
rtk proxy bash /tmp/go-tricorder-phase3b/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b secretfield
```
Expected: three lines ending `strenumcodec=0`, for stormglass, fleet-cli and diyddns, then
`stormglass … secretfield=0`, `fleet-cli … secretfield=0`, `diyddns … secretfield=2`.
`secretfield`'s counts are slice 3a's: this task does not change what it reports.

- [ ] **Step 8: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy git add analyzers/strenumcodec analyzers/secretfield internal/typeident RULES.md
rtk proxy git commit -m "fix(strenumcodec): never treat a type named Secret as a string enum" -m "Phase 3 design D92, §5.3: a redacting Secret with two or more constants was told to delete its MarshalJSON and MarshalText, which would leak the value. The type is matched by name; the name now lives once, in typeident.SecretName, which secretfield uses too (D98). Churn: stormglass 0, fleet-cli 0, diyddns 0; secretfield unchanged at 0, 0, 2." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `fix(strenumcodec): never treat a type named Secret as a string enum`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 1: `internal/constident`, `internal/flagident` and `flagname` (design §6.0, §6.1; GS-21; D94, D96)

**Files:**
- Create: `internal/constident/doc.go`, `internal/constident/constident.go`, `internal/constident/constident_test.go`, `internal/constident/testdata/a/go.mod`, `internal/constident/testdata/a/a.go`, `internal/flagident/doc.go`, `internal/flagident/flagident.go`, `internal/flagident/flagident_test.go`, `internal/flagident/testdata/src/a/a.go`, `internal/flagident/testdata/src/github.com/spf13/pflag/pflag.go`, `analyzers/flagname/doc.go`, `analyzers/flagname/flagname.go`, `analyzers/flagname/flagname_test.go`, `analyzers/flagname/testdata/src/a/a.go`, `analyzers/flagname/testdata/src/a/a_test.go`, `analyzers/flagname/testdata/src/github.com/spf13/pflag/pflag.go`, `e2e/testdata/current/flagname.go`
- Modify: `tricorder.go`, `e2e/testdata/current/expected.txt`, `RULES.md`

**Interfaces:**
- Consumes: `typeident.IsOrPtr`, `scope.Files`.
- Produces:
  - in package `github.com/jacaudi/tricorder/internal/constident` (Tasks 2, 3 and 4 use both):
    - `constident.String(info *types.Info, e ast.Expr) (string, bool)`: `e`'s value when `e` is a
      constant string expression; `("", false)` otherwise, and for a nil `e`.
    - `constident.IsTrue(info *types.Info, e ast.Expr) bool`: whether `e` is the constant `true`;
      false for a nil `e`.
  - in package `github.com/jacaudi/tricorder/internal/flagident`:
    `flagident.Definer(pass *analysis.Pass, call *ast.CallExpr) (name, shorthand ast.Expr, ok bool)`.
    `ok` is true when `call` defines a pflag flag. `name` is the call's `name` argument.
    `shorthand` is its `shorthand` argument, or nil when the definer has no such parameter.
    Task 2's `persistflag` uses it too.
  - `flagname.Analyzer` (name `flagname`).

- [ ] **Step 1: Write `constident`'s failing test.**

Create `internal/constident/constident_test.go`:

```go
package constident

import (
	"go/ast"
	"go/types"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportConstants reports what String and IsTrue find for the argument of
// every probe(x) call, so analysistest can check both.
var reportConstants = &analysis.Analyzer{
	Name: "reportconstants",
	Doc:  "reports the constant constident finds for each probed expression",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || len(call.Args) != 1 {
					return true
				}
				if fun, ok := call.Fun.(*ast.Ident); !ok || fun.Name != "probe" {
					return true
				}
				arg := call.Args[0]
				switch s, isString := String(pass.TypesInfo, arg); {
				case isString:
					pass.Reportf(arg.Pos(), "string %q", s)
				case IsTrue(pass.TypesInfo, arg):
					pass.Reportf(arg.Pos(), "true")
				default:
					pass.Reportf(arg.Pos(), "neither")
				}
				return true
			})
		}
		return nil, nil
	},
}

func TestStringAndIsTrue(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportConstants, "./...")
}

func TestNilExpression(t *testing.T) {
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	if s, ok := String(info, nil); ok || s != "" {
		t.Errorf("String(info, nil) = %q, %t; want \"\", false", s, ok)
	}
	if IsTrue(info, nil) {
		t.Error("IsTrue(info, nil) = true, want false")
	}
}
```

Create `internal/constident/testdata/a/go.mod`:

```
module a

go 1.26
```

Create `internal/constident/testdata/a/a.go`:

```go
package a

type Name string

const (
	named       = "named"
	typed  Name = "typed"
	yes         = true
	no          = false
	number      = 7
)

func probe(any) {}

func cases(dynamic string, flag bool) {
	probe("literal")     // want `string "literal"`
	probe(named)         // want `string "named"`
	probe(typed)         // want `string "typed"`
	probe("con" + "cat") // want `string "concat"`
	probe("")            // want `string ""`
	probe(`raw "quote"`) // want `string "raw \\"quote\\""`

	probe(true)   // want `true`
	probe(yes)    // want `true`
	probe(1 == 1) // want `true`

	probe(false)        // want `neither`
	probe(no)           // want `neither`
	probe(number)       // want `neither`
	probe('x')          // want `neither`
	probe(dynamic)      // want `neither`
	probe(flag)         // want `neither`
	probe(dynamic + "") // want `neither`
	probe(nil)          // want `neither`
}
```

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy go test -count=1 ./internal/constident/
```
Expected: a failure whose output contains `undefined: String` and `FAIL`.

- [ ] **Step 3: Implement `constident`.**

Create `internal/constident/doc.go`:

```go
// Package constident reads the constant value of an expression, for the
// analyzers that check constant arguments and fields.
package constident
```

Create `internal/constident/constident.go`:

```go
package constident

import (
	"go/ast"
	"go/constant"
	"go/types"
)

// String returns e's value when e is a constant string expression. A nil e
// is not one.
func String(info *types.Info, e ast.Expr) (string, bool) {
	v := info.Types[e].Value
	if v == nil || v.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(v), true
}

// IsTrue reports whether e is the constant true. A nil e is not.
func IsTrue(info *types.Info, e ast.Expr) bool {
	v := info.Types[e].Value
	return v != nil && v.Kind() == constant.Bool && constant.BoolVal(v)
}
```

- [ ] **Step 4: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy go test -count=1 ./internal/constident/
```
Expected: `ok  	github.com/jacaudi/tricorder/internal/constident`.

- [ ] **Step 5: Write `flagident`'s failing test.**

Create `internal/flagident/flagident_test.go`:

```go
package flagident

import (
	"go/ast"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportDefiners reports the name argument of every definer call, and its
// shorthand argument when there is one, so analysistest can check Definer.
var reportDefiners = &analysis.Analyzer{
	Name: "reportdefiners",
	Doc:  "reports the name and shorthand arguments flagident.Definer finds",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				name, shorthand, ok := Definer(pass, call)
				if !ok {
					return true
				}
				pass.Reportf(name.Pos(), "name")
				if shorthand != nil {
					pass.Reportf(shorthand.Pos(), "shorthand")
				}
				return true
			})
		}
		return nil, nil
	},
}

func TestDefiner(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), reportDefiners, "a")
}
```

Create `internal/flagident/testdata/src/github.com/spf13/pflag/pflag.go`:

```go
// Package pflag is a minimal stub of github.com/spf13/pflag for tests.
package pflag

// Value mirrors pflag.Value.
type Value interface {
	String() string
	Set(string) error
	Type() string
}

// Flag mirrors pflag.Flag.
type Flag struct{ Name string }

// FlagSet mirrors pflag.FlagSet.
type FlagSet struct{}

func (f *FlagSet) Bool(name string, value bool, usage string) *bool { return new(bool) }

func (f *FlagSet) StringVarP(p *string, name, shorthand string, value string, usage string) {}

func (f *FlagSet) VarPF(value Value, name, shorthand, usage string) *Flag { return nil }

func (f *FlagSet) Func(name string, usage string, fn func(string) error) {}

func (f *FlagSet) Lookup(name string) *Flag { return nil }

func (f *FlagSet) Set(name, value string) error { return nil }

func (f *FlagSet) GetString(name string) (string, error) { return "", nil }

func (f *FlagSet) MarkDeprecated(name string, usageMessage string) error { return nil }

func (f *FlagSet) MarkHidden(name string) error { return nil }

// Other is not in pflag. It gives the tests a pflag method that has name and
// usage parameters and is not on a FlagSet.
type Other struct{}

func (Other) Bool(name string, value bool, usage string) *bool { return new(bool) }

func String(name string, value string, usage string) *string { return new(string) }

func IntP(name, shorthand string, value int, usage string) *int { return new(int) }

func Lookup(name string) *Flag { return nil }
```

Create `internal/flagident/testdata/src/a/a.go`:

```go
package a

import (
	"flag"

	"github.com/spf13/pflag"
)

type flagAlias = pflag.FlagSet

type local struct{}

func (local) Bool(name string, value bool, usage string) *bool { return new(bool) }

func three() (string, bool, string) { return "spread", false, "usage" }

func define(fs *pflag.FlagSet, value pflag.FlagSet, alias *flagAlias, v pflag.Value) {
	var s string
	fs.Bool("dry-run", false, "usage")                        // want `name`
	fs.StringVarP(&s, "output", "o", "", "usage")             // want `name` `shorthand`
	fs.VarPF(v, "level", "l", "usage")                        // want `name` `shorthand`
	fs.Func("on", "usage", func(string) error { return nil }) // want `name`
	value.Bool("by-value", false, "usage")                    // want `name`
	alias.Bool("by-alias", false, "usage")                    // want `name`
	(fs).Bool("paren", false, "usage")                        // want `name`
	pflag.String("global", "", "usage")                       // want `name`
	pflag.IntP("count", "c", 0, "usage")                      // want `name` `shorthand`

	fs.Lookup("dry-run")
	fs.Set("dry-run", "true")
	fs.GetString("output")
	fs.MarkDeprecated("output", "use --out")
	fs.MarkHidden("output")
	pflag.Lookup("global")

	bound := fs.Bool
	bound("method-value", false, "usage")

	fs.Bool(three())
	pflag.Other{}.Bool("not-a-flag-set", false, "usage")

	flag.Bool("stdlib", false, "usage")
	local{}.Bool("local", false, "usage")
}
```

- [ ] **Step 6: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy go test -count=1 ./internal/flagident/
```
Expected: a failure whose output contains `undefined: Definer` and `FAIL`.

- [ ] **Step 7: Implement `flagident`.**

Create `internal/flagident/doc.go`:

```go
// Package flagident identifies the calls that define a pflag flag, for the
// analyzers that check them.
package flagident
```

Create `internal/flagident/flagident.go`:

```go
package flagident

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/typeident"
)

const pflagPath = "github.com/spf13/pflag"

// Definer returns the name and shorthand arguments of call when call defines
// a pflag flag. A definer is a pflag.FlagSet method, or a package-level pflag
// function, whose parameters include one named name and one named usage:
// StringVarP and Bool are definers, Lookup and MarkDeprecated are not.
// shorthand is nil when the definer has no shorthand parameter.
func Definer(pass *analysis.Pass, call *ast.CallExpr) (name, shorthand ast.Expr, ok bool) {
	fn, isFunc := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !isFunc || fn.Pkg() == nil || fn.Pkg().Path() != pflagPath {
		return nil, nil, false
	}
	sig := fn.Signature()
	if recv := sig.Recv(); recv != nil && !typeident.IsOrPtr(recv.Type(), pflagPath, "FlagSet") {
		return nil, nil, false
	}
	params := sig.Params()
	if params.Len() != len(call.Args) {
		return nil, nil, false
	}
	hasUsage := false
	for i := range params.Len() {
		switch params.At(i).Name() {
		case "name":
			name = call.Args[i]
		case "shorthand":
			shorthand = call.Args[i]
		case "usage":
			hasUsage = true
		}
	}
	if name == nil || !hasUsage {
		return nil, nil, false
	}
	return name, shorthand, true
}
```

- [ ] **Step 8: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy go test -count=1 ./internal/flagident/
```
Expected: `ok  	github.com/jacaudi/tricorder/internal/flagident`.

- [ ] **Step 9: Write the analyzer's failing test.**

Create `analyzers/flagname/flagname_test.go`:

```go
package flagname_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/flagname"
)

func TestFlagname(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), flagname.Analyzer, "a")
}
```

Create `analyzers/flagname/testdata/src/github.com/spf13/pflag/pflag.go`:

```go
// Package pflag is a minimal stub of github.com/spf13/pflag for tests.
package pflag

// Flag mirrors pflag.Flag.
type Flag struct{ Name string }

// FlagSet mirrors pflag.FlagSet.
type FlagSet struct{}

func (f *FlagSet) Bool(name string, value bool, usage string) *bool { return new(bool) }

func (f *FlagSet) BoolP(name, shorthand string, value bool, usage string) *bool { return new(bool) }

func (f *FlagSet) StringVarP(p *string, name, shorthand string, value string, usage string) {}

func (f *FlagSet) Lookup(name string) *Flag { return nil }

func (f *FlagSet) MarkDeprecated(name string, usageMessage string) error { return nil }

func String(name string, value string, usage string) *string { return new(string) }

func BoolP(name, shorthand string, value bool, usage string) *bool { return new(bool) }
```

Create `analyzers/flagname/testdata/src/a/a.go`:

```go
package a

import (
	"flag"

	"github.com/spf13/pflag"
)

const (
	goodName = "log-format"
	badName  = "logFormat"
)

func define(fs *pflag.FlagSet, dynamic string) {
	var s string

	fs.Bool("dry_run", false, "usage")    // want `flag name "dry_run" is not kebab-case; use lower-case words joined by '-' \(go-standards §6\)`
	fs.Bool("DryRun", false, "usage")     // want `flag name "DryRun" is not kebab-case`
	fs.Bool("dry--run", false, "usage")   // want `flag name "dry--run" is not kebab-case`
	fs.Bool("-dry-run", false, "usage")   // want `flag name "-dry-run" is not kebab-case`
	fs.Bool("dry-run-", false, "usage")   // want `flag name "dry-run-" is not kebab-case`
	fs.Bool("dry run", false, "usage")    // want `flag name "dry run" is not kebab-case`
	fs.Bool("", false, "usage")           // want `flag name "" is not kebab-case`
	fs.Bool(badName, false, "usage")      // want `flag name "logFormat" is not kebab-case`
	pflag.String("Global", "", "usage")   // want `flag name "Global" is not kebab-case`
	fs.Bool("dry"+"_run", false, "usage") // want `flag name "dry_run" is not kebab-case`

	fs.BoolP("verbose", "vv", false, "usage")       // want `flag shorthand "vv" is longer than one character; pflag panics on it at startup \(go-standards §6\)`
	fs.StringVarP(&s, "output", "out", "", "usage") // want `flag shorthand "out" is longer than one character`
	fs.BoolP("ünicode", "é", false, "usage")        // want `flag name "ünicode" is not kebab-case` `flag shorthand "é" is longer than one character`
	pflag.BoolP("Quiet_Mode", "qq", false, "usage") // want `flag name "Quiet_Mode" is not kebab-case` `flag shorthand "qq" is longer than one character`

	fs.BoolP(
		"Multi_Line", // want `flag name "Multi_Line" is not kebab-case`
		"ml",         // want `flag shorthand "ml" is longer than one character`
		false, "usage")

	fs.Bool("dry-run", false, "usage")
	fs.Bool("v2", false, "usage")
	fs.Bool("2fa", false, "usage")
	fs.Bool(goodName, false, "usage")
	fs.BoolP("verbose", "v", false, "usage")
	fs.BoolP("quiet", "", false, "usage")
	fs.StringVarP(&s, "output", "o", "", "usage")
	pflag.String("global", "", "usage")

	fs.Bool(dynamic, false, "usage")
	fs.BoolP("force", dynamic, false, "usage")

	fs.Lookup("Not_Defined")
	fs.MarkDeprecated("Old_Name", "use --new-name")

	flag.Bool("std_lib", false, "usage")
}
```

Create `analyzers/flagname/testdata/src/a/a_test.go`. analysistest loads it, and the rule must
skip it:

```go
package a

import "github.com/spf13/pflag"

func defineInTest(fs *pflag.FlagSet) {
	fs.BoolP("In_Test", "tt", false, "usage")
}
```

- [ ] **Step 10: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy go test -count=1 ./analyzers/flagname/
```
Expected: a failure whose output contains `no non-test Go files` and `FAIL`.

- [ ] **Step 11: Implement the analyzer.**

Create `analyzers/flagname/doc.go`:

```go
// Package flagname reports a pflag flag whose name is not kebab-case or
// whose shorthand is longer than one character (go-standards §6).
package flagname
```

Create `analyzers/flagname/flagname.go`:

```go
package flagname

import (
	"go/ast"
	"regexp"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/constident"
	"github.com/jacaudi/tricorder/internal/flagident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports pflag flag definitions with a name that is not kebab-case
// or a shorthand longer than one character.
var Analyzer = &analysis.Analyzer{
	Name: "flagname",
	Doc:  "reports a pflag flag whose name is not kebab-case or whose shorthand is longer than one character (go-standards §6)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-flagname",
	Run:  run,
}

var kebab = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			name, shorthand, ok := flagident.Definer(pass, call)
			if !ok {
				return true
			}
			if s, ok := constident.String(pass.TypesInfo, name); ok && !kebab.MatchString(s) {
				pass.Reportf(name.Pos(), "flag name %q is not kebab-case; use lower-case words joined by '-' (go-standards §6)", s)
			}
			// shorthand is nil for a definer without one. pflag compares the
			// byte length, so one non-ASCII rune panics too.
			if s, ok := constident.String(pass.TypesInfo, shorthand); ok && len(s) > 1 {
				pass.Reportf(shorthand.Pos(), "flag shorthand %q is longer than one character; pflag panics on it at startup (go-standards §6)", s)
			}
			return true
		})
	}
	return nil, nil
}
```

- [ ] **Step 12: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy go test -count=1 ./analyzers/flagname/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/flagname`.

- [ ] **Step 13: Register it, add its fixture, golden line and RULES rows.**

1. In `tricorder.go`:

   - insert `	"github.com/jacaudi/tricorder/analyzers/flagname"` directly after the line `	"github.com/jacaudi/tricorder/analyzers/enumtext"`
     (in the import block);

   - insert `		flagname.Analyzer,` directly after the line `		enumtext.Analyzer,`
     (in `All()`).

2. Create `e2e/testdata/current/flagname.go`:

```go
package fixture

import "github.com/spf13/cobra"

func newFlagCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "flag"}
	cmd.Flags().Bool("dry_run", false, "print the plan without applying it")
	return cmd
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
flagname: flagname.go:7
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
   `| <a id="tr-httptimeout"></a>TR-httptimeout |`:

```
| <a id="tr-flagname"></a>TR-flagname | pflag flag whose name is not kebab-case, or whose shorthand is longer than one character | go-standards §6; Phase 3 design §6.1 | tricorder `flagname` | ENFORCED | P3 |
```

5. In `RULES.md`, replace the line

```
| GS-21 | Kebab-case long flags, 1-char short flags | go-standards §6 | — | GAP | P3 |
```

   with

```
| GS-21 | Kebab-case long flags, 1-char short flags | go-standards §6 | tricorder `flagname` | ENFORCED | P3 |
```

- [ ] **Step 14: Run the gate and check the golden**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3b/lint-cache.XXXXXX) bin/custom-gcl run"
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected: `0 issues.` (the self-lint again on a fresh cache: `task lint` reuses a cache keyed on
package sources, so only a fresh one proves the new code runs on every package), then
`217 e2e/testdata/upstream/expected.txt`. `flagname` fires on no upstream fixture (`up068`'s flag is named `verbose`), so the golden is unchanged. If `task ci` fails in `TestUpstreamCatalogueMatchesExpected`, apply the Global Constraints' failure rule.

- [ ] **Step 15: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy bash /tmp/go-tricorder-phase3b/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b flagname
```
Expected: three lines ending `flagname=0`, for stormglass, fleet-cli and diyddns.

- [ ] **Step 16: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy git add internal/constident internal/flagident analyzers/flagname tricorder.go e2e/testdata/current/flagname.go e2e/testdata/current/expected.txt RULES.md
rtk proxy git commit -m "feat(flagname): report pflag flags that are not kebab-case" -m "Phase 3 design §6.1, with two helpers from §6.0: internal/flagident (D94) single-sources the pflag definer rule for flagname and persistflag, and internal/constident (D96) reads constant strings and the constant true for the slice's analyzers. flagname also reports a shorthand longer than one byte, which pflag panics on. GS-21 now ENFORCED. Churn: stormglass 0, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(flagname): report pflag flags that are not kebab-case`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 2: `internal/varident` and `persistflag` (design §6.0, §6.2; GS-20; D80, D94, D99–D101)

**Files:**
- Create: `internal/varident/doc.go`, `internal/varident/varident.go`, `internal/varident/varident_test.go`, `internal/varident/testdata/a/go.mod`, `internal/varident/testdata/a/a.go`, `analyzers/persistflag/doc.go`, `analyzers/persistflag/persistflag.go`, `analyzers/persistflag/persistflag_test.go`, `analyzers/persistflag/testdata/src/a/a.go`, `analyzers/persistflag/testdata/src/a/a_test.go`, `analyzers/persistflag/testdata/src/github.com/spf13/cobra/cobra.go`, `analyzers/persistflag/testdata/src/github.com/spf13/pflag/pflag.go`, `e2e/testdata/current/persistflag.go`
- Modify: `tricorder.go`, `config/golangci.yml`, `e2e/testdata/current/expected.txt`, `RULES.md`

**Interfaces:**
- Consumes: `flagident.Definer` and `constident.String` (Task 1), `cobraident.IsCommand`,
  `scope.Files`.
- Produces:
  - in package `github.com/jacaudi/tricorder/internal/varident`:
    `varident.SoleValue(info *types.Info, body *ast.BlockStmt, v *types.Var) ast.Expr`. It returns
    the expression assigned to the local variable `v` by the only assignment to `v` in `body`,
    nested function literals included, and nil otherwise. It returns nil for a variable that
    `body` does not declare: a parameter, a named result, a variable of an enclosing function or
    a package-level variable (design D100). Task 4's `cobraout` uses it too.
  - `persistflag.Analyzer` (name `persistflag`).

- [ ] **Step 1: Write the helper's failing test.**

Create `internal/varident/varident_test.go`:

```go
package varident

import (
	"go/ast"
	"go/types"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportSoleValues reports, at the argument of every probe(x) call, the
// expression SoleValue finds for x in the enclosing function declaration's
// body, and at the argument of every probeIn(x) call, what it finds in the
// body of the function literal around the call. analysistest checks both.
var reportSoleValues = &analysis.Analyzer{
	Name: "reportsolevalues",
	Doc:  "reports the value varident.SoleValue finds for each probed variable",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			for _, decl := range f.Decls {
				fd, ok := decl.(*ast.FuncDecl)
				if !ok || fd.Body == nil {
					continue
				}
				reportProbes(pass, fd.Body, "probe")
				ast.Inspect(fd.Body, func(n ast.Node) bool {
					if lit, ok := n.(*ast.FuncLit); ok {
						reportProbes(pass, lit.Body, "probeIn")
					}
					return true
				})
			}
		}
		return nil, nil
	},
}

// reportProbes reports what SoleValue finds in body for the argument of each
// call under body to the function called name.
func reportProbes(pass *analysis.Pass, body *ast.BlockStmt, name string) {
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return true
		}
		if fun, ok := call.Fun.(*ast.Ident); !ok || fun.Name != name {
			return true
		}
		id, ok := call.Args[0].(*ast.Ident)
		if !ok {
			return true
		}
		v, ok := pass.TypesInfo.Uses[id].(*types.Var)
		if !ok {
			return true
		}
		if value := SoleValue(pass.TypesInfo, body, v); value != nil {
			pass.Reportf(id.Pos(), "value %s", types.ExprString(value))
		} else {
			pass.Reportf(id.Pos(), "no sole value")
		}
		return true
	})
}

func TestSoleValue(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportSoleValues, "./...")
}
```

Create `internal/varident/testdata/a/go.mod`:

```
module a

go 1.26
```

Create `internal/varident/testdata/a/a.go`:

```go
package a

var global = 1

func probe(int) {}

func probeIn(int) {}

func pair() (int, int) { return 1, 2 }

func cases(param int, list []int) {
	defined := 1
	probe(defined) // want `value 1`

	var declared = 2
	probe(declared) // want `value 2`

	var late int
	late = 3
	probe(late) // want `value 3`

	var paren int
	(paren) = 4
	probe(paren) // want `value 4`

	first, second := 5, 6
	probe(first)  // want `value 5`
	probe(second) // want `value 6`

	var left, right = 7, 8
	probe(left)  // want `value 7`
	probe(right) // want `value 8`

	inLiteral := 9
	func() { probe(inLiteral) }() // want `value 9`

	reassigned := 1
	reassigned = 2
	probe(reassigned) // want `no sole value`

	setInLiteral := 1
	func() { setInLiteral = 2 }()
	probe(setInLiteral) // want `no sole value`

	fromCall, _ := pair()
	probe(fromCall) // want `no sole value`

	var specCall, _ = pair()
	probe(specCall) // want `no sole value`

	counted := 0
	counted++
	probe(counted) // want `no sole value`

	summed := 1
	summed += 2
	probe(summed) // want `no sole value`

	for index := range list {
		probe(index) // want `no sole value`
	}

	var element int
	for _, element = range list {
		probe(element) // want `no sole value`
	}

	ranged := 1
	for ranged = range list {
	}
	probe(ranged) // want `no sole value`

	multi := 1
	multi, _ = pair()
	probe(multi) // want `no sole value`

	var unset int
	probe(unset) // want `no sole value`

	valued := 1
	for _, valued = range list {
	}
	probe(valued) // want `no sole value`

	var accumulated int
	accumulated += 2
	probe(accumulated) // want `no sole value`

	probe(param) // want `no sole value`

	global = 2
	probe(global) // want `no sole value`

	func(inner int) {
		inner = 3
		probe(inner) // want `no sole value`
	}(0)
}

func outerVariable() {
	outer := 1
	func() {
		outer = 2
		probeIn(outer) // want `no sole value`
		inside := 3
		probeIn(inside) // want `value 3`
	}()
}

func addressTaken() {
	addressed := 1
	pointer := &addressed
	*pointer = 2
	probe(addressed) // want `no sole value`
}

func assignedParam(param int) {
	param = 9
	probe(param) // want `no sole value`
}

func namedResult() (result int) {
	result = 1
	probe(result) // want `no sole value`
	return result
}
```

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy go test -count=1 ./internal/varident/
```
Expected: a failure whose output contains `undefined: SoleValue` and `FAIL`.

- [ ] **Step 3: Implement the helper.**

Create `internal/varident/doc.go`:

```go
// Package varident resolves a local variable to the one value assigned to
// it, for the analyzers that follow a value through a variable.
package varident
```

Create `internal/varident/varident.go`:

```go
package varident

import (
	"go/ast"
	"go/token"
	"go/types"
)

// SoleValue returns the expression assigned to the local variable v by the
// only assignment to v in body, nested function literals included.
//
// It returns nil when body does not declare v: the value of a parameter, a
// named result, a variable of an enclosing function or a package-level
// variable comes from outside body, so one assignment inside it does not
// make the value known (design D100). It also returns nil when body assigns
// v more than once or never, when the one assignment has no expression of
// its own for v (a multi-value call, a range clause, an increment or an
// op-assignment such as +=), and when body takes v's address, because a
// write through the pointer is an assignment this walk cannot see.
func SoleValue(info *types.Info, body *ast.BlockStmt, v *types.Var) ast.Expr {
	c := &counter{info: info, v: v}
	ast.Inspect(body, c.visit)
	if !c.declared || c.addressed || c.assignments != 1 {
		return nil
	}
	return c.value
}

// counter records whether the walked code declares v or takes its address,
// counts the assignments to v and keeps the last assigned value.
type counter struct {
	info        *types.Info
	v           *types.Var
	value       ast.Expr
	assignments int
	declared    bool
	addressed   bool
}

func (c *counter) visit(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.AssignStmt:
		plain := n.Tok == token.ASSIGN || n.Tok == token.DEFINE
		for i, lhs := range n.Lhs {
			if plain {
				c.assign(lhs, paired(n.Rhs, len(n.Lhs), i))
			} else {
				c.assign(lhs, nil)
			}
		}
	case *ast.ValueSpec:
		for i, name := range n.Names {
			if len(n.Values) > 0 {
				c.assign(name, paired(n.Values, len(n.Names), i))
			} else if c.info.Defs[name] == c.v {
				c.declared = true // var x T declares x without assigning it
			}
		}
	case *ast.RangeStmt:
		c.assign(n.Key, nil)
		c.assign(n.Value, nil)
	case *ast.IncDecStmt:
		c.assign(n.X, nil)
	case *ast.UnaryExpr:
		if id, ok := ast.Unparen(n.X).(*ast.Ident); ok && n.Op == token.AND && c.info.Uses[id] == c.v {
			c.addressed = true
		}
	}
	return true
}

// assign records an assignment of value to lhs when lhs names v, and notes
// when that assignment is also v's declaration. lhs may be nil: a range
// clause can omit its key or value.
func (c *counter) assign(lhs, value ast.Expr) {
	id, ok := ast.Unparen(lhs).(*ast.Ident)
	if !ok {
		return
	}
	declares := c.info.Defs[id] == c.v
	if !declares && c.info.Uses[id] != c.v {
		return
	}
	c.declared = c.declared || declares
	c.assignments++
	c.value = value
}

// paired returns the value assigned to the i-th of n variables, or nil when
// the statement does not give each variable its own value (x, y := f()).
func paired(values []ast.Expr, n, i int) ast.Expr {
	if len(values) != n {
		return nil
	}
	return values[i]
}
```

- [ ] **Step 4: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy go test -count=1 ./internal/varident/
```
Expected: `ok  	github.com/jacaudi/tricorder/internal/varident`.

- [ ] **Step 5: Write the analyzer's failing test.**

Create `analyzers/persistflag/persistflag_test.go`:

```go
package persistflag_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/persistflag"
)

func TestPersistflag(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), persistflag.Analyzer, "a")
}
```

Create `analyzers/persistflag/testdata/src/github.com/spf13/pflag/pflag.go`:

```go
// Package pflag is a minimal stub of github.com/spf13/pflag for tests.
package pflag

// Flag mirrors pflag.Flag.
type Flag struct{ Name string }

// FlagSet mirrors pflag.FlagSet.
type FlagSet struct{}

func (f *FlagSet) Bool(name string, value bool, usage string) *bool { return new(bool) }

func (f *FlagSet) StringVarP(p *string, name, shorthand string, value string, usage string) {}

func (f *FlagSet) Lookup(name string) *Flag { return nil }
```

Create `analyzers/persistflag/testdata/src/github.com/spf13/cobra/cobra.go`:

```go
// Package cobra is a minimal stub of github.com/spf13/cobra for tests.
package cobra

import "github.com/spf13/pflag"

// Command mirrors the cobra.Command members the fixtures use.
type Command struct {
	Use string
}

func (c *Command) Flags() *pflag.FlagSet { return &pflag.FlagSet{} }

func (c *Command) PersistentFlags() *pflag.FlagSet { return &pflag.FlagSet{} }
```

Create `analyzers/persistflag/testdata/src/a/a.go`:

```go
package a

import (
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const constName = "region"

var rootFlags = (&cobra.Command{}).PersistentFlags()

var shared *pflag.FlagSet

type app struct {
	flags *pflag.FlagSet
}

type embedded struct {
	*cobra.Command
}

type fake struct{}

func (fake) PersistentFlags() *pflag.FlagSet { return &pflag.FlagSet{} }

func newRootCmd(dynamic string) *cobra.Command {
	cmd := &cobra.Command{Use: "root"}
	var s string

	cmd.PersistentFlags().Bool("dry-run", false, "usage")            // want `persistent flag "dry-run" is not a global concern; define it with cmd.Flags\(\) \(go-standards §6\)`
	cmd.PersistentFlags().StringVarP(&s, "output", "o", "", "usage") // want `persistent flag "output" is not a global concern`
	(cmd.PersistentFlags()).Bool("paren", false, "usage")            // want `persistent flag "paren" is not a global concern`
	cmd.PersistentFlags().Bool(constName, false, "usage")            // want `persistent flag "region" is not a global concern`

	pf := cmd.PersistentFlags()
	pf.Bool("force", false, "usage")    // want `persistent flag "force" is not a global concern`
	(pf).Bool("parens", false, "usage") // want `persistent flag "parens" is not a global concern`
	func() {
		pf.Bool("nested", false, "usage") // want `persistent flag "nested" is not a global concern`
	}()

	cmd.PersistentFlags().Bool(
		"multi-line", // want `persistent flag "multi-line" is not a global concern`
		false, "usage")

	var declared = cmd.PersistentFlags()
	declared.Bool("declared", false, "usage") // want `persistent flag "declared" is not a global concern`

	var late *pflag.FlagSet
	late = cmd.PersistentFlags()
	late.Bool("late", false, "usage") // want `persistent flag "late" is not a global concern`

	var value cobra.Command
	value.PersistentFlags().Bool("by-value", false, "usage") // want `persistent flag "by-value" is not a global concern`

	wrapped := embedded{Command: cmd}
	wrapped.PersistentFlags().Bool("promoted", false, "usage") // want `persistent flag "promoted" is not a global concern`

	cmd.PersistentFlags().Bool("json", false, "usage")
	cmd.PersistentFlags().Bool("verbose", false, "usage")
	cmd.PersistentFlags().StringVarP(&s, "config", "c", "", "usage")
	pf.StringVarP(&s, "log-format", "", "text", "usage")

	cmd.Flags().Bool("dry-run", false, "usage")
	local := cmd.Flags()
	local.Bool("local", false, "usage")

	reassigned := cmd.PersistentFlags()
	reassigned = cmd.Flags()
	reassigned.Bool("reassigned", false, "usage")

	cmd.PersistentFlags().Bool(dynamic, false, "usage")
	cmd.PersistentFlags().Lookup("dry-run")

	rootFlags.Bool("package-level", false, "usage")

	a := app{flags: cmd.PersistentFlags()}
	a.flags.Bool("in-field", false, "usage")
	addFlags(cmd.PersistentFlags())

	shared = cmd.PersistentFlags()
	shared.Bool("package-variable", false, "usage")

	fake{}.PersistentFlags().Bool("not-cobra", false, "usage")
	return cmd
}

func addFlags(fs *pflag.FlagSet) {
	fs.Bool("in-helper", false, "usage")
}

func addTo(cmd *cobra.Command, fs *pflag.FlagSet, global bool) {
	if global {
		fs = cmd.PersistentFlags()
	}
	fs.Bool("reassigned-parameter", false, "usage")
}

var registered = func() bool {
	(&cobra.Command{}).PersistentFlags().Bool("in-initializer", false, "usage") // want `persistent flag "in-initializer" is not a global concern`
	return true
}()

var registeredThroughVariable = func() bool {
	pf := (&cobra.Command{}).PersistentFlags()
	pf.Bool("in-initializer-variable", false, "usage")
	return true
}()
```

Create `analyzers/persistflag/testdata/src/a/a_test.go`. analysistest loads it, and the rule
must skip it:

```go
package a

import "github.com/spf13/cobra"

func defineInTest(cmd *cobra.Command) {
	cmd.PersistentFlags().Bool("in-test", false, "usage")
}
```

- [ ] **Step 6: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy go test -count=1 ./analyzers/persistflag/
```
Expected: a failure whose output contains `no non-test Go files` and `FAIL`.

- [ ] **Step 7: Implement the analyzer.**

Create `analyzers/persistflag/doc.go`:

```go
// Package persistflag reports a persistent cobra flag that is not a global
// concern (go-standards §6, §7).
package persistflag
```

Create `analyzers/persistflag/persistflag.go`:

```go
package persistflag

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/cobraident"
	"github.com/jacaudi/tricorder/internal/constident"
	"github.com/jacaudi/tricorder/internal/flagident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/varident"
)

// Analyzer reports flags defined on a command's persistent flag set other
// than json, verbose, config and log-format.
var Analyzer = &analysis.Analyzer{
	Name: "persistflag",
	Doc:  "reports a persistent cobra flag other than json, verbose, config and log-format (go-standards §6, §7)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-persistflag",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			var body *ast.BlockStmt // the enclosing function's body; nil in a package-level initializer
			if fd, ok := decl.(*ast.FuncDecl); ok {
				body = fd.Body
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					check(pass, body, call)
				}
				return true
			})
		}
	}
	return nil, nil
}

func check(pass *analysis.Pass, body *ast.BlockStmt, call *ast.CallExpr) {
	name, _, ok := flagident.Definer(pass, call)
	if !ok {
		return
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || !isPersistent(pass, body, sel.X) {
		return
	}
	if s, ok := constident.String(pass.TypesInfo, name); ok && !isGlobalConcern(s) {
		pass.Reportf(name.Pos(), "persistent flag %q is not a global concern; define it with cmd.Flags() (go-standards §6)", s)
	}
}

// isGlobalConcern reports whether name is one of the flags go-standards §6
// allows on a persistent flag set (design D80).
func isGlobalConcern(name string) bool {
	switch name {
	case "json", "verbose", "config", "log-format":
		return true
	default:
		return false
	}
}

// isPersistent reports whether flagSet is a command's persistent flag set:
// a call to cobra.Command's PersistentFlags method, or a local variable
// whose only assignment in body is such a call. A flag set that arrives as a
// parameter, or sits in a field or a package-level variable, is not
// decidable here. body is nil in a package-level initializer, where only the
// direct call is decided (design D99).
func isPersistent(pass *analysis.Pass, body *ast.BlockStmt, flagSet ast.Expr) bool {
	if id, ok := ast.Unparen(flagSet).(*ast.Ident); ok {
		v, isVar := pass.TypesInfo.Uses[id].(*types.Var)
		if !isVar || body == nil {
			return false
		}
		flagSet = varident.SoleValue(pass.TypesInfo, body, v) // nil when v's value is not known
	}
	call, ok := ast.Unparen(flagSet).(*ast.CallExpr)
	if !ok {
		return false
	}
	// The method's own receiver is checked, so a call through a struct that
	// embeds a command counts: it is the embedded command's flag set.
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || fn.Name() != "PersistentFlags" {
		return false
	}
	recv := fn.Signature().Recv()
	return recv != nil && cobraident.IsCommand(recv.Type())
}
```

- [ ] **Step 8: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy go test -count=1 ./analyzers/persistflag/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/persistflag`.

- [ ] **Step 9: Register it, remove the forbidigo pattern, add its fixture, golden line and RULES rows.**

1. In `tricorder.go`:

   - insert `	"github.com/jacaudi/tricorder/analyzers/persistflag"` directly after the line `	"github.com/jacaudi/tricorder/analyzers/nogoinctor"`
     (in the import block);

   - insert `		persistflag.Analyzer,` directly after the line `		nogoinctor.Analyzer,`
     (in `All()`).

2. Create `e2e/testdata/current/persistflag.go`:

```go
package fixture

import "github.com/spf13/cobra"

func newPersistCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "persist"}
	cmd.PersistentFlags().Bool("dry-run", false, "print the plan without applying it")
	return cmd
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
flagname: flagname.go:7
httptimeout: net.go:9
libpanic: libpanic.go:5
newval: gated.go:7
nogoinctor: ctor.go:8
persistflag: persistflag.go:7
secretfield: secretfield.go:6
sprintfbytes: gated.go:11
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
tlsfloor: net.go:10
```

4. In `config/golangci.yml`, under `linters.settings.forbidigo.forbid`, delete these two lines
   (the entry's `pattern` and its `msg`). The entries above and below them stay as they are:

```
        - pattern: ^cobra\.Command\.PersistentFlags$
          msg: prefer cmd.Flags(); persistent only for --json, --verbose, --config, --log-format (go-standards §6, §7)
```

5. In `config/golangci.yml`, replace the comment line directly above `    forbidigo:`

```
    # go-standards §6, §7, §10, §15.1; Effective Go (D37). analyze-types resolves import aliases.
```

   with

```
    # go-standards §7, §10, §15.1; Effective Go (D37). analyze-types resolves import aliases.
```

6. In `RULES.md`, insert this row directly above the line that starts
   `| <a id="tr-secretfield"></a>TR-secretfield |`:

```
| <a id="tr-persistflag"></a>TR-persistflag | Persistent cobra flag other than `json`, `verbose`, `config` and `log-format` → define it with `cmd.Flags()` | go-standards §6, §7; D80; Phase 3 design §6.2 | tricorder `persistflag` | ENFORCED | P3 |
```

7. In `RULES.md`, replace the line

```
| GS-20 | `Flags()` rather than `PersistentFlags()` | go-standards §6 | forbidigo `^cobra\.Command\.PersistentFlags$` | PARTIAL | P3 |
```

   with

```
| GS-20 | `Flags()` rather than `PersistentFlags()` | go-standards §6 | tricorder `persistflag` (replaces the forbidigo pattern) — missing: persistent flag sets passed to helpers or stored in fields (not decidable per function) | PARTIAL | — |
```

- [ ] **Step 10: Run the gate and check the config and the golden**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3b/lint-cache.XXXXXX) bin/custom-gcl run"
rtk proxy grep -c PersistentFlags config/golangci.yml
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected: `0 issues.` (the self-lint again on a fresh cache: `task lint` reuses a cache keyed on
package sources, so only a fresh one proves the new code runs on every package);
then `0`, then `217 e2e/testdata/upstream/expected.txt`. (`grep -c` exits 1 when it counts
nothing; that is the expected result here.) No upstream fixture defines a
persistent flag, and no golden line came from the removed forbidigo pattern, so the golden is
unchanged. If `task ci` fails in `TestUpstreamCatalogueMatchesExpected`, apply the Global
Constraints' failure rule.

- [ ] **Step 11: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy bash /tmp/go-tricorder-phase3b/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b persistflag
```
Expected: three lines ending `persistflag=0`, for stormglass, fleet-cli and diyddns.

- [ ] **Step 12: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy git add internal/varident analyzers/persistflag tricorder.go config/golangci.yml e2e/testdata/current/persistflag.go e2e/testdata/current/expected.txt RULES.md
rtk proxy git commit -m "feat(persistflag): report persistent flags that are not global concerns" -m "Phase 3 design §6.2, D80, D99 and D101, with internal/varident (§6.0, D94, D100), which follows a flag set or a root command through a variable declared in the function, for persistflag and cobraout. The blunt forbidigo PersistentFlags pattern is removed; GS-20 stays PARTIAL for flag sets passed to helpers. Churn: stormglass 0, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(persistflag): report persistent flags that are not global concerns`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 3: `cobrahelp` (design §6.3; GS-23; D102)

**Files:**
- Create: `analyzers/cobrahelp/doc.go`, `analyzers/cobrahelp/cobrahelp.go`, `analyzers/cobrahelp/cobrahelp_test.go`, `analyzers/cobrahelp/testdata/src/a/a.go`, `analyzers/cobrahelp/testdata/src/a/a_test.go`, `analyzers/cobrahelp/testdata/src/github.com/spf13/cobra/cobra.go`, `e2e/testdata/current/cobrahelp.go`
- Modify: `tricorder.go`, `e2e/testdata/current/expected.txt`, `e2e/testdata/upstream/up054/cmd/up054.go`, `RULES.md`

**Interfaces:**
- Consumes: `cobraident.IsCommand`, `constident.String` and `constident.IsTrue` (Task 1),
  `scope.Files`.
- Produces: `cobrahelp.Analyzer` (name `cobrahelp`).

- [ ] **Step 1: Write the failing test.**

Create `analyzers/cobrahelp/cobrahelp_test.go`:

```go
package cobrahelp_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/cobrahelp"
)

func TestCobrahelp(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), cobrahelp.Analyzer, "a")
}
```

Create `analyzers/cobrahelp/testdata/src/github.com/spf13/cobra/cobra.go`:

```go
// Package cobra is a minimal stub of github.com/spf13/cobra for tests.
package cobra

// Command mirrors the cobra.Command fields the analyzer inspects.
type Command struct {
	Use     string
	Short   string
	Long    string
	Example string
	Hidden  bool
	Run     func(cmd *Command, args []string)
	RunE    func(cmd *Command, args []string) error
}
```

Create `analyzers/cobrahelp/testdata/src/a/a.go`:

```go
package a

import "github.com/spf13/cobra"

const (
	shortConst = "apply a plan."
	hidden     = true
	empty      = ""
)

type lookalike struct {
	Short string
	RunE  func(cmd *cobra.Command, args []string) error
}

func run(cmd *cobra.Command, args []string) error { return nil }

func describe() string { return "built at run time." }

func commands(dynamic string, hide bool) []*cobra.Command {
	period := &cobra.Command{
		Use:   "period",
		Short: "Apply a plan.", // want `Short ends with a period; drop it \(go-standards §6.2\)`
	}
	lower := &cobra.Command{
		Use:   "lower",
		Short: "apply a plan", // want `Short starts lower-case; use sentence case \(go-standards §6.2\)`
	}
	both := cobra.Command{
		Use:   "both",
		Short: shortConst, // want `Short ends with a period` `Short starts lower-case`
	}
	noHelp := &cobra.Command{ // want `runnable command without Long and Example; add them, agents read them \(go-standards §6.2\)`
		Use:   "no-help",
		Short: "Apply a plan",
		RunE:  run,
	}
	noLong := &cobra.Command{ // want `runnable command without Long; add them, agents read them`
		Use:     "no-long",
		Example: "  tool no-long",
		Run:     func(cmd *cobra.Command, args []string) {},
	}
	noExample := &cobra.Command{ // want `runnable command without Example; add them, agents read them`
		Use:  "no-example",
		Long: "Applies the plan.",
		RunE: run,
	}
	emptyHelp := &cobra.Command{ // want `runnable command without Long and Example`
		Use:     "empty-help",
		Long:    "",
		Example: empty,
		RunE:    run,
	}
	notHidden := &cobra.Command{ // want `runnable command without Long and Example`
		Use:    "not-hidden",
		Hidden: false,
		RunE:   run,
	}
	maybeHidden := &cobra.Command{ // want `runnable command without Long and Example`
		Use:    "maybe-hidden",
		Hidden: hide,
		RunE:   run,
	}
	hiddenShort := &cobra.Command{
		Use:    "hidden-short",
		Hidden: true,
		Short:  "Apply a plan.", // want `Short ends with a period`
		RunE:   run,
	}
	lateHelp := &cobra.Command{ // want `runnable command without Long and Example`
		Use:  "late-help",
		RunE: run,
	}
	lateHelp.Long = "Set by assignment: the literal is judged by its own keys (design D102)."
	lateHelp.Example = "  tool late-help"
	_ = lookalike{Short: "not a command.", RunE: run}
	elided := []*cobra.Command{
		{Use: "elided", RunE: run}, // want `runnable command without Long and Example`
	}

	complete := &cobra.Command{
		Use:     "complete",
		Short:   "Apply a plan",
		Long:    "Applies the plan produced by `tool plan`.",
		Example: "  tool complete --json",
		RunE:    run,
	}
	group := &cobra.Command{
		Use:   "group",
		Short: "Manage plans",
	}
	isHidden := &cobra.Command{
		Use:    "hidden",
		Hidden: true,
		RunE:   run,
	}
	hiddenConst := &cobra.Command{
		Use:    "hidden-const",
		Hidden: hidden,
		RunE:   run,
	}
	computed := &cobra.Command{
		Use:     "computed",
		Short:   describe(),
		Long:    dynamic,
		Example: dynamic,
		RunE:    run,
	}
	digit := &cobra.Command{
		Use:   "digit",
		Short: "2FA setup",
	}
	titleCase := &cobra.Command{
		Use:   "title-case",
		Short: "Apply A Plan",
	}
	blank := &cobra.Command{
		Use:   "blank",
		Short: "",
	}
	assigned := &cobra.Command{Use: "assigned"}
	assigned.Short = "set by assignment."
	assigned.RunE = run

	return append(elided, hiddenShort, lateHelp, period, lower, &both, noHelp, noLong, noExample, emptyHelp, notHidden, maybeHidden,
		complete, group, isHidden, hiddenConst, computed, digit, titleCase, blank, assigned)
}
```

Create `analyzers/cobrahelp/testdata/src/a/a_test.go`. analysistest loads it, and the rule must
skip it:

```go
package a

import "github.com/spf13/cobra"

func testCommand() *cobra.Command {
	return &cobra.Command{Use: "test", Short: "in a test.", RunE: run}
}
```

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy go test -count=1 ./analyzers/cobrahelp/
```
Expected: a failure whose output contains `no non-test Go files` and `FAIL`.

- [ ] **Step 3: Implement.**

Create `analyzers/cobrahelp/doc.go`:

```go
// Package cobrahelp reports cobra.Command help text that breaks the
// go-standards §6.2 form.
package cobrahelp
```

Create `analyzers/cobrahelp/cobrahelp.go`:

```go
package cobrahelp

import (
	"go/ast"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/cobraident"
	"github.com/jacaudi/tricorder/internal/constident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports cobra.Command literals whose Short is not a sentence-case
// line without a trailing period, and runnable commands without Long and
// Example.
var Analyzer = &analysis.Analyzer{
	Name: "cobrahelp",
	Doc:  "reports a cobra.Command whose Short ends with a period or starts lower-case, and a runnable command without Long and Example (go-standards §6.2)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-cobrahelp",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		ast.Inspect(f, func(n ast.Node) bool {
			if lit, ok := n.(*ast.CompositeLit); ok && cobraident.IsCommand(pass.TypesInfo.TypeOf(lit)) {
				check(pass, lit)
			}
			return true
		})
	}
	return nil, nil
}

// check judges a command literal by its own keys. Fields assigned after the
// literal are not seen (design D102).
func check(pass *analysis.Pass, lit *ast.CompositeLit) {
	fields := map[string]ast.Expr{}
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if key, ok := kv.Key.(*ast.Ident); ok {
			fields[key.Name] = kv.Value
		}
	}
	if short := fields["Short"]; short != nil {
		checkShort(pass, short)
	}
	if fields["Run"] == nil && fields["RunE"] == nil {
		return
	}
	if constident.IsTrue(pass.TypesInfo, fields["Hidden"]) {
		return
	}
	var missing []string
	for _, name := range []string{"Long", "Example"} {
		if unset(pass, fields[name]) {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		pass.Reportf(lit.Pos(), "runnable command without %s; add them, agents read them (go-standards §6.2)", strings.Join(missing, " and "))
	}
}

// unset reports whether a help field is absent (value is nil) or the constant
// "". A value that is not constant is taken as set.
func unset(pass *analysis.Pass, value ast.Expr) bool {
	if value == nil {
		return true
	}
	s, ok := constident.String(pass.TypesInfo, value)
	return ok && s == ""
}

// checkShort reports a constant Short that ends with a period or starts with
// a lower-case letter.
func checkShort(pass *analysis.Pass, short ast.Expr) {
	s, ok := constident.String(pass.TypesInfo, short)
	if !ok {
		return
	}
	if strings.HasSuffix(s, ".") {
		pass.Reportf(short.Pos(), "Short ends with a period; drop it (go-standards §6.2)")
	}
	if first, _ := utf8.DecodeRuneInString(s); unicode.IsLower(first) {
		pass.Reportf(short.Pos(), "Short starts lower-case; use sentence case (go-standards §6.2)")
	}
}
```

- [ ] **Step 4: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy go test -count=1 ./analyzers/cobrahelp/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/cobrahelp`.

- [ ] **Step 5: Register it, add its fixture, golden lines and RULES rows.**

1. In `tricorder.go`:

   - insert `	"github.com/jacaudi/tricorder/analyzers/cobrahelp"` directly after the line `	"github.com/jacaudi/tricorder/analyzers/chandir"`
     (in the import block);

   - insert `		cobrahelp.Analyzer,` directly after the line `		chandir.Analyzer,`
     (in `All()`).

2. Create `e2e/testdata/current/cobrahelp.go`:

```go
package fixture

import "github.com/spf13/cobra"

func newHelpCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "help",
		Short: "Print help.",
	}
}
```

3. Replace the whole of `e2e/testdata/current/expected.txt` with:

```
benchloop: gated_test.go:6
chandir: chan.go:3
cobrahelp: cobra.go:6
cobrahelp: cobrahelp.go:8
cobrarune: cobra.go:8
cobravar: cobravar.go:5
ctxname: ctx.go:5
ctxname: ctx.go:9
enumstringer: enum.go:4
enumtext: enum.go:4
enumtext: enumtext.go:4
flagname: flagname.go:7
httptimeout: net.go:9
libpanic: libpanic.go:5
newval: gated.go:7
nogoinctor: ctor.go:8
persistflag: persistflag.go:7
secretfield: secretfield.go:6
sprintfbytes: gated.go:11
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
tlsfloor: net.go:10
```

   `cobrahelp: cobra.go:6` is the rule's hit on the existing `current/cobra.go`, a runnable command
   without `Long` and `Example`. Design §11.1 keeps and lists such hits.

4. In `RULES.md`, insert this row directly above the line that starts
   `| <a id="tr-cobrarune"></a>TR-cobrarune |`:

```
| <a id="tr-cobrahelp"></a>TR-cobrahelp | `cobra.Command` `Short` that ends with a period or starts lower-case; runnable command without `Long` and `Example` | go-standards §6.2; Phase 3 design §6.3 | tricorder `cobrahelp` | ENFORCED | P3 |
```

5. In `RULES.md`, replace the line

```
| GS-23 | Cobra `Short`/`Long`/`Example` format | go-standards §6.2 | — | GAP | P3 |
```

   with

```
| GS-23 | Cobra `Short`/`Long`/`Example` format | go-standards §6.2 | tricorder `cobrahelp` — missing: Title Case inside `Short` (not decidable) | PARTIAL | — |
```

- [ ] **Step 6: Regenerate the upstream golden and apply the §9.2 suppression (design §11.1(4)).**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
```
Expected: the last line starts with `ok  	github.com/jacaudi/tricorder/e2e`, and the block exits 0.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
```
Expected: the diff adds exactly this one line and removes none:
- `+tricorder/cobrahelp up054/cmd/up054.go:12`

That is design §9.2's predicted incidental line: `up054`'s command is runnable and has no `Long`
or `Example`, and the line is not UP-54 evidence. Any other new line falls under the Global
Constraints' failure rule.

Suppress it. In `e2e/testdata/upstream/up054/cmd/up054.go`, line 12 reads
`	return &cobra.Command{` (one tab). Replace

```
	return &cobra.Command{
```

   with

```
	return &cobra.Command{ //nolint:tricorder // cobrahelp: incidental, not UP-54 evidence
```

Regenerate again (only a fixture changed, so the binary needs no rebuild). Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --stat e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected: a line starting with `ok  	github.com/jacaudi/tricorder/e2e`; then nothing from `git diff --stat`
(the golden is back to its committed content); then `217 e2e/testdata/upstream/expected.txt`.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3b/lint-cache.XXXXXX) bin/custom-gcl run"
```
Expected: `0 issues.` (the self-lint again on a fresh cache: `task lint` reuses a cache keyed on
package sources, so only a fresh one proves the new code runs on every package).

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy bash /tmp/go-tricorder-phase3b/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b cobrahelp
```
Expected: `stormglass … cobrahelp=0`, `fleet-cli … cobrahelp=14`, `diyddns … cobrahelp=5`.

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy git add analyzers/cobrahelp tricorder.go e2e/testdata/current/cobrahelp.go e2e/testdata/current/expected.txt e2e/testdata/upstream/up054/cmd/up054.go RULES.md
rtk proxy git commit -m "feat(cobrahelp): report cobra help text that breaks the go-standards form" -m "Phase 3 design §6.3: a Short that ends with a period or starts lower-case, and a runnable command without Long and Example. GS-23 now PARTIAL (Title Case inside Short is not decidable). up054's hit is suppressed as incidental (design §9.2), so the upstream golden stays at 217. Churn: stormglass 0, fleet-cli 14, diyddns 5." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(cobrahelp): report cobra help text that breaks the go-standards form`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 4: `cobraout`, and `cobraident.Handlers` returns outermost bodies (design §6.4, §5.0; SR-6; D18, D97, D99–D101)

**Files:**
- Create: `analyzers/cobraout/doc.go`, `analyzers/cobraout/cobraout.go`, `analyzers/cobraout/writes.go`, `analyzers/cobraout/silence.go`, `analyzers/cobraout/cobraout_test.go`, `analyzers/cobraout/testdata/src/writes/writes.go`, `analyzers/cobraout/testdata/src/writes/writes_test.go`, `analyzers/cobraout/testdata/src/silence/silence.go`, `analyzers/cobraout/testdata/src/silence/silence_test.go`, `analyzers/cobraout/testdata/src/helpers/helpers.go`, `analyzers/cobraout/testdata/src/github.com/spf13/cobra/cobra.go`, `e2e/testdata/current/cobraout.go`
- Modify: `internal/cobraident/cobraident.go`, `internal/cobraident/testdata/src/a/a.go`, `tricorder.go`, `e2e/testdata/current/expected.txt`, `RULES.md`

**Interfaces:**
- Consumes: `cobraident.Handlers`, `cobraident.IsCommand`, `varident.SoleValue` (Task 2),
  `constident.IsTrue` (Task 1), `scope.Files`.
- Produces:
  - `cobraident.Handlers` keeps its signature. From this task on it leaves out a handler body
    that is nested inside another returned body (design D97). Task 5's `cobractx` relies on that.
  - `cobraout.Analyzer` (name `cobraout`).

**File layout:** the analyzer has two independent checks, so it is three files: `cobraout.go`
(the entry point), `writes.go` (design §6.4 part 1, handler writes) and `silence.go` (part 2, the
root's `SilenceUsage`). The test data has one package per check, `writes` and `silence`.

- [ ] **Step 1: Write the failing test for `Handlers` (design D97).**

`cobraout` is the first analyzer to consume `cobraident.Handlers`. Two facts about its result
are settled here first: a handler nested in another handler's body is not returned on its own
(D97), and an explicitly instantiated generic function is skipped (design §5.0). In
`internal/cobraident/testdata/src/a/a.go`, replace the line

```
type other struct{ RunE func() error }
```

   with

```
func generic[T any](cmd *cobra.Command, args []string) error {
	return nil
}

func newGenericCmd() *cobra.Command {
	return &cobra.Command{Use: "generic", RunE: generic[int]}
}

func newOuterCmd() *cobra.Command {
	return &cobra.Command{
		Use: "outer",
		RunE: func(cmd *cobra.Command, args []string) error { // want `handler`
			inner := &cobra.Command{
				Use: "inner",
				RunE: func(cmd *cobra.Command, args []string) error {
					return nil
				},
			}
			return inner.RunE(cmd, args)
		},
	}
}

type other struct{ RunE func() error }
```

The inner `RunE` literal has no `// want`: after this task `Handlers` must not return it.
`generic[int]` has none either; `Handlers` skips it already, and this case pins that.

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy go test -count=1 ./internal/cobraident/
```
Expected: a failure whose output contains `unexpected diagnostic: handler` and `FAIL`.

- [ ] **Step 3: Implement D97 in `internal/cobraident/cobraident.go`, with three edits.**

1. In the import block, insert `	"slices"` directly after the line `	"go/types"`

2. In the comment above `func Handlers`, replace the last two lines

```
// field in a cobra.Command literal or by x.<Field> = v. Handlers declared in
// other packages are skipped.
```

   with

```
// field in a cobra.Command literal or by x.<Field> = v. Handlers declared in
// other packages are skipped, and so is any other value: a variable, a call
// result, or an explicitly instantiated generic function (RunE: h[T]).
//
// A handler nested inside another handler's body is not returned on its own:
// walking the outer body, function literals included, already covers it, so
// a caller that walks every returned body sees each statement once.
```

3. At the end of `func Handlers`, replace the two lines

```
	return bodies
}
```

   with

```
	return outermost(bodies)
}

// outermost returns bodies without the ones nested inside another of them.
func outermost(bodies []*ast.BlockStmt) []*ast.BlockStmt {
	var outer []*ast.BlockStmt
	for _, body := range bodies {
		nested := slices.ContainsFunc(bodies, func(other *ast.BlockStmt) bool {
			return other != body && other.Pos() <= body.Pos() && body.End() <= other.End()
		})
		if !nested {
			outer = append(outer, body)
		}
	}
	return outer
}
```

- [ ] **Step 4: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy go test -count=1 ./internal/cobraident/
```
Expected: `ok  	github.com/jacaudi/tricorder/internal/cobraident`.

- [ ] **Step 5: Write the analyzer's failing test.**

Create `analyzers/cobraout/cobraout_test.go`:

```go
package cobraout_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/cobraout"
)

func TestCobraout(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), cobraout.Analyzer, "writes", "silence")
}
```

Create `analyzers/cobraout/testdata/src/github.com/spf13/cobra/cobra.go`:

```go
// Package cobra is a minimal stub of github.com/spf13/cobra for tests.
package cobra

import (
	"context"
	"io"
)

// Command mirrors the cobra.Command members the fixtures use.
type Command struct {
	Use           string
	Run           func(cmd *Command, args []string)
	RunE          func(cmd *Command, args []string) error
	PreRun        func(cmd *Command, args []string)
	SilenceUsage  bool
	SilenceErrors bool
}

func (c *Command) OutOrStdout() io.Writer { return io.Discard }

func (c *Command) ErrOrStderr() io.Writer { return io.Discard }

func (c *Command) Println(i ...any) {}

func (c *Command) Execute() error { return nil }

func (c *Command) ExecuteC() (*Command, error) { return c, nil }

func (c *Command) ExecuteContext(ctx context.Context) error { return nil }

func (c *Command) ExecuteContextC(ctx context.Context) (*Command, error) { return c, nil }
```

Create `analyzers/cobraout/testdata/src/helpers/helpers.go`:

```go
// Package helpers builds a command in another package.
package helpers

import "github.com/spf13/cobra"

// New returns a command that does not set SilenceUsage.
func New() *cobra.Command { return &cobra.Command{Use: "helpers"} }
```

Create `analyzers/cobraout/testdata/src/writes/writes.go`:

```go
package writes

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

type printer struct{}

func (printer) Println(a ...any) {}

func isTerminal(fd uintptr) bool { return fd == 1 }

func handler(cmd *cobra.Command, args []string) error {
	fmt.Println("done")           // want `command handler writes to fmt.Println; write to cmd.OutOrStdout\(\) or cmd.ErrOrStderr\(\), not cmd.Print\*, which goes to stderr \(go-standards §6\)`
	fmt.Print("done")             // want `command handler writes to fmt.Print;`
	fmt.Printf("%s\n", "done")    // want `command handler writes to fmt.Printf;`
	fmt.Fprintln(os.Stdout, "ok") // want `command handler writes to os.Stdout;`
	fmt.Fprintln(os.Stderr, "ok") // want `command handler writes to os.Stderr;`
	print("done")                 // want `command handler writes to print;`
	println("done")               // want `command handler writes to println;`
	out := (os.Stdout)            // want `command handler writes to os.Stdout;`
	fmt.Fprintln(out, "ok")
	go func() {
		fmt.Println("nested") // want `command handler writes to fmt.Println;`
	}()

	os.Stdout.WriteString("done") // want `command handler writes to os.Stdout;`

	fmt.Fprintln(cmd.OutOrStdout(), "ok")
	fmt.Fprintln(cmd.ErrOrStderr(), "ok")
	child := exec.Command("true")
	child.Stdout = cmd.OutOrStdout()
	child.Stderr = cmd.ErrOrStderr()
	cmd.Println("ok")
	if isTerminal(os.Stdout.Fd()) || isTerminal((os.Stderr).Fd()) {
		return nil
	}
	var p printer
	p.Println("ok")
	_ = fmt.Sprintf("%s", "ok")
	_ = os.Stdin
	callee()
	return nil
}

func callee() {
	fmt.Println("a handler's callee is not the handler")
}

func notHandler() {
	fmt.Println("not a handler")
	fmt.Fprintln(os.Stderr, "not a handler")
}

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "root",
		SilenceUsage: true,
		RunE:         handler,
		PreRun: func(cmd *cobra.Command, args []string) {
			fmt.Println("literal") // want `command handler writes to fmt.Println;`
		},
	}
	cmd.Run = func(cmd *cobra.Command, args []string) {
		fmt.Fprintln(os.Stderr, "assigned") // want `command handler writes to os.Stderr;`
	}
	return cmd
}

func newOuterCmd() *cobra.Command {
	return &cobra.Command{
		Use: "outer",
		RunE: func(cmd *cobra.Command, args []string) error {
			inner := &cobra.Command{
				Use: "inner",
				RunE: func(cmd *cobra.Command, args []string) error {
					fmt.Println("reported once") // want `command handler writes to fmt.Println;`
					return nil
				},
			}
			return inner.RunE(cmd, args)
		},
	}
}
```

Create `analyzers/cobraout/testdata/src/writes/writes_test.go`. analysistest loads it, and the
rule must skip it:

```go
package writes

import (
	"fmt"

	"github.com/spf13/cobra"
)

func testCmd() *cobra.Command {
	return &cobra.Command{
		Use: "test",
		Run: func(cmd *cobra.Command, args []string) { fmt.Println("in a test") },
	}
}
```

Create `analyzers/cobraout/testdata/src/silence/silence.go`:

```go
package silence

import (
	"context"
	"helpers"

	"github.com/spf13/cobra"
)

const yes = true

type app struct {
	root *cobra.Command
}

func (app) rootCmd() *cobra.Command { return &cobra.Command{Use: "method"} }

type wrapper struct {
	*cobra.Command
}

type lookalike struct {
	SilenceUsage bool
}

type runner interface {
	Execute() error
}

type template struct{}

func (template) Execute() error { return nil }

func loud() *cobra.Command { return &cobra.Command{Use: "loud"} }

func loudValue() cobra.Command { return cobra.Command{Use: "loud-value"} }

func loudFalse() *cobra.Command {
	return &cobra.Command{Use: "loud-false", SilenceUsage: false}
}

func loudVar() *cobra.Command {
	cmd := &cobra.Command{Use: "loud-var"}
	cmd.SilenceErrors = true
	return cmd
}

func loudBranch(json bool) *cobra.Command {
	if json {
		return &cobra.Command{Use: "json", SilenceUsage: true}
	}
	return &cobra.Command{Use: "text"}
}

func loudWithHandler() *cobra.Command {
	return &cobra.Command{
		Use:  "loud-with-handler",
		RunE: func(cmd *cobra.Command, args []string) error { return nil },
	}
}

func silenced() *cobra.Command {
	return &cobra.Command{Use: "silenced", SilenceUsage: true}
}

func silencedConst() *cobra.Command {
	return &cobra.Command{Use: "silenced-const", SilenceUsage: yes}
}

func silencedLater() *cobra.Command {
	cmd := &cobra.Command{Use: "silenced-later"}
	cmd.SilenceUsage = true
	return cmd
}

func silencedInLiteral() *cobra.Command {
	cmd := &cobra.Command{Use: "silenced-in-literal"}
	func() { cmd.SilenceUsage = true }()
	return cmd
}

func opaque() *cobra.Command { return helpers.New() }

func asRunner() runner { return &cobra.Command{Use: "runner"} }

func namedBare() (cmd *cobra.Command) {
	cmd = &cobra.Command{Use: "named-bare"}
	return
}

func namedExplicit() (cmd *cobra.Command) {
	cmd = &cobra.Command{Use: "named-explicit"}
	return cmd
}

func loudParens() *cobra.Command {
	cmd := &cobra.Command{Use: "loud-parens"}
	return (cmd)
}

func twoBools() (bool, bool) { return true, true }

func implementedElsewhere() *cobra.Command

func mixed(remote bool) *cobra.Command {
	if remote {
		return helpers.New()
	}
	return &cobra.Command{Use: "mixed"}
}

func reassigned() *cobra.Command {
	cmd := &cobra.Command{Use: "first"}
	cmd = &cobra.Command{Use: "second"}
	return cmd
}

func reported(ctx context.Context, a app) {
	_ = loud().Execute()               // want `root command runs without SilenceUsage; set SilenceUsage: true so runtime errors don't print usage \(go-standards §6.3\)`
	_, _ = loud().ExecuteC()           // want `root command runs without SilenceUsage`
	_ = loud().ExecuteContext(ctx)     // want `root command runs without SilenceUsage`
	_, _ = loud().ExecuteContextC(ctx) // want `root command runs without SilenceUsage`
	_ = loudFalse().Execute()          // want `root command runs without SilenceUsage`
	_ = loudVar().Execute()            // want `root command runs without SilenceUsage`
	_ = loudBranch(true).Execute()     // want `root command runs without SilenceUsage`
	_ = silencedInLiteral().Execute()  // want `root command runs without SilenceUsage`
	_ = a.rootCmd().Execute()          // want `root command runs without SilenceUsage`
	_ = (loud()).Execute()             // want `root command runs without SilenceUsage`
	_ = loudWithHandler().Execute()    // want `root command runs without SilenceUsage`
	_ = loudParens().Execute()         // want `root command runs without SilenceUsage`
	_ = loud().
		ExecuteContext(ctx) // want `root command runs without SilenceUsage`

	fromCall := loud()
	_ = fromCall.Execute()   // want `root command runs without SilenceUsage`
	_ = (fromCall).Execute() // want `root command runs without SilenceUsage`

	fromLiteral := &cobra.Command{Use: "inline"}
	_ = fromLiteral.Execute() // want `root command runs without SilenceUsage`

	value := loudValue()
	_ = value.Execute() // want `root command runs without SilenceUsage`

	_ = func() error {
		inLiteral := loud()
		return inLiteral.Execute() // want `root command runs without SilenceUsage`
	}()
}

func notReported(ctx context.Context, a app, param *cobra.Command) {
	_ = silenced().Execute()
	_ = silencedConst().ExecuteContext(ctx)
	_ = silencedLater().Execute()

	inline := &cobra.Command{Use: "inline", SilenceUsage: true}
	_ = inline.Execute()

	_ = param.Execute()
	_ = a.root.Execute()
	_ = helpers.New().Execute()
	_ = opaque().Execute()
	_ = mixed(true).Execute()
	_ = namedBare().Execute()
	_ = namedExplicit().Execute()
	_ = asRunner().Execute()
	_ = implementedElsewhere().Execute()
	_ = reassigned().Execute()
	_ = (&cobra.Command{Use: "direct"}).Execute()

	twice := loud()
	twice = silenced()
	_ = twice.Execute()

	outer := loud()
	_ = func() error { return outer.Execute() }()

	_ = template{}.Execute()
}

func setInCaller() {
	root := loud()
	root.SilenceUsage = true
	_ = root.Execute()
}

func setThroughWrapper() {
	root := loud()
	w := wrapper{Command: root}
	w.SilenceUsage = true
	_ = root.Execute()
}

func setOnLookalike() {
	root := loud()
	var other lookalike
	other.SilenceUsage = true
	_ = root.Execute() // want `root command runs without SilenceUsage`
}

func setFalse() {
	root := loud()
	root.SilenceUsage = false
	_ = root.Execute() // want `root command runs without SilenceUsage`
}

func reassignedParameter(root *cobra.Command) error {
	if root == nil {
		root = loud()
	}
	return root.Execute()
}

func reassignedOuterVariable(debug bool) error {
	root := silenced()
	return func() error {
		if debug {
			root = loud()
		}
		return root.Execute()
	}()
}

var atInit = func() error {
	return loud().Execute() // want `root command runs without SilenceUsage`
}()

func setByTupleAssignment() {
	root := loud()
	_, root.SilenceUsage = twoBools()
	_ = root.Execute() // want `root command runs without SilenceUsage`
}

func setInLiteral() {
	root := loud()
	func() { root.SilenceUsage = true }()
	_ = root.Execute() // want `root command runs without SilenceUsage`
}
```

Create `analyzers/cobraout/testdata/src/silence/silence_test.go`, which the rule must skip too:

```go
package silence

func executeInTest() {
	_ = loud().Execute()
}
```

- [ ] **Step 6: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy go test -count=1 ./analyzers/cobraout/
```
Expected: a failure whose output contains `no non-test Go files` and `FAIL`.

- [ ] **Step 7: Implement the analyzer.**

Create `analyzers/cobraout/doc.go`:

```go
// Package cobraout reports a cobra handler that writes to the process's
// standard streams, and a root command run without SilenceUsage
// (go-standards §6, §6.3).
package cobraout
```

Create `analyzers/cobraout/cobraout.go`:

```go
package cobraout

import (
	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports command handlers that bypass cmd.OutOrStdout() and
// cmd.ErrOrStderr(), and Execute calls on a root command that does not set
// SilenceUsage.
var Analyzer = &analysis.Analyzer{
	Name: "cobraout",
	Doc:  "reports a cobra handler that writes to os.Stdout, os.Stderr, fmt.Print* or print, and a root command run without SilenceUsage (go-standards §6, §6.3)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-cobraout",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	files := scope.Files(pass, false)
	checkWrites(pass, files)
	checkSilence(pass, files)
	return nil, nil
}
```

Create `analyzers/cobraout/writes.go`:

```go
package cobraout

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/cobraident"
)

// checkWrites reports, in every handler body, each use of os.Stdout or
// os.Stderr and each call to fmt.Print, fmt.Printf, fmt.Println, print or
// println. Function literals nested in a handler are part of it; functions
// the handler calls are not.
func checkWrites(pass *analysis.Pass, files []*ast.File) {
	for _, body := range cobraident.Handlers(pass, files) {
		fdReceivers := map[ast.Expr]bool{}
		ast.Inspect(body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				if name := printCall(pass, n); name != "" {
					report(pass, n, name)
				}
				// os.Stdout.Fd() reads the descriptor for a TTY check; it writes nothing.
				if sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "Fd" {
					fdReceivers[ast.Unparen(sel.X)] = true
				}
			case *ast.SelectorExpr:
				if name := stdStream(pass, n); name != "" && !fdReceivers[n] {
					report(pass, n, name)
				}
			}
			return true
		})
	}
}

func report(pass *analysis.Pass, at ast.Node, name string) {
	pass.Reportf(at.Pos(), "command handler writes to %s; write to cmd.OutOrStdout() or cmd.ErrOrStderr(), not cmd.Print*, which goes to stderr (go-standards §6)", name)
}

// printCall returns the name of the function call invokes when it prints to
// a standard stream (fmt.Print, fmt.Printf, fmt.Println, print or println),
// and "" otherwise.
func printCall(pass *analysis.Pass, call *ast.CallExpr) string {
	switch fn := typeutil.Callee(pass.TypesInfo, call).(type) {
	case *types.Builtin:
		if fn.Name() == "print" || fn.Name() == "println" {
			return fn.Name()
		}
	case *types.Func:
		if fn.Pkg() == nil || fn.Pkg().Path() != "fmt" {
			return ""
		}
		switch fn.Name() {
		case "Print", "Printf", "Println":
			return "fmt." + fn.Name()
		}
	}
	return ""
}

// stdStream returns "os.Stdout" or "os.Stderr" when sel is that variable of
// package os, and "" otherwise.
func stdStream(pass *analysis.Pass, sel *ast.SelectorExpr) string {
	v, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Var)
	if !ok || v.Pkg() == nil || v.Pkg().Path() != "os" {
		return ""
	}
	switch v.Name() {
	case "Stdout", "Stderr":
		return "os." + v.Name()
	default:
		return ""
	}
}
```

Create `analyzers/cobraout/silence.go`:

```go
package cobraout

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/cobraident"
	"github.com/jacaudi/tricorder/internal/constident"
	"github.com/jacaudi/tricorder/internal/varident"
)

const silenceUsage = "SilenceUsage"

// checkSilence reports each Execute call on a command whose construction
// can be followed and never sets SilenceUsage to true.
func checkSilence(pass *analysis.Pass, files []*ast.File) {
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				if n.Body != nil {
					checkFunc(pass, files, n.Body)
				}
				return false
			case *ast.FuncLit:
				checkFunc(pass, files, n.Body)
				return false
			}
			return true
		})
	}
}

// checkFunc checks the Execute calls whose innermost enclosing function has
// the body caller (design D99). A function literal inside it is checked as
// its own caller.
func checkFunc(pass *analysis.Pass, files []*ast.File, caller *ast.BlockStmt) {
	ast.Inspect(caller, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			checkFunc(pass, files, n.Body)
			return false
		case *ast.CallExpr:
			checkExecute(pass, files, caller, n)
		}
		return true
	})
}

func checkExecute(pass *analysis.Pass, files []*ast.File, caller *ast.BlockStmt, call *ast.CallExpr) {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || !isExecute(sel.Sel.Name) || !cobraident.IsCommand(pass.TypesInfo.TypeOf(sel.X)) {
		return
	}
	lits, builder := resolve(pass, files, caller, sel.X)
	if len(lits) == 0 || allSilenced(pass, lits) {
		return
	}
	// The field object identifies cobra.Command's SilenceUsage however it is
	// selected, a struct that embeds the command included.
	field, _, _ := types.LookupFieldOrMethod(pass.TypesInfo.TypeOf(sel.X), true, pass.Pkg, silenceUsage)
	if setsSilenceUsage(pass, caller, field) || (builder != caller && setsSilenceUsage(pass, builder, field)) {
		return
	}
	pass.Reportf(sel.Sel.Pos(), "root command runs without SilenceUsage; set SilenceUsage: true so runtime errors don't print usage (go-standards §6.3)")
}

// isExecute reports whether name is one of cobra.Command's Execute methods.
func isExecute(name string) bool {
	switch name {
	case "Execute", "ExecuteC", "ExecuteContext", "ExecuteContextC":
		return true
	default:
		return false
	}
}

// resolve returns the command literals root may hold and the body of the
// function that builds them. root is either a call to a function declared in
// files, or a variable whose only assignment in caller is a command literal
// or such a call. Anything else (a parameter, a field, a constructor from
// another package) resolves to no literals.
func resolve(pass *analysis.Pass, files []*ast.File, caller *ast.BlockStmt, root ast.Expr) (lits []*ast.CompositeLit, builder *ast.BlockStmt) {
	if id, ok := ast.Unparen(root).(*ast.Ident); ok {
		v, isVar := pass.TypesInfo.Uses[id].(*types.Var)
		if !isVar {
			return nil, nil
		}
		root = varident.SoleValue(pass.TypesInfo, caller, v)
		if lit := commandLit(pass, root); lit != nil {
			return []*ast.CompositeLit{lit}, caller
		}
	}
	call, ok := ast.Unparen(root).(*ast.CallExpr)
	if !ok {
		return nil, nil
	}
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok {
		return nil, nil
	}
	fd := declOf(pass, files, fn)
	if fd == nil {
		return nil, nil
	}
	return returnedLits(pass, fd.Body), fd.Body
}

// declOf returns the declaration of fn in files, or nil when fn is declared
// elsewhere or has no body.
func declOf(pass *analysis.Pass, files []*ast.File, fn *types.Func) *ast.FuncDecl {
	for _, f := range files {
		for _, decl := range f.Decls {
			if fd, ok := decl.(*ast.FuncDecl); ok && fd.Body != nil && pass.TypesInfo.Defs[fd.Name] == fn.Origin() {
				return fd
			}
		}
	}
	return nil
}

// returnedLits returns the command literals body's return statements return,
// each directly or through a variable whose only assignment in body is the
// literal. It returns nil when any return statement returns something else.
// Return statements of nested function literals are not body's.
func returnedLits(pass *analysis.Pass, body *ast.BlockStmt) []*ast.CompositeLit {
	var lits []*ast.CompositeLit
	resolved := true
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			lit := returnedLit(pass, body, n)
			if lit == nil {
				resolved = false
				return false
			}
			lits = append(lits, lit)
		}
		return resolved
	})
	if !resolved {
		return nil
	}
	return lits
}

// returnedLit returns the command literal ret returns, or nil.
func returnedLit(pass *analysis.Pass, body *ast.BlockStmt, ret *ast.ReturnStmt) *ast.CompositeLit {
	if len(ret.Results) != 1 {
		return nil
	}
	result := ret.Results[0]
	if id, ok := ast.Unparen(result).(*ast.Ident); ok {
		v, isVar := pass.TypesInfo.Uses[id].(*types.Var)
		if !isVar {
			return nil
		}
		result = varident.SoleValue(pass.TypesInfo, body, v)
	}
	return commandLit(pass, result)
}

// commandLit returns e as a cobra.Command composite literal, looking through
// parentheses and a leading &, or nil when e is nil or anything else.
func commandLit(pass *analysis.Pass, e ast.Expr) *ast.CompositeLit {
	e = ast.Unparen(e)
	if addr, ok := e.(*ast.UnaryExpr); ok && addr.Op == token.AND {
		e = ast.Unparen(addr.X)
	}
	lit, ok := e.(*ast.CompositeLit)
	if !ok || !cobraident.IsCommand(pass.TypesInfo.TypeOf(lit)) {
		return nil
	}
	return lit
}

// allSilenced reports whether every literal sets SilenceUsage to the
// constant true.
func allSilenced(pass *analysis.Pass, lits []*ast.CompositeLit) bool {
	for _, lit := range lits {
		if !silenced(pass, lit) {
			return false
		}
	}
	return true
}

func silenced(pass *analysis.Pass, lit *ast.CompositeLit) bool {
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if key, ok := kv.Key.(*ast.Ident); ok && key.Name == silenceUsage {
			return constident.IsTrue(pass.TypesInfo, kv.Value)
		}
	}
	return false
}

// setsSilenceUsage reports whether body assigns the constant true to field,
// cobra.Command's SilenceUsage, outside nested function literals.
func setsSilenceUsage(pass *analysis.Pass, body *ast.BlockStmt, field types.Object) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.AssignStmt:
			if n.Tok != token.ASSIGN || len(n.Lhs) != len(n.Rhs) {
				return true
			}
			for i, lhs := range n.Lhs {
				sel, ok := ast.Unparen(lhs).(*ast.SelectorExpr)
				if ok && pass.TypesInfo.Uses[sel.Sel] == field && constident.IsTrue(pass.TypesInfo, n.Rhs[i]) {
					found = true
				}
			}
		}
		return !found
	})
	return found
}
```

- [ ] **Step 8: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy go test -count=1 ./analyzers/cobraout/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/cobraout`.

- [ ] **Step 9: Register it, add its fixture, golden lines and RULES rows.**

1. In `tricorder.go`:

   - insert `	"github.com/jacaudi/tricorder/analyzers/cobraout"` directly after the line `	"github.com/jacaudi/tricorder/analyzers/cobrahelp"`
     (in the import block);

   - insert `		cobraout.Analyzer,` directly after the line `		cobrahelp.Analyzer,`
     (in `All()`).

2. Create `e2e/testdata/current/cobraout.go`:

```go
package fixture

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newOutCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "out",
		Long:    "Out prints one line.",
		Example: "  tool out",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("done")
			return nil
		},
	}
}

func runOut() error {
	return newOutCmd().Execute()
}
```

3. Replace the whole of `e2e/testdata/current/expected.txt` with:

```
benchloop: gated_test.go:6
chandir: chan.go:3
cobrahelp: cobra.go:6
cobrahelp: cobrahelp.go:8
cobraout: cobraout.go:15
cobraout: cobraout.go:22
cobrarune: cobra.go:8
cobravar: cobravar.go:5
ctxname: ctx.go:5
ctxname: ctx.go:9
enumstringer: enum.go:4
enumtext: enum.go:4
enumtext: enumtext.go:4
flagname: flagname.go:7
httptimeout: net.go:9
libpanic: libpanic.go:5
newval: gated.go:7
nogoinctor: ctor.go:8
persistflag: persistflag.go:7
secretfield: secretfield.go:6
sprintfbytes: gated.go:11
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
tlsfloor: net.go:10
```

   Line 15 is the handler's `fmt.Println`; line 22 is `Execute` on a root command that never sets
   `SilenceUsage`.

4. In `RULES.md`, insert this row directly above the line that starts
   `| <a id="tr-cobrarune"></a>TR-cobrarune |`:

```
| <a id="tr-cobraout"></a>TR-cobraout | Cobra handler that writes to `os.Stdout`, `os.Stderr`, `fmt.Print*` or `print`; root command executed without `SilenceUsage: true` | go-standards §6, §6.3; D18; Phase 3 design §6.4 | tricorder `cobraout` | ENFORCED | P3 |
```

5. In `RULES.md`, in the row that starts `| SR-6 |`, replace the text

```
| — (`cobraout` planned); go-standards §6, §6.3 (proposed) | GAP | P3 (`cobraout`) |
```

   with

```
| tricorder `cobraout` — missing: the 0/1/2 exit-code contract decoded once in `main` (P5) | PARTIAL | P5 |
```

- [ ] **Step 10: Run the gate and check the golden**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3b/lint-cache.XXXXXX) bin/custom-gcl run"
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected: `0 issues.` (the self-lint again on a fresh cache: `task lint` reuses a cache keyed on
package sources, so only a fresh one proves the new code runs on every package), then
`217 e2e/testdata/upstream/expected.txt`. `cobraout` fires on no upstream fixture: `up054`'s handler writes nothing, and no fixture calls `Execute`. If `task ci` fails in `TestUpstreamCatalogueMatchesExpected`, apply the Global Constraints' failure rule.

- [ ] **Step 11: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy bash /tmp/go-tricorder-phase3b/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b cobraout
```
Expected: three lines ending `cobraout=0`, for stormglass, fleet-cli and diyddns.

- [ ] **Step 12: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy git add analyzers/cobraout internal/cobraident tricorder.go e2e/testdata/current/cobraout.go e2e/testdata/current/expected.txt RULES.md
rtk proxy git commit -m "feat(cobraout): report handler stdout writes and unsilenced root commands" -m "Phase 3 design §6.4, D99 and D101: a handler that writes to os.Stdout, os.Stderr, fmt.Print* or print, and an Execute call on a root command that never sets SilenceUsage. cobraident.Handlers now returns outermost handler bodies only (D97), so a nested handler is walked once, and its godoc names the values it skips. SR-6 now PARTIAL; its exit-code clause moves to P5. Churn: stormglass 0, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(cobraout): report handler stdout writes and unsilenced root commands`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 5: `cobractx` (design §6.5; UP-54)

**Files:**
- Create: `analyzers/cobractx/doc.go`, `analyzers/cobractx/cobractx.go`, `analyzers/cobractx/cobractx_test.go`, `analyzers/cobractx/testdata/src/a/a.go`, `analyzers/cobractx/testdata/src/a/a_test.go`, `analyzers/cobractx/testdata/src/github.com/spf13/cobra/cobra.go`, `e2e/testdata/current/cobractx.go`
- Modify: `tricorder.go`, `e2e/testdata/current/expected.txt`, `e2e/testdata/upstream/expected.txt` (by `-update` only), `RULES.md`

**Interfaces:**
- Consumes: `cobraident.Handlers`, which returns outermost handler bodies only since Task 4
  (design D97), so walking each returned body visits every handler statement once; `scope.Files`.
- Produces: `cobractx.Analyzer` (name `cobractx`).

- [ ] **Step 1: Write the failing test.**

Create `analyzers/cobractx/cobractx_test.go`:

```go
package cobractx_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/cobractx"
)

func TestCobractx(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), cobractx.Analyzer, "a")
}
```

Create `analyzers/cobractx/testdata/src/github.com/spf13/cobra/cobra.go`:

```go
// Package cobra is a minimal stub of github.com/spf13/cobra for tests.
package cobra

import "context"

// ShellCompDirective mirrors cobra.ShellCompDirective.
type ShellCompDirective int

// Command mirrors the cobra.Command members the fixtures use.
type Command struct {
	Use               string
	RunE              func(cmd *Command, args []string) error
	PreRunE           func(cmd *Command, args []string) error
	ValidArgsFunction func(cmd *Command, args []string, toComplete string) ([]string, ShellCompDirective)
}

func (c *Command) Context() context.Context { return context.Background() }

func (c *Command) ExecuteContext(ctx context.Context) error { return nil }
```

Create `analyzers/cobractx/testdata/src/a/a.go`:

```go
package a

import (
	"context"
	"time"

	"github.com/spf13/cobra"
)

type fakeContext struct{}

func (fakeContext) Background() context.Context { return nil }

func work(ctx context.Context) error { return ctx.Err() }

func handler(cmd *cobra.Command, args []string) error {
	if err := work(context.Background()); err != nil { // want `command handler calls context.Background\(\); use cmd.Context\(\) \(Google Go style: contexts\)`
		return err
	}
	ctx, cancel := context.WithTimeout(context.TODO(), time.Second) // want `command handler calls context.TODO\(\); use cmd.Context\(\) \(Google Go style: contexts\)`
	defer cancel()
	_ = work(ctx)
	go func() {
		_ = work(context.Background()) // want `command handler calls context.Background\(\)`
	}()

	var local fakeContext
	_ = local.Background()
	if err := callee(); err != nil {
		return err
	}
	return work(cmd.Context())
}

func callee() error {
	return work(context.Background())
}

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:  "root",
		RunE: handler,
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			_ = work(context.Background())
			return nil, 0
		},
	}
	cmd.PreRunE = func(cmd *cobra.Command, args []string) error {
		return work(context.TODO()) // want `command handler calls context.TODO\(\)`
	}
	return cmd
}

func newOuterCmd() *cobra.Command {
	return &cobra.Command{
		Use: "outer",
		RunE: func(cmd *cobra.Command, args []string) error {
			inner := &cobra.Command{
				Use: "inner",
				RunE: func(cmd *cobra.Command, args []string) error {
					return work(context.Background()) // want `command handler calls context.Background\(\)`
				},
			}
			return inner.RunE(cmd, args)
		},
	}
}

func main() {
	_ = newRootCmd().ExecuteContext(context.Background())
}
```

Create `analyzers/cobractx/testdata/src/a/a_test.go`. analysistest loads it, and the rule must
skip it:

```go
package a

import (
	"context"

	"github.com/spf13/cobra"
)

func testCmd() *cobra.Command {
	return &cobra.Command{
		Use:  "test",
		RunE: func(cmd *cobra.Command, args []string) error { return work(context.Background()) },
	}
}
```

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy go test -count=1 ./analyzers/cobractx/
```
Expected: a failure whose output contains `no non-test Go files` and `FAIL`.

- [ ] **Step 3: Implement.**

Create `analyzers/cobractx/doc.go`:

```go
// Package cobractx reports a cobra handler that calls context.Background or
// context.TODO instead of cmd.Context() (Google Go style: contexts).
package cobractx
```

Create `analyzers/cobractx/cobractx.go`:

```go
package cobractx

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/cobraident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports context.Background and context.TODO calls in cobra
// command handlers.
var Analyzer = &analysis.Analyzer{
	Name: "cobractx",
	Doc:  "reports a cobra handler that calls context.Background or context.TODO instead of cmd.Context() (Google Go style: contexts)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-cobractx",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, body := range cobraident.Handlers(pass, scope.Files(pass, false)) {
		ast.Inspect(body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if name := rootContext(pass, call); name != "" {
				pass.Reportf(call.Pos(), "command handler calls context.%s(); use cmd.Context() (Google Go style: contexts)", name)
			}
			return true
		})
	}
	return nil, nil
}

// rootContext returns "Background" or "TODO" when call invokes that function
// of package context, and "" otherwise.
func rootContext(pass *analysis.Pass, call *ast.CallExpr) string {
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != "context" {
		return ""
	}
	switch fn.Name() {
	case "Background", "TODO":
		return fn.Name()
	default:
		return ""
	}
}
```

- [ ] **Step 4: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy go test -count=1 ./analyzers/cobractx/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/cobractx`.

- [ ] **Step 5: Register it, add its fixture, golden lines and RULES rows.**

1. In `tricorder.go`:

   - insert `	"github.com/jacaudi/tricorder/analyzers/cobractx"` directly after the line `	"github.com/jacaudi/tricorder/analyzers/chandir"`
     (in the import block);

   - insert `		cobractx.Analyzer,` directly after the line `		chandir.Analyzer,`
     (in `All()`).

2. Create `e2e/testdata/current/cobractx.go`:

```go
package fixture

import (
	"context"

	"github.com/spf13/cobra"
)

func newCtxCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "ctx",
		Long:    "Ctx checks its context.",
		Example: "  tool ctx",
		RunE: func(cmd *cobra.Command, args []string) error {
			return context.Background().Err()
		},
	}
}
```

3. Replace the whole of `e2e/testdata/current/expected.txt` with:

```
benchloop: gated_test.go:6
chandir: chan.go:3
cobractx: cobractx.go:15
cobrahelp: cobra.go:6
cobrahelp: cobrahelp.go:8
cobraout: cobraout.go:15
cobraout: cobraout.go:22
cobrarune: cobra.go:8
cobravar: cobravar.go:5
ctxname: ctx.go:5
ctxname: ctx.go:9
enumstringer: enum.go:4
enumtext: enum.go:4
enumtext: enumtext.go:4
flagname: flagname.go:7
httptimeout: net.go:9
libpanic: libpanic.go:5
newval: gated.go:7
nogoinctor: ctor.go:8
persistflag: persistflag.go:7
secretfield: secretfield.go:6
sprintfbytes: gated.go:11
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
tlsfloor: net.go:10
```

4. In `RULES.md`, insert this row directly above the line that starts
   `| <a id="tr-cobrahelp"></a>TR-cobrahelp |`:

```
| <a id="tr-cobractx"></a>TR-cobractx | Cobra handler that calls `context.Background()` or `context.TODO()` → use `cmd.Context()` | GD#contexts, GB#complex-command-line-interfaces; go-standards §6; Phase 3 design §6.5 | tricorder `cobractx` | ENFORCED | P3 |
```

5. In `RULES.md`, in the row that starts `| UP-54 |`, replace the text

```
| contextcheck; usetesting — missing: cobra `cmd.Context()` (P3) | PARTIAL | P3 |
```

   with

```
| contextcheck; usetesting; tricorder `cobractx` | ENFORCED | P3 |
```

6. Regenerate the upstream golden:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
```
Expected: the last line starts with `ok  	github.com/jacaudi/tricorder/e2e`, and the block exits 0.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected:
- the diff adds exactly this one line and removes none:
  - `+tricorder/cobractx up054/cmd/up054.go:15`
- `wc -l` prints `218 e2e/testdata/upstream/expected.txt`.

That line is UP-54's evidence (design §9.1), so it is never suppressed. Any other new line
falls under the Global Constraints' failure rule.

- [ ] **Step 6: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line. `TestUpstreamStatusMatchesEvidence` passes: UP-54 is
ENFORCED and has golden lines.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3b/lint-cache.XXXXXX) bin/custom-gcl run"
```
Expected: `0 issues.` (the self-lint again on a fresh cache: `task lint` reuses a cache keyed on
package sources, so only a fresh one proves the new code runs on every package).

- [ ] **Step 7: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy bash /tmp/go-tricorder-phase3b/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b cobractx
```
Expected: `stormglass … cobractx=0`, `fleet-cli … cobractx=0`, `diyddns … cobractx=1`.

- [ ] **Step 8: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy git add analyzers/cobractx tricorder.go e2e/testdata/current/cobractx.go e2e/testdata/current/expected.txt e2e/testdata/upstream/expected.txt RULES.md
rtk proxy git commit -m "feat(cobractx): report context.Background and context.TODO in cobra handlers" -m "Phase 3 design §6.5: a handler takes its context from cmd.Context(). UP-54 now ENFORCED; the upstream golden gains 1 line (217 -> 218). Churn: stormglass 0, fleet-cli 0, diyddns 1." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(cobractx): report context.Background and context.TODO in cobra handlers`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 6: Slice-3b closing: go-standards text, roadmap, README (design §10.9, §10.13, §10.14, §12)

**Files:**
- Modify: `docs/proposed/go-standards.md`, `docs/proposed/12-factor-go-mapping.md`,
  `docs/roadmap.md`, `README.md`, `docs/designs/2026-09-27-go-tricorder-design.md`, `RULES.md`

**Interfaces:**
- Consumes: nothing.
- Produces: nothing.

**Test note:** documentation only, with no observable behaviour (design §11.1 does not apply).
The proof is the script's all-or-nothing guard, `TestSnippetsAppearVerbatimInProposedStandards`
(no snippet region is edited) and `task ci`.

- [ ] **Step 1: Write the edit script.** With an editing tool, create

`/tmp/go-tricorder-phase3b/task6_edits.py` (overwrite it if it exists) with exactly
this content:

```python
"""Phase 3 slice 3b, Task 6: closing docs edits.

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

# Design §10.9: §6 Cobra references.
edit(GS,
"No global `var cmd = ...` declarations.\n",
"No global `var cmd = ...` declarations (tricorder `cobravar`; this deliberately departs from cobra-cli's `var rootCmd` + `init()` scaffold, following Uber's avoid-mutable-globals and avoid-`init()` rules and kubectl, gh and docker practice).\n")
edit(GS,
"Only use persistent flags for truly global concerns (`--json`, `--verbose`, `--config`, `--log-format`).\n",
"Only use persistent flags for truly global concerns (`--json`, `--verbose`, `--config`, `--log-format`) (tricorder `persistflag`).\n")
edit(GS,
"short form is single character only when the meaning is obvious (`-v` for verbose, `-h` for help).\n",
"short form is single character only when the meaning is obvious (`-v` for verbose, `-h` for help) (tricorder `flagname`; cobra follows the getopt convention, per Google's best practices on complex CLIs, so Google's snake_case `flag` guidance does not apply).\n")
edit(GS,
"so tests capture output with `SetOut`/`SetErr`.\n",
"so tests capture output with `SetOut`/`SetErr` (tricorder `cobraout`).\n"
"- **Handlers take their context from `cmd.Context()`**, never `context.Background()` (tricorder `cobractx`); `main` passes the root context with `ExecuteContext`.\n")
edit(GS,
"- `Example` is a multiline block with realistic usage. Agents read this.\n",
"- `Example` is a multiline block with realistic usage. Agents read this.\n\n"
"tricorder `cobrahelp` checks the `Short` form, and that every runnable command sets `Long` and `Example`.\n")
edit(GS,
"- The root command sets `SilenceUsage: true`: a runtime error is not a usage error.\n",
"- The root command sets `SilenceUsage: true`: a runtime error is not a usage error (tricorder `cobraout`).\n")

# Design §10.13 (D93): §4.2 short example and §4.5.
edit(GS,
"const (\n"
"    Active LifecycleStatus = iota\n"
"    Destroying\n"
"    Abandoned\n"
"    Tainted\n"
")\n\n"
"func (s LifecycleStatus) String() string { ... }  // always implement Stringer\n",
"const (\n"
"    StatusUnknown LifecycleStatus = iota // zero value: unset is never a real state\n"
"    Active\n"
"    Destroying\n"
"    Abandoned\n"
"    Tainted\n"
")\n\n"
"func (s LifecycleStatus) String() string { ... }                // always implement Stringer\n"
"func (s LifecycleStatus) MarshalText() ([]byte, error) { ... }  // and the text pair (enumtext)\n"
"func (s *LifecycleStatus) UnmarshalText(text []byte) error { ... }\n")
edit(GS,
"(Enforced by tricorder `libpanic`; a function that recovers the panic itself is exempt.)",
"(Enforced by tricorder `libpanic`; a function that recovers the panic itself is exempt, and so is `init()`, which gochecknoinits already reports, §5.4.)")
edit(GS,
"and log-then-re-panic.\n",
"and log-then-re-panic. In the first, the helper that panics is reported by `libpanic`, because the `recover` is in its caller; mark it `//nolint:tricorder // libpanic: recovered in <Caller>`.\n")

# Design §10.14 (D95): the 12-factor admin-process example.
edit("docs/proposed/12-factor-go-mapping.md",
"    root := &cobra.Command{Use: \"myservice\"}\n",
"    root := &cobra.Command{Use: \"myservice\", SilenceUsage: true}\n")

# Design §12: roadmap.
RM = "docs/roadmap.md"
edit(RM,
"`docs/designs/2026-09-28-go-tricorder-phase3-design.md` (D57–D91) and\n",
"`docs/designs/2026-09-28-go-tricorder-phase3-design.md` (D57–D102) and\n")
edit(RM,
"  §4.5, §10, §13 and §15.2 text and the 12-factor mapping's Viper pattern.\n",
"  §4.5, §10, §13 and §15.2 text and the 12-factor mapping's Viper pattern.\n"
"- **Slice 3b done** (`docs/plans/2026-09-30-go-tricorder-phase3b-implementation.md`):\n"
"  `internal/flagident`, `internal/varident` and `internal/constident`; the analyzers `flagname`,\n"
"  `persistflag`, `cobrahelp`, `cobraout` and `cobractx`; `strenumcodec` skips a type named\n"
"  `Secret` (D92); `cobraident.Handlers` returns outermost handler bodies (D97); the go-standards\n"
"  §4.2, §4.5 and §6 text and the 12-factor mapping's admin-process example.\n")
edit(RM,
"exit once in `main` (UP-49).\n",
"exit once in `main` (UP-49); the 0/1/2\n"
"  exit-code contract decoded once in `main` (SR-6's missing clause; `cobraout` enforces the rest\n"
"  since Phase 3).\n")

# Design §12: README rule count and internal-package list (D94, D96).
edit("README.md",
"The sixteen tricorder rules are listed in `RULES.md`",
"The twenty-one tricorder rules are listed in `RULES.md`")
edit("README.md",
"  internal/cobraident/ cobra command and handler identification\n",
"  internal/cobraident/ cobra command and handler identification\n"
"  internal/flagident/  pflag flag-definer identification\n"
"  internal/varident/   the one value a local variable is assigned\n"
"  internal/constident/ constant values of expressions\n")

# Design §12: the Phase 1 design names D94's and D96's packages.
P1 = "docs/designs/2026-09-27-go-tricorder-design.md"
edit(P1,
"(amended by Phase 2 D43 and Phase 3 D65) `internal/typeident`, `internal/enumident` and `internal/cobraident`.",
"(amended by Phase 2 D43 and Phase 3 D65, D94 and D96) `internal/typeident`, `internal/enumident`, `internal/cobraident`, `internal/flagident`, `internal/varident` and `internal/constident`.")
edit(P1,
"  internal/cobraident/         cobra command and handler identification (Phase 3 D65)\n",
"  internal/cobraident/         cobra command and handler identification (Phase 3 D65)\n"
"  internal/flagident/          pflag flag-definer identification (Phase 3 D94)\n"
"  internal/varident/           the one value a local variable is assigned (Phase 3 D94)\n"
"  internal/constident/         constant values of expressions (Phase 3 D96)\n")
edit(P1,
"`internal/typeident`, `internal/enumident` and `internal/cobraident` (D42; Phase 2 D43; Phase 3 D65), never on each other.",
"`internal/typeident`, `internal/enumident`, `internal/cobraident`, `internal/flagident`, `internal/varident` and `internal/constident` (D42; Phase 2 D43; Phase 3 D65, D94, D96), never on each other.")

# The RULES.md header names the design's current decision range.
edit("RULES.md",
"`docs/designs/2026-09-28-go-tricorder-phase3-design.md` (D57–D91).\n",
"`docs/designs/2026-09-28-go-tricorder-phase3-design.md` (D57–D102).\n")

if errors:
    print("\n".join(errors), file=sys.stderr)
    print("task6 edits NOT applied: no file was written", file=sys.stderr)
    sys.exit(1)
for path, content in staged.items():
    pathlib.Path(path).write_text(content)
print(f"task6 edits applied to {len(staged)} files")
```

- [ ] **Step 2: Apply it**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy uvx python /tmp/go-tricorder-phase3b/task6_edits.py
rtk proxy git diff --stat
```
Expected: `task6 edits applied to 6 files`, then a stat listing exactly these 6 files:
- `README.md`, `RULES.md`;
- `docs/designs/2026-09-27-go-tricorder-design.md`;
- `docs/proposed/12-factor-go-mapping.md`, `docs/proposed/go-standards.md`;
- `docs/roadmap.md`.

If it prints `task6 edits NOT applied`, report BLOCKED with the output. The script writes nothing
in that case.

- [ ] **Step 3: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

- [ ] **Step 4: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
rtk proxy git add docs/proposed docs/roadmap.md README.md docs/designs/2026-09-27-go-tricorder-design.md RULES.md
rtk proxy git commit -m "docs(standards): slice-3b go-standards text; mark Phase 3 slice 3b done" -m "Phase 3 design §10.9: the go-standards §6 bullets name cobravar, persistflag, flagname, cobraout, cobractx and cobrahelp. §10.13 (D93): §4.2's short example starts at StatusUnknown and shows the text pair; §4.5 names libpanic's init exemption and the recovered-in-caller nolint. §10.14 (D95): the 12-factor admin-process example sets SilenceUsage. Roadmap: slice 3b done, and Phase 5 gains SR-6's exit-code clause. README: twenty-one rules, and internal/flagident, internal/varident and internal/constident (D94, D96), which the Phase 1 design lists too." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `docs(standards): slice-3b go-standards text; mark Phase 3 slice 3b done`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

## Slice done criteria (design §11.3)

The controller runs these on the branch after Task 6's review is clean; Task 6's builder does
not. Criterion 1 is repeated on the merged result in the main checkout during finishing (run
contract (a)).

1. **Gate.**
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
   rtk proxy task ci
   ```
   Expected: exit 0, and no `task: Failed to run task` line. Then, as its own block:
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
   rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3b/lint-cache.XXXXXX) bin/custom-gcl run"
   ```
   Expected: `0 issues.` (the self-lint on a fresh cache).
2. **Unit tests.**
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
   rtk proxy go test -count=1 ./analyzers/... ./internal/...
   ```
   Expected: every line starts with `ok  ` or `?   `, and none with `FAIL`.
3. **e2e, three times in a row, and the golden size.**
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
   rtk proxy go test -tags e2e -count=1 ./e2e
   rtk proxy go test -tags e2e -count=1 ./e2e
   rtk proxy go test -tags e2e -count=1 ./e2e
   rtk proxy wc -l e2e/testdata/upstream/expected.txt
   ```
   Expected: three lines starting `ok  	github.com/jacaudi/tricorder/e2e`, then
   `218 e2e/testdata/upstream/expected.txt`.
4. **RULES.md rows** (design §9, slice 3b).
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
   rtk proxy grep -cE '^[|] <a id=.tr-(cobractx|cobrahelp|cobraout|flagname|persistflag).></a>' RULES.md
   rtk proxy grep -cE '^[|] (GS-(20|21|23)|SR-6|UP-54) [|].*tricorder `(persistflag|flagname|cobrahelp|cobraout|cobractx)`' RULES.md
   rtk proxy grep -cE '^[|] (GS-21 [|].*[|] ENFORCED [|] P3|GS-20 [|].*[|] PARTIAL [|] —|GS-23 [|].*[|] PARTIAL [|] —|SR-6 [|].*[|] PARTIAL [|] P5|UP-54 [|].*[|] ENFORCED [|] P3) [|]$' RULES.md
   rtk proxy grep -c 'D71, D92' RULES.md
   ```
   Expected: `5`, then `5`, then `5`, then `1`.
5. **Config.**
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3b
   rtk proxy bin/custom-gcl config verify -c config/golangci.yml
   rtk proxy task floor:check
   ```
   Expected: `config verify` prints nothing and exits 0; `floor:check` prints `ok` for all 10
   items.

## Parked gate findings

Minor findings from the two plan gates, deliberately not changed:
- **The README rule count is hand-synced.** No test pins "twenty-one"; Task 6's script changes it,
  as slice 3a's did.
- **TR-cobractx cites go-standards §6 one commit before Task 6 adds the bullet.** The row is
  written once, with its analyzer (design §9.5).
- **Two duplications outside this slice's scope, carried to the slice-3c plan** with D88's
  shared-helper work: `analyzers/secretfield/percentp.go` keeps its own constant-string read
  (D96 names four consumers), and the "static callee is in package P" guard now has five copies
  (`sprintfbytes`, `secretfield`, `cobraout`, `cobractx`, `flagident`).
- **The churn copies are reused** from the planning session rather than made at the start of the
  run. They are `git archive` copies of the pinned commits either way.
- **Churn totals drift by a few findings between runs** with identical per-rule counts; the plan
  compares per-rule counts only.
- **Eleven mutants from gate 2's suite still survive** and look equivalent or exotic (the gates'
  labels F5, H12, P12, P13, S21, S23, S24, S25, S28, S31, S32); gate 3 reasoned about them and did
  not prove equivalence.
- **`cobrahelp`'s `lateHelp` fixture is documentary:** it records design D102 and kills no mutant
  that `noHelp` does not.
- **Gate 3 did not reproduce the stale-lint-cache result** that gate 2 reported; the fresh-cache
  step costs about six seconds per task either way.

The gate could not verify these, and they stay open questions for the run itself:
- SSH commit signing, the `gpgsig` check and the commit steps' `Expected:` lines (the gate made
  no commits), and the the signing agent retry path.
- The finishing merge into `main` and the worktree removal.
- That the builders' harness applies the RTK hook the way `rtk rewrite` reports. Slice 3a ran
  clean with the same command form.
