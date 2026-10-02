# go-tricorder Phase 3, slice 3c: test rules and the carried follow-ups — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development
> (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use
> checkbox (`- [ ]`) syntax for tracking.

**Goal:** Land slice 3c of Phase 3: the shared identity helpers and the cobra follow-ups carried
from the slice-3a and slice-3b reviews (design D104–D109, D116), six new tricorder analyzers that check
`_test.go` files (`integtag`, `testifymix`, `testrelpath`, `assertreuse`, `fatalloop`,
`testpanic`), the go-standards text they need, and the RULES.md rows that prove them.

**Architecture:**
- **Refactor (design §7.0, D106).** `internal/objident` single-sources two checks that five and
  four analyzers each carried a copy of: "this identifier is the predeclared X" and "this call
  invokes a package-level function of package P". `cobraident` exports its function-declaration
  lookup for `cobraout`. No finding changes.
- **Cobra follow-ups (design D104, D105, D108, D109, D116).** `cobraout` exempts a `Stat()`
  receiver and gives up on a root command that is passed to a call; three messages are reworded;
  `cobrahelp` handles three `Short` edge cases.
- **Helpers (design §7, §7.0, D88, D110, D113–D115).** Each lands in the task of its first
  consumer.
  - `scope.TestFiles` single-sources "the pass's `_test.go` files", for the six new analyzers
    and `benchloop`.
  - `internal/testident` single-sources "this call is method M of package testing on a
    `testing.T`, `B`, `F` or `TB`", for `testifymix`, `testrelpath`, `assertreuse` and
    `fatalloop`, and "this type is a pointer to that testing type", for `assertreuse` and
    `benchloop`.
  - `internal/panicident` holds `libpanic`'s recover walk, for `libpanic` and `testpanic`.
- **Analyzers (design §7).** Each is one `analyzers/<rule>/` package plus one line in `All()`
  (Phase 1 §4.1). Each lands with:
  - its analysistest data;
  - its `e2e/testdata/current/` fixture and golden lines;
  - its RULES.md rows;
  - the upstream-golden check.
- **Text (design §10.10, §12).** One script applies the closing wording to `docs/proposed/`, the
  roadmap, the README, the Phase 1 design and the RULES.md header.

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
> - **Task 1 is `Kind: refactor`.** After its critic passes it, run the blind A/B on the nine
>   source files in its first `Modify:` bullet (not the fixtures, which only gain lines), with
>   every pair in one `sr-eng-review` dispatch and one verdict per file.
> - For Task 9, also paste **Slice done criteria**. The controller runs those criteria itself after
>   Task 9's review is clean; the builder does not.
> - **The final whole-branch review (owner's instruction, 2026-09-30, carried to this slice).** In
>   addition to the usual integration review, instruct the reviewer to verify every decision
>   (design D104–D118 and this plan's rulings) and every factual claim in the branch against Go
>   best practice and industry standards, with sources, and to list what it could not verify.
> - At the handoff, show jacaudi the D72 go-standards diff: run
>   `rtk proxy git -C ~/src/github/go-tricorder diff main...feat/go-tricorder-phase3c -- docs/proposed`
>   before the merge.

**Run contract:** (verbatim from the design, §14, with `<x>` = `c`; agreed with jacaudi 2026-09-28)
- **Integration:** (a) merge locally into `main` when green, then remove the worktree.
- **Base branch:** `main`. Each slice forks from `main` after the previous slice has merged (D57).
- **Remote / forge:** none. `git remote get-url origin` prints "No such remote 'origin'", so there is no push and no PR.
- **Ownership:** github.com/jacaudi/tricorder (the intended path) is owned by the user; moot for option (a).
- **Direct push to base branch:** never.
- **Branch / worktree:** `feat/go-tricorder-phase3c` at `.worktrees/feat/go-tricorder-phase3c`.
- **Sanctioned test command:** `task ci`. The detector's first match is `task test`; `ci` is the full gate, as in Phase 2.
- **Sanctioned environment:** host toolchain (Go 1.27.1, task 3.53.1, git 2.50.1). There is no `.devcontainer/`.
- **New dependencies:** none in the root module. Test-only: `e2e/testdata/current/go.mod` gains `github.com/stretchr/testify v1.12.1` in slice 3c (§11.1).
- **Outside the worktree:** read-only churn copies of stormglass, fleet-cli and diyddns, made in the session scratchpad from the D58 commits. Never write to those repos, and never run their tasks. `~/.config/reference/` and `~/.claude/` are never written; D72 needs jacaudi's yes before any copy to `~/.config/reference/`.
- **Network:** allowed for `golangci-lint custom`, module downloads and `govulncheck`.
- **Boundaries:** 8 h wall clock per run; dispatch cap 6 × tasks + 6; 2 h without a task completing.
- **Between slices:** each run ends with its handoff (the Rulings list and the D72 go-standards diff). jacaudi starts the next slice's session.

## Global Constraints

These apply to every task. The per-task briefs repeat none of them, so read this section first.

- **Worktree.** `WT` is `~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c`.
  - Every relative path in this plan is relative to `$WT`.
  - When you create or edit a file with an editing tool, give it the absolute path under `$WT`.
  - Write only inside `$WT`. The one exception is the scratch directory
    `/tmp/go-tricorder-phase3c/`, for the edit script, the churn script, the churn
    copies and the fresh lint caches.
- **How every shell command is written.** Your shell does not start in `$WT`, and shell state
  (the directory, variables) does not survive between separate commands.
  - Every `Run:` block starts with the two lines `# raw output` and `cd <absolute $WT>`, then puts
    one command per line, each prefixed with `rtk proxy`. A command with a pipe is wrapped as
    `rtk proxy sh -c "…"`. Blocks never join commands with `;` or `&&`.
  - Copy each block exactly as written. Do not append `; echo …`, redirect the output to a file,
    or pipe it through `tail`.
  - Why: on this machine the RTK shell hook (rtk 0.50.0) rewrites **every line** of a command
    that starts with `go`, `git`, `grep`, `ls`, `wc`, `task` and similar into a compressed
    summary. For example, `go test` prints `Go test: 1 passed` instead of `ok  	<package>`. The
    hook leaves a line that starts with `rtk proxy` unchanged, and `rtk proxy` runs its command
    raw, so every `Expected:` in this plan is the raw output.
- **Reading `task ci`.** A `task ci` block has passed when your shell tool reports no failure
  for it and its output has no `task: Failed to run task` line. That is the whole check: the tool
  reports a non-zero exit status by itself, so the block needs nothing added to show it.
- **Expected output.**
  - `Expected:` quotes what the command prints.
  - Leading and trailing spaces on a line are not significant: `wc -l` pads its numbers.
  - "Contains" means the line appears somewhere in the output.
- **`go test` always runs with `-count=1`.** Go's test cache does not always see an analysistest
  fixture file that was added, so a cached run can report a stale result. Every `go test` in this plan carries the
  flag; keep it when you re-run a test yourself.
- **Pins.**
  - The root `go.mod` stays `go 1.26.0`. Its direct requires are exactly
    `golang.org/x/tools v0.50.0` and `github.com/golangci/plugin-module-register v0.1.2`;
    `pins_test.go` enforces this.
  - The slice adds one dependency, test-only, in one place: Task 4 adds
    `github.com/stretchr/testify v1.12.1` to `e2e/testdata/current/go.mod` (design §11.1). Add no
    other dependency anywhere. The cobra, pflag and testify packages under each
    `testdata/src/github.com/` are hand-written stubs, not dependencies.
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
  implementation (TDD). Task 1 is a refactor: its new package has a failing test first, and for
  the files it rewrites the proof is that every existing test passes unchanged. The `benchloop`
  switches in Tasks 3 and 4 are proven the same way, each after a fixture that pins it first. Task 9 is
  documentation only; its Test note says what proves it.
- **Golden files.**
  - `e2e/testdata/upstream/expected.txt` is only ever written by
    `go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update`.
    Never hand-edit it.
  - `e2e/testdata/current/expected.txt` is hand-maintained. Each task gives its full new content;
    replace the whole file with it.
- **Config.** No task in this slice changes `config/golangci.yml`. Never enable revive
  `string-format`, `gofumpt`, `gci`, `funcorder`, `decorder`, revive `bare-return` or revive
  `argument-limit` (argument-limit belongs to slice 3d).
- **Analyzer boundaries (design D65, D94, D96, D106, D110).** An analyzer imports only
  `golang.org/x/tools`, the standard library and
  `internal/{gover,scope,typeident,enumident,cobraident,flagident,varident,constident,objident,testident,panicident}`.
  It never imports another analyzer.
- **Test files only (Tasks 3–8).** The six new analyzers inspect only `_test.go` files: each
  ranges over `scope.TestFiles(pass)`, which Task 3 adds (design D113).
- **Go style.** The code in this plan already follows the Go 1.26 modern-Go guidelines and lints
  clean under `config/golangci.yml`. Type it exactly; change it only where a step tells you to.
- **Done.** Every task ends with `task ci` passing: `fmt:check`, `tidy:check`, `lint`, `vuln`,
  `test`, `floor:check` and `e2e`. Tasks 1–8 also run the self-lint once more on a fresh cache,
  and so does a fix round that changes Go code:
  `rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3c/lint-cache.XXXXXX) bin/custom-gcl run"`,
  which must print `0 issues.`. Each block that runs it starts with
  `rtk proxy mkdir -p /tmp/go-tricorder-phase3c`, so the cache directory can always be made.
- **Churn (design D58, §11.2).** The run contract's "session scratchpad" for this run is the
  fixed directory `/tmp/go-tricorder-phase3c/churn/`, because a builder has no access to
  the planning session's scratchpad path.
  - Churn is measured only with `/tmp/go-tricorder-phase3c/churn.sh`, whose content is
    below. Before each use, write the file with an editing tool (overwrite if present); it is the
    same file every time.
  - It takes the worktree and one or more rule names, and prints one line per corpus:
    `<corpus> total=<n> <rule>=<n> …`.
  - It lints `git archive` copies at pinned commits, so the corpus repos are only ever read.
  - Compare only the per-rule counts with the task's `Expected:`, never the totals.

```bash
#!/usr/bin/env bash
# churn.sh WT RULE [RULE...] prints, for each Phase 3 churn corpus (design D58),
# the total findings and the tricorder findings of each named rule, linting a
# read-only copy made with git archive at the pinned commit.
set -euo pipefail
wt=$1
shift
root=/tmp/go-tricorder-phase3c/churn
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
	line="$name total=$(jq '.Issues | length' "$out")"
	for rule in "$@"; do
		count=$(jq --arg p "$rule: " '[.Issues[] | select(.FromLinter == "tricorder" and (.Text | startswith($p)))] | length' "$out")
		line="$line $rule=$count"
	done
	echo "$line"
done
```

- **Starting or resuming a task.**
  - A fresh dispatch of a task starts with this check. Run:
    ```bash
    # raw output
    cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
    rtk proxy mkdir -p /tmp/go-tricorder-phase3c
    rtk proxy git status --porcelain
    ```
    Expected: no output. If `git status` prints anything, report BLOCKED with that output. Never
    discard or stash changes. The `mkdir` makes sure the scratch directory exists: without it the
    fresh-cache lint falls back to the default cache and still prints `0 issues.`.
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
    not the task's evidence gets a suppression. Append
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
    (design §9.2). This plan predicts no incidental line: the scratch build produced none.
  - If `task ci` fails after a task's changes, fix only within that task's files. If the failure
    is elsewhere, report BLOCKED with the failing command's output.
  - `git revert` of a task's commits undoes it. Never force-push; there is no remote.

## File structure

| File | Task | Responsibility |
|---|---|---|
| `internal/objident/{doc,objident,objident_test}.go`, `internal/objident/testdata/a/**` | 1 | The predeclared-identifier and package-function checks (design §7.0, D106), and their tests |
| `internal/enumident/enumident.go`, `internal/cobraident/cobraident.go`, `analyzers/libpanic/libpanic.go`, `analyzers/sprintfbytes/sprintfbytes.go`, `analyzers/chandir/chandir.go`, `analyzers/cobractx/cobractx.go`, `analyzers/cobraout/{writes,silence}.go`, `analyzers/secretfield/percentp.go` | 1 | The nine files that switch to `objident`, `constident.String` and `cobraident.FuncDecls` |
| `analyzers/sprintfbytes/testdata/go119/{a.go,a.go.golden,dot/dot.go}`, `internal/enumident/testdata/a/a.go`, `analyzers/chandir/testdata/a/a.go`, `analyzers/cobraout/testdata/src/silence/silence.go` | 1 | Fixtures that pin the behaviour the refactor keeps |
| `analyzers/cobraout/{writes,silence}.go`, `analyzers/cobrahelp/cobrahelp.go`, `analyzers/flagname/{flagname,doc}.go`, `analyzers/cobractx/{cobractx,doc}.go`, and their `testdata` | 2 | The cobra follow-ups (design D104, D105, D108, D109, D116) |
| `internal/scope/scope.go`, `internal/scope/scope_test.go`, `internal/scope/testdata/a/*`, `analyzers/benchloop/benchloop.go`, `analyzers/benchloop/testdata/go124/a.go` | 3 | `scope.TestFiles` (design D113) and its test; its one earlier copy removed, with a fixture that pins `benchloop` to test files first |
| `internal/testident/{doc,testident,testident_test}.go`, `internal/testident/testdata/a/*`, `analyzers/benchloop/benchloop.go`, `analyzers/benchloop/testdata/go124/a_test.go` | 4 | "This call is method M of package testing on a `testing.T`, `B`, `F` or `TB`", and `IsPtr` (design §7.0, D110, D114, D115), with their tests; a fixture pins `benchloop`'s type check before it switches |
| `internal/panicident/{doc,panicident,panicident_test}.go`, `internal/panicident/testdata/a/*`, `analyzers/libpanic/libpanic.go`, `analyzers/libpanic/testdata/a/a.go` | 8 | The recover walk, moved out of `libpanic` (design §7.0, D88), and the fixtures that pin it first |
| `analyzers/<rule>/**` | 3–8 | One analyzer per task |
| `tricorder.go` | 3–8 | One import and one `All()` line per analyzer |
| `e2e/testdata/current/<rule>_test.go`, `e2e/testdata/current/{x,y}_integration_test.go`, `e2e/testdata/current/expected.txt` | 3–8 | The `current/` fixtures and their golden |
| `e2e/testdata/current/go.mod`, `e2e/testdata/current/go.sum` | 4 | testify v1.12.1, test-only (design §11.1) |
| `e2e/testdata/upstream/expected.txt` | 7, 8 | Upstream golden (+1 line each, 218 → 219 → 220) |
| `RULES.md` | 2–9 | TR, GS, SR and UP rows (design §9); the header's decision range |
| `docs/proposed/go-standards.md`, `docs/roadmap.md`, `README.md`, `docs/designs/2026-09-27-go-tricorder-design.md` | 9 | Slice-3c text (design §10.10, §12) |

**Plan-level rulings.** These are recorded here so that no builder has to decide them. Each one
that reads the design's wording one particular way says so; the slice handoff lists them for jacaudi.
Every question about what a rule reports was decided by jacaudi before execution (design D104–D118);
none is left as a ruling.
- **Helpers land with their first consumer.** `internal/objident` is Task 1 (design D107).
  `scope.TestFiles` is built in Task 3, `internal/testident` in Task 4 and `internal/panicident`
  in Task 8, each with its own red and green step before the analyzer's. Each task is still one
  commit (D73).
- **Task 1 is the only `Kind: refactor` task, and the only one that replaces existing source
  files whole.** (`e2e/testdata/current/expected.txt` is replaced whole in Tasks 3–8, by the
  Global Constraints' golden rule: each replacement is the previous content plus that task's one
  line, kept sorted, as a registry entry is; Phase 1 D42(8). It is not a rewrite.) It replaces nine source files, so the blind A/B applies to those nine. Its first step
  adds fixtures that pass on the code as it is and still pass after it; they pin the two narrow
  spots design D106 keeps (`sprintfbytes` matches only the qualified `fmt.Sprintf(…)` form, and
  `enumident` does not look through `(iota)`), `cap` as a neutral channel use, and a generic
  constructor. Every other task edits an existing file with targeted insert and replace steps
  (Tasks 2, 3, 4 and 8), as slice 3b's plan did; none of them is a rewrite, and none carries a
  `Kind:` mark.
- **Two guards go in Task 1 because they cannot be false.** `chandir`'s argument-count check is
  implied once the callee is the builtin `close`, `len` or `cap`, and `cobraout`'s `fn.Origin()`
  repeats what `typeutil.Callee` already returns for a generic function. No finding changes; the
  generic-constructor fixture stays.
- **Test layout** follows design D91. `testifymix`, `assertreuse` and `fatalloop` use GOPATH
  `testdata/src/...` with hand-written testify stubs; each analyzer's testdata carries its own
  copy, as analysistest needs. `objident`, `testident`, `panicident`, `integtag`, `testrelpath`
  and `testpanic` need only the standard library and use a module-layout `testdata/a/go.mod`.
  Helper tests sit in the package they test, with a probe analyzer as `varident` has; analyzer
  tests are external `<rule>_test` packages.
- **Red-step text.** An in-package helper test fails to compile with `undefined: <Func>`. An
  external analyzer test fails with `no non-test Go files`. Both are the same reason: the code
  under test does not exist yet. Task 2's red step is a set of `unexpected diagnostic` and
  `no diagnostic was reported` lines, because the analyzers exist and the fixtures are new.
- **`objident.Predeclared` returns false for a name that is not predeclared.** Without that
  guard a failed universe lookup (nil) would equal a missing `Uses` entry (nil). Design §7.0
  implies it ("denotes the predeclared identifier `name`"); a test pins it.
- **Design D104's `Stat` exemption is matched as `Fd` already was:** by the method name on a
  stream selector that is the receiver of a call, through parentheses. An uncalled method value
  (`_ = os.Stdout.Stat`) is still reported; a fixture pins it.
- **Design D105's "is an argument of any call"** is the variable itself, with or without
  parentheses, as D116 confirms. Fixtures pin both sides: `parent.AddCommand(root)` makes the
  root unresolvable, and the indirect shapes D116 names stay reported.
- **`scope.IsTestFile` becomes unexported in Task 3.** Once `benchloop` ranges over
  `scope.TestFiles` it has no caller outside `internal/scope`. Task 3 pins `benchloop` with a
  fixture first, then makes both edits.
- **`integtag.constrained` takes only the file;** `requiresTag` keeps design §7.1's `tag`
  parameter.
- **Design D109's "first word"** is `strings.Fields(s)[0]`: the text up to the first white-space
  character after the trim.
- **`testrelpath` calls `typeutil.Callee` once as well as `objident.PkgFunc`.** `PkgFunc` gives
  the function's name; the rule also needs its parameter count (to ignore a call whose arguments
  are one multi-value call) and the analyzed program's `os` package (for the flag constants).
  That is not a package guard.
- **`fatalloop` has one fixture file that is not gofmt-formatted,**
  `testdata/src/a/unformatted_test.go`: gofmt removes the parentheses around an `if` condition,
  and design §7.5 says the condition is judged "with parentheses removed". `task fmt:check` skips
  `testdata`. Type it exactly.
- **`integtag` has a second analysistest run with the `integration` tag** (design §7.1, D112):
  the test sets `GOFLAGS=-tags=integration` with `t.Setenv` and loads `testdata/tagged`, and it
  fails if the tag was not applied.
- **Each `current/` fixture fires only its own rule.** The two integration files hold only a
  package clause; `x_integration_test.go` is line 1 of `integtag`'s golden.
- **Task 4 edits `e2e/testdata/current/go.mod` with two targeted replacements and lets
  `go mod tidy` write `go.sum`.** The fixture file is created first, because `tidy` drops a
  requirement nothing imports.
- **TR Source cells** follow design §9.5's form. The six new rows cite the go-standards §8
  bullets that Task 9 writes, as slice 3b's rows cited §6 before its closing task.
- **The RULES.md header and the roadmap's status line say `D57–D118`** after Task 9, the design's
  current decision range. Design §9.5's "closing tasks touch no RULES.md row" still holds: the
  header is not a row.
- **Fix rounds add commits.** Design D73's "one commit per task" is the task's own commit; a fix
  round after a critic's review adds a signed commit on top, so the review loop can diff the fix
  (SDD). Never amend or squash.
- **Churn numbers in commit bodies** are the task's `Expected:` values. If the measured values
  differ, report them; the controller rules on it, and the commit body then carries the measured
  numbers. Measured against the design's estimates: `fatalloop` 18 / 34 / 32 (17 / 29 / 33),
  `testpanic` 4 / 0 / 8 (4 / 0 / 8), `testrelpath` 1 / 0 / 0 ("low, unmeasured"), `integtag`
  0 / 0 / 0 (≤ 2 / 0 / 0). None of the three corpora imports testify, so `testifymix`'s and
  `assertreuse`'s zeros come from their absence.
- **Verified before writing.** Every file in this plan was built in a scratch copy of `main` at
  `5b9893d`, one signed commit per task; the branch base, `c081635`, differs from it only in the
  design document. With all nine tasks applied, `task ci` passed there, the upstream golden had
  220 lines, and this plan's churn numbers were measured. The plan text was generated from those
  commits, and its step objects were replayed on a second clean clone: after every task the
  replayed tree was identical to the scratch copy's commit for that task. Plan gate 1 also
  replayed the first revision from its rendered text alone, with the same result.

## Plan gate 1 dispositions

Plan gate 1 was two `sr-eng-review` reviews of the plan's first revision. The correctness review
applied the plan from its rendered text to a clean clone: all nine trees were identical to the
author's, every `Expected:` matched, every insert and replace anchor was unique, and about 190
mutants left three trivial survivors. The principles review (jacaudi's instruction: KISS, DRY, SOLID,
YAGNI and Patchbay, with the ponytail skill loaded) read the built tree and re-ran the unit tests
and the lint on a simplified copy. Their findings, and what this revision did:

| Finding | Disposition |
|---|---|
| Correctness B1: Tasks 2 and 8 replaced existing files whole with no `Kind:` mark | Those replacements are targeted replace and insert steps now, as in slice 3b. Only Task 1, the refactor, replaces source files whole and carries `Kind: refactor` |
| Principles B1: the "test files only" selection was copied into five new analyzers and `benchloop` | jacaudi decided: design D113. Task 3 adds `scope.TestFiles`; the six test rules and `benchloop` call it |
| Principles S1: `testident.IsT` had one caller and a twin in `benchloop` | jacaudi decided: design D114. `testident.IsPtr` serves `assertreuse` and `benchloop` (Task 4) |
| Principles S2: the embedded-struct walk had no instance in 264 corpus test files | jacaudi decided: design D115. `testident.Method` uses the static receiver type; two wrapper-struct negatives in `testident`'s fixture pin the gap |
| Correctness S1: `cobraout` still reports a root that reaches a callee inside a literal, through an alias or in a slice | jacaudi decided: design D116. A documented false positive with a nolint text (§6.4); Task 2's fixtures pin each shape and `parent.AddCommand(root)` |
| Correctness S2: `fatalloop` exempts `else if err != nil`, which §7.5's two bullets read differently | jacaudi decided: design D117 (exempt). One fixture added |
| Correctness S3: with the scratch directory missing, the fresh-cache lint fell back to the default cache and still printed `0 issues.` | The task start check and the done criteria run `mkdir -p` on the scratch directory first |
| Correctness S4 and principles minors: a second copy of the "type is `error`" check | jacaudi decided: design D118 (leave two; extract on the third) |
| Principles minors, behaviour-identical | Applied: `strings.Fields` for `cobrahelp`'s first word; `cobraout`'s one-use `inspects` and `testrelpath`'s `writeFlags` inlined; `panicident`'s two identical switch arms merged; `chandir`'s argument-count guard and `cobraout`'s `.Origin()` removed (both could not be false); `testrelpath` resolves the callee once |
| Correctness minors | `TestIntegtagWithTag` fails without its tag; `(os.Stdout.Stat)()` has a fixture; the Global Constraints say `scope.TestFiles` and word the test-cache rule correctly; the done criteria and the start check carry `Run:` labels. The rest are parked below |

## Plan gate 2 dispositions

Plan gate 2 was the same two reviews on the revised plan. Neither found a Blocking issue. The
correctness review replayed the rendered text again (nine identical trees, every `Expected:`
matched, 57 replace anchors unique) and killed 107 of 119 mutants; the principles review
confirmed the three round-1 findings resolved in the code. Their findings, and what this
revision did:

| Finding | Disposition |
|---|---|
| Correctness S1: after D115, a `Chdir` called through a struct that embeds `*testing.T` no longer exempts its function in `testrelpath` | jacaudi decided: reported and documented (design D115 and §7.3, with the nolint text). Task 5 has the fixture |
| Correctness S2: `current/expected.txt` is replaced whole in Tasks 3–8 without a `Kind:` mark | Ruling, above: each replacement only adds that task's line to a sorted list (Phase 1 D42(8)), as in slices 3a and 3b. The round-1 row now says "source files" |
| Principles S1: 19 fixture lines left from the removed walk killed no mutant | Deleted. `testident`'s fixture keeps two wrapper-struct negatives |
| Correctness M1–M3: three unpinned behaviours (the uncalled `Stat` method value; `benchloop`'s type check on the negative side; a value `testing.T` receiver) | One fixture each; each mutant now fails |
| Correctness M5: a resumed task skipped the start check's `mkdir` | Every block that runs the fresh-cache lint starts with `mkdir -p` on the scratch directory |
| Principles minors | `scope.IsTestFile` is unexported; `testident`'s one-use `receiver` and `integtag.constrained`'s one-value parameter are gone; the `useValue(*root)` fixture, a shape D116 does not name, is deleted; the roadmap text names `scope.TestFiles` and D116 |
| Correctness M4, M6 and principles minor 5 | M6 fixed (the start check has its `Run:` label). M4 and the hand-synced decision range are parked below |

After these fixes the scratch copy was rebuilt as nine signed commits and the plan replayed on a
clean clone again, with an identical tree after every task. No third gate was run: neither
round-2 review found a Blocking issue.

---

### Task 1: `internal/objident` and the shared-check refactor (design §7.0, D106)
Kind: refactor

**Files:**
- Create: `internal/objident/doc.go`, `internal/objident/objident.go`, `internal/objident/objident_test.go`, `internal/objident/testdata/a/go.mod`, `internal/objident/testdata/a/a.go`, `internal/objident/testdata/a/other/other.go`, `internal/objident/testdata/a/dot/dot.go`, `analyzers/sprintfbytes/testdata/go119/dot/dot.go`
- Modify: `internal/enumident/enumident.go`, `analyzers/libpanic/libpanic.go`, `analyzers/sprintfbytes/sprintfbytes.go`, `analyzers/chandir/chandir.go`, `analyzers/cobraout/writes.go`, `analyzers/cobraout/silence.go`, `internal/cobraident/cobraident.go`, `analyzers/cobractx/cobractx.go`, `analyzers/secretfield/percentp.go`
- Modify (fixtures; lines are only added): `analyzers/sprintfbytes/testdata/go119/a.go`, `analyzers/sprintfbytes/testdata/go119/a.go.golden`, `internal/enumident/testdata/a/a.go`, `analyzers/chandir/testdata/a/a.go`, `analyzers/cobraout/testdata/src/silence/silence.go`

**Interfaces:**
- Consumes: `constident.String` (slice 3b), `typeutil.Callee` (x/tools).
- Produces:
  - in package `github.com/jacaudi/tricorder/internal/objident` (Tasks 5, 6 and 8 use it):
    - `objident.Predeclared(info *types.Info, e ast.Expr, name string) bool`: `e` is an identifier
      that denotes the predeclared identifier `name`. It does not look through parentheses.
    - `objident.Builtin(info *types.Info, call *ast.CallExpr, name string) bool`: `call` invokes
      the predeclared function `name`, through parentheses around the callee.
    - `objident.PkgFunc(info *types.Info, call *ast.CallExpr, path string) string`: the name of
      the package-level function of package `path` that `call` invokes, or `""`.
  - `cobraident.FuncDecls(pass *analysis.Pass, files []*ast.File) map[*types.Func]*ast.FuncDecl`:
    `Handlers`' existing lookup, exported.
  - No analyzer's name, message or finding changes.

**Test note:** this is a refactor. `objident` gets its own failing test first. The nine switched
files are proven by the tests that exist today, which pass unchanged, and by the fixtures Step 1
adds **before** any code changes: they pass on the code as it is and still pass after it.

- [ ] **Step 1: Pin the behaviour the refactor must keep.** Each fixture below passes on the code as it is today.

1. At the end of `analyzers/sprintfbytes/testdata/go119/a.go`, replace the last three lines

```
	plain := []byte(name)
	return buf, raw, plain, named
}
```

   with

```
	plain := []byte(name)
	return buf, raw, plain, named
}

// Only the qualified call form fmt.Sprintf(...) is matched (design D106): a
// parenthesised callee is not reported.
func parenthesised(n int) []byte {
	return []byte((fmt.Sprintf)("n=%d", n))
}
```

2. Make the same edit at the end of `analyzers/sprintfbytes/testdata/go119/a.go.golden`
   (the two files stay identical, because the rule offers no fix). Replace

```
	plain := []byte(name)
	return buf, raw, plain, named
}
```

   with

```
	plain := []byte(name)
	return buf, raw, plain, named
}

// Only the qualified call form fmt.Sprintf(...) is matched (design D106): a
// parenthesised callee is not reported.
func parenthesised(n int) []byte {
	return []byte((fmt.Sprintf)("n=%d", n))
}
```

3. Create `analyzers/sprintfbytes/testdata/go119/dot/dot.go`:

```go
// Package dot calls fmt.Sprintf through a dot import, which the rule does
// not match (design D106).
package dot

import . "fmt"

func dotImported(n int) []byte {
	return []byte(Sprintf("n=%d", n))
}
```

   Steps 1 to 3 pin `sprintfbytes`'s narrow spot: only the qualified `fmt.Sprintf(…)` form is
   matched, so neither a parenthesised callee nor a dot import is reported (design D106).

4. At the end of `internal/enumident/testdata/a/a.go`, replace the last line

```
var VarA, VarB Status = 0, 1
```

   with

```
var VarA, VarB Status = 0, 1

// EnumType does not look through parentheses around iota (design D106).
type Wrapped int

const (
	WrappedA Wrapped = (iota)
	WrappedB
)

type WrappedOffset int

const (
	WrappedOffsetA WrappedOffset = (iota) + 1
	WrappedOffsetB
)
```

   Neither type carries a `// want`: `EnumType` does not look through `(iota)` (design D106).

5. In `analyzers/chandir/testdata/a/a.go`, replace the line

```
func lenOnly(c chan int) int { return len(c) }
```

   with

```
func lenOnly(c chan int) int { return len(c) }

func sendAndCap(c chan int) int { // want `channel parameter c is only sent on; declare it chan<- int`
	c <- 1
	return cap(c)
}
```

   `cap(c)` is a neutral use, as `len(c)` is, so the parameter is still "only sent on".

6. In `analyzers/cobraout/testdata/src/silence/silence.go`, make two edits:

   - replace the line

```
type wrapper struct {
```

   with

```
type gen[T any] struct{}

func (gen[T]) rootCmd() *cobra.Command { return &cobra.Command{Use: "generic"} }

type wrapper struct {
```

   - in `func reported`, replace the line

```
	_ = a.rootCmd().Execute()          // want `root command runs without SilenceUsage`
```

   with

```
	_ = a.rootCmd().Execute()          // want `root command runs without SilenceUsage`
	_ = gen[int]{}.rootCmd().Execute() // want `root command runs without SilenceUsage`
```

   A constructor that is a method of a generic type is found too.

- [ ] **Step 2: Run them on the unchanged code**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./analyzers/sprintfbytes/ ./internal/enumident/ ./analyzers/chandir/ ./analyzers/cobraout/
```
Expected: four lines, each starting with `ok  	github.com/jacaudi/tricorder/`, for `analyzers/sprintfbytes`,
`internal/enumident`, `analyzers/chandir` and `analyzers/cobraout`. They pass before the
refactor; Step 8 shows they still pass after it.

- [ ] **Step 3: Write `objident`'s failing test.**

Create `internal/objident/objident_test.go`:

```go
package objident

import (
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportObjects reports, at every call, which builtin or package-level
// function Builtin and PkgFunc find for it, and at every constant's value,
// whether Predeclared finds iota. analysistest checks all three.
var reportObjects = &analysis.Analyzer{
	Name: "reportobjects",
	Doc:  "reports what objident finds for each call and each constant value",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.CallExpr:
					pass.Reportf(n.Pos(), "%s", callee(pass.TypesInfo, n))
				case *ast.GenDecl:
					if n.Tok == token.CONST {
						reportIota(pass, n)
					}
				}
				return true
			})
		}
		return nil, nil
	},
}

// callee names what Builtin and PkgFunc find for call.
func callee(info *types.Info, call *ast.CallExpr) string {
	for _, name := range []string{"panic", "recover", "append"} {
		if Builtin(info, call, name) {
			return "builtin " + name
		}
	}
	for _, path := range []string{"fmt", "a/other"} {
		if name := PkgFunc(info, call, path); name != "" {
			return path + " " + name
		}
	}
	return "neither"
}

// reportIota reports, at each value in the constant declaration gd, whether
// Predeclared finds iota.
func reportIota(pass *analysis.Pass, gd *ast.GenDecl) {
	for _, spec := range gd.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		for _, value := range vs.Values {
			if Predeclared(pass.TypesInfo, value, "iota") {
				pass.Reportf(value.Pos(), "iota")
			} else {
				pass.Reportf(value.Pos(), "not iota")
			}
		}
	}
}

func TestObjects(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportObjects, "./...")
}

func TestUnknownName(t *testing.T) {
	info := &types.Info{Uses: map[*ast.Ident]types.Object{}}
	id := ast.NewIdent("nosuch")
	if Predeclared(info, id, "nosuch") {
		t.Error(`Predeclared(info, nosuch, "nosuch") = true, want false: nosuch is not predeclared`)
	}
	if Builtin(info, &ast.CallExpr{Fun: id}, "nosuch") {
		t.Error(`Builtin(info, nosuch(), "nosuch") = true, want false: nosuch is not predeclared`)
	}
}
```

Create `internal/objident/testdata/a/go.mod`:

```
module a

go 1.26
```

Create `internal/objident/testdata/a/a.go`:

```go
package a

import (
	"errors"
	"fmt"

	"a/other"
)

type local struct{}

func (local) Sprintf(string) string { return "" }

// Sprintf has the name of fmt's function, in this package.
func Sprintf(string) string { return "" }

func packageFunctions(err error, s fmt.Stringer) {
	_ = fmt.Sprintf("x")       // want `^fmt Sprintf$`
	_ = (fmt.Sprintf)("x")     // want `^fmt Sprintf$`
	_ = other.Sprintf("x")     // want `^a/other Sprintf$`
	_ = other.Generic[int](1)  // want `^a/other Generic$`
	_ = other.Generic("x")     // want `^a/other Generic$`
	_ = Sprintf("x")           // want `^neither$`
	_ = local{}.Sprintf("x")   // want `^neither$`
	_ = other.T{}.Sprintf("x") // want `^neither$`
	_ = s.String()             // want `^neither$`
	_ = err.Error()            // want `^neither$`
	_ = errors.New("x")        // want `^neither$`
	held := fmt.Sprintf
	_ = held("x")       // want `^neither$`
	_ = string(rune(1)) // want `^neither$` `^neither$`
}

func builtins(list []int) []int {
	list = append(list, 1)       // want `^builtin append$`
	list = (append)(list, 2)     // want `^builtin append$`
	_ = len(list)                // want `^neither$`
	defer func() { recover() }() // want `^neither$` `^builtin recover$`
	if len(list) > 3 {           // want `^neither$`
		(panic)("too long") // want `^builtin panic$`
	}
	panic("unreachable") // want `^builtin panic$`
}

func shadowed() {
	panic := func(string) {}
	panic("not the builtin") // want `^neither$`
	recover := func() any { return nil }
	_ = recover() // want `^neither$`
}

const (
	first  = iota     // want `^iota$`
	second = (iota)   // want `^not iota$`
	third  = iota + 1 // want `^not iota$`
	fourth = 4        // want `^not iota$`
)

func shadowedIota() int {
	const iota = 7     // want `^not iota$`
	const local = iota // want `^not iota$`
	return local + first + second + third + fourth
}
```

Create `internal/objident/testdata/a/other/other.go`:

```go
// Package other declares functions whose names match fmt's.
package other

// T has a method named like a package-level function.
type T struct{}

// Sprintf is a method, so it is never a package-level function.
func (T) Sprintf(string) string { return "" }

// Sprintf has the name of fmt's function.
func Sprintf(string) string { return "" }

// Generic is called with an explicit type argument.
func Generic[V any](v V) V { return v }
```

Create `internal/objident/testdata/a/dot/dot.go`:

```go
// Package dot calls a fmt function through a dot import.
package dot

import . "fmt"

func dotImport() {
	_ = Sprint("x") // want `^fmt Sprint$`
}
```

The probe analyzer reports what `Builtin` and `PkgFunc` find at every call, and what
`Predeclared` finds at every constant value, so each line's `// want` is the helper's answer.
A line with two calls carries two patterns.

- [ ] **Step 4: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./internal/objident/
```
Expected: a failure whose output contains `undefined: Builtin` and `FAIL`.

- [ ] **Step 5: Implement `objident`.**

Create `internal/objident/doc.go`:

```go
// Package objident identifies the object an expression or a call denotes,
// for the analyzers that match predeclared identifiers and package-level
// functions.
package objident
```

Create `internal/objident/objident.go`:

```go
package objident

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/types/typeutil"
)

// Predeclared reports whether e is an identifier that denotes the
// predeclared identifier name, such as iota. An identifier that a
// declaration shadows is not one. Predeclared does not look through
// parentheses.
func Predeclared(info *types.Info, e ast.Expr, name string) bool {
	id, ok := e.(*ast.Ident)
	if !ok {
		return false
	}
	obj := types.Universe.Lookup(name)
	return obj != nil && info.Uses[id] == obj
}

// Builtin reports whether call invokes the predeclared function name, such
// as panic, looking through parentheses around the callee.
func Builtin(info *types.Info, call *ast.CallExpr, name string) bool {
	return Predeclared(info, ast.Unparen(call.Fun), name)
}

// PkgFunc returns the name of the function call invokes when that is a
// package-level function of the package whose import path is path. It
// returns "" for anything else: a method, a builtin, a conversion, a
// function held in a variable, or a function of another package.
func PkgFunc(info *types.Info, call *ast.CallExpr, path string) string {
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != path || fn.Signature().Recv() != nil {
		return ""
	}
	return fn.Name()
}
```

- [ ] **Step 6: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./internal/objident/
```
Expected: `ok  	github.com/jacaudi/tricorder/internal/objident`.

- [ ] **Step 7: Switch the nine consumers.** Replace each file whole. Each replacement removes a private copy of a check and calls `objident` (or `constident`, or `cobraident.FuncDecls`) instead; nothing else in the file changes.

1. `isIota` becomes `objident.Predeclared`. Replace the whole of `internal/enumident/enumident.go` with:

```go
package enumident

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/objident"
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
	if objident.Predeclared(pass.TypesInfo, e, "iota") {
		return true
	}
	bin, ok := e.(*ast.BinaryExpr)
	if !ok || bin.Op != token.ADD || !objident.Predeclared(pass.TypesInfo, bin.X, "iota") {
		return false
	}
	lit, ok := bin.Y.(*ast.BasicLit)
	return ok && lit.Kind == token.INT
}
```

2. `isBuiltin` becomes `objident.Builtin`. Replace the whole of `analyzers/libpanic/libpanic.go` with:

```go
package libpanic

import (
	"go/ast"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/objident"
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
			if ok && objident.Builtin(pass.TypesInfo, call, "panic") && !exempt(pass, stack) {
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
		if call, ok := n.(*ast.CallExpr); ok && objident.Builtin(pass.TypesInfo, call, name) {
			found = true
		}
		return !found
	})
	return found
}
```

3. `isBuiltin` becomes `objident.Builtin`, and the `fmt` guard `objident.PkgFunc`; the qualified-form
   check stays. Replace the whole of `analyzers/sprintfbytes/sprintfbytes.go` with:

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
	"github.com/jacaudi/tricorder/internal/objident"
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
			if objident.Builtin(pass.TypesInfo, call, "append") {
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
	// Only the qualified form fmt.Sprintf(...) is matched, not a dot import
	// or a parenthesised callee (design D106).
	if _, ok := call.Fun.(*ast.SelectorExpr); !ok {
		return "", false
	}
	name := "fmt." + objident.PkgFunc(pass.TypesInfo, call, "fmt")
	if appendFor(name) == "" {
		return "", false
	}
	return name, true
}

func text(fset *token.FileSet, n ast.Node) string {
	var buf bytes.Buffer
	if err := printer.Fprint(&buf, fset, n); err != nil {
		return "expr"
	}
	return buf.String()
}
```

4. The `close`, `len` and `cap` checks become `objident.Builtin`. The argument-count guard
   around them goes: it cannot be false once the callee is one of those builtins. Replace the
   whole of `analyzers/chandir/chandir.go` with:

```go
package chandir

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/objident"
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
		switch {
		case objident.Builtin(pass.TypesInfo, parent, "close"):
			u.sends++
			return
		case objident.Builtin(pass.TypesInfo, parent, "len"), objident.Builtin(pass.TypesInfo, parent, "cap"):
			return
		}
	}
	u.other++
}
```

5. `printCall` uses `objident.Builtin` and `objident.PkgFunc`. Replace the whole of
   `analyzers/cobraout/writes.go` with:

```go
package cobraout

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/cobraident"
	"github.com/jacaudi/tricorder/internal/objident"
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
	switch {
	case objident.Builtin(pass.TypesInfo, call, "print"):
		return "print"
	case objident.Builtin(pass.TypesInfo, call, "println"):
		return "println"
	}
	switch name := objident.PkgFunc(pass.TypesInfo, call, "fmt"); name {
	case "Print", "Printf", "Println":
		return "fmt." + name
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

6. `funcDecls` is exported as `FuncDecls`. Replace the whole of `internal/cobraident/cobraident.go`
   with:

```go
package cobraident

import (
	"go/ast"
	"go/types"
	"slices"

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
// other packages are skipped, and so is any other value: a variable, a call
// result, or an explicitly instantiated generic function (RunE: h[T]).
//
// A handler nested inside another handler's body is not returned on its own:
// walking the outer body, function literals included, already covers it, so
// a caller that walks every returned body sees each statement once.
func Handlers(pass *analysis.Pass, files []*ast.File) []*ast.BlockStmt {
	decls := FuncDecls(pass, files)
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

// FuncDecls maps each function and method declared with a body in files to
// its declaration. A generic function is keyed by its origin.
func FuncDecls(pass *analysis.Pass, files []*ast.File) map[*types.Func]*ast.FuncDecl {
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

7. `declOf` is gone: `checkSilence` builds the `cobraident.FuncDecls` map once per pass and hands it
   down. The lookup needs no `Origin()`: `typeutil.Callee` already returns the generic function,
   which Step 1's generic constructor proves. Replace the whole of `analyzers/cobraout/silence.go`
   with:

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
	decls := cobraident.FuncDecls(pass, files)
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				if n.Body != nil {
					checkFunc(pass, decls, n.Body)
				}
				return false
			case *ast.FuncLit:
				checkFunc(pass, decls, n.Body)
				return false
			}
			return true
		})
	}
}

// checkFunc checks the Execute calls whose innermost enclosing function has
// the body caller (design D99). A function literal inside it is checked as
// its own caller.
func checkFunc(pass *analysis.Pass, decls map[*types.Func]*ast.FuncDecl, caller *ast.BlockStmt) {
	ast.Inspect(caller, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			checkFunc(pass, decls, n.Body)
			return false
		case *ast.CallExpr:
			checkExecute(pass, decls, caller, n)
		}
		return true
	})
}

func checkExecute(pass *analysis.Pass, decls map[*types.Func]*ast.FuncDecl, caller *ast.BlockStmt, call *ast.CallExpr) {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || !isExecute(sel.Sel.Name) || !cobraident.IsCommand(pass.TypesInfo.TypeOf(sel.X)) {
		return
	}
	lits, builder := resolve(pass, decls, caller, sel.X)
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
// decls, or a variable whose only assignment in caller is a command literal
// or such a call. Anything else (a parameter, a field, a constructor from
// another package) resolves to no literals.
func resolve(pass *analysis.Pass, decls map[*types.Func]*ast.FuncDecl, caller *ast.BlockStmt, root ast.Expr) (lits []*ast.CompositeLit, builder *ast.BlockStmt) {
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
	// fn is declared elsewhere, or has no body, when decls does not hold it.
	fd := decls[fn]
	if fd == nil {
		return nil, nil
	}
	return returnedLits(pass, fd.Body), fd.Body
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

8. `rootContext` uses `objident.PkgFunc`. Replace the whole of `analyzers/cobractx/cobractx.go` with:

```go
package cobractx

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/cobraident"
	"github.com/jacaudi/tricorder/internal/objident"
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
	switch name := objident.PkgFunc(pass.TypesInfo, call, "context"); name {
	case "Background", "TODO":
		return name
	default:
		return ""
	}
}
```

9. The `fmt` guard becomes `objident.PkgFunc`, and the format is read with `constident.String`.
   Replace the whole of `analyzers/secretfield/percentp.go` with:

```go
package secretfield

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/constident"
	"github.com/jacaudi/tricorder/internal/objident"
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
	fi := formatIndex(objident.PkgFunc(pass.TypesInfo, call, "fmt"))
	if fi < 0 || fi >= len(call.Args) || call.Ellipsis.IsValid() {
		return
	}
	format, ok := constident.String(pass.TypesInfo, call.Args[fi])
	if !ok {
		return
	}
	verbs, ok := parseVerbs(format)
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

- [ ] **Step 8: Run every analyzer and helper test**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./analyzers/... ./internal/...
```
Expected: every line starts with `ok  ` or `?   `, and none with `FAIL`. No fixture changed in
Step 7, so the tests that passed before this task, and Step 1's fixtures, pass unchanged.

- [ ] **Step 9: Run the gate and check the golden**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.
Run the block exactly as written (Global Constraints, "Reading `task ci`").

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy mkdir -p /tmp/go-tricorder-phase3c
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3c/lint-cache.XXXXXX) bin/custom-gcl run"
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected: `0 issues.` (the self-lint again on a fresh cache: `task lint` reuses a cache keyed on
package sources, so only a fresh one proves the new code runs on every package), then
`218 e2e/testdata/upstream/expected.txt`. The refactor changes no finding, so the golden is unchanged.

- [ ] **Step 10: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy bash /tmp/go-tricorder-phase3c/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c enumstringer enumtext libpanic sprintfbytes chandir cobraout cobractx secretfield
```
Expected: three lines, whose per-rule counts are those of `main` before this task:
- `stormglass … enumstringer=1 enumtext=0 libpanic=0 sprintfbytes=0 chandir=0 cobraout=0 cobractx=0 secretfield=0`
- `fleet-cli … enumstringer=2 enumtext=3 libpanic=1 sprintfbytes=0 chandir=0 cobraout=0 cobractx=0 secretfield=0`
- `diyddns … enumstringer=5 enumtext=4 libpanic=3 sprintfbytes=0 chandir=0 cobraout=0 cobractx=1 secretfield=2`

- [ ] **Step 11: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy git add internal/objident internal/enumident internal/cobraident analyzers/libpanic analyzers/sprintfbytes analyzers/chandir analyzers/cobraout analyzers/cobractx analyzers/secretfield
rtk proxy git commit -m "refactor(objident): single-source the predeclared and package-function checks" -m "Phase 3 design D106, §7.0: internal/objident holds Predeclared, Builtin and PkgFunc, which replace enumident.isIota, the isBuiltin copies in libpanic and sprintfbytes, the builtin checks in chandir and cobraout, and the fmt and context package guards in cobraout, sprintfbytes, secretfield and cobractx. cobraident exports FuncDecls, which replaces cobraout.declOf, and secretfield's %p check reads its format with constident.String. No finding changes: every existing test passes unchanged, and new fixtures pin the two narrow spots that are kept (sprintfbytes matches only the qualified fmt.Sprintf form; enumident does not look through a parenthesised iota). Churn unchanged: enumstringer 1, 2, 5; enumtext 0, 3, 4; libpanic 0, 1, 3; cobractx 0, 0, 1; secretfield 0, 0, 2; sprintfbytes, chandir and cobraout 0." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `refactor(objident): single-source the predeclared and package-function checks`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 2: Cobra follow-ups: `cobraout`, `cobrahelp`, `flagname`, `cobractx` (design D104, D105, D108, D109, D116)

**Files:**
- Modify: `analyzers/cobraout/writes.go`, `analyzers/cobraout/silence.go`, `analyzers/cobrahelp/cobrahelp.go`, `analyzers/flagname/flagname.go`, `analyzers/flagname/doc.go`, `analyzers/cobractx/cobractx.go`, `analyzers/cobractx/doc.go`, `RULES.md`
- Modify (fixtures): `analyzers/cobraout/testdata/src/github.com/spf13/cobra/cobra.go`, `analyzers/cobraout/testdata/src/writes/writes.go`, `analyzers/cobraout/testdata/src/silence/silence.go`, `analyzers/cobrahelp/testdata/src/a/a.go`, `analyzers/flagname/testdata/src/a/a.go`, `analyzers/cobractx/testdata/src/a/a.go`

**Interfaces:**
- Consumes: `varident.SoleValue`, `constident.String`, `cobraident.FuncDecls` and `objident`
  (Task 1).
- Produces: no new name. Four analyzers change what they report or say:
  - `cobraout` no longer reports an `os.Stdout`/`os.Stderr` selector that is the receiver of a
    `.Stat()` call (design D104), and no longer reports an `Execute` call whose root variable, or
    whose constructor's returned variable, is itself an argument of a call (design D105, D116).
  - `cobrahelp` judges `Short` after trimming its surrounding white space, and does not call a
    first word with an upper-case letter in it (`gRPC`) lower-case (design D109). Its
    runnable-command message is reworded (design D108).
  - `flagname` and `cobractx` reword one message each (design D108). No finding changes.

Every edit in this task is a replacement of the quoted lines by the lines that follow them. Each
quoted text occurs exactly once in its file when its step runs; apply the steps in order.

- [ ] **Step 1: Write the failing fixtures.**

1. The cobra stub `analyzers/cobraout/testdata/src/github.com/spf13/cobra/cobra.go` gains `AddCommand`. Replace

```

func (c *Command) Execute() error { return nil }
```

   with

```

func (c *Command) AddCommand(cmds ...*Command) {}

func (c *Command) Execute() error { return nil }
```

2. In `analyzers/cobraout/testdata/src/writes/writes.go`, `func handler` gains the `Stat()` cases. Replace

```
	}
	var p printer
```

   with

```
	}
	if fi, err := os.Stdout.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 {
		return nil
	}
	if _, err := (os.Stderr).Stat(); err != nil {
		return err
	}
	if _, err := (os.Stdout.Stat)(); err != nil {
		return err
	}
	_ = os.Stdout.Name() // want `command handler writes to os.Stdout;`
	_ = os.Stdout.Stat   // want `command handler writes to os.Stdout;`
	var p printer
```

   A `Stat()` receiver is exempt, as a `Fd()` receiver is, with or without parentheses around the
   stream or the callee (design D104). `Name()` is still reported, and so is the method value
   `os.Stdout.Stat` when it is not called.

3. At the end of `analyzers/cobraout/testdata/src/silence/silence.go`, replace the last function

```
func setInLiteral() {
	root := loud()
	func() { root.SilenceUsage = true }()
	_ = root.Execute() // want `root command runs without SilenceUsage`
}
```

   with

```
func setInLiteral() {
	root := loud()
	func() { root.SilenceUsage = true }()
	_ = root.Execute() // want `root command runs without SilenceUsage`
}

func configure(cmd *cobra.Command) { cmd.SilenceUsage = true }

func configureWith(ctx context.Context, cmd *cobra.Command) { cmd.SilenceUsage = true }

func builtAndPassed() *cobra.Command {
	cmd := &cobra.Command{Use: "built"}
	configure(cmd)
	return cmd
}

func builtWithChild() *cobra.Command {
	cmd := &cobra.Command{Use: "parent"}
	child := &cobra.Command{Use: "child"}
	cmd.AddCommand(child)
	return cmd
}

func passedInCaller() {
	root := loud()
	configure(root)
	_ = root.Execute()
}

func passedLiteralInCaller() {
	root := &cobra.Command{Use: "inline"}
	configure(root)
	_ = root.Execute()
}

func passedInConstructor() {
	_ = builtAndPassed().Execute()
	root := builtAndPassed()
	_ = root.Execute()
}

func passedAsLaterArgument(ctx context.Context) {
	root := loud()
	configureWith(ctx, root)
	_ = root.Execute()
}

func passedParenthesised() {
	root := loud()
	configure((root))
	_ = root.Execute()
}

func passedInNestedLiteral() {
	root := loud()
	func() { configure(root) }()
	_ = root.Execute()
}

func passedToConversion() {
	root := loud()
	_ = runner(root)
	_ = root.Execute()
}

func passedToBuiltin() {
	root := loud()
	println(root)
	_ = root.Execute()
}

func passedAfterExecute() {
	root := loud()
	_ = root.Execute()
	configure(root)
}

func configured(cmd *cobra.Command) *cobra.Command {
	cmd.SilenceUsage = true
	return cmd
}

func pair(a, b *cobra.Command) {}

func passedInsideAnotherCall() {
	root := loud()
	pair(configured(root), silenced())
	_ = root.Execute()
}

func receiverOnly() {
	root := loud()
	root.AddCommand(silenced())
	_ = root.Execute() // want `root command runs without SilenceUsage`
}

func anotherVariablePassed() {
	root := loud()
	other := loud()
	configure(other)
	_ = root.Execute() // want `root command runs without SilenceUsage`
	_ = other.Execute()
}

func sameNamePassed() {
	root := loud()
	{
		root := loud()
		configure(root)
	}
	_ = root.Execute() // want `root command runs without SilenceUsage`
}

func fieldPassed() {
	root := loud()
	println(root.Use)
	_ = root.Execute() // want `root command runs without SilenceUsage`
}

func constructorPassesChild() {
	_ = builtWithChild().Execute() // want `root command runs without SilenceUsage`
}

// Only the variable passed directly is unresolvable (design D116). A root
// that reaches a call some other way is still followed, so each of the next
// three is reported.

func setupApp(a app) { a.root.SilenceUsage = true }

func configureAll(cmds ...*cobra.Command) {}

func heldInLiteralPassed() {
	root := loud()
	setupApp(app{root: root})
	_ = root.Execute() // want `root command runs without SilenceUsage`
}

func aliasPassed() {
	root := loud()
	alias := root
	configure(alias)
	_ = root.Execute() // want `root command runs without SilenceUsage`
}

func heldInSlicePassed() {
	root := loud()
	cmds := []*cobra.Command{root}
	configureAll(cmds...)
	_ = root.Execute() // want `root command runs without SilenceUsage`
}

// A root passed to a method of another command is an argument of that call,
// so it is unresolvable.
func passedToMethod() {
	root := loud()
	parent := silenced()
	parent.AddCommand(root)
	_ = root.Execute()
}
```

   Each case that must not be reported sits in its own function, because the check looks at the
   whole body of the function around the `Execute` call (design D105):
   - not reported: the root variable is an argument of a call in the caller (`passedInCaller`,
     `passedLiteralInCaller`), as a later argument, in parentheses, inside a nested literal,
     in a conversion, in a builtin call, after the `Execute` call, beside another call
     (`passedInsideAnotherCall`), or to a method of another command (`passedToMethod`); and
     the constructor passes the variable it returns (`passedInConstructor`);
   - still reported: a method call on the root (`receiverOnly`), another variable passed
     (`anotherVariablePassed`, `sameNamePassed`), a field of the root passed (`fieldPassed`), and
     a constructor that passes a different variable (`constructorPassesChild`);
   - still reported, because only the variable passed directly counts (design D116): the root
     held in a composite literal (`heldInLiteralPassed`), an alias of it (`aliasPassed`) and a
     slice that holds it (`heldInSlicePassed`).

4. In `analyzers/cobrahelp/testdata/src/a/a.go`, the three runnable-command patterns take the new
   message, and `shortEdges` is new. Make these 2 replacements, in this order.

   Replacement 1 of 2. Replace

```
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
```

   with

```
		Short: shortConst, // want `Short ends with a period` `Short starts lower-case`
	}
	noHelp := &cobra.Command{ // want `runnable command without Long and Example; set Long and Example, agents read help text \(go-standards §6.2\)`
		Use:   "no-help",
		Short: "Apply a plan",
		RunE:  run,
	}
	noLong := &cobra.Command{ // want `runnable command without Long; set Long, agents read help text`
		Use:     "no-long",
		Example: "  tool no-long",
		Run:     func(cmd *cobra.Command, args []string) {},
	}
	noExample := &cobra.Command{ // want `runnable command without Example; set Example, agents read help text`
		Use:  "no-example",
		Long: "Applies the plan.",
```

   Replacement 2 of 2. Replace

```
		complete, group, isHidden, hiddenConst, computed, digit, titleCase, blank, assigned)
}
```

   with

```
		complete, group, isHidden, hiddenConst, computed, digit, titleCase, blank, assigned)
}

// shortEdges holds the Short edge cases of design D109: Short is judged after
// its surrounding white space is trimmed, and a first word with an upper-case
// letter in it (gRPC, iOS) is not lower-case.
func shortEdges() []*cobra.Command {
	return []*cobra.Command{
		{Use: "trailing-space", Short: "Apply a plan. "},    // want `Short ends with a period`
		{Use: "trailing-newline", Short: "Apply a plan.\n"}, // want `Short ends with a period`
		{Use: "leading-space", Short: " apply a plan"},      // want `Short starts lower-case`
		{Use: "ellipsis", Short: "Loading..."},              // want `Short ends with a period`
		{Use: "later-word", Short: "grpc Gateway"},          // want `Short starts lower-case`
		{Use: "tab", Short: "grpc\tGateway"},                // want `Short starts lower-case`
		{Use: "proper-noun", Short: "kubectl plugin"},       // want `Short starts lower-case`
		{Use: "mixed-period", Short: "gRPC gateway."},       // want `Short ends with a period`
		{Use: "mixed-case", Short: "gRPC gateway"},
		{Use: "mixed-case-padded", Short: " iOS build "},
		{Use: "one-word", Short: "eBPF"},
		{Use: "spaces", Short: "   "},
	}
}
```

5. In `analyzers/flagname/testdata/src/a/a.go`, the five shorthand patterns say "is more than one
   ASCII character". Make these 2 replacements, in this order.

   Replacement 1 of 2. Replace

```

	fs.BoolP("verbose", "vv", false, "usage")       // want `flag shorthand "vv" is longer than one character; pflag panics on it at startup \(go-standards §6\)`
	fs.StringVarP(&s, "output", "out", "", "usage") // want `flag shorthand "out" is longer than one character`
	fs.BoolP("ünicode", "é", false, "usage")        // want `flag name "ünicode" is not kebab-case` `flag shorthand "é" is longer than one character`
	pflag.BoolP("Quiet_Mode", "qq", false, "usage") // want `flag name "Quiet_Mode" is not kebab-case` `flag shorthand "qq" is longer than one character`

```

   with

```

	fs.BoolP("verbose", "vv", false, "usage")       // want `flag shorthand "vv" is more than one ASCII character; pflag panics on it at startup \(go-standards §6\)`
	fs.StringVarP(&s, "output", "out", "", "usage") // want `flag shorthand "out" is more than one ASCII character`
	fs.BoolP("ünicode", "é", false, "usage")        // want `flag name "ünicode" is not kebab-case` `flag shorthand "é" is more than one ASCII character`
	pflag.BoolP("Quiet_Mode", "qq", false, "usage") // want `flag name "Quiet_Mode" is not kebab-case` `flag shorthand "qq" is more than one ASCII character`

```

   Replacement 2 of 2. Replace

```
		"Multi_Line", // want `flag name "Multi_Line" is not kebab-case`
		"ml",         // want `flag shorthand "ml" is longer than one character`
		false, "usage")
```

   with

```
		"Multi_Line", // want `flag name "Multi_Line" is not kebab-case`
		"ml",         // want `flag shorthand "ml" is more than one ASCII character`
		false, "usage")
```

6. In `analyzers/cobractx/testdata/src/a/a.go`, the two full-message patterns change. Replace

```
func handler(cmd *cobra.Command, args []string) error {
	if err := work(context.Background()); err != nil { // want `command handler calls context.Background\(\); use cmd.Context\(\) \(Google Go style: contexts\)`
		return err
	}
	ctx, cancel := context.WithTimeout(context.TODO(), time.Second) // want `command handler calls context.TODO\(\); use cmd.Context\(\) \(Google Go style: contexts\)`
	defer cancel()
```

   with

```
func handler(cmd *cobra.Command, args []string) error {
	if err := work(context.Background()); err != nil { // want `command handler calls context.Background\(\); use cmd.Context\(\), or context.WithoutCancel\(cmd.Context\(\)\) for work that must outlive cancellation \(Google Go best practices: complex command-line interfaces\)`
		return err
	}
	ctx, cancel := context.WithTimeout(context.TODO(), time.Second) // want `command handler calls context.TODO\(\); use cmd.Context\(\), or context.WithoutCancel\(cmd.Context\(\)\) for work that must outlive cancellation \(Google Go best practices: complex command-line interfaces\)`
	defer cancel()
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./analyzers/cobraout/ ./analyzers/cobrahelp/ ./analyzers/flagname/ ./analyzers/cobractx/
```
Expected: four lines starting with `FAIL	github.com/jacaudi/tricorder/analyzers/`, one per package, and the output
contains each of these:
- `writes/writes.go:42:16: unexpected diagnostic: command handler writes to os.Stdout`
- `writes/writes.go:48:16: unexpected diagnostic: command handler writes to os.Stdout`
- `silence/silence.go:264:11: unexpected diagnostic: root command runs without SilenceUsage`
- `silence/silence.go:395:11: unexpected diagnostic: root command runs without SilenceUsage`
- ``a/a.go:134: no diagnostic was reported matching `Short ends with a period` ``
- ``a/a.go:141:32: unexpected diagnostic: Short starts lower-case``
- ``does not match pattern `flag shorthand "out" is more than one ASCII character` ``
- `diagnostic "command handler calls context.TODO(); use cmd.Context() (Google Go style: contexts)" does not match pattern`

- [ ] **Step 3: Implement.**

1. In `analyzers/cobraout/writes.go`, the exempt receivers are those of `Fd` and `Stat`. Make these 2 replacements, in this order.

   Replacement 1 of 2. Replace

```
	for _, body := range cobraident.Handlers(pass, files) {
		fdReceivers := map[ast.Expr]bool{}
		ast.Inspect(body, func(n ast.Node) bool {
```

   with

```
	for _, body := range cobraident.Handlers(pass, files) {
		inspected := map[ast.Expr]bool{}
		ast.Inspect(body, func(n ast.Node) bool {
```

   Replacement 2 of 2. Replace

```
				}
				// os.Stdout.Fd() reads the descriptor for a TTY check; it writes nothing.
				if sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "Fd" {
					fdReceivers[ast.Unparen(sel.X)] = true
				}
			case *ast.SelectorExpr:
				if name := stdStream(pass, n); name != "" && !fdReceivers[n] {
					report(pass, n, name)
```

   with

```
				}
				// os.Stdout.Fd() and os.Stdout.Stat() read the descriptor or the file
				// mode for a TTY or pipe check; they write nothing (design D104).
				if sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok && (sel.Sel.Name == "Fd" || sel.Sel.Name == "Stat") {
					inspected[ast.Unparen(sel.X)] = true
				}
			case *ast.SelectorExpr:
				if name := stdStream(pass, n); name != "" && !inspected[n] {
					report(pass, n, name)
```

2. In `analyzers/cobraout/silence.go`, the new `passedToCall` makes a variable unresolvable in
   `resolve` (the caller) and in `returnedLit` (the constructor). Make these 6 replacements, in this order.

   Replacement 1 of 6. Replace

```
	"go/types"

```

   with

```
	"go/types"
	"slices"

```

   Replacement 2 of 6. Replace

```
// or such a call. Anything else (a parameter, a field, a constructor from
// another package) resolves to no literals.
func resolve(pass *analysis.Pass, decls map[*types.Func]*ast.FuncDecl, caller *ast.BlockStmt, root ast.Expr) (lits []*ast.CompositeLit, builder *ast.BlockStmt) {
```

   with

```
// or such a call. Anything else (a parameter, a field, a constructor from
// another package, a variable that is passed to a call) resolves to no
// literals.
func resolve(pass *analysis.Pass, decls map[*types.Func]*ast.FuncDecl, caller *ast.BlockStmt, root ast.Expr) (lits []*ast.CompositeLit, builder *ast.BlockStmt) {
```

   Replacement 3 of 6. Replace

```
		v, isVar := pass.TypesInfo.Uses[id].(*types.Var)
		if !isVar {
			return nil, nil
```

   with

```
		v, isVar := pass.TypesInfo.Uses[id].(*types.Var)
		if !isVar || passedToCall(pass.TypesInfo, caller, v) {
			return nil, nil
```

   Replacement 4 of 6. Replace

```
// each directly or through a variable whose only assignment in body is the
// literal. It returns nil when any return statement returns something else.
// Return statements of nested function literals are not body's.
```

   with

```
// each directly or through a variable whose only assignment in body is the
// literal. It returns nil when any return statement returns something else,
// or a variable that body passes to a call.
// Return statements of nested function literals are not body's.
```

   Replacement 5 of 6. Replace

```
		v, isVar := pass.TypesInfo.Uses[id].(*types.Var)
		if !isVar {
			return nil
```

   with

```
		v, isVar := pass.TypesInfo.Uses[id].(*types.Var)
		if !isVar || passedToCall(pass.TypesInfo, body, v) {
			return nil
```

   Replacement 6 of 6. Replace

```
	return commandLit(pass, result)
}
```

   with

```
	return commandLit(pass, result)
}

// passedToCall reports whether v is an argument of any call in body: calls
// in nested function literals, conversions and builtin calls included. The
// callee may set SilenceUsage on the command, so v is not followed (design
// D105). A method call on v does not pass it.
func passedToCall(info *types.Info, body *ast.BlockStmt, v *types.Var) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if ok && slices.ContainsFunc(call.Args, func(arg ast.Expr) bool {
			id, isIdent := ast.Unparen(arg).(*ast.Ident)
			return isIdent && info.Uses[id] == v
		}) {
			found = true
		}
		return !found
	})
	return found
}
```

3. In `analyzers/cobrahelp/cobrahelp.go`, `checkShort` trims first and skips a mixed-case first
   word, and the runnable-command message and the `Doc` string change. Make these 6 replacements, in this order.

   Replacement 1 of 6. Replace

```
// Analyzer reports cobra.Command literals whose Short is not a sentence-case
// line without a trailing period, and runnable commands without Long and
// Example.
```

   with

```
// Analyzer reports cobra.Command literals whose Short is not a sentence-case
// line without a trailing period, and runnable commands without Long or
// Example.
```

   Replacement 2 of 6. Replace

```
	Name: "cobrahelp",
	Doc:  "reports a cobra.Command whose Short ends with a period or starts lower-case, and a runnable command without Long and Example (go-standards §6.2)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-cobrahelp",
```

   with

```
	Name: "cobrahelp",
	Doc:  "reports a cobra.Command whose Short ends with a period or starts lower-case, and a runnable command without Long or Example (go-standards §6.2)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-cobrahelp",
```

   Replacement 3 of 6. Replace

```
	if len(missing) > 0 {
		pass.Reportf(lit.Pos(), "runnable command without %s; add them, agents read them (go-standards §6.2)", strings.Join(missing, " and "))
	}
```

   with

```
	if len(missing) > 0 {
		fields := strings.Join(missing, " and ")
		pass.Reportf(lit.Pos(), "runnable command without %s; set %s, agents read help text (go-standards §6.2)", fields, fields)
	}
```

   Replacement 4 of 6. Replace

```

// checkShort reports a constant Short that ends with a period or starts with
// a lower-case letter.
func checkShort(pass *analysis.Pass, short ast.Expr) {
```

   with

```

// checkShort reports a constant Short that, with its surrounding white space
// trimmed, ends with a period or starts with a lower-case letter. A first
// word with an upper-case letter in it (gRPC, iOS) is a name, not a
// lower-case start (design D109).
func checkShort(pass *analysis.Pass, short ast.Expr) {
```

   Replacement 5 of 6. Replace

```
	}
	if strings.HasSuffix(s, ".") {
```

   with

```
	}
	s = strings.TrimSpace(s)
	if strings.HasSuffix(s, ".") {
```

   Replacement 6 of 6. Replace

```
	}
	if first, _ := utf8.DecodeRuneInString(s); unicode.IsLower(first) {
		pass.Reportf(short.Pos(), "Short starts lower-case; use sentence case (go-standards §6.2)")
```

   with

```
	}
	if first, _ := utf8.DecodeRuneInString(s); unicode.IsLower(first) && !strings.ContainsFunc(strings.Fields(s)[0], unicode.IsUpper) {
		pass.Reportf(short.Pos(), "Short starts lower-case; use sentence case (go-standards §6.2)")
```

4. In `analyzers/flagname/flagname.go`, the shorthand message, the `Doc` string and the comment
   above `Analyzer` change. Make these 2 replacements, in this order.

   Replacement 1 of 2. Replace

```
// Analyzer reports pflag flag definitions with a name that is not kebab-case
// or a shorthand longer than one character.
var Analyzer = &analysis.Analyzer{
	Name: "flagname",
	Doc:  "reports a pflag flag whose name is not kebab-case or whose shorthand is longer than one character (go-standards §6)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-flagname",
```

   with

```
// Analyzer reports pflag flag definitions with a name that is not kebab-case
// or a shorthand of more than one ASCII character.
var Analyzer = &analysis.Analyzer{
	Name: "flagname",
	Doc:  "reports a pflag flag whose name is not kebab-case or whose shorthand is more than one ASCII character (go-standards §6)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-flagname",
```

   Replacement 2 of 2. Replace

```
			if s, ok := constident.String(pass.TypesInfo, shorthand); ok && len(s) > 1 {
				pass.Reportf(shorthand.Pos(), "flag shorthand %q is longer than one character; pflag panics on it at startup (go-standards §6)", s)
			}
```

   with

```
			if s, ok := constident.String(pass.TypesInfo, shorthand); ok && len(s) > 1 {
				pass.Reportf(shorthand.Pos(), "flag shorthand %q is more than one ASCII character; pflag panics on it at startup (go-standards §6)", s)
			}
```

5. In `analyzers/flagname/doc.go`, the package comment changes. Replace

```
// Package flagname reports a pflag flag whose name is not kebab-case or
// whose shorthand is longer than one character (go-standards §6).
package flagname
```

   with

```
// Package flagname reports a pflag flag whose name is not kebab-case or
// whose shorthand is more than one ASCII character (go-standards §6).
package flagname
```

6. In `analyzers/cobractx/cobractx.go`, the message and the `Doc` string change. Make these 2 replacements, in this order.

   Replacement 1 of 2. Replace

```
	Name: "cobractx",
	Doc:  "reports a cobra handler that calls context.Background or context.TODO instead of cmd.Context() (Google Go style: contexts)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-cobractx",
```

   with

```
	Name: "cobractx",
	Doc:  "reports a cobra handler that calls context.Background or context.TODO instead of cmd.Context() (Google Go best practices: complex command-line interfaces)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-cobractx",
```

   Replacement 2 of 2. Replace

```
			if name := rootContext(pass, call); name != "" {
				pass.Reportf(call.Pos(), "command handler calls context.%s(); use cmd.Context() (Google Go style: contexts)", name)
			}
```

   with

```
			if name := rootContext(pass, call); name != "" {
				pass.Reportf(call.Pos(), "command handler calls context.%s(); use cmd.Context(), or context.WithoutCancel(cmd.Context()) for work that must outlive cancellation (Google Go best practices: complex command-line interfaces)", name)
			}
```

7. In `analyzers/cobractx/doc.go`, the package comment changes. Replace

```
// Package cobractx reports a cobra handler that calls context.Background or
// context.TODO instead of cmd.Context() (Google Go style: contexts).
package cobractx
```

   with

```
// Package cobractx reports a cobra handler that calls context.Background or
// context.TODO instead of cmd.Context() (Google Go best practices: complex
// command-line interfaces).
package cobractx
```

- [ ] **Step 4: Run the tests to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./analyzers/cobraout/ ./analyzers/cobrahelp/ ./analyzers/flagname/ ./analyzers/cobractx/
```
Expected: four lines, each starting with `ok  	github.com/jacaudi/tricorder/analyzers/`, for `cobraout`, `cobrahelp`,
`flagname` and `cobractx`.

- [ ] **Step 5: Update the RULES.md rows.**

1. In `RULES.md`, in the row that starts `| <a id="tr-flagname"></a>TR-flagname |`, replace the
   text

```
or whose shorthand is longer than one character | go-standards §6; Phase 3 design §6.1 |
```

   with

```
or whose shorthand is more than one ASCII character | go-standards §6; Phase 3 design §6.1 |
```

2. In the row that starts `| <a id="tr-cobrahelp"></a>TR-cobrahelp |`, replace the text

```
runnable command without `Long` and `Example` | go-standards §6.2; Phase 3 design §6.3 |
```

   with

```
runnable command without `Long` or `Example` | go-standards §6.2; D109; Phase 3 design §6.3 |
```

3. In the row that starts `| <a id="tr-cobraout"></a>TR-cobraout |`, replace the text

```
| go-standards §6, §6.3; D18; Phase 3 design §6.4 |
```

   with

```
| go-standards §6, §6.3; D18, D104, D105; Phase 3 design §6.4 |
```

- [ ] **Step 6: Run the gate and check the golden**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.
Run the block exactly as written (Global Constraints, "Reading `task ci`").

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy mkdir -p /tmp/go-tricorder-phase3c
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3c/lint-cache.XXXXXX) bin/custom-gcl run"
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected: `0 issues.` (the self-lint again on a fresh cache: `task lint` reuses a cache keyed on
package sources, so only a fresh one proves the new code runs on every package), then
`218 e2e/testdata/upstream/expected.txt`. The golden carries no message text, and no upstream fixture has a `Stat()` receiver, a root passed to a call or a `Short` edge case, so it is unchanged. If `task ci` fails in `TestUpstreamCatalogueMatchesExpected`, apply the Global Constraints' failure rule.

- [ ] **Step 7: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy bash /tmp/go-tricorder-phase3c/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c cobraout cobrahelp flagname cobractx
```
Expected: three lines, whose per-rule counts are slice 3b's:
- `stormglass … cobraout=0 cobrahelp=0 flagname=0 cobractx=0`
- `fleet-cli … cobraout=0 cobrahelp=14 flagname=0 cobractx=0`
- `diyddns … cobraout=0 cobrahelp=5 flagname=0 cobractx=1`

- [ ] **Step 8: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy git add analyzers/cobraout analyzers/cobrahelp analyzers/flagname analyzers/cobractx RULES.md
rtk proxy git commit -m "fix(cobra): slice-3b follow-ups in cobraout, cobrahelp, flagname and cobractx" -m "Phase 3 design D104, D105, D108, D109 and D116. cobraout: a Stat() receiver is exempt like Fd(), while the uncalled method value is still reported, and a root command variable that is passed to a call, in the caller or in the constructor, is unresolvable, so a helper that sets SilenceUsage no longer causes a report. Only the variable passed directly counts (D116): a root held in a composite literal, an alias or a slice is still followed, and fixtures pin each. cobrahelp: Short is judged after its surrounding white space is trimmed, a first word with an upper-case letter in it (gRPC, iOS) is not a lower-case start, and the runnable-command message names the missing fields in its advice. flagname and cobractx: reworded messages; cobractx names context.WithoutCancel and cites Google's best practices. RULES.md: the TR-flagname and TR-cobrahelp Rule cells, and D104, D105 and D109 in the Source cells. Churn unchanged: cobraout 0, 0, 0; cobrahelp 0, 14, 5; flagname 0, 0, 0; cobractx 0, 0, 1." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `fix(cobra): slice-3b follow-ups in cobraout, cobrahelp, flagname and cobractx`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 3: `scope.TestFiles` and `integtag` (design §7, §7.1, D112, D113; GS-28)

**Files:**
- Create: `internal/scope/scope_test.go`, `internal/scope/testdata/a/go.mod`, `internal/scope/testdata/a/a.go`, `internal/scope/testdata/a/a_test.go`, `internal/scope/testdata/a/ext_test.go`, `internal/scope/testdata/a/gen_test.go`, `analyzers/integtag/doc.go`, `analyzers/integtag/integtag.go`, `analyzers/integtag/integtag_test.go`, `analyzers/integtag/constraint_test.go`, `analyzers/integtag/testdata/a/go.mod`, `analyzers/integtag/testdata/a/a.go`, `analyzers/integtag/testdata/a/x_integration_test.go`, `analyzers/integtag/testdata/a/ext_integration_test.go`, `analyzers/integtag/testdata/a/neg_integration_test.go`, `analyzers/integtag/testdata/a/late_integration_test.go`, `analyzers/integtag/testdata/a/split_integration_test.go`, `analyzers/integtag/testdata/a/gen_integration_test.go`, `analyzers/integtag/testdata/a/integration_test.go`, `analyzers/integtag/testdata/a/x_integration.go`, `analyzers/integtag/testdata/a/plain_test.go`, `analyzers/integtag/testdata/tagged/go.mod`, `analyzers/integtag/testdata/tagged/a.go`, `analyzers/integtag/testdata/tagged/y_integration_test.go`, `analyzers/integtag/testdata/tagged/linux_integration_test.go`, `analyzers/integtag/testdata/tagged/both_integration_test.go`, `e2e/testdata/current/x_integration_test.go`, `e2e/testdata/current/y_integration_test.go`
- Modify: `internal/scope/scope.go`, `analyzers/benchloop/benchloop.go`, `analyzers/benchloop/testdata/go124/a.go`, `tricorder.go`, `e2e/testdata/current/expected.txt`, `RULES.md`

**Interfaces:**
- Consumes: `scope.Files(pass *analysis.Pass, tests bool) []*ast.File`, which exists, and the
  standard library's `go/build/constraint`.
- Produces:
  - `scope.TestFiles(pass *analysis.Pass) []*ast.File` (design D113): the pass's `_test.go`
    files, generated files excluded. Tasks 4 to 8 use it; `benchloop` and `integtag` use it from
    this task on.
  - `scope.IsTestFile` becomes the unexported `isTestFile`: after `benchloop` switches, nothing
    outside `internal/scope` calls it.
  - `integtag.Analyzer` (name `integtag`). Nothing else is exported; `requiresTag` and
    `constrained` are unexported and tested from inside the package.
  - `benchloop.Analyzer` reports exactly what it did before.

- [ ] **Step 1: Pin what `benchloop` must keep doing.**

`benchloop` holds the one earlier copy of the test-file selection, which this task replaces.
Before anything changes, give its fixture
`analyzers/benchloop/testdata/go124/a.go` a benchmark in a non-test file, which the rule must not inspect. Replace

```

func work() int { return 1 }
```

   with

```

import "testing"

func work() int { return 1 }

// BenchmarkInLibrary is not in a _test.go file, so the rule does not inspect it.
func BenchmarkInLibrary(b *testing.B) {
	for i := 0; i < b.N; i++ {
		work()
	}
}
```

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./analyzers/benchloop/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/benchloop`. The analyzer is not changed yet: the new
case describes what it already does.

- [ ] **Step 2: Write `scope.TestFiles`'s failing test.**

The six test rules of this slice inspect only `_test.go` files, and `benchloop` already does.
That selection gets one home (design D113). It is tested through a probe analyzer, as
`internal/varident` is: the probe reports every file `TestFiles` returns. Create
`internal/scope/scope_test.go`:

```go
package scope

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportTestFiles reports, at its package clause, every file TestFiles
// returns. analysistest checks the list.
var reportTestFiles = &analysis.Analyzer{
	Name: "reporttestfiles",
	Doc:  "reports the files scope.TestFiles returns",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range TestFiles(pass) {
			pass.Reportf(f.Package, "test file")
		}
		return nil, nil
	},
}

func TestTestFiles(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportTestFiles, "./...")
}
```

Create `internal/scope/testdata/a/go.mod`:

```
module a

go 1.26
```

Create `internal/scope/testdata/a/a.go`, a non-test file, which is not returned:

```go
// Package a is the fixture for scope.TestFiles: a non-test file is not returned.
package a
```

Create `internal/scope/testdata/a/a_test.go`:

```go
package a // want `test file`
```

Create `internal/scope/testdata/a/ext_test.go`, an external test package:

```go
package a_test // want `test file`
```

Create `internal/scope/testdata/a/gen_test.go`, a generated test file, which is not returned:

```go
// Code generated by hand for this fixture. DO NOT EDIT.

package a
```

- [ ] **Step 3: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./internal/scope/
```
Expected: a failure whose output contains `undefined: TestFiles` and `FAIL`.

- [ ] **Step 4: Implement `scope.TestFiles`.**

In `internal/scope/scope.go`, add the `slices` import and the function, and unexport `IsTestFile`. Make these 3 replacements, in this order.

   Replacement 1 of 3. Replace

```
	"go/ast"
	"strings"
```

   with

```
	"go/ast"
	"slices"
	"strings"
```

   Replacement 2 of 3. Replace

```
		}
		if !tests && IsTestFile(pass, f) {
			continue
```

   with

```
		}
		if !tests && isTestFile(pass, f) {
			continue
```

   Replacement 3 of 3. Replace

```

// IsTestFile reports whether f is a _test.go file.
func IsTestFile(pass *analysis.Pass, f *ast.File) bool {
	return strings.HasSuffix(pass.Fset.Position(f.Package).Filename, "_test.go")
```

   with

```

// TestFiles returns the pass's _test.go files, generated files excluded.
func TestFiles(pass *analysis.Pass) []*ast.File {
	return slices.DeleteFunc(Files(pass, true), func(f *ast.File) bool { return !isTestFile(pass, f) })
}

// isTestFile reports whether f is a _test.go file.
func isTestFile(pass *analysis.Pass, f *ast.File) bool {
	return strings.HasSuffix(pass.Fset.Position(f.Package).Filename, "_test.go")
```

- [ ] **Step 5: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./internal/scope/
```
Expected: `ok  	github.com/jacaudi/tricorder/internal/scope`.

- [ ] **Step 6: Switch `benchloop` to `scope.TestFiles`.**

In `analyzers/benchloop/benchloop.go`, `func run` ranges over `scope.TestFiles`. Replace

```
func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		if !scope.IsTestFile(pass, f) || !gover.FileAtLeast(pass, f, gate) {
			continue
```

   with

```
func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.TestFiles(pass) {
		if !gover.FileAtLeast(pass, f, gate) {
			continue
```

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./analyzers/benchloop/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/benchloop`. Its tests pass unchanged. (Between the
previous step and this one `benchloop` does not compile, because `scope.IsTestFile` is
gone; that is expected.)

- [ ] **Step 7: Write `integtag`'s failing tests.**

The analyzer has two analysistest runs. The first loads `testdata/a` with no build tags. The
second sets `GOFLAGS=-tags=integration`, as the baseline config does, so files that require
the tag are loaded and proven unreported (design D112). Every file of that second fixture needs
the tag, so without it the run would pass with nothing checked: the test also counts the one
finding the tagged files produce. Create `analyzers/integtag/integtag_test.go`:

```go
package integtag_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/integtag"
)

func TestIntegtag(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), integtag.Analyzer, "./...")
}

// TestIntegtagWithTag loads the fixtures as the baseline config does, with
// the integration tag set, so files that require the tag are in the pass.
func TestIntegtagWithTag(t *testing.T) {
	t.Setenv("GOFLAGS", "-tags=integration")
	results := analysistest.Run(t, filepath.Join(analysistest.TestData(), "tagged"), integtag.Analyzer, "./...")
	// Every fixture file needs the tag to load. Without it the pass is empty
	// and the run passes with nothing checked, so count the one finding.
	findings := 0
	for _, result := range results {
		findings += len(result.Diagnostics)
	}
	if findings != 1 {
		t.Errorf("got %d findings, want 1 (both_integration_test.go): the tagged fixtures were not loaded", findings)
	}
}
```

`requiresTag` and `constrained` are tested directly, from inside the package. Create
`analyzers/integtag/constraint_test.go`:

```go
package integtag

import (
	"go/build/constraint"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

// manyTags returns "integration || t1 || ... || tn": n tags beside
// integration, none of which requires it.
func manyTags(n int) string {
	var sb strings.Builder
	sb.WriteString("//go:build integration")
	for i := range n {
		sb.WriteString(" || t")
		sb.WriteByte(byte('a' + i))
	}
	return sb.String()
}

func TestRequiresTag(t *testing.T) {
	tests := []struct {
		name string
		line string
		want bool
	}{
		{name: "the tag alone", line: "//go:build integration", want: true},
		{name: "and another tag", line: "//go:build integration && linux", want: true},
		{name: "and a negated tag", line: "//go:build integration && !windows", want: true},
		{name: "or another tag", line: "//go:build integration || e2e", want: false},
		{name: "another tag only", line: "//go:build !windows", want: false},
		{name: "the tag negated", line: "//go:build !integration", want: false},
		{name: "the tag in both branches", line: "//go:build (integration && linux) || (integration && darwin)", want: true},
		{name: "twelve other tags are evaluated", line: manyTags(12), want: false},
		{name: "thirteen other tags are not evaluated", line: manyTags(13), want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expr, err := constraint.Parse(tt.line)
			if err != nil {
				t.Fatalf("constraint.Parse(%q): %v", tt.line, err)
			}
			if got := requiresTag(expr, "integration"); got != tt.want {
				t.Errorf("requiresTag(%q, %q) = %t, want %t", tt.line, "integration", got, tt.want)
			}
		})
	}
}

func TestConstrained(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want bool
	}{
		{name: "no build line", src: "package a\n", want: false},
		{name: "build line requires the tag", src: "//go:build integration\n\npackage a\n", want: true},
		{name: "build line after other comments", src: "// Copyright.\n\n//go:build integration\n\n// Package a.\npackage a\n", want: true},
		{name: "build line does not require the tag", src: "//go:build !windows\n\npackage a\n", want: false},
		{name: "build line after the package clause", src: "package a\n\n//go:build integration\n", want: false},
		{name: "legacy +build line only", src: "// +build integration\n\npackage a\n", want: false},
		{name: "build line inside a block comment", src: "/*\n//go:build integration\n*/\n\npackage a\n", want: false},
		{name: "build line that does not parse", src: "//go:build integration &&\n\npackage a\n", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := parser.ParseFile(token.NewFileSet(), "x_integration_test.go", tt.src, parser.ParseComments)
			if err != nil {
				t.Fatalf("parser.ParseFile: %v", err)
			}
			if got := constrained(f); got != tt.want {
				t.Errorf("constrained() = %t, want %t for:\n%s", got, tt.want, tt.src)
			}
		})
	}
}
```

Now the fixtures of the untagged run. Several of them are deliberately not gofmt-formatted, or
hold a misplaced `//go:build` line: type each one exactly, and do not let an editor reformat it
(`task fmt:check` skips `testdata`).

Create `analyzers/integtag/testdata/a/go.mod`:

```
module a

go 1.26
```

Create `analyzers/integtag/testdata/a/a.go`:

```go
// Package a holds integtag's analysistest cases. TestIntegtag loads no build
// tags, so a file that requires the integration tag cannot be loaded here;
// testdata/tagged holds those cases.
package a
```

Create `analyzers/integtag/testdata/a/x_integration_test.go`. Its pattern is the whole message:

```go
// Untagged: reported at the package clause.

package a // want `integration test file lacks a //go:build integration constraint; add it so go test ./\.\.\. skips it \(go-standards §8\.1\)`
```

Create `analyzers/integtag/testdata/a/ext_integration_test.go`:

```go
// Package a_test is the external test package; its files are checked too.
package a_test // want `integration test file lacks a //go:build integration constraint`
```

Create `analyzers/integtag/testdata/a/neg_integration_test.go`. `!integration` does not require the tag:

```go
//go:build !integration

package a // want `integration test file lacks a //go:build integration constraint`
```

Create `analyzers/integtag/testdata/a/late_integration_test.go`. A `//go:build` line after the package clause is
not a constraint:

```go
package a // want `integration test file lacks a //go:build integration constraint`

//go:build integration
```

Create `analyzers/integtag/testdata/a/split_integration_test.go`. The package name is on its own line, so the
`// want` proves the report is at the `package` keyword:

```go
// The report sits on the package keyword, not on the name.

package // want `integration test file lacks a //go:build integration constraint`
a
```

Create `analyzers/integtag/testdata/a/gen_integration_test.go`. Generated files are skipped:

```go
// Code generated by a tool. DO NOT EDIT.

package a
```

Create `analyzers/integtag/testdata/a/integration_test.go`:

```go
// The base name does not end in _integration_test.go: not reported.
package a
```

Create `analyzers/integtag/testdata/a/x_integration.go`:

```go
// Not a test file: not reported.
package a
```

Create `analyzers/integtag/testdata/a/plain_test.go`:

```go
package a

import "testing"

// An untagged plain test file is not an integration test file.
func TestPlain(t *testing.T) {}
```

And the fixtures of the tagged run:

Create `analyzers/integtag/testdata/tagged/go.mod`:

```
module tagged

go 1.26
```

Create `analyzers/integtag/testdata/tagged/a.go`:

```go
// Package tagged holds the cases that load only with the integration build
// tag, which TestIntegtagWithTag sets.
package tagged
```

Create `analyzers/integtag/testdata/tagged/y_integration_test.go`:

```go
//go:build integration

package tagged
```

Create `analyzers/integtag/testdata/tagged/linux_integration_test.go`:

```go
//go:build integration && !plan9

package tagged
```

Create `analyzers/integtag/testdata/tagged/both_integration_test.go`:

```go
// Either tag builds this file, so plain go test -tags e2e runs it: reported.

//go:build integration || e2e

package tagged // want `integration test file lacks a //go:build integration constraint`
```

- [ ] **Step 8: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./analyzers/integtag/
```
Expected: a build failure whose output contains `undefined: requiresTag`,
`undefined: constrained` and `FAIL`.

- [ ] **Step 9: Implement `integtag`.**

Create `analyzers/integtag/doc.go`:

```go
// Package integtag reports an _integration_test.go file that does not
// require the integration build tag (go-standards §8.1).
package integtag
```

Create `analyzers/integtag/integtag.go`:

```go
package integtag

import (
	"go/ast"
	"go/build/constraint"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports integration test files that build without the
// integration tag.
var Analyzer = &analysis.Analyzer{
	Name: "integtag",
	Doc:  "reports an _integration_test.go file whose //go:build line does not require the integration tag (go-standards §8.1)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-integtag",
	Run:  run,
}

const (
	fileSuffix     = "_integration_test.go"
	integrationTag = "integration"

	// maxOtherTags bounds requiresTag's 2^n evaluation.
	maxOtherTags = 12
)

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.TestFiles(pass) {
		name := pass.Fset.Position(f.Package).Filename
		if strings.HasSuffix(name, fileSuffix) && !constrained(f) {
			pass.Reportf(f.Package, "integration test file lacks a //go:build integration constraint; add it so go test ./... skips it (go-standards §8.1)")
		}
	}
	return nil, nil
}

// constrained reports whether f has a //go:build line before its package
// clause that requires the integration tag. A line that does not parse
// counts as requiring it: the go command rejects such a file before any
// analyzer runs.
func constrained(f *ast.File) bool {
	for _, group := range f.Comments {
		if group.Pos() > f.Package {
			break
		}
		for _, c := range group.List {
			if !constraint.IsGoBuild(c.Text) {
				continue
			}
			expr, err := constraint.Parse(c.Text)
			return err != nil || requiresTag(expr, integrationTag)
		}
	}
	return false
}

// requiresTag reports whether expr is false whenever tag is false, whatever
// the other tags in expr are. With more than maxOtherTags other tags it
// reports true without evaluating them.
func requiresTag(expr constraint.Expr, tag string) bool {
	var others []string
	// Eval calls its func for every tag in expr; it never short-circuits.
	expr.Eval(func(t string) bool {
		if t != tag && !slices.Contains(others, t) {
			others = append(others, t)
		}
		return false
	})
	if len(others) > maxOtherTags {
		return true
	}
	for mask := range 1 << len(others) {
		satisfied := expr.Eval(func(t string) bool {
			i := slices.Index(others, t)
			return i >= 0 && mask&(1<<i) != 0
		})
		if satisfied {
			return false
		}
	}
	return true
}
```

- [ ] **Step 10: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./analyzers/integtag/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/integtag`.

- [ ] **Step 11: Register it, add its fixtures, golden line and RULES rows.**

1. In `tricorder.go`:

   - insert `	"github.com/jacaudi/tricorder/analyzers/integtag"` directly after the line `	"github.com/jacaudi/tricorder/analyzers/httptimeout"`
     (in the import block);

   - insert `		integtag.Analyzer,` directly after the line `		httptimeout.Analyzer,`
     (in `All()`).

2. Create `e2e/testdata/current/x_integration_test.go`, which has no constraint and is reported. It
   is this one line:

```go
package fixture
```

3. Create `e2e/testdata/current/y_integration_test.go`. The baseline config builds with the
   `integration` tag, so this file is loaded, and it must not be reported:

```go
//go:build integration

package fixture
```

   Keep both files to the package clause: later tasks' rules must find nothing in them.

4. Replace the whole of `e2e/testdata/current/expected.txt` with:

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
integtag: x_integration_test.go:1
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

5. In `RULES.md`, insert this row directly above the line that starts
   `| <a id="tr-libpanic"></a>TR-libpanic |`:

```
| <a id="tr-integtag"></a>TR-integtag | `_integration_test.go` file whose `//go:build` line does not require the `integration` tag | go-standards §8.1; Phase 3 design §7.1 | tricorder `integtag` | ENFORCED | P3 |
```

6. In `RULES.md`, in the row that starts `| GS-28 |`, replace the text

```
| go-standards §8.1 | — | GAP | P3 |
```

   with

```
| go-standards §8.1 | tricorder `integtag` | ENFORCED | P3 |
```

- [ ] **Step 12: Run the gate and check the golden**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.
Run the block exactly as written (Global Constraints, "Reading `task ci`").

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy mkdir -p /tmp/go-tricorder-phase3c
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3c/lint-cache.XXXXXX) bin/custom-gcl run"
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected: `0 issues.` (the self-lint again on a fresh cache: `task lint` reuses a cache keyed on
package sources, so only a fresh one proves the new code runs on every package), then
`218 e2e/testdata/upstream/expected.txt`. `integtag` fires on no upstream fixture: none is named `*_integration_test.go`. If `task ci` fails in `TestUpstreamCatalogueMatchesExpected`, apply the Global Constraints' failure rule.

- [ ] **Step 13: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy bash /tmp/go-tricorder-phase3c/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c integtag benchloop
```
Expected: three lines ending `integtag=0 benchloop=0`, for stormglass, fleet-cli and diyddns.
stormglass's two integration test files both carry `//go:build integration`, and `benchloop`'s
counts are those of `main` before this task.

- [ ] **Step 14: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy git add internal/scope analyzers/benchloop analyzers/integtag tricorder.go e2e/testdata/current/x_integration_test.go e2e/testdata/current/y_integration_test.go e2e/testdata/current/expected.txt RULES.md
rtk proxy git commit -m "feat(integtag): report integration test files that build without the integration tag" -m "Phase 3 design 7.1, D112 and D113. internal/scope gains TestFiles, the _test.go files of a pass without the generated ones; benchloop, which held the one earlier copy of that selection, and integtag range over it. An _integration_test.go file is reported at its package clause unless a go:build line before that clause requires the integration tag. requiresTag evaluates the constraint for every assignment of the other tags, up to twelve of them. A legacy +build line is not a constraint, and a go:build line that fails to parse is not reported. GS-28 now ENFORCED. Churn: integtag 0, 0, 0; benchloop unchanged at 0, 0, 0." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(integtag): report integration test files that build without the integration tag`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 4: `internal/testident` and `testifymix` (design §7.0, §7.2, D110, D114, D115; GS-31)

**Files:**
- Create: `internal/testident/doc.go`, `internal/testident/testident.go`, `internal/testident/testident_test.go`, `internal/testident/testdata/a/go.mod`, `internal/testident/testdata/a/a.go`, `analyzers/testifymix/doc.go`, `analyzers/testifymix/testifymix.go`, `analyzers/testifymix/testifymix_test.go`, `analyzers/testifymix/testdata/src/github.com/stretchr/testify/assert/assert.go`, `analyzers/testifymix/testdata/src/github.com/stretchr/testify/require/require.go`, `analyzers/testifymix/testdata/src/github.com/stretchr/testify/mock/mock.go`, `analyzers/testifymix/testdata/src/a/a.go`, `analyzers/testifymix/testdata/src/a/mix_test.go`, `analyzers/testifymix/testdata/src/a/require_test.go`, `analyzers/testifymix/testdata/src/a/dot_test.go`, `analyzers/testifymix/testdata/src/a/blank_test.go`, `analyzers/testifymix/testdata/src/a/mock_test.go`, `analyzers/testifymix/testdata/src/a/plain_test.go`, `analyzers/testifymix/testdata/src/a/gen_test.go`, `e2e/testdata/current/testifymix_test.go`
- Modify: `analyzers/benchloop/benchloop.go`, `analyzers/benchloop/testdata/go124/a_test.go`, `tricorder.go`, `e2e/testdata/current/go.mod`, `e2e/testdata/current/go.sum` (by `go mod tidy` only), `e2e/testdata/current/expected.txt`, `RULES.md`

**Interfaces:**
- Consumes: `typeident.Is`, `typeident.IsOrPtr`, and
  `scope.TestFiles(pass *analysis.Pass) []*ast.File` (Task 3): the pass's `_test.go` files,
  generated files excluded.
- Produces:
  - in package `github.com/jacaudi/tricorder/internal/testident` (Tasks 5, 6 and 7 use it):
    - `type Receiver string`, with the constants `testident.T`, `testident.B`, `testident.F` and
      `testident.TB` (`"T"`, `"B"`, `"F"`, `"TB"`).
    - `testident.Method(info *types.Info, call *ast.CallExpr) (recv Receiver, name string)`: the
      testing type `call`'s method is called on and the method's name, when `call` invokes a
      method of package `testing` on a `testing.T`, `B`, `F` or `TB` value; otherwise `recv` is
      `""`. The method is resolved through go/types, and the static type of the receiver
      expression decides `recv` (design D115): an alias, a method expression, an interface or a
      struct that embeds `testing.TB` and a type parameter constrained by it count; a struct that
      embeds `*testing.T`, `B` or `F` does not.
    - `testident.IsPtr(t types.Type, recv Receiver) bool` (design D114): `t` is a pointer to the
      testing type `recv` names, so `IsPtr(t, testident.T)` is true for `*testing.T`.
    - `testident.AssertPath` and `testident.RequirePath`: the untyped string constants
      `"github.com/stretchr/testify/assert"` and `"github.com/stretchr/testify/require"`.
  - `testifymix.Analyzer` (name `testifymix`).
  - `benchloop.Analyzer` reports exactly what it did before; its `*testing.B` check is now
    `testident.IsPtr`.

- [ ] **Step 1: Write the helper's failing test.**

The helper is tested through a probe analyzer, as `internal/varident` is: it reports what
`Method` and `IsPtr` return, and analysistest checks every line. Create `internal/testident/testident_test.go`:

```go
package testident

import (
	"go/ast"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportMethods reports, at every call Method recognises, the receiver kind
// and the method name it returns, and at every function parameter IsPtr
// accepts for T or B, "is T" or "is B". analysistest checks both; a call or
// parameter with no want comment must produce nothing.
var reportMethods = &analysis.Analyzer{
	Name: "reportmethods",
	Doc:  "reports what testident.Method and testident.IsPtr find",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.CallExpr:
					if recv, name := Method(pass.TypesInfo, n); recv != "" {
						pass.Reportf(n.Pos(), "%s %s", recv, name)
					}
				case *ast.FuncType:
					for _, field := range n.Params.List {
						for _, recv := range []Receiver{T, B} {
							if IsPtr(pass.TypesInfo.TypeOf(field.Type), recv) {
								pass.Reportf(field.Pos(), "is %s", recv)
							}
						}
					}
				}
				return true
			})
		}
		return nil, nil
	},
}

func TestMethodAndIsPtr(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportMethods, "./...")
}
```

Create `internal/testident/testdata/a/go.mod`:

```
module a

go 1.26
```

Create `internal/testident/testdata/a/a.go`. `direct` holds the plain calls; `throughGoTypes` holds the shapes
that only go/types resolves (design D110), and a call on a `testing.T` value; `embedded` holds
the two struct-embedding shapes, which are not recognised (design D115), and
`notTestingMethods` the rest of what must not be, so none of their calls carries a `// want`:

```go
package a

import "testing"

type wrapT struct{ *testing.T }

type wrapB struct{ *testing.B }

type wrapTB struct{ testing.TB }

type widerTB interface {
	testing.TB
	Extra()
}

type holder struct {
	t    *testing.T
	hook func()
}

type aliasT = testing.T

type ptrT = *testing.T

type local struct{}

func (local) Fatal(args ...any) {}

func (local) Run(name string, f func(*testing.T)) bool { return true } // want `is T`

func direct(t *testing.T, b *testing.B, f *testing.F, tb testing.TB) { // want `is T` `is B`
	t.Fatal("x")                    // want `T Fatal`
	t.Errorf("%d", 1)               // want `T Errorf`
	t.Chdir("x")                    // want `T Chdir`
	t.Log("x")                      // want `T Log`
	(t).FailNow()                   // want `T FailNow`
	(t.Fatal)("x")                  // want `T Fatal`
	b.Fatal("x")                    // want `B Fatal`
	b.ResetTimer()                  // want `B ResetTimer`
	f.Fatalf("%d", 1)               // want `F Fatalf`
	f.Add(1)                        // want `F Add`
	tb.Error("x")                   // want `TB Error`
	tb.Helper()                     // want `TB Helper`
	t.Run("x", func(t *testing.T) { // want `T Run` `is T`
		t.Fail() // want `T Fail`
	})
}

func throughGoTypes[X testing.TB](t *testing.T, tb testing.TB, x X, wide widerTB, al *aliasT, v testing.T) { // want `is T` `is T`
	wrapTB{tb}.Fatal("x")      // want `TB Fatal`
	x.Fatal("x")               // want `TB Fatal`
	wide.Fatal("x")            // want `TB Fatal`
	al.Fatal("x")              // want `T Fatal`
	holder{t: t}.t.Fatal("x")  // want `T Fatal`
	(*testing.T).Fatal(t, "x") // want `T Fatal`
	v.Fatal("x")               // want `T Fatal`
}

// A struct that embeds *testing.T or *testing.B is not recognised: the
// static type of the receiver decides (design D115).
func embedded(t *testing.T, b *testing.B) { // want `is T` `is B`
	wrapT{t}.Fatal("x")
	wrapB{b}.Fatal("x")
}

func aliasedPointer(p ptrT) { // want `is T`
	p.Fatal("x") // want `T Fatal`
}

func notTestingMethods(t *testing.T, m *testing.M, pb *testing.PB, pp **testing.T) { // want `is T`
	local{}.Fatal("x")
	local{}.Run("x", nil)
	holder{t: t}.hook()
	wide(nil).Extra()
	m.Run()
	pb.Next()
	testing.Short()
	fatal := t.Fatal
	fatal("x")
	_ = pp
}

func wide(w widerTB) widerTB { return w }
```

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./internal/testident/
```
Expected: a failure whose output contains `undefined: Method`, `undefined: IsPtr` and `FAIL`.

- [ ] **Step 3: Implement the helper.**

Create `internal/testident/doc.go`:

```go
// Package testident identifies calls on the testing package's types and
// names testify's assertion packages, for the analyzers that check tests.
package testident
```

`t.Fatal` and `b.Fatal` are the same method of the unexported `testing.common`, so the method
cannot tell `T` from `B`; the static type of the receiver expression does (design D115).
Create `internal/testident/testident.go`:

```go
package testident

import (
	"go/ast"
	"go/types"

	"github.com/jacaudi/tricorder/internal/typeident"
)

// The import paths of testify's two assertion packages.
const (
	// AssertPath is the package whose assertions mark a test as failed.
	AssertPath = "github.com/stretchr/testify/assert"
	// RequirePath is the package whose assertions stop the test.
	RequirePath = "github.com/stretchr/testify/require"
)

const testingPath = "testing"

// Receiver names the testing type a method is called on.
type Receiver string

// The testing types Method recognises.
const (
	// T is testing.T.
	T Receiver = "T"
	// B is testing.B.
	B Receiver = "B"
	// F is testing.F.
	F Receiver = "F"
	// TB is the testing.TB interface.
	TB Receiver = "TB"
)

// Method returns the testing type call's method is called on and the
// method's name, when call invokes a method of package testing on a
// testing.T, testing.B, testing.F or testing.TB value. Otherwise recv is "".
//
// The method is resolved through go/types, and the static type of the
// receiver expression decides recv: T.Fatal and B.Fatal are the same method
// of an unexported embedded type, so the method cannot. A method whose own
// receiver is testing.TB is TB however it is reached: through an interface
// or a struct that embeds TB, or a type parameter constrained by it. A
// struct that embeds *testing.T, B or F is not recognised (design D115).
func Method(info *types.Info, call *ast.CallExpr) (recv Receiver, name string) {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return "", ""
	}
	selection := info.Selections[sel]
	if selection == nil {
		return "", ""
	}
	fn, ok := selection.Obj().(*types.Func)
	if !ok {
		return "", ""
	}
	for _, r := range []Receiver{T, B, F} {
		if typeident.IsOrPtr(selection.Recv(), testingPath, string(r)) {
			return r, fn.Name()
		}
	}
	if typeident.Is(fn.Signature().Recv().Type(), testingPath, string(TB)) {
		return TB, fn.Name()
	}
	return "", ""
}

// IsPtr reports whether t is a pointer to the testing type recv names:
// IsPtr(t, T) is true for *testing.T.
func IsPtr(t types.Type, recv Receiver) bool {
	ptr, ok := types.Unalias(t).(*types.Pointer)
	return ok && typeident.Is(ptr.Elem(), testingPath, string(recv))
}
```

- [ ] **Step 4: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./internal/testident/
```
Expected: `ok  	github.com/jacaudi/tricorder/internal/testident`.

- [ ] **Step 5: Pin what `benchloop` must keep doing.**

`benchloop` has its own copy of the pointer check, which the next step replaces (design D114).
Before switching it, give its fixture `analyzers/benchloop/testdata/go124/a_test.go` a function with the
`Benchmark` name prefix whose parameter is not a `*testing.B`; the rule must not report it. Replace

```

// B spells the benchmark parameter through an alias (design D43).
```

   with

```

// fakeB has an N field but is not testing.B.
type fakeB struct{ N int }

// Benchmarkish has the name prefix but no *testing.B parameter, so it is not
// a benchmark. (go test ignores it too: the name continues in lower case.)
func Benchmarkish(b *fakeB) {
	for i := 0; i < b.N; i++ {
		work()
	}
}

// B spells the benchmark parameter through an alias (design D43).
```

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./analyzers/benchloop/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/benchloop`. The analyzer is not changed yet: the new
case describes what it already does.

- [ ] **Step 6: Switch `benchloop` to `testident.IsPtr`.**

In `analyzers/benchloop/benchloop.go`, the
`typeident` import becomes `testident`, and `benchParam` calls `testident.IsPtr`. Make these 2 replacements, in this order.

   Replacement 1 of 2. Replace

```
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)
```

   with

```
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
)
```

   Replacement 2 of 2. Replace

```
	}
	ptr, ok := types.Unalias(pass.TypesInfo.TypeOf(params[0].Type)).(*types.Pointer)
	if !ok || !typeident.Is(ptr.Elem(), "testing", "B") {
		return nil
```

   with

```
	}
	if !testident.IsPtr(pass.TypesInfo.TypeOf(params[0].Type), testident.B) {
		return nil
```

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./analyzers/benchloop/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/benchloop`. Its tests pass unchanged.

- [ ] **Step 7: Write the analyzer's failing test.**

Create `analyzers/testifymix/testifymix_test.go`:

```go
package testifymix_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/testifymix"
)

func TestTestifymix(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), testifymix.Analyzer, "a")
}
```

The three testify packages are hand-written stubs, not dependencies.

Create `analyzers/testifymix/testdata/src/github.com/stretchr/testify/assert/assert.go`:

```go
// Package assert is a minimal stub of github.com/stretchr/testify/assert.
package assert

// TestingT is what the assertions report through.
type TestingT interface {
	Errorf(format string, args ...any)
}

// Assertions binds assertions to one TestingT.
type Assertions struct{ t TestingT }

// New binds assertions to t.
func New(t TestingT) *Assertions { return &Assertions{t: t} }

// Equal asserts that two values are equal.
func Equal(t TestingT, expected, actual any, msgAndArgs ...any) bool { return true }

// True asserts that value is true.
func True(t TestingT, value bool, msgAndArgs ...any) bool { return true }

// Equal asserts that two values are equal.
func (a *Assertions) Equal(expected, actual any, msgAndArgs ...any) bool { return true }

// True asserts that value is true.
func (a *Assertions) True(value bool, msgAndArgs ...any) bool { return true }
```

Create `analyzers/testifymix/testdata/src/github.com/stretchr/testify/require/require.go`:

```go
// Package require is a minimal stub of github.com/stretchr/testify/require.
package require

// TestingT is what the assertions report through.
type TestingT interface {
	Errorf(format string, args ...any)
	FailNow()
}

// Assertions binds assertions to one TestingT.
type Assertions struct{ t TestingT }

// New binds assertions to t.
func New(t TestingT) *Assertions { return &Assertions{t: t} }

// NoError requires that err is nil.
func NoError(t TestingT, err error, msgAndArgs ...any) {}

// Equal requires that two values are equal.
func Equal(t TestingT, expected, actual any, msgAndArgs ...any) {}

// NoError requires that err is nil.
func (a *Assertions) NoError(err error, msgAndArgs ...any) {}

// Equal requires that two values are equal.
func (a *Assertions) Equal(expected, actual any, msgAndArgs ...any) {}
```

Create `analyzers/testifymix/testdata/src/github.com/stretchr/testify/mock/mock.go`:

```go
// Package mock is a minimal stub of github.com/stretchr/testify/mock.
package mock

// Mock records calls.
type Mock struct{}
```

Create `analyzers/testifymix/testdata/src/a/mix_test.go`. The first pattern is the whole message; the message says `t.`
whatever the receiver is named:

```go
package a

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type recorder struct{}

func (recorder) Error(args ...any) {}

func (recorder) Fatal(args ...any) {}

func TestMix(t *testing.T) {
	assert.Equal(t, 1, 1)
	t.Error("x")      // want `stdlib assertion t\.Error in a file that uses testify; use assert or require throughout the file \(go-standards §8\.2\)`
	t.Errorf("%d", 1) // want `stdlib assertion t\.Errorf in a file that uses testify`
	t.Fatal("x")      // want `stdlib assertion t\.Fatal in a file that uses testify`
	t.Fatalf("%d", 1) // want `stdlib assertion t\.Fatalf in a file that uses testify`
	t.Fail()          // want `stdlib assertion t\.Fail in a file that uses testify`
	t.FailNow()       // want `stdlib assertion t\.FailNow in a file that uses testify`
	(t.Error)("x")    // want `stdlib assertion t\.Error in a file that uses testify`
	t.Fatal(          // want `stdlib assertion t\.Fatal in a file that uses testify`
		"reported where the call starts",
	)
	t.Run("sub", func(t *testing.T) {
		t.Error("x") // want `stdlib assertion t\.Error in a file that uses testify`
	})
}

func TestNotAssertions(t *testing.T) {
	t.Log("x")
	t.Logf("%d", 1)
	t.Helper()
	t.Skip("x")
	t.SkipNow()
	t.Cleanup(func() {})
	recorder{}.Error("x")
	recorder{}.Fatal("x")
	fail := t.Fatal
	fail("a method value called through a variable is not followed")
}

func helper(tb testing.TB) {
	tb.Fatal("x") // want `stdlib assertion t\.Fatal in a file that uses testify`
}

func BenchmarkMix(b *testing.B) {
	b.Fatal("x") // want `stdlib assertion t\.Fatal in a file that uses testify`
}

func FuzzMix(f *testing.F) {
	f.Error("x") // want `stdlib assertion t\.Error in a file that uses testify`
}
```

Create `analyzers/testifymix/testdata/src/a/require_test.go`:

```go
package a

import (
	"testing"

	req "github.com/stretchr/testify/require"
)

func TestRenamedRequire(t *testing.T) {
	req.NoError(t, nil)
	t.Fatal("x") // want `stdlib assertion t\.Fatal in a file that uses testify`
}
```

Create `analyzers/testifymix/testdata/src/a/dot_test.go`:

```go
package a

import (
	"testing"

	. "github.com/stretchr/testify/assert"
)

func TestDotImport(t *testing.T) {
	True(t, true)
	t.Error("x") // want `stdlib assertion t\.Error in a file that uses testify`
}
```

Create `analyzers/testifymix/testdata/src/a/blank_test.go`:

```go
package a

import (
	"testing"

	_ "github.com/stretchr/testify/require"
)

// A blank import is still an import of the package (design §7.2 says "imports").
func TestBlankImport(t *testing.T) {
	t.Error("x") // want `stdlib assertion t\.Error in a file that uses testify`
}
```

Create `analyzers/testifymix/testdata/src/a/mock_test.go`, which the rule must not check:

```go
package a

import (
	"testing"

	"github.com/stretchr/testify/mock"
)

// Only testify's assert and require packages make a file a testify file.
func TestMockOnly(t *testing.T) {
	var m mock.Mock
	_ = m
	t.Fatal("x")
}
```

Create `analyzers/testifymix/testdata/src/a/plain_test.go`, which the rule must not check:

```go
package a

import "testing"

// A file that does not import assert or require is not checked.
func TestPlain(t *testing.T) {
	t.Error("x")
	t.Fatal("x")
}
```

Create `analyzers/testifymix/testdata/src/a/gen_test.go`, which the rule must skip:

```go
// Code generated by a tool. DO NOT EDIT.

package a

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Generated files are skipped.
func TestGenerated(t *testing.T) {
	assert.True(t, true)
	t.Error("x")
}
```

Create `analyzers/testifymix/testdata/src/a/a.go`, a non-test file, which the rule must skip:

```go
package a

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// A non-test file is not checked, even when it uses both.
func checkBoth(t *testing.T, got int) {
	assert.Equal(t, 1, got)
	t.Error("not a test file")
}
```

- [ ] **Step 8: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./analyzers/testifymix/
```
Expected: a failure whose output contains `no non-test Go files` and `FAIL`.

- [ ] **Step 9: Implement the analyzer.**

Create `analyzers/testifymix/doc.go`:

```go
// Package testifymix reports a stdlib assertion in a test file that uses
// testify (go-standards §8.2).
package testifymix
```

Create `analyzers/testifymix/testifymix.go`:

```go
package testifymix

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
)

// Analyzer reports stdlib assertions in test files that import testify's
// assert or require package.
var Analyzer = &analysis.Analyzer{
	Name: "testifymix",
	Doc:  "reports a stdlib assertion (t.Error, t.Fatal, t.Fail and their variants) in a test file that imports testify's assert or require (go-standards §8.2)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-testifymix",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.TestFiles(pass) {
		if !importsTestify(pass, f) {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if recv, name := testident.Method(pass.TypesInfo, call); recv != "" && isAssertion(name) {
				pass.Reportf(call.Pos(), "stdlib assertion t.%s in a file that uses testify; use assert or require throughout the file (go-standards §8.2)", name)
			}
			return true
		})
	}
	return nil, nil
}

// importsTestify reports whether f imports testify's assert or require
// package, under any name.
func importsTestify(pass *analysis.Pass, f *ast.File) bool {
	for _, spec := range f.Imports {
		name := pass.TypesInfo.PkgNameOf(spec)
		if name == nil {
			continue
		}
		switch name.Imported().Path() {
		case testident.AssertPath, testident.RequirePath:
			return true
		}
	}
	return false
}

// isAssertion reports whether name is a testing method that fails the test.
func isAssertion(name string) bool {
	switch name {
	case "Error", "Errorf", "Fatal", "Fatalf", "Fail", "FailNow":
		return true
	default:
		return false
	}
}
```

- [ ] **Step 10: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./analyzers/testifymix/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/testifymix`.

- [ ] **Step 11: Register it, add its fixture, the testify requirement, golden line and RULES rows.**

1. In `tricorder.go`:

   - insert `	"github.com/jacaudi/tricorder/analyzers/testifymix"` directly after the line `	"github.com/jacaudi/tricorder/analyzers/strenumcodec"`
     (in the import block);

   - insert `		testifymix.Analyzer,` directly after the line `		strenumcodec.Analyzer,`
     (in `All()`).

2. Create `e2e/testdata/current/testifymix_test.go`:

```go
package fixture

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMixed(t *testing.T) {
	assert.Equal(t, 4, 2+2)
	if 2+2 != 4 {
		t.Error("a stdlib assertion beside testify")
	}
}
```

   Line 12 is the `t.Error`. Keep the file as it is: it has no loop, no `panic`, no `t.Run` and
   no file write, so later tasks' rules find nothing in it.

3. The fixture module now imports testify, the slice's one new dependency (design §11.1), in
   `e2e/testdata/current/go.mod`. Make these 2 replacements, in this order.

   Replacement 1 of 2. Replace

```

require github.com/spf13/cobra v1.10.2

```

   with

```

require (
	github.com/spf13/cobra v1.10.2
	github.com/stretchr/testify v1.12.1
)

```

   Replacement 2 of 2. Replace

```
	github.com/spf13/pflag v1.0.9 // indirect
)
```

   with

```
	github.com/spf13/pflag v1.0.9 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
)
```

   Then let `go mod tidy` write `go.sum`. Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go -C e2e/testdata/current mod tidy
rtk proxy git diff --numstat e2e/testdata/current/go.mod e2e/testdata/current/go.sum
```
Expected: `go mod tidy` prints nothing, or only `go: downloading …` lines (it needs the
network once), and leaves `go.mod` as you wrote it. Then `git diff --numstat` prints
`5	1	e2e/testdata/current/go.mod` and `4	0	e2e/testdata/current/go.sum`.
Never edit `go.sum` by hand.

4. Replace the whole of `e2e/testdata/current/expected.txt` with:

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
integtag: x_integration_test.go:1
libpanic: libpanic.go:5
newval: gated.go:7
nogoinctor: ctor.go:8
persistflag: persistflag.go:7
secretfield: secretfield.go:6
sprintfbytes: gated.go:11
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
testifymix: testifymix_test.go:12
tlsfloor: net.go:10
```

5. In `RULES.md`, insert this row directly above the line that starts
   `| <a id="tr-tlsfloor"></a>TR-tlsfloor |`:

```
| <a id="tr-testifymix"></a>TR-testifymix | Stdlib assertion (`t.Error`, `t.Fatal`, `t.Fail` and their variants) in a test file that imports testify's `assert` or `require` | go-standards §8.2; Phase 3 design §7.2 | tricorder `testifymix` | ENFORCED | P3 |
```

6. In `RULES.md`, in the row that starts `| GS-31 |`, replace the text

```
| go-standards §8.2 | — (testifylint only checks testify usage) | GAP | P3 |
```

   with

```
| go-standards §8.2 | tricorder `testifymix` | ENFORCED | P3 |
```

- [ ] **Step 12: Run the gate and check the golden**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.
Run the block exactly as written (Global Constraints, "Reading `task ci`").

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy mkdir -p /tmp/go-tricorder-phase3c
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3c/lint-cache.XXXXXX) bin/custom-gcl run"
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected: `0 issues.` (the self-lint again on a fresh cache: `task lint` reuses a cache keyed on
package sources, so only a fresh one proves the new code runs on every package), then
`218 e2e/testdata/upstream/expected.txt`. `testifymix` fires on no upstream fixture: none imports testify. If `task ci` fails in `TestUpstreamCatalogueMatchesExpected`, apply the Global Constraints' failure rule.

- [ ] **Step 13: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy bash /tmp/go-tricorder-phase3c/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c testifymix benchloop
```
Expected: three lines ending `testifymix=0 benchloop=0`, for stormglass, fleet-cli and diyddns.
None of the three imports testify, so this proves only that `testifymix` is silent without it;
`benchloop`'s counts are those of `main` before this slice.

- [ ] **Step 14: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy git add internal/testident analyzers/testifymix analyzers/benchloop tricorder.go e2e/testdata/current/testifymix_test.go e2e/testdata/current/go.mod e2e/testdata/current/go.sum e2e/testdata/current/expected.txt RULES.md
rtk proxy git commit -m "feat(testifymix): report stdlib assertions in test files that use testify" -m "Phase 3 design 7.2, D110, D112, D114 and D115: in a test file that imports testify assert or require, a call to Error, Errorf, Fatal, Fatalf, Fail or FailNow on a testing.T, B, F or TB is reported. The new internal/testident (design 7.0) resolves the method through go/types and decides the receiver from the static type of the receiver expression: an alias, a method expression, an interface or a struct that embeds testing.TB and a type parameter constrained by it count; a struct that embeds a pointer to testing.T, B or F does not (D115). It also holds IsPtr, which benchloop now calls in place of its own copy of the check (D114), and the two testify package paths. The current fixture module gains github.com/stretchr/testify v1.12.1, test-only. GS-31 now ENFORCED. Churn: testifymix 0, 0, 0 (none of the three corpora imports testify); benchloop unchanged at 0, 0, 0." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(testifymix): report stdlib assertions in test files that use testify`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 5: `testrelpath` (design §7.3, D112; GS-29)

**Files:**
- Create: `analyzers/testrelpath/doc.go`, `analyzers/testrelpath/testrelpath.go`, `analyzers/testrelpath/testrelpath_test.go`, `analyzers/testrelpath/testdata/a/go.mod`, `analyzers/testrelpath/testdata/a/a.go`, `analyzers/testrelpath/testdata/a/a_test.go`, `analyzers/testrelpath/testdata/a/gen_test.go`, `e2e/testdata/current/testrelpath_test.go`
- Modify: `tricorder.go`, `e2e/testdata/current/expected.txt`, `RULES.md`

**Interfaces:**
- Consumes:
  - `objident.PkgFunc(info *types.Info, call *ast.CallExpr, path string) string` (Task 1): the
    name of the package-level function of package `path` that `call` invokes, or `""`.
  - `testident.Method(info *types.Info, call *ast.CallExpr) (recv testident.Receiver, name string)`
    (Task 4): `recv` is `""` unless `call` is a method of package `testing` on a `testing.T`,
    `B`, `F` or `TB`.
  - `constident.String(info *types.Info, e ast.Expr) (string, bool)`.
  - `scope.TestFiles(pass *analysis.Pass) []*ast.File` (Task 3): the pass's `_test.go` files,
    generated files excluded.
- Produces: `testrelpath.Analyzer` (name `testrelpath`).

- [ ] **Step 1: Write the failing test.**

Create `analyzers/testrelpath/testrelpath_test.go`:

```go
package testrelpath_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/testrelpath"
)

func TestTestrelpath(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), testrelpath.Analyzer, "./...")
}
```

The fixture is a module on the real standard library (design D91). Create
`analyzers/testrelpath/testdata/a/go.mod`:

```
module a

go 1.26
```

Create `analyzers/testrelpath/testdata/a/a.go`, a non-test file: the rule skips it, and it holds the helpers the
test file calls:

```go
package a

import "os"

// A non-test file is not checked.
func write() error {
	return os.WriteFile("out.txt", nil, 0o644)
}

func pair() (string, string) { return "old", "new" }

func triple() (string, int, os.FileMode) { return "log", os.O_CREATE, 0o644 }

func name() string { return "name" }

// Remove and Join share a name with the functions the rule checks.
func Remove(name string) error { return nil }

func Join(elem ...string) string { return "joined" }
```

Create `analyzers/testrelpath/testdata/a/a_test.go`. The first pattern is the whole message. `<q>` is the path as
written, or the `Join` result, before it is cleaned (design D112):

```go
package a

import (
	"io/ioutil"
	"os"
	"path"
	"path/filepath"
	"testing"
)

const outName = "const.txt"

type fileName string

const typedName fileName = "typed.txt"

type store struct{}

func (store) WriteFile(name string, data []byte, perm os.FileMode) error { return nil }

func (store) Create(name string) error { return nil }

func TestCheckedFunctions(t *testing.T) {
	_ = os.WriteFile("out.txt", nil, 0o644)                   // want `test writes to relative path "out\.txt"; use t\.TempDir\(\) \(go-standards §8\.1\)`
	_, _ = os.Create("create.txt")                            // want `test writes to relative path "create\.txt"`
	_ = os.Mkdir("dir", 0o755)                                // want `test writes to relative path "dir"`
	_ = os.MkdirAll("a/b", 0o755)                             // want `test writes to relative path "a/b"`
	_ = os.Remove("gone")                                     // want `test writes to relative path "gone"`
	_ = os.RemoveAll("tree")                                  // want `test writes to relative path "tree"`
	_ = os.Rename("old", "new")                               // want `test writes to relative path "old"` `test writes to relative path "new"`
	_ = os.Symlink("target", "link")                          // want `test writes to relative path "link"`
	_ = os.Rename(filepath.Join(t.TempDir(), "old"), "moved") // want `test writes to relative path "moved"`
	_ = os.Rename("taken", filepath.Join(t.TempDir(), "new")) // want `test writes to relative path "taken"`
}

func TestOpenFileFlags(t *testing.T) {
	_, _ = os.OpenFile("wronly", os.O_WRONLY, 0o644)               // want `test writes to relative path "wronly"`
	_, _ = os.OpenFile("rdwr", os.O_RDWR, 0o644)                   // want `test writes to relative path "rdwr"`
	_, _ = os.OpenFile("create", os.O_CREATE, 0o644)               // want `test writes to relative path "create"`
	_, _ = os.OpenFile("append", os.O_APPEND, 0o644)               // want `test writes to relative path "append"`
	_, _ = os.OpenFile("trunc", os.O_TRUNC, 0o644)                 // want `test writes to relative path "trunc"`
	_, _ = os.OpenFile("both", os.O_CREATE|os.O_EXCL|os.O_RDWR, 0) // want `test writes to relative path "both"`
	_, _ = os.OpenFile("read", os.O_RDONLY, 0)
	_, _ = os.OpenFile("excl", os.O_EXCL, 0)
	_, _ = os.OpenFile("sync", os.O_SYNC, 0)
	flag := os.O_CREATE
	_, _ = os.OpenFile("variable-flag", flag, 0o644)
	_, _ = os.OpenFile(triple())
}

func TestPathForms(t *testing.T) {
	_, _ = os.Create(outName)                                  // want `test writes to relative path "const\.txt"`
	_, _ = os.Create(string(typedName))                        // want `test writes to relative path "typed\.txt"`
	_, _ = os.Create(("paren.txt"))                            // want `test writes to relative path "paren\.txt"`
	_, _ = os.Create("con" + "cat.txt")                        // want `test writes to relative path "concat\.txt"`
	_, _ = os.Create("./dot.txt")                              // want `test writes to relative path "\./dot\.txt"`
	_ = os.RemoveAll(".")                                      // want `test writes to relative path "\."`
	_, _ = os.Create("../testdata/up.txt")                     // want `test writes to relative path "\.\./testdata/up\.txt"`
	_, _ = os.Create("testdata/../escaped.txt")                // want `test writes to relative path "testdata/\.\./escaped\.txt"`
	_, _ = os.Create("sub/testdata/x.txt")                     // want `test writes to relative path "sub/testdata/x\.txt"`
	_, _ = os.Create("testdatax")                              // want `test writes to relative path "testdatax"`
	_, _ = os.Create(filepath.Join("out", "joined.txt"))       // want `test writes to relative path "out/joined\.txt"`
	_, _ = os.Create(path.Join("out", "slash.txt"))            // want `test writes to relative path "out/slash\.txt"`
	_, _ = os.Create((filepath.Join("out", outName)))          // want `test writes to relative path "out/const\.txt"`
	_, _ = os.Create(filepath.Join("testdata", "..", "x.txt")) // want `test writes to relative path "x\.txt"`
	_ = os.WriteFile(
		"multi.txt", // want `test writes to relative path "multi\.txt"`
		nil,
		0o644,
	)
}

func TestNotRelativeWrites(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "x.txt"), nil, 0o644)
	_ = os.WriteFile(dir+"/x.txt", nil, 0o644)
	_ = os.WriteFile("out-"+name(), nil, 0o644)
	_ = os.WriteFile(filepath.Join("out", name()), nil, 0o644)
	_ = os.WriteFile(filepath.Join(filepath.Join("a", "b"), "c"), nil, 0o644)
	_ = os.WriteFile("/abs/out.txt", nil, 0o644)
	_ = os.WriteFile(filepath.Join("/abs", "out.txt"), nil, 0o644)
	_ = os.Symlink("relative-target", filepath.Join(dir, "link"))
	_ = os.Rename(pair())
	_, _ = os.Open("in.txt")
	_, _ = os.ReadFile("in.txt")
	_, _ = os.Stat("in.txt")
	_ = store{}.WriteFile("out.txt", nil, 0o644)
	_ = store{}.Create("out.txt")
	_ = Remove("same-name-in-this-package.txt")
	_ = os.WriteFile(Join("out", "x.txt"), nil, 0o644)
	_ = os.WriteFile(filepath.Clean("out/clean.txt"), nil, 0o644)
	_ = os.WriteFile(path.Base("out/base.txt"), nil, 0o644)
	_ = ioutil.WriteFile("ioutil.txt", nil, 0o644)
	create := os.Create
	_, _ = create("through-a-variable.txt")
}

func TestTestdataIsExempt(t *testing.T) {
	_ = os.MkdirAll("testdata", 0o755)
	_ = os.WriteFile("testdata/golden.txt", nil, 0o644)
	_ = os.WriteFile("./testdata/golden.txt", nil, 0o644)
	_ = os.WriteFile(filepath.Join("testdata", "golden.txt"), nil, 0o644)
	_ = os.WriteFile(path.Join("testdata", "sub", "golden.txt"), nil, 0o644)
}

func TestRootMethods(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	_, _ = root.Create("out.txt")
	_ = root.Mkdir("dir", 0o755)
	_ = root.Remove("gone")
	_, _ = root.OpenFile("log", os.O_CREATE, 0o644)
	_ = err.Error() // error's method belongs to no package
}

func TestChdir(t *testing.T) {
	t.Chdir(t.TempDir())
	_ = os.WriteFile("out.txt", nil, 0o644)
}

func TestChdirAfterTheWrite(t *testing.T) {
	_ = os.WriteFile("out.txt", nil, 0o644)
	t.Chdir(t.TempDir())
}

func TestChdirInALiteral(t *testing.T) {
	t.Run("sub", func(t *testing.T) { t.Chdir(t.TempDir()) })
	_ = os.WriteFile("out.txt", nil, 0o644)
}

func TestWriteInALiteral(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Run("sub", func(t *testing.T) {
		_ = os.WriteFile("out.txt", nil, 0o644)
	})
}

func BenchmarkChdir(b *testing.B) {
	b.Chdir(b.TempDir())
	_ = os.WriteFile("out.txt", nil, 0o644)
}

func FuzzChdir(f *testing.F) {
	f.Chdir(f.TempDir())
	_ = os.WriteFile("out.txt", nil, 0o644)
}

func chdirHelper(tb testing.TB) {
	tb.Chdir(tb.TempDir())
	_ = os.WriteFile("out.txt", nil, 0o644)
}

func TestOsChdirIsNotExempt(t *testing.T) {
	_ = os.Chdir(t.TempDir())
	_ = os.WriteFile("os-chdir.txt", nil, 0o644) // want `test writes to relative path "os-chdir\.txt"`
}

type suite struct{ *testing.T }

// A Chdir reached through a struct that embeds *testing.T is not recognised
// (design D115), so the function is not exempt and the write is reported.
func TestChdirThroughAWrapper(t *testing.T) {
	s := suite{t}
	s.Chdir(s.TempDir())
	_ = os.WriteFile("wrapped.txt", nil, 0o644) // want `test writes to relative path "wrapped\.txt"`
}

func TestLiteralWithoutChdir(t *testing.T) {
	t.Run("sub", func(t *testing.T) {
		_ = os.WriteFile("literal.txt", nil, 0o644) // want `test writes to relative path "literal\.txt"`
	})
}

// A function with no body, one implemented in assembly, has nothing to check.
func implementedElsewhere()

// A helper is judged by its own body, whatever its callers do.
func writeHelper() {
	_ = os.WriteFile("helper.txt", nil, 0o644) // want `test writes to relative path "helper\.txt"`
}

var packageLevel = os.WriteFile("package.txt", nil, 0o644) // want `test writes to relative path "package\.txt"`
```

What the cases prove, by function:
- `TestCheckedFunctions`, `TestOpenFileFlags`: the nine `os` functions and which arguments are
  paths; `OpenFile` only with a constant flag that writes or creates.
- `TestPathForms`: constants, constant expressions and all-constant `Join` calls; the path is
  judged after `filepath.Clean`, so `testdata/../x` is reported and `./testdata/x` is not.
- `TestNotRelativeWrites`: computed paths, absolute paths, reads, a multi-value call
  (`os.Rename(pair())`), methods and functions that only share a name, and a function held in a
  variable.
- `TestRootMethods`: `os.Root`'s methods share the checked names and are not package-level
  functions.
- The `Chdir` cases: a `t.Chdir` anywhere in a function declaration exempts all of it, nested
  literals included; `os.Chdir` does not, and neither does a `Chdir` reached through a struct
  that embeds `*testing.T` (`TestChdirThroughAWrapper`, design D115: the write is reported); a
  helper is judged by its own body; a package-level initializer has no function declaration
  and is checked.

Create `analyzers/testrelpath/testdata/a/gen_test.go`, which the rule must skip:

```go
// Code generated by a tool. DO NOT EDIT.

package a

import (
	"os"
	"testing"
)

// Generated files are skipped.
func TestGenerated(t *testing.T) {
	_ = os.WriteFile("generated.txt", nil, 0o644)
}
```

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./analyzers/testrelpath/
```
Expected: a failure whose output contains `no non-test Go files` and `FAIL`.

- [ ] **Step 3: Implement.**

Create `analyzers/testrelpath/doc.go`:

```go
// Package testrelpath reports a test that writes to a relative path instead
// of a directory from t.TempDir() (go-standards §8.1).
package testrelpath
```

Create `analyzers/testrelpath/testrelpath.go`:

```go
package testrelpath

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/constident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
)

// Analyzer reports tests that write to a constant relative path.
var Analyzer = &analysis.Analyzer{
	Name: "testrelpath",
	Doc:  "reports a test that writes to a constant relative path outside testdata instead of a t.TempDir() directory (go-standards §8.1)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-testrelpath",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.TestFiles(pass) {
		for _, decl := range f.Decls {
			// After t.Chdir a relative path lands in a directory the test
			// owns, so a function that calls it is not checked.
			if fd, ok := decl.(*ast.FuncDecl); ok && fd.Body != nil && callsChdir(pass, fd.Body) {
				continue
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					checkCall(pass, call)
				}
				return true
			})
		}
	}
	return nil, nil
}

// callsChdir reports whether body, nested function literals included, calls
// Chdir on a testing.T, testing.B, testing.F or testing.TB.
func callsChdir(pass *analysis.Pass, body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if recv, name := testident.Method(pass.TypesInfo, call); recv != "" && name == "Chdir" {
				found = true
			}
		}
		return !found
	})
	return found
}

// checkCall reports each path argument of call, a write through a
// package-level function of package os, that is a constant relative path
// outside testdata. A method of the same name, such as (*os.Root).Create, is
// not checked.
func checkCall(pass *analysis.Pass, call *ast.CallExpr) {
	name := objident.PkgFunc(pass.TypesInfo, call, "os")
	args := pathArgs(name)
	if args == nil {
		return // not one of the checked package-level functions of package os
	}
	// The callee, a function since PkgFunc named it, gives the parameter
	// count and, for OpenFile, the analyzed program's package os. A call
	// that passes a multi-value result, os.Rename(pair()), has fewer
	// arguments than parameters, and none of them is a constant path.
	fn, _ := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if len(call.Args) != fn.Signature().Params().Len() {
		return
	}
	if name == "OpenFile" && !opensForWriting(pass.TypesInfo, fn.Pkg(), call.Args[1]) {
		return
	}
	for _, i := range args {
		if p, ok := relativePath(pass.TypesInfo, call.Args[i]); ok {
			pass.Reportf(call.Args[i].Pos(), "test writes to relative path %q; use t.TempDir() (go-standards §8.1)", p)
		}
	}
}

// pathArgs returns the indexes of the arguments that name a path the os
// function writes to: the link for Symlink, both paths for Rename.
func pathArgs(name string) []int {
	switch name {
	case "WriteFile", "Create", "Mkdir", "MkdirAll", "Remove", "RemoveAll", "OpenFile":
		return []int{0}
	case "Rename":
		return []int{0, 1}
	case "Symlink":
		return []int{1}
	default:
		return nil
	}
}

// opensForWriting reports whether flag is a constant that includes a flag
// that opens a file for writing or creates it. The flag values are read from
// the analyzed program's package os, because they differ between operating
// systems.
func opensForWriting(info *types.Info, osPkg *types.Package, flag ast.Expr) bool {
	value := info.Types[flag].Value
	if value == nil {
		return false
	}
	for _, name := range []string{"O_WRONLY", "O_RDWR", "O_CREATE", "O_APPEND", "O_TRUNC"} {
		c, ok := osPkg.Scope().Lookup(name).(*types.Const)
		if ok && constant.Sign(constant.BinaryOp(value, token.AND, c.Val())) != 0 {
			return true
		}
	}
	return false
}

// relativePath returns the path arg denotes when it is a constant string, or
// a filepath.Join or path.Join of constant strings, that is relative and
// does not start in testdata.
func relativePath(info *types.Info, arg ast.Expr) (string, bool) {
	p, ok := constident.String(info, arg)
	if !ok {
		p, ok = joined(info, arg)
	}
	if !ok {
		return "", false
	}
	clean := filepath.Clean(filepath.FromSlash(p))
	if filepath.IsAbs(clean) {
		return "", false
	}
	if first, _, _ := strings.Cut(clean, string(filepath.Separator)); first == "testdata" {
		return "", false
	}
	return p, true
}

// joined returns the result of arg when it is a filepath.Join or path.Join
// call whose arguments are all constant strings.
func joined(info *types.Info, arg ast.Expr) (string, bool) {
	call, ok := ast.Unparen(arg).(*ast.CallExpr)
	if !ok {
		return "", false
	}
	var join func(...string) string
	switch {
	case objident.PkgFunc(info, call, "path/filepath") == "Join":
		join = filepath.Join
	case objident.PkgFunc(info, call, "path") == "Join":
		join = path.Join
	default:
		return "", false
	}
	elems := make([]string, 0, len(call.Args))
	for _, a := range call.Args {
		s, ok := constident.String(info, a)
		if !ok {
			return "", false
		}
		elems = append(elems, s)
	}
	return join(elems...), true
}
```

- [ ] **Step 4: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./analyzers/testrelpath/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/testrelpath`.

- [ ] **Step 5: Register it, add its fixture, golden line and RULES rows.**

1. In `tricorder.go`:

   - insert `	"github.com/jacaudi/tricorder/analyzers/testrelpath"` directly after the line `	"github.com/jacaudi/tricorder/analyzers/testifymix"`
     (in the import block);

   - insert `		testrelpath.Analyzer,` directly after the line `		testifymix.Analyzer,`
     (in `All()`).

2. Create `e2e/testdata/current/testrelpath_test.go`:

```go
package fixture

import (
	"os"
	"testing"
)

func TestRelPath(t *testing.T) {
	if err := os.WriteFile("out.txt", nil, 0o600); err != nil {
		t.Fatal(err)
	}
}
```

   Line 9 is the `os.WriteFile`. Its `t.Fatal` is not in a loop and the file does not import
   testify, so later tasks' rules find nothing in it.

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
integtag: x_integration_test.go:1
libpanic: libpanic.go:5
newval: gated.go:7
nogoinctor: ctor.go:8
persistflag: persistflag.go:7
secretfield: secretfield.go:6
sprintfbytes: gated.go:11
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
testifymix: testifymix_test.go:12
testrelpath: testrelpath_test.go:9
tlsfloor: net.go:10
```

4. In `RULES.md`, insert this row directly above the line that starts
   `| <a id="tr-tlsfloor"></a>TR-tlsfloor |`:

```
| <a id="tr-testrelpath"></a>TR-testrelpath | Test that writes to a constant relative path outside `testdata/` | go-standards §8.1; Phase 3 design §7.3 | tricorder `testrelpath` | ENFORCED | P3 |
```

5. In `RULES.md`, in the row that starts `| GS-29 |`, replace the text

```
| go-standards §8.1 | usetesting (MkdirTemp, CreateTemp, Chdir) | PARTIAL | unscheduled |
```

   with

```
| go-standards §8.1 | usetesting (MkdirTemp, CreateTemp, Chdir); tricorder `testrelpath` — missing: computed relative paths (concatenations and other non-constant forms) | PARTIAL | — |
```

- [ ] **Step 6: Run the gate and check the golden**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.
Run the block exactly as written (Global Constraints, "Reading `task ci`").

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy mkdir -p /tmp/go-tricorder-phase3c
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3c/lint-cache.XXXXXX) bin/custom-gcl run"
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected: `0 issues.` (the self-lint again on a fresh cache: `task lint` reuses a cache keyed on
package sources, so only a fresh one proves the new code runs on every package), then
`218 e2e/testdata/upstream/expected.txt`. `testrelpath` fires on no upstream fixture: no upstream test file writes to a constant relative path. If `task ci` fails in `TestUpstreamCatalogueMatchesExpected`, apply the Global Constraints' failure rule.

- [ ] **Step 7: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy bash /tmp/go-tricorder-phase3c/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c testrelpath
```
Expected: `stormglass … testrelpath=1`, `fleet-cli … testrelpath=0`, `diyddns … testrelpath=0`.
The stormglass hit is `internal/httpserver/capabilities_fixture_test.go:31`, which writes a
fixture for the web client to `../../web/src/types/__fixtures__/capabilities.json` on purpose.

- [ ] **Step 8: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy git add analyzers/testrelpath tricorder.go e2e/testdata/current/testrelpath_test.go e2e/testdata/current/expected.txt RULES.md
rtk proxy git commit -m "feat(testrelpath): report tests that write to a constant relative path" -m "Phase 3 design 7.3 and D112: in a test file, a constant relative path outside testdata that is passed to os.WriteFile, Create, Mkdir, MkdirAll, Remove, RemoveAll, Rename, Symlink, or to OpenFile with a write flag, is reported; so is a filepath.Join or path.Join of constants. Only the package-level os functions are matched, never an os.Root method. The OpenFile flag is tested against the constants of the analyzed program's package os. A function declaration that calls t.Chdir is not checked; a Chdir reached through a struct that embeds a testing type does not count (D115), and a fixture pins that the write is then reported. GS-29 stays PARTIAL: computed paths are not followed. Churn: stormglass 1, fleet-cli 0, diyddns 0; the stormglass hit is a deliberate cross-language fixture write." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(testrelpath): report tests that write to a constant relative path`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 6: `assertreuse` (design §7.4, D110, D112, D114, D115; SR-11)

**Files:**
- Create: `analyzers/assertreuse/doc.go`, `analyzers/assertreuse/assertreuse.go`, `analyzers/assertreuse/assertreuse_test.go`, `analyzers/assertreuse/testdata/src/a/a.go`, `analyzers/assertreuse/testdata/src/a/a_test.go`, `analyzers/assertreuse/testdata/src/a/gen_test.go`, `analyzers/assertreuse/testdata/src/github.com/stretchr/testify/assert/assert.go`, `analyzers/assertreuse/testdata/src/github.com/stretchr/testify/require/require.go`, `e2e/testdata/current/assertreuse_test.go`
- Modify: `tricorder.go`, `e2e/testdata/current/expected.txt`, `RULES.md`

**Interfaces:**
- Consumes:
  - `testident.Method(info *types.Info, call *ast.CallExpr) (recv testident.Receiver, name string)`
    (Task 4): `recv` is `testident.T` and `name` is `"Run"` for a `Run` call whose receiver
    expression is a `testing.T`. A struct that embeds `*testing.T` is not one (design D115).
  - `testident.IsPtr(t types.Type, recv testident.Receiver) bool` (Task 4): whether `t` is a
    pointer to the testing type `recv` names; `IsPtr(t, testident.T)` is true for `*testing.T`.
  - `testident.AssertPath`, `testident.RequirePath` (Task 4): the import paths of testify's two
    assertion packages.
  - `objident.PkgFunc(info *types.Info, call *ast.CallExpr, path string) string` (Task 1): the
    name of the package-level function of package `path` that `call` invokes, or `""`.
  - `varident.SoleValue(info *types.Info, body *ast.BlockStmt, v *types.Var) ast.Expr`: the one
    expression assigned to a variable that `body` declares, or nil.
  - `scope.TestFiles(pass *analysis.Pass) []*ast.File` (Task 3): the pass's `_test.go` files,
    generated files excluded.
- Produces: `assertreuse.Analyzer` (name `assertreuse`).

- [ ] **Step 1: Write the failing test.**

Create `analyzers/assertreuse/assertreuse_test.go`:

```go
package assertreuse_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/assertreuse"
)

func TestAssertreuse(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), assertreuse.Analyzer, "a")
}
```

The testify packages under `testdata/src` are hand-written stubs, not dependencies (design D91).
Create `analyzers/assertreuse/testdata/src/github.com/stretchr/testify/assert/assert.go`:

```go
// Package assert is a minimal stub of github.com/stretchr/testify/assert.
package assert

// TestingT is what the assertions report through.
type TestingT interface {
	Errorf(format string, args ...any)
}

// Assertions binds assertions to one TestingT.
type Assertions struct{ t TestingT }

// New binds assertions to t.
func New(t TestingT) *Assertions { return &Assertions{t: t} }

// Equal asserts that two values are equal.
func Equal(t TestingT, expected, actual any, msgAndArgs ...any) bool { return true }

// True asserts that value is true.
func True(t TestingT, value bool, msgAndArgs ...any) bool { return true }

// Equal asserts that two values are equal.
func (a *Assertions) Equal(expected, actual any, msgAndArgs ...any) bool { return true }

// True asserts that value is true.
func (a *Assertions) True(value bool, msgAndArgs ...any) bool { return true }
```

Create `analyzers/assertreuse/testdata/src/github.com/stretchr/testify/require/require.go`:

```go
// Package require is a minimal stub of github.com/stretchr/testify/require.
package require

// TestingT is what the assertions report through.
type TestingT interface {
	Errorf(format string, args ...any)
	FailNow()
}

// Assertions binds assertions to one TestingT.
type Assertions struct{ t TestingT }

// New binds assertions to t.
func New(t TestingT) *Assertions { return &Assertions{t: t} }

// NoError requires that err is nil.
func NoError(t TestingT, err error, msgAndArgs ...any) {}

// Equal requires that two values are equal.
func Equal(t TestingT, expected, actual any, msgAndArgs ...any) {}

// NoError requires that err is nil.
func (a *Assertions) NoError(err error, msgAndArgs ...any) {}

// Equal requires that two values are equal.
func (a *Assertions) Equal(expected, actual any, msgAndArgs ...any) {}
```

Create `analyzers/assertreuse/testdata/src/a/a.go`, a non-test file: the rule skips it, and it holds the helpers the
test file calls:

```go
package a

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// A non-test file is not checked.
func checkAll(t *testing.T) {
	a := assert.New(t)
	t.Run("sub", func(t *testing.T) {
		a.True(true)
	})
}

type thing struct{}

func (thing) Use() {}

// New shares its name with testify's constructors.
func New(t *testing.T) thing { return thing{} }

func namedCase(a *assert.Assertions) (string, func(*testing.T)) {
	return "named", func(t *testing.T) { a.True(true) }
}
```

Create `analyzers/assertreuse/testdata/src/a/a_test.go`. The first `assert` pattern and the `require` pattern are
the whole messages:

```go
package a

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type holder struct{ a *assert.Assertions }

type runner struct{}

func (runner) Run(name string, f func(t *testing.T)) bool { return true }

func use(*assert.Assertions) {}

func TestAssertReuse(t *testing.T) {
	a := assert.New(t)
	a.True(true)
	t.Run("first", func(t *testing.T) {
		a.True(true) // want `a is bound to the parent test; failures inside this t\.Run are reported against the parent and the subtest shows PASS, so call assert\.New\(t\) inside the closure \(samber testing\)`
		a.Equal(1, 1)
	})
	t.Run("second", func(t *testing.T) {
		a.Equal(1, 1) // want `a is bound to the parent test; failures inside this t\.Run are reported against the parent`
	})
}

func TestRequireReuse(t *testing.T) {
	must := require.New(t)
	t.Run("sub", func(t *testing.T) {
		must.NoError(nil) // want `must is bound to the parent test; a failure inside this t\.Run stops the subtest and the rest of the parent, and is reported against the parent, so call require\.New\(t\) inside the closure \(samber testing\)`
	})
}

func TestBothInOneSubtest(t *testing.T) {
	a, r := assert.New(t), require.New(t)
	t.Run("sub", func(t *testing.T) {
		r.NoError(nil) // want `r is bound to the parent test; a failure inside this t\.Run stops`
		a.True(true)   // want `a is bound to the parent test; failures inside this t\.Run are reported`
	})
}

func TestAssignmentForms(t *testing.T) {
	var declared = assert.New(t)
	var later *assert.Assertions
	later = assert.New(t)
	paren := (assert.New)((t))
	whole := (assert.New(t))
	t.Run("sub", func(t *testing.T) {
		declared.True(true) // want `declared is bound to the parent test`
		later.True(true)    // want `later is bound to the parent test`
		paren.True(true)    // want `paren is bound to the parent test`
		whole.True(true)    // want `whole is bound to the parent test`
	})
}

func TestReferenceForms(t *testing.T) {
	a := assert.New(t)
	t.Run("argument", func(t *testing.T) {
		use(a) // want `a is bound to the parent test`
	})
	t.Run("nested literal", func(t *testing.T) {
		t.Cleanup(func() {
			a.True(true) // want `a is bound to the parent test`
		})
	})
	t.Run("unnamed parameter", func(*testing.T) {
		a.True(true) // want `a is bound to the parent test`
	})
	t.Run("parenthesised literal", (func(t *testing.T) {
		a.True(true) // want `a is bound to the parent test`
	}))
}

// The innermost literal's reference is the first one in both literals; it is
// reported once.
func TestNestedSubtests(t *testing.T) {
	a := assert.New(t)
	t.Run("outer", func(t *testing.T) {
		t.Run("inner", func(t *testing.T) {
			a.True(true) // want `a is bound to the parent test`
		})
	})
}

func TestNestedSubtestsEachReported(t *testing.T) {
	a := assert.New(t)
	t.Run("outer", func(t *testing.T) {
		a.True(true) // want `a is bound to the parent test`
		t.Run("inner", func(t *testing.T) {
			a.True(true) // want `a is bound to the parent test`
		})
	})
}

func TestBoundToAnOuterSubtest(t *testing.T) {
	t.Run("outer", func(t *testing.T) {
		a := assert.New(t)
		a.True(true)
		t.Run("inner", func(t *testing.T) {
			a.True(true) // want `a is bound to the parent test`
		})
	})
}

func helperReuse(t *testing.T) {
	a := assert.New(t)
	t.Run("sub", func(t *testing.T) {
		a.True(true) // want `a is bound to the parent test`
	})
}

func TestOwnBinding(t *testing.T) {
	t.Run("sub", func(t *testing.T) {
		a := assert.New(t)
		a.True(true)
		r := require.New(t)
		r.NoError(nil)
	})
}

func TestReboundInside(t *testing.T) {
	a := assert.New(t)
	t.Run("sub", func(t *testing.T) {
		a = assert.New(t)
		a.True(true)
	})
}

func TestNotAParameter(t *testing.T) {
	local := t
	a := assert.New(local)
	t.Run("sub", func(t *testing.T) {
		a.True(true)
	})
}

// The design names a *testing.T parameter; a testing.TB one is not followed.
func boundToATB(t *testing.T, tb testing.TB) {
	r := require.New(tb)
	t.Run("sub", func(t *testing.T) {
		r.NoError(nil)
	})
}

func benchmarkSubtest(t *testing.T, b *testing.B) {
	a := assert.New(t)
	b.Run("not a testing.T", func(b *testing.B) {
		a.True(true)
	})
}

// A function with no body, one implemented in assembly, has nothing to check.
func implementedElsewhere(t *testing.T)

func TestNotASubtestLiteral(t *testing.T) {
	a := assert.New(t)
	t.Cleanup(func() { a.True(true) })
	go func() { a.True(true) }()
	sub := func(t *testing.T) { a.True(true) }
	t.Run("literal held in a variable", sub)
	t.Run(namedCase(a))
	runner{}.Run("not testing's Run", func(t *testing.T) { a.True(true) })
}

func TestNotTestify(t *testing.T) {
	x := New(t)
	err := errors.New("x")
	msg := err.Error()
	ok := assert.True(t, true)
	t.Run("sub", func(t *testing.T) {
		x.Use()
		_ = msg
		_ = ok
		assert.True(t, true)
	})
}

func TestHeldInAField(t *testing.T) {
	h := holder{}
	h.a = assert.New(t)
	t.Run("sub", func(t *testing.T) {
		h.a.True(true)
	})
}

func BenchmarkRun(b *testing.B) {
	r := require.New(b)
	b.Run("sub", func(b *testing.B) {
		r.NoError(nil)
	})
}

// A test function held in a package-level variable is not followed.
var packageLevel = func(t *testing.T) {
	a := assert.New(t)
	t.Run("sub", func(t *testing.T) {
		a.True(true)
	})
}
```

What the cases prove, by function:
- `TestAssertReuse`, `TestRequireReuse`, `TestBothInOneSubtest`: the two messages, and one
  report per subtest literal, at the first reference in it.
- `TestAssignmentForms`: `:=`, `var x = …`, a later `=`, and parenthesised forms.
- `TestReferenceForms`: a reference as an argument, inside a nested literal, in a literal with
  an unnamed parameter, and in a parenthesised literal.
- `TestNestedSubtests`, `TestNestedSubtestsEachReported`: a position is reported once, and each
  literal's own first reference is reported (design D112).
- `TestBoundToAnOuterSubtest`, `TestOwnBinding`: the binding test is the one whose parameter
  `New` received; a variable bound to the subtest's own `t` is fine.
- `TestReboundInside`, `TestNotAParameter`, `boundToATB`, `TestHeldInAField`, `packageLevel`:
  the shapes design D112 says are not followed.
- `benchmarkSubtest`, `BenchmarkRun`, `TestNotASubtestLiteral`, `TestNotTestify`: a `Run` that
  is not `testing.T`'s, a literal that is not a `Run` argument, a `Run` whose arguments are one
  multi-value call, and functions that only share the name `New`.
- `implementedElsewhere`: a function declaration with no body.

Create `analyzers/assertreuse/testdata/src/a/gen_test.go`, which the rule must skip:

```go
// Code generated by a tool. DO NOT EDIT.

package a

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Generated files are skipped.
func TestGenerated(t *testing.T) {
	a := assert.New(t)
	t.Run("sub", func(t *testing.T) {
		a.True(true)
	})
}
```

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./analyzers/assertreuse/
```
Expected: a failure whose output contains `no non-test Go files` and `FAIL`.

- [ ] **Step 3: Implement.**

Create `analyzers/assertreuse/doc.go`:

```go
// Package assertreuse reports a testify assert.New or require.New value
// bound to a parent test and used inside a t.Run subtest (go-standards §8.2).
package assertreuse
```

Create `analyzers/assertreuse/assertreuse.go`:

```go
package assertreuse

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
	"github.com/jacaudi/tricorder/internal/varident"
)

// Analyzer reports testify assertion objects bound to a parent test and
// used inside a t.Run subtest.
var Analyzer = &analysis.Analyzer{
	Name: "assertreuse",
	Doc:  "reports an assert.New(t) or require.New(t) value bound to a parent test and used inside a t.Run subtest (go-standards §8.2)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-assertreuse",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.TestFiles(pass) {
		for _, decl := range f.Decls {
			if fd, ok := decl.(*ast.FuncDecl); ok && fd.Body != nil {
				checkFunc(pass, fd.Body)
			}
		}
	}
	return nil, nil
}

// checkFunc checks every subtest literal in body, a function declaration's
// body. A reference that is the first one in two nested subtests is reported
// once.
func checkFunc(pass *analysis.Pass, body *ast.BlockStmt) {
	reported := map[token.Pos]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if lit := subtest(pass.TypesInfo, call); lit != nil {
			checkSubtest(pass, body, lit, reported)
		}
		return true
	})
}

// subtest returns the function literal call runs as a subtest: the second
// argument of Run on a testing.T. It returns nil for any other call.
func subtest(info *types.Info, call *ast.CallExpr) *ast.FuncLit {
	recv, name := testident.Method(info, call)
	// t.Run(namedCase()) passes both arguments as one multi-value call.
	if recv != testident.T || name != "Run" || len(call.Args) != 2 {
		return nil
	}
	lit, _ := ast.Unparen(call.Args[1]).(*ast.FuncLit)
	return lit
}

// checkSubtest reports the first reference inside lit to each variable whose
// only assignment in body binds it to a test other than lit's own.
func checkSubtest(pass *analysis.Pass, body *ast.BlockStmt, lit *ast.FuncLit, reported map[token.Pos]bool) {
	own := ownT(pass.TypesInfo, lit)
	seen := map[*types.Var]bool{}
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		v, ok := pass.TypesInfo.Uses[id].(*types.Var)
		if !ok || seen[v] {
			return true
		}
		seen[v] = true
		pkgPath, parent := binding(pass.TypesInfo, varident.SoleValue(pass.TypesInfo, body, v))
		if parent == nil || parent == own || reported[id.Pos()] {
			return true
		}
		reported[id.Pos()] = true
		if pkgPath == testident.RequirePath {
			pass.Reportf(id.Pos(), "%s is bound to the parent test; a failure inside this t.Run stops the subtest and the rest of the parent, and is reported against the parent, so call require.New(t) inside the closure (samber testing)", v.Name())
		} else {
			pass.Reportf(id.Pos(), "%s is bound to the parent test; failures inside this t.Run are reported against the parent and the subtest shows PASS, so call assert.New(t) inside the closure (samber testing)", v.Name())
		}
		return true
	})
}

// ownT returns lit's first parameter, the subtest's own *testing.T, or nil
// when it has no name.
func ownT(info *types.Info, lit *ast.FuncLit) types.Object {
	first := lit.Type.Params.List[0]
	if len(first.Names) == 0 {
		return nil
	}
	return info.Defs[first.Names[0]]
}

// binding returns testify's package path and the parameter p when value is
// assert.New(p) or require.New(p) and p is a *testing.T parameter. Otherwise
// parent is nil. value may be nil.
func binding(info *types.Info, value ast.Expr) (pkgPath string, parent types.Object) {
	call, ok := ast.Unparen(value).(*ast.CallExpr)
	if !ok {
		return "", nil
	}
	pkgPath = newAssertions(info, call)
	if pkgPath == "" {
		return "", nil
	}
	id, ok := ast.Unparen(call.Args[0]).(*ast.Ident)
	if !ok {
		return "", nil
	}
	p, ok := info.Uses[id].(*types.Var)
	if !ok || p.Kind() != types.ParamVar || !testident.IsPtr(p.Type(), testident.T) {
		return "", nil
	}
	return pkgPath, p
}

// newAssertions returns the package path of testify's assert or require when
// call is that package's New function, and "" otherwise.
func newAssertions(info *types.Info, call *ast.CallExpr) string {
	for _, path := range []string{testident.AssertPath, testident.RequirePath} {
		if objident.PkgFunc(info, call, path) == "New" {
			return path
		}
	}
	return ""
}
```

- [ ] **Step 4: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./analyzers/assertreuse/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/assertreuse`.

- [ ] **Step 5: Register it, add its fixture, golden line and RULES rows.**

1. In `tricorder.go`, `assertreuse` sorts first:

   - in the import block, replace the line

```
	"github.com/jacaudi/tricorder/analyzers/benchloop"
```

   with

```
	"github.com/jacaudi/tricorder/analyzers/assertreuse"
	"github.com/jacaudi/tricorder/analyzers/benchloop"
```

   - in `All()`, replace the line

```
		benchloop.Analyzer,
```

   with

```
		assertreuse.Analyzer,
		benchloop.Analyzer,
```

2. Create `e2e/testdata/current/assertreuse_test.go`:

```go
package fixture

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAssertReuse(t *testing.T) {
	a := assert.New(t)
	t.Run("sub", func(t *testing.T) {
		a.True(true)
	})
}
```

   Line 12 is the reference inside the subtest. The file has no stdlib assertion, loop, `panic`
   or file write, so no other test rule finds anything in it. testify is already in
   `e2e/testdata/current/go.mod` (Task 4).

3. Replace the whole of `e2e/testdata/current/expected.txt` with:

```
assertreuse: assertreuse_test.go:12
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
integtag: x_integration_test.go:1
libpanic: libpanic.go:5
newval: gated.go:7
nogoinctor: ctor.go:8
persistflag: persistflag.go:7
secretfield: secretfield.go:6
sprintfbytes: gated.go:11
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
testifymix: testifymix_test.go:12
testrelpath: testrelpath_test.go:9
tlsfloor: net.go:10
```

4. In `RULES.md`, insert this row directly above the line that starts
   `| <a id="tr-benchloop"></a>TR-benchloop |`:

```
| <a id="tr-assertreuse"></a>TR-assertreuse | testify `assert.New(t)` / `require.New(t)` value bound to a parent test and used inside a `t.Run` subtest | samber/cc-skills-golang `testing SKILL.md:121`; go-standards §8.2; Phase 3 design §7.4 | tricorder `assertreuse` | ENFORCED | P3 |
```

5. In `RULES.md`, in the row that starts `| SR-11 |`, replace the text

```
| samber/cc-skills-golang `testing SKILL.md:121` | — (planned P3 test rule) | GAP | P3 |
```

   with

```
| samber/cc-skills-golang `testing SKILL.md:121` | tricorder `assertreuse` | ENFORCED | P3 |
```

- [ ] **Step 6: Run the gate and check the golden**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.
Run the block exactly as written (Global Constraints, "Reading `task ci`").

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy mkdir -p /tmp/go-tricorder-phase3c
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3c/lint-cache.XXXXXX) bin/custom-gcl run"
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected: `0 issues.` (the self-lint again on a fresh cache: `task lint` reuses a cache keyed on
package sources, so only a fresh one proves the new code runs on every package), then
`218 e2e/testdata/upstream/expected.txt`. `assertreuse` fires on no upstream fixture: none calls `assert.New` or `require.New`. If `task ci` fails in `TestUpstreamCatalogueMatchesExpected`, apply the Global Constraints' failure rule.

- [ ] **Step 7: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy bash /tmp/go-tricorder-phase3c/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c assertreuse
```
Expected: three lines ending `assertreuse=0`, for stormglass, fleet-cli and diyddns. None of the
three imports testify.

- [ ] **Step 8: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy git add analyzers/assertreuse tricorder.go e2e/testdata/current/assertreuse_test.go e2e/testdata/current/expected.txt RULES.md
rtk proxy git commit -m "feat(assertreuse): report a parent-bound testify assertion object used in a subtest" -m "Phase 3 design 7.4, D110, D112, D114 and D115: a local variable whose only assignment is assert.New or require.New on a *testing.T parameter is reported at its first reference inside each t.Run function literal whose own parameter is another test. The variable is followed with varident.SoleValue, so one assigned again is not; only function declarations are walked; a position is reported once. The parameter is checked with testident.IsPtr and the Run call with testident.Method, so a Run through a struct that embeds *testing.T is not followed (D115). SR-11 now ENFORCED. Churn: stormglass 0, fleet-cli 0, diyddns 0; none of the three imports testify." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(assertreuse): report a parent-bound testify assertion object used in a subtest`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 7: `fatalloop` (design §7.5, D69, D110, D112, D115, D117; UP-117)

**Files:**
- Create: `analyzers/fatalloop/doc.go`, `analyzers/fatalloop/fatalloop.go`, `analyzers/fatalloop/fatalloop_test.go`, `analyzers/fatalloop/testdata/src/a/a.go`, `analyzers/fatalloop/testdata/src/a/a_test.go`, `analyzers/fatalloop/testdata/src/a/unformatted_test.go`, `analyzers/fatalloop/testdata/src/a/gen_test.go`, `analyzers/fatalloop/testdata/src/github.com/stretchr/testify/require/require.go`, `e2e/testdata/current/fatalloop_test.go`
- Modify: `tricorder.go`, `e2e/testdata/current/expected.txt`, `e2e/testdata/upstream/expected.txt` (by `-update` only), `RULES.md`

**Interfaces:**
- Consumes:
  - `testident.Method(info *types.Info, call *ast.CallExpr) (recv testident.Receiver, name string)`
    (Task 4): `recv` is `testident.T`, `testident.B`, `testident.F` or `testident.TB` for a method
    of package `testing` called on one of those types, and `""` otherwise. A struct that
    embeds `*testing.T` is not one of them (design D115).
  - `scope.TestFiles(pass *analysis.Pass) []*ast.File` (Task 3): the pass's `_test.go` files,
    generated files excluded.
- Produces: `fatalloop.Analyzer` (name `fatalloop`).

- [ ] **Step 1: Write the failing test.**

Create `analyzers/fatalloop/fatalloop_test.go`:

```go
package fatalloop_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/fatalloop"
)

func TestFatalloop(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), fatalloop.Analyzer, "a")
}
```

The rule ignores testify's `require` (design §7.5), so the fixture needs it. The package under
`testdata/src` is a hand-written stub, not a dependency (design D91). Create
`analyzers/fatalloop/testdata/src/github.com/stretchr/testify/require/require.go`:

```go
// Package require is a minimal stub of github.com/stretchr/testify/require.
package require

// TestingT is what the assertions report through.
type TestingT interface {
	Errorf(format string, args ...any)
	FailNow()
}

// Assertions binds assertions to one TestingT.
type Assertions struct{ t TestingT }

// New binds assertions to t.
func New(t TestingT) *Assertions { return &Assertions{t: t} }

// NoError requires that err is nil.
func NoError(t TestingT, err error, msgAndArgs ...any) {}

// Equal requires that two values are equal.
func Equal(t TestingT, expected, actual any, msgAndArgs ...any) {}

// NoError requires that err is nil.
func (a *Assertions) NoError(err error, msgAndArgs ...any) {}

// Equal requires that two values are equal.
func (a *Assertions) Equal(expected, actual any, msgAndArgs ...any) {}
```

Create `analyzers/fatalloop/testdata/src/a/a.go`, a non-test file: the rule skips it, and it holds the helpers the
test files call:

```go
package a

import (
	"errors"
	"testing"
)

var errSentinel = errors.New("sentinel")

// A non-test file is not checked.
func checkAll(t *testing.T, cases []int) {
	for _, c := range cases {
		if c < 0 {
			t.Fatal("negative")
		}
	}
}

type caseT struct{ in, want int }

type myErr struct{}

func (*myErr) Error() string { return "" }

type result struct{ err error }

type recorder struct{}

func (recorder) Fatal(args ...any) {}

func cases() []caseT { return nil }

func double(n int) int { return 2 * n }

func load() error { return nil }

func loadTyped() *myErr { return nil }

func loadResult() result { return result{} }
```

Create `analyzers/fatalloop/testdata/src/a/a_test.go`. The first pattern is the whole message; it prints `t.`
whatever the receiver is named:

```go
package a

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRangeLoop(t *testing.T) {
	for _, tc := range cases() {
		if got := double(tc.in); got != tc.want {
			t.Fatalf("double(%d) = %d, want %d", tc.in, got, tc.want) // want `t\.Fatalf in a loop stops at the first failing case; use t\.Error and continue, or a t\.Run subtest \(Go test comments: keep going\)`
		}
	}
}

func TestForLoop(t *testing.T) {
	for i := 0; i < 3; i++ {
		t.Fatal("x") // want `t\.Fatal in a loop stops at the first failing case`
	}
}

func TestBareLoop(t *testing.T) {
	for {
		t.FailNow() // want `t\.FailNow in a loop stops at the first failing case`
	}
}

func TestCallForms(t *testing.T) {
	for range 3 {
		(t.Fatal)("x") // want `t\.Fatal in a loop stops at the first failing case`
		t.Fatal(       // want `t\.Fatal in a loop stops at the first failing case`
			"reported where the call starts",
		)
		defer t.Fatal("x") // want `t\.Fatal in a loop stops at the first failing case`
	}
}

func TestNestedStatements(t *testing.T) {
	for i := range 3 {
		switch i {
		case 0:
			t.Fatal("x") // want `t\.Fatal in a loop stops at the first failing case`
		}
		{
			t.Fatal("x") // want `t\.Fatal in a loop stops at the first failing case`
		}
		for range 2 {
			t.Fatal("x") // want `t\.Fatal in a loop stops at the first failing case`
		}
	}
}

func TestLoopInsideALiteral(t *testing.T) {
	t.Run("sub", func(t *testing.T) {
		for range 3 {
			t.Fatal("x") // want `t\.Fatal in a loop stops at the first failing case`
		}
	})
}

func helperLoop(tb testing.TB) {
	for range 3 {
		tb.Fatal("x") // want `t\.Fatal in a loop stops at the first failing case`
	}
}

// The known false positive: a poll loop that fails on timeout.
func TestPollLoop(t *testing.T) {
	deadline := time.Now().Add(time.Second)
	for {
		if time.Now().After(deadline) {
			t.Fatal("timeout") // want `t\.Fatal in a loop stops at the first failing case`
		}
	}
}

func TestSetupShape(t *testing.T) {
	for range 3 {
		err := load()
		if err != nil {
			t.Fatal(err)
		}
		if err := load(); err != nil {
			t.Fatalf("load: %v", err)
		}
		if (err) != (nil) {
			t.FailNow()
		}
		if err != nil {
			t.Log("more than one statement")
			t.Fatal(err)
		}
		// An else-if is an if statement of its own, so its body is the setup
		// shape too (design D117); a plain else is not.
		if double(1) == 2 {
			t.Log("x")
		} else if err != nil {
			t.Fatal(err)
		}
	}
}

func TestNotTheSetupShape(t *testing.T) {
	for range 3 {
		err := load()
		if nil != err {
			t.Fatal(err) // want `t\.Fatal in a loop stops at the first failing case`
		}
		if err == nil {
			t.Fatal("x") // want `t\.Fatal in a loop stops at the first failing case`
		}
		if err != errSentinel {
			t.Fatal(err) // want `t\.Fatal in a loop stops at the first failing case`
		}
		if err != nil && double(1) == 2 {
			t.Fatal(err) // want `t\.Fatal in a loop stops at the first failing case`
		}
		if err != nil {
			t.Log(err)
		} else {
			t.Fatal("x") // want `t\.Fatal in a loop stops at the first failing case`
		}
		if err != nil {
			{
				t.Fatal(err) // want `t\.Fatal in a loop stops at the first failing case`
			}
		}
		if err != nil {
			if double(1) == 2 {
				t.Fatal(err) // want `t\.Fatal in a loop stops at the first failing case`
			}
		}
		if err != nil {
			defer t.Fatal(err) // want `t\.Fatal in a loop stops at the first failing case`
		}
		if typed := loadTyped(); typed != nil {
			t.Fatal(typed) // want `t\.Fatal in a loop stops at the first failing case`
		}
		if res := loadResult(); res.err != nil {
			t.Fatal(res.err) // want `t\.Fatal in a loop stops at the first failing case`
		}
		if got := double(1); got != 2 {
			t.Fatal(got) // want `t\.Fatal in a loop stops at the first failing case`
		}
	}
}

func TestSetupShapeAroundTheLoop(t *testing.T) {
	err := load()
	if err != nil {
		for range 3 {
			t.Fatal(err) // want `t\.Fatal in a loop stops at the first failing case`
		}
	}
}

func TestLiteralIsABoundary(t *testing.T) {
	for _, tc := range cases() {
		t.Run("sub", func(t *testing.T) {
			t.Fatal(tc.in)
		})
		go func() {
			t.Fatal("x")
		}()
		check := func() {
			t.FailNow()
		}
		check()
	}
}

func TestNotInALoop(t *testing.T) {
	t.Fatal("x")
	if double(1) != 2 {
		t.Fatalf("%d", 1)
	}
}

func TestOtherMethods(t *testing.T) {
	for range 3 {
		t.Error("x")
		t.Errorf("%d", 1)
		t.Fail()
		t.Log("x")
		t.Skip("x")
		recorder{}.Fatal("x")
		require.NoError(t, load())
		require.New(t).NoError(load())
	}
}

func BenchmarkLoop(b *testing.B) {
	for b.Loop() {
		b.Fatal("x")
	}
}

func FuzzLoop(f *testing.F) {
	for range 3 {
		f.Fatal("x")
	}
}

// A function with no body, one implemented in assembly, has nothing to check.
func implementedElsewhere(t *testing.T)
```

What the cases prove, by function:
- `TestRangeLoop`, `TestForLoop`, `TestBareLoop`, `TestCallForms`, `TestNestedStatements`: the
  three methods, in `for` and `range` loops, through nested statements and inner loops.
- `TestLoopInsideALiteral`, `helperLoop`: a loop inside a function literal, and a `testing.TB`
  receiver.
- `TestPollLoop`: the design's known false positive, which is reported.
- `TestSetupShape`, `TestNotTheSetupShape`, `TestSetupShapeAroundTheLoop`: the exemption is
  exactly `if <ident> != nil` with an identifier of type `error` and the call directly in that
  body (design D112). An `else if err != nil` is an `if` statement of its own, so its body is
  exempt too (design D117). `nil != err`, a plain `else` branch, a nested block, a compound
  condition, a selector and a concrete error type are all reported.
- `TestLiteralIsABoundary`: a `t.Run` closure, a goroutine and a helper literal declared in a
  loop are not in that loop.
- `TestNotInALoop`, `TestOtherMethods`, `BenchmarkLoop`, `FuzzLoop`: nothing outside a loop,
  no other method, and no `*testing.B` or `*testing.F` receiver.
- `implementedElsewhere`: a function declaration with no body.

Create `analyzers/fatalloop/testdata/src/a/unformatted_test.go`. It is deliberately **not** gofmt-formatted: gofmt
removes the parentheses around an `if` condition, and the case needs them. Type it exactly, and
do not let an editor reformat it (`task fmt:check` skips `testdata`):

```go
package a

import "testing"

// gofmt removes the parentheses around an if condition, so this file is
// deliberately not gofmt-formatted: do not format it.
func TestParenthesisedCondition(t *testing.T) {
	for range 3 {
		err := load()
		if (err != nil) {
			t.Fatal(err)
		}
	}
}
```

Create `analyzers/fatalloop/testdata/src/a/gen_test.go`, which the rule must skip:

```go
// Code generated by a tool. DO NOT EDIT.

package a

import "testing"

// Generated files are skipped.
func TestGenerated(t *testing.T) {
	for range 3 {
		t.Fatal("x")
	}
}
```

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./analyzers/fatalloop/
```
Expected: a failure whose output contains `no non-test Go files` and `FAIL`.

- [ ] **Step 3: Implement.**

Create `analyzers/fatalloop/doc.go`:

```go
// Package fatalloop reports t.Fatal, t.Fatalf and t.FailNow in a test loop
// that is not a t.Run subtest (Go test comments: keep going).
package fatalloop
```

Create `analyzers/fatalloop/fatalloop.go`:

```go
package fatalloop

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
)

// Analyzer reports t.Fatal, t.Fatalf and t.FailNow called in a loop.
var Analyzer = &analysis.Analyzer{
	Name: "fatalloop",
	Doc:  "reports t.Fatal, t.Fatalf or t.FailNow in a loop outside a t.Run subtest, except the if err != nil setup shape (Go test comments: keep going)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-fatalloop",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.TestFiles(pass) {
		ast.PreorderStack(f, nil, func(n ast.Node, stack []ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			recv, name := testident.Method(pass.TypesInfo, call)
			if (recv != testident.T && recv != testident.TB) || !stopsTest(name) {
				return true
			}
			if inLoop(stack) && !isSetup(pass.TypesInfo, stack) {
				pass.Reportf(call.Pos(), "t.%s in a loop stops at the first failing case; use t.Error and continue, or a t.Run subtest (Go test comments: keep going)", name)
			}
			return true
		})
	}
	return nil, nil
}

// stopsTest reports whether name is a testing method that stops the test.
func stopsTest(name string) bool {
	switch name {
	case "Fatal", "Fatalf", "FailNow":
		return true
	default:
		return false
	}
}

// inLoop reports whether a node under stack is in a for or range statement
// of its own function. A function literal is a boundary: a t.Run closure, a
// goroutine or a helper declared in a loop is not in that loop.
func inLoop(stack []ast.Node) bool {
	for _, n := range slices.Backward(stack) {
		switch n.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			return true
		case *ast.FuncLit:
			return false
		}
	}
	return false
}

// isSetup reports whether the call under stack has the setup shape: it is a
// statement directly in the body of an if whose condition is <ident> != nil,
// where <ident> has type error. stack is the call's ancestors inside a loop,
// so it holds at least a file, a function, its body and the loop.
func isSetup(info *types.Info, stack []ast.Node) bool {
	n := len(stack)
	_, isStmt := stack[n-1].(*ast.ExprStmt)
	body, isBlock := stack[n-2].(*ast.BlockStmt)
	ifStmt, isIf := stack[n-3].(*ast.IfStmt)
	if !isStmt || !isBlock || !isIf || ifStmt.Body != body {
		return false
	}
	cond, ok := ast.Unparen(ifStmt.Cond).(*ast.BinaryExpr)
	if !ok || cond.Op != token.NEQ {
		return false
	}
	id, ok := ast.Unparen(cond.X).(*ast.Ident)
	if !ok || !info.Types[cond.Y].IsNil() {
		return false
	}
	return types.Identical(info.TypeOf(id), types.Universe.Lookup("error").Type())
}
```

- [ ] **Step 4: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./analyzers/fatalloop/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/fatalloop`.

- [ ] **Step 5: Register it, add its fixture, golden lines and RULES rows.**

1. In `tricorder.go`:

   - insert `	"github.com/jacaudi/tricorder/analyzers/fatalloop"` directly after the line `	"github.com/jacaudi/tricorder/analyzers/enumtext"`
     (in the import block);

   - insert `		fatalloop.Analyzer,` directly after the line `		enumtext.Analyzer,`
     (in `All()`).

2. Create `e2e/testdata/current/fatalloop_test.go`:

```go
package fixture

import "testing"

func TestFatalLoop(t *testing.T) {
	for _, n := range []int{1, 2} {
		if n < 0 {
			t.Fatal("negative")
		}
	}
}
```

   Line 8 is the `t.Fatal` in the loop. The file does not import testify and has no `panic`,
   subtest or file write, so no other test rule finds anything in it.

3. Replace the whole of `e2e/testdata/current/expected.txt` with:

```
assertreuse: assertreuse_test.go:12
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
fatalloop: fatalloop_test.go:8
flagname: flagname.go:7
httptimeout: net.go:9
integtag: x_integration_test.go:1
libpanic: libpanic.go:5
newval: gated.go:7
nogoinctor: ctor.go:8
persistflag: persistflag.go:7
secretfield: secretfield.go:6
sprintfbytes: gated.go:11
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
testifymix: testifymix_test.go:12
testrelpath: testrelpath_test.go:9
tlsfloor: net.go:10
```

4. In `RULES.md`, insert this row directly above the line that starts
   `| <a id="tr-flagname"></a>TR-flagname |`:

```
| <a id="tr-fatalloop"></a>TR-fatalloop | `t.Fatal`, `t.Fatalf` or `t.FailNow` in a loop outside a `t.Run` subtest, except the `if err != nil` setup shape | TC#keep-going, GD#keep-going, GB#terror-vs-tfatal; go-standards §8.1; D69; Phase 3 design §7.5 | tricorder `fatalloop` | ENFORCED | P3 |
```

5. In `RULES.md`, in the row that starts `| UP-117 |`, replace the text

```
| TC#keep-going, GD#keep-going, GB#terror-vs-tfatal | — (`t.Fatal` in a non-subtest loop) | GAP | P3 |
```

   with

```
| TC#keep-going, GD#keep-going, GB#terror-vs-tfatal | tricorder `fatalloop` — missing: `if err != nil { t.Fatal }` inside an assertion loop, which is statically indistinguishable from setup (P5) | PARTIAL | P5 |
```

6. Regenerate the upstream golden:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
```
Expected: the last line starts with `ok  	github.com/jacaudi/tricorder/e2e`, and the block exits 0.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected:
- the diff adds exactly this one line and removes none:
  - `+tricorder/fatalloop up117/up117_test.go:17`
- `wc -l` prints `219 e2e/testdata/upstream/expected.txt`.

That line is UP-117's evidence (design §9.1), so it is never suppressed. Any other new line
falls under the Global Constraints' failure rule.

- [ ] **Step 6: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.
Run the block exactly as written (Global Constraints, "Reading `task ci`"). `TestUpstreamStatusMatchesEvidence` passes: UP-117 is
PARTIAL and has a golden line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy mkdir -p /tmp/go-tricorder-phase3c
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3c/lint-cache.XXXXXX) bin/custom-gcl run"
```
Expected: `0 issues.` (the self-lint again on a fresh cache: `task lint` reuses a cache keyed on
package sources, so only a fresh one proves the new code runs on every package).

- [ ] **Step 7: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy bash /tmp/go-tricorder-phase3c/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c fatalloop
```
Expected: `stormglass … fatalloop=18`, `fleet-cli … fatalloop=34`, `diyddns … fatalloop=32`
(the design's syntax-only estimate was 17 / 29 / 33).

- [ ] **Step 8: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy git add analyzers/fatalloop tricorder.go e2e/testdata/current/fatalloop_test.go e2e/testdata/current/expected.txt e2e/testdata/upstream/expected.txt RULES.md
rtk proxy git commit -m "feat(fatalloop): report t.Fatal in a test loop outside a subtest" -m "Phase 3 design 7.5, D69, D110, D112, D115 and D117: Fatal, Fatalf or FailNow on a testing.T or testing.TB is reported when it is in a for or range statement of its own function; a function literal is a boundary, so a t.Run closure is not in the loop. The setup shape is exempt: the call is a statement directly in the body of an if whose condition is an error identifier compared with nil, an else-if included (D117); a plain else is reported. testing.B and testing.F are ignored, and so is a struct that embeds a testing type (D115). UP-117 now PARTIAL: an err guard inside an assertion loop cannot be told from setup (P5). The upstream golden gains 1 line (218 -> 219). Churn: stormglass 18, fleet-cli 34, diyddns 32." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(fatalloop): report t.Fatal in a test loop outside a subtest`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 8: `internal/panicident` and `testpanic` (design §7.0, §7.6, D88, D111; UP-48)

**Files:**
- Create: `internal/panicident/doc.go`, `internal/panicident/panicident.go`, `internal/panicident/panicident_test.go`, `internal/panicident/testdata/a/go.mod`, `internal/panicident/testdata/a/a.go`, `analyzers/testpanic/doc.go`, `analyzers/testpanic/testpanic.go`, `analyzers/testpanic/testpanic_test.go`, `analyzers/testpanic/testdata/a/go.mod`, `analyzers/testpanic/testdata/a/a.go`, `analyzers/testpanic/testdata/a/a_test.go`, `analyzers/testpanic/testdata/a/ext_test.go`, `analyzers/testpanic/testdata/a/gen_test.go`, `analyzers/testpanic/testdata/a/cmd/tool/main.go`, `analyzers/testpanic/testdata/a/cmd/tool/main_test.go`, `e2e/testdata/current/testpanic_test.go`
- Modify: `analyzers/libpanic/libpanic.go`, `analyzers/libpanic/testdata/a/a.go` (lines are only added), `tricorder.go`, `e2e/testdata/current/expected.txt`, `e2e/testdata/upstream/expected.txt` (by `-update` only), `RULES.md`

**Interfaces:**
- Consumes:
  - `objident.Builtin(info *types.Info, call *ast.CallExpr, name string) bool` (Task 1): `call`
    invokes the predeclared function `name`, looking through parentheses around the callee.
  - `scope.TestFiles(pass *analysis.Pass) []*ast.File` (Task 3): the pass's `_test.go` files,
    generated files excluded.
- Produces:
  - in package `github.com/jacaudi/tricorder/internal/panicident`:
    - `panicident.Recovered(info *types.Info, stack []ast.Node) bool`: whether a function around
      a node calls the builtin `recover`. `stack` holds the node's ancestors, outermost first, as
      `ast.PreorderStack` passes them. Every function literal around the node and the function
      declaration around those are checked; a `recover` anywhere in one of their bodies counts,
      nested function literals included. It is the package's only exported name (design D112).
  - `libpanic.Analyzer` reports exactly what it did before; its recover walk is now
    `panicident.Recovered`.
  - `testpanic.Analyzer` (name `testpanic`).

- [ ] **Step 1: Pin `libpanic`'s recover walk before moving it.**

`libpanic`'s fixture gains the cases the walk's move must not change (carried from the slice-3a
review): a package-level recovering literal, a walk that passes through a literal that does not
recover, a sibling literal, shadowed and parenthesised builtins, and a method named `init`. In
`analyzers/libpanic/testdata/a/a.go`, replace the last line

```
func (T) MustGet() int { panic("method Must is exempt") }
```

   with

```
func (T) MustGet() int { panic("method Must is exempt") }

// A package-level literal that recovers its own panic is exempt, with no
// function declaration around it.
var guarded = func(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = errors.New("recovered")
		}
	}()
	if f == nil {
		panic("nil func")
	}
	f()
	return nil
}

// The walk passes through a literal that does not recover to the declaration
// that does.
func Outer() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = errors.New("recovered")
		}
	}()
	func() {
		panic("inner")
	}()
	return nil
}

// A recover in a sibling literal is not in any function around the panic.
var siblings = []func(){
	func() { _ = recover() },
	func() { panic("no recover around this one") }, // want `panic in library code`
}

func shadowedRecover() {
	recover := func() any { return nil }
	_ = recover()
	panic("recover is a local func here") // want `panic in library code`
}

func shadowedPanic() {
	panic := func(string) {}
	panic("a local func, not the builtin")
}

func parenthesised() {
	(panic)("still the builtin") // want `panic in library code`
}

func parenthesisedRecover() {
	defer func() { _ = (recover)() }()
	panic("recovered above")
}

// A method named init is not the package's init function.
func (T) init() {
	panic("a method, not init()") // want `panic in library code`
}
```

- [ ] **Step 2: Run it on the unchanged analyzer**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./analyzers/libpanic/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/libpanic`. The analyzer is not changed yet: these cases
describe what it already does.

- [ ] **Step 3: Write the helper's failing test.**

The helper is tested through a probe analyzer, as `internal/varident` is: at every `panic` call
it reports what `Recovered` returns, and analysistest checks every line. Create
`internal/panicident/panicident_test.go`:

```go
package panicident

import (
	"go/ast"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/internal/objident"
)

// reportPanics reports, at every call to the builtin panic, whether
// Recovered finds a recover in a function around it. analysistest checks
// both.
var reportPanics = &analysis.Analyzer{
	Name: "reportpanics",
	Doc:  "reports each panic call and whether a function around it recovers",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.PreorderStack(f, nil, func(n ast.Node, stack []ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || !objident.Builtin(pass.TypesInfo, call, "panic") {
					return true
				}
				if Recovered(pass.TypesInfo, stack) {
					pass.Reportf(call.Pos(), "panic: recovered")
				} else {
					pass.Reportf(call.Pos(), "panic: not recovered")
				}
				return true
			})
		}
		return nil, nil
	},
}

func TestPanicident(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportPanics, "./...")
}
```

Create `internal/panicident/testdata/a/go.mod`:

```
module a

go 1.26
```

Create `internal/panicident/testdata/a/a.go`:

```go
package a

func plain() {
	panic("x") // want `panic: not recovered`
}

func recoversItself() {
	defer func() { _ = recover() }()
	panic("x") // want `panic: recovered`
}

func recoversDirectly() {
	_ = recover()
	panic("x") // want `panic: recovered`
}

// The deferred literal recovers and panics again: the panic is inside a
// recovering function.
func rethrows() {
	defer func() {
		if r := recover(); r != nil {
			panic(r) // want `panic: recovered`
		}
	}()
}

// The walk passes through a literal that does not recover to the declaration
// that does.
func throughLiteral() {
	defer func() { _ = recover() }()
	func() {
		func() {
			panic("x") // want `panic: recovered`
		}()
	}()
}

// The walk stops at the declaration: a recover in another function does not
// count.
func otherFunction() {
	panic("x") // want `panic: not recovered`
}

// A recover in a sibling literal is not in any function around the panic.
var siblings = []func(){
	func() { _ = recover() },
	func() { panic("x") }, // want `panic: not recovered`
}

// A package-level literal has no declaration around it.
var packageLevel = func() {
	defer func() { _ = recover() }()
	panic("x") // want `panic: recovered`
}

var packageLevelPlain = func() {
	panic("x") // want `panic: not recovered`
}

type T struct{}

func (T) method() {
	defer func() { _ = recover() }()
	panic("x") // want `panic: recovered`
}

func shadowedRecover() {
	recover := func() any { return nil }
	_ = recover()
	panic("x") // want `panic: not recovered`
}

func shadowedPanic() {
	panic := func(string) {}
	panic("a local func, not the builtin")
}

func parenthesised() {
	defer func() { _ = (recover)() }()
	(panic)("x") // want `panic: recovered`
}
```

- [ ] **Step 4: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./internal/panicident/
```
Expected: a failure whose output contains `undefined: Recovered` and `FAIL`.

- [ ] **Step 5: Implement the helper.**

Create `internal/panicident/doc.go`:

```go
// Package panicident finds the functions that recover a panic, for the
// analyzers that report panics.
package panicident
```

This is `libpanic`'s walk, moved with its behaviour unchanged (design D88). Create
`internal/panicident/panicident.go`:

```go
package panicident

import (
	"go/ast"
	"go/types"

	"github.com/jacaudi/tricorder/internal/objident"
)

// Recovered reports whether a function around a node calls the builtin
// recover. stack holds the node's ancestors, outermost first, as
// ast.PreorderStack passes them. Every function literal around the node and
// the function declaration around those are checked, and a recover anywhere
// in one of their bodies counts, nested function literals included.
func Recovered(info *types.Info, stack []ast.Node) bool {
	for _, n := range stack {
		switch n.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			if recovers(info, n) {
				return true
			}
		}
	}
	return false
}

// recovers reports whether fn, a function declaration or literal, contains a
// call to the builtin recover.
func recovers(info *types.Info, fn ast.Node) bool {
	found := false
	ast.Inspect(fn, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && objident.Builtin(info, call, "recover") {
			found = true
		}
		return !found
	})
	return found
}
```

- [ ] **Step 6: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./internal/panicident/
```
Expected: `ok  	github.com/jacaudi/tricorder/internal/panicident`.

- [ ] **Step 7: Switch `libpanic` to the helper.**

In `analyzers/libpanic/libpanic.go`, `exempt` keeps the `Must*` and `init()` checks and asks
`panicident.Recovered` for the rest, and `callsBuiltin` goes. Make these 3 replacements, in this order.

   Replacement 1 of 3. Replace

```
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
```

   with

```
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/panicident"
	"github.com/jacaudi/tricorder/internal/scope"
```

   Replacement 2 of 3. Replace

```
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
```

   with

```
	for _, n := range stack {
		if fn, ok := n.(*ast.FuncDecl); ok && (isMust(fn.Name.Name) || (fn.Recv == nil && fn.Name.Name == "init")) {
			return true
		}
	}
	return panicident.Recovered(pass.TypesInfo, stack)
}
```

   Replacement 3 of 3. Replace

```
}

// callsBuiltin reports whether node contains a call to the named builtin.
func callsBuiltin(pass *analysis.Pass, node ast.Node, name string) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && objident.Builtin(pass.TypesInfo, call, name) {
			found = true
		}
		return !found
	})
	return found
}
```

   with

```
}
```

- [ ] **Step 8: Run `libpanic`'s tests, which must pass unchanged**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./analyzers/libpanic/ ./internal/panicident/
```
Expected: two lines, `ok  	github.com/jacaudi/tricorder/analyzers/libpanic` and
`ok  	github.com/jacaudi/tricorder/internal/panicident`.

- [ ] **Step 9: Write the analyzer's failing test.**

Create `analyzers/testpanic/testpanic_test.go`:

```go
package testpanic_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/testpanic"
)

func TestTestpanic(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), testpanic.Analyzer, "./...")
}
```

The fixture is a module on the real standard library (design D91). Create
`analyzers/testpanic/testdata/a/go.mod`:

```
module a

go 1.26
```

Create `analyzers/testpanic/testdata/a/a.go`, a non-test file, which the rule must skip:

```go
// Package a holds testpanic's analysistest cases.
package a

// Parse panics in a non-test file, which is libpanic's concern.
func Parse(s string) int {
	if s == "" {
		panic("empty")
	}
	return len(s)
}
```

Create `analyzers/testpanic/testdata/a/a_test.go`. The first pattern is the whole message:

```go
package a

import (
	"fmt"
	"os"
	"testing"
)

func TestPanics(t *testing.T) {
	if Parse("x") != 1 {
		panic("wrong length") // want `panic in a test; use t\.Fatal or t\.FailNow \(Uber Go style: don't panic\)`
	}
}

func helper(n int) {
	if n < 0 {
		panic("negative") // want `panic in a test`
	}
}

func TestSubtest(t *testing.T) {
	t.Run("sub", func(t *testing.T) {
		panic("in a closure") // want `panic in a test`
	})
}

// The report sits on the panic call's first line.
func TestMultiLine(t *testing.T) {
	panic( // want `panic in a test`
		fmt.Sprintf("%d",
			1),
	)
}

func TestParenthesised(t *testing.T) {
	(panic)("still the builtin") // want `panic in a test`
}

func TestShadowed(t *testing.T) {
	panic := func(string) {}
	panic("a local func, not the builtin")
}

// A function that recovers its own panic is exempt.
func TestRecovers(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	panic("recovered above")
}

// So is a literal inside a recovering function.
func TestRecoversAroundClosure(t *testing.T) {
	defer func() { _ = recover() }()
	func() {
		panic("recovered by the test function")
	}()
}

// And a recovering literal, whatever is around it.
func TestRecoveringClosure(t *testing.T) {
	t.Run("sub", func(t *testing.T) {
		defer func() { _ = recover() }()
		panic("recovered by the closure")
	})
}

// A recover anywhere in the test function's body counts, a sibling literal
// included (design §5.6: "anywhere, nested literals included").
func TestRecoverInSibling(t *testing.T) {
	t.Run("a", func(t *testing.T) { _ = recover() })
	t.Run("b", func(t *testing.T) {
		panic("the test function's body holds a recover")
	})
}

// A recover in another function does not count.
func recoversAlone() { _ = recover() }

func TestRecoverElsewhere(t *testing.T) {
	recoversAlone()
	panic("recoversAlone does not recover this") // want `panic in a test`
}

// Nor does a sibling literal with no function declaration around both.
var siblings = []func(){
	func() { _ = recover() },
	func() { panic("no recover around this one") }, // want `panic in a test`
}

// Must* helpers and init are exempt in libpanic, not here: a test helper
// takes t and calls t.Fatal.
func mustParse(s string) int {
	if s == "" {
		panic("empty") // want `panic in a test`
	}
	return len(s)
}

func init() {
	if os.Getenv("A_TEST") == "panic" {
		panic("init in a test file") // want `panic in a test`
	}
}

func TestMain(m *testing.M) {
	if os.Getenv("A_TEST") == "main" {
		panic("no t here") // want `panic in a test`
	}
	os.Exit(m.Run())
}

func ExampleParse() {
	if Parse("x") != 1 {
		panic("wrong length") // want `panic in a test`
	}
	// Output:
}

func BenchmarkParse(b *testing.B) {
	for b.Loop() {
		if Parse("x") != 1 {
			panic("wrong length") // want `panic in a test`
		}
	}
}

// A hand-written fake: a known false positive (design §7.6).
type fake struct{}

func (fake) Unused() { panic("not implemented") } // want `panic in a test`

var fail = func() {
	panic("package-level literal") // want `panic in a test`
}

// A package-level literal that recovers its own panic is exempt, with no
// function declaration around it.
var recovering = func() {
	defer func() { _ = recover() }()
	panic("recovered by the literal")
}
```

What the cases prove:
- `TestPanics`, `helper`, `TestSubtest`, `TestMultiLine`, `TestParenthesised`, `TestShadowed`:
  the builtin `panic` anywhere in a test file, reported where the call starts; a local function
  named `panic` is not it.
- `TestRecovers`, `TestRecoversAroundClosure`, `TestRecoveringClosure`, `TestRecoverInSibling`,
  `recovering`: a function around the call that recovers exempts it, exactly as in `libpanic`.
  A `recover` anywhere in the test function's body counts, a sibling literal included.
- `TestRecoverElsewhere`, `siblings`: a `recover` in another function, or in a sibling literal
  with no function declaration around both, does not.
- `mustParse`, `init`, `TestMain`, `ExampleParse`, `BenchmarkParse`, `fake.Unused`, `fail`:
  all reported (design D111). `libpanic` exempts `Must*` functions and `init()`; this rule
  does not.

Create `analyzers/testpanic/testdata/a/ext_test.go`, an external test package:

```go
package a_test

import "testing"

func TestExternal(t *testing.T) {
	panic("external test package") // want `panic in a test`
}
```

Create `analyzers/testpanic/testdata/a/gen_test.go`, which the rule must skip:

```go
// Code generated by a tool. DO NOT EDIT.

package a

func generated() { panic("generated files are skipped") }
```

A `package main` and its test file: the rule checks test files of every package. Create
`analyzers/testpanic/testdata/a/cmd/tool/main.go`:

```go
// Command tool may panic in main, and libpanic skips it.
package main

func main() { panic("main may panic") }
```

Create `analyzers/testpanic/testdata/a/cmd/tool/main_test.go`:

```go
package main

import "testing"

// A main package's tests are tests like any other.
func TestTool(t *testing.T) {
	panic("package main test") // want `panic in a test`
}
```

- [ ] **Step 10: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./analyzers/testpanic/
```
Expected: a failure whose output contains `no non-test Go files` and `FAIL`.

- [ ] **Step 11: Implement the analyzer.**

Create `analyzers/testpanic/doc.go`:

```go
// Package testpanic reports a panic in a test file outside functions that
// recover it (Uber Go style: don't panic).
package testpanic
```

Create `analyzers/testpanic/testpanic.go`:

```go
package testpanic

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/panicident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports panics in test files.
var Analyzer = &analysis.Analyzer{
	Name: "testpanic",
	Doc:  "reports a panic in a test file outside functions that recover it (Uber Go style: don't panic)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-testpanic",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.TestFiles(pass) {
		ast.PreorderStack(f, nil, func(n ast.Node, stack []ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if ok && objident.Builtin(pass.TypesInfo, call, "panic") && !panicident.Recovered(pass.TypesInfo, stack) {
				pass.Reportf(call.Pos(), "panic in a test; use t.Fatal or t.FailNow (Uber Go style: don't panic)")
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
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy go test -count=1 ./analyzers/testpanic/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/testpanic`.

- [ ] **Step 13: Register it, add its fixture, golden lines and RULES rows.**

1. In `tricorder.go`:

   - insert `	"github.com/jacaudi/tricorder/analyzers/testpanic"` directly after the line `	"github.com/jacaudi/tricorder/analyzers/testifymix"`
     (in the import block);

   - insert `		testpanic.Analyzer,` directly after the line `		testifymix.Analyzer,`
     (in `All()`).

2. Create `e2e/testdata/current/testpanic_test.go`:

```go
package fixture

import "testing"

func TestParse(t *testing.T) {
	if parse("x") != 1 {
		panic("wrong length")
	}
}
```

   Line 7 is the `panic`. `parse` is declared in the fixture package already. The file has no
   loop, subtest, file write or testify import, so no other test rule finds anything in it.

3. Replace the whole of `e2e/testdata/current/expected.txt` with:

```
assertreuse: assertreuse_test.go:12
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
fatalloop: fatalloop_test.go:8
flagname: flagname.go:7
httptimeout: net.go:9
integtag: x_integration_test.go:1
libpanic: libpanic.go:5
newval: gated.go:7
nogoinctor: ctor.go:8
persistflag: persistflag.go:7
secretfield: secretfield.go:6
sprintfbytes: gated.go:11
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
testifymix: testifymix_test.go:12
testpanic: testpanic_test.go:7
testrelpath: testrelpath_test.go:9
tlsfloor: net.go:10
```

4. In `RULES.md`, insert this row directly above the line that starts
   `| <a id="tr-testrelpath"></a>TR-testrelpath |`:

```
| <a id="tr-testpanic"></a>TR-testpanic | `panic` in a test file outside recovering functions → `t.Fatal` / `t.FailNow` | U#dont-panic; go-standards §8.1; D63, D88, D111; Phase 3 design §7.6 | tricorder `testpanic` | ENFORCED | P3 |
```

5. In `RULES.md`, in the row that starts `| UP-48 |`, replace the text

```
| U#dont-panic | — (panic in tests) | GAP | P3 |
```

   with

```
| U#dont-panic | tricorder `testpanic` | ENFORCED | P3 |
```

6. Regenerate the upstream golden:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
```
Expected: the last line starts with `ok  	github.com/jacaudi/tricorder/e2e`, and the block exits 0.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected:
- the diff adds exactly this one line and removes none:
  - `+tricorder/testpanic up048/up048_test.go:12`
- `wc -l` prints `220 e2e/testdata/upstream/expected.txt`.

That line is UP-48's evidence (design §9.1), so it is never suppressed. Any other new line
falls under the Global Constraints' failure rule. No `libpanic` line changes: its walk only
moved.

- [ ] **Step 14: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.
Run the block exactly as written (Global Constraints, "Reading `task ci`"). `TestUpstreamStatusMatchesEvidence` passes: UP-48 is
ENFORCED and has a golden line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy mkdir -p /tmp/go-tricorder-phase3c
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3c/lint-cache.XXXXXX) bin/custom-gcl run"
```
Expected: `0 issues.` (the self-lint again on a fresh cache: `task lint` reuses a cache keyed on
package sources, so only a fresh one proves the new code runs on every package).

- [ ] **Step 15: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy bash /tmp/go-tricorder-phase3c/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c testpanic libpanic
```
Expected: `stormglass … testpanic=4 libpanic=0`, `fleet-cli … testpanic=0 libpanic=1`,
`diyddns … testpanic=8 libpanic=3`. `testpanic` matches the design's estimate of 4 / 0 / 8, and
`libpanic`'s counts are slice 3a's: moving the walk changes nothing it reports.

- [ ] **Step 16: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy git add internal/panicident analyzers/libpanic analyzers/testpanic tricorder.go e2e/testdata/current/testpanic_test.go e2e/testdata/current/expected.txt e2e/testdata/upstream/expected.txt RULES.md
rtk proxy git commit -m "feat(testpanic): report panic in test files; share the recover walk in panicident" -m "Phase 3 design 7.0, 7.6, D88 and D111: a call to the builtin panic in a test file is reported unless a function around it recovers. Must helpers, init, TestMain and Example functions are reported, unlike in libpanic. The recover walk moves from libpanic into internal/panicident, which exports only Recovered; libpanic and testpanic both call it, and libpanic behaves as before (its fixtures gain a package-level recovering literal, a walk through a non-recovering literal, a sibling literal, shadowed and parenthesised builtins, and a method named init). UP-48 now ENFORCED. The upstream golden gains 1 line (219 -> 220). Churn: stormglass 4, fleet-cli 0, diyddns 8; libpanic unchanged at 0, 1, 3." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(testpanic): report panic in test files; share the recover walk in panicident`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 9: Slice-3c closing: go-standards text, roadmap, README (design §10.10, §12)

**Files:**
- Modify: `docs/proposed/go-standards.md`, `docs/roadmap.md`, `README.md`,
  `docs/designs/2026-09-27-go-tricorder-design.md`, `RULES.md`

**Interfaces:**
- Consumes: nothing.
- Produces: nothing.

**Test note:** documentation only, with no observable behaviour (design §11.1 does not apply).
The proof is the script's all-or-nothing guard, `TestSnippetsAppearVerbatimInProposedStandards`
(no snippet region is edited) and `task ci`.

- [ ] **Step 1: Write the edit script.** With an editing tool, create

`/tmp/go-tricorder-phase3c/task9_edits.py` (overwrite it if it exists) with exactly
this content:

```python
"""Phase 3 slice 3c, Task 9: closing docs edits.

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

# Design §10.10: §8.1 test references.
edit(GS,
"adds a `test-integration` task to `.taskfiles/go.yml` that runs exactly that.\n",
"adds a `test-integration` task to `.taskfiles/go.yml` that runs exactly that (tricorder `integtag`).\n")
edit(GS,
"See [Appendix F](#appendix-f-table-driven-tests) for the reference implementation.\n"
"- Use `t.TempDir()` for filesystem fixtures. Never write to the repo working directory from tests.\n",
"See [Appendix F](#appendix-f-table-driven-tests) for the reference implementation.\n"
"- In a loop that is not a `t.Run` subtest, report with `t.Error` and `continue`; `t.Fatal` is for setup (tricorder `fatalloop`).\n"
"- Tests fail with `t.Fatal` / `t.FailNow`, never `panic` (tricorder `testpanic`).\n"
"- Use `t.TempDir()` for filesystem fixtures. Never write to the repo working directory from tests (tricorder `testrelpath` flags writes to literal relative paths; `testdata/` is exempt for golden updates).\n")

# Design §10.10: §8.2.
edit(GS,
"Do not mix testify and stdlib assertions in the same test file.\n",
"Do not mix testify and stdlib assertions in the same test file (tricorder `testifymix`). "
"Never use a parent test's `assert.New(t)` / `require.New(t)` inside a `t.Run` closure: failures are reported against the parent, or stop the parent, instead of the subtest (tricorder `assertreuse`).\n")

# Design §10.10: §8.6.
edit(GS,
"A leak is a failing test, not a warning.\n",
"A leak is a failing test, not a warning. Not statically checkable (goleak often lives in an external `_test` package), so reviewers check it.\n")

# Design §12: roadmap.
RM = "docs/roadmap.md"
edit(RM,
"`docs/designs/2026-09-28-go-tricorder-phase3-design.md` (D57–D103) and\n",
"`docs/designs/2026-09-28-go-tricorder-phase3-design.md` (D57–D118) and\n")
edit(RM,
"  §4.2, §4.5 and §6 text and the 12-factor mapping's admin-process example.\n",
"  §4.2, §4.5 and §6 text and the 12-factor mapping's admin-process example.\n"
"- **Slice 3c done** (`docs/plans/2026-10-02-go-tricorder-phase3c-implementation.md`):\n"
"  `internal/objident`, `internal/testident`, `internal/panicident` and `scope.TestFiles` (D113);\n"
"  the analyzers `integtag`,\n"
"  `testifymix`, `testrelpath`, `assertreuse`, `fatalloop` and `testpanic`; the cobra follow-ups\n"
"  (`cobraout`'s `Stat()` exemption and passed-root rule, three message wordings and\n"
"  `cobrahelp`'s `Short` edge cases; D104, D105, D108, D109, D116); the go-standards §8 text.\n")
edit(RM,
"branching bools or func fields in test tables\n  (UP-123).\n",
"branching bools or func fields in test tables\n  (UP-123); `if err != nil { t.Fatal }` inside an assertion loop (UP-117's missing clause;\n"
"  `fatalloop` enforces the rest since Phase 3).\n")

# Design §12: README rule count and internal-package list (D88, D106, D110).
edit("README.md",
"The twenty-one tricorder rules are listed in `RULES.md`",
"The twenty-seven tricorder rules are listed in `RULES.md`")
edit("README.md",
"  internal/constident/ constant values of expressions\n",
"  internal/constident/ constant values of expressions\n"
"  internal/objident/   predeclared identifiers and package-level functions a call denotes\n"
"  internal/testident/  calls on the testing package's types; testify's assertion packages\n"
"  internal/panicident/ functions that recover a panic\n")

# Design §12: the Phase 1 design names D88's, D106's and D110's packages.
P1 = "docs/designs/2026-09-27-go-tricorder-design.md"
edit(P1,
"(amended by Phase 2 D43 and Phase 3 D65, D94 and D96) `internal/typeident`, `internal/enumident`, `internal/cobraident`, `internal/flagident`, `internal/varident` and `internal/constident`.",
"(amended by Phase 2 D43 and Phase 3 D65, D88, D94, D96, D106 and D110) `internal/typeident`, `internal/enumident`, `internal/cobraident`, `internal/flagident`, `internal/varident`, `internal/constident`, `internal/objident`, `internal/testident` and `internal/panicident`.")
edit(P1,
"  internal/constident/         constant values of expressions (Phase 3 D96)\n",
"  internal/constident/         constant values of expressions (Phase 3 D96)\n"
"  internal/objident/           predeclared identifiers and package-level functions (Phase 3 D106)\n"
"  internal/testident/          calls on the testing package's types (Phase 3 D110)\n"
"  internal/panicident/         functions that recover a panic (Phase 3 D88)\n")
edit(P1,
"`internal/flagident`, `internal/varident` and `internal/constident` (D42; Phase 2 D43; Phase 3 D65, D94, D96), never on each other.",
"`internal/flagident`, `internal/varident`, `internal/constident`, `internal/objident`, `internal/testident` and `internal/panicident` (D42; Phase 2 D43; Phase 3 D65, D88, D94, D96, D106, D110), never on each other.")

# The RULES.md header names the design's current decision range.
edit("RULES.md",
"`docs/designs/2026-09-28-go-tricorder-phase3-design.md` (D57–D103).\n",
"`docs/designs/2026-09-28-go-tricorder-phase3-design.md` (D57–D118).\n")

if errors:
    print("\n".join(errors), file=sys.stderr)
    print("task9 edits NOT applied: no file was written", file=sys.stderr)
    sys.exit(1)
for path, content in staged.items():
    pathlib.Path(path).write_text(content)
print(f"task9 edits applied to {len(staged)} files")
```

- [ ] **Step 2: Apply it**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy uvx python /tmp/go-tricorder-phase3c/task9_edits.py
rtk proxy git diff --stat
```
Expected: `task9 edits applied to 5 files`, then a stat listing exactly these 5 files:
- `README.md`, `RULES.md`;
- `docs/designs/2026-09-27-go-tricorder-design.md`;
- `docs/proposed/go-standards.md`;
- `docs/roadmap.md`.

If it prints `task9 edits NOT applied`, report BLOCKED with the output. The script writes nothing
in that case.

- [ ] **Step 3: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.
Run the block exactly as written (Global Constraints, "Reading `task ci`").

- [ ] **Step 4: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
rtk proxy git add docs/proposed docs/roadmap.md README.md docs/designs/2026-09-27-go-tricorder-design.md RULES.md
rtk proxy git commit -m "docs(standards): slice-3c go-standards text; mark Phase 3 slice 3c done" -m "Phase 3 design 10.10: go-standards 8.1 names integtag, testrelpath, fatalloop and testpanic, 8.2 names testifymix and assertreuse, and 8.6 says goleak is not statically checkable. Roadmap: slice 3c done, and Phase 5 gains the err-guard clause of UP-117. README: twenty-seven rules, and internal/objident, internal/testident and internal/panicident (D88, D106, D110), which the Phase 1 design lists too. The RULES.md header and the roadmap name the design range D57-D118." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `docs(standards): slice-3c go-standards text; mark Phase 3 slice 3c done`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

## Slice done criteria (design §11.3)

The controller runs these on the branch after Task 9's review is clean; Task 9's builder does
not. Criterion 1 is repeated on the merged result in the main checkout during finishing (run
contract (a)).

1. **Gate.** Run:
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
   rtk proxy task ci
   ```
   Expected: exit 0, and no `task: Failed to run task` line. Then run, as its own block:
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
   rtk proxy mkdir -p /tmp/go-tricorder-phase3c
   rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3c/lint-cache.XXXXXX) bin/custom-gcl run"
   ```
   Expected: `0 issues.` (the self-lint on a fresh cache).
2. **Unit tests.** Run:
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
   rtk proxy go test -count=1 ./analyzers/... ./internal/...
   ```
   Expected: every line starts with `ok  ` or `?   `, and none with `FAIL`.
3. **e2e, three times in a row, and the golden size.** Run:
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
   rtk proxy go test -tags e2e -count=1 ./e2e
   rtk proxy go test -tags e2e -count=1 ./e2e
   rtk proxy go test -tags e2e -count=1 ./e2e
   rtk proxy wc -l e2e/testdata/upstream/expected.txt
   ```
   Expected: three lines starting `ok  	github.com/jacaudi/tricorder/e2e`, then
   `220 e2e/testdata/upstream/expected.txt`.
4. **RULES.md rows** (design §9, slice 3c). Run:
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
   rtk proxy grep -cE '^[|] <a id=.tr-(assertreuse|fatalloop|integtag|testifymix|testpanic|testrelpath).></a>' RULES.md
   rtk proxy grep -cE '^[|] (GS-(28|29|31)|SR-11|UP-(48|117)) [|].*tricorder `(integtag|testrelpath|testifymix|assertreuse|testpanic|fatalloop)`' RULES.md
   rtk proxy grep -cE '^[|] (GS-28 [|].*[|] ENFORCED [|] P3|GS-29 [|].*[|] PARTIAL [|] —|GS-31 [|].*[|] ENFORCED [|] P3|SR-11 [|].*[|] ENFORCED [|] P3|UP-48 [|].*[|] ENFORCED [|] P3|UP-117 [|].*[|] PARTIAL [|] P5) [|]$' RULES.md
   rtk proxy grep -c 'D18, D104, D105' RULES.md
   rtk proxy grep -c 'D57–D118' RULES.md
   ```
   Expected: `6`, then `6`, then `6`, then `1`, then `1`.
5. **Config.** Run:
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3c
   rtk proxy bin/custom-gcl config verify -c config/golangci.yml
   rtk proxy task floor:check
   ```
   Expected: `config verify` prints nothing and exits 0; `floor:check` prints `ok` for all 10
   items.

## Parked gate findings

From plan gate 1 and the planning session, deliberately not changed:
- **The README rule count is hand-synced.** No test pins "twenty-seven"; Task 9's script changes
  it, as the earlier slices' did.
- **Two narrow spots survive the refactor on purpose** (design D106): `sprintfbytes` does not see
  a dot-imported or parenthesised `fmt.Sprintf`, and `enumident` does not see `(iota)`. Widening
  either changes what a rule reports, so it is a design follow-up for jacaudi, not a refactor.
- **The rule URL and the rule sentence are hand-synced in every analyzer** (principles S3,
  pre-existing): the `RULES.md#tr-<name>` URL is a literal in each of the 27 analyzers, and each
  `doc.go` repeats `Analyzer.Doc`. A follow-up for jacaudi, outside this slice.
- **Fixture matrices were trimmed only where a line killed no mutant.** Gate 2 showed that the
  wrapper-struct lines left from the removed walk killed none; they are gone. The other repeated
  cases (shadowed and parenthesised builtins, the recover matrix) stay: each kills a mutant in
  the package it sits in, which the slice-3b gates required.
- **`testident`'s fixture has wrapper structs for `*testing.T` and `*testing.B`, none for
  `*testing.F`.** All three take one code path.
- **`benchloop`'s churn is 0 / 0 / 0 before and after because the corpora hold no benchmark.**
  The proof of its two switches is its own tests and the fixtures Tasks 3 and 4 add first; gate 2
  also ran the base and final binaries on a scratch module with identical findings.
- **The decision range `D57–D118` is hand-synced** in the RULES.md header and the roadmap, as
  each slice's closing task has done. A follow-up for jacaudi: drop the upper bound.
- **`objident.Builtin` returns a bool and `PkgFunc` a name** (design D106's signatures), so
  `chandir` and `cobraout` make two or three calls where one lookup and a switch stood. Left as
  decided.
- **`integtag.requiresTag` keeps its `tag` parameter** although every call passes `integration`:
  design §7.1 names it.
- **`testrelpath` reports `os.Create("")`** with the path `""`: the design's formula, literally.
- **Task 1's `a.go.golden` edit is not test-enforced:** the golden is read only for the fix
  tests of positive cases, and the added lines are negative cases.
- **`churn.sh` writes one fixed file per corpus,** so two runs at once would clobber each other.
  Builders run serially.
- **The churn copies are reused** from the planning session rather than made at the start of the
  run. They are `git archive` copies of the pinned commits either way.
- **Churn totals drift by a few findings between runs** with identical per-rule counts; the plan
  compares per-rule counts only.
- **Commit bodies write "design 7.5" without the section sign** in Tasks 3–9; Task 1's keeps it.
- **Mutants that survive and look equivalent:** `integtag` ranging over every file instead
  of `scope.TestFiles` (the file-name suffix already implies a test file), two unreachable guards in `secretfield`'s `%p`
  check, the join order and `filepath.FromSlash` in `testrelpath` (a no-op on darwin and linux),
  the de-duplication of tags in `integtag.requiresTag` (it matters only past the 12-tag bound),
  and report-column changes (analysistest compares lines). The gate reasoned about them and did
  not prove equivalence.

The gates could not verify these, and they stay open questions for the run itself:
- The commit steps in a builder's harness: SSH signing through the signing agent and its retry path. The
  scratch copy's commits were signed the same way.
- That the builders' harness applies the RTK hook and the permission rules as the gate's did.
- The blind A/B and critic dispatch mechanics, the finishing merge into `main` and the worktree
  removal.
- `testrelpath` on Windows path separators.
- The outside citations behind the messages (Google's guides, Uber, Go test comments, kubectl
  conventions) were not fetched by the gate; the planning session fetched the Google best
  practices sentence, the Decisions initialisms table and the kubectl conventions on 2026-10-02.
- The principles review ran the unit tests and the lint only, not `task ci`, e2e or churn.
- Network steps on a cold cache (`golangci-lint custom`'s clone, the testify download), and a
  builder's shell time-outs after the Go build cache was emptied on 2026-10-02.
