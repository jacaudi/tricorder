# go-tricorder Phase 5, slice 5b: concurrency — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development
> (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use
> checkbox (`- [ ]`) syntax for tracking.

**Goal:** Land slice 5b of Phase 5: nine report-only concurrency analyzers (`lockdefer`, `gofatal`,
`golife`, `nocopy`, `sigchan`, `refrecv`, `mutexfield`, `ctxtype`, `ctxerr`) with the shared helpers
they need (`testident.Stops`, `internal/ctorident`, `internal/ifaceident`), the `up065` planted
golden case, the RULES.md rows, and the roadmap, README and Phase 1 design text that record them.
It closes the 11 RULES.md rows design §4.1 gives slice 5b (UP-65, EG-FN4 and UP-58 end PARTIAL
with Phase `—`).

**Architecture:**
- **New analyzers (design §7).** Tasks 1–9 each add one `analyzers/<rule>/` package plus one line in
  `All()`, with module-mode analysistest data in `testdata/a/` (design §5), an
  `e2e/testdata/current/` fixture and golden line, the upstream golden lines design §10.1 predicts,
  the incidental suppressions §10.2 gives, and the rule's RULES.md rows (§10.3). None offers a fix
  (D154).
- **Shared helpers (design §5.0, D170).** Each lands with its first consumer: Task 2 adds
  `testident.Stops` (single-sourcing the stop names `CanStop` uses); Task 3 adds
  `internal/ctorident`, which `nogoinctor` then calls; Task 9 adds `internal/ifaceident`. Tasks 2 and
  3 are `Kind: refactor` for the files they change in place; behaviour there is unchanged.
- **Text (design §13).** Task 10 updates the roadmap, the README count (fifty-seven) and layout lines,
  and the Phase 1 design's §6.8 amendment note.

**Tech Stack:**
- Go 1.27.2 host toolchain; the module targets `go 1.26.0`; analysistest fixture modules say
  `go 1.27`.
- `golang.org/x/tools v0.50.0` (`go/analysis`, `analysistest`, `astutil`, `typeutil`).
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
> - Task 2 is `Kind: refactor` for `internal/testident/testident.go` (the stop-name list and
>   testify stop knowledge are single-sourced for `CanStop`, `StopsVia` and the new `Stops`), and
>   Task 3 for `analyzers/nogoinctor/nogoinctor.go` (it calls `ctorident.Library`; design §4.3): run
>   the blind A/B on that one file only, after the task critic passes. The criterion is that the
>   existing behaviour and messages are unchanged and the shared helper is used instead of a private
>   copy. The new analyzer in the same task has no comparator.
> - A subagent that returns a safety-classifier refusal instead of a result is
>   `PLAN: BLOCKED — security-sensitive: refusal` (feature-workflow boundaries): never retry or
>   rephrase it.
> - For Task 10, also paste **Slice done criteria**. The controller runs those criteria itself
>   after Task 10's review is clean; the builder does not.
> - **The final whole-branch review (owner's standing instructions, carried from Phase 3).** In
>   addition to the usual integration review: (1) instruct the reviewer to verify every decision
>   this slice rests on (design D152–D185 as they bear on §5, §5.0, §7, §10, §12, §13, the "Amended after slice 5a" notes,
>   and this plan's rulings)
>   and every factual claim in the branch against Go best practice and the Go source, with
>   sources, and to list what it could not verify; (2) vet the branch against KISS, DRY, SOLID,
>   YAGNI and Patchbay with the `ponytail:ponytail` skill loaded, with a verdict per principle.

**Run contract:** (verbatim from the design, §15, with `<x>` = `b`; approved by jacaudi 2026-10-16)
- **Integration:** (a) merge locally into `main` when green, then remove the worktree.
- **Base branch:** `main`. Each slice forks from `main` after the previous slice has merged (D152).
- **Remote / forge:** none (`git remote get-url origin` prints "No such remote 'origin'"), so there
  is no push and no PR.
- **Ownership:** github.com/jacaudi/tricorder (the intended path) is owned by the user; moot for
  option (a).
- **Direct push to base branch:** never.
- **Branch / worktree:** `feat/go-tricorder-phase5b` at `.worktrees/feat/go-tricorder-phase5b`.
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

- **Worktree.** `WT` is `~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b`.
  - Every relative path in this plan is relative to `$WT`.
  - When you create or edit a file with an editing tool, give it the absolute path under `$WT`.
  - Write only inside `$WT`. The one exception is the scratch directory
    `/tmp/go-tricorder-phase5b/`, for the churn script, the churn copies and reports, and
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
    shared cache can serve stale issues and stale facts after a rebuild. Slice 5a points
    `task go:lint` at a repo-local cache (the `GCL_CACHE` task var, `bin/gcl-cache`), which `gcl:build`
    deletes after every build. Every task also runs the self-lint once on a fresh cache (Done, below).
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
  implementation (TDD). Task 10 has no Go behaviour; its Test note says what proves it.
- **Golden files.**
  - `e2e/testdata/upstream/expected.txt` is only ever written by
    `go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update`.
    Never hand-edit it. Its line count after each task is in that task's Step "Check the e2e
    goldens" (design §4.3: 235 → 244 across the slice).
  - `e2e/testdata/current/expected.txt` is hand-maintained. Each task gives its full new content;
    replace the whole file with it.
- **Config.** No task changes `config/golangci.yml`. Never enable revive `string-format`,
  `gofumpt`, `gci`, `funcorder`, `decorder` or revive `bare-return`.
- **Analyzer boundaries (design D65, D94, D96, D106, D110, D136, D170; `ctorident` and `ifaceident` are new in this slice).** An analyzer imports only
  `golang.org/x/tools`, the standard library and
  `internal/{gover,scope,typeident,enumident,cobraident,flagident,varident,constident,objident,testident,panicident,exprident,stmtident,ctorident,ifaceident}`.
  It never imports another analyzer. No analyzer offers a `SuggestedFix` (D154).
- **Go style.** The code in this plan already follows the Go 1.26 modern-Go guidelines and lints
  clean under `config/golangci.yml` (it was built and linted as a reference implementation before
  this plan was written). Type it exactly; change it only where a step tells you to.
- **Reference documents are never written.** `~/.config/reference/` and `~/.claude/` are never
  written (D72). This slice changes no go-standards text.
- **Done.** Every task ends with `task ci` passing: `fmt:check`, `tidy:check`, `lint`, `vuln`,
  `test`, `floor:check` and `e2e`. Every task also runs the self-lint once more on a fresh cache,
  and so does a fix round that changes Go code:
  `rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5b/lint-cache.XXXXXX) bin/custom-gcl run'`,
  which must print `0 issues.`. Each block that runs it starts with
  `rtk proxy mkdir -p /tmp/go-tricorder-phase5b`, so the cache directory can always be made.
- **Churn (design D58, D175, §12.2).** The run contract's "session scratchpad" for this run is the
  fixed directory `/tmp/go-tricorder-phase5b/`, because a builder has no access to
  the planning session's scratchpad path.
  - Churn is measured only with `/tmp/go-tricorder-phase5b/churn.sh`, whose content is
    below. Before each use, write the file with an editing tool (overwrite if present); it is the
    same file every time.
  - It takes the worktree, a report directory and one or more rules, and prints one line per
    corpus: `<corpus> total=<n> <rule>=<n> …`.
  - It lints `git archive` copies at pinned commits, made under
    `/tmp/go-tricorder-phase5b/corpora/` on first use, so the corpus repos are only ever read.
  - Compare only the per-rule counts with the task's `Expected:`, never the totals.
  - Run one churn at a time: two runs with the same report directory clobber each other.

```bash
#!/usr/bin/env bash
# churn.sh WT OUT RULE [RULE...] prints, for each Phase 5 churn corpus (design D58,
# D149), the total findings and the count of each named tricorder rule, linting a
# read-only copy made with git archive at the pinned commit under
# /tmp/go-tricorder-phase5b/corpora. OUT is a directory for the JSON
# reports, so runs with different OUT directories do not clobber each other.
set -euo pipefail
wt=$1
outdir=$2
shift 2
root=/tmp/go-tricorder-phase5b/corpora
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
    cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
    rtk proxy mkdir -p /tmp/go-tricorder-phase5b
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
    `cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b`), and run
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
| `analyzers/lockdefer/**`, `e2e/testdata/upstream/up065/up065.go` | 1 | A lock held at an exit or past its block (design §7.1); the planted `Pop` case (§10.1) |
| `internal/testident/**` | 2 | `Stops`; the stop names and testify stop knowledge single-sourced (refactor) |
| `analyzers/gofatal/**` | 2 | A test-stopping call inside a `wg.Go`/`errgroup.Go`/`TryGo` literal (design §7.2) |
| `internal/ctorident/**` | 3 | `Library`: the library-constructor scope (design §5.0) |
| `analyzers/nogoinctor/nogoinctor.go` | 3 | Calls `ctorident.Library` (refactor) |
| `analyzers/golife/**`, `e2e/testdata/upstream/up060/up060.go` | 3 | A goroutine with no stop or wait (design §7.3); the predicted incidental (§10.2) |
| `analyzers/nocopy/**` | 4 | Copies of pointer-method buffer types (design §7.4, D182) |
| `analyzers/sigchan/**` | 5 | Signal-only `chan bool` (design §7.5) |
| `analyzers/refrecv/**` | 6 | Pointer receivers on map, chan and func types (design §7.6) |
| `analyzers/mutexfield/**` | 7 | `*sync.Mutex` / `*sync.RWMutex` fields (design §7.7) |
| `analyzers/ctxtype/**` | 8 | Custom context interfaces and parameters (design §7.8) |
| `internal/ifaceident/**` | 9 | `Foreign`: a method satisfying an imported interface (design §5.0) |
| `analyzers/ctxerr/**`, `e2e/testdata/upstream/up050/up050.go` | 9 | A ctx-taking function that drops cancellation or swallows an error (design §7.9); the predicted incidental (§10.2) |
| `tricorder.go` | 1–9 | One import and one `All()` line per analyzer |
| `e2e/testdata/current/<rule>.go` (`gofatal_test.go` for gofatal), `e2e/testdata/current/expected.txt` | 1–9 | The `current/` fixtures and golden lines |
| `RULES.md` | 1–9 | TR rows and the §10.3 cells |
| `README.md`, `docs/roadmap.md`, `docs/designs/2026-09-27-go-tricorder-design.md` | 10 | Slice-5b text (design §13) |

## Plan-level rulings

These come from the reference implementation this plan reproduces: every analyzer was built,
tested, mutation-checked, linted, churned and run through `task ci` in scratch clones of `main`
(`1bcbfde`), then integrated in task order and run again. Each line: what was decided — why — what
it costs if wrong. "Narrows" means fewer reports than the design's literal text.

**Whole slice**
1. Every analyzer's `doc.go`, TR-row Rule text and `current/` fixture were written for this plan;
   `current/` fixture identifiers carry the rule's name, because every `current/` file shares
   `package fixture` — the design fixes substance, not wording — a wording edit.
2. Churn totals move by ±1 between runs because revive's `epoch-naming`/`package-naming` findings
   are nondeterministic on the corpora; compare only per-rule counts — none.
31. **Known design-literal false positives (plan gate 1; 0 corpus hits; D153):** `lockdefer` reports a
    `fallthrough` case that unlocks only in the next clause, the re-`Lock` of an unlock-before-blocking
    loop (`mu.Unlock(); c.Wait(); mu.Lock()`), and `unlock := mu.Unlock; defer unlock()`; `ctxtype`
    reports a constraint interface such as `interface{ ~int; context.Context }`; `sigchan` reports a
    `chan bool` field inside a type-parameter constraint's struct term — the design's text reports
    them — suppress with a reason; the roadmap follow-ups (Task 10) record the unlock-before-blocking one.

**`lockdefer` (Task 1)**
3. **Narrows.** An exit is not a held-lock exit when the matching unlock (an expression statement on
   an `exprident.Same` receiver) precedes it in its innermost statement list or in any enclosing
   statement list inside the checked statement, never crossing a function literal — §7.1's intent is
   "an exit that still holds the lock"; the literal innermost-list reading reported
   `if err != nil { mu.Unlock(); if x { return a }; return b }` — an exit after an enclosing unlock
   with a re-`Lock` between is still caught, because the re-`Lock` is itself checked.
4. `goto` is always an exit; only `break`/`continue` are tested for a target outside the range — the
   §7.1 qualifier binds to break/continue — a `goto` to a label inside the locked section is a false
   positive (none in the corpora).
5. The checked range ends at the first later unlock statement, its `defer`, or an if/else ending in
   else / a switch (type switches included) with default whose every branch unlocks; that branching
   statement is itself searched for exits; a `select` whose every clause unlocks is not recognized —
   the design names if/else and switch — reported past-the-list.
6. **Narrows.** A lock statement is an expression statement only; a labeled `Lock` is not checked — §7.1 — a
   `goto`-retry around a labeled `Lock` is missed.
7. Lock methods are matched by `FullName` (`(*sync.Mutex).Lock`, `(*sync.RWMutex).Lock`/`RLock`,
   `(sync.Locker).Lock`), so promoted methods and `sync.Locker`-constrained type parameters count;
   the unlock is matched by name on a `Same` receiver; "innermost loop in the same function" uses
   `astutil.PathEnclosingInterval`; a private three-case statement-list helper is not exported to
   `stmtident` (§5.0's list) — three cases repeated.
8. An `RLock` followed by `Unlock` gets "has no matching RUnlock" (gocritic `badLock` also reports
   it) — none.

**`gofatal` and `testident.Stops` (Task 2)**
9. Every testify `require` function and method counts as a stop, `require.New` and
   `TestingT.Errorf` included — §5.0 — a false positive on `require.New(t)` inside a `wg.Go` literal
   (0 in the corpora); a guard would go in `Stops` only.
10. The stop names (`stopsName`) and testify stop knowledge (`testifyStops`) are single-sourced for
    `CanStop`, `StopsVia` and `Stops` (DRY tier A) — `StopsVia`'s probe is unchanged — none. That
    in-place change to `internal/testident/testident.go` is why Task 2 is `Kind: refactor`, where
    design §4.3 lists the task as new.
11. Message labels are "a wg.Go", "an errgroup.Go" and "an errgroup.TryGo"; `<call>` is
    `exprident.Print` of the whole call; only a function-literal argument is checked — §7.2 —
    `wg.Go(named)` is missed.
12. The `WaitGroup.Go`/`errgroup` method names are written in both `gofatal` and `nogoinctor`'s
    `spawner` — §5.0's helper list is closed and the two sets differ (`TryGo` vs `time.AfterFunc`) —
    two copies of two strings (a follow-up).

**`golife` and `ctorident` (Task 3)**
13. `ctorident.Library` returns false for package `main`, so `nogoinctor` drops its own `main`
    early return; `nogoinctor`'s testdata is unchanged and its corpus output is identical before and
    after — none.
14. "Loops forever" = a top-level statement of the goroutine body (label unwrapped) is a `for` with no
    condition and no `return`, `break` or `goto` inside it outside function literals; any `break`
    counts as an exit — a `goto` out makes "forever" false — an inner `switch … break` gets the plain
    message, still reported.
15. **Narrows.** "Mentions" is type-based anywhere in the body (nested literals and type expressions included)
    plus any `select`; `context.Context` is matched exactly; `sync.Cond` and `errgroup.Group` count by
    value or pointer; in `go x.m()` the receiver is not judged, `m`'s body is; a func-variable callee
    is judged by its arguments alone — §7.3 — misses only.
16. `cobraident.FuncDecls` is reused to find the callee's declaration (as `mainexit` does) — reuse
    beats a copy — a follow-up moves it to a neutral package.

**`nocopy` (Task 4)**
17. "Types `copylocks` covers" is copylocks' own `lockPath` test, ported (x/tools v0.50.0
    `copylock.go`) — exact parity with the enabled linter — none.
18. **Narrows.** "A value parameter" is a non-interface parameter (type parameters count); builtins use the
    call-site signature, so `append(h.bufs, *b)` is reported and `fmt.Println(*b)` is not — §7.4 —
    copies into `any` are missed.
19. A dereference of any operand counts, `*f()` included (copylocks skips it); `_ = buf` is
    reported; a blank range value is not; the comma-ok map read's first value is used — §7.4 — a false
    positive on `x := *bytes.NewBuffer(b)` (none in the corpora).
20. **Narrows.** Clause 3 is slice, array or map only (`range &arr` and range-over-func are not reported); clause 4
    covers `FuncDecl` and `FuncLit` parameters and value receivers, an unnamed one reported at its
    type; composite-literal elements and channel sends are not reported — §7.4's list — misses.

**`sigchan` (Task 5)**
21. A field given a fresh local channel (`S{f: local}`, `s.f = local`, `S{local}`) counts as created
    with `make`, and the local is handed on, one hop into a field only — the design's evidence
    (stormglass `internal/prometheus/writer.go:33`) has exactly this shape — one more report per
    constructor storing a fresh local.
22. **Narrows.** Parameters and named results are never reported; "exported" applies to package-level variables
    and fields only; "chan bool" is an unnamed channel type (any direction, through aliases) whose
    element is `bool`; any use §7.5 does not list blocks the report; `case _ = <-ch` and
    `for _ = range ch` are discards; a declared-but-unvalued `var ch chan bool` counts as creation —
    §7.5 — misses only, except an unused dead variable, which `unused` also reports.

**`refrecv` (Task 6)**
23. "Assigns through its receiver" is an assignment whose left side is `*r`, anywhere in the method
    body (literals included); passing `r` to a decoder does not count; generated files count for the
    reassign check; "first in source order" is in a non-generated file; the report is at the receiver
    field — §7.6 — a false positive on a delegating decoder (suppress with a reason).

**`mutexfield` (Task 7)**
24. Every struct type expression is checked (package-level, local, anonymous); only exactly
    `*sync.Mutex` / `*sync.RWMutex` (through aliases) is reported, not containers or pointers to a
    defined type over a mutex; the message prints the resolved type; each name of `a, b *sync.Mutex`
    is reported — §7.7 — extra hits on local structs (0 in the corpora).

**`ctxtype` (Task 8)**
25. **Narrows.** `context.Context` is found through `typeutil.Dependencies(pass.Pkg)`; clause 1 visits every
    `TypeSpec` (locals included, aliases skipped) with one `types.Implements` on the underlying
    interface; clause 2 checks `FuncDecl` and `FuncLit` parameters only, not interface method specs
    or func types; `...Context`, `[]Context` and `**T` are not reported; an unnamed parameter prints as
    `_`; `<T>` is the source text (`exprident.Print`) — §7.8 — misses only.

**`ctxerr` and `ifaceident` (Task 9)**
26. `ifaceident.Foreign` compares the method with every method (embedded included) of each exported
    package-level interface in `pkg.Imports()`, by name and `types.Identical` (which ignores
    receivers) — §5.0 — none.
27. The swallows clause matches on the callee's signature (`info.Types[call.Fun]`), so function values
    count; "takes a context.Context argument" means the callee has such a parameter; `defer f(ctx)`
    counts — §7.9's smallest go/types reading — fleet-cli `applyMetadata`-style function-value hits.
    **Narrows (plan gate 1, S1):** the call a `go` statement starts is not a swallows candidate (calls
    in its arguments still are): its error has nowhere to go (D181), and "return the error" would
    mean waiting for the goroutine, a change the message does not name (D133) — 0 corpus hits
    change.
28. One diagnostic per function; the cancellation message wins and reads "reads ctx.Err()" also for
    `context.Cause`; `Err` is matched by method object (promotion included); the `CanStop` exemption is
    for parameters, not the receiver; the logger and `ctx.Value` Ignores follow from the Reports clauses
    (those calls return no `error`) — §7.9 — wording; a suite method holding `t` in its receiver is
    reported.
29. **Known false positives beyond the design's (D153):** functions whose job is to inspect
    cancellation (diyddns `feed/hub.go:69` `causeOf`, `feed/stream.go:110` `runStream`,
    `auth/hmac.go:43` `storeRejection`) get the cancellation message; suppress with
    `//nolint:tricorder // ctxerr: <why>`. Churn is 14/4/27: the design's 14/3/26 counted the swallows
    clause only — none.

**Plan file name**
30. This plan is `docs/plans/2026-10-17-go-tricorder-phase5b-implementation.md`; Task 10's roadmap
    text links it by that name.

## Review Focus

1. **Locks and exits** (`lockdefer`): every exit kind, enclosing unlocks, branching unlocks, loops —
   pinned by `analyzers/lockdefer/testdata/a`.
2. **Goroutine lifetime** (`golife`) and its boundary with `nogoinctor` (constructors): pinned by
   `analyzers/golife/testdata/a/ctor.go`, and `nogoinctor`'s unchanged testdata.
3. **Types through aliases, pointers and generics** (`nocopy`, `refrecv`, `mutexfield`, `ctxtype`):
   pinned by each fixture's alias and generic cases.
4. **Generated files and `_test.go` files**: generated files skipped via `scope.Files`; test files
   checked per design §7.x's Files lines.
5. **Self-lint**: every new analyzer runs over go-tricorder from the task that adds it.

---

### Task 1: `lockdefer` (design §7.1, D180; UP-65, EG-FN4), with the `up065` planted case

**Files:**
- Create: `analyzers/lockdefer/doc.go`, `analyzers/lockdefer/lockdefer.go`, `analyzers/lockdefer/lockdefer_test.go`, `analyzers/lockdefer/testdata/a/a_test.go`, `analyzers/lockdefer/testdata/a/branches.go`, `analyzers/lockdefer/testdata/a/defers.go`, `analyzers/lockdefer/testdata/a/exits.go`, `analyzers/lockdefer/testdata/a/gen.go`, `analyzers/lockdefer/testdata/a/go.mod`, `analyzers/lockdefer/testdata/a/ignored.go`, `analyzers/lockdefer/testdata/a/kinds.go`, `analyzers/lockdefer/testdata/a/loops.go`, `e2e/testdata/current/lockdefer.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `e2e/testdata/upstream/up065/up065.go`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `exprident.Same`/`Pure`, `stmtident.Lists`, `astutil.PathEnclosingInterval`, `scope.Files`.
- Produces: `lockdefer.Analyzer`.

- [ ] **Step 1: Write the failing tests.** 

Create `analyzers/lockdefer/lockdefer_test.go`:

```go
package lockdefer_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/lockdefer"
)

func TestLockdefer(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), lockdefer.Analyzer, "./...")
}
```

Create `analyzers/lockdefer/testdata/a/a_test.go`:

```go
package a

import (
	"sync"
	"testing"
)

// Test files are checked.
func TestLocked(t *testing.T) {
	var mu sync.Mutex
	mu.Lock() // want `^mu.Lock is still held at the return on line 14;`
	if testing.Short() {
		t.Log("short")
		return
	}
	mu.Unlock()
}
```

Create `analyzers/lockdefer/testdata/a/branches.go`:

```go
package a

// An if/else chain ending in else, or a switch with default, whose every
// branch unlocks as a top-level statement, releases the lock.

func (s *store) ifElse(k string) int {
	s.mu.Lock()
	if v, ok := s.m[k]; ok {
		s.mu.Unlock()
		return v
	} else if k == "" {
		s.mu.Unlock()
	} else {
		delete(s.m, k)
		s.mu.Unlock()
	}
	return 0
}

func (s *store) switchDefault(k string, mode int) int {
	s.mu.Lock()
	switch mode {
	case 0:
		v := s.m[k]
		s.mu.Unlock()
		return v
	case 1:
		s.mu.Unlock()
	default:
		delete(s.m, k)
		s.mu.Unlock()
	}
	return 0
}

func (s *store) typeSwitchDefault(x any) int {
	s.mu.Lock()
	switch x := x.(type) {
	case string:
		v := s.m[x]
		s.mu.Unlock()
		return v
	default:
		s.mu.Unlock()
	}
	return 0
}

// An exit inside such a branch, before its unlock, holds the lock.

func (s *store) exitInBranch(k string, strict bool) int {
	s.mu.Lock() // want `still held at the return on line 55;`
	if v, ok := s.m[k]; ok {
		if strict {
			return v
		}
		s.mu.Unlock()
	} else {
		s.mu.Unlock()
	}
	return 0
}

// A branch that does not unlock, or a chain with no else or no default,
// leaves the lock held past the list.

func (s *store) ifWithoutElse(k string) {
	s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block;`
	if _, ok := s.m[k]; ok {
		s.mu.Unlock()
	}
}

func (s *store) branchWithoutUnlock(k string) {
	s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block;`
	if _, ok := s.m[k]; ok {
		s.mu.Unlock()
	} else {
		delete(s.m, k)
	}
}

func (s *store) switchWithoutDefault(mode int) {
	s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block;`
	switch mode {
	case 0:
		s.mu.Unlock()
	case 1:
		s.mu.Unlock()
	}
}

func (s *store) nestedUnlock(k string) {
	s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block;`
	if _, ok := s.m[k]; ok {
		if k != "" {
			s.mu.Unlock()
		}
	} else {
		s.mu.Unlock()
	}
}
```

Create `analyzers/lockdefer/testdata/a/defers.go`:

```go
package a

import (
	"log"
	"sync"
)

// A defer of the unlock later in the same list, with no exit before it,
// satisfies the lock.

func (s *store) deferred(k string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if k == "" {
		return 0
	}
	return s.m[k]
}

func (s *store) deferredLater(k string) int {
	s.mu.Lock()
	v := s.m[k]
	defer s.mu.Unlock()
	if v == 0 {
		return -1
	}
	return v
}

func (s *store) deferredClosure(k string) int {
	s.mu.Lock()
	defer func() {
		if r := recover(); r != nil {
			log.Print(r)
		}
		s.mu.Unlock()
	}()
	if k == "" {
		panic("empty key")
	}
	return s.m[k]
}

// An exit before the defer holds the lock there.

func (s *store) deferTooLate(k string) int {
	s.mu.Lock() // want `^s.mu.Lock is still held at the return on line 49;`
	if k == "" {
		return 0
	}
	defer s.mu.Unlock()
	return s.m[k]
}

// A defer of another lock's unlock, or of a closure that does not unlock,
// does not count.

type pair struct {
	a, b sync.Mutex
}

func (p *pair) wrongDefer() {
	p.a.Lock() // want `^p.a.Lock has no matching Unlock in this block; call defer p.a.Unlock\(\) right after it \(a deferred unlock runs when the function returns, not where the unlock is now, and also on panic\) \(Uber: defer to clean up\)$`
	defer p.b.Unlock()
}

func (s *store) closureWithoutUnlock() {
	s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block;`
	defer func() { log.Print("done") }()
}
```

Create `analyzers/lockdefer/testdata/a/exits.go`:

```go
package a

import (
	"errors"
	"sync"
)

var errMissing = errors.New("missing")

type store struct {
	mu sync.Mutex
	m  map[string]int
}

// Each exit kind, held between the lock and its unlock.

func (s *store) pop(k string) (int, bool) {
	s.mu.Lock() // want `^s.mu.Lock is still held at the return on line 21; call defer s.mu.Unlock\(\) right after it \(a deferred unlock runs when the function returns, not where the unlock is now, and also on panic\) \(Uber: defer to clean up\)$`
	v, ok := s.m[k]
	if !ok {
		return 0, false
	}
	delete(s.m, k)
	s.mu.Unlock()
	return v, true
}

func (s *store) mustGet(k string) int {
	s.mu.Lock() // want `^s.mu.Lock is still held at the panic on line 32;`
	v, ok := s.m[k]
	if !ok {
		panic(errMissing)
	}
	s.mu.Unlock()
	return v
}

func (s *store) orZero(k string) (v int) {
	s.mu.Lock() // want `^s.mu.Lock is still held at the goto on line 41;`
	if _, ok := s.m[k]; !ok {
		goto done
	}
	v = s.m[k]
	s.mu.Unlock()
done:
	return v
}

// A break or continue leaving the checked range is an exit.

func (s *store) firstMissing(keys []string) string {
	var missing string
	for _, k := range keys {
		s.mu.Lock() // want `^s.mu.Lock is still held at the break on line 58; move the locked section into a function or closure that calls defer s.mu.Unlock\(\) \(a defer directly in the loop would hold the lock until the function returns\) \(Uber: defer to clean up\)$`
		_, ok := s.m[k]
		if !ok {
			missing = k
			break
		}
		s.mu.Unlock()
	}
	return missing
}

func (s *store) count(keys []string) int {
	n := 0
	for _, k := range keys {
		s.mu.Lock() // want `^s.mu.Lock is still held at the continue on line 70; move the locked section`
		if _, ok := s.m[k]; !ok {
			continue
		}
		n++
		s.mu.Unlock()
	}
	return n
}

func (s *store) labeled(rows [][]string) int {
	n := 0
rows:
	for _, row := range rows {
		s.mu.Lock() // want `still held at the continue on line 85;`
		for _, k := range row {
			if _, ok := s.m[k]; !ok {
				continue rows
			}
		}
		n++
		s.mu.Unlock()
	}
	return n
}

func (s *store) inSwitch(k string, mode int) int {
	v := 0
	switch mode {
	case 1:
		s.mu.Lock() // want `still held at the break on line 100;`
		if _, ok := s.m[k]; !ok {
			break
		}
		v = s.m[k]
		s.mu.Unlock()
	}
	return v
}

// The first exit is named, even when there is no unlock at all.

func (s *store) twoExits(k string) int {
	s.mu.Lock() // want `still held at the return on line 113;`
	if k == "" {
		return 0
	}
	if k == "x" {
		return 1
	}
	return s.m[k]
}

// An exit in a nested block before the unlock in that block is held.

func (s *store) nestedExit(k string, strict bool) int {
	s.mu.Lock() // want `still held at the return on line 127;`
	if _, ok := s.m[k]; !ok {
		if strict {
			return -1
		}
		s.mu.Unlock()
		return 0
	}
	v := s.m[k]
	s.mu.Unlock()
	return v
}

// An unlock in an enclosing list, between the exit's list and the lock's,
// that precedes the exit releases the lock on every path to it.

func (s *store) enclosingUnlock(k string, strict bool) error {
	s.mu.Lock()
	if _, ok := s.m[k]; !ok {
		s.mu.Unlock()
		if strict {
			return errMissing
		}
		return nil
	}
	s.mu.Unlock()
	return nil
}

func (s *store) deepUnlock(keys []string) int {
	s.mu.Lock()
	if len(keys) == 0 {
		s.mu.Unlock()
		for _, k := range keys {
			if k == "" {
				return -1
			}
		}
		return 0
	}
	s.mu.Unlock()
	return len(keys)
}

// An unlock in an enclosing list after the nested exit does not.

func (s *store) deepUnlockAfter(keys []string) int {
	s.mu.Lock() // want `still held at the return on line 175;`
	if len(keys) == 0 {
		for _, k := range keys {
			if k == "" {
				return -1
			}
		}
		s.mu.Unlock()
		return 0
	}
	s.mu.Unlock()
	return len(keys)
}

// A re-Lock after the enclosing unlock is a lock statement of its own, checked
// on its own.

func (s *store) relock(k string, strict bool) int {
	s.mu.Lock()
	if _, ok := s.m[k]; !ok {
		s.mu.Unlock()
		if strict {
			s.mu.Lock() // want `still held at the return on line 194;`
			return -1
		}
		return 0
	}
	s.mu.Unlock()
	return 1
}
```

Create `analyzers/lockdefer/testdata/a/gen.go`:

```go
// Code generated by hand for the lockdefer test. DO NOT EDIT.

package a

import "sync"

// Generated files are not checked: this lock is never unlocked.
func generated(mu *sync.Mutex) {
	mu.Lock()
}
```

Create `analyzers/lockdefer/testdata/a/go.mod`:

```
module a

go 1.27
```

Create `analyzers/lockdefer/testdata/a/ignored.go`:

```go
package a

import "sync"

// Straight-line Lock … Unlock with no exit between is not reported (D180).

func (s *store) get(k string) int {
	s.mu.Lock()
	v := s.m[k]
	s.mu.Unlock()
	return v
}

func (s *store) twoSections(a, b string) int {
	s.mu.Lock()
	x := s.m[a]
	s.mu.Unlock()
	s.mu.Lock()
	y := s.m[b]
	s.mu.Unlock()
	return x + y
}

// A lock reached through a call is skipped: its unlock can't be matched.

func (s *store) self() *store { return s }

func (s *store) throughCall(k string) int {
	s.self().mu.Lock()
	if k == "" {
		return 0
	}
	return s.m[k]
}

func (c *cache) readLocker(k string) int {
	c.rw.RLocker().Lock()
	return c.m[k]
}

// Lock methods of other types are not sync locks.

type gate struct{ open bool }

func (g *gate) Lock()   { g.open = false }
func (g *gate) Unlock() { g.open = true }

func useGate(g *gate, fn func() bool) {
	g.Lock()
	if fn() {
		return
	}
	g.Unlock()
}

// Only an expression statement is a lock: a method value is not.

func lockValue(mu *sync.Mutex) {
	lock := mu.Lock
	lock()
}
```

Create `analyzers/lockdefer/testdata/a/kinds.go`:

```go
package a

import "sync"

// sync.RWMutex's Lock and RLock, a promoted Lock, sync.Locker and a type
// parameter constrained by it are all locks.

type cache struct {
	rw sync.RWMutex
	m  map[string]int
}

func (c *cache) get(k string) (int, bool) {
	c.rw.RLock() // want `^c.rw.RLock is still held at the return on line 17; call defer c.rw.RUnlock\(\) right after it`
	v, ok := c.m[k]
	if !ok {
		return 0, false
	}
	c.rw.RUnlock()
	return v, true
}

func (c *cache) set(k string, v int) {
	c.rw.Lock() // want `^c.rw.Lock has no matching Unlock in this block; call defer c.rw.Unlock\(\) right after it`
	c.m[k] = v
}

func (c *cache) mismatched(k string) {
	c.rw.RLock() // want `^c.rw.RLock has no matching RUnlock in this block;`
	delete(c.m, k)
	c.rw.Unlock()
}

func (c *cache) readThenWrite(k string) {
	c.rw.RLock()
	_, ok := c.m[k]
	c.rw.RUnlock()
	if !ok {
		c.rw.Lock()
		c.m[k] = 0
		c.rw.Unlock()
	}
}

type counter struct {
	sync.Mutex
	n int
}

func (c *counter) inc() {
	c.Lock() // want `^c.Lock has no matching Unlock in this block;`
	c.n++
}

func withLocker(l sync.Locker, fn func() bool) {
	l.Lock() // want `^l.Lock is still held at the return on line 58;`
	if !fn() {
		return
	}
	l.Unlock()
}

func withParam[L sync.Locker](l L, fn func()) {
	l.Lock() // want `^l.Lock has no matching Unlock in this block;`
	fn()
}

// Straight-line sections are not reported (D180).

func (c *cache) straight(k string) int {
	c.rw.RLock()
	v := c.m[k]
	c.rw.RUnlock()
	return v
}

func lockerStraight(l sync.Locker, fn func()) {
	l.Lock()
	fn()
	l.Unlock()
}
```

Create `analyzers/lockdefer/testdata/a/loops.go`:

```go
package a

// In a loop, the advice is to move the locked section into a function.

func (s *store) lockEach(keys []string) {
	for _, k := range keys {
		s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block; move the locked section into a function or closure that calls defer s.mu.Unlock\(\) \(a defer directly in the loop would hold the lock until the function returns\) \(Uber: defer to clean up\)$`
		delete(s.m, k)
	}
}

func (s *store) lockFor(n int) {
	for i := 0; i < n; i++ {
		if i%2 == 0 {
			s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block; move the locked section`
		}
	}
}

// A function literal is not in the loop that encloses it.

func (s *store) closureInLoop(keys []string) {
	for _, k := range keys {
		func() {
			s.mu.Lock() // want `^s.mu.Lock is still held at the return on line 27; call defer s.mu.Unlock\(\) right after it`
			if k == "" {
				return
			}
			delete(s.m, k)
			s.mu.Unlock()
		}()
	}
}

// A break or continue whose target is inside the checked range, and an exit
// inside a function literal, are not exits.

func (s *store) innerBranches(rows [][]string) int {
	n := 0
	s.mu.Lock()
	for _, row := range rows {
		for _, k := range row {
			if k == "" {
				continue
			}
			if k == "stop" {
				break
			}
			n += s.m[k]
		}
		switch len(row) {
		case 0:
			fallthrough
		case 1:
			break
		}
		select {
		default:
			break
		}
	}
	s.mu.Unlock()
	return n
}

func (s *store) innerLabel(rows [][]string) int {
	n := 0
	s.mu.Lock()
outer:
	for _, row := range rows {
		for _, k := range row {
			if k == "" {
				continue outer
			}
			if k == "stop" {
				break outer
			}
			n += s.m[k]
		}
	}
	s.mu.Unlock()
	return n
}

func (s *store) exitInLiteral(keys []string) {
	s.mu.Lock()
	each(keys, func(k string) {
		if k == "" {
			return
		}
		panic(k)
	})
	s.mu.Unlock()
}

func each(keys []string, fn func(string)) {
	for _, k := range keys {
		fn(k)
	}
}

// An exit preceded by the unlock in its own list is not held.

func (s *store) unlockBeforeExit(keys []string) int {
	n := 0
	for _, k := range keys {
		s.mu.Lock()
		if _, ok := s.m[k]; !ok {
			s.mu.Unlock()
			continue
		}
		n++
		s.mu.Unlock()
	}
	return n
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy go test -count=1 ./analyzers/lockdefer
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/analyzers/lockdefer [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/lockdefer: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b/analyzers/lockdefer
```

- [ ] **Step 3: Implement.** The analyzer and the `All()` line.

Create `analyzers/lockdefer/doc.go`:

```go
// Package lockdefer reports a sync lock still held at a return, panic, goto
// or a break or continue that leaves its statement list, or past the end of
// that list, where a deferred unlock would release it (Uber: defer to clean
// up; Effective Go: defer; Phase 5 design §7.1).
//
// A short straight-line section, Lock … Unlock with no exit between, is not
// reported (D180).
package lockdefer
```

Create `analyzers/lockdefer/lockdefer.go`:

```go
package lockdefer

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/astutil"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
)

// Analyzer reports a lock still held at an exit or past its statement list.
var Analyzer = &analysis.Analyzer{
	Name: "lockdefer",
	Doc:  "reports a sync lock still held at an exit or past its statement list; defer the unlock (Uber: defer to clean up)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-lockdefer",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		stmtident.Lists(f, func(list []ast.Stmt) {
			for i, stmt := range list {
				if l, ok := lockStmt(pass.TypesInfo, stmt); ok {
					check(pass, f, l, list[i+1:])
				}
			}
		})
	}
	return nil, nil
}

// lock is a lock statement x.Lock() or x.RLock().
type lock struct {
	call   *ast.CallExpr
	x      ast.Expr // the receiver, effect-free
	name   string   // Lock or RLock
	unlock string   // Unlock or RUnlock
}

// lockStmt returns the lock stmt takes when stmt is an expression statement
// calling (*sync.Mutex).Lock, (*sync.RWMutex).Lock or RLock, or
// sync.Locker.Lock on an effect-free receiver. A lock reached through a call
// is skipped: its unlock can't be matched.
func lockStmt(info *types.Info, stmt ast.Stmt) (lock, bool) {
	es, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return lock{}, false
	}
	call, ok := ast.Unparen(es.X).(*ast.CallExpr)
	if !ok {
		return lock{}, false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	fn, isFunc := typeutil.Callee(info, call).(*types.Func)
	if !ok || !isFunc || !exprident.Pure(info, sel.X) {
		return lock{}, false
	}
	switch fn.FullName() {
	case "(*sync.Mutex).Lock", "(*sync.RWMutex).Lock", "(sync.Locker).Lock":
		return lock{call, sel.X, fn.Name(), "Unlock"}, true
	case "(*sync.RWMutex).RLock":
		return lock{call, sel.X, fn.Name(), "RUnlock"}, true
	}
	return lock{}, false
}

// check reports l unless rest, the statements after it in its list, releases
// it with no exit before: an unlock, a deferred unlock, or an if/else chain
// or switch whose every branch unlocks.
func check(pass *analysis.Pass, file *ast.File, l lock, rest []ast.Stmt) {
	info := pass.TypesInfo
	x := exprident.Print(l.x)
	advice := fmt.Sprintf("call defer %s.%s() right after it (a deferred unlock runs when the function returns, not where the unlock is now, and also on panic)", x, l.unlock)
	if inLoop(file, l.call) {
		advice = fmt.Sprintf("move the locked section into a function or closure that calls defer %s.%s() (a defer directly in the loop would hold the lock until the function returns)", x, l.unlock)
	}
	for _, stmt := range rest {
		if l.unlocks(info, stmt) || l.defers(info, stmt) {
			return
		}
		if exit, kind := l.exit(info, stmt); exit != nil {
			pass.Reportf(l.call.Pos(), "%s.%s is still held at the %s on line %d; %s (Uber: defer to clean up)", x, l.name, kind, pass.Fset.Position(exit.Pos()).Line, advice)
			return
		}
		if l.releases(info, stmt) {
			return
		}
	}
	pass.Reportf(l.call.Pos(), "%s.%s has no matching %s in this block; %s (Uber: defer to clean up)", x, l.name, l.unlock, advice)
}

// inLoop reports whether call's innermost enclosing loop, not crossing a
// function literal, is in the same function: a defer there would hold every
// iteration's lock until the function returns.
func inLoop(file *ast.File, call *ast.CallExpr) bool {
	path, _ := astutil.PathEnclosingInterval(file, call.Pos(), call.End())
	for _, n := range path {
		switch n.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			return true
		case *ast.FuncLit, *ast.FuncDecl:
			return false
		}
	}
	return false
}

// unlocks reports whether stmt is the expression statement x.Unlock(), or
// x.RUnlock() for an RLock.
func (l lock) unlocks(info *types.Info, stmt ast.Stmt) bool {
	es, ok := stmt.(*ast.ExprStmt)
	return ok && l.isUnlock(info, es.X)
}

// defers reports whether stmt is defer x.Unlock(), or defer of a function
// literal whose body calls it.
func (l lock) defers(info *types.Info, stmt ast.Stmt) bool {
	d, ok := stmt.(*ast.DeferStmt)
	if !ok {
		return false
	}
	if l.isUnlock(info, d.Call) {
		return true
	}
	lit, ok := ast.Unparen(d.Call.Fun).(*ast.FuncLit)
	if !ok {
		return false
	}
	found := false
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok && l.isUnlock(info, e) {
			found = true
		}
		_, isLit := n.(*ast.FuncLit)
		return !found && !isLit
	})
	return found
}

// isUnlock reports whether e calls l's unlock method on a receiver that is
// the same expression as the lock's.
func (l lock) isUnlock(info *types.Info, e ast.Expr) bool {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	fn, isFunc := typeutil.Callee(info, call).(*types.Func)
	return ok && isFunc && fn.Name() == l.unlock && exprident.Same(info, sel.X, l.x)
}

// releases reports whether stmt is an if/else chain ending in else, or a
// switch or type switch with a default clause, every branch of which has the
// unlock as a top-level statement.
func (l lock) releases(info *types.Info, stmt ast.Stmt) bool {
	unlocked := func(list []ast.Stmt) bool {
		return slices.ContainsFunc(list, func(s ast.Stmt) bool { return l.unlocks(info, s) })
	}
	switch s := stmt.(type) {
	case *ast.IfStmt:
		for unlocked(s.Body.List) {
			switch e := s.Else.(type) {
			case *ast.IfStmt:
				s = e
			case *ast.BlockStmt:
				return unlocked(e.List)
			default:
				return false
			}
		}
	case *ast.SwitchStmt:
		return everyClause(s.Body, unlocked)
	case *ast.TypeSwitchStmt:
		return everyClause(s.Body, unlocked)
	}
	return false
}

// everyClause reports whether body, a switch body, has a default clause and
// unlocked holds for the statements of every clause.
func everyClause(body *ast.BlockStmt, unlocked func([]ast.Stmt) bool) bool {
	hasDefault := false
	for _, stmt := range body.List {
		clause, ok := stmt.(*ast.CaseClause)
		if !ok || !unlocked(clause.Body) {
			return false
		}
		hasDefault = hasDefault || clause.List == nil
	}
	return hasDefault
}

// exit returns the first exit in stmt, in source order, and its kind: a
// return, goto or panic call, or a break or continue whose target is not
// inside stmt, nested anywhere but in a function literal, that no unlock
// precedes in a statement list holding it.
func (l lock) exit(info *types.Info, stmt ast.Stmt) (ast.Node, string) {
	var (
		found ast.Node
		kind  string
		stack []ast.Node // the nodes inside stmt enclosing the one visited
	)
	ast.Inspect(stmt, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if _, ok := n.(*ast.FuncLit); ok || found != nil {
			return false
		}
		if k, ok := exitKind(info, n, stack); ok && !l.unlockedBefore(info, n, stack) {
			found, kind = n, k
			return false
		}
		stack = append(stack, n)
		return true
	})
	return found, kind
}

// exitKind names n when it is an exit, given the nodes enclosing it inside
// the statement being checked.
func exitKind(info *types.Info, n ast.Node, stack []ast.Node) (string, bool) {
	switch n := n.(type) {
	case *ast.ReturnStmt:
		return "return", true
	case *ast.CallExpr:
		return "panic", objident.Builtin(info, n, "panic")
	case *ast.BranchStmt:
		if n.Tok == token.GOTO {
			return "goto", true
		}
		// A fallthrough stays in its switch.
		if n.Tok == token.BREAK || n.Tok == token.CONTINUE {
			return n.Tok.String(), !targetInside(info, n, stack)
		}
	}
	return "", false
}

// targetInside reports whether the statement branch, a break or continue,
// leaves is one of stack's: its label's statement, or for an unlabeled
// branch any loop, and for an unlabeled break also any switch or select.
func targetInside(info *types.Info, branch *ast.BranchStmt, stack []ast.Node) bool {
	return slices.ContainsFunc(stack, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.LabeledStmt:
			return branch.Label != nil && info.Uses[branch.Label] == info.Defs[n.Label]
		case *ast.ForStmt, *ast.RangeStmt:
			return branch.Label == nil
		case *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
			return branch.Label == nil && branch.Tok == token.BREAK
		}
		return false
	})
}

// unlockedBefore reports whether an unlock precedes the exit n in a
// statement list that holds it: its innermost one, or any enclosing one
// inside the checked statement (stack never enters a function literal). An
// unlock there runs on every path to n, so this narrows design §7.1's "its
// own innermost statement list" (plan-level ruling 3): the inner return in
// if err != nil { mu.Unlock(); if x { return a }; return b } holds no lock.
func (l lock) unlockedBefore(info *types.Info, n ast.Node, stack []ast.Node) bool {
	child := n
	for _, parent := range slices.Backward(stack) {
		if list, ok := body(parent); ok {
			i := slices.IndexFunc(list, func(s ast.Stmt) bool { return s == child })
			if i > 0 && slices.ContainsFunc(list[:i], func(s ast.Stmt) bool { return l.unlocks(info, s) }) {
				return true
			}
		}
		child = parent
	}
	return false
}

// body returns the statement list n holds, as stmtident.Lists visits it: the
// body of a block, a case clause or a select clause.
func body(n ast.Node) ([]ast.Stmt, bool) {
	switch n := n.(type) {
	case *ast.BlockStmt:
		return n.List, true
	case *ast.CaseClause:
		return n.Body, true
	case *ast.CommClause:
		return n.Body, true
	}
	return nil, false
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
	"github.com/jacaudi/tricorder/analyzers/lockdefer"
```

Replacement 2 of 2. Replace

```go
		libpanic.Analyzer,
```

with

```go
		libpanic.Analyzer,
		lockdefer.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy go test -count=1 ./analyzers/lockdefer
```

Expected:

```
ok  	github.com/jacaudi/tricorder/analyzers/lockdefer
```

- [ ] **Step 5: Add the `current/` case, the planted `up065` case, the golden line and the RULES.md rows.** 

In `RULES.md`, make these 3 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 3. Replace

```markdown
| <a id="tr-libpanic"></a>TR-libpanic | `panic` in library code outside `Must*`, `init` and recovering functions | go-standards §4.5; D36, D79, D85, D87; Phase 3 design §5.6 | tricorder `libpanic` | ENFORCED | P3 |
```

with

```markdown
| <a id="tr-libpanic"></a>TR-libpanic | `panic` in library code outside `Must*`, `init` and recovering functions | go-standards §4.5; D36, D79, D85, D87; Phase 3 design §5.6 | tricorder `libpanic` | ENFORCED | P3 |
| <a id="tr-lockdefer"></a>TR-lockdefer | `Lock` / `RLock` of a `sync.Mutex`, `sync.RWMutex` or `sync.Locker` on an effect-free receiver (a lock reached through a call is skipped) still held at a `return`, `goto`, `panic` or a `break` / `continue` that leaves the checked statements, with no unlock before it in its own or an enclosing statement list, or past the end of its statement list with no later unlock, deferred unlock (`defer x.Unlock()` or a deferred closure that calls it), `if`/`else` chain ending in `else` or `switch` with `default` that unlocks in every branch; in a loop the advice is a function or closure that defers the unlock. Straight-line `Lock`…`Unlock` with no exit between is not reported (D180) | U#defer-to-clean-up, Effective Go #defer; D180; Phase 5 design §7.1 | tricorder `lockdefer` | ENFORCED | P5 |
```

Replacement 2 of 3. Replace

```markdown
| EG-FN4 | Defer Unlock/Close near acquisition | Effective Go #defer | bodyclose/sqlclosecheck cover HTTP/SQL only; GAP #7 | GAP | P5 |
```

with

```markdown
| EG-FN4 | Defer Unlock/Close near acquisition | Effective Go #defer | tricorder `lockdefer` — missing: straight-line `Lock`…`Unlock` (declined, D180); `Close` follows D38 | PARTIAL | — |
```

Replacement 3 of 3. Replace

```markdown
| UP-65 | `defer` for cleanup (Unlock, Close) | U#defer-to-clean-up | — (`Lock()` without `defer Unlock()`; `Close` follows D38) | GAP | P5 |
```

with

```markdown
| UP-65 | `defer` for cleanup (Unlock, Close) | U#defer-to-clean-up | tricorder `lockdefer` (a lock held at an exit or past its block) — missing: straight-line `Lock`…`Unlock` with no exit between (declined, D180); `Close` follows D38 | PARTIAL | — |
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
lockdefer: lockdefer.go:7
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

Create `e2e/testdata/current/lockdefer.go`:

```go
package fixture

import "sync"

// lockdeferPop returns while still holding mu; lockdefer wants a deferred unlock.
func lockdeferPop(mu *sync.Mutex, m map[string]int, k string) (int, bool) {
	mu.Lock()
	v, ok := m[k]
	if !ok {
		return 0, false
	}
	delete(m, k)
	mu.Unlock()
	return v, true
}
```

In `e2e/testdata/upstream/up065/up065.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	s.mu.Lock() // UP-65: Lock without defer Unlock
```

with

```go
	s.mu.Lock() // UP-65 declined (D180): short straight-line section (control)
```

Replacement 2 of 2. Replace

```go
	return st.Size(), nil
}
```

with

```go
	return st.Size(), nil
}

// Pop removes k and returns its value, or reports that it is missing.
func (s *Store) Pop(k string) (int, bool) {
	s.mu.Lock() // UP-65: Lock still held at the early return
	v, ok := s.m[k]
	if !ok {
		return 0, false
	}
	delete(s.m, k)
	s.mu.Unlock()
	return v, true
}
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -226,0 +227 @@ tricorder/libpanic up047/up047.go:22
+tricorder/lockdefer up065/up065.go:41
```

then `236 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy mkdir -p /tmp/go-tricorder-phase5b
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5b/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy bash /tmp/go-tricorder-phase5b/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b /tmp/go-tricorder-phase5b/churn-out lockdefer
```

Expected: `stormglass … lockdefer=0`, `fleet-cli … lockdefer=0`, `diyddns … lockdefer=0`. Design §4.3: 0/0/0.

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy git add RULES.md analyzers/lockdefer/doc.go analyzers/lockdefer/lockdefer.go analyzers/lockdefer/lockdefer_test.go analyzers/lockdefer/testdata e2e/testdata/current/expected.txt e2e/testdata/current/lockdefer.go e2e/testdata/upstream/expected.txt e2e/testdata/upstream/up065/up065.go tricorder.go
rtk proxy git commit -m "feat(lockdefer): report a lock still held at an exit or past its block" -m "Phase 5 design §7.1 (UP-65, EG-FN4; D180): a Lock or RLock statement on a pure receiver is reported when an exit (return, goto, panic, or a break/continue leaving the range) comes before its unlock or defer, or when its block has no unlock at all; an if/else or switch with default whose every branch unlocks ends the range. Inside a loop the advice is to move the section into a function that defers the unlock. Straight-line Lock…Unlock with no exit between is not reported (D180). Plan-level ruling 3: an unlock in an enclosing statement list also releases a nested exit." -m "The upstream fixture up065 gains the planted Pop case (its Lock on line 41) and line 17's comment marks the declined straight-line control. RULES.md: TR-lockdefer; UP-65 and EG-FN4 become PARTIAL with Phase — (straight-line sections declined). The upstream golden gains lockdefer up065/up065.go:41 (236 lines). Churn: stormglass 0, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(lockdefer): report a lock still held at an exit or past its block`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 2: `gofatal` (design §7.2; UP-62), with `testident.Stops`
Kind: refactor

**Files:**
- Create: `analyzers/gofatal/doc.go`, `analyzers/gofatal/gofatal.go`, `analyzers/gofatal/gofatal_test.go`, `analyzers/gofatal/testdata/a/a.go`, `analyzers/gofatal/testdata/a/a_test.go`, `analyzers/gofatal/testdata/a/gen.go`, `analyzers/gofatal/testdata/a/go.mod`, `analyzers/gofatal/testdata/a/xsync/errgroup/errgroup.go`, `analyzers/gofatal/testdata/a/xsync/go.mod`, `e2e/testdata/current/gofatal_test.go`, `internal/testident/testdata/stops/go.mod`, `internal/testident/testdata/stops/stops.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `internal/testident/doc.go`, `internal/testident/testident.go`, `internal/testident/testident_test.go`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `testident.Method`, `typeutil.Callee`, `exprident.Print`, `scope.Files`.
- Produces: `testident.Stops(info *types.Info, call *ast.CallExpr) bool`; `gofatal.Analyzer`.

- [ ] **Step 1: Write the failing tests.** 

Create `analyzers/gofatal/gofatal_test.go`:

```go
package gofatal_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/gofatal"
)

func TestGofatal(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), gofatal.Analyzer, "./...")
}
```

Create `analyzers/gofatal/testdata/a/a.go`:

```go
package a

import (
	"sync"
	"testing"
)

// Check is a test helper in a non-test file: gofatal checks every file.
func Check(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {
		t.FailNow() // want `^t\.FailNow\(\) inside a wg\.Go goroutine`
	})
	wg.Wait()
}
```

Create `analyzers/gofatal/testdata/a/a_test.go`:

```go
package a

import (
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"
)

var errBoom = errors.New("boom")

func TestWaitGroup(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {
		t.Fatal("boom") // want `^t\.Fatal\("boom"\) inside a wg\.Go goroutine does not stop the test; it ends only this goroutine; record the failure with t\.Error and return, or send the error back to the test goroutine \(Google best practices: don't call t\.Fatal from separate goroutines\)$`
	})
	wg.Go(func() {
		if err := errBoom; err != nil {
			t.Fatalf("got %v", err) // want `^t\.Fatalf\("got %v", err\) inside a wg\.Go goroutine`
		}
		for range 2 {
			t.FailNow() // want `^t\.FailNow\(\) inside a wg\.Go goroutine`
		}
		defer t.SkipNow() // want `^t\.SkipNow\(\) inside a wg\.Go goroutine`
		t.Skip("later")   // want `^t\.Skip\("later"\) inside a wg\.Go goroutine`
	})
	wg.Go((func() {
		t.Skipf("%d", 1) // want `^t\.Skipf\("%d", 1\) inside a wg\.Go goroutine`
	}))
	wg.Wait()
}

func TestTestify(t *testing.T) {
	wg := &sync.WaitGroup{}
	r := require.New(t)
	wg.Go(func() {
		require.NoError(t, errBoom)         // want `^require\.NoError\(t, errBoom\) inside a wg\.Go goroutine`
		r.Equal(1, 2)                       // want `^r\.Equal\(1, 2\) inside a wg\.Go goroutine`
		assert.FailNow(t, "boom")           // want `^assert\.FailNow\(t, "boom"\) inside a wg\.Go goroutine`
		assert.FailNowf(t, "boom", "%d", 1) // want `^assert\.FailNowf\(t, "boom", "%d", 1\) inside a wg\.Go goroutine`
	})
	wg.Wait()
}

func TestErrgroup(t *testing.T) {
	var g errgroup.Group
	g.Go(func() error {
		t.Fatal("boom") // want `^t\.Fatal\("boom"\) inside an errgroup\.Go goroutine does not stop the test; it ends only this goroutine`
		return nil
	})
	g.TryGo(func() error {
		require.NoError(t, errBoom) // want `^require\.NoError\(t, errBoom\) inside an errgroup\.TryGo goroutine does not stop the test`
		return nil
	})
	if err := g.Wait(); err != nil {
		t.Fatal(err)
	}
}

// A WaitGroup reached through a field, a testing.TB and a *testing.B are
// matched by object, whatever the names.
type runner struct{ group sync.WaitGroup }

func helper(tb testing.TB, x *runner) {
	x.group.Go(func() {
		tb.Fatal("boom") // want `^tb\.Fatal\("boom"\) inside a wg\.Go goroutine`
	})
}

func BenchmarkGo(b *testing.B) {
	var wg sync.WaitGroup
	wg.Go(func() {
		b.Fatal("boom") // want `^b\.Fatal\("boom"\) inside a wg\.Go goroutine`
	})
	wg.Wait()
}

// A long call prints as an ellipsis (exprident.Print).
func TestLong(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {
		require.NoError(t, errors.Join(errBoom, errBoom, errBoom)) // want `^… inside a wg\.Go goroutine`
	})
	wg.Wait()
}

// Recording a failure, logging and assert's other functions do not stop the
// test, so they are right in a goroutine.
func TestMarksOnly(t *testing.T) {
	var wg sync.WaitGroup
	a := assert.New(t)
	wg.Go(func() {
		t.Error("boom")
		t.Errorf("%d", 1)
		t.Fail()
		t.Log("boom")
		t.Logf("%d", 1)
		assert.NoError(t, errBoom)
		a.NoError(errBoom)
		a.Equal(1, 2)
	})
	wg.Wait()
}

// A stop inside a nested function literal runs wherever that literal runs: a
// t.Run subtest has its own goroutine, and a go statement is vet's
// (testinggoroutine, SA2002).
func TestNested(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {
		t.Run("sub", func(t *testing.T) {
			t.Fatal("boom")
		})
		func() {
			t.Fatal("boom")
		}()
	})
	wg.Wait()
	go func() {
		t.Fatal("boom")
	}()
}

// Only a function literal argument is checked; a named function passed to Go
// is not followed.
func TestNamed(t *testing.T) {
	var wg sync.WaitGroup
	stop := func() { t.Fatal("boom") }
	wg.Go(stop)
	wg.Wait()
	t.Fatal("boom") // outside any goroutine
}

// A Go method of another type is not sync's or errgroup's.
type pool struct{}

func (pool) Go(f func()) { f() }

func TestOtherGo(t *testing.T) {
	var p pool
	p.Go(func() {
		t.Fatal("boom")
	})
}
```

Create `analyzers/gofatal/testdata/a/gen.go`:

```go
// Code generated by hand for the gofatal test. DO NOT EDIT.

package a

import (
	"sync"
	"testing"
)

func generated(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() { t.Fatal("boom") })
	wg.Wait()
}
```

Create `analyzers/gofatal/testdata/a/go.mod`:

```
module a

go 1.27

require (
	github.com/stretchr/testify v0.0.0
	golang.org/x/sync v0.0.0
)

replace (
	github.com/stretchr/testify => ../../../../internal/testident/testdata/testify
	golang.org/x/sync => ./xsync
)
```

Create `analyzers/gofatal/testdata/a/xsync/errgroup/errgroup.go`:

```go
// Package errgroup is a minimal offline stub of golang.org/x/sync/errgroup for tests.
package errgroup

// Group mirrors errgroup.Group.
type Group struct{}

// Go mirrors errgroup.Group.Go.
func (g *Group) Go(f func() error) {}

// TryGo mirrors errgroup.Group.TryGo.
func (g *Group) TryGo(f func() error) bool { return true }

// Wait mirrors errgroup.Group.Wait.
func (g *Group) Wait() error { return nil }
```

Create `analyzers/gofatal/testdata/a/xsync/go.mod`:

```
module golang.org/x/sync

go 1.27
```

Create `internal/testident/testdata/stops/go.mod`:

```
module stops

go 1.27

require github.com/stretchr/testify v0.0.0

replace github.com/stretchr/testify => ../testify
```

Create `internal/testident/testdata/stops/stops.go`:

```go
package stops

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type embedsTB struct{ testing.TB }

type embedsT struct{ *testing.T }

// An unrelated type's Fatal is not a method of package testing.
type closer struct{}

func (closer) Fatal(args ...any) {}

// The testing methods in CanStop's list stop the test, through any testing
// type; the ones that only mark a failure or log do not.
func testingMethods(t *testing.T, b *testing.B, f *testing.F, tb testing.TB, e embedsTB, h embedsT, c closer) {
	t.Fatal("x")      // want `^stops$`
	t.Fatalf("x")     // want `^stops$`
	t.FailNow()       // want `^stops$`
	t.SkipNow()       // want `^stops$`
	t.Skip("x")       // want `^stops$`
	t.Skipf("x")      // want `^stops$`
	b.Fatal("x")      // want `^stops$`
	f.Skip()          // want `^stops$`
	tb.Fatalf("x")    // want `^stops$`
	e.FailNow()       // want `^stops$`
	(t.Fatal)("x")    // want `^stops$`
	defer t.SkipNow() // want `^stops$`
	go func() {
		t.Fatal("x") // want `^stops$`
	}()
	t.Error("x")
	t.Errorf("x")
	t.Fail()
	t.Log("x")
	t.Logf("x")
	t.Helper()
	_ = tb.Skipped()
	h.Fatal("x") // a struct embedding *testing.T is not recognised (D115)
	c.Fatal("x")
	_ = testing.Short()
}

// Every function and method of testify's require stops the test (design
// §5.0), require.New included; of assert's, only FailNow and FailNowf, as a
// function or an *assert.Assertions method.
func testify(t *testing.T) {
	r := require.New(t) // want `^stops$`
	a := assert.New(t)
	require.NoError(t, nil)      // want `^stops$`
	require.Equalf(t, 1, 1, "x") // want `^stops$`
	r.Equal(1, 1)                // want `^stops$`
	assert.FailNow(t, "x")       // want `^stops$`
	assert.FailNowf(t, "x", "y") // want `^stops$`
	a.FailNow("x")               // want `^stops$`
	assert.NoError(t, nil)
	a.NoError(nil)
	assert.Equal(t, 1, 1)
}
```

In `internal/testident/testident_test.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "stopsvia"), reportStopsVia, "./...")
}
```

with

```go
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "stopsvia"), reportStopsVia, "./...")
}

// reportStops reports "stops" at every call Stops accepts. analysistest
// checks the list; a call with no want comment must not stop the test.
var reportStops = &analysis.Analyzer{
	Name: "reportstops",
	Doc:  "reports what testident.Stops finds",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok && Stops(pass.TypesInfo, call) {
					pass.Reportf(call.Pos(), "stops")
				}
				return true
			})
		}
		return nil, nil
	},
}

func TestStops(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "stops"), reportStops, "./...")
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy go test -count=1 ./internal/testident ./analyzers/gofatal
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/internal/testident [build failed]
FAIL	github.com/jacaudi/tricorder/analyzers/gofatal [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/gofatal: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b/analyzers/gofatal
# github.com/jacaudi/tricorder/internal/testident [github.com/jacaudi/tricorder/internal/testident.test]
internal/testident/testident_test.go:115:45: undefined: Stops
```

- [ ] **Step 3: Implement.** `testident.Stops` and its shared lists, the analyzer and the `All()` line.

Create `analyzers/gofatal/doc.go`:

```go
// Package gofatal reports a call that stops the test, such as t.Fatal or a
// testify require assertion, made directly in a function literal run by
// sync.WaitGroup.Go or errgroup's Go or TryGo: it ends only that goroutine,
// not the test (Google best practices: don't call t.Fatal from separate
// goroutines; Phase 5 design §7.2).
package gofatal
```

Create `analyzers/gofatal/gofatal.go`:

```go
package gofatal

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
)

// Analyzer reports a call that stops the test, made directly in a function
// literal run by sync.WaitGroup.Go or errgroup's Go or TryGo.
var Analyzer = &analysis.Analyzer{
	Name: "gofatal",
	Doc:  "reports t.Fatal, t.FailNow, t.Skip or a testify require assertion directly in a function literal run by sync.WaitGroup.Go or errgroup's Go or TryGo, where it ends only that goroutine (Google best practices: don't call t.Fatal from separate goroutines)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-gofatal",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) != 1 {
				return true
			}
			lit, ok := ast.Unparen(call.Args[0]).(*ast.FuncLit)
			if !ok {
				return true
			}
			if what, ok := spawner(pass.TypesInfo, call); ok {
				check(pass, lit.Body, what)
			}
			return true
		})
	}
	return nil, nil
}

// spawner names, with its article, the method call invokes when that method
// runs its function argument in a new goroutine: (*sync.WaitGroup).Go, or
// errgroup's (*Group).Go or TryGo. It reports false for any other call, so a
// toolchain without WaitGroup.Go matches nothing.
func spawner(info *types.Info, call *ast.CallExpr) (string, bool) {
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok {
		return "", false
	}
	switch fn.FullName() {
	case "(*sync.WaitGroup).Go":
		return "a wg.Go", true
	case "(*golang.org/x/sync/errgroup.Group).Go":
		return "an errgroup.Go", true
	case "(*golang.org/x/sync/errgroup.Group).TryGo":
		return "an errgroup.TryGo", true
	}
	return "", false
}

// check reports each call in body, the body of a function literal what runs
// in a new goroutine, that stops the test. A nested function literal runs
// wherever it is called or started: a t.Run subtest has a goroutine of its
// own, and a go statement is govet testinggoroutine's and SA2002's.
func check(pass *analysis.Pass, body *ast.BlockStmt, what string) {
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			if testident.Stops(pass.TypesInfo, n) {
				pass.Reportf(n.Pos(), "%s inside %s goroutine does not stop the test; it ends only this goroutine; record the failure with t.Error and return, or send the error back to the test goroutine (Google best practices: don't call t.Fatal from separate goroutines)", exprident.Print(n), what)
			}
		}
		return true
	})
}
```

Replace the whole of `internal/testident/doc.go` with:

```go
// Package testident identifies calls on the testing package's types, the
// calls and values that can stop a test, and names testify's assertion
// packages, for the analyzers that check tests.
package testident
```

In `internal/testident/testident.go`, make these 4 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 4. Replace

```go
	"strings"
```

with

```go
	"strings"

	"golang.org/x/tools/go/types/typeutil"
```

Replacement 2 of 4. Replace

```go
		switch m.Name() {
		case "FailNow", "Fatal", "Fatalf", "SkipNow", "Skip", "Skipf":
```

with

```go
		if stopsName(m.Name()) {
```

Replacement 3 of 4. Replace

```go
		}
	}
	return false
}

// StopsVia reports whether sel names a function or method that may stop the
```

with

```go
		}
	}
	return false
}

// stopsName reports whether name is a testing.TB method that stops the
// test: FailNow, Fatal, Fatalf, SkipNow, Skip or Skipf.
func stopsName(name string) bool {
	switch name {
	case "FailNow", "Fatal", "Fatalf", "SkipNow", "Skip", "Skipf":
		return true
	}
	return false
}

// Stops reports whether call stops the running test with runtime.Goexit: a
// method in CanStop's list (FailNow, Fatal, Fatalf, SkipNow, Skip, Skipf)
// called on a testing type Method recognises; any function or method of
// testify's require; or testify assert's FailNow or FailNowf, as function or
// *assert.Assertions method. Unlike StopsVia, a testing method that only
// marks a failure or logs (Error, Log) is not a stop.
func Stops(info *types.Info, call *ast.CallExpr) bool {
	if recv, name := Method(info, call); recv != "" {
		return stopsName(name)
	}
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	return ok && testifyStops(fn)
}

// StopsVia reports whether sel names a function or method that may stop the
```

Replacement 4 of 4. Replace

```go
	switch fn.Pkg().Path() {
	case testingPath:
		return fn.Signature().Recv() != nil // a method, not testing.Short
```

with

```go
	if fn.Pkg().Path() == testingPath {
		return fn.Signature().Recv() != nil // a method, not testing.Short
	}
	return testifyStops(fn)
}

// testifyStops reports whether fn is a testify function or method that stops
// the test: any of require's, and assert's FailNow and FailNowf.
func testifyStops(fn *types.Func) bool {
	if fn.Pkg() == nil {
		return false
	}
	switch fn.Pkg().Path() {
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/flagname"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/flagname"
	"github.com/jacaudi/tricorder/analyzers/gofatal"
```

Replacement 2 of 2. Replace

```go
		flagname.Analyzer,
```

with

```go
		flagname.Analyzer,
		gofatal.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy go test -count=1 ./internal/testident ./analyzers/gofatal ./analyzers/oncefunc ./analyzers/fatalloop
```

Expected:

```
ok  	github.com/jacaudi/tricorder/internal/testident
ok  	github.com/jacaudi/tricorder/analyzers/gofatal
ok  	github.com/jacaudi/tricorder/analyzers/oncefunc
ok  	github.com/jacaudi/tricorder/analyzers/fatalloop
```

- [ ] **Step 5: Add the `current/` case, the golden line(s) and the RULES.md rows.** 

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-flagname"></a>TR-flagname | pflag flag whose name is not kebab-case, or whose shorthand is more than one ASCII character | go-standards §6; Phase 3 design §6.1 | tricorder `flagname` | ENFORCED | P3 |
```

with

```markdown
| <a id="tr-flagname"></a>TR-flagname | pflag flag whose name is not kebab-case, or whose shorthand is more than one ASCII character | go-standards §6; Phase 3 design §6.1 | tricorder `flagname` | ENFORCED | P3 |
| <a id="tr-gofatal"></a>TR-gofatal | A call that stops the test (`FailNow`, `Fatal`, `Fatalf`, `SkipNow`, `Skip` or `Skipf` on a `testing` type; any testify `require` function or method; `assert.FailNow` / `FailNowf`) directly in the body of a function literal passed to `(*sync.WaitGroup).Go` or errgroup's `Go` / `TryGo`, not inside a nested function literal; `go` statements are left to govet `testinggoroutine` and `SA2002`; `_test.go` files included | GB#dont-call-tfatal-from-separate-goroutines; D170, D173; Phase 5 design §7.2 | tricorder `gofatal` | ENFORCED | P5 |
```

Replacement 2 of 2. Replace

```markdown
| UP-62 | No `t.Fatal`/`FailNow` from spawned goroutines | GB#dont-call-tfatal-from-separate-goroutines | govet `testinggoroutine`; staticcheck `SA2002` — missing: `t.Fatal` inside `wg.Go`/`errgroup.Go` closures (P5) | PARTIAL | P5 |
```

with

```markdown
| UP-62 | No `t.Fatal`/`FailNow` from spawned goroutines | GB#dont-call-tfatal-from-separate-goroutines | govet `testinggoroutine`; staticcheck `SA2002`; tricorder `gofatal` (`wg.Go`/`errgroup.Go`/`TryGo` literals) | ENFORCED | P5 |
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
gofatal: gofatal_test.go:11
httptimeout: net.go:9
inband: inband.go:9
integtag: x_integration_test.go:1
libloglevel: libloglevel.go:9
libpanic: libpanic.go:5
lockdefer: lockdefer.go:7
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

Create `e2e/testdata/current/gofatal_test.go`:

```go
package fixture

import (
	"sync"
	"testing"
)

func TestGofatal(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {
		t.Fatal("boom")
	})
	wg.Wait()
}
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -221,0 +222 @@ tricorder/fatalloop up117/up117_test.go:17
+tricorder/gofatal up062/up062_test.go:24
```

then `237 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy mkdir -p /tmp/go-tricorder-phase5b
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5b/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy bash /tmp/go-tricorder-phase5b/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b /tmp/go-tricorder-phase5b/churn-out gofatal
```

Expected: `stormglass … gofatal=0`, `fleet-cli … gofatal=0`, `diyddns … gofatal=0`. Design §4.3: 0/0/0.

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy git add RULES.md analyzers/gofatal/doc.go analyzers/gofatal/gofatal.go analyzers/gofatal/gofatal_test.go analyzers/gofatal/testdata e2e/testdata/current/expected.txt e2e/testdata/current/gofatal_test.go e2e/testdata/upstream/expected.txt internal/testident/doc.go internal/testident/testdata internal/testident/testident.go internal/testident/testident_test.go tricorder.go
rtk proxy git commit -m "feat(gofatal): report a test-stopping call inside a wg.Go or errgroup goroutine" -m "Phase 5 design §7.2 (UP-62): a call that stops the running test (t.Fatal/FailNow/Skip family, any testify require function or method, assert.FailNow/FailNowf) directly in a function literal passed to (*sync.WaitGroup).Go, (*errgroup.Group).Go or TryGo is reported, test files included; go statements stay vet's and staticcheck's." -m "Shared helper (D170): testident.Stops, with the stop-name list and testify stop knowledge single-sourced for CanStop, StopsVia and Stops. RULES.md: TR-gofatal and UP-62 ENFORCED. The upstream golden gains gofatal up062/up062_test.go:24 (237 lines). Churn: stormglass 0, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(gofatal): report a test-stopping call inside a wg.Go or errgroup goroutine`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 3: `golife` (design §7.3; UP-61, GS-49), with `internal/ctorident` (moves `nogoinctor`'s scope)
Kind: refactor

**Files:**
- Create: `analyzers/golife/doc.go`, `analyzers/golife/golife.go`, `analyzers/golife/golife_test.go`, `analyzers/golife/testdata/a/a.go`, `analyzers/golife/testdata/a/cmd/tool/main.go`, `analyzers/golife/testdata/a/ctor.go`, `analyzers/golife/testdata/a/ctor_test.go`, `analyzers/golife/testdata/a/gen.go`, `analyzers/golife/testdata/a/go.mod`, `analyzers/golife/testdata/a/xsync/errgroup/errgroup.go`, `analyzers/golife/testdata/a/xsync/go.mod`, `e2e/testdata/current/golife.go`, `internal/ctorident/ctorident.go`, `internal/ctorident/ctorident_test.go`, `internal/ctorident/doc.go`, `internal/ctorident/testdata/a/a.go`, `internal/ctorident/testdata/a/cmd/tool/main.go`, `internal/ctorident/testdata/a/go.mod`
- Modify: `RULES.md`, `analyzers/nogoinctor/nogoinctor.go`, `e2e/testdata/current/expected.txt`, `e2e/testdata/upstream/up060/up060.go`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `cobraident.FuncDecls`, `typeutil.Callee`, `scope.Files`.
- Produces: `ctorident.Library(pkg *types.Package, fn *ast.FuncDecl) bool`; `golife.Analyzer`.
  `nogoinctor` calls `ctorident.Library`; its behaviour and messages are unchanged (`Kind: refactor`).

- [ ] **Step 1: Write the failing tests.** 

Create `analyzers/golife/golife_test.go`:

```go
package golife_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/golife"
)

func TestGolife(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), golife.Analyzer, "./...")
}
```

Create `analyzers/golife/testdata/a/a.go`:

```go
package a

import (
	"context"
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

func work() {}

// A function literal whose body mentions no context, channel, select,
// WaitGroup, errgroup or Cond, and whose call passes none, is reported.
func fireAndForget(poll func()) {
	go func() { // want `^goroutine loops forever with no exit; pass it a context\.Context or a done channel, and wait for it with sync\.WaitGroup or errgroup \(go-standards §13\)$`
		for {
			poll()
			time.Sleep(time.Second)
		}
	}()
	go func() { // want `^goroutine has no way to stop or be waited for; pass it a context\.Context or a done channel, and wait for it with sync\.WaitGroup or errgroup \(go-standards §13\)$`
		work()
	}()
	go func(n int) { // want `^goroutine has no way to stop or be waited for;`
		fmt.Println(n)
	}(1)
}

type server struct {
	n    int
	done chan struct{}
}

func (s *server) spin() {
	for i := 0; ; i++ {
		s.n = i
	}
}

func (s *server) serve() {
	for {
		select {
		case <-s.done:
			return
		default:
			s.n++
		}
	}
}

func tick() { time.Sleep(time.Second) }

func spinAll[T any](xs []T) {
	defer work()
	for {
		_ = len(xs)
	}
}

type box[T any] struct{ v T }

func (b *box[T]) spin() {
	for {
		_ = b.v
	}
}

// A function or method declared in this package, generic ones included, is
// judged by its body.
func declared(s *server, b *box[int]) {
	go tick()                // want `^goroutine has no way to stop or be waited for;`
	go s.spin()              // want `^goroutine loops forever with no exit;`
	go spinAll([]int{1})     // want `^goroutine loops forever with no exit;`
	go spinAll[string](nil)  // want `^goroutine loops forever with no exit;`
	go b.spin()              // want `^goroutine loops forever with no exit;`
	go s.serve()             // a select and a channel field: it can stop
	go fmt.Println("hello")  // want `^goroutine has no way to stop or be waited for;`
	go time.Sleep(time.Hour) // want `^goroutine has no way to stop or be waited for;`
}

// A function from another package, or held in a variable, is judged by the
// call's arguments alone.
func elsewhere(ctx context.Context, f func(), g func(context.Context), out chan int) {
	go f()                       // want `^goroutine has no way to stop or be waited for;`
	go g(ctx)                    // a context argument
	go fmt.Println(out)          // a channel argument
	go context.AfterFunc(ctx, f) // a context argument
}

// The loops-forever message needs an unconditional for with no return,
// break or goto inside it, outside function literals; any of them, even a
// break out of a switch, gives the plain message.
func loops(ready func() bool) {
	go func() { // want `^goroutine has no way to stop or be waited for;`
		for ready() {
			work()
		}
	}()
	go func() { // want `^goroutine has no way to stop or be waited for;`
		for {
			if ready() {
				return
			}
		}
	}()
	go func() { // want `^goroutine has no way to stop or be waited for;`
		for {
			switch {
			case ready():
				break
			}
		}
	}()
	go func() { // want `^goroutine has no way to stop or be waited for;`
		for {
			if ready() {
				goto out
			}
		}
	out:
		work()
	}()
	go func() { // want `^goroutine loops forever with no exit;`
	loop:
		for {
			func() { return }()
			if ready() {
				continue loop
			}
		}
	}()
}

// A goroutine that mentions a context, a channel, a select, a WaitGroup, an
// errgroup or a Cond has a way to stop or be waited for.
func signalled(ctx context.Context, done chan struct{}, results chan<- int, wg *sync.WaitGroup, g *errgroup.Group, c *sync.Cond) {
	go func() {
		for {
			if ctx.Err() != nil {
				return
			}
		}
	}()
	go func() {
		for {
			work()
			results <- 1
		}
	}()
	go func() {
		defer close(done)
		work()
	}()
	go func() {
		select {}
	}()
	go func() {
		defer wg.Done()
		work()
	}()
	var local sync.WaitGroup
	local.Add(1)
	go func() {
		defer local.Done()
		work()
	}()
	go func() {
		_ = g.Wait()
	}()
	go func() {
		c.L.Lock()
		c.Wait()
		c.L.Unlock()
	}()
	go func(stop <-chan struct{}) {
		work()
	}(done)
	wg.Go(func() { // wg.Go and errgroup.Go are not go statements: they wait
		for {
			work()
		}
	})
	local.Wait()
}
```

Create `analyzers/golife/testdata/a/cmd/tool/main.go`:

```go
package main

// nogoinctor skips package main, so golife judges its constructors.
func NewServer() {
	go func() {}() // want `^goroutine has no way to stop or be waited for;`
}

func main() { NewServer() }
```

Create `analyzers/golife/testdata/a/ctor.go`:

```go
package a

// Worker runs a loop.
type Worker struct{}

func (w *Worker) loop() {}

// nogoinctor reports a go statement directly in a library constructor or
// Build method, so golife does not.
func NewWorker() *Worker {
	w := &Worker{}
	go w.loop()
	return w
}

type Builder struct{}

func (b *Builder) Build() *Worker {
	go work()
	return &Worker{}
}

// nogoinctor skips a go statement inside a function literal in a
// constructor, and functions that are not constructors by its definition,
// so golife judges them.
func NewLazy() func() {
	return func() {
		go work() // want `^goroutine has no way to stop or be waited for;`
	}
}

type Factory struct{}

func (Factory) NewWorker() {
	go work() // want `^goroutine has no way to stop or be waited for;`
}

func Build() {
	go work() // want `^goroutine has no way to stop or be waited for;`
}

func Newsletter() {
	go work() // want `^goroutine has no way to stop or be waited for;`
}
```

Create `analyzers/golife/testdata/a/ctor_test.go`:

```go
package a

// nogoinctor does not check _test.go files, so golife judges a constructor
// declared in one.
func NewFake() *Worker {
	go work() // want `^goroutine has no way to stop or be waited for;`
	return &Worker{}
}
```

Create `analyzers/golife/testdata/a/gen.go`:

```go
// Code generated by hand for the golife test. DO NOT EDIT.

package a

func generated() {
	go work()
}
```

Create `analyzers/golife/testdata/a/go.mod`:

```
module a

go 1.27

require golang.org/x/sync v0.0.0

replace golang.org/x/sync => ./xsync
```

Create `analyzers/golife/testdata/a/xsync/errgroup/errgroup.go`:

```go
// Package errgroup is a minimal offline stub of golang.org/x/sync/errgroup for tests.
package errgroup

// Group mirrors errgroup.Group.
type Group struct{}

// Go mirrors errgroup.Group.Go.
func (g *Group) Go(f func() error) {}

// Wait mirrors errgroup.Group.Wait.
func (g *Group) Wait() error { return nil }
```

Create `analyzers/golife/testdata/a/xsync/go.mod`:

```
module golang.org/x/sync

go 1.27
```

Create `internal/ctorident/ctorident_test.go`:

```go
package ctorident

import (
	"go/ast"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportLibrary reports, at every function declaration Library accepts,
// "<name> is a library constructor". analysistest checks the list; a
// declaration with no want comment must not be one.
var reportLibrary = &analysis.Analyzer{
	Name: "reportlibrary",
	Doc:  "reports what ctorident.Library finds",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			for _, decl := range f.Decls {
				if fn, ok := decl.(*ast.FuncDecl); ok && Library(pass.Pkg, fn) {
					pass.Reportf(fn.Name.Pos(), "%s is a library constructor", fn.Name.Name)
				}
			}
		}
		return nil, nil
	},
}

func TestLibrary(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportLibrary, "./...")
}
```

Create `internal/ctorident/testdata/a/a.go`:

```go
package a

type Worker struct{}

func New() *Worker { return nil } // want `^New is a library constructor$`

func NewWorker() *Worker { return nil } // want `^NewWorker is a library constructor$`

func New2() *Worker { return nil } // want `^New2 is a library constructor$`

func New_x() *Worker { return nil } // want `^New_x is a library constructor$`

func newWorker() *Worker { return nil } // want `^newWorker is a library constructor$`

func Newsletter() {}

func newsletter() {}

func renew() {}

type Builder struct{}

func (b *Builder) Build() *Worker { return nil } // want `^Build is a library constructor$`

func (Builder) NewWorker() {}

func (b *Builder) build() {}

func Build() {}
```

Create `internal/ctorident/testdata/a/cmd/tool/main.go`:

```go
package main

type worker struct{}

func NewWorker() *worker { return nil }

type builder struct{}

func (builder) Build() {}

func main() {}
```

Create `internal/ctorident/testdata/a/go.mod`:

```
module a

go 1.27
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy go test -count=1 ./internal/ctorident ./analyzers/golife
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/internal/ctorident [build failed]
FAIL	github.com/jacaudi/tricorder/analyzers/golife [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/golife: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b/analyzers/golife
# github.com/jacaudi/tricorder/internal/ctorident [github.com/jacaudi/tricorder/internal/ctorident.test]
internal/ctorident/ctorident_test.go:21:46: undefined: Library
```

- [ ] **Step 3: Implement.** `ctorident.Library`, `nogoinctor`'s switch to it, the analyzer and the `All()` line.

Create `analyzers/golife/doc.go`:

```go
// Package golife reports a go statement whose goroutine has no way to stop
// or be waited for: neither the goroutine's body nor its call's arguments
// mention a context, a channel, a select, a WaitGroup, an errgroup or a Cond
// (go-standards §13; Go code review comments: goroutine lifetimes; Phase 5
// design §7.3). Goroutines started directly in a library constructor are left
// to nogoinctor.
package golife
```

Create `analyzers/golife/golife.go`:

```go
package golife

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/cobraident"
	"github.com/jacaudi/tricorder/internal/ctorident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports go statements whose goroutine has no way to stop or be
// waited for.
var Analyzer = &analysis.Analyzer{
	Name: "golife",
	Doc:  "reports a go statement whose goroutine mentions no context.Context, channel, select, sync.WaitGroup, errgroup.Group or sync.Cond, so it has no way to stop or be waited for (go-standards §13)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-golife",
	Run:  run,
}

const advice = "pass it a context.Context or a done channel, and wait for it with sync.WaitGroup or errgroup (go-standards §13)"

func run(pass *analysis.Pass) (any, error) {
	decls := cobraident.FuncDecls(pass, pass.Files)
	ctorFiles := scope.Files(pass, false) // the files nogoinctor checks
	for _, f := range scope.Files(pass, true) {
		inCtorFile := slices.Contains(ctorFiles, f)
		ast.PreorderStack(f, nil, func(n ast.Node, stack []ast.Node) bool {
			stmt, ok := n.(*ast.GoStmt)
			if !ok || inCtorFile && nogoinctorReports(pass.Pkg, stack) {
				return true
			}
			body := goroutineBody(pass.TypesInfo, decls, stmt.Call)
			if body != nil && signals(pass.TypesInfo, body) || slices.ContainsFunc(stmt.Call.Args, func(e ast.Expr) bool { return signals(pass.TypesInfo, e) }) {
				return true
			}
			if body != nil && loopsForever(body) {
				pass.Reportf(stmt.Pos(), "goroutine loops forever with no exit; %s", advice)
			} else {
				pass.Reportf(stmt.Pos(), "goroutine has no way to stop or be waited for; %s", advice)
			}
			return true
		})
	}
	return nil, nil
}

// nogoinctorReports reports whether the go statement under stack, in a file
// nogoinctor checks, is directly in the body of a library constructor, not
// inside a function literal: nogoinctor reports it.
func nogoinctorReports(pkg *types.Package, stack []ast.Node) bool {
	for _, n := range slices.Backward(stack) {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.FuncDecl:
			return ctorident.Library(pkg, n)
		}
	}
	return false
}

// goroutineBody returns the body of what the go statement's call runs: a
// function literal's, or that of the function or method declared in this
// package that call invokes. It returns nil for a callee from another package
// or held in a variable, which is judged by the call's arguments alone.
func goroutineBody(info *types.Info, decls map[*types.Func]*ast.FuncDecl, call *ast.CallExpr) *ast.BlockStmt {
	if lit, ok := ast.Unparen(call.Fun).(*ast.FuncLit); ok {
		return lit.Body
	}
	// Callee returns a generic function or method itself, the key FuncDecls
	// uses, for a call of an instance.
	fn, _ := typeutil.Callee(info, call).(*types.Func)
	if decl := decls[fn]; decl != nil {
		return decl.Body
	}
	return nil
}

// signals reports whether root mentions a way to stop or wait for a
// goroutine: a select statement, or an expression whose type signalType
// accepts.
func signals(info *types.Info, root ast.Node) bool {
	found := false
	ast.Inspect(root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectStmt:
			found = true
		case ast.Expr:
			found = found || signalType(info.TypeOf(n))
		}
		return !found
	})
	return found
}

// signalType reports whether t, which may be nil, is a channel type,
// context.Context, or sync.WaitGroup, sync.Cond or errgroup.Group or a
// pointer to one.
func signalType(t types.Type) bool {
	if t == nil {
		return false
	}
	if _, ok := t.Underlying().(*types.Chan); ok {
		return true
	}
	return typeident.Is(t, "context", "Context") ||
		typeident.IsOrPtr(t, "sync", "WaitGroup") ||
		typeident.IsOrPtr(t, "sync", "Cond") ||
		typeident.IsOrPtr(t, "golang.org/x/sync/errgroup", "Group")
}

// loopsForever reports whether body has, as a statement of its own list, a
// for statement with no condition whose body holds no return, break or goto
// outside function literals. A break that ends only an inner switch counts:
// the message then makes the weaker claim.
func loopsForever(body *ast.BlockStmt) bool {
	return slices.ContainsFunc(body.List, func(s ast.Stmt) bool {
		if labeled, ok := s.(*ast.LabeledStmt); ok {
			s = labeled.Stmt
		}
		loop, ok := s.(*ast.ForStmt)
		return ok && loop.Cond == nil && !exits(loop.Body)
	})
}

// exits reports whether body holds a return, break or goto outside function
// literals.
func exits(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			found = true
		case *ast.BranchStmt:
			found = found || n.Tok == token.BREAK || n.Tok == token.GOTO
		}
		return !found
	})
	return found
}
```

In `analyzers/nogoinctor/nogoinctor.go`, make these 3 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 3. Replace

```go
	"go/types"
	"regexp"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

// constructorName matches NewFoo, New2, New_x and lowercase newFoo; the bare
// name New is checked separately so that a function named new is not matched.
var constructorName = regexp.MustCompile(`^[Nn]ew[A-Z0-9_]`)
```

with

```go
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/ctorident"
	"github.com/jacaudi/tricorder/internal/scope"
)
```

Replacement 2 of 3. Replace

```go
	if pass.Pkg.Name() == "main" {
		return nil, nil
	}
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || !inScope(fn) {
```

with

```go
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || !ctorident.Library(pass.Pkg, fn) {
```

Replacement 3 of 3. Replace

```go
	return nil, nil
}

// inScope reports whether fn is a New* function (no receiver) or a method named Build.
func inScope(fn *ast.FuncDecl) bool {
	if fn.Recv == nil {
		return fn.Name.Name == "New" || constructorName.MatchString(fn.Name.Name)
	}
	return fn.Name.Name == "Build"
```

with

```go
	return nil, nil
```

Create `internal/ctorident/ctorident.go`:

```go
package ctorident

import (
	"go/ast"
	"go/types"
	"regexp"
)

// constructorName matches NewFoo, New2, New_x and lowercase newFoo; the bare
// name New is checked separately so that a function named new is not matched.
var constructorName = regexp.MustCompile(`^[Nn]ew[A-Z0-9_]`)

// Library reports whether fn, declared in pkg, is a library constructor
// (go-standards §13, §5.2): pkg is not a main package, and fn is a function
// named New or matching NewFoo, New2, New_x or newFoo, with no receiver, or a
// method named Build.
func Library(pkg *types.Package, fn *ast.FuncDecl) bool {
	if pkg.Name() == "main" {
		return false
	}
	if fn.Recv == nil {
		return fn.Name.Name == "New" || constructorName.MatchString(fn.Name.Name)
	}
	return fn.Name.Name == "Build"
}
```

Create `internal/ctorident/doc.go`:

```go
// Package ctorident recognizes library constructors, for the rules that
// police what they start.
package ctorident
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/gofatal"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/gofatal"
	"github.com/jacaudi/tricorder/analyzers/golife"
```

Replacement 2 of 2. Replace

```go
		gofatal.Analyzer,
```

with

```go
		gofatal.Analyzer,
		golife.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy go test -count=1 ./internal/ctorident ./analyzers/golife ./analyzers/nogoinctor
```

Expected:

```
ok  	github.com/jacaudi/tricorder/internal/ctorident
ok  	github.com/jacaudi/tricorder/analyzers/golife
ok  	github.com/jacaudi/tricorder/analyzers/nogoinctor
```

- [ ] **Step 5: Add the `current/` case, the incidental suppression, the golden line and the RULES.md rows.** 

In `RULES.md`, make these 3 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 3. Replace

```markdown
| <a id="tr-gofatal"></a>TR-gofatal | A call that stops the test (`FailNow`, `Fatal`, `Fatalf`, `SkipNow`, `Skip` or `Skipf` on a `testing` type; any testify `require` function or method; `assert.FailNow` / `FailNowf`) directly in the body of a function literal passed to `(*sync.WaitGroup).Go` or errgroup's `Go` / `TryGo`, not inside a nested function literal; `go` statements are left to govet `testinggoroutine` and `SA2002`; `_test.go` files included | GB#dont-call-tfatal-from-separate-goroutines; D170, D173; Phase 5 design §7.2 | tricorder `gofatal` | ENFORCED | P5 |
```

with

```markdown
| <a id="tr-gofatal"></a>TR-gofatal | A call that stops the test (`FailNow`, `Fatal`, `Fatalf`, `SkipNow`, `Skip` or `Skipf` on a `testing` type; any testify `require` function or method; `assert.FailNow` / `FailNowf`) directly in the body of a function literal passed to `(*sync.WaitGroup).Go` or errgroup's `Go` / `TryGo`, not inside a nested function literal; `go` statements are left to govet `testinggoroutine` and `SA2002`; `_test.go` files included | GB#dont-call-tfatal-from-separate-goroutines; D170, D173; Phase 5 design §7.2 | tricorder `gofatal` | ENFORCED | P5 |
| <a id="tr-golife"></a>TR-golife | `go` statement whose goroutine has no way to stop or be waited for: neither the function literal's body (or, for `go f(…)` / `go x.m(…)`, the body of `f` / `m` when declared in the package) nor the call's arguments mention a `context.Context`, a channel, a `select`, a `sync.WaitGroup`, an `errgroup.Group` or a `sync.Cond` (a callee from another package is judged by its arguments alone); a body with an unconditional `for` holding no `return`, `break` or `goto` is named as looping forever; goroutines `nogoinctor` reports are left to it; `_test.go` files included | CRC#goroutine-lifetimes, GD#goroutine-lifetimes, U#dont-fire-and-forget-goroutines; go-standards §13; D153, D170; Phase 5 design §7.3 | tricorder `golife` | ENFORCED | P5 |
```

Replacement 2 of 3. Replace

```markdown
| GS-49 | Every goroutine can be shut down | go-standards §13 | — (see UP-61's P5 heuristic; runtime goleak §8.6) | GAP | P5 |
```

with

```markdown
| GS-49 | Every goroutine can be shut down | go-standards §13 | tricorder `golife`, `nogoinctor`; runtime goleak (§8.6) | ENFORCED | P5 |
```

Replacement 3 of 3. Replace

```markdown
| UP-61 | Every goroutine has an obvious exit and a way to wait (WaitGroup, done chan, ctx); prefer synchronous APIs | CRC#goroutine-lifetimes, GD#goroutine-lifetimes, U#dont-fire-and-forget-goroutines, CRC#synchronous-functions | — (fire-and-forget goroutines outside constructors) | GAP | P5 |
```

with

```markdown
| UP-61 | Every goroutine has an obvious exit and a way to wait (WaitGroup, done chan, ctx); prefer synchronous APIs | CRC#goroutine-lifetimes, GD#goroutine-lifetimes, U#dont-fire-and-forget-goroutines, CRC#synchronous-functions | tricorder `golife`, `nogoinctor` ("prefer synchronous APIs" is not static) | ENFORCED | P5 |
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
gofatal: gofatal_test.go:11
golife: golife.go:4
httptimeout: net.go:9
inband: inband.go:9
integtag: x_integration_test.go:1
libloglevel: libloglevel.go:9
libpanic: libpanic.go:5
lockdefer: lockdefer.go:7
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

Create `e2e/testdata/current/golife.go`:

```go
package fixture

func golifeSpawn(work func()) {
	go work()
}
```

In `e2e/testdata/upstream/up060/up060.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
	go tick() // UP-60: goroutine in init
```

with

```go
	go tick() //nolint:tricorder // golife: incidental, not UP-61 evidence; UP-60: goroutine in init
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -222,0 +223 @@ tricorder/gofatal up062/up062_test.go:24
+tricorder/golife up061/up061.go:8
```

then `238 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy mkdir -p /tmp/go-tricorder-phase5b
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5b/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy bash /tmp/go-tricorder-phase5b/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b /tmp/go-tricorder-phase5b/churn-out golife
```

Expected: `stormglass … golife=1`, `fleet-cli … golife=0`, `diyddns … golife=0`. Design §4.3: 1/0/0, stormglass `cmd/stormglass/main.go:694` (a true positive).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy git add RULES.md analyzers/golife/doc.go analyzers/golife/golife.go analyzers/golife/golife_test.go analyzers/golife/testdata analyzers/nogoinctor/nogoinctor.go e2e/testdata/current/expected.txt e2e/testdata/current/golife.go e2e/testdata/upstream/expected.txt e2e/testdata/upstream/up060/up060.go internal/ctorident/ctorident.go internal/ctorident/ctorident_test.go internal/ctorident/doc.go internal/ctorident/testdata tricorder.go
rtk proxy git commit -m "feat(golife): report a goroutine with no way to stop or be waited for" -m "Phase 5 design §7.3 (UP-61, GS-49): a go statement whose goroutine body or arguments mention no context.Context, channel, select, sync.WaitGroup, *errgroup.Group or *sync.Cond is reported at the go keyword, test files included, with a loops-forever variant; goroutines nogoinctor reports (directly in a library constructor) are left to it." -m "Shared helper (D170): internal/ctorident's Library, nogoinctor's scope moved unchanged, which nogoinctor now calls (behaviour unchanged). The upstream fixture up060:7 carries the predicted incidental suppression (design §10.2). RULES.md: TR-golife, UP-61 and GS-49 ENFORCED. The upstream golden gains golife up061/up061.go:8 (238 lines). Churn: stormglass 1, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(golife): report a goroutine with no way to stop or be waited for`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 4: `nocopy` (design §7.4, D182; UP-58)

**Files:**
- Create: `analyzers/nocopy/doc.go`, `analyzers/nocopy/nocopy.go`, `analyzers/nocopy/nocopy_test.go`, `analyzers/nocopy/testdata/a/a_test.go`, `analyzers/nocopy/testdata/a/assign.go`, `analyzers/nocopy/testdata/a/calls.go`, `analyzers/nocopy/testdata/a/gen.go`, `analyzers/nocopy/testdata/a/go.mod`, `analyzers/nocopy/testdata/a/ignored.go`, `analyzers/nocopy/testdata/a/params.go`, `analyzers/nocopy/testdata/a/ranges.go`, `e2e/testdata/current/nocopy.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `typeutil`, `exprident.Print`, `scope.Files`.
- Produces: `nocopy.Analyzer`.

- [ ] **Step 1: Write the failing tests.** 

Create `analyzers/nocopy/nocopy_test.go`:

```go
package nocopy_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/nocopy"
)

func TestNocopy(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), nocopy.Analyzer, "./...")
}
```

Create `analyzers/nocopy/testdata/a/a_test.go`:

```go
package a

import (
	"strings"
	"testing"
)

// Test files are checked.
func TestBuild(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("x")
	c := sb // want `^sb copies a strings.Builder,`
	if c.Len() != 1 {
		t.Fatal("short")
	}
}
```

Create `analyzers/nocopy/testdata/a/assign.go`:

```go
package a

import (
	"bufio"
	"bytes"
	"hash/maphash"
	"strings"
)

// Every hazard type, copied by := from an identifier.

func each(buf bytes.Buffer, br bytes.Reader, sb strings.Builder, sr strings.Reader, r bufio.Reader, w bufio.Writer, sc bufio.Scanner, h maphash.Hash) { // want `buf copies a bytes.Buffer` `br copies a bytes.Reader` `sb copies a strings.Builder` `sr copies a strings.Reader` `r copies a bufio.Reader` `w copies a bufio.Writer` `sc copies a bufio.Scanner` `h copies a hash/maphash.Hash`
	_ = buf // want `^buf copies a bytes.Buffer, whose methods use a pointer receiver; the copy shares or corrupts its buffer \(a copied strings.Builder panics on use\); use a pointer \(Go code review comments: copying\)$`
	_ = br  // want `br copies a bytes.Reader`
	_ = sb  // want `sb copies a strings.Builder`
	_ = sr  // want `sr copies a strings.Reader`
	_ = r   // want `r copies a bufio.Reader`
	_ = w   // want `w copies a bufio.Writer`
	_ = sc  // want `sc copies a bufio.Scanner`
	_ = h   // want `h copies a hash/maphash.Hash`
}

// The right-hand side of =, := or a var initializer, when it is an
// identifier, a selector, an index expression or a dereference.

type holder struct {
	buf  bytes.Buffer
	bufs []bytes.Buffer
	byID map[string]bytes.Buffer
}

var global bytes.Buffer

var copied = global // want `^global copies a bytes.Buffer,`

func forms(b *bytes.Buffer, h *holder, k string) {
	c := *b // want `^\*b copies a bytes.Buffer,`
	d := h.buf // want `^h.buf copies a bytes.Buffer,`
	e := h.bufs[0] // want `^h.bufs\[0\] copies a bytes.Buffer,`
	var f = h.byID[k] // want `^h.byID\[k\] copies a bytes.Buffer,`
	g, ok := h.byID[k] // want `^h.byID\[k\] copies a bytes.Buffer,`
	c = d // want `^d copies a bytes.Buffer,`
	e, f = (f), *b // want `^f copies a bytes.Buffer,` `^\*b copies a bytes.Buffer,`
	_, _, _, _, _ = &c, &e, &f, &g, ok
}

// A struct or array holding a hazard type by value is one too, recursively.

type wrapper struct {
	name  string
	inner holder
}

type ring [4]strings.Builder

func nested(w *wrapper, r *ring) {
	x := *w // want `^\*w copies a wrapper,`
	y := *r // want `^\*r copies a ring,`
	z := w.inner // want `^w.inner copies a holder,`
	_, _, _ = &x, &y, &z
}
```

Create `analyzers/nocopy/testdata/a/calls.go`:

```go
package a

import (
	"bytes"
	"fmt"
	"strings"
)

// Such an expression passed as an argument to a value parameter.

func consume(b bytes.Buffer) int { return b.Len() } // want `^b copies a bytes.Buffer,`

func consumeAll(bs ...strings.Builder) int { return len(bs) }

type sink struct{}

func (sink) take(n int, b bytes.Buffer) {} // want `^b copies a bytes.Buffer,`

func generic[T any](v T) T { return v }

func args(b *bytes.Buffer, h *holder, s sink, sb *strings.Builder) {
	_ = consume(*b) // want `^\*b copies a bytes.Buffer,`
	s.take(1, h.buf) // want `^h.buf copies a bytes.Buffer,`
	_ = consumeAll(*sb, *sb) // want `^\*sb copies a strings.Builder,` `^\*sb copies a strings.Builder,`
	h.bufs = append(h.bufs, *b) // want `^\*b copies a bytes.Buffer,`
	_ = generic(h.buf) // want `^h.buf copies a bytes.Buffer,`
}

// Interface parameters, pointers, call results, composite literals and a
// spread slice are not value parameters taking an existing value.

func notArgs(b *bytes.Buffer, h *holder) {
	fmt.Println(*b)
	_ = consume(bytes.Buffer{})
	_ = consume(fresh())
	_ = consumeAll(make([]strings.Builder, 2)...)
	_ = consumeAll([]strings.Builder{}...)
	_ = len(h.bufs)
	_ = new(bytes.Buffer)
	_ = bytes.Buffer(*b)
	usePtr(&h.buf)
}

func fresh() bytes.Buffer { return bytes.Buffer{} }

func usePtr(*bytes.Buffer) {}
```

Create `analyzers/nocopy/testdata/a/gen.go`:

```go
// Code generated by hand for the nocopy test. DO NOT EDIT.

package a

import "strings"

// Generated files are not checked: this copies a strings.Builder.
func generated(b *strings.Builder) {
	c := *b
	_ = c
}
```

Create `analyzers/nocopy/testdata/a/go.mod`:

```
module a

go 1.27
```

Create `analyzers/nocopy/testdata/a/ignored.go`:

```go
package a

import (
	"bytes"
	"strings"
	"sync"
	"sync/atomic"
)

// return x, composite literals and call results are not reported.

func ret(b *bytes.Buffer) bytes.Buffer {
	return *b
}

func literals() {
	b := bytes.Buffer{}
	var sb strings.Builder
	h := holder{}
	w := wrapper{name: "x"}
	f := fresh()
	_, _, _, _, _ = &b, &sb, &h, &w, &f
}

// Types copylocks covers, those holding a sync.Locker or noCopy, are skipped.

type lockedBuf struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

type countedBuf struct {
	n   atomic.Int64
	buf bytes.Buffer
}

type waitBuf struct {
	wg  sync.WaitGroup
	buf strings.Builder
}

func covered(l *lockedBuf, c *countedBuf, w *waitBuf) {
	a := *l
	b := *c
	d := *w
	_, _, _ = &a, &b, &d
}

// Pointers and interfaces holding a hazard type are safe to copy.

type ptrHolder struct {
	buf *bytes.Buffer
}

func pointers(p *ptrHolder, s []*bytes.Buffer, r interface{ Len() int }) {
	q := *p
	t := s[0]
	u := r
	_, _, _ = q, t, u
}
```

Create `analyzers/nocopy/testdata/a/params.go`:

```go
package a

import (
	"bufio"
	"bytes"
)

// A function or method parameter, or a value receiver, declared with a hazard
// type.

type logBuf struct {
	buf bytes.Buffer
}

func (l logBuf) String() string { return l.buf.String() } // want `^l copies a logBuf,`

func (logBuf) Unnamed() {} // want `^logBuf copies a logBuf,`

func (l *logBuf) Write(p []byte) (int, error) { return l.buf.Write(p) }

func pair(a, b bufio.Reader) {} // want `^a copies a bufio.Reader,` `^b copies a bufio.Reader,`

func unnamed(bytes.Buffer) {} // want `^bytes.Buffer copies a bytes.Buffer,`

var literal = func(l logBuf) string { return l.buf.String() } // want `^l copies a logBuf,`

// Pointer parameters and receivers, variadic hazard parameters (the slice is
// the parameter) and results are not reported.

func fine(b *bytes.Buffer, l *logBuf, rest ...bytes.Buffer) bytes.Buffer {
	return bytes.Buffer{}
}
```

Create `analyzers/nocopy/testdata/a/ranges.go`:

```go
package a

import (
	"bytes"
	"strings"
)

// A range value variable over a slice, array or map of a hazard type.

func ranges(bufs []bytes.Buffer, m map[string]bytes.Buffer) int {
	n := 0
	var arr [2]strings.Builder
	for _, b := range bufs { // want `^b copies a bytes.Buffer,`
		n += b.Len()
	}
	for _, sb := range arr { // want `^sb copies a strings.Builder,`
		n += sb.Len()
	}
	var v bytes.Buffer
	for _, v = range m { // want `^v copies a bytes.Buffer,`
		n += v.Len()
	}
	return n
}

// Ranging by index, discarding the value, or over pointers, a channel or a
// function copies no existing value of a hazard type here: a range function
// copies when it calls yield.

func notRanges(bufs []bytes.Buffer, ptrs []*bytes.Buffer, ch chan bytes.Buffer, seq func(func(int, bytes.Buffer) bool)) int {
	n := 0
	for i := range bufs {
		n += bufs[i].Len()
	}
	for i, _ := range bufs {
		n += bufs[i].Len()
	}
	for _, _ = range bufs {
		n++
	}
	for _, p := range ptrs {
		n += p.Len()
	}
	for b := range ch {
		n += b.Len()
	}
	for _, b := range seq {
		n += b.Len()
	}
	return n
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy go test -count=1 ./analyzers/nocopy
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/analyzers/nocopy [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/nocopy: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b/analyzers/nocopy
```

- [ ] **Step 3: Implement.** The analyzer and the `All()` line.

Create `analyzers/nocopy/doc.go`:

```go
// Package nocopy reports a copy of an existing value whose methods use a
// pointer receiver: bytes.Buffer, bytes.Reader, strings.Builder,
// strings.Reader, bufio.Reader, bufio.Writer, bufio.Scanner and
// hash/maphash.Hash, and the structs and arrays holding one by value (Go code
// review comments: copying; D182; Phase 5 design §7.4).
//
// Types holding a sync.Locker or noCopy are skipped: govet's copylocks
// reports them.
package nocopy
```

Create `analyzers/nocopy/nocopy.go`:

```go
package nocopy

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a copied value of a type whose methods use a pointer receiver.
var Analyzer = &analysis.Analyzer{
	Name: "nocopy",
	Doc:  "reports a copy of a bytes.Buffer, strings.Builder or other value whose methods use a pointer receiver; use a pointer (Go code review comments: copying)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-nocopy",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	nullary := types.NewSignatureType(nil, nil, nil, nil, nil, false)
	c := checker{pass, types.NewInterfaceType([]*types.Func{
		types.NewFunc(token.NoPos, nil, "Lock", nullary),
		types.NewFunc(token.NoPos, nil, "Unlock", nullary),
	}, nil).Complete()}
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				c.values(n.Rhs)
			case *ast.ValueSpec:
				c.values(n.Values)
			case *ast.CallExpr:
				c.args(n)
			case *ast.RangeStmt:
				c.rangeValue(n)
			case *ast.FuncDecl:
				if n.Recv != nil {
					c.params(n.Recv)
				}
				c.params(n.Type.Params)
			case *ast.FuncLit:
				c.params(n.Type.Params)
			}
			return true
		})
	}
	return nil, nil
}

type checker struct {
	pass   *analysis.Pass
	locker *types.Interface // sync.Locker's methods, as copylocks declares them
}

// values reports each of exprs, the right-hand sides of an assignment or a
// var declaration, that copies an existing value.
func (c checker) values(exprs []ast.Expr) {
	for _, e := range exprs {
		c.existing(e)
	}
}

// args reports each argument of call that copies an existing value into a
// value parameter. An interface parameter is not one, and a conversion to a
// type other than a function type has no signature.
func (c checker) args(call *ast.CallExpr) {
	sig, ok := c.pass.TypesInfo.TypeOf(call.Fun).Underlying().(*types.Signature)
	if !ok {
		return
	}
	for i, arg := range call.Args {
		if p := param(sig, i); p != nil && !types.IsInterface(p) {
			c.existing(arg)
		}
	}
}

// param returns the type of the parameter that takes argument i of a call of
// sig, or nil when there is none: a single multi-value argument stands for
// several parameters. A slice spread with ... into a variadic parameter is
// never a hazard type, so it is matched with the element type too.
func param(sig *types.Signature, i int) types.Type {
	params := sig.Params()
	last := params.Len() - 1
	if sig.Variadic() && i >= last {
		if s, ok := params.At(last).Type().Underlying().(*types.Slice); ok {
			return s.Elem()
		}
		return params.At(last).Type() // a string spread into append's ...byte
	}
	if i <= last {
		return params.At(i).Type()
	}
	return nil
}

// existing reports e when it is an identifier, a selector, an index
// expression or a dereference, through parentheses: a value that already
// exists, not a composite literal or a call result.
func (c checker) existing(e ast.Expr) {
	tv, ok := c.pass.TypesInfo.Types[e]
	if !ok || !tv.IsValue() {
		return
	}
	t := tv.Type
	// v, ok := m[k] records the type of m[k] as (V, bool).
	if tuple, ok := t.(*types.Tuple); ok && tuple.Len() > 0 {
		t = tuple.At(0).Type()
	}
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr, *ast.StarExpr:
		c.report(e, exprident.Print(e), t)
	}
}

// rangeValue reports the value variable of a range over a slice, array or
// map.
func (c checker) rangeValue(r *ast.RangeStmt) {
	if id, ok := r.Value.(*ast.Ident); r.Value == nil || ok && id.Name == "_" {
		return
	}
	info := c.pass.TypesInfo
	switch info.TypeOf(r.X).Underlying().(type) {
	case *types.Slice, *types.Array, *types.Map:
		c.report(r.Value, exprident.Print(r.Value), info.TypeOf(r.Value))
	}
}

// params reports each parameter, or receiver, in fields: at its name, or at
// its type when it has none. A variadic parameter's type is a slice.
func (c checker) params(fields *ast.FieldList) {
	for _, field := range fields.List {
		t := c.pass.TypesInfo.TypeOf(field.Type)
		if len(field.Names) == 0 {
			c.report(field.Type, exprident.Print(field.Type), t)
		}
		for _, name := range field.Names {
			c.report(name, name.Name, t)
		}
	}
}

// report reports the copy at n, printed as expr, when t is a hazard type.
func (c checker) report(n ast.Node, expr string, t types.Type) {
	if !holds(t) || c.locks(t) {
		return
	}
	c.pass.Reportf(n.Pos(), "%s copies a %s, whose methods use a pointer receiver; the copy shares or corrupts its buffer (a copied strings.Builder panics on use); use a pointer (Go code review comments: copying)", expr, types.TypeString(t, types.RelativeTo(c.pass.Pkg)))
}

// holds reports whether t is one of D182's types, or a struct or array type
// holding one by value, recursively.
func holds(t types.Type) bool {
	if named, ok := types.Unalias(t).(*types.Named); ok && named.Obj().Pkg() != nil {
		switch named.Obj().Pkg().Path() + "." + named.Obj().Name() {
		case "bytes.Buffer", "bytes.Reader", "strings.Builder", "strings.Reader",
			"bufio.Reader", "bufio.Writer", "bufio.Scanner", "hash/maphash.Hash":
			return true
		}
	}
	switch u := t.Underlying().(type) {
	case *types.Struct:
		for f := range u.Fields() {
			if holds(f.Type()) {
				return true
			}
		}
	case *types.Array:
		return holds(u.Elem())
	}
	return false
}

// locks reports whether t, or its array element type, is a struct type
// copylocks reports a copy of: one whose pointer but not its value
// implements sync.Locker (sync.Mutex, noCopy), or that holds such a struct
// by value, recursively (x/tools go/analysis/passes/copylock lockPath).
func (c checker) locks(t types.Type) bool {
	for {
		a, ok := t.Underlying().(*types.Array)
		if !ok {
			break
		}
		t = a.Elem()
	}
	s, ok := t.Underlying().(*types.Struct)
	if !ok {
		return false
	}
	if types.Implements(types.NewPointer(t), c.locker) && !types.Implements(t, c.locker) {
		return true
	}
	for f := range s.Fields() {
		if c.locks(f.Type()) {
			return true
		}
	}
	return false
}
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/newval"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/newval"
	"github.com/jacaudi/tricorder/analyzers/nocopy"
```

Replacement 2 of 2. Replace

```go
		newval.Analyzer,
```

with

```go
		newval.Analyzer,
		nocopy.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy go test -count=1 ./analyzers/nocopy
```

Expected:

```
ok  	github.com/jacaudi/tricorder/analyzers/nocopy
```

- [ ] **Step 5: Add the `current/` case, the golden line(s) and the RULES.md rows.** 

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-newval"></a>TR-newval | Suggest `new(expr)` for a variable declared only to take its address: `x := <constant>` or `var x = <constant>` at any distance, or a non-constant initializer whose `&x` is in the next statement (Go 1.26; fix for basic literals in `:=` only) | modern-go-guidelines Go 1.26; D143; design §6.7; Phase 4 design §7.3 | tricorder `newval` | ENFORCED | P1 |
```

with

```markdown
| <a id="tr-newval"></a>TR-newval | Suggest `new(expr)` for a variable declared only to take its address: `x := <constant>` or `var x = <constant>` at any distance, or a non-constant initializer whose `&x` is in the next statement (Go 1.26; fix for basic literals in `:=` only) | modern-go-guidelines Go 1.26; D143; design §6.7; Phase 4 design §7.3 | tricorder `newval` | ENFORCED | P1 |
| <a id="tr-nocopy"></a>TR-nocopy | Copy of an existing `bytes.Buffer`, `bytes.Reader`, `strings.Builder`, `strings.Reader`, `bufio.Reader`, `bufio.Writer`, `bufio.Scanner` or `hash/maphash.Hash` value, or of a struct or array holding one by value (recursively): an identifier, selector, index expression or dereference on the right of `=`, `:=` or a `var` initializer, or passed to a non-interface parameter; a `range` value variable over a slice, array or map of one; a function, method or function-literal parameter, or value receiver, of such a type. Not reported: `return x`, composite literals, call results, and types holding a `sync.Locker` or `noCopy` (govet `copylocks` reports them) | CRC#copying, GD#copying; D182; Phase 5 design §7.4 | tricorder `nocopy` | ENFORCED | P5 |
```

Replacement 2 of 2. Replace

```markdown
| UP-58 | Don't copy locks, or values whose methods are on `*T` (e.g. `bytes.Buffer`) | CRC#copying, GD#copying | govet `copylocks` — missing: copying values with pointer-only methods (P5) | PARTIAL | P5 |
```

with

```markdown
| UP-58 | Don't copy locks, or values whose methods are on `*T` (e.g. `bytes.Buffer`) | CRC#copying, GD#copying | govet `copylocks`; tricorder `nocopy` (D182's types) — missing: other types whose methods are all on `*T` (declined, D168) | PARTIAL | — |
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
gofatal: gofatal_test.go:11
golife: golife.go:4
httptimeout: net.go:9
inband: inband.go:9
integtag: x_integration_test.go:1
libloglevel: libloglevel.go:9
libpanic: libpanic.go:5
lockdefer: lockdefer.go:7
logandreturn: logandreturn.go:11
mainexit: cmd/mainexit/main.go:16
minmaxloop: minmaxloop.go:5
mustcall: mustcall.go:6
newval: gated.go:20
newval: gated.go:7
nocopy: nocopy.go:7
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

Create `e2e/testdata/current/nocopy.go`:

```go
package fixture

import "strings"

// nocopyJoin copies a strings.Builder; nocopy wants a pointer.
func nocopyJoin(sb *strings.Builder) string {
	c := *sb
	return c.String()
}
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -232,0 +233 @@ tricorder/mustcall up019/up019.go:25
+tricorder/nocopy up058/up058.go:30
```

then `239 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy mkdir -p /tmp/go-tricorder-phase5b
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5b/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy bash /tmp/go-tricorder-phase5b/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b /tmp/go-tricorder-phase5b/churn-out nocopy
```

Expected: `stormglass … nocopy=0`, `fleet-cli … nocopy=0`, `diyddns … nocopy=0`. Design §4.3: 0/0/0.

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy git add RULES.md analyzers/nocopy/doc.go analyzers/nocopy/nocopy.go analyzers/nocopy/nocopy_test.go analyzers/nocopy/testdata e2e/testdata/current/expected.txt e2e/testdata/current/nocopy.go e2e/testdata/upstream/expected.txt tricorder.go
rtk proxy git commit -m "feat(nocopy): report copies of buffer types whose methods use a pointer receiver" -m "Phase 5 design §7.4 (UP-58; D182): a copy of an existing bytes.Buffer, bytes.Reader, strings.Builder, strings.Reader, bufio.Reader/Writer/Scanner or maphash.Hash value (or a struct or array holding one by value) is reported: on the right of =, := or a var initializer, as a value argument, as a range value, or as a value parameter or receiver. Types govet copylocks covers are skipped." -m "RULES.md: TR-nocopy; UP-58 stays PARTIAL with Phase — (other pointer-method types declined, D168). The upstream golden gains nocopy up058/up058.go:30 (239 lines). Churn: stormglass 0, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(nocopy): report copies of buffer types whose methods use a pointer receiver`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 5: `sigchan` (design §7.5; EG-CC6b)

**Files:**
- Create: `analyzers/sigchan/doc.go`, `analyzers/sigchan/sigchan.go`, `analyzers/sigchan/sigchan_test.go`, `analyzers/sigchan/testdata/a/a_test.go`, `analyzers/sigchan/testdata/a/gen.go`, `analyzers/sigchan/testdata/a/go.mod`, `analyzers/sigchan/testdata/a/ignored.go`, `analyzers/sigchan/testdata/a/reported.go`, `e2e/testdata/current/sigchan.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `tricorder.go`

**Interfaces:**
- Consumes: `objident.Builtin`, `scope.Files`.
- Produces: `sigchan.Analyzer`.

- [ ] **Step 1: Write the failing tests.** 

Create `analyzers/sigchan/sigchan_test.go`:

```go
package sigchan_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/sigchan"
)

func TestSigchan(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), sigchan.Analyzer, "./...")
}
```

Create `analyzers/sigchan/testdata/a/a_test.go`:

```go
package a

import "testing"

// Test files are checked.
func TestSignal(t *testing.T) {
	finished := make(chan bool) // want `^chan bool finished only signals:`
	go func() { finished <- true }()
	<-finished
}
```

Create `analyzers/sigchan/testdata/a/gen.go`:

```go
// Code generated by hand for the sigchan test. DO NOT EDIT.

package a

// Generated files are not reported, but their uses count.
func generatedSignal() {
	ch := make(chan bool, 1)
	ch <- true
	<-ch
}

func generatedEscape() { consume(hidden) }
```

Create `analyzers/sigchan/testdata/a/go.mod`:

```
module a

go 1.27
```

Create `analyzers/sigchan/testdata/a/ignored.go`:

```go
package a

// A value read in any form.
func valueReads() bool {
	a := make(chan bool, 1)
	a <- true
	v := <-a

	b := make(chan bool, 1)
	b <- true
	if <-b {
		v = false
	}

	c := make(chan bool, 1)
	c <- true
	_, ok := <-c

	d := make(chan bool, 1)
	d <- true
	select {
	case got := <-d:
		v = got
	default:
	}

	e := make(chan bool, 1)
	close(e)
	for got := range e {
		v = got
	}

	f := make(chan bool, 1)
	f <- true
	return v && ok && <-f
}

// A send of a variable carries a value.
func variableSend(cond bool) {
	ch := make(chan bool, 1)
	ch <- cond
	<-ch
}

// Escapes: passed as an argument, assigned, returned, sent on a channel,
// stored in a struct, slice or map, or its address taken.
func consume(ch chan bool) { <-ch }

func passed() {
	ch := make(chan bool)
	go consume(ch)
	ch <- true
}

func assigned() {
	ch := make(chan bool, 1)
	other := ch
	ch <- true
	<-other
}

func returned() chan bool {
	ch := make(chan bool)
	go func() { ch <- true }()
	return ch
}

func sentOn(chs chan chan bool) {
	ch := make(chan bool, 1)
	chs <- ch
	ch <- true
}

// holder's field is read, so a local stored in it carries values.
type holder struct{ ch chan bool }

func (h holder) get() bool { return <-h.ch }

func stored() []holder {
	a := make(chan bool, 1)
	b := make(chan bool, 1)
	c := make(chan bool, 1)
	a <- true
	b <- true
	c <- true
	_ = []chan bool{b}
	_ = map[string]chan bool{"c": c}
	return []holder{{ch: a}}
}

func addressed() {
	ch := make(chan bool, 1)
	p := &ch
	ch <- true
	<-*p
}

// A field given a channel made elsewhere.
type relay struct{ done chan bool }

func newRelay(done chan bool) *relay {
	r := &relay{}
	r.done = done
	return r
}

func (r *relay) fire() { r.done <- true }

type unkeyed struct{ done chan bool }

func newUnkeyed(done chan bool) unkeyed { return unkeyed{done} }

func (u unkeyed) wait() { <-u.done }

// Values not made in place: a call result and a range variable.
func makeChan() chan bool { return make(chan bool) }

func fromCall() {
	ch := makeChan()
	close(ch)
}

func fromRange(chs []chan bool) {
	for _, c := range chs {
		<-c
	}
}

// Parameters and named results come from outside.
func param(ch chan bool) {
	ch <- true
}

func result() (ch chan bool) {
	return
}

// len, cap, comparison with nil and assigning nil are uses sigchan does
// not place.
func otherUses() int {
	a := make(chan bool, 1)
	a <- true
	n := len(a)

	b := make(chan bool, 1)
	b <- true
	n += cap(b)

	c := make(chan bool, 1)
	if c == nil {
		n++
	}

	d := make(chan bool, 1)
	d <- true
	d = nil
	return n
}

// Exported package-level variables and fields.
var Quit = make(chan bool)

func waitExported() { <-Quit }

type Service struct{ Done chan bool }

func (s Service) Wait() { <-s.Done }

// Other channel types, a named element type and a named channel type.
type flag bool

type quitChan chan bool

func otherTypes() {
	a := make(chan struct{})
	b := make(chan int, 1)
	c := make(chan flag, 1)
	d := make(quitChan, 1)
	close(a)
	b <- 1
	c <- true
	d <- true
	<-b
	<-c
	<-d
}

// A package-level variable that escapes only in a generated file.
var hidden = make(chan bool)

func waitHidden() { <-hidden }

// A field of a generic struct that escapes through an instantiation.
type gbox[T any] struct {
	v  T
	ch chan bool
}

func leak(b gbox[int]) chan bool { return b.ch }

// An unkeyed literal whose &T is elided.
type elided struct{ done chan bool }

func elidedLits(done chan bool) []*elided { return []*elided{{done}} }

func (e *elided) wait() { <-e.done }

// A map key is not a struct literal's field name.
func mapKey() map[chan bool]chan bool {
	k := make(chan bool, 1)
	k <- true
	return map[chan bool]chan bool{k: make(chan bool)}
}

// Declared with a value other than make, and two values from one call.
func twoChans() (chan bool, chan bool) { return make(chan bool), make(chan bool) }

func declaredOther() {
	var a = makeChan()
	b, c := twoChans()
	var d, e = twoChans()
	close(a)
	close(b)
	close(c)
	close(d)
	close(e)
}

// A field copied into a declared variable.
type source struct{ ch chan bool }

func copied(s source) {
	var c = s.ch
	close(c)
}

// A local handed to a field but also read, handed along a chain of
// variables, or handed to an exported field.
type leaky struct{ ch chan bool }

func newLeaky() leaky {
	ch := make(chan bool, 1)
	l := leaky{ch: ch}
	ch <- true
	if <-ch {
		return leaky{}
	}
	return l
}

func (l leaky) wait() { <-l.ch }

type chained struct{ ch chan bool }

func newChained() *chained {
	a := make(chan bool, 1)
	b := a
	return &chained{ch: b}
}

func (c *chained) wait() { <-c.ch }

type Exported struct{ Done chan bool }

func newExported() Exported {
	done := make(chan bool)
	return Exported{Done: done}
}

// Only a local is handed to a field: a package-level variable or another
// field stored in one escapes.
var shared = make(chan bool)

type sharer struct{ ch chan bool }

func newSharer() sharer { return sharer{ch: shared} }

func (s sharer) wait() { <-s.ch }

type mirror struct{ ch chan bool }

func (m *mirror) copyFrom(t *mirror) { m.ch = t.ch }

func (m *mirror) wait() { <-m.ch }

func newMirror() *mirror { return &mirror{ch: make(chan bool)} }

func sendShared() { shared <- true }
```

Create `analyzers/sigchan/testdata/a/reported.go`:

```go
package a

// A local, sent a constant and received as a statement.
func statementReceive() {
	done := make(chan bool) // want `^chan bool done only signals: its values are never read; use chan struct\{\} and send struct\{\}\{\}; or close it to wake every receiver \(a later send then panics\); or a context\.Context for cancellation \(go-standards §13; Effective Go: channels\)$`
	go func() { done <- true }()
	<-done
}

// _ = <-ch, and a false send.
func blankReceive() {
	ready := make(chan bool, 1) // want `^chan bool ready only signals:`
	ready <- false
	_ = <-ready
}

// case <-ch: and a send case, in a select.
func selectCases(stop chan struct{}) {
	tick := make(chan bool, 1) // want `^chan bool tick only signals:`
	select {
	case tick <- true:
	case <-stop:
	}
	select {
	case <-tick:
	case _ = <-tick:
	default:
	}
}

// for range ch, ended by close(ch).
func rangeClose() {
	events := make(chan bool) // want `^chan bool events only signals:`
	go func() {
		events <- true
		close(events)
	}()
	for range events {
	}
	for _ = range events {
	}
}

// Parentheses around the channel and the receive, and a named constant.
const on = true

func parenthesized() {
	ch := make(chan bool, 1) // want `^chan bool ch only signals:`
	(ch) <- on
	(<-ch)
	close((ch))
}

// var with a make value, and with none, made later.
func declared() {
	var a = make(chan bool, 1) // want `^chan bool a only signals:`
	var b chan bool            // want `^chan bool b only signals:`
	b = make(chan bool, 1)
	a <- true
	b <- true
	<-a
	<-b
}

// Two channels made in one assignment.
func pair() {
	left, right := make(chan bool, 1), make(chan bool, 1) // want `^chan bool left only signals:` `^chan bool right only signals:`
	left <- true
	right <- true
	<-left
	<-right
}

// Exported is only a package-level or field property: a local with a
// capital name is still reported.
func capitalLocal() {
	Done := make(chan bool, 1) // want `^chan bool Done only signals:`
	Done <- true
	<-Done
}

// Directional channels, made with make.
func directional() {
	var out chan<- bool = make(chan bool, 1) // want `^chan bool out only signals:`
	var in <-chan bool = make(chan bool)     // want `^chan bool in only signals:`
	out <- true
	select {
	case <-in:
	default:
	}
}

// An alias of bool, and an alias of the channel type.
type (
	truth  = bool
	signal = chan bool
)

func aliases() {
	t := make(chan truth, 1) // want `^chan bool t only signals:`
	var s signal = make(signal, 1) // want `^chan bool s only signals:`
	t <- true
	s <- true
	<-t
	<-s
}

// Inside a generic function.
func generic[T any](v T) T {
	ch := make(chan bool, 1) // want `^chan bool ch only signals:`
	ch <- true
	<-ch
	return v
}

// An unexported package-level variable, used from two functions.
var quit = make(chan bool) // want `^chan bool quit only signals:`

func waitQuit() { <-quit }

func sendQuit() { quit <- true }

// A package-level variable made in init.
var stopped chan bool // want `^chan bool stopped only signals:`

func init() { stopped = make(chan bool, 1) }

func stopNow() {
	stopped <- true
	<-stopped
}

// An unexported field, made in a keyed literal and by assignment.
type worker struct {
	quit chan bool // want `^chan bool quit only signals:`
	jobs chan int
}

func newWorker() *worker {
	return &worker{quit: make(chan bool), jobs: make(chan int)}
}

func (w *worker) restart() { w.quit = make(chan bool) }

func (w *worker) run() {
	for {
		select {
		case j := <-w.jobs:
			_ = j
		case <-w.quit:
			return
		}
	}
}

func (w *worker) stop() { w.quit <- true }

// A field of an exported struct, made in an unkeyed literal.
type Pool struct {
	size int
	done chan bool // want `^chan bool done only signals:`
}

func NewPool() Pool { return Pool{4, make(chan bool)} }

func (p Pool) Close() { close(p.done) }

// A field of a generic struct, used through an instantiation.
type box[T any] struct {
	v     T
	ready chan bool // want `^chan bool ready only signals:`
}

func fill(b *box[int]) {
	b.ready = make(chan bool, 1)
	b.ready <- true
	<-b.ready
}

// Fields given locals made just before, as a constructor does: the fields
// are reported, the locals are handed on.
type pusher struct {
	more chan bool // want `^chan bool more only signals:`
	kick chan bool // want `^chan bool kick only signals:`
}

func newPusher() *pusher {
	more := make(chan bool, 1)
	kick := make(chan bool, 1)
	p := &pusher{more: more}
	p.kick = kick
	return p
}

func (p *pusher) push() {
	select {
	case p.more <- true:
	default:
	}
	p.kick <- true
	<-p.more
	<-p.kick
}

type ticker struct{ c chan bool } // want `^chan bool c only signals:`

func newTicker() ticker {
	c := make(chan bool)
	return ticker{(c)}
}

func (t ticker) stop() { close(t.c) }
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy go test -count=1 ./analyzers/sigchan
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/analyzers/sigchan [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/sigchan: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b/analyzers/sigchan
```

- [ ] **Step 3: Implement.** The analyzer and the `All()` line.

Create `analyzers/sigchan/doc.go`:

```go
// Package sigchan reports a chan bool whose values are never read: every
// send is a constant, every receive discards its value, and the channel is
// handed on only where it is made, so it only signals, which chan struct{},
// close or a context.Context says plainly (Effective Go: channels;
// go-standards §13; Phase 5 design §7.5).
//
// A field given a local channel, as a constructor stores one it has just
// made, counts as made there; the local is handed on and not reported.
package sigchan
```

Create `analyzers/sigchan/sigchan.go`:

```go
package sigchan

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a chan bool used only to signal.
var Analyzer = &analysis.Analyzer{
	Name: "sigchan",
	Doc:  "reports a chan bool whose values are never read; use chan struct{}, close or a context.Context (Effective Go: channels)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-sigchan",
	Run:  run,
}

type checker struct {
	pass     *analysis.Pass
	unplaced map[*types.Var]bool         // signal objects with a use that may read a value or hand the channel on
	sources  map[*types.Var][]*types.Var // the signal objects whose channel each signal field is given
	handed   map[*types.Var]bool         // signal objects stored in a signal field
}

func run(pass *analysis.Pass) (any, error) {
	c := &checker{pass: pass, unplaced: map[*types.Var]bool{}, sources: map[*types.Var][]*types.Var{}, handed: map[*types.Var]bool{}}
	// Uses are placed in every file, generated ones included: a channel that
	// escapes or is read only in generated code still carries values.
	for _, f := range pass.Files {
		var stack []ast.Node
		ast.Inspect(f, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			switch n := n.(type) {
			case *ast.Ident:
				if v := c.signal(pass.TypesInfo.ObjectOf(n)); v != nil && !c.placed(v, n, stack) {
					c.unplaced[v] = true
				}
			case *ast.CompositeLit:
				c.positional(n)
			}
			stack = append(stack, n)
			return true
		})
	}
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			if v := c.signal(pass.TypesInfo.Defs[id]); v != nil && !c.handed[v] && c.signalsOnly(v) {
				pass.Reportf(id.Pos(), "chan bool %s only signals: its values are never read; use chan struct{} and send struct{}{}; or close it to wake every receiver (a later send then panics); or a context.Context for cancellation (go-standards §13; Effective Go: channels)", id.Name)
			}
			return true
		})
	}
	return nil, nil
}

// signalsOnly reports whether every use of v, and of each variable whose
// channel v is given, only signals.
func (c *checker) signalsOnly(v *types.Var) bool {
	return !c.unplaced[v] && !slices.ContainsFunc(c.sources[v], func(s *types.Var) bool { return c.unplaced[s] })
}

// signal returns obj's origin when obj is a variable or field of type chan
// bool, in any direction and through aliases, that is not exported: a field
// or package-level variable with a capitalized name is exported, a local
// variable never is. A named channel or element type is not chan bool.
func (c *checker) signal(obj types.Object) *types.Var {
	v, ok := obj.(*types.Var)
	if !ok {
		return nil
	}
	v = v.Origin() // a field of an instantiated generic struct
	ch, ok := types.Unalias(v.Type()).(*types.Chan)
	if !ok || !types.Identical(ch.Elem(), types.Typ[types.Bool]) {
		return nil
	}
	if (v.IsField() || c.global(v)) && v.Exported() {
		return nil
	}
	return v
}

func (c *checker) global(v *types.Var) bool { return v.Parent() == c.pass.Pkg.Scope() }

// local reports whether e, through parentheses, is an identifier denoting a
// local signal variable, a parameter included.
func (c *checker) local(e ast.Expr) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return false
	}
	v := c.signal(c.pass.TypesInfo.Uses[id])
	return v != nil && !c.global(v)
}

// placed reports whether the identifier id, denoting the signal channel v,
// with ancestors stack, is a use the rule allows: a send of a constant, a
// receive that discards its value, a range with no variables, close, the
// field's declaration, a declaration or assignment that gives v a channel
// made in place, or a store of v in a signal field. Every other use, the
// declaration of a parameter or result among them, may read a value or hand
// the channel on.
func (c *checker) placed(v *types.Var, id *ast.Ident, stack []ast.Node) bool {
	var ref ast.Expr = id
	i := len(stack) - 1
	if sel, ok := stack[i].(*ast.SelectorExpr); ok && sel.Sel == id {
		ref, i = sel, i-1
	}
	ref, i = outer(ref, stack, i)
	if signals(c.pass.TypesInfo, ref, stack, i) || c.creates(v, ref, stack, i) {
		return true
	}
	// A channel stored in a signal field is handed on and never reported
	// itself; the field's own reference judges whether it is fresh.
	if field := c.field(ref, stack[i]); field != nil {
		c.sources[field] = append(c.sources[field], v)
		c.handed[v] = true
		return true
	}
	return false
}

// signals reports whether ref, the channel's reference with its parent at
// stack[i], sends a constant, receives and discards the value, ranges with
// no variables, or closes the channel.
func signals(info *types.Info, ref ast.Expr, stack []ast.Node, i int) bool {
	switch p := stack[i].(type) {
	case *ast.SendStmt:
		return p.Chan == ref && info.Types[p.Value].Value != nil
	case *ast.UnaryExpr:
		if p.Op != token.ARROW {
			return false
		}
		_, j := outer(p, stack, i-1)
		return discards(stack[j])
	case *ast.RangeStmt:
		return p.X == ref && (p.Key == nil || blank(p.Key)) && p.Value == nil
	case *ast.CallExpr:
		return objident.Builtin(info, p, "close")
	}
	return false
}

// creates reports whether ref, the reference to v with its parent at
// stack[i], declares the field v, declares v with no value, or gives v a
// fresh channel in a declaration, an assignment or a struct literal's key.
func (c *checker) creates(v *types.Var, ref ast.Expr, stack []ast.Node, i int) bool {
	switch p := stack[i].(type) {
	case *ast.AssignStmt:
		k := slices.Index(p.Lhs, ref)
		return k >= 0 && len(p.Rhs) == len(p.Lhs) && c.fresh(v, p.Rhs[k])
	case *ast.ValueSpec:
		name, _ := ref.(*ast.Ident) // nil for a selector among the values
		k := slices.Index(p.Names, name)
		return k >= 0 && (len(p.Values) == 0 || (len(p.Values) == len(p.Names) && c.fresh(v, p.Values[k])))
	case *ast.KeyValueExpr: // a struct literal's key is the field's bare name
		return v.IsField() && p.Key == ref && c.fresh(v, p.Value)
	case *ast.Field:
		_, inStruct := stack[i-2].(*ast.StructType) // Field, FieldList, StructType
		return inStruct
	}
	return false
}

// fresh reports whether value gives v a channel made in place: a make call,
// or, for a field, a local signal variable, as a constructor stores one it
// has just made. A local given its channel by another variable is not fresh
// itself, so a chain of variables is not followed.
func (c *checker) fresh(v *types.Var, value ast.Expr) bool {
	call, ok := ast.Unparen(value).(*ast.CallExpr)
	if ok && objident.Builtin(c.pass.TypesInfo, call, "make") {
		return true
	}
	return v.IsField() && c.local(value)
}

// field returns the signal field that ref, whose parent is parent, is the
// value of: in an assignment to the field, as the value of a struct
// literal's key, or as an element of an unkeyed struct literal.
func (c *checker) field(ref ast.Expr, parent ast.Node) *types.Var {
	info := c.pass.TypesInfo
	var obj types.Object
	switch p := parent.(type) {
	case *ast.AssignStmt:
		if k := slices.Index(p.Rhs, ref); k >= 0 && len(p.Lhs) == len(p.Rhs) {
			if sel, ok := ast.Unparen(p.Lhs[k]).(*ast.SelectorExpr); ok {
				obj = info.Uses[sel.Sel]
			}
		}
	case *ast.KeyValueExpr:
		if key, ok := p.Key.(*ast.Ident); ok && p.Value == ref {
			obj = info.Uses[key]
		}
	case *ast.CompositeLit:
		if st := structOf(info, p); st != nil {
			obj = st.Field(slices.Index(p.Elts, ref))
		}
	}
	if v := c.signal(obj); v != nil && v.IsField() {
		return v
	}
	return nil
}

// positional marks each signal field that an unkeyed struct literal gives a
// value other than a fresh channel: no identifier names the field there.
func (c *checker) positional(lit *ast.CompositeLit) {
	st := structOf(c.pass.TypesInfo, lit)
	if st == nil || len(lit.Elts) == 0 {
		return
	}
	if _, keyed := lit.Elts[0].(*ast.KeyValueExpr); keyed {
		return
	}
	for i, elt := range lit.Elts {
		if v := c.signal(st.Field(i)); v != nil && !c.fresh(v, elt) {
			c.unplaced[v] = true
		}
	}
}

// structOf returns the struct type of lit, a struct literal, its &T elided
// in an element literal included, or nil for any other literal.
func structOf(info *types.Info, lit *ast.CompositeLit) *types.Struct {
	t := info.TypeOf(lit)
	if ptr, ok := t.Underlying().(*types.Pointer); ok {
		t = ptr.Elem()
	}
	st, _ := t.Underlying().(*types.Struct)
	return st
}

// outer returns e wrapped in every parenthesis around it, and the index in
// stack of the node holding the outermost one; i is the index of e's parent.
func outer(e ast.Expr, stack []ast.Node, i int) (ast.Expr, int) {
	for {
		p, ok := stack[i].(*ast.ParenExpr)
		if !ok {
			return e, i
		}
		e, i = p, i-1
	}
}

// discards reports whether parent, the node holding a receive, drops the
// value received: the receive is a statement, a select case's
// communication included, or the one value of _ = <-ch (_ := does not
// compile).
func discards(parent ast.Node) bool {
	switch p := parent.(type) {
	case *ast.ExprStmt:
		return true
	case *ast.AssignStmt:
		return len(p.Lhs) == 1 && blank(p.Lhs[0])
	}
	return false
}

func blank(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == "_"
}
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/secretfield"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/secretfield"
	"github.com/jacaudi/tricorder/analyzers/sigchan"
```

Replacement 2 of 2. Replace

```go
		secretfield.Analyzer,
```

with

```go
		secretfield.Analyzer,
		sigchan.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy go test -count=1 ./analyzers/sigchan
```

Expected:

```
ok  	github.com/jacaudi/tricorder/analyzers/sigchan
```

- [ ] **Step 5: Add the `current/` case and the RULES.md rows.** 

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-secretfield"></a>TR-secretfield | `Secret` in an unexported field of a struct without `Format`/`LogValue`; `%p` on a string `Secret`; secret-named plain field in a `mapstructure` config struct | go-standards §15.2; D40, D60; Phase 3 design §5.5 | tricorder `secretfield` | ENFORCED | P3 |
```

with

```markdown
| <a id="tr-secretfield"></a>TR-secretfield | `Secret` in an unexported field of a struct without `Format`/`LogValue`; `%p` on a string `Secret`; secret-named plain field in a `mapstructure` config struct | go-standards §15.2; D40, D60; Phase 3 design §5.5 | tricorder `secretfield` | ENFORCED | P3 |
| <a id="tr-sigchan"></a>TR-sigchan | `chan bool` local, unexported package-level variable or unexported field whose every send is a constant and every receive discards its value (`close` allowed), and which is never handed on except where it is made with `make` (a field may be given a local made so, as a constructor does) → `chan struct{}`, `close` or a `context.Context`; parameters, results and exported objects skipped | Effective Go #channels; go-standards §13; Phase 5 design §7.5 | tricorder `sigchan` | ENFORCED | P5 |
```

Replacement 2 of 2. Replace

```markdown
| EG-CC6b | `quit chan bool` | Effective Go #channels | GAP #12 | GAP | P5 |
```

with

```markdown
| EG-CC6b | `quit chan bool` | Effective Go #channels | tricorder `sigchan` | ENFORCED | P5 |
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
gofatal: gofatal_test.go:11
golife: golife.go:4
httptimeout: net.go:9
inband: inband.go:9
integtag: x_integration_test.go:1
libloglevel: libloglevel.go:9
libpanic: libpanic.go:5
lockdefer: lockdefer.go:7
logandreturn: logandreturn.go:11
mainexit: cmd/mainexit/main.go:16
minmaxloop: minmaxloop.go:5
mustcall: mustcall.go:6
newval: gated.go:20
newval: gated.go:7
nocopy: nocopy.go:7
nogoinctor: ctor.go:8
oncefunc: oncefunc.go:12
optionstyle: optionstyle.go:9
persistflag: persistflag.go:7
reverseloop: reverseloop.go:5
secretfield: secretfield.go:6
sigchan: sigchan.go:6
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

Create `e2e/testdata/current/sigchan.go`:

```go
package fixture

// sigchanWait waits for a goroutine that only signals; sigchan wants chan
// struct{} for done.
func sigchanWait() {
	done := make(chan bool)
	go func() { done <- true }()
	<-done
}
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then no diff output, then `239 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy mkdir -p /tmp/go-tricorder-phase5b
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5b/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy bash /tmp/go-tricorder-phase5b/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b /tmp/go-tricorder-phase5b/churn-out sigchan
```

Expected: `stormglass … sigchan=1`, `fleet-cli … sigchan=0`, `diyddns … sigchan=0`. Design §4.3: 1/0/0, stormglass `internal/prometheus/writer.go:33`.

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy git add RULES.md analyzers/sigchan/doc.go analyzers/sigchan/sigchan.go analyzers/sigchan/sigchan_test.go analyzers/sigchan/testdata e2e/testdata/current/expected.txt e2e/testdata/current/sigchan.go tricorder.go
rtk proxy git commit -m "feat(sigchan): report a chan bool that only signals" -m "Phase 5 design §7.5 (EG-CC6b): a local, unexported package-level or unexported field chan bool whose every send is a constant, whose every receive discards its value, and which never escapes except at its make, across the package, is reported at its declaration with the chan struct{}, close and context alternatives. Plan-level ruling 21: a fresh local handed to a field counts as created with make." -m "RULES.md: TR-sigchan and EG-CC6b ENFORCED. No upstream golden line (239 lines). Churn: stormglass 1, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(sigchan): report a chan bool that only signals`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 6: `refrecv` (design §7.6; UP-59)

**Files:**
- Create: `analyzers/refrecv/doc.go`, `analyzers/refrecv/refrecv.go`, `analyzers/refrecv/refrecv_test.go`, `analyzers/refrecv/testdata/a/a_test.go`, `analyzers/refrecv/testdata/a/gen.go`, `analyzers/refrecv/testdata/a/go.mod`, `analyzers/refrecv/testdata/a/ignored.go`, `analyzers/refrecv/testdata/a/reported.go`, `e2e/testdata/current/refrecv.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `stmtident.IsVar`, `scope.Files`.
- Produces: `refrecv.Analyzer`.

- [ ] **Step 1: Write the failing tests.** 

Create `analyzers/refrecv/refrecv_test.go`:

```go
package refrecv_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/refrecv"
)

func TestRefrecv(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), refrecv.Analyzer, "./...")
}
```

Create `analyzers/refrecv/testdata/a/a_test.go`:

```go
package a

// Test files are checked.
type fakeStore map[string][]byte

func (f *fakeStore) Load(k string) []byte { return (*f)[k] } // want `^fakeStore is a map type;`
```

Create `analyzers/refrecv/testdata/a/gen.go`:

```go
// Code generated by hand for the refrecv test. DO NOT EDIT.

package a

// Generated files are not reported.
type genMap map[string]int

func (g *genMap) Get(k string) int { return (*g)[k] }

// A method in a generated file is still a method of the type.
func (n *lateInit) init() { *n = lateInit{} }
```

Create `analyzers/refrecv/testdata/a/go.mod`:

```
module a

go 1.27
```

Create `analyzers/refrecv/testdata/a/ignored.go`:

```go
package a

// Slices: append needs the pointer.
type list []int

func (l *list) Add(v int) { *l = append(*l, v) }

func (l *list) Len() int { return len(*l) }

// Struct types, and value receivers on reference types.
type point struct{ x int }

func (p *point) Move(d int) { p.x += d }

type tags map[string]string

func (t tags) Get(k string) string { return t[k] }

// A method of the type assigns through its receiver: lazy initialization,
// in another method than the one listed first.
type names map[string]int

func (n *names) Count(k string) int { return (*n)[k] }

func (n *names) Seen(k string) bool {
	if *n == nil {
		*n = make(names)
	}
	_, ok := (*n)[k]
	return ok
}

// A decoder replacing the whole value, in a multi-assignment.
type headers map[string]string

func (h *headers) Header(k string) string { return (*h)[k] }

func (h *headers) UnmarshalText(b []byte) error {
	var n int
	*h, n = headers{"raw": string(b)}, len(b)
	_ = n
	return nil
}

// Parenthesized, and inside a function literal of the method.
type hook func()

func (h *hook) Run() { (*h)() }

func (h *hook) Set(f func()) { (*h) = f }

type sink chan string

func (s *sink) Send(v string) { *s <- v }

func (s *sink) Reopen() {
	func() { *s = make(sink) }()
}

// A generated method assigns through the receiver.
type lateInit map[string]bool

func (n *lateInit) Has(k string) bool { return (*n)[k] }
```

Create `analyzers/refrecv/testdata/a/reported.go`:

```go
package a

// A map type.
type Set map[string]bool

func (s *Set) Has(k string) bool { return (*s)[k] } // want `^Set is a map type; its methods don't need a pointer receiver, because the value already refers to shared data; use a value receiver \(Go code review comments: receiver type\)$`

// Once per type: only the first pointer method in source order, after any
// value method.
type counts map[string]int

func (c counts) Len() int { return len(c) }

func (c *counts) Add(k string) { (*c)[k]++ } // want `^counts is a map type;`

func (c *counts) Get(k string) int { return (*c)[k] }

// A channel type and a function type.
type queue chan int

func (q *queue) Push(v int) { *q <- v } // want `^queue is a chan type;`

type handler func()

func (h *handler) Call() { (*h)() } // want `^handler is a func type;`

// An unnamed receiver.
type flags map[string]string

func (*flags) Name() string { return "flags" } // want `^flags is a map type;`

// The underlying type through another named type, and a generic type.
type base map[string]int

type derived base

func (d *derived) Keys() int { return len(*d) } // want `^derived is a map type;`

type Cache[K comparable, V any] map[K]V

func (c *Cache[K, V]) Get(k K) V { return (*c)[k] } // want `^Cache is a map type;`

// Assigning through a *T that is not the receiver does not count: a
// parameter of another function, or a function literal's own parameter that
// shadows the receiver.
type index map[string]int

func (i *index) Lookup(k string) int { return (*i)[k] } // want `^index is a map type;`

func reset(i *index) { *i = nil }

func (i *index) shadowed() {
	func(i *index) { *i = nil }(nil)
}

// A method declared through an alias belongs to the aliased type.
type pairs map[string]string

type pairsAlias = pairs

func (p *pairsAlias) First() string { return (*p)[""] } // want `^pairs is a map type;`
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy go test -count=1 ./analyzers/refrecv
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/analyzers/refrecv [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/refrecv: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b/analyzers/refrecv
```

- [ ] **Step 3: Implement.** The analyzer and the `All()` line.

Create `analyzers/refrecv/doc.go`:

```go
// Package refrecv reports a pointer receiver on a map, channel or function
// type that no method reassigns: the value already refers to shared data, so
// a value receiver does the same (Go code review comments: receiver type;
// Phase 5 design §7.6).
package refrecv
```

Create `analyzers/refrecv/refrecv.go`:

```go
package refrecv

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
)

// Analyzer reports a pointer receiver on a map, channel or function type.
var Analyzer = &analysis.Analyzer{
	Name: "refrecv",
	Doc:  "reports a pointer receiver on a map, chan or func type that no method reassigns; use a value receiver (Go code review comments: receiver type)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-refrecv",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	// Methods in every file count, generated ones included: a generated
	// method that reassigns its receiver needs the pointer too.
	reassigned := map[*types.TypeName]bool{}
	for _, f := range pass.Files {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			if recv, t, _ := receiver(info, fn); t != nil && reassigns(info, fn.Body, recv) {
				reassigned[t] = true
			}
		}
	}
	reported := map[*types.TypeName]bool{}
	for _, f := range scope.Files(pass, true) {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			_, t, ptr := receiver(info, fn)
			kind := refKind(t)
			if !ptr || kind == "" || reassigned[t] || reported[t] {
				continue
			}
			reported[t] = true
			pass.Reportf(fn.Recv.List[0].Pos(), "%s is a %s type; its methods don't need a pointer receiver, because the value already refers to shared data; use a value receiver (Go code review comments: receiver type)", t.Name(), kind)
		}
	}
	return nil, nil
}

// receiver returns, for a method declaration fn, its receiver variable, the
// named type T the method belongs to, and whether the receiver is *T. Every
// result is zero for a function.
func receiver(info *types.Info, fn *ast.FuncDecl) (*types.Var, *types.TypeName, bool) {
	method, ok := info.Defs[fn.Name].(*types.Func)
	if !ok || fn.Recv == nil {
		return nil, nil, false
	}
	recv := method.Signature().Recv()
	t := recv.Type() // T or *T, where T may be an alias of the named type
	ptr, isPtr := t.(*types.Pointer)
	if isPtr {
		t = ptr.Elem()
	}
	t = types.Unalias(t)
	named, ok := t.(*types.Named)
	if !ok {
		return nil, nil, false
	}
	return recv, named.Obj(), isPtr // Obj is the origin's name for a generic T
}

// refKind returns "map", "chan" or "func" when t's underlying type is one,
// and "" otherwise, slices included: append needs the pointer.
func refKind(t *types.TypeName) string {
	if t == nil {
		return ""
	}
	switch t.Type().Underlying().(type) {
	case *types.Map:
		return "map"
	case *types.Chan:
		return "chan"
	case *types.Signature:
		return "func"
	}
	return ""
}

// reassigns reports whether body assigns through recv, as *recv = …, alone
// or in a multi-assignment, function literals included.
func reassigns(info *types.Info, body *ast.BlockStmt, recv *types.Var) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if as, ok := n.(*ast.AssignStmt); ok {
			for _, lhs := range as.Lhs {
				if star, ok := ast.Unparen(lhs).(*ast.StarExpr); ok && stmtident.IsVar(info, star.X, recv) {
					found = true
				}
			}
		}
		return !found
	})
	return found
}
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/persistflag"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/persistflag"
	"github.com/jacaudi/tricorder/analyzers/refrecv"
```

Replacement 2 of 2. Replace

```go
		persistflag.Analyzer,
```

with

```go
		persistflag.Analyzer,
		refrecv.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy go test -count=1 ./analyzers/refrecv
```

Expected:

```
ok  	github.com/jacaudi/tricorder/analyzers/refrecv
```

- [ ] **Step 5: Add the `current/` case, the golden line(s) and the RULES.md rows.** 

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-persistflag"></a>TR-persistflag | Persistent cobra flag other than `json`, `verbose`, `config` and `log-format` → define it with `cmd.Flags()` | go-standards §6, §7; D80; Phase 3 design §6.2 | tricorder `persistflag` | ENFORCED | P3 |
```

with

```markdown
| <a id="tr-persistflag"></a>TR-persistflag | Persistent cobra flag other than `json`, `verbose`, `config` and `log-format` → define it with `cmd.Flags()` | go-standards §6, §7; D80; Phase 3 design §6.2 | tricorder `persistflag` | ENFORCED | P3 |
| <a id="tr-refrecv"></a>TR-refrecv | Pointer receiver on a type whose underlying type is a map, channel or function, when no method of the type assigns through its receiver (`*r = …`), once per type at its first such method; slices skipped | CRC#receiver-type, GD#receiver-type; Phase 5 design §7.6 | tricorder `refrecv` | ENFORCED | P5 |
```

Replacement 2 of 2. Replace

```markdown
| UP-59 | Pointer receiver when the struct has a mutex or the method mutates it; no pointer receivers on map/func/chan types; don't mix pointer and value receivers | CRC#receiver-type, GD#receiver-type | govet `copylocks`; staticcheck `SA4005`; recvcheck — missing: pointer receiver on a map type (P5) | PARTIAL | P5 |
```

with

```markdown
| UP-59 | Pointer receiver when the struct has a mutex or the method mutates it; no pointer receivers on map/func/chan types; don't mix pointer and value receivers | CRC#receiver-type, GD#receiver-type | govet `copylocks`; staticcheck `SA4005`; recvcheck; tricorder `refrecv` (map, chan and func types) | ENFORCED | P5 |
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
gofatal: gofatal_test.go:11
golife: golife.go:4
httptimeout: net.go:9
inband: inband.go:9
integtag: x_integration_test.go:1
libloglevel: libloglevel.go:9
libpanic: libpanic.go:5
lockdefer: lockdefer.go:7
logandreturn: logandreturn.go:11
mainexit: cmd/mainexit/main.go:16
minmaxloop: minmaxloop.go:5
mustcall: mustcall.go:6
newval: gated.go:20
newval: gated.go:7
nocopy: nocopy.go:7
nogoinctor: ctor.go:8
oncefunc: oncefunc.go:12
optionstyle: optionstyle.go:9
persistflag: persistflag.go:7
refrecv: refrecv.go:6
reverseloop: reverseloop.go:5
secretfield: secretfield.go:6
sigchan: sigchan.go:6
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

Create `e2e/testdata/current/refrecv.go`:

```go
package fixture

// refrecvSet is a set; refrecv wants a value receiver on Has.
type refrecvSet map[string]bool

func (s *refrecvSet) Has(k string) bool { return (*s)[k] }
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -235,0 +236 @@ tricorder/optionstyle up083/up083.go:19
+tricorder/refrecv up059/up059.go:25
```

then `240 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy mkdir -p /tmp/go-tricorder-phase5b
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5b/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy bash /tmp/go-tricorder-phase5b/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b /tmp/go-tricorder-phase5b/churn-out refrecv
```

Expected: `stormglass … refrecv=0`, `fleet-cli … refrecv=0`, `diyddns … refrecv=0`. Design §4.3: 0/0/0.

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy git add RULES.md analyzers/refrecv/doc.go analyzers/refrecv/refrecv.go analyzers/refrecv/refrecv_test.go analyzers/refrecv/testdata e2e/testdata/current/expected.txt e2e/testdata/current/refrecv.go e2e/testdata/upstream/expected.txt tricorder.go
rtk proxy git commit -m "feat(refrecv): report pointer receivers on map, chan and func types" -m "Phase 5 design §7.6 (UP-59): a method with receiver *T, where T's underlying type is a map, channel or function and no method of T assigns through its receiver, is reported once per type at the first such method's receiver; slices are left alone." -m "RULES.md: TR-refrecv and UP-59 ENFORCED. The upstream golden gains refrecv up059/up059.go:25 (240 lines). Churn: stormglass 0, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(refrecv): report pointer receivers on map, chan and func types`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 7: `mutexfield` (design §7.7; UP-57)

**Files:**
- Create: `analyzers/mutexfield/doc.go`, `analyzers/mutexfield/mutexfield.go`, `analyzers/mutexfield/mutexfield_test.go`, `analyzers/mutexfield/testdata/a/a_test.go`, `analyzers/mutexfield/testdata/a/gen.go`, `analyzers/mutexfield/testdata/a/go.mod`, `analyzers/mutexfield/testdata/a/ignored.go`, `analyzers/mutexfield/testdata/a/reported.go`, `e2e/testdata/current/mutexfield.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `typeident.Is`, `scope.Files`.
- Produces: `mutexfield.Analyzer`.

- [ ] **Step 1: Write the failing tests.** 

Create `analyzers/mutexfield/mutexfield_test.go`:

```go
package mutexfield_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/mutexfield"
)

func TestMutexfield(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), mutexfield.Analyzer, "./...")
}
```

Create `analyzers/mutexfield/testdata/a/a_test.go`:

```go
package a

import "sync"

// Test files are checked.
type fake struct {
	mu *sync.Mutex // want `field mu is a \*sync.Mutex`
}
```

Create `analyzers/mutexfield/testdata/a/gen.go`:

```go
// Code generated for tests; proves generated files are skipped. DO NOT EDIT.

package a

import "sync"

type generated struct {
	mu *sync.Mutex
}
```

Create `analyzers/mutexfield/testdata/a/go.mod`:

```
module a

go 1.27
```

Create `analyzers/mutexfield/testdata/a/ignored.go`:

```go
package a

import (
	"sync"
	"sync/atomic"
)

// Value mutexes are what the rule asks for.
type values struct {
	mu  sync.Mutex
	rw  sync.RWMutex
	cnt int
}

// Embedded mutexes, value or pointer, are embeddedstructfieldcheck's and
// gocritic's.
type embedded struct {
	sync.Mutex
}

type embeddedPtr struct {
	*sync.RWMutex
}

// Other pointer types, other sync pointers, and containers of mutex
// pointers are not *sync.Mutex fields.
type others struct {
	wg    *sync.WaitGroup
	once  *sync.Once
	n     *atomic.Int64
	locks []*sync.Mutex
	byKey map[string]*sync.Mutex
	l     sync.Locker
}

// A defined type over sync.Mutex is not sync.Mutex.
type myMutex sync.Mutex

type defined struct {
	mu *myMutex
}

// A type parameter instantiated with *sync.Mutex is not a declared field type.
type generic[T any] struct {
	v T
}

var _ generic[*sync.Mutex]

// Parameters and variables of type *sync.Mutex are not fields.
func lockAll(mu *sync.Mutex) {
	var other *sync.Mutex = mu
	other.Lock()
	defer other.Unlock()
}
```

Create `analyzers/mutexfield/testdata/a/reported.go`:

```go
package a

import "sync"

// A named *sync.Mutex field.
type registry struct {
	mu    *sync.Mutex // want `^field mu is a \*sync.Mutex; use a value \(sync.Mutex\), whose zero value is ready, and pass the struct by pointer \(Uber: zero-value mutexes are valid\)$`
	names []string
}

// A *sync.RWMutex field, in an exported type.
type Cache struct {
	Lock *sync.RWMutex // want `^field Lock is a \*sync.RWMutex; use a value \(sync.RWMutex\), whose zero value is ready, and pass the struct by pointer \(Uber: zero-value mutexes are valid\)$`
	m    map[string]int
}

// Each name in a field list is reported.
type pair struct {
	a, b *sync.Mutex // want `field a is a \*sync.Mutex` `field b is a \*sync.Mutex`
}

// The field type is resolved through an alias.
type mutex = sync.Mutex

type aliased struct {
	mu *mutex // want `field mu is a \*sync.Mutex`
}

// Anonymous structs and local types are struct types too.
var global struct {
	mu *sync.Mutex // want `field mu is a \*sync.Mutex`
}

func local() {
	type state struct {
		mu *sync.RWMutex // want `field mu is a \*sync.RWMutex`
	}
	_ = state{}
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy go test -count=1 ./analyzers/mutexfield
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/analyzers/mutexfield [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/mutexfield: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b/analyzers/mutexfield
```

- [ ] **Step 3: Implement.** The analyzer and the `All()` line.

Create `analyzers/mutexfield/doc.go`:

```go
// Package mutexfield reports a named struct field of type *sync.Mutex or
// *sync.RWMutex, where a value mutex's zero value is ready to use (Uber:
// zero-value mutexes are valid; Phase 5 design §7.7).
package mutexfield
```

Create `analyzers/mutexfield/mutexfield.go`:

```go
package mutexfield

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports a named *sync.Mutex or *sync.RWMutex struct field.
var Analyzer = &analysis.Analyzer{
	Name: "mutexfield",
	Doc:  "reports a named struct field of type *sync.Mutex or *sync.RWMutex; use a value mutex (Uber: zero-value mutexes are valid)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-mutexfield",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			if st, ok := n.(*ast.StructType); ok {
				check(pass, st)
			}
			return true
		})
	}
	return nil, nil
}

// check reports each named field of st whose type is a pointer to
// sync.Mutex or sync.RWMutex. An embedded field has no names, so it is
// skipped.
func check(pass *analysis.Pass, st *ast.StructType) {
	for _, field := range st.Fields.List {
		name, ok := mutex(pass.TypesInfo.TypeOf(field.Type))
		if !ok {
			continue
		}
		for _, id := range field.Names {
			pass.Reportf(id.Pos(), "field %s is a *sync.%s; use a value (sync.%[2]s), whose zero value is ready, and pass the struct by pointer (Uber: zero-value mutexes are valid)", id.Name, name)
		}
	}
}

// mutex returns Mutex or RWMutex, and true, when t is *sync.Mutex or
// *sync.RWMutex, looking through aliases.
func mutex(t types.Type) (string, bool) {
	ptr, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return "", false
	}
	for _, name := range []string{"Mutex", "RWMutex"} {
		if typeident.Is(ptr.Elem(), "sync", name) {
			return name, true
		}
	}
	return "", false
}
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/mustcall"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/mustcall"
	"github.com/jacaudi/tricorder/analyzers/mutexfield"
```

Replacement 2 of 2. Replace

```go
		mustcall.Analyzer,
```

with

```go
		mustcall.Analyzer,
		mutexfield.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy go test -count=1 ./analyzers/mutexfield
```

Expected:

```
ok  	github.com/jacaudi/tricorder/analyzers/mutexfield
```

- [ ] **Step 5: Add the `current/` case, the golden line(s) and the RULES.md rows.** 

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-mustcall"></a>TR-mustcall | `Must*` call, or `regexp` compile of a constant pattern, inside a function body other than `init`, `main` in package `main` and `Must*` functions; four messages: a call on runtime input is told to return the error; on input fixed at build time (constants, `//go:embed` variables, `text/template` and `html/template` chains of them), a chain that reads files (`ParseFiles`, `ParseGlob`) is told to embed them or return the error, a compiled-in `text/template` or `html/template` `Must` to move to a package-level `var` that callers only read or `Execute`, and any other `Must*` to move to a package-level `var` unless it reads files or the environment or its function changes the result. Not checked in `_test.go` files, which are an allowed place | GD#must-functions; go-standards §4.5, §5.4; D155, D156, D173, D178; Phase 5 design §6.5; D186; Phase 5a.1 addendum §4.1 | tricorder `mustcall` | ENFORCED | P5 |
```

with

```markdown
| <a id="tr-mustcall"></a>TR-mustcall | `Must*` call, or `regexp` compile of a constant pattern, inside a function body other than `init`, `main` in package `main` and `Must*` functions; four messages: a call on runtime input is told to return the error; on input fixed at build time (constants, `//go:embed` variables, `text/template` and `html/template` chains of them), a chain that reads files (`ParseFiles`, `ParseGlob`) is told to embed them or return the error, a compiled-in `text/template` or `html/template` `Must` to move to a package-level `var` that callers only read or `Execute`, and any other `Must*` to move to a package-level `var` unless it reads files or the environment or its function changes the result. Not checked in `_test.go` files, which are an allowed place | GD#must-functions; go-standards §4.5, §5.4; D155, D156, D173, D178; Phase 5 design §6.5; D186; Phase 5a.1 addendum §4.1 | tricorder `mustcall` | ENFORCED | P5 |
| <a id="tr-mutexfield"></a>TR-mutexfield | Named (not embedded) struct field of type `*sync.Mutex` or `*sync.RWMutex` → a value `sync.Mutex` / `sync.RWMutex` | U#zero-value-mutexes-are-valid; Phase 5 design §7.7 | tricorder `mutexfield` | ENFORCED | P5 |
```

Replacement 2 of 2. Replace

```markdown
| UP-57 | Don't embed `sync.Mutex`/`RWMutex` (even in unexported types); no `*sync.Mutex` fields | U#zero-value-mutexes-are-valid, U#embedding-in-structs | gocritic `exposedSyncMutex`; embeddedstructfieldcheck (`forbid-mutex`) — missing: `*sync.Mutex` field (P5) | PARTIAL | P5 |
```

with

```markdown
| UP-57 | Don't embed `sync.Mutex`/`RWMutex` (even in unexported types); no `*sync.Mutex` fields | U#zero-value-mutexes-are-valid, U#embedding-in-structs | gocritic `exposedSyncMutex`; embeddedstructfieldcheck (`forbid-mutex`); tricorder `mutexfield` | ENFORCED | P5 |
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
gofatal: gofatal_test.go:11
golife: golife.go:4
httptimeout: net.go:9
inband: inband.go:9
integtag: x_integration_test.go:1
libloglevel: libloglevel.go:9
libpanic: libpanic.go:5
lockdefer: lockdefer.go:7
logandreturn: logandreturn.go:11
mainexit: cmd/mainexit/main.go:16
minmaxloop: minmaxloop.go:5
mustcall: mustcall.go:6
mutexfield: mutexfield.go:7
newval: gated.go:20
newval: gated.go:7
nocopy: nocopy.go:7
nogoinctor: ctor.go:8
oncefunc: oncefunc.go:12
optionstyle: optionstyle.go:9
persistflag: persistflag.go:7
refrecv: refrecv.go:6
reverseloop: reverseloop.go:5
secretfield: secretfield.go:6
sigchan: sigchan.go:6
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

Create `e2e/testdata/current/mutexfield.go`:

```go
package fixture

import "sync"

// mutexfieldRegistry shares its lock by pointer; mutexfield wants a value.
type mutexfieldRegistry struct {
	mu    *sync.Mutex
	names []string
}
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -232,0 +233 @@ tricorder/mustcall up019/up019.go:25
+tricorder/mutexfield up057/up057.go:19
```

then `241 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy mkdir -p /tmp/go-tricorder-phase5b
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5b/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy bash /tmp/go-tricorder-phase5b/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b /tmp/go-tricorder-phase5b/churn-out mutexfield
```

Expected: `stormglass … mutexfield=0`, `fleet-cli … mutexfield=0`, `diyddns … mutexfield=0`. Design §4.3: 0/0/0.

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy git add RULES.md analyzers/mutexfield/doc.go analyzers/mutexfield/mutexfield.go analyzers/mutexfield/mutexfield_test.go analyzers/mutexfield/testdata e2e/testdata/current/expected.txt e2e/testdata/current/mutexfield.go e2e/testdata/upstream/expected.txt tricorder.go
rtk proxy git commit -m "feat(mutexfield): report *sync.Mutex and *sync.RWMutex fields" -m "Phase 5 design §7.7 (UP-57): a named struct field of type *sync.Mutex or *sync.RWMutex is reported at the field name, advising a value mutex in a struct passed by pointer; embedded mutexes stay with embeddedstructfieldcheck and gocritic." -m "RULES.md: TR-mutexfield and UP-57 ENFORCED. The upstream golden gains mutexfield up057/up057.go:19 (241 lines). Churn: stormglass 0, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(mutexfield): report *sync.Mutex and *sync.RWMutex fields`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 8: `ctxtype` (design §7.8; UP-53)

**Files:**
- Create: `analyzers/ctxtype/ctxtype.go`, `analyzers/ctxtype/ctxtype_test.go`, `analyzers/ctxtype/doc.go`, `analyzers/ctxtype/testdata/a/a_test.go`, `analyzers/ctxtype/testdata/a/gen.go`, `analyzers/ctxtype/testdata/a/go.mod`, `analyzers/ctxtype/testdata/a/ignored.go`, `analyzers/ctxtype/testdata/a/other/other.go`, `analyzers/ctxtype/testdata/a/reported.go`, `e2e/testdata/current/ctxtype.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `typeutil.Dependencies`, `exprident.Print`, `scope.Files`.
- Produces: `ctxtype.Analyzer`.

- [ ] **Step 1: Write the failing tests.** 

Create `analyzers/ctxtype/ctxtype_test.go`:

```go
package ctxtype_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/ctxtype"
)

func TestCtxtype(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), ctxtype.Analyzer, "./...")
}
```

Create `analyzers/ctxtype/testdata/a/a_test.go`:

```go
package a

import "testing"

// Test files are checked.
func helper(t *testing.T, ctx Context) {} // want `parameter ctx has the custom context type Context;`
```

Create `analyzers/ctxtype/testdata/a/gen.go`:

```go
// Code generated for tests; proves generated files are skipped. DO NOT EDIT.

package a

import "context"

type generatedCtx interface {
	context.Context
}

func generated(c generatedCtx) {}
```

Create `analyzers/ctxtype/testdata/a/go.mod`:

```
module a

go 1.27
```

Create `analyzers/ctxtype/testdata/a/ignored.go`:

```go
package a

import (
	"context"

	"a/other"
)

// context.Context, directly or through an alias, is what the rule asks for.
type stdCtx = context.Context

func plain(ctx context.Context) {}

func aliasOfStd(ctx stdCtx) {}

// Receivers are not parameters: up053/up053.go:20's shape.
func (r RequestContext) User() string { return r.Name }

func (r *RequestContext) rename(n string) { r.Name = n }

// An interface with only some of context.Context's methods.
type doner interface {
	Done() <-chan struct{}
	Err() error
}

func waits(d doner) {}

// A struct that holds a context in a named field does not implement
// context.Context (containedctx reports the field).
type holder struct{ ctx context.Context }

func holds(h holder) {}

// A type parameter constrained by a custom context.
func typeParam[C Context](c C) {}

// Types declared in other packages, as framework-forced signatures are.
func foreign(c *other.Context) {}

func foreignIface(c other.Iface) {}

// Only one pointer is removed.
func twice(c **RequestContext) {}

// A variadic or slice parameter's type is not a named type.
func many(cs ...Context) {}

func slice(cs []Context) {}

// Results are not parameters.
func makeCtx() Context { return nil }

// Interface methods and function types are not functions, methods or
// function literals.
type serveIface interface {
	Serve(c Context)
}

type handlerFunc func(c Context)

// An alias of an interface literal is not a named interface type.
type aliasIface = interface {
	context.Context
	X()
}

func aliased(c aliasIface) {}
```

Create `analyzers/ctxtype/testdata/a/other/other.go`:

```go
// Package other declares custom context types used from package a.
package other

import "context"

// Context is a struct custom context, used as a parameter from package a.
type Context struct {
	context.Context
}

// Iface is reported here, in the package that declares it.
type Iface interface { // want `interface Iface includes context.Context;`
	context.Context
}
```

Create `analyzers/ctxtype/testdata/a/reported.go`:

```go
package a

import (
	"context"
	"time"
)

// An interface that embeds context.Context.
type Context interface { // want `^interface Context includes context.Context; pass a context.Context and carry the extra values as explicit parameters \(Google style: custom contexts\)$`
	context.Context
	User() string
}

// An interface whose method set spells out context.Context's methods.
type spelled interface { // want `interface spelled includes context.Context;`
	Deadline() (time.Time, bool)
	Done() <-chan struct{}
	Err() error
	Value(key any) any
	Trace() string
}

// An interface that includes context.Context through another one.
type nested interface { // want `interface nested includes context.Context;`
	Context
}

// A generic interface.
type valued[T any] interface { // want `interface valued includes context.Context;`
	context.Context
	Get() T
}

// A defined type over context.Context is not context.Context.
type defined context.Context // want `interface defined includes context.Context;`

// RequestContext is a struct type that implements context.Context by
// embedding; containedctx reports its declaration, ctxtype its uses.
type RequestContext struct {
	context.Context
	Name string
}

// ptrCtx implements context.Context on its pointer.
type ptrCtx struct{ parent context.Context }

func (p *ptrCtx) Deadline() (time.Time, bool) { return p.parent.Deadline() }
func (p *ptrCtx) Done() <-chan struct{}       { return p.parent.Done() }
func (p *ptrCtx) Err() error                  { return p.parent.Err() }
func (p *ptrCtx) Value(key any) any           { return p.parent.Value(key) }

// genCtx is a generic struct context.
type genCtx[T any] struct {
	context.Context
	v T
}

// ctxAlias names a custom context type through an alias.
type ctxAlias = RequestContext

func Handle(ctx Context) error { // want `^parameter ctx has the custom context type Context; take ctx context.Context instead \(Google style: custom contexts\)$`
	return ctx.Err()
}

func byValue(rc RequestContext) {} // want `parameter rc has the custom context type RequestContext;`

func byPointer(rc *RequestContext) {} // want `parameter rc has the custom context type \*RequestContext;`

func pointerMethods(c *ptrCtx) {} // want `parameter c has the custom context type \*ptrCtx;`

// The type or its pointer implements context.Context.
func valueOfPointerImpl(c ptrCtx) {} // want `parameter c has the custom context type ptrCtx;`

func instantiated(c *genCtx[int]) {} // want `parameter c has the custom context type \*genCtx\[int\];`

func throughAlias(c ctxAlias) {} // want `parameter c has the custom context type ctxAlias;`

func definedParam(c defined) {} // want `parameter c has the custom context type defined;`

// Each name of a parameter list is reported, after other parameters.
func both(n int, a, b Context) {} // want `parameter a has` `parameter b has`

// An unnamed or blank parameter has no name to print.
func unnamed(Context) {} // want `parameter _ has the custom context type Context;`

func blank(_ Context) {} // want `parameter _ has the custom context type Context;`

type server struct{}

// A method's parameters are checked; its receiver is not.
func (s *server) serve(ctx Context) {} // want `parameter ctx has the custom context type Context;`

// Function literals, at package level and inside functions.
var handler = func(ctx Context) {} // want `parameter ctx has the custom context type Context;`

func local() {
	type localCtx interface { // want `interface localCtx includes context.Context;`
		context.Context
	}
	_ = func(c localCtx) {} // want `parameter c has the custom context type localCtx;`
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy go test -count=1 ./analyzers/ctxtype
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/analyzers/ctxtype [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/ctxtype: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b/analyzers/ctxtype
```

- [ ] **Step 3: Implement.** The analyzer and the `All()` line.

Create `analyzers/ctxtype/ctxtype.go`:

```go
package ctxtype

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports custom context interfaces and parameters.
var Analyzer = &analysis.Analyzer{
	Name: "ctxtype",
	Doc:  "reports an interface that includes context.Context, and a parameter of a custom context type; take a context.Context (Google style: custom contexts)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-ctxtype",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	c, ok := newChecker(pass)
	if !ok {
		return nil, nil
	}
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.TypeSpec:
				c.checkInterface(n)
			case *ast.FuncDecl:
				c.checkParams(n.Type) // n.Recv is not in n.Type
			case *ast.FuncLit:
				c.checkParams(n.Type)
			}
			return true
		})
	}
	return nil, nil
}

type checker struct {
	pass  *analysis.Pass
	ctx   *types.TypeName  // context.Context
	iface *types.Interface // its method set
}

// newChecker returns a checker for pass, and false when neither the package
// nor anything it imports, directly or not, is package context: then no
// type in it can include context.Context.
func newChecker(pass *analysis.Pass) (*checker, bool) {
	for _, p := range typeutil.Dependencies(pass.Pkg) {
		if p.Path() != "context" {
			continue
		}
		ctx, ok := p.Scope().Lookup("Context").(*types.TypeName)
		if !ok {
			return nil, false
		}
		iface, ok := ctx.Type().Underlying().(*types.Interface)
		return &checker{pass: pass, ctx: ctx, iface: iface}, ok
	}
	return nil, false
}

// checkInterface reports ts when it declares a named interface type, other
// than context.Context, whose method set includes all of context.Context's
// methods, by embedding it or not. An alias declares no named type.
func (c *checker) checkInterface(ts *ast.TypeSpec) {
	if ts.Assign.IsValid() {
		return
	}
	tn, ok := c.pass.TypesInfo.Defs[ts.Name].(*types.TypeName)
	if !ok || tn == c.ctx {
		return
	}
	// The underlying interface, so a generic interface needs no instance.
	if iface, ok := tn.Type().Underlying().(*types.Interface); ok && types.Implements(iface, c.iface) {
		c.pass.Reportf(ts.Name.Pos(), "interface %s includes context.Context; pass a context.Context and carry the extra values as explicit parameters (Google style: custom contexts)", ts.Name.Name)
	}
}

// checkParams reports each parameter of ft whose type is a custom context
// type. An unnamed parameter is reported at its type, and printed as _.
func (c *checker) checkParams(ft *ast.FuncType) {
	for _, field := range ft.Params.List {
		if !c.custom(c.pass.TypesInfo.TypeOf(field.Type)) {
			continue
		}
		const format = "parameter %s has the custom context type %s; take ctx context.Context instead (Google style: custom contexts)"
		typ := exprident.Print(field.Type)
		if len(field.Names) == 0 {
			c.pass.Reportf(field.Type.Pos(), format, "_", typ)
		}
		for _, id := range field.Names {
			c.pass.Reportf(id.Pos(), format, id.Name, typ)
		}
	}
}

// custom reports whether t, after removing one pointer and looking through
// aliases, is a named type declared in the package, other than
// context.Context, whose value or pointer implements context.Context. A type
// parameter is not a named type, and a variadic parameter's type is a slice.
func (c *checker) custom(t types.Type) bool {
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		t = ptr.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj() == c.ctx || named.Obj().Pkg() != c.pass.Pkg {
		return false
	}
	return types.Implements(named, c.iface) || types.Implements(types.NewPointer(named), c.iface)
}
```

Create `analyzers/ctxtype/doc.go`:

```go
// Package ctxtype reports a custom context type: an interface declared in
// the package that includes context.Context, and a parameter whose type is a
// type declared in the package that implements it (Google style: custom
// contexts; Phase 5 design §7.8).
package ctxtype
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/ctxname"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/ctxname"
	"github.com/jacaudi/tricorder/analyzers/ctxtype"
```

Replacement 2 of 2. Replace

```go
		ctxname.Analyzer,
```

with

```go
		ctxname.Analyzer,
		ctxtype.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy go test -count=1 ./analyzers/ctxtype
```

Expected:

```
ok  	github.com/jacaudi/tricorder/analyzers/ctxtype
```

- [ ] **Step 5: Add the `current/` case, the golden lines and the RULES.md rows.** 

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-ctxname"></a>TR-ctxname | `context.Context` parameter not named `ctx` | go-standards §13; design §6.2 | tricorder `ctxname` | ENFORCED | P1 |
```

with

```markdown
| <a id="tr-ctxname"></a>TR-ctxname | `context.Context` parameter not named `ctx` | go-standards §13; design §6.2 | tricorder `ctxname` | ENFORCED | P1 |
| <a id="tr-ctxtype"></a>TR-ctxtype | Named interface declared in the package, other than `context.Context`, that embeds `context.Context` or whose method set includes all of its methods; a parameter of a function, method or function literal (not a receiver) whose type, after one pointer, is a named type declared in the package whose value or pointer implements `context.Context` → take `ctx context.Context` | CRC#contexts, GD#custom-contexts; Phase 5 design §7.8 | tricorder `ctxtype` | ENFORCED | P5 |
```

Replacement 2 of 2. Replace

```markdown
| UP-53 | No custom context types, and no interfaces other than `context.Context` in signatures | CRC#contexts, GD#custom-contexts | containedctx — missing: custom context interface; custom context type in a signature (P5) | PARTIAL | P5 |
```

with

```markdown
| UP-53 | No custom context types, and no interfaces other than `context.Context` in signatures | CRC#contexts, GD#custom-contexts | containedctx; tricorder `ctxtype` | ENFORCED | P5 |
```

Create `e2e/testdata/current/ctxtype.go`:

```go
package fixture

import "context"

// ctxtypeRequest carries a user beside its context.
type ctxtypeRequest struct {
	context.Context
	User string
}

// ctxtypeServe takes a custom context; ctxtype wants a context.Context.
func ctxtypeServe(r *ctxtypeRequest) error { return r.Err() }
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
ctxtype: ctxtype.go:12
deletefunc: deletefunc.go:5
enumstringer: enum.go:4
enumtext: enum.go:4
enumtext: enumtext.go:4
errstrcmp: errstrcmp.go:5
errstring: errstring.go:7
errunwrap: errunwrap.go:4
fatalloop: fatalloop_test.go:8
flagname: flagname.go:7
gofatal: gofatal_test.go:11
golife: golife.go:4
httptimeout: net.go:9
inband: inband.go:9
integtag: x_integration_test.go:1
libloglevel: libloglevel.go:9
libpanic: libpanic.go:5
lockdefer: lockdefer.go:7
logandreturn: logandreturn.go:11
mainexit: cmd/mainexit/main.go:16
minmaxloop: minmaxloop.go:5
mustcall: mustcall.go:6
mutexfield: mutexfield.go:7
newval: gated.go:20
newval: gated.go:7
nocopy: nocopy.go:7
nogoinctor: ctor.go:8
oncefunc: oncefunc.go:12
optionstyle: optionstyle.go:9
persistflag: persistflag.go:7
refrecv: refrecv.go:6
reverseloop: reverseloop.go:5
secretfield: secretfield.go:6
sigchan: sigchan.go:6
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
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -214,0 +215,2 @@ tricorder/cobractx up054/cmd/up054.go:15
+tricorder/ctxtype up053/up053.go:23
+tricorder/ctxtype up053/up053.go:7
```

then `243 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy mkdir -p /tmp/go-tricorder-phase5b
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5b/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy bash /tmp/go-tricorder-phase5b/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b /tmp/go-tricorder-phase5b/churn-out ctxtype
```

Expected: `stormglass … ctxtype=0`, `fleet-cli … ctxtype=0`, `diyddns … ctxtype=0`. Design §4.3: 0/0/0.

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy git add RULES.md analyzers/ctxtype/ctxtype.go analyzers/ctxtype/ctxtype_test.go analyzers/ctxtype/doc.go analyzers/ctxtype/testdata e2e/testdata/current/ctxtype.go e2e/testdata/current/expected.txt e2e/testdata/upstream/expected.txt tricorder.go
rtk proxy git commit -m "feat(ctxtype): report custom context interfaces and parameters" -m "Phase 5 design §7.8 (UP-53): a named interface declared in the package that includes context.Context's methods, and a parameter (receivers excluded) whose type, after one pointer, is a named type declared here that implements context.Context, are reported; types from other packages are left alone." -m "RULES.md: TR-ctxtype and UP-53 ENFORCED. The upstream golden gains ctxtype up053/up053.go:7 and :23 (243 lines). Churn: stormglass 0, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(ctxtype): report custom context interfaces and parameters`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 9: `ctxerr` (design §7.9, D181; UP-55), with `internal/ifaceident`

**Files:**
- Create: `analyzers/ctxerr/ctxerr.go`, `analyzers/ctxerr/ctxerr_test.go`, `analyzers/ctxerr/doc.go`, `analyzers/ctxerr/testdata/a/a.go`, `analyzers/ctxerr/testdata/a/a_test.go`, `analyzers/ctxerr/testdata/a/ext/ext.go`, `analyzers/ctxerr/testdata/a/foreign.go`, `analyzers/ctxerr/testdata/a/gen.go`, `analyzers/ctxerr/testdata/a/go.mod`, `e2e/testdata/current/ctxerr.go`, `internal/ifaceident/doc.go`, `internal/ifaceident/ifaceident.go`, `internal/ifaceident/ifaceident_test.go`, `internal/ifaceident/testdata/a/a.go`, `internal/ifaceident/testdata/a/dep/dep.go`, `internal/ifaceident/testdata/a/far/far.go`, `internal/ifaceident/testdata/a/go.mod`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `e2e/testdata/upstream/up050/up050.go`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `testident.CanStop`, `typeident.Is`/`IsError`, `objident.PkgFunc`, `exprident.Print`, `scope.Files`.
- Produces: `ifaceident.Foreign(pkg *types.Package, fn *types.Func) bool`; `ctxerr.Analyzer`.

- [ ] **Step 1: Write the failing tests.** 

Create `analyzers/ctxerr/ctxerr_test.go`:

```go
package ctxerr_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/ctxerr"
)

func TestCtxerr(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), ctxerr.Analyzer, "./...")
}
```

Create `analyzers/ctxerr/testdata/a/a.go`:

```go
package a

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

func fetch(ctx context.Context, id string) error { return ctx.Err() }

type store struct{}

func (s *store) Save(ctx context.Context) error { return nil }

// Cancellation.

func Count(ctx context.Context, items []string) int { // want `^Count reads ctx\.Err\(\) but returns no error, so the caller can't tell a cancelled run from a finished one; return the error \(Google style: returning errors\)$`
	n := 0
	for range items {
		if ctx.Err() != nil {
			break
		}
		n++
	}
	return n
}

func cause(ctx context.Context) bool { // want `^cause reads ctx\.Err\(\) but returns no error`
	return context.Cause(ctx) == nil
}

// valueCtx embeds context.Context, so its Err is context.Context's.
type valueCtx interface {
	context.Context
	User() string
}

func embedded(ctx context.Context, v valueCtx) bool { // want `^embedded reads ctx\.Err\(\) but returns no error`
	return v.Err() == nil
}

// The cancellation message wins over an earlier failing call.
func both(ctx context.Context) { // want `^both reads ctx\.Err\(\) but returns no error`
	_ = fetch(ctx, "a")
	_ = ctx.Err()
}

// Swallows.

func Refresh(ctx context.Context) { // want `^Refresh takes a context and calls fetch, which can fail, but returns no error; return the error \(Google style: returning errors\)$`
	_ = fetch(ctx, "a")
}

// The error becomes a bool, as fleet-cli internal/bmc/client.go:246 does.
func Ping(ctx context.Context, c *http.Client) bool { // want `^Ping takes a context and calls http\.NewRequestWithContext, which can fail, but returns no error`
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://example.com", nil)
	if err != nil {
		return false
	}
	resp, err := c.Do(req)
	if err != nil {
		return false
	}
	return resp.Body.Close() == nil
}

func (s *store) Flush(ctx context.Context) { // want `^Flush takes a context and calls s\.Save, which can fail, but returns no error`
	if err := s.Save(ctx); err != nil {
		slog.ErrorContext(ctx, "flush", "err", err)
	}
}

func each(ctx context.Context, fn func(context.Context) error) { // want `^each takes a context and calls fn, which can fail, but returns no error`
	_ = fn(ctx)
}

// The first failing call is named.
func twice(ctx context.Context, s *store) { // want `^twice takes a context and calls s\.Save, which can fail, but returns no error`
	_ = s.Save(ctx)
	_ = fetch(ctx, "a")
}

// A call started with go has nowhere to return its error (D181), so it is
// not reported; returning it would mean waiting for the goroutine.
func start(ctx context.Context) {
	go fetch(ctx, "a")
}

// A call in a go statement's arguments runs here, so it counts.
func startArg(ctx context.Context) { // want `^startArg takes a context and calls fetch, which can fail, but returns no error`
	go use(fetch(ctx, "a"))
}

func use(error) {}

// A deferred call's error is dropped too.
func deferred(ctx context.Context) { // want `^deferred takes a context and calls fetch, which can fail, but returns no error`
	defer fetch(ctx, "a")
}

// Not reported: an error result.

func Load(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return fetch(ctx, "a")
}

func named(ctx context.Context) (n int, err error) {
	return 0, fetch(ctx, "a")
}

// Not reported: no context parameter.

func background() {
	_ = fetch(context.Background(), "a")
}

// Not reported: the context used as a value bag.

type userKey struct{}

func UserFrom(ctx context.Context) string {
	s, _ := ctx.Value(userKey{}).(string)
	return s
}

// Not reported: the context passed to a logger.

func logStart(ctx context.Context, logger *slog.Logger) {
	logger.InfoContext(ctx, "start")
	logger.Log(ctx, slog.LevelWarn, "start")
}

// Not reported: Done alone, the worker shape golife asks for.

func worker(ctx context.Context, jobs <-chan int) {
	for {
		select {
		case <-ctx.Done():
			return
		case j := <-jobs:
			_ = j
		}
	}
}

// Not reported: ctx-taking calls that cannot fail, and an Err that is not
// context.Context's.

type job struct{}

func (job) Err() error { return nil }

func derive(ctx context.Context, j job) bool {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	_ = ctx
	return j.Err() == nil
}

// pair returns an error, but not last.
func pair(ctx context.Context) (error, int) { return nil, 0 }

func notLast(ctx context.Context) int {
	_, n := pair(ctx)
	return n
}

// Not reported: a conversion to a function type is not a call.

type step func(context.Context) error

func fetchAll(ctx context.Context) error { return fetch(ctx, "all") }

func steps(ctx context.Context) []step {
	return []step{step(fetchAll)}
}

// Not reported: the failing call and the Err read are in a function literal.

func spawn(ctx context.Context) {
	go func() {
		_ = fetch(ctx, "a")
		_ = ctx.Err()
	}()
}
```

Create `analyzers/ctxerr/testdata/a/a_test.go`:

```go
package a

import (
	"context"
	"testing"
)

// Test helpers fail through t.

func helper(t *testing.T, ctx context.Context) {
	t.Helper()
	if err := fetch(ctx, "a"); err != nil {
		t.Fatal(err)
	}
}

func tbHelper(tb testing.TB, ctx context.Context) bool {
	tb.Helper()
	return ctx.Err() == nil
}

// _test.go files are checked.
func waitFor(ctx context.Context) bool { // want `^waitFor reads ctx\.Err\(\) but returns no error`
	return ctx.Err() == nil
}

func TestHelper(t *testing.T) {
	helper(t, t.Context())
	_ = tbHelper(t, t.Context())
	_ = waitFor(t.Context())
}
```

Create `analyzers/ctxerr/testdata/a/ext/ext.go`:

```go
// Package ext declares an interface whose method takes a context and returns
// no error, so an implementation in package a cannot return one.
package ext

import "context"

// Runner runs best-effort work.
type Runner interface {
	Run(ctx context.Context)
}
```

Create `analyzers/ctxerr/testdata/a/foreign.go`:

```go
package a

import (
	"context"
	"log/slog"

	"a/ext"
)

var _ ext.Runner = runner{}

// runner's Run has the signature ext.Runner fixes, so it cannot return the
// error.
type runner struct{}

func (runner) Run(ctx context.Context) {
	_ = fetch(ctx, "a")
}

// Stop is not part of ext.Runner.
func (runner) Stop(ctx context.Context) { // want `^Stop takes a context and calls fetch, which can fail, but returns no error`
	_ = fetch(ctx, "a")
}

// handler's Enabled has the signature slog.Handler fixes.
type handler struct{ slog.Handler }

func (h handler) Enabled(ctx context.Context, l slog.Level) bool {
	return ctx.Err() == nil && h.Handler.Enabled(ctx, l)
}
```

Create `analyzers/ctxerr/testdata/a/gen.go`:

```go
// Code generated by hand for this test. DO NOT EDIT.

package a

import "context"

func generated(ctx context.Context) bool { return ctx.Err() == nil }
```

Create `analyzers/ctxerr/testdata/a/go.mod`:

```
module a

go 1.27
```

Create `internal/ifaceident/ifaceident_test.go`:

```go
package ifaceident

import (
	"go/ast"
	"go/types"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportForeign reports, at every function declaration in the testdata,
// whether Foreign holds for it.
var reportForeign = &analysis.Analyzer{
	Name: "reportforeign",
	Doc:  "reports what ifaceident.Foreign finds",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			for _, decl := range f.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok {
					continue
				}
				obj, ok := pass.TypesInfo.Defs[fn.Name].(*types.Func)
				if !ok {
					continue
				}
				verdict := "not foreign"
				if Foreign(pass.Pkg, obj) {
					verdict = "foreign"
				}
				pass.Reportf(fn.Name.Pos(), "%s", verdict)
			}
		}
		return nil, nil
	},
}

func TestForeign(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportForeign, "./...")
}
```

Create `internal/ifaceident/testdata/a/a.go`:

```go
package a

import "a/dep"

var _ dep.Exported = T{}

type T struct{}

func (T) Match(n int) error { return nil } // want `^foreign$`

func (T) Inner(s string) {} // want `^foreign$`

func (T) Deep() {} // want `^foreign$`

func (T) Hidden() {} // want `^not foreign$`

func (T) Lonely() {} // want `^not foreign$`

func (T) Plain() {} // want `^not foreign$`

func (*T) Other() {} // want `^not foreign$`

type U struct{}

func (U) Match(n int64) error { return nil } // want `^not foreign$`

func (U) Inner(s string) error { return nil } // want `^not foreign$`

func Match(n int) error { return nil } // want `^not foreign$`
```

Create `internal/ifaceident/testdata/a/dep/dep.go`:

```go
// Package dep declares the interfaces package a imports directly.
package dep

import "a/far"

// Exported has the method a's T and U match by name.
type Exported interface {
	Match(n int) error
}

// unexported is not visible outside dep.
type unexported interface{ Hidden() }

// inner is unexported, but Outer embeds it.
type inner interface{ Inner(s string) }

// Outer embeds an unexported interface and one from a package a does not
// import.
type Outer interface {
	inner
	far.Deep
}

// Concrete is an exported type that is not an interface.
type Concrete struct{}

// Plain is a method of a concrete type; far declares no Plain.
func (Concrete) Plain() {} // want `^not foreign$`
```

Create `internal/ifaceident/testdata/a/far/far.go`:

```go
// Package far declares interfaces that package a does not import directly.
package far

// Lonely is exported, but package a does not import far.
type Lonely interface{ Lonely() }

// Deep is embedded in dep.Outer, which package a does import.
type Deep interface{ Deep() }
```

Create `internal/ifaceident/testdata/a/go.mod`:

```
module a

go 1.27
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy go test -count=1 ./internal/ifaceident ./analyzers/ctxerr
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/internal/ifaceident [build failed]
FAIL	github.com/jacaudi/tricorder/analyzers/ctxerr [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/ctxerr: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b/analyzers/ctxerr
# github.com/jacaudi/tricorder/internal/ifaceident [github.com/jacaudi/tricorder/internal/ifaceident.test]
internal/ifaceident/ifaceident_test.go:30:8: undefined: Foreign
```

- [ ] **Step 3: Implement.** `ifaceident.Foreign`, the analyzer and the `All()` line.

Create `analyzers/ctxerr/ctxerr.go`:

```go
package ctxerr

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/ifaceident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports a context-taking function with no error result that reads
// the context's Err or calls a context-taking function that can fail.
var Analyzer = &analysis.Analyzer{
	Name: "ctxerr",
	Doc:  "reports a function that takes a context.Context and returns no error but reads ctx.Err() or calls a context-taking function that can fail; return the error (Google style: returning errors)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-ctxerr",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || !inScope(pass, fn) {
				continue
			}
			check(pass, fn)
		}
	}
	return nil, nil
}

// inScope reports whether fn takes a context.Context and returns no error,
// and is neither a method whose signature an imported interface fixes nor a
// test helper, which fails through its parameter that can stop the test
// (design D181).
func inScope(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	obj, ok := pass.TypesInfo.Defs[fn.Name].(*types.Func)
	if !ok {
		return false
	}
	sig := obj.Signature()
	return anyVar(sig.Params(), isContext) &&
		!anyVar(sig.Params(), testident.CanStop) &&
		!anyVar(sig.Results(), typeident.IsError) &&
		!ifaceident.Foreign(pass.Pkg, obj)
}

// check reports fn when its body, outside function literals, reads a
// context's Err or calls a context-taking function that can fail. Reading
// Err takes precedence; otherwise the first such call is named. The call a go
// statement starts is not one: its error has nowhere to go (D181), and
// returning it would mean waiting for the goroutine.
func check(pass *analysis.Pass, fn *ast.FuncDecl) {
	info := pass.TypesInfo
	cancelled := false
	var failing ast.Expr      // the callee of the first call that can fail
	var started *ast.CallExpr // the call of the go statement just entered
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false // its body runs on its own terms, not as fn's
		case *ast.GoStmt:
			started = n.Call
		case *ast.CallExpr:
			if readsErr(info, n) {
				cancelled = true
			} else if failing == nil && n != started && fails(info, n) {
				failing = n.Fun
			}
		}
		return !cancelled
	})
	switch {
	case cancelled:
		pass.Reportf(fn.Name.Pos(), "%s reads ctx.Err() but returns no error, so the caller can't tell a cancelled run from a finished one; return the error (Google style: returning errors)", fn.Name.Name)
	case failing != nil:
		pass.Reportf(fn.Name.Pos(), "%s takes a context and calls %s, which can fail, but returns no error; return the error (Google style: returning errors)", fn.Name.Name, exprident.Print(failing))
	}
}

// readsErr reports whether call is context.Cause or the Err method of
// context.Context, reached through any value whose method set has it (an
// interface or struct that embeds context.Context).
func readsErr(info *types.Info, call *ast.CallExpr) bool {
	if objident.PkgFunc(info, call, "context") == "Cause" {
		return true
	}
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	return ok && fn.FullName() == "(context.Context).Err"
}

// fails reports whether call calls a function, method or function value that
// takes a context.Context and returns an error as its last result.
func fails(info *types.Info, call *ast.CallExpr) bool {
	tv := info.Types[call.Fun]
	if tv.IsType() {
		return false // a conversion
	}
	sig, ok := tv.Type.Underlying().(*types.Signature)
	if !ok {
		return false
	}
	res := sig.Results()
	return res.Len() > 0 && typeident.IsError(res.At(res.Len()-1).Type()) && anyVar(sig.Params(), isContext)
}

// anyVar reports whether pred holds for the type of a variable in t.
func anyVar(t *types.Tuple, pred func(types.Type) bool) bool {
	for v := range t.Variables() {
		if pred(v.Type()) {
			return true
		}
	}
	return false
}

func isContext(t types.Type) bool { return typeident.Is(t, "context", "Context") }
```

Create `analyzers/ctxerr/doc.go`:

```go
// Package ctxerr reports a function that takes a context.Context and returns
// no error but reads the context's Err, or calls a context-taking function
// that can fail, so the caller cannot see the cancellation or the failure
// (Google style: returning errors; Phase 5 design §7.9).
//
// It skips methods whose signature an imported interface fixes, such as a
// slog.Handler's Enabled, and test helpers that take a value that can stop
// the test.
package ctxerr
```

Create `internal/ifaceident/doc.go`:

```go
// Package ifaceident decides whether a method satisfies an interface declared
// elsewhere.
package ifaceident
```

Create `internal/ifaceident/ifaceident.go`:

```go
package ifaceident

import "go/types"

// Foreign reports whether fn is a method whose name and signature, receiver
// excluded, match a method of an exported package-level interface type
// declared in a package pkg imports directly, so fn's signature is fixed by
// that interface rather than by fn's own package. The interface's method set
// counts, so a method of an interface it embeds matches too, wherever that
// interface is declared.
func Foreign(pkg *types.Package, fn *types.Func) bool {
	if fn.Signature().Recv() == nil {
		return false
	}
	for _, imp := range pkg.Imports() {
		sc := imp.Scope()
		for _, name := range sc.Names() {
			obj, ok := sc.Lookup(name).(*types.TypeName)
			if !ok || !obj.Exported() {
				continue
			}
			iface, ok := obj.Type().Underlying().(*types.Interface)
			if !ok {
				continue
			}
			for m := range iface.Methods() {
				// Identical ignores receivers.
				if m.Name() == fn.Name() && types.Identical(m.Type(), fn.Type()) {
					return true
				}
			}
		}
	}
	return false
}
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/cobravar"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/cobravar"
	"github.com/jacaudi/tricorder/analyzers/ctxerr"
```

Replacement 2 of 2. Replace

```go
		cobravar.Analyzer,
```

with

```go
		cobravar.Analyzer,
		ctxerr.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy go test -count=1 ./internal/ifaceident ./analyzers/ctxerr
```

Expected:

```
ok  	github.com/jacaudi/tricorder/internal/ifaceident
ok  	github.com/jacaudi/tricorder/analyzers/ctxerr
```

- [ ] **Step 5: Add the `current/` case, the incidental suppression, the golden line and the RULES.md rows.** 

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-cobravar"></a>TR-cobravar | Package-level `cobra.Command` / `*cobra.Command` var → build it in a `newXxxCmd()` constructor | go-standards §6; Phase 3 design §5.1 | tricorder `cobravar` | ENFORCED | P3 |
```

with

```markdown
| <a id="tr-cobravar"></a>TR-cobravar | Package-level `cobra.Command` / `*cobra.Command` var → build it in a `newXxxCmd()` constructor | go-standards §6; Phase 3 design §5.1 | tricorder `cobravar` | ENFORCED | P3 |
| <a id="tr-ctxerr"></a>TR-ctxerr | Function declaration with a `context.Context` parameter and no `error` result whose body, outside function literals, reads `ctx.Err()` or `context.Cause` (cancellation message), or calls a function, method or function value that takes a `context.Context` and returns `error` last (swallows message, naming the callee); skips methods whose name and signature match a method of an exported interface in a directly imported package (a `slog.Handler`'s `Enabled`) and functions with a parameter that can stop a test (`*testing.T`, `testing.TB`); `ctx.Done()` alone, `ctx.Value` and logger calls are not reported; the call a `go` statement starts is not counted (calls in its arguments are); `_test.go` files included | GD#returning-errors; D153, D181; Phase 5 design §7.9 | tricorder `ctxerr` | ENFORCED | P5 |
```

Replacement 2 of 2. Replace

```markdown
| UP-55 | A func taking ctx should usually return `error` | GD#returning-errors | — (ctx param without an `error` result) | GAP | P5 |
```

with

```markdown
| UP-55 | A func taking ctx should usually return `error` | GD#returning-errors | tricorder `ctxerr` (a ctx-taking func that observes cancellation or calls a failing ctx-taking func; "usually" is judgement, not static) | ENFORCED | P5 |
```

Create `e2e/testdata/current/ctxerr.go`:

```go
package fixture

import "context"

// ctxerrCount stops counting when ctx is cancelled but returns no error;
// ctxerr wants the error returned.
func ctxerrCount(ctx context.Context, items []string) int {
	n := 0
	for range items {
		if ctx.Err() != nil {
			break
		}
		n++
	}
	return n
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
ctxerr: ctxerr.go:7
ctxname: ctx.go:5
ctxname: ctx.go:9
ctxtype: ctxtype.go:12
deletefunc: deletefunc.go:5
enumstringer: enum.go:4
enumtext: enum.go:4
enumtext: enumtext.go:4
errstrcmp: errstrcmp.go:5
errstring: errstring.go:7
errunwrap: errunwrap.go:4
fatalloop: fatalloop_test.go:8
flagname: flagname.go:7
gofatal: gofatal_test.go:11
golife: golife.go:4
httptimeout: net.go:9
inband: inband.go:9
integtag: x_integration_test.go:1
libloglevel: libloglevel.go:9
libpanic: libpanic.go:5
lockdefer: lockdefer.go:7
logandreturn: logandreturn.go:11
mainexit: cmd/mainexit/main.go:16
minmaxloop: minmaxloop.go:5
mustcall: mustcall.go:6
mutexfield: mutexfield.go:7
newval: gated.go:20
newval: gated.go:7
nocopy: nocopy.go:7
nogoinctor: ctor.go:8
oncefunc: oncefunc.go:12
optionstyle: optionstyle.go:9
persistflag: persistflag.go:7
refrecv: refrecv.go:6
reverseloop: reverseloop.go:5
secretfield: secretfield.go:6
sigchan: sigchan.go:6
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

In `e2e/testdata/upstream/up050/up050.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
func mustRun(ctx context.Context) {
```

with

```go
func mustRun(ctx context.Context) { //nolint:tricorder // ctxerr: incidental, not UP-55 evidence
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -214,0 +215 @@ tricorder/cobractx up054/cmd/up054.go:15
+tricorder/ctxerr up055/up055.go:7
```

then `244 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy mkdir -p /tmp/go-tricorder-phase5b
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5b/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy bash /tmp/go-tricorder-phase5b/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b /tmp/go-tricorder-phase5b/churn-out ctxerr
```

Expected: `stormglass … ctxerr=14`, `fleet-cli … ctxerr=4`, `diyddns … ctxerr=27`. Design §4.3 gives ≥14/3/26 for the swallows clause only; the cancellation clause adds fleet-cli 1 and diyddns 1 (Plan-level ruling 29).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy git add RULES.md analyzers/ctxerr/ctxerr.go analyzers/ctxerr/ctxerr_test.go analyzers/ctxerr/doc.go analyzers/ctxerr/testdata e2e/testdata/current/ctxerr.go e2e/testdata/current/expected.txt e2e/testdata/upstream/expected.txt e2e/testdata/upstream/up050/up050.go internal/ifaceident/doc.go internal/ifaceident/ifaceident.go internal/ifaceident/ifaceident_test.go internal/ifaceident/testdata tricorder.go
rtk proxy git commit -m "feat(ctxerr): report a ctx-taking function that drops cancellation or an error" -m "Phase 5 design §7.9 (UP-55; D181): a function with a context.Context parameter and no error result whose body reads ctx.Err()/context.Cause, or calls a ctx-taking function that returns an error, is reported at its name; methods satisfying an imported interface (ifaceident.Foreign), test helpers taking a testing type, and ctx.Done()-only workers are left alone." -m "Shared helper (D170): internal/ifaceident's Foreign. The upstream fixture up050:20 carries the predicted incidental suppression (design §10.2). RULES.md: TR-ctxerr and UP-55 ENFORCED. The upstream golden gains ctxerr up055/up055.go:7 (244 lines). Churn: stormglass 14, fleet-cli 4, diyddns 27." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(ctxerr): report a ctx-taking function that drops cancellation or an error`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 10: Slice-5b closing: roadmap, README and the Phase 1 design note (design §13)

**Files:**
- Modify: `README.md`, `docs/designs/2026-09-27-go-tricorder-design.md`, `docs/roadmap.md`

**Interfaces:**
- Consumes: nothing; documentation only.
- Produces: none.

Test note: documentation only, no behaviour. The proof is Step 2's checks and `task ci`.

- [ ] **Step 1: Write the text.**

In `README.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```markdown
  internal/testident/  calls on the testing package's types; testify's assertion packages
  internal/panicident/ functions that recover a panic, and the Must* functions allowed to panic
  internal/exprident/  effect-free expressions, their equality, address-taking, and message text
  internal/stmtident/  index loops and statement lists the idiom rules share
```

with

```markdown
  internal/testident/  calls on the testing package's types; testify's assertion packages; calls that stop a test
  internal/panicident/ functions that recover a panic, and the Must* functions allowed to panic
  internal/exprident/  effect-free expressions, their equality, address-taking, and message text
  internal/stmtident/  index loops and statement lists the idiom rules share
  internal/ctorident/  library constructors, for the rules that police what they start
  internal/ifaceident/ methods that satisfy an interface declared in an imported package
```

Replacement 2 of 2. Replace

```markdown
The forty-eight tricorder rules are listed in `RULES.md` under "go-tricorder analyzers".
```

with

```markdown
The fifty-seven tricorder rules are listed in `RULES.md` under "go-tricorder analyzers".
```

In `docs/designs/2026-09-27-go-tricorder-design.md`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```markdown
  Suppress with a justified nolint.
- **Fix:** none.

### 6.9 `benchloop` (modern Go 1.24: `b.Loop`; D7, D32; gate S1)
```

with

```markdown
  Suppress with a justified nolint.
- **Fix:** none.

**Amended by Phase 5 D170:** the scope test is `ctorident.Library`, shared with `golife`, which
judges the goroutines this rule skips; the rule's behaviour is unchanged
(`docs/designs/2026-10-16-go-tricorder-phase5-design.md` §5.0, §7.3).

### 6.9 `benchloop` (modern Go 1.24: `b.Loop`; D7, D32; gate S1)
```

In `docs/roadmap.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```markdown
  Status and "Amended after slice 5a" notes (D188).
```

with

```markdown
  Status and "Amended after slice 5a" notes (D188).
- **Slice 5b done** (`docs/plans/2026-10-17-go-tricorder-phase5b-implementation.md`):
  `testident.Stops`, `internal/ctorident` (which `nogoinctor` now calls) and `internal/ifaceident`;
  the analyzers `lockdefer`, `gofatal`, `golife`, `nocopy`, `sigchan`, `refrecv`, `mutexfield`,
  `ctxtype` and `ctxerr`; UP-65 and EG-FN4 end PARTIAL (straight-line `Lock`…`Unlock` declined,
  D180) and UP-58 stays PARTIAL (other pointer-method types declined, D168).
```

Replacement 2 of 2. Replace

```markdown
  every tricorder upgrade.
```

with

```markdown
  every tricorder upgrade.
- Slice 5b leftovers: `gofatal` and `nogoinctor` each spell the `WaitGroup.Go`/`errgroup` method
  names, and `golife` and `mainexit` borrow `cobraident.FuncDecls`; give both one neutral home.
- `lockdefer`: recognize a `select` whose every clause unlocks and a labeled `Lock`, and stop
  reporting the re-`Lock` of an unlock-before-blocking loop (`mu.Unlock(); c.Wait(); mu.Lock()`),
  which D180 cites as Go canon.
- `nocopy`: copies boxed into an interface parameter (`fmt.Println(*b)`) are not reported.
- `ctxerr`: functions whose job is to inspect cancellation (`context.Cause` classifiers) get the
  cancellation message; consider exempting them.
```

- [ ] **Step 2: Check the text.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy sh -c "grep -c 'The fifty-seven tricorder rules' README.md"
rtk proxy sh -c "grep -c 'Slice 5b done' docs/roadmap.md"
rtk proxy sh -c "grep -c 'Amended by Phase 5 D170:' docs/designs/2026-09-27-go-tricorder-design.md"
```
Expected: `1`, then `1`, then `1`.

- [ ] **Step 3: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy mkdir -p /tmp/go-tricorder-phase5b
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5b/lint-cache.XXXXXX) bin/custom-gcl run'
```
Expected: `0 issues.`

- [ ] **Step 4: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy git add README.md docs/designs/2026-09-27-go-tricorder-design.md docs/roadmap.md
rtk proxy git commit -m "docs: close slice 5b: roadmap, README and the Phase 1 design note" -m "Phase 5 design §13: the roadmap marks slice 5b done with its plan link, helpers and analyzers, and records UP-65 and EG-FN4 ending PARTIAL (straight-line Lock…Unlock declined, D180) and UP-58 staying PARTIAL (D168). README: fifty-seven rules, testident's line names calls that stop a test, and internal/ctorident and internal/ifaceident join the layout list. The Phase 1 design's §6.8 gains an amendment note: nogoinctor's scope is ctorident.Library, shared with golife (D170). The roadmap's unscheduled follow-ups gain the slice-5b leftovers (shared method names and FuncDecls, lockdefer's select, labeled and unlock-before-blocking shapes, nocopy's interface boxing, ctxerr's cancellation classifiers)." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `docs: close slice 5b: roadmap, README and the Phase 1 design note`, then nothing from `git status --porcelain`, then
`1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a
signing error, follow the Commits rule).

---

## Slice done criteria (design §12.3)

The controller runs these itself after Task 10's review is clean, from `$WT`, showing each output.

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy task ci
rtk proxy go test -count=1 ./analyzers/... ./internal/...
rtk proxy go test -tags e2e -count=1 ./e2e
rtk proxy go test -tags e2e -count=1 ./e2e
rtk proxy go test -tags e2e -count=1 ./e2e
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy sh -c "grep -E '^\| (GS-49|EG-FN4|EG-CC6b|UP-(53|55|57|58|59|61|62|65)) ' RULES.md | grep -cE '\| (GAP|PARTIAL) \| P5'"
rtk proxy bin/custom-gcl config verify -c config/golangci.yml
rtk proxy task floor:check
```
Expected: `task ci` passes; every `go test` line is `ok` (three e2e runs in a row);
`244 e2e/testdata/upstream/expected.txt`; `0` from the grep (it exits 1 when it counts 0, which is
expected); `config verify` prints nothing and exits 0; `floor:check` passes.

Then measure the whole slice's churn once:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b
rtk proxy bash /tmp/go-tricorder-phase5b/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5b /tmp/go-tricorder-phase5b/churn-slice lockdefer gofatal golife nocopy sigchan refrecv mutexfield ctxtype ctxerr
```
Expected: `stormglass … lockdefer=0 gofatal=0 golife=1 nocopy=0 sigchan=1 refrecv=0 mutexfield=0 ctxtype=0 ctxerr=14`,
`fleet-cli … lockdefer=0 gofatal=0 golife=0 nocopy=0 sigchan=0 refrecv=0 mutexfield=0 ctxtype=0 ctxerr=4`,
`diyddns … lockdefer=0 gofatal=0 golife=0 nocopy=0 sigchan=0 refrecv=0 mutexfield=0 ctxtype=0 ctxerr=27`.

## Parked gate findings

None yet.
