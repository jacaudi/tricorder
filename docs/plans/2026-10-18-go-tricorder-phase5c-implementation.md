# go-tricorder Phase 5, slice 5c: types and fmt — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development
> (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use
> checkbox (`- [ ]`) syntax for tracking.

**Goal:** Land slice 5c of Phase 5: ten report-only analyzers (`printfstyle`, `ptrstringer`,
`constbytes`, `blankvar`, `initstyle`, `boundarycopy`, `timeunit`, `testdouble`, `typealias`,
`ptrparam`) with the shared helpers they need (`internal/printident`, `internal/optionident`,
`objident.UsedAsValues`), the four upstream fixture amendments, the RULES.md rows, the declined
UP-90 row, the two go-standards text changes in `docs/proposed/`, and the roadmap and README text
that record them. It closes the 17 RULES.md rows the addendum §1 names (UP-90 declined).

**Architecture:**
- **New analyzers (addendum §5).** Tasks 1–10 each add one `analyzers/<rule>/` package plus one line
  in `All()`, with module-mode analysistest data in `testdata/a/` (Phase 5 design §5), an
  `e2e/testdata/current/` fixture and golden line, the upstream fixture amendment addendum §6.1
  gives, the upstream golden lines §6.2 predicts, the incidental suppressions §6.2 gives, and the
  rule's RULES.md rows (§7). None offers a fix (D154).
- **Shared helpers (addendum §4, §5.10; D170, D200b).** Each lands with its first consumer:
  Task 1 adds `internal/printident` (`Split`, `Verbs`), moving `errstring`'s private format scanner
  into it; Task 10 adds `objident.UsedAsValues` (moved from `chandir`) and `internal/optionident`
  (moved from `optionstyle`). Tasks 1 and 10 are `Kind: refactor` for the files they change in
  place; behaviour there is unchanged.
- **Text (addendum §8).** Task 11 declines UP-90, updates the RULES.md header sentence,
  `docs/proposed/go-standards.md` (§12, §8.4, §17; D197), the roadmap and the README.

**Tech Stack:**
- Go 1.27.2 host toolchain; the module targets `go 1.26.0`; analysistest fixture modules say
  `go 1.27` (a version-gate test module may say an older version).
- `golang.org/x/tools v0.50.0` (`go/analysis`, `analysistest`, `printf`, `astutil`, `typeutil`).
- golangci-lint v2.14.0, built as `bin/custom-gcl` with the tricorder plugin.
- Task 3.54.0, git 2.50.1, jq.

**Spec:** docs/designs/2026-10-18-go-tricorder-phase5c-addendum.md
(it amends `docs/designs/2026-10-16-go-tricorder-phase5-design.md`, whose decisions D152–D189 and
§5, §10, §12 conventions it keeps; read both).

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
>   judges a task against the addendum and the Phase 5 design as amended by those rulings.
> - Task 1 is `Kind: refactor` for `analyzers/errstring/errstring.go` (and deletes
>   `analyzers/errstring/format.go`, whose scanner moves to `internal/printident/verbs.go`), and
>   Task 10 for `analyzers/chandir/chandir.go` and `analyzers/optionstyle/optionstyle.go` (their
>   private helpers move to `objident.UsedAsValues` and `optionident.IsOption`; addendum §4, §5.10):
>   run the blind A/B on those modified files only, after the task critic passes. The criterion is
>   that the existing behaviour and messages are unchanged and the shared helper is used instead of
>   a private copy. The new analyzer in the same task has no comparator.
> - **Addendum §10 open item 1.** Task 1's `printident` test includes a printf wrapper declared in
>   another package of the test module. If that case fails, the run stops with
>   `PLAN: BLOCKED — every path is a guess: printf.Result.Kind does not classify cross-package wrappers`:
>   a tricorder wrapper fact is a design change, not a ruling.
> - A subagent that returns a safety-classifier refusal instead of a result is
>   `PLAN: BLOCKED — security-sensitive: refusal` (feature-workflow boundaries): never retry or
>   rephrase it.
> - For Task 11, also paste **Slice done criteria**. The controller runs those criteria itself
>   after Task 11's review is clean; the builder does not.
> - **The final whole-branch review (owner's standing instructions, carried from Phase 3).** In
>   addition to the usual integration review: (1) instruct the reviewer to verify every decision
>   this slice rests on (addendum D190–D202 and the Phase 5 design D152–D189 as they bear on the
>   addendum's §4–§8, and this plan's rulings) and every factual claim in the branch against Go best
>   practice and the Go source, with sources, and to list what it could not verify; (2) vet the
>   branch against KISS, DRY, SOLID, YAGNI and Patchbay with the `ponytail:ponytail` skill loaded,
>   with a verdict per principle.

**Run contract:** (verbatim from the Phase 5 design, §15, with `<x>` = `c` and the slice 5c
addendum's D202 lines; approved by jacaudi 2026-10-18 with the addendum)
- **Integration:** (a) merge locally into `main` when green, then remove the worktree.
- **Base branch:** `main`. Each slice forks from `main` after the previous slice has merged (D152).
- **Remote / forge:** `origin` is github.com/jacaudi/tricorder (private, owned by jacaudi); the
  run never pushes and opens no PR.
- **Ownership:** github.com/jacaudi/tricorder is owned by jacaudi (verified with `gh repo view`);
  moot for option (a).
- **Direct push to base branch:** never during the run; after the run's handoff, jacaudi may ask in
  a later attended message for `main` to be pushed.
- **Branch / worktree:** `feat/go-tricorder-phase5c` at `.worktrees/feat/go-tricorder-phase5c`.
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

- **Worktree.** `WT` is `~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c`.
  - Every relative path in this plan is relative to `$WT`.
  - When you create or edit a file with an editing tool, give it the absolute path under `$WT`.
  - Write only inside `$WT`. The one exception is the scratch directory
    `/tmp/go-tricorder-phase5c/`, for the churn script, the churn copies and reports, and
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
  implementation (TDD). Task 11 has no Go behaviour; its Test note says what proves it.
- **Golden files.**
  - `e2e/testdata/upstream/expected.txt` is only ever written by
    `go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update`.
    Never hand-edit it. Its line count after each task is in that task's Step "Check the e2e
    goldens" (addendum §6.2: 244 → 259 across the slice).
  - `e2e/testdata/current/expected.txt` is hand-maintained. Each task gives its full new content;
    replace the whole file with it.
- **Config.** No task changes `config/golangci.yml`. Never enable revive `string-format`,
  `gofumpt`, `gci`, `funcorder`, `decorder` or revive `bare-return`.
- **Analyzer boundaries (design D65, D94, D96, D106, D110, D136, D170; `printident` and `optionident` are new in this slice).** An analyzer imports only
  `golang.org/x/tools`, the standard library and
  `internal/{gover,scope,typeident,enumident,cobraident,flagident,varident,constident,objident,testident,panicident,exprident,stmtident,ctorident,ifaceident,printident,optionident}`.
  It never imports another analyzer. No analyzer offers a `SuggestedFix` (D154).
- **Go style.** The code in this plan already follows the Go 1.26 modern-Go guidelines and lints
  clean under `config/golangci.yml` (it was built and linted as a reference implementation before
  this plan was written). Type it exactly; change it only where a step tells you to.
- **Reference documents are never written.** `~/.config/reference/` and `~/.claude/` are never
  written (D72). The slice's go-standards text changes (D197) go to `docs/proposed/go-standards.md`
  only, in Task 11.
- **Done.** Every task ends with `task ci` passing: `fmt:check`, `tidy:check`, `lint`, `vuln`,
  `test`, `floor:check` and `e2e`. Every task also runs the self-lint once more on a fresh cache,
  and so does a fix round that changes Go code:
  `rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5c/lint-cache.XXXXXX) bin/custom-gcl run'`,
  which must print `0 issues.`. Each block that runs it starts with
  `rtk proxy mkdir -p /tmp/go-tricorder-phase5c`, so the cache directory can always be made.
- **Churn (design D58, D175, §12.2).** The run contract's "session scratchpad" for this run is the
  fixed directory `/tmp/go-tricorder-phase5c/`, because a builder has no access to
  the planning session's scratchpad path.
  - Churn is measured only with `/tmp/go-tricorder-phase5c/churn.sh`, whose content is
    below. Before each use, write the file with an editing tool (overwrite if present); it is the
    same file every time.
  - It takes the worktree, a report directory and one or more rules, and prints one line per
    corpus: `<corpus> total=<n> <rule>=<n> …`.
  - It lints `git archive` copies at pinned commits, made under
    `/tmp/go-tricorder-phase5c/corpora/` on first use, so the corpus repos are only ever read.
  - Compare only the per-rule counts with the task's `Expected:`, never the totals.
  - Run one churn at a time: two runs with the same report directory clobber each other.

```bash
#!/usr/bin/env bash
# churn.sh WT OUT RULE [RULE...] prints, for each Phase 5 churn corpus (design D58,
# D149), the total findings and the count of each named tricorder rule, linting a
# read-only copy made with git archive at the pinned commit under
# /tmp/go-tricorder-phase5c/corpora. OUT is a directory for the JSON
# reports, so runs with different OUT directories do not clobber each other.
set -euo pipefail
wt=$1
outdir=$2
shift 2
root=/tmp/go-tricorder-phase5c/corpora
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
    cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
    rtk proxy mkdir -p /tmp/go-tricorder-phase5c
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
  - **One exception, from the design (D185; addendum §6.2):** an unpredicted new upstream-golden line
    gets a suppression. Append ` //nolint:tricorder // <rule>: incidental, not UP-<n> evidence` to
    the reported line, where `<n>` is the fixture directory's number without leading zeros. If the
    line already ends in a `// …` comment, write instead
    `<code> //nolint:tricorder // <rule>: incidental, not UP-<n> evidence; <original comment text without its //>`.
    Then re-run `rtk proxy task go:gcl:build` and
    `rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update`
    (each as its own line in a Run block that starts with `# raw output` and
    `cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c`), and run
    `rtk proxy task ci` again. Add the edited fixture file to the task's `git add` line, and list
    the line in your report. The reference build produced no such line beyond the ones this plan
    already suppresses. **Never suppress a line that is evidence for the task's own row:** if
    UP-`<n>` is a row the task closes (its RULES.md step changes UP-`<n>`), do not suppress it:
    stop after Step 6 and report BLOCKED with the line, as a design defect (addendum §6.2). A
    predicted line that does not appear is a defect in the rule, fixed within the task (D185): stop
    after Step 6 and report it with the output, so the controller rules on the fix as a fix round;
    never force the golden.
  - If `task ci` fails after a task's changes, fix only within that task's files. If the failure
    is elsewhere, report BLOCKED with the failing command's output.
  - `git revert` of a task's commits undoes it. Never force-push; there is no remote.

## File structure

| File | Task | Responsibility |
|---|---|---|
| `internal/printident/**` | 1, 2 | `Split` and `Verbs` (addendum §4; `Verbs` is `errstring`'s scanner moved, D200b); `TextMethod` (Task 2, Plan-level ruling 19) |
| `analyzers/errstring/errstring.go`, `analyzers/errstring/format.go`, `analyzers/errstring/format_test.go` | 1 | Calls `printident.Verbs`; the private scanner and its test are deleted (refactor; addendum §4) |
| `analyzers/printfstyle/**`, `e2e/testdata/upstream/up106/up106.go` | 1, 2 | Hand quoting, could-be-const formats, nothing to format (addendum §5.1); the `up106` amendment (§6.1). Task 2 swaps its private `textMethod` for `printident.TextMethod` |
| `analyzers/ptrstringer/**` | 2 | Values printed without the `String`/`Error` declared on `*T` (addendum §5.2) |
| `analyzers/constbytes/**` | 3 | Constant `[]byte` conversions that escape inside a loop (addendum §5.3) |
| `analyzers/blankvar/**` | 4 | Value-building interface assertions and blank placeholders (addendum §5.4) |
| `analyzers/initstyle/**`, `e2e/testdata/upstream/up083/up083.go`, `e2e/testdata/upstream/up100/up100.go` | 5 | `new` of slice/map/chan types, field-by-field fills, `var x = v` and `x := T{}` in functions (addendum §5.5); the two predicted incidental suppressions (§6.2) |
| `analyzers/boundarycopy/**`, `e2e/testdata/upstream/up084/up084.go`, `e2e/testdata/upstream/up084/snapshot.go` | 6 | Locked returns and setters sharing a caller's slice or map (addendum §5.6); the `up084` amendment (§6.1) |
| `analyzers/timeunit/**`, `e2e/testdata/upstream/up078/up078.go` | 7 | Unit-less integers and floats flowing into durations and Unix times, same package and same module (addendum §5.7); the `up078` amendment (§6.1) |
| `analyzers/testdouble/**` | 8 | Exported test doubles in production packages (addendum §5.8) |
| `analyzers/typealias/**`, `e2e/testdata/upstream/up081/up081.go` | 9 | Aliases of predeclared types, type literals and same-package types (addendum §5.9); the `up081` amendment (§6.1) |
| `internal/objident/**` | 10 | `UsedAsValues`, moved from `chandir` (addendum §5.10) |
| `internal/optionident/**` | 10 | `IsOption`, moved from `optionstyle` (addendum §5.10) |
| `analyzers/chandir/chandir.go`, `analyzers/optionstyle/optionstyle.go` | 10 | Call the moved helpers (refactor; behaviour unchanged) |
| `analyzers/ptrparam/**` | 10 | Pointer-to-basic parameters read only as `*p` (addendum §5.10) |
| `tricorder.go` | 1–10 | One import and one `All()` line per analyzer |
| `e2e/testdata/current/<rule>.go`, `e2e/testdata/current/expected.txt` | 1–10 | The `current/` fixtures and their lines (addendum §5, gate B6) |
| `RULES.md` | 1–11 | TR rows (§7.1) and the §7.2 cells; Task 11: UP-90 and the header sentence |
| `docs/proposed/go-standards.md` | 11 | §12, §8.4 and §17 text (D197; addendum §8) |
| `README.md`, `docs/roadmap.md` | 11 | Slice-5c text (addendum §8) |

## Plan-level rulings

These come from the reference implementation this plan reproduces: every analyzer was built,
tested, mutation-checked, linted, churned and run through `task ci` in scratch clones of `main`
(`add7c9e`), then integrated in task order and run again. Each line: what was decided — why — what
it costs if wrong. "Narrows" means fewer reports than the addendum's literal text. Rulings marked
"controller" were made by the run's controller during the reference build; their wording binds.

**Whole slice**
1. Every analyzer's `doc.go`, TR-row Rule text and `current/` fixture were written for this plan;
   `current/` fixture identifiers carry the rule's name (`constbytesRepeat`, `TestdoubleFake`),
   because every `current/` file shares `package fixture` — the addendum fixes substance, not
   wording — a wording edit. No task produced a `current/` line beyond its own case (addendum §5,
   gate B6), and only Task 5 needed upstream suppressions (the two §6.2 predicts).
2. Corpus totals differ between the reference reports (each clone registered a different set of
   analyzers) and can move by ±1 between runs, because revive's `epoch-naming`/`package-naming`
   findings are nondeterministic on the corpora (slice 5b); compare only per-rule counts — none.
3. **KIND-OK (controller R-a1; addendum §10 item 1 resolved):** `printident`'s probe proves that
   `printf.Result.Kind` classifies a wrapper declared in another package of the test module
   (`dep.Warnf`) and a generic one (`dep.Tracef`) (`internal/printident/testdata/a/a.go:26-27`),
   mutation-checked (with `dep.Warnf` not forwarding its arguments, the case fails) — so D191 needs
   no tricorder wrapper fact — proven under analysistest only, not under custom-gcl e2e (no fixture
   calls a cross-package wrapper). If Task 1's probe fails, the run stops with `PLAN: BLOCKED` (§10).
4. Follow-ups are recorded by Task 11's roadmap text, not built: `ptrstringer` on nested operands
   and `slog` (addendum §2); a `printfstyle` wrapper fact if `Result.Kind`'s coverage proves short
   (§8); `printfstyle`'s cross-package `Kind` untested under custom-gcl e2e; one shared callee
   namer in `exprident` (`printfstyle`, `ptrstringer` and `ctxerr` each have one); the doc-comment
   reading `typealias` and `testdouble` duplicate; `ptrparam`'s same-package interface loop
   (about 12 lines of `ifaceident.Foreign`'s) and its untested generic interfaces; `blankvar`'s
   import-path types; `timeunit`'s unit-named defined types — none is in the addendum's task list
   (YAGNI), and the doc-comment reading has two copies, below the rule of three — none now.

**`printfstyle` and `printident` (Task 1)**
5. (controller R-a3) `printident.Split` clips `Leading` and `Operands` (`slices.Clip`) — a consumer
   appending to them wrote into the shared AST's `call.Args`: the first draft of clause 3b ran
   `append(pc.Leading, pc.Operands[0])`, overwrote the format, and the package's test variant lost
   its 3b diagnostics; the probe now asserts `cap == len` — none; clipping allocates nothing.
6. **Narrows.** `Split` rejects a call whose only argument is a multi-value call
   (`fmt.Println(pair())`) — such a call cannot be split into format and operands, and every fixed
   `call.Args[i]` index is guarded — misses printf checks on that rare shape.
7. The probe's `-funcs` case resets printf's flag by deleting the name from its map through
   `reflect` in `t.Cleanup`, and `TestSplit` asserts the name is gone after the subtest — the flag
   value (`stringSet`) has no removal and `Flags.Set` only adds — if x/tools changes the flag's
   type, the cleanup panics loudly in the test.
8. Beyond §4's list, the probe has a cross-package generic wrapper (`dep.Tracef`), the multi-value
   rejection and a func-value call that is not matched — they pin printf's `origin(obj)` fact path
   and `Split`'s documented rejections — a few testdata lines.
9. UP-106 recognises the form as the four bytes around a `%s` directive, `format[End-3:End+1]`
   equal to `'%s'` or `"%s"`, so `'%5s'`, `'%[1]s'` and `'% s'` are not reported — §5.1's literal
   substring, mapped to its directive by end offset — misses decorated forms.
10. UP-106's "implements `error` or `fmt.Stringer`" is read from the operand type's own method set
    (Task 1's private `textMethod`, replaced by `printident.TextMethod` in Task 2), so a `T` value
    whose `String` is on `*T` is not reported — fmt does not call `*T`'s method on a `T` value, so
    `%q` would print the fields (that case is `ptrstringer`'s) — misses that rare shape.
11. UP-106's "`[]byte`" means an underlying type identical to `[]byte`; `[]B` with `type B byte` is
    not matched — the smallest reading — one miss.
12. UP-107's "its declaration's own initializer" is found by locating the `:=` or `var` spec in the
    enclosing `FuncDecl` body that defines `v` and comparing that expression with
    `varident.SoleValue`'s result by pointer; a local inside a function literal in a package-level
    `var` initializer is not reported (there is no `FuncDecl` body) — §5.1 names "the enclosing
    function declaration's body" — a rare miss.
13. UP-107's package-level check scans `pass.Files`, generated files included, for any assignment
    token, `++`/`--`, `range` key or value, and `&` operand — §5.1's "any file of the pass" — none.
14. UP-108(b)'s "the constant `"%v"`" includes a constant identifier (`const verb = "%v";
    fmt.Printf(verb, x)` is reported) — only 3a is limited to literals (gate S1) — an
    SA1006-adjacent overlap; SA1006 does not fire on that shape, since it has an argument.
15. **Narrows.** UP-108's sibling parameters are compared with `types.Identical` against `Fn`'s
    signature (the generic origin), and the sibling's final parameter with the callee's final
    `...any`, so a generic callee whose leading parameters mention type parameters never
    qualifies; the method lookup's `addressable` flag is `info.Types[sel.X].Addressable()`;
    explicit type arguments are detected as `call.Fun` being an `IndexExpr`/`IndexListExpr` — the
    smallest correct readings of §5.1's sibling paragraph — conservative misses on generic wrappers.
16. `<callee>` is `exprident.Print(ast.Unparen(call.Fun))` — so the trailing-`f` cut works on a
    parenthesised callee — none.
17. `run` returns an error when `pass.ResultOf[printf.Analyzer]` is not a `*printf.Result` —
    `forcetypeassert` is enabled and an unchecked assertion was a self-lint finding — none; the
    framework guarantees the type.
18. Not verified (controller follow-up): an unexported package-level format variable declared in a
    non-test file and used only from a `_test.go` call is reported by the test-variant pass at the
    non-test declaration; golangci-lint de-duplicates diagnostics with the same position and text,
    which was not tested — no fixture has the shape — at worst one report that only test code
    justifies.

**`ptrstringer` and `printident.TextMethod` (Task 2)**
19. (controller R-a2) `printident` gains `TextMethod(t types.Type) string` (`"Error"`, `"String"` or
    `""`, in fmt's order) beyond §4's listed API; its package doc gains "and names the method fmt
    prints an operand through", and `printfstyle`'s private `textMethod` is deleted in Task 2 —
    fmt's Error-before-String contract has two consumers (`printfstyle`, `ptrstringer`), DRY tier
    A, D170's pattern — one extra exported function; the fallback is about 10 lines copied into
    each analyzer.
20. `<callee>` is `exprident.Print(ast.Unparen(call.Fun))`, or `Fn.Name()` when that prints `…` —
    `printfstyle`'s rule reused, as §5.2 does not define it — message text only.
21. `<T>` is `types.TypeString(named, types.RelativeTo(pass.Pkg))`, so a type of another module
    package prints with its full import path (`a/dep.Version`) and a stdlib type as `pkg.T` — the
    repo convention (`optionstyle`, `chandir`, `buildererr`, `nocopy`, `typednilerr`) — longer
    type names in messages.
22. "Neither has `Format`" means a method named `Format`, of any signature, in `*T`'s method set
    (which includes `T`'s) — the smallest, conservative reading — a miss on a type whose `Format`
    is not a `fmt.Formatter`.
23. The own-method exemption matches the enclosing `FuncDecl` by name (`String`, `Error`, `Format`)
    and by receiver `T` or `*T` (by generic origin), and skips only operands of that type; other
    types' values inside are still reported (testdata `wrapper.String` prints `w.s`); the `Format`
    name never takes effect, because a type with any `Format` method is skipped first, but stays
    because §5.2 lists it — none.
24. An operand that several directives take (`%[1]s %[1]v`) is reported once — "Reports at: the
    operand" — none.
25. "pass &<operand>" prints the operand with `exprident.Print`, so a long addressable operand reads
    `pass &…` — the literal text, matching the message's own "… is a T value" — a less helpful hint
    on long operands.
26. Every call `Split` accepts is checked, `fmt.Sprintf` and `Errorf` included, and `%w` is not a
    printing verb — §5.2 has no human-output limit and its verb list omits `w` — none found in
    churn.

**`constbytes` (Task 3)**
27. "Declared outside the loop" means declared before the loop body's `{`, so `range` and `for`-init
    variables count as outside — `go build -gcflags=-m` on go1.27.2 shows a store to a range value
    or a `for`-init variable escapes, while one to a variable declared in the body does not — a few
    reports on range-variable stores the compiler keeps on the stack (none in the corpora).
28. "In the body of a `for` or `range`" is the body only; a conversion in a loop's `Post`, `Cond` or
    range expression is judged against an enclosing loop, if any — §5.3 says body, and the range
    expression is evaluated once — misses a conversion in a `Post` statement (none found).
29. A conversion anywhere inside a `return` statement (`return w.Write([]byte("x"))` too) is
    ignored; one merely followed by a return is not — the return runs once per call, §5.3's "a
    conversion in a `return`" — none measurable.
30. Only `[]byte` and aliases of it are matched; a named byte-slice type (`json.RawMessage("{}")`,
    `type named []byte`) and `[]rune` are not — §5.3 and its message name `[]byte(<c>)`, and a named
    type would make the message misquote the code — misses named byte-slice conversions (none
    counted).
31. "A call through a func-typed variable, field or parameter" is a call whose `typeutil.Callee` is
    a `*types.Var`; calls through other func values (a call result `get()(b)`, a slice element
    `fs[i](b)`) are not matched — §5.3's list, and `Callee` is nil for those — rare misses.
32. An interface method includes a method expression of an interface (`io.Writer.Write(w, b)`), a
    method promoted from an embedded interface, and a method of a type parameter's constraint —
    `-m` shows all three escape, and `Callee`'s receiver is the interface in each — a report on a
    generic call the compiler devirtualizes after instantiation (the known devirtualization false
    positive class).
33. "Assigned to a field" is any selector on the left of `=` (a qualified `pkg.V = …` too), except
    the shape ruling 34 skips; a store through `*p` and a plain array element `a[0] = …` are not
    matched — §5.3's list — misses (`a[0] = …` on an outer array escapes per `-m`; none in the
    corpora).
34. **Narrows.** (controller R-b1, revised after the `-gcflags=-m` probe) A field or array-element
    store reached without a dereference (`exprident.PartOf`) from a variable declared in the loop
    body is not reported — such a struct or array is stack-allocated per iteration and does not
    escape, while map and slice element stores and stores through a pointer escape and stay
    reported — narrows §5.3 by that one shape, a correctness fix; costs nothing unless the
    compiler's escape analysis changes.
35. Arguments boxed into a concrete callee's `...any` (`fmt.Println([]byte("x"))`) are not reported,
    though `-m` shows they escape — §5.3 Ignores "arguments of concrete functions and methods" — a
    known miss, written into `doc.go` and the TR row as "a concrete callee that stores or boxes its
    argument (`fmt.Println`)".

**`blankvar` (Task 4)**
36. Every form takes one name, and `_ = x` one left and one right side; `var _, _ = a, b` and
    `_, _ = a, b` are not reported — §5.4 writes each shape with one `_`, and a multi-name message
    would need a form §5.4 does not give — misses a rare shape (0 in the corpora by the probe's
    grep).
37. UP-72 applies at package and function level, EG-B3's `var` forms at package level only — §5.4
    says "package-level" for the EG-B3 `var` forms and nothing for UP-72 — a function-scope
    `var _ I = &T{}` report (still a valid finding).
38. A type parameter `I` is not an interface type for UP-72 (`var _ T = T{Name: "t"}` in a generic
    function is not reported) — `types.IsInterface` is true for a type parameter, and such a spec
    is not an assertion — none (an absurd shape).
39. "`T` an array type" in `var _ T` is judged on the type (`TypeOf(vs.Type).Underlying()` is
    `*types.Array`), so a named array type is skipped too — go/types over syntax, and it covers the
    `[N-M]struct{}` assertion — misses `var _ NamedArray` (0 in the corpora).
40. `_ = r` of a receiver is skipped like a parameter — a receiver is a parameter of the method, and
    `Kind() == types.LocalVar` keeps parameters, results and receivers apart from locals — none
    (unused receivers are legal).
41. `new(T)` is matched as "a call that is not a conversion and whose result type is not an
    interface", so Go 1.26 `new(expr)` is reported too — the clause covers it, and it also builds a
    value — none in practice.
42. `<zero>` for a named pointer type is `T(nil)`, not `(*E)(nil)` — §5.4's `(*E)(nil)` is for "a
    pointer to E", and a named pointer type converts from nil as `T(nil)` — none (a named pointer
    type has no methods, so it appears only in `var _ any = …`).
43. `<T>` and `<zero>` print other packages' types by path (`types.RelativeTo`), so a non-stdlib type
    reads `(*example.com/x.T)(nil)`, which is not valid Go — consistency with `nocopy`,
    `typednilerr` and `optionstyle` — a follow-up (ruling 4), not changed.
44. (controller R-b2) §5.4's Interplay sentence on ST1012 does not apply — Reports 1 excludes
    interface-returning calls such as `errors.New`, so `blankvar` never reports
    `var _ error = errors.New(…)` (tested as not reported in `testdata/a/assert.go`), and the TR row
    does not repeat the sentence — none.

**`initstyle` (Task 5)**
45. EG-D3 reports when the next statement qualifies; a later assignment that names `p`, or any
    non-qualifying statement, only ends the fold, so `n := new(node); n.val = 1; n.next = n` is
    reported and `n := new(node); n.next = n; n.val = 1` is not — D199 skips "a right-hand side
    that names the variable", not the declaration, and the leading assignments still fold into a
    valid literal — a report where the reader expected the whole declaration skipped (0 corpus hits
    either way).
46. EG-D3's `&T{}` is an empty composite literal only — §5.5 writes `&T{}`, and the probe's decided
    shape was the empty one — misses `&T{a: 1}; p.b = 2` (probe side count 1/0/1 production, 0/5/0
    test).
47. **Narrows.** A blank name is skipped in clauses 2–4 — `_ := v` does not compile and `_.f`
    cannot follow, so the advice would be invalid (D153's bar on suggestions) — `var _ = T{}` inside
    a function goes unreported.
48. **Narrows.** UP-86 skips `[...]T{}` — the advised `var x [...]T` does not compile — one rare
    miss.
49. "The operand of `&`" is an explicit `&x` (through parentheses), as `newval` matches it; implicit
    address taking (a pointer-method call on `x`, `&x.f`) does not exempt — `newval`'s domain is
    exactly `var x = v; … &x` — a UP-85 report on a variable whose address is taken implicitly; the
    rewrite to `:=` still preserves behaviour, so no wrong advice.
50. Clause 1 (EG-D8) checks every `new` call in a file, package-level initializers included — §5.5
    clause 1 has no "inside a function" qualifier (clauses 3 and 4 do) — extra package-level
    reports, 0 in the corpora.
51. `new(S)` with `S` a type parameter (`S ~[]int`) is not reported — its underlying type is the
    constraint interface, and §5.5 keys on the underlying type — a miss in generic code.
52. **Narrows.** (controller R-c1) Clause 3 (UP-85) skips empty slice literal initializers — revive
    `enforce-slice-style` (enabled, nil) gives the opposite advice on the same line (D133, D153) —
    misses `var s = []int{}` in a function, which revive already reports; map literals stay
    reported.

**`boundarycopy` (Task 6)**
53. **Narrows.** A setter whose body assigns the parameter anywhere (`b = slices.Clone(b); t.f = b`,
    or a `:=` redeclaration) is not reported — §5.6's Ignores lists copies, and after reassignment
    the stored value is not "the caller's slice", so the message would be false — misses a reslice
    such as `b = b[:n]; t.f = b`, which still aliases the caller's array.
54. Clause 2 includes stores inside function literals in the method body — §5.6 restricts only
    clause 1 to "not nested function literals", and a deferred or returned closure storing `p`
    still stores the caller's slice — extra reports on closures, 0 in the corpora.
55. Clause 2's field may have any type (`t.anything = b` with an `any` field) — §5.6 says "to a
    receiver field", typing only the parameter — extra reports, 0 in the corpora.
56. **Narrows.** "Reached from the receiver" is the receiver itself or a selector chain rooted in it
    (`r.mu`, `r.guard.mu`, `r` embedding the mutex); an index or call on the way
    (`r.locks[i].Lock()`) is not — the smallest reading, matching the probe's shape — misses.
57. Clause 1 does not order the lock against the return: any `return r.f` outside function literals
    in a method that locks counts (testdata `Unlocked`: `Lock`, `Unlock`, then `return s.items`) —
    §5.6 says "in a method whose body … calls `Lock`", and the read is unguarded either way — a
    report on a return before the lock.
58. `<mu>` is `exprident.Print` of the first lock call's operand, so an embedded mutex prints the
    receiver (`Entries locks c but returns c.entries itself`) — the message template — wording only.
59. `<T>` in message 2 is the receiver type unqualified with the pointer stripped (`types.TypeString`
    with an empty qualifier), so a generic receiver prints `List[T]` — the smallest reading —
    wording only.
60. A multi-assignment `t.a, t.b = a, b` reports each pair at its field; for a single assignment the
    field's position is the assignment's ("Reports at: the assignment") — column only.
61. `sync.Locker` locks are not matched, only `sync.Mutex` and `sync.RWMutex` — §5.6 names those —
    misses.
62. The go1.20 module is `testdata/go120` beside `testdata/a`, run by `TestBoundarycopyBelowGate` —
    §5.6's "a `go 1.20` testdata module beside `testdata/a`", named as `oncefunc`'s `go120` is — a
    directory rename.
63. A variadic parameter is skipped even when the caller spreads a slice into it (`t.Add(s...)`
    stores `s`) — §5.6 says non-variadic, and the code comment at `checkStores` says so — a known
    miss.
64. **Churn note (controller):** `boundarycopy` measures 2/1/0 where the addendum gives 2/0/0 — the
    extra hit, fleet-cli `internal/forgejo/mirror_test.go:79`
    (`func (f *fakeRepo) SetRepoTopics(_, _ string, list []string)` doing `f.topics = list`), is a
    test spy setter and a true positive by the letter (§5.6: "an exported method (D192; any receiver
    type)", tests included; it also satisfies a same-package interface, for which §5.6 has no
    exemption), and the addendum's probe also required an exported receiver type — none; the
    production caller does not modify the slice after the call.

**`timeunit` (Task 7)**
65. Numeric conversions are looked through, on the converted operand
    (`time.Duration(int64(n)) * time.Second`, `time.Unix(int64(ts), 0)`) and on `time.Duration`'s
    argument before the `x * c` test — the probe behind §5.7's Evidence did exactly this, and the
    measured churn matches it hit for hit — extra hits wherever a conversion sits between the name
    and the time call.
66. `_` is a word boundary too: the last word follows the last underscore, so `TIMEOUT_MS` and
    `retry_ms` have units — a camel-case split cannot read case in an all-caps or snake-case name,
    and both names state the unit — misses on names whose tail after `_` is a unit word.
67. The cross-package long form replaces only the leading `<name>`; the suggested names use the bare
    field name (`(SeenSec)`, `(TTLMs, TTLSec)`) — the literal reading would print
    `decl.Store.Seen (declared in decl.go:8)Sec` — message text only.
68. **Narrows.** A constant declared in another package is skipped — D193 names fields and variables
    for the cross-package case, and the iota exclusion needs the declaring package's syntax, which
    an importing pass does not have — a miss on `time.Duration(pkg.Timeout) * time.Second` with an
    untyped cross-package constant.
69. A field of an unnamed struct in another package prints as `<pkg>.<f>`
    (`var Anon struct{ Pause int }` prints `decl.Pause (declared in …)`) — there is no `<T>` to
    name — message text.
70. The first flow in source order chooses the message (period or instant, and the instant's unit)
    for a same-package declaration that flows both ways — §5.7 says "once", and the first flow is
    the one a reader meets first — message wording only.
71. A loop variable is one a `for` init `:=` or a `range … :=` declares; a variable declared before
    the loop and assigned in its clause is not — the smallest reading — a few extra reports for that
    rarer shape.
72. The Unix-assignment skip mirrors revive `epoch-naming`'s domain (an identifier on the left of
    `:=`, `=` or a `var` spec with paired values); the callee is matched by object
    (`(time.Time).Unix*`), so a call through a `*time.Time` counts too, which revive misses — §5.7
    (gate 2 S-5) — such a variable is reported by neither linter.
73. Identity is the origin `Var`, so a field whose declared type is a type parameter
    (`Span[T ~int|~int64]{Len T}`) is not an integer and is not reported, though an instance's field
    type is `int` — reporting it would need one report per instance at the same position — a miss
    on generic time fields (pinned in `testdata/a/ignored.go`).
74. A defined integer or float type other than `time.Duration` is reported, and `<type>` prints the
    type's name (`Retry Count` reports `Retry holds a duration as Count …`; pinned in
    `testdata/a/reported.go`) — §5.7 excludes only `time.Duration` — none.
75. (controller R-d1) A field of a defined type whose name carries a unit (`type Seconds int`;
    `Wait Seconds` in `testdata/a/reported.go`) is still reported — §5.7 checks the declaration's
    name only — a known false positive, documented in `doc.go` and the TR-timeunit Rule cell;
    suppress or rename.
76. `<type>` is `types.TypeString(types.Default(t), types.RelativeTo(pass.Pkg))`, so an untyped
    constant reads `int` or `float64`, not `untyped int` — a type the user can write — message text
    only.
77. The `m.Path == ""` guard is kept explicitly, as §5.7 asks, though its effect is not observable
    (with an empty path the prefix tests match no import path) and removing it fails no test; the
    GOPATH test `TestTimeunitWithoutModule` pins the behaviour, and the nil-module branch is
    unreachable under analysistest — §5.7's text — none.
78. A same-package declaration in a generated file is still reported at its declaration
    (golangci-lint's generated-file exclusion then hides it); the flows come only from
    non-generated files — §5.7 reports at the declaration — none known; not pinned by a fixture
    case.
79. **Verified (controller note):** under golangci-lint, the cross-package
    "declared in `<file>:<line>`" text resolves to the real file and line (stormglass
    `report.go:298`; diyddns `feed_state.go:15`, `devices.go:23`, `devices.go:491`) — this settles
    addendum §10's open point on cross-package positions — none.

**`testdouble` (Task 8)**
80. "Its doc comment's first sentence matches" is an anchored match on the doc text with whitespace
    collapsed (`strings.Fields`), with `<T>` checked by `strings.EqualFold` after the match — the
    pattern holds no sentence end, so a match at the start lies in the first sentence, and
    collapsing lets a definition wrap across comment lines, as `go/doc`'s synopsis does — none
    observable.
81. An alias is checked like a defined type (`type MockStore = FakeStore` is reported; an alias of
    an interface is skipped) — §5.8 says "an exported type, not an interface", and an exported alias
    exports the double just the same — a report on a re-export alias.
82. "Capital letter", "lowercase letter" and "digit" are `\p{Lu}`, `\p{Ll}` and `\p{Nd}`
    (`FakeÉtat` is pinned) — Go identifiers allow Unicode letters and digits — none.
83. Only package-level type declarations are checked — a type declared in a function body is not
    exported, whatever its case — none.
84. Generated files are skipped (`scope.Files` always skips them, as every analyzer does); "production
    files only" is read on top of that — the repo convention — none.
85. `HTTPMock`-style names are not reported (pinned in `testdata/a/ignored.go`) — a suffix after a
    capital falls outside §5.8's "preceded by a lowercase letter or digit" — a miss on
    all-caps-initialism doubles; the doc rule still catches those documented as doubles.
86. The `*test` package check reads `pass.Pkg.Name()`, so an external test package `foo_test` is
    skipped too — it holds only `_test.go` files anyway — none.

**`typealias` (Task 9)**
87. `<B-or-its-literal>` in branch 2 prints the right-hand side as written (`exprident.Print(ts.Type)`):
    a named interface gives `type store Store`, a literal `type closer interface{Close() error}` —
    the smallest reading, and `type A Named` is a valid defined interface type with the same method
    set — branch 2's wording for named interfaces would have to print the interface's own literal.
88. Local aliases in function bodies are reported — §5.9 has no scope limit, and the probe walked
    every `GenDecl` — a local short-name alias is reported (0 corpus hits).
89. The right-hand side is classified by the type name written, not by what it resolves to:
    `type settings = Settings` (an alias of this package) and `type Ints = List[int]` (an instance
    of a generic of this package) get branch 5, or branch 2 for an interface, and `type x = ID`,
    where `ID = string`, gets branch 5, not branch 3 — the message's `<B>` is the right-hand side as
    written — one message branch on alias chains.
90. A type parameter (`func g[T any]() { type elem = T }`) is a named type of this package and gets
    branch 5, tested before the interface check so its constraint does not send it to branch 2 — the
    Go spec counts type parameters as named types — one rare shape reported with "use T".
91. Dot-imported types are cross-package, so not reported — they resolve to the object's package —
    none expected.
92. `Deprecated:` is matched with `strings.Contains` on `CommentGroup.Text()` — §5.9 says "contains"
    — an alias whose doc mentions "Deprecated:" mid-sentence is skipped.
93. `<A>` keeps its type parameter list everywhere it appears, as §5.9 defines it, including
    `so <A> gives…` and `[]<A>` — the definition — awkward text (`[]Set[T comparable]`) on generic
    aliases only.
94. (controller R-e1) `type A = interface{}` stays on branch 2 as §5.9 is written (branch 1 is the
    names `any`, `error` and `comparable` only; `analyzers/typealias/testdata/a/reported.go:14`) —
    branch 1's "use `<B>` directly" would print "use interface{} directly", which the enabled revive
    `use-any` contradicts — the branch 2 advice, declare the interface as a defined type, adds no
    type safety for an empty interface; a wording matter.

**`ptrparam`, `objident.UsedAsValues` and `optionident` (Task 10)**
95. "Basic type" is a `*types.Basic` underlying type, `unsafe.Pointer` included — the go/types
    meaning, and §5.10 adds no narrower list — a `*unsafe.Pointer` parameter read only as `*p` is
    reported (rare, because atomic code passes `p` on).
96. A function literal is bound only when it is the value of a `:=` or `var` definition of a local
    variable whose type is an unnamed func type (a named func type, or an alias of one, fixes the
    signature) and every use of that variable is as a call's function; a later `f = lit` is not a
    binding and makes `f` not only called — the smallest reading that keeps the signature the
    literal's own — misses on reassigned closures (the recursive-closure pattern).
97. "An interface type declared in this package" means package-level type names (exported or not,
    aliases of interfaces included, embedded methods included through `Interface.Methods`); local
    interface types are not consulted — this mirrors `ifaceident.Foreign`'s scope — a method fixed
    only by a function-local interface is reported.
98. "Functions with a result for which `optionident.IsOption` holds" means any result, and it applies
    to bound literals too — the literal text — none in practice.
99. **Narrows.** `p.M()` through auto-dereference counts as a use of `p` itself, so it is not
    reported — it is syntactically `p`, which gives a miss, never a false positive — a miss on value
    methods of named basic types called through the pointer.
100. **Narrows.** `&` includes the implicit address of a pointer-method call on `*p`
     (`exprident.AddressOf`), and an assignment through `*p` includes a `range` key or value — both
     can write the pointee — none (fewer reports).
101. `<T>` is `types.TypeString` relative to the package, which keeps alias names (`*any`,
     `*reader`); a parameter written through a pointer alias (`text = *string`) prints its pointee
     (`*string`) — the message must name a type the user can write — message text only.
102. (controller R-e2) A `FuncDecl` with no body (assembly or linkname) is skipped — TDD found the
     nil-body panic (`readOnly` walked a nil `*ast.BlockStmt`; `testdata/a/external.go`) — none.
103. `UsedAsValues`' doc moves verbatim except its name and its consequence clause: "so the parameter
     direction is not theirs to change" becomes "so their parameters are not theirs to change" — it
     now serves `chandir` (direction) and `ptrparam` (pointer) — one doc line.
104. `objident`'s package doc gains "and which declared functions are used as values" — Phase 5 §5.0:
     a package whose purpose widens updates its doc — one doc line; Task 11 updates the README row.
105. **Not verified (controller note):** `ptrparam`'s same-package interface check is not probed
     against generic interface methods (`interface{ M(*T) }`; no test case) — `types.Identical`
     against an instantiated method was not run — a possible miss or false positive there; the
     roadmap follow-up (ruling 4) records it.

**Plan file name**
106. This plan is `docs/plans/2026-10-18-go-tricorder-phase5c-implementation.md`; Task 11's roadmap
     text links it by that name.

## Review Focus

1. **`printident`'s contract and the `errstring` move** (Tasks 1–2): `Split`'s signature gate, its
   clipped `Leading`/`Operands`, `Kind` on cross-package and generic wrappers, `Verbs`' `Sharp`, and
   `TextMethod`'s Error-before-String order — pinned by `internal/printident/testdata/a/a.go`,
   `internal/printident/testdata/a/dep/dep.go` and `internal/printident/verbs_test.go`; `errstring`'s
   `errstring_test.go` and `testdata/` stay untouched and pass.
2. **`printfstyle`'s three clauses**: the quote form and its operand types, could-be-const locals and
   package-level variables, the sibling gate and the `\n` rule — pinned by
   `analyzers/printfstyle/testdata/a/quote.go`, `constvar.go` and `nothing.go`.
3. **`ptrstringer`'s verb set**: `%s %q %x %X` with or without `#`, `%v` but not `%#v`, every
   operand of a print-kind call, and the own-method exemption — pinned by
   `analyzers/ptrstringer/testdata/a/a.go`.
4. **`constbytes`' escape shapes**: loop-local value stores versus map, slice and pointer stores,
   returns, interface and func-value calls, `append` elements — pinned by
   `analyzers/constbytes/testdata/a/reported.go` and `ignored.go`.
5. **`timeunit`'s flows and cross-package reporting**: periods and instants, the iota, loop and Unix
   skips, the same-module guard — pinned by `analyzers/timeunit/testdata/a/reported.go`,
   `ignored.go`, the `decl`, `use` and `again` packages, the `ab` stub module, and the GOPATH
   `testdata/src`.
6. **`ptrparam`'s helper moves**: `objident.UsedAsValues` and `optionident.IsOption` moved with
   `chandir` and `optionstyle` unchanged (their tests and testdata are not in the diff) — pinned by
   `internal/objident/testdata/values/values.go`, `internal/optionident/testdata/a/a.go` and
   `analyzers/ptrparam/testdata/a/reported.go`, `ignored.go`, `external.go`.
7. **Self-lint and the version gate**: every new analyzer runs over go-tricorder from the task that
   adds it (`0 issues.` each); `boundarycopy`'s go1.20 message is pinned by
   `analyzers/boundarycopy/testdata/go120/a.go`.

---

### Task 1: `printfstyle` (addendum §5.1, D191, D200b; UP-106, UP-107, UP-108), with `internal/printident` (moves `errstring`'s scanner) and the `up106` amendment
Kind: refactor

**Files:**
- Create: `analyzers/printfstyle/doc.go`, `analyzers/printfstyle/printfstyle.go`, `analyzers/printfstyle/printfstyle_test.go`, `analyzers/printfstyle/testdata/a/a_test.go`, `analyzers/printfstyle/testdata/a/constvar.go`, `analyzers/printfstyle/testdata/a/gen.go`, `analyzers/printfstyle/testdata/a/go.mod`, `analyzers/printfstyle/testdata/a/nothing.go`, `analyzers/printfstyle/testdata/a/quote.go`, `e2e/testdata/current/printfstyle.go`, `internal/printident/doc.go`, `internal/printident/printident.go`, `internal/printident/printident_test.go`, `internal/printident/testdata/a/a.go`, `internal/printident/testdata/a/dep/dep.go`, `internal/printident/testdata/a/go.mod`, `internal/printident/verbs.go`, `internal/printident/verbs_test.go`
- Modify: `RULES.md`, `analyzers/errstring/errstring.go`, `e2e/testdata/current/expected.txt`, `e2e/testdata/upstream/up106/up106.go`, `tricorder.go`
- Delete: `analyzers/errstring/format.go`, `analyzers/errstring/format_test.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `printf.Analyzer` and `*printf.Result`'s `Kind` (x/tools v0.50.0), `typeutil.Callee`, `varident.SoleValue`, `constident.String`, `objident.PkgFunc`, `exprident.Print`, `scope.Files`.
- Produces: `printident.Split(info *types.Info, res *printf.Result, call *ast.CallExpr) (Call, bool)` with `type Call struct { Fn *types.Func; Kind printf.Kind; Leading []ast.Expr; Format ast.Expr; Operands []ast.Expr; Spread bool }`; `printident.Verbs(format string, nargs int) ([]Verb, bool)` with `type Verb struct { R rune; Arg int; End int; Sharp bool }`; `printfstyle.Analyzer` (`Requires: printf.Analyzer`).
  `errstring` calls `printident.Verbs` and reads `R`, `Arg`, `End`; its `format.go` and `format_test.go` are deleted, and its behaviour, `errstring_test.go`, `testdata/`, golden lines and `current/` line are unchanged (`Kind: refactor`).

- [ ] **Step 1: Write the failing tests.** 

Delete `analyzers/errstring/format_test.go`:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy git rm -q analyzers/errstring/format_test.go
```
Expected: no output.

Create `analyzers/printfstyle/printfstyle_test.go`:

```go
package printfstyle_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/printfstyle"
)

func TestPrintfstyle(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), printfstyle.Analyzer, "./...")
}
```

Create `analyzers/printfstyle/testdata/a/a_test.go`:

```go
package a

import "testing"

// Test files are checked.

func TestFailure(t *testing.T) {
	t.Fatalf("setup failed") // want `^t\.Fatalf has nothing to format; call t\.Fatal instead`
}
```

Create `analyzers/printfstyle/testdata/a/constvar.go`:

```go
package a

import (
	"fmt"
	"log"
)

// UP-107: a format held in a variable that could be const.

var greeting = "hi %s" // want `^greeting holds a constant format string; declare it const so go vet can check the format against its arguments \(Uber: format strings outside Printf\)$`

func local(s string) {
	format := "hello %s" // want `^format holds a constant format string; declare it const`
	fmt.Printf(format, s)
	fmt.Printf(format, s)
	var line = "line %d" // want `^line holds a constant format string`
	log.Printf(line, 1)
	log.Printf(greeting, s)
	_ = fmt.Errorf(greeting, s)
	inner := func() {
		f := "in %d" // want `^f holds a constant format string`
		fmt.Printf(f, 1)
	}
	inner()
}

// Not reported: formats that are already const, assigned more than once,
// built at run time, addressed, declared without an initializer, used with
// no operands or spread, from parameters, fields, exported or reassigned
// package-level variables, or call results, and print-kind calls.

const constFormat = "c %d"

var (
	Exported   = "e %d"
	reassigned = "r %d"
	addressed  = "a %d"
	unused     = "u %d"
	built      = "b" + fmt.Sprint(1)
)

func init() {
	reassigned = "r2 %d"
	_ = &addressed
}

type config struct{ format string }

func notConstVar(s string, param string, c config, args []any) {
	fmt.Printf(constFormat, 1)
	twice := "t %d"
	twice = "t2 %d"
	fmt.Printf(twice, 1)
	plus := "p %d"
	plus += " %d"
	fmt.Printf(plus, 1, 2)
	runtime := s + " %d"
	fmt.Printf(runtime, 1)
	addr := "x %d"
	_ = &addr
	fmt.Printf(addr, 1)
	var late string
	late = "l %d"
	fmt.Printf(late, 1)
	none := "n"
	fmt.Printf(none)
	spread := "s %d"
	fmt.Printf(spread, args...)
	fmt.Printf(param, 1)
	fmt.Printf(c.format, 1)
	fmt.Printf(Exported, 1)
	fmt.Printf(reassigned, 1)
	fmt.Printf(addressed, 1)
	fmt.Printf(built, 1)
	fmt.Printf(fmt.Sprint("%d"), 1)
	text := "%d"
	fmt.Println(text, 1)
	_ = unused
}
```

Create `analyzers/printfstyle/testdata/a/gen.go`:

```go
// Code generated by hand for this test. DO NOT EDIT.

package a

import "fmt"

func generated(s string) {
	fmt.Printf("hello\n")
	fmt.Printf("'%s'", s)
}
```

Create `analyzers/printfstyle/testdata/a/go.mod`:

```
module a

go 1.27
```

Create `analyzers/printfstyle/testdata/a/nothing.go`:

```go
package a

import (
	"fmt"
	"io"
	"log"
	"testing"
)

// logger has printf methods with non-f siblings.
type logger struct{}

func (logger) Infof(format string, args ...any) { log.Printf(format, args...) }

func (logger) Info(args ...any) { log.Print(args...) }

func (logger) Debugf(format string, args ...any) { log.Printf(format, args...) }

// Debug takes a prefix, so it is not Debugf's sibling.
func (logger) Debug(prefix string, args ...any) { log.Print(args...) }

// outer gets Info and Infof from its embedded logger.
type outer struct{ logger }

// Warnf has a sibling; tracef has none.
func Warnf(format string, args ...any) { log.Printf(format, args...) }

func Warn(args ...any) { log.Print(args...) }

func tracef(format string, args ...any) { log.Printf(format, args...) }

// wrapf is an Errorf wrapper; wrap is its sibling.
func wrapf(format string, args ...any) error { return fmt.Errorf(format, args...) }

func wrap(args ...any) error { return fmt.Errorf("%v", fmt.Sprint(args...)) }

// genericf has explicit type arguments at its call.
func genericf[T any](format string, args ...any) { log.Printf(format, args...) }

func generic[T any](args ...any) { log.Print(args...) }

// UP-108: a call with nothing to format, or exactly "%v" and one operand,
// whose callee has a non-f sibling.

func nothing(w io.Writer, t *testing.T, l logger, o outer, x int, err error) {
	fmt.Printf("hello\n")     // want `^fmt\.Printf has nothing to format; call fmt\.Print instead \(Google style: logging\)$`
	fmt.Fprintf(w, "hello")   // want `^fmt\.Fprintf has nothing to format; call fmt\.Fprint instead`
	_ = fmt.Appendf(nil, "a") // want `^fmt\.Appendf has nothing to format; call fmt\.Append instead`
	log.Printf("done\n")      // want `^log\.Printf has nothing to format; call log\.Print instead`
	log.Fatalf("stop")        // want `^log\.Fatalf has nothing to format; call log\.Fatal instead`
	t.Errorf("failed")        // want `^t\.Errorf has nothing to format; call t\.Error instead`
	(*testing.T).Logf(t, "m") // want `^\(\*testing\.T\)\.Logf has nothing to format; call \(\*testing\.T\)\.Log instead`
	l.Infof("ready")          // want `^l\.Infof has nothing to format; call l\.Info instead`
	o.Infof("ready")          // want `^o\.Infof has nothing to format; call o\.Info instead`
	Warnf("careful")          // want `^Warnf has nothing to format; call Warn instead`
	fmt.Printf("%v", x)       // want `^fmt\.Printf formats one operand with "%v"; call fmt\.Print\(x\) instead \(Google style: logging\)$`
	fmt.Fprintf(w, "%v", x+1) // want `^fmt\.Fprintf formats one operand with "%v"; call fmt\.Fprint\(w, x \+ 1\) instead`
	t.Fatalf("%v", err)       // want `^t\.Fatalf formats one operand with "%v"; call t\.Fatal\(err\) instead`
	l.Infof("%v", x)          // want `^l\.Infof formats one operand with "%v"; call l\.Info\(x\) instead`
	const verb = "%v"
	fmt.Printf(verb, x) // want `^fmt\.Printf formats one operand with "%v"; call fmt\.Print\(x\) instead`
	aVeryLongLoggerVariableNameForThisTest := l
	aVeryLongLoggerVariableNameForThisTest.Infof("ready") // want `^Infof has nothing to format; call Info instead`
}

// Not reported: Errorf, Sprintf, callees without a qualifying sibling, a
// newline that a testing or other non-fmt, non-log sibling would double,
// constant identifiers, formats with directives, other operand counts,
// spread calls and explicit type arguments.

func notNothing(w io.Writer, t *testing.T, l logger, x, y int, args []any) {
	_ = fmt.Errorf("aborted")
	_ = wrapf("aborted")
	_ = fmt.Sprintf("label")
	_ = fmt.Sprintf("%v", x)
	tracef("trace")
	l.Debugf("debug")
	t.Errorf("failed\n")
	l.Infof("ready\n")
	const msg = "hello"
	fmt.Printf(msg)
	fmt.Printf("100%%")
	fmt.Printf("%d", x)
	fmt.Printf("%v %v", x, y)
	fmt.Printf("%v", args...)
	fmt.Printf("x", args...)
	fmt.Printf("%+v", x)
	genericf[int]("generic")
	fmt.Print("x")
	_ = wrap
	generic[int]()
}
```

Create `analyzers/printfstyle/testdata/a/quote.go`:

```go
package a

import (
	"errors"
	"fmt"
	"io"
	"log"
	"testing"
)

type name string

type label struct{ text string }

func (l label) String() string { return l.text }

type ptrLabel struct{ text string }

func (l *ptrLabel) String() string { return l.text }

// UP-106: a hand-quoted %s of a string, []byte, error or Stringer in a
// human-output call.

func quoted(w io.Writer, t *testing.T, s string, n name, b []byte, err error, l label, pl *ptrLabel) {
	fmt.Printf("name is '%s'\n", s)              // want `^'%s' quotes the value by hand; use %q, which adds double quotes and Go escapes, so an empty or control-character value stays visible \(Google style: use %q\)$`
	log.Printf("open \"%s\"", s)                 // want `^"%s" quotes the value by hand; use %q`
	_ = fmt.Errorf("open \"%s\": %w", s, err)    // want `^"%s" quotes the value by hand`
	fmt.Fprintf(w, "'%s'", n)                    // want `^'%s' quotes the value by hand`
	t.Logf("got '%s'", b)                        // want `^'%s' quotes the value by hand`
	fmt.Printf("'%s'", err)                      // want `^'%s' quotes the value by hand`
	fmt.Printf("'%s'", l)                        // want `^'%s' quotes the value by hand`
	fmt.Printf("'%s'", pl)                       // want `^'%s' quotes the value by hand`
	fmt.Printf("%d: '%s' or \"%s\"", 1, s, s)    // want `^'%s' quotes the value by hand`
	fmt.Printf("%d \"%s\" '%s'", 1, []int{1}, s) // want `^'%s' quotes the value by hand`
	const format = "key '%s'"
	fmt.Printf(format, s) // want `^'%s' quotes the value by hand`
}

// Not reported: Sprintf and Appendf output, %v forms, operands %q prints
// differently, formats fmt rejects, spread calls and non-constant formats.

func notQuoted(s string, args []any, any1 any, list []string, p ptrLabel, format string) {
	_ = fmt.Sprintf("SET x='%s'", s)
	_ = fmt.Appendf(nil, "'%s'", s)
	fmt.Printf("'%v' \"%v\"", s, s)
	fmt.Printf("'%s'", list)
	fmt.Printf("'%s'", any1)
	fmt.Printf("'%s'", p)
	fmt.Printf("'%s' %d", s)
	fmt.Printf("'%s'", args...)
	fmt.Printf(format, s)
	fmt.Println("'%s'", s)
	_ = errors.New("'%s'")
}
```

Create `internal/printident/printident_test.go`:

```go
package printident

import (
	"errors"
	"fmt"
	"go/ast"
	"go/types"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/passes/printf"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/constident"
)

// reportSplit reports, at every call Split accepts, the callee's name, its
// kind, how many arguments lead and fill the operands, whether the call
// spreads a slice, and the verbs of a constant format ("-" for none), each
// written as its rune and operand index with # for the flag. A call Split
// rejects whose callee printf's Kind classifies is reported as rejected, and
// a Leading or Operands that an append would write through into call.Args
// is reported too.
var reportSplit = &analysis.Analyzer{
	Name:     "reportsplit",
	Doc:      "reports what printident.Split finds",
	Requires: []*analysis.Analyzer{printf.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		res, ok := pass.ResultOf[printf.Analyzer].(*printf.Result)
		if !ok {
			return nil, errors.New("printf analyzer result missing")
		}
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				c, ok := Split(pass.TypesInfo, res, call)
				if !ok {
					if fn, isFn := typeutil.Callee(pass.TypesInfo, call).(*types.Func); isFn && res.Kind(fn) != printf.KindNone {
						pass.Reportf(call.Pos(), "%s %s rejected", fn.Name(), res.Kind(fn))
					}
					return true
				}
				if cap(c.Leading) != len(c.Leading) || cap(c.Operands) != len(c.Operands) {
					pass.Reportf(call.Pos(), "append to Leading or Operands would write into call.Args")
				}
				pass.Reportf(call.Pos(), "%s %s lead=%d ops=%d spread=%t verbs=%s",
					c.Fn.Name(), c.Kind, len(c.Leading), len(c.Operands), c.Spread, verbs(pass.TypesInfo, c))
				return true
			})
		}
		return nil, nil
	},
}

// verbs prints the verbs of c's constant format, or "-".
func verbs(info *types.Info, c Call) string {
	format, ok := constident.String(info, c.Format)
	if !ok {
		return "-"
	}
	vs, ok := Verbs(format, len(c.Operands))
	if !ok {
		return "bad"
	}
	var out []string
	for _, v := range vs {
		s := fmt.Sprintf("%c%d", v.R, v.Arg)
		if v.Sharp {
			s += "#"
		}
		out = append(out, s)
	}
	return strings.Join(out, ",")
}

func TestSplit(t *testing.T) {
	t.Run("funcs", func(t *testing.T) {
		withFuncs(t, "notef")
		analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportSplit, "./...")
	})
	if funcs := printf.Analyzer.Flags.Lookup("funcs").Value.String(); strings.Contains(funcs, "notef") {
		t.Errorf("printf funcs = %q after the subtest; want notef removed", funcs)
	}
}

// withFuncs adds name to printf's funcs flag, as -printf.funcs=name does, and
// removes it when t ends. The flag's value is printf's map of print function
// names, with no way to remove a name, so the cleanup deletes the entry
// through reflect.
func withFuncs(t *testing.T, name string) {
	t.Helper()
	if err := printf.Analyzer.Flags.Set("funcs", name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		names := reflect.ValueOf(printf.Analyzer.Flags.Lookup("funcs").Value)
		names.SetMapIndex(reflect.ValueOf(name), reflect.Value{})
	})
}
```

Create `internal/printident/testdata/a/a.go`:

```go
// Package a calls print and printf functions of every kind printident.Split
// accepts, and some it rejects.
package a

import (
	"fmt"
	"io"
	"log"
	"testing"

	"a/dep"
)

func calls(w io.Writer, t *testing.T, err error, args []any) {
	fmt.Printf("%d %s", 1, "x")             // want `^Printf printf lead=0 ops=2 spread=false verbs=d0,s1$`
	fmt.Fprintf(w, "%#v %x", err, 2)        // want `^Fprintf printf lead=1 ops=2 spread=false verbs=v0#,x1$`
	fmt.Println("a", 1)                     // want `^Println print lead=0 ops=2 spread=false verbs=-$`
	fmt.Fprint(w, "a")                      // want `^Fprint print lead=1 ops=1 spread=false verbs=-$`
	_ = fmt.Errorf("%w", err)               // want `^Errorf printf lead=0 ops=1 spread=false verbs=w0$`
	log.Printf("%[2]d %[1]s", "a", 1)       // want `^Printf printf lead=0 ops=2 spread=false verbs=d1,s0$`
	log.Print("x")                          // want `^Print print lead=0 ops=1 spread=false verbs=-$`
	fmt.Printf("%*d %#[1]x", 5, 1)          // want `^Printf printf lead=0 ops=2 spread=false verbs=d1,x0#$`
	t.Errorf("%q", "x")                     // want `^Errorf printf lead=0 ops=1 spread=false verbs=q0$`
	(*testing.T).Logf(t, "%v", 1)           // want `^Logf printf lead=1 ops=1 spread=false verbs=v0$`
	warnf("%d", 1)                          // want `^warnf printf lead=0 ops=1 spread=false verbs=d0$`
	dep.Warnf("%s", "x")                    // want `^Warnf printf lead=0 ops=1 spread=false verbs=s0$`
	dep.Tracef(1, "%d", 2)                  // want `^Tracef printf lead=1 ops=1 spread=false verbs=d0$`
	gprintf("p", "%s", "x")                 // want `^gprintf printf lead=1 ops=1 spread=false verbs=s0$`
	fmt.Println(args...)                    // want `^Println print lead=0 ops=0 spread=true verbs=-$`
	notef("x")                              // want `^notef printf rejected$`
	fmt.Println(pair())                     // want `^Println print rejected$`
	printf := fmt.Printf
	printf("%d", 1)
}

// warnf is a printf wrapper declared in this package.
func warnf(format string, args ...any) {
	fmt.Printf(format, args...) // want `^Printf printf lead=0 ops=0 spread=true verbs=-$`
}

// gprintf is a generic printf wrapper.
func gprintf[T any](prefix T, format string, args ...any) {
	fmt.Print(prefix)           // want `^Print print lead=0 ops=1 spread=false verbs=-$`
	fmt.Printf(format, args...) // want `^Printf printf lead=0 ops=0 spread=true verbs=-$`
}

// notef has a name the test adds to printf's -funcs list, so printf's Kind
// calls it a printf function whatever its signature.
func notef(text string) {}

func pair() (int, int) { return 1, 2 }
```

Create `internal/printident/testdata/a/dep/dep.go`:

```go
// Package dep declares printf wrappers that package a calls.
package dep

import "fmt"

// Warnf prints a warning.
func Warnf(format string, args ...any) {
	fmt.Printf(format, args...) // want `^Printf printf lead=0 ops=0 spread=true verbs=-$`
}

// Tracef prints prefix and then the message.
func Tracef[T any](prefix T, format string, args ...any) {
	fmt.Print(prefix)           // want `^Print print lead=0 ops=1 spread=false verbs=-$`
	fmt.Printf(format, args...) // want `^Printf printf lead=0 ops=0 spread=true verbs=-$`
}
```

Create `internal/printident/testdata/a/go.mod`:

```
module a

go 1.27
```

Create `internal/printident/verbs_test.go`:

```go
package printident

import (
	"slices"
	"testing"
)

func TestVerbs(t *testing.T) {
	tests := []struct {
		format string
		nargs  int
		want   []Verb
		wantOK bool
	}{
		{format: "", nargs: 0, wantOK: true},
		{format: "plain text", nargs: 0, wantOK: true},
		{format: "%d", nargs: 1, want: []Verb{{R: 'd', Arg: 0, End: 2}}, wantOK: true},
		{format: "100%%", nargs: 0, wantOK: true},
		{format: "%5%", nargs: 0, wantOK: true},
		{format: "%-+# 05.2f", nargs: 1, want: []Verb{{R: 'f', Arg: 0, End: 10, Sharp: true}}, wantOK: true},
		{format: "%*d", nargs: 2, want: []Verb{{R: 'd', Arg: 1, End: 3}}, wantOK: true},
		{format: "%.*f %w", nargs: 3, want: []Verb{{R: 'f', Arg: 1, End: 4}, {R: 'w', Arg: 2, End: 7}}, wantOK: true},
		{format: "%[2]d %[1]s", nargs: 2, want: []Verb{{R: 'd', Arg: 1, End: 5}, {R: 's', Arg: 0, End: 11}}, wantOK: true},
		{format: "%[2]*[1]d", nargs: 2, want: []Verb{{R: 'd', Arg: 0, End: 9}}, wantOK: true},
		{format: "%[1]d", nargs: 2, want: []Verb{{R: 'd', Arg: 0, End: 5}}, wantOK: true},
		{format: "%[1]d %v", nargs: 2, want: []Verb{{R: 'd', Arg: 0, End: 5}, {R: 'v', Arg: 1, End: 8}}, wantOK: true},
		{format: "é%w", nargs: 1, want: []Verb{{R: 'w', Arg: 0, End: 4}}, wantOK: true},
		{format: "%é", nargs: 1, want: []Verb{{R: 'é', Arg: 0, End: 3}}, wantOK: true},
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
		got, ok := Verbs(tt.format, tt.nargs)
		if ok != tt.wantOK || !slices.Equal(got, tt.want) {
			t.Errorf("Verbs(%q, %d) = %v, %t; want %v, %t", tt.format, tt.nargs, got, ok, tt.want, tt.wantOK)
		}
	}
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy go test -count=1 ./internal/printident ./analyzers/printfstyle
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/internal/printident [build failed]
FAIL	github.com/jacaudi/tricorder/analyzers/printfstyle [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/printfstyle: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c/analyzers/printfstyle
# github.com/jacaudi/tricorder/internal/printident [github.com/jacaudi/tricorder/internal/printident.test]
internal/printident/printident_test.go:43:14: undefined: Split
internal/printident/printident_test.go:63:32: undefined: Call
internal/printident/printident_test.go:68:12: undefined: Verbs
internal/printident/verbs_test.go:12:12: undefined: Verb
internal/printident/verbs_test.go:17:36: undefined: Verb
internal/printident/verbs_test.go:20:44: undefined: Verb
internal/printident/verbs_test.go:21:37: undefined: Verb
internal/printident/verbs_test.go:22:41: undefined: Verb
internal/printident/verbs_test.go:23:45: undefined: Verb
```

- [ ] **Step 3: Implement.** `internal/printident` (`Split`, and `Verbs` moved from `errstring`'s `format.go`, which is deleted), `errstring`'s switch to `printident.Verbs`, the analyzer and the `All()` line.

In `analyzers/errstring/errstring.go`, make these 4 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 4. Replace

```go
	"github.com/jacaudi/tricorder/internal/objident"
```

with

```go
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/printident"
```

Replacement 2 of 4. Replace

```go
// matched to the call's operands, so they skip a format scan rejects and a
// call that spreads a slice into its operands.
```

with

```go
// matched to the call's operands, so they skip a format printident.Verbs
// rejects and a call that spreads a slice into its operands.
```

Replacement 3 of 4. Replace

```go
// ok is false when scan rejects c.
func wrapping(info *types.Info, c string, operands []ast.Expr) (wraps, misplaced, ok bool) {
	verbs, ok := scan(c, len(operands))
```

with

```go
// ok is false when printident.Verbs rejects c.
func wrapping(info *types.Info, c string, operands []ast.Expr) (wraps, misplaced, ok bool) {
	verbs, ok := printident.Verbs(c, len(operands))
```

Replacement 4 of 4. Replace

```go
		op := operands[v.arg]
		switch {
		case v.r == 'w':
			wraps = true
			misplaced = misplaced || v.end != end && !packageVar(info, op)
		case v.r == 'v' && typeident.ImplementsError(info.TypeOf(op)):
```

with

```go
		op := operands[v.Arg]
		switch {
		case v.R == 'w':
			wraps = true
			misplaced = misplaced || v.End != end && !packageVar(info, op)
		case v.R == 'v' && typeident.ImplementsError(info.TypeOf(op)):
```

Delete `analyzers/errstring/format.go`:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy git rm -q analyzers/errstring/format.go
```
Expected: no output.

Create `analyzers/printfstyle/doc.go`:

```go
// Package printfstyle reports three printf-call style faults, in every call
// that printf's analyzer classifies as a print or printf function, wrappers
// included (Phase 5c addendum §5.1):
//   - a hand-quoted '%s' or "%s" whose operand %q prints as the same text,
//     except in fmt.Sprintf and fmt.Appendf, whose output often feeds SQL or
//     a shell (Google style: use %q);
//   - a format held in a local, or unexported package-level, variable that
//     could be const (Uber: format strings outside Printf);
//   - a call with nothing to format, or exactly "%v" with one operand, whose
//     callee has a non-f sibling, except Errorf (C08) and fmt.Sprintf (S1039,
//     perfsprint) (Google style: logging).
//
// It checks _test.go files too.
//
// Known false positives (D153), each suppressed with
// //nolint:tricorder // printfstyle: <why>:
//   - a human-output call whose text is a protocol or another language's
//     literal, such as log.Printf("SET x='%s'", v);
//   - a wrapper sibling that formats differently from its f form;
//   - "%v" on a testing callee whose operand's text ends in a newline;
//   - an unexported package-level format variable reassigned only in a
//     _test.go file, which the non-test pass cannot see.
package printfstyle
```

Create `analyzers/printfstyle/printfstyle.go`:

```go
package printfstyle

import (
	"errors"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/printf"

	"github.com/jacaudi/tricorder/internal/constident"
	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/printident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/varident"
)

// Analyzer reports a hand-quoted %s in a human-output call, a format held in
// a variable that could be const, and a printf call with nothing to format
// whose callee has a non-f sibling.
var Analyzer = &analysis.Analyzer{
	Name:     "printfstyle",
	Doc:      `reports '%s' or "%s" in a human-output printf call (Google style: use %q), a format string held in a variable that could be const (Uber: format strings outside Printf), and a printf call with nothing to format whose callee has a non-f sibling (Google style: logging)`,
	URL:      "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-printfstyle",
	Requires: []*analysis.Analyzer{printf.Analyzer},
	Run:      run,
}

// checker holds what a pass has found across calls: the variables already
// reported, and the unexported package-level variables that hold a constant
// string and are never written, computed at the first call that needs them.
type checker struct {
	pass     *analysis.Pass
	reported map[*types.Var]bool
	pkgVars  map[*types.Var]bool
}

func run(pass *analysis.Pass) (any, error) {
	res, ok := pass.ResultOf[printf.Analyzer].(*printf.Result)
	if !ok {
		return nil, errors.New("printf analyzer result missing")
	}
	c := &checker{pass: pass, reported: map[*types.Var]bool{}}
	for _, f := range scope.Files(pass, true) {
		for _, decl := range f.Decls {
			var body *ast.BlockStmt
			if fn, ok := decl.(*ast.FuncDecl); ok {
				body = fn.Body
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				if pc, ok := printident.Split(pass.TypesInfo, res, call); ok && !pc.Spread && pc.Format != nil {
					c.quoting(call, pc)
					c.constVar(body, pc)
					c.nothing(call, pc)
				}
				return true
			})
		}
	}
	return nil, nil
}

// quoting reports a constant format with '%s' or "%s" whose operand %q
// prints as the same text quoted, in a call other than fmt.Sprintf and
// fmt.Appendf, whose output often feeds SQL, a shell or JavaScript, where %q
// would be wrong (D191). It names the first such form.
func (c *checker) quoting(call *ast.CallExpr, pc printident.Call) {
	info := c.pass.TypesInfo
	if name := objident.PkgFunc(info, call, "fmt"); name == "Sprintf" || name == "Appendf" {
		return
	}
	format, ok := constident.String(info, pc.Format)
	if !ok {
		return
	}
	verbs, ok := printident.Verbs(format, len(pc.Operands))
	if !ok {
		return
	}
	for _, v := range verbs {
		if v.R != 's' || v.End < 3 || v.End >= len(format) {
			continue
		}
		form := format[v.End-3 : v.End+1]
		if (form == "'%s'" || form == `"%s"`) && printsText(info.TypeOf(pc.Operands[v.Arg])) {
			c.pass.Reportf(call.Pos(), "%s quotes the value by hand; use %%q, which adds double quotes and Go escapes, so an empty or control-character value stays visible (Google style: use %%q)", form)
			return
		}
	}
}

// printsText reports whether %s and %q print a t value as the same text,
// unquoted and quoted: t's underlying type is string or []byte, or its
// method set has Error or String. For any other operand, such as a []string
// or an any, %q prints something else (D191).
func printsText(t types.Type) bool {
	if b, ok := t.Underlying().(*types.Basic); ok && b.Info()&types.IsString != 0 {
		return true
	}
	if types.Identical(t.Underlying(), types.NewSlice(types.Typ[types.Byte])) {
		return true
	}
	return textMethod(t, "Error") || textMethod(t, "String")
}

// textMethod reports whether t's method set has the method name() string.
func textMethod(t types.Type, name string) bool {
	sel := types.NewMethodSet(t).Lookup(nil, name)
	if sel == nil {
		return false
	}
	sig, ok := sel.Type().(*types.Signature)
	return ok && sig.Params().Len() == 0 && sig.Results().Len() == 1 &&
		types.Identical(sig.Results().At(0).Type(), types.Typ[types.String])
}

// constVar reports, once at its declaration, a variable that holds the
// format of a call with operands and could be const: a local whose only
// assignment is its declaration's constant string, or an unexported
// package-level variable declared with a constant string and never written.
// body is the enclosing function declaration's body, nil outside one.
func (c *checker) constVar(body *ast.BlockStmt, pc printident.Call) {
	info := c.pass.TypesInfo
	id, ok := ast.Unparen(pc.Format).(*ast.Ident)
	if !ok || len(pc.Operands) == 0 {
		return
	}
	v, ok := info.Uses[id].(*types.Var)
	if !ok || c.reported[v] {
		return
	}
	if v.Parent() == c.pass.Pkg.Scope() {
		if !c.constPkgVars()[v] {
			return
		}
	} else if body == nil || !constLocal(info, body, v) {
		return
	}
	c.reported[v] = true
	c.pass.Reportf(v.Pos(), "%s holds a constant format string; declare it const so go vet can check the format against its arguments (Uber: format strings outside Printf)", v.Name())
}

// constLocal reports whether the only assignment to the local v in body is
// its declaration's initializer, and that is a constant string.
func constLocal(info *types.Info, body *ast.BlockStmt, v *types.Var) bool {
	init := initializer(info, body, v)
	if _, ok := constident.String(info, init); !ok {
		return false
	}
	return varident.SoleValue(info, body, v) == init
}

// initializer returns the expression that v's declaration in body assigns
// to v, or nil when body does not declare v or declares it without one.
func initializer(info *types.Info, body *ast.BlockStmt, v *types.Var) ast.Expr {
	var init ast.Expr
	ast.Inspect(body, func(n ast.Node) bool {
		var names, values []ast.Expr
		switch n := n.(type) {
		case *ast.AssignStmt:
			if n.Tok != token.DEFINE {
				return init == nil
			}
			names, values = n.Lhs, n.Rhs
		case *ast.ValueSpec:
			for _, name := range n.Names {
				names = append(names, name)
			}
			values = n.Values
		}
		if len(names) == len(values) {
			for i, name := range names {
				if id, ok := name.(*ast.Ident); ok && info.Defs[id] == v {
					init = values[i]
				}
			}
		}
		return init == nil
	})
	return init
}

// constPkgVars returns the unexported package-level variables declared with
// a constant string that no file of the pass assigns, increments, ranges
// into or takes the address of.
func (c *checker) constPkgVars() map[*types.Var]bool {
	if c.pkgVars != nil {
		return c.pkgVars
	}
	info := c.pass.TypesInfo
	c.pkgVars = constStrings(info, c.pass.Files)
	for _, f := range c.pass.Files {
		ast.Inspect(f, func(n ast.Node) bool {
			for _, e := range written(n) {
				if id, ok := ast.Unparen(e).(*ast.Ident); ok {
					if v, ok := info.Uses[id].(*types.Var); ok {
						delete(c.pkgVars, v)
					}
				}
			}
			return true
		})
	}
	return c.pkgVars
}

// constStrings returns the unexported package-level variables of files
// declared with a constant string.
func constStrings(info *types.Info, files []*ast.File) map[*types.Var]bool {
	vars := map[*types.Var]bool{}
	for _, f := range files {
		for _, decl := range f.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.VAR {
				continue
			}
			for _, spec := range gen.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok || len(vs.Names) != len(vs.Values) {
					continue
				}
				for i, name := range vs.Names {
					v, ok := info.Defs[name].(*types.Var)
					if _, isConst := constident.String(info, vs.Values[i]); ok && isConst && !v.Exported() {
						vars[v] = true
					}
				}
			}
		}
	}
	return vars
}

// written returns the expressions n assigns, increments, ranges into or
// takes the address of. A range clause's omitted key or value is nil.
func written(n ast.Node) []ast.Expr {
	switch n := n.(type) {
	case *ast.AssignStmt:
		return n.Lhs
	case *ast.IncDecStmt:
		return []ast.Expr{n.X}
	case *ast.RangeStmt:
		return []ast.Expr{n.Key, n.Value}
	case *ast.UnaryExpr:
		if n.Op == token.AND {
			return []ast.Expr{n.X}
		}
	}
	return nil
}

// nothing reports a call, not Errorf-kind and not fmt.Sprintf, whose callee
// has a non-f sibling, when it has nothing to format, or formats exactly one
// operand with "%v".
func (c *checker) nothing(call *ast.CallExpr, pc printident.Call) {
	info := c.pass.TypesInfo
	if pc.Kind == printf.KindErrorf {
		return
	}
	if name := objident.PkgFunc(info, call, "fmt"); name == "Errorf" || name == "Sprintf" {
		return
	}
	format, ok := constident.String(info, pc.Format)
	if !ok || !hasSibling(info, call, pc.Fn) {
		return
	}
	callee := exprident.Print(ast.Unparen(call.Fun))
	if callee == "…" {
		callee = pc.Fn.Name()
	}
	sibling := strings.TrimSuffix(callee, "f")
	_, lit := ast.Unparen(pc.Format).(*ast.BasicLit)
	switch {
	case lit && len(pc.Operands) == 0 && !strings.Contains(format, "%") && (stdPrinter(pc.Fn) || !strings.HasSuffix(format, "\n")):
		c.pass.Reportf(call.Pos(), "%s has nothing to format; call %s instead (Google style: logging)", callee, sibling)
	case format == "%v" && len(pc.Operands) == 1:
		var args []string
		for _, arg := range append(pc.Leading, pc.Operands[0]) {
			args = append(args, exprident.Print(arg))
		}
		c.pass.Reportf(call.Pos(), `%s formats one operand with "%%v"; call %s(%s) instead (Google style: logging)`, callee, sibling, strings.Join(args, ", "))
	}
}

// stdPrinter reports whether fn is a function or method of package fmt or
// log, whose non-f siblings print a text that ends in a newline as the f form
// does. The testing siblings format with Sprintln and trim one newline, so
// the text would gain a blank line; other siblings are unknown.
func stdPrinter(fn *types.Func) bool {
	return fn.Pkg() != nil && (fn.Pkg().Path() == "fmt" || fn.Pkg().Path() == "log")
}

// hasSibling reports whether fn, the callee of call, has a non-f sibling: a
// function or method named fn's name without its final f (Printf, Print)
// whose parameters are fn's with the format removed. A method sibling is
// looked up on the type of call's receiver expression, so a method of an
// outer type counts; a function sibling, in fn's package. A call with
// explicit type arguments has none.
func hasSibling(info *types.Info, call *ast.CallExpr, fn *types.Func) bool {
	name, ok := strings.CutSuffix(fn.Name(), "f")
	if !ok {
		return false
	}
	var obj types.Object
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.SelectorExpr:
		if fn.Signature().Recv() != nil {
			obj, _, _ = types.LookupFieldOrMethod(info.TypeOf(fun.X), info.Types[fun.X].Addressable(), fn.Pkg(), name)
		} else {
			obj = fn.Pkg().Scope().Lookup(name)
		}
	case *ast.Ident:
		obj = fn.Pkg().Scope().Lookup(name)
	}
	sib, ok := obj.(*types.Func)
	if !ok || !sib.Signature().Variadic() {
		return false
	}
	// fn's parameters end in format string, args ...any, which printident
	// checked; the sibling's must be fn's leading ones and then args.
	fp, sp := fn.Signature().Params(), sib.Signature().Params()
	if sp.Len() != fp.Len()-1 {
		return false
	}
	for i := range sp.Len() {
		j := i
		if i == sp.Len()-1 {
			j = fp.Len() - 1
		}
		if !types.Identical(sp.At(i).Type(), fp.At(j).Type()) {
			return false
		}
	}
	return true
}
```

Create `internal/printident/doc.go`:

```go
// Package printident splits a print or printf call into its format and
// operands, and a format into the operand each directive takes.
package printident
```

Create `internal/printident/printident.go`:

```go
package printident

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis/passes/printf"
	"golang.org/x/tools/go/types/typeutil"
)

// Call is a print or printf call split into its arguments. Leading and
// Operands are clipped sub-slices of the call's arguments, so appending to
// them copies.
type Call struct {
	// Fn is the callee; for an instantiated generic callee, its generic
	// origin.
	Fn *types.Func
	// Kind is printf's Kind of Fn. fmt.Errorf is KindPrintf there, so a
	// caller that must tell Errorf apart matches it by object.
	Kind printf.Kind
	// Leading are the arguments before Format, such as the writer of
	// fmt.Fprintf, or before the operands of a KindPrint call.
	Leading []ast.Expr
	// Format is the format argument; nil for KindPrint.
	Format ast.Expr
	// Operands are the arguments in the variadic position; nil when Spread.
	Operands []ast.Expr
	// Spread reports whether the call ends in args..., passing a slice as
	// the operands.
	Spread bool
}

// Split splits call into its arguments when it calls a function or method
// that printf's res classifies as a print or printf function, wrappers
// included, and whose signature fits that kind: variadic with a final
// ...any parameter, just after a string format parameter for KindPrintf and
// KindErrorf. The signature is call.Fun's type, as printf reads it, so a
// method expression's receiver is a leading argument. Split reports false
// for every other call, including a call through a func value, a call whose
// one argument is a multi-value call, and a function that printf's -funcs
// flag names whatever its signature.
func Split(info *types.Info, res *printf.Result, call *ast.CallExpr) (Call, bool) {
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok {
		return Call{}, false
	}
	kind := res.Kind(fn)
	sig, ok := info.TypeOf(call.Fun).(*types.Signature)
	if kind == printf.KindNone || !ok || !sig.Variadic() || !anySlice(sig.Params().At(sig.Params().Len()-1).Type()) {
		return Call{}, false
	}
	if len(call.Args) == 1 {
		if _, multi := info.TypeOf(call.Args[0]).(*types.Tuple); multi {
			return Call{}, false
		}
	}
	first := sig.Params().Len() - 1 // the variadic position
	lead := first
	c := Call{Fn: fn, Kind: kind, Spread: call.Ellipsis.IsValid()}
	if kind != printf.KindPrint {
		if first < 1 || !isString(sig.Params().At(first-1).Type()) {
			return Call{}, false
		}
		lead, c.Format = first-1, call.Args[first-1]
	}
	// Clipped: an append must not write into call.Args, which every
	// analyzer of the package shares.
	c.Leading = slices.Clip(call.Args[:lead])
	if !c.Spread {
		c.Operands = slices.Clip(call.Args[first:])
	}
	return c, true
}

// anySlice reports whether t, a variadic parameter's type, is []any.
func anySlice(t types.Type) bool {
	s, ok := t.(*types.Slice)
	if !ok {
		return false
	}
	iface, ok := types.Unalias(s.Elem()).(*types.Interface)
	return ok && iface.Empty()
}

// isString reports whether t's underlying type is string.
func isString(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Info()&types.IsString != 0
}
```

Create `internal/printident/verbs.go`:

```go
package printident

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// Verb is one directive of a format that takes an operand.
type Verb struct {
	R     rune // the verb, such as 'w'
	Arg   int  // the index of the operand it takes
	End   int  // the byte offset just past it
	Sharp bool // its flags include #, as in %#v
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

// Verbs returns the directives of format that take an operand, in order. It
// reports false when format does not match nargs operands, the cases fmt
// prints as an error: a directive with no verb, a bad [n] index, a verb or
// a * width or precision with no operand left, or operands left over when
// no explicit index was used.
func Verbs(format string, nargs int) ([]Verb, bool) {
	s := &scanner{format: format, nargs: nargs}
	var verbs []Verb
	for {
		pct := strings.IndexByte(format[s.i:], '%')
		if pct < 0 {
			break
		}
		s.i += pct + 1
		r, sharp := s.directive()
		if s.bad {
			return nil, false
		}
		if r != '%' {
			verbs = append(verbs, Verb{R: r, Arg: s.arg - 1, End: s.i, Sharp: sharp})
		}
	}
	if !s.reordered && s.arg != nargs {
		return nil, false
	}
	return verbs, true
}

// directive reads one directive, from just after its % through its verb,
// and returns the verb and whether its flags include #. Every verb but %%
// takes the next operand.
func (s *scanner) directive() (rune, bool) {
	rest := s.format[s.i:]
	flags := rest[:len(rest)-len(strings.TrimLeft(rest, "#0+- "))]
	s.i += len(flags)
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
		return r, false
	}
	s.i += size
	if r != '%' {
		s.take()
	}
	return r, strings.Contains(flags, "#")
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
	"github.com/jacaudi/tricorder/analyzers/persistflag"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/persistflag"
	"github.com/jacaudi/tricorder/analyzers/printfstyle"
```

Replacement 2 of 2. Replace

```go
		persistflag.Analyzer,
```

with

```go
		persistflag.Analyzer,
		printfstyle.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy go test -count=1 ./internal/printident ./analyzers/printfstyle ./analyzers/errstring
```

Expected:

```
ok  	github.com/jacaudi/tricorder/internal/printident
ok  	github.com/jacaudi/tricorder/analyzers/printfstyle
ok  	github.com/jacaudi/tricorder/analyzers/errstring
```

- [ ] **Step 5: Add the `current/` case, the `up106` amendment, the golden lines and the RULES.md rows.** 

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-persistflag"></a>TR-persistflag | Persistent cobra flag other than `json`, `verbose`, `config` and `log-format` → define it with `cmd.Flags()` | go-standards §6, §7; D80; Phase 3 design §6.2 | tricorder `persistflag` | ENFORCED | P3 |
```

with

```markdown
| <a id="tr-persistflag"></a>TR-persistflag | Persistent cobra flag other than `json`, `verbose`, `config` and `log-format` → define it with `cmd.Flags()` | go-standards §6, §7; D80; Phase 3 design §6.2 | tricorder `persistflag` | ENFORCED | P3 |
| <a id="tr-printfstyle"></a>TR-printfstyle | Call that printf's analyzer classifies as a print or printf function, wrappers in any package included, whose signature fits (a final `...any`, after a string format for printf kinds); spread calls skipped. (1) A constant format containing `'%s'` or `"%s"` whose operand is a string, a `[]byte`, or has an `Error` or `String` method (`%q` prints other operands differently), outside `fmt.Sprintf` and `fmt.Appendf` (their output may feed SQL or a shell; D191), once per call, naming the first such form; `'%v'`/`"%v"` not reported. (2) A printf-kind call with operands whose format is a local variable whose one assignment is its declaration's constant string, or an unexported package-level variable declared with a constant string that no file of the package assigns, increments, ranges into or addresses, once per variable at its declaration → `const`; formats from parameters, fields, exported variables and calls not reported. (3) A string-literal format with no `%` and no operands, or the constant `"%v"` with one operand, in a call that is not Errorf-kind (C08) nor `fmt.Sprintf` (S1039, perfsprint), whose callee has a non-`f` sibling (`Printf` → `Print`, looked up on the receiver's type or in the callee's package) taking the callee's parameters without the format; a literal ending in `\n` only for `fmt` and `log` callees; callees with explicit type arguments skipped. `_test.go` files included. Known false positives (D153): a human-output call whose text is a protocol or another language's literal (`log.Printf("SET x='%s'", v)`); a wrapper sibling that formats differently from its `f` form; `"%v"` on a testing callee whose operand's text ends in `\n`; an unexported package-level format variable reassigned only in a `_test.go` file; suppress with `//nolint:tricorder // printfstyle: <why>` | GD#use-q, U#format-strings-outside-printf, GD#logging; D153, D191; Phase 5c addendum §5.1 | tricorder `printfstyle` | ENFORCED | P5 |
```

Replacement 2 of 2. Replace

```markdown
| UP-106 | Use `%q` rather than `'%s'` or `"\"%s\""` | GD#use-q | gocritic `sprintfQuotedString` — missing: `'%s'` and `\"%s\"` outside `fmt.Sprintf` (P5) | PARTIAL | P5 |
| UP-107 | Format strings are constants | U#format-strings-outside-printf | govet `printf`; staticcheck `SA1006` — missing: format held in a non-const variable (P5) | PARTIAL | P5 |
| UP-108 | Use the non-`f` variant when there's nothing to format | GD#logging | staticcheck `S1039`; perfsprint — missing: `Fprintf` with nothing to format (P5); the `Errorf` clause is C08 | PARTIAL | P5 |
```

with

```markdown
| UP-106 | Use `%q` rather than `'%s'` or `"\"%s\""` in output meant for humans | GD#use-q | gocritic `sprintfQuotedString`; tricorder `printfstyle` (`'%s'` and `"%s"` in human-output calls; `Sprintf`/`Appendf` output may feed SQL or shell, D191) | ENFORCED | P5 |
| UP-107 | A format string declared outside a literal is a `const` | U#format-strings-outside-printf | govet `printf`; staticcheck `SA1006`; tricorder `printfstyle` (could-be-const local and unexported package-level variables; formats from parameters, fields and calls are outside Uber's text) | ENFORCED | P5 |
| UP-108 | Use the non-`f` variant when there's nothing to format (Google's logging tip, applied to every printf-family call) | GD#logging | staticcheck `S1039`; perfsprint; tricorder `printfstyle` (callees with a non-`f` sibling; the `Errorf` clause is C08) | ENFORCED | P5 |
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
printfstyle: printfstyle.go:7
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

Create `e2e/testdata/current/printfstyle.go`:

```go
package fixture

import "log"

// printfstyleReady logs a fixed line with Printf; printfstyle wants log.Print.
func printfstyleReady() {
	log.Printf("ready")
}
```

In `e2e/testdata/upstream/up106/up106.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	return fmt.Sprintf("name is '%s'", name) // UP-106: '%s' instead of %q
```

with

```go
	return fmt.Sprintf("name is '%s'", name) // UP-106 not reported (D191): Sprintf output may feed SQL or shell (control)
```

Replacement 2 of 2. Replace

```go
	return fmt.Errorf("open \"%s\": %w", name, err) // UP-106: "\"%s\"" in a non-Sprintf call
}
```

with

```go
	return fmt.Errorf("open \"%s\": %w", name, err) // UP-106: "\"%s\"" in a non-Sprintf call
}

// Print prints the name in single quotes.
func Print(name string) {
	fmt.Printf("name is '%s'\n", name) // UP-106: '%s' in a human-output call
}
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -239,0 +240,4 @@ tricorder/optionstyle up083/up083.go:19
+tricorder/printfstyle up106/up106.go:18
+tricorder/printfstyle up106/up106.go:23
+tricorder/printfstyle up107/up107.go:8
+tricorder/printfstyle up108/up108.go:11
```

then `248 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy mkdir -p /tmp/go-tricorder-phase5c
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5c/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy bash /tmp/go-tricorder-phase5c/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c /tmp/go-tricorder-phase5c/churn-out printfstyle
```

Expected: `stormglass … printfstyle=15`, `fleet-cli … printfstyle=7`, `diyddns … printfstyle=6`. Addendum §5.1: 15/7/6, all clause 3a (UP-106 and UP-107 0/0/0).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy git add RULES.md analyzers/errstring/errstring.go analyzers/printfstyle/doc.go analyzers/printfstyle/printfstyle.go analyzers/printfstyle/printfstyle_test.go analyzers/printfstyle/testdata e2e/testdata/current/expected.txt e2e/testdata/current/printfstyle.go e2e/testdata/upstream/expected.txt e2e/testdata/upstream/up106/up106.go internal/printident/doc.go internal/printident/printident.go internal/printident/printident_test.go internal/printident/testdata internal/printident/verbs.go internal/printident/verbs_test.go tricorder.go
rtk proxy git commit -m "feat(printfstyle): report hand-quoted %s, could-be-const formats and needless f calls" -m "Phase 5c addendum §5.1 (UP-106, UP-107, UP-108; D191): in calls printident.Split accepts, a constant format holding a single- or double-quoted %s whose operand is a string, []byte, error or Stringer is reported outside fmt.Sprintf and fmt.Appendf; a format held in a local or unexported package-level variable that could be const is reported at the variable; a literal with nothing to format, or exactly %v with one operand, is reported when the callee has a non-f sibling, Errorf and fmt.Sprintf excepted. Calls are classified with printf.Result.Kind, with no tricorder fact (D191 amends D169)." -m "Shared helper (D170, D200b): internal/printident, with Split and Verbs; errstring's private format scanner moves into it as Verbs, gaining the # flag, and errstring calls it (behaviour unchanged). The upstream fixture up106 gains the Print case (its Printf on line 23) and line 8's comment marks the Sprintf control. RULES.md: TR-printfstyle; UP-106, UP-107 and UP-108 ENFORCED. The upstream golden gains printfstyle up106/up106.go:18 and :23, up107/up107.go:8 and up108/up108.go:11 (248 lines). Churn: stormglass 15, fleet-cli 7, diyddns 6." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(printfstyle): report hand-quoted %s, could-be-const formats and needless f calls`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 2: `ptrstringer` (addendum §5.2, D200; EG-D19), with `printident.TextMethod`

**Files:**
- Create: `analyzers/ptrstringer/doc.go`, `analyzers/ptrstringer/ptrstringer.go`, `analyzers/ptrstringer/ptrstringer_test.go`, `analyzers/ptrstringer/testdata/a/a.go`, `analyzers/ptrstringer/testdata/a/a_test.go`, `analyzers/ptrstringer/testdata/a/dep/dep.go`, `analyzers/ptrstringer/testdata/a/gen.go`, `analyzers/ptrstringer/testdata/a/go.mod`, `e2e/testdata/current/ptrstringer.go`
- Modify: `RULES.md`, `analyzers/printfstyle/printfstyle.go`, `e2e/testdata/current/expected.txt`, `internal/printident/doc.go`, `internal/printident/printident.go`, `internal/printident/printident_test.go`, `tricorder.go`

**Interfaces:**
- Consumes: `printident.Split`/`Verbs` (Task 1), `printf.Analyzer`, `constident.String`, `exprident.Print`, `scope.Files`.
- Produces: `printident.TextMethod(t types.Type) string` (`"Error"`, `"String"` or `""`, in fmt's order; Plan-level ruling 19); `ptrstringer.Analyzer` (`Requires: printf.Analyzer`).
  `printfstyle` calls `printident.TextMethod` in place of its private `textMethod`; its behaviour and churn are unchanged.

- [ ] **Step 1: Write the failing tests.** 

Create `analyzers/ptrstringer/ptrstringer_test.go`:

```go
package ptrstringer_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/ptrstringer"
)

func TestPtrstringer(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), ptrstringer.Analyzer, "./...")
}
```

Create `analyzers/ptrstringer/testdata/a/a.go`:

```go
package a

import (
	"fmt"
	"io"
	"log"
	"testing"

	"a/dep"
)

// ptrS, ptrE and both declare String or Error on the pointer only.
type ptrS struct{ n int }

func (p *ptrS) String() string { return fmt.Sprint(*p) }

type ptrE struct{ code int }

func (e *ptrE) Error() string { return fmt.Sprintf("code %v", *e) }

type both struct{}

func (*both) String() string { return "" }

func (*both) Error() string { return "" }

type box[T any] struct{ v T }

func (b *box[T]) String() string { return "" }

func warnf(format string, args ...any) { log.Printf(format, args...) }

// Reported: a value of such a type printed through Print kinds, through
// %s, %q, %x, %X (with or without #) and %v without #, by fmt, log,
// testing and wrappers.

func printed(w io.Writer, t *testing.T, s ptrS, e ptrE, b both, v dep.Version) {
	fmt.Println(s)               // want `^s is a ptrS value, but String is declared on \*ptrS, so fmt\.Println prints it without calling String; pass &s \(Effective Go: printing\)$`
	fmt.Println(ptrS{})          // want `^ptrS\{\} is a ptrS value, but String is declared on \*ptrS, so fmt\.Println prints it without calling String; pass a pointer to it \(Effective Go: printing\)$`
	fmt.Fprint(w, e)             // want `^e is a ptrE value, but Error is declared on \*ptrE, so fmt\.Fprint prints it without calling Error; pass &e`
	log.Print(b)                 // want `^b is a both value, but Error is declared on \*both, so log\.Print prints it without calling Error`
	t.Log(v)                     // want `^v is a a/dep\.Version value, but String is declared on \*a/dep\.Version, so t\.Log prints it`
	fmt.Printf("%s", s)          // want `^s is a ptrS value`
	fmt.Printf("%q", s)          // want `^s is a ptrS value`
	fmt.Printf("%x", s)          // want `^s is a ptrS value`
	fmt.Printf("%#X", s)         // want `^s is a ptrS value`
	fmt.Printf("%v", s)          // want `^s is a ptrS value, but String is declared on \*ptrS, so fmt\.Printf prints it`
	fmt.Printf("%+v", s)         // want `^s is a ptrS value`
	_ = fmt.Errorf("%v", e)      // want `^e is a ptrE value, but Error is declared on \*ptrE, so fmt\.Errorf prints it`
	fmt.Printf("%[1]s %[1]v", s) // want `^s is a ptrS value`
	warnf("%s", s)               // want `^s is a ptrS value, but String is declared on \*ptrS, so warnf prints it`
	fmt.Println(box[int]{})      // want `^box\[int\]\{\} is a box\[int\] value, but String is declared on \*box\[int\]`
	fmt.Printf("%d %s", 1, (s))  // want `^\(s\) is a ptrS value`
	aVeryLongLoggerVariableNameForThisTest := log.Default()
	aVeryLongLoggerVariableNameForThisTest.Println(s) // want `^s is a ptrS value, but String is declared on \*ptrS, so Println prints it`
}

// Not reported: pointers, value methods, other verbs and %#v, non-constant
// formats, Format methods, map, chan and func types, interfaces, nested
// operands, spread calls, and the type's own String, Error and Format.

type valS struct{}

func (valS) String() string { return "" }

type mixed struct{}

func (mixed) Error() string { return "" }

func (*mixed) String() string { return "" }

type formatter struct{}

func (*formatter) String() string { return "" }

func (*formatter) Format(f fmt.State, verb rune) {}

type valueFormat struct{}

func (*valueFormat) String() string { return "" }

func (valueFormat) Format(f fmt.State, verb rune) {}

type pmap map[string]int

func (m *pmap) String() string { return "" }

type pchan chan int

func (c *pchan) String() string { return "" }

type pfunc func()

func (f *pfunc) String() string { return "" }

type wrongSig struct{}

func (*wrongSig) String(n int) string { return "" }

type stringer interface{ String() string }

func notPrinted(s ptrS, ps *ptrS, format string, args []any, i stringer, m pmap, c pchan, f pfunc) {
	fmt.Println(ps)
	fmt.Println(&s)
	fmt.Println(valS{}, mixed{}, formatter{}, valueFormat{}, wrongSig{})
	fmt.Printf("%d %#v %T", s, s, s)
	fmt.Printf("%p", ps)
	fmt.Printf(format, s)
	fmt.Println(m, c, f, i)
	fmt.Println([]ptrS{s})
	fmt.Println(args...)
	_ = fmt.Sprint(struct{ ptrS }{s})
}

// Inside String or Error of the type, as in ptrS and ptrE above, printing
// the value without its method is how the method avoids recursing. Other
// methods, and other types' values, are still reported.
func (b *both) describe() string { return fmt.Sprint(*b) } // want `^\*b is a both value`

type wrapper struct{ s ptrS }

func (w *wrapper) String() string {
	return fmt.Sprint(w.s) // want `^w\.s is a ptrS value, but String is declared on \*ptrS, so fmt\.Sprint prints it without calling String; pass &w\.s`
}
```

Create `analyzers/ptrstringer/testdata/a/a_test.go`:

```go
package a

import "testing"

// Test files are checked.

func TestLog(t *testing.T) {
	var s ptrS
	t.Log(s) // want `^s is a ptrS value, but String is declared on \*ptrS, so t\.Log prints it without calling String; pass &s`
}
```

Create `analyzers/ptrstringer/testdata/a/dep/dep.go`:

```go
// Package dep declares a type whose String is on its pointer.
package dep

// Version is a semantic version.
type Version struct{ Major, Minor int }

// String prints the version.
func (v *Version) String() string { return "v" }
```

Create `analyzers/ptrstringer/testdata/a/gen.go`:

```go
// Code generated by hand for this test. DO NOT EDIT.

package a

import "fmt"

func generated(s ptrS) { fmt.Println(s) }
```

Create `analyzers/ptrstringer/testdata/a/go.mod`:

```
module a

go 1.27
```

In `internal/printident/printident_test.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"go/ast"
```

with

```go
	"go/ast"
	"go/parser"
	"go/token"
```

Replacement 2 of 2. Replace

```go
	})
}
```

with

```go
	})
}

func TestTextMethod(t *testing.T) {
	const src = `package p

type Value struct{}

func (Value) String() string { return "" }

type Ptr struct{}

func (*Ptr) String() string { return "" }

type Both struct{}

func (Both) String() string { return "" }

func (Both) Error() string { return "" }

type Arg struct{}

func (Arg) String(n int) string { return "" }

type Stringer interface{ String() string }
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := new(types.Config).Check("p", fset, []*ast.File{f}, nil)
	if err != nil {
		t.Fatal(err)
	}
	named := func(name string) types.Type { return pkg.Scope().Lookup(name).Type() }
	tests := []struct {
		name string
		t    types.Type
		want string
	}{
		{name: "value_method", t: named("Value"), want: "String"},
		{name: "pointer_method_on_the_value", t: named("Ptr"), want: ""},
		{name: "pointer_method_on_the_pointer", t: types.NewPointer(named("Ptr")), want: "String"},
		{name: "Error_before_String", t: named("Both"), want: "Error"},
		{name: "String_with_a_parameter", t: named("Arg"), want: ""},
		{name: "interface", t: named("Stringer"), want: "String"},
		{name: "error", t: types.Universe.Lookup("error").Type(), want: "Error"},
		{name: "string", t: types.Typ[types.String], want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := TextMethod(tt.t); got != tt.want {
				t.Errorf("TextMethod(%s) = %q, want %q", tt.t, got, tt.want)
			}
		})
	}
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy go test -count=1 ./internal/printident ./analyzers/ptrstringer
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/internal/printident [build failed]
FAIL	github.com/jacaudi/tricorder/analyzers/ptrstringer [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/ptrstringer: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c/analyzers/ptrstringer
# github.com/jacaudi/tricorder/internal/printident [github.com/jacaudi/tricorder/internal/printident.test]
internal/printident/printident_test.go:159:14: undefined: TextMethod
```

- [ ] **Step 3: Implement.** `printident.TextMethod` and its doc sentence, `printfstyle`'s switch to it, the analyzer and the `All()` line.

In `analyzers/printfstyle/printfstyle.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
	return textMethod(t, "Error") || textMethod(t, "String")
}

// textMethod reports whether t's method set has the method name() string.
func textMethod(t types.Type, name string) bool {
	sel := types.NewMethodSet(t).Lookup(nil, name)
	if sel == nil {
		return false
	}
	sig, ok := sel.Type().(*types.Signature)
	return ok && sig.Params().Len() == 0 && sig.Results().Len() == 1 &&
		types.Identical(sig.Results().At(0).Type(), types.Typ[types.String])
```

with

```go
	return printident.TextMethod(t) != ""
```

Create `analyzers/ptrstringer/doc.go`:

```go
// Package ptrstringer reports a value printed by fmt, log, testing or a
// printf wrapper whose String or Error method is declared only on its
// pointer type, so fmt prints the value's fields instead (Effective Go:
// printing; Phase 5c addendum §5.2).
//
// It checks the operands that fmt prints through those methods: every
// operand of a print-kind call, and, for a constant format, those of %s, %q,
// %x, %X and %v without #. It skips types with a Format method, types whose
// underlying type is a map, chan or func (refrecv reports their pointer
// receivers), and calls inside the type's own String, Error or Format
// method, where printing the value without its method avoids recursion.
// Operands nested in slices, maps or structs, and slog attributes, are not
// checked. It checks _test.go files too.
package ptrstringer
```

Create `analyzers/ptrstringer/ptrstringer.go`:

```go
package ptrstringer

import (
	"errors"
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/printf"

	"github.com/jacaudi/tricorder/internal/constident"
	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/printident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a value printed with fmt whose String or Error method is
// declared only on its pointer type.
var Analyzer = &analysis.Analyzer{
	Name:     "ptrstringer",
	Doc:      "reports a value printed by fmt, log, testing or a printf wrapper whose String or Error method is declared on its pointer type, so it prints without calling the method; pass a pointer (Effective Go: printing)",
	URL:      "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-ptrstringer",
	Requires: []*analysis.Analyzer{printf.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	res, ok := pass.ResultOf[printf.Analyzer].(*printf.Result)
	if !ok {
		return nil, errors.New("printf analyzer result missing")
	}
	info := pass.TypesInfo
	for _, f := range scope.Files(pass, true) {
		for _, decl := range f.Decls {
			own := ownType(info, decl)
			ast.Inspect(decl, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				if pc, ok := printident.Split(info, res, call); ok {
					for _, op := range printed(info, pc) {
						check(pass, call, pc.Fn, op, own)
					}
				}
				return true
			})
		}
	}
	return nil, nil
}

// ownType returns the type whose String, Error or Format method decl is, as
// its generic origin, or nil. Inside one, printing the type's value without
// the method is how the method avoids recursing.
func ownType(info *types.Info, decl ast.Decl) *types.Named {
	fn, ok := decl.(*ast.FuncDecl)
	if !ok || fn.Recv == nil {
		return nil
	}
	switch fn.Name.Name {
	case "String", "Error", "Format":
	default:
		return nil
	}
	obj, ok := info.Defs[fn.Name].(*types.Func)
	if !ok {
		return nil
	}
	t := obj.Signature().Recv().Type()
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return nil
	}
	return named.Origin()
}

// printed returns the operands of pc that fmt prints through a String or
// Error method: every operand of a print-kind call, or, for a constant
// format, each operand a %s, %q, %x or %X directive (with or without #) or a
// %v without # takes. Only %#v takes the GoStringer path instead
// (fmt/print.go:638).
func printed(info *types.Info, pc printident.Call) []ast.Expr {
	if pc.Kind == printf.KindPrint {
		return pc.Operands
	}
	format, ok := constident.String(info, pc.Format)
	if !ok {
		return nil
	}
	verbs, ok := printident.Verbs(format, len(pc.Operands))
	if !ok {
		return nil
	}
	var ops []ast.Expr
	seen := map[int]bool{}
	for _, v := range verbs {
		switch {
		case v.R == 's', v.R == 'q', v.R == 'x', v.R == 'X', v.R == 'v' && !v.Sharp:
			if !seen[v.Arg] {
				seen[v.Arg] = true
				ops = append(ops, pc.Operands[v.Arg])
			}
		}
	}
	return ops
}

// check reports op, an operand fn prints through its String or Error
// method, when its type T is named, not a pointer, interface, map, chan or
// func type, and not own, and only *T's method set has that method, with no
// Format method on T or *T.
func check(pass *analysis.Pass, call *ast.CallExpr, fn *types.Func, op ast.Expr, own *types.Named) {
	info := pass.TypesInfo
	named, ok := types.Unalias(info.TypeOf(op)).(*types.Named)
	if !ok || named.Origin() == own {
		return
	}
	switch named.Underlying().(type) {
	case *types.Interface, *types.Pointer, *types.Map, *types.Chan, *types.Signature:
		return
	}
	ptr := types.NewPointer(named)
	method := printident.TextMethod(ptr)
	if method == "" || printident.TextMethod(named) != "" || types.NewMethodSet(ptr).Lookup(nil, "Format") != nil {
		return
	}
	callee := exprident.Print(ast.Unparen(call.Fun))
	if callee == "…" {
		callee = fn.Name()
	}
	fix := "pass a pointer to it"
	if info.Types[op].Addressable() {
		fix = "pass &" + exprident.Print(op)
	}
	t := types.TypeString(named, types.RelativeTo(pass.Pkg))
	pass.Reportf(op.Pos(), "%s is a %s value, but %s is declared on *%s, so %s prints it without calling %s; %s (Effective Go: printing)",
		exprident.Print(op), t, method, t, callee, method, fix)
}
```

In `internal/printident/doc.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
// operands, and a format into the operand each directive takes.
```

with

```go
// operands, and a format into the operand each directive takes, and names
// the method fmt prints an operand through.
```

In `internal/printident/printident.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
	return ok && b.Info()&types.IsString != 0
}
```

with

```go
	return ok && b.Info()&types.IsString != 0
}

// TextMethod returns the method fmt prints a t value through when no
// Format method or %#v intervenes: "Error" or "String", checked in fmt's
// order, when t's method set has Error() string or String() string, else "".
func TextMethod(t types.Type) string {
	ms := types.NewMethodSet(t)
	for _, name := range []string{"Error", "String"} {
		sel := ms.Lookup(nil, name)
		if sel == nil {
			continue
		}
		sig, ok := sel.Type().(*types.Signature)
		if ok && sig.Params().Len() == 0 && sig.Results().Len() == 1 &&
			types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
			return name
		}
	}
	return ""
}
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/printfstyle"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/printfstyle"
	"github.com/jacaudi/tricorder/analyzers/ptrstringer"
```

Replacement 2 of 2. Replace

```go
		printfstyle.Analyzer,
```

with

```go
		printfstyle.Analyzer,
		ptrstringer.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy go test -count=1 ./internal/printident ./analyzers/ptrstringer ./analyzers/printfstyle
```

Expected:

```
ok  	github.com/jacaudi/tricorder/internal/printident
ok  	github.com/jacaudi/tricorder/analyzers/ptrstringer
ok  	github.com/jacaudi/tricorder/analyzers/printfstyle
```

- [ ] **Step 5: Add the `current/` case and the RULES.md rows.** 

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-printfstyle"></a>TR-printfstyle | Call that printf's analyzer classifies as a print or printf function, wrappers in any package included, whose signature fits (a final `...any`, after a string format for printf kinds); spread calls skipped. (1) A constant format containing `'%s'` or `"%s"` whose operand is a string, a `[]byte`, or has an `Error` or `String` method (`%q` prints other operands differently), outside `fmt.Sprintf` and `fmt.Appendf` (their output may feed SQL or a shell; D191), once per call, naming the first such form; `'%v'`/`"%v"` not reported. (2) A printf-kind call with operands whose format is a local variable whose one assignment is its declaration's constant string, or an unexported package-level variable declared with a constant string that no file of the package assigns, increments, ranges into or addresses, once per variable at its declaration → `const`; formats from parameters, fields, exported variables and calls not reported. (3) A string-literal format with no `%` and no operands, or the constant `"%v"` with one operand, in a call that is not Errorf-kind (C08) nor `fmt.Sprintf` (S1039, perfsprint), whose callee has a non-`f` sibling (`Printf` → `Print`, looked up on the receiver's type or in the callee's package) taking the callee's parameters without the format; a literal ending in `\n` only for `fmt` and `log` callees; callees with explicit type arguments skipped. `_test.go` files included. Known false positives (D153): a human-output call whose text is a protocol or another language's literal (`log.Printf("SET x='%s'", v)`); a wrapper sibling that formats differently from its `f` form; `"%v"` on a testing callee whose operand's text ends in `\n`; an unexported package-level format variable reassigned only in a `_test.go` file; suppress with `//nolint:tricorder // printfstyle: <why>` | GD#use-q, U#format-strings-outside-printf, GD#logging; D153, D191; Phase 5c addendum §5.1 | tricorder `printfstyle` | ENFORCED | P5 |
```

with

```markdown
| <a id="tr-printfstyle"></a>TR-printfstyle | Call that printf's analyzer classifies as a print or printf function, wrappers in any package included, whose signature fits (a final `...any`, after a string format for printf kinds); spread calls skipped. (1) A constant format containing `'%s'` or `"%s"` whose operand is a string, a `[]byte`, or has an `Error` or `String` method (`%q` prints other operands differently), outside `fmt.Sprintf` and `fmt.Appendf` (their output may feed SQL or a shell; D191), once per call, naming the first such form; `'%v'`/`"%v"` not reported. (2) A printf-kind call with operands whose format is a local variable whose one assignment is its declaration's constant string, or an unexported package-level variable declared with a constant string that no file of the package assigns, increments, ranges into or addresses, once per variable at its declaration → `const`; formats from parameters, fields, exported variables and calls not reported. (3) A string-literal format with no `%` and no operands, or the constant `"%v"` with one operand, in a call that is not Errorf-kind (C08) nor `fmt.Sprintf` (S1039, perfsprint), whose callee has a non-`f` sibling (`Printf` → `Print`, looked up on the receiver's type or in the callee's package) taking the callee's parameters without the format; a literal ending in `\n` only for `fmt` and `log` callees; callees with explicit type arguments skipped. `_test.go` files included. Known false positives (D153): a human-output call whose text is a protocol or another language's literal (`log.Printf("SET x='%s'", v)`); a wrapper sibling that formats differently from its `f` form; `"%v"` on a testing callee whose operand's text ends in `\n`; an unexported package-level format variable reassigned only in a `_test.go` file; suppress with `//nolint:tricorder // printfstyle: <why>` | GD#use-q, U#format-strings-outside-printf, GD#logging; D153, D191; Phase 5c addendum §5.1 | tricorder `printfstyle` | ENFORCED | P5 |
| <a id="tr-ptrstringer"></a>TR-ptrstringer | Operand of a call that printf's analyzer classifies as a print or printf function (`fmt`, `log`, `testing`, wrappers in any package) whose type is a named type `T`, not a pointer or interface, with `String() string` or `Error() string` only in `*T`'s method set and no `Format` on `T` or `*T`, when fmt prints it through that method: every operand of a print-kind call, or, with a constant format, the operand of `%s`, `%q`, `%x` or `%X` (with or without `#`) or `%v` without `#` → pass a pointer (`&x` when the operand is addressable); names `Error` when `*T` has both, as fmt checks it first. Non-constant formats, `%#v`, `%d`, `%T`, `%p` and other verbs, types whose underlying type is a map, chan or func (`refrecv` reports their pointer receivers), calls inside `T`'s own `String`, `Error` or `Format` method, operands nested in slices, maps or structs, and `slog` are not reported; `_test.go` files included | Effective Go #printing; D200; Phase 5c addendum §5.2 | tricorder `ptrstringer` | ENFORCED | P5 |
```

Replacement 2 of 2. Replace

```markdown
| EG-D19 | Value receiver for String | Effective Go #printing | GAP #6 | GAP | P5 |
```

with

```markdown
| EG-D19 | Values printed with fmt need `String`/`Error` on the value type (or are passed by pointer) | Effective Go #printing | tricorder `ptrstringer` | ENFORCED | P5 |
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
printfstyle: printfstyle.go:7
ptrstringer: ptrstringer.go:14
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

Create `e2e/testdata/current/ptrstringer.go`:

```go
package fixture

import "fmt"

// ptrstringerID declares String on its pointer only.
type ptrstringerID struct{ n int }

// String prints the ID.
func (id *ptrstringerID) String() string { return fmt.Sprint(id.n) }

// ptrstringerPrint prints an ID value, so fmt never calls String;
// ptrstringer wants a pointer.
func ptrstringerPrint(id ptrstringerID) {
	fmt.Println(id)
}
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then no diff output, then `248 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy mkdir -p /tmp/go-tricorder-phase5c
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5c/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy bash /tmp/go-tricorder-phase5c/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c /tmp/go-tricorder-phase5c/churn-out ptrstringer
```

Expected: `stormglass … ptrstringer=0`, `fleet-cli … ptrstringer=0`, `diyddns … ptrstringer=0`. Addendum §5.2: 0/0/0. `printfstyle` stays 15/7/6 after the `TextMethod` swap.

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy git add RULES.md analyzers/printfstyle/printfstyle.go analyzers/ptrstringer/doc.go analyzers/ptrstringer/ptrstringer.go analyzers/ptrstringer/ptrstringer_test.go analyzers/ptrstringer/testdata e2e/testdata/current/expected.txt e2e/testdata/current/ptrstringer.go internal/printident/doc.go internal/printident/printident.go internal/printident/printident_test.go tricorder.go
rtk proxy git commit -m "feat(ptrstringer): report values printed without the String or Error declared on their pointer" -m "Phase 5c addendum §5.2 (EG-D19; D200): an operand of a call printident.Split accepts, whose named non-pointer type T has neither String nor Error while *T has one and neither has Format, is reported when fmt prints it through that method: every operand of a print-kind call, or a constant-format operand taken by %s, %q, %x or %X (with or without #) or by %v without #. The message names Error when *T has both, and says pass &x when the operand is addressable." -m "Shared helper: printident.TextMethod, fmt's Error-before-String check, which printfstyle now calls in place of its private copy (Plan-level ruling 19). RULES.md: TR-ptrstringer and EG-D19 ENFORCED, its Rule cell reworded (D201). No upstream golden line (248 lines). Churn: stormglass 0, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(ptrstringer): report values printed without the String or Error declared on their pointer`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 3: `constbytes` (addendum §5.3, D200; UP-110)

**Files:**
- Create: `analyzers/constbytes/constbytes.go`, `analyzers/constbytes/constbytes_test.go`, `analyzers/constbytes/doc.go`, `analyzers/constbytes/testdata/a/a_test.go`, `analyzers/constbytes/testdata/a/gen.go`, `analyzers/constbytes/testdata/a/go.mod`, `analyzers/constbytes/testdata/a/ignored.go`, `analyzers/constbytes/testdata/a/reported.go`, `e2e/testdata/current/constbytes.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `typeutil.Callee`, `constident.String`, `exprident.Print`/`PartOf`, `objident.Builtin`, `scope.Files`.
- Produces: `constbytes.Analyzer`.

- [ ] **Step 1: Write the failing tests.** 

Create `analyzers/constbytes/constbytes_test.go`:

```go
package constbytes_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/constbytes"
)

func TestConstbytes(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), constbytes.Analyzer, "./...")
}
```

Create `analyzers/constbytes/testdata/a/a_test.go`:

```go
package a

import (
	"io"
	"testing"
)

// Test files are checked.
func TestWrite(t *testing.T) {
	for range 3 {
		io.Discard.Write([]byte("test")) // want `^\[\]byte\("test"\) allocates`
	}
}
```

Create `analyzers/constbytes/testdata/a/gen.go`:

```go
// Code generated by hand for the constbytes test. DO NOT EDIT.

package a

import "io"

// Generated files are not reported.
func generatedWrite(w io.Writer, n int) {
	for range n {
		w.Write([]byte("generated"))
	}
}
```

Create `analyzers/constbytes/testdata/a/go.mod`:

```
module a

go 1.27
```

Create `analyzers/constbytes/testdata/a/ignored.go`:

```go
package a

import (
	"bytes"
	"fmt"
	"io"
)

type named []byte

type buffer struct{ data []byte }

// Concrete functions and methods: the compiler zero-copies a conversion that
// does not escape. fmt.Println boxes its operand, a known miss.
func concrete(buf *bytes.Buffer, b []byte, dst []byte, n int) []byte {
	for range n {
		buf.Write([]byte("buffer"))
		if bytes.Equal(b, []byte("equal")) {
			continue
		}
		dst = append(dst, []byte("spread")...)
		fmt.Println([]byte("boxed"))
	}
	return dst
}

// A return runs once per call, not once per iteration.
func returned(n int) []byte {
	for i := range n {
		if i > 2 {
			return []byte("ret")
		}
	}
	return nil
}

func returnedCall(w io.Writer, n int) (int, error) {
	for i := range n {
		if i > 1 {
			return w.Write([]byte("ret call"))
		}
	}
	return 0, nil
}

// Outside a loop, or in a function literal the loop only creates.
func notLooped(w io.Writer, n int) {
	w.Write([]byte("once"))
	for range n {
		go func() { w.Write([]byte("goroutine")) }()
		defer func() { w.Write([]byte("deferred")) }()
	}
}

// The loop's header is not its body.
func loopHeader(w io.Writer, n int) {
	for i := 0; i < n; w.Write([]byte("post")) {
		i++
	}
	for range [][]byte{[]byte("range")} {
	}
}

// Not a []byte conversion of a constant string.
func notConst(w io.Writer, s string, n int) {
	for range n {
		w.Write([]byte(s))
		w.Write(named("named"))
		w.Write([]byte(string([]rune("runes"))))
	}
}

// A field, or an array element's field, of a value declared in the body,
// reached without a dereference: the struct or array is made again on every
// iteration on the stack (go1.27.2 go build -gcflags=-m: does not escape).
func loopLocalValue(n int) (c int) {
	for range n {
		var s sink
		s.last = []byte("field")
		var a [1]sink
		a[0].last = []byte("array")
		c += len(s.last) + len(a[0].last)
	}
	return c
}

// Variables declared in the body, the blank identifier, composite literals,
// builtins other than append, append's first argument, and a call through a
// function value no variable holds.
func local(get func() func([]byte), n int) (c int) {
	for range n {
		b := []byte("define")
		var v = []byte("var")
		var w []byte
		w = []byte("assign")
		_ = []byte("blank")
		x := buffer{data: []byte("literal")}
		c += copy(b, []byte("copy")) + len(v) + len(w) + len(x.data)
		b = append([]byte("first"), 'x')
		get()([]byte("result"))
	}
	return c
}
```

Create `analyzers/constbytes/testdata/a/reported.go`:

```go
package a

import "io"

const header = "header"

type sink struct {
	emit func([]byte)
	last []byte
	io.Writer
}

var (
	global  []byte
	publish func([]byte)
)

type raw = []byte

// An interface method: Uber's Bad example.
func ifaceWrite(w io.Writer, n int) {
	for range n {
		w.Write([]byte("Hello world")) // want `^\[\]byte\("Hello world"\) allocates a new slice on every iteration because it escapes; convert it once before the loop, and then every use shares one array, so no receiver may modify it \(Uber: avoid repeated string-to-byte conversions\)$`
	}
}

// A named constant, through parentheses, in a three-clause for, nested in an
// if.
func namedConst(w io.Writer, n int) error {
	for i := 0; i < n; i++ {
		if i > 0 {
			if _, err := w.Write(([]byte(header))); err != nil { // want `^\[\]byte\(header\) allocates a new slice on every iteration`
				return err
			}
		}
	}
	return nil
}

// A method expression of an interface, a method promoted from an embedded
// interface, and a method of a type parameter's constraint.
func ifaceForms[W io.Writer](s sink, w W, ws []io.Writer) {
	for _, x := range ws {
		io.Writer.Write(x, []byte("expr")) // want `^\[\]byte\("expr"\) allocates`
		s.Write([]byte("promoted"))        // want `^\[\]byte\("promoted"\) allocates`
		w.Write([]byte("typeparam"))       // want `^\[\]byte\("typeparam"\) allocates`
	}
}

// Func-typed parameters, locals, fields and package-level variables.
func funcValues(f func([]byte), s *sink, n int) {
	g := func(b []byte) { _ = b }
	for range n {
		f([]byte("param"))        // want `^\[\]byte\("param"\) allocates`
		g([]byte("local"))        // want `^\[\]byte\("local"\) allocates`
		s.emit([]byte("field"))   // want `^\[\]byte\("field"\) allocates`
		publish([]byte("global")) // want `^\[\]byte\("global"\) allocates`
	}
}

// Stores: a field, a package-level variable, map and slice elements, a
// variable declared before the loop, and a range variable, which the compiler
// also places outside the loop body.
func stores(s *sink, m map[int][]byte, xs [][]byte, rows [][]byte) int {
	var last []byte
	for i := range xs {
		s.last = []byte("field")  // want `^\[\]byte\("field"\) allocates`
		global = []byte("global") // want `^\[\]byte\("global"\) allocates`
		m[i] = []byte("map")      // want `^\[\]byte\("map"\) allocates`
		xs[i] = []byte("slice")   // want `^\[\]byte\("slice"\) allocates`
		last = []byte("outer")    // want `^\[\]byte\("outer"\) allocates`
	}
	for _, row := range rows {
		row = []byte("range") // want `^\[\]byte\("range"\) allocates`
		_ = row
	}
	return len(last)
}

// An element of append, and a channel send.
func appendSend(out [][]byte, ch chan<- []byte, n int) [][]byte {
	for range n {
		out = append(out, []byte("a"), []byte("b")) // want `^\[\]byte\("a"\) allocates` `^\[\]byte\("b"\) allocates`
		ch <- []byte("sent")                        // want `^\[\]byte\("sent"\) allocates`
	}
	return out
}

// A loop inside a function literal counts for a conversion in that literal.
func inLiteral(w io.Writer, n int) func() {
	return func() {
		for range n {
			w.Write([]byte("literal")) // want `^\[\]byte\("literal"\) allocates`
		}
	}
}

// An alias of []byte is []byte; a long constant prints as an ellipsis.
func aliased(w io.Writer, n int) {
	for range n {
		w.Write(raw("alias"))                                                  // want `^\[\]byte\("alias"\) allocates`
		w.Write([]byte("a constant much longer than forty characters in all")) // want `^\[\]byte\(…\) allocates`
	}
}

// Map and slice element stores, and stores through a pointer, escape even
// when the map, slice or pointer is declared in the body (go1.27.2 go build
// -gcflags=-m: escapes to heap); so does a store into a call result.
func loopLocalContainer(get func() *sink, n int) (c int) {
	for range n {
		m := map[int][]byte{}
		m[0] = []byte("map") // want `^\[\]byte\("map"\) allocates`
		s := make([][]byte, 1)
		s[0] = []byte("slice") // want `^\[\]byte\("slice"\) allocates`
		p := &sink{}
		p.last = []byte("pointer")  // want `^\[\]byte\("pointer"\) allocates`
		get().last = []byte("call") // want `^\[\]byte\("call"\) allocates`
		c += len(m) + len(s) + len(p.last)
	}
	return c
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy go test -count=1 ./analyzers/constbytes
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/analyzers/constbytes [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/constbytes: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c/analyzers/constbytes
```

- [ ] **Step 3: Implement.** The analyzer and the `All()` line.

Create `analyzers/constbytes/constbytes.go`:

```go
package constbytes

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/constident"
	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a []byte conversion of a constant string that escapes on
// every iteration of a loop.
var Analyzer = &analysis.Analyzer{
	Name: "constbytes",
	Doc:  "reports a []byte conversion of a constant string in a loop whose result escapes, so it allocates on every iteration; convert it once before the loop (Uber: avoid repeated string-to-byte conversions)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-constbytes",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	for _, f := range scope.Files(pass, true) {
		ast.PreorderStack(f, nil, func(n ast.Node, stack []ast.Node) bool {
			conv, ok := n.(*ast.CallExpr)
			if !ok || !constConversion(info, conv) {
				return true
			}
			if body := loopBody(conv, stack); body != nil && escapes(info, conv, stack, body) {
				pass.Reportf(conv.Pos(), "[]byte(%s) allocates a new slice on every iteration because it escapes; convert it once before the loop, and then every use shares one array, so no receiver may modify it (Uber: avoid repeated string-to-byte conversions)", exprident.Print(conv.Args[0]))
			}
			return true
		})
	}
	return nil, nil
}

// constConversion reports whether call converts a constant string to []byte,
// written as []byte or an alias of it. A named byte-slice type is not []byte.
func constConversion(info *types.Info, call *ast.CallExpr) bool {
	tv := info.Types[call.Fun]
	if !tv.IsType() || len(call.Args) != 1 {
		return false
	}
	s, ok := types.Unalias(tv.Type).(*types.Slice)
	if !ok || !types.Identical(s.Elem(), types.Typ[types.Byte]) {
		return false
	}
	_, ok = constident.String(info, call.Args[0])
	return ok
}

// loopBody returns the body of the innermost for or range statement whose
// body holds conv, whose ancestors are stack, or nil when a function literal
// or a return statement comes first: a literal's body runs on its own terms,
// and a return runs once per call, not once per iteration.
func loopBody(conv ast.Node, stack []ast.Node) *ast.BlockStmt {
	child := conv
	for _, n := range slices.Backward(stack) {
		switch n := n.(type) {
		case *ast.FuncLit, *ast.ReturnStmt:
			return nil
		case *ast.ForStmt:
			if child == n.Body {
				return n.Body
			}
		case *ast.RangeStmt:
			if child == n.Body {
				return n.Body
			}
		}
		child = n
	}
	return nil
}

// escapes reports whether conv, in the loop body body, escapes on each
// iteration by a shape the syntax shows: an argument of a call through an
// interface method or a function variable, a store that outlives the
// iteration, an element of append, or a channel send.
func escapes(info *types.Info, conv *ast.CallExpr, stack []ast.Node, body *ast.BlockStmt) bool {
	var e ast.Expr = conv
	i := len(stack) - 1
	for ; i > 0; i-- {
		paren, ok := stack[i].(*ast.ParenExpr)
		if !ok {
			break
		}
		e = paren
	}
	switch p := stack[i].(type) {
	case *ast.CallExpr:
		return escapingArg(info, p, slices.Index(p.Args, e))
	case *ast.AssignStmt:
		k := slices.Index(p.Rhs, e)
		return p.Tok == token.ASSIGN && k >= 0 && len(p.Lhs) == len(p.Rhs) && outlives(info, p.Lhs[k], body)
	case *ast.SendStmt:
		return p.Value == e
	}
	return false
}

// escapingArg reports whether call's argument k escapes: an element of
// append, not its spread final argument, or any argument of a call through an
// interface method (a type parameter's included) or through a variable,
// field or parameter of func type. A concrete callee is trusted not to keep
// it.
func escapingArg(info *types.Info, call *ast.CallExpr, k int) bool {
	if k < 0 {
		return false // the callee itself, as in []byte("x")[0]
	}
	if objident.Builtin(info, call, "append") {
		return k > 0 && (!call.Ellipsis.IsValid() || k < len(call.Args)-1)
	}
	switch callee := typeutil.Callee(info, call).(type) {
	case *types.Func:
		recv := callee.Signature().Recv()
		return recv != nil && types.IsInterface(recv.Type())
	case *types.Var:
		return true
	}
	return false
}

// outlives reports whether lhs, assigned in the loop body body, holds its
// value past the iteration: a variable declared outside body; a map or slice
// element; or a field (any selector, so a qualified package-level variable
// too) unless it is part of a variable declared in body, reached without a
// dereference (exprident.PartOf). That struct or array is made again on the
// stack on every iteration (go build -gcflags=-m: does not escape); an element
// store or a store through a pointer escapes wherever its root is declared.
func outlives(info *types.Info, lhs ast.Expr, body *ast.BlockStmt) bool {
	switch l := ast.Unparen(lhs).(type) {
	case *ast.Ident:
		v, ok := info.Uses[l].(*types.Var) // none for _
		return ok && outside(v, body)
	case *ast.SelectorExpr:
		return !exprident.PartOf(info, l, func(r ast.Expr) bool {
			id, ok := r.(*ast.Ident)
			if !ok {
				return false
			}
			v, ok := info.Uses[id].(*types.Var)
			return ok && !outside(v, body)
		})
	case *ast.IndexExpr:
		switch info.TypeOf(l.X).Underlying().(type) {
		case *types.Map, *types.Slice:
			return true
		}
	}
	return false
}

// outside reports whether v is package-level or declared before body. A range
// or for-loop variable is declared before body, and the compiler moves a
// value assigned to it to the heap too.
func outside(v *types.Var, body *ast.BlockStmt) bool {
	return v.Parent() == v.Pkg().Scope() || v.Pos() < body.Lbrace
}
```

Create `analyzers/constbytes/doc.go`:

```go
// Package constbytes reports a []byte conversion of a constant string, in a
// for or range body, whose result escapes, so it allocates a new slice on
// every iteration (Uber: avoid repeated string-to-byte conversions; Phase 5c
// addendum §5.3).
//
// The compiler moves an escaping conversion to the heap and shares the
// string's bytes for one that does not escape and is not modified, so only
// the shapes that escape in the syntax are reported: an argument of a call
// through an interface method or a func-typed variable, field or parameter; a
// store to a package-level variable, a variable declared before the loop body,
// a map or slice element, or a field, except a field of a struct or array
// declared in the loop body and reached without a dereference, which stays on
// the stack; an element of append; a channel send. A conversion in a return
// runs once per call, and a function literal's body is checked only against
// loops inside the literal.
//
// Known false positives (D153), each suppressed with
// //nolint:tricorder // constbytes: <why>:
//   - an interface call the compiler devirtualizes;
//   - a func variable bound to a concrete closure (diyddns hub_test.go:105).
//
// A concrete callee that stores or boxes its argument, such as fmt.Println,
// is a known miss.
package constbytes
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/cobravar"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/cobravar"
	"github.com/jacaudi/tricorder/analyzers/constbytes"
```

Replacement 2 of 2. Replace

```go
		cobravar.Analyzer,
```

with

```go
		cobravar.Analyzer,
		constbytes.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy go test -count=1 ./analyzers/constbytes
```

Expected:

```
ok  	github.com/jacaudi/tricorder/analyzers/constbytes
```

- [ ] **Step 5: Add the `current/` case, the golden line(s) and the RULES.md rows.** 

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-cobravar"></a>TR-cobravar | Package-level `cobra.Command` / `*cobra.Command` var → build it in a `newXxxCmd()` constructor | go-standards §6; Phase 3 design §5.1 | tricorder `cobravar` | ENFORCED | P3 |
```

with

```markdown
| <a id="tr-cobravar"></a>TR-cobravar | Package-level `cobra.Command` / `*cobra.Command` var → build it in a `newXxxCmd()` constructor | go-standards §6; Phase 3 design §5.1 | tricorder `cobravar` | ENFORCED | P3 |
| <a id="tr-constbytes"></a>TR-constbytes | `[]byte(c)` with `c` a constant string (`[]byte` or an alias of it; a named byte-slice type is not matched) in the body of a `for` or `range` statement of the same function (a conversion in a function literal counts only for a loop inside the literal), whose result escapes syntactically on every iteration: an argument of a call through an interface method (a type parameter's included) or a func-typed variable, field or parameter; assigned to a package-level variable, a variable declared before the loop body (range and `for` variables included), a map or slice element, or a field, except a field of a struct or array declared in the loop body and reached without a dereference (it stays on the stack); an element (not spread) of `append`; sent on a channel → convert it once before the loop (every use then shares one array, so no receiver may modify it). Arguments of concrete functions and methods (`bytes.Equal`, `(*bytes.Buffer).Write`, `append(dst, b...)`) and a conversion in a `return` are not reported; `_test.go` files included. Known false positives (D153): an interface call the compiler devirtualizes; a func variable bound to a concrete closure (diyddns `hub_test.go:105`); suppress with `//nolint:tricorder // constbytes: <why>`. Known miss: a concrete callee that stores or boxes its argument (`fmt.Println`) | U#avoid-repeated-string-to-byte-conversions; D200; Phase 5c addendum §5.3 | tricorder `constbytes` | ENFORCED | P5 |
```

Replacement 2 of 2. Replace

```markdown
| UP-110 | Don't repeat `[]byte("const")` conversions in loops | U#avoid-repeated-string-to-byte-conversions | — (`[]byte("const")` inside loops) | GAP | P5 |
```

with

```markdown
| UP-110 | Don't repeat `[]byte("const")` conversions in hot loops | U#avoid-repeated-string-to-byte-conversions | tricorder `constbytes` (conversions that escape syntactically; a concrete callee that stores or boxes its argument is a known miss) | ENFORCED | P5 |
```

Create `e2e/testdata/current/constbytes.go`:

```go
package fixture

import "io"

// constbytesRepeat converts the header on every iteration; constbytes wants
// it converted once before the loop.
func constbytesRepeat(w io.Writer, n int) error {
	for range n {
		if _, err := w.Write([]byte("header")); err != nil {
			return err
		}
	}
	return nil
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
constbytes: constbytes.go:9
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
printfstyle: printfstyle.go:7
ptrstringer: ptrstringer.go:14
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
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -214,0 +215 @@ tricorder/cobractx up054/cmd/up054.go:15
+tricorder/constbytes up110/up110.go:9
```

then `249 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy mkdir -p /tmp/go-tricorder-phase5c
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5c/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy bash /tmp/go-tricorder-phase5c/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c /tmp/go-tricorder-phase5c/churn-out constbytes
```

Expected: `stormglass … constbytes=0`, `fleet-cli … constbytes=0`, `diyddns … constbytes=1`. Addendum §5.3: 0/0/1, diyddns `internal/server/feed/hub_test.go:105` (a call through a func variable, §5.3's known false positive).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy git add RULES.md analyzers/constbytes/constbytes.go analyzers/constbytes/constbytes_test.go analyzers/constbytes/doc.go analyzers/constbytes/testdata e2e/testdata/current/constbytes.go e2e/testdata/current/expected.txt e2e/testdata/upstream/expected.txt tricorder.go
rtk proxy git commit -m "feat(constbytes): report a constant []byte conversion that escapes inside a loop" -m "Phase 5c addendum §5.3 (UP-110; D200): a []byte conversion of a constant string in a for or range body of the same function is reported when its result escapes on each iteration: an argument of an interface-method or func-value call, a store to a field, a package-level variable, a map or slice element or a variable declared outside the body, an append element, or a channel send. Concrete callees and returns are left alone." -m "Plan-level ruling 34: a field or array-element store reached without a dereference from a variable declared in the loop body is not reported, since it is stack-allocated per iteration. RULES.md: TR-constbytes and UP-110 ENFORCED. The upstream golden gains constbytes up110/up110.go:9 (249 lines). Churn: stormglass 0, fleet-cli 0, diyddns 1 (hub_test.go:105, the addendum's known false positive)." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(constbytes): report a constant []byte conversion that escapes inside a loop`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 4: `blankvar` (addendum §5.4, D200; UP-72, EG-B3)

**Files:**
- Create: `analyzers/blankvar/blankvar.go`, `analyzers/blankvar/blankvar_test.go`, `analyzers/blankvar/doc.go`, `analyzers/blankvar/testdata/a/a_test.go`, `analyzers/blankvar/testdata/a/assert.go`, `analyzers/blankvar/testdata/a/gen.go`, `analyzers/blankvar/testdata/a/go.mod`, `analyzers/blankvar/testdata/a/placeholder.go`, `analyzers/blankvar/testdata/a/types.go`, `e2e/testdata/current/blankvar.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `exprident.Print`, `scope.Files`.
- Produces: `blankvar.Analyzer`.

- [ ] **Step 1: Write the failing tests.** 

Create `analyzers/blankvar/blankvar_test.go`:

```go
package blankvar_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/blankvar"
)

func TestBlankvar(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), blankvar.Analyzer, "./...")
}
```

Create `analyzers/blankvar/testdata/a/a_test.go`:

```go
package a

import "testing"

// Test files are checked.
func TestPlaceholder(t *testing.T) {
	got := 1
	_ = got // want `^_ = got is a placeholder`
}
```

Create `analyzers/blankvar/testdata/a/assert.go`:

```go
package a

import (
	"bytes"
	"errors"
	"fmt"
	"io"
)

// Assertions that build a value.

var _ fmt.Stringer = &Handler{} // want `^interface assertion builds a \*Handler value; use the zero value \(\*Handler\)\(nil\) \(Uber: verify interface compliance\)$`

var (
	_ fmt.Stringer = &Handler{Name: "h"} // want `^interface assertion builds a \*Handler value; use the zero value \(\*Handler\)\(nil\)`
	_ fmt.Stringer = new(Handler)        // want `^interface assertion builds a \*Handler value; use the zero value \(\*Handler\)\(nil\)`
	_ fmt.Stringer = &Box[int]{}         // want `^interface assertion builds a \*Box\[int\] value; use the zero value \(\*Box\[int\]\)\(nil\)`
	_ io.Reader    = bytes.NewReader(nil) // want `^interface assertion builds a \*bytes\.Reader value; use the zero value \(\*bytes\.Reader\)\(nil\)`
	_ Stringer     = &Handler{}          // want `^interface assertion builds a \*Handler value`
)

// Non-empty composite literals and calls, one per zero-value message.
var (
	_ fmt.Stringer = Value{Name: "v"}   // want `^interface assertion builds a Value value; use the zero value Value\{\}`
	_ fmt.Stringer = pair{1, 2}         // want `^interface assertion builds a pair value; use the zero value pair\{\}`
	_ fmt.Stringer = set{"a": true}     // want `^interface assertion builds a set value; use the zero value set\(nil\)`
	_ fmt.Stringer = list{1}            // want `^interface assertion builds a list value; use the zero value list\(nil\)`
	_ fmt.Stringer = makeFn()           // want `^interface assertion builds a fn value; use the zero value fn\(nil\)`
	_ fmt.Stringer = make(ch)           // want `^interface assertion builds a ch value; use the zero value ch\(nil\)`
	_ fmt.Stringer = defaultLevel()     // want `^interface assertion builds a level value; use the zero value level\(0\)`
	_ fmt.Stringer = parse("red")       // want `^interface assertion builds a color value; use the zero value color\(""\)`
	_ fmt.Stringer = (newFlag())        // want `^interface assertion builds a flag value; use the zero value flag\(false\)`
)

// An assertion in a function is reported too.
func local() {
	var _ fmt.Stringer = &Handler{} // want `^interface assertion builds a \*Handler value`
}

// Zero values, conversions, identifiers and calls returning an interface.
var (
	_ fmt.Stringer = (*Handler)(nil)
	_ fmt.Stringer = Value{}
	_ fmt.Stringer = pair{}
	_ fmt.Stringer = set(nil)
	_ fmt.Stringer = list(nil)
	_ fmt.Stringer = fn(nil)
	_ fmt.Stringer = ch(nil)
	_ fmt.Stringer = level(0)
	_ fmt.Stringer = color("")
	_ fmt.Stringer = flag(false)
	_ fmt.Stringer = level(2)
	_ fmt.Stringer = handler
	_ error        = errors.New("e")
	_ Handler      = Handler{Name: "not an interface"}
)

var handler = &Handler{}

var named fmt.Stringer = &Handler{}

// A type parameter is not an interface type.
func generic[T interface {
	~struct{ Name string }
	fmt.Stringer
}]() {
	var _ T = T{Name: "t"}
	var _ T = zero[T]()
}
```

Create `analyzers/blankvar/testdata/a/gen.go`:

```go
// Code generated by hand for the blankvar test. DO NOT EDIT.

package a

import "fmt"

// Generated files are not reported.
var _ fmt.Stringer = &Handler{}

var _ = fmt.Println

func generated() {
	x := 1
	_ = x
}
```

Create `analyzers/blankvar/testdata/a/go.mod`:

```
module a

go 1.27
```

Create `analyzers/blankvar/testdata/a/placeholder.go`:

```go
package a

import (
	"fmt"
	"io"
	"strings"
)

const size = 4

var counter int

// Package-level placeholders.

var _ = fmt.Printf // want `^var _ = fmt\.Printf is a placeholder that silences the compiler; use fmt\.Printf or delete it \(Effective Go: the blank identifier\)$`

var _ io.Reader // want `^var _ io\.Reader is a placeholder that silences the compiler; use io\.Reader or delete it \(Effective Go: the blank identifier\)$`

var (
	_ = (strings.ToUpper) // want `^var _ = strings\.ToUpper is a placeholder`
	_ = counter           // want `^var _ = counter is a placeholder`
	_ Handler             // want `^var _ Handler is a placeholder`
)

// A side effect, and array-length and index assertions.
var (
	_ = fmt.Sprint("init")
	_ [size - 4]struct{}
	_ = [1]struct{}{}[size-4]
)

// A local variable silenced in a function, a range variable included.
func silenced() {
	x := 1
	_ = x // want `^_ = x is a placeholder that silences the compiler; use x or delete it \(Effective Go: the blank identifier\)$`
	for i := range 3 {
		_ = (i) // want `^_ = i is a placeholder`
	}
	func() {
		y := x
		_ = y // want `^_ = y is a placeholder`
	}()
}

type service struct{ name string }

// Parameters, results and receivers are left unused on purpose; package-level
// variables, fields, constants, indexes, receives and calls are not locals;
// two blanks, and a var in a function, are not the shape.
func (s *service) kept(p int, xs []int, ch chan int) (r int) {
	_ = s
	_ = p
	_ = r
	_ = counter
	_ = s.name
	_ = size
	_ = xs[0]
	_ = <-ch
	_ = fmt.Sprint(p)
	a, b := 1, 2
	_, _ = a, b
	var _ = a
	var _ io.Writer
	return 0
}
```

Create `analyzers/blankvar/testdata/a/types.go`:

```go
package a

import "fmt"

// Types that satisfy fmt.Stringer, one per zero-value form.

type Handler struct{ Name string }

func (h *Handler) String() string { return h.Name }

type Value struct{ Name string }

func (v Value) String() string { return v.Name }

type Box[T any] struct{ v T }

func (b *Box[T]) String() string { return fmt.Sprint(b.v) }

type pair [2]int

func (p pair) String() string { return "pair" }

type set map[string]bool

func (s set) String() string { return "set" }

type list []int

func (l list) String() string { return "list" }

type fn func() string

func (f fn) String() string { return f() }

type ch chan int

func (c ch) String() string { return "ch" }

type level int

func (l level) String() string { return "level" }

type color string

func (c color) String() string { return string(c) }

type flag bool

func (f flag) String() string { return "flag" }

type Stringer = fmt.Stringer

func makeFn() fn         { return func() string { return "" } }
func defaultLevel() level { return 1 }
func parse(s string) color { return color(s) }
func newFlag() flag       { return true }
func zero[T any]() (t T)  { return t }
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy go test -count=1 ./analyzers/blankvar
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/analyzers/blankvar [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/blankvar: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c/analyzers/blankvar
```

- [ ] **Step 3: Implement.** The analyzer and the `All()` line.

Create `analyzers/blankvar/blankvar.go`:

```go
package blankvar

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports an interface assertion that builds a value, and a blank
// placeholder that silences the compiler.
var Analyzer = &analysis.Analyzer{
	Name: "blankvar",
	Doc:  "reports an interface assertion var _ I = v that builds a value instead of using the zero value (Uber: verify interface compliance), and a var _ = x, var _ T or _ = x placeholder that silences the compiler (Effective Go: the blank identifier)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-blankvar",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		for _, decl := range f.Decls {
			if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == token.VAR {
				for _, spec := range gd.Specs {
					if vs, ok := spec.(*ast.ValueSpec); ok {
						placeholder(pass, vs)
					}
				}
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.ValueSpec:
				assertion(pass, n)
			case *ast.AssignStmt:
				silencer(pass, n)
			}
			return true
		})
	}
	return nil, nil
}

// assertion reports vs when it is var _ I = v, at any level, with I an
// interface type and v a value it builds (builds).
func assertion(pass *analysis.Pass, vs *ast.ValueSpec) {
	info := pass.TypesInfo
	if !blank(vs) || vs.Type == nil || len(vs.Values) != 1 || !builds(info, vs.Values[0]) {
		return
	}
	iface := info.TypeOf(vs.Type)
	if _, param := types.Unalias(iface).(*types.TypeParam); param || !types.IsInterface(iface) {
		return
	}
	t := info.TypeOf(vs.Values[0])
	name := types.TypeString(t, types.RelativeTo(pass.Pkg))
	pass.Reportf(vs.Pos(), "interface assertion builds a %s value; use the zero value %s (Uber: verify interface compliance)", name, zero(t, name))
}

// builds reports whether v builds a value rather than naming a zero value:
// &T{…}, a non-empty composite literal, or a call that is not a conversion
// and returns a value that is not an interface (new(T) among them).
func builds(info *types.Info, v ast.Expr) bool {
	switch v := ast.Unparen(v).(type) {
	case *ast.UnaryExpr:
		_, lit := ast.Unparen(v.X).(*ast.CompositeLit)
		return v.Op == token.AND && lit
	case *ast.CompositeLit:
		return len(v.Elts) > 0
	case *ast.CallExpr:
		return !info.Types[v.Fun].IsType() && !types.IsInterface(info.TypeOf(v))
	}
	return false
}

// zero returns the zero value of t, printed as name, written as Uber's
// examples write it: (*E)(nil) for a pointer to E, T{} for a struct or array,
// T(0), T("") or T(false) for a numeric, string or bool type, and T(nil)
// otherwise.
func zero(t types.Type, name string) string {
	if _, ok := types.Unalias(t).(*types.Pointer); ok {
		return "(" + name + ")(nil)"
	}
	switch u := t.Underlying().(type) {
	case *types.Struct, *types.Array:
		return name + "{}"
	case *types.Basic:
		switch {
		case u.Info()&types.IsNumeric != 0:
			return name + "(0)"
		case u.Info()&types.IsString != 0:
			return name + `("")`
		case u.Info()&types.IsBoolean != 0:
			return name + "(false)"
		}
	}
	return name + "(nil)"
}

// placeholder reports vs, a package-level spec, when it is var _ = x with x
// an identifier or selector, or var _ T with no value and T not an array
// type: an array length can assert a constant relation (var _ [N-M]struct{}).
func placeholder(pass *analysis.Pass, vs *ast.ValueSpec) {
	if !blank(vs) {
		return
	}
	switch {
	case vs.Type == nil && len(vs.Values) == 1:
		x := ast.Unparen(vs.Values[0])
		switch x.(type) {
		case *ast.Ident, *ast.SelectorExpr:
			report(pass, vs, "var _ = "+exprident.Print(x), x)
		}
	case vs.Type != nil && len(vs.Values) == 0:
		if _, array := pass.TypesInfo.TypeOf(vs.Type).Underlying().(*types.Array); !array {
			report(pass, vs, "var _ "+exprident.Print(vs.Type), vs.Type)
		}
	}
}

// silencer reports as when it is _ = x with x a local variable. A parameter,
// result or receiver is not one: _ = p marks it unused on purpose.
func silencer(pass *analysis.Pass, as *ast.AssignStmt) {
	if as.Tok != token.ASSIGN || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
		return
	}
	lhs, ok := as.Lhs[0].(*ast.Ident)
	x, isIdent := ast.Unparen(as.Rhs[0]).(*ast.Ident)
	if !ok || lhs.Name != "_" || !isIdent {
		return
	}
	if v, ok := pass.TypesInfo.Uses[x].(*types.Var); ok && v.Kind() == types.LocalVar {
		report(pass, as, "_ = "+x.Name, x)
	}
}

func report(pass *analysis.Pass, at ast.Node, form string, x ast.Expr) {
	pass.Reportf(at.Pos(), "%s is a placeholder that silences the compiler; use %s or delete it (Effective Go: the blank identifier)", form, exprident.Print(x))
}

// blank reports whether vs declares the one name _.
func blank(vs *ast.ValueSpec) bool {
	return len(vs.Names) == 1 && vs.Names[0].Name == "_"
}
```

Create `analyzers/blankvar/doc.go`:

```go
// Package blankvar reports two uses of the blank identifier: an interface
// assertion var _ I = v whose v builds a value where the zero value of its
// type would do (Uber: verify interface compliance), and a placeholder that
// silences the compiler, var _ = x, var _ T or _ = x (Effective Go: the blank
// identifier; Phase 5c addendum §5.4).
//
// An assertion is reported, at any level, when v is &T{…}, a non-empty
// composite literal, or a call that is not a conversion and returns a value
// that is not an interface, new(T) included; nil, conversions and T{} are
// zero-value forms. A placeholder is a package-level var _ = x of an
// identifier or selector, a package-level var _ T with no value, or, in a
// function, _ = x of a local variable. Not placeholders: var _ = f(), which
// runs f; var _ T of an array type, which can assert a constant relation in
// its length; _ = x[i], a bounds-check hint; and _ = p of a parameter, result
// or receiver, which marks it unused on purpose.
package blankvar
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/benchloop"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/benchloop"
	"github.com/jacaudi/tricorder/analyzers/blankvar"
```

Replacement 2 of 2. Replace

```go
		benchloop.Analyzer,
```

with

```go
		benchloop.Analyzer,
		blankvar.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy go test -count=1 ./analyzers/blankvar
```

Expected:

```
ok  	github.com/jacaudi/tricorder/analyzers/blankvar
```

- [ ] **Step 5: Add the `current/` case, the golden line(s) and the RULES.md rows.** 

In `RULES.md`, make these 3 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 3. Replace

```markdown
| <a id="tr-benchloop"></a>TR-benchloop | Suggest `for b.Loop()` over a `b.N` loop (no auto-fix) | modern-go-guidelines Go 1.24; D7, D142; design §6.9; Phase 4 design §7.2 | tricorder `benchloop` | ENFORCED | P1 |
```

with

```markdown
| <a id="tr-benchloop"></a>TR-benchloop | Suggest `for b.Loop()` over a `b.N` loop (no auto-fix) | modern-go-guidelines Go 1.24; D7, D142; design §6.9; Phase 4 design §7.2 | tricorder `benchloop` | ENFORCED | P1 |
| <a id="tr-blankvar"></a>TR-blankvar | Interface assertion `var _ I = v` (at any level; `I` an interface type, not a type parameter) whose `v` builds a value: `&T{…}`, `new(T)`, a non-empty composite literal, or a call that is not a conversion and returns a non-interface value → the zero value (`(*T)(nil)`, `T{}`, `T(nil)`, `T(0)`, `T("")` or `T(false)`, by `v`'s type); `nil`, conversions and `T{}` are not reported. Debug placeholder that silences the compiler: a package-level `var _ = x` with `x` an identifier or selector, a package-level `var _ T` with no value, or a function-scope `_ = x` of a local variable → use `x` or delete it. Not reported: `var _ = f()` (a side effect), `var _ T` of an array type (an array-length assertion), `_ = x[i]` (a bounds-check hint), `_ = p` of a parameter, result or receiver (it marks `p` unused on purpose), and specs or assignments with more than one name; `_test.go` files included | U#verify-interface-compliance, Effective Go #blank_unused; D200; Phase 5c addendum §5.4 | tricorder `blankvar` | ENFORCED | P5 |
```

Replacement 2 of 3. Replace

```markdown
| EG-B3 | Delete debug placeholders | Effective Go #blank_unused | GAP #8 | GAP | P5 |
```

with

```markdown
| EG-B3 | Delete debug placeholders | Effective Go #blank_unused | tricorder `blankvar` | ENFORCED | P5 |
```

Replacement 3 of 3. Replace

```markdown
| UP-72 | Interface assertion `var _ I = (*T)(nil)` uses a zero-value RHS | U#verify-interface-compliance | — (zero-value RHS in `var _ I = …`) | GAP | P5 |
```

with

```markdown
| UP-72 | Interface assertion `var _ I = (*T)(nil)` uses a zero-value RHS | U#verify-interface-compliance | tricorder `blankvar` | ENFORCED | P5 |
```

Create `e2e/testdata/current/blankvar.go`:

```go
package fixture

import "fmt"

// blankvarHandler names a handler.
type blankvarHandler struct{ name string }

func (h *blankvarHandler) String() string { return h.name }

// The assertion builds a value; blankvar wants (*blankvarHandler)(nil).
var _ fmt.Stringer = &blankvarHandler{}
```

Replace the whole of `e2e/testdata/current/expected.txt` with:

```
appendclone: appendclone.go:5
assertreuse: assertreuse_test.go:12
benchloop: gated_test.go:12
benchloop: gated_test.go:6
blankvar: blankvar.go:11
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
constbytes: constbytes.go:9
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
printfstyle: printfstyle.go:7
ptrstringer: ptrstringer.go:14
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
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -211,0 +212 @@ thelper up118/up118_test.go:7
+tricorder/blankvar up072/up072.go:14
```

then `250 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy mkdir -p /tmp/go-tricorder-phase5c
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5c/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy bash /tmp/go-tricorder-phase5c/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c /tmp/go-tricorder-phase5c/churn-out blankvar
```

Expected: `stormglass … blankvar=0`, `fleet-cli … blankvar=0`, `diyddns … blankvar=0`. Addendum §5.4: 0/0/0.

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy git add RULES.md analyzers/blankvar/blankvar.go analyzers/blankvar/blankvar_test.go analyzers/blankvar/doc.go analyzers/blankvar/testdata e2e/testdata/current/blankvar.go e2e/testdata/current/expected.txt e2e/testdata/upstream/expected.txt tricorder.go
rtk proxy git commit -m "feat(blankvar): report value-building interface assertions and blank placeholders" -m "Phase 5c addendum §5.4 (UP-72, EG-B3; D200): var _ I = rhs, with I an interface, is reported when rhs builds a value (the address of a composite literal, new(T), a non-empty composite literal, or a call that is not a conversion and returns no interface), naming the zero-value form to use; a package-level var _ = x or var _ T (array types excepted) and a function-scope _ = x of a local variable are reported as placeholders. Parameters, side-effect calls and constant-index bounds hints are left alone." -m "RULES.md: TR-blankvar; UP-72 and EG-B3 ENFORCED. The upstream golden gains blankvar up072/up072.go:14 (250 lines). Churn: stormglass 0, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(blankvar): report value-building interface assertions and blank placeholders`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 5: `initstyle` (addendum §5.5, D199; EG-D8, EG-D3, UP-85, UP-86), with the two incidental suppressions

**Files:**
- Create: `analyzers/initstyle/doc.go`, `analyzers/initstyle/initstyle.go`, `analyzers/initstyle/initstyle_test.go`, `analyzers/initstyle/testdata/a/a_test.go`, `analyzers/initstyle/testdata/a/fill.go`, `analyzers/initstyle/testdata/a/gen.go`, `analyzers/initstyle/testdata/a/go.mod`, `analyzers/initstyle/testdata/a/new.go`, `analyzers/initstyle/testdata/a/var.go`, `analyzers/initstyle/testdata/a/zero.go`, `e2e/testdata/current/initstyle.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `e2e/testdata/upstream/up083/up083.go`, `e2e/testdata/upstream/up100/up100.go`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `stmtident.Lists`/`Mentions`/`IsVar`, `objident.Builtin`, `exprident.Print`, `scope.Files`.
- Produces: `initstyle.Analyzer`.

- [ ] **Step 1: Write the failing tests.** 

Create `analyzers/initstyle/initstyle_test.go`:

```go
package initstyle_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/initstyle"
)

func TestInitstyle(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), initstyle.Analyzer, "./...")
}
```

Create `analyzers/initstyle/testdata/a/a_test.go`:

```go
package a

import "testing"

// Test files are checked.
func TestOrigin(t *testing.T) {
	p := point{} // want `^p := point\{\} spells out the zero value`
	if p != origin() {
		t.Fatal("not the origin")
	}
}
```

Create `analyzers/initstyle/testdata/a/fill.go`:

```go
package a

// EG-D3: new(T) or &T{} filled field by field.

type config struct {
	name string
	port int
	inner
}

type inner struct{ debug bool }

func fillNew() *config {
	c := new(config) // want `^c is built with new\(config\) and then filled field by field; set the fields in one composite literal \(Effective Go: composite literals\)$`
	c.name = "x"
	c.port = 8080
	return c
}

func fillLit() *config {
	c := &config{} // want `^c is built with &config\{\} and then filled field by field; set the fields in one composite literal \(Effective Go: composite literals\)$`
	c.name = "x"
	return c
}

func fillVarNew() *config {
	var c = new(config) // want `^c is built with new\(config\) and then filled field by field`
	c.port = 1
	return c
}

func fillVarLit() *config {
	var c = &config{} // want `^c is built with &config\{\} and then filled field by field`
	c.port = 1
	return c
}

type pair[T any] struct{ a, b T }

func fillGeneric() *pair[int] {
	p := new(pair[int]) // want `^p is built with new\(pair\[int\]\) and then filled field by field`
	p.a = 1
	return p
}

type node struct {
	val  int
	next *node
}

// The assignments before one whose right-hand side names the variable still
// fold into the literal.
func selfAfter() *node {
	n := new(node) // want `^n is built with new\(node\) and then filled field by field`
	n.val = 1
	n.next = n
	return n
}

func inCase(k int) *config {
	switch k {
	case 1:
		c := new(config) // want `^c is built with new\(config\)`
		c.port = k
		return c
	}
	return nil
}

// Not reported.

func selfFirst() *node {
	n := new(node)
	n.next = n
	n.val = 1
	return n
}

func selfInClosure() *node {
	n := new(node)
	n.val = func() int { return n.val }()
	return n
}

func promoted() *config {
	c := new(config)
	c.debug = true // promoted from inner: a composite literal cannot key it
	return c
}

func throughField() *config {
	c := new(config)
	c.inner.debug = true
	return c
}

func notDirectlyFollowed() *config {
	c := new(config)
	println()
	c.name = "x"
	return c
}

func nonEmpty() *config {
	c := &config{name: "x"}
	c.port = 1
	return c
}

func notStruct() *int {
	p := new(int)
	*p = 1
	return p
}

func groupedFill() *config {
	var (
		c = new(config)
	)
	c.name = "x"
	return c
}

func typedFill() *config {
	var c *config = new(config)
	c.name = "x"
	return c
}

func opAssign() *config {
	c := new(config)
	c.port += 1
	return c
}

// Protobuf messages declare ProtoReflect, on *T as generated code does, or on T.
type message struct{ id int }

func (*message) ProtoReflect() {}

type valueMessage struct{ id int }

func (valueMessage) ProtoReflect() {}

func proto() (*message, *valueMessage) {
	m := new(message)
	m.id = 1
	v := &valueMessage{}
	v.id = 2
	return m, v
}
```

Create `analyzers/initstyle/testdata/a/gen.go`:

```go
// Code generated by hand for the initstyle test. DO NOT EDIT.

package a

// Generated files are not checked.
func generated() point {
	var p = point{}
	return p
}
```

Create `analyzers/initstyle/testdata/a/go.mod`:

```
module a

go 1.27
```

Create `analyzers/initstyle/testdata/a/new.go`:

```go
package a

// EG-D8: new of a slice, map or chan type.

type names []string

func newSlice() *[]int {
	return new([]int) // want `^new\(\[\]int\) returns a pointer to a nil slice; use make\(\[\]int, …\), which returns the slice itself, not a pointer to it \(Effective Go: allocation with make\)$`
}

func newMap() *map[string]int {
	return new(map[string]int) // want `^new\(map\[string\]int\) returns a pointer to a nil map; use make\(map\[string\]int, …\), which returns the map itself, not a pointer to it \(Effective Go: allocation with make\)$`
}

func newChan() *<-chan int {
	return new(<-chan int) // want `^new\(<-chan int\) returns a pointer to a nil chan; use make\(<-chan int, …\), which returns the chan itself`
}

// A named type counts by its underlying type.
func newNamed() *names {
	return new(names) // want `^new\(names\) returns a pointer to a nil slice; use make\(names, …\)`
}

// Package-level expressions are checked too.
var global = new([]string) // want `^new\(\[\]string\) returns a pointer to a nil slice`

// Not reported: Go 1.26 new(expr) with a slice value, other types, and a type
// parameter, whose underlying type is its constraint interface.
func notReported() {
	_ = new([]int{1})
	_ = new(int)
	_ = new([2]int)
	_ = new(*[]int)
	_ = new(struct{ n int })
}

func generic[S ~[]int]() *S {
	return new(S)
}
```

Create `analyzers/initstyle/testdata/a/var.go`:

```go
package a

import "strings"

// UP-85: an ungrouped var x = v inside a function.

func count() int {
	var n = 5 // want `^var n = 5 inside a function; use n := 5 \(Uber: local variable declarations\)$`
	return n
}

func inClosure() func() int {
	return func() int {
		var s = "abc" // want `^var s = "abc" inside a function; use s := "abc" \(Uber: local variable declarations\)$`
		return len(s)
	}
}

func inClause(k int) int {
	switch k {
	case 1:
		var m = map[string]int{} // want `^var m = map\[string\]int\{\} inside a function; use m := map\[string\]int\{\}`
		return len(m)
	}
	return 0
}

// A new call that fills nothing is a plain initializer.
func newAlone() *config {
	var c = new(config) // want `^var c = new\(config\) inside a function; use c := new\(config\)`
	return c
}

func long() string {
	var line = strings.Repeat("abcdefghij", 3) + strings.ToUpper("klmnopqrst") // want `^var line = … inside a function; use line := … \(Uber: local variable declarations\)$`
	return line
}

// Not reported.

var packageLevel = 5

func addressed() *int {
	var p = 30 // newval's domain
	return &p
}

func addressedInClosure() func() *int {
	var p = 30
	return func() *int { return &(p) }
}

func grouped() int {
	var (
		a = 1
		b = 2
	)
	var (
		c = 3
	)
	return a + b + c
}

func multiName() int {
	var a, b = 1, 2
	return a + b
}

func typedVar() int {
	var a int = 1
	return a
}

func noInit() int {
	var a int
	return a
}

func blank() {
	var _ = strings.ToUpper("x")
}

// An empty slice literal is left to revive enforce-slice-style, which asks
// for a nil slice (var s []int) on the same line.
func emptySlice() []int {
	var s = []int{}
	return s
}

// Each declaration gets one diagnostic: these are EG-D8's and UP-86's.
func otherClauses() (*[]int, point) {
	var s = new([]int) // want `^new\(\[\]int\) returns a pointer to a nil slice`
	var p = point{}    // want `^var p = point\{\} spells out the zero value`
	return s, p
}
```

Create `analyzers/initstyle/testdata/a/zero.go`:

```go
package a

// UP-86: an empty struct or array literal for a zero value.

type point struct{ x, y int }

func origin() point {
	p := point{} // want `^p := point\{\} spells out the zero value; declare var p point \(Uber: use var for zero-value structs\)$`
	return p
}

func originVar() point {
	var p = point{} // want `^var p = point\{\} spells out the zero value; declare var p point \(Uber: use var for zero-value structs\)$`
	return p
}

func array() [3]int {
	a := [3]int{} // want `^a := \[3\]int\{\} spells out the zero value; declare var a \[3\]int`
	return a
}

func anonymous() struct{} {
	s := struct{}{} // want `^s := struct\{\}\{\} spells out the zero value; declare var s struct\{\}`
	return s
}

func genericZero() pair[string] {
	p := pair[string]{} // want `^p := pair\[string\]\{\} spells out the zero value; declare var p pair\[string\]`
	return p
}

func inLoop(n int) {
	for range n {
		p := point{} // want `^p := point\{\} spells out the zero value`
		_ = p
	}
}

// Not reported.

var zero = point{}

func notReportedZero() {
	m := map[string]int{}
	s := []int{}
	p := point{x: 1}
	e := [...]int{} // var e [...]int does not compile
	p1, p2 := point{}, point{}
	var t point = point{}
	var (
		g = point{}
	)
	if q := (point{}); q.x == 0 {
		_ = q
	}
	_, _, _, _, _, _, _, _ = m, s, p, e, p1, p2, t, g
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy go test -count=1 ./analyzers/initstyle
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/analyzers/initstyle [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/initstyle: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c/analyzers/initstyle
```

- [ ] **Step 3: Implement.** The analyzer and the `All()` line.

Create `analyzers/initstyle/doc.go`:

```go
// Package initstyle reports declarations that Effective Go and Uber write
// another way (Effective Go: allocation with make, composite literals; Uber:
// local variable declarations, use var for zero-value structs; Phase 5c
// addendum §5.5): new of a slice, map or chan type; new(T) or &T{} filled
// field by field; var x = v inside a function; and x := T{} for a zero
// struct or array.
//
// Grouped var ( … ) blocks, multi-name declarations and typed declarations
// are not reported. x := T{} is not reported for an empty map literal, and
// empty slice literals, var s = []T{} included, are left to revive
// enforce-slice-style, which asks for a nil slice. Protobuf messages, which
// declare ProtoReflect, are filled field by field as Google best practices
// show.
package initstyle
```

Create `analyzers/initstyle/initstyle.go`:

```go
package initstyle

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
)

// Analyzer reports new of a slice, map or chan type, a struct built empty
// and then filled field by field, var x = v inside a function, and x := T{}
// for a zero struct or array.
var Analyzer = &analysis.Analyzer{
	Name: "initstyle",
	Doc:  "reports new([]T), new(T) or &T{} filled field by field, var x = v in a function, and x := T{} for a zero value; use make, a composite literal, := and var x T (Effective Go: allocation with make, composite literals; Uber: local variable declarations)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-initstyle",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if kind := madeKind(info, call); kind != "" {
					t := exprident.Print(call.Args[0])
					pass.Reportf(call.Pos(), "new(%s) returns a pointer to a nil %s; use make(%s, …), which returns the %s itself, not a pointer to it (Effective Go: allocation with make)", t, kind, t, kind)
				}
			}
			return true
		})
		addressed := addressedVars(info, f)
		// Statement lists exist only in function bodies, so every declaration
		// found here is inside a function.
		stmtident.Lists(f, func(list []ast.Stmt) {
			for i := range list {
				check(pass, list, i, addressed)
			}
		})
	}
	return nil, nil
}

// madeKind returns "slice", "map" or "chan" when call is the builtin new with
// a type argument of that underlying type, which make builds instead. A Go
// 1.26 new(expr) takes a value, not a type, and a type parameter's
// underlying type is its constraint interface.
func madeKind(info *types.Info, call *ast.CallExpr) string {
	if !objident.Builtin(info, call, "new") || len(call.Args) != 1 {
		return ""
	}
	tv := info.Types[call.Args[0]]
	if !tv.IsType() {
		return ""
	}
	switch tv.Type.Underlying().(type) {
	case *types.Slice:
		return "slice"
	case *types.Map:
		return "map"
	case *types.Chan:
		return "chan"
	}
	return ""
}

// addressedVars returns the variables that are the operand of & in f. A local
// variable is visible only inside its function, so this is also the set for
// any one function of f.
func addressedVars(info *types.Info, f *ast.File) map[types.Object]bool {
	addressed := map[types.Object]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if u, ok := n.(*ast.UnaryExpr); ok && u.Op == token.AND {
			if id, ok := ast.Unparen(u.X).(*ast.Ident); ok {
				addressed[info.Uses[id]] = true
			}
		}
		return true
	})
	return addressed
}

// decl is a single-variable declaration x := v, or an ungrouped untyped
// var x = v.
type decl struct {
	id    *ast.Ident
	value ast.Expr
	isVar bool
}

// single matches x := v and var x = v with one name and no type, outside a
// var ( … ) group. A blank x is skipped: _ := v does not compile, and no
// _.f = e can follow.
func single(stmt ast.Stmt) (decl, bool) {
	var d decl
	switch s := stmt.(type) {
	case *ast.AssignStmt:
		if s.Tok != token.DEFINE || len(s.Lhs) != 1 || len(s.Rhs) != 1 {
			return decl{}, false
		}
		id, ok := s.Lhs[0].(*ast.Ident)
		if !ok {
			return decl{}, false
		}
		d = decl{id: id, value: s.Rhs[0]}
	case *ast.DeclStmt:
		gd, ok := s.Decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR || gd.Lparen.IsValid() || len(gd.Specs) != 1 {
			return decl{}, false
		}
		vs, ok := gd.Specs[0].(*ast.ValueSpec)
		if !ok || len(vs.Names) != 1 || len(vs.Values) != 1 || vs.Type != nil {
			return decl{}, false
		}
		d = decl{id: vs.Names[0], value: vs.Values[0], isVar: true}
	default:
		return decl{}, false
	}
	return d, d.id.Name != "_"
}

// check reports list[i] when it is a declaration of addendum §5.5's clause 2,
// 4 or 3, tried in that order, so each declaration gets one diagnostic.
func check(pass *analysis.Pass, list []ast.Stmt, i int, addressed map[types.Object]bool) {
	info := pass.TypesInfo
	d, ok := single(list[i])
	if !ok {
		return
	}
	obj := info.Defs[d.id]
	if obj == nil {
		return
	}
	if filled(info, d.value, obj, list[i+1:]) {
		pass.Reportf(list[i].Pos(), "%s is built with %s and then filled field by field; set the fields in one composite literal (Effective Go: composite literals)", d.id.Name, exprident.Print(d.value))
		return
	}
	if lit := zeroLiteral(info, d.value); lit != nil {
		form := d.id.Name + " :="
		if d.isVar {
			form = "var " + d.id.Name + " ="
		}
		t := exprident.Print(lit.Type)
		pass.Reportf(list[i].Pos(), "%s %s{} spells out the zero value; declare var %s %s (Uber: use var for zero-value structs)", form, t, d.id.Name, t)
		return
	}
	if d.isVar && !addressed[obj] && !madeNew(info, d.value) && !emptySlice(info, d.value) {
		v := exprident.Print(d.value)
		pass.Reportf(list[i].Pos(), "var %s = %s inside a function; use %s := %s (Uber: local variable declarations)", d.id.Name, v, d.id.Name, v)
	}
}

// madeNew reports whether e is a new call that madeKind reports.
func madeNew(info *types.Info, e ast.Expr) bool {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	return ok && madeKind(info, call) != ""
}

// emptySlice reports whether e is a slice composite literal with no
// elements. revive enforce-slice-style (enabled, nil) reports var s = []T{}
// and asks for var s []T, so := advice would contradict it (D153).
func emptySlice(info *types.Info, e ast.Expr) bool {
	lit, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok || len(lit.Elts) != 0 {
		return false
	}
	_, ok = info.TypeOf(lit).Underlying().(*types.Slice)
	return ok
}

// filled reports whether value is new(T) or an empty &T{}, T a struct that is
// not a protobuf message, and the next statement, rest[0], is an assignment
// v.f = e to a field declared directly in T (a promoted field cannot be keyed
// in a composite literal) whose e does not name v. The assignments that
// follow it fold into the literal up to the first that does not qualify, so
// only the first decides.
func filled(info *types.Info, value ast.Expr, v types.Object, rest []ast.Stmt) bool {
	t := builtStruct(info, value)
	if t == nil || len(rest) == 0 || protoMessage(t) {
		return false
	}
	as, ok := rest[0].(*ast.AssignStmt)
	if !ok || as.Tok != token.ASSIGN || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
		return false
	}
	sel, ok := as.Lhs[0].(*ast.SelectorExpr)
	if !ok || !stmtident.IsVar(info, sel.X, v) {
		return false
	}
	field := info.Selections[sel]
	return field != nil && field.Kind() == types.FieldVal && len(field.Index()) == 1 && !stmtident.Mentions(info, as.Rhs[0], v)
}

// builtStruct returns T when e is new(T) or &T{} with no elements, and T's
// underlying type is a struct.
func builtStruct(info *types.Info, e ast.Expr) types.Type {
	var t types.Type
	switch e := ast.Unparen(e).(type) {
	case *ast.CallExpr:
		if objident.Builtin(info, e, "new") && len(e.Args) == 1 && info.Types[e.Args[0]].IsType() {
			t = info.Types[e.Args[0]].Type
		}
	case *ast.UnaryExpr:
		if lit, ok := ast.Unparen(e.X).(*ast.CompositeLit); ok && e.Op == token.AND && len(lit.Elts) == 0 {
			t = info.TypeOf(lit)
		}
	}
	if t == nil {
		return nil
	}
	if _, ok := t.Underlying().(*types.Struct); !ok {
		return nil
	}
	return t
}

// protoMessage reports whether t or *t has a ProtoReflect method, as every
// generated protobuf message has on *t.
func protoMessage(t types.Type) bool {
	obj, _, _ := types.LookupFieldOrMethod(types.NewPointer(t), false, nil, "ProtoReflect")
	_, ok := obj.(*types.Func)
	return ok
}

// zeroLiteral returns e, through parentheses, when it is a composite literal
// with no elements whose type is a struct or array. [...]T{} is skipped:
// var x [...]T does not compile.
func zeroLiteral(info *types.Info, e ast.Expr) *ast.CompositeLit {
	lit, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok || len(lit.Elts) != 0 || lit.Type == nil {
		return nil
	}
	if arr, ok := lit.Type.(*ast.ArrayType); ok {
		if _, dots := arr.Len.(*ast.Ellipsis); dots {
			return nil
		}
	}
	switch info.TypeOf(lit).Underlying().(type) {
	case *types.Struct, *types.Array:
		return lit
	}
	return nil
}
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/inband"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/inband"
	"github.com/jacaudi/tricorder/analyzers/initstyle"
```

Replacement 2 of 2. Replace

```go
		inband.Analyzer,
```

with

```go
		inband.Analyzer,
		initstyle.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy go test -count=1 ./analyzers/initstyle
```

Expected:

```
ok  	github.com/jacaudi/tricorder/analyzers/initstyle
```

- [ ] **Step 5: Add the `current/` case, the two incidental suppressions, the golden lines and the RULES.md rows.** 

In `RULES.md`, make these 4 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 4. Replace

```markdown
| <a id="tr-inband"></a>TR-inband | `-1` or `""` returned as the one integer or string result, at the top level of an `if e != nil` (`e` implementing `error`) or `if !ok` body; comparator-shaped functions and `_test.go` files skipped | CRC#in-band-errors, GD#in-band-errors; D153, D173, D184; Phase 5 design §6.9 | tricorder `inband` | ENFORCED | P5 |
```

with

```markdown
| <a id="tr-inband"></a>TR-inband | `-1` or `""` returned as the one integer or string result, at the top level of an `if e != nil` (`e` implementing `error`) or `if !ok` body; comparator-shaped functions and `_test.go` files skipped | CRC#in-band-errors, GD#in-band-errors; D153, D173, D184; Phase 5 design §6.9 | tricorder `inband` | ENFORCED | P5 |
| <a id="tr-initstyle"></a>TR-initstyle | `new(T)` with a slice, map or chan type argument (a Go 1.26 `new(expr)` value is not one) → `make`; `p := new(T)`, `p := &T{}`, `var p = new(T)` or `var p = &T{}` (`T` a struct) directly followed by `p.f = <expr>` to a field declared directly in `T` (not promoted) whose right-hand side does not name `p` → one composite literal, protobuf messages (`ProtoReflect` on `T` or `*T`) skipped; an ungrouped single-name untyped `var x = v` in a function → `x := v`, unless `x` is the operand of `&` in the function (`newval`'s domain) or `v` is an empty slice literal (left to revive `enforce-slice-style`, which asks for a nil slice); a single-name `x := T{}` or `var x = T{}` with an empty struct or array literal → `var x T` (`[...]T{}` skipped). One diagnostic per declaration, tried in that order. Grouped `var ( … )` blocks, multi-name, typed and blank declarations, `x := T{}` with an empty map literal, and empty slice literals (revive `enforce-slice-style` reports them) are not reported; `_test.go` files included | Effective Go #allocation_make, Effective Go #composite_literals, U#local-variable-declarations, GB#initialization, U#use-var-for-zero-value-structs, GB#declaring-variables-with-zero-values; D199; Phase 5c addendum §5.5 | tricorder `initstyle` | ENFORCED | P5 |
```

Replacement 2 of 4. Replace

```markdown
| EG-D3 | Composite literal over `new` + assignments | Effective Go #composite_literals | GAP #9 | GAP | P5 |
```

with

```markdown
| EG-D3 | Composite literal over `new` + assignments | Effective Go #composite_literals | tricorder `initstyle` (protobuf messages excepted) | ENFORCED | P5 |
```

Replacement 3 of 4. Replace

```markdown
| EG-D8 | `make` only for slice/map/chan; no `new([]T)` | Effective Go #allocation_make | Only QF1011 fired (`data.go:36`) | GAP | P5 |
```

with

```markdown
| EG-D8 | `make` for slices, maps and channels; `new([]T)` is rarely useful | Effective Go #allocation_make | tricorder `initstyle` | ENFORCED | P5 |
```

Replacement 4 of 4. Replace

```markdown
| UP-85 | `:=` for explicit non-zero initialization in funcs | U#local-variable-declarations, GB#initialization | — (`var x = v` inside a func; `gofumpt` not added, D50) | GAP | P5 |
| UP-86 | Zero values via `var x T`, not `x := T{}` / `[]T{}` (JSON `[]` exception) | CRC#declaring-empty-slices, U#use-var-for-zero-value-structs, GB#declaring-variables-with-zero-values, GD#nil-slices | revive `enforce-slice-style` — missing: `x := T{}` for structs (P5) | PARTIAL | P5 |
```

with

```markdown
| UP-85 | `:=` for explicit non-zero initialization in funcs (grouped `var ( … )` blocks excepted) | U#local-variable-declarations, GB#initialization | tricorder `initstyle` | ENFORCED | P5 |
| UP-86 | Zero values via `var x T`, not `x := T{}` / `[]T{}` (JSON `[]` exception) | CRC#declaring-empty-slices, U#use-var-for-zero-value-structs, GB#declaring-variables-with-zero-values, GD#nil-slices | revive `enforce-slice-style`; tricorder `initstyle` (structs and arrays) | ENFORCED | P5 |
```

Replace the whole of `e2e/testdata/current/expected.txt` with:

```
appendclone: appendclone.go:5
assertreuse: assertreuse_test.go:12
benchloop: gated_test.go:12
benchloop: gated_test.go:6
blankvar: blankvar.go:11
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
constbytes: constbytes.go:9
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
initstyle: initstyle.go:9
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
printfstyle: printfstyle.go:7
ptrstringer: ptrstringer.go:14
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

Create `e2e/testdata/current/initstyle.go`:

```go
package fixture

// initstylePoint is a coordinate.
type initstylePoint struct{ x, y int }

// initstyleOrigin spells out a zero struct with an empty literal; initstyle
// wants var p initstylePoint.
func initstyleOrigin() initstylePoint {
	p := initstylePoint{}
	return p
}
```

In `e2e/testdata/upstream/up083/up083.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
	s := settings{}
```

with

```go
	s := settings{} //nolint:tricorder // initstyle: incidental, not UP-86 evidence
```

In `e2e/testdata/upstream/up100/up100.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
	b := strings.Builder{}
```

with

```go
	b := strings.Builder{} //nolint:tricorder // initstyle: incidental, not UP-86 evidence
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -230,0 +231,2 @@ tricorder/inband up040/up040.go:22
+tricorder/initstyle up085/up085.go:6
+tricorder/initstyle up086/up086.go:11
```

then `252 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy mkdir -p /tmp/go-tricorder-phase5c
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5c/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy bash /tmp/go-tricorder-phase5c/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c /tmp/go-tricorder-phase5c/churn-out initstyle
```

Expected: `stormglass … initstyle=2`, `fleet-cli … initstyle=0`, `diyddns … initstyle=5`. Addendum §5.5: 2/0/5, all UP-86 struct zero literals (EG-D8, EG-D3 and UP-85 0/0/0).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy git add RULES.md analyzers/initstyle/doc.go analyzers/initstyle/initstyle.go analyzers/initstyle/initstyle_test.go analyzers/initstyle/testdata e2e/testdata/current/expected.txt e2e/testdata/current/initstyle.go e2e/testdata/upstream/expected.txt e2e/testdata/upstream/up083/up083.go e2e/testdata/upstream/up100/up100.go tricorder.go
rtk proxy git commit -m "feat(initstyle): report new of a slice, map or chan type, field-by-field fills and local declaration style" -m "Phase 5c addendum §5.5 (EG-D8, EG-D3, UP-85, UP-86; D199): new(T) with a slice, map or chan type is reported with make; p := new(T) or an empty &T{} followed directly by direct-field assignments that do not name p is reported (protobuf messages excepted); an ungrouped single-name var x = v in a function is reported unless x has its address taken, its value is an empty struct, array or slice literal, or another clause reports it; x := T{} or var x = T{} with an empty struct or array literal is reported with var x T." -m "Plan-level ruling 52: empty slice literals are left to revive enforce-slice-style. The upstream fixtures up083:25 and up100:51 carry the predicted incidental suppressions (addendum §6.2). RULES.md: TR-initstyle; EG-D8, EG-D3, UP-85 and UP-86 ENFORCED. The upstream golden gains initstyle up085/up085.go:6 and up086/up086.go:11 (252 lines). Churn: stormglass 2, fleet-cli 0, diyddns 5." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(initstyle): report new of a slice, map or chan type, field-by-field fills and local declaration style`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 6: `boundarycopy` (addendum §5.6, D192; UP-84), with the `up084` amendment

**Files:**
- Create: `analyzers/boundarycopy/boundarycopy.go`, `analyzers/boundarycopy/boundarycopy_test.go`, `analyzers/boundarycopy/doc.go`, `analyzers/boundarycopy/testdata/a/a_test.go`, `analyzers/boundarycopy/testdata/a/gen.go`, `analyzers/boundarycopy/testdata/a/go.mod`, `analyzers/boundarycopy/testdata/a/locked.go`, `analyzers/boundarycopy/testdata/a/setter.go`, `analyzers/boundarycopy/testdata/go120/a.go`, `analyzers/boundarycopy/testdata/go120/go.mod`, `e2e/testdata/current/boundarycopy.go`, `e2e/testdata/upstream/up084/snapshot.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `e2e/testdata/upstream/up084/up084.go`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `typeutil.Callee`, `gover.FileAtLeast`, `objident.PackageAt`, `exprident.Print`, `scope.Files`.
- Produces: `boundarycopy.Analyzer`.

- [ ] **Step 1: Write the failing tests.** 

Create `analyzers/boundarycopy/boundarycopy_test.go`:

```go
package boundarycopy_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/boundarycopy"
)

func TestBoundarycopy(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), boundarycopy.Analyzer, "./...")
}

func TestBoundarycopyBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go120"), boundarycopy.Analyzer, "./...")
}
```

Create `analyzers/boundarycopy/testdata/a/a_test.go`:

```go
package a

import (
	"sync"
	"testing"
)

// Test files are checked.
type capture struct {
	mu      sync.Mutex
	records []string
}

func (c *capture) captured() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.records // want `^captured locks c\.mu but returns c\.records itself`
}

func TestCapture(t *testing.T) {
	var c capture
	if len(c.captured()) != 0 {
		t.Fatal("captured records")
	}
}
```

Create `analyzers/boundarycopy/testdata/a/gen.go`:

```go
// Code generated by hand for the boundarycopy test. DO NOT EDIT.

package a

// Generated files are not checked.
func (t *Trip) SetGenerated(b []string) { t.bookings = b }
```

Create `analyzers/boundarycopy/testdata/a/go.mod`:

```
module a

go 1.27
```

Create `analyzers/boundarycopy/testdata/a/locked.go`:

```go
package a

import (
	"slices"
	"sync"
)

// Locked returns.

type ids []int

type store struct {
	mu    sync.Mutex
	items []string
	index map[string]int
	ids   ids
	count int
	inner struct{ items []string }
}

func (s *store) Items() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.items // want `^Items locks s\.mu but returns s\.items itself, so the caller reads the slice without the lock, racing with writers; return slices\.Clone\(s\.items\) \(Uber: copy slices and maps at boundaries\)$`
}

func (s *store) Index() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.index // want `^Index locks s\.mu but returns s\.index itself, so the caller reads the map without the lock, racing with writers; return maps\.Clone\(s\.index\) \(Uber: copy slices and maps at boundaries\)$`
}

// Each slice or map result is reported.
func (s *store) All() ([]string, int, map[string]int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.items, s.count, s.index // want `returns s\.items itself` `returns s\.index itself`
}

// A named slice type is a slice; slices.Clone keeps the type.
func (s *store) IDs() ids {
	s.mu.Lock()
	defer s.mu.Unlock()
	return (s.ids) // want `^IDs locks s\.mu but returns s\.ids itself, so the caller reads the slice without the lock, racing with writers; return slices\.Clone\(s\.ids\)`
}

// The lock need not be held at the return.
func (s *store) Unlocked() []string {
	s.mu.Lock()
	s.count++
	s.mu.Unlock()
	return s.items // want `^Unlocked locks s\.mu but returns s\.items itself`
}

// unexported methods are reported too.
func (s *store) items2() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.count == 0 {
		return nil
	}
	return s.items // want `^items2 locks s\.mu but returns s\.items itself`
}

// An embedded RWMutex, read-locked.
type cache struct {
	sync.RWMutex
	entries map[string]string
}

func (c *cache) Entries() map[string]string {
	c.RLock()
	defer c.RUnlock()
	return c.entries // want `^Entries locks c but returns c\.entries itself, so the caller reads the map without the lock`
}

// A mutex nested in a field.
type guarded struct {
	guard struct{ mu sync.RWMutex }
	ids   []int
}

func (g *guarded) IDs() []int {
	g.guard.mu.Lock()
	defer g.guard.mu.Unlock()
	return g.ids // want `^IDs locks g\.guard\.mu but returns g\.ids itself`
}

// A local named slices hides the package, so the advice says "a copy".
func (s *store) Shadowed() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	slices := len(s.items)
	_ = slices
	return s.items // want `^Shadowed locks s\.mu but returns s\.items itself, so the caller reads the slice without the lock, racing with writers; return a copy \(Uber: copy slices and maps at boundaries\)$`
}

// Not reported.

var global sync.Mutex

func (s *store) Raw() []string { return s.items } // no lock: judgement (Uber: "be wary")

func (s *store) Cloned() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.items)
}

func (s *store) Appended() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.items...)
}

func (s *store) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.count
}

func (s *store) Inner() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.inner.items
}

func (s *store) Other(o *store) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return o.items
}

func (s *store) Global() []string {
	global.Lock()
	defer global.Unlock()
	return s.items
}

func (s *store) LockInClosure() []string {
	func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.count++
	}()
	return s.items
}

func (s *store) ReturnInClosure() func() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return func() []string { return s.items }
}

func items(s *store) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.items
}

type locker struct {
	l  sync.Locker
	xs []int
}

func (k *locker) Xs() []int {
	k.l.Lock()
	defer k.l.Unlock()
	return k.xs
}
```

Create `analyzers/boundarycopy/testdata/a/setter.go`:

```go
package a

import (
	"maps"
	"slices"
)

// Setters.

type Names []string

type Trip struct {
	bookings []string
	counts   map[string]int
	names    Names
	anything any
	inner    struct{ bookings []string }
}

func (t *Trip) SetBookings(b []string) { t.bookings = b } // want `^SetBookings stores the caller's slice b in t\.bookings, so later changes by the caller alter Trip; store slices\.Clone\(b\) \(Uber: copy slices and maps at boundaries\)$`

func (t *Trip) SetCounts(c map[string]int) { t.counts = c } // want `^SetCounts stores the caller's map c in t\.counts, so later changes by the caller alter Trip; store maps\.Clone\(c\) \(Uber: copy slices and maps at boundaries\)$`

func (t *Trip) SetNames(n Names) { t.names = n } // want `^SetNames stores the caller's slice n in t\.names`

func (t *Trip) SetBoth(b []string, c map[string]int) {
	t.bookings, t.counts = b, c // want `stores the caller's slice b in t\.bookings` `stores the caller's map c in t\.counts`
}

// Any field type holds the caller's slice.
func (t *Trip) SetAnything(b []string) { t.anything = b } // want `^SetAnything stores the caller's slice b in t\.anything`

// A value receiver is a receiver too.
func (t Trip) WithBookings(b []string) Trip {
	t.bookings = b // want `^WithBookings stores the caller's slice b in t\.bookings, so later changes by the caller alter Trip`
	return t
}

// So is an unexported receiver type, and a store in a closure.
type trips struct{ all []Trip }

func (t *trips) Later(all []Trip) func() {
	return func() { t.all = all } // want `^Later stores the caller's slice all in t\.all, so later changes by the caller alter trips; store slices\.Clone\(all\)`
}

// A local named maps hides the package.
func (t *Trip) Shadowed(c map[string]int) {
	maps := 0
	_ = maps
	t.counts = c // want `^Shadowed stores the caller's map c in t\.counts, so later changes by the caller alter Trip; store a copy \(Uber: copy slices and maps at boundaries\)$`
}

// Not reported.

func (t *Trip) setBookings(b []string) { t.bookings = b } // unexported

func (t *Trip) Add(b ...string) { t.bookings = b } // variadic: the call builds a new slice

func (t *Trip) SetCloned(b []string, c map[string]int) {
	t.bookings = slices.Clone(b)
	t.counts = maps.Clone(c)
	t.names = append(Names(nil), b...)
}

func (t *Trip) SetReassigned(b []string) {
	b = slices.Clone(b)
	t.bookings = b
}

func (t *Trip) Reset(b []string) *Trip { return &Trip{bookings: b} }

func NewTrip(b []string) *Trip { return &Trip{bookings: b} }

func Set(t *Trip, b []string) { t.bookings = b }

func (t *Trip) Fill(o *Trip, b []string) { o.bookings = b }

func (t *Trip) SetInner(b []string) { t.inner.bookings = b }

func (t *Trip) SetLocal() {
	b := []string{"x"}
	t.bookings = b
}

func (t *Trip) SetName(n string) { t.anything = n }
```

Create `analyzers/boundarycopy/testdata/go120/a.go`:

```go
package a

import "sync"

// Below go1.21 there is no slices.Clone or maps.Clone to name.

type store struct {
	mu    sync.Mutex
	items []string
}

func (s *store) Items() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.items // want `^Items locks s\.mu but returns s\.items itself, so the caller reads the slice without the lock, racing with writers; return a copy \(Uber: copy slices and maps at boundaries\)$`
}

type Trip struct{ counts map[string]int }

func (t *Trip) SetCounts(c map[string]int) { t.counts = c } // want `^SetCounts stores the caller's map c in t\.counts, so later changes by the caller alter Trip; store a copy \(Uber: copy slices and maps at boundaries\)$`
```

Create `analyzers/boundarycopy/testdata/go120/go.mod`:

```
module a

go 1.20
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy go test -count=1 ./analyzers/boundarycopy
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/analyzers/boundarycopy [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/boundarycopy: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c/analyzers/boundarycopy
```

- [ ] **Step 3: Implement.** The analyzer and the `All()` line.

Create `analyzers/boundarycopy/boundarycopy.go`:

```go
package boundarycopy

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// gate is the version that has slices.Clone and maps.Clone (addendum §5).
const gate = "go1.21"

// Analyzer reports a locked method that returns a receiver slice or map
// field, and an exported method that stores a slice or map parameter in a
// receiver field, without a copy.
var Analyzer = &analysis.Analyzer{
	Name: "boundarycopy",
	Doc:  "reports a method that locks and returns a receiver slice or map field, or an exported method that stores a slice or map parameter in a receiver field; copy it (Uber: copy slices and maps at boundaries)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-boundarycopy",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		clones := gover.FileAtLeast(pass, f, gate)
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || fn.Body == nil || len(fn.Recv.List[0].Names) == 0 {
				continue
			}
			recv := pass.TypesInfo.Defs[fn.Recv.List[0].Names[0]]
			if recv == nil {
				continue
			}
			checkReturns(pass, fn, recv, clones)
			if fn.Name.IsExported() {
				checkStores(pass, fn, recv, clones)
			}
		}
	}
	return nil, nil
}

// checkReturns reports each slice or map receiver field fn returns directly
// (return r.f) when fn's body, outside function literals, locks a mutex
// reached from the receiver.
func checkReturns(pass *analysis.Pass, fn *ast.FuncDecl, recv types.Object, clones bool) {
	info := pass.TypesInfo
	mu := lockedMutex(info, fn.Body, recv)
	if mu == nil {
		return
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false // its returns leave the literal, not fn
		case *ast.ReturnStmt:
			for _, res := range n.Results {
				sel := receiverField(info, res, recv)
				if sel == nil {
					continue
				}
				if kind := kindOf(info.TypeOf(sel)); kind != "" {
					pass.Reportf(sel.Pos(), "%s locks %s but returns %s itself, so the caller reads the %s without the lock, racing with writers; %s (Uber: copy slices and maps at boundaries)",
						fn.Name.Name, exprident.Print(mu), exprident.Print(sel), kind, copyAdvice(pass, clones, "return", kind, sel))
				}
			}
		}
		return true
	})
}

// lockedMutex returns the operand x of the first x.Lock() or x.RLock() in
// body, outside function literals, that locks a sync.Mutex or sync.RWMutex
// reached from the receiver (r.mu, r.inner.mu, or r itself when it embeds
// the mutex).
func lockedMutex(info *types.Info, body *ast.BlockStmt, recv types.Object) ast.Expr {
	var mu ast.Expr
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
			fn, isFunc := typeutil.Callee(info, n).(*types.Func)
			if !ok || !isFunc || !fromReceiver(info, sel.X, recv) {
				break
			}
			switch fn.FullName() {
			case "(*sync.Mutex).Lock", "(*sync.RWMutex).Lock", "(*sync.RWMutex).RLock":
				mu = sel.X
			}
		}
		return mu == nil
	})
	return mu
}

// fromReceiver reports whether e, through parentheses, is the receiver or a
// chain of selectors rooted in it.
func fromReceiver(info *types.Info, e ast.Expr, recv types.Object) bool {
	for {
		switch x := ast.Unparen(e).(type) {
		case *ast.Ident:
			return info.Uses[x] == recv
		case *ast.SelectorExpr:
			e = x.X
		default:
			return false
		}
	}
}

// receiverField returns e, through parentheses, when it selects a field
// directly on the receiver: r.f, not r.g.f.
func receiverField(info *types.Info, e ast.Expr, recv types.Object) *ast.SelectorExpr {
	sel, ok := ast.Unparen(e).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	x, ok := ast.Unparen(sel.X).(*ast.Ident)
	if s := info.Selections[sel]; !ok || info.Uses[x] != recv || s == nil || s.Kind() != types.FieldVal {
		return nil
	}
	return sel
}

// checkStores reports each assignment r.f = p in fn's body, nested function
// literals included, of a non-variadic slice or map parameter p that the
// body never assigns (p = slices.Clone(p) is a copy) to a receiver field.
func checkStores(pass *analysis.Pass, fn *ast.FuncDecl, recv types.Object, clones bool) {
	info := pass.TypesInfo
	obj, ok := info.Defs[fn.Name].(*types.Func)
	if !ok {
		return
	}
	sig := obj.Signature()
	n := sig.Params().Len()
	if sig.Variadic() {
		n-- // the call builds the variadic slice, unless it spreads one (f(s...))
	}
	params := map[types.Object]string{}
	for i := range n {
		p := sig.Params().At(i)
		if kind := kindOf(p.Type()); kind != "" {
			params[p] = kind
		}
	}
	type store struct {
		field *ast.SelectorExpr
		param *ast.Ident
	}
	var stores []store
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}
		for i, lhs := range as.Lhs {
			if id, ok := ast.Unparen(lhs).(*ast.Ident); ok {
				delete(params, info.Uses[id]) // the body reassigns it
			}
			if as.Tok != token.ASSIGN || len(as.Lhs) != len(as.Rhs) {
				continue
			}
			p, isIdent := ast.Unparen(as.Rhs[i]).(*ast.Ident)
			if field := receiverField(info, lhs, recv); field != nil && isIdent {
				stores = append(stores, store{field, p})
			}
		}
		return true
	})
	owner := receiverName(recv.Type())
	for _, s := range stores {
		kind, ok := params[info.Uses[s.param]]
		if !ok {
			continue
		}
		pass.Reportf(s.field.Pos(), "%s stores the caller's %s %s in %s, so later changes by the caller alter %s; %s (Uber: copy slices and maps at boundaries)",
			fn.Name.Name, kind, s.param.Name, exprident.Print(s.field), owner, copyAdvice(pass, clones, "store", kind, s.param))
	}
}

// receiverName returns a receiver's type unqualified, T for T or *T.
func receiverName(t types.Type) string {
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		t = ptr.Elem()
	}
	return types.TypeString(t, func(*types.Package) string { return "" })
}

// kindOf returns "slice" or "map" for a type of that underlying type, and ""
// for any other.
func kindOf(t types.Type) string {
	switch t.Underlying().(type) {
	case *types.Slice:
		return "slice"
	case *types.Map:
		return "map"
	}
	return ""
}

// copyAdvice returns "<verb> slices.Clone(<x>)" or "<verb> maps.Clone(<x>)"
// when the file is go1.21+ and the package's name is free or imported at x,
// and "<verb> a copy" otherwise.
func copyAdvice(pass *analysis.Pass, clones bool, verb, kind string, x ast.Expr) string {
	pkg := kind + "s" // slices for a slice, maps for a map
	if clones && objident.PackageAt(pass.Pkg, x.Pos(), pkg) {
		return verb + " " + pkg + ".Clone(" + exprident.Print(x) + ")"
	}
	return verb + " a copy"
}
```

Create `analyzers/boundarycopy/doc.go`:

```go
// Package boundarycopy reports a slice or map crossing an API boundary
// without a copy (Uber: copy slices and maps at boundaries; Phase 5c
// addendum §5.6): a method that locks a mutex of its receiver and returns a
// receiver slice or map field itself, which the caller then reads without
// the lock; and an exported method that stores a slice or map parameter in a
// receiver field, so later changes by the caller alter the receiver.
//
// Constructors, struct literals, unlocked returns (Uber's "be wary" is
// judgement there) and copies are not reported. On go1.21+ files the message
// names slices.Clone or maps.Clone.
//
// Known false positive (D153): a setter documented as taking ownership of its
// argument. Suppress it with //nolint:tricorder // boundarycopy: <why>.
package boundarycopy
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/blankvar"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/blankvar"
	"github.com/jacaudi/tricorder/analyzers/boundarycopy"
```

Replacement 2 of 2. Replace

```go
		blankvar.Analyzer,
```

with

```go
		blankvar.Analyzer,
		boundarycopy.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy go test -count=1 ./analyzers/boundarycopy
```

Expected:

```
ok  	github.com/jacaudi/tricorder/analyzers/boundarycopy
```

- [ ] **Step 5: Add the `current/` case, the `up084` amendment, the golden lines and the RULES.md rows.** 

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-blankvar"></a>TR-blankvar | Interface assertion `var _ I = v` (at any level; `I` an interface type, not a type parameter) whose `v` builds a value: `&T{…}`, `new(T)`, a non-empty composite literal, or a call that is not a conversion and returns a non-interface value → the zero value (`(*T)(nil)`, `T{}`, `T(nil)`, `T(0)`, `T("")` or `T(false)`, by `v`'s type); `nil`, conversions and `T{}` are not reported. Debug placeholder that silences the compiler: a package-level `var _ = x` with `x` an identifier or selector, a package-level `var _ T` with no value, or a function-scope `_ = x` of a local variable → use `x` or delete it. Not reported: `var _ = f()` (a side effect), `var _ T` of an array type (an array-length assertion), `_ = x[i]` (a bounds-check hint), `_ = p` of a parameter, result or receiver (it marks `p` unused on purpose), and specs or assignments with more than one name; `_test.go` files included | U#verify-interface-compliance, Effective Go #blank_unused; D200; Phase 5c addendum §5.4 | tricorder `blankvar` | ENFORCED | P5 |
```

with

```markdown
| <a id="tr-blankvar"></a>TR-blankvar | Interface assertion `var _ I = v` (at any level; `I` an interface type, not a type parameter) whose `v` builds a value: `&T{…}`, `new(T)`, a non-empty composite literal, or a call that is not a conversion and returns a non-interface value → the zero value (`(*T)(nil)`, `T{}`, `T(nil)`, `T(0)`, `T("")` or `T(false)`, by `v`'s type); `nil`, conversions and `T{}` are not reported. Debug placeholder that silences the compiler: a package-level `var _ = x` with `x` an identifier or selector, a package-level `var _ T` with no value, or a function-scope `_ = x` of a local variable → use `x` or delete it. Not reported: `var _ = f()` (a side effect), `var _ T` of an array type (an array-length assertion), `_ = x[i]` (a bounds-check hint), `_ = p` of a parameter, result or receiver (it marks `p` unused on purpose), and specs or assignments with more than one name; `_test.go` files included | U#verify-interface-compliance, Effective Go #blank_unused; D200; Phase 5c addendum §5.4 | tricorder `blankvar` | ENFORCED | P5 |
| <a id="tr-boundarycopy"></a>TR-boundarycopy | A method whose body, outside function literals, calls `Lock` or `RLock` on a `sync.Mutex` / `sync.RWMutex` reached from the receiver (`r.mu`, `r.inner.mu`, or `r` embedding it) and returns a slice or map receiver field directly (`return r.f`; each such result) → return a copy; an exported method (any receiver type) that assigns a non-variadic slice or map parameter directly to a receiver field (`r.f = p`, function literals included), unless the body reassigns the parameter → store a copy. On go1.21+ files the advice names `slices.Clone` / `maps.Clone` when the package name is free or imported at the report. Constructors, struct literals (`&T{f: p}`), unlocked returns (Uber's "be wary" is judgement; diyddns `WebAuthnID` satisfies an interface) and copies (`slices.Clone`, `maps.Clone`, `append([]T(nil), p...)`) are not reported; `_test.go` files included. Known false positive (D153): a setter documented as taking ownership of its argument; suppress with `//nolint:tricorder // boundarycopy: <why>` | U#copy-slices-and-maps-at-boundaries; D153, D192; Phase 5c addendum §5.6 | tricorder `boundarycopy` | ENFORCED | P5 |
```

Replacement 2 of 2. Replace

```markdown
| UP-84 | Copy slices/maps at API boundaries | U#copy-slices-and-maps-at-boundaries | — (copying slices and maps at API boundaries) | GAP | P5 |
```

with

```markdown
| UP-84 | Copy slices/maps at API boundaries | U#copy-slices-and-maps-at-boundaries | tricorder `boundarycopy` (locked returns, setters; "be wary" of unlocked returns and constructors is judgement) | ENFORCED | P5 |
```

Create `e2e/testdata/current/boundarycopy.go`:

```go
package fixture

// boundarycopyTrip holds bookings.
type boundarycopyTrip struct {
	bookings []string
}

// SetBookings keeps the caller's slice; boundarycopy wants a copy stored.
func (t *boundarycopyTrip) SetBookings(b []string) {
	t.bookings = b
}
```

Replace the whole of `e2e/testdata/current/expected.txt` with:

```
appendclone: appendclone.go:5
assertreuse: assertreuse_test.go:12
benchloop: gated_test.go:12
benchloop: gated_test.go:6
blankvar: blankvar.go:11
boundarycopy: boundarycopy.go:10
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
constbytes: constbytes.go:9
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
initstyle: initstyle.go:9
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
printfstyle: printfstyle.go:7
ptrstringer: ptrstringer.go:14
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

Create `e2e/testdata/upstream/up084/snapshot.go`:

```go
package up084

import "sync"

// Stats counts events under a lock.
type Stats struct {
	mu       sync.Mutex
	counters map[string]int
}

// Snapshot returns the counters.
func (s *Stats) Snapshot() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.counters // UP-84: the caller reads the map after the unlock
}
```

In `e2e/testdata/upstream/up084/up084.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
func (t *Trip) Counts() map[string]int { return t.counts } // UP-84: returns internal map without copying
```

with

```go
func (t *Trip) Counts() map[string]int { return t.counts } // UP-84 not reported (D192): no lock held (control; see snapshot.go)
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -212,0 +213,2 @@ tricorder/blankvar up072/up072.go:14
+tricorder/boundarycopy up084/snapshot.go:15
+tricorder/boundarycopy up084/up084.go:11
```

then `254 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy mkdir -p /tmp/go-tricorder-phase5c
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5c/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy bash /tmp/go-tricorder-phase5c/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c /tmp/go-tricorder-phase5c/churn-out boundarycopy
```

Expected: `stormglass … boundarycopy=2`, `fleet-cli … boundarycopy=1`, `diyddns … boundarycopy=0`. Addendum §5.6: 2/0/0. The extra fleet-cli hit, `internal/forgejo/mirror_test.go:79` (`fakeRepo.SetRepoTopics` storing `list`), is a true positive by the letter: §5.6 says any receiver type and includes tests, while the addendum's probe also required an exported receiver type (Plan-level ruling 64).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy git add RULES.md analyzers/boundarycopy/boundarycopy.go analyzers/boundarycopy/boundarycopy_test.go analyzers/boundarycopy/doc.go analyzers/boundarycopy/testdata e2e/testdata/current/boundarycopy.go e2e/testdata/current/expected.txt e2e/testdata/upstream/expected.txt e2e/testdata/upstream/up084/snapshot.go e2e/testdata/upstream/up084/up084.go tricorder.go
rtk proxy git commit -m "feat(boundarycopy): report locked returns and setters that share a caller's slice or map" -m "Phase 5c addendum §5.6 (UP-84; D192): in a method that locks a sync.Mutex or sync.RWMutex reached from its receiver, a returned receiver field of slice or map type is reported; an exported method storing a non-variadic slice or map parameter directly in a receiver field is reported. On go1.21 files the advice names slices.Clone or maps.Clone; constructors and copies are left alone." -m "The upstream fixture up084 gains snapshot.go (the locked Snapshot, its return on line 15) and line 14's comment marks the unlocked control. RULES.md: TR-boundarycopy and UP-84 ENFORCED. The upstream golden gains boundarycopy up084/up084.go:11 and up084/snapshot.go:15 (254 lines). Churn: stormglass 2, fleet-cli 1, diyddns 0 (the fleet-cli hit is a test spy setter, Plan-level ruling 64)." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(boundarycopy): report locked returns and setters that share a caller's slice or map`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 7: `timeunit` (addendum §5.7, D193; UP-78), with the `up078` amendment

**Files:**
- Create: `analyzers/timeunit/doc.go`, `analyzers/timeunit/testdata/a/a_test.go`, `analyzers/timeunit/testdata/a/ab/ab.go`, `analyzers/timeunit/testdata/a/ab/go.mod`, `analyzers/timeunit/testdata/a/again/again.go`, `analyzers/timeunit/testdata/a/decl/decl.go`, `analyzers/timeunit/testdata/a/gen.go`, `analyzers/timeunit/testdata/a/go.mod`, `analyzers/timeunit/testdata/a/ignored.go`, `analyzers/timeunit/testdata/a/reported.go`, `analyzers/timeunit/testdata/a/use/use.go`, `analyzers/timeunit/testdata/src/decl/decl.go`, `analyzers/timeunit/testdata/src/use/use.go`, `analyzers/timeunit/timeunit.go`, `analyzers/timeunit/timeunit_test.go`, `e2e/testdata/current/timeunit.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `e2e/testdata/upstream/up078/up078.go`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `typeutil.Callee`, `objident.PkgFunc`/`Predeclared`, `typeident.Is`, `scope.Files`, `pass.Module`.
- Produces: `timeunit.Analyzer`.

- [ ] **Step 1: Write the failing tests.** 

Create `analyzers/timeunit/testdata/a/a_test.go`:

```go
package a

import (
	"testing"
	"time"
)

// Test files are checked.
func TestWait(t *testing.T) {
	tries := 2 // want `^tries holds a duration as int`
	if time.Duration(tries)*time.Second == 0 {
		t.Fatal("no wait")
	}
}
```

Create `analyzers/timeunit/testdata/a/ab/ab.go`:

```go
// Package ab is a module beside a whose path a's is a prefix of.
package ab

// Record is declared in another module.
type Record struct {
	Delay int
}
```

Create `analyzers/timeunit/testdata/a/ab/go.mod`:

```
module ab

go 1.27
```

Create `analyzers/timeunit/testdata/a/again/again.go`:

```go
// Package again converts a field package use converts too: each package
// reports its own first conversion.
package again

import (
	"time"

	"a/decl"
)

func seen(s decl.Store) time.Time {
	return time.Unix(s.Seen, 0) // want `^decl\.Store\.Seen \(declared in decl\.go:8\) holds a Unix time`
}
```

Create `analyzers/timeunit/testdata/a/decl/decl.go`:

```go
// Package decl declares the values package use converts to time values.
package decl

import "time"

// Store is a stored record.
type Store struct {
	Seen  int64
	TTL   int // want `^TTL holds a duration as int with no unit`
	AgeMs int
	Base
}

// Base is embedded in Store.
type Base struct {
	Every int
}

// Box is generic.
type Box[T any] struct {
	Wait int
	V    T
}

// Backoff is a package-level variable.
var Backoff = 2

// Grace is a constant: one declared in another package is skipped.
const Grace = 5

// Anon is a variable of an unnamed struct type.
var Anon struct{ Pause int }

// Lease converts TTL in this package too, so TTL is also reported here.
func (s Store) Lease() time.Duration { return time.Duration(s.TTL) * time.Second }

// Record is an alias of Store, whose fields are named with Store.
type Record = Store
```

Create `analyzers/timeunit/testdata/a/gen.go`:

```go
// Code generated by hand; DO NOT EDIT.

package a

import "time"

// A flow in a generated file is not one.
func genWait(genDelay int, h Handwritten) time.Duration {
	return time.Duration(genDelay)*time.Second + time.Duration(h.Lag)*time.Second
}
```

Create `analyzers/timeunit/testdata/a/go.mod`:

```
module a

go 1.27

require ab v0.0.0

replace ab => ./ab
```

Create `analyzers/timeunit/testdata/a/ignored.go`:

```go
package a

import (
	"time"

	"ab"
)

// A name that ends in a unit word.

func units(timeoutMS, delaySec, waitSeconds, ms, intervalSecs, pollMin, lagNsec, TIMEOUT_MS, retry_ms int) []time.Duration {
	return []time.Duration{
		time.Duration(timeoutMS) * time.Millisecond,
		time.Duration(delaySec) * time.Second,
		time.Duration(waitSeconds) * time.Second,
		time.Duration(ms) * time.Millisecond,
		time.Duration(intervalSecs) * time.Second,
		time.Duration(pollMin) * time.Minute,
		time.Duration(lagNsec) * time.Nanosecond,
		time.Duration(TIMEOUT_MS) * time.Millisecond,
		time.Duration(retry_ms) * time.Millisecond,
	}
}

func epochs(createdSec, seenMs, atUs int64) []time.Time {
	return []time.Time{time.Unix(createdSec, 0), time.UnixMilli(seenMs), time.UnixMicro(atUs)}
}

// Already a time.Duration.
func scale(d time.Duration) time.Duration { return time.Duration(d) * 2 }

// Not scaled by a constant.

func bare(n int) time.Duration { return time.Duration(n) }

func added(n int) time.Duration { return time.Duration(n) + time.Second }

func byVariable(n int, d time.Duration) time.Duration { return time.Duration(n) * d }

func bothVariables(n, m int) time.Duration { return time.Duration(n * m) }

func divided(n int) time.Duration { return time.Duration(n / 1000) }

// Not an identifier or a selector.

func computed(s []int, f func() int) []time.Duration {
	return []time.Duration{time.Duration(len(s)) * time.Second, time.Duration(f()) * time.Second, time.Duration(s[0]) * time.Second}
}

// The second argument of time.Unix, and a method named Unix.

func nanos(n int64, t time.Time) (time.Time, int64) { return time.Unix(0, n), t.Unix() }

// Constants of a const block that uses iota.

type speed int

const (
	slow speed = iota + 1
	fast
)

func pace() time.Duration { return time.Duration(slow)*time.Second + time.Duration(fast)*time.Second }

// Loop variables.

func loops(xs []int) time.Duration {
	var total time.Duration
	for i := 0; i < 3; i++ {
		total += time.Duration(i) * time.Second
	}
	for attempt := range 3 {
		total += time.Duration(attempt) * time.Second
	}
	for _, x := range xs {
		total += time.Duration(x) * time.Second
	}
	return total
}

// Variables assigned from a time.Time's Unix methods, which revive
// epoch-naming reports.

func epochNamed(t time.Time) []time.Time {
	stamp := t.Unix()
	var milli int64
	milli = t.UnixMilli()
	var micro = t.UnixMicro()
	return []time.Time{time.Unix(stamp, 0), time.UnixMilli(milli), time.UnixMicro(micro)}
}

// A field declared in another module: ab's path has a's as a prefix, but
// not a's plus a slash.
func otherModule(r ab.Record) time.Duration { return time.Duration(r.Delay) * time.Second }

// Handwritten's field flows only in generated code.
type Handwritten struct {
	Lag int
}

// A field whose declared type is a type parameter is not an integer, though
// an instance's is.
type Span[T ~int | ~int64] struct {
	Len T
}

func spans(a Span[int], b Span[int64]) time.Duration {
	return time.Duration(a.Len)*time.Second + time.Duration(b.Len)*time.Second
}
```

Create `analyzers/timeunit/testdata/a/reported.go`:

```go
package a

import "time"

// Periods: a value scaled by a constant after time.Duration, or inside it.

func poll(timeout int) time.Duration { // want `^timeout holds a duration as int with no unit in its name; use time\.Duration, or at an external boundary name the unit \(timeoutMs, timeoutSec\) \(Uber: use time to handle time\)$`
	return time.Duration(timeout) * time.Second
}

func constantFirst(delay int64) time.Duration { // want `^delay holds a duration as int64 with no unit in its name; use time\.Duration, or at an external boundary name the unit \(delayMs, delaySec\)`
	return time.Second * time.Duration(delay)
}

func scaledInside(wait float64) time.Duration { // want `^wait holds a duration as float64 with no unit`
	return time.Duration(wait * float64(time.Second))
}

func constantInside(pause int64) time.Duration { // want `^pause holds a duration as int64 with no unit`
	return time.Duration(int64(time.Millisecond) * pause)
}

func chained(span int) time.Duration { // want `^span holds a duration`
	return time.Duration(span) * 24 * time.Hour
}

func parenthesized(gap int) time.Duration { // want `^gap holds a duration`
	return (time.Duration(gap)) * time.Minute
}

func converted(count int32) time.Duration { // want `^count holds a duration as int32`
	return time.Duration(int64(count)) * time.Second
}

// status has no unit: a one-word name is its own last word, and us is not
// a suffix of it.
func oneWord(status int) time.Duration { // want `^status holds a duration`
	return time.Duration(status) * time.Millisecond
}

// Config is reported at its field, once, though it flows twice.
type Config struct {
	Interval int // want `^Interval holds a duration as int with no unit in its name; use time\.Duration, or at an external boundary name the unit \(IntervalMs, IntervalSec\)`
	Name     string
}

func (c Config) every() time.Duration { return time.Duration(c.Interval) * time.Second }

func (c *Config) twice() time.Duration { return 2 * time.Duration(c.Interval) * time.Second }

var backoff = 3 // want `^backoff holds a duration as int`

func retry() time.Duration { return time.Duration(backoff) * time.Second }

// A named constant is reported with its default type.
const grace = 5 // want `^grace holds a duration as int with no unit`

func shutdown() time.Duration { return time.Duration(grace) * time.Second }

func local() time.Duration {
	n := 3 // want `^n holds a duration as int`
	return time.Duration(n) * time.Minute
}

// Box is generic: its field is reported once, at the declaration.
type Box[T any] struct {
	Hold int // want `^Hold holds a duration`
	V    T
}

func (b Box[T]) hold() time.Duration { return time.Duration(b.Hold) * time.Second }

// Instants: the first argument of time.Unix, UnixMilli or UnixMicro.

func created(created int64) time.Time { // want `^created holds a Unix time as int64 with no unit in its name; use time\.Time, or at an external boundary name the unit \(createdSec\) \(Uber: use time to handle time\)$`
	return time.Unix(created, 0)
}

func milli(stamp int64) time.Time { // want `^stamp holds a Unix time as int64 with no unit in its name; use time\.Time, or at an external boundary name the unit \(stampMs\)`
	return time.UnixMilli(stamp)
}

func micro(at int64) time.Time { // want `\(atUs\) \(Uber: use time to handle time\)$`
	return time.UnixMicro(at)
}

// Event is reported at its field.
type Event struct {
	At int64 // want `^At holds a Unix time as int64 with no unit in its name; use time\.Time, or at an external boundary name the unit \(AtSec\)`
}

func (e Event) when() time.Time { return time.Unix(e.At, 0) }

// The first flow chooses the message.
func both(mixed int64) (time.Duration, time.Time) { // want `^mixed holds a duration`
	return time.Duration(mixed) * time.Second, time.Unix(mixed, 0)
}

// A defined integer type is reported, printed by its name.
type Count int

// Seconds is a defined integer type whose name carries the unit.
type Seconds int

// Policy holds fields of defined integer types.
type Policy struct {
	Retry Count // want `^Retry holds a duration as Count with no unit in its name; use time\.Duration, or at an external boundary name the unit \(RetryMs, RetrySec\) \(Uber: use time to handle time\)$`
	// Only the field's name is checked, not its type's, so Wait is reported
	// though Seconds names the unit: a known false positive (§5.7's literal
	// reading).
	Wait Seconds // want `^Wait holds a duration as Seconds with no unit in its name`
}

func (p Policy) retry() time.Duration { return time.Duration(p.Retry) * time.Second }

func (p Policy) wait() time.Duration { return time.Duration(p.Wait) * time.Second }
```

Create `analyzers/timeunit/testdata/a/use/use.go`:

```go
// Package use converts values declared in package decl.
package use

import (
	"time"

	"a/decl"
)

func seen(s decl.Store) time.Time {
	return time.Unix(s.Seen, 0) // want `^decl\.Store\.Seen \(declared in decl\.go:8\) holds a Unix time as int64 with no unit in its name; use time\.Time, or at an external boundary name the unit \(SeenSec\) \(Uber: use time to handle time\)$`
}

// The first conversion in the package is reported, and only that one.
func seenAgain(s decl.Store) time.Time { return time.Unix(s.Seen, 0) }

func ttl(s *decl.Store) time.Duration {
	return time.Duration(s.TTL) * time.Second // want `^decl\.Store\.TTL \(declared in decl\.go:9\) holds a duration as int with no unit in its name; use time\.Duration, or at an external boundary name the unit \(TTLMs, TTLSec\) \(Uber: use time to handle time\)$`
}

// A promoted field is named with the struct that declares it.
func every(s decl.Store) time.Duration {
	return time.Duration(s.Every) * time.Second // want `^decl\.Base\.Every \(declared in decl\.go:16\) holds a duration`
}

func wait(b decl.Box[string]) time.Duration {
	return time.Duration(b.Wait) * time.Second // want `^decl\.Box\.Wait \(declared in decl\.go:21\) holds a duration`
}

func backoff() time.Duration {
	return time.Duration(decl.Backoff) * time.Second // want `^decl\.Backoff \(declared in decl\.go:26\) holds a duration as int`
}

// A field of an unnamed struct is named with its package.
func pause() time.Duration {
	return time.Duration(decl.Anon.Pause) * time.Second // want `^decl\.Pause \(declared in decl\.go:32\) holds a duration`
}

// Not reported: a constant of another package, and a unit-suffixed field.
func skipped(s decl.Store) []time.Duration {
	return []time.Duration{time.Duration(decl.Grace) * time.Second, time.Duration(s.AgeMs) * time.Millisecond}
}
```

Create `analyzers/timeunit/testdata/src/decl/decl.go`:

```go
// Package decl declares a field package use converts.
package decl

// Store is a stored record.
type Store struct {
	Seen int64
}
```

Create `analyzers/timeunit/testdata/src/use/use.go`:

```go
// Package use runs in GOPATH mode, where the pass's module has no path, so a
// declaration in another package is skipped.
package use

import (
	"time"

	"decl"
)

func seen(s decl.Store) time.Time { return time.Unix(s.Seen, 0) }

// A declaration in this package is still reported.
func poll(timeout int) time.Duration { // want `^timeout holds a duration`
	return time.Duration(timeout) * time.Second
}
```

Create `analyzers/timeunit/timeunit_test.go`:

```go
package timeunit_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/timeunit"
)

func TestTimeunit(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), timeunit.Analyzer, "./...")
}

// TestTimeunitWithoutModule runs in GOPATH mode, where the pass's module has
// no path: a declaration in another package is skipped.
func TestTimeunitWithoutModule(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), timeunit.Analyzer, "use")
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy go test -count=1 ./analyzers/timeunit
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/analyzers/timeunit [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/timeunit: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c/analyzers/timeunit
```

- [ ] **Step 3: Implement.** The analyzer and the `All()` line.

Create `analyzers/timeunit/doc.go`:

```go
// Package timeunit reports an integer or float, with no unit in its name,
// that holds a period or an instant: it is converted with time.Duration(x)
// and scaled by a constant, or passed to time.Unix, time.UnixMilli or
// time.UnixMicro. Use time.Duration or time.Time, or at an external boundary
// name the unit (Uber: use time to handle time; Phase 5c addendum §5.7).
//
// A name has a unit when its last camel-case word, a run of capitals counting
// as one (timeoutMS), is a unit of time such as ms, sec or minutes. Constants
// of a const block that uses iota, loop variables and variables assigned from
// a time.Time's Unix methods, which revive epoch-naming reports, are skipped.
// A declaration in this package is reported where it is declared. A field or
// package-level variable of another package of the same module is reported
// at the first conversion in each package that converts it (D193); one in
// another module is skipped.
//
// Known false positives (D153), each suppressed with
// //nolint:tricorder // timeunit: <why>:
//   - a wire or SQL field whose name is fixed elsewhere: rename the Go field
//     only, or suppress;
//   - a count used as a scale, as in time.Duration(attempt) * time.Second;
//   - a field of a defined type whose name carries the unit (type Seconds
//     int), since only the declaration's own name is checked: suppress, or
//     rename;
//   - a field declared in a generated file of another package, still
//     reported where it is converted.
//
// A finding for another package's declaration is suppressed at each
// converting package's conversion.
package timeunit
```

Create `analyzers/timeunit/timeunit.go`:

```go
package timeunit

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports an integer or float with no unit in its name that holds a
// duration or a Unix time.
var Analyzer = &analysis.Analyzer{
	Name: "timeunit",
	Doc:  "reports an integer or float with no unit in its name that is scaled into a time.Duration or passed to time.Unix; use time.Duration or time.Time (Uber: use time to handle time)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-timeunit",
	Run:  run,
}

type checker struct {
	pass *analysis.Pass
	skip map[types.Object]bool // declarations left alone even when they flow
	seen map[types.Object]bool // declarations whose first flow has been met
}

func run(pass *analysis.Pass) (any, error) {
	c := &checker{pass: pass, skip: skipped(pass), seen: map[types.Object]bool{}}
	info := pass.TypesInfo
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.BinaryExpr: // time.Duration(x) * c, either way round
				if n.Op == token.MUL {
					c.scaled(n.X, n.Y)
					c.scaled(n.Y, n.X)
				}
			case *ast.CallExpr:
				if arg, ok := duration(info, n); ok { // time.Duration(x * c), either way round
					if m, ok := strip(info, arg).(*ast.BinaryExpr); ok && m.Op == token.MUL {
						c.scaledBy(m.X, m.Y, n)
						c.scaledBy(m.Y, m.X, n)
					}
				} else if unit := instant(info, n); unit != "" && len(n.Args) > 0 {
					c.flow(n.Args[0], n, unit)
				}
			}
			return true
		})
	}
	return nil, nil
}

// scaled records the flow of x's operand into a period when x is a
// time.Duration conversion and by is a constant.
func (c *checker) scaled(x, by ast.Expr) {
	if conv, ok := ast.Unparen(x).(*ast.CallExpr); ok {
		if arg, ok := duration(c.pass.TypesInfo, conv); ok {
			c.scaledBy(arg, by, conv)
		}
	}
}

// scaledBy records the flow of x into conv, a period, when by is a constant.
func (c *checker) scaledBy(x, by ast.Expr, conv *ast.CallExpr) {
	if c.pass.TypesInfo.Types[by].Value != nil {
		c.flow(x, conv, "")
	}
}

// flow reports the declaration e names, through parentheses and numeric
// conversions, the first time it flows into conv: unit is "" for a period,
// or the suffix an instant's name would take (Sec, Ms or Us). A declaration
// in this package is reported where it is declared; a field or package-level
// variable of another package of this module, at conv.
func (c *checker) flow(e ast.Expr, conv *ast.CallExpr, unit string) {
	obj := object(c.pass.TypesInfo, e)
	if obj == nil || c.seen[obj] || c.skip[obj] || hasUnit(obj.Name()) {
		return
	}
	t := types.Default(obj.Type())
	b, ok := t.Underlying().(*types.Basic)
	if !ok || b.Info()&(types.IsInteger|types.IsFloat) == 0 || typeident.Is(t, "time", "Duration") {
		return
	}
	c.seen[obj] = true
	typ := types.TypeString(t, types.RelativeTo(c.pass.Pkg))
	if obj.Pkg() == c.pass.Pkg {
		c.pass.Reportf(obj.Pos(), "%s", message(obj.Name(), obj.Name(), typ, unit))
		return
	}
	// A constant of another package may belong to an iota block, which only
	// that package's syntax shows, so it is skipped.
	if v, ok := obj.(*types.Var); ok && c.sameModule(v.Pkg()) {
		c.pass.Reportf(conv.Pos(), "%s", message(c.declared(v), v.Name(), typ, unit))
	}
}

// message is the report for a declaration printed as name, whose bare name
// is short, of type typ, flowing into a period (unit "") or an instant.
func message(name, short, typ, unit string) string {
	if unit == "" {
		return fmt.Sprintf("%s holds a duration as %s with no unit in its name; use time.Duration, or at an external boundary name the unit (%sMs, %sSec) (Uber: use time to handle time)", name, typ, short, short)
	}
	return fmt.Sprintf("%s holds a Unix time as %s with no unit in its name; use time.Time, or at an external boundary name the unit (%s%s) (Uber: use time to handle time)", name, typ, short, unit)
}

// sameModule reports whether pkg belongs to the pass's module. When the
// module or its path is unknown, as in GOPATH mode, no package does.
func (c *checker) sameModule(pkg *types.Package) bool {
	m := c.pass.Module
	if m == nil || m.Path == "" {
		return false
	}
	return pkg.Path() == m.Path || strings.HasPrefix(pkg.Path(), m.Path+"/")
}

// declared names v, a field or package-level variable of another package, as
// pkg.T.f, T the struct type that declares the field f, or as pkg.v, followed
// by the base name and line of the file that declares it.
func (c *checker) declared(v *types.Var) string {
	name := v.Pkg().Name() + "."
	if v.IsField() {
		if owner := owner(v); owner != "" {
			name += owner + "."
		}
	}
	p := c.pass.Fset.Position(v.Pos())
	return fmt.Sprintf("%s%s (declared in %s:%d)", name, v.Name(), filepath.Base(p.Filename), p.Line)
}

// owner returns the name of the package-level struct type that declares the
// field v, or "" for a field of an unnamed struct.
func owner(v *types.Var) string {
	sc := v.Pkg().Scope()
	for _, name := range sc.Names() {
		tn, ok := sc.Lookup(name).(*types.TypeName)
		if !ok || tn.IsAlias() {
			continue
		}
		if st, ok := tn.Type().Underlying().(*types.Struct); ok {
			for f := range st.Fields() {
				if f == v {
					return name
				}
			}
		}
	}
	return ""
}

// object returns the variable, field or named constant that e names, through
// parentheses and numeric conversions, as an identifier or a selector. A
// field of an instantiated generic struct is returned as its origin, so a
// field whose type is a type parameter is no integer.
func object(info *types.Info, e ast.Expr) types.Object {
	var id *ast.Ident
	switch e := strip(info, e).(type) {
	case *ast.Ident:
		id = e
	case *ast.SelectorExpr:
		id = e.Sel
	default:
		return nil
	}
	switch obj := info.Uses[id].(type) {
	case *types.Var:
		return obj.Origin()
	case *types.Const:
		return obj
	}
	return nil
}

// strip returns e without its parentheses and its conversions to integer or
// float types (int64(n)): the converted value is what flows.
func strip(info *types.Info, e ast.Expr) ast.Expr {
	for {
		e = ast.Unparen(e)
		call, ok := e.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 || !info.Types[call.Fun].IsType() {
			return e
		}
		b, ok := info.Types[call.Fun].Type.Underlying().(*types.Basic)
		if !ok || b.Info()&(types.IsInteger|types.IsFloat) == 0 {
			return e
		}
		e = call.Args[0]
	}
}

// duration returns the operand of call when call converts it to
// time.Duration.
func duration(info *types.Info, call *ast.CallExpr) (ast.Expr, bool) {
	tv := info.Types[call.Fun]
	if len(call.Args) != 1 || !tv.IsType() || !typeident.Is(tv.Type, "time", "Duration") {
		return nil, false
	}
	return call.Args[0], true
}

// instant returns the suffix that names the unit of call's first argument
// when call is time.Unix (Sec), time.UnixMilli (Ms) or time.UnixMicro (Us),
// and "" otherwise.
func instant(info *types.Info, call *ast.CallExpr) string {
	switch objident.PkgFunc(info, call, "time") {
	case "Unix":
		return "Sec"
	case "UnixMilli":
		return "Ms"
	case "UnixMicro":
		return "Us"
	}
	return ""
}

// skipped returns the declarations left alone even when they flow: the
// constants of a const block that uses iota, the variables a for or range
// statement declares, and the variables assigned from a time.Time's Unix,
// UnixMilli, UnixMicro or UnixNano, which revive epoch-naming reports. Every
// file counts, generated ones included.
func skipped(pass *analysis.Pass) map[types.Object]bool {
	s := &skipper{info: pass.TypesInfo, skip: map[types.Object]bool{}}
	for _, f := range pass.Files {
		ast.Inspect(f, s.visit)
	}
	return s.skip
}

type skipper struct {
	info *types.Info
	skip map[types.Object]bool
}

func (s *skipper) visit(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.GenDecl:
		s.iotaBlock(n)
	case *ast.ValueSpec:
		for i, name := range n.Names {
			if len(n.Values) == len(n.Names) && epoch(s.info, n.Values[i]) {
				s.mark(name)
			}
		}
	case *ast.AssignStmt:
		for i, lhs := range n.Lhs {
			if len(n.Rhs) == len(n.Lhs) && epoch(s.info, n.Rhs[i]) {
				s.mark(lhs)
			}
		}
	case *ast.ForStmt:
		if init, ok := n.Init.(*ast.AssignStmt); ok && init.Tok == token.DEFINE {
			s.mark(init.Lhs...)
		}
	case *ast.RangeStmt:
		if n.Tok == token.DEFINE {
			s.mark(n.Key, n.Value)
		}
	}
	return true
}

// iotaBlock skips every constant of decl when it is a const block that uses
// iota.
func (s *skipper) iotaBlock(decl *ast.GenDecl) {
	if decl.Tok != token.CONST || !usesIota(s.info, decl) {
		return
	}
	for _, spec := range decl.Specs {
		if vs, ok := spec.(*ast.ValueSpec); ok {
			for _, name := range vs.Names {
				s.mark(name)
			}
		}
	}
}

// mark skips the objects of the identifiers among es; a field selector or a
// range's missing key or value is none.
func (s *skipper) mark(es ...ast.Expr) {
	for _, e := range es {
		if id, ok := e.(*ast.Ident); ok && s.info.ObjectOf(id) != nil {
			s.skip[s.info.ObjectOf(id)] = true
		}
	}
}

// usesIota reports whether the const declaration decl mentions iota.
func usesIota(info *types.Info, decl *ast.GenDecl) bool {
	found := false
	ast.Inspect(decl, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok && objident.Predeclared(info, e, "iota") {
			found = true
		}
		return !found
	})
	return found
}

// epoch reports whether e calls a time.Time's Unix, UnixMilli, UnixMicro or
// UnixNano method.
func epoch(info *types.Info, e ast.Expr) bool {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return false
	}
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok {
		return false
	}
	switch fn.FullName() {
	case "(time.Time).Unix", "(time.Time).UnixMilli", "(time.Time).UnixMicro", "(time.Time).UnixNano":
		return true
	}
	return false
}

// hasUnit reports whether name's last word, compared without case, names a
// unit of time.
func hasUnit(name string) bool {
	switch strings.ToLower(lastWord(name)) {
	case "ns", "nano", "nanos", "nanosecond", "nanoseconds", "nsec",
		"us", "micro", "micros", "microsecond", "microseconds", "usec",
		"ms", "msec", "milli", "millis", "millisecond", "milliseconds",
		"sec", "secs", "second", "seconds",
		"min", "mins", "minute", "minutes",
		"hour", "hours", "day", "days":
		return true
	}
	return false
}

// lastWord returns name's last camel-case word, after its last underscore: a
// trailing run of capitals (timeoutMS), or a trailing lowercase run with the
// capital before it (timeoutSec). A one-word name is its own last word.
func lastWord(name string) string {
	if i := strings.LastIndexByte(name, '_'); i >= 0 && i < len(name)-1 {
		name = name[i+1:]
	}
	rs := []rune(name)
	i := len(rs)
	for i > 0 && !unicode.IsUpper(rs[i-1]) {
		i--
	}
	switch {
	case i == len(rs): // a trailing run of capitals
		for i > 0 && unicode.IsUpper(rs[i-1]) {
			i--
		}
	case i > 0: // the capital that starts the lowercase run
		i--
	}
	return string(rs[i:])
}
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/testrelpath"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/testrelpath"
	"github.com/jacaudi/tricorder/analyzers/timeunit"
```

Replacement 2 of 2. Replace

```go
		testrelpath.Analyzer,
```

with

```go
		testrelpath.Analyzer,
		timeunit.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy go test -count=1 ./analyzers/timeunit
```

Expected:

```
ok  	github.com/jacaudi/tricorder/analyzers/timeunit
```

- [ ] **Step 5: Add the `current/` case, the `up078` amendment, the golden lines and the RULES.md rows.** 

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-testrelpath"></a>TR-testrelpath | Test that writes to a constant relative path outside `testdata/` | go-standards §8.1; Phase 3 design §7.3 | tricorder `testrelpath` | ENFORCED | P3 |
```

with

```markdown
| <a id="tr-testrelpath"></a>TR-testrelpath | Test that writes to a constant relative path outside `testdata/` | go-standards §8.1; Phase 3 design §7.3 | tricorder `testrelpath` | ENFORCED | P3 |
| <a id="tr-timeunit"></a>TR-timeunit | Integer or float field, parameter, variable or named constant (not `time.Duration`) whose name's last camel-case word is not a unit of time (`ms`, `Sec`, `minutes` …; a run of capitals is one word, as in `timeoutMS`), converted with `time.Duration(x)` and scaled by a constant (`time.Duration(x) * time.Second`, `time.Duration(x * c)`; period message) or passed first to `time.Unix`, `time.UnixMilli` or `time.UnixMicro` (instant message, naming the `Sec`, `Ms` or `Us` suffix) → `time.Duration` or `time.Time`, or the unit in the name at an external boundary. Reported once at the declaration when it is in the package; a field or package-level variable of another package of the same module is reported once per package at its first conversion, naming the declaration; constants of other packages, declarations of other modules, and every other package when the module path is unknown are skipped. Constants of a `const` block that uses `iota`, loop variables and variables assigned from a `time.Time`'s `Unix*` methods (revive `epoch-naming`) are skipped; `_test.go` files included. Known false positives (D153): a wire or SQL field whose name is fixed elsewhere; a count used as a scale (`time.Duration(attempt) * time.Second`); a field of a defined type whose name carries the unit (`type Seconds int`), since only the declaration's own name is checked; a field declared in a generated file of another package; suppress with `//nolint:tricorder // timeunit: <why>`, for another package's declaration at each converting package's conversion | U#use-time-to-handle-time; D153, D193; Phase 5c addendum §5.7 | tricorder `timeunit` | ENFORCED | P5 |
```

Replacement 2 of 2. Replace

```markdown
| UP-78 | Use `time.Duration`/`time.Time` for time; if an int is unavoidable, put the unit in the name | U#use-time-to-handle-time | revive `epoch-naming` — missing: int durations; unit-less time names (P5) | PARTIAL | P5 |
```

with

```markdown
| UP-78 | `time.Duration` for periods, `time.Time` for instants; at an external boundary, an int period carries its unit in its name (Uber gives instants an RFC 3339 string; the fleet names the unit, as revive `epoch-naming` does) | U#use-time-to-handle-time | revive `epoch-naming`; tricorder `timeunit` | ENFORCED | P5 |
```

Replace the whole of `e2e/testdata/current/expected.txt` with:

```
appendclone: appendclone.go:5
assertreuse: assertreuse_test.go:12
benchloop: gated_test.go:12
benchloop: gated_test.go:6
blankvar: blankvar.go:11
boundarycopy: boundarycopy.go:10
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
constbytes: constbytes.go:9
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
initstyle: initstyle.go:9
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
printfstyle: printfstyle.go:7
ptrstringer: ptrstringer.go:14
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
timeunit: timeunit.go:7
tlsfloor: net.go:10
typednilerr: typednilerr.go:16
versionvars: cmd/tool/main.go:3
```

Create `e2e/testdata/current/timeunit.go`:

```go
package fixture

import "time"

// timeunitWait sleeps for delay seconds; timeunit wants delay as a
// time.Duration.
func timeunitWait(delay int) {
	time.Sleep(time.Duration(delay) * time.Second)
}
```

In `e2e/testdata/upstream/up078/up078.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
// Poll returns the deadline for a wait of timeout.
func Poll(timeout int) int { // UP-78: int for a duration instead of time.Duration
	return timeout * 2
```

with

```go
// Poll returns the wait for timeout seconds.
func Poll(timeout int) time.Duration { // UP-78: int for a duration instead of time.Duration
	return time.Duration(timeout) * time.Second
```

Replacement 2 of 2. Replace

```go
	return stamp
}
```

with

```go
	return stamp
}

// Every returns the polling interval.
func (c Config) Every() time.Duration {
	return time.Duration(c.Interval) * time.Second
}
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -251,0 +252,2 @@ tricorder/testpanic up048/up048_test.go:12
+tricorder/timeunit up078/up078.go:12
+tricorder/timeunit up078/up078.go:8
```

then `256 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy mkdir -p /tmp/go-tricorder-phase5c
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5c/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy bash /tmp/go-tricorder-phase5c/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c /tmp/go-tricorder-phase5c/churn-out timeunit
```

Expected: `stormglass … timeunit=13`, `fleet-cli … timeunit=0`, `diyddns … timeunit=9`. Addendum §5.7: 13/0/9 (period 0/0/2 plus instant 13/0/7).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy git add RULES.md analyzers/timeunit/doc.go analyzers/timeunit/testdata analyzers/timeunit/timeunit.go analyzers/timeunit/timeunit_test.go e2e/testdata/current/expected.txt e2e/testdata/current/timeunit.go e2e/testdata/upstream/expected.txt e2e/testdata/upstream/up078/up078.go tricorder.go
rtk proxy git commit -m "feat(timeunit): report integers and floats used as durations or Unix times with no unit in their name" -m "Phase 5c addendum §5.7 (UP-78; D193): a non-Duration integer or float whose name has no unit suffix and that flows into time.Duration(x) scaled by a constant (a period) or into time.Unix, UnixMilli or UnixMicro (an instant) is reported at its declaration; a field or variable declared in another package of the same module is reported once per package at its first flowing conversion, naming the declaration. Iota constants, loop variables and variables assigned from time.Time Unix methods are left alone." -m "The upstream fixture up078 turns Poll into a time.Duration flow and gains Every. RULES.md: TR-timeunit and UP-78 ENFORCED. The upstream golden gains timeunit up078/up078.go:8 and :12 (256 lines). Churn: stormglass 13, fleet-cli 0, diyddns 9." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(timeunit): report integers and floats used as durations or Unix times with no unit in their name`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 8: `testdouble` (addendum §5.8, D196; UP-73)

**Files:**
- Create: `analyzers/testdouble/doc.go`, `analyzers/testdouble/testdata/a/a_test.go`, `analyzers/testdouble/testdata/a/gen.go`, `analyzers/testdouble/testdata/a/go.mod`, `analyzers/testdouble/testdata/a/ignored.go`, `analyzers/testdouble/testdata/a/latest/latest.go`, `analyzers/testdouble/testdata/a/reported.go`, `analyzers/testdouble/testdata/a/storetest/storetest.go`, `analyzers/testdouble/testdouble.go`, `analyzers/testdouble/testdouble_test.go`, `e2e/testdata/current/testdouble.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `scope.Files`.
- Produces: `testdouble.Analyzer`.

- [ ] **Step 1: Write the failing tests.** 

Create `analyzers/testdouble/testdata/a/a_test.go`:

```go
package a

// Test files are not checked.
type FakeClock struct{}
```

Create `analyzers/testdouble/testdata/a/gen.go`:

```go
// Code generated by hand; DO NOT EDIT.

package a

// Generated files are not checked.
type FakeGen struct{}
```

Create `analyzers/testdouble/testdata/a/go.mod`:

```
module a

go 1.27
```

Create `analyzers/testdouble/testdata/a/ignored.go`:

```go
package a

// A prefix followed by a lowercase letter, or a suffix after a capital.

type Mockingbird struct{}

type Stubborn struct{}

type Spyglass struct{}

type HTTPMock struct{}

// Interfaces.

type FakeStorer interface{ Get() string }

// Runner is a fake runner, as an interface.
type Runner interface{ Run() }

// Unexported types.

type fakeStore struct{}

// A doc comment that mentions a double without defining the type as one.

// Clock reads the time; tests inject a fake.
type Clock struct{}

// Thing is a fakeable thing.
type Thing struct{}

// Pool is a real pool, not a fake.
type Pool struct{}

// Lister is the fake lister.
type Lister struct{}

// Fake is a fake.
type Other struct{}

// Alpha is a fake alpha, documented on a group of two.
type (
	Alpha struct{}
	Beta  struct{}
)

// A type declared in a function.
func local() any {
	type FakeLocal struct{}
	return FakeLocal{}
}

var _ = []any{fakeStore{}, local}
```

Create `analyzers/testdouble/testdata/a/latest/latest.go`:

```go
// Package latest ends in test, so it is skipped: a known miss.
package latest

// FakeVersion is a fake version.
type FakeVersion struct{}
```

Create `analyzers/testdouble/testdata/a/reported.go`:

```go
package a

// Named as a double: a prefix followed by the end of the name, a capital, a
// digit or an underscore.

type FakeStore struct{} // want `^exported FakeStore is a test double in a production package; move it to package atest, or to a _test\.go file if only this package's tests use it \(Google best practices: test doubles\)$`

type Mock struct{} // want `^exported Mock is a test double`

type StubClock struct{} // want `^exported StubClock is a test double`

type Spy2 struct{} // want `^exported Spy2 is a test double`

type Dummy_Writer struct{} // want `^exported Dummy_Writer is a test double`

type FakeÉtat struct{} // want `^exported FakeÉtat is a test double`

// Named as a double: a suffix after a lowercase letter or a digit.

type StoreFake struct{} // want `^exported StoreFake is a test double`

type StoreFakes struct{} // want `^exported StoreFakes is a test double`

type StoreMock struct{} // want `^exported StoreMock is a test double`

type StoreMocks struct{} // want `^exported StoreMocks is a test double`

type ClockStub struct{} // want `^exported ClockStub is a test double`

type ClockStubs struct{} // want `^exported ClockStubs is a test double`

type WriterSpy struct{} // want `^exported WriterSpy is a test double`

type WriterSpies struct{} // want `^exported WriterSpies is a test double`

type ConnDummy struct{} // want `^exported ConnDummy is a test double`

type ConnDummies struct{} // want `^exported ConnDummies is a test double`

type Store2Fake struct{} // want `^exported Store2Fake is a test double`

// Any kind of type but an interface, generic and alias types included.

type FakeID string // want `^exported FakeID is a test double`

type FakeCache[K comparable] struct{ m map[K]string } // want `^exported FakeCache is a test double`

type MockStore = FakeStore // want `^exported MockStore is a test double`

// Defined as a double by the first sentence of its doc comment.

// Recorder is a fake recorder that keeps every call in memory.
type Recorder struct{} // want `^exported Recorder is a test double`

// Sender is a test double for the mail sender.
type Sender struct{} // want `^exported Sender is a test double`

// Printer IS A MOCK printer.
type Printer struct{} // want `^exported Printer is a test double`

// Sink is a
// stub that discards what it is given.
type Sink struct{} // want `^exported Sink is a test double`

// Watcher is a spy.
type Watcher struct{} // want `^exported Watcher is a test double`

// Placeholder is a dummy value.
type Placeholder struct{} // want `^exported Placeholder is a test double`

// Option is an stub option, misspelled.
type Option struct{} // want `^exported Option is a test double`

type (
	// Pipe is a fake pipe.
	Pipe struct{} // want `^exported Pipe is a test double`
	// Real is a real type.
	Real struct{}
)

// Tap is a mock tap, documented on its one-spec group.
type (
	Tap struct{} // want `^exported Tap is a test double`
)
```

Create `analyzers/testdouble/testdata/a/storetest/storetest.go`:

```go
// Package storetest holds shared doubles, where they belong.
package storetest

// FakeStore is a fake store.
type FakeStore struct{}
```

Create `analyzers/testdouble/testdouble_test.go`:

```go
package testdouble_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/testdouble"
)

func TestTestdouble(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), testdouble.Analyzer, "./...")
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy go test -count=1 ./analyzers/testdouble
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/analyzers/testdouble [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/testdouble: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c/analyzers/testdouble
```

- [ ] **Step 3: Implement.** The analyzer and the `All()` line.

Create `analyzers/testdouble/doc.go`:

```go
// Package testdouble reports an exported type, other than an interface,
// that a production package declares as a test double: its name starts with
// Fake, Mock, Stub, Spy or Dummy as a word (FakeStore, not Mockingbird) or
// ends with one (StoreFake), or its doc comment defines it as one ("Recorder
// is a fake …", not "tests inject a fake"). Shared doubles go in a <pkg>test
// package, others in a _test.go file (Google style: interfaces; Google best
// practices: test doubles; Phase 5c addendum §5.8).
//
// Only production files are checked, and a package whose name ends in test
// is skipped, which also skips one that merely ends so, such as latest.
//
// Known false positive (D153): an in-memory production implementation
// documented as "a fake …". Suppress it with
// //nolint:tricorder // testdouble: <why>.
package testdouble
```

Create `analyzers/testdouble/testdouble.go`:

```go
package testdouble

import (
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports an exported test double in a production package.
var Analyzer = &analysis.Analyzer{
	Name: "testdouble",
	Doc:  "reports an exported fake, mock, stub, spy or dummy type in a production package; move it to a <pkg>test package or a _test.go file (Google best practices: test doubles)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-testdouble",
	Run:  run,
}

var (
	// doubleName matches a name that starts with a double's word followed by
	// the end of the name, a capital, a digit or an underscore (FakeStore,
	// not Mockingbird), or ends with one after a lowercase letter or a digit
	// (StoreFake). Case matters.
	doubleName = regexp.MustCompile(`^(Fake|Mock|Stub|Spy|Dummy)([\p{Lu}\p{Nd}_]|$)|[\p{Ll}\p{Nd}](Fakes?|Mocks?|Stubs?|Spy|Spies|Dummy|Dummies)$`)
	// doubleDoc matches a doc comment that defines its type, the first word,
	// as a double: "<T> is a fake …", not "tests inject a fake".
	doubleDoc = regexp.MustCompile(`(?i)^(\S+) is an? (fake|stub|mock|spy|dummy|test double)\b`)
)

func run(pass *analysis.Pass) (any, error) {
	pkg := pass.Pkg.Name()
	if strings.HasSuffix(pkg, "test") {
		return nil, nil
	}
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, spec := range gd.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok || !ts.Name.IsExported() || types.IsInterface(pass.TypesInfo.TypeOf(ts.Name)) {
					continue
				}
				if doubleName.MatchString(ts.Name.Name) || defines(ts.Name.Name, doc(gd, ts)) {
					pass.Reportf(ts.Name.Pos(), "exported %s is a test double in a production package; move it to package %stest, or to a _test.go file if only this package's tests use it (Google best practices: test doubles)", ts.Name.Name, pkg)
				}
			}
		}
	}
	return nil, nil
}

// doc returns the doc comment of ts, a spec of gd, as go/doc reads it: the
// spec's own, or gd's when gd declares only ts.
func doc(gd *ast.GenDecl, ts *ast.TypeSpec) *ast.CommentGroup {
	if ts.Doc == nil && len(gd.Specs) == 1 {
		return gd.Doc
	}
	return ts.Doc
}

// defines reports whether the doc comment c defines the type name as a
// double. Its line breaks count as spaces.
func defines(name string, c *ast.CommentGroup) bool {
	m := doubleDoc.FindStringSubmatch(strings.Join(strings.Fields(c.Text()), " "))
	return len(m) > 1 && strings.EqualFold(m[1], name)
}
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/strenumcodec"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/strenumcodec"
	"github.com/jacaudi/tricorder/analyzers/testdouble"
```

Replacement 2 of 2. Replace

```go
		strenumcodec.Analyzer,
```

with

```go
		strenumcodec.Analyzer,
		testdouble.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy go test -count=1 ./analyzers/testdouble
```

Expected:

```
ok  	github.com/jacaudi/tricorder/analyzers/testdouble
```

- [ ] **Step 5: Add the `current/` case, the golden line(s) and the RULES.md rows.** 

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-strenumcodec"></a>TR-strenumcodec | String enum declares `MarshalJSON`, `MarshalText` or `UnmarshalJSON` | go-standards §4.3; D71, D92; Phase 3 design §5.3 | tricorder `strenumcodec` | ENFORCED | P3 |
```

with

```markdown
| <a id="tr-strenumcodec"></a>TR-strenumcodec | String enum declares `MarshalJSON`, `MarshalText` or `UnmarshalJSON` | go-standards §4.3; D71, D92; Phase 3 design §5.3 | tricorder `strenumcodec` | ENFORCED | P3 |
| <a id="tr-testdouble"></a>TR-testdouble | Exported type, not an interface, declared in a production file of a package whose name does not end in `test`, whose name starts with `Fake`, `Mock`, `Stub`, `Spy` or `Dummy` followed by the end of the name, a capital, a digit or `_` (`FakeStore`, not `Mockingbird`), or ends with `Fake(s)`, `Mock(s)`, `Stub(s)`, `Spy`, `Spies`, `Dummy` or `Dummies` after a lowercase letter or digit (`StoreFake`), or whose doc comment's first sentence defines it as a fake, stub, mock, spy, dummy or test double (`<T> is a fake …`; a mention such as "tests inject a fake" is not one) → move it to package `<pkg>test`, or to a `_test.go` file; `_test.go` and generated files, unexported and function-local types skipped. Known false positive (D153): an in-memory production implementation documented as "a fake …"; suppress with `//nolint:tricorder // testdouble: <why>`. Known miss: a package whose name merely ends in `test` (`latest`) | GD#interfaces, GB#test-double-and-helper-packages; D153, D196; Phase 5c addendum §5.8 | tricorder `testdouble` | ENFORCED | P5 |
```

Replacement 2 of 2. Replace

```markdown
| UP-73 | Accept interfaces, return concrete types; no producer-side interfaces "for mocking"; don't export test doubles | CRC#interfaces, GD#interfaces, GB#avoid-unnecessary-interfaces, GB#designing-effective-interfaces | ireturn; iface — missing: exported test doubles outside `<pkg>test` (P5) | PARTIAL | P5 |
```

with

```markdown
| UP-73 | Accept interfaces, return concrete types; no producer-side interfaces "for mocking"; no test doubles exported from production packages (shared ones go in `<pkg>test`) | CRC#interfaces, GD#interfaces, GB#avoid-unnecessary-interfaces, GB#designing-effective-interfaces | ireturn; iface; tricorder `testdouble` | ENFORCED | P5 |
```

Replace the whole of `e2e/testdata/current/expected.txt` with:

```
appendclone: appendclone.go:5
assertreuse: assertreuse_test.go:12
benchloop: gated_test.go:12
benchloop: gated_test.go:6
blankvar: blankvar.go:11
boundarycopy: boundarycopy.go:10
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
constbytes: constbytes.go:9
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
initstyle: initstyle.go:9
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
printfstyle: printfstyle.go:7
ptrstringer: ptrstringer.go:14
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
testdouble: testdouble.go:5
testifymix: testifymix_test.go:12
testpanic: testpanic_test.go:7
testrelpath: testrelpath_test.go:9
timeunit: timeunit.go:7
tlsfloor: net.go:10
typednilerr: typednilerr.go:16
versionvars: cmd/tool/main.go:3
```

Create `e2e/testdata/current/testdouble.go`:

```go
package fixture

// TestdoubleFake is exported from production code; testdouble wants it in a
// fixturetest package or a _test.go file.
type TestdoubleFake struct{}
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -250,0 +251 @@ tricorder/refrecv up059/up059.go:25
+tricorder/testdouble up073/up073.go:34
```

then `257 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy mkdir -p /tmp/go-tricorder-phase5c
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5c/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy bash /tmp/go-tricorder-phase5c/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c /tmp/go-tricorder-phase5c/churn-out testdouble
```

Expected: `stormglass … testdouble=0`, `fleet-cli … testdouble=0`, `diyddns … testdouble=0`. Addendum §5.8: 0/0/0.

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy git add RULES.md analyzers/testdouble/doc.go analyzers/testdouble/testdata analyzers/testdouble/testdouble.go analyzers/testdouble/testdouble_test.go e2e/testdata/current/expected.txt e2e/testdata/current/testdouble.go e2e/testdata/upstream/expected.txt tricorder.go
rtk proxy git commit -m "feat(testdouble): report exported test doubles in production packages" -m "Phase 5c addendum §5.8 (UP-73; D196): an exported non-interface type in a non-test file of a package whose name does not end in test is reported when its name starts with Fake, Mock, Stub, Spy or Dummy at a word boundary or ends with one after a lowercase letter or digit, or when its doc comment defines it as a fake, stub, mock, spy, dummy or test double; the advice is a <pkg>test package or a _test.go file." -m "RULES.md: TR-testdouble and UP-73 ENFORCED. The upstream golden gains testdouble up073/up073.go:34 (257 lines). Churn: stormglass 0, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(testdouble): report exported test doubles in production packages`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 9: `typealias` (addendum §5.9, D194; UP-81), with the `up081` amendment

**Files:**
- Create: `analyzers/typealias/doc.go`, `analyzers/typealias/testdata/a/a_test.go`, `analyzers/typealias/testdata/a/dot.go`, `analyzers/typealias/testdata/a/gen.go`, `analyzers/typealias/testdata/a/go.mod`, `analyzers/typealias/testdata/a/ignored.go`, `analyzers/typealias/testdata/a/other/other.go`, `analyzers/typealias/testdata/a/reported.go`, `analyzers/typealias/typealias.go`, `analyzers/typealias/typealias_test.go`, `e2e/testdata/current/typealias.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `e2e/testdata/upstream/up081/up081.go`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `exprident.Print`, `scope.Files`.
- Produces: `typealias.Analyzer`.

- [ ] **Step 1: Write the failing tests.** 

Create `analyzers/typealias/testdata/a/a_test.go`:

```go
package a

// Test files are checked. The known false positive (design §5.9): a literal
// aliased so values passed as a []struct{…} parameter take the short name.
type pb = struct { // want `^type pb = struct\{status int; body string\} is an alias; declare a defined type,`
	status int
	body   string
}

func send(cases []struct {
	status int
	body   string
}) int {
	return len(cases)
}

var _ = send([]pb{{status: 200, body: "ok"}})
```

Create `analyzers/typealias/testdata/a/dot.go`:

```go
package a

import . "a/other"

// A dot import makes another package's type look local; it is still
// cross-package.
type dotThing = Thing
```

Create `analyzers/typealias/testdata/a/gen.go`:

```go
// Code generated by hand for this test. DO NOT EDIT.

package a

type generatedID = string
```

Create `analyzers/typealias/testdata/a/go.mod`:

```
module a

go 1.27
```

Create `analyzers/typealias/testdata/a/ignored.go`:

```go
package a

import (
	"bytes"
	"io"
	"sync/atomic"

	"a/other"
)

// Aliases of other packages' types are the migration and re-export shape.
type Buffer = bytes.Buffer

type Reader = io.Reader

type thing = other.Thing

type counter = atomic.Pointer[int]

type otherSource = other.Source[string]

// Pointer literals: a defined pointer type has no methods, so it would lose
// the pointee's.
type configRef = *Config

type intRef = *int

type ptrTo[T any] = *T

// A doc comment with Deprecated: marks a migration alias, whether it is the
// spec's doc or the doc of a declaration with one spec.
type (
	// Deprecated: use Config.
	OldConfig = Config
)

// Deprecated: use string.
type OldID = string

// OldNames lists names.
//
// Deprecated: use []string.
type OldNames = []string

// Deprecated: use Config.
type (
	LegacyConfig = Config
)

// Defined types are not aliases.
type Name string

type Names []string

type Doer interface{ Do() }
```

Create `analyzers/typealias/testdata/a/other/other.go`:

```go
// Package other declares types that package a aliases from outside.
package other

// Thing is a type of another package.
type Thing struct{ n int }

// Source is a generic interface of another package.
type Source[T any] interface{ Get() T }
```

Create `analyzers/typealias/testdata/a/reported.go`:

```go
package a

// An alias of a predeclared interface adds nothing (branch 1).
type value = any // want `^type value = any is an alias of a predeclared interface and adds nothing; use any directly \(Google style: type aliases\)$`

type failure = error // want `^type failure = error is an alias of a predeclared interface and adds nothing; use error directly \(Google style: type aliases\)$`

type key = comparable // want `^type key = comparable is an alias of a predeclared interface and adds nothing; use comparable directly \(Google style: type aliases\)$`

// An alias of an interface literal, or of an interface of this package, is
// better a defined interface type (branch 2).
type closer = interface{ Close() error } // want `^type closer = interface\{Close\(\) error\} is an alias; declare the interface as a defined type, type closer interface\{Close\(\) error\} \(Google style: type aliases\)$`

type anything = interface{} // want `^type anything = interface\{\} is an alias; declare the interface as a defined type, type anything interface\{\} \(Google style: type aliases\)$`

// Store is an interface of this package.
type Store interface{ Get(k string) string }

type store = Store // want `^type store = Store is an alias; declare the interface as a defined type, type store Store \(Google style: type aliases\)$`

// Getter is a generic interface of this package.
type Getter[T any] interface{ Get() T }

type intGetter = Getter[int] // want `^type intGetter = Getter\[int\] is an alias; declare the interface as a defined type, type intGetter Getter\[int\] \(Google style: type aliases\)$`

// An alias of this package's alias of an interface aliases an interface
// too.
type viaAlias = value // want `^type viaAlias = value is an alias; declare the interface as a defined type, type viaAlias value \(Google style: type aliases\)$`

// An alias of another predeclared type gives no type safety (branch 3).
type ID = string // want `^type ID = string is an alias, so ID gives no type safety over string; declare a defined type, type ID string, which then needs explicit conversions where a string is passed and is a different type to type switches, %T and reflection \(Google style: type aliases\)$`

type count = int // want `^type count = int is an alias, so count gives no type safety over int`

type octet = byte // want `^type octet = byte is an alias, so octet gives no type safety over byte`

type char = rune // want `^type char = rune is an alias, so char gives no type safety over rune`

type flag = (bool) // want `^type flag = \(bool\) is an alias, so flag gives no type safety over \(bool\)`

// A generic alias prints with its type parameter list as written.
type label[T any] = string // want `^type label\[T any\] = string is an alias, so label\[T any\] gives no type safety over string; declare a defined type, type label\[T any\] string,`

// An alias of an unnamed type literal other than a pointer (branch 4).
type names = []string // want `^type names = \[\]string is an alias; declare a defined type, type names \[\]string, for which \[\]string values still assign, but \[\]names, map elements and func signatures become distinct types, as do type switches, %T and reflection \(Google style: type aliases\)$`

type grid = [3][3]int // want `^type grid = \[3\]\[3\]int is an alias; declare a defined type, type grid \[3\]\[3\]int,`

type index = map[string]int // want `^type index = map\[string\]int is an alias; declare a defined type, type index map\[string\]int,`

type handler = func(int) error // want `^type handler = func\(int\) error is an alias; declare a defined type, type handler func\(int\) error,`

type events = <-chan int // want `^type events = <-chan int is an alias; declare a defined type, type events <-chan int,`

type point = struct{ x, y int } // want `^type point = struct\{x, y int\} is an alias; declare a defined type, type point struct\{x, y int\},`

type Set[T comparable] = map[T]struct{} // want `^type Set\[T comparable\] = map\[T\]struct\{\} is an alias; declare a defined type, type Set\[T comparable\] map\[T\]struct\{\}, for which map\[T\]struct\{\} values still assign, but \[\]Set\[T comparable\],`

type Pair[K comparable, V any] = struct { // want `^type Pair\[K comparable, V any\] = struct\{key K; val V\} is an alias; declare a defined type,`
	key K
	val V
}

// A source text longer than 40 characters prints as an ellipsis.
type wide = struct{ first, second, third, fourth string } // want `^type wide = … is an alias; declare a defined type, type wide …, for which … values still assign,`

// An alias of a named type of this package (branch 5).

// Config is a defined type of this package.
type Config struct{ name string }

type Settings = Config // want `^type Settings = Config aliases a type of this package; use Config, or mark the alias // Deprecated: when it serves a migration \(Google style: type aliases\)$`

// An alias of this package's alias names a type of this package too.
type settings = Settings // want `^type settings = Settings aliases a type of this package; use Settings,`

// List is a generic type of this package.
type List[T any] []T

type Ints = List[int] // want `^type Ints = List\[int\] aliases a type of this package; use List\[int\],`

type Vec[T any] = List[T] // want `^type Vec\[T any\] = List\[T\] aliases a type of this package; use List\[T\],`

// A defined pointer type of this package is a named type, not a pointer
// literal.
type ref *Config

type cref = ref // want `^type cref = ref aliases a type of this package; use ref,`

// Each alias of a group is judged on its own, and the group's doc is not
// the doc of any of its specs.

// Deprecated: the group's doc is not a spec's when the group has two.
type (
	first  = string // want `^type first = string is an alias, so first gives no type safety`
	second = Config // want `^type second = Config aliases a type of this package`
)

// Local aliases are reported, a type parameter's included.
func local() {
	type word = string // want `^type word = string is an alias, so word gives no type safety`
	var w word
	_ = w
}

func generic[T any](v T) T {
	type elem = T // want `^type elem = T aliases a type of this package; use T,`
	var e elem = v
	return e
}
```

Create `analyzers/typealias/typealias_test.go`:

```go
package typealias_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/typealias"
)

func TestTypealias(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), typealias.Analyzer, "./...")
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy go test -count=1 ./analyzers/typealias
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/analyzers/typealias [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/typealias: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c/analyzers/typealias
```

- [ ] **Step 3: Implement.** The analyzer and the `All()` line.

Create `analyzers/typealias/doc.go`:

```go
// Package typealias reports a type alias that is not a migration aid: an
// alias, generic or not, of a predeclared type, of an unnamed type literal
// other than a pointer, or of a type declared in this package, unless its
// doc comment says Deprecated: (Google style: type aliases; go-standards
// §4.1; Phase 5c addendum §5.9).
//
// Aliases of other packages' types, the migration and re-export shape, are
// not reported, and neither are pointer literals: a defined pointer type has
// no methods, so it would lose the pointee's.
//
// Known false positive (addendum §5.9): a literal aliased so that values of a
// []struct{…}-typed parameter can be written with the short name. Suppress it
// with //nolint:tricorder // typealias: <why>.
package typealias
```

Create `analyzers/typealias/typealias.go`:

```go
package typealias

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a type alias that is not a migration aid.
var Analyzer = &analysis.Analyzer{
	Name: "typealias",
	Doc:  "reports a type alias of a predeclared type, a type literal or a type of this package; declare a defined type or use the type (Google style: type aliases)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-typealias",
	Run:  run,
}

// The message formats, one per kind of right-hand side: %[1]s is the alias
// name with its type parameters, %[2]s the right-hand side.
const (
	predeclaredInterface = "type %[1]s = %[2]s is an alias of a predeclared interface and adds nothing; use %[2]s directly (Google style: type aliases)"
	anInterface          = "type %[1]s = %[2]s is an alias; declare the interface as a defined type, type %[1]s %[2]s (Google style: type aliases)"
	predeclared          = "type %[1]s = %[2]s is an alias, so %[1]s gives no type safety over %[2]s; declare a defined type, type %[1]s %[2]s, which then needs explicit conversions where a %[2]s is passed and is a different type to type switches, %%T and reflection (Google style: type aliases)"
	literal              = "type %[1]s = %[2]s is an alias; declare a defined type, type %[1]s %[2]s, for which %[2]s values still assign, but []%[1]s, map elements and func signatures become distinct types, as do type switches, %%T and reflection (Google style: type aliases)"
	local                = "type %[1]s = %[2]s aliases a type of this package; use %[2]s, or mark the alias // Deprecated: when it serves a migration (Google style: type aliases)"
)

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			gd, ok := n.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				return true
			}
			for _, spec := range gd.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok || !ts.Assign.IsValid() || strings.Contains(doc(gd, ts).Text(), "Deprecated:") {
					continue
				}
				if format := message(pass, ts.Type); format != "" {
					pass.Reportf(ts.Name.Pos(), format, name(ts), exprident.Print(ts.Type))
				}
			}
			return true
		})
	}
	return nil, nil
}

// message returns the message format for an alias of rhs, or "" when the
// alias is not reported: rhs is a pointer literal, or names a type of
// another package (through a dot import too).
func message(pass *analysis.Pass, rhs ast.Expr) string {
	switch ast.Unparen(rhs).(type) {
	case *ast.StarExpr:
		return ""
	case *ast.InterfaceType:
		return anInterface
	case *ast.ArrayType, *ast.ChanType, *ast.FuncType, *ast.MapType, *ast.StructType:
		return literal
	}
	obj := typeName(pass.TypesInfo, rhs)
	switch {
	case obj == nil, obj.Pkg() != nil && obj.Pkg() != pass.Pkg:
		return ""
	case obj.Parent() == types.Universe && types.IsInterface(obj.Type()): // any, error, comparable
		return predeclaredInterface
	case obj.Parent() == types.Universe:
		return predeclared
	case isInterface(obj.Type()):
		return anInterface
	}
	return local
}

// typeName returns the type name rhs denotes, the generic type of an
// instantiation included, or nil when rhs is qualified by a package name.
func typeName(info *types.Info, rhs ast.Expr) *types.TypeName {
	e := ast.Unparen(rhs)
	switch x := e.(type) {
	case *ast.IndexExpr:
		e = x.X
	case *ast.IndexListExpr:
		e = x.X
	}
	id, ok := e.(*ast.Ident)
	if !ok {
		return nil
	}
	obj, _ := info.Uses[id].(*types.TypeName)
	return obj
}

// isInterface reports whether t is an interface type, looking through
// aliases. A type parameter, whose underlying type is its constraint, is not
// one.
func isInterface(t types.Type) bool {
	if _, ok := types.Unalias(t).(*types.TypeParam); ok {
		return false
	}
	return types.IsInterface(t)
}

// doc returns ts's doc comment as go/doc reads it: the spec's own, or the
// declaration's when the declaration has one spec and the spec has none.
func doc(gd *ast.GenDecl, ts *ast.TypeSpec) *ast.CommentGroup {
	if ts.Doc == nil && len(gd.Specs) == 1 {
		return gd.Doc
	}
	return ts.Doc
}

// name returns ts's alias name with its type parameter list as written, as
// in Set[T comparable].
func name(ts *ast.TypeSpec) string {
	if ts.TypeParams == nil {
		return ts.Name.Name
	}
	params := make([]string, 0, len(ts.TypeParams.List))
	for _, field := range ts.TypeParams.List {
		names := make([]string, 0, len(field.Names))
		for _, id := range field.Names {
			names = append(names, id.Name)
		}
		params = append(params, strings.Join(names, ", ")+" "+types.ExprString(field.Type))
	}
	return ts.Name.Name + "[" + strings.Join(params, ", ") + "]"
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
	"github.com/jacaudi/tricorder/analyzers/typealias"
```

Replacement 2 of 2. Replace

```go
		tlsfloor.Analyzer,
```

with

```go
		tlsfloor.Analyzer,
		typealias.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy go test -count=1 ./analyzers/typealias
```

Expected:

```
ok  	github.com/jacaudi/tricorder/analyzers/typealias
```

- [ ] **Step 5: Add the `current/` case, the `up081` amendment, the golden line and the RULES.md rows.** 

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-tlsfloor"></a>TR-tlsfloor | `tls.Config` `MinVersion` missing or below TLS 1.3 | go-standards §15.1; D22; design §6.5 | tricorder `tlsfloor` | ENFORCED | P1 |
```

with

```markdown
| <a id="tr-tlsfloor"></a>TR-tlsfloor | `tls.Config` `MinVersion` missing or below TLS 1.3 | go-standards §15.1; D22; design §6.5 | tricorder `tlsfloor` | ENFORCED | P1 |
| <a id="tr-typealias"></a>TR-typealias | Type alias, generic or not, local ones included, of a predeclared interface (`any`, `error`, `comparable` → use it directly), of another interface, literal or declared in this package (→ a defined interface type), of another predeclared type or an unnamed type literal other than a pointer (→ a defined type), or of another type declared in this package (→ use it, or mark the alias `// Deprecated:`); skipped when the alias's doc comment (the spec's, or the declaration's when it has one spec) contains `Deprecated:`; aliases of other packages' types (the migration and re-export shape, dot imports included) and pointer literals (a defined pointer type loses the pointee's methods) are not reported; `_test.go` files included. Known false positive: a literal aliased so that values of a `[]struct{…}`-typed parameter take the short name (diyddns `internal/client/enroll/oidc_test.go:71`); suppress with `//nolint:tricorder // typealias: <why>` | GD#type-aliases; D194; Phase 5c addendum §5.9 | tricorder `typealias` | ENFORCED | P5 |
```

Replacement 2 of 2. Replace

```markdown
| UP-81 | Type aliases only for migration | GD#type-aliases | — (type aliases outside migration) | GAP | P5 |
```

with

```markdown
| UP-81 | Type aliases are rare: mainly for migration, not where a defined type is needed | GD#type-aliases | tricorder `typealias` (cross-package aliases are the migration case) | ENFORCED | P5 |
```

Replace the whole of `e2e/testdata/current/expected.txt` with:

```
appendclone: appendclone.go:5
assertreuse: assertreuse_test.go:12
benchloop: gated_test.go:12
benchloop: gated_test.go:6
blankvar: blankvar.go:11
boundarycopy: boundarycopy.go:10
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
constbytes: constbytes.go:9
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
initstyle: initstyle.go:9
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
printfstyle: printfstyle.go:7
ptrstringer: ptrstringer.go:14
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
testdouble: testdouble.go:5
testifymix: testifymix_test.go:12
testpanic: testpanic_test.go:7
testrelpath: testrelpath_test.go:9
timeunit: timeunit.go:7
tlsfloor: net.go:10
typealias: typealias.go:4
typednilerr: typednilerr.go:16
versionvars: cmd/tool/main.go:3
```

Create `e2e/testdata/current/typealias.go`:

```go
package fixture

// typealiasID names a user; typealias wants a defined type.
type typealiasID = string
```

In `e2e/testdata/upstream/up081/up081.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
type Buffer = bytes.Buffer // UP-81: type alias not used for migration
```

with

```go
type Buffer = bytes.Buffer // UP-81 not reported (D194): cross-package alias, the migration and re-export shape (control)

// ID names a user.
type ID = string // UP-81: alias of a basic type gives no type safety
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -254,0 +255 @@ tricorder/timeunit up078/up078.go:8
+tricorder/typealias up081/up081.go:10
```

then `258 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy mkdir -p /tmp/go-tricorder-phase5c
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5c/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy bash /tmp/go-tricorder-phase5c/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c /tmp/go-tricorder-phase5c/churn-out typealias
```

Expected: `stormglass … typealias=0`, `fleet-cli … typealias=0`, `diyddns … typealias=1`. Addendum §5.9: 0/0/1, diyddns `internal/client/enroll/oidc_test.go:71` (§5.9's known false positive).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy git add RULES.md analyzers/typealias/doc.go analyzers/typealias/testdata analyzers/typealias/typealias.go analyzers/typealias/typealias_test.go e2e/testdata/current/expected.txt e2e/testdata/current/typealias.go e2e/testdata/upstream/expected.txt e2e/testdata/upstream/up081/up081.go tricorder.go
rtk proxy git commit -m "feat(typealias): report aliases of predeclared types, type literals and same-package types" -m "Phase 5c addendum §5.9 (UP-81; D194): type A = B is reported when B is a predeclared type, an unnamed type literal other than a pointer, or a named type of this package, generic and local aliases included, unless the doc of A says Deprecated:; one of five messages names the fix. Cross-package aliases, the migration and re-export case, are left alone." -m "The upstream fixture up081 gains the ID alias of string (line 10) and line 7's comment marks the cross-package control. RULES.md: TR-typealias and UP-81 ENFORCED. The upstream golden gains typealias up081/up081.go:10 (258 lines). Churn: stormglass 0, fleet-cli 0, diyddns 1 (oidc_test.go:71, the addendum's known false positive)." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(typealias): report aliases of predeclared types, type literals and same-package types`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 10: `ptrparam` (addendum §5.10, D195; UP-71), with `objident.UsedAsValues` (moves `chandir`'s) and `internal/optionident` (moves `optionstyle`'s)
Kind: refactor

**Files:**
- Create: `analyzers/ptrparam/doc.go`, `analyzers/ptrparam/ptrparam.go`, `analyzers/ptrparam/ptrparam_test.go`, `analyzers/ptrparam/testdata/a/a_test.go`, `analyzers/ptrparam/testdata/a/ext/ext.go`, `analyzers/ptrparam/testdata/a/external.go`, `analyzers/ptrparam/testdata/a/gen.go`, `analyzers/ptrparam/testdata/a/go.mod`, `analyzers/ptrparam/testdata/a/ignored.go`, `analyzers/ptrparam/testdata/a/reported.go`, `e2e/testdata/current/ptrparam.go`, `internal/objident/testdata/values/go.mod`, `internal/objident/testdata/values/values.go`, `internal/optionident/doc.go`, `internal/optionident/optionident.go`, `internal/optionident/optionident_test.go`, `internal/optionident/testdata/a/a.go`, `internal/optionident/testdata/a/go.mod`, `internal/optionident/testdata/a/other/other.go`
- Modify: `RULES.md`, `analyzers/chandir/chandir.go`, `analyzers/optionstyle/optionstyle.go`, `e2e/testdata/current/expected.txt`, `internal/objident/doc.go`, `internal/objident/objident.go`, `internal/objident/objident_test.go`, `tricorder.go`
- Regenerated (never hand-edited): `e2e/testdata/upstream/expected.txt`

**Interfaces:**
- Consumes: `ifaceident.Foreign`, `exprident.AddressOf`, `stmtident.IsVar`, `typeident.IsError` (moved with `IsOption`), `scope.Files`.
- Produces: `objident.UsedAsValues(info *types.Info, files []*ast.File) map[types.Object]bool`; `optionident.IsOption(pkg *types.Package, t types.Type) bool`; `ptrparam.Analyzer`.
  `chandir` calls `objident.UsedAsValues` and `optionstyle` calls `optionident.IsOption`; their tests, testdata, golden lines, `current/` lines and churn are unchanged (`Kind: refactor`).

- [ ] **Step 1: Write the failing tests.** 

Create `analyzers/ptrparam/ptrparam_test.go`:

```go
package ptrparam_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/ptrparam"
)

func TestPtrparam(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), ptrparam.Analyzer, "./...")
}
```

Create `analyzers/ptrparam/testdata/a/a_test.go`:

```go
package a

// Test files are checked.
func label(name *string) string { // want `^name is a \*string read only as \*name`
	return "[" + *name + "]"
}
```

Create `analyzers/ptrparam/testdata/a/ext/ext.go`:

```go
// Package ext declares an interface whose method signature fixes package a's
// method.
package ext

// Setter stores a value.
type Setter interface {
	Set(v *string) string
}
```

Create `analyzers/ptrparam/testdata/a/external.go`:

```go
package a

// A declaration without a body, implemented elsewhere, has no uses.
func external(p *int) int
```

Create `analyzers/ptrparam/testdata/a/gen.go`:

```go
// Code generated by hand for this test. DO NOT EDIT.

package a

func generatedGreet(name *string) string { return *name }
```

Create `analyzers/ptrparam/testdata/a/go.mod`:

```
module a

go 1.27
```

Create `analyzers/ptrparam/testdata/a/ignored.go`:

```go
package a

import (
	"fmt"
	"io"

	"a/ext"
)

// A nil check makes the pointer an optional value.
func orDefault(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// A write through the pointer makes it an out-parameter.
func reset(n *int) { *n = 0 }

func grow(n *int) { *n += 2 }

func bump(n *int) { *n++ }

func swap(a, b *int) { *a, *b = *b, *a }

func last(n *int) {
	for *n = range 3 {
	}
}

func lastValue(n *int) {
	for _, *n = range []int{1, 2} {
	}
}

// A use of p itself passes the pointer on.
func parse(s string, n *int) error {
	_, err := fmt.Sscan(s, n)
	return err
}

func identical(a, b *int) bool { return a == b }

func keep(n *int) *int { return n }

func copyOf(n *int) int {
	m := n
	return *m
}

// Taking the address of *p, explicitly or through a pointer method, hands
// the pointee on.
type level int

func (l *level) raise() { *l++ }

func addr(n *int) *int { return &*n }

func raiseAll(l *level) { (*l).raise() }

// Unused and unnamed parameters are unparam's.
func unused(s *string) {}

func blank(_ *string) {}

func unnamed(*string) {}

// Pointers to other types: gocritic's reference types and non-alias
// interfaces, structs and slices.
type config struct{ name string }

func refs(m *map[string]int, c *chan int, s *[]int, cfg *config) int {
	return len(*m) + len(*c) + len(*s) + len((*cfg).name)
}

func ifaces(r *io.Reader, e *error, s *fmt.Stringer) string {
	return fmt.Sprint(*r, *e, *s)
}

// Pointers to type parameters, through an alias too, whatever the
// constraint.
func param[T any, S ~string](t *T, s *S) (T, S) { return *t, *s }

func aliasedParam[T any](v T) T {
	type elem = T
	get := func(p *elem) T { return *p }
	return get(&v)
}

// A method whose signature an interface fixes: one of a directly imported
// package, or one of this package.
type store struct{}

var _ ext.Setter = store{}

func (store) Set(v *string) string { return *v }

type getter interface{ get(p *string) string }

func (store) get(p *string) string { return *p }

// A function used as a value has the signature its consumer dictates.
func byLen(a, b *string) int { return len(*a) - len(*b) }

func sortWith(less func(a, b *string) int) { _ = less }

func useByLen() { sortWith(byLen) }

func handlerFor(n *int) int { return *n }

var handler = handlerFor

// Function literals not bound to a local variable that is only called: passed,
// returned, stored in a field or a package-level variable, given a named
// function type, reassigned, or bound to a variable that is passed on.
type reading func(p *int) int

type holder struct{ read func(p *int) int }

func literalsIgnored() any {
	sortWith(func(a, b *string) int { return len(*a) - len(*b) })
	h := holder{read: func(p *int) int { return *p }}
	var named reading = func(p *int) int { return *p }
	var assigned func(*int) int
	assigned = func(p *int) int { return *p }
	passed := func(p *int) int { return *p }
	n := 1
	_ = h.read(&n) + named(&n) + assigned(&n)
	return passed
}

var topLevel = func(p *int) int { return *p }

func useTopLevel() int {
	n := 1
	return topLevel(&n)
}

func returnsLiteral() func(*int) int {
	return func(p *int) int { return *p }
}

// An option constructor is optionstyle's: it already says take the value.
type Option func(*config)

func WithName(name *string) Option {
	return func(c *config) { c.name = *name }
}
```

Create `analyzers/ptrparam/testdata/a/reported.go`:

```go
package a

import (
	"fmt"
	"io"
	"time"
)

// A pointer to a basic type read only as *p.
func greet(name *string) string { // want `^name is a \*string read only as \*name; take the string value instead, and callers then dereference at the call, so a nil argument panics there \(Go code review comments: pass values\)$`
	return "hello " + *name
}

// Reads through parentheses, and several reads, still only read.
func double(n *int) int { // want `^n is a \*int read only as \*n; take the int value instead,`
	return (*n) + *(n)
}

// byte and rune are basic types; each name in a field list is judged on its
// own.
func same(b *byte, r *rune) bool { // want `^b is a \*byte read only as \*b; take the byte value instead,` `^r is a \*rune read only as \*r; take the rune value instead,`
	return rune(*b) == *r
}

func sum(x, y *float64) float64 { // want `^x is a \*float64 read only as \*x` `^y is a \*float64 read only as \*y`
	return *x + *y
}

// A named type whose underlying type is basic, of this package or another.
type ID string

func lookup(id *ID) string { // want `^id is a \*ID read only as \*id; take the ID value instead,`
	return string(*id)
}

func wait(d *time.Duration) { // want `^d is a \*time.Duration read only as \*d; take the time.Duration value instead,`
	time.Sleep(*d)
}

// A pointer to an alias of an interface, which gocritic's ptrToRefParam
// misses.
func describe(v *any) string { // want `^v is a \*any read only as \*v; take the any value instead,`
	return fmt.Sprint(*v)
}

type reader = io.Reader

func drain(r *reader) ([]byte, error) { // want `^r is a \*reader read only as \*r; take the reader value instead,`
	return io.ReadAll(*r)
}

// The parameter type may be an alias of the pointer type.
type text = *string

func show(s text) string { // want `^s is a \*string read only as \*s; take the string value instead,`
	return *s
}

// Reads in a function literal are reads. Known false positive (addendum
// §5.10): a callback that reads the pointee later to see changes made
// elsewhere.
func later(n *int) func() int { // want `^n is a \*int read only as \*n`
	return func() int { return *n }
}

// Methods whose signature no interface fixes, generic functions, and
// unnamed results.
type counter int

func (c counter) add(n *int) int { // want `^n is a \*int read only as \*n`
	return int(c) + *n
}

func pick[T any](v T, s *string) (T, string) { // want `^s is a \*string read only as \*s`
	return v, *s
}

// A method whose name matches a method of this package's interface, but not
// its signature, is not fixed by it.
type namer interface{ name(p *string) string }

type person struct{}

func (person) name(p *int) string { // want `^p is a \*int read only as \*p`
	return fmt.Sprint(*p)
}

// A function literal bound to a local variable that is only ever called.
func literals() string {
	format := func(p *float64) string { // want `^p is a \*float64 read only as \*p`
		return fmt.Sprint(*p)
	}
	var quote = func(s *string) string { // want `^s is a \*string read only as \*s`
		return "'" + *s + "'"
	}
	var count func(*int) int = func(n *int) int { // want `^n is a \*int read only as \*n`
		return *n
	}
	x, s, n := 1.5, "a", 2
	defer format(&x)
	return format(&x) + (quote)(&s) + fmt.Sprint(count(&n))
}
```

In `internal/objident/objident_test.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
		t.Error(`Builtin(info, nosuch(), "nosuch") = true, want false: nosuch is not predeclared`)
	}
}
```

with

```go
		t.Error(`Builtin(info, nosuch(), "nosuch") = true, want false: nosuch is not predeclared`)
	}
}

// reportValues reports, at every function declaration, whether UsedAsValues
// finds it used as a value.
var reportValues = &analysis.Analyzer{
	Name: "reportvalues",
	Doc:  "reports what UsedAsValues finds for each function declaration",
	Run: func(pass *analysis.Pass) (any, error) {
		used := UsedAsValues(pass.TypesInfo, pass.Files)
		for _, f := range pass.Files {
			for _, decl := range f.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok {
					continue
				}
				if used[pass.TypesInfo.Defs[fn.Name]] {
					pass.Reportf(fn.Name.Pos(), "used as a value")
				} else {
					pass.Reportf(fn.Name.Pos(), "called only")
				}
			}
		}
		return nil, nil
	},
}

func TestUsedAsValues(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "values"), reportValues, "./...")
}
```

Create `internal/objident/testdata/values/go.mod`:

```
module values

go 1.26
```

Create `internal/objident/testdata/values/values.go`:

```go
package values

func called() {} // want `called only`

func deferred() {} // want `called only`

func started() {} // want `called only`

func parenthesized() {} // want `called only`

func recursive(n int) int { // want `called only`
	if n == 0 {
		return 0
	}
	return recursive(n - 1)
}

func calls() { // want `called only`
	called()
	defer deferred()
	go started()
	(parenthesized)()
	_ = recursive(1)
	generic[int]()
	pair[int, string]()
	T{}.method()
}

func assigned() {} // want `used as a value`

var handler func() = assigned

func passed() {} // want `used as a value`

func run(f func()) { f() } // want `called only`

func passes() { run(passed) } // want `called only`

func returned() {} // want `used as a value`

func returns() func() { return returned } // want `called only`

// T has methods called, taken as method values and as method expressions.
type T struct{}

func (T) method() {} // want `called only`

func (T) bound() {} // want `used as a value`

func (T) expression() {} // want `used as a value`

var (
	boundValue      = T{}.bound
	expressionValue = T.expression
)

// A use of an instantiation matches the generic declaration.
func generic[E any]() {} // want `called only`

func pair[K, V any]() {} // want `called only`

func instantiated[E any]() {} // want `used as a value`

var instance = instantiated[int]
```

Create `internal/optionident/optionident_test.go`:

```go
package optionident

import (
	"go/ast"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportOptions reports, at every declared type and variable name, whether
// IsOption finds its type an option type of the package.
var reportOptions = &analysis.Analyzer{
	Name: "reportoptions",
	Doc:  "reports what optionident.IsOption finds",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				var names []*ast.Ident
				switch spec := n.(type) {
				case *ast.TypeSpec:
					names = []*ast.Ident{spec.Name}
				case *ast.ValueSpec:
					names = spec.Names
				}
				for _, id := range names {
					verdict := "not option"
					if IsOption(pass.Pkg, pass.TypesInfo.Defs[id].Type()) {
						verdict = "option"
					}
					pass.Reportf(id.Pos(), "%s", verdict)
				}
				return true
			})
		}
		return nil, nil
	},
}

func TestIsOption(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportOptions, "./...")
}
```

Create `internal/optionident/testdata/a/a.go`:

```go
package a

import "a/other"

type config struct{ n int } // want `^not option$`

// Option types: a func type taking *S, with no result or an error result,
// or an interface of one unexported method taking *S.
type (
	Option      func(*config)               // want `^option$`
	ErrOption   func(*config) error         // want `^option$`
	IfaceOption interface{ apply(*config) } // want `^option$`
	marker      interface{ apply(*config) } // want `^option$`
	EmbedOption interface{ marker }         // want `^option$`
)

// An alias of an option type is one, and the checks look through an alias of
// the pointer type.
type (
	OptAlias         = Option     // want `^option$`
	cfgPtr           = *config    // want `^not option$`
	AliasParamOption func(cfgPtr) // want `^option$`
)

// A defined struct type is a struct.
type namedConfig config // want `^not option$`

type NamedOption func(*namedConfig) // want `^option$`

// A generic type is judged by its declaration: *T is not a pointer to a
// struct, *config is.
type (
	GenOption[T any] func(*T)      // want `^not option$`
	GenConfig[T any] func(*config) // want `^option$`
)

// Not option types.
type (
	ValOption  func(config)                // want `^not option$`
	TwoParams  func(*config, int)          // want `^not option$`
	BoolResult func(*config) bool          // want `^not option$`
	PtrInt     func(*int)                  // want `^not option$`
	Exported   interface{ Apply(*config) } // want `^not option$`
	TwoMethods interface {                 // want `^not option$`
		apply(*config)
		check(*config)
	}
	NoParamIface interface{ apply() } // want `^not option$`
	Empty        any                  // want `^not option$`
)

// Another package's option type is not an option type of this package; an
// unnamed func type is not one either.
var (
	foreign  other.Option   // want `^not option$`
	unnamed  func(*config)  // want `^not option$`
	instance GenConfig[int] // want `^option$`
)
```

Create `internal/optionident/testdata/a/go.mod`:

```
module a

go 1.26
```

Create `internal/optionident/testdata/a/other/other.go`:

```go
package other

type settings struct{ n int } // want `^not option$`

// Option is an option type of this package, not of package a.
type Option func(*settings) // want `^option$`
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy go test -count=1 ./internal/objident ./internal/optionident ./analyzers/ptrparam
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
FAIL	github.com/jacaudi/tricorder/internal/objident [build failed]
FAIL	github.com/jacaudi/tricorder/internal/optionident [build failed]
FAIL	github.com/jacaudi/tricorder/analyzers/ptrparam [build failed]
FAIL
github.com/jacaudi/tricorder/analyzers/ptrparam: no non-test Go files in ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c/analyzers/ptrparam
# github.com/jacaudi/tricorder/internal/optionident [github.com/jacaudi/tricorder/internal/optionident.test]
internal/optionident/optionident_test.go:29:9: undefined: IsOption
# github.com/jacaudi/tricorder/internal/objident [github.com/jacaudi/tricorder/internal/objident.test]
internal/objident/objident_test.go:161:11: undefined: UsedAsValues
```

- [ ] **Step 3: Implement.** `objident.UsedAsValues` and `internal/optionident`, `chandir`'s and `optionstyle`'s switch to them, the analyzer and the `All()` line.

In `analyzers/chandir/chandir.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	asValue := funcsUsedAsValues(pass, pass.Files)
```

with

```go
	asValue := objident.UsedAsValues(pass.TypesInfo, pass.Files)
```

Replacement 2 of 2. Replace

```go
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
```

with

```go
	return nil, nil
```

In `analyzers/optionstyle/optionstyle.go`, make these 3 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 3. Replace

```go
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
```

with

```go
	"github.com/jacaudi/tricorder/internal/optionident"
	"github.com/jacaudi/tricorder/internal/scope"
```

Replacement 2 of 3. Replace

```go
			if res := fn.Signature().Results(); res.Len() != 1 || !isOption(pass.Pkg, res.At(0).Type()) {
```

with

```go
			if res := fn.Signature().Results(); res.Len() != 1 || !optionident.IsOption(pass.Pkg, res.At(0).Type()) {
```

Replacement 3 of 3. Replace

```go
}

// isOption reports whether t is an option type declared in pkg: a named type
// whose declared underlying type is func(*S) or func(*S) error, or an
// interface whose method set is one unexported method taking *S, where S's
// underlying type is a struct. A generic type is judged by its declaration,
// not by an instantiation.
func isOption(pkg *types.Package, t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Pkg() != pkg {
		return false
	}
	switch u := named.Origin().Underlying().(type) {
	case *types.Signature:
		return takesStructPointer(u) && (u.Results().Len() == 0 || u.Results().Len() == 1 && typeident.IsError(u.Results().At(0).Type()))
	case *types.Interface:
		if u.NumMethods() != 1 {
			return false
		}
		m := u.Method(0)
		return !m.Exported() && takesStructPointer(m.Signature())
	}
	return false
}

// takesStructPointer reports whether sig has exactly one parameter, a pointer
// to a type whose underlying type is a struct.
func takesStructPointer(sig *types.Signature) bool {
	if sig.Params().Len() != 1 {
		return false
	}
	ptr, ok := types.Unalias(sig.Params().At(0).Type()).(*types.Pointer)
	if !ok {
		return false
	}
	_, isStruct := ptr.Elem().Underlying().(*types.Struct)
	return isStruct
}

// nonStructPointer returns t's element type when t is a pointer to a type
```

with

```go
}

// nonStructPointer returns t's element type when t is a pointer to a type
```

Create `analyzers/ptrparam/doc.go`:

```go
// Package ptrparam reports a parameter of pointer-to-basic type, or of
// pointer to an alias of an interface (*any), that its function reads only
// as *p: no nil comparison, no write or address through it, no use of p
// itself. "If a function refers to its argument x only as *x throughout,
// then the argument shouldn't be a pointer" (Go code review comments: pass
// values; Google style: pass values; Phase 5c addendum §5.10).
//
// Function declarations and function literals bound to a local variable that
// is only called are checked. Signatures fixed elsewhere are skipped: methods
// matching an interface of a directly imported package or of this package,
// functions used as values, unbound function literals, and option
// constructors (optionstyle's). Pointers to maps, channels and non-alias
// interfaces are gocritic's ptrToRefParam.
//
// Known false positive (addendum §5.10): a pointee read repeatedly, in a loop
// or a callback, to see changes made elsewhere. Suppress it with
// //nolint:tricorder // ptrparam: <why>.
package ptrparam
```

Create `analyzers/ptrparam/ptrparam.go`:

```go
package ptrparam

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/ifaceident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/optionident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
)

// Analyzer reports a pointer parameter read only through the pointer.
var Analyzer = &analysis.Analyzer{
	Name: "ptrparam",
	Doc:  "reports a pointer-to-basic or pointer-to-interface-alias parameter read only as *p; take the value (Go code review comments: pass values)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-ptrparam",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	// Value uses are collected from every file, generated ones included, as
	// chandir does: a function referenced only from generated code still has
	// a forced signature.
	asValue := objident.UsedAsValues(info, pass.Files)
	for _, f := range scope.Files(pass, true) {
		called := calledOnly(info, f)
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				fn, ok := info.Defs[n.Name].(*types.Func)
				if ok && n.Body != nil && !asValue[fn] && !ifaceident.Foreign(pass.Pkg, fn) && !fixedHere(pass.Pkg, fn) {
					check(pass, fn.Signature(), n.Type, n.Body)
				}
			case *ast.AssignStmt:
				if len(n.Lhs) == len(n.Rhs) {
					for i, lhs := range n.Lhs {
						checkBound(pass, called, lhs, n.Rhs[i])
					}
				}
			case *ast.ValueSpec:
				if len(n.Names) == len(n.Values) {
					for i, name := range n.Names {
						checkBound(pass, called, name, n.Values[i])
					}
				}
			}
			return true
		})
	}
	return nil, nil
}

// checkBound checks value, the value a declaration gives lhs, when it is a
// function literal and lhs a local variable of an unnamed function type
// whose every use is as the function of a call: only the literal itself
// then dictates its signature.
func checkBound(pass *analysis.Pass, called map[*types.Var]bool, lhs, value ast.Expr) {
	lit, ok := ast.Unparen(value).(*ast.FuncLit)
	if !ok {
		return
	}
	id, ok := lhs.(*ast.Ident)
	if !ok {
		return
	}
	v, ok := pass.TypesInfo.Defs[id].(*types.Var)
	if !ok || v.Parent() == pass.Pkg.Scope() || !called[v] {
		return
	}
	if sig, ok := v.Type().(*types.Signature); ok {
		check(pass, sig, lit.Type, lit.Body)
	}
}

// check reports each parameter of a function with signature sig, type ft and
// body that is a pointer to a basic type or to an alias of an interface and
// is read only as *p. A function with an option result is optionstyle's.
func check(pass *analysis.Pass, sig *types.Signature, ft *ast.FuncType, body *ast.BlockStmt) {
	for v := range sig.Results().Variables() {
		if optionident.IsOption(pass.Pkg, v.Type()) {
			return
		}
	}
	for _, field := range ft.Params.List {
		for _, id := range field.Names {
			v, ok := pass.TypesInfo.Defs[id].(*types.Var)
			if !ok {
				continue
			}
			elem, ok := pointee(v.Type())
			if !ok || !readOnly(pass.TypesInfo, body, v) {
				continue
			}
			t := types.TypeString(elem, types.RelativeTo(pass.Pkg))
			pass.Reportf(id.Pos(), "%s is a *%s read only as *%[1]s; take the %[2]s value instead, and callers then dereference at the call, so a nil argument panics there (Go code review comments: pass values)", id.Name, t)
		}
	}
}

// pointee returns the type t points to when t, through aliases, is a pointer
// to a basic type, a named type whose underlying type is basic included, or
// to an alias of an interface (any). A type parameter, whose underlying type
// is its constraint, is neither; pointers to map, chan and non-alias
// interface types are gocritic's ptrToRefParam.
func pointee(t types.Type) (types.Type, bool) {
	ptr, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return nil, false
	}
	elem := ptr.Elem()
	if _, ok := types.Unalias(elem).(*types.TypeParam); ok {
		return nil, false
	}
	if _, ok := elem.(*types.Alias); ok && types.IsInterface(elem) {
		return elem, true
	}
	_, basic := elem.Underlying().(*types.Basic)
	return elem, basic
}

// readOnly reports whether body uses v at least once, function literals
// included, and every use is a read *v: each use is the operand of a *v, no
// *v is written through (*v = …, *v += …, *v++, a range key or value) or
// addressed (&*v, or a pointer method called on *v), so v itself, which a nil
// comparison or passing the pointer on would use, never appears alone.
func readOnly(info *types.Info, body *ast.BlockStmt, v *types.Var) bool {
	deref := func(e ast.Expr) bool {
		star, ok := ast.Unparen(e).(*ast.StarExpr)
		return ok && stmtident.IsVar(info, star.X, v)
	}
	uses, reads, written := 0, 0, false
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Ident:
			if info.Uses[n] == v {
				uses++
			}
		case *ast.StarExpr:
			if deref(n) {
				reads++
			}
		}
		written = written || writes(info, n, deref)
		return true
	})
	return uses > 0 && uses == reads && !written
}

// writes reports whether n assigns to an expression that deref matches,
// increments it, ranges into it or takes its address.
func writes(info *types.Info, n ast.Node, deref func(ast.Expr) bool) bool {
	switch n := n.(type) {
	case *ast.AssignStmt:
		return slices.ContainsFunc(n.Lhs, deref)
	case *ast.IncDecStmt:
		return deref(n.X)
	case *ast.RangeStmt:
		return deref(n.Key) || deref(n.Value)
	}
	x := exprident.AddressOf(info, n)
	return x != nil && deref(x)
}

// calledOnly returns the variables of f whose every use is as the function
// of a call, through parentheses.
func calledOnly(info *types.Info, f *ast.File) map[*types.Var]bool {
	callees := map[*ast.Ident]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
				callees[id] = true
			}
		}
		return true
	})
	called := map[*types.Var]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		if v, ok := info.Uses[id].(*types.Var); ok {
			prev, seen := called[v]
			called[v] = callees[id] && (prev || !seen)
		}
		return true
	})
	return called
}

// fixedHere reports whether fn is a method whose name and signature,
// receiver excluded, match a method of an interface type declared at
// package level in pkg, which fixes the signature as ifaceident.Foreign's
// imported interfaces do.
func fixedHere(pkg *types.Package, fn *types.Func) bool {
	if fn.Signature().Recv() == nil {
		return false
	}
	sc := pkg.Scope()
	for _, name := range sc.Names() {
		obj, ok := sc.Lookup(name).(*types.TypeName)
		if !ok {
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
	return false
}
```

In `internal/objident/doc.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
// functions, and what a name a suggestion writes would denote where it is
// written.
```

with

```go
// functions, what a name a suggestion writes would denote where it is
// written, and which declared functions are used as values.
```

In `internal/objident/objident.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
	return ok && name.Imported().Path() == path
}
```

with

```go
	return ok && name.Imported().Path() == path
}

// UsedAsValues returns the declared functions and methods referenced
// anywhere other than as the callee of a call: their signatures may be
// forced by a func type, so their parameters are not theirs to change.
// Uses are keyed by Origin so a use of an instantiated generic function or
// method matches its declaration.
func UsedAsValues(info *types.Info, files []*ast.File) map[types.Object]bool {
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
			if fn, ok := info.Uses[id].(*types.Func); ok {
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
```

Create `internal/optionident/doc.go`:

```go
// Package optionident recognizes functional-option types.
package optionident
```

Create `internal/optionident/optionident.go`:

```go
package optionident

import (
	"go/types"

	"github.com/jacaudi/tricorder/internal/typeident"
)

// IsOption reports whether t is an option type declared in pkg: a named type
// whose declared underlying type is func(*S) or func(*S) error, or an
// interface whose method set is one unexported method taking *S, where S's
// underlying type is a struct. A generic type is judged by its declaration,
// not by an instantiation.
func IsOption(pkg *types.Package, t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Pkg() != pkg {
		return false
	}
	switch u := named.Origin().Underlying().(type) {
	case *types.Signature:
		return takesStructPointer(u) && (u.Results().Len() == 0 || u.Results().Len() == 1 && typeident.IsError(u.Results().At(0).Type()))
	case *types.Interface:
		if u.NumMethods() != 1 {
			return false
		}
		m := u.Method(0)
		return !m.Exported() && takesStructPointer(m.Signature())
	}
	return false
}

// takesStructPointer reports whether sig has exactly one parameter, a pointer
// to a type whose underlying type is a struct.
func takesStructPointer(sig *types.Signature) bool {
	if sig.Params().Len() != 1 {
		return false
	}
	ptr, ok := types.Unalias(sig.Params().At(0).Type()).(*types.Pointer)
	if !ok {
		return false
	}
	_, isStruct := ptr.Elem().Underlying().(*types.Struct)
	return isStruct
}
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/printfstyle"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/printfstyle"
	"github.com/jacaudi/tricorder/analyzers/ptrparam"
```

Replacement 2 of 2. Replace

```go
		printfstyle.Analyzer,
```

with

```go
		printfstyle.Analyzer,
		ptrparam.Analyzer,
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy go test -count=1 ./internal/objident ./internal/optionident ./analyzers/ptrparam ./analyzers/chandir ./analyzers/optionstyle
```

Expected:

```
ok  	github.com/jacaudi/tricorder/internal/objident
ok  	github.com/jacaudi/tricorder/internal/optionident
ok  	github.com/jacaudi/tricorder/analyzers/ptrparam
ok  	github.com/jacaudi/tricorder/analyzers/chandir
ok  	github.com/jacaudi/tricorder/analyzers/optionstyle
```

- [ ] **Step 5: Add the `current/` case, the golden line(s) and the RULES.md rows.** 

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-printfstyle"></a>TR-printfstyle | Call that printf's analyzer classifies as a print or printf function, wrappers in any package included, whose signature fits (a final `...any`, after a string format for printf kinds); spread calls skipped. (1) A constant format containing `'%s'` or `"%s"` whose operand is a string, a `[]byte`, or has an `Error` or `String` method (`%q` prints other operands differently), outside `fmt.Sprintf` and `fmt.Appendf` (their output may feed SQL or a shell; D191), once per call, naming the first such form; `'%v'`/`"%v"` not reported. (2) A printf-kind call with operands whose format is a local variable whose one assignment is its declaration's constant string, or an unexported package-level variable declared with a constant string that no file of the package assigns, increments, ranges into or addresses, once per variable at its declaration → `const`; formats from parameters, fields, exported variables and calls not reported. (3) A string-literal format with no `%` and no operands, or the constant `"%v"` with one operand, in a call that is not Errorf-kind (C08) nor `fmt.Sprintf` (S1039, perfsprint), whose callee has a non-`f` sibling (`Printf` → `Print`, looked up on the receiver's type or in the callee's package) taking the callee's parameters without the format; a literal ending in `\n` only for `fmt` and `log` callees; callees with explicit type arguments skipped. `_test.go` files included. Known false positives (D153): a human-output call whose text is a protocol or another language's literal (`log.Printf("SET x='%s'", v)`); a wrapper sibling that formats differently from its `f` form; `"%v"` on a testing callee whose operand's text ends in `\n`; an unexported package-level format variable reassigned only in a `_test.go` file; suppress with `//nolint:tricorder // printfstyle: <why>` | GD#use-q, U#format-strings-outside-printf, GD#logging; D153, D191; Phase 5c addendum §5.1 | tricorder `printfstyle` | ENFORCED | P5 |
```

with

```markdown
| <a id="tr-printfstyle"></a>TR-printfstyle | Call that printf's analyzer classifies as a print or printf function, wrappers in any package included, whose signature fits (a final `...any`, after a string format for printf kinds); spread calls skipped. (1) A constant format containing `'%s'` or `"%s"` whose operand is a string, a `[]byte`, or has an `Error` or `String` method (`%q` prints other operands differently), outside `fmt.Sprintf` and `fmt.Appendf` (their output may feed SQL or a shell; D191), once per call, naming the first such form; `'%v'`/`"%v"` not reported. (2) A printf-kind call with operands whose format is a local variable whose one assignment is its declaration's constant string, or an unexported package-level variable declared with a constant string that no file of the package assigns, increments, ranges into or addresses, once per variable at its declaration → `const`; formats from parameters, fields, exported variables and calls not reported. (3) A string-literal format with no `%` and no operands, or the constant `"%v"` with one operand, in a call that is not Errorf-kind (C08) nor `fmt.Sprintf` (S1039, perfsprint), whose callee has a non-`f` sibling (`Printf` → `Print`, looked up on the receiver's type or in the callee's package) taking the callee's parameters without the format; a literal ending in `\n` only for `fmt` and `log` callees; callees with explicit type arguments skipped. `_test.go` files included. Known false positives (D153): a human-output call whose text is a protocol or another language's literal (`log.Printf("SET x='%s'", v)`); a wrapper sibling that formats differently from its `f` form; `"%v"` on a testing callee whose operand's text ends in `\n`; an unexported package-level format variable reassigned only in a `_test.go` file; suppress with `//nolint:tricorder // printfstyle: <why>` | GD#use-q, U#format-strings-outside-printf, GD#logging; D153, D191; Phase 5c addendum §5.1 | tricorder `printfstyle` | ENFORCED | P5 |
| <a id="tr-ptrparam"></a>TR-ptrparam | Parameter of pointer-to-basic type (`byte`, `rune` and named types whose underlying type is basic included) or of pointer to an alias of an interface (`*any`), used at least once and only as a read `*p` (no comparison with `nil`, no `*p = …`, `*p += …`, `*p++` or `range` into `*p`, no `&*p` or pointer method on `*p`, no use of `p` itself) → take the value; checks function declarations and function literals bound to a local variable of unnamed function type whose every use is as a call's function; skips methods whose name and signature match a method of an exported interface in a directly imported package or of an interface declared in this package, functions used as values, unbound function literals, functions with a functional-option result (`optionstyle`'s), pointers to type parameters, and `*map`, `*chan` and non-alias `*interface` parameters (gocritic `ptrToRefParam`); `_test.go` files included. Known false positive: a pointee read repeatedly, in a loop or callback, to see changes made elsewhere; suppress with `//nolint:tricorder // ptrparam: <why>` | U#pointers-to-interfaces, CRC#pass-values, GD#pass-values; D195; Phase 5c addendum §5.10 | tricorder `ptrparam` | ENFORCED | P5 |
```

Replacement 2 of 2. Replace

```markdown
| UP-71 | No pointers to interfaces; don't pass `*string` just to save bytes | U#pointers-to-interfaces, CRC#pass-values, GD#pass-values | gocritic `ptrToRefParam` — missing: `*string` param only dereferenced (P5) | PARTIAL | P5 |
```

with

```markdown
| UP-71 | Almost never a pointer to an interface; don't pass `*string` just to save bytes | U#pointers-to-interfaces, CRC#pass-values, GD#pass-values | gocritic `ptrToRefParam`; tricorder `ptrparam` | ENFORCED | P5 |
```

Replace the whole of `e2e/testdata/current/expected.txt` with:

```
appendclone: appendclone.go:5
assertreuse: assertreuse_test.go:12
benchloop: gated_test.go:12
benchloop: gated_test.go:6
blankvar: blankvar.go:11
boundarycopy: boundarycopy.go:10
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
constbytes: constbytes.go:9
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
initstyle: initstyle.go:9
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
printfstyle: printfstyle.go:7
ptrparam: ptrparam.go:4
ptrstringer: ptrstringer.go:14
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
testdouble: testdouble.go:5
testifymix: testifymix_test.go:12
testpanic: testpanic_test.go:7
testrelpath: testrelpath_test.go:9
timeunit: timeunit.go:7
tlsfloor: net.go:10
typealias: typealias.go:4
typednilerr: typednilerr.go:16
versionvars: cmd/tool/main.go:3
```

Create `e2e/testdata/current/ptrparam.go`:

```go
package fixture

// ptrparamGreet reads name only as *name; ptrparam wants a string.
func ptrparamGreet(name *string) string {
	return "hello " + *name
}
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then exactly this diff (the header and hunk lines may differ):

```diff
@@ -249,0 +250 @@ tricorder/printfstyle up108/up108.go:11
+tricorder/ptrparam up071/up071.go:12
```

then `259 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any other new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy mkdir -p /tmp/go-tricorder-phase5c
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5c/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy bash /tmp/go-tricorder-phase5c/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c /tmp/go-tricorder-phase5c/churn-out ptrparam
```

Expected: `stormglass … ptrparam=0`, `fleet-cli … ptrparam=0`, `diyddns … ptrparam=0`. Addendum §5.10: 0/0/0. `chandir` and `optionstyle` stay 0/0/0 after the moves.

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy git add RULES.md analyzers/chandir/chandir.go analyzers/optionstyle/optionstyle.go analyzers/ptrparam/doc.go analyzers/ptrparam/ptrparam.go analyzers/ptrparam/ptrparam_test.go analyzers/ptrparam/testdata e2e/testdata/current/expected.txt e2e/testdata/current/ptrparam.go e2e/testdata/upstream/expected.txt internal/objident/doc.go internal/objident/objident.go internal/objident/objident_test.go internal/objident/testdata internal/optionident/doc.go internal/optionident/optionident.go internal/optionident/optionident_test.go internal/optionident/testdata tricorder.go
rtk proxy git commit -m "feat(ptrparam): report pointer-to-basic parameters read only through the pointer" -m "Phase 5c addendum §5.10 (UP-71; D195): a parameter of a function declaration, or of a function literal bound to a local that is only ever called, whose type is a pointer to a basic type or to an interface alias such as *any, and whose every use is a read *p, is reported. Signatures fixed elsewhere are left alone: methods matching an imported or same-package interface, functions used as values, option constructors." -m "Shared helpers (D170; refactor): objident.UsedAsValues, moved from chandir, and internal/optionident with IsOption, moved from optionstyle; both analyzers call them, behaviour unchanged. RULES.md: TR-ptrparam and UP-71 ENFORCED. The upstream golden gains ptrparam up071/up071.go:12 (259 lines). Churn: stormglass 0, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(ptrparam): report pointer-to-basic parameters read only through the pointer`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 11: Slice-5c closing: UP-90, RULES.md header, proposed go-standards, roadmap and README (addendum §7.2, §8)

**Files:**
- Modify: `README.md`, `RULES.md`, `docs/proposed/go-standards.md`, `docs/roadmap.md`

**Interfaces:**
- Consumes: nothing; documentation only.
- Produces: none.

Test note: documentation only, no behaviour. The proof is Step 2's checks and `task ci`.

- [ ] **Step 1: Write the text.**

In `README.md`, make these 5 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 5. Replace

```markdown
enforce. The `tricorder` plugin adds 57 analyzers, one per rule, for the gaps. [`RULES.md`](RULES.md)
```

with

```markdown
enforce. The `tricorder` plugin adds 67 analyzers, one per rule, for the gaps. [`RULES.md`](RULES.md)
```

Replacement 2 of 5. Replace

```markdown
  analyzers/<rule>/    one go/analysis analyzer per rule (57, listed below)
```

with

```markdown
  analyzers/<rule>/    one go/analysis analyzer per rule (67, listed below)
```

Replacement 3 of 5. Replace

```markdown
- **Types and API shape:** `buildererr`, `enumstringer`, `enumtext`, `optionstyle`, `refrecv`,
  `secretfield`, `strenumcodec`, `versionvars`.
```

with

```markdown
- **Types and API shape:** `boundarycopy`, `buildererr`, `enumstringer`, `enumtext`,
  `optionstyle`, `ptrparam`, `refrecv`, `secretfield`, `strenumcodec`, `testdouble`, `timeunit`,
  `typealias`, `versionvars`.
- **Declarations and formatting:** `blankvar`, `constbytes`, `initstyle`, `printfstyle`,
  `ptrstringer`.
```

Replacement 4 of 5. Replace

```markdown
| `objident` | the object an expression or call denotes: predeclared identifiers, package-level functions, what a written name would denote |
| `panicident` | functions that recover a panic, and the `Must*` functions allowed to panic |
```

with

```markdown
| `objident` | the object an expression or call denotes: predeclared identifiers, package-level functions, what a written name would denote; functions used as values |
| `optionident` | functional-option types |
| `panicident` | functions that recover a panic, and the `Must*` functions allowed to panic |
| `printident` | a print or printf call's format and operands, and the operand each format directive takes |
```

Replacement 5 of 5. Replace

```markdown
[`RULES.md`](RULES.md) lists every rule, its source, what enforces it and its status. The 57
```

with

```markdown
[`RULES.md`](RULES.md) lists every rule, its source, what enforces it and its status. The 67
```

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```markdown
[slice 5a.1 addendum](docs/designs/2026-10-16-go-tricorder-phase5a1-addendum.md) (D152–D189).
```

with

```markdown
[slice 5a.1](docs/designs/2026-10-16-go-tricorder-phase5a1-addendum.md) and
[slice 5c](docs/designs/2026-10-18-go-tricorder-phase5c-addendum.md) addenda (D152–D202).
```

Replacement 2 of 2. Replace

```markdown
| UP-90 | Omit zero-value fields in keyed literals (test tables excepted) | U#omit-zero-value-fields-in-structs, GD#zero-value-fields | — (zero-value fields in keyed literals) | GAP | P5 |
```

with

```markdown
| UP-90 | Omit zero-value fields in keyed literals (test tables excepted) | U#omit-zero-value-fields-in-structs, GD#zero-value-fields | — (declined, D190: the guides' exception is judgement; 18 of 21 corpus hits deliberate) | DECLINED | — |
```

In `docs/proposed/go-standards.md`, make these 3 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 3. Replace

```markdown
Prefer interface-based fakes over mock-generation libraries. A hand-written fake that implements the interface is easier to read, debug, and maintain than generated mock expectations.
```

with

```markdown
Test through the real implementation first: real types, in-memory backends, `httptest`. When a double is needed, prefer a hand-written fake against an interface the consumer defines (§12) over a mock-generation library: it is easier to read, debug and maintain than generated expectations. A fake shared across packages lives in a `<pkg>test` package, never exported from production code (tricorder `testdouble`; Google best practices: test doubles).
```

Replacement 2 of 3. Replace

```markdown
- **Accept interfaces, return structs.** Functions accept the narrowest interface they need and return concrete types. This keeps call sites flexible and return values discoverable. **Carve-out:** returning a *standard-library* interface (`hash.Hash32`, `io.Reader`, `cipher.Block`) from a constructor is fine when the concrete type exists only to implement it (Effective Go #generality); `ireturn` allows `stdlib`.
```

with

```markdown
- **Accept interfaces, return structs.** Functions accept the narrowest interface they need and return concrete types. This keeps call sites flexible and return values discoverable. **Carve-out:** returning a *standard-library* interface (`hash.Hash32`, `io.Reader`, `cipher.Block`) from a constructor is fine when the concrete type exists only to implement it (Effective Go #generality); `ireturn` allows `stdlib`. Google style also allows a project interface as a result for encapsulation and for the command, chaining, factory and strategy patterns; mark each such constructor `//nolint:ireturn // <pattern>`.
```

Replacement 3 of 3. Replace

```markdown
| 2026-10-16 | go-tricorder Phase 5: fail fast on fixed inputs (§5.4, replaces validate at first use); `Must*` in `main` (§4.5); exit codes at least 0/1/2 (§6.3) | go-tricorder Phase 5 design D155, D159 |
```

with

```markdown
| 2026-10-16 | go-tricorder Phase 5: fail fast on fixed inputs (§5.4, replaces validate at first use); `Must*` in `main` (§4.5); exit codes at least 0/1/2 (§6.3) | go-tricorder Phase 5 design D155, D159 |
| 2026-10-18 | go-tricorder Phase 5c: interface-return exceptions named (§12); test doubles in canon order and `<pkg>test` (§8.4) | go-tricorder Phase 5c addendum D197 |
```

In `docs/roadmap.md`, make these 6 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 6. Replace

```markdown
**Where things stand (2026-10-17):** Phases 1–4 are done. Phase 5 has shipped slices 5a, 5a.1
and 5b; slices 5c–5g remain. Phase 6, the repo-structure checker and fleet integration have not
started. `All()` holds 57 rules.
```

with

```markdown
**Where things stand (2026-10-18):** Phases 1–4 are done. Phase 5 has shipped slices 5a, 5a.1,
5b and 5c; slices 5d–5g remain. Phase 6, the repo-structure checker and fleet integration have not
started. `All()` holds 67 rules.
```

Replacement 2 of 6. Replace

```markdown
  `types.MissingMethod`.

---
```

with

```markdown
  `types.MissingMethod`.

### Phase 5, slice 5c (done 2026-10-18)

Addendum [`2026-10-18-go-tricorder-phase5c-addendum.md`](designs/2026-10-18-go-tricorder-phase5c-addendum.md)
(D190–D202); plan [`2026-10-18-go-tricorder-phase5c-implementation.md`](plans/2026-10-18-go-tricorder-phase5c-implementation.md).
- **5c types and fmt:** `internal/printident` (with `errstring`'s format scanner moved into it,
  D200b), `internal/optionident` (from `optionstyle`), `objident.UsedAsValues` (from `chandir`);
  `printfstyle`, `ptrstringer`, `constbytes`, `blankvar`, `initstyle`, `boundarycopy`,
  `timeunit`, `testdouble`, `typealias`, `ptrparam`. UP-90 declined (D190). go-standards §12
  names Google's interface-return exceptions and §8.4 takes the canon's test-double order, in
  `docs/proposed/` (D197).

---
```

Replacement 3 of 6. Replace

```markdown
### Phase 5: slices 5c–5g
```

with

```markdown
### Phase 5: slices 5d–5g
```

Replacement 4 of 6. Replace

```markdown
54 rows are open: `grep -cE '\| (GAP|PARTIAL) \| P5' RULES.md`. The phase is done when that grep
```

with

```markdown
37 rows are open: `grep -cE '\| (GAP|PARTIAL) \| P5' RULES.md`. The phase is done when that grep
```

Replacement 5 of 6. Replace

```markdown
|---|---|---|---|
| **5c** types and fmt | 17: EG-D19, UP-84, EG-D8, EG-D3, UP-85, UP-86, UP-90, UP-106, UP-107, UP-108, UP-110, UP-72, EG-B3, UP-78, UP-73, UP-81, UP-71 | `ptrstringer`, `boundarycopy`, `initstyle`, `printfstyle` (requires `printf.Analyzer`, D169), `constbytes`, `blankvar`, `timeunit`, `testdouble`, `typealias`, `ptrparam`; a shared printed-operand helper | Whether UP-90 (zero-value keyed fields, about half deliberate) ships as is |
```

with

```markdown
|---|---|---|---|
```

Replacement 6 of 6. Replace

```markdown
  an interface declared by a consumer the implementor does not import.

---
```

with

```markdown
  an interface declared by a consumer the implementor does not import.

**Types and fmt (slice 5c):**
- `ptrstringer`: operands nested in slices, maps or structs, and `slog` attributes, are not
  checked (addendum §2).
- `printfstyle`: a tricorder wrapper fact, in the style of `typednilerr`'s, if
  `printf.Result.Kind`'s coverage of wrappers proves short.
- `printfstyle`: `Result.Kind` on a wrapper declared in another package is proven under
  analysistest only; no e2e fixture calls one through `bin/custom-gcl`.
- Shared callee text: `printfstyle`, `ptrstringer` and `ctxerr` each name a callee for their
  messages; one `exprident` helper could serve all three.
- Shared doc-comment reading: `typealias` and `testdouble` each read a type's doc (the
  `TypeSpec`'s, or a one-spec `GenDecl`'s); share it when a third rule needs it.
- `ptrparam`: its same-package interface check repeats `ifaceident.Foreign`'s method loop, and
  is not tested against generic interface methods.
- `blankvar`: the suggested zero value names a type from another package by its import path
  (`types.RelativeTo`), which is not valid Go source.
- `timeunit`: a field whose defined type carries the unit (`type Seconds int`) is still
  reported; only the declaration's own name is checked.

---
```

- [ ] **Step 2: Check the text.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy sh -c "grep -c '67 analyzers' README.md"
rtk proxy sh -c "grep -c 'slice 5c (done 2026-10-18)' docs/roadmap.md"
rtk proxy sh -c "grep -c 'addenda (D152–D202)' RULES.md"
rtk proxy sh -c "grep -c '| UP-90 |.*| DECLINED | — |' RULES.md"
rtk proxy sh -c "grep -c '2026-10-18 | go-tricorder Phase 5c' docs/proposed/go-standards.md"
```
Expected: `1`, then `1`, then `1`, then `1`, then `1`.

- [ ] **Step 3: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy mkdir -p /tmp/go-tricorder-phase5c
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5c/lint-cache.XXXXXX) bin/custom-gcl run'
```
Expected: `0 issues.`

- [ ] **Step 4: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy git add README.md RULES.md docs/proposed/go-standards.md docs/roadmap.md
rtk proxy git commit -m "docs: close slice 5c: UP-90 declined, go-standards text, roadmap and README" -m "Phase 5c addendum §7.2 and §8: RULES.md declines UP-90 (D190: the guides make clarity the test, which no static check can judge; 18 of 21 corpus hits are deliberate) and its header sentence names the slice 5c addendum (D152–D202). docs/proposed/go-standards.md (D197): §12 names Google's interface-return exceptions as nolint:ireturn cases, §8.4 puts test doubles in the canon's order with shared fakes in a <pkg>test package, and §17 gains the 2026-10-18 row." -m "Roadmap: slice 5c done with its addendum and plan links, helpers and analyzers; All() holds 67 rules; 37 rows are open; the remaining-slices heading becomes 5d–5g; the unscheduled follow-ups gain the slice-5c leftovers (ptrstringer on nested operands and slog, a printfstyle wrapper fact, cross-package Kind untested under custom-gcl, a shared callee namer and doc-comment reading, ptrparam's interface loop and generic interfaces, blankvar's import-path types, timeunit's unit-named defined types). README: 67 analyzers, a Declarations and formatting bullet, the new analyzers under Types and API shape, the printident and optionident helper rows, and objident's functions used as values." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `docs: close slice 5c: UP-90 declined, go-standards text, roadmap and README`, then nothing from `git status --porcelain`, then
`1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a
signing error, follow the Commits rule).

---

## Slice done criteria (addendum §8; Phase 5 design §12.3)

The controller runs these itself after Task 11's review is clean, from `$WT`, showing each output.

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy task ci
rtk proxy go test -count=1 ./analyzers/... ./internal/...
rtk proxy go test -tags e2e -count=1 ./e2e
rtk proxy go test -tags e2e -count=1 ./e2e
rtk proxy go test -tags e2e -count=1 ./e2e
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy sh -c "grep -E '^\| (EG-(D19|D8|D3|B3)|UP-(71|72|73|78|81|84|85|86|90|106|107|108|110)) ' RULES.md | grep -cE '\| (GAP|PARTIAL) \| P5'"
rtk proxy sh -c "grep -cE '\| (GAP|PARTIAL) \| P5' RULES.md"
rtk proxy sh -c "grep -c '67 analyzers' README.md"
rtk proxy sh -c "grep -c 'holds 67 rules' docs/roadmap.md"
rtk proxy sh -c "grep -c '37 rows are open' docs/roadmap.md"
rtk proxy bin/custom-gcl config verify -c config/golangci.yml
rtk proxy task floor:check
rtk proxy mkdir -p /tmp/go-tricorder-phase5c
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5c/lint-cache.XXXXXX) bin/custom-gcl run'
```
Expected: `task ci` passes; every `go test` line is `ok` (three e2e runs in a row);
`259 e2e/testdata/upstream/expected.txt`; `0` from the exit grep (it exits 1 when it counts 0, which
is expected); `37` from the open-row count, the number the roadmap states; `1`, `1` and `1` from the
README and roadmap greps (README and roadmap say 67 rules); `config verify` prints nothing and exits
0; `floor:check` passes; the self-lint prints `0 issues.`.

Then measure the whole slice's churn once:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c
rtk proxy bash /tmp/go-tricorder-phase5c/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5c /tmp/go-tricorder-phase5c/churn-slice printfstyle ptrstringer constbytes blankvar initstyle boundarycopy timeunit testdouble typealias ptrparam
```
Expected: `stormglass … printfstyle=15 ptrstringer=0 constbytes=0 blankvar=0 initstyle=2 boundarycopy=2 timeunit=13 testdouble=0 typealias=0 ptrparam=0`,
`fleet-cli … printfstyle=7 ptrstringer=0 constbytes=0 blankvar=0 initstyle=0 boundarycopy=1 timeunit=0 testdouble=0 typealias=0 ptrparam=0`,
`diyddns … printfstyle=6 ptrstringer=0 constbytes=1 blankvar=0 initstyle=5 boundarycopy=0 timeunit=9 testdouble=0 typealias=1 ptrparam=0`.
`boundarycopy`'s fleet-cli `1` is Plan-level ruling 64.

## Parked gate findings

None yet.
