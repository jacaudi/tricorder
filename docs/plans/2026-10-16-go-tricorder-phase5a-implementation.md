# go-tricorder Phase 5, slice 5a: errors — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development
> (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use
> checkbox (`- [ ]`) syntax for tracking.

**Goal:** Land slice 5a of Phase 5. It makes the lint cache trustworthy (D171), adds nine
report-only error analyzers (`typednilerr`, `logandreturn`, `errunwrap`, `errstrcmp`, `mustcall`,
`mainexit`, `libloglevel`, `errstring`, `inband`) with the shared helpers they need, and writes the
RULES.md rows, go-standards text (§5.4 settled for Go canon, D155), roadmap and README text that
record them. It closes the 14 RULES.md rows design §4.1 gives slice 5a.

**Architecture:**
- **Tooling first (design §9, D171).** Task 1 points `task go:lint` at a repo-local lint cache
  that every plugin build clears, so the later tasks' self-lint and facts are never stale.
- **New analyzers (design §6).** Tasks 2–10 each add one `analyzers/<rule>/` package plus one
  line in `All()`, with module-mode analysistest data in `testdata/a/` (design §5), an
  `e2e/testdata/current/` fixture and golden line, the upstream golden lines design §10.1 predicts,
  and the rule's RULES.md rows (design §10.3, §10.4). None offers a fix (D154).
- **Shared helpers (design §5.0, D170).** Each lands with its first consumer: Task 2 adds
  `typeident.ImplementsError`/`Nillable` and `exprident.Print` (moving `cmpor`'s shortening); Task 6
  adds `panicident.IsMust` (moving `libpanic`'s `isMust`). Task 10 rewrites `nogoinctor`'s
  `spawner` to return `(string, bool)` (D184). Those three tasks are `Kind: refactor`; behaviour
  of the refactored analyzers is unchanged.
- **Text (design §10.3, §11, §13).** Task 11 writes the amended go-standards §5.4, §4.5 and §6.3
  into `docs/proposed/go-standards.md` (D72: nothing is copied to `~/.config/reference/`), D177's
  RULES.md cells, the roadmap status and follow-ups, the README count and layout lines, and the
  amendment notes on the Phase 3 and Phase 4 designs.

**Tech Stack:**
- Go 1.27.2 host toolchain; the module targets `go 1.26.0`; analysistest fixture modules say
  `go 1.27`.
- `golang.org/x/tools v0.50.0` (`go/analysis`, `analysistest`, `inspect`, `typeutil`).
- golangci-lint v2.14.0, built as `bin/custom-gcl` with the tricorder plugin.
- Task 3.54.0, git 2.50.1, jq.

**Spec:** docs/designs/2026-10-16-go-tricorder-phase5-design.md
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
> - Paste this plan's **Global Constraints** section verbatim, including the churn script, and its
>   **Plan-level rulings** section into every builder, critic and re-review dispatch. A critic
>   judges a task against the design as amended by those rulings.
> - Tasks 2, 6 and 10 are `Kind: refactor` for `analyzers/cmpor/cmpor.go`,
>   `analyzers/libpanic/libpanic.go` and `analyzers/nogoinctor/nogoinctor.go` respectively (design
>   §4.2): run the blind A/B on that one file only, after the task critic passes. The criterion is
>   that the refactored analyzer's behaviour and messages are unchanged and the shared helper is
>   called instead of the private copy. The new analyzer in the same task has no comparator.
> - A subagent that returns a safety-classifier refusal instead of a result is
>   `PLAN: BLOCKED — security-sensitive: refusal` (feature-workflow boundaries): never retry or
>   rephrase it.
> - For Task 11, also paste **Slice done criteria**. The controller runs those criteria itself
>   after Task 11's review is clean; the builder does not.
> - **The final whole-branch review (owner's standing instructions, carried from Phase 3).** In
>   addition to the usual integration review: (1) instruct the reviewer to verify every decision
>   this slice rests on (design D152–D185 as they bear on §5, §6, §9–§13, and this plan's rulings)
>   and every factual claim in the branch against Go best practice and the Go source, with
>   sources, and to list what it could not verify; (2) vet the branch against KISS, DRY, SOLID,
>   YAGNI and Patchbay with the `ponytail:ponytail` skill loaded, with a verdict per principle.
> - At the handoff, show jacaudi the D72 text diff: run
>   `rtk proxy git -C ~/src/github/go-tricorder diff main...feat/go-tricorder-phase5a -- docs/proposed`
>   before the merge.

**Run contract:** (verbatim from the design, §15, with `<x>` = `a`; approved by jacaudi 2026-10-16)
- **Integration:** (a) merge locally into `main` when green, then remove the worktree.
- **Base branch:** `main`. Each slice forks from `main` after the previous slice has merged (D152).
- **Remote / forge:** none (`git remote get-url origin` prints "No such remote 'origin'"), so there
  is no push and no PR.
- **Ownership:** github.com/jacaudi/tricorder (the intended path) is owned by the user; moot for
  option (a).
- **Direct push to base branch:** never.
- **Branch / worktree:** `feat/go-tricorder-phase5a` at `.worktrees/feat/go-tricorder-phase5a`.
- **Sanctioned test command:** `task ci`.
- **Sanctioned environment:** host toolchain (Go 1.27.2, task 3.54.0, git 2.50.1). There is no
  `.devcontainer/`.
- **New dependencies:** none. (`golang.org/x/tools` already provides `printf`, `inspect` and
  `typeutil`.)
- **Outside the worktree:** read-only churn copies of stormglass, fleet-cli and diyddns, made in the
  session scratchpad from the D58 commits. Never write to those repos, and never run their tasks.
  `~/.config/reference/` and `~/.claude/` are never written; D72 needs jacaudi's yes before any copy
  to `~/.config/reference/`. Nothing is filed on any upstream project.
- **Network:** allowed for `golangci-lint custom`, module downloads and `govulncheck`.
- **Commit signing:** if the signing agent signing fails, commit unsigned (`-c commit.gpgsign=false`) and
  re-sign the branch with `rebase --exec "git commit --amend --no-edit -S"` before the local merge;
  if signing still fails then, merge unsigned and say so in the handoff.
- **Boundaries:** 8 h wall clock per run; dispatch cap 6 × tasks + 6; 2 h without a task
  completing.
- **Between slices:** each run ends with its handoff (the Rulings list and the go-standards text
  diff). jacaudi starts the next session; for 5c–5g that session starts with the slice's addendum
  (D152).


## Global Constraints

These apply to every task. The per-task briefs repeat none of them, so read this section first.

- **Worktree.** `WT` is `~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a`.
  - Every relative path in this plan is relative to `$WT`.
  - When you create or edit a file with an editing tool, give it the absolute path under `$WT`.
  - Write only inside `$WT`. The one exception is the scratch directory
    `/tmp/go-tricorder-phase5a/`, for the churn script, the churn copies and reports, and
    the fresh lint caches.
  - Use the Edit and Write tools for every file change. Never `sed -i`.
- **How every shell command is written.** Your shell does not start in `$WT`, and shell state
  (the directory, variables) does not survive between separate commands.
  - Every `Run:` block starts with the two lines `# raw output` and `cd <absolute $WT>`, then puts
    one command per line, each prefixed with `rtk proxy`. A command with a pipe or a variable is
    wrapped as `rtk proxy sh -c "…"`, or `rtk proxy sh -c '…'` when the inner command needs `$?`
    or `$(…)` (double quotes would let your own shell expand them before `sh` runs). Blocks never
    join commands with `;` or `&&`. A command written with single quotes stays single-quoted.
  - Copy each block exactly as written. Do not append `; echo …`, redirect the output to a file,
    or pipe it through `tail`.
  - Why: on this machine the RTK shell hook rewrites **every line** of a command that starts with
    `go`, `git`, `grep`, `ls`, `wc`, `task` and similar into a compressed summary. For example,
    `go test` prints `Go test: 1 passed` instead of `ok  	<package>`. The hook leaves a line
    that starts with `rtk proxy` unchanged, and `rtk proxy` runs its command raw, so every
    `Expected:` in this plan is the raw output.
- **Reading `task ci`.** A `task ci` block has passed when your shell tool reports no failure
  for it and its output has no `task: Failed to run task` line. That is the whole check: the tool
  reports a non-zero exit status by itself, so the block needs nothing added to show it.
- **Expected output.**
  - `Expected:` quotes what the command prints.
  - Leading and trailing spaces on a line are not significant: `wc -l` pads its numbers.
  - Timings (`0.512s`) and `(cached)` markers are not significant.
  - "Contains" means the line appears somewhere in the output.
- **`go test` always runs with `-count=1`.** Go's test cache does not always see an analysistest
  fixture file that was added, so a cached run can report a stale result. Every `go test` in this
  plan carries the flag; keep it when you re-run a test yourself.
- **Pins.**
  - The root `go.mod` stays `go 1.26.0`. Its direct requires are exactly
    `golang.org/x/tools v0.50.0` and `github.com/golangci/plugin-module-register v0.1.2`;
    `pins_test.go` enforces this.
  - This slice adds no dependency to the root module (run contract). An analysistest fixture
    module (`analyzers/<rule>/testdata/a/go.mod`) requires only local stub modules, each through a
    `replace` to a directory inside the same `testdata/`, as `analyzers/nogoinctor/testdata/a` does
    (design §5).
- **golangci-lint.**
  - Always run `bin/custom-gcl` (golangci-lint v2.14.0 plus tricorder), never a stock
    `golangci-lint`.
  - `task go:gcl:build` rebuilds it when Go sources or the Go toolchain change. That needs the
    network: it clones golangci-lint. `task ci` runs it too.
  - **Lint cache (design D171).** `golangci-lint custom`'s cache salt ignores subdirectories, so a
    shared cache can serve stale issues and stale facts after a rebuild. Task 1 points
    `task go:lint` at a repo-local cache, `bin/gcl-cache`, which `gcl:build` deletes after every
    build. Every task also runs the self-lint once on a fresh cache (Done, below).
- **Commits.**
  - Every task lands as exactly one commit (design D73), plus any fix-round commits.
  - Every commit is SSH-signed through the global git config. Never pass `--no-verify`.
  - If signing fails (for example "the signing agent: failed to fill whole buffer"), retry once. If it
    fails again, commit with `git -c commit.gpgsign=false commit …` (run contract; jacaudi,
    2026-10-14: signing must not block work) and say so in your report; the controller re-signs
    the branch before the merge.
  - After every commit, `git cat-file -p HEAD | grep -c '^gpgsig '` prints `1` (signed) or `0`
    (the unsigned fallback above, which your report names).
  - Every commit message ends with exactly this trailer line:
    `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
    This line wins over any attribution your own harness suggests; do not add a second one, and
    add no other trailer.
  - No `https://claude.ai/code/session_` link anywhere in a commit message.
- **Tests first.** Every task that changes behaviour shows its failing test before the
  implementation (TDD). Tasks 1 and 11 have no Go behaviour; each one's Test note says what proves
  it.
- **Golden files.**
  - `e2e/testdata/upstream/expected.txt` is only ever written by
    `go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update`.
    Never hand-edit it. Its line count after each task is in that task's Step "Check the e2e
    goldens" (design §4.2: 223 → 235 across the slice).
  - `e2e/testdata/current/expected.txt` is hand-maintained. Each task gives its full new content;
    replace the whole file with it.
- **Config.** No task changes `config/golangci.yml`. Never enable revive `string-format`,
  `gofumpt`, `gci`, `funcorder`, `decorder` or revive `bare-return`.
- **Analyzer boundaries (design D65, D94, D96, D106, D110, D136, D170).** An analyzer imports only
  `golang.org/x/tools`, the standard library and
  `internal/{gover,scope,typeident,enumident,cobraident,flagident,varident,constident,objident,testident,panicident,exprident,stmtident}`.
  It never imports another analyzer. No analyzer offers a `SuggestedFix` (D154).
- **Go style.** The code in this plan already follows the Go 1.26 modern-Go guidelines and lints
  clean under `config/golangci.yml` (it was built and linted as a reference implementation before
  this plan was written). Type it exactly; change it only where a step tells you to.
- **Reference documents are never written.** `~/.config/reference/` and `~/.claude/` are never
  written (D72). Task 11 edits `docs/proposed/go-standards.md` only.
- **Done.** Every task ends with `task ci` passing: `fmt:check`, `tidy:check`, `lint`, `vuln`,
  `test`, `floor:check` and `e2e`. Every task also runs the self-lint once more on a fresh cache,
  and so does a fix round that changes Go code:
  `rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5a/lint-cache.XXXXXX) bin/custom-gcl run'`,
  which must print `0 issues.`. Each block that runs it starts with
  `rtk proxy mkdir -p /tmp/go-tricorder-phase5a`, so the cache directory can always be made.
- **Churn (design D58, D175, §12.2).** The run contract's "session scratchpad" for this run is the
  fixed directory `/tmp/go-tricorder-phase5a/`, because a builder has no access to
  the planning session's scratchpad path.
  - Churn is measured only with `/tmp/go-tricorder-phase5a/churn.sh`, whose content is
    below. Before each use, write the file with an editing tool (overwrite if present); it is the
    same file every time.
  - It takes the worktree, a report directory and one or more rules, and prints one line per
    corpus: `<corpus> total=<n> <rule>=<n> …`.
  - It lints `git archive` copies at pinned commits, made under
    `/tmp/go-tricorder-phase5a/corpora/` on first use, so the corpus repos are only ever read.
  - Compare only the per-rule counts with the task's `Expected:`, never the totals.
  - Run one churn at a time: two runs with the same report directory clobber each other.

```bash
#!/usr/bin/env bash
# churn.sh WT OUT RULE [RULE...] prints, for each Phase 5 churn corpus (design D58,
# D149), the total findings and the count of each named tricorder rule, linting a
# read-only copy made with git archive at the pinned commit under
# /tmp/go-tricorder-phase5a/corpora. OUT is a directory for the JSON
# reports, so runs with different OUT directories do not clobber each other.
set -euo pipefail
wt=$1
outdir=$2
shift 2
root=/tmp/go-tricorder-phase5a/corpora
mkdir -p "$outdir" "$root"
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
	out=$outdir/$name.json
	rm -f "$out"
	cache=$(mktemp -d "$outdir/cache.XXXXXX")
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
    cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
    rtk proxy mkdir -p /tmp/go-tricorder-phase5a
    rtk proxy git status --porcelain
    ```
    Expected: no output. If `git status` prints anything, report BLOCKED with that output. Never
    discard or stash changes.
  - A re-dispatch that carries a controller ruling to resume skips that check. The ruling names
    the step to resume from and lists the steps already applied. Continue from the named step,
    and never re-run an already-applied "Create"/"Replace" step.
  - A fix round after a critic's review edits on top of the task's commit and adds a new commit.
    It never re-runs the task's Create/Replace steps.
- **Failure and rollback.**
  - If a step's `Expected:` does not match, do not change fixtures, hand-edit the upstream
    golden, or edit RULES.md beyond the step's text to force a match. Report the actual output;
    the controller rules on it against the spec.
  - **One exception, from the design (D185, §10.1):** an unpredicted new upstream-golden line
    gets a suppression. Append ` //nolint:tricorder // <rule>: incidental, not UP-<n> evidence` to
    the reported line, where `<n>` is the fixture directory's number without leading zeros. If the
    line already ends in a `// …` comment, write instead
    `<code> //nolint:tricorder // <rule>: incidental, not UP-<n> evidence; <original comment text without its //>`.
    Then re-run `rtk proxy task go:gcl:build` and
    `rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update`
    (each as its own line in a Run block that starts with `# raw output` and
    `cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a`), and run
    `rtk proxy task ci` again. Add the edited fixture file to the task's `git add` line, and list
    the line in your report. The reference build produced no such line beyond the ones this plan
    already suppresses. **Never suppress a line that is evidence for the task's own row:** if
    UP-`<n>` is a row the task closes (its RULES.md step changes UP-`<n>`), do not suppress it:
    stop after Step 6 and report BLOCKED with the line, as a design defect (design §10.1). A
    predicted line that does not appear is a defect in the rule, fixed within the task (D185): stop
    after Step 6 and report it with the output, so the controller rules on the fix as a fix round;
    never force the golden.
  - If `task ci` fails after a task's changes, fix only within that task's files. If the failure
    is elsewhere, report BLOCKED with the failing command's output.
  - `git revert` of a task's commits undoes it. Never force-push; there is no remote.

## File structure

| File | Task | Responsibility |
|---|---|---|
| `.taskfiles/go.yml` | 1 | Repo-local lint cache, cleared by every plugin build (design §9) |
| `internal/typeident/**` | 2 | `ImplementsError`, `Nillable` (design §5.0) |
| `internal/exprident/**` | 2 | `Print`: message text, `…` past 40 runes (design §5.0) |
| `analyzers/cmpor/cmpor.go` | 2 | Calls `exprident.Print` instead of its own shortening (refactor) |
| `analyzers/typednilerr/**` | 2 | Typed nil stored in an `error`; concrete error results (design §6.1) |
| `analyzers/logandreturn/**` | 3 | An error logged and returned in one statement list (design §6.2) |
| `analyzers/errunwrap/**` | 4 | Error types holding a cause without `Unwrap` (design §6.3) |
| `analyzers/errstrcmp/**` | 5 | Errors compared by their text (design §6.4) |
| `internal/testident/testdata/testify/**` | 5 | The shared testify stub gains `EqualError` and `ErrorContains` |
| `tricorder_test.go`, `snippetenums_test.go`, `plugin/plugin_test.go` | 5 | D184's four `errstrcmp` suppressions |
| `internal/panicident/**` | 6 | `IsMust` (design §5.0) |
| `analyzers/libpanic/libpanic.go` | 6 | Calls `panicident.IsMust` instead of its own `isMust` (refactor) |
| `analyzers/mustcall/**` | 6 | `Must*` calls and constant `regexp` compiles in function bodies (design §6.5) |
| `analyzers/mainexit/**` | 7 | Exit once in `main`; decode the `Execute` error once (design §6.6) |
| `analyzers/libloglevel/**` | 8 | `slog.Log`/`LogAttrs` at Info or above in library code (design §6.7) |
| `analyzers/errstring/**` | 9 | Trailing `?`, filler words, `%w` placement (design §6.8) |
| `analyzers/inband/**` | 10 | `-1`/`""` returned under an error or `ok` guard (design §6.9) |
| `analyzers/nogoinctor/nogoinctor.go` | 10 | `spawner` returns `(string, bool)` (D184; refactor) |
| `tricorder.go` | 2–10 | One import and one `All()` line per analyzer |
| `e2e/testdata/current/<rule>.go`, `e2e/testdata/current/cmd/mainexit/main.go`, `e2e/testdata/current/expected.txt` | 2–10 | The `current/` fixtures and golden lines |
| `e2e/testdata/upstream/up089/up089.go` | 2 | The one predicted incidental suppression (design §10.2) |
| `RULES.md` | 2–11 | TR rows and the §10.3 cells; D177's cells and the header sentence (Task 11) |
| `docs/proposed/go-standards.md`, `docs/roadmap.md`, `README.md`, `docs/designs/2026-09-28-go-tricorder-phase3-design.md`, `docs/designs/2026-10-14-go-tricorder-phase4-design.md` | 11 | Slice-5a text (design §11, §13) |

## Plan-level rulings

These are recorded here so that no builder has to decide them. Each was made while building the
reference implementation that this plan reproduces (every analyzer was built, tested, linted,
churned and run through `task ci` in scratch clones, then integrated in task order and run again).
The slice handoff lists them for jacaudi. "Narrows" means fewer reports than the design's literal
text; "widens" means more. Each line is: what was decided — why — what it costs if wrong.

**Whole slice**
1. **The shared helpers are exactly design §5.0's, plus `cobraident.Path` (ruling 46)**, with `typeident.ImplementsError(t)` as
   `types.Implements(t, error) || types.Implements(*t, error)`, and `typeident.Nillable` false for
   type parameters and interfaces — the design's definitions — none.
2. **Every analyzer's `doc.go`, TR-row Rule text and `current/` fixture were written for this
   plan**; the design fixes their substance, not their wording — the design leaves them open — a
   wording edit.
46a. The shared helpers' tests are table tests where the helper takes a name or a `types.Type`
    (`IsMust`, `ImplementsError`, `Nillable`) and an analysistest probe where it takes syntax
    (`Print`) — design §5.0 says probe tests; a table test pins a pure function more directly — none.

**`typednilerr` (Task 2)**
3. **Narrows. An unexported package-level variable of the package is provably non-nil** when
   every assignment to it in `pass.Files` (initializer and every `=`, in any function or literal)
   is a non-nil form and its address is never taken; `var p *T` without a value counts as a nil
   assignment; exported variables stay unproven. The same test feeds the fact, so a function
   returning such a sentinel carries `nonNil[0]` — design §6.1's Ignores principle is "provably
   non-nil", and its evidence states 0/0/0; the literal local-only reading reported six provably
   non-nil diyddns sentinels (`internal/server/feed/hub.go:54-58`, used at `hub.go:160,177,187`,
   `stream.go:128,176,210`) — a nil set only through `unsafe` or reflection is missed.
4. A package-level variable's assignments in a `_test.go` file are seen only in the package's
   test variant (golangci-lint loads both) — that is how the drivers load packages — a nil set
   only by a test is reported only in the test variant.
5. The fixed point is the least one: a recursive `return f(n-1)` proves nothing; one variable may
   be proven through another (`f := e; return f`), and a cycle proves nothing — sound and
   monotone — a recursive always-`&T{}` constructor is reported.
6. `&` proves non-nil only on a composite literal (`&T{…}`), not `&x`; a map or slice composite
   literal of an error type (`M{}`) is not provable — the design's list is exhaustive — a
   `return &someErrVar` is a false positive.
7. A local's assignments are collected over the whole top-level declaration holding the use,
   nested literals included; address-taken uses `exprident.AddressOf` (implicit `&` through a
   pointer-receiver method, slicing an array) — conservative — only stricter.
8. **Narrows.** The guard accepts `nil != x`, and `x != nil` as any operand of a `&&` chain, and covers sites
   anywhere in the `if` body by source position — the body runs only when `x` is non-nil — a
   contrived closure race is missed.
9. **Narrows.** A value assigned to `_` is not a conversion, so `var _ error = (*T)(nil)` (the
   interface check) is not reported — nothing observes the value — none.
10. Destinations are returns, `=`/`:=` assignments (a `:=` reusing an existing `error`
    included), `var` specs and call arguments, each with the multi-value spread and comma-ok
    forms; builtins count through their recorded signature, so `append(errs, x)` is reported; an
    explicit `error(x)` conversion is not a destination — design §6.1's list — `error(x)` is a
    missed shape.
11. In a spread (`return decl.Two()`) each index is judged against the callee's fact and reported
    at the call, so one line can get two diagnostics — "reports at the converted expression" — a
    duplicate message on one line.
12. **Message.** A declaration-clause last result whose type is not `Nillable` (a struct value)
    gets `<F> returns the concrete error type <T>; return error (Google style: returning errors)`;
    a nillable one keeps the design's message verbatim — "a nil <T>" is false for a type with no
    nil (D133 binds what a message says) — a wording edit.
13. **Widens.** The declaration clause uses `ImplementsError` (`t` or `*t`), so `func F() P` reports
    where only `*P` implements `error` (the message still calls `P` the concrete error type, which
    is loose for that shape); type parameters are skipped; receivers are judged after one pointer
    and aliases — the shared helper — one exotic shape.
14. Facts are exported for every function with a proven result, unexported ones included; the fact
    type is the unexported `nonNil` with an exported `Results` field and `String()` `nonNil[0]` /
    `nonNil[0 1]`; analysistest expectations escape the brackets (``// want F:`nonNil\[0\]` ``) —
    one code path — a few more facts encoded.
15. `<T>` is `types.TypeString(t, types.RelativeTo(pass.Pkg))`, `<x>` is `exprident.Print` — matches
    `optionstyle`, `chandir`, `buildererr` — none.
16. Known false positives beyond the design's, each with no corpus hit (D153: suppress with
    `//nolint:tricorder // typednilerr: <why>`): `if e == nil { return nil }; return e`; and a value
    taken back out of an `error` and returned on its error path, which creates no new typed nil:
    `if e, ok := errors.AsType[*E](err); ok { return e }`, `var t *E; if errors.As(err, &t) {
    return t }`, and `switch e := err.(type) { case *E: return e }` — the guard is `!= nil` only and
    the design's provable forms are closed — a nolint where one appears.
16a. Destinations the design's list omits are not reported: a channel send (`errc <- e`) and a
    composite-literal field (`result{Err: e}`) — design §6.1's list is exhaustive — those are
    missed.

**`logandreturn` (Task 3)**
17. "Carries" is direct only: through parentheses, the returned identifier, a direct argument of
    `fmt.Errorf`/`errors.Join`, or a direct element or field value of a composite literal (or `&`
    of one); `return wrap(err)` and `fmt.Errorf("%s", err.Error())` are not reported — the
    design's list — those shapes are missed.
18. **Narrows.** `Fatal*`, `Panic*` and `Exit*` are excluded anywhere in a method chain (zerolog's
    `log.Fatal().Err(err).Msg(…)` is skipped); `New*`, `Set*`, `With*`, `Default*` only as the
    outermost call — an exit anywhere in the chain ends the program — none.
19. "Assigns `e`" is any assignment statement with `e` on its left (`=`, op-assign, or a `:=` that
    redeclares it) among the statements between the log and the return, nested ones included;
    `&e` passed to `errors.As` does not count — conservative on assignments — `errors.As(x, &err)`
    then return is reported.
20. Any later `return` in the list counts, not only the first; one diagnostic per logging call,
    naming the first logged error in source order; candidates include package-level variables
    (diyddns `internal/email/apprise.go:124` logs and returns `ErrTransportSaturated`, a true
    positive the probe missed: churn 6/0/7, not 6/0/6) — design's "a variable `e`" — none.
21. `<e>` prints the variable's `Name()`; the return's line is `pass.Fset.Position(ret.Pos()).Line`
    — it is always an identifier — none.
22. Stubs for zap, zerolog (`zerolog/log`) and klog live inside `testdata/a/`; klog's stub module is
    `k8s.io/klog/v2 v2.0.0` (Go rejects `v0.0.0` for a `/v2` path); logr and logrus are matched by
    import path but have no stub — klog's stub covers the `Exit*` exclusion (logrus also has `Exit`,
    excluded by the same name check) — logr/logrus paths are untested.
22a. Candidates are collected by walking each logging call's arguments for variables whose type
    implements `error`; `stmtident.Mentions` (which tests one known object) is not used — the
    analyzer starts from the log, not from a known `e` — none.

**`errunwrap` (Task 4)**
23. A declared `Error() string` is a method in `Named.Methods()` (on `T` or `*T`); a promoted
    `Error` does not count; `Unwrap` may be declared or promoted (`types.LookupFieldOrMethod`) —
    a promoted `Unwrap` reaches the cause — none.
24. `[]error` is a slice whose element is the predeclared `error` through aliases; "a type
    implementing error" is `ImplementsError`; a self-typed field is matched by `Named.Origin()`
    after one pointer; one diagnostic per type naming the first cause field; only package-level
    type declarations; `<T>` is the bare type name; aliases are skipped (their `Defs` type is a
    `*types.Alias`) — none.

**`errstrcmp` (Task 5)**
25. The shared testify stub (`internal/testident/testdata/testify/{assert,require}`) gains
    `EqualError` and `ErrorContains` (functions and `*Assertions` methods); every existing test
    using it still passes — the fixture needs them — none.
26. Churn includes tests (D162): 22/64/27 against the design's approximate 20/58/28 — expected —
    none.

**`mustcall` (Task 6)**
27. `<F>` is the enclosing `FuncDecl`'s bare name, for methods too (`Serve`) — matches `nogoinctor`
    and `oncefunc` — a one-line change if a qualified name is wanted.
28. **Narrows (the fixed-input message).** A method call's receiver counts as an input ahead of
    its arguments, for Must calls and template calls (`r.MustWith("1")` gets the runtime message);
    a Must call with no inputs at all (`MustLoad()`) is runtime input, although "every argument is
    fixed" is vacuously true for it — D133 forbids suggesting a rewrite that can change behaviour,
    and a zero-input Must can only fail on state it reads — a genuinely constant zero-argument
    `MustX()` gets the runtime message.
28a. Known false positive (D153): a helper called only from package-level `var` initializers, such
    as diyddns `internal/server/notify/policy.go:12` `func mp(s string) netip.Prefix { return
    netip.MustParsePrefix(s) }`, gets the runtime advice, which does not fit an initializer; the fix
    is to name the helper `Must*` (then it is an allowed place) — the design's allowed places are
    by name — one of diyddns' 3 hits.
29. Allowed places are checked on the outermost `FuncDecl` only: `init` and `main` need no receiver,
    `main` counts only in package `main`, a `Must*` name is allowed for methods too — consistent
    with D155 and `libpanic` — a library `func main` is reported.
30. **Narrows.** A `FuncMap` literal is fixed only when every element has a constant key and a value that names
    a function without a receiver (any package); `html/template.FuncMap` is matched through
    `text/template.FuncMap`, an alias in go1.27 — design's "values are package-level functions" —
    a method value or literal in a `FuncMap` makes the input runtime.
31. `//go:embed` variables are found in every file of the package by `ast.ParseDirective`, same
    package only, referenced by identifier; no look-through of conversions or data flow — the
    design's closed list (D156) — such calls get the runtime message, which is behaviour-safe.
    Consequence: diyddns `internal/server/webui/webui.go:158, 162` get the **runtime** message,
    not the fixed-input one design §6.5's Evidence names, because their `ParseFS` pattern is
    `"templates/"+name+".html"` with `name` a range variable; the count is unchanged.
32. Every matching call is reported, nested ones included; the regexp clause needs every argument
    constant (`info.Types[arg].Value != nil`); package-level `var` initializers are never visited
    (only `FuncDecl` bodies are walked) — the design's text — two lines for a nested chain.

**`mainexit` (Task 7)**
33. **Widens.** Decode-once condition 1 (`Execute`/`ExecuteC`/`ExecuteContext` on a
    `*cobra.Command`) is checked across the whole decoder set (main, the exiting function, and
    same-package functions called in an `os.Exit` argument) — the design's own predicted hit
    diyddns `cmd/diyddns-client/main.go:12` is `os.Exit(run())` with `ExecuteContext` inside
    `run` — none known.
34. For an `os.Exit` in `main` the unit is `main` alone; in a direct callee `F`, `{main, F}`;
    "codes above 2" (D159) applies to decode-once only, as a constant argument > 2; exit-once counts
    every exit call; decode-once reports only `os.Exit` (not `log.Fatal*`, `cobra.CheckErr`);
    `ExecuteContextC` is not in the set — the design's lists — `cobra.CheckErr(root.Execute())` is a
    missed SR-6 hit.
35. "A same-package function main calls directly" is any call in `main`'s body, literals included,
    whose `typeutil.Callee` is declared with a body in the package's non-test, non-generated files;
    the other-package skip fires for any callee `*types.Func` of another non-nil package; the cobra
    guard is `pass.Pkg.Imports()` — consistent with exit-once — none known.
36. Exit-once's `<n>` is the total number of exit calls in `main`, and the first in source order is
    the one not reported; `func main` is found in a non-test, non-generated file — design's
    Files line — none.
36a. Known false positive (D153): an exit code computed outside the `os.Exit` argument,
    `code := exitCode(err); os.Exit(code)` with a same-package `exitCode` that decodes, is reported
    with the decode-once message — design §6.6's decoders are the functions called inside an exit
    argument — a nolint, or `os.Exit(exitCode(err))`.
46. **Shared knowledge single-sourced (DRY tier A).** `cobraident` exports `Path`
    (`"github.com/spf13/cobra"`), used by its own `IsCommand` and by `mainexit` (Task 7) — the import
    path is an external contract with two consumers — none. Task 7 stays unmarked (design §4.2
    calls it new): the edit swaps one literal for the constant, the cobra analyzers' tests in
    `task ci` pin `IsCommand`, and no A/B is run.

**`libloglevel` (Task 8)**
37. **Reading (forbidigo's boundary, as design §6.7 names it; widens against an absolute-path
    reading).** **The `cmd` boundary is the package's import path below its module path**
    (`pass.Pkg.Path()` minus `pass.Module.Path` and its `/`; the whole import path when
    `pass.Module` is nil), not the absolute file path — the absolute path silenced the whole repo
    for a checkout under any directory named `cmd`; forbidigo's `(^|/)cmd/` exclusion is applied
    to paths relative to `go.mod` (`config/golangci.yml` sets `relative-path-mode: gomod`), so this
    is the same boundary (golangci-lint
    v2.14.0's custom binary and analysistest both populate `pass.Module`, probed) — none known.
38. `<call>` is `exprident.Print(call.Fun)`, the callee as written (`slog.Log`, `logger.LogAttrs`);
    the level is argument 1, so a method expression `(*slog.Logger).Log(l, ctx, …)` is not
    reported; the level goes through `constant.ToInt`, compared with `slog.LevelInfo` and printed
    by its `int64` value — `exhaustive` rejects a switch on `slog.Level` — a method-expression call
    is missed.

**`errstring` (Task 9)**
39. The placement message prints `<context>` literally — design §6.8 gives the text and does not
    say to fill it — a substitution if wanted.
40. `<filler>` prints as `c` writes it, trailing space trimmed (`"Failed To"`); clause 1 is literal
    (`"why? "` is not reported); leading spaces are U+0020 only — the design's words — `"\tfailed
    to …"` is missed.
41. A format is rejected exactly where `fmt` prints a structural error (no verb, a bad `[n]`, a
    verb or `*` with no operand, operands left over without an explicit index); `%[1]5d` is
    accepted; `%%` takes no operand even with flags; a spread `fmt.Errorf(f, args...)` skips
    clauses 2 and 3 — the design's "cannot parse, or count mismatch" — one quirk checked rather
    than skipped.
42. A "package-level variable" is a `*types.Var` in its package's scope, any package (`io.EOF`),
    by identifier or selector; `%v` with an `ImplementsError` operand counts as wrapping; "the last
    verb ending `c`" means the `%w` directive ends at `len(strings.TrimRight(c, " "))`; clauses
    report in the order `?`, filler, placement, all at the call — design §6.8 — none.
43. The scanner lives in `analyzers/errstring/format.go` with its own table test; `secretfield`'s
    weaker `parseVerbs` is unchanged — the design puts the scanner in the analyzer — a follow-up
    may share it.
44. Churn includes tests: 1/11/2, one diyddns hit in `internal/server/feed/stream_test.go:149` —
    tests are checked — none.

**`inband` (Task 10)**
45. The guard is design §6.9's as written: `!ok` for any boolean variable, parameters included,
    and `X != nil` for any expression `X` whose type implements `error` (`s.err != nil` too, not only
    an identifier).
    fleet-cli `internal/forgejo/metadata.go:179` (`intervalNote`: `if !archived { return "" }`,
    where `""` means "nothing to mention") is reported, so churn is 0/1/1, not 0/0/1 — design
    binds, and D153 accepts a heuristic false positive with a justified nolint — one fleet-cli
    nolint at adoption.

**Plan file name**
47. This plan is `docs/plans/2026-10-16-go-tricorder-phase5a-implementation.md`; Task 11's
    roadmap text links it by that name.

## Review Focus

These are the input classes most likely to reach these rules in real code that the design does
not spell out, with where each is pinned:

1. **Facts across packages and the cache** (`typednilerr`): pinned by
   `analyzers/typednilerr/testdata/a/{decl,use}` with `// want F:` expectations; the e2e and churn
   runs use fresh caches, and Task 1 keeps `task lint`'s cache fresh (D171).
2. **Provably non-nil values** (locals, unexported sentinels, guards): `typednilerr`'s
   `use/sentinel.go` and `use/use.go`.
3. **Shadowed or aliased package names** (`slog`, `template`, `regexp`, `cobra`): every rule
   matches by object (`typeutil.Callee`, `types.Func.FullName`), never by identifier text; pinned in
   each fixture by calls through renamed imports where the reference build added them.
4. **Generated files and `_test.go` files**: generated files are skipped by every rule through
   `scope.Files`; a `gen.go` negative case pins it in the `typednilerr`, `errstrcmp`, `mustcall`,
   `libloglevel` and `inband` fixtures (the other four rely on `scope.Files`' own tests). Test files
   are checked or skipped per design §6.x's Files line, pinned by a `_test.go` file in every fixture
   except `mainexit`'s (a `_test.go` file cannot hold anything a non-test `main` calls).
5. **Self-lint**: every new analyzer runs over go-tricorder itself from the task that adds it, so a
   later rule cannot leave an earlier rule's code with findings (each task's Step 7).

---

### Task 1: Lint cache freshness (design §9, D171)

**Files:**
- Modify: `.taskfiles/go.yml`

**Interfaces:**
- Consumes: the existing `gcl:build` and `lint` tasks.
- Produces: `GOLANGCI_LINT_CACHE` set to `<repo>/bin/gcl-cache` for every task, and `gcl:build`
  clearing that directory after each build.

Test note: tooling only, no Go behaviour. The proof is design §9's three checks in Step 2, then
`task ci`. Every later task depends on this one: from here on `task go:lint` reads a cache that
no older plugin build has filled.

- [ ] **Step 1: Point the lint cache at `bin/gcl-cache` and clear it on every build.**

In `.taskfiles/go.yml`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```yaml
version: '3'
```

with

```yaml
version: '3'

env:
  # Repo-local lint cache: golangci-lint custom's version hash ignores subdirectories, so a
  # rebuilt plugin would reuse stale issues and facts from a shared cache (D171).
  GOLANGCI_LINT_CACHE: '{{.ROOT_DIR}}/bin/gcl-cache'
```

Replacement 2 of 2. Replace

```yaml
      - golangci-lint custom
```

with

```yaml
      - golangci-lint custom
      - rm -rf bin/gcl-cache
```


- [ ] **Step 2: Verify the cache is cleared by a build and used by a lint (design §9).**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy mkdir -p bin/gcl-cache
rtk proxy touch bin/gcl-cache/marker
rtk proxy task --force go:gcl:build
rtk proxy sh -c 'test ! -e bin/gcl-cache && echo cleared'
```
Expected: the build output ends with `task: [go:gcl:build] rm -rf bin/gcl-cache`, then `cleared`.
(`--force` runs the build regardless of `sources`; a plain `touch` of a source would not, because
Task's checksum ignores mtimes.)

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy task go:lint
rtk proxy sh -c 'test -d bin/gcl-cache && echo used'
rtk proxy task go:lint
```
Expected: the first `task go:lint` output contains `task: [go:lint] bin/custom-gcl run` and ends
with `0 issues.` (it may first re-run `gcl:build`); then `used`; then the second `task go:lint`
ends with `0 issues.` again (the warm repo-local cache works).

- [ ] **Step 3: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy mkdir -p /tmp/go-tricorder-phase5a
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5a/lint-cache.XXXXXX) bin/custom-gcl run'
```
Expected: `0 issues.`

- [ ] **Step 4: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy git add .taskfiles/go.yml
rtk proxy git commit -m "build(lint): use a repo-local lint cache cleared on every plugin build" -m "Phase 5 design §9, D171: golangci-lint custom's version hash, which salts the lint cache, ignores every subdirectory (pkg/commands/internal/dirhash.go:62 joins go.mod to the root, not the walked directory), so a rebuilt plugin served stale issues and stale go/analysis facts from a warm shared cache. .taskfiles/go.yml now sets GOLANGCI_LINT_CACHE to bin/gcl-cache for every task, and gcl:build deletes that directory after golangci-lint custom. e2e sets its own cache per command and churn uses a fresh one, so both were already safe." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `build(lint): use a repo-local lint cache cleared on every plugin build`,
then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned
fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a
signing error, follow the Commits rule).

---

### Task 2: `typednilerr` (design §6.1; SR-5, UP-38), with `typeident.ImplementsError`/`Nillable` and `exprident.Print`
Kind: refactor

**Files:**
- Create: `analyzers/typednilerr/doc.go`, `analyzers/typednilerr/testdata/a/decl/decl.go`, `analyzers/typednilerr/testdata/a/decl/gen.go`, `analyzers/typednilerr/testdata/a/go.mod`, `analyzers/typednilerr/testdata/a/use/gen.go`, `analyzers/typednilerr/testdata/a/use/sentinel.go`, `analyzers/typednilerr/testdata/a/use/use.go`, `analyzers/typednilerr/testdata/a/use/use_test.go`, `analyzers/typednilerr/typednilerr.go`, `analyzers/typednilerr/typednilerr_test.go`, `e2e/testdata/current/typednilerr.go`, `internal/exprident/testdata/a/print.go`
- Modify: `RULES.md`, `analyzers/cmpor/cmpor.go`, `e2e/testdata/current/expected.txt`, `e2e/testdata/upstream/up089/up089.go`, `internal/exprident/doc.go`, `internal/exprident/exprident.go`, `internal/exprident/exprident_test.go`, `internal/typeident/doc.go`, `internal/typeident/typeident.go`, `internal/typeident/typeident_test.go`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `typeident.IsError`, `exprident.AddressOf`, `objident.Builtin`, `objident.Predeclared`, `stmtident.IsVar`, `typeutil`, `scope.Files`.
- Produces: `typeident.ImplementsError(t types.Type) bool`, `typeident.Nillable(t types.Type) bool`,
  `exprident.Print(e ast.Expr) string`; `typednilerr.Analyzer` with the object fact `nonNil`.
  `cmpor` calls `exprident.Print`; its messages are unchanged (`Kind: refactor`).

- [ ] **Step 1: Write the failing tests.** The helpers get table and probe tests; `typednilerr`'s module `testdata/a` has two packages, `a/decl` (declares the error types and functions, with fact expectations) and `a/use` (imports `a/decl` and converts), so the fact is proven to cross packages (design §12.1).

Create `analyzers/typednilerr/testdata/a/decl/decl.go`:

```go
// Package decl declares the error types and functions package use converts.
// Its want comments carry the nonNil facts and the declaration clause.
package decl

// E is an error type with a pointer receiver.
type E struct{}

func (*E) Error() string { return "e" }

// V is an error type with a value receiver; it has no nil value.
type V struct{}

func (V) Error() string { return "v" }

// M is an error type with a nil value that is not a pointer.
type M map[string]string

func (M) Error() string { return "m" }

// P is a struct whose pointer implements error.
type P struct{}

func (*P) Error() string { return "p" }

func keep(**E) {}

// Declaration clause.

func New() *E { // want New:`nonNil\[0\]` `New returns the concrete error type \*E; return error, so a nil \*E can never become a non-nil error \(Google style: returning errors\)`
	return &E{}
}

func Value() V { // want `Value returns the concrete error type V; return error \(Google style: returning errors\)`
	return V{}
}

func Map() M { // want `Map returns the concrete error type M; return error, so a nil M can never become a non-nil error \(Google style: returning errors\)`
	return nil
}

func Struct() P { // want `Struct returns the concrete error type P; return error \(Google style: returning errors\)`
	return P{}
}

func (*E) Clone() (int, *E) { // want Clone:`nonNil\[1\]` `Clone returns the concrete error type \*E; return error`
	return 0, new(E)
}

func Find(k string) (*E, bool) { // last result bool: not reported
	if k == "" {
		return nil, false
	}
	return &E{}, true
}

func (*E) Pair() (*E, bool) { // want Pair:`nonNil\[0\]`
	return &E{}, true
}

func Two() (*E, *E) { // want Two:`nonNil\[0\]` `Two returns the concrete error type \*E`
	return &E{}, nil
}

func Both() (*E, *E) { // want Both:`nonNil\[0 1\]` `Both returns the concrete error type \*E`
	return &E{}, new(E)
}

func Iface() error { return nil }

func Zero[T error]() T { // a type parameter is not a concrete type
	var t T
	return t
}

type inner struct{}

func (inner) Make() *E { return nil } // exported method of an unexported type

func build() *E { return nil } // unexported

// Facts.

func wrap() *E { // want wrap:`nonNil\[0\]`
	return lit() // declared below: the fixed point does not depend on order
}

func lit() *E { // want lit:`nonNil\[0\]`
	return &E{}
}

func alloc() *E { // want alloc:`nonNil\[0\]`
	return new(E)
}

func spread() (*E, *E) { // want spread:`nonNil\[0\]`
	return Two()
}

func pick(b bool) *E { // want pick:`nonNil\[0\]`
	switch {
	case b:
		return New()
	default:
		return wrap()
	}
}

func local(b bool) *E { // want local:`nonNil\[0\]`
	e := &E{}
	if b {
		e = alloc()
	}
	return e
}

func chain() *E { // want chain:`nonNil\[0\]`
	e := lit()
	f := e
	return f
}

func split() *E { // want split:`nonNil\[0\]`
	a, _ := Two()
	return a
}

func outer() *E { // want outer:`nonNil\[0\]`
	f := func() *E { return nil } // a nested literal's return is its own
	_ = f
	return &E{}
}

func panics() *E { // want panics:`nonNil\[0\]`
	panic("no return statement, so no nil return")
}

// No fact.

func mixed(b bool) *E {
	if b {
		return nil
	}
	return &E{}
}

func reassigned(b bool) *E {
	e := &E{}
	if b {
		e = nil
	}
	return e
}

func addressed() *E {
	e := &E{}
	keep(&e)
	return e
}

func declared() *E {
	var p *E // no initializer: counts as an assignment of nil
	p = &E{}
	return p
}

func bare() (e *E) {
	e = &E{}
	return
}

func second() *E {
	_, b := Two()
	return b
}

func param(e *E) *E { return e }

func captured() *E {
	e := &E{}
	func() { e = nil }()
	return e
}

func recursive(n int) *E { // the fixed point starts from no facts
	if n > 0 {
		return recursive(n - 1)
	}
	return &E{}
}

func value() V { return V{} } // V has no nil value

func mapped() M { return M{} } // M{} is not one of the provable forms
```

Create `analyzers/typednilerr/testdata/a/decl/gen.go`:

```go
// Code generated by hand; DO NOT EDIT.

package decl

// Gen's fact is exported although the file is generated; no declaration
// clause is reported here.
func Gen() *E { // want Gen:`nonNil\[0\]`
	return &E{}
}

func genConvert() error {
	return build() // generated: not reported
}
```

Create `analyzers/typednilerr/testdata/a/go.mod`:

```
module a

go 1.27
```

Create `analyzers/typednilerr/testdata/a/use/gen.go`:

```go
// Code generated by hand; DO NOT EDIT.

package use

func genConvert() error {
	return maybe() // generated: not reported
}
```

Create `analyzers/typednilerr/testdata/a/use/sentinel.go`:

```go
package use

import "a/decl"

// Package-level variables: an unexported one is provably non-nil when every
// assignment to it in the package is one of the non-nil forms and its address
// is never taken.

var (
	errSentinel  = &decl.E{} // never reassigned
	errSetLater  = &decl.E{} // reassigned non-nil in a function literal
	errFromLocal = &decl.E{} // reassigned from a provably non-nil local
	errReset     = &decl.E{} // reassigned to nil in reset
	errAddressed = &decl.E{} // address taken in addressed
	errNoInit    *decl.E     // no initializer: an assignment of nil
	ErrExported  = &decl.E{} // exported: another package may assign it
)

func init() { errNoInit = &decl.E{} }

func setLater() { func() { errSetLater = new(decl.E) }() }

func setFromLocal() {
	e := decl.New()
	errFromLocal = e
}

func reset() { errReset = nil }

func addressed() **decl.E { return &errAddressed }

func sentinels() error {
	take(errSentinel)
	take(errSetLater)
	take(errFromLocal)
	take(errReset)     // want `errReset has concrete type \*a/decl\.E and may be nil`
	take(errAddressed) // want `errAddressed has concrete type \*a/decl\.E and may be nil`
	take(errNoInit)    // want `errNoInit has concrete type \*a/decl\.E and may be nil`
	take(ErrExported)  // want `ErrExported has concrete type \*a/decl\.E and may be nil`
	return errSentinel
}

func viaSentinel() *decl.E { // want viaSentinel:`nonNil\[0\]`
	return errSentinel
}

func returnViaSentinel() error { return viaSentinel() }
```

Create `analyzers/typednilerr/testdata/a/use/use.go`:

```go
// Package use converts package decl's values to error, so the nonNil facts
// cross a package boundary.
package use

import (
	"errors"

	"a/decl"
)

func maybe() *decl.E { return nil }

func take(error) {}

func many(...error) {}

func pair(error, error) {}

// Clause 1: return x.

func returnParam(e *decl.E) error {
	return e // want `e has concrete type \*a/decl\.E and may be nil; a nil \*a/decl\.E stored in an error is a non-nil error, so err != nil is true; return a literal nil on the no-error path \(Google style: returning errors\)`
}

func returnMap(m decl.M) error {
	return m // want `m has concrete type a/decl\.M and may be nil`
}

func returnDeclared() error {
	var p *decl.E
	return p // want `p has concrete type \*a/decl\.E and may be nil`
}

func returnDeclaredThenSet() error {
	var p *decl.E // counts as an assignment of nil
	p = &decl.E{}
	return p // want `p has concrete type \*a/decl\.E and may be nil`
}

func returnAddressed() error {
	e := &decl.E{}
	p := &e
	_ = p
	return e // want `e has concrete type \*a/decl\.E and may be nil`
}

func returnLocal() error {
	e := maybe()
	return e // want `e has concrete type \*a/decl\.E and may be nil`
}

func returnSecond() (int, error) {
	e := maybe()
	return 0, e // want `e has concrete type \*a/decl\.E and may be nil`
}

func returnInLiteral() func() error {
	return func() error {
		return maybe() // want `maybe\(\) has concrete type \*a/decl\.E and may be nil`
	}
}

// Clause 2: return f().

func returnCall() error {
	return maybe() // want `maybe\(\) has concrete type \*a/decl\.E and may be nil`
}

func returnTuple() (error, error) {
	return decl.Two() // want `decl\.Two\(\) has concrete type \*a/decl\.E and may be nil`
}

func returnFind() (error, bool) {
	return decl.Find("k") // want `decl\.Find\("k"\) has concrete type \*a/decl\.E and may be nil`
}

// Clause 3: assignment, var and argument.

func assign(e *decl.E) (err error) {
	err = e // want `e has concrete type \*a/decl\.E and may be nil`
	return err
}

func assignTuple() (err error) {
	err, _ = decl.Find("k") // want `decl\.Find\("k"\) has concrete type \*a/decl\.E and may be nil`
	return err
}

func redeclare(err error) error {
	n, err := 0, maybe() // want `maybe\(\) has concrete type \*a/decl\.E and may be nil`
	_ = n
	return err
}

func varDecl(e *decl.E) error {
	var err error = e // want `e has concrete type \*a/decl\.E and may be nil`
	return err
}

func argument(e *decl.E) {
	take(e)            // want `e has concrete type \*a/decl\.E and may be nil`
	many(nil, e)       // want `e has concrete type \*a/decl\.E and may be nil`
	pair(decl.Two())   // want `decl\.Two\(\) has concrete type \*a/decl\.E and may be nil`
	_ = errors.Join(e) // want `e has concrete type \*a/decl\.E and may be nil`
	var errs []error
	errs = append(errs, e) // want `e has concrete type \*a/decl\.E and may be nil`
	many(errs...)
}

// Ignored: provably non-nil.

func literal() error { return &decl.E{} }

func allocated() error { return new(decl.E) }

func viaFact() error { return decl.New() }

func viaGenerated() error { return decl.Gen() }

func viaMethod(x *decl.E) (error, bool) { return x.Pair() }

func viaLocal(b bool) error {
	e := decl.New()
	if b {
		e = &decl.E{}
	}
	return e
}

func viaTupleFact() (error, int) {
	e, _ := decl.Two()
	return e, 0
}

func argumentFact() {
	take(decl.New())
	many(decl.Both())
}

// Ignored: guarded by x != nil.

func guarded() error {
	e := maybe()
	if e != nil {
		return e
	}
	return nil
}

func guardedConjunct(ok bool) error {
	if e := maybe(); e != nil && ok {
		take(e)
		return e
	}
	return nil
}

func guardedReversed() error {
	if e := maybe(); nil != e {
		return e
	}
	return nil
}

func guardedThenReassigned() error {
	e := maybe()
	if e != nil {
		take(e)
		e = maybe()
		return e // want `e has concrete type \*a/decl\.E and may be nil`
	}
	return nil
}

func unguardedElse() error {
	e := maybe()
	if e != nil {
		return nil
	} else {
		return e // want `e has concrete type \*a/decl\.E and may be nil`
	}
}

// Ignored: untyped nil, interface types and other non-conversions.

func untypedNil() error {
	take(nil)
	var err error = nil
	err = nil
	_ = err
	return nil
}

func iface(err error) error {
	take(err)
	return err
}

func valueType() error { return decl.V{} }

func notError() *decl.E { return maybe() }

func blank() {
	var _ error = (*decl.E)(nil) // the interface-satisfaction idiom
	take(error(maybe()))         // an explicit conversion is not a listed destination
}

func define() error {
	e := maybe() // e has type *decl.E: no conversion
	_ = e
	return nil
}
```

Create `analyzers/typednilerr/testdata/a/use/use_test.go`:

```go
package use

import (
	"testing"

	"a/decl"
)

func TestConvert(t *testing.T) {
	var err error = maybe() // want `maybe\(\) has concrete type \*a/decl\.E and may be nil`
	_ = err
	take(decl.New())
}
```

Create `analyzers/typednilerr/typednilerr_test.go`:

```go
package typednilerr_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/typednilerr"
)

func TestTypednilerr(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), typednilerr.Analyzer, "./...")
}
```

In `internal/exprident/exprident_test.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
// and the second pair(key, e) with a given key reports Same for the two e.
```

with

```go
// show(e) Print, and the second pair(key, e) with a given key reports Same for
// the two e.
```

Replacement 2 of 2. Replace

```go
					}
				case "callfree":
```

with

```go
					}
				case "show":
					pass.Reportf(call.Pos(), "print %s", Print(call.Args[0]))
				case "callfree":
```

Create `internal/exprident/testdata/a/print.go`:

```go
package a

func show(e any) {}

func shown(longName, b int) {
	show(longName + b)                                          // want `print longName \+ b`
	show(longName + longName + longName + longName + longName) // want `print …`
	show("éééééééééééééééééééééééééééééééééééééé")                     // want `print "éééééééééééééééééééééééééééééééééééééé"`
}
```

In `internal/typeident/typeident_test.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
import (
```

with

```go
import (
	"go/ast"
	"go/parser"
```

Replacement 2 of 2. Replace

```go
				t.Errorf("IsError(%s) = %t, want %t", tt.typ, got, tt.want)
			}
		})
	}
}
```

with

```go
				t.Errorf("IsError(%s) = %t, want %t", tt.typ, got, tt.want)
			}
		})
	}
}

// checkSource type-checks src, a package with no imports, for the tests that
// need declared methods.
func checkSource(t *testing.T, src string) *types.Package {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "src.go", src, 0)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	pkg, err := new(types.Config).Check("p", fset, []*ast.File{f}, nil)
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	return pkg
}

func TestImplementsErrorAndNillable(t *testing.T) {
	pkg := checkSource(t, `package p

type ValErr struct{}

func (ValErr) Error() string { return "" }

type PtrErr struct{}

func (*PtrErr) Error() string { return "" }

type MapErr map[string]int

func (MapErr) Error() string { return "" }

type Plain struct{}

type Iface interface{ Error() string }

type Fn func()

type Generic[T any] struct{ v T }
`)
	named := func(name string) types.Type { return pkg.Scope().Lookup(name).Type() }
	generic, ok := named("Generic").(*types.Named)
	if !ok {
		t.Fatalf("Generic is %T, want *types.Named", named("Generic"))
	}
	tparam := generic.TypeParams().At(0)
	tests := []struct {
		name         string
		typ          types.Type
		wantImpl     bool
		wantNillable bool
	}{
		{name: "value_receiver", typ: named("ValErr"), wantImpl: true, wantNillable: false},
		{name: "pointer_to_value_receiver", typ: types.NewPointer(named("ValErr")), wantImpl: true, wantNillable: true},
		{name: "pointer_receiver_value", typ: named("PtrErr"), wantImpl: true, wantNillable: false},
		{name: "pointer_receiver_pointer", typ: types.NewPointer(named("PtrErr")), wantImpl: true, wantNillable: true},
		{name: "map_error", typ: named("MapErr"), wantImpl: true, wantNillable: true},
		{name: "plain", typ: named("Plain"), wantImpl: false, wantNillable: false},
		{name: "plain_pointer", typ: types.NewPointer(named("Plain")), wantImpl: false, wantNillable: true},
		{name: "interface", typ: named("Iface"), wantImpl: true, wantNillable: false},
		{name: "error", typ: types.Universe.Lookup("error").Type(), wantImpl: true, wantNillable: false},
		{name: "func", typ: named("Fn"), wantImpl: false, wantNillable: true},
		{name: "slice", typ: types.NewSlice(types.Typ[types.Int]), wantImpl: false, wantNillable: true},
		{name: "chan", typ: types.NewChan(types.SendRecv, types.Typ[types.Int]), wantImpl: false, wantNillable: true},
		{name: "type_param", typ: tparam, wantImpl: false, wantNillable: false},
		{name: "basic", typ: types.Typ[types.String], wantImpl: false, wantNillable: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ImplementsError(tt.typ); got != tt.wantImpl {
				t.Errorf("ImplementsError(%s) = %t, want %t", tt.typ, got, tt.wantImpl)
			}
			if got := Nillable(tt.typ); got != tt.wantNillable {
				t.Errorf("Nillable(%s) = %t, want %t", tt.typ, got, tt.wantNillable)
			}
		})
	}
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy go test -count=1 ./internal/typeident ./internal/exprident ./analyzers/typednilerr
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/internal/typeident [build failed]
FAIL	github.com/jacaudi/tricorder/internal/exprident [build failed]
FAIL	github.com/jacaudi/tricorder/analyzers/typednilerr [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/typednilerr: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a/analyzers/typednilerr
# github.com/jacaudi/tricorder/internal/typeident [github.com/jacaudi/tricorder/internal/typeident.test]
internal/typeident/typeident_test.go:142:14: undefined: ImplementsError
internal/typeident/typeident_test.go:145:14: undefined: Nillable
# github.com/jacaudi/tricorder/internal/exprident [github.com/jacaudi/tricorder/internal/exprident.test]
internal/exprident/exprident_test.go:75:43: undefined: Print
```

- [ ] **Step 3: Implement.** The helpers, the analyzer, `cmpor`'s switch to `exprident.Print`, and the `All()` line.

In `analyzers/cmpor/cmpor.go`, make these 3 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 3. Replace

```go
	"strings"
	"unicode/utf8"
```

with

```go
	"strings"
```

Replacement 2 of 3. Replace

```go
const gate = "go1.22"

// maxFold is the longest initializer, in characters, a folded message quotes;
// a longer one prints as an ellipsis.
const maxFold = 40
```

with

```go
const gate = "go1.22"
```

Replacement 3 of 3. Replace

```go
		src := types.ExprString(a)
		if utf8.RuneCountInString(src) > maxFold {
			src = "…"
		}
		use = fmt.Sprintf("%s := cmp.Or(%s, %s)", xs, src, strings.Join(args, ", "))
```

with

```go
		use = fmt.Sprintf("%s := cmp.Or(%s, %s)", xs, exprident.Print(a), strings.Join(args, ", "))
```

Create `analyzers/typednilerr/doc.go`:

```go
// Package typednilerr reports a concrete error value that may be nil stored in
// an error, where err != nil is then true, and an exported function whose last
// result is a concrete error type (Google style: returning errors). It exports
// the nonNil object fact, so a call of a function that never returns nil, in
// this package or another, is not reported.
package typednilerr
```

Create `analyzers/typednilerr/typednilerr.go`:

```go
package typednilerr

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports a concrete error value that may be nil converted to error,
// and an exported function whose last result is a concrete error type.
var Analyzer = &analysis.Analyzer{
	Name:      "typednilerr",
	Doc:       "reports a concrete error value that may be nil converted to error, and an exported function whose last result is a concrete error type (Google style: returning errors)",
	URL:       "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-typednilerr",
	Run:       run,
	FactTypes: []analysis.Fact{new(nonNil)},
}

// nonNil is the object fact on a function that names, by index, each result
// of a nillable concrete error type for which every return statement yields a
// provably non-nil value (design §6.1). Results is exported so the fact
// encodes for the packages that import this one.
type nonNil struct {
	Results []int
}

func (*nonNil) AFact() {}

// String prints the fact as nonNil[0] or nonNil[0 1], for analysistest.
func (f *nonNil) String() string { return fmt.Sprintf("nonNil%v", f.Results) }

type checker struct {
	pass  *analysis.Pass
	facts map[*types.Func][]int // the nonNil results of this package's functions
}

func run(pass *analysis.Pass) (any, error) {
	c := &checker{pass: pass, facts: map[*types.Func][]int{}}
	c.solve()
	for fn, results := range c.facts {
		pass.ExportObjectFact(fn, &nonNil{Results: results})
	}
	for _, f := range scope.Files(pass, true) {
		for _, decl := range f.Decls {
			c.declaration(decl)
			c.conversions(decl)
		}
	}
	return nil, nil
}

// solve computes the facts of the package's functions over every file,
// generated files included, to the least fixed point: it starts from no facts
// and repeats until no function gains a result, so a call that recurses
// proves nothing.
func (c *checker) solve() {
	var funcs []*ast.FuncDecl
	for _, f := range c.pass.Files {
		for _, decl := range f.Decls {
			if fd, ok := decl.(*ast.FuncDecl); ok && fd.Body != nil {
				funcs = append(funcs, fd)
			}
		}
	}
	for changed := true; changed; {
		changed = false
		for _, fd := range funcs {
			fn, ok := c.pass.TypesInfo.Defs[fd.Name].(*types.Func)
			if !ok {
				continue
			}
			// A result once proven stays proven, so a longer list is a change.
			if results := c.results(fd, fn); len(results) > len(c.facts[fn]) {
				c.facts[fn] = results
				changed = true
			}
		}
	}
}

// results returns the indices of fn's results of a nillable concrete error
// type for which every return statement in fd's body, nested function
// literals excluded, yields a provably non-nil value. A bare return proves
// nothing; a body with no return statement never returns nil.
func (c *checker) results(fd *ast.FuncDecl, fn *types.Func) []int {
	var returns []*ast.ReturnStmt
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if ret, ok := n.(*ast.ReturnStmt); ok {
			returns = append(returns, ret)
		}
		_, lit := n.(*ast.FuncLit)
		return !lit
	})
	sig := fn.Signature().Results()
	var proven []int
	for i := range sig.Len() {
		if !nillableError(sig.At(i).Type()) {
			continue
		}
		mayBeNil := slices.ContainsFunc(returns, func(ret *ast.ReturnStmt) bool {
			x, idx := operand(ret.Results, sig.Len(), i)
			return !c.nonNil(fd, x, idx, nil)
		})
		if !mayBeNil {
			proven = append(proven, i)
		}
	}
	return proven
}

// nonNil reports whether x, or its idx-th value when x has several, is
// provably non-nil: &T{…}, new(T), a call whose callee carries the nonNil fact
// for that result, or a variable whose every assignment is one of those and
// whose address is not taken: a local variable of root, or an unexported
// package-level variable of this package. A nil x (a bare return, or an
// assignment with no value of its own) proves nothing. seen holds the
// variables being decided, so a cycle of assignments proves nothing.
func (c *checker) nonNil(root ast.Node, x ast.Expr, idx int, seen []*types.Var) bool {
	info := c.pass.TypesInfo
	switch x := ast.Unparen(x).(type) {
	case *ast.UnaryExpr:
		_, lit := ast.Unparen(x.X).(*ast.CompositeLit)
		return x.Op == token.AND && lit
	case *ast.CallExpr:
		if objident.Builtin(info, x, "new") {
			return true
		}
		fn := typeutil.StaticCallee(info, x)
		return fn != nil && slices.Contains(c.resultsOf(fn), idx)
	case *ast.Ident:
		v, ok := info.Uses[x].(*types.Var)
		if !ok || slices.Contains(seen, v) {
			return false
		}
		values, ok := c.assignments(root, v)
		return ok && !slices.ContainsFunc(values, func(a value) bool {
			return !c.nonNil(a.root, a.expr, a.idx, append(seen, v))
		})
	}
	return false
}

// resultsOf returns the nonNil results of fn: this package's from the fixed
// point so far, another package's from its exported fact.
func (c *checker) resultsOf(fn *types.Func) []int {
	if fn.Pkg() == c.pass.Pkg {
		return c.facts[fn]
	}
	var fact nonNil
	if c.pass.ImportObjectFact(fn, &fact) {
		return fact.Results
	}
	return nil
}

// value is an expression assigned to a variable, or its idx-th value when the
// expression has several (a multi-value call or a comma-ok form), with the
// top-level declaration it appears in, which holds the locals it may name.
type value struct {
	expr ast.Expr
	idx  int
	root ast.Node
}

// assignments returns every value assigned to the variable v, nested function
// literals included: by root, for a local variable of root, or by any
// declaration in the package's files, for an unexported package-level
// variable of this package. An assignment with no value of its own (a
// declaration without one, which assigns nil, a range clause or an
// op-assignment) records a nil expression, which proves nothing. It reports
// false when v is neither (a parameter, a named result, a type switch's
// symbol, or an exported or imported package-level variable, which another
// package may assign), and when the walked code takes v's address, since a
// write through the pointer is an assignment this walk cannot see.
func (c *checker) assignments(root ast.Node, v *types.Var) ([]value, bool) {
	a := &assigner{info: c.pass.TypesInfo, v: v}
	switch {
	case v.Parent() != c.pass.Pkg.Scope():
		a.walk(root)
	case !v.Exported():
		for _, f := range c.pass.Files {
			for _, decl := range f.Decls {
				a.walk(decl)
			}
		}
	}
	return a.values, a.declared && !a.addressed
}

// assigner records the values the walked code assigns to v, whether it
// declares v, and whether it takes v's address.
type assigner struct {
	info      *types.Info
	v         *types.Var
	root      ast.Node // the top-level declaration being walked
	values    []value
	declared  bool
	addressed bool
}

func (a *assigner) walk(root ast.Node) {
	a.root = root
	ast.Inspect(root, a.visit)
}

func (a *assigner) visit(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.AssignStmt:
		plain := n.Tok == token.ASSIGN || n.Tok == token.DEFINE
		for i, lhs := range n.Lhs {
			if plain {
				a.assign(lhs, n.Rhs, len(n.Lhs), i)
			} else {
				a.assign(lhs, nil, len(n.Lhs), i)
			}
		}
	case *ast.ValueSpec:
		for i, name := range n.Names {
			a.assign(name, n.Values, len(n.Names), i)
		}
	case *ast.RangeStmt:
		a.assign(n.Key, nil, 1, 0)
		a.assign(n.Value, nil, 1, 0)
	}
	if x := exprident.AddressOf(a.info, n); x != nil && a.is(x) {
		a.addressed = true
	}
	return !a.addressed
}

// assign records the i-th of n values when lhs denotes v, noting when lhs
// also declares v. lhs may be nil: a range clause can omit its key or value.
func (a *assigner) assign(lhs ast.Expr, values []ast.Expr, n, i int) {
	if !a.is(lhs) {
		return
	}
	id, _ := ast.Unparen(lhs).(*ast.Ident)
	a.declared = a.declared || a.info.Defs[id] == a.v
	x, idx := operand(values, n, i)
	a.values = append(a.values, value{x, idx, a.root})
}

// is reports whether e, through parentheses, is an identifier denoting v.
func (a *assigner) is(e ast.Expr) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)
	return ok && a.info.ObjectOf(id) == a.v
}

// operand returns the expression that yields the i-th of n values, and that
// value's index within it: values[i] when each value has its own expression,
// or the i-th value of a lone multi-value expression. It returns nil when
// values is empty: a bare return, or a declaration without a value.
func operand(values []ast.Expr, n, i int) (ast.Expr, int) {
	switch len(values) {
	case n:
		return values[i], 0
	case 1:
		return values[0], i
	}
	return nil, 0
}

// declaration reports an exported function, or an exported method of an
// exported type, whose last result is a concrete type implementing error.
func (c *checker) declaration(decl ast.Decl) {
	fd, ok := decl.(*ast.FuncDecl)
	if !ok || !fd.Name.IsExported() {
		return
	}
	fn, ok := c.pass.TypesInfo.Defs[fd.Name].(*types.Func)
	if !ok {
		return
	}
	sig := fn.Signature()
	if sig.Results().Len() == 0 || sig.Recv() != nil && !exportedType(sig.Recv().Type()) {
		return
	}
	last := sig.Results().At(sig.Results().Len() - 1).Type()
	if types.IsInterface(last) || !typeident.ImplementsError(last) {
		return
	}
	fields := fd.Type.Results.List
	pos := fields[len(fields)-1].Type.Pos()
	name := types.TypeString(last, types.RelativeTo(c.pass.Pkg))
	if !typeident.Nillable(last) {
		// A value type has no nil, so only the interface advice applies.
		c.pass.Reportf(pos, "%s returns the concrete error type %s; return error (Google style: returning errors)", fd.Name.Name, name)
		return
	}
	c.pass.Reportf(pos, "%s returns the concrete error type %s; return error, so a nil %s can never become a non-nil error (Google style: returning errors)", fd.Name.Name, name, name)
}

// exportedType reports whether t, or the type t points to, is an exported
// named type.
func exportedType(t types.Type) bool {
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		t = ptr.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	return ok && named.Obj().Exported()
}

// conversions reports each value in decl of a nillable concrete error type
// that may be nil and flows into a destination of type error: a result, an
// assigned or declared variable, or a parameter.
func (c *checker) conversions(decl ast.Decl) {
	info := c.pass.TypesInfo
	var stack []ast.Node
	ast.Inspect(decl, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		switch n := n.(type) {
		case *ast.ReturnStmt:
			results := enclosingResults(info, stack)
			for i := range results.Len() {
				x, idx := operand(n.Results, results.Len(), i)
				c.convert(decl, stack, results.At(i).Type(), x, idx)
			}
		case *ast.AssignStmt:
			if n.Tok == token.ASSIGN || n.Tok == token.DEFINE {
				for i, lhs := range n.Lhs {
					x, idx := operand(n.Rhs, len(n.Lhs), i)
					c.convert(decl, stack, dest(info, lhs), x, idx)
				}
			}
		case *ast.ValueSpec:
			for i, name := range n.Names {
				x, idx := operand(n.Values, len(n.Names), i)
				c.convert(decl, stack, dest(info, name), x, idx)
			}
		case *ast.CallExpr:
			c.arguments(decl, stack, n)
		}
		stack = append(stack, n)
		return true
	})
}

// enclosingResults returns the results of the innermost function in stack.
func enclosingResults(info *types.Info, stack []ast.Node) *types.Tuple {
	for _, n := range slices.Backward(stack) {
		switch n := n.(type) {
		case *ast.FuncLit:
			if sig, ok := info.TypeOf(n).(*types.Signature); ok {
				return sig.Results()
			}
			return nil
		case *ast.FuncDecl:
			if fn, ok := info.Defs[n.Name].(*types.Func); ok {
				return fn.Signature().Results()
			}
			return nil
		}
	}
	return nil
}

// dest returns the type of the variable lhs denotes, or nil for the blank
// identifier, whose value nothing observes (var _ error = (*T)(nil) is the
// interface-satisfaction idiom).
func dest(info *types.Info, lhs ast.Expr) types.Type {
	if id, ok := lhs.(*ast.Ident); ok && id.Name == "_" {
		return nil
	}
	return info.TypeOf(lhs)
}

// arguments checks each argument of call against the parameter that receives
// it. A conversion has no parameters, and a slice spread with ... into a
// variadic parameter converts no element.
func (c *checker) arguments(root ast.Node, stack []ast.Node, call *ast.CallExpr) {
	info := c.pass.TypesInfo
	if info.Types[call.Fun].IsType() {
		return
	}
	sig, ok := info.TypeOf(call.Fun).Underlying().(*types.Signature)
	if !ok {
		return
	}
	n := len(call.Args)
	if n == 1 {
		if tuple, ok := info.TypeOf(call.Args[0]).(*types.Tuple); ok {
			n = tuple.Len()
		}
	}
	for i := range n {
		x, idx := operand(call.Args, n, i)
		c.convert(root, stack, param(sig, i, call.Ellipsis.IsValid()), x, idx)
	}
}

// param returns the type of the parameter that receives argument i: the
// element type of a variadic parameter, unless the call spreads a slice.
func param(sig *types.Signature, i int, spread bool) types.Type {
	params := sig.Params()
	last := params.Len() - 1
	if !sig.Variadic() || i < last {
		if i > last {
			return nil
		}
		return params.At(i).Type()
	}
	t := params.At(last).Type()
	if slice, ok := t.Underlying().(*types.Slice); ok && !spread {
		return slice.Elem()
	}
	return t
}

// convert reports x, or its idx-th value, when dst is error and the value has
// a nillable concrete error type, may be nil, and is not guarded by x != nil.
func (c *checker) convert(root ast.Node, stack []ast.Node, dst types.Type, x ast.Expr, idx int) {
	info := c.pass.TypesInfo
	if x == nil || dst == nil || !typeident.IsError(dst) {
		return
	}
	t := info.TypeOf(x)
	if tuple, ok := t.(*types.Tuple); ok {
		t = tuple.At(idx).Type()
	}
	if t == nil || !nillableError(t) || c.nonNil(root, x, idx, nil) || guarded(info, stack, x) {
		return
	}
	name := types.TypeString(t, types.RelativeTo(c.pass.Pkg))
	c.pass.Reportf(x.Pos(), "%s has concrete type %s and may be nil; a nil %s stored in an error is a non-nil error, so err != nil is true; return a literal nil on the no-error path (Google style: returning errors)", exprident.Print(x), name, name)
}

// nillableError reports whether t is a concrete error type with a nil value:
// a pointer, map, slice, channel or function type implementing error.
func nillableError(t types.Type) bool {
	return typeident.Nillable(t) && typeident.ImplementsError(t)
}

// guarded reports whether x is an identifier inside the body of an if
// statement in stack whose condition is x != nil, alone or as an operand of
// &&, with no assignment to x in that body before x.
func guarded(info *types.Info, stack []ast.Node, x ast.Expr) bool {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return false
	}
	v := info.Uses[id]
	if v == nil {
		return false
	}
	for i := range len(stack) - 1 {
		s, ok := stack[i].(*ast.IfStmt)
		if ok && stack[i+1] == ast.Node(s.Body) && checksNonNil(info, s.Cond, v) && !assignedBefore(info, s.Body, v, x.Pos()) {
			return true
		}
	}
	return false
}

// checksNonNil reports whether cond is v != nil (or nil != v), alone or as an
// operand of &&.
func checksNonNil(info *types.Info, cond ast.Expr, v types.Object) bool {
	b, ok := ast.Unparen(cond).(*ast.BinaryExpr)
	if !ok {
		return false
	}
	if b.Op == token.LAND {
		return checksNonNil(info, b.X, v) || checksNonNil(info, b.Y, v)
	}
	isNil := func(e ast.Expr) bool { return objident.Predeclared(info, ast.Unparen(e), "nil") }
	return b.Op == token.NEQ && (stmtident.IsVar(info, b.X, v) && isNil(b.Y) || isNil(b.X) && stmtident.IsVar(info, b.Y, v))
}

// assignedBefore reports whether body assigns v in a statement that starts
// before pos.
func assignedBefore(info *types.Info, body *ast.BlockStmt, v types.Object, pos token.Pos) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if ok && as.Pos() < pos && slices.ContainsFunc(as.Lhs, func(lhs ast.Expr) bool { return stmtident.IsVar(info, lhs, v) }) {
			found = true
		}
		return !found
	})
	return found
}
```

In `internal/exprident/doc.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
// operand a message indexes.
```

with

```go
// operand a message indexes, or any expression a message quotes.
```

In `internal/exprident/exprident.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
	"go/types"

	"github.com/jacaudi/tricorder/internal/objident"
)
```

with

```go
	"go/types"
	"unicode/utf8"

	"github.com/jacaudi/tricorder/internal/objident"
)

// maxPrint is the longest source text, in characters, Print returns; a longer
// expression prints as an ellipsis.
const maxPrint = 40

// Print returns e's source text for a message, or "…" when that text is
// longer than 40 characters.
func Print(e ast.Expr) string {
	src := types.ExprString(e)
	if utf8.RuneCountInString(src) > maxPrint {
		return "…"
	}
	return src
}
```

In `internal/typeident/doc.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
// predeclared error type, and the Secret type's name.
```

with

```go
// predeclared error type and the types that implement it, types with a nil
// value, and the Secret type's name.
```

In `internal/typeident/typeident.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
	return types.Identical(t, types.Universe.Lookup("error").Type())
}
```

with

```go
	return types.Identical(t, types.Universe.Lookup("error").Type())
}

// ImplementsError reports whether t or *t implements the predeclared error
// interface.
func ImplementsError(t types.Type) bool {
	errType, ok := types.Universe.Lookup("error").Type().Underlying().(*types.Interface)
	if !ok {
		return false
	}
	return types.Implements(t, errType) || types.Implements(types.NewPointer(t), errType)
}

// Nillable reports whether t's underlying type is a pointer, map, slice,
// channel or function: a concrete type with a nil value. Interfaces and type
// parameters are not.
func Nillable(t types.Type) bool {
	if _, ok := types.Unalias(t).(*types.TypeParam); ok {
		return false
	}
	switch t.Underlying().(type) {
	case *types.Pointer, *types.Map, *types.Slice, *types.Chan, *types.Signature:
		return true
	}
	return false
}
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/tlsfloor"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/tlsfloor"
	"github.com/jacaudi/tricorder/analyzers/typednilerr"
```

Replacement 2 of 2. Replace

```go
		tlsfloor.Analyzer,
```

with

```go
		tlsfloor.Analyzer,
		typednilerr.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy go test -count=1 ./internal/typeident ./internal/exprident ./analyzers/typednilerr ./analyzers/cmpor
```

Expected:

```
ok  	github.com/jacaudi/tricorder/internal/typeident
ok  	github.com/jacaudi/tricorder/internal/exprident
ok  	github.com/jacaudi/tricorder/analyzers/typednilerr
ok  	github.com/jacaudi/tricorder/analyzers/cmpor
```

- [ ] **Step 5: Add the `current/` case, the golden line, the incidental suppression and the RULES.md rows.** `up089/up089.go:12` is design §10.2's predicted incidental line.

In `RULES.md`, make these 3 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 3. Replace

```markdown
| <a id="tr-tlsfloor"></a>TR-tlsfloor | `tls.Config` `MinVersion` missing or below TLS 1.3 | go-standards §15.1; D22; design §6.5 | tricorder `tlsfloor` | ENFORCED | P1 |
```

with

```markdown
| <a id="tr-tlsfloor"></a>TR-tlsfloor | `tls.Config` `MinVersion` missing or below TLS 1.3 | go-standards §15.1; D22; design §6.5 | tricorder `tlsfloor` | ENFORCED | P1 |
| <a id="tr-typednilerr"></a>TR-typednilerr | Concrete error value that may be nil (a pointer, map, slice, channel or function type implementing `error`) returned, assigned or passed as `error`; exported function, or exported method of an exported type, whose last result is a concrete error type (no auto-fix). Not reported: a value that is `&T{…}`, `new(T)`, a call of a function that never returns nil for that result (an object fact, so it crosses packages), or a local, or an unexported package-level variable, whose every assignment in the function (for a package-level variable, in the package) is one of those and whose address is not taken (`var p *T` assigns nil); an identifier inside `if x != nil { … }` not reassigned there before the use; a value assigned to `_`, as in `var _ error = (*T)(nil)` | GD#returning-errors; samber/cc-skills-golang `safety SKILL.md:12; common-go-bugs.md:67`; D153, D154, D169; Phase 5 design §6.1 | tricorder `typednilerr` | ENFORCED | P5 |
```

Replacement 2 of 3. Replace

```markdown
| SR-5 | Never return a typed-nil pointer as `error` | samber/cc-skills-golang `safety SKILL.md:12; common-go-bugs.md:67` | — (`typednilerr` planned) | GAP | P5 (`typednilerr`) |
```

with

```markdown
| SR-5 | Never return a typed-nil pointer as `error` | samber/cc-skills-golang `safety SKILL.md:12; common-go-bugs.md:67` | tricorder `typednilerr` | ENFORCED | P5 |
```

Replacement 3 of 3. Replace

```markdown
| UP-38 | Exported funcs return the `error` interface, not a concrete error type | GD#returning-errors | — (exported func returns a concrete error type; with `typednilerr`) | GAP | P5 |
```

with

```markdown
| UP-38 | Exported funcs return the `error` interface, not a concrete error type | GD#returning-errors | tricorder `typednilerr` (exported funcs whose last result is a concrete error type) | ENFORCED | P5 |
```

Replace the whole of `e2e/testdata/current/expected.txt` with:

```
appendclone: appendclone.go:5
assertreuse: assertreuse_test.go:12
benchloop: gated_test.go:12
benchloop: gated_test.go:6
buildererr: buildererr.go:13
chandir: chan.go:3
clearloop: clearloop.go:5
cmpor: cmpor.go:5
cobractx: cobractx.go:15
cobrahelp: cobra.go:6
cobrahelp: cobrahelp.go:8
cobraout: cobraout.go:15
cobraout: cobraout.go:22
cobrarune: cobra.go:8
cobravar: cobravar.go:5
ctxname: ctx.go:5
ctxname: ctx.go:9
deletefunc: deletefunc.go:5
enumstringer: enum.go:4
enumtext: enum.go:4
enumtext: enumtext.go:4
fatalloop: fatalloop_test.go:8
flagname: flagname.go:7
httptimeout: net.go:9
integtag: x_integration_test.go:1
libpanic: libpanic.go:5
minmaxloop: minmaxloop.go:5
newval: gated.go:20
newval: gated.go:7
nogoinctor: ctor.go:8
oncefunc: oncefunc.go:12
optionstyle: optionstyle.go:9
persistflag: persistflag.go:7
reverseloop: reverseloop.go:5
secretfield: secretfield.go:6
sliceindex: sliceindex.go:5
sortedkeys: sortedkeys.go:8
sprintfbytes: gated.go:11
sprintfbytes: gated.go:15
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
testifymix: testifymix_test.go:12
testpanic: testpanic_test.go:7
testrelpath: testrelpath_test.go:9
tlsfloor: net.go:10
typednilerr: typednilerr.go:16
versionvars: cmd/tool/main.go:3
```

Create `e2e/testdata/current/typednilerr.go`:

```go
package fixture

type notFound struct{}

func (*notFound) Error() string { return "not found" }

func find(key string) *notFound {
	if key == "" {
		return &notFound{}
	}
	return nil
}

// Lookup returns find's result as an error; typednilerr wants a literal nil.
func Lookup(key string) error {
	return find(key)
}
```

In `e2e/testdata/upstream/up089/up089.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
func Err() *time.ParseError {
```

with

```go
func Err() *time.ParseError { //nolint:tricorder // typednilerr: incidental, not UP-38 evidence
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -221,0 +222 @@ tricorder/testpanic up048/up048_test.go:12
+tricorder/typednilerr up038/up038.go:17
```

then `224 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy mkdir -p /tmp/go-tricorder-phase5a
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5a/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy bash /tmp/go-tricorder-phase5a/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a /tmp/go-tricorder-phase5a/churn-out typednilerr
```

Expected: `stormglass … typednilerr=0`, `fleet-cli … typednilerr=0`, `diyddns … typednilerr=0`. Design §4.2: 0/0/0, with Plan-level ruling 3 (the six provably non-nil diyddns sentinels are not reported).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy git add RULES.md analyzers/cmpor/cmpor.go analyzers/typednilerr/doc.go analyzers/typednilerr/testdata analyzers/typednilerr/typednilerr.go analyzers/typednilerr/typednilerr_test.go e2e/testdata/current/expected.txt e2e/testdata/current/typednilerr.go e2e/testdata/upstream/expected.txt e2e/testdata/upstream/up089/up089.go internal/exprident/doc.go internal/exprident/exprident.go internal/exprident/exprident_test.go internal/exprident/testdata internal/typeident/doc.go internal/typeident/typeident.go internal/typeident/typeident_test.go tricorder.go
rtk proxy git commit -m "feat(typednilerr): report a possibly-nil concrete error stored in an error" -m "Phase 5 design §6.1 (SR-5, UP-38): a value of a nillable concrete type implementing error that flows into an error (return, assignment, var, argument) is reported unless it is provably non-nil, through a nonNil object fact computed to a fixed point over every file and exported across packages; exported functions whose last result is a concrete error type are reported too. Plan-level rulings 3 and 12: unexported package-level sentinels assigned only non-nil values are provably non-nil, and a non-nillable last result gets the message without the nil rationale." -m "Shared helpers (D170): typeident.ImplementsError and Nillable, and exprident.Print, which cmpor now calls instead of its own 40-rune shortening (behaviour and messages unchanged). RULES.md: TR-typednilerr, SR-5 and UP-38 ENFORCED. The upstream golden gains typednilerr up038/up038.go:17 (224 lines); up089/up089.go:12 carries the predicted incidental suppression (design §10.2). Churn: stormglass 0, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(typednilerr): report a possibly-nil concrete error stored in an error`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 3: `logandreturn` (design §6.2; UP-44, SR-15's transitional cells)

**Files:**
- Create: `analyzers/logandreturn/doc.go`, `analyzers/logandreturn/logandreturn.go`, `analyzers/logandreturn/logandreturn_test.go`, `analyzers/logandreturn/testdata/a/a_test.go`, `analyzers/logandreturn/testdata/a/carries.go`, `analyzers/logandreturn/testdata/a/chain.go`, `analyzers/logandreturn/testdata/a/go.mod`, `analyzers/logandreturn/testdata/a/ignored.go`, `analyzers/logandreturn/testdata/a/klog/go.mod`, `analyzers/logandreturn/testdata/a/klog/klog.go`, `analyzers/logandreturn/testdata/a/zap/go.mod`, `analyzers/logandreturn/testdata/a/zap/zap.go`, `analyzers/logandreturn/testdata/a/zerolog/go.mod`, `analyzers/logandreturn/testdata/a/zerolog/log/log.go`, `analyzers/logandreturn/testdata/a/zerolog/zerolog.go`, `e2e/testdata/current/logandreturn.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `stmtident.Lists`, `stmtident.IsVar`, `typeident.ImplementsError`, `objident.PkgFunc`, `typeutil.Callee`, `scope.Files`.
- Produces: `logandreturn.Analyzer`.

- [ ] **Step 1: Write the failing tests.** Stub modules for zap, zerolog (with `zerolog/log`) and klog live inside `testdata/a/`, each through a `replace` (Plan-level ruling 22).

Create `analyzers/logandreturn/logandreturn_test.go`:

```go
package logandreturn_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/logandreturn"
)

func TestLogandreturn(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), logandreturn.Analyzer, "./...")
}
```

Create `analyzers/logandreturn/testdata/a/a_test.go`:

```go
package a

import (
	"log/slog"
	"testing"
)

// Test files are checked.
func helper(fn func() error) error {
	err := fn()
	slog.Error("setup", "err", err) // want `err is logged here and returned on line 12;`
	return err
}

// testing methods are not loggers.
func logged(t *testing.T, fn func() error) error {
	err := fn()
	t.Log(err)
	return err
}

func TestHelper(t *testing.T) {
	if err := logged(t, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	_ = helper(func() error { return nil })
}
```

Create `analyzers/logandreturn/testdata/a/carries.go`:

```go
package a

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
)

var errSentinel = errors.New("sentinel")

type opError struct {
	Op  string
	Err error
}

func (e *opError) Error() string { return e.Op + ": " + e.Err.Error() }

type codeError struct {
	code int
	err  error
}

func (e codeError) Error() string { return e.err.Error() }

// Each form of a return that carries the logged error.

func ident(fn func() error) error {
	if err := fn(); err != nil {
		slog.Error("step failed", "err", err) // want `^err is logged here and returned on line 32; handle an error once: return it with context and let the caller log it, or log it and stop returning it \(Uber: handle errors once\)$`
		return err
	}
	return nil
}

func errorf(ctx context.Context, logger *slog.Logger, fn func() error) error {
	if err := fn(); err != nil {
		logger.ErrorContext(ctx, "step failed", "error", err) // want `err is logged here and returned on line 40;`
		return fmt.Errorf("step: %w", err)
	}
	return nil
}

func join(fn func() error) error {
	if err := fn(); err != nil {
		log.Printf("step: %v", err) // want `err is logged here and returned on line 48;`
		return errors.Join(err, errSentinel)
	}
	return nil
}

func keyedLiteral(fn func() error) error {
	if err := fn(); err != nil {
		log.Println(err) // want `err is logged here and returned on line 56;`
		return &opError{Op: "read", Err: err}
	}
	return nil
}

func unkeyedLiteral(fn func() error) error {
	if err := fn(); err != nil {
		log.Print(err) // want `err is logged here and returned on line 64;`
		return codeError{1, err}
	}
	return nil
}

func secondResult(fn func() error) (int, error) {
	if err := fn(); err != nil {
		log.Print(err) // want `err is logged here and returned on line 72;`
		return 0, err
	}
	return 1, nil
}

// The return need not follow the log at once, and Error() mentions err.
func later(l *log.Logger, fn func() error, cleanup func()) error {
	err := fn()
	if err != nil {
		l.Printf("step: %s", err.Error()) // want `err is logged here and returned on line 83;`
		cleanup()
		return err
	}
	return nil
}

// A concrete error type implements error too.
func concrete(op string) error {
	pe := &opError{Op: op, Err: errSentinel}
	slog.Warn("op failed", "err", pe) // want `pe is logged here and returned on line 92;`
	return pe
}

// A function literal's body is its own statement list.
func literal(fn func() error) func() error {
	return func() error {
		err := fn()
		slog.Debug("ran", "err", err) // want `err is logged here and returned on line 100;`
		return err
	}
}

// A case clause is a statement list.
func clause(kind int, fn func() error) error {
	err := fn()
	switch kind {
	case 1:
		log.Print(err) // want `err is logged here and returned on line 110;`
		return err
	}
	return nil
}

// Of two logged errors, the one returned is named.
func second(first error, fn func() error) error {
	err := fn()
	slog.Error("both", "first", first, "err", err) // want `err is logged here and returned on line 119;`
	return err
}
```

Create `analyzers/logandreturn/testdata/a/chain.go`:

```go
package a

import (
	"github.com/rs/zerolog/log"
	"go.uber.org/zap"
	"k8s.io/klog/v2"
)

// The arguments of every call in a method chain count.
func zerologChain(fn func() error) error {
	if err := fn(); err != nil {
		log.Error().Err(err).Msg("step failed") // want `err is logged here and returned on line 13;`
		return err
	}
	return nil
}

func zapField(logger *zap.Logger, fn func() error) error {
	if err := fn(); err != nil {
		logger.Error("step failed", zap.Error(err)) // want `err is logged here and returned on line 21;`
		return err
	}
	return nil
}

func zapSugar(logger *zap.Logger, fn func() error) error {
	if err := fn(); err != nil {
		logger.Sugar().Errorw("step failed", "err", err) // want `err is logged here and returned on line 29;`
		return err
	}
	return nil
}

func klogS(fn func() error) error {
	if err := fn(); err != nil {
		klog.ErrorS(err, "step failed") // want `err is logged here and returned on line 37;`
		return err
	}
	return nil
}

// Calls that stop the program, or build a logger, are not logging calls.

func zerologFatal(fn func() error) error {
	if err := fn(); err != nil {
		log.Fatal().Err(err).Msg("step failed")
		return err
	}
	return nil
}

func zapFatal(logger *zap.Logger, fn func() error) error {
	if err := fn(); err != nil {
		logger.Fatal("step failed", zap.Error(err))
		return err
	}
	return nil
}

func zapWith(logger *zap.Logger, fn func() error) error {
	if err := fn(); err != nil {
		logger.With(zap.Error(err))
		return err
	}
	return nil
}

func klogExit(fn func() error) error {
	if err := fn(); err != nil {
		klog.Exit(err)
		return err
	}
	return nil
}
```

Create `analyzers/logandreturn/testdata/a/go.mod`:

```
module a

go 1.27

require (
	github.com/rs/zerolog v0.0.0
	go.uber.org/zap v0.0.0
	k8s.io/klog/v2 v2.0.0
)

replace (
	github.com/rs/zerolog => ./zerolog
	go.uber.org/zap => ./zap
	k8s.io/klog/v2 => ./klog
)
```

Create `analyzers/logandreturn/testdata/a/ignored.go`:

```go
package a

import (
	"errors"
	"fmt"
	"log"
	"log/slog"
	"os"
)

// Returns that do not carry the logged error.

func checked(fn func() error) bool {
	err := fn()
	log.Print(err)
	return err != nil
}

func matched(fn func() error) bool {
	err := fn()
	log.Print(err)
	return errors.Is(err, errSentinel)
}

func wrapped(fn func() error, wrap func(error) error) error {
	err := fn()
	log.Print(err)
	return wrap(err) // only a direct operand of fmt.Errorf or errors.Join carries
}

func text(fn func() error) error {
	err := fn()
	log.Print(err)
	return fmt.Errorf("step: %s", err.Error())
}

func other(fn func() error) error {
	err := fn()
	log.Print(err)
	return errSentinel
}

// The error is assigned between the log and the return.

func reassigned(fn, retry func() error) error {
	err := fn()
	log.Print(err)
	err = retry()
	return err
}

func redeclared(fn func() error, count func() (int, error)) (int, error) {
	err := fn()
	log.Print(err)
	n, err := count()
	return n, err
}

func nestedAssign(fn func() error, ok bool) error {
	err := fn()
	log.Print(err)
	if ok {
		err = nil
	}
	return err
}

// The log and the return are in different statement lists.
func lists(fn func() error) error {
	err := fn()
	if err != nil {
		log.Print(err)
	}
	return err
}

// Calls that stop the program, or configure or build a logger, are not
// logging calls.

func fatal(fn func() error) error {
	err := fn()
	log.Fatal(err)
	return err
}

func panics(fn func() error) error {
	err := fn()
	log.Panicf("step: %v", err)
	return err
}

func prefix(fn func() error) error {
	err := fn()
	log.SetPrefix(err.Error())
	return err
}

func newLogger(fn func() error) error {
	err := fn()
	log.New(os.Stderr, err.Error(), 0)
	return err
}

func with(fn func() error) error {
	err := fn()
	slog.With("err", err)
	return err
}

// Only calls declared in a logging package count, resolved by object.

type logger interface{ Error(msg string, args ...any) }

func localLogger(l logger, fn func() error) error {
	err := fn()
	l.Error("step failed", "err", err)
	return err
}

func printed(fn func() error) error {
	err := fn()
	fmt.Println(err)
	return err
}

// What is logged is not the error returned.

func notLogged(fn func() error) error {
	err := fn()
	slog.Info("step done", "attempt", 1)
	return err
}

type step struct{ err error }

// Only an identifier carries the error; s.err is a field selection.
func (s *step) field() error {
	log.Print(s.err)
	return s.err
}
```

Create `analyzers/logandreturn/testdata/a/klog/go.mod`:

```
module k8s.io/klog/v2

go 1.27
```

Create `analyzers/logandreturn/testdata/a/klog/klog.go`:

```go
// Package klog is a minimal offline stub of k8s.io/klog/v2 for tests.
package klog

// ErrorS mirrors klog.ErrorS.
func ErrorS(err error, msg string, keysAndValues ...any) {}

// Exit mirrors klog.Exit.
func Exit(args ...any) {}
```

Create `analyzers/logandreturn/testdata/a/zap/go.mod`:

```
module go.uber.org/zap

go 1.27
```

Create `analyzers/logandreturn/testdata/a/zap/zap.go`:

```go
// Package zap is a minimal offline stub of go.uber.org/zap for tests.
package zap

// Field mirrors zap.Field.
type Field struct{}

// Error mirrors zap.Error.
func Error(err error) Field { return Field{} }

// Logger mirrors zap.Logger.
type Logger struct{}

// Error mirrors zap.Logger.Error.
func (l *Logger) Error(msg string, fields ...Field) {}

// Fatal mirrors zap.Logger.Fatal.
func (l *Logger) Fatal(msg string, fields ...Field) {}

// With mirrors zap.Logger.With.
func (l *Logger) With(fields ...Field) *Logger { return l }

// Sugar mirrors zap.Logger.Sugar.
func (l *Logger) Sugar() *SugaredLogger { return &SugaredLogger{} }

// SugaredLogger mirrors zap.SugaredLogger.
type SugaredLogger struct{}

// Errorw mirrors zap.SugaredLogger.Errorw.
func (s *SugaredLogger) Errorw(msg string, keysAndValues ...any) {}
```

Create `analyzers/logandreturn/testdata/a/zerolog/go.mod`:

```
module github.com/rs/zerolog

go 1.27
```

Create `analyzers/logandreturn/testdata/a/zerolog/log/log.go`:

```go
// Package log is a minimal offline stub of github.com/rs/zerolog/log for tests.
package log

import "github.com/rs/zerolog"

// Error mirrors log.Error.
func Error() *zerolog.Event { return &zerolog.Event{} }

// Fatal mirrors log.Fatal.
func Fatal() *zerolog.Event { return &zerolog.Event{} }
```

Create `analyzers/logandreturn/testdata/a/zerolog/zerolog.go`:

```go
// Package zerolog is a minimal offline stub of github.com/rs/zerolog for tests.
package zerolog

// Event mirrors zerolog.Event.
type Event struct{}

// Err mirrors zerolog.Event.Err.
func (e *Event) Err(err error) *Event { return e }

// Msg mirrors zerolog.Event.Msg.
func (e *Event) Msg(msg string) {}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy go test -count=1 ./analyzers/logandreturn
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/analyzers/logandreturn [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/logandreturn: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a/analyzers/logandreturn
```

- [ ] **Step 3: Implement.** The analyzer, with its private logger set (D170), and the `All()` line.

Create `analyzers/logandreturn/doc.go`:

```go
// Package logandreturn reports an error that a logging call logs and a later
// return in the same statement list also returns, so every caller up the
// stack logs it again (Uber: handle errors once; Phase 5 design §6.2).
//
// A logging call is a call of a function or method declared in log,
// log/slog, zap, logr, logrus, zerolog or klog, other than those that stop
// the program or build a logger (Fatal*, Panic*, Exit*, New*, Set*, With*,
// Default*). testing's t.Log is not a logger.
package logandreturn
```

Create `analyzers/logandreturn/logandreturn.go`:

```go
package logandreturn

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports an error that is logged and then returned.
var Analyzer = &analysis.Analyzer{
	Name: "logandreturn",
	Doc:  "reports an error that is logged and then returned in the same statement list; handle an error once (Uber: handle errors once)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-logandreturn",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		stmtident.Lists(f, func(list []ast.Stmt) {
			for i, stmt := range list {
				if call := loggingCall(pass.TypesInfo, stmt); call != nil {
					check(pass, call, list[i+1:])
				}
			}
		})
	}
	return nil, nil
}

// check reports call when a return among rest, the statements after it in
// its list, carries an error variable the call logs, and no statement before
// that return assigns the variable.
func check(pass *analysis.Pass, call *ast.CallExpr, rest []ast.Stmt) {
	info := pass.TypesInfo
	logged := loggedErrors(info, chain(call))
	for _, stmt := range rest {
		if len(logged) == 0 {
			return
		}
		if ret, ok := stmt.(*ast.ReturnStmt); ok {
			for _, e := range logged {
				if slices.ContainsFunc(ret.Results, func(r ast.Expr) bool { return carries(info, r, e) }) {
					pass.Reportf(call.Pos(), "%s is logged here and returned on line %d; handle an error once: return it with context and let the caller log it, or log it and stop returning it (Uber: handle errors once)", e.Name(), pass.Fset.Position(ret.Pos()).Line)
					return
				}
			}
		}
		logged = slices.DeleteFunc(logged, func(e *types.Var) bool { return assigns(info, stmt, e) })
	}
}

// loggingCall returns the call stmt makes when stmt is an expression
// statement whose call is a logging call: its function or method is declared
// in a logging package and is not named New*, Set*, With* or Default*, and no
// call in its receiver chain is a logging package's Fatal*, Panic* or Exit*,
// as zerolog's log.Fatal().Msg("…") is.
func loggingCall(info *types.Info, stmt ast.Stmt) *ast.CallExpr {
	es, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return nil
	}
	call, ok := ast.Unparen(es.X).(*ast.CallExpr)
	if !ok {
		return nil
	}
	fn := loggerFunc(info, call)
	if fn == nil || hasPrefix(fn.Name(), "New", "Set", "With", "Default") {
		return nil
	}
	for _, c := range chain(call) {
		if fn := loggerFunc(info, c); fn != nil && hasPrefix(fn.Name(), "Fatal", "Panic", "Exit") {
			return nil
		}
	}
	return call
}

// loggerFunc returns the function or method call invokes, resolved by
// object, when it is declared in a logging package (design §6.2; the set is
// private to this rule, D170).
func loggerFunc(info *types.Info, call *ast.CallExpr) *types.Func {
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok || fn.Pkg() == nil {
		return nil
	}
	switch fn.Pkg().Path() {
	case "log", "log/slog", "go.uber.org/zap", "github.com/go-logr/logr", "github.com/sirupsen/logrus",
		"github.com/rs/zerolog", "github.com/rs/zerolog/log", "k8s.io/klog/v2":
		return fn
	}
	return nil
}

func hasPrefix(name string, prefixes ...string) bool {
	return slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(name, p) })
}

// chain returns call and the calls of its receiver chain, outermost first:
// log.Error().Err(err).Msg("…") gives Msg, Err and Error.
func chain(call *ast.CallExpr) []*ast.CallExpr {
	calls := []*ast.CallExpr{call}
	for {
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok {
			return calls
		}
		inner, ok := ast.Unparen(sel.X).(*ast.CallExpr)
		if !ok {
			return calls
		}
		calls = append(calls, inner)
		call = inner
	}
}

// loggedErrors returns, in source order and each once, the variables whose
// type implements error that the arguments of calls mention. A field may be
// among them (a key in T{Err: err}), but no return carries a field: carries
// matches identifiers that denote variables.
func loggedErrors(info *types.Info, calls []*ast.CallExpr) []*types.Var {
	var vars []*types.Var
	for _, call := range slices.Backward(calls) {
		for _, arg := range call.Args {
			ast.Inspect(arg, func(n ast.Node) bool {
				id, ok := n.(*ast.Ident)
				if !ok {
					return true
				}
				v, ok := info.Uses[id].(*types.Var)
				if ok && typeident.ImplementsError(v.Type()) && !slices.Contains(vars, v) {
					vars = append(vars, v)
				}
				return true
			})
		}
	}
	return vars
}

// carries reports whether the returned expression r carries e: r is e, a
// fmt.Errorf or errors.Join call with e as an argument, or a composite
// literal, or & of one, with e as an element or field value. err != nil and
// errors.Is(err, X) do not carry err.
func carries(info *types.Info, r ast.Expr, e *types.Var) bool {
	is := func(x ast.Expr) bool { return stmtident.IsVar(info, x, e) }
	switch r := ast.Unparen(r).(type) {
	case *ast.Ident:
		return is(r)
	case *ast.CallExpr:
		if objident.PkgFunc(info, r, "fmt") == "Errorf" || objident.PkgFunc(info, r, "errors") == "Join" {
			return slices.ContainsFunc(r.Args, is)
		}
	case *ast.CompositeLit:
		return slices.ContainsFunc(r.Elts, func(elt ast.Expr) bool {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				elt = kv.Value
			}
			return is(elt)
		})
	case *ast.UnaryExpr:
		if lit, ok := ast.Unparen(r.X).(*ast.CompositeLit); ok && r.Op == token.AND {
			return carries(info, lit, e)
		}
	}
	return false
}

// assigns reports whether an assignment anywhere in stmt assigns v.
func assigns(info *types.Info, stmt ast.Stmt, v *types.Var) bool {
	found := false
	ast.Inspect(stmt, func(n ast.Node) bool {
		if as, ok := n.(*ast.AssignStmt); ok {
			found = slices.ContainsFunc(as.Lhs, func(lhs ast.Expr) bool { return stmtident.IsVar(info, lhs, v) })
		}
		return !found
	})
	return found
}
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/libpanic"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/libpanic"
	"github.com/jacaudi/tricorder/analyzers/logandreturn"
```

Replacement 2 of 2. Replace

```go
		libpanic.Analyzer,
```

with

```go
		libpanic.Analyzer,
		logandreturn.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy go test -count=1 ./analyzers/logandreturn
```

Expected:

```
ok  	github.com/jacaudi/tricorder/analyzers/logandreturn
```

- [ ] **Step 5: Add the `current/` case, the golden line and the RULES.md rows.** SR-15 gets design §10.4's transitional cells; Task 6 writes its final row.

In `RULES.md`, make these 3 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 3. Replace

```markdown
| <a id="tr-libpanic"></a>TR-libpanic | `panic` in library code outside `Must*`, `init` and recovering functions | go-standards §4.5; D36, D79, D85, D87; Phase 3 design §5.6 | tricorder `libpanic` | ENFORCED | P3 |
```

with

```markdown
| <a id="tr-libpanic"></a>TR-libpanic | `panic` in library code outside `Must*`, `init` and recovering functions | go-standards §4.5; D36, D79, D85, D87; Phase 3 design §5.6 | tricorder `libpanic` | ENFORCED | P3 |
| <a id="tr-logandreturn"></a>TR-logandreturn | Error passed to a logging call (`log`, `log/slog`, zap, logr, logrus, zerolog, klog; not `Fatal*`, `Panic*`, `Exit*`, `New*`, `Set*`, `With*`, `Default*`; `t.Log` is not a logger) and returned by a later `return` in the same statement list, as itself, a `fmt.Errorf` / `errors.Join` argument or a composite-literal value, with no assignment between | U#handle-errors-once, GB#logging-errors; samber/cc-skills-golang `error-handling ref :14`; D170; Phase 5 design §6.2 | tricorder `logandreturn` | ENFORCED | P5 |
```

Replacement 2 of 3. Replace

```markdown
| SR-15 | Add to roadmap P5: `logandreturn` (upstream-rules.md:79; not in the P5 list today), `regexpinfunc` (SA6000 only covers loops; gochecknoglobals exempts regexp globals, verified). Extend spec §6.8 `nogoinctor` to builder `Build()` (samber-hot `.WithJanitor().Build()`; §5.2 "Build() only finalizes"). | samber/cc-skills-golang `error-handling ref :14; common-go-bugs.md:802; samber-hot SKILL.md:71` | — (`logandreturn`, `regexpinfunc` planned; `nogoinctor` covers `Build()`) | GAP | P5 |
```

with

```markdown
| SR-15 | Add to roadmap P5: `logandreturn` (upstream-rules.md:79; not in the P5 list today), `regexpinfunc` (SA6000 only covers loops; gochecknoglobals exempts regexp globals, verified). Extend spec §6.8 `nogoinctor` to builder `Build()` (samber-hot `.WithJanitor().Build()`; §5.2 "Build() only finalizes"). | samber/cc-skills-golang `error-handling ref :14; common-go-bugs.md:802; samber-hot SKILL.md:71` | tricorder `logandreturn`, `nogoinctor` (`Build()`, since Phase 1) — missing: constant `regexp` patterns compiled in function bodies (Phase 5 slice 5a task 6) | PARTIAL | P5 |
```

Replacement 3 of 3. Replace

```markdown
| UP-44 | Handle an error once: don't log and also return it | U#handle-errors-once, GB#logging-errors | — (log and return: `logandreturn`) | GAP | P5 |
```

with

```markdown
| UP-44 | Handle an error once: don't log and also return it | U#handle-errors-once, GB#logging-errors | tricorder `logandreturn` (a log and a return of the same error in one statement list) | ENFORCED | P5 |
```

Replace the whole of `e2e/testdata/current/expected.txt` with:

```
appendclone: appendclone.go:5
assertreuse: assertreuse_test.go:12
benchloop: gated_test.go:12
benchloop: gated_test.go:6
buildererr: buildererr.go:13
chandir: chan.go:3
clearloop: clearloop.go:5
cmpor: cmpor.go:5
cobractx: cobractx.go:15
cobrahelp: cobra.go:6
cobrahelp: cobrahelp.go:8
cobraout: cobraout.go:15
cobraout: cobraout.go:22
cobrarune: cobra.go:8
cobravar: cobravar.go:5
ctxname: ctx.go:5
ctxname: ctx.go:9
deletefunc: deletefunc.go:5
enumstringer: enum.go:4
enumtext: enum.go:4
enumtext: enumtext.go:4
fatalloop: fatalloop_test.go:8
flagname: flagname.go:7
httptimeout: net.go:9
integtag: x_integration_test.go:1
libpanic: libpanic.go:5
logandreturn: logandreturn.go:11
minmaxloop: minmaxloop.go:5
newval: gated.go:20
newval: gated.go:7
nogoinctor: ctor.go:8
oncefunc: oncefunc.go:12
optionstyle: optionstyle.go:9
persistflag: persistflag.go:7
reverseloop: reverseloop.go:5
secretfield: secretfield.go:6
sliceindex: sliceindex.go:5
sortedkeys: sortedkeys.go:8
sprintfbytes: gated.go:11
sprintfbytes: gated.go:15
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
testifymix: testifymix_test.go:12
testpanic: testpanic_test.go:7
testrelpath: testrelpath_test.go:9
tlsfloor: net.go:10
typednilerr: typednilerr.go:16
versionvars: cmd/tool/main.go:3
```

Create `e2e/testdata/current/logandreturn.go`:

```go
package fixture

import (
	"fmt"
	"log/slog"
)

// Load logs fn's error and also returns it; logandreturn wants one or the other.
func Load(logger *slog.Logger, fn func() error) error {
	if err := fn(); err != nil {
		logger.Debug("load", "err", err)
		return fmt.Errorf("load: %w", err)
	}
	return nil
}
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -218,0 +219 @@ tricorder/libpanic up047/up047.go:22
+tricorder/logandreturn up044/up044.go:13
```

then `225 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy mkdir -p /tmp/go-tricorder-phase5a
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5a/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy bash /tmp/go-tricorder-phase5a/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a /tmp/go-tricorder-phase5a/churn-out logandreturn
```

Expected: `stormglass … logandreturn=6`, `fleet-cli … logandreturn=0`, `diyddns … logandreturn=7`. Design §4.2 says 6/0/6; the seventh diyddns hit, `internal/email/apprise.go:124`, is a true positive (Plan-level ruling 20).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy git add RULES.md analyzers/logandreturn/doc.go analyzers/logandreturn/logandreturn.go analyzers/logandreturn/logandreturn_test.go analyzers/logandreturn/testdata e2e/testdata/current/expected.txt e2e/testdata/current/logandreturn.go e2e/testdata/upstream/expected.txt tricorder.go
rtk proxy git commit -m "feat(logandreturn): report an error logged and returned in one block" -m "Phase 5 design §6.2 (UP-44): a logging call (log/slog, log, zap, logr, logrus, zerolog, klog; resolved by object, Fatal*/Panic*/Exit* and constructors excluded) whose arguments mention an error that a later return in the same statement list carries, with no assignment to it in between, is reported at the logging call. A method chain's inner calls count as its arguments. testing methods are not loggers." -m "RULES.md: TR-logandreturn and UP-44 ENFORCED; SR-15 gets its transitional cells (design §10.4), completed by mustcall in task 6. The upstream golden gains logandreturn up044/up044.go:13 (225 lines). Churn: stormglass 6, fleet-cli 0, diyddns 7 (one true positive beyond the probe, a package-level sentinel)." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(logandreturn): report an error logged and returned in one block`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 4: `errunwrap` (design §6.3; EG-ER3)

**Files:**
- Create: `analyzers/errunwrap/doc.go`, `analyzers/errunwrap/errunwrap.go`, `analyzers/errunwrap/errunwrap_test.go`, `analyzers/errunwrap/testdata/a/a_test.go`, `analyzers/errunwrap/testdata/a/go.mod`, `analyzers/errunwrap/testdata/a/ignored.go`, `analyzers/errunwrap/testdata/a/reported.go`, `e2e/testdata/current/errunwrap.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `typeident.ImplementsError`, `typeident.IsError`, `scope.Files`.
- Produces: `errunwrap.Analyzer`.

- [ ] **Step 1: Write the failing tests.** 

Create `analyzers/errunwrap/errunwrap_test.go`:

```go
package errunwrap_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/errunwrap"
)

func TestErrunwrap(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), errunwrap.Analyzer, "./...")
}
```

Create `analyzers/errunwrap/testdata/a/a_test.go`:

```go
package a

import "testing"

// Test files are checked.
type fakeErr struct{ cause error } // want `error type fakeErr holds a cause in field cause but`

func (f fakeErr) Error() string { return "fake" }

func TestFake(t *testing.T) {
	if (fakeErr{}).Error() != "fake" {
		t.Fatal("fake")
	}
}
```

Create `analyzers/errunwrap/testdata/a/go.mod`:

```
module a

go 1.27
```

Create `analyzers/errunwrap/testdata/a/ignored.go`:

```go
package a

import "os"

// Unwrap() error on T.
type withUnwrap struct{ err error }

func (w withUnwrap) Error() string { return "with" }
func (w withUnwrap) Unwrap() error { return w.err }

// Unwrap on *T, Error on T.
type ptrUnwrap struct{ err error }

func (p ptrUnwrap) Error() string  { return "ptr" }
func (p *ptrUnwrap) Unwrap() error { return p.err }

// Unwrap() []error.
type joined struct{ errs []error }

func (j joined) Error() string   { return "joined" }
func (j joined) Unwrap() []error { return j.errs }

// An Unwrap promoted from an embedded field is in the method set.
type pathWrapper struct {
	*os.PathError
	extra string
}

func (p pathWrapper) Error() string { return p.extra }

// A field of the type itself is a link, not a cause.
type chainErr struct {
	msg  string
	next *chainErr
}

func (c *chainErr) Error() string { return c.msg }

type listErr[T any] struct {
	val  T
	next *listErr[T]
}

func (l *listErr[T]) Error() string { return "list" }

// Non-struct error types.
type codeErr int

func (c codeErr) Error() string { return "code" }

type errList []error

func (l errList) Error() string { return "list" }

// No declared Error method: an embedded error's is promoted, and a method
// with another signature is not Error() string.
type embedOnly struct{ error }

type notErr struct{ err error }

func (n notErr) Error() int { return 0 }

// No cause field.
type plain struct{ msg string }

func (p plain) Error() string { return p.msg }

// An alias declares no new type.
type aliasErr = ValueErr

// An interface is not a struct.
type causer interface {
	error
	Cause() error
}
```

Create `analyzers/errunwrap/testdata/a/reported.go`:

```go
package a

import (
	"fmt"
	"os"
)

// A named cause field, with a value Error receiver.
type ValueErr struct { // want `^error type ValueErr holds a cause in field Err but has no Unwrap method; add Unwrap\(\) error \(or \[\]error\) so errors.Is and errors.As reach it \(Effective Go: errors\)$`
	Op  string
	Err error
}

func (e ValueErr) Error() string { return e.Op + ": " + e.Err.Error() }

// An embedded cause, with a pointer Error receiver.
type ptrErr struct { // want `error type ptrErr holds a cause in field error but`
	error
	code int
}

func (e *ptrErr) Error() string { return fmt.Sprint(e.code) }

type multiErr struct{ errs []error } // want `error type multiErr holds a cause in field errs but`

func (m multiErr) Error() string { return fmt.Sprint(len(m.errs)) }

// A field of a concrete type that implements error.
type pathErr struct{ path *os.PathError } // want `error type pathErr holds a cause in field path but`

func (p *pathErr) Error() string { return p.path.Op }

// Of two cause fields, the first is named.
type twoCauses struct{ first, second error } // want `error type twoCauses holds a cause in field first but`

func (t twoCauses) Error() string { return "two" }

// An Unwrap method that errors.Unwrap does not call.
type badUnwrap struct{ err error } // want `error type badUnwrap holds a cause in field err but`

func (b badUnwrap) Error() string         { return "bad" }
func (b badUnwrap) Unwrap() *os.PathError { return nil }

type genericErr[T any] struct { // want `error type genericErr holds a cause in field err but`
	val T
	err error
}

func (g genericErr[T]) Error() string { return fmt.Sprint(g.val) }
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy go test -count=1 ./analyzers/errunwrap
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/analyzers/errunwrap [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/errunwrap: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a/analyzers/errunwrap
```

- [ ] **Step 3: Implement.** The analyzer and the `All()` line.

Create `analyzers/errunwrap/doc.go`:

```go
// Package errunwrap reports a struct error type that holds a cause in an
// error field but has no Unwrap method, so errors.Is and errors.As cannot
// reach the cause (Effective Go: errors; Phase 5 design §6.3).
package errunwrap
```

Create `analyzers/errunwrap/errunwrap.go`:

```go
package errunwrap

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports a struct error type holding a cause without Unwrap.
var Analyzer = &analysis.Analyzer{
	Name: "errunwrap",
	Doc:  "reports a struct error type that holds a cause in an error field but has no Unwrap method (Effective Go: errors)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-errunwrap",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gd.Specs {
				if ts, ok := spec.(*ast.TypeSpec); ok {
					check(pass, ts)
				}
			}
		}
	}
	return nil, nil
}

// check reports the type ts declares when it declares Error() string on T or
// *T, holds a cause, and has no Unwrap. Only package-level types can have
// methods, so local type declarations are not visited.
func check(pass *analysis.Pass, ts *ast.TypeSpec) {
	named, ok := pass.TypesInfo.Defs[ts.Name].Type().(*types.Named) // an alias is a *types.Alias
	if !ok || !declaresError(named) || unwraps(pass.Pkg, named) {
		return
	}
	if field := cause(named); field != nil {
		pass.Reportf(ts.Name.Pos(), "error type %s holds a cause in field %s but has no Unwrap method; add Unwrap() error (or []error) so errors.Is and errors.As reach it (Effective Go: errors)", ts.Name.Name, field.Name())
	}
}

// declaresError reports whether T or *T declares a method Error() string; a
// promoted Error does not count.
func declaresError(named *types.Named) bool {
	for m := range named.Methods() {
		sig := m.Signature()
		if m.Name() == "Error" && sig.Params().Len() == 0 && sig.Results().Len() == 1 &&
			types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
			return true
		}
	}
	return false
}

// unwraps reports whether T or *T has a method, declared or promoted,
// Unwrap() error or Unwrap() []error: the two errors.Is and errors.As call.
func unwraps(pkg *types.Package, named *types.Named) bool {
	obj, _, _ := types.LookupFieldOrMethod(named, true, pkg, "Unwrap")
	fn, ok := obj.(*types.Func)
	if !ok {
		return false
	}
	sig := fn.Signature()
	if sig.Params().Len() != 0 || sig.Results().Len() != 1 {
		return false
	}
	res := sig.Results().At(0).Type()
	return typeident.IsError(res) || errorSlice(res)
}

// cause returns the first field of T's struct, named or embedded, of type
// error, []error or a type implementing error, skipping fields of type T or
// *T (a link in a chain of T, not a cause). It returns nil for a non-struct T.
func cause(named *types.Named) *types.Var {
	st, ok := named.Underlying().(*types.Struct)
	if !ok {
		return nil
	}
	for field := range st.Fields() {
		t := field.Type()
		if self(t, named) {
			continue
		}
		if typeident.ImplementsError(t) || errorSlice(t) {
			return field
		}
	}
	return nil
}

// self reports whether t is T or *T, in any instantiation when T is generic.
func self(t types.Type, named *types.Named) bool {
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		t = ptr.Elem()
	}
	n, ok := types.Unalias(t).(*types.Named)
	return ok && n.Origin() == named
}

// errorSlice reports whether t is []error.
func errorSlice(t types.Type) bool {
	s, ok := types.Unalias(t).(*types.Slice)
	return ok && typeident.IsError(s.Elem())
}
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/enumtext"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/enumtext"
	"github.com/jacaudi/tricorder/analyzers/errunwrap"
```

Replacement 2 of 2. Replace

```go
		enumtext.Analyzer,
```

with

```go
		enumtext.Analyzer,
		errunwrap.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy go test -count=1 ./analyzers/errunwrap
```

Expected:

```
ok  	github.com/jacaudi/tricorder/analyzers/errunwrap
```

- [ ] **Step 5: Add the `current/` case and the RULES.md rows.** 

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-enumtext"></a>TR-enumtext | Exported sequential iota enum outside `package main` without `MarshalText` / `UnmarshalText` | go-standards §4.2; D62, D78, D86; Phase 3 design §5.2 | tricorder `enumtext` | ENFORCED | P3 |
```

with

```markdown
| <a id="tr-enumtext"></a>TR-enumtext | Exported sequential iota enum outside `package main` without `MarshalText` / `UnmarshalText` | go-standards §4.2; D62, D78, D86; Phase 3 design §5.2 | tricorder `enumtext` | ENFORCED | P3 |
| <a id="tr-errunwrap"></a>TR-errunwrap | Struct error type (`Error() string` declared on `T` or `*T`) holding a cause in an `error`, `[]error` or error-implementing field, other than a `T` / `*T` link, without an `Unwrap() error` or `Unwrap() []error` method (declared or promoted) | Effective Go #errors; Phase 5 design §6.3 | tricorder `errunwrap` | ENFORCED | P5 |
```

Replacement 2 of 2. Replace

```markdown
| EG-ER3 | Expose wrapped Err (Unwrap) | Effective Go #errors | GAP #3 | GAP | P5 |
```

with

```markdown
| EG-ER3 | Expose wrapped Err (Unwrap) | Effective Go #errors | tricorder `errunwrap` | ENFORCED | P5 |
```

Create `e2e/testdata/current/errunwrap.go`:

```go
package fixture

// LoadError holds its cause but has no Unwrap; errunwrap wants one.
type LoadError struct {
	Path string
	Err  error
}

func (e *LoadError) Error() string { return e.Path + ": " + e.Err.Error() }
```

Replace the whole of `e2e/testdata/current/expected.txt` with:

```
appendclone: appendclone.go:5
assertreuse: assertreuse_test.go:12
benchloop: gated_test.go:12
benchloop: gated_test.go:6
buildererr: buildererr.go:13
chandir: chan.go:3
clearloop: clearloop.go:5
cmpor: cmpor.go:5
cobractx: cobractx.go:15
cobrahelp: cobra.go:6
cobrahelp: cobrahelp.go:8
cobraout: cobraout.go:15
cobraout: cobraout.go:22
cobrarune: cobra.go:8
cobravar: cobravar.go:5
ctxname: ctx.go:5
ctxname: ctx.go:9
deletefunc: deletefunc.go:5
enumstringer: enum.go:4
enumtext: enum.go:4
enumtext: enumtext.go:4
errunwrap: errunwrap.go:4
fatalloop: fatalloop_test.go:8
flagname: flagname.go:7
httptimeout: net.go:9
integtag: x_integration_test.go:1
libpanic: libpanic.go:5
logandreturn: logandreturn.go:11
minmaxloop: minmaxloop.go:5
newval: gated.go:20
newval: gated.go:7
nogoinctor: ctor.go:8
oncefunc: oncefunc.go:12
optionstyle: optionstyle.go:9
persistflag: persistflag.go:7
reverseloop: reverseloop.go:5
secretfield: secretfield.go:6
sliceindex: sliceindex.go:5
sortedkeys: sortedkeys.go:8
sprintfbytes: gated.go:11
sprintfbytes: gated.go:15
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
testifymix: testifymix_test.go:12
testpanic: testpanic_test.go:7
testrelpath: testrelpath_test.go:9
tlsfloor: net.go:10
typednilerr: typednilerr.go:16
versionvars: cmd/tool/main.go:3
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then no diff output, then `225 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy mkdir -p /tmp/go-tricorder-phase5a
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5a/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy bash /tmp/go-tricorder-phase5a/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a /tmp/go-tricorder-phase5a/churn-out errunwrap
```

Expected: `stormglass … errunwrap=0`, `fleet-cli … errunwrap=0`, `diyddns … errunwrap=1`. Design §4.2: 0/0/1, diyddns `internal/server/feed/hub.go:38` (`closeCause`).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy git add RULES.md analyzers/errunwrap/doc.go analyzers/errunwrap/errunwrap.go analyzers/errunwrap/errunwrap_test.go analyzers/errunwrap/testdata e2e/testdata/current/errunwrap.go e2e/testdata/current/expected.txt tricorder.go
rtk proxy git commit -m "feat(errunwrap): report an error type that holds a cause without Unwrap" -m "Phase 5 design §6.3 (EG-ER3): a named struct type declared in the package with a declared Error() string method on T or *T and a field of type error, []error or a type implementing error, but no Unwrap() error or Unwrap() []error (declared or promoted), is reported at the type name. Self-typed fields and non-struct error types are ignored." -m "RULES.md: TR-errunwrap and EG-ER3 ENFORCED. No upstream golden line (225 lines). Churn: stormglass 0, fleet-cli 0, diyddns 1 (closeCause)." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(errunwrap): report an error type that holds a cause without Unwrap`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 5: `errstrcmp` (design §6.4; UP-43), with D184's four suppressions

**Files:**
- Create: `analyzers/errstrcmp/doc.go`, `analyzers/errstrcmp/errstrcmp.go`, `analyzers/errstrcmp/errstrcmp_test.go`, `analyzers/errstrcmp/testdata/a/a.go`, `analyzers/errstrcmp/testdata/a/a_test.go`, `analyzers/errstrcmp/testdata/a/gen.go`, `analyzers/errstrcmp/testdata/a/go.mod`, `analyzers/errstrcmp/testdata/a/testify_test.go`, `e2e/testdata/current/errstrcmp.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `internal/testident/testdata/testify/assert/assert.go`, `internal/testident/testdata/testify/require/require.go`, `plugin/plugin_test.go`, `snippetenums_test.go`, `tricorder.go`, `tricorder_test.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `testident.AssertPath`/`RequirePath`, `typeident.ImplementsError`, `varident.SoleValue`, `objident.PkgFunc`, `typeutil`, `scope.Files`.
- Produces: `errstrcmp.Analyzer`; the testify stub's `EqualError` and `ErrorContains`.

- [ ] **Step 1: Write the failing tests.** The fixture's testify calls use the shared stub through `replace github.com/stretchr/testify => ../../../../internal/testident/testdata/testify` (design §5); the stub gains `EqualError` and `ErrorContains` (Plan-level ruling 25).

Create `analyzers/errstrcmp/errstrcmp_test.go`:

```go
package errstrcmp_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/errstrcmp"
)

func TestErrstrcmp(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), errstrcmp.Analyzer, "./...")
}
```

Create `analyzers/errstrcmp/testdata/a/a.go`:

```go
package a

import (
	"errors"
	"fmt"
	"strings"
)

var errNotFound = errors.New("not found")

// An Error() call as an operand of == or !=, on either side.
func isNotFound(err error) bool {
	return err.Error() == "not found" // want `^error compared by its text; compare with errors\.Is or errors\.As against a sentinel or error type, which survives rewording \(Google style: error structure\)\. If the text is the contract under test, suppress with a reason$`
}

func notTimeout(err error) bool {
	return "timeout" != err.Error() // want `^error compared by its text;`
}

// Both operands are Error() calls: each is reported.
func sameText(a, b error) bool {
	return a.Error() == b.Error() // want `^error compared by its text;` `^error compared by its text;`
}

// An Error() call as a switch tag.
func classify(err error) int {
	switch err.Error() { // want `^error compared by its text;`
	case "not found":
		return 404
	}
	return 500
}

// An Error() call as the first argument of each strings matcher.
func matchers(err error) []bool {
	return []bool{
		strings.Contains(err.Error(), "x"),     // want `^error compared by its text;`
		strings.ContainsAny(err.Error(), "xy"), // want `^error compared by its text;`
		strings.HasPrefix(err.Error(), "x"),    // want `^error compared by its text;`
		strings.HasSuffix(err.Error(), "x"),    // want `^error compared by its text;`
		strings.EqualFold(err.Error(), "x"),    // want `^error compared by its text;`
		strings.Index(err.Error(), "x") >= 0,   // want `^error compared by its text;`
		strings.Compare(err.Error(), "x") == 0, // want `^error compared by its text;`
	}
}

// Only the first argument is the error's text in the design's reading.
func secondArgument(err error) bool {
	return strings.Contains("x", err.Error())
}

// Through strings.ToLower, ToUpper and TrimSpace, singly or nested.
func folded(err error) []bool {
	return []bool{
		strings.ToLower(err.Error()) == "eof",                           // want `^error compared by its text;`
		strings.HasPrefix(strings.ToUpper(err.Error()), "EOF"),          // want `^error compared by its text;`
		strings.ToLower(strings.TrimSpace(err.Error())) == "unexpected", // want `^error compared by its text;`
	}
}

func trimmedSwitch(err error) bool {
	switch strings.TrimSpace(err.Error()) { // want `^error compared by its text;`
	case "eof":
		return true
	}
	return false
}

// Through one local variable declared with := and never reassigned; the
// report is at the Error() call.
func viaVar(err error) bool {
	msg := err.Error() // want `^error compared by its text;`
	return msg == "not found"
}

func viaFoldedVar(err error) bool {
	msg := strings.ToLower(err.Error()) // want `^error compared by its text;`
	return strings.Contains(msg, "timeout")
}

func varThenFold(err error) bool {
	msg := err.Error() // want `^error compared by its text;`
	return strings.ToLower(msg) == "eof"
}

// A variable used twice is reported once, at its Error() call.
func varTwice(err error) bool {
	msg := err.Error() // want `^error compared by its text;`
	return msg == "a" || msg == "b"
}

func ifInit(err error) bool {
	if msg := err.Error(); msg == "a" { // want `^error compared by its text;`
		return true
	}
	return false
}

// A reassigned variable no longer holds only the error's text.
func reassigned(err error) bool {
	msg := err.Error()
	msg = strings.TrimPrefix(msg, "rpc error: ")
	return msg == "not found"
}

// One variable, not a chain of them.
func twoVars(err error) bool {
	msg := err.Error()
	m := msg
	return m == "not found"
}

// One of several variables a := declares.
func pair(err error) bool {
	msg, code := err.Error(), 500 // want `^error compared by its text;`
	return code == 500 && msg == "x"
}

// A := that redeclares msg assigns it, so msg holds two values.
func redeclared(err error) bool {
	msg, ok := lookup()
	msg, n := err.Error(), 1
	return ok && n == 1 && msg == "x"
}

func lookup() (string, bool) { return "", true }

// A var declaration is not a := declaration.
func varDecl(err error) bool {
	var msg = err.Error()
	return msg == "not found"
}

// A variable whose address is taken may be written through the pointer.
func addressed(err error) bool {
	msg := err.Error()
	p := &msg
	*p = "x"
	return msg == "not found"
}

// A concrete type's own Error method.
type codeError struct{ code int }

func (e *codeError) Error() string { return fmt.Sprintf("code %d", e.code) }

func isCode(e *codeError) bool {
	return e.Error() == "code 1" // want `^error compared by its text;`
}

type valueError struct{}

func (valueError) Error() string { return "value" }

func isValue(v valueError) bool {
	return v.Error() == "value" // want `^error compared by its text;`
}

// An interface that embeds error.
type coded interface {
	error
	Code() int
}

func isCoded(c coded) bool {
	return c.Error() == "x" // want `^error compared by its text;`
}

// A package-level function literal is checked too, with its own variables.
var isEOF = func(err error) bool {
	msg := err.Error() // want `^error compared by its text;`
	return msg == "EOF"
}

// A method named Error that is not error's: the type does not implement error.
type counter struct{}

func (counter) Error() int { return 0 }

func noErrors(c counter) bool {
	return c.Error() == 0
}

// Inside a method named Error, String or Format, the text is being built.
type wrapped struct{ err error }

func (w wrapped) Error() string {
	if w.err.Error() == "" {
		return "wrapped"
	}
	return "wrapped: " + w.err.Error()
}

func (w wrapped) String() string {
	if strings.HasPrefix(w.err.Error(), "rpc") {
		return "rpc"
	}
	return "other"
}

func (w wrapped) Format(f fmt.State, verb rune) {
	switch w.err.Error() {
	case "":
		fmt.Fprint(f, "wrapped")
	default:
		fmt.Fprint(f, func() string { return strings.ToLower(w.err.Error()) }() == "x")
	}
}

// Other methods are checked.
func (w wrapped) Is(target error) bool {
	return w.err.Error() == target.Error() // want `^error compared by its text;` `^error compared by its text;`
}

// A function, not a method, named String is checked.
func String(err error) bool {
	return err.Error() == "x" // want `^error compared by its text;`
}

// Building text from an error is not comparing it.
func describe(err error) string {
	if len(err.Error()) > 80 {
		return strings.TrimPrefix(err.Error(), "rpc error: ")
	}
	return "error: " + err.Error()
}

// Comparing errors, not text, is what the rule asks for.
func structured(err error) bool {
	var ce *codeError
	return errors.Is(err, errNotFound) || errors.As(err, &ce)
}
```

Create `analyzers/errstrcmp/testdata/a/a_test.go`:

```go
package a

import "testing"

// _test.go files are checked (D162).
func TestNotFound(t *testing.T) {
	err := errNotFound
	if err.Error() != "not found" { // want `^error compared by its text;`
		t.Errorf("err = %v", err)
	}
}
```

Create `analyzers/errstrcmp/testdata/a/gen.go`:

```go
// Code generated by hand for the errstrcmp test. DO NOT EDIT.

package a

func generated(err error) bool { return err.Error() == "x" }
```

Create `analyzers/errstrcmp/testdata/a/go.mod`:

```
module a

go 1.27

require github.com/stretchr/testify v0.0.0

replace github.com/stretchr/testify => ../../../../internal/testident/testdata/testify
```

Create `analyzers/errstrcmp/testdata/a/testify_test.go`:

```go
package a

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testify's EqualError and ErrorContains, as functions and as *Assertions
// methods of assert and require; the report is at the call.
func TestTestify(t *testing.T) {
	err := errNotFound
	assert.EqualError(t, err, "not found")  // want `^error compared by its text;`
	assert.ErrorContains(t, err, "not")     // want `^error compared by its text;`
	require.EqualError(t, err, "not found") // want `^error compared by its text;`
	require.ErrorContains(t, err, "not")    // want `^error compared by its text;`
	a := assert.New(t)
	a.EqualError(err, "not found") // want `^error compared by its text;`
	a.ErrorContains(err, "not")    // want `^error compared by its text;`
	r := require.New(t)
	r.EqualError(err, "not found") // want `^error compared by its text;`
	r.ErrorContains(err, "not")    // want `^error compared by its text;`
	assert.NoError(t, nil)
	require.NoError(t, nil)
}
```

In `internal/testident/testdata/testify/assert/assert.go`, make these 3 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 3. Replace

```go
// Package assert stubs the parts of testify's assert that the testident and
// oncefunc testdata use. Only FailNow and FailNowf stop the test.
```

with

```go
// Package assert stubs the parts of testify's assert that the testident,
// oncefunc and errstrcmp testdata use. Only FailNow and FailNowf stop the
// test.
```

Replacement 2 of 3. Replace

```go
func NoError(t TestingT, err error, msgAndArgs ...any) bool { return false }

// Assertions holds the TestingT the methods report to.
```

with

```go
func NoError(t TestingT, err error, msgAndArgs ...any) bool { return false }

// EqualError marks the test failed when theError's text is not errString.
func EqualError(t TestingT, theError error, errString string, msgAndArgs ...any) bool { return false }

// ErrorContains marks the test failed when theError's text does not contain
// contains.
func ErrorContains(t TestingT, theError error, contains string, msgAndArgs ...any) bool { return false }

// Assertions holds the TestingT the methods report to.
```

Replacement 3 of 3. Replace

```go
func (a *Assertions) NoError(err error, msgAndArgs ...any) bool { return false }
```

with

```go
func (a *Assertions) NoError(err error, msgAndArgs ...any) bool { return false }

// EqualError marks the test failed when theError's text is not errString.
func (a *Assertions) EqualError(theError error, errString string, msgAndArgs ...any) bool {
	return false
}

// ErrorContains marks the test failed when theError's text does not contain
// contains.
func (a *Assertions) ErrorContains(theError error, contains string, msgAndArgs ...any) bool {
	return false
}
```

In `internal/testident/testdata/testify/require/require.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
// Package require stubs the parts of testify's require that the testident
// and oncefunc testdata use. Every function stops the test on failure.
```

with

```go
// Package require stubs the parts of testify's require that the testident,
// oncefunc and errstrcmp testdata use. Every function stops the test on
// failure.
```

Replacement 2 of 2. Replace

```go
func NoError(t TestingT, err error, msgAndArgs ...any) {}
```

with

```go
func NoError(t TestingT, err error, msgAndArgs ...any) {}

// EqualError stops the test when theError's text is not errString.
func EqualError(t TestingT, theError error, errString string, msgAndArgs ...any) {}

// ErrorContains stops the test when theError's text does not contain
// contains.
func ErrorContains(t TestingT, theError error, contains string, msgAndArgs ...any) {}

// Assertions holds the TestingT the methods report to.
type Assertions struct{ t TestingT }

// New returns an Assertions for t.
func New(t TestingT) *Assertions { return &Assertions{t: t} }

// EqualError stops the test when theError's text is not errString.
func (a *Assertions) EqualError(theError error, errString string, msgAndArgs ...any) {}

// ErrorContains stops the test when theError's text does not contain
// contains.
func (a *Assertions) ErrorContains(theError error, contains string, msgAndArgs ...any) {}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy go test -count=1 ./analyzers/errstrcmp
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/analyzers/errstrcmp [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/errstrcmp: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a/analyzers/errstrcmp
```

- [ ] **Step 3: Implement.** The analyzer and the `All()` line.

Create `analyzers/errstrcmp/doc.go`:

```go
// Package errstrcmp reports an error distinguished by its Error() text: in a
// comparison, a switch tag, a strings matcher or testify's EqualError and
// ErrorContains (Google style: error structure; Phase 5 design §6.4).
package errstrcmp
```

Create `analyzers/errstrcmp/errstrcmp.go`:

```go
package errstrcmp

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
	"github.com/jacaudi/tricorder/internal/typeident"
	"github.com/jacaudi/tricorder/internal/varident"
)

const message = "error compared by its text; compare with errors.Is or errors.As against a sentinel or error type, which survives rewording (Google style: error structure). If the text is the contract under test, suppress with a reason"

// Analyzer reports an error distinguished by its Error() text.
var Analyzer = &analysis.Analyzer{
	Name: "errstrcmp",
	Doc:  "reports an error compared by its Error() text; compare with errors.Is or errors.As (Google style: error structure)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-errstrcmp",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		for _, decl := range f.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv != nil && buildsText(fn.Name.Name) {
				continue
			}
			c := &checker{pass: pass, vars: map[*types.Var]*ast.CallExpr{}, reported: map[*ast.CallExpr]bool{}}
			c.check(decl)
		}
	}
	return nil, nil
}

// buildsText reports whether a method named name builds its receiver's text,
// where reading another error's text is the point: Error, String and Format.
func buildsText(name string) bool {
	switch name {
	case "Error", "String", "Format":
		return true
	}
	return false
}

type checker struct {
	pass     *analysis.Pass
	vars     map[*types.Var]*ast.CallExpr // := variables holding an error's text, by its Error() call
	reported map[*ast.CallExpr]bool
}

// check reports every use of an error's text as a comparison in decl.
func (c *checker) check(decl ast.Decl) {
	ast.PreorderStack(decl, nil, func(n ast.Node, stack []ast.Node) bool {
		if as, ok := n.(*ast.AssignStmt); ok && as.Tok == token.DEFINE {
			c.declare(as, stack)
		}
		return true
	})
	ast.Inspect(decl, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BinaryExpr:
			if n.Op == token.EQL || n.Op == token.NEQ {
				c.report(c.text(n.X))
				c.report(c.text(n.Y))
			}
		case *ast.SwitchStmt:
			c.report(c.text(n.Tag))
		case *ast.CallExpr:
			c.call(n)
		}
		return true
	})
}

// declare records each variable as declares from an error's text, directly
// or through a strings fold, that the enclosing function never assigns again
// and whose address it never takes (varident.SoleValue).
func (c *checker) declare(as *ast.AssignStmt, stack []ast.Node) {
	if len(as.Lhs) != len(as.Rhs) {
		return
	}
	info := c.pass.TypesInfo
	body := enclosingBody(stack)
	for i, lhs := range as.Lhs {
		id, _ := lhs.(*ast.Ident) // the left of := is always identifiers
		v, ok := info.Defs[id].(*types.Var)
		if !ok {
			continue // _, or a variable := redeclares
		}
		// text without vars: the value is the text itself, so one variable,
		// never a chain of them.
		if call := text(info, as.Rhs[i], nil); call != nil && varident.SoleValue(info, body, v) == as.Rhs[i] {
			c.vars[v] = call
		}
	}
}

// enclosingBody returns the body of the innermost function in stack.
func enclosingBody(stack []ast.Node) *ast.BlockStmt {
	for _, n := range slices.Backward(stack) {
		switch fn := n.(type) {
		case *ast.FuncLit:
			return fn.Body
		case *ast.FuncDecl:
			return fn.Body
		}
	}
	return nil
}

// call reports a strings matcher whose first argument is an error's text, and
// testify's EqualError and ErrorContains.
func (c *checker) call(call *ast.CallExpr) {
	info := c.pass.TypesInfo
	switch objident.PkgFunc(info, call, "strings") {
	case "Contains", "ContainsAny", "HasPrefix", "HasSuffix", "EqualFold", "Index", "Compare":
		c.report(c.text(call.Args[0]))
		return
	}
	if testifyText(info, call) {
		c.report(call)
	}
}

// text returns the x.Error() call whose text e is, looking through the
// checker's variables.
func (c *checker) text(e ast.Expr) *ast.CallExpr {
	return text(c.pass.TypesInfo, e, c.vars)
}

// report reports at call once; call may be nil.
func (c *checker) report(call *ast.CallExpr) {
	if call == nil || c.reported[call] {
		return
	}
	c.reported[call] = true
	c.pass.Reportf(call.Pos(), message)
}

// text returns the x.Error() call whose text e is: the call itself, the call
// through strings.ToLower, ToUpper or TrimSpace, or a variable in vars. It
// returns nil for anything else, a nil e included.
func text(info *types.Info, e ast.Expr, vars map[*types.Var]*ast.CallExpr) *ast.CallExpr {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		v, _ := info.Uses[e].(*types.Var)
		return vars[v]
	case *ast.CallExpr:
		if errorCall(info, e) {
			return e
		}
		switch objident.PkgFunc(info, e, "strings") {
		case "ToLower", "ToUpper", "TrimSpace":
			return text(info, e.Args[0], vars)
		}
	}
	return nil
}

// errorCall reports whether call is x.Error() where the static type of x
// implements error, so the method is that type's Error() string, called
// through the error interface or not.
func errorCall(info *types.Info, call *ast.CallExpr) bool {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || len(call.Args) != 0 {
		return false
	}
	s := info.Selections[sel]
	return s != nil && s.Kind() == types.MethodVal && s.Obj().Name() == "Error" && typeident.ImplementsError(s.Recv())
}

// testifyText reports whether call is testify's EqualError or ErrorContains,
// an assert or require function or *Assertions method.
func testifyText(info *types.Info, call *ast.CallExpr) bool {
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok || fn.Pkg() == nil {
		return false
	}
	switch fn.Pkg().Path() {
	case testident.AssertPath, testident.RequirePath:
		return fn.Name() == "EqualError" || fn.Name() == "ErrorContains"
	}
	return false
}
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/enumtext"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/enumtext"
	"github.com/jacaudi/tricorder/analyzers/errstrcmp"
```

Replacement 2 of 2. Replace

```go
		enumtext.Analyzer,
```

with

```go
		enumtext.Analyzer,
		errstrcmp.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy go test -count=1 ./analyzers/errstrcmp ./internal/testident ./analyzers/oncefunc
```

Expected:

```
ok  	github.com/jacaudi/tricorder/analyzers/errstrcmp
ok  	github.com/jacaudi/tricorder/internal/testident
ok  	github.com/jacaudi/tricorder/analyzers/oncefunc
```

- [ ] **Step 5: Add the `current/` case, the golden lines, D184's suppressions and the RULES.md rows.** D184: the four go-tricorder test lines whose subject is an error's text get `//nolint:tricorder // errstrcmp: the message text is the contract under test`.

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-enumtext"></a>TR-enumtext | Exported sequential iota enum outside `package main` without `MarshalText` / `UnmarshalText` | go-standards §4.2; D62, D78, D86; Phase 3 design §5.2 | tricorder `enumtext` | ENFORCED | P3 |
```

with

```markdown
| <a id="tr-enumtext"></a>TR-enumtext | Exported sequential iota enum outside `package main` without `MarshalText` / `UnmarshalText` | go-standards §4.2; D62, D78, D86; Phase 3 design §5.2 | tricorder `enumtext` | ENFORCED | P3 |
| <a id="tr-errstrcmp"></a>TR-errstrcmp | Error distinguished by its `Error()` text: an operand of `==`/`!=`, a `switch` tag, or the first argument of a `strings` matcher, directly, through `strings.ToLower`/`ToUpper`/`TrimSpace` or one `:=` variable; testify `EqualError`/`ErrorContains`; `_test.go` files included | GB#error-structure, TC#test-error-semantics, GD#test-error-semantics; D153, D162, D184; Phase 5 design §6.4 | tricorder `errstrcmp` | ENFORCED | P5 |
```

Replacement 2 of 2. Replace

```markdown
| UP-43 | Don't distinguish errors by their string | GB#error-structure, TC#test-error-semantics, GD#test-error-semantics | — (errors compared by string) | GAP | P5 |
```

with

```markdown
| UP-43 | Don't distinguish errors by their string | GB#error-structure, TC#test-error-semantics, GD#test-error-semantics | tricorder `errstrcmp` (`Error()` text in comparisons, `switch` tags and `strings` matchers; testify `EqualError`/`ErrorContains`; tests included, D162) | ENFORCED | P5 |
```

Create `e2e/testdata/current/errstrcmp.go`:

```go
package fixture

// IsNotFound reports whether err is a not-found error; errstrcmp wants errors.Is.
func IsNotFound(err error) bool {
	return err.Error() == "not found"
}
```

Replace the whole of `e2e/testdata/current/expected.txt` with:

```
appendclone: appendclone.go:5
assertreuse: assertreuse_test.go:12
benchloop: gated_test.go:12
benchloop: gated_test.go:6
buildererr: buildererr.go:13
chandir: chan.go:3
clearloop: clearloop.go:5
cmpor: cmpor.go:5
cobractx: cobractx.go:15
cobrahelp: cobra.go:6
cobrahelp: cobrahelp.go:8
cobraout: cobraout.go:15
cobraout: cobraout.go:22
cobrarune: cobra.go:8
cobravar: cobravar.go:5
ctxname: ctx.go:5
ctxname: ctx.go:9
deletefunc: deletefunc.go:5
enumstringer: enum.go:4
enumtext: enum.go:4
enumtext: enumtext.go:4
errstrcmp: errstrcmp.go:5
errunwrap: errunwrap.go:4
fatalloop: fatalloop_test.go:8
flagname: flagname.go:7
httptimeout: net.go:9
integtag: x_integration_test.go:1
libpanic: libpanic.go:5
logandreturn: logandreturn.go:11
minmaxloop: minmaxloop.go:5
newval: gated.go:20
newval: gated.go:7
nogoinctor: ctor.go:8
oncefunc: oncefunc.go:12
optionstyle: optionstyle.go:9
persistflag: persistflag.go:7
reverseloop: reverseloop.go:5
secretfield: secretfield.go:6
sliceindex: sliceindex.go:5
sortedkeys: sortedkeys.go:8
sprintfbytes: gated.go:11
sprintfbytes: gated.go:15
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
testifymix: testifymix_test.go:12
testpanic: testpanic_test.go:7
testrelpath: testrelpath_test.go:9
tlsfloor: net.go:10
typednilerr: typednilerr.go:16
versionvars: cmd/tool/main.go:3
```

In `plugin/plugin_test.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
	if !strings.Contains(err.Error(), "disabel") {
```

with

```go
	if !strings.Contains(err.Error(), "disabel") { //nolint:tricorder // errstrcmp: the message text is the contract under test
```

In `snippetenums_test.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
```

with

```go
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) { //nolint:tricorder // errstrcmp: the message text is the contract under test
```

In `tricorder_test.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	if !strings.Contains(err.Error(), `unknown rule "nosuchrule"`) {
```

with

```go
	if !strings.Contains(err.Error(), `unknown rule "nosuchrule"`) { //nolint:tricorder // errstrcmp: the message text is the contract under test
```

Replacement 2 of 2. Replace

```go
	if err == nil || !strings.Contains(err.Error(), "valid rules: ") || !strings.Contains(err.Error(), "ctxname") {
```

with

```go
	if err == nil || !strings.Contains(err.Error(), "valid rules: ") || !strings.Contains(err.Error(), "ctxname") { //nolint:tricorder // errstrcmp: the message text is the contract under test
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -214,0 +215,2 @@ tricorder/cobractx up054/cmd/up054.go:15
+tricorder/errstrcmp up043/up043.go:13
+tricorder/errstrcmp up043/up043.go:8
```

then `227 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy mkdir -p /tmp/go-tricorder-phase5a
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5a/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy bash /tmp/go-tricorder-phase5a/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a /tmp/go-tricorder-phase5a/churn-out errstrcmp
```

Expected: `stormglass … errstrcmp=22`, `fleet-cli … errstrcmp=64`, `diyddns … errstrcmp=27`. Design §4.2 gives about 20/58/28 including tests (D162); these are the reference build's counts.

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy git add RULES.md analyzers/errstrcmp/doc.go analyzers/errstrcmp/errstrcmp.go analyzers/errstrcmp/errstrcmp_test.go analyzers/errstrcmp/testdata e2e/testdata/current/errstrcmp.go e2e/testdata/current/expected.txt e2e/testdata/upstream/expected.txt internal/testident/testdata plugin/plugin_test.go snippetenums_test.go tricorder.go tricorder_test.go
rtk proxy git commit -m "feat(errstrcmp): report errors compared by their text" -m "Phase 5 design §6.4 (UP-43, D162): x.Error() on a value implementing error, used as an == or != operand, a switch tag, or the first argument of strings.Contains/ContainsAny/HasPrefix/HasSuffix/EqualFold/Index/Compare (directly, through ToLower/ToUpper/TrimSpace, or through one never-reassigned := local), and testify's EqualError/ErrorContains, are reported, test files included. Error/String/Format methods and text-building uses are ignored." -m "D184: go-tricorder's own four test lines that check an error's text as the contract carry //nolint:tricorder // errstrcmp: the message text is the contract under test. The shared testify stub gains EqualError and ErrorContains. RULES.md: TR-errstrcmp and UP-43 ENFORCED. The upstream golden gains errstrcmp up043/up043.go:8 and :13 (227 lines). Churn (tests included): stormglass 22, fleet-cli 64, diyddns 27." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(errstrcmp): report errors compared by their text`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 6: `mustcall` (design §6.5; UP-19, SR-15), with `panicident.IsMust`
Kind: refactor

**Files:**
- Create: `analyzers/mustcall/doc.go`, `analyzers/mustcall/mustcall.go`, `analyzers/mustcall/mustcall_test.go`, `analyzers/mustcall/testdata/a/a.go`, `analyzers/mustcall/testdata/a/a_test.go`, `analyzers/mustcall/testdata/a/allowed.go`, `analyzers/mustcall/testdata/a/cmd/tool/main.go`, `analyzers/mustcall/testdata/a/gen.go`, `analyzers/mustcall/testdata/a/go.mod`, `analyzers/mustcall/testdata/a/tmpl/page.tmpl`, `analyzers/mustcall/testdata/a/uuid/go.mod`, `analyzers/mustcall/testdata/a/uuid/uuid.go`, `e2e/testdata/current/mustcall.go`
- Modify: `RULES.md`, `analyzers/libpanic/libpanic.go`, `e2e/testdata/current/expected.txt`, `internal/panicident/doc.go`, `internal/panicident/panicident.go`, `internal/panicident/panicident_test.go`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `objident.PkgFunc`, `typeident.Is`, `exprident.Print`, `typeutil`, `scope.Files`.
- Produces: `panicident.IsMust(name string) bool` (moved from `libpanic`'s `isMust`, unchanged);
  `mustcall.Analyzer`. `libpanic` calls `panicident.IsMust`; its behaviour is unchanged (`Kind: refactor`).

- [ ] **Step 1: Write the failing tests.** `uuid` is a stub module inside `testdata/a/` through a `replace`.

Create `analyzers/mustcall/mustcall_test.go`:

```go
package mustcall_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/mustcall"
)

func TestMustcall(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), mustcall.Analyzer, "./...")
}
```

Create `analyzers/mustcall/testdata/a/a.go`:

```go
package a

import (
	"embed"
	htmltemplate "html/template"
	"regexp"
	"strings"
	"text/template"
	"time"

	"github.com/google/uuid"
)

//go:embed tmpl
var files embed.FS

//go:embed tmpl/page.tmpl
var page string

var (
	//go:embed tmpl/page.tmpl
	grouped string
)

// pattern is a package-level variable that main or flag parsing may set
// after initialization, so it is not fixed.
var pattern = "a+"

const word = `^\w+$`

func MustParse(s string) int { return len(s) }

func MustAt(t time.Time) int { return t.Second() }

func MustLoad() int { return 0 }

func upper(s string) string { return strings.ToUpper(s) }

// Runtime input.

func Handle(s string) int {
	return MustParse(s) // want `^MustParse\(s\) can panic at run time inside Handle; call the error-returning form and return the error \(Google style: Must functions\)$`
}

func NewID() uuid.UUID {
	return uuid.Must(uuid.NewV7()) // want `^uuid\.Must\(uuid\.NewV7\(\)\) can panic at run time inside NewID;`
}

func Stamp() int {
	return MustAt(time.Now()) // want `^MustAt\(time\.Now\(\)\) can panic at run time inside Stamp;`
}

func Variable() *regexp.Regexp {
	return regexp.MustCompile(pattern) // want `^regexp\.MustCompile\(pattern\) can panic at run time inside Variable;`
}

func Param(s string) *regexp.Regexp {
	return regexp.MustCompile(s) // want `^regexp\.MustCompile\(s\) can panic at run time inside Param;`
}

func NoInput() int {
	return MustLoad() // want `^MustLoad\(\) can panic at run time inside NoInput;`
}

type Result struct {
	n   int
	err error
}

func (r Result) Must() int { return r.n }

func (r Result) MustWith(s string) int { return r.n + len(s) }

// A method's receiver is an input too.
func Value(r Result) int {
	return r.Must() + r.MustWith("1") // want `^r\.Must\(\) can panic at run time inside Value;` `^r\.MustWith\("1"\) can panic at run time inside Value;`
}

func Reparse(t *template.Template) *template.Template {
	return template.Must(t.Parse(page)) // want `^template\.Must\(t\.Parse\(page\)\) can panic at run time inside Reparse;`
}

var funcs = template.FuncMap{"upper": upper}

func FuncsVar() *template.Template {
	return template.Must(template.New("x").Funcs(funcs).Parse(page)) // want `^… can panic at run time inside FuncsVar;`
}

func FuncsLiteral() *template.Template {
	return template.Must(template.New("x").Funcs(template.FuncMap{"f": func() string { return "" }}).Parse(page)) // want `^… can panic at run time inside FuncsLiteral;`
}

func FuncsMethod(r Result) *template.Template {
	return template.Must(template.New("x").Funcs(template.FuncMap{"must": r.Must}).Parse(page)) // want `^… can panic at run time inside FuncsMethod;`
}

func FuncsKey(k string) *template.Template {
	return template.Must(template.New("x").Funcs(template.FuncMap{k: upper}).Parse(page)) // want `^… can panic at run time inside FuncsKey;`
}

// Fixed input.

func Constant() int {
	return MustParse("42") // want `^MustParse\("42"\) runs inside Constant on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test \(Google style: Must functions\)$`
}

func ConstantExpr() int {
	return MustParse(word + "x") // want `^MustParse\(word \+ "x"\) runs inside ConstantExpr on input fixed at build time;`
}

func Embedded() int {
	return MustParse(page) + MustParse(grouped) // want `^MustParse\(page\) runs inside Embedded on input fixed` `^MustParse\(grouped\) runs inside Embedded on input fixed`
}

func ParseFS() *template.Template {
	return template.Must(template.ParseFS(files, "tmpl/*.tmpl")) // want `^… runs inside ParseFS on input fixed at build time;`
}

func HTMLParseFS() *htmltemplate.Template {
	return htmltemplate.Must(htmltemplate.ParseFS(files, "tmpl/*.tmpl")) // want `^… runs inside HTMLParseFS on input fixed at build time;`
}

func Chain() *template.Template {
	return template.Must(template.New("x").Funcs(template.FuncMap{"upper": upper, "lower": strings.ToLower}).Parse(page)) // want `^… runs inside Chain on input fixed at build time;`
}

func HTMLChain() *htmltemplate.Template {
	return htmltemplate.Must(htmltemplate.New("x").Funcs(htmltemplate.FuncMap{"upper": upper}).Parse("{{.}}")) // want `^… runs inside HTMLChain on input fixed at build time;`
}

// Constant regexp patterns.

func Valid(s string) bool {
	return regexp.MustCompile(`^[a-z]+$`).MatchString(s) // want "^regexp\\.MustCompile\\(`\\^\\[a-z\\]\\+\\$`\\) compiles a constant pattern on every call to Valid; compile it once in a package-level var \\(Google style: Must functions\\)$"
}

func Compiles() {
	_ = regexp.MustCompilePOSIX(word)     // want `^regexp\.MustCompilePOSIX\(word\) compiles a constant pattern on every call to Compiles;`
	_, _ = regexp.Compile(word)           // want `^regexp\.Compile\(word\) compiles a constant pattern on every call to Compiles;`
	_, _ = regexp.CompilePOSIX(word + "") // want `^regexp\.CompilePOSIX\(word \+ ""\) compiles a constant pattern on every call to Compiles;`
}

// Enclosing functions.

type Server struct{}

func (*Server) Serve() int {
	return MustParse("1") // want `^MustParse\("1"\) runs inside Serve on input fixed`
}

func Later() func() int {
	return func() int {
		return MustParse("1") // want `^MustParse\("1"\) runs inside Later on input fixed`
	}
}

// main and init are allowed places only as package main's main and the
// package's init function.
func main() {
	_ = MustParse("1") // want `^MustParse\("1"\) runs inside main on input fixed`
}

type T struct{}

func (T) init() {
	_ = MustParse("1") // want `^MustParse\("1"\) runs inside init on input fixed`
}
```

Create `analyzers/mustcall/testdata/a/a_test.go`:

```go
package a

import (
	"regexp"
	"testing"
)

// Tests are an allowed place (design D155, D173).
func TestParse(t *testing.T) {
	if MustParse("1") != 1 || !regexp.MustCompile("a+").MatchString("a") {
		t.Fatal("parse")
	}
}

func helper(s string) int { return MustParse(s) }
```

Create `analyzers/mustcall/testdata/a/allowed.go`:

```go
package a

import (
	"regexp"
	"text/template"
)

// The allowed places: init, a Must* function or method, and a function
// literal in a package-level var initializer, which has no enclosing
// function declaration.

func init() {
	_ = MustParse("1")
	_ = regexp.MustCompile("x+")
	func() { _ = MustParse(pattern) }()
}

func MustCompileAll() []*regexp.Regexp {
	return []*regexp.Regexp{regexp.MustCompile("a"), regexp.MustCompile(pattern)}
}

func mustTemplate() *template.Template {
	return template.Must(template.New("x").Parse(page))
}

func (T) MustGet() int { return MustParse("1") }

var compiled = regexp.MustCompile("b+")

var lazy = func() int { return MustParse("1") }

var built = func() *template.Template {
	return template.Must(template.New("x").Parse(page))
}()

// Not a Must call, nor a constant regexp compile.

func Mustard() int { return 0 }

func mustang() int { return 0 }

func NotMust(s string) (*regexp.Regexp, error) {
	_ = Mustard() + mustang()
	mustLocal := func(string) int { return 0 }
	_ = mustLocal("1")
	_ = regexp.QuoteMeta("a.b")
	_, _ = regexp.MatchString("a+", s)
	return regexp.Compile(s)
}
```

Create `analyzers/mustcall/testdata/a/cmd/tool/main.go`:

```go
package main

import (
	"regexp"

	"a"
)

func main() {
	_ = a.MustParse("1")
	_ = regexp.MustCompile("x+")
	func() { _ = a.MustParse("2") }()
	run("y")
}

// run is reported even though only main calls it: a known false positive
// (design §6.5).
func run(s string) {
	_ = a.MustParse(s)           // want `^a\.MustParse\(s\) can panic at run time inside run;`
	_ = regexp.MustCompile("y+") // want `^regexp\.MustCompile\("y\+"\) compiles a constant pattern on every call to run;`
}
```

Create `analyzers/mustcall/testdata/a/gen.go`:

```go
// Code generated by hand for this test. DO NOT EDIT.

package a

func generated() int { return MustParse("1") }
```

Create `analyzers/mustcall/testdata/a/go.mod`:

```
module a

go 1.27

require github.com/google/uuid v0.0.0

replace github.com/google/uuid => ./uuid
```

Create `analyzers/mustcall/testdata/a/tmpl/page.tmpl`:

```
{{define "page"}}{{.}}{{end}}
```

Create `analyzers/mustcall/testdata/a/uuid/go.mod`:

```
module github.com/google/uuid

go 1.27
```

Create `analyzers/mustcall/testdata/a/uuid/uuid.go`:

```go
// Package uuid stubs the parts of github.com/google/uuid that mustcall's
// tests call.
package uuid

// UUID is a stand-in for uuid.UUID.
type UUID [16]byte

// NewV7 returns a new UUID.
func NewV7() (UUID, error) { return UUID{}, nil }

// Must returns u, or panics when err is non-nil.
func Must(u UUID, err error) UUID {
	if err != nil {
		panic(err)
	}
	return u
}
```

In `internal/panicident/panicident_test.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportPanics, "./...")
}
```

with

```go
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportPanics, "./...")
}

func TestIsMust(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{name: "Must", want: true},
		{name: "must", want: true},
		{name: "MustParse", want: true},
		{name: "mustRun", want: true},
		{name: "Must2", want: true},
		{name: "Mustard", want: false},
		{name: "mustang", want: false},
		{name: "Must_x", want: false},
		{name: "MUST", want: false},
		{name: "Parse", want: false},
		{name: "", want: false},
	}
	for _, tt := range tests {
		if got := IsMust(tt.name); got != tt.want {
			t.Errorf("IsMust(%q) = %t, want %t", tt.name, got, tt.want)
		}
	}
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy go test -count=1 ./internal/panicident ./analyzers/mustcall
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/internal/panicident [build failed]
FAIL	github.com/jacaudi/tricorder/analyzers/mustcall [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/mustcall: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a/analyzers/mustcall
# github.com/jacaudi/tricorder/internal/panicident [github.com/jacaudi/tricorder/internal/panicident.test]
internal/panicident/panicident_test.go:61:13: undefined: IsMust
```

- [ ] **Step 3: Implement.** `panicident.IsMust`, `libpanic`'s switch to it, the analyzer and the `All()` line.

In `analyzers/libpanic/libpanic.go`, make these 3 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 3. Replace

```go
	"go/ast"
	"strings"
	"unicode"
	"unicode/utf8"
```

with

```go
	"go/ast"
```

Replacement 2 of 3. Replace

```go
		if fn, ok := n.(*ast.FuncDecl); ok && (isMust(fn.Name.Name) || (fn.Recv == nil && fn.Name.Name == "init")) {
```

with

```go
		if fn, ok := n.(*ast.FuncDecl); ok && (panicident.IsMust(fn.Name.Name) || (fn.Recv == nil && fn.Name.Name == "init")) {
```

Replacement 3 of 3. Replace

```go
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
```

with

```go
}
```

Create `analyzers/mustcall/doc.go`:

```go
// Package mustcall reports a Must* call, or a regexp compile of a constant
// pattern, inside a function body other than init, main in package main or
// another Must* function, where its input is checked on every call instead
// of once at startup (Google style: Must functions; go-standards §4.5, §5.4).
//
// It does not check _test.go files: tests are an allowed place.
package mustcall
```

Create `analyzers/mustcall/mustcall.go`:

```go
package mustcall

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/panicident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports Must* calls and constant regexp compiles inside function
// bodies other than init, main in package main and Must* functions.
var Analyzer = &analysis.Analyzer{
	Name: "mustcall",
	Doc:  "reports a Must* call or a constant regexp compile inside a function body; call Must* at package initialization, in main or in tests (Google style: Must functions)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-mustcall",
	Run:  run,
}

type checker struct {
	pass     *analysis.Pass
	embedded map[types.Object]bool // package-level variables declared with //go:embed
}

func run(pass *analysis.Pass) (any, error) {
	c := &checker{pass: pass, embedded: embeddedVars(pass)}
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || allowed(pass, fn) {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					c.check(fn.Name.Name, call)
				}
				return true
			})
		}
	}
	return nil, nil
}

// allowed reports whether fn is a place a Must* call belongs (design D155):
// init, main in package main, or a Must* function or method. Tests are the
// other place; run skips their files.
func allowed(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	name := fn.Name.Name
	if panicident.IsMust(name) {
		return true
	}
	return fn.Recv == nil && (name == "init" || name == "main" && pass.Pkg.Name() == "main")
}

// check reports call, inside the function named fn, when it compiles a
// constant regexp pattern or calls a Must* function or method.
func (c *checker) check(fn string, call *ast.CallExpr) {
	info := c.pass.TypesInfo
	switch objident.PkgFunc(info, call, "regexp") {
	case "Compile", "CompilePOSIX", "MustCompile", "MustCompilePOSIX":
		if !slices.ContainsFunc(call.Args, func(e ast.Expr) bool { return info.Types[e].Value == nil }) {
			c.pass.Reportf(call.Pos(), "%s compiles a constant pattern on every call to %s; compile it once in a package-level var (Google style: Must functions)", exprident.Print(call), fn)
			return
		}
	}
	callee, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok || !panicident.IsMust(callee.Name()) {
		return
	}
	if in := inputs(info, call); len(in) > 0 && c.allFixed(in) {
		c.pass.Reportf(call.Pos(), "%s runs inside %s on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)", exprident.Print(call), fn)
		return
	}
	// Hoisting a call on runtime input would change what it computes: every
	// uuid.Must(uuid.NewV7()) in a package-level var is the same ID.
	c.pass.Reportf(call.Pos(), "%s can panic at run time inside %s; call the error-returning form and return the error (Google style: Must functions)", exprident.Print(call), fn)
}

// inputs returns call's arguments, preceded by its receiver when call is a
// method call: the receiver is as much an input as the arguments.
func inputs(info *types.Info, call *ast.CallExpr) []ast.Expr {
	if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
		if s, ok := info.Selections[sel]; ok && s.Kind() == types.MethodVal {
			return append([]ast.Expr{sel.X}, call.Args...)
		}
	}
	return call.Args
}

func (c *checker) allFixed(es []ast.Expr) bool {
	return !slices.ContainsFunc(es, func(e ast.Expr) bool { return !c.fixed(e) })
}

// fixed reports whether e is fixed at build time (design §6.5): a constant, a
// //go:embed variable, a call of a text/template or html/template function
// or method whose inputs are all fixed, or a FuncMap literal of package-level
// functions. Every other call and variable is runtime input.
func (c *checker) fixed(e ast.Expr) bool {
	info := c.pass.TypesInfo
	e = ast.Unparen(e)
	if info.Types[e].Value != nil {
		return true
	}
	switch e := e.(type) {
	case *ast.Ident:
		return c.embedded[info.Uses[e]]
	case *ast.CallExpr:
		fn, ok := typeutil.Callee(info, e).(*types.Func)
		if !ok || fn.Pkg() == nil || fn.Pkg().Path() != "text/template" && fn.Pkg().Path() != "html/template" {
			return false
		}
		return c.allFixed(inputs(info, e))
	case *ast.CompositeLit:
		// html/template.FuncMap is an alias of text/template's.
		return typeident.Is(info.TypeOf(e), "text/template", "FuncMap") && !slices.ContainsFunc(e.Elts, func(elt ast.Expr) bool { return !packageFunc(info, elt) })
	}
	return false
}

// packageFunc reports whether elt, an element of a FuncMap literal, maps a
// constant name to a package-level function.
func packageFunc(info *types.Info, elt ast.Expr) bool {
	kv, ok := elt.(*ast.KeyValueExpr)
	if !ok || info.Types[kv.Key].Value == nil {
		return false
	}
	var id *ast.Ident
	switch v := ast.Unparen(kv.Value).(type) {
	case *ast.Ident:
		id = v
	case *ast.SelectorExpr:
		id = v.Sel
	default:
		return false
	}
	fn, ok := info.Uses[id].(*types.Func)
	return ok && fn.Signature().Recv() == nil
}

// embeddedVars returns the package-level variables declared with a
// //go:embed directive, which sits in the doc comment of a var declaration
// without parentheses, or of the spec inside them.
func embeddedVars(pass *analysis.Pass) map[types.Object]bool {
	vars := map[types.Object]bool{}
	for _, f := range pass.Files {
		for _, decl := range f.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gen.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				doc := vs.Doc
				if !gen.Lparen.IsValid() {
					doc = gen.Doc
				}
				if embeds(doc) {
					for _, name := range vs.Names {
						vars[pass.TypesInfo.Defs[name]] = true
					}
				}
			}
		}
	}
	return vars
}

// embeds reports whether doc holds a //go:embed directive.
func embeds(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}
	return slices.ContainsFunc(doc.List, func(c *ast.Comment) bool {
		d, ok := ast.ParseDirective(c.Pos(), c.Text)
		return ok && d.Tool == "go" && d.Name == "embed"
	})
}
```

Replace the whole of `internal/panicident/doc.go` with:

```go
// Package panicident finds the functions that recover a panic, and the
// functions allowed to panic, for the analyzers that report panics.
package panicident
```

In `internal/panicident/panicident.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
	"go/types"

	"github.com/jacaudi/tricorder/internal/objident"
)
```

with

```go
	"go/types"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jacaudi/tricorder/internal/objident"
)

// IsMust reports whether name is Must or must, or starts with either followed
// by an upper-case letter or a digit: the name of a function allowed to panic.
func IsMust(name string) bool {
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
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/minmaxloop"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/minmaxloop"
	"github.com/jacaudi/tricorder/analyzers/mustcall"
```

Replacement 2 of 2. Replace

```go
		minmaxloop.Analyzer,
```

with

```go
		minmaxloop.Analyzer,
		mustcall.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy go test -count=1 ./internal/panicident ./analyzers/mustcall ./analyzers/libpanic
```

Expected:

```
ok  	github.com/jacaudi/tricorder/internal/panicident
ok  	github.com/jacaudi/tricorder/analyzers/mustcall
ok  	github.com/jacaudi/tricorder/analyzers/libpanic
```

- [ ] **Step 5: Add the `current/` case, the golden line and the RULES.md rows.** SR-15 gets its final cells (design §10.3).

In `RULES.md`, make these 3 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 3. Replace

```markdown
| <a id="tr-minmaxloop"></a>TR-minmaxloop | Loop that scans a slice, seeded with its first element, for its largest or smallest integer or string element → `slices.Max` / `slices.Min` (no auto-fix) | modern-go-guidelines Go 1.21; D132, D145; Phase 4 design §5.3 | tricorder `minmaxloop` | ENFORCED | P4 |
```

with

```markdown
| <a id="tr-minmaxloop"></a>TR-minmaxloop | Loop that scans a slice, seeded with its first element, for its largest or smallest integer or string element → `slices.Max` / `slices.Min` (no auto-fix) | modern-go-guidelines Go 1.21; D132, D145; Phase 4 design §5.3 | tricorder `minmaxloop` | ENFORCED | P4 |
| <a id="tr-mustcall"></a>TR-mustcall | `Must*` call, or `regexp` compile of a constant pattern, inside a function body other than `init`, `main` in package `main` and `Must*` functions; a call on input fixed at build time (constants, `//go:embed` variables, `text/template` and `html/template` chains of them) is told to move to a package-level `var`, a call on runtime input to return the error. Not checked in `_test.go` files, which are an allowed place | GD#must-functions; go-standards §4.5, §5.4; D155, D156, D173, D178; Phase 5 design §6.5 | tricorder `mustcall` | ENFORCED | P5 |
```

Replacement 2 of 3. Replace

```markdown
| SR-15 | Add to roadmap P5: `logandreturn` (upstream-rules.md:79; not in the P5 list today), `regexpinfunc` (SA6000 only covers loops; gochecknoglobals exempts regexp globals, verified). Extend spec §6.8 `nogoinctor` to builder `Build()` (samber-hot `.WithJanitor().Build()`; §5.2 "Build() only finalizes"). | samber/cc-skills-golang `error-handling ref :14; common-go-bugs.md:802; samber-hot SKILL.md:71` | tricorder `logandreturn`, `nogoinctor` (`Build()`, since Phase 1) — missing: constant `regexp` patterns compiled in function bodies (Phase 5 slice 5a task 6) | PARTIAL | P5 |
```

with

```markdown
| SR-15 | Add to roadmap P5: `logandreturn` (upstream-rules.md:79; not in the P5 list today), `regexpinfunc` (SA6000 only covers loops; gochecknoglobals exempts regexp globals, verified). Extend spec §6.8 `nogoinctor` to builder `Build()` (samber-hot `.WithJanitor().Build()`; §5.2 "Build() only finalizes"). | samber/cc-skills-golang `error-handling ref :14; common-go-bugs.md:802; samber-hot SKILL.md:71` | tricorder `logandreturn`, `mustcall` (constant `regexp` patterns), `nogoinctor` (`Build()`, since Phase 1) | ENFORCED | P5 |
```

Replacement 3 of 3. Replace

```markdown
| UP-19 | Functions that stop the program on error are named `Must*`, and are called only at package init or in tests | GD#must-functions | tricorder `libpanic` (a panicking function must be named `Must*`) — missing: `Must*` call sites only at init or in tests (P5; the §5.4 validate-at-first-use conflict is still open) | PARTIAL | P5 |
```

with

```markdown
| UP-19 | Functions that stop the program on error are named `Must*`, and are called only at package init or in tests | GD#must-functions | tricorder `libpanic` (a panicking function is named `Must*`), `mustcall` (`Must*` called only at package init, in `main`, or in tests) | ENFORCED | P5 |
```

Replace the whole of `e2e/testdata/current/expected.txt` with:

```
appendclone: appendclone.go:5
assertreuse: assertreuse_test.go:12
benchloop: gated_test.go:12
benchloop: gated_test.go:6
buildererr: buildererr.go:13
chandir: chan.go:3
clearloop: clearloop.go:5
cmpor: cmpor.go:5
cobractx: cobractx.go:15
cobrahelp: cobra.go:6
cobrahelp: cobrahelp.go:8
cobraout: cobraout.go:15
cobraout: cobraout.go:22
cobrarune: cobra.go:8
cobravar: cobravar.go:5
ctxname: ctx.go:5
ctxname: ctx.go:9
deletefunc: deletefunc.go:5
enumstringer: enum.go:4
enumtext: enum.go:4
enumtext: enumtext.go:4
errstrcmp: errstrcmp.go:5
errunwrap: errunwrap.go:4
fatalloop: fatalloop_test.go:8
flagname: flagname.go:7
httptimeout: net.go:9
integtag: x_integration_test.go:1
libpanic: libpanic.go:5
logandreturn: logandreturn.go:11
minmaxloop: minmaxloop.go:5
mustcall: mustcall.go:6
newval: gated.go:20
newval: gated.go:7
nogoinctor: ctor.go:8
oncefunc: oncefunc.go:12
optionstyle: optionstyle.go:9
persistflag: persistflag.go:7
reverseloop: reverseloop.go:5
secretfield: secretfield.go:6
sliceindex: sliceindex.go:5
sortedkeys: sortedkeys.go:8
sprintfbytes: gated.go:11
sprintfbytes: gated.go:15
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
testifymix: testifymix_test.go:12
testpanic: testpanic_test.go:7
testrelpath: testrelpath_test.go:9
tlsfloor: net.go:10
typednilerr: typednilerr.go:16
versionvars: cmd/tool/main.go:3
```

Create `e2e/testdata/current/mustcall.go`:

```go
package fixture

import "regexp"

func valid(s string) bool {
	return regexp.MustCompile(`^[a-z]+$`).MatchString(s)
}
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -221,0 +222 @@ tricorder/logandreturn up044/up044.go:13
+tricorder/mustcall up019/up019.go:25
```

then `228 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy mkdir -p /tmp/go-tricorder-phase5a
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5a/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy bash /tmp/go-tricorder-phase5a/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a /tmp/go-tricorder-phase5a/churn-out mustcall
```

Expected: `stormglass … mustcall=39`, `fleet-cli … mustcall=3`, `diyddns … mustcall=3`. Design §4.2: 39/3/3. diyddns `webui.go:158, 162` get the runtime message (Plan-level ruling 31).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy git add RULES.md analyzers/libpanic/libpanic.go analyzers/mustcall/doc.go analyzers/mustcall/mustcall.go analyzers/mustcall/mustcall_test.go analyzers/mustcall/testdata e2e/testdata/current/expected.txt e2e/testdata/current/mustcall.go e2e/testdata/upstream/expected.txt internal/panicident/doc.go internal/panicident/panicident.go internal/panicident/panicident_test.go tricorder.go
rtk proxy git commit -m "feat(mustcall): report Must* calls and constant regexp compiles in function bodies" -m "Phase 5 design §6.5 (UP-19, SR-15; D155, D156): in non-test files, a Must* call (panicident.IsMust) or a regexp compile with constant arguments inside a function other than init, main in package main, or a Must* function is reported. The message suggests a package-level var only when every input is fixed at build time (constants, //go:embed vars, text/template and html/template chains of fixed inputs); otherwise it says to call the error-returning form, so uuid.Must(uuid.NewV7()) is never told to hoist." -m "Shared helper (D170): panicident.IsMust, moved unchanged from libpanic's isMust, which libpanic now calls (behaviour unchanged). RULES.md: TR-mustcall, UP-19 and SR-15 ENFORCED. The upstream golden gains mustcall up019/up019.go:25 (228 lines). Churn: stormglass 39, fleet-cli 3, diyddns 3." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(mustcall): report Must* calls and constant regexp compiles in function bodies`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 7: `mainexit` (design §6.6; UP-49, SR-6)

**Files:**
- Create: `analyzers/mainexit/doc.go`, `analyzers/mainexit/mainexit.go`, `analyzers/mainexit/mainexit_test.go`, `analyzers/mainexit/testdata/a/cmd/astype/main.go`, `analyzers/mainexit/testdata/a/cmd/bmc/main.go`, `analyzers/mainexit/testdata/a/cmd/callee/main.go`, `analyzers/mainexit/testdata/a/cmd/client/main.go`, `analyzers/mainexit/testdata/a/cmd/client/root.go`, `analyzers/mainexit/testdata/a/cmd/exitcode/main.go`, `analyzers/mainexit/testdata/a/cmd/hops/main.go`, `analyzers/mainexit/testdata/a/cmd/indirect/main.go`, `analyzers/mainexit/testdata/a/cmd/inmain/main.go`, `analyzers/mainexit/testdata/a/cmd/inner/main.go`, `analyzers/mainexit/testdata/a/cmd/kinds/main.go`, `analyzers/mainexit/testdata/a/cmd/lookalike/main.go`, `analyzers/mainexit/testdata/a/cmd/notcobra/main.go`, `analyzers/mainexit/testdata/a/cmd/othercode/main.go`, `analyzers/mainexit/testdata/a/cmd/outside/main.go`, `analyzers/mainexit/testdata/a/cmd/recursive/main.go`, `analyzers/mainexit/testdata/a/cmd/server/main.go`, `analyzers/mainexit/testdata/a/cmd/twice/main.go`, `analyzers/mainexit/testdata/a/go.mod`, `analyzers/mainexit/testdata/a/internal/cli/cli.go`, `analyzers/mainexit/testdata/cobra/cobra.go`, `analyzers/mainexit/testdata/cobra/go.mod`, `e2e/testdata/current/cmd/mainexit/main.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `internal/cobraident/cobraident.go`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `cobraident.IsCommand`, `cobraident.FuncDecls`, `objident.PkgFunc`, `typeident.IsOrPtr`, `typeutil.Callee`, `scope.Files`.
- Produces: `cobraident.Path` (cobra's import path, single-sourced: Plan-level ruling 46); `mainexit.Analyzer`.

- [ ] **Step 1: Write the failing tests.** The cobra stub is a module beside the test module (`testdata/cobra`), and the fixture's `package main` packages live under `testdata/a/cmd/`.

Create `analyzers/mainexit/mainexit_test.go`:

```go
package mainexit_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/mainexit"
)

func TestMainexit(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), mainexit.Analyzer, "./...")
}
```

Create `analyzers/mainexit/testdata/a/cmd/astype/main.go`:

```go
// Command astype exits in fail, a function main calls directly, which
// decodes the error with errors.AsType, so it is compliant.
package main

import (
	"errors"
	"os"

	"github.com/spf13/cobra"
)

type usageError struct{ error }

func main() {
	if err := newRootCmd().Execute(); err != nil {
		fail(err)
	}
}

func fail(err error) {
	if _, ok := errors.AsType[usageError](err); ok {
		os.Exit(2)
	}
	os.Exit(1)
}

func newRootCmd() *cobra.Command {
	return &cobra.Command{Use: "astype"}
}
```

Create `analyzers/mainexit/testdata/a/cmd/bmc/main.go`:

```go
// Command bmc exits 3 for one error class, a documented code above 2
// (D159): decode-once does not report it, but it is still a second exit.
package main

import (
	"os"

	"github.com/spf13/cobra"
)

func main() {
	err := newRootCmd().Execute()
	if err != nil && os.Getenv("BMC") != "" {
		os.Exit(3)
	}
	if err != nil {
		os.Exit(1) // want `^main exits in 2 places` `^every Execute error exits with the same code`
	}
}

func newRootCmd() *cobra.Command {
	return &cobra.Command{Use: "bmc"}
}
```

Create `analyzers/mainexit/testdata/a/cmd/callee/main.go`:

```go
// Command callee executes in main and exits in fail, a function main calls
// directly, with the same code for every error.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	if err := newRootCmd().Execute(); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "callee:", err)
	flush()
	os.Exit(1) // want `^every Execute error exits with the same code`
}

// flush is not called by main directly, so its exit is not checked.
func flush() {
	if os.Getenv("FLUSH") != "" {
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	return &cobra.Command{Use: "callee"}
}
```

Create `analyzers/mainexit/testdata/a/cmd/client/main.go`:

```go
// Command client exits with run's code, which is a constant for every
// Execute error: diyddns-client's shape. This file does not import cobra;
// root.go does.
package main

import (
	"context"
	"os"
)

func main() {
	os.Exit(run()) // want `^every Execute error exits with the same code`
}

func run() int {
	if err := newRootCmd().ExecuteContext(context.Background()); err != nil {
		return 1
	}
	return 0
}
```

Create `analyzers/mainexit/testdata/a/cmd/client/root.go`:

```go
package main

import "github.com/spf13/cobra"

func newRootCmd() *cobra.Command {
	return &cobra.Command{Use: "client"}
}
```

Create `analyzers/mainexit/testdata/a/cmd/exitcode/main.go`:

```go
// Command exitcode decodes the Execute error in exitCode, a same-package
// function called in the os.Exit argument, so it is compliant.
package main

import (
	"errors"
	"os"

	"github.com/spf13/cobra"
)

type usageError struct{ error }

func main() {
	err := newRootCmd().Execute()
	os.Exit(exitCode(err))
}

func exitCode(err error) int {
	var usage usageError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &usage):
		return 2
	default:
		return 1
	}
}

func newRootCmd() *cobra.Command {
	return &cobra.Command{Use: "exitcode"}
}
```

Create `analyzers/mainexit/testdata/a/cmd/hops/main.go`:

```go
// Command hops exits with a code another package computes, fleet-cli's
// os.Exit(cli.Execute()) shape: the decoding cannot be seen, so it is
// skipped.
package main

import (
	"os"

	"a/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
```

Create `analyzers/mainexit/testdata/a/cmd/indirect/main.go`:

```go
// Command indirect executes a cobra command another package builds, but does
// not import cobra itself, so the decode-once clause does not apply.
package main

import (
	"os"

	"a/internal/cli"
)

func main() {
	if err := cli.Root().Execute(); err != nil {
		os.Exit(1)
	}
}
```

Create `analyzers/mainexit/testdata/a/cmd/inmain/main.go`:

```go
// Command inmain decodes the Execute error with errors.Is in main and exits
// once, so it is compliant.
package main

import (
	"errors"
	"os"

	"github.com/spf13/cobra"
)

var errUsage = errors.New("usage")

func main() {
	code := 0
	if err := newRootCmd().Execute(); err != nil {
		code = 1
		if errors.Is(err, errUsage) {
			code = 2
		}
	}
	os.Exit(code)
}

func newRootCmd() *cobra.Command {
	return &cobra.Command{Use: "inmain"}
}
```

Create `analyzers/mainexit/testdata/a/cmd/inner/main.go`:

```go
// Command inner executes and exits in execute, a function main calls
// directly.
package main

import (
	"os"

	"github.com/spf13/cobra"
)

func main() {
	execute()
}

func execute() {
	if _, err := newRootCmd().ExecuteC(); err != nil {
		os.Exit(1) // want `^every Execute error exits with the same code`
	}
}

func newRootCmd() *cobra.Command {
	return &cobra.Command{Use: "inner"}
}
```

Create `analyzers/mainexit/testdata/a/cmd/kinds/main.go`:

```go
// Command kinds calls every exit function in main, one in a function literal.
// It imports cobra but never executes a command, so only the exit-once
// clause applies.
package main

import (
	"log"
	"os"
	"syscall"

	"github.com/spf13/cobra"
)

func main() {
	logger := log.New(os.Stderr, "", 0)
	defer func() {
		os.Exit(3) // the first exit in source order is not reported
	}()
	switch len(os.Args) {
	case 1:
		os.Exit(0) // want `^main exits in 10 places; exit once`
	case 2:
		syscall.Exit(1) // want `^main exits in 10 places`
	case 3:
		log.Fatal("three") // want `^main exits in 10 places`
	case 4:
		log.Fatalf("%d", 4) // want `^main exits in 10 places`
	case 5:
		log.Fatalln("five") // want `^main exits in 10 places`
	case 6:
		logger.Fatal("six") // want `^main exits in 10 places`
	case 7:
		logger.Fatalf("%d", 7) // want `^main exits in 10 places`
	case 8:
		logger.Fatalln("eight") // want `^main exits in 10 places`
	default:
		cobra.CheckErr(os.ErrInvalid) // want `^main exits in 10 places`
	}
}
```

Create `analyzers/mainexit/testdata/a/cmd/lookalike/main.go`:

```go
// Command lookalike exits once; its other calls only share an exit
// function's name.
package main

import (
	"log"
	"os"
)

type logger struct{}

func (logger) Fatal(v ...any) {}

// Exit is not os.Exit.
func Exit(code int) {}

func main() {
	var l logger
	l.Fatal("not a log.Logger")
	Exit(1)
	log.Print("not fatal")
	os.Exit(1)
}
```

Create `analyzers/mainexit/testdata/a/cmd/notcobra/main.go`:

```go
// Command notcobra imports cobra, but the Execute it calls is its own type's
// method, not a cobra.Command's.
package main

import (
	"os"

	"github.com/spf13/cobra"
)

type app struct{}

func (app) Execute() error { return nil }

func main() {
	if err := (app{}).Execute(); err != nil {
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	return &cobra.Command{Use: "notcobra"}
}
```

Create `analyzers/mainexit/testdata/a/cmd/othercode/main.go`:

```go
// Command othercode executes in main but takes the exit code from another
// package's function, whose decoding cannot be seen, so it is skipped.
package main

import (
	"os"

	"github.com/spf13/cobra"

	"a/internal/cli"
)

func main() {
	if err := newRootCmd().Execute(); err != nil {
		os.Exit(cli.Code(err))
	}
}

func newRootCmd() *cobra.Command {
	return &cobra.Command{Use: "othercode"}
}
```

Create `analyzers/mainexit/testdata/a/cmd/outside/main.go`:

```go
// Command outside exits only outside func main, which revive's deep-exit
// reports, so mainexit does not.
package main

import (
	"errors"
	"log"
	"os"
)

func init() {
	if os.Getenv("BAD") != "" {
		os.Exit(2)
	}
}

func main() {
	check(load())
	check(save())
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func load() error { return nil }

func save() error { return errors.New("save") }

type cli struct{}

// main is a method, not the program's func main.
func (cli) main() {
	os.Exit(1)
	os.Exit(2)
}
```

Create `analyzers/mainexit/testdata/a/cmd/recursive/main.go`:

```go
// Command recursive calls main from main; its exit is still reported once.
package main

import (
	"os"

	"github.com/spf13/cobra"
)

func main() {
	if len(os.Args) > 5 {
		os.Args = os.Args[1:]
		main()
		return
	}
	if err := newRootCmd().Execute(); err != nil {
		os.Exit(1) // want `^every Execute error exits with the same code`
	}
}

func newRootCmd() *cobra.Command {
	return &cobra.Command{Use: "recursive"}
}
```

Create `analyzers/mainexit/testdata/a/cmd/server/main.go`:

```go
// Command server exits 1 for every Execute error: diyddns-server's shape.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	if err := rootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "server:", err)
		os.Exit(1) // want `^every Execute error exits with the same code; decode it once with errors\.As or errors\.Is so usage errors exit 2 \(go-standards §6\.3\)$`
	}
}

func rootCmd() *cobra.Command {
	return &cobra.Command{Use: "server"}
}
```

Create `analyzers/mainexit/testdata/a/cmd/twice/main.go`:

```go
// Command twice exits in two places in main, the UP-49 shape.
package main

import (
	"errors"
	"os"
)

func main() {
	if len(os.Args) > 2 {
		os.Exit(2)
	}
	if err := run(os.Args[1:]); err != nil {
		os.Exit(1) // want `^main exits in 2 places; exit once: have run\(\) return an error and call os\.Exit at the end of main \(Uber: exit once\)$`
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("missing argument")
	}
	return nil
}
```

Create `analyzers/mainexit/testdata/a/go.mod`:

```
module a

go 1.27

require github.com/spf13/cobra v0.0.0

replace github.com/spf13/cobra => ../cobra
```

Create `analyzers/mainexit/testdata/a/internal/cli/cli.go`:

```go
// Package cli builds and runs a command for another package's main.
package cli

import (
	"errors"

	"github.com/spf13/cobra"
)

var errUsage = errors.New("usage")

// Root returns the root command.
func Root() *cobra.Command { return &cobra.Command{Use: "cli"} }

// Execute runs the root command and returns the exit code.
func Execute() int { return Code(Root().Execute()) }

// Code maps err to an exit code.
func Code(err error) int {
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errUsage):
		return 2
	default:
		return 1
	}
}
```

Create `analyzers/mainexit/testdata/cobra/cobra.go`:

```go
// Package cobra is a minimal stub of github.com/spf13/cobra for tests.
package cobra

import "context"

// Command mirrors the cobra.Command members the fixtures use.
type Command struct {
	Use string
}

func (c *Command) Execute() error { return nil }

func (c *Command) ExecuteC() (*Command, error) { return c, nil }

func (c *Command) ExecuteContext(ctx context.Context) error { return nil }

// CheckErr prints msg and exits with code 1 when msg is not nil.
func CheckErr(msg any) {}
```

Create `analyzers/mainexit/testdata/cobra/go.mod`:

```
module github.com/spf13/cobra

go 1.27
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy go test -count=1 ./analyzers/mainexit
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/analyzers/mainexit [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/mainexit: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a/analyzers/mainexit
```

- [ ] **Step 3: Implement.** `cobraident.Path`, the analyzer and the `All()` line.

Create `analyzers/mainexit/doc.go`:

```go
// Package mainexit reports a func main that exits in more than one place
// (Uber: exit once), and a cobra main whose every Execute error exits with
// the same code instead of being decoded once with errors.As or errors.Is
// (go-standards §6.3; Phase 5 design §6.6).
//
// Exits outside func main are left to revive's deep-exit. It does not check
// _test.go files.
package mainexit
```

Create `analyzers/mainexit/mainexit.go`:

```go
package mainexit

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/cobraident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports a func main that exits in more than one place, and a
// cobra main that exits every Execute error with the same code.
var Analyzer = &analysis.Analyzer{
	Name: "mainexit",
	Doc:  "reports a func main that exits more than once, or exits every cobra Execute error with the same code (Uber: exit once; go-standards §6.3)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-mainexit",
	Run:  run,
}

type checker struct {
	pass  *analysis.Pass
	decls map[*types.Func]*ast.FuncDecl // the package's functions, test files excluded
}

func run(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Name() != "main" {
		return nil, nil
	}
	c := &checker{pass: pass, decls: cobraident.FuncDecls(pass, scope.Files(pass, false))}
	fn, ok := pass.Pkg.Scope().Lookup("main").(*types.Func)
	if !ok || c.decls[fn] == nil {
		return nil, nil
	}
	main := c.decls[fn]
	c.exitOnce(main)
	if slices.ContainsFunc(pass.Pkg.Imports(), func(p *types.Package) bool { return p.Path() == cobraident.Path }) {
		c.decodeOnce(main)
	}
	return nil, nil
}

// exitOnce reports every exit call in main after the first in source order,
// function literals included.
func (c *checker) exitOnce(main *ast.FuncDecl) {
	exits := c.calls(main.Body, isExit)
	if len(exits) < 2 {
		return
	}
	for _, call := range exits[1:] {
		c.pass.Reportf(call.Pos(), "main exits in %d places; exit once: have run() return an error and call os.Exit at the end of main (Uber: exit once)", len(exits))
	}
}

// decodeOnce reports each os.Exit call, in main or in a same-package
// function main calls directly, whose unit (main and that function) leaves a
// cobra Execute error undecoded. An exit with a constant code above 2 is a
// documented extra code (D159) and is not reported.
func (c *checker) decodeOnce(main *ast.FuncDecl) {
	info := c.pass.TypesInfo
	for _, fn := range c.withCallees(main) {
		unit := []*ast.FuncDecl{main}
		if fn != main {
			unit = append(unit, fn)
		}
		if !c.undecoded(unit) {
			continue
		}
		for _, call := range c.calls(fn.Body, isOSExit) {
			if v := info.Types[call.Args[0]].Value; v != nil && constant.Compare(v, token.GTR, constant.MakeInt64(2)) {
				continue
			}
			c.pass.Reportf(call.Pos(), "every Execute error exits with the same code; decode it once with errors.As or errors.Is so usage errors exit 2 (go-standards §6.3)")
		}
	}
}

// undecoded reports whether unit executes a cobra command and exits without
// decoding the error. The decoders are unit and every same-package function
// called inside an os.Exit argument in unit, so os.Exit(exitCode(err)) is
// judged by exitCode's body. undecoded holds when a decoder calls Execute,
// ExecuteC or ExecuteContext on a *cobra.Command, no decoder calls
// errors.Is, errors.As or errors.AsType, and no os.Exit argument in unit
// calls another package's function, whose decoding cannot be seen.
func (c *checker) undecoded(unit []*ast.FuncDecl) bool {
	decoders := slices.Clone(unit)
	for _, fn := range unit {
		for _, exit := range c.calls(fn.Body, isOSExit) {
			for _, call := range c.calls(exit.Args[0], anyCall) {
				callee, ok := typeutil.Callee(c.pass.TypesInfo, call).(*types.Func)
				if !ok {
					continue
				}
				if callee.Pkg() != nil && callee.Pkg() != c.pass.Pkg {
					return false
				}
				if d := c.decls[callee]; d != nil && !slices.Contains(decoders, d) {
					decoders = append(decoders, d)
				}
			}
		}
	}
	has := func(match func(*types.Info, *ast.CallExpr) bool) bool {
		return slices.ContainsFunc(decoders, func(d *ast.FuncDecl) bool { return len(c.calls(d.Body, match)) > 0 })
	}
	return has(isExecute) && !has(isDecode)
}

// withCallees returns main, then the same-package functions main calls
// directly, function literals included, each once, in source order.
func (c *checker) withCallees(main *ast.FuncDecl) []*ast.FuncDecl {
	found := []*ast.FuncDecl{main}
	for _, call := range c.calls(main.Body, anyCall) {
		fn, ok := typeutil.Callee(c.pass.TypesInfo, call).(*types.Func)
		if d := c.decls[fn]; ok && d != nil && !slices.Contains(found, d) {
			found = append(found, d)
		}
	}
	return found
}

// calls returns the calls in n that match, function literals included, in
// source order.
func (c *checker) calls(n ast.Node, match func(*types.Info, *ast.CallExpr) bool) []*ast.CallExpr {
	var found []*ast.CallExpr
	ast.Inspect(n, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && match(c.pass.TypesInfo, call) {
			found = append(found, call)
		}
		return true
	})
	return found
}

func anyCall(*types.Info, *ast.CallExpr) bool { return true }

func isOSExit(info *types.Info, call *ast.CallExpr) bool {
	return objident.PkgFunc(info, call, "os") == "Exit"
}

// isExit reports whether call ends the process: os.Exit, syscall.Exit,
// log.Fatal*, (*log.Logger).Fatal* or cobra.CheckErr.
func isExit(info *types.Info, call *ast.CallExpr) bool {
	if isOSExit(info, call) || objident.PkgFunc(info, call, "syscall") == "Exit" ||
		objident.PkgFunc(info, call, cobraident.Path) == "CheckErr" || isFatal(objident.PkgFunc(info, call, "log")) {
		return true
	}
	fn := typeutil.StaticCallee(info, call)
	if fn == nil || !isFatal(fn.Name()) {
		return false
	}
	recv := fn.Signature().Recv()
	return recv != nil && typeident.IsOrPtr(recv.Type(), "log", "Logger")
}

func isFatal(name string) bool {
	return name == "Fatal" || name == "Fatalf" || name == "Fatalln"
}

// isExecute reports whether call is Execute, ExecuteC or ExecuteContext on a
// cobra command.
func isExecute(info *types.Info, call *ast.CallExpr) bool {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil {
		return false
	}
	switch fn.Name() {
	case "Execute", "ExecuteC", "ExecuteContext":
		recv := fn.Signature().Recv()
		return recv != nil && cobraident.IsCommand(recv.Type())
	}
	return false
}

// isDecode reports whether call is errors.Is, errors.As or errors.AsType.
func isDecode(info *types.Info, call *ast.CallExpr) bool {
	switch objident.PkgFunc(info, call, "errors") {
	case "Is", "As", "AsType":
		return true
	}
	return false
}
```

In `internal/cobraident/cobraident.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
// IsCommand reports whether t is cobra.Command or *cobra.Command.
func IsCommand(t types.Type) bool {
	return typeident.IsOrPtr(t, "github.com/spf13/cobra", "Command")
```

with

```go
// Path is cobra's import path.
const Path = "github.com/spf13/cobra"

// IsCommand reports whether t is cobra.Command or *cobra.Command.
func IsCommand(t types.Type) bool {
	return typeident.IsOrPtr(t, Path, "Command")
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/logandreturn"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/logandreturn"
	"github.com/jacaudi/tricorder/analyzers/mainexit"
```

Replacement 2 of 2. Replace

```go
		logandreturn.Analyzer,
```

with

```go
		logandreturn.Analyzer,
		mainexit.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy go test -count=1 ./analyzers/mainexit
```

Expected:

```
ok  	github.com/jacaudi/tricorder/analyzers/mainexit
```

- [ ] **Step 5: Add the `current/` case, the golden line and the RULES.md rows.** The `current/` case is a `package main` at `e2e/testdata/current/cmd/mainexit/main.go`, laid out like `cmd/tool/main.go`, declaring `version`, `commit` and `date` so `versionvars` stays silent (design §12.1).

In `RULES.md`, make these 3 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 3. Replace

```markdown
| <a id="tr-logandreturn"></a>TR-logandreturn | Error passed to a logging call (`log`, `log/slog`, zap, logr, logrus, zerolog, klog; not `Fatal*`, `Panic*`, `Exit*`, `New*`, `Set*`, `With*`, `Default*`; `t.Log` is not a logger) and returned by a later `return` in the same statement list, as itself, a `fmt.Errorf` / `errors.Join` argument or a composite-literal value, with no assignment between | U#handle-errors-once, GB#logging-errors; samber/cc-skills-golang `error-handling ref :14`; D170; Phase 5 design §6.2 | tricorder `logandreturn` | ENFORCED | P5 |
```

with

```markdown
| <a id="tr-logandreturn"></a>TR-logandreturn | Error passed to a logging call (`log`, `log/slog`, zap, logr, logrus, zerolog, klog; not `Fatal*`, `Panic*`, `Exit*`, `New*`, `Set*`, `With*`, `Default*`; `t.Log` is not a logger) and returned by a later `return` in the same statement list, as itself, a `fmt.Errorf` / `errors.Join` argument or a composite-literal value, with no assignment between | U#handle-errors-once, GB#logging-errors; samber/cc-skills-golang `error-handling ref :14`; D170; Phase 5 design §6.2 | tricorder `logandreturn` | ENFORCED | P5 |
| <a id="tr-mainexit"></a>TR-mainexit | `os.Exit`, `syscall.Exit`, `log.Fatal*` or `cobra.CheckErr` more than once in `func main`; in a cobra `main`, an `os.Exit` (in `main` or a function it calls directly) that gives every `Execute` error the same code, with no `errors.Is`/`errors.As`/`errors.AsType` in `main`, that function or a same-package exit-code function (codes above 2 allowed) | U#exit-once; go-standards §6.3; D159; Phase 5 design §6.6 | tricorder `mainexit` | ENFORCED | P5 |
```

Replacement 2 of 3. Replace

```markdown
| SR-6 | Cobra handlers write through `cmd.OutOrStdout()`/`ErrOrStderr()`; root sets `SilenceUsage`; exit-code contract 0/1/2 via a typed error decoded once in `main` | samber/cc-skills-golang `cobra SKILL.md:74,130; cli SKILL.md:151` | tricorder `cobraout` — missing: the 0/1/2 exit-code contract decoded once in `main` (P5) | PARTIAL | P5 |
```

with

```markdown
| SR-6 | Cobra handlers write through `cmd.OutOrStdout()`/`ErrOrStderr()`; root sets `SilenceUsage`; exit-code contract 0/1/2 via a typed error decoded once in `main` | samber/cc-skills-golang `cobra SKILL.md:74,130; cli SKILL.md:151` | tricorder `cobraout`, `mainexit` (the `Execute` error decoded once in `main` with `errors.As`/`Is`; codes above 2 allowed, D159) | ENFORCED | P5 |
```

Replacement 3 of 3. Replace

```markdown
| UP-49 | `os.Exit` / `log.Fatal*` only in `main()`, and at most once there (the `run()` pattern) | U#exit-in-main, U#exit-once | revive `deep-exit` — missing: exit once in `main` (P5) | PARTIAL | P5 |
```

with

```markdown
| UP-49 | `os.Exit` / `log.Fatal*` only in `main()`, and at most once there (the `run()` pattern) | U#exit-in-main, U#exit-once | revive `deep-exit`; tricorder `mainexit` (exit once in `main`) | ENFORCED | P5 |
```

Create `e2e/testdata/current/cmd/mainexit/main.go`:

```go
package main

import "os"

var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

func main() {
	_, _, _ = version, commit, date
	if len(os.Args) > 2 {
		os.Exit(2)
	}
	os.Exit(1)
}
```

Replace the whole of `e2e/testdata/current/expected.txt` with:

```
appendclone: appendclone.go:5
assertreuse: assertreuse_test.go:12
benchloop: gated_test.go:12
benchloop: gated_test.go:6
buildererr: buildererr.go:13
chandir: chan.go:3
clearloop: clearloop.go:5
cmpor: cmpor.go:5
cobractx: cobractx.go:15
cobrahelp: cobra.go:6
cobrahelp: cobrahelp.go:8
cobraout: cobraout.go:15
cobraout: cobraout.go:22
cobrarune: cobra.go:8
cobravar: cobravar.go:5
ctxname: ctx.go:5
ctxname: ctx.go:9
deletefunc: deletefunc.go:5
enumstringer: enum.go:4
enumtext: enum.go:4
enumtext: enumtext.go:4
errstrcmp: errstrcmp.go:5
errunwrap: errunwrap.go:4
fatalloop: fatalloop_test.go:8
flagname: flagname.go:7
httptimeout: net.go:9
integtag: x_integration_test.go:1
libpanic: libpanic.go:5
logandreturn: logandreturn.go:11
mainexit: cmd/mainexit/main.go:16
minmaxloop: minmaxloop.go:5
mustcall: mustcall.go:6
newval: gated.go:20
newval: gated.go:7
nogoinctor: ctor.go:8
oncefunc: oncefunc.go:12
optionstyle: optionstyle.go:9
persistflag: persistflag.go:7
reverseloop: reverseloop.go:5
secretfield: secretfield.go:6
sliceindex: sliceindex.go:5
sortedkeys: sortedkeys.go:8
sprintfbytes: gated.go:11
sprintfbytes: gated.go:15
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
testifymix: testifymix_test.go:12
testpanic: testpanic_test.go:7
testrelpath: testrelpath_test.go:9
tlsfloor: net.go:10
typednilerr: typednilerr.go:16
versionvars: cmd/tool/main.go:3
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -221,0 +222 @@ tricorder/logandreturn up044/up044.go:13
+tricorder/mainexit up049/cmd/up049/main.go:14
```

then `229 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy mkdir -p /tmp/go-tricorder-phase5a
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5a/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy bash /tmp/go-tricorder-phase5a/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a /tmp/go-tricorder-phase5a/churn-out mainexit
```

Expected: `stormglass … mainexit=0`, `fleet-cli … mainexit=0`, `diyddns … mainexit=2`. Design §4.2: 0/0/2, diyddns `cmd/diyddns-server/main.go:29` and `cmd/diyddns-client/main.go:12`.

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy git add RULES.md analyzers/mainexit/doc.go analyzers/mainexit/mainexit.go analyzers/mainexit/mainexit_test.go analyzers/mainexit/testdata e2e/testdata/current/cmd/mainexit/main.go e2e/testdata/current/expected.txt e2e/testdata/upstream/expected.txt internal/cobraident/cobraident.go tricorder.go
rtk proxy git commit -m "feat(mainexit): report a main that exits more than once or never decodes its error" -m "Phase 5 design §6.6 (UP-49, SR-6; D159): in package main, every exit call (os.Exit, syscall.Exit, log.Fatal*, (*log.Logger).Fatal*, cobra.CheckErr) in func main after the first is reported; and in a cobra main whose Execute error reaches os.Exit with no errors.Is/As/AsType decoding in main, the exiting function or the same-package functions in the exit argument, the os.Exit is reported. Codes above 2 and exits behind other-package calls are skipped." -m "cobraident exports Path, cobra's import path, now used by IsCommand and mainexit (DRY: one external contract). RULES.md: TR-mainexit, UP-49 and SR-6 ENFORCED. The upstream golden gains mainexit up049/cmd/up049/main.go:14 (229 lines). Churn: stormglass 0, fleet-cli 0, diyddns 2." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(mainexit): report a main that exits more than once or never decodes its error`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 8: `libloglevel` (design §6.7; GS-27)

**Files:**
- Create: `analyzers/libloglevel/doc.go`, `analyzers/libloglevel/libloglevel.go`, `analyzers/libloglevel/libloglevel_test.go`, `analyzers/libloglevel/testdata/a/a.go`, `analyzers/libloglevel/testdata/a/a_test.go`, `analyzers/libloglevel/testdata/a/cmd/root.go`, `analyzers/libloglevel/testdata/a/cmdutil/cmdutil.go`, `analyzers/libloglevel/testdata/a/gen.go`, `analyzers/libloglevel/testdata/a/go.mod`, `analyzers/libloglevel/testdata/a/subcmd/subcmd.go`, `analyzers/libloglevel/testdata/a/tools/gen/main.go`, `analyzers/libloglevel/testdata/cmd/lib/cmd/serve/serve.go`, `analyzers/libloglevel/testdata/cmd/lib/go.mod`, `analyzers/libloglevel/testdata/cmd/lib/lib.go`, `e2e/testdata/current/libloglevel.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `typeutil.Callee`, `exprident.Print`, `scope.Files`.
- Produces: `libloglevel.Analyzer`.

- [ ] **Step 1: Write the failing tests.** A second test module, `testdata/cmd/lib` (module `example.com/cmd/lib`), pins that the `cmd` boundary is module-relative (Plan-level ruling 37).

Create `analyzers/libloglevel/libloglevel_test.go`:

```go
package libloglevel_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/libloglevel"
)

func TestLibloglevel(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), libloglevel.Analyzer, "./...")
}

// TestLibloglevelCheckoutUnderCmd runs on a module checked out under a cmd
// directory, with cmd in its module path: only a cmd directory inside the
// module counts.
func TestLibloglevelCheckoutUnderCmd(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "cmd", "lib"), libloglevel.Analyzer, "./...")
}
```

Create `analyzers/libloglevel/testdata/a/a.go`:

```go
package a

import (
	"context"
	"log/slog"
)

const LevelNotice = slog.Level(2)

func Levels(ctx context.Context, logger *slog.Logger) {
	slog.Log(ctx, slog.LevelInfo, "started")                        // want `^library code logs at Info via slog\.Log; return the error, or log at Debug, and let the caller decide \(go-standards §7\)$`
	slog.LogAttrs(ctx, slog.LevelWarn, "slow", slog.Int("ms", 900)) // want `^library code logs at Warn via slog\.LogAttrs;`
	logger.Log(ctx, slog.LevelError, "failed")                      // want `^library code logs at Error via logger\.Log;`
	logger.LogAttrs(ctx, slog.LevelError+4, "fatal")                // want `^library code logs at 12 via logger\.LogAttrs;`
	logger.Log(ctx, LevelNotice, "notice")                          // want `^library code logs at 2 via logger\.Log;`
	logger.Log(ctx, 8, "untyped constant")                          // want `^library code logs at Error via logger\.Log;`
	logger.With("k", "v").Log(ctx, slog.LevelInfo+1, "derived")     // want `^library code logs at 1 via logger\.With\("k", "v"\)\.Log;`
	(logger.Log)(ctx, slog.LevelWarn, "parenthesized")              // want `^library code logs at Warn via \(logger\.Log\);`
	slog.Default().LogAttrs(ctx, slog.LevelInfo, "default logger")  // want `^library code logs at Info via slog\.Default\(\)\.LogAttrs;`
	slog.Log(ctx, slog.LevelDebug, "debug")                         // Debug is allowed.
	slog.Log(ctx, slog.LevelInfo-1, "below info")                   // Below Info is allowed.
	logger.LogAttrs(ctx, slog.LevelDebug, "debug")                  // Debug is allowed.
}

type Service struct {
	*slog.Logger
}

func (s Service) Run(ctx context.Context) {
	s.Log(ctx, slog.LevelWarn, "promoted") // want `^library code logs at Warn via s\.Log;`
}

func Runtime(ctx context.Context, logger *slog.Logger, level slog.Level) {
	logger.Log(ctx, level, "the caller picks the level")
	slog.Log(ctx, level, "the caller picks the level")
}

// Not slog's Log.

type fakeLogger struct{}

func (fakeLogger) Log(context.Context, slog.Level, string) {}

func Log(context.Context, slog.Level, string) {}

func Others(ctx context.Context, l fakeLogger) {
	l.Log(ctx, slog.LevelError, "a different Log method")
	Log(ctx, slog.LevelError, "a different Log function")
	slog.Info("forbidigo reports this one")
	slog.Default().Error("and this one")
}
```

Create `analyzers/libloglevel/testdata/a/a_test.go`:

```go
package a

import (
	"context"
	"log/slog"
	"testing"
)

// Tests are not library code (design D173).
func TestLog(t *testing.T) {
	slog.Log(t.Context(), slog.LevelError, "in a test")
	helper(t.Context())
}

func helper(ctx context.Context) { slog.Log(ctx, slog.LevelWarn, "in a test helper") }
```

Create `analyzers/libloglevel/testdata/a/cmd/root.go`:

```go
// Package cmd is a Cobra-style command package: under cmd/, like forbidigo's
// exclusion, so not library code.
package cmd

import (
	"context"
	"log/slog"
)

func Execute(ctx context.Context) {
	slog.Log(ctx, slog.LevelInfo, "starting")
}
```

Create `analyzers/libloglevel/testdata/a/cmdutil/cmdutil.go`:

```go
// Package cmdutil is library code: cmdutil/ is not a cmd/ directory.
package cmdutil

import (
	"context"
	"log/slog"
)

func Report(ctx context.Context) {
	slog.Log(ctx, slog.LevelWarn, "warned") // want `^library code logs at Warn via slog\.Log;`
}
```

Create `analyzers/libloglevel/testdata/a/gen.go`:

```go
// Code generated by hand for this test. DO NOT EDIT.

package a

import (
	"context"
	"log/slog"
)

func generated(ctx context.Context) { slog.Log(ctx, slog.LevelError, "generated") }
```

Create `analyzers/libloglevel/testdata/a/go.mod`:

```
module a

go 1.27
```

Create `analyzers/libloglevel/testdata/a/subcmd/subcmd.go`:

```go
// Package subcmd is library code: subcmd/ is not a cmd/ directory.
package subcmd

import (
	"context"
	"log/slog"
)

func Report(ctx context.Context) {
	slog.Log(ctx, slog.LevelError, "failed") // want `^library code logs at Error via slog\.Log;`
}
```

Create `analyzers/libloglevel/testdata/a/tools/gen/main.go`:

```go
// Command gen is package main outside cmd/: a binary, so not library code.
package main

import (
	"context"
	"log/slog"
)

func main() {
	slog.Log(context.Background(), slog.LevelInfo, "generated")
}
```

Create `analyzers/libloglevel/testdata/cmd/lib/cmd/serve/serve.go`:

```go
// Package serve sits in the module's cmd/ directory, so it is not library
// code.
package serve

import (
	"context"
	"log/slog"
)

func Run(ctx context.Context) {
	slog.Log(ctx, slog.LevelInfo, "serving")
}
```

Create `analyzers/libloglevel/testdata/cmd/lib/go.mod`:

```
module example.com/cmd/lib

go 1.27
```

Create `analyzers/libloglevel/testdata/cmd/lib/lib.go`:

```go
// Package lib is library code in a module checked out under a directory named
// cmd, whose module path has a cmd element too: neither is a cmd directory of
// the module, so the package is checked.
package lib

import (
	"context"
	"log/slog"
)

func Report(ctx context.Context) {
	slog.Log(ctx, slog.LevelWarn, "warned") // want `^library code logs at Warn via slog\.Log;`
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy go test -count=1 ./analyzers/libloglevel
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/analyzers/libloglevel [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/libloglevel: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a/analyzers/libloglevel
```

- [ ] **Step 3: Implement.** The analyzer and the `All()` line.

Create `analyzers/libloglevel/doc.go`:

```go
// Package libloglevel reports library code that logs at Info or above
// through slog's Log and LogAttrs, which take the level as an argument
// (go-standards §7). forbidigo reports slog.Info, Warn and Error by name.
//
// Package main, packages in a cmd/ directory of their module and _test.go
// files are not library code and are not checked.
package libloglevel
```

Create `analyzers/libloglevel/libloglevel.go`:

```go
package libloglevel

import (
	"go/ast"
	"go/constant"
	"go/types"
	"log/slog"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports slog Log and LogAttrs calls at a constant level of Info or
// above in library code.
var Analyzer = &analysis.Analyzer{
	Name: "libloglevel",
	Doc:  "reports library code that logs at Info or above through slog's Log or LogAttrs (go-standards §7)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-libloglevel",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Name() == "main" || underCmd(pass) {
		return nil, nil
	}
	for _, f := range scope.Files(pass, false) {
		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if level, ok := infoLevel(pass.TypesInfo, call); ok {
					pass.Reportf(call.Pos(), "library code logs at %s via %s; return the error, or log at Debug, and let the caller decide (go-standards §7)", level, exprident.Print(call.Fun))
				}
			}
			return true
		})
	}
	return nil, nil
}

// underCmd reports whether the package is in a cmd directory of its module:
// a cmd segment in its import path below the module path, or anywhere in the
// import path when the module is unknown. For a module at the repo root this
// is forbidigo's (^|/)cmd/ exclusion for the same rule (GS-27), which
// golangci-lint applies to repo-relative paths, wherever the repo is checked
// out.
func underCmd(pass *analysis.Pass) bool {
	path := pass.Pkg.Path()
	if m := pass.Module; m != nil {
		if path == m.Path {
			path = ""
		}
		path = strings.TrimPrefix(path, m.Path+"/")
	}
	return slices.Contains(strings.Split(path, "/"), "cmd")
}

// infoLevel returns the level call logs at, printed as Info, Warn, Error or
// the number, when call is slog.Log, slog.LogAttrs, (*slog.Logger).Log or
// (*slog.Logger).LogAttrs with a constant level of slog.LevelInfo or above.
func infoLevel(info *types.Info, call *ast.CallExpr) (string, bool) {
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok || len(call.Args) < 2 {
		return "", false
	}
	switch fn.FullName() {
	case "log/slog.Log", "log/slog.LogAttrs", "(*log/slog.Logger).Log", "(*log/slog.Logger).LogAttrs":
	default:
		return "", false
	}
	v := info.Types[call.Args[1]].Value
	if v == nil {
		return "", false
	}
	n, ok := constant.Int64Val(constant.ToInt(v))
	if !ok || n < int64(slog.LevelInfo) {
		return "", false
	}
	switch n {
	case int64(slog.LevelInfo):
		return "Info", true
	case int64(slog.LevelWarn):
		return "Warn", true
	case int64(slog.LevelError):
		return "Error", true
	}
	return strconv.FormatInt(n, 10), true
}
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/integtag"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/integtag"
	"github.com/jacaudi/tricorder/analyzers/libloglevel"
```

Replacement 2 of 2. Replace

```go
		integtag.Analyzer,
```

with

```go
		integtag.Analyzer,
		libloglevel.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy go test -count=1 ./analyzers/libloglevel
```

Expected:

```
ok  	github.com/jacaudi/tricorder/analyzers/libloglevel
```

- [ ] **Step 5: Add the `current/` case and the RULES.md rows.** 

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-integtag"></a>TR-integtag | `_integration_test.go` file whose `//go:build` line does not require the `integration` tag (a legacy `// +build` line alone is reported: go-standards §8.1 requires the `//go:build` form) | go-standards §8.1; Phase 3 design §7.1 | tricorder `integtag` | ENFORCED | P3 |
```

with

```markdown
| <a id="tr-integtag"></a>TR-integtag | `_integration_test.go` file whose `//go:build` line does not require the `integration` tag (a legacy `// +build` line alone is reported: go-standards §8.1 requires the `//go:build` form) | go-standards §8.1; Phase 3 design §7.1 | tricorder `integtag` | ENFORCED | P3 |
| <a id="tr-libloglevel"></a>TR-libloglevel | `slog.Log` / `slog.LogAttrs` / `(*slog.Logger).Log` / `LogAttrs` at a constant level ≥ `slog.LevelInfo` in library code: not package `main`, not in a `cmd/` directory of its module (forbidigo's boundary for the same rule, wherever the repo is checked out), not `_test.go` | go-standards §7; D173, D179; Phase 5 design §6.7 | tricorder `libloglevel` | ENFORCED | P5 |
```

Replacement 2 of 2. Replace

```markdown
| GS-27 | Library code doesn't log at Info or above | go-standards §7 | forbidigo `^slog\.(Info\\|Warn\\|Error)(Context)?$` and `^slog\.Logger\.…`, with `cmd/` excluded | PARTIAL | P5 |
```

with

```markdown
| GS-27 | Library code doesn't log at Info or above | go-standards §7 | forbidigo `^slog\.(Info\\|Warn\\|Error)(Context)?$` and `^slog\.Logger\.…`, with `cmd/` excluded; tricorder `libloglevel` (`Log`/`LogAttrs` at a constant level ≥ Info outside package `main`) | ENFORCED | P5 |
```

Replace the whole of `e2e/testdata/current/expected.txt` with:

```
appendclone: appendclone.go:5
assertreuse: assertreuse_test.go:12
benchloop: gated_test.go:12
benchloop: gated_test.go:6
buildererr: buildererr.go:13
chandir: chan.go:3
clearloop: clearloop.go:5
cmpor: cmpor.go:5
cobractx: cobractx.go:15
cobrahelp: cobra.go:6
cobrahelp: cobrahelp.go:8
cobraout: cobraout.go:15
cobraout: cobraout.go:22
cobrarune: cobra.go:8
cobravar: cobravar.go:5
ctxname: ctx.go:5
ctxname: ctx.go:9
deletefunc: deletefunc.go:5
enumstringer: enum.go:4
enumtext: enum.go:4
enumtext: enumtext.go:4
errstrcmp: errstrcmp.go:5
errunwrap: errunwrap.go:4
fatalloop: fatalloop_test.go:8
flagname: flagname.go:7
httptimeout: net.go:9
integtag: x_integration_test.go:1
libloglevel: libloglevel.go:9
libpanic: libpanic.go:5
logandreturn: logandreturn.go:11
mainexit: cmd/mainexit/main.go:16
minmaxloop: minmaxloop.go:5
mustcall: mustcall.go:6
newval: gated.go:20
newval: gated.go:7
nogoinctor: ctor.go:8
oncefunc: oncefunc.go:12
optionstyle: optionstyle.go:9
persistflag: persistflag.go:7
reverseloop: reverseloop.go:5
secretfield: secretfield.go:6
sliceindex: sliceindex.go:5
sortedkeys: sortedkeys.go:8
sprintfbytes: gated.go:11
sprintfbytes: gated.go:15
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
testifymix: testifymix_test.go:12
testpanic: testpanic_test.go:7
testrelpath: testrelpath_test.go:9
tlsfloor: net.go:10
typednilerr: typednilerr.go:16
versionvars: cmd/tool/main.go:3
```

Create `e2e/testdata/current/libloglevel.go`:

```go
package fixture

import (
	"context"
	"log/slog"
)

func retry(ctx context.Context, logger *slog.Logger) {
	logger.Log(ctx, slog.LevelWarn, "retrying")
}
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then no diff output, then `229 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy mkdir -p /tmp/go-tricorder-phase5a
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5a/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy bash /tmp/go-tricorder-phase5a/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a /tmp/go-tricorder-phase5a/churn-out libloglevel
```

Expected: `stormglass … libloglevel=0`, `fleet-cli … libloglevel=0`, `diyddns … libloglevel=106`. Design §4.2: 0/0/106 (diyddns: 14 Info, 54 Warn, 38 Error); accepted churn, these are go-standards §7 violations.

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy git add RULES.md analyzers/libloglevel/doc.go analyzers/libloglevel/libloglevel.go analyzers/libloglevel/libloglevel_test.go analyzers/libloglevel/testdata e2e/testdata/current/expected.txt e2e/testdata/current/libloglevel.go tricorder.go
rtk proxy git commit -m "feat(libloglevel): report slog.Log and LogAttrs at Info or above in library code" -m "Phase 5 design §6.7 (GS-27; D179): outside package main and outside any cmd directory of the module, a call of slog.Log, slog.LogAttrs, (*slog.Logger).Log or (*slog.Logger).LogAttrs (by object) at a constant level of slog.LevelInfo or above is reported in non-test files. forbidigo's slog patterns stay. The cmd boundary is the import path below the module path, so it does not depend on where the repo is checked out." -m "RULES.md: TR-libloglevel and GS-27 ENFORCED. No upstream golden line (229 lines). Churn: stormglass 0, fleet-cli 0, diyddns 106." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(libloglevel): report slog.Log and LogAttrs at Info or above in library code`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 9: `errstring` (design §6.8; UP-34, UP-41, UP-42)

**Files:**
- Create: `analyzers/errstring/doc.go`, `analyzers/errstring/errstring.go`, `analyzers/errstring/errstring_test.go`, `analyzers/errstring/format.go`, `analyzers/errstring/format_test.go`, `analyzers/errstring/testdata/a/a_test.go`, `analyzers/errstring/testdata/a/filler.go`, `analyzers/errstring/testdata/a/go.mod`, `analyzers/errstring/testdata/a/placement.go`, `analyzers/errstring/testdata/a/question.go`, `e2e/testdata/current/errstring.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `constident.String`, `objident.PkgFunc`, `typeident.ImplementsError`, `scope.Files`.
- Produces: `errstring.Analyzer`, with its private format scanner.

- [ ] **Step 1: Write the failing tests.** The scanner has its own table test (`format_test.go`, package `errstring`).

Create `analyzers/errstring/errstring_test.go`:

```go
package errstring_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/errstring"
)

func TestErrstring(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), errstring.Analyzer, "./...")
}
```

Create `analyzers/errstring/format_test.go`:

```go
package errstring

import (
	"slices"
	"testing"
)

func TestScan(t *testing.T) {
	tests := []struct {
		format string
		nargs  int
		want   []verb
		wantOK bool
	}{
		{format: "", nargs: 0, wantOK: true},
		{format: "plain text", nargs: 0, wantOK: true},
		{format: "%d", nargs: 1, want: []verb{{r: 'd', arg: 0, end: 2}}, wantOK: true},
		{format: "100%%", nargs: 0, wantOK: true},
		{format: "%5%", nargs: 0, wantOK: true},
		{format: "%-+# 05.2f", nargs: 1, want: []verb{{r: 'f', arg: 0, end: 10}}, wantOK: true},
		{format: "%*d", nargs: 2, want: []verb{{r: 'd', arg: 1, end: 3}}, wantOK: true},
		{format: "%.*f %w", nargs: 3, want: []verb{{r: 'f', arg: 1, end: 4}, {r: 'w', arg: 2, end: 7}}, wantOK: true},
		{format: "%[2]d %[1]s", nargs: 2, want: []verb{{r: 'd', arg: 1, end: 5}, {r: 's', arg: 0, end: 11}}, wantOK: true},
		{format: "%[2]*[1]d", nargs: 2, want: []verb{{r: 'd', arg: 0, end: 9}}, wantOK: true},
		{format: "%[1]d", nargs: 2, want: []verb{{r: 'd', arg: 0, end: 5}}, wantOK: true},
		{format: "%[1]d %v", nargs: 2, want: []verb{{r: 'd', arg: 0, end: 5}, {r: 'v', arg: 1, end: 8}}, wantOK: true},
		{format: "é%w", nargs: 1, want: []verb{{r: 'w', arg: 0, end: 4}}, wantOK: true},
		{format: "%é", nargs: 1, want: []verb{{r: 'é', arg: 0, end: 3}}, wantOK: true},
		{format: "%d", nargs: 0},
		{format: "%d", nargs: 2},
		{format: "%*d", nargs: 1},
		{format: "%", nargs: 0},
		{format: "%-5", nargs: 1},
		{format: "%[0]d", nargs: 1},
		{format: "%[3]d", nargs: 2},
		{format: "%[x]d", nargs: 1},
		{format: "%[1d", nargs: 1},
		{format: "%[+1]d", nargs: 1},
	}
	for _, tt := range tests {
		got, ok := scan(tt.format, tt.nargs)
		if ok != tt.wantOK || !slices.Equal(got, tt.want) {
			t.Errorf("scan(%q, %d) = %v, %t; want %v, %t", tt.format, tt.nargs, got, ok, tt.want, tt.wantOK)
		}
	}
}
```

Create `analyzers/errstring/testdata/a/a_test.go`:

```go
package a

import (
	"errors"
	"fmt"
	"testing"
)

// Test files are checked too.
func TestWrap(t *testing.T) {
	err := fmt.Errorf("failed to set up: %w", errors.New("boom")) // want `^error wrap starts with "failed to"`
	t.Log(err)
}
```

Create `analyzers/errstring/testdata/a/filler.go`:

```go
package a

import (
	"errors"
	"fmt"
)

type codeError struct{}

func (codeError) Error() string { return "code" }

// Filler at the start of a wrap (UP-41): every prefix, after leading spaces
// and in any case, with %w or with %v of an error.
func filler(err error, ce codeError, name string) {
	_ = fmt.Errorf("failed to load config: %w", err)       // want `^error wrap starts with "failed to"; say what was being done \("load config: %w"\), since every layer would otherwise repeat "failed to" \(Uber: error wrapping\)$`
	_ = fmt.Errorf("failed reading %s: %w", name, err)     // want `^error wrap starts with "failed";`
	_ = fmt.Errorf("error saving config: %w", err)         // want `^error wrap starts with "error";`
	_ = fmt.Errorf("error: %w", err)                       // want `^error wrap starts with "error:";`
	_ = fmt.Errorf("err: %w", err)                         // want `^error wrap starts with "err:";`
	_ = fmt.Errorf("unable to dial %s: %w", name, err)     // want `^error wrap starts with "unable to";`
	_ = fmt.Errorf("could not open %s: %w", name, err)     // want `^error wrap starts with "could not";`
	_ = fmt.Errorf("  Failed To parse: %w", err)           // want `^error wrap starts with "Failed To";`
	_ = fmt.Errorf("ERROR: %w", err)                       // want `^error wrap starts with "ERROR:";`
	_ = fmt.Errorf("failed to load %s: %v", name, err)     // want `^error wrap starts with "failed to";`
	_ = fmt.Errorf("failed to load %s: %v", name, ce)      // want `^error wrap starts with "failed to";`
	_ = fmt.Errorf("failed to load %[2]s: %[1]v", ce, name) // want `^error wrap starts with "failed to";`
}

// No wrap, no filler, or a format the scanner cannot match to its operands.
func notFiller(err error, name string, args []any) {
	_ = fmt.Errorf("failed to load %s", name)
	_ = fmt.Errorf("failed to load: %v", name)
	_ = errors.New("failed to load config")
	_ = fmt.Errorf("errors in %s: %w", name, err)
	_ = fmt.Errorf("failedto: %w", err)
	_ = fmt.Errorf("load config: %w", err)
	_ = fmt.Errorf("failed to load %s: %w", err)
	_ = fmt.Errorf("failed to load: %w", err, name)
	_ = fmt.Errorf("failed to load %s: %w", args...)
	_ = fmt.Errorf("failed to load %[3]s: %w", name, err)
	_ = fmt.Errorf("failed to load %", err)
}
```

Create `analyzers/errstring/testdata/a/go.mod`:

```
module a

go 1.27
```

Create `analyzers/errstring/testdata/a/placement.go`:

```go
package a

import (
	"errors"
	"fmt"
	"io"
)

// ErrInvalid marks invalid input.
var ErrInvalid = errors.New("invalid input")

var holder struct{ err error }

// %w before the end of the format (UP-42): one diagnostic per call, however
// many %w come early.
func placement(err, other error, name string) {
	_ = fmt.Errorf("%w: run step", err)               // want `^%w is not at the end of the format; put the cause last \("<context>: %w"\) so the chain reads outer to inner \(Google best practices: placement of %w\)$`
	_ = fmt.Errorf("%w: %w", err, other)              // want `^%w is not at the end of the format`
	_ = fmt.Errorf("%w, %w: two causes", err, other)  // want `^%w is not at the end of the format`
	_ = fmt.Errorf("%[1]w: %[2]s", err, name)         // want `^%w is not at the end of the format`
	_ = fmt.Errorf("%-*d %w: padded", 3, 4, err)      // want `^%w is not at the end of the format`
	_ = fmt.Errorf("100%% of %w: done", err)          // want `^%w is not at the end of the format`
	_ = fmt.Errorf("%w: held", holder.err)            // want `^%w is not at the end of the format`
	_ = fmt.Errorf("%w: made here", errors.New("x"))  // want `^%w is not at the end of the format`
	_ = fmt.Errorf("%w: run step%v", ErrInvalid, err) // ErrInvalid is a sentinel; %v does not place
}

// A sentinel category first, the cause last, trailing spaces, explicit
// indexes, * operands and %%, and formats the scanner skips.
func placed(err, other error, name string) {
	_ = fmt.Errorf("%w: empty name %q", ErrInvalid, name)
	_ = fmt.Errorf("%w: short read", io.EOF)
	_ = fmt.Errorf("%w: %w", ErrInvalid, err)
	_ = fmt.Errorf("run step: %w  ", err)
	_ = fmt.Errorf("run %s: %w", name, err)
	_ = fmt.Errorf("%[2]s: %[1]w", err, name)
	_ = fmt.Errorf("%*d: %w", 3, 4, err)
	_ = fmt.Errorf("%.*f%%: %w", 2, 1.5, err)
	_ = fmt.Errorf("%w", err)
	_ = fmt.Errorf("%v: run step", err)
	_ = fmt.Errorf("%w: run %s", err)
	_ = fmt.Errorf("%[3]w: run", err)
	_ = fmt.Errorf("%[0]w: run", err)
	_ = fmt.Errorf("%[1w: run", err)
	_ = fmt.Errorf("%w: run %", err)
}

// A local named like a sentinel is not one.
func shadow(err error) {
	ErrInvalid := err
	_ = fmt.Errorf("%w: shadowed", ErrInvalid) // want `^%w is not at the end of the format`
}

// One call can break all three clauses, each its own diagnostic.
func all(err error) {
	_ = fmt.Errorf("failed to %w: why?", err) // want `^error string ends with "\?"` `^error wrap starts with "failed to"` `^%w is not at the end of the format`
}
```

Create `analyzers/errstring/testdata/a/question.go`:

```go
package a

import (
	"errors"
	"fmt"
)

const why = "why did it fail?"

// Trailing ? (UP-34), in errors.New and fmt.Errorf, whether or not the
// format parses.
func question(n int, msg string) {
	_ = errors.New("what went wrong?")    // want `^error string ends with "\?"; error strings end without punctuation, since they are wrapped into longer messages \(Go code review comments: error strings\)$`
	_ = fmt.Errorf("bad value %d?", n)    // want `^error string ends with "\?"`
	_ = errors.New(why)                   // want `^error string ends with "\?"`
	_ = fmt.Errorf("bad values %d %d?", n) // want `^error string ends with "\?"`
	_ = errors.New(msg + "?")
	_ = fmt.Errorf(msg)
}

// Endings that revive's error-strings and ST1005 own, closing brackets and
// quotes, and a ? that does not end the string.
func endings() {
	_ = errors.New("ends with a period.")
	_ = errors.New("ends with a colon:")
	_ = errors.New("ends with a bang!")
	_ = errors.New("ends with a newline\n")
	_ = errors.New("ends with a paren (why?)")
	_ = errors.New(`ends with a quote "why?"`)
	_ = errors.New("asks? then goes on")
	_ = errors.New("ends with a space? ")
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy go test -count=1 ./analyzers/errstring
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/analyzers/errstring [build failed]
FAIL
# github.com/jacaudi/tricorder/analyzers/errstring [github.com/jacaudi/tricorder/analyzers/errstring.test]
analyzers/errstring/format_test.go:12:12: undefined: verb
analyzers/errstring/format_test.go:17:36: undefined: verb
analyzers/errstring/format_test.go:20:44: undefined: verb
analyzers/errstring/format_test.go:21:37: undefined: verb
analyzers/errstring/format_test.go:22:41: undefined: verb
analyzers/errstring/format_test.go:23:45: undefined: verb
analyzers/errstring/format_test.go:24:43: undefined: verb
analyzers/errstring/format_test.go:25:39: undefined: verb
analyzers/errstring/format_test.go:26:42: undefined: verb
analyzers/errstring/format_test.go:27:38: undefined: verb
analyzers/errstring/format_test.go:27:38: too many errors
```

- [ ] **Step 3: Implement.** The scanner, the analyzer and the `All()` line.

Create `analyzers/errstring/doc.go`:

```go
// Package errstring reports three error-string faults in errors.New and
// fmt.Errorf calls with a constant format: a trailing "?" (Go code review
// comments: error strings), a wrap that starts with filler such as "failed
// to" (Uber: error wrapping), and a %w that is not at the end of the format
// (Google best practices: placement of %w), except a package-level sentinel
// wrapped as a category (Phase 5 design §6.8).
//
// Other trailing punctuation is left to revive's error-strings and
// staticcheck's ST1005. It checks _test.go files too.
package errstring
```

Create `analyzers/errstring/errstring.go`:

```go
package errstring

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/constident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports a constant error string that ends with "?", a wrap that
// starts with filler, and a %w that is not at the end of its format.
var Analyzer = &analysis.Analyzer{
	Name: "errstring",
	Doc:  `reports a constant error string ending in "?", a wrap starting with "failed to" or similar, and %w not at the end of the format (Go code review comments: error strings; Uber: error wrapping; Google best practices: placement of %w)`,
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-errstring",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				check(pass, call)
			}
			return true
		})
	}
	return nil, nil
}

// check reports the clauses errors.New(c) or fmt.Errorf(c, ...) breaks, for
// a constant c. The filler and placement clauses need the format's verbs
// matched to the call's operands, so they skip a format scan rejects and a
// call that spreads a slice into its operands.
func check(pass *analysis.Pass, call *ast.CallExpr) {
	info := pass.TypesInfo
	errorf := objident.PkgFunc(info, call, "fmt") == "Errorf"
	if !errorf && objident.PkgFunc(info, call, "errors") != "New" {
		return
	}
	c, ok := constident.String(info, call.Args[0])
	if !ok {
		return
	}
	if strings.HasSuffix(c, "?") {
		pass.Reportf(call.Pos(), `error string ends with "?"; error strings end without punctuation, since they are wrapped into longer messages (Go code review comments: error strings)`)
	}
	if !errorf || call.Ellipsis.IsValid() {
		return
	}
	wraps, misplaced, ok := wrapping(info, c, call.Args[1:])
	if !ok {
		return
	}
	if word, ok := filler(c); ok && wraps {
		pass.Reportf(call.Pos(), `error wrap starts with %q; say what was being done ("load config: %%w"), since every layer would otherwise repeat "failed to" (Uber: error wrapping)`, word)
	}
	if misplaced {
		pass.Reportf(call.Pos(), `%%w is not at the end of the format; put the cause last ("<context>: %%w") so the chain reads outer to inner (Google best practices: placement of %%w)`)
	}
}

// wrapping matches the format c to operands and reports whether c wraps an
// error, with %w or with %v of an error, and whether a %w of anything but a
// package-level variable comes before the end of c, trailing spaces aside.
// ok is false when scan rejects c.
func wrapping(info *types.Info, c string, operands []ast.Expr) (wraps, misplaced, ok bool) {
	verbs, ok := scan(c, len(operands))
	if !ok {
		return false, false, false
	}
	end := len(strings.TrimRight(c, " "))
	for _, v := range verbs {
		op := operands[v.arg]
		switch {
		case v.r == 'w':
			wraps = true
			misplaced = misplaced || v.end != end && !packageVar(info, op)
		case v.r == 'v' && typeident.ImplementsError(info.TypeOf(op)):
			wraps = true
		}
	}
	return wraps, misplaced, true
}

// filler returns the filler c starts with after leading spaces, in any
// case, as c writes it.
func filler(c string) (string, bool) {
	text := strings.TrimLeft(c, " ")
	for _, word := range []string{"failed to ", "failed ", "error ", "error:", "err:", "unable to ", "could not "} {
		if len(text) >= len(word) && strings.EqualFold(text[:len(word)], word) {
			return strings.TrimSpace(text[:len(word)]), true
		}
	}
	return "", false
}

// packageVar reports whether e names a package-level variable of any
// package, such as ErrInvalid or io.EOF: a sentinel wrapped as a category.
func packageVar(info *types.Info, e ast.Expr) bool {
	var id *ast.Ident
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		id = e
	case *ast.SelectorExpr:
		id = e.Sel
	default:
		return false
	}
	v, ok := info.Uses[id].(*types.Var)
	return ok && v.Pkg() != nil && v.Parent() == v.Pkg().Scope()
}
```

Create `analyzers/errstring/format.go`:

```go
package errstring

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// verb is one directive of a format that takes an operand.
type verb struct {
	r   rune // the verb, such as 'w'
	arg int  // the index of the operand it takes
	end int  // the byte offset just past it
}

// scanner walks a format as fmt does, tracking the operand each directive
// takes.
type scanner struct {
	format    string
	nargs     int
	i         int  // the next byte
	arg       int  // the next operand
	reordered bool // an explicit index was used, so unused operands are fine
	bad       bool
}

// scan returns the directives of format that take an operand, in order. It
// reports false when format does not match nargs operands, the cases fmt
// prints as an error: a directive with no verb, a bad [n] index, a verb or
// a * width or precision with no operand left, or operands left over when
// no explicit index was used.
func scan(format string, nargs int) ([]verb, bool) {
	s := &scanner{format: format, nargs: nargs}
	var verbs []verb
	for {
		pct := strings.IndexByte(format[s.i:], '%')
		if pct < 0 {
			break
		}
		s.i += pct + 1
		r := s.directive()
		if s.bad {
			return nil, false
		}
		if r != '%' {
			verbs = append(verbs, verb{r: r, arg: s.arg - 1, end: s.i})
		}
	}
	if !s.reordered && s.arg != nargs {
		return nil, false
	}
	return verbs, true
}

// directive reads one directive, from just after its % through its verb,
// and returns the verb. Every verb but %% takes the next operand.
func (s *scanner) directive() rune {
	rest := s.format[s.i:]
	s.i += len(rest) - len(strings.TrimLeft(rest, "#0+- "))
	s.index()
	s.number()
	if strings.HasPrefix(s.format[s.i:], ".") {
		s.i++
		s.index()
		s.number()
	}
	s.index()
	r, size := utf8.DecodeRuneInString(s.format[s.i:])
	if size == 0 {
		s.bad = true
		return r
	}
	s.i += size
	if r != '%' {
		s.take()
	}
	return r
}

// index reads an explicit operand index, [n], which makes operand n the
// next one.
func (s *scanner) index() {
	rest, ok := strings.CutPrefix(s.format[s.i:], "[")
	if !ok {
		return
	}
	digits, _, found := strings.Cut(rest, "]")
	n, err := strconv.Atoi(digits)
	if !found || err != nil || strings.ContainsAny(digits, "+-") || n < 1 || n > s.nargs {
		s.bad = true
		return
	}
	s.arg, s.reordered = n-1, true
	s.i += len(digits) + 2
}

// number reads a width or precision: * takes an operand, digits take none.
func (s *scanner) number() {
	if strings.HasPrefix(s.format[s.i:], "*") {
		s.i++
		s.take()
		return
	}
	for s.i < len(s.format) && '0' <= s.format[s.i] && s.format[s.i] <= '9' {
		s.i++
	}
}

// take uses the next operand.
func (s *scanner) take() {
	if s.arg >= s.nargs {
		s.bad = true
	}
	s.arg++
}
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/errstrcmp"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/errstrcmp"
	"github.com/jacaudi/tricorder/analyzers/errstring"
```

Replacement 2 of 2. Replace

```go
		errstrcmp.Analyzer,
```

with

```go
		errstrcmp.Analyzer,
		errstring.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy go test -count=1 ./analyzers/errstring
```

Expected:

```
ok  	github.com/jacaudi/tricorder/analyzers/errstring
```

- [ ] **Step 5: Add the `current/` case, the golden lines and the RULES.md rows.** 

In `RULES.md`, make these 3 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 3. Replace

```markdown
| <a id="tr-errstrcmp"></a>TR-errstrcmp | Error distinguished by its `Error()` text: an operand of `==`/`!=`, a `switch` tag, or the first argument of a `strings` matcher, directly, through `strings.ToLower`/`ToUpper`/`TrimSpace` or one `:=` variable; testify `EqualError`/`ErrorContains`; `_test.go` files included | GB#error-structure, TC#test-error-semantics, GD#test-error-semantics; D153, D162, D184; Phase 5 design §6.4 | tricorder `errstrcmp` | ENFORCED | P5 |
```

with

```markdown
| <a id="tr-errstrcmp"></a>TR-errstrcmp | Error distinguished by its `Error()` text: an operand of `==`/`!=`, a `switch` tag, or the first argument of a `strings` matcher, directly, through `strings.ToLower`/`ToUpper`/`TrimSpace` or one `:=` variable; testify `EqualError`/`ErrorContains`; `_test.go` files included | GB#error-structure, TC#test-error-semantics, GD#test-error-semantics; D153, D162, D184; Phase 5 design §6.4 | tricorder `errstrcmp` | ENFORCED | P5 |
| <a id="tr-errstring"></a>TR-errstring | Constant `errors.New` / `fmt.Errorf` string ending in `?`; a wrap (`%w`, or `%v` of an error) whose text starts with `failed to`, `failed`, `error`, `err:`, `unable to` or `could not`; `%w` not at the end of the format, except a package-level sentinel wrapped as a category (a format whose verbs do not match its operands is checked for `?` only) | CRC#error-strings, U#error-wrapping, GB#placement-of-w-in-errors, GB#sentinel-error-placement; Phase 5 design §6.8 | tricorder `errstring` | ENFORCED | P5 |
```

Replacement 2 of 3. Replace

```markdown
| UP-34 | Error strings not capitalized (unless proper noun, acronym or exported name) and no trailing punctuation | CRC#error-strings, GD#error-strings | revive `error-strings`; staticcheck `ST1005` — missing: trailing `?` (P5) | PARTIAL | P5 |
```

with

```markdown
| UP-34 | Error strings not capitalized (unless proper noun, acronym or exported name) and no trailing punctuation | CRC#error-strings, GD#error-strings | revive `error-strings`; staticcheck `ST1005`; tricorder `errstring` (trailing `?`) | ENFORCED | P5 |
```

Replacement 3 of 3. Replace

```markdown
| UP-41 | No "failed to" / "error" filler in wrap context | U#error-wrapping, GB#adding-information-to-errors | — ("failed to"/"error" filler in wrap context) | GAP | P5 |
| UP-42 | Put `%w` at the end (`": %w"`), except when wrapping a sentinel as a category | GB#placement-of-w-in-errors, GB#sentinel-error-placement | — (`%w` at the end; sentinel-category exception) | GAP | P5 |
```

with

```markdown
| UP-41 | No "failed to" / "error" filler in wrap context | U#error-wrapping, GB#adding-information-to-errors | tricorder `errstring` | ENFORCED | P5 |
| UP-42 | Put `%w` at the end (`": %w"`), except when wrapping a sentinel as a category | GB#placement-of-w-in-errors, GB#sentinel-error-placement | tricorder `errstring` | ENFORCED | P5 |
```

Create `e2e/testdata/current/errstring.go`:

```go
package fixture

import "fmt"

// LoadConfig wraps err after the context; errstring wants the cause last.
func LoadConfig(err error) error {
	return fmt.Errorf("%w: load config", err)
}
```

Replace the whole of `e2e/testdata/current/expected.txt` with:

```
appendclone: appendclone.go:5
assertreuse: assertreuse_test.go:12
benchloop: gated_test.go:12
benchloop: gated_test.go:6
buildererr: buildererr.go:13
chandir: chan.go:3
clearloop: clearloop.go:5
cmpor: cmpor.go:5
cobractx: cobractx.go:15
cobrahelp: cobra.go:6
cobrahelp: cobrahelp.go:8
cobraout: cobraout.go:15
cobraout: cobraout.go:22
cobrarune: cobra.go:8
cobravar: cobravar.go:5
ctxname: ctx.go:5
ctxname: ctx.go:9
deletefunc: deletefunc.go:5
enumstringer: enum.go:4
enumtext: enum.go:4
enumtext: enumtext.go:4
errstrcmp: errstrcmp.go:5
errstring: errstring.go:7
errunwrap: errunwrap.go:4
fatalloop: fatalloop_test.go:8
flagname: flagname.go:7
httptimeout: net.go:9
integtag: x_integration_test.go:1
libloglevel: libloglevel.go:9
libpanic: libpanic.go:5
logandreturn: logandreturn.go:11
mainexit: cmd/mainexit/main.go:16
minmaxloop: minmaxloop.go:5
mustcall: mustcall.go:6
newval: gated.go:20
newval: gated.go:7
nogoinctor: ctor.go:8
oncefunc: oncefunc.go:12
optionstyle: optionstyle.go:9
persistflag: persistflag.go:7
reverseloop: reverseloop.go:5
secretfield: secretfield.go:6
sliceindex: sliceindex.go:5
sortedkeys: sortedkeys.go:8
sprintfbytes: gated.go:11
sprintfbytes: gated.go:15
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
testifymix: testifymix_test.go:12
testpanic: testpanic_test.go:7
testrelpath: testrelpath_test.go:9
tlsfloor: net.go:10
typednilerr: typednilerr.go:16
versionvars: cmd/tool/main.go:3
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -216,0 +217,4 @@ tricorder/errstrcmp up043/up043.go:8
+tricorder/errstring up034/up034.go:21
+tricorder/errstring up041/up041.go:17
+tricorder/errstring up041/up041.go:9
+tricorder/errstring up042/up042.go:15
```

then `233 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy mkdir -p /tmp/go-tricorder-phase5a
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5a/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy bash /tmp/go-tricorder-phase5a/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a /tmp/go-tricorder-phase5a/churn-out errstring
```

Expected: `stormglass … errstring=1`, `fleet-cli … errstring=11`, `diyddns … errstring=2`. Design §4.2: 1/11/2 (one diyddns hit is in a test file, Plan-level ruling 44).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy git add RULES.md analyzers/errstring/doc.go analyzers/errstring/errstring.go analyzers/errstring/errstring_test.go analyzers/errstring/format.go analyzers/errstring/format_test.go analyzers/errstring/testdata e2e/testdata/current/errstring.go e2e/testdata/current/expected.txt e2e/testdata/upstream/expected.txt tricorder.go
rtk proxy git commit -m "feat(errstring): report a trailing ?, filler wrap words and a misplaced %w" -m "Phase 5 design §6.8 (UP-34, UP-41, UP-42): for errors.New and fmt.Errorf with a constant format, a trailing ? is reported; a wrapping fmt.Errorf (%w, or %v of an error) whose format starts with failed to, failed, error, error:, err:, unable to or could not is reported; and a %w that is not the last verb ending the format is reported unless its operand is a package-level variable (the sentinel-category exception). A small scanner matches verbs to operands as fmt does; formats it cannot match skip the last two clauses." -m "RULES.md: TR-errstring, UP-34, UP-41 and UP-42 ENFORCED. The upstream golden gains errstring up034/up034.go:21, up041/up041.go:9 and :17, and up042/up042.go:15 (233 lines). Churn: stormglass 1, fleet-cli 11, diyddns 2." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(errstring): report a trailing ?, filler wrap words and a misplaced %w`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 10: `inband` (design §6.9; UP-40), with `nogoinctor`'s `spawner` returning `(string, bool)` (D184)
Kind: refactor

**Files:**
- Create: `analyzers/inband/doc.go`, `analyzers/inband/inband.go`, `analyzers/inband/inband_test.go`, `analyzers/inband/testdata/a/a.go`, `analyzers/inband/testdata/a/a_test.go`, `analyzers/inband/testdata/a/gen.go`, `analyzers/inband/testdata/a/go.mod`, `e2e/testdata/current/inband.go`
- Modify: `RULES.md`, `analyzers/nogoinctor/nogoinctor.go`, `e2e/testdata/current/expected.txt`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `typeident.ImplementsError`, `objident.Predeclared`, `scope.Files`.
- Produces: `inband.Analyzer`. `nogoinctor`'s private `spawner` returns `(string, bool)`; its
  behaviour and messages are unchanged (`Kind: refactor`).

- [ ] **Step 1: Write the failing tests.** 

Create `analyzers/inband/inband_test.go`:

```go
package inband_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/inband"
)

func TestInband(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), inband.Analyzer, "./...")
}
```

Create `analyzers/inband/testdata/a/a.go`:

```go
package a

import (
	"slices"
	"strconv"
	"strings"
)

// -1 under e != nil, in a declaration.
func port(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return -1 // want `^returns -1 to signal failure in band; add an error or ok result so callers can't mistake it for a value \(Google style: in-band errors\)$`
	}
	return n
}

// "" under !ok.
func scheme(u string) string {
	before, _, ok := strings.Cut(u, "://")
	if !ok {
		return "" // want `^returns "" to signal failure in band; add an error or ok result so callers can't mistake it for a value \(Google style: in-band errors\)$`
	}
	return before
}

// "" under e != nil, and -1 under !ok.
func name(load func() (string, error)) string {
	s, err := load()
	if err != nil {
		return "" // want `^returns "" to signal failure in band;`
	}
	return s
}

func index(m map[string]int, k string) int {
	i, ok := m[k]
	if !ok {
		return -1 // want `^returns -1 to signal failure in band;`
	}
	return i
}

// The if may declare its variables, and the return need not be the body's
// only statement.
func atoi(s string) int {
	if n, err := strconv.Atoi(s); err != nil {
		println("bad number")
		return -1 // want `^returns -1 to signal failure in band;`
	} else {
		return n
	}
}

// Any integer or string type, named or not, and any constant with the value.
type Code int

const notFound = -1

func code(m map[string]Code, k string) Code {
	c, ok := m[k]
	if !ok {
		return -1 // want `^returns -1 to signal failure in band;`
	}
	return c
}

func parse64(s string) int64 {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return notFound // want `^returns -1 to signal failure in band;`
	}
	return n
}

type Label string

func label(m map[int]Label, k int) Label {
	l, ok := m[k]
	if !ok {
		return "" // want `^returns "" to signal failure in band;`
	}
	return l
}

// e is any value whose type implements error, a concrete one included.
type parseError struct{}

func (*parseError) Error() string { return "parse" }

func check(s string) *parseError { return nil }

func level(s string) int {
	if perr := check(s); perr != nil {
		return -1 // want `^returns -1 to signal failure in band;`
	}
	return len(s)
}

// Function literals are checked as functions of their own.
var atoiLit = func(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return -1 // want `^returns -1 to signal failure in band;`
	}
	return n
}

func outer(env map[string]string) (int, error) {
	get := func(k string) string {
		v, ok := env[k]
		if !ok {
			return "" // want `^returns "" to signal failure in band;`
		}
		return v
	}
	return len(get("HOME")), nil
}

// More than one result: -1 beside an error is not in band.
func portErr(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return -1, err
	}
	return n, nil
}

func cut(u string) (string, bool) {
	before, _, ok := strings.Cut(u, "://")
	if !ok {
		return "", false
	}
	return before, true
}

// Compound conditions.
func strictPort(s string, strict bool) int {
	n, err := strconv.Atoi(s)
	if err != nil && strict {
		return -1
	}
	return n
}

func nonEmpty(m map[string]string, k string) string {
	v, ok := m[k]
	if !ok || v == "-" {
		return ""
	}
	return v
}

// Exactly e != nil and !ok: not nil != e, a field or a call.
func reversed(s string) int {
	n, err := strconv.Atoi(s)
	if nil != err {
		return -1
	}
	return n
}

type cache struct {
	ok  bool
	val string
}

func (c *cache) get() string {
	if !c.ok {
		return ""
	}
	return c.val
}

const strict = false

func constGuard(s string) string {
	if !strict {
		return ""
	}
	return s
}

func valid(s string) bool { return s != "" }

func checked(s string) string {
	if !valid(s) {
		return ""
	}
	return s
}

// A comparator: two parameters of one type and an int result, where -1
// means "less".
func compareVersions(a, b string) int {
	va, err := strconv.Atoi(a)
	if err != nil {
		return -1
	}
	vb, _ := strconv.Atoi(b)
	return va - vb
}

func sortByPort(hosts []string) int {
	slices.SortFunc(hosts, func(a, b string) int {
		pa, err := strconv.Atoi(a)
		if err != nil {
			return -1
		}
		pb, _ := strconv.Atoi(b)
		return pa - pb
	})
	return len(hosts)
}

// Any other returned value.
func others(s string, m map[string]string) []any {
	zero := func() int {
		n, err := strconv.Atoi(s)
		if err != nil {
			return 0
		}
		return n
	}
	minus2 := func() int {
		n, err := strconv.Atoi(s)
		if err != nil {
			return -2
		}
		return n
	}
	none := func() string {
		v, ok := m[s]
		if !ok {
			return "none"
		}
		return v
	}
	variable := func() int {
		n, err := strconv.Atoi(s)
		if err != nil {
			return n
		}
		return n + 1
	}
	return []any{zero, minus2, none, variable}
}

// Neither integer nor string.
func ratio(s string) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return -1
	}
	return f
}

// A return nested deeper than a top-level statement of the if body.
func nested(s string, strict bool) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		if strict {
			return -1
		}
		return 0
	}
	return n
}

func block(m map[string]string, k string) string {
	v, ok := m[k]
	if !ok {
		{
			return ""
		}
	}
	return v
}

// The else branch is not the guarded body.
func inverted(m map[string]int, k string) int {
	i, ok := m[k]
	if ok {
		return i
	} else {
		return -1
	}
}
```

Create `analyzers/inband/testdata/a/a_test.go`:

```go
package a

import "strconv"

// _test.go files are not checked (D173).
func testPort(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return -1
	}
	return n
}
```

Create `analyzers/inband/testdata/a/gen.go`:

```go
// Code generated by hand for the inband test. DO NOT EDIT.

package a

func generated(m map[string]string, k string) string {
	v, ok := m[k]
	if !ok {
		return ""
	}
	return v
}
```

Create `analyzers/inband/testdata/a/go.mod`:

```
module a

go 1.27
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy go test -count=1 ./analyzers/inband
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/analyzers/inband [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/inband: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a/analyzers/inband
```

- [ ] **Step 3: Implement.** The analyzer, `nogoinctor`'s `spawner` rewrite (D184: it was `inband`'s one self-hit) and the `All()` line.

Create `analyzers/inband/doc.go`:

```go
// Package inband reports a function that signals failure with an in-band
// value: -1 or "" returned under an error or ok guard, where an extra error
// or ok result belongs (Google style: in-band errors; Phase 5 design §6.9).
package inband
```

Create `analyzers/inband/inband.go`:

```go
package inband

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports -1 or "" returned to signal failure.
var Analyzer = &analysis.Analyzer{
	Name: "inband",
	Doc:  "reports -1 or \"\" returned under an error or ok guard; add an error or ok result (Google style: in-band errors)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-inband",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	for _, f := range scope.Files(pass, false) {
		ast.Inspect(f, func(n ast.Node) bool {
			switch fn := n.(type) {
			case *ast.FuncDecl:
				if obj, ok := info.Defs[fn.Name].(*types.Func); ok && fn.Body != nil {
					check(pass, obj.Signature(), fn.Body)
				}
			case *ast.FuncLit:
				if sig, ok := info.TypeOf(fn).(*types.Signature); ok {
					check(pass, sig, fn.Body)
				}
			}
			return true
		})
	}
	return nil, nil
}

// check reports, in a function with signature sig and body body, each
// return of the in-band value for its one result that is a top-level
// statement of an if guarded by e != nil or !ok. Function literals in body
// are functions of their own; run checks them.
func check(pass *analysis.Pass, sig *types.Signature, body *ast.BlockStmt) {
	if sig.Results().Len() != 1 || comparator(sig) {
		return
	}
	want, text, ok := sentinel(sig.Results().At(0).Type())
	if !ok {
		return
	}
	info := pass.TypesInfo
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.IfStmt:
			if !guard(info, n.Cond) {
				return true
			}
			for _, stmt := range n.Body.List {
				ret, ok := stmt.(*ast.ReturnStmt)
				if !ok || len(ret.Results) != 1 {
					continue
				}
				if v := info.Types[ret.Results[0]].Value; v != nil && v.Kind() == want.Kind() && constant.Compare(v, token.EQL, want) {
					pass.Reportf(ret.Pos(), "returns %s to signal failure in band; add an error or ok result so callers can't mistake it for a value (Google style: in-band errors)", text)
				}
			}
		}
		return true
	})
}

// comparator reports whether sig has a comparison function's shape: two
// parameters of identical type and an int result, where -1 means "less".
func comparator(sig *types.Signature) bool {
	params := sig.Params()
	return params.Len() == 2 && types.Identical(params.At(0).Type(), params.At(1).Type()) &&
		types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int])
}

// sentinel returns the in-band failure value for a result of type t, and
// its text for the message: -1 for an integer type, "" for a string type.
func sentinel(t types.Type) (constant.Value, string, bool) {
	basic, ok := t.Underlying().(*types.Basic)
	switch {
	case !ok:
		return nil, "", false
	case basic.Info()&types.IsInteger != 0:
		return constant.MakeInt64(-1), "-1", true
	case basic.Info()&types.IsString != 0:
		return constant.MakeString(""), `""`, true
	}
	return nil, "", false
}

// guard reports whether cond is exactly e != nil, for an e whose type
// implements error, or exactly !ok, for a variable ok, which ! makes boolean.
func guard(info *types.Info, cond ast.Expr) bool {
	switch c := ast.Unparen(cond).(type) {
	case *ast.BinaryExpr:
		return c.Op == token.NEQ && objident.Predeclared(info, ast.Unparen(c.Y), "nil") && typeident.ImplementsError(info.TypeOf(c.X))
	case *ast.UnaryExpr:
		id, ok := ast.Unparen(c.X).(*ast.Ident)
		if !ok || c.Op != token.NOT {
			return false
		}
		_, ok = info.Uses[id].(*types.Var)
		return ok
	}
	return false
}
```

In `analyzers/nogoinctor/nogoinctor.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
			if what := spawner(pass, n); what != "" {
```

with

```go
			if what, ok := spawner(pass, n); ok {
```

Replacement 2 of 2. Replace

```go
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
```

with

```go
// spawner names the goroutine-starting call, or reports false for any other
// call.
func spawner(pass *analysis.Pass, call *ast.CallExpr) (string, bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	fn, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Func)
	if !ok || fn.Pkg() == nil {
		return "", false
	}
	switch fn.FullName() {
	case "(*sync.WaitGroup).Go":
		return "sync.WaitGroup.Go", true
	case "(*golang.org/x/sync/errgroup.Group).Go":
		return "errgroup.Group.Go", true
	case "time.AfterFunc":
		return "time.AfterFunc", true
	}
	return "", false
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/httptimeout"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/httptimeout"
	"github.com/jacaudi/tricorder/analyzers/inband"
```

Replacement 2 of 2. Replace

```go
		httptimeout.Analyzer,
```

with

```go
		httptimeout.Analyzer,
		inband.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy go test -count=1 ./analyzers/inband ./analyzers/nogoinctor
```

Expected:

```
ok  	github.com/jacaudi/tricorder/analyzers/inband
ok  	github.com/jacaudi/tricorder/analyzers/nogoinctor
```

- [ ] **Step 5: Add the `current/` case, the golden lines and the RULES.md rows.** 

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-httptimeout"></a>TR-httptimeout | `http.Client` literal without `Timeout` | go-standards §15.1; design §6.4 | tricorder `httptimeout` | ENFORCED | P1 |
```

with

```markdown
| <a id="tr-httptimeout"></a>TR-httptimeout | `http.Client` literal without `Timeout` | go-standards §15.1; design §6.4 | tricorder `httptimeout` | ENFORCED | P1 |
| <a id="tr-inband"></a>TR-inband | `-1` or `""` returned as the one integer or string result, at the top level of an `if e != nil` (`e` implementing `error`) or `if !ok` body; comparator-shaped functions and `_test.go` files skipped | CRC#in-band-errors, GD#in-band-errors; D153, D173, D184; Phase 5 design §6.9 | tricorder `inband` | ENFORCED | P5 |
```

Replacement 2 of 2. Replace

```markdown
| UP-40 | Use an extra bool/error result instead of in-band sentinels (-1, "") | CRC#in-band-errors, GD#in-band-errors | — (in-band `-1`/`""` sentinels) | GAP | P5 |
```

with

```markdown
| UP-40 | Use an extra bool/error result instead of in-band sentinels (-1, "") | CRC#in-band-errors, GD#in-band-errors | tricorder `inband` (`-1`/`""` returned inside an error or `ok` guard; other in-band values need intent, not static) | ENFORCED | P5 |
```

Replace the whole of `e2e/testdata/current/expected.txt` with:

```
appendclone: appendclone.go:5
assertreuse: assertreuse_test.go:12
benchloop: gated_test.go:12
benchloop: gated_test.go:6
buildererr: buildererr.go:13
chandir: chan.go:3
clearloop: clearloop.go:5
cmpor: cmpor.go:5
cobractx: cobractx.go:15
cobrahelp: cobra.go:6
cobrahelp: cobrahelp.go:8
cobraout: cobraout.go:15
cobraout: cobraout.go:22
cobrarune: cobra.go:8
cobravar: cobravar.go:5
ctxname: ctx.go:5
ctxname: ctx.go:9
deletefunc: deletefunc.go:5
enumstringer: enum.go:4
enumtext: enum.go:4
enumtext: enumtext.go:4
errstrcmp: errstrcmp.go:5
errstring: errstring.go:7
errunwrap: errunwrap.go:4
fatalloop: fatalloop_test.go:8
flagname: flagname.go:7
httptimeout: net.go:9
inband: inband.go:9
integtag: x_integration_test.go:1
libloglevel: libloglevel.go:9
libpanic: libpanic.go:5
logandreturn: logandreturn.go:11
mainexit: cmd/mainexit/main.go:16
minmaxloop: minmaxloop.go:5
mustcall: mustcall.go:6
newval: gated.go:20
newval: gated.go:7
nogoinctor: ctor.go:8
oncefunc: oncefunc.go:12
optionstyle: optionstyle.go:9
persistflag: persistflag.go:7
reverseloop: reverseloop.go:5
secretfield: secretfield.go:6
sliceindex: sliceindex.go:5
sortedkeys: sortedkeys.go:8
sprintfbytes: gated.go:11
sprintfbytes: gated.go:15
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
testifymix: testifymix_test.go:12
testpanic: testpanic_test.go:7
testrelpath: testrelpath_test.go:9
tlsfloor: net.go:10
typednilerr: typednilerr.go:16
versionvars: cmd/tool/main.go:3
```

Create `e2e/testdata/current/inband.go`:

```go
package fixture

import "strconv"

// ParsePort parses s, or returns -1; inband wants an error result.
func ParsePort(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return -1
	}
	return n
}
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -221,0 +222,2 @@ tricorder/fatalloop up117/up117_test.go:17
+tricorder/inband up040/up040.go:13
+tricorder/inband up040/up040.go:22
```

then `235 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy mkdir -p /tmp/go-tricorder-phase5a
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5a/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy bash /tmp/go-tricorder-phase5a/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a /tmp/go-tricorder-phase5a/churn-out inband
```

Expected: `stormglass … inband=0`, `fleet-cli … inband=1`, `diyddns … inband=1`. Design §4.2 says 0/0/1; the fleet-cli hit `internal/forgejo/metadata.go:179` is a known false-positive shape (Plan-level ruling 45).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy git add RULES.md analyzers/inband/doc.go analyzers/inband/inband.go analyzers/inband/inband_test.go analyzers/inband/testdata analyzers/nogoinctor/nogoinctor.go e2e/testdata/current/expected.txt e2e/testdata/current/inband.go e2e/testdata/upstream/expected.txt tricorder.go
rtk proxy git commit -m "feat(inband): report -1 or \"\" returned under an error or ok guard" -m "Phase 5 design §6.9 (UP-40): in a non-test function or literal with exactly one integer or string result, return -1 or return \"\" as a top-level statement of an if whose whole condition is e != nil (e implementing error) or !ok is reported. Multi-result functions, compound conditions and comparator-shaped functions are ignored." -m "D184: nogoinctor's spawner, inband's one self-hit, now returns (string, bool); nogoinctor's behaviour and messages are unchanged. RULES.md: TR-inband and UP-40 ENFORCED. The upstream golden gains inband up040/up040.go:13 and :22 (235 lines). Churn: stormglass 0, fleet-cli 1 (a bool-parameter guard, a known false positive), diyddns 1." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(inband): report -1 or "" returned under an error or ok guard`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 11: Slice-5a closing: go-standards text, D177's cells, roadmap, README and amendment notes (design §10.3, §11, §13)

**Files:**
- Modify: `README.md`, `RULES.md`, `docs/designs/2026-09-28-go-tricorder-phase3-design.md`, `docs/designs/2026-10-14-go-tricorder-phase4-design.md`, `docs/proposed/go-standards.md`, `docs/roadmap.md`

**Interfaces:**
- Consumes: nothing; documentation only.
- Produces: the amended go-standards text jacaudi reviews under D72 (copying it to
  `~/.config/reference/` needs his explicit yes in a later attended message).

Test note: documentation only, no behaviour. The proof is Step 2's checks and `task ci` (whose
`docs` snippet tests, `TestUpstreamStatusMatchesEvidence` and `floor:check` still pass).

- [ ] **Step 1: Write the text.**

In `README.md`, make these 3 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 3. Replace

```markdown
  internal/typeident/  named-type identity through aliases
```

with

```markdown
  internal/typeident/  named-type identity through aliases; error-implementing and nillable types
```

Replacement 2 of 3. Replace

```markdown
  internal/panicident/ functions that recover a panic
  internal/exprident/  effect-free expressions, their equality, and address-taking
```

with

```markdown
  internal/panicident/ functions that recover a panic, and the Must* functions allowed to panic
  internal/exprident/  effect-free expressions, their equality, address-taking, and message text
```

Replacement 3 of 3. Replace

```markdown
The thirty-nine tricorder rules are listed in `RULES.md` under "go-tricorder analyzers".
```

with

```markdown
The forty-eight tricorder rules are listed in `RULES.md` under "go-tricorder analyzers".
```

In `RULES.md`, make these 6 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 6. Replace

```markdown
`docs/designs/2026-09-28-go-tricorder-phase3-design.md` (D57–D130) and
`docs/designs/2026-10-14-go-tricorder-phase4-design.md` (D131–D151).
```

with

```markdown
`docs/designs/2026-09-28-go-tricorder-phase3-design.md` (D57–D130),
`docs/designs/2026-10-14-go-tricorder-phase4-design.md` (D131–D151) and
`docs/designs/2026-10-16-go-tricorder-phase5-design.md` (D152–D185).
```

Replacement 2 of 6. Replace

```markdown
| UP-11 | Package name not plural | U#package-names | — (plural package names) | GAP | P5 |
```

with

```markdown
| UP-11 | Package name not plural | U#package-names | — (declined, D160: the standard library uses plural names) | DECLINED | — |
```

Replacement 3 of 6. Replace

```markdown
| UP-23 | Import groups separated by blank lines, stdlib first (Uber: 2 groups; Google: std / other / proto / side-effect) | CRC#imports, U#import-group-ordering, GD#import-grouping | goimports — missing: stdlib first when groups are already separated (declined: `gci`, C03, D50) | PARTIAL | P2 |
```

with

```markdown
| UP-23 | Import groups separated by blank lines, stdlib first (Uber: 2 groups; Google: std / other / proto / side-effect) | CRC#imports, U#import-group-ordering, GD#import-grouping | goimports — missing: stdlib first when groups are already separated (declined: `gci`, C03, D50) | PARTIAL | — |
```

Replacement 4 of 6. Replace

```markdown
| UP-91 | Closing brace of a multi-line literal on its own line; cuddled braces only in limited cases | GD#matching-braces, GD#cuddled-braces | — (closing-brace placement; `gofumpt` not added, D50) | GAP | P5 |
| UP-92 | Omit repeated type names in slice/map literals | GD#repeated-type-names | gofmt (`simplify`) | ENFORCED | P2 |
| UP-93 | Group adjacent related const/var/type/import declarations | U#group-similar-declarations | goimports (imports) — missing: const/var/type grouping (P5) | PARTIAL | P5 |
```

with

```markdown
| UP-91 | Closing brace of a multi-line literal on its own line; cuddled braces only in limited cases | GD#matching-braces, GD#cuddled-braces | — (declined, D163: formatter-owned) | DECLINED | — |
| UP-92 | Omit repeated type names in slice/map literals | GD#repeated-type-names | gofmt (`simplify`) | ENFORCED | P2 |
| UP-93 | Group adjacent related const/var/type/import declarations | U#group-similar-declarations | goimports (imports) — missing: const/var/type grouping (declined, D163: formatter-owned) | PARTIAL | — |
```

Replacement 5 of 6. Replace

```markdown
| UP-102 | File order: types/const/var, then exported funcs; constructor after its type; methods grouped by receiver | U#function-grouping-and-ordering | gocritic `typeDefFirst` — missing: Uber file ordering (declined: `funcorder`, D49) | PARTIAL | P2 |
```

with

```markdown
| UP-102 | File order: types/const/var, then exported funcs; constructor after its type; methods grouped by receiver | U#function-grouping-and-ordering | gocritic `typeDefFirst` — missing: Uber file ordering (declined: `funcorder`, D49) | PARTIAL | — |
```

Replacement 6 of 6. Replace

```markdown
| UP-112 | Capacity hints for `make` | U#prefer-specifying-container-capacity, GB#size-hints | prealloc (slices); revive `enforce-slice-style` — missing: map size hints (declined: C09, D14) | PARTIAL | P2 |
```

with

```markdown
| UP-112 | Capacity hints for `make` | U#prefer-specifying-container-capacity, GB#size-hints | prealloc (slices); revive `enforce-slice-style` — missing: map size hints (declined: C09, D14) | PARTIAL | — |
```

In `docs/designs/2026-09-28-go-tricorder-phase3-design.md`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```markdown
  `objident.Builtin` (D88, D106, §7.0). The rule's behaviour is unchanged.
```

with

```markdown
  `objident.Builtin` (D88, D106, §7.0). The rule's behaviour is unchanged.

**Amended by Phase 5 D170:** the `Must*` name test is `panicident.IsMust`, shared with
`mustcall`; the rule's behaviour is unchanged (`docs/designs/2026-10-16-go-tricorder-phase5-design.md`
§5.0).
```

In `docs/designs/2026-10-14-go-tricorder-phase4-design.md`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```markdown
  the rewrite could race (probed with `-race`). A package-level `d` is reported unless a function literal in the file reads it and the file writes it.

### 6.2 `oncefunc` (GS-74; go1.21; D139)
```

with

```markdown
  the rewrite could race (probed with `-race`). A package-level `d` is reported unless a function literal in the file reads it and the file writes it.

**Amended by Phase 5 D170:** the folded initializer is shortened by `exprident.Print`, shared
with the Phase 5 rules; the messages are unchanged (`docs/designs/2026-10-16-go-tricorder-phase5-design.md`
§5.0).

### 6.2 `oncefunc` (GS-74; go1.21; D139)
```

In `docs/proposed/go-standards.md`, make these 4 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 4. Replace

```markdown
- **No `panic` in library code** except `Must*` functions, which exist for compile-time-known inputs (`regexp.MustCompile`) and are called at package initialization or in tests. Return errors instead. (Enforced by tricorder `libpanic`; a function that recovers the panic itself is exempt, and so is `init()`, which gochecknoinits already reports, §5.4.) Google's best practices also allow panics for internal invariants and API misuse (`panic("unreachable")`); this standard does not exempt them automatically. Mark a genuine invariant with `//nolint:tricorder // libpanic: invariant <why>`. (Effective Go #panic agrees that "real library functions should avoid panic".)
```

with

```markdown
- **No `panic` in library code** except `Must*` functions, which exist for compile-time-known inputs (`regexp.MustCompile`) and are called at package initialization, in `main`, or in tests (tricorder `mustcall`). Return errors instead. (Enforced by tricorder `libpanic`; a function that recovers the panic itself is exempt, and so is `init()`, which gochecknoinits already reports, §5.4.) Google's best practices also allow panics for internal invariants and API misuse (`panic("unreachable")`); this standard does not exempt them automatically. Mark a genuine invariant with `//nolint:tricorder // libpanic: invariant <why>`. (Effective Go #panic agrees that "real library functions should avoid panic".)
```

Replacement 2 of 4. Replace

```markdown
- **No constructors that return `(T, error)` for compile-time-known inputs**. If all inputs are constants or simple literals and validation is trivial, validate at first use. If validation is expensive, name it `Validate()` and let callers invoke it. When inputs come from runtime sources (files, environment variables, user input), returning `(T, error)` from `New*` is correct and expected.
```

with

```markdown
- **Fail fast on fixed inputs.** A constructor that can fail returns `(T, error)`, whatever its inputs. When the inputs are fixed at build time (constants, `//go:embed` data), also offer, or call, a `Must*` form at package initialization (a package-level `var`), in `main`, or in a test, so a bad input stops the program at startup and fails `go test` (tricorder `mustcall`; Google style: Must functions). Outside `cmd/`, a package-level `var` built this way, other than `regexp.MustCompile`, carries `//nolint:gochecknoglobals // built once at startup`. If validation is expensive, name it `Validate()` and let callers invoke it.
```

Replacement 3 of 4. Replace

```markdown
- `main` maps the returned error to the process exit code (0 success, 1 failure, 2 usage error) with one `errors.Is`/`errors.As` switch (§4.4).
```

with

```markdown
- `main` maps the returned error to the process exit code with one `errors.Is`/`errors.As` switch (§4.4): 0 success, 1 failure, 2 usage error; further codes are allowed when documented in the command's help (tricorder `mainexit`).
```

Replacement 4 of 4. Replace

```markdown
| 2026-09-27 | go-tricorder alignment: taskfile contract replaces Makefile; linting via golangci-lint + go-tricorder; zero-value enum rule; `%v` boundary exception; panics and recover (§4.5); no `init()`; Cobra output and exit codes (§6.3); Example funcs in `_test` packages; race tests need cgo; Viper file + env pattern; examples inside the main module; §13.1/§13.2/Appendix B code made lint-clean; Secret redaction fixed; §16 closed | go-tricorder design D11–D40 |
```

with

```markdown
| 2026-09-27 | go-tricorder alignment: taskfile contract replaces Makefile; linting via golangci-lint + go-tricorder; zero-value enum rule; `%v` boundary exception; panics and recover (§4.5); no `init()`; Cobra output and exit codes (§6.3); Example funcs in `_test` packages; race tests need cgo; Viper file + env pattern; examples inside the main module; §13.1/§13.2/Appendix B code made lint-clean; Secret redaction fixed; §16 closed | go-tricorder design D11–D40 |
| 2026-10-16 | go-tricorder Phase 5: fail fast on fixed inputs (§5.4, replaces validate at first use); `Must*` in `main` (§4.5); exit codes at least 0/1/2 (§6.3) | go-tricorder Phase 5 design D155, D159 |
```

In `docs/roadmap.md`, make these 4 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 4. Replace

```markdown
could have covered several of them but races (Phase 2 D54), so they need analyzers.
```

with

```markdown
could have covered several of them but races (Phase 2 D54), so they need analyzers.

**Status:** designed in `docs/designs/2026-10-16-go-tricorder-phase5-design.md` (D152–D185) and
run as seven slices, 5a–5g, each with its own plan and local merge; 5c–5g each start from a design
addendum (D152).
- **Slice 5a done** (`docs/plans/2026-10-16-go-tricorder-phase5a-implementation.md`): the
  repo-local lint cache (D171); `exprident.Print`, `typeident.ImplementsError` and `Nillable`,
  and `panicident.IsMust`; the analyzers `typednilerr`, `logandreturn`, `errunwrap`,
  `errstrcmp`, `mustcall` (which replaces the planned `regexpinfunc`, D156), `mainexit`,
  `libloglevel`, `errstring` and `inband`; go-standards §5.4 settled for Go canon (D155), with
  §4.5 and §6.3 to match; UP-11 and UP-91 declined (D160, D163).
```

Replacement 2 of 4. Replace

```markdown
  (UP-19; the naming clause is enforced by `libpanic` since Phase 3; open conflict: validate
  at first use); value-returning printf wrappers ending
```

with

```markdown
  (UP-19; the naming clause is enforced by `libpanic` since Phase 3; the call-site clause by
  `mustcall` since slice 5a); value-returning printf wrappers ending
```

Replacement 3 of 4. Replace

```markdown
(`gochecknoinits`), and flags defined only in `main` (depguard `flags-in-main-only`, Phase 2).)

## Phase 6: Module-wide analysis
```

with

```markdown
(`gochecknoinits`), and flags defined only in `main` (depguard `flags-in-main-only`, Phase 2).)

Follow-ups (unscheduled):
- A tricorder replacement for `gochecknoglobals` that knows `Must*` initializers, so a hoisted
  `template.Must(...)` needs no `//nolint:gochecknoglobals` (D178).
- Folding forbidigo's slog patterns into `libloglevel` (D179).
- Enabling revive `forbidden-call-in-wg-go` (parked by the slice 5b recon).
- The golangci-lint cache-salt defect (`golangci-lint custom`'s version hash ignores
  subdirectories, `pkg/commands/internal/dirhash.go:62`): jacaudi decides whether to report it
  upstream (D171).
- Fleet integration: a consumer that pins tricorder by `version:` without `path:` gets no plugin
  hash in the cache salt at all (source reading, not tested), so its lint cache must be cleared on
  every tricorder upgrade.

## Phase 6: Module-wide analysis
```

Replacement 4 of 4. Replace

```markdown
| Validate at first use | §5.4: no `(T, error)` for compile-time inputs; validate at first use | Fail fast. Stdlib uses `Must*` for compile-time inputs (`regexp.MustCompile`) | P5 (`Must*` naming) |
```

with

```markdown
| Validate at first use | §5.4: no `(T, error)` for compile-time inputs; validate at first use | Fail fast. Stdlib uses `Must*` for compile-time inputs (`regexp.MustCompile`) | **Settled 2026-10-16: Go canon (D155).** §5.4 becomes "fail fast on fixed inputs" in `docs/proposed/go-standards.md`; P5 `mustcall` reports `Must*` calls outside package init, `main` and tests |
```

- [ ] **Step 2: Check the text.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy sh -c "grep -c 'Fail fast on fixed inputs' docs/proposed/go-standards.md"
rtk proxy sh -c "grep -c 'validate at first use\.' docs/proposed/go-standards.md"
rtk proxy sh -c "grep -c 'The forty-eight tricorder rules' README.md"
rtk proxy sh -c "grep -E '^\| (UP-11|UP-91|UP-93|UP-23|UP-102|UP-112) ' RULES.md | grep -c '| — |$'"
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamStatusMatchesEvidence
```
Expected: `1`, then `0` (the grep exits 1 when it counts 0, which is expected), then `1`, then
`6`, then `ok  	github.com/jacaudi/tricorder/e2e`.

- [ ] **Step 3: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy mkdir -p /tmp/go-tricorder-phase5a
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5a/lint-cache.XXXXXX) bin/custom-gcl run'
```
Expected: `0 issues.`

- [ ] **Step 4: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy git add README.md RULES.md docs/designs/2026-09-28-go-tricorder-phase3-design.md docs/designs/2026-10-14-go-tricorder-phase4-design.md docs/proposed/go-standards.md docs/roadmap.md
rtk proxy git commit -m "docs: close slice 5a: fail fast on fixed inputs, D177's cells, roadmap and README" -m "Phase 5 design §11, D155, D159: docs/proposed/go-standards.md §5.4 replaces validate at first use with fail fast on fixed inputs (constructors that can fail return (T, error); fixed inputs also get a Must* form called at package init, in main or in a test, enforced by tricorder mustcall; the gochecknoglobals nolint for hoisted vars outside cmd/, D178); §4.5 allows Must* in main; §6.3 sets exit codes at least 0/1/2 with documented extras (mainexit); §17 gains the 2026-10-16 row. Nothing is copied to ~/.config/reference/ (D72)." -m "RULES.md (D177): UP-11 and UP-91 become DECLINED (D160, D163), UP-93 stays PARTIAL with Phase —, and UP-23, UP-102 and UP-112 move from P2 to —; the header names the Phase 5 design. Roadmap: slice 5a done, the validate-at-first-use conflict settled for Go canon, and the unscheduled follow-ups (a gochecknoglobals replacement, folding forbidigo's slog patterns into libloglevel, revive forbidden-call-in-wg-go, the golangci-lint cache-salt defect for jacaudi to decide on, and the version-only plugin cache salt). README: forty-eight rules and the widened typeident, panicident and exprident lines. The Phase 3 design's §5.6 and the Phase 4 design's §6.1 gain amendment notes for D170." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `docs: close slice 5a: fail fast on fixed inputs, D177's cells, roadmap and README`, then nothing from `git status --porcelain`, then
`1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a
signing error, follow the Commits rule).

---

## Slice done criteria (design §12.3)

The controller runs these itself after Task 11's review is clean, from `$WT`, showing each output.

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy task ci
rtk proxy go test -count=1 ./analyzers/... ./internal/...
rtk proxy go test -tags e2e -count=1 ./e2e
rtk proxy go test -tags e2e -count=1 ./e2e
rtk proxy go test -tags e2e -count=1 ./e2e
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy sh -c "grep -E '^\| (SR-5|SR-6|SR-15|GS-27|EG-ER3|UP-(19|34|38|40|41|42|43|44|49)) ' RULES.md | grep -cE '\| (GAP|PARTIAL) \| P5'"
rtk proxy bin/custom-gcl config verify -c config/golangci.yml
rtk proxy task floor:check
```
Expected: `task ci` passes (no `task: Failed to run task` line); every `go test` line is `ok`
(three e2e runs in a row); `235 e2e/testdata/upstream/expected.txt`; `0` from the grep (it exits 1
when it counts 0, which is expected); `config verify` prints nothing and exits 0; `floor:check`
passes.

Then measure the whole slice's churn once:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a
rtk proxy bash /tmp/go-tricorder-phase5a/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a /tmp/go-tricorder-phase5a/churn-slice typednilerr logandreturn errunwrap errstrcmp mustcall mainexit libloglevel errstring inband
```
Expected: `stormglass … typednilerr=0 logandreturn=6 errunwrap=0 errstrcmp=22 mustcall=39 mainexit=0 libloglevel=0 errstring=1 inband=0`,
`fleet-cli … typednilerr=0 logandreturn=0 errunwrap=0 errstrcmp=64 mustcall=3 mainexit=0 libloglevel=0 errstring=11 inband=1`,
`diyddns … typednilerr=0 logandreturn=7 errunwrap=1 errstrcmp=27 mustcall=3 mainexit=2 libloglevel=106 errstring=2 inband=1`.

## Parked gate findings

From plan gate 1 (2026-10-16). Each is recorded here instead of changing the plan, with the reason.

1. **For jacaudi (settled design, D133 tension).** `mustcall`'s fixed-input message says "build it
   once in a package-level var". For a `Must*` whose result is mutable (a `*template.Template`
   later given `.Funcs`/`.Parse`, or any `MustNewX(const)` returning mutable state), the hoist
   shares one value across all calls, a difference the message does not name. The message text is
   design §6.5's, settled with D155/D156; changing it is jacaudi's call, not a ruling. Low frequency:
   `regexp` and parse-once templates are safe.
2. **Minor, cosmetic.** Each task's Step 7 has two Run blocks ("Run:" then "Then run:"), inherited
   from the Phase 4b template; both are explicit.
3. **Minor, inherited.** Global Constraints' "fix only within that task's files" and "report the
   actual output" read together as: an `Expected:` mismatch is reported, never forced; a `task ci`
   failure caused by the task's own files is fixed within them. Kept as in Phase 4b.
4. **Minor, provenance.** The design file's Status line still says "Draft"; jacaudi approved the
   design and the run contract together on 2026-10-16 (handoff of that session). Updating the
   design's Status line is left to the slice handoff, not a builder task.
5. **Minor, wording (gate pass 2).** After Task 11, the roadmap's Phase 5 theme list still names
   `regexpinfunc` and UP-11's plural package names as planned; the new "Slice 5a done" status
   bullet records that `mustcall` replaced `regexpinfunc` and UP-11 was declined. Phase 4's section
   kept its theme list the same way.
