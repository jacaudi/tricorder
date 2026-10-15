# go-tricorder Phase 4, slice 4b: the remaining idioms and the Phase 1 forms — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development
> (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use
> checkbox (`- [ ]`) syntax for tracking.

**Goal:** Land slice 4b of Phase 4, which closes the phase. It extends three Phase 1 analyzers
(`sprintfbytes`, `benchloop`, `newval`) to the forms the design adds. It adds three report-only
analyzers (`cmpor`, `oncefunc`, `sortedkeys`). It also writes the RULES.md rows,
`modern-go-guidelines` local deltas, roadmap, README and Phase 1 design notes that record them.

**Architecture:**
- **Phase 1 extensions (design §7, D141–D143).** Tasks 1–3 run first, so the Phase 1 tests they
  change are settled before the new rules land. Each adds one case to `e2e/testdata/current/gated.go`
  or `gated_test.go`, appended at the end of the file, and copies that file byte for byte to
  `e2e/testdata/go118/` (design §10.1).
- **New analyzers (design §6, D138–D140).** Each is one `analyzers/<rule>/` package plus one line
  in `All()`. Each is gated per file at its Go version (`cmpor` go1.22, `oncefunc` go1.21,
  `sortedkeys` go1.23). Each lands with its two-module analysistest data, its
  `e2e/testdata/current/` fixture and golden line, and its RULES.md rows. None offers a fix (D132).
- **Text (design §11, §12).** Task 7 writes the 4b local deltas and amendments, marks Phase 4
  done on the roadmap with its follow-up list, and updates the README rule count to thirty-nine.
  It also adds the Phase 1 design amendment notes.

**Tech Stack:**
- Go 1.27.2 host toolchain; the module targets `go 1.26.0`.
- `golang.org/x/tools v0.50.0`.
- golangci-lint v2.14.0, built as `bin/custom-gcl` with the tricorder plugin.
- Task 3.53.1, jq.

**Spec:** docs/designs/2026-10-14-go-tricorder-phase4-design.md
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
> - No task in this slice is `Kind: refactor` or `Kind: rewrite`, so there is no blind A/B.
> - For Task 7, also paste **Slice done criteria**. The controller runs those criteria itself after
>   Task 7's review is clean; the builder does not.
> - **The final whole-branch review (owner's standing instructions, carried from Phase 3).** In
>   addition to the usual integration review: (1) instruct the reviewer to verify every decision
>   this slice rests on (design D131–D151 as they bear on §6, §7, §11 and §12, and this plan's rulings) and every factual
>   claim in the branch against Go best practice and the Go source, with sources, and to list what
>   it could not verify; (2) vet the branch against KISS, DRY, SOLID, YAGNI and Patchbay with the
>   `ponytail:ponytail` skill loaded, with a verdict per principle.
> - At the handoff, show jacaudi the D72 text diff: run
>   `rtk proxy git -C ~/src/github/go-tricorder diff main...feat/go-tricorder-phase4b -- docs/proposed`
>   before the merge.

**Run contract:** (verbatim from the design, §14, with `<x>` = `b`; approved by jacaudi 2026-10-14)
- **Integration:** (a) merge locally into `main` when green, then remove the worktree.
- **Base branch:** `main`. 4b forks from `main` after 4a has merged (D131).
- **Remote / forge:** none (`git remote get-url origin` prints "No such remote 'origin'"), so there is no push and no PR.
- **Ownership:** github.com/jacaudi/tricorder (the intended path) is owned by the user; moot for option (a).
- **Direct push to base branch:** never.
- **Branch / worktree:** `feat/go-tricorder-phase4b` at `.worktrees/feat/go-tricorder-phase4b`.
- **Sanctioned test command:** `task ci`.
- **Sanctioned environment:** host toolchain (Go 1.27.2, task 3.53.1, git 2.50.1). There is no `.devcontainer/`.
- **New dependencies:** none.
- **Outside the worktree:** read-only churn copies of stormglass, fleet-cli and diyddns, made in the session scratchpad from the D58 commits. Never write to those repos, and never run their tasks. `~/.config/reference/` and `~/.claude/` are never written; D72 needs jacaudi's yes before any copy to `~/.config/reference/`.
- **Network:** allowed for `golangci-lint custom`, module downloads and `govulncheck`.
- **Boundaries:** 8 h wall clock per run; dispatch cap 6 × tasks + 6; 2 h without a task completing.
- **Between slices:** each run ends with its handoff (the Rulings list and the D72 text diff). jacaudi starts the 4b session.

## Global Constraints

These apply to every task. The per-task briefs repeat none of them, so read this section first.

- **Worktree.** `WT` is `~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b`.
  - Every relative path in this plan is relative to `$WT`.
  - When you create or edit a file with an editing tool, give it the absolute path under `$WT`.
  - Write only inside `$WT`. The one exception is the scratch directory
    `/tmp/go-tricorder-phase4b/`, for the churn script, the churn copies and reports, and
    the fresh lint caches.
- **How every shell command is written.** Your shell does not start in `$WT`, and shell state
  (the directory, variables) does not survive between separate commands.
  - Every `Run:` block starts with the two lines `# raw output` and `cd <absolute $WT>`, then puts
    one command per line, each prefixed with `rtk proxy`. A command with a pipe or a variable is
    wrapped as `rtk proxy sh -c "…"`, or `rtk proxy sh -c '…'` when the inner command needs `$?`
    (double quotes would let your own shell expand `$?` before `sh` runs). Blocks never join
    commands with `;` or `&&`. A command written with single quotes stays single-quoted.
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
  - "Contains" means the line appears somewhere in the output.
- **`go test` always runs with `-count=1`.** Go's test cache does not always see an analysistest
  fixture file that was added, so a cached run can report a stale result. Every `go test` in this
  plan carries the flag; keep it when you re-run a test yourself.
- **Pins.**
  - The root `go.mod` stays `go 1.26.0`. Its direct requires are exactly
    `golang.org/x/tools v0.50.0` and `github.com/golangci/plugin-module-register v0.1.2`;
    `pins_test.go` enforces this.
  - This slice adds no dependency anywhere. Every analysistest fixture module (each analyzer's
    `testdata/goNNN` pair) has a `go.mod` with no `require`.
- **golangci-lint.**
  - Always run `bin/custom-gcl` (golangci-lint v2.14.0 plus tricorder), never a stock
    `golangci-lint`.
  - `task go:gcl:build` rebuilds it when Go sources or the Go toolchain change. That needs the network: it clones golangci-lint. `task ci` runs it too.
- **Commits.**
  - Every task lands as exactly one commit (design D73), plus any fix-round commits.
  - Every commit is SSH-signed through the global git config. Never pass `--no-verify`.
  - If signing fails (for example "the signing agent: failed to fill whole buffer"), retry once. If it
    fails again, commit with `git -c commit.gpgsign=false commit …` (jacaudi, 2026-10-14: signing
    must not block work) and say so in your report; the controller re-signs the branch before
    the merge.
  - After every commit, `git cat-file -p HEAD | grep -c '^gpgsig '` prints `1` (signed) or `0`
    (the unsigned fallback above, which your report names).
  - Every commit message ends with exactly this trailer line:
    `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
    This line wins over any attribution your own harness suggests; do not add a second one, and
    add no other trailer.
  - No `https://claude.ai/code/session_` link anywhere in a commit message.
- **Tests first.** Every task that changes behaviour shows its failing test before the
  implementation (TDD). Task 7 is documentation only; its Test note says what proves it.
- **Golden files.**
  - `e2e/testdata/upstream/expected.txt` is only ever written by
    `go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update`.
    Never hand-edit it. In this slice it stays at 223 lines (design §4, §9.1).
  - `e2e/testdata/current/expected.txt` is hand-maintained. Each task gives its full new content;
    replace the whole file with it.
- **Config.** No task changes `config/golangci.yml`. Never enable revive `string-format`,
  `gofumpt`, `gci`, `funcorder`, `decorder` or revive `bare-return`.
- **Analyzer boundaries (design D65, D94, D96, D106, D110, D136).** An analyzer imports only
  `golang.org/x/tools`, the standard library and
  `internal/{gover,scope,typeident,enumident,cobraident,flagident,varident,constident,objident,testident,panicident,exprident,stmtident}`.
  It never imports another analyzer.
- **Go style.** The code in this plan already follows the Go 1.26 modern-Go guidelines and lints
  clean under `config/golangci.yml`. Type it exactly; change it only where a step tells you to.
- **Done.** Every task ends with `task ci` passing: `fmt:check`, `tidy:check`, `lint`, `vuln`,
  `test`, `floor:check` and `e2e`. Tasks 1–6 also run the self-lint once more on a fresh cache,
  and so does a fix round that changes Go code:
  `rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase4b/lint-cache.XXXXXX) bin/custom-gcl run"`,
  which must print `0 issues.`. Each block that runs it starts with
  `rtk proxy mkdir -p /tmp/go-tricorder-phase4b`, so the cache directory can always be made.
- **Churn (design D58, D149, §10.2).** The run contract's "session scratchpad" for this run is the
  fixed directory `/tmp/go-tricorder-phase4b/`, because a builder has no access to
  the planning session's scratchpad path.
  - Churn is measured only with `/tmp/go-tricorder-phase4b/churn.sh`, whose content is
    below. Before each use, write the file with an editing tool (overwrite if present); it is the
    same file every time.
  - It takes the worktree, a report directory and one or more rules, and prints one line per
    corpus: `<corpus> total=<n> <rule>=<n> …`.
  - It lints `git archive` copies at pinned commits, made under
    `/tmp/go-tricorder-phase4b/corpora/` on first use, so the corpus repos are only ever read.
  - Compare only the per-rule counts with the task's `Expected:`, never the totals.
  - Run one churn at a time: two runs with the same report directory clobber each other.

```bash
#!/usr/bin/env bash
# churn.sh WT OUT RULE [RULE...] prints, for each Phase 4 churn corpus (design D58,
# D149), the total findings and the count of each named tricorder rule, linting a
# read-only copy made with git archive at the pinned commit under
# /tmp/go-tricorder-phase4b/corpora. OUT is a directory for the JSON
# reports, so runs with different OUT directories do not clobber each other.
set -euo pipefail
wt=$1
outdir=$2
shift 2
root=/tmp/go-tricorder-phase4b/corpora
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
    cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
    rtk proxy mkdir -p /tmp/go-tricorder-phase4b
    rtk proxy git status --porcelain
    ```
    Expected: no output. If `git status` prints anything, report BLOCKED with that output. Never
    discard or stash changes.
  - A re-dispatch that carries a controller ruling to resume skips that check. The ruling names
    the step to resume from and lists the steps already applied. Continue from the named step,
    and never re-run an already-applied "insert"/"replace" step.
  - A fix round after a critic's review edits on top of the task's commit and adds a new commit.
    It never re-runs the task's insert/replace steps.
- **Failure and rollback.**
  - If a step's `Expected:` does not match, do not change fixtures, hand-edit the upstream
    golden, or edit RULES.md beyond the step's text to force a match. Report the actual output;
    the controller rules on it against the spec.
  - **One exception, from the design (§9.1):** an unpredicted new upstream-golden line gets a
    suppression. Append ` //nolint:tricorder // <rule>: incidental, not UP-<n> evidence` to the
    reported line, where `<n>` is the fixture directory's number without leading zeros. If the
    line already ends in a `// …` comment, write instead
    `<code> //nolint:tricorder // <rule>: incidental; <original comment text without its //>`.
    Then re-run `rtk proxy task go:gcl:build` and
    `rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update`
    (each as its own line in a Run block that starts with `# raw output` and `cd $WT`), and run
    `rtk proxy task ci` again. Add the edited fixture file to the task's `git add` line, and list
    the line in your report. The scratch build produced no such line.
  - If `task ci` fails after a task's changes, fix only within that task's files. If the failure
    is elsewhere, report BLOCKED with the failing command's output.
  - `git revert` of a task's commits undoes it. Never force-push; there is no remote.

## File structure

| File | Task | Responsibility |
|---|---|---|
| `analyzers/sprintfbytes/**` | 1 | Spread-argument calls and the form-2 nil note (design §7.1) |
| `analyzers/benchloop/**` | 2 | Condition 2: `b.N` after the loop (design §7.2) |
| `analyzers/newval/**` | 3, 4 | Non-constant initializers (design §7.3, Task 3); `OwnType` moves to `exprident` (Task 4) |
| `internal/objident/**` | 3, 4 | `PredeclaredAt` (Task 3), `PackageAt` (Task 4) |
| `analyzers/clearloop/clearloop.go` | 3 | Its shadowed-`clear` check moves onto `objident.PredeclaredAt` |
| `internal/exprident/**` | 4 | `OwnType` |
| `analyzers/cmpor/**` | 4 | `cmp.Or` defaults (design §6.1) |
| `analyzers/oncefunc/**` | 5 | `sync.OnceFunc` / `OnceValue` / `OnceValues` (design §6.2) |
| `analyzers/sortedkeys/**` | 6 | `slices.Collect` / `slices.Sorted` with `maps.Keys` / `maps.Values` (design §6.3) |
| `tricorder.go` | 4–6 | One import and one `All()` line per analyzer |
| `e2e/testdata/current/gated.go`, `gated_test.go`, `e2e/testdata/go118/` copies | 1–3 | The appended case for each fix, copied byte for byte (design §10.1) |
| `e2e/testdata/current/<rule>.go`, `e2e/testdata/current/expected.txt` | 1–6 | The `current/` fixtures and golden lines |
| `RULES.md` | 1–6 | TR rows and the §9.3 cells |
| `docs/proposed/modern-go-guidelines.md`, `docs/roadmap.md`, `README.md`, `docs/designs/2026-09-27-go-tricorder-design.md`, `docs/designs/2026-10-14-go-tricorder-phase4-design.md` | 7 | Slice-4b text (design §11, §12) and the carried slice-4a notes |

## Plan-level rulings

These are recorded here so that no builder has to decide them. Each was made while building the
reference implementation, which this plan reproduces, and most are backed by a runtime probe. The
slice handoff lists them for jacaudi. Every one only narrows what a rule reports (D133: a miss beats
a rewrite that changes behaviour), except the three marked **widening**: R2, R4 and R5.

1. **`objident.PredeclaredAt` (Task 3) single-sources "the suggested builtin means the builtin at
   this position".** This settles slice 4a's parked DRY note. `newval`'s `new` lookup and
   `clearloop`'s `clearVisible` were the same knowledge (tier A, two copies).
2. **Widening. `cmpor` reports diyddns `store/sessions.go:62`; churn is 4/2/5, not the design's 4/2/4.** The
   line is `if sess.LastSeenAt == 0 { sess.LastSeenAt = now }`, where `sess` is a **value
   parameter**. §6.1 condition 3 (the rule text) reports it. D138's skip list names it, but D138's
   own reason is that the write can race on shared state, and a value parameter's field is not
   shared. The rule text and the reason agree, so the list entry is the design's miscount. Cost if
   wrong: one corpus finding, which is a true positive.
3. **`newval` rejects every builtin callee on the path to `&x`, in conditions (c) and (d).** Probe:
   `x := *p; return unsafe.Sizeof(&x)` → `unsafe.Sizeof(new(*p))` loses the nil-pointer panic,
   because `unsafe.Sizeof` does not evaluate its operand. Cost: misses `append(nil, &x)` shapes.
4. **Widening. `newval` (d) judges a path call's callee by `inert`** (it reads no variable and makes no
   call), so `(*T)(&x)`, `f[int](&x)` and method expressions with inert arguments are accepted.
   Method calls on variables, function variables and builtins stay rejected. Design §7.3(d)
   names only identifiers and qualified identifiers. Cost if wrong: none known.
5. **Widening. `newval` (d) accepts `nil` and a package-level function value as "other
   operands"** of the next statement, where design §7.3(d) says "a constant or a type". Neither
   reads a variable or runs code, so the order of evaluation cannot change. Pinned by the
   positive fixtures `nilSibling` and `funcValueSibling` in Task 3's `b.go`. Cost if wrong: a
   widening jacaudi may want narrowed back to the design's text.
6. **`newval`: a function literal in the initializer makes it impure, so only condition (d)
   (the stricter next-statement form) can report the case; a function literal anywhere in the
   next statement rejects it** (conservative). If the initializer and another operand of the next statement both
   panic, which panic surfaces may differ; this is accepted because both panic before any effect.
7. **`benchloop`: a helper that reads `b.N` before the loop (`setup(b)`) is still not seen.** §7.2
   is lexical, the Phase 1 rule had the same gap, and rejecting every `f(b)` before the loop
   would drop common true positives.
8. **`cmpor` skips more than D138 lists**, each backed by a probe:
   - a local captured by a function literal, or whose address (or a part's) is taken, including
     implicitly (D138's race reason, applied to locals; a goroutine reading one races under
     `-race` after the rewrite);
   - a float or complex `x` whose fallback is not a constant (`-0.0` becomes `+0.0`);
   - a guard zero whose type is not `x`'s own (an interface compared with `0`, `false` or `""`);
     `nil` is exempt;
   - a type-parameter `x`;
   - a shadowed `cmp` (`objident.PackageAt`).
9. **`cmpor` folds only when the initializer has a type of its own (`exprident.OwnType`).** The
   design says "not an untyped constant", but go/types records no such distinction, and an untyped
   shift also takes its type from context (`cmp.Or(1<<n, 'a')` is a rune). So a typed constant
   initializer (`d := time.Second`) gets the unfolded message, which is still correct.
   `OwnType` is extracted from `newval`, its first user (tier A, two copies).
10. **`cmpor` chains:** a qualifying guard on the same `x` extends the chain; a non-qualifying one
   ends it, and the part before it is still reported.
11. **`oncefunc`:** no loop and no function literal may sit between the declarations and the `Do`
    literal (it could run more than once per `once`). `once` and every result variable must be
    declared `var x T` with no value. `<wrapper>` in the message is the function's name or "the
    function literal". The suggestion prints the result types as written. A shadowed `sync` is
    skipped. **jacaudi's ruling (2026-10-15, after plan gate 2):** `oncefunc` ignores `_test.go`
    files entirely (D151's test-file scope does not apply to it), and in other files skips a `Do`
    literal that touches anything able to stop a test: a value of type `*testing.T`, `*testing.B`,
    `*testing.F` or `testing.TB` (including a call result such as `s.T()`), an interface or type
    parameter whose method set has `FailNow`, `SkipNow`, `Fatal` or `Skip` (`require.TestingT`), or
    a call to `runtime.Goexit`. Reason: `sync.OnceFunc` and `OnceValue` turn a `runtime.Goexit`
    (`t.Skip`, `t.Fatal`) into `panic(nil)` (probed with a real testify suite: a skip became a
    failure and aborted the test binary). Also skipped (plan gate 1): `init`, `main` in package `main`, and generic
    wrappers, whose rewrite does not compile. The package-level rewrite can create an
    initialization cycle even where the original never recursed at run time (a reference on a
    path that never runs); that is a compile error, not a silent change, so it is not guarded.
    "Referenced nowhere else in the package" relies on golangci-lint loading test files
    (`run.tests: true`, the default and this repo's setting).
12. **`sortedkeys`:** `for k, _ := range m` is not reported (design §6.3 names `for k := range m`
    only). Seeds are exactly the design's spellings. A ranged map expression that names `s` is
    skipped (the rewrite would read `s` before declaring it). A shadowed `slices` or `maps` is
    skipped.
13. **`objident.PackageAt` (Task 4) is used by the three new rules only.** Five slice-4a rules
    (`sliceindex`, `minmaxloop`, `reverseloop`, `deletefunc`, `appendclone`) name `slices`, `maps`
    and `bytes` in messages without this check. They offer no fix, so a
    shadowed name only makes the advice less literal. This is recorded as a follow-up, not
    changed in this slice.
14. **Suggestions that would not compile are skipped (plan gate 1).** `exprident.OwnType` is
    false for the predeclared `nil` and for a generic function named without explicit
    instantiation or with only some of its type arguments (`g2[int]`, which `new` cannot infer), so `newval` never suggests `new(g)` for a generic `g`. `cmpor` folds
    (`x := cmp.Or(a, …)`) only when `a` contains no call or every fallback is a constant: the
    spec leaves a variable read unordered against a call (D143's provable standard).
15. **Plan file name.** This plan is `docs/plans/2026-10-14-go-tricorder-phase4b-implementation.md`;
    Task 7's roadmap text links it by that name.

## Review Focus

These are the five input classes most likely to reach these rules in real code that the design
does not spell out, with where each is pinned:

1. **Shadowed package names** (`cmp`, `sync`, `slices`, `maps` declared locally or imported from
   elsewhere): not reported. Pinned by each new analyzer's `shadow.go` (Tasks 4–6) and by
   `objident`'s `testdata/pkgat` probe module (Task 4).
2. **Values that escape** (a local captured by a closure or a goroutine, or whose address is
   taken): `cmpor` stays silent (R7). Pinned in `analyzers/cmpor/testdata/go122/ignored.go`.
3. **Untyped constants and shifts in initializers**: neither `newval` nor `cmpor`'s fold changes
   a type. Pinned by `newval`'s `testdata/go126/b.go` kind cases and by `exprident`'s
   `testdata/a/owntype.go`.
4. **Generated files and `_test.go` files**: generated files are skipped; test files are checked
   by `cmpor` and `sortedkeys`, as in slice 4a, and skipped by `oncefunc` (R11). Pinned by each
   new analyzer's `gen.go` and `a_test.go`.
5. **Files below each gate** (go1.21 for `oncefunc`, go1.22 for `cmpor`, go1.23 for `sortedkeys`,
   go1.26 for `newval`): silent. Pinned by each analyzer's lower fixture module.

---

### Task 1: `sprintfbytes`: spread arguments and the form-2 nil note (design §7.1, D141; GS-63)

**Files:**
- Modify: `RULES.md`, `analyzers/sprintfbytes/sprintfbytes.go`, `analyzers/sprintfbytes/testdata/go119/a.go`, `analyzers/sprintfbytes/testdata/go119/a.go.golden`, `e2e/testdata/current/expected.txt`, `e2e/testdata/current/gated.go`, `e2e/testdata/go118/gated.go`

**Interfaces:**
- Consumes: the existing `sprintfbytes` analyzer (Phase 1).
- Produces: no new API; `sprintfbytes.Analyzer` reports more forms.

- [ ] **Step 1: Write the failing tests.** The existing `want`s in `testdata/go119/a.go` gain a `(Go 1.19)$` anchor, so the form-2 message change is checked; new spread cases cover every form, plus a `Write` skip under a spread and a named wrapper that is not reported. The `.golden` file mirrors `a.go` (the existing form-1 fix still applies).

In `analyzers/sprintfbytes/testdata/go119/a.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 2. Replace

```go
	buf = append(buf, []byte(fmt.Sprintf("name=%s", name))...) // want `appending fmt.Sprintf output builds a throwaway string; use fmt.Appendf\(buf, ...\)`
	buf = append(buf, fmt.Sprint(n)...)                         // want `appending fmt.Sprint output builds a throwaway string; use fmt.Append\(buf, ...\)`
	raw := []byte(fmt.Sprintf("n=%d", n))                       // want `\[\]byte\(fmt.Sprintf\(...\)\) builds a throwaway string; use fmt.Appendf\(nil, ...\)`
	w.Write([]byte(fmt.Sprintf("n=%d", n)))
	var named Bytes
	named = append(named, fmt.Sprintln(n)...) // want `appending fmt.Sprintln output builds a throwaway string; use fmt.Appendln\(named, ...\)`
```

with

```go
	buf = append(buf, []byte(fmt.Sprintf("name=%s", name))...) // want `appending fmt.Sprintf output builds a throwaway string; use fmt.Appendf\(buf, ...\) \(Go 1.19\)$`
	buf = append(buf, fmt.Sprint(n)...)                        // want `appending fmt.Sprint output builds a throwaway string; use fmt.Append\(buf, ...\) \(Go 1.19\)$`
	raw := []byte(fmt.Sprintf("n=%d", n))                      // want `\[\]byte\(fmt.Sprintf\(...\)\) builds a throwaway string; use fmt.Appendf\(nil, ...\), which returns nil, not an empty slice, when the output is empty \(Go 1.19\)$`
	w.Write([]byte(fmt.Sprintf("n=%d", n)))
	var named Bytes
	named = append(named, fmt.Sprintln(n)...) // want `appending fmt.Sprintln output builds a throwaway string; use fmt.Appendln\(named, ...\) \(Go 1.19\)$`
```

Replacement 2 of 2. Replace

```go
	return []byte((fmt.Sprintf)("n=%d", n))
}
```

with

```go
	return []byte((fmt.Sprintf)("n=%d", n))
}

// Spread arguments (D141): fmt.Append* takes the same ...any as fmt.Sprint*,
// so a spread call is reported like any other.
func spread(w io.Writer, format string, args []any) ([]byte, []byte, []byte, []byte) {
	buf := []byte("hdr:")
	buf = append(buf, fmt.Sprintf(format, args...)...) // want `appending fmt.Sprintf output builds a throwaway string; use fmt.Appendf\(buf, ...\) \(Go 1.19\)$`
	buf = append(buf, []byte(fmt.Sprint(args...))...)  // want `appending fmt.Sprint output builds a throwaway string; use fmt.Append\(buf, ...\) \(Go 1.19\)$`
	buf = append(buf, fmt.Sprintln(args...)...)        // want `appending fmt.Sprintln output builds a throwaway string; use fmt.Appendln\(buf, ...\) \(Go 1.19\)$`
	raw := []byte(fmt.Sprintf(format, args...))        // want `\[\]byte\(fmt.Sprintf\(...\)\) builds a throwaway string; use fmt.Appendf\(nil, ...\), which returns nil, not an empty slice, when the output is empty \(Go 1.19\)$`
	plain := []byte(fmt.Sprint(args...))               // want `\[\]byte\(fmt.Sprint\(...\)\) builds a throwaway string; use fmt.Append\(nil, ...\), which returns nil, not an empty slice, when the output is empty \(Go 1.19\)$`
	line := []byte(fmt.Sprintln(args...))              // want `\[\]byte\(fmt.Sprintln\(...\)\) builds a throwaway string; use fmt.Appendln\(nil, ...\), which returns nil, not an empty slice, when the output is empty \(Go 1.19\)$`
	w.Write([]byte(fmt.Sprintf(format, args...)))
	_ = plain
	return buf, raw, line, []byte(format)
}

// A named variadic wrapper is not fmt.Sprintf: only the fmt functions match.
func logf(format string, args ...any) []byte {
	return []byte(sprintf(format, args...))
}

func sprintf(format string, args ...any) string { return fmt.Sprintf(format, args...) }
```

In `analyzers/sprintfbytes/testdata/go119/a.go.golden`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 2. Replace

```go
	buf = append(buf, []byte(fmt.Sprintf("name=%s", name))...) // want `appending fmt.Sprintf output builds a throwaway string; use fmt.Appendf\(buf, ...\)`
	buf = append(buf, fmt.Sprint(n)...)                         // want `appending fmt.Sprint output builds a throwaway string; use fmt.Append\(buf, ...\)`
	raw := []byte(fmt.Sprintf("n=%d", n))                       // want `\[\]byte\(fmt.Sprintf\(...\)\) builds a throwaway string; use fmt.Appendf\(nil, ...\)`
	w.Write([]byte(fmt.Sprintf("n=%d", n)))
	var named Bytes
	named = append(named, fmt.Sprintln(n)...) // want `appending fmt.Sprintln output builds a throwaway string; use fmt.Appendln\(named, ...\)`
```

with

```go
	buf = append(buf, []byte(fmt.Sprintf("name=%s", name))...) // want `appending fmt.Sprintf output builds a throwaway string; use fmt.Appendf\(buf, ...\) \(Go 1.19\)$`
	buf = append(buf, fmt.Sprint(n)...)                        // want `appending fmt.Sprint output builds a throwaway string; use fmt.Append\(buf, ...\) \(Go 1.19\)$`
	raw := []byte(fmt.Sprintf("n=%d", n))                      // want `\[\]byte\(fmt.Sprintf\(...\)\) builds a throwaway string; use fmt.Appendf\(nil, ...\), which returns nil, not an empty slice, when the output is empty \(Go 1.19\)$`
	w.Write([]byte(fmt.Sprintf("n=%d", n)))
	var named Bytes
	named = append(named, fmt.Sprintln(n)...) // want `appending fmt.Sprintln output builds a throwaway string; use fmt.Appendln\(named, ...\) \(Go 1.19\)$`
```

Replacement 2 of 2. Replace

```go
	return []byte((fmt.Sprintf)("n=%d", n))
}
```

with

```go
	return []byte((fmt.Sprintf)("n=%d", n))
}

// Spread arguments (D141): fmt.Append* takes the same ...any as fmt.Sprint*,
// so a spread call is reported like any other.
func spread(w io.Writer, format string, args []any) ([]byte, []byte, []byte, []byte) {
	buf := []byte("hdr:")
	buf = append(buf, fmt.Sprintf(format, args...)...) // want `appending fmt.Sprintf output builds a throwaway string; use fmt.Appendf\(buf, ...\) \(Go 1.19\)$`
	buf = append(buf, []byte(fmt.Sprint(args...))...)  // want `appending fmt.Sprint output builds a throwaway string; use fmt.Append\(buf, ...\) \(Go 1.19\)$`
	buf = append(buf, fmt.Sprintln(args...)...)        // want `appending fmt.Sprintln output builds a throwaway string; use fmt.Appendln\(buf, ...\) \(Go 1.19\)$`
	raw := []byte(fmt.Sprintf(format, args...))        // want `\[\]byte\(fmt.Sprintf\(...\)\) builds a throwaway string; use fmt.Appendf\(nil, ...\), which returns nil, not an empty slice, when the output is empty \(Go 1.19\)$`
	plain := []byte(fmt.Sprint(args...))               // want `\[\]byte\(fmt.Sprint\(...\)\) builds a throwaway string; use fmt.Append\(nil, ...\), which returns nil, not an empty slice, when the output is empty \(Go 1.19\)$`
	line := []byte(fmt.Sprintln(args...))              // want `\[\]byte\(fmt.Sprintln\(...\)\) builds a throwaway string; use fmt.Appendln\(nil, ...\), which returns nil, not an empty slice, when the output is empty \(Go 1.19\)$`
	w.Write([]byte(fmt.Sprintf(format, args...)))
	_ = plain
	return buf, raw, line, []byte(format)
}

// A named variadic wrapper is not fmt.Sprintf: only the fmt functions match.
func logf(format string, args ...any) []byte {
	return []byte(sprintf(format, args...))
}

func sprintf(format string, args ...any) string { return fmt.Sprintf(format, args...) }
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy go test -count=1 ./analyzers/sprintfbytes
```
Expected: `--- FAIL: TestSprintfbytes` and `FAIL	github.com/jacaudi/tricorder/analyzers/sprintfbytes`; the failures are 8 diagnostic mismatches (missing spread diagnostics and the old form-2 message).

- [ ] **Step 3: Implement.**

In `analyzers/sprintfbytes/sprintfbytes.go`, make these 3 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 3. Replace

```go
// []byte("") is non-nil while fmt.Appendf(nil, "") is nil (golang/go#77557).
```

with

```go
// []byte("") is non-nil while fmt.Appendf(nil, "") is nil (golang/go#77557),
// so the message names the difference (D141).
```

Replacement 2 of 3. Replace

```go
		pass.Reportf(call.Pos(), "[]byte(%s(...)) builds a throwaway string; use %s(nil, ...) (Go 1.19)", name, appendFor(name))
```

with

```go
		pass.Reportf(call.Pos(), "[]byte(%s(...)) builds a throwaway string; use %s(nil, ...), which returns nil, not an empty slice, when the output is empty (Go 1.19)", name, appendFor(name))
```

Replacement 3 of 3. Replace

```go
// sprintCall returns the qualified name when e calls fmt.Sprint*.
func sprintCall(pass *analysis.Pass, e ast.Expr) (string, bool) {
	call, ok := e.(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() {
```

with

```go
// sprintCall returns the qualified name when e calls fmt.Sprint*. A spread
// call (fmt.Sprintf(format, args...)) matches too: fmt.Append* takes the same
// ...any, so the rewrite compiles unchanged (D141).
func sprintCall(pass *analysis.Pass, e ast.Expr) (string, bool) {
	call, ok := e.(*ast.CallExpr)
	if !ok {
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy go test -count=1 ./analyzers/sprintfbytes
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/sprintfbytes` (one line per package).

- [ ] **Step 5: Add the `current/` case, its byte-identical `go118/` copy, the golden line and the RULES.md cells.**

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-sprintfbytes"></a>TR-sprintfbytes | `[]byte(fmt.Sprintf(…))` / `append(b, fmt.Sprintf(…)...)` → `fmt.Append*` (no auto-fix, D7) | modern-go-guidelines Go 1.19; D7, D34; design §6.10 | tricorder `sprintfbytes` | ENFORCED | P1 |
```

with

```markdown
| <a id="tr-sprintfbytes"></a>TR-sprintfbytes | `[]byte(fmt.Sprintf(…))` / `append(b, fmt.Sprintf(…)...)` → `fmt.Append*` (no auto-fix, D7) | modern-go-guidelines Go 1.19; D7, D34, D141; design §6.10; Phase 4 design §7.1 | tricorder `sprintfbytes` | ENFORCED | P1 |
```

Replacement 2 of 2. Replace

```markdown
| GS-63 | `fmt.Appendf` | modern-go-guidelines Go 1.19 | tricorder `sprintfbytes` — missing: spread-argument `fmt.Sprint*(format, args...)` calls (P4) | PARTIAL | P4 |
```

with

```markdown
| GS-63 | `fmt.Appendf` | modern-go-guidelines Go 1.19 | tricorder `sprintfbytes` | ENFORCED | P4 |
```

Replace the whole of `e2e/testdata/current/expected.txt` with:

```
appendclone: appendclone.go:5
assertreuse: assertreuse_test.go:12
benchloop: gated_test.go:6
buildererr: buildererr.go:13
chandir: chan.go:3
clearloop: clearloop.go:5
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
newval: gated.go:7
nogoinctor: ctor.go:8
optionstyle: optionstyle.go:9
persistflag: persistflag.go:7
reverseloop: reverseloop.go:5
secretfield: secretfield.go:6
sliceindex: sliceindex.go:5
sprintfbytes: gated.go:11
sprintfbytes: gated.go:15
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
testifymix: testifymix_test.go:12
testpanic: testpanic_test.go:7
testrelpath: testrelpath_test.go:9
tlsfloor: net.go:10
versionvars: cmd/tool/main.go:3
```

In `e2e/testdata/current/gated.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```go
	return []byte(fmt.Sprintf("n=%d", n))
}
```

with

```go
	return []byte(fmt.Sprintf("n=%d", n))
}

func renderAll(format string, args []any) []byte {
	return []byte(fmt.Sprintf(format, args...))
}
```

In `e2e/testdata/go118/gated.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```go
	return []byte(fmt.Sprintf("n=%d", n))
}
```

with

```go
	return []byte(fmt.Sprintf("n=%d", n))
}

func renderAll(format string, args []any) []byte {
	return []byte(fmt.Sprintf(format, args...))
}
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```
Expected: `ok  	github.com/jacaudi/tricorder/e2e`, then no diff output, then `223 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. A diff line here is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy mkdir -p /tmp/go-tricorder-phase4b
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase4b/lint-cache.XXXXXX) bin/custom-gcl run"
```
Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy bash /tmp/go-tricorder-phase4b/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b /tmp/go-tricorder-phase4b/churn-out sprintfbytes
```
Expected: `stormglass … sprintfbytes=0`, `fleet-cli … sprintfbytes=0`, `diyddns … sprintfbytes=0` (design §4.2: delta 0/0/0; main is also 0/0/0).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy git add RULES.md analyzers/sprintfbytes analyzers/sprintfbytes/sprintfbytes.go e2e/testdata/current/expected.txt e2e/testdata/current/gated.go e2e/testdata/go118/gated.go
rtk proxy git commit -m "fix(sprintfbytes): report spread calls and name the nil result of form 2" -m "Phase 4 design §7.1, D141: a fmt.Sprint* call with a spread final argument (fmt.Sprintf(format, args...)) is reported like any other call, in both forms; fmt.Append, Appendf and Appendln take the same ...any, so the suggested call compiles unchanged. Only the call.Ellipsis skip in sprintCall goes; the go1.19 gate, the Write skip (D34) and the qualified-call rule (D106) are unchanged, and a named variadic wrapper is still not reported. Form 2's message now says that Append*(nil, ...) returns nil, not an empty slice, when the output is empty, the one way it differs from []byte(fmt.Sprint*(...)); form 1 is identical and its message is unchanged." -m "RULES.md: GS-63 becomes ENFORCED, and TR-sprintfbytes cites D141 and Phase 4 design §7.1. The current/ fixture appends a spread case at the end of gated.go (sprintfbytes: gated.go:15), copied byte for byte to go118/. The upstream golden stays at 223 lines. Churn delta against main: stormglass 0, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `fix(sprintfbytes): report spread calls and name the nil result of form 2`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 2: `benchloop`: condition 2, `b.N` after the loop (design §7.2, D142; GS-83)

**Files:**
- Modify: `RULES.md`, `analyzers/benchloop/benchloop.go`, `analyzers/benchloop/testdata/go124/a_test.go`, `e2e/testdata/current/expected.txt`, `e2e/testdata/current/gated_test.go`, `e2e/testdata/go118/gated_test.go`

**Interfaces:**
- Consumes: the existing `benchloop` analyzer (Phase 1).
- Produces: no new API; `benchloop.Analyzer` reports more forms.

- [ ] **Step 1: Write the failing tests.** `BenchmarkReportsN` flips to reported; new positives (a `b.ReportMetric` after the loop, a `b.Cleanup` closure, `n := b.N`, `b.N` in a later loop's body, a later `for cond {}` with nil init and post) and negatives (`b.N` before the loop, inside the loop or a literal in it, and in a later loop's header) pin §7.2's three-part condition. The positive `BenchmarkAfterCondOnlyLoop` (a later `for cond {}` with nil init and post) pins `mentionsBN`'s nil guard.

In `analyzers/benchloop/testdata/go124/a_test.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 2. Replace

```go
func BenchmarkReportsN(b *testing.B) {
	for range b.N {
```

with

```go
// After the loop b.N is the total iteration count (go doc testing.B.Loop), so
// reading it there keeps its meaning under b.Loop (D142).
func BenchmarkReportsN(b *testing.B) {
	for range b.N { // want `b.N loop lets the compiler drop the measured code`
```

Replacement 2 of 2. Replace

```go
func BenchmarkAliasParam(b *B) {
	for range b.N { // want `b.N loop lets the compiler drop the measured code`
		work()
	}
}
```

with

```go
func BenchmarkAliasParam(b *B) {
	for range b.N { // want `b.N loop lets the compiler drop the measured code`
		work()
	}
}

func BenchmarkAfterMetric(b *testing.B) {
	total := 0
	for i := 0; i < b.N; i++ { // want `b.N loop lets the compiler drop the measured code`
		total += work()
	}
	b.ReportMetric(float64(total)/float64(b.N), "x/op")
}

func BenchmarkAfterInClosure(b *testing.B) {
	for range b.N { // want `b.N loop lets the compiler drop the measured code`
		work()
	}
	b.Cleanup(func() { b.ReportMetric(float64(b.N), "ops") })
}

// n := b.N after the loop is allowed; only a later loop bound by b.N itself is
// detected (a known false positive if n bounds one).
func BenchmarkAfterCopy(b *testing.B) {
	for range b.N { // want `b.N loop lets the compiler drop the measured code`
		work()
	}
	n := b.N
	if n > 1000 {
		b.Log(n)
	}
}

// A b.N in a later loop's body, not its header, is allowed (2c).
func BenchmarkAfterLoopBody(b *testing.B) {
	for range b.N { // want `b.N loop lets the compiler drop the measured code`
		work()
	}
	total := 0
	for i := 0; i < 3; i++ {
		total += b.N
	}
	_ = total
}

// Before the first b.Loop call b.N is not the iteration count, so setup sized
// by it would change meaning (2b).
func BenchmarkBeforeSizing(b *testing.B) {
	in := make([]int, b.N)
	for i := 0; i < b.N; i++ {
		in[i] = work()
	}
}

func BenchmarkBeforeUnrelated(b *testing.B) {
	n := b.N
	for range b.N {
		work()
	}
	_ = n
}

// 2b holds inside function literals too, even one that runs after the loop.
func BenchmarkBeforeInClosure(b *testing.B) {
	defer func() { b.Log(b.N) }()
	for range b.N {
		work()
	}
}

// Inside the loop b.N is 0 under b.Loop (2a).
func BenchmarkInsideBody(b *testing.B) {
	for range b.N {
		if work() > b.N {
			return
		}
	}
}

func BenchmarkInsideClosure(b *testing.B) {
	for range b.N {
		func() { _ = b.N }()
	}
}

// A later loop bounded by b.N would run unmeasured: b.Loop stops the timer
// when it returns false (2c). Each header position counts.
func BenchmarkAfterLoopCond(b *testing.B) {
	for range b.N {
		work()
	}
	for i := 0; i < b.N; i++ {
		work()
	}
}

func BenchmarkAfterLoopInit(b *testing.B) {
	for range b.N {
		work()
	}
	for i := b.N; i > 0; i-- {
		work()
	}
}

func BenchmarkAfterLoopPost(b *testing.B) {
	for range b.N {
		work()
	}
	for i := 0; i < 1<<20; i += b.N {
		work()
	}
}

func BenchmarkAfterRange(b *testing.B) {
	for i := 0; i < b.N; i++ {
		work()
	}
	for range b.N / 2 {
		work()
	}
}

// 2c applies inside a function literal after the loop too.
func BenchmarkAfterRangeInClosure(b *testing.B) {
	for range b.N {
		work()
	}
	b.Cleanup(func() {
		for range b.N {
			work()
		}
	})
}

// A timer call in the loop body still skips the rule (condition 4), even
// with a harmless b.N afterwards.
func BenchmarkAfterMetricTimer(b *testing.B) {
	for range b.N {
		b.StopTimer()
		work()
		b.StartTimer()
	}
	b.ReportMetric(float64(b.N), "ops")
}

// A later for statement with no init or post is searched safely.
func BenchmarkAfterCondOnlyLoop(b *testing.B) {
	for range b.N { // want `b.N loop lets the compiler drop the measured code`
		work()
	}
	for work() < 0 {
		work()
	}
}
```

In `e2e/testdata/current/gated_test.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```go
	}
}
```

with

```go
	}
}

func BenchmarkRenderTotal(b *testing.B) {
	for i := 0; i < b.N; i++ {
		render(1)
	}
	_ = b.N
}
```

In `e2e/testdata/go118/gated_test.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```go
	}
}
```

with

```go
	}
}

func BenchmarkRenderTotal(b *testing.B) {
	for i := 0; i < b.N; i++ {
		render(1)
	}
	_ = b.N
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy go test -count=1 ./analyzers/benchloop
```
Expected: `--- FAIL: TestBenchloop` and `FAIL	github.com/jacaudi/tricorder/analyzers/benchloop`; exactly the 5 new positives fail as missing diagnostics.

- [ ] **Step 3: Implement.**

In `analyzers/benchloop/benchloop.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 2. Replace

```go
	if b == nil || countBN(pass, fn.Body, b) != 1 || callsMethod(pass, fn.Body, b, "Loop") {
		return // conditions 2 and 5
	}
	for _, stmt := range fn.Body.List { // condition 1: directly in the body
		if loop, ok := bnLoop(pass, stmt, b); ok && !callsTimer(pass, loop, b) {
```

with

```go
	if b == nil || callsMethod(pass, fn.Body, b, "Loop") {
		return // condition 5
	}
	for _, stmt := range fn.Body.List { // condition 1: directly in the body
		if loop, ok := bnLoop(pass, stmt, b); ok && onlyAfter(pass, fn.Body, b, stmt) && !callsTimer(pass, loop, b) {
```

Replacement 2 of 2. Replace

```go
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
```

with

```go
// onlyAfter implements condition 2 (D142). The loop's own header b.N is the
// only b.N inside loop (2a: under b.Loop, b.N is 0 there); no b.N comes before
// loop (2b: before the first Loop call it is not the iteration count); and no
// b.N after loop bounds another for or range statement (2c: Loop stops the
// timer when it returns false, so that loop would run unmeasured). Any other
// b.N after loop is allowed: once Loop returns false, b.N holds the total
// iteration count (go doc testing.B.Loop). Function literals are searched too.
func onlyAfter(pass *analysis.Pass, body *ast.BlockStmt, b types.Object, loop ast.Stmt) bool {
	inside := 0
	ok := true
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ForStmt:
			if n != loop && mentionsBN(pass, b, n.Init, n.Cond, n.Post) {
				ok = false
			}
		case *ast.RangeStmt:
			if n != loop && mentionsBN(pass, b, n.X) {
				ok = false
			}
		case ast.Expr:
			if isBN(pass, n, b) {
				switch {
				case n.Pos() < loop.Pos():
					ok = false
				case n.Pos() < loop.End():
					inside++
				}
				return false
			}
		}
		return ok
	})
	return ok && inside == 1
}

// mentionsBN reports whether any of the non-nil nodes contains b.N.
func mentionsBN(pass *analysis.Pass, b types.Object, nodes ...ast.Node) bool {
	found := false
	for _, node := range nodes {
		if node == nil { // a for statement's absent init, condition or post
			continue
		}
		ast.Inspect(node, func(n ast.Node) bool {
			if e, ok := n.(ast.Expr); ok && isBN(pass, e, b) {
				found = true
			}
			return !found
		})
	}
	return found
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy go test -count=1 ./analyzers/benchloop
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/benchloop` (one line per package).

- [ ] **Step 5: Add the `current/` case, its byte-identical `go118/` copy, the golden line and the RULES.md cells.**

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-benchloop"></a>TR-benchloop | Suggest `for b.Loop()` over a `b.N` loop (no auto-fix) | modern-go-guidelines Go 1.24; D7; design §6.9 | tricorder `benchloop` | ENFORCED | P1 |
```

with

```markdown
| <a id="tr-benchloop"></a>TR-benchloop | Suggest `for b.Loop()` over a `b.N` loop (no auto-fix) | modern-go-guidelines Go 1.24; D7, D142; design §6.9; Phase 4 design §7.2 | tricorder `benchloop` | ENFORCED | P1 |
```

Replacement 2 of 2. Replace

```markdown
| GS-83 | `b.Loop()` | modern-go-guidelines Go 1.24 | tricorder `benchloop` (the three `b.N` loop forms; deliberately skips loops that call `StopTimer`/`StartTimer`/`ResetTimer`) — missing: benchmarks where `b.N` also appears outside the loop (P4) | PARTIAL | P4 |
```

with

```markdown
| GS-83 | `b.Loop()` | modern-go-guidelines Go 1.24 | tricorder `benchloop` (the three `b.N` loop forms; `b.N` after the loop is allowed unless it bounds another loop) — missing: loops that call `StopTimer`/`StartTimer`/`ResetTimer` (declined, Phase 1 D7, golang/go#74967), and benchmarks that use `b.N` before the loop (declined, D142: setup sized by `b.N` changes meaning under `b.Loop`) | PARTIAL | — |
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
newval: gated.go:7
nogoinctor: ctor.go:8
optionstyle: optionstyle.go:9
persistflag: persistflag.go:7
reverseloop: reverseloop.go:5
secretfield: secretfield.go:6
sliceindex: sliceindex.go:5
sprintfbytes: gated.go:11
sprintfbytes: gated.go:15
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
testifymix: testifymix_test.go:12
testpanic: testpanic_test.go:7
testrelpath: testrelpath_test.go:9
tlsfloor: net.go:10
versionvars: cmd/tool/main.go:3
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```
Expected: `ok  	github.com/jacaudi/tricorder/e2e`, then no diff output, then `223 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. A diff line here is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy mkdir -p /tmp/go-tricorder-phase4b
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase4b/lint-cache.XXXXXX) bin/custom-gcl run"
```
Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy bash /tmp/go-tricorder-phase4b/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b /tmp/go-tricorder-phase4b/churn-out benchloop
```
Expected: `stormglass … benchloop=0`, `fleet-cli … benchloop=0`, `diyddns … benchloop=0` (design §4.2: delta 0/0/0).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy git add RULES.md analyzers/benchloop analyzers/benchloop/benchloop.go e2e/testdata/current/expected.txt e2e/testdata/current/gated_test.go e2e/testdata/go118/gated_test.go
rtk proxy git commit -m "fix(benchloop): allow b.N after the loop unless it bounds another loop" -m "Phase 4 design §7.2, D142: condition 2, \"b.N appears exactly once in the whole benchmark function\", is replaced by three parts, searched through function literals too. 2a: the loop's own header b.N is the only b.N inside the loop (under b.Loop it is 0 there). 2b: no b.N appears before the loop (before the first Loop call it is not the iteration count, so setup sized by it changes meaning). 2c: a b.N after the loop is not in the init, condition or post of a for statement or the expression of a range statement (Loop stops the timer when it returns false, so that loop would run unmeasured). Any other b.N after the loop is allowed: once Loop returns false, b.N holds the total iteration count (go doc testing.B.Loop; a probe printed before=1 inside=0 after=2000). Conditions 1, 3, 4 and 5 and the message are unchanged." -m "BenchmarkReportsN flips from not reported to reported. New fixtures cover b.ReportMetric and b.Cleanup after the loop, n := b.N and a b.N in a later loop's body (reported), and b.N before the loop (also in a deferred literal), inside the body or a literal in it, and in a later loop's init, condition, post or range expression, also inside a literal (not reported)." -m "RULES.md: GS-83 stays PARTIAL with Phase — and names both declined shapes; TR-benchloop cites D142 and Phase 4 design §7.2. The current/ fixture appends a benchmark whose b.N loop is followed by _ = b.N at the end of gated_test.go (benchloop: gated_test.go:12), copied byte for byte to go118/. The upstream golden stays at 223 lines. Churn delta against main: stormglass 0, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `fix(benchloop): allow b.N after the loop unless it bounds another loop`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 3: `newval`: non-constant values (design §7.3, D143; GS-86, EG-D2), and `objident.PredeclaredAt`

**Files:**
- Create: `analyzers/newval/testdata/go126/b.go`, `analyzers/newval/testdata/go126/b.go.golden`, `analyzers/newval/testdata/go126/generic.go`, `internal/objident/testdata/at/at.go`, `internal/objident/testdata/at/go.mod`, `internal/objident/testdata/at/pkg/pkg.go`
- Modify: `RULES.md`, `analyzers/clearloop/clearloop.go`, `analyzers/newval/doc.go`, `analyzers/newval/newval.go`, `analyzers/newval/testdata/go125/a.go`, `analyzers/newval/testdata/go126/a.go`, `analyzers/newval/testdata/go126/a.go.golden`, `e2e/testdata/current/expected.txt`, `e2e/testdata/current/gated.go`, `e2e/testdata/go118/gated.go`, `internal/objident/objident.go`, `internal/objident/objident_test.go`

**Interfaces:**
- Consumes: the existing `newval` analyzer (Phase 1) and `clearloop` (slice 4a).
- Produces: `objident.PredeclaredAt(sc *types.Scope, pos token.Pos, name string) bool` (whether `name`, looked up from the innermost scope `sc` at `pos`, is the predeclared identifier; used by `newval` and `clearloop`, it replaces `newval`'s `new` lookup and `clearloop`'s `clearVisible`, plan gate parked DRY note).

- [ ] **Step 1: Write the failing tests.** `testdata/go126/a.go`'s `nonConstant` case flips to reported; the new `b.go` covers every clause of §7.3 (types and kinds, the composite exclusion, condition 6's next-statement rules, the 80-rune elision, builtin path callees such as `unsafe.Sizeof(&x)`, which are rejected); `b.go.golden` is identical to `b.go` because only literal `:=` cases are fixed. `go125/a.go` gains a below-gate case. `objident` gains a probe module `testdata/at` and an outside-any-scope unit test for `PredeclaredAt`.

In `analyzers/newval/testdata/go125/a.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```go
}
```

with

```go
}

func belowGateValue(n int) *int {
	x := n + 1
	return &x
}
```

In `analyzers/newval/testdata/go126/a.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```go
func nonConstant() *time.Time {
	start := time.Now()
	return &start
```

with

```go
// A non-constant initializer whose &x is in the next statement (Phase 4
// design §7.3, D143).
func nonConstant() *time.Time {
	start := time.Now()
	return &start // want `start is declared only to take its address; use new\(time.Now\(\)\) \(Go 1.26\)$`
```

In `analyzers/newval/testdata/go126/a.go.golden`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```go
func nonConstant() *time.Time {
	start := time.Now()
	return &start
```

with

```go
// A non-constant initializer whose &x is in the next statement (Phase 4
// design §7.3, D143).
func nonConstant() *time.Time {
	start := time.Now()
	return &start // want `start is declared only to take its address; use new\(time.Now\(\)\) \(Go 1.26\)$`
```

In `internal/objident/objident_test.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 2. Replace

```go
	"path/filepath"
```

with

```go
	"path/filepath"
	"strings"
```

Replacement 2 of 2. Replace

```go

func TestObjects(t *testing.T) {
```

with

```go

// reportVisible reports, at every return statement, which of new, clear and
// nosuch PredeclaredAt finds to be the builtin there. nosuch is not
// predeclared, so it is never listed.
var reportVisible = &analysis.Analyzer{
	Name: "reportvisible",
	Doc:  "reports which predeclared names PredeclaredAt finds at each return",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if ret, ok := n.(*ast.ReturnStmt); ok {
					var names []string
					for _, name := range []string{"new", "clear", "nosuch"} {
						if PredeclaredAt(pass.Pkg.Scope().Innermost(ret.Pos()), ret.Pos(), name) {
							names = append(names, name)
						}
					}
					pass.Reportf(ret.Pos(), "visible: %s", strings.Join(names, " "))
				}
				return true
			})
		}
		return nil, nil
	},
}

func TestPredeclaredAt(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "at"), reportVisible, "./...")
}

func TestPredeclaredAtOutsideAnyScope(t *testing.T) {
	sc := types.NewPackage("p", "p").Scope().Innermost(token.NoPos) // nil: no scope holds NoPos
	if PredeclaredAt(sc, token.NoPos, "new") {
		t.Error(`PredeclaredAt(nil scope, NoPos, "new") = true, want false: no scope holds the position`)
	}
}

func TestObjects(t *testing.T) {
```

Create `analyzers/newval/testdata/go126/b.go`:

```go
package a

import (
	"encoding/json"
	"fmt"
	"time"
	"unsafe"
)

type Row struct {
	Name    string
	Expires *time.Time
	Count   *int
}

type issue struct{ line int }

type matcher struct{}

func (matcher) matches(*issue) bool { return true }

type store struct{ n int }

func (s *store) put(*int) {}

func use(...any)           {}
func use2(*int) bool       { return true }
func compute() int         { return 1 }
func mutate()              {}
func two() (int, int)      { return 1, 2 }
func run(f func() int) int { return f() }

type flag bool

// --- reported: S2, the next statement, takes &x and nothing in it can move
// relative to the initializer (condition 6) ---

func callReturn() *int {
	x := compute()
	return &x // want `x is declared only to take its address; use new\(compute\(\)\) \(Go 1.26\)$`
}

func methodResult(a fmt.Stringer) *string {
	s := a.String()
	return &s // want `s is declared only to take its address; use new\(a.String\(\)\)`
}

func receive(ch chan int) *int {
	x := <-ch
	return &x // want `x is declared only to take its address; use new\(<-ch\)`
}

func deref(p *issue) *issue {
	c := *p
	return &c // want `c is declared only to take its address; use new\(\*p\)`
}

// S2 kinds: an expression statement, := and = with plain identifiers, var.
func exprStmt() {
	x := compute()
	use2(&x) // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func defineP() *int {
	x := compute()
	p := &x // want `x is declared only to take its address; use new\(compute\(\)\)`
	return p
}

func assignP() *int {
	var p *int
	x := compute()
	p = &x // want `x is declared only to take its address; use new\(compute\(\)\)`
	return p
}

func varP() *int {
	x := compute()
	var p = &x // want `x is declared only to take its address; use new\(compute\(\)\)`
	return p
}

// (d): constants, types, nil and package-level functions around &x, and
// path callees that are package-level functions or conversions.
func nilSibling() (*int, error) {
	x := compute()
	return &x, nil // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func constantSiblings() ([]byte, error) {
	exp := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	return json.Marshal(Row{Name: "a", Expires: &exp}) // want `exp is declared only to take its address; use new\(time.Date\(2030, 1, 2, 3, 4, 5, 0, time.UTC\)\)`
}

func namedConstantSibling() (*int, int) {
	x := compute()
	return &x, limit // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func pointerLiteral() *Row {
	x := compute()
	return &Row{Name: "b", Count: &x} // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func sliceLiteral() []any {
	x := compute()
	return []any{1, &x, "c"} // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func conversionCallee() unsafe.Pointer {
	x := compute()
	return unsafe.Pointer(&x) // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func funcValueSibling() {
	x := compute()
	use(compute, (&x)) // want `x is declared only to take its address; use new\(compute\(\)\)`
}

// (c): an initializer without calls or receives tolerates variable reads
// around &x, and any path callee.
func pureReads(t issue, m matcher, want bool) bool {
	l := t
	use(want, m.matches(&l), t.line) // want `l is declared only to take its address; use new\(t\)`
	return want
}

func pureArithmetic(n int) *int {
	v := n + 1
	return &v // want `v is declared only to take its address; use new\(n \+ 1\)`
}

func conversionThenRead(n int) (*time.Duration, int) {
	d := time.Duration(n)
	return &d, n // want `d is declared only to take its address; use new\(time.Duration\(n\)\)`
}

func lenThenRead(s []int) (*int, []int) {
	n := len(s)
	return &n, s // want `n is declared only to take its address; use new\(len\(s\)\)`
}

func pureConversion(n int, s []int) *time.Duration {
	d := time.Duration(n) + time.Duration(len(s))
	return &d // want `d is declared only to take its address; use new\(time.Duration\(n\) \+ time.Duration\(len\(s\)\)\)`
}

// Declarations: var x = e (never fixed) and var x T = e.
func varNoType() *int {
	var x = compute()
	return &x // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func varSameType() *int {
	var x int = compute()
	return &x // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func varInterface(err error) *error {
	var e error = err
	return &e // want `e is declared only to take its address; use new\(err\)`
}

// The constant path is unchanged and covers var x = <constant>, diagnostic
// only, at any distance.
func varConstant() *int {
	var x = 30
	mutate()
	return &x // want `x is declared only to take its address; use new\(30\)`
}

// A long or multi-line initializer is shown as new(...) in the message only.
func multiline() *int {
	x := run(func() int {
		return 1
	})
	return &x // want `x is declared only to take its address; use new\(\.\.\.\) \(Go 1.26\)$`
}

// 80 characters are shown; 81 are not.
func longest(aVeryLongArgumentName, anotherVeryLongArgumentName, yetAnotherLongName int) *int {
	x := aVeryLongArgumentName + anotherVeryLongArgumentName + yetAnotherLongName + 12345
	return &x // want `x is declared only to take its address; use new\(aVeryLongArgumentName \+ anotherVeryLongArgumentName \+ yetAnotherLongName \+ 12345\) \(Go 1.26\)$`
}

func tooLong(aVeryLongArgumentName, anotherVeryLongArgumentName, yetAnotherLongName int) *int {
	x := aVeryLongArgumentName + anotherVeryLongArgumentName + yetAnotherLongName + 123456
	return &x // want `x is declared only to take its address; use new\(\.\.\.\) \(Go 1.26\)$`
}

// --- not reported ---

// (a) A statement between the declaration and &x: the call would move.
func gap() *time.Time {
	start := time.Now()
	mutate()
	return &start
}

// (a) S2 of another kind.
func sendStmt(ch chan *int) {
	x := compute()
	ch <- &x
}

func indexTarget(ps []*int, i int) {
	x := compute()
	ps[i] = &x
}

func fieldTarget(r *Row) {
	x := compute()
	r.Count = &x
}

func opAssign(p *uintptr) {
	x := compute()
	*p += uintptr(unsafe.Pointer(&x))
}

// (b) &x is evaluated conditionally, later, or in another block.
func shortCircuit(ok bool) bool {
	x := compute()
	return ok && use2(&x)
}

func inIf(ok bool) *int {
	x := compute()
	if ok {
		return &x
	}
	return nil
}

func inSwitchInit() *int {
	x := compute()
	switch p := &x; {
	case p != nil:
		return p
	}
	return nil
}

func deferred() {
	x := compute()
	defer use(&x)
}

func goStmt() {
	x := compute()
	go use(&x)
}

func mapKey() map[*int]bool {
	x := compute()
	return map[*int]bool{&x: true}
}

func calleeArg() {
	x := compute()
	pick(&x)()
}

func pick(*int) func() { return mutate }

// (c) A call before or after &x may run before a variable read in a call-free
// initializer.
func earlierCallPure(n int) {
	x := n + 1
	use(compute(), &x)
}

func laterCallPure(n int) {
	x := n + 1
	use(&x, compute())
}

func calleeCallPure(n int) {
	x := n + 1
	pickFn()(&x)
}

func pickFn() func(*int) { return func(*int) {} }

// (d) With a call or receive in the initializer: another call, a variable
// read, a method callee, a function-variable callee or a builtin callee.
func earlierCall() {
	x := compute()
	use(compute(), &x)
}

func variableSibling(n int) {
	x := compute()
	use(n, &x)
}

func variableSiblingAfter(n int) {
	x := compute()
	use(&x, n)
}

func methodReceiver(s *store) {
	x := compute()
	s.put(&x)
}

func funcVariable(f func(*int)) {
	x := compute()
	f(&x)
}

func builtinCallee() []*int {
	x := compute()
	return append([]*int(nil), &x)
}

func packageVariable() (*int, *time.Location) {
	x := compute()
	return &x, time.UTC
}

func receiveSibling(ch chan int) (*int, int) {
	x := compute()
	return &x, <-ch
}

func funcLitSibling() {
	x := compute()
	use(&x, func() {})
}

// Declarations that new(e) would not reproduce.
// (Unkeyed: condition 5 already rejects a keyed literal, whose field names do
// not resolve through scope.)
func literalInit(n int) *issue {
	x := issue{n}
	return &x
}

func pointerLiteralInit(n int) **issue {
	x := &issue{n}
	return &x
}

func interfaceType() *fmt.Stringer {
	var x fmt.Stringer = time.Second
	return &x
}

func concreteToInterface(d time.Duration) *fmt.Stringer {
	var x fmt.Stringer = d
	return &x
}

func untypedBool(a, b int) *flag {
	var x flag = a < b
	return &x
}

func shift(n uint) *int64 {
	var x int64 = 1 << n
	return &x
}

func explicitConstant() *int64 {
	var x int64 = 30
	return &x
}

func explicitNamedConstant() *int64 {
	var x int64 = limit
	return &x
}

func nilInit() *error {
	var e error = nil
	return &e
}

func multi() *int {
	x, _ := two()
	return &x
}

func twoNames() *int {
	var x, y = compute(), 2
	_ = y
	return &x
}

func twice() *int {
	x := compute()
	p := &x
	_ = x
	return p
}

// Condition 5: the x in the initializer is the outer x, shadowed at &x.
func shadowedSource(x int) *int {
	{
		x := x + 1
		return &x
	}
}

// Condition 3: new is not the builtin at &x.
func shadowedNewValue() *int {
	new := compute
	x := new()
	return &x
}

// A builtin on the path may not evaluate its argument at all: unsafe.Sizeof
// would drop the nil-pointer panic of *p (probed). Every builtin callee is
// rejected, in both (c) and (d).
func sizeofPure(p *[4]int) uintptr {
	x := *p
	return unsafe.Sizeof(&x)
}

func lenPure(p *[4]int) int {
	x := *p
	return len(&x)
}

func appendPure(n int) []*int {
	x := n + 1
	return append([]*int(nil), &x)
}

func constDecl(p *[4]int) uintptr {
	x := *p
	const size = unsafe.Sizeof(&x)
	return size
}

// An op-assignment reads its target.
func opAssignIdent() uintptr {
	var n uintptr
	x := compute()
	n += uintptr(unsafe.Pointer(&x))
	return n
}

// Only & (of a composite literal) is on the path, no other unary operator.
func negated() int {
	x := compute()
	return -load(&x)
}

func load(p *int) int { return *p }

// (c): a function literal or a receive next to &x.
func funcLitSiblingPure(n int) {
	x := n + 1
	use(&x, func() {})
}

func receiveSiblingPure(n int, ch chan int) (*int, int) {
	x := n + 1
	return &x, <-ch
}

// (d): a receive in the initializer, like a call, allows no read next to &x.
func receiveThenRead(ch chan int, n int) (*int, int) {
	x := <-ch
	return &x, n
}

// A type holding &x in an array length is not on the path.
func arrayLength(p *[4]int) int {
	x := *p
	var a [unsafe.Sizeof(&x)]byte
	return len(a)
}
```

Create `analyzers/newval/testdata/go126/b.go.golden`:

```go
package a

import (
	"encoding/json"
	"fmt"
	"time"
	"unsafe"
)

type Row struct {
	Name    string
	Expires *time.Time
	Count   *int
}

type issue struct{ line int }

type matcher struct{}

func (matcher) matches(*issue) bool { return true }

type store struct{ n int }

func (s *store) put(*int) {}

func use(...any)           {}
func use2(*int) bool       { return true }
func compute() int         { return 1 }
func mutate()              {}
func two() (int, int)      { return 1, 2 }
func run(f func() int) int { return f() }

type flag bool

// --- reported: S2, the next statement, takes &x and nothing in it can move
// relative to the initializer (condition 6) ---

func callReturn() *int {
	x := compute()
	return &x // want `x is declared only to take its address; use new\(compute\(\)\) \(Go 1.26\)$`
}

func methodResult(a fmt.Stringer) *string {
	s := a.String()
	return &s // want `s is declared only to take its address; use new\(a.String\(\)\)`
}

func receive(ch chan int) *int {
	x := <-ch
	return &x // want `x is declared only to take its address; use new\(<-ch\)`
}

func deref(p *issue) *issue {
	c := *p
	return &c // want `c is declared only to take its address; use new\(\*p\)`
}

// S2 kinds: an expression statement, := and = with plain identifiers, var.
func exprStmt() {
	x := compute()
	use2(&x) // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func defineP() *int {
	x := compute()
	p := &x // want `x is declared only to take its address; use new\(compute\(\)\)`
	return p
}

func assignP() *int {
	var p *int
	x := compute()
	p = &x // want `x is declared only to take its address; use new\(compute\(\)\)`
	return p
}

func varP() *int {
	x := compute()
	var p = &x // want `x is declared only to take its address; use new\(compute\(\)\)`
	return p
}

// (d): constants, types, nil and package-level functions around &x, and
// path callees that are package-level functions or conversions.
func nilSibling() (*int, error) {
	x := compute()
	return &x, nil // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func constantSiblings() ([]byte, error) {
	exp := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	return json.Marshal(Row{Name: "a", Expires: &exp}) // want `exp is declared only to take its address; use new\(time.Date\(2030, 1, 2, 3, 4, 5, 0, time.UTC\)\)`
}

func namedConstantSibling() (*int, int) {
	x := compute()
	return &x, limit // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func pointerLiteral() *Row {
	x := compute()
	return &Row{Name: "b", Count: &x} // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func sliceLiteral() []any {
	x := compute()
	return []any{1, &x, "c"} // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func conversionCallee() unsafe.Pointer {
	x := compute()
	return unsafe.Pointer(&x) // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func funcValueSibling() {
	x := compute()
	use(compute, (&x)) // want `x is declared only to take its address; use new\(compute\(\)\)`
}

// (c): an initializer without calls or receives tolerates variable reads
// around &x, and any path callee.
func pureReads(t issue, m matcher, want bool) bool {
	l := t
	use(want, m.matches(&l), t.line) // want `l is declared only to take its address; use new\(t\)`
	return want
}

func pureArithmetic(n int) *int {
	v := n + 1
	return &v // want `v is declared only to take its address; use new\(n \+ 1\)`
}

func conversionThenRead(n int) (*time.Duration, int) {
	d := time.Duration(n)
	return &d, n // want `d is declared only to take its address; use new\(time.Duration\(n\)\)`
}

func lenThenRead(s []int) (*int, []int) {
	n := len(s)
	return &n, s // want `n is declared only to take its address; use new\(len\(s\)\)`
}

func pureConversion(n int, s []int) *time.Duration {
	d := time.Duration(n) + time.Duration(len(s))
	return &d // want `d is declared only to take its address; use new\(time.Duration\(n\) \+ time.Duration\(len\(s\)\)\)`
}

// Declarations: var x = e (never fixed) and var x T = e.
func varNoType() *int {
	var x = compute()
	return &x // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func varSameType() *int {
	var x int = compute()
	return &x // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func varInterface(err error) *error {
	var e error = err
	return &e // want `e is declared only to take its address; use new\(err\)`
}

// The constant path is unchanged and covers var x = <constant>, diagnostic
// only, at any distance.
func varConstant() *int {
	var x = 30
	mutate()
	return &x // want `x is declared only to take its address; use new\(30\)`
}

// A long or multi-line initializer is shown as new(...) in the message only.
func multiline() *int {
	x := run(func() int {
		return 1
	})
	return &x // want `x is declared only to take its address; use new\(\.\.\.\) \(Go 1.26\)$`
}

// 80 characters are shown; 81 are not.
func longest(aVeryLongArgumentName, anotherVeryLongArgumentName, yetAnotherLongName int) *int {
	x := aVeryLongArgumentName + anotherVeryLongArgumentName + yetAnotherLongName + 12345
	return &x // want `x is declared only to take its address; use new\(aVeryLongArgumentName \+ anotherVeryLongArgumentName \+ yetAnotherLongName \+ 12345\) \(Go 1.26\)$`
}

func tooLong(aVeryLongArgumentName, anotherVeryLongArgumentName, yetAnotherLongName int) *int {
	x := aVeryLongArgumentName + anotherVeryLongArgumentName + yetAnotherLongName + 123456
	return &x // want `x is declared only to take its address; use new\(\.\.\.\) \(Go 1.26\)$`
}

// --- not reported ---

// (a) A statement between the declaration and &x: the call would move.
func gap() *time.Time {
	start := time.Now()
	mutate()
	return &start
}

// (a) S2 of another kind.
func sendStmt(ch chan *int) {
	x := compute()
	ch <- &x
}

func indexTarget(ps []*int, i int) {
	x := compute()
	ps[i] = &x
}

func fieldTarget(r *Row) {
	x := compute()
	r.Count = &x
}

func opAssign(p *uintptr) {
	x := compute()
	*p += uintptr(unsafe.Pointer(&x))
}

// (b) &x is evaluated conditionally, later, or in another block.
func shortCircuit(ok bool) bool {
	x := compute()
	return ok && use2(&x)
}

func inIf(ok bool) *int {
	x := compute()
	if ok {
		return &x
	}
	return nil
}

func inSwitchInit() *int {
	x := compute()
	switch p := &x; {
	case p != nil:
		return p
	}
	return nil
}

func deferred() {
	x := compute()
	defer use(&x)
}

func goStmt() {
	x := compute()
	go use(&x)
}

func mapKey() map[*int]bool {
	x := compute()
	return map[*int]bool{&x: true}
}

func calleeArg() {
	x := compute()
	pick(&x)()
}

func pick(*int) func() { return mutate }

// (c) A call before or after &x may run before a variable read in a call-free
// initializer.
func earlierCallPure(n int) {
	x := n + 1
	use(compute(), &x)
}

func laterCallPure(n int) {
	x := n + 1
	use(&x, compute())
}

func calleeCallPure(n int) {
	x := n + 1
	pickFn()(&x)
}

func pickFn() func(*int) { return func(*int) {} }

// (d) With a call or receive in the initializer: another call, a variable
// read, a method callee, a function-variable callee or a builtin callee.
func earlierCall() {
	x := compute()
	use(compute(), &x)
}

func variableSibling(n int) {
	x := compute()
	use(n, &x)
}

func variableSiblingAfter(n int) {
	x := compute()
	use(&x, n)
}

func methodReceiver(s *store) {
	x := compute()
	s.put(&x)
}

func funcVariable(f func(*int)) {
	x := compute()
	f(&x)
}

func builtinCallee() []*int {
	x := compute()
	return append([]*int(nil), &x)
}

func packageVariable() (*int, *time.Location) {
	x := compute()
	return &x, time.UTC
}

func receiveSibling(ch chan int) (*int, int) {
	x := compute()
	return &x, <-ch
}

func funcLitSibling() {
	x := compute()
	use(&x, func() {})
}

// Declarations that new(e) would not reproduce.
// (Unkeyed: condition 5 already rejects a keyed literal, whose field names do
// not resolve through scope.)
func literalInit(n int) *issue {
	x := issue{n}
	return &x
}

func pointerLiteralInit(n int) **issue {
	x := &issue{n}
	return &x
}

func interfaceType() *fmt.Stringer {
	var x fmt.Stringer = time.Second
	return &x
}

func concreteToInterface(d time.Duration) *fmt.Stringer {
	var x fmt.Stringer = d
	return &x
}

func untypedBool(a, b int) *flag {
	var x flag = a < b
	return &x
}

func shift(n uint) *int64 {
	var x int64 = 1 << n
	return &x
}

func explicitConstant() *int64 {
	var x int64 = 30
	return &x
}

func explicitNamedConstant() *int64 {
	var x int64 = limit
	return &x
}

func nilInit() *error {
	var e error = nil
	return &e
}

func multi() *int {
	x, _ := two()
	return &x
}

func twoNames() *int {
	var x, y = compute(), 2
	_ = y
	return &x
}

func twice() *int {
	x := compute()
	p := &x
	_ = x
	return p
}

// Condition 5: the x in the initializer is the outer x, shadowed at &x.
func shadowedSource(x int) *int {
	{
		x := x + 1
		return &x
	}
}

// Condition 3: new is not the builtin at &x.
func shadowedNewValue() *int {
	new := compute
	x := new()
	return &x
}

// A builtin on the path may not evaluate its argument at all: unsafe.Sizeof
// would drop the nil-pointer panic of *p (probed). Every builtin callee is
// rejected, in both (c) and (d).
func sizeofPure(p *[4]int) uintptr {
	x := *p
	return unsafe.Sizeof(&x)
}

func lenPure(p *[4]int) int {
	x := *p
	return len(&x)
}

func appendPure(n int) []*int {
	x := n + 1
	return append([]*int(nil), &x)
}

func constDecl(p *[4]int) uintptr {
	x := *p
	const size = unsafe.Sizeof(&x)
	return size
}

// An op-assignment reads its target.
func opAssignIdent() uintptr {
	var n uintptr
	x := compute()
	n += uintptr(unsafe.Pointer(&x))
	return n
}

// Only & (of a composite literal) is on the path, no other unary operator.
func negated() int {
	x := compute()
	return -load(&x)
}

func load(p *int) int { return *p }

// (c): a function literal or a receive next to &x.
func funcLitSiblingPure(n int) {
	x := n + 1
	use(&x, func() {})
}

func receiveSiblingPure(n int, ch chan int) (*int, int) {
	x := n + 1
	return &x, <-ch
}

// (d): a receive in the initializer, like a call, allows no read next to &x.
func receiveThenRead(ch chan int, n int) (*int, int) {
	x := <-ch
	return &x, n
}

// A type holding &x in an array length is not on the path.
func arrayLength(p *[4]int) int {
	x := *p
	var a [unsafe.Sizeof(&x)]byte
	return len(a)
}
```

Create `analyzers/newval/testdata/go126/generic.go`:

```go
package a

import "slices"

func g[T any](T) {}

// A generic function without explicit instantiation takes its type arguments
// from the declared type, so new(g) and new(slices.Sort) do not compile.
func genericFunc() *func(int) {
	var f func(int) = g
	return &f
}

func genericQualified() *func([]int) {
	var f func([]int) = slices.Sort
	return &f
}

// An explicit instantiation has a type of its own.
func instantiated() *func(int) {
	var f func(int) = g[int]
	return &f // want `^f is declared only to take its address; use new\(g\[int\]\) \(Go 1\.26\)$`
}

func g2[A, B any](A, B) {}

// A partial instantiation infers the rest from the declared type too:
// new(g2[int]) cannot infer B.
func partial() *func(int, string) {
	var f func(int, string) = g2[int]
	return &f
}

func fullList() *func(int, string) {
	var f func(int, string) = g2[int, string]
	return &f // want `^f is declared only to take its address; use new\(g2\[int, string\]\) \(Go 1\.26\)$`
}

// nil takes its type from the declaration: new(nil) does not compile.
func nilPointer() **int {
	var p *int = nil
	return &p
}
```

Create `internal/objident/testdata/at/at.go`:

```go
package at

func plain() int {
	return 0 // want `visible: new clear$`
}

func shadowed() int {
	new := 1
	return new // want `visible: clear$`
}

// A name declared after pos does not shadow the builtin at pos.
func declaredLater() int {
	if true {
		return 0 // want `visible: new clear$`
	}
	new := 2
	return new // want `visible: clear$`
}

func param(clear int) int {
	return clear // want `visible: new$`
}
```

Create `internal/objident/testdata/at/go.mod`:

```
module at

go 1.26
```

Create `internal/objident/testdata/at/pkg/pkg.go`:

```go
package pkg

// A package-level declaration shadows the builtin in every file of the package.
func clear() {}

func f() {
	return // want `visible: new$`
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy go test -count=1 ./internal/objident ./analyzers/newval ./analyzers/clearloop
```
Expected: `internal/objident/objident_test.go:…: undefined: PredeclaredAt` and `FAIL	github.com/jacaudi/tricorder/internal/objident [build failed]`; `--- FAIL: TestNewval` and `FAIL	github.com/jacaudi/tricorder/analyzers/newval`; `ok  	github.com/jacaudi/tricorder/analyzers/clearloop` (its tests are unchanged; Step 3 only moves its shadowed-`clear` check onto the new helper).

- [ ] **Step 3: Implement.**

In `analyzers/clearloop/clearloop.go`, make these 3 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 3. Replace

```go
	if !exprident.Same(info, call.Args[0], loop.X) || !stmtident.IsVar(info, call.Args[1], info.Defs[key]) || !clearVisible(pass, loop.Pos()) {
```

with

```go
	if !exprident.Same(info, call.Args[0], loop.X) || !stmtident.IsVar(info, call.Args[1], info.Defs[key]) || !objident.PredeclaredAt(pass.Pkg.Scope().Innermost(loop.Pos()), loop.Pos(), "clear") {
```

Replacement 2 of 3. Replace

```go
	if !isZero(info, assign.Rhs[0], info.TypeOf(index)) || !clearVisible(pass, stmt.Pos()) {
```

with

```go
	if !isZero(info, assign.Rhs[0], info.TypeOf(index)) || !objident.PredeclaredAt(pass.Pkg.Scope().Innermost(stmt.Pos()), stmt.Pos(), "clear") {
```

Replacement 3 of 3. Replace

```go
	return call
}

// clearVisible reports whether the name clear at pos is the builtin, so the
// suggested clear(...) compiles there.
func clearVisible(pass *analysis.Pass, pos token.Pos) bool {
	_, obj := pass.Pkg.Scope().Innermost(pos).LookupParent("clear", pos)
	return obj == types.Universe.Lookup("clear")
```

with

```go
	return call
```

In `analyzers/newval/doc.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```go
// Go 1.26 new(expr) replaces (modern-go-guidelines; design §6.7).
```

with

```go
// Go 1.26 new(expr) replaces (modern-go-guidelines; design §6.7, amended by
// Phase 4 design §7.3).
```

In `analyzers/newval/newval.go`, make these 14 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 14. Replace

```go

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/gover"
```

with

```go
	"strings"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/objident"
```

Replacement 2 of 14. Replace

```go
const gate = "go1.26"

// Analyzer reports x := <constant>; ... &x where new(<constant>) is equivalent.
```

with

```go
const (
	gate     = "go1.26"
	maxShown = 80 // the longest initializer a message quotes (Phase 4 design §7.3)
)

// Analyzer reports a variable declared only to take its address where
// new(<value>) is equivalent: a constant initializer at any distance from the
// &x, or a non-constant one whose &x is in the next statement.
```

Replacement 3 of 14. Replace

```go
	stmt *ast.AssignStmt
	obj  types.Object
	uses []*ast.Ident
```

with

```go
	stmt  ast.Stmt // the *ast.AssignStmt or *ast.DeclStmt that declares obj
	value ast.Expr
	obj   types.Object
	uses  []*ast.Ident
```

Replacement 4 of 14. Replace

```go
		if !sameIteration(anc, c.stmt) || !resolvesSame(pass, c.stmt.Rhs[0], addr.Pos()) {
			continue
```

with

```go
		if !sameIteration(anc, c.stmt) || !resolvesSame(pass, c.value, addr.Pos()) {
			continue
		}
		if pass.TypesInfo.Types[c.value].Value == nil && !movable(pass.TypesInfo, anc, c) {
			continue // condition 6: new(<value>) would run at a different time
```

Replacement 5 of 14. Replace

```go
// candidates returns x := <constant> declarations in body, keyed by x.
```

with

```go
// candidates returns the single-variable declarations x := e, var x = e and
// var x T = e in body whose x new(e) could replace, keyed by x.
```

Replacement 6 of 14. Replace

```go
		as, ok := n.(*ast.AssignStmt)
		if !ok || as.Tok != token.DEFINE || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
			return true
		}
		id, ok := as.Lhs[0].(*ast.Ident)
		if !ok || id.Name == "_" {
```

with

```go
		stmt, id, value, typ := singleVar(n)
		if stmt == nil || id.Name == "_" {
```

Replacement 7 of 14. Replace

```go
		if obj == nil || pass.TypesInfo.Types[as.Rhs[0]].Value == nil {
			return true // not a new variable, or not a compile-time constant
		}
		cands[obj] = &candidate{stmt: as, obj: obj}
```

with

```go
		if obj == nil || !newable(pass.TypesInfo, obj, value, typ) {
			return true // not a new variable, or new(value) is not a *T holding it
		}
		cands[obj] = &candidate{stmt: stmt, value: value, obj: obj}
```

Replacement 8 of 14. Replace

```go
	return cands
```

with

```go
	return cands
}

// singleVar matches x := e, var x = e and var x T = e, returning the
// statement, x, e and T (nil when absent). stmt is nil for any other node.
func singleVar(n ast.Node) (stmt ast.Stmt, id *ast.Ident, value, typ ast.Expr) {
	switch n := n.(type) {
	case *ast.AssignStmt:
		if n.Tok == token.DEFINE && len(n.Lhs) == 1 && len(n.Rhs) == 1 {
			if id, ok := n.Lhs[0].(*ast.Ident); ok {
				return n, id, n.Rhs[0], nil
			}
		}
	case *ast.DeclStmt:
		if gd, ok := n.Decl.(*ast.GenDecl); ok && gd.Tok == token.VAR && len(gd.Specs) == 1 {
			if vs, ok := gd.Specs[0].(*ast.ValueSpec); ok && len(vs.Names) == 1 && len(vs.Values) == 1 {
				return n, vs.Names[0], vs.Values[0], vs.Type
			}
		}
	}
	return nil, nil, nil, nil
}

// newable reports whether new(value) allocates a variable of obj's type
// holding value. A composite literal is left to &T{...} (an unscheduled
// follow-up, D143). With an explicit type T, only a value of type T that has
// a type of its own (ownType) qualifies: a constant (var x int64 = 5), a
// comparison, a shift or a generic function (var f func(int) = g) would give
// new a different type, or none.
func newable(info *types.Info, obj types.Object, value, typ ast.Expr) bool {
	switch v := ast.Unparen(value).(type) {
	case *ast.CompositeLit:
		return false
	case *ast.UnaryExpr:
		if _, lit := ast.Unparen(v.X).(*ast.CompositeLit); lit && v.Op == token.AND {
			return false
		}
	}
	if typ == nil {
		return true
	}
	return types.Identical(obj.Type(), info.TypeOf(value)) && ownType(info, value)
}

// ownType reports whether e has a type of its own, which it keeps wherever it
// is written: e is not a constant, nil or a generic function left to type
// inference, and through parentheses it is a call, an identifier, a selector,
// an index or instantiation, a dereference, a type assertion or a slice
// expression. The others can take their type from where they are written:
// var x int64 = 1 << n makes the shift an int64, where new(1 << n) does not,
// and new(g) of a generic g does not compile.
func ownType(info *types.Info, e ast.Expr) bool {
	e = ast.Unparen(e)
	if info.Types[e].Value != nil || objident.Predeclared(info, e, "nil") || inferred(info, e) {
		return false
	}
	switch e.(type) {
	case *ast.CallExpr, *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr, *ast.IndexListExpr, *ast.StarExpr, *ast.TypeAssertExpr, *ast.SliceExpr:
		return true
	}
	return false
}

// inferred reports whether e names a generic function and leaves some of its
// type arguments to inference: g or pkg.G, or g[int] when g has more type
// parameters, which only the context may supply (new(g[int]) cannot infer the
// rest; probed). A partial instantiation that constraint inference completes
// (slices.Sort[[]int]) counts too: a miss, never a false positive.
func inferred(info *types.Info, e ast.Expr) bool {
	explicit := 0
	switch x := e.(type) {
	case *ast.IndexExpr:
		e, explicit = x.X, 1
	case *ast.IndexListExpr:
		e, explicit = x.X, len(x.Indices)
	}
	if sel, ok := ast.Unparen(e).(*ast.SelectorExpr); ok {
		e = sel.Sel
	}
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return false
	}
	inst, ok := info.Instances[id]
	return ok && inst.TypeArgs.Len() > explicit
```

Replacement 9 of 14. Replace

```go
// sameIteration implements condition 2: no loop or closure lies between the
// declaration's block and the &x, so &x runs at most once per declaration.
func sameIteration(anc []ast.Node, decl *ast.AssignStmt) bool {
	start := -1
	for i, n := range anc {
		if b, ok := n.(*ast.BlockStmt); ok && slices.Contains(b.List, ast.Stmt(decl)) {
```

with

```go
// declBlock returns the index in anc of the block that lists decl, or -1.
func declBlock(anc []ast.Node, decl ast.Stmt) int {
	start := -1
	for i, n := range anc {
		if b, ok := n.(*ast.BlockStmt); ok && slices.Contains(b.List, decl) {
```

Replacement 10 of 14. Replace

```go
	}
	if start < 0 {
```

with

```go
	}
	return start
}

// sameIteration implements condition 2: no loop or closure lies between the
// declaration's block and the &x, so &x runs at most once per declaration.
func sameIteration(anc []ast.Node, decl ast.Stmt) bool {
	start := declBlock(anc, decl)
	if start < 0 {
```

Replacement 11 of 14. Replace

```go
	if sc == nil {
		return false
	}
	if _, obj := sc.LookupParent("new", pos); obj != types.Universe.Lookup("new") {
```

with

```go
	if !objident.PredeclaredAt(sc, pos, "new") {
```

Replacement 12 of 14. Replace

```go
	src := nodeText(pass.Fset, c.stmt.Rhs[0])
```

with

```go
	src := nodeText(pass.Fset, c.value)
	shown := src // the message elides a long initializer; a fix keeps it whole
	if utf8.RuneCountInString(src) > maxShown || strings.Contains(src, "\n") {
		shown = "..."
	}
```

Replacement 13 of 14. Replace

```go
		Message: c.obj.Name() + " is declared only to take its address; use new(" + src + ") (Go 1.26)",
	}
	if isLiteral(c.stmt.Rhs[0]) {
		if start, end, ok := lineRange(pass.Fset, f, c.stmt); ok {
```

with

```go
		Message: c.obj.Name() + " is declared only to take its address; use new(" + shown + ") (Go 1.26)",
	}
	// Only x := <literal> is fixed: Phase 4 adds no fixes (D132), so a var
	// declaration is reported without one.
	if as, ok := c.stmt.(*ast.AssignStmt); ok && isLiteral(c.value) {
		if start, end, ok := lineRange(pass.Fset, f, as); ok {
```

Replacement 14 of 14. Replace

```go
	return buf.String()
}
```

with

```go
	return buf.String()
}

// movable implements condition 6 (Phase 4 design §7.3, D143) for a
// non-constant initializer, which new(<value>) evaluates at the &x rather
// than at the declaration. The spec orders calls and receives but leaves
// variable reads unordered against them, so only provable cases pass:
//
//   - (a) the &x is in S2, the statement right after the declaration, which
//     is an expression statement, a return, an = or := assignment to plain
//     identifiers, or a var declaration;
//   - (b) S2 reaches the &x only through call arguments, composite-literal
//     elements, key-value values, &T{} and parentheses;
//   - (c) a call-free initializer allows variable reads elsewhere in S2, but
//     no other call or receive;
//   - (d) an initializer with a call or receive allows only constants, types,
//     nil and package-level functions elsewhere in S2. A call on the path is
//     off the path itself, so its callee must be one of those too: a method
//     call reads its receiver, a function variable is a read.
//
// No call on the path may be a builtin: unsafe.Sizeof(new(*p)) never
// evaluates *p, so it would drop the nil-pointer panic of x := *p (probed).
// anc is the ancestor stack of the use of x, ending at the &x.
func movable(info *types.Info, anc []ast.Node, c *candidate) bool {
	start := declBlock(anc, c.stmt)
	block, ok := anc[start].(*ast.BlockStmt) // sameIteration found it
	if !ok {
		return false
	}
	i := slices.Index(block.List, c.stmt)
	if i+1 == len(block.List) || anc[start+1] != ast.Node(block.List[i+1]) {
		return false // (a): not the next statement
	}
	path := anc[start+1:]
	pure := callFree(info, c.value)
	onPath := map[ast.Node]bool{}
	notRead := map[ast.Node]bool{} // assignment targets and struct field keys
	for k := range len(path) - 1 {
		if !step(info, path[k], path[k+1], notRead) {
			return false // (a) or (b)
		}
		onPath[path[k]] = true
	}
	addr := path[len(path)-1]
	ast.Inspect(path[0], func(n ast.Node) bool {
		switch {
		case !ok || n == nil || n == addr || notRead[n]:
			return false
		case onPath[n]:
			return true
		}
		if pure {
			ok = callFree(info, n) // (c)
		} else {
			ok = inert(info, n) // (d)
		}
		return false // n roots a subtree off the path, judged whole
	})
	return ok
}

// step reports whether parent evaluates child, which leads to the &x,
// unconditionally and as one of the operand kinds (a) and (b) allow. It
// records the names in parent that are written, not read, in notRead.
func step(info *types.Info, parent, child ast.Node, notRead map[ast.Node]bool) bool {
	switch p := parent.(type) {
	case *ast.ExprStmt, *ast.ReturnStmt, *ast.ParenExpr, *ast.DeclStmt, *ast.GenDecl, *ast.ValueSpec, *ast.CompositeLit:
		// A type holding &x (an array length) fails the next step, and a
		// const declaration can hold &x only in a builtin call, rejected below.
		return true
	case *ast.AssignStmt:
		if p.Tok != token.DEFINE && p.Tok != token.ASSIGN {
			return false
		}
		for _, lhs := range p.Lhs {
			if _, ok := lhs.(*ast.Ident); !ok {
				return false // an index or indirection target is evaluated first
			}
			notRead[lhs] = true
		}
		return true
	case *ast.CallExpr:
		_, builtin := typeutil.Callee(info, p).(*types.Builtin)
		isArg := slices.ContainsFunc(p.Args, func(e ast.Expr) bool { return ast.Node(e) == child })
		return isArg && !builtin
	case *ast.KeyValueExpr:
		if fieldKey(info, p) {
			notRead[p.Key] = true
		}
		return child == ast.Node(p.Value)
	case *ast.UnaryExpr:
		return p.Op == token.AND // &T{...}: any other operand of & fails the next step
	}
	return false
}

// fieldKey reports whether kv's key names a struct field, which reads nothing.
func fieldKey(info *types.Info, kv *ast.KeyValueExpr) bool {
	id, ok := kv.Key.(*ast.Ident)
	if !ok {
		return false
	}
	v, ok := info.Uses[id].(*types.Var)
	return ok && v.IsField()
}

// callFree reports whether n runs no call, receive or function literal, other
// than conversions and the builtins len and cap: it only reads variables.
func callFree(info *types.Info, n ast.Node) bool {
	ok := true
	ast.Inspect(n, func(m ast.Node) bool {
		switch m := m.(type) {
		case *ast.FuncLit:
			ok = false
		case *ast.UnaryExpr:
			if m.Op == token.ARROW {
				ok = false
			}
		case *ast.CallExpr:
			if !info.Types[m.Fun].IsType() && !objident.Builtin(info, m, "len") && !objident.Builtin(info, m, "cap") {
				ok = false
			}
		}
		return ok
	})
	return ok
}

// inert reports whether n reads no variable and runs no call or receive: it is
// built from constants, types, nil, package-level functions and conversions.
func inert(info *types.Info, n ast.Node) bool {
	ok := true
	ast.Inspect(n, func(m ast.Node) bool {
		if !ok {
			return false
		}
		if e, isExpr := m.(ast.Expr); isExpr {
			if tv := info.Types[e]; tv.Value != nil || tv.IsType() || tv.IsNil() {
				return false
			}
		}
		// A receive needs a channel operand, which is a variable read or a call
		// unless it is a converted nil, and a receive on that never returns.
		switch m := m.(type) {
		case *ast.FuncLit:
			ok = false
		case *ast.CallExpr:
			if !info.Types[m.Fun].IsType() {
				ok = false
			}
		case *ast.KeyValueExpr:
			if fieldKey(info, m) {
				ok = inert(info, m.Value)
				return false
			}
		case *ast.Ident:
			if info.Defs[m] == nil {
				switch info.Uses[m].(type) {
				case *types.Func, *types.PkgName:
				default:
					ok = false // a variable read
				}
			}
		}
		return ok
	})
	return ok
}
```

In `internal/objident/objident.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 2. Replace

```go
	"go/ast"
```

with

```go
	"go/ast"
	"go/token"
```

Replacement 2 of 2. Replace

```go
	return fn.Name()
}
```

with

```go
	return fn.Name()
}

// PredeclaredAt reports whether name, looked up at pos in sc, the innermost
// scope holding pos (pkg.Scope().Innermost(pos)), denotes the predeclared
// identifier name, so a suggestion that writes name there (new(x), clear(m))
// means the builtin. A declaration in scope at pos shadows it. A nil sc, for a
// pos no scope holds, finds nothing.
func PredeclaredAt(sc *types.Scope, pos token.Pos, name string) bool {
	_, obj := sc.LookupParent(name, pos)
	return obj != nil && obj == types.Universe.Lookup(name)
}
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy go test -count=1 ./internal/objident ./analyzers/newval ./analyzers/clearloop
```
Expected: `ok  	github.com/jacaudi/tricorder/internal/objident`, `ok  	github.com/jacaudi/tricorder/analyzers/newval`, `ok  	github.com/jacaudi/tricorder/analyzers/clearloop` (one line per package).

- [ ] **Step 5: Add the `current/` case, its byte-identical `go118/` copy, the golden line and the RULES.md cells.**

In `RULES.md`, make these 3 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 3. Replace

```markdown
| <a id="tr-newval"></a>TR-newval | `x := <constant>; … &x` → `new(<constant>)` (auto-fix for literals) | modern-go-guidelines Go 1.26; design §6.7 | tricorder `newval` | ENFORCED | P1 |
```

with

```markdown
| <a id="tr-newval"></a>TR-newval | Suggest `new(expr)` for a variable declared only to take its address: `x := <constant>` or `var x = <constant>` at any distance, or a non-constant initializer whose `&x` is in the next statement (Go 1.26; fix for basic literals in `:=` only) | modern-go-guidelines Go 1.26; D143; design §6.7; Phase 4 design §7.3 | tricorder `newval` | ENFORCED | P1 |
```

Replacement 2 of 3. Replace

```markdown
| GS-86 | `new(expr)` | modern-go-guidelines Go 1.26 | tricorder `newval` (compile-time constant initializers only); modernize `newexpr` (`func f(x T) *T { return &x }` helpers only) — missing: non-constant values and other `&tmp` forms (P4) | PARTIAL | P4 |
```

with

```markdown
| GS-86 | `new(expr)` | modern-go-guidelines Go 1.26 | tricorder `newval` (constant initializers at any distance; non-constant initializers whose `&x` is in the next statement, D143); modernize `newexpr` (`func f(x T) *T { return &x }` helpers only) — missing: composite-literal initializers (`&T{…}`) and `var x T; &x` → `new(T)` (unscheduled) | PARTIAL | unscheduled |
```

Replacement 3 of 3. Replace

```markdown
| EG-D2 | `new(expr)` | Effective Go #allocation_new | tricorder `newval` (compile-time constant initializers only); modernize `newexpr` (`func f(x T) *T { return &x }` helpers only) — missing: non-constant values and other `&tmp` forms (P4) | PARTIAL | P4 |
```

with

```markdown
| EG-D2 | `new(expr)` | Effective Go #allocation_new | tricorder `newval` (constant initializers at any distance; non-constant initializers whose `&x` is in the next statement, D143); modernize `newexpr` (`func f(x T) *T { return &x }` helpers only) — missing: composite-literal initializers (`&T{…}`) and `var x T; &x` → `new(T)` (unscheduled) | PARTIAL | unscheduled |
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
optionstyle: optionstyle.go:9
persistflag: persistflag.go:7
reverseloop: reverseloop.go:5
secretfield: secretfield.go:6
sliceindex: sliceindex.go:5
sprintfbytes: gated.go:11
sprintfbytes: gated.go:15
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
testifymix: testifymix_test.go:12
testpanic: testpanic_test.go:7
testrelpath: testrelpath_test.go:9
tlsfloor: net.go:10
versionvars: cmd/tool/main.go:3
```

In `e2e/testdata/current/gated.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```go
	return []byte(fmt.Sprintf(format, args...))
}
```

with

```go
	return []byte(fmt.Sprintf(format, args...))
}

func label(n int) *string {
	s := fmt.Sprint(n)
	return &s
}
```

In `e2e/testdata/go118/gated.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```go
	return []byte(fmt.Sprintf(format, args...))
}
```

with

```go
	return []byte(fmt.Sprintf(format, args...))
}

func label(n int) *string {
	s := fmt.Sprint(n)
	return &s
}
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```
Expected: `ok  	github.com/jacaudi/tricorder/e2e`, then no diff output, then `223 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. A diff line here is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy mkdir -p /tmp/go-tricorder-phase4b
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase4b/lint-cache.XXXXXX) bin/custom-gcl run"
```
Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy bash /tmp/go-tricorder-phase4b/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b /tmp/go-tricorder-phase4b/churn-out newval
```
Expected: `stormglass … newval=0`, `fleet-cli … newval=4`, `diyddns … newval=9` (design §4.2: delta 0/+1/+1 over main's 0/3/8; the new sites are fleet-cli `internal/expiry/expiry_test.go:136` and diyddns `internal/server/feed/snapshot.go:65`).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy git add RULES.md analyzers/clearloop/clearloop.go analyzers/newval analyzers/newval/doc.go analyzers/newval/newval.go e2e/testdata/current/expected.txt e2e/testdata/current/gated.go e2e/testdata/go118/gated.go internal/objident internal/objident/objident.go internal/objident/objident_test.go
rtk proxy git commit -m "feat(newval): report non-constant initializers whose &x is in the next statement" -m "Phase 4 design §7.3, D143. Declarations: x := e, var x = e and, for a non-constant e of exactly x's type whose top level is a call, identifier, selector, index or instantiation, dereference, type assertion or slice expression, and which is not nil or a generic function left to type inference, var x T = e (a comparison or shift could be untyped, so new(e) would not be *T; new(g) of a generic g, or new(g[int]) of a g with two type parameters, does not compile, probed). newval's own ownType helper holds this test. Composite-literal and &T{...} initializers and var x T = <constant> are not reported. The constant path is unchanged and now covers var x = <constant>, at any distance; a var declaration never gets the fix (D132)." -m "A non-constant e is reported only under condition 6. (a) The &x is in the very next statement S2 of the same block, which is an expression statement, a return, an = or := assignment to plain identifiers, or a var declaration. (b) S2 reaches the &x only through call arguments, composite-literal elements, key-value values, &T{} and parentheses. (c) A call-free e (conversions, len and cap allowed) tolerates variable reads in S2 but no other call or receive. (d) An e with a call or receive tolerates only constants, types, nil and package-level functions elsewhere in S2, so a method callee (a receiver read), a function variable, a builtin or any variable read rejects it. No call on the path may be a builtin: unsafe.Sizeof(new(*p)) never evaluates *p, so x := *p; return unsafe.Sizeof(&x) would lose its nil-pointer panic (probed). In the message only, an initializer over 80 characters or spanning lines is shown as new(...)." -m "objident.PredeclaredAt single-sources the \"predeclared name is the builtin at pos\" lookup that newval (new) and clearloop (clear) each carried; clearloop now calls it, unchanged in behaviour. It takes the innermost scope at pos, which newval already holds for its identifier checks, and a nil scope finds nothing ((*types.Scope).LookupParent is nil-safe)." -m "RULES.md: TR-newval's Rule cell is rewritten and cites D143 and Phase 4 design §7.3; GS-86 and EG-D2 stay PARTIAL with Phase unscheduled, missing composite-literal initializers and var x T; &x. The current/ fixture appends s := fmt.Sprint(n); return &s at the end of gated.go (newval: gated.go:20), copied byte for byte to go118/. The upstream golden stays at 223 lines. Churn delta against main: stormglass 0, fleet-cli +1 (internal/expiry/expiry_test.go:136), diyddns +1 (internal/server/feed/snapshot.go:65), both true positives." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(newval): report non-constant initializers whose &x is in the next statement`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 4: `exprident.OwnType`, `objident.PackageAt` and `cmpor` (design §6.1, D138; GS-77)

**Files:**
- Create: `analyzers/cmpor/cmpor.go`, `analyzers/cmpor/cmpor_test.go`, `analyzers/cmpor/doc.go`, `analyzers/cmpor/testdata/go121/a.go`, `analyzers/cmpor/testdata/go121/go.mod`, `analyzers/cmpor/testdata/go122/a.go`, `analyzers/cmpor/testdata/go122/a_test.go`, `analyzers/cmpor/testdata/go122/gen.go`, `analyzers/cmpor/testdata/go122/go.mod`, `analyzers/cmpor/testdata/go122/gocmp/cmp.go`, `analyzers/cmpor/testdata/go122/ignored.go`, `analyzers/cmpor/testdata/go122/othercmp.go`, `analyzers/cmpor/testdata/go122/shadow.go`, `e2e/testdata/current/cmpor.go`, `internal/exprident/testdata/a/callfree.go`, `internal/exprident/testdata/a/owntype.go`, `internal/objident/testdata/pkgat/decl/decl.go`, `internal/objident/testdata/pkgat/go.mod`, `internal/objident/testdata/pkgat/gocmp/cmp.go`, `internal/objident/testdata/pkgat/other.go`, `internal/objident/testdata/pkgat/renamed.go`, `internal/objident/testdata/pkgat/std.go`, `internal/objident/testdata/pkgat/unbound.go`
- Modify: `RULES.md`, `analyzers/newval/newval.go`, `e2e/testdata/current/expected.txt`, `internal/exprident/doc.go`, `internal/exprident/exprident.go`, `internal/exprident/exprident_test.go`, `internal/objident/doc.go`, `internal/objident/objident.go`, `internal/objident/objident_test.go`, `tricorder.go`

**Interfaces:**
- Consumes: `exprident` and `stmtident` helpers, `typeident.IsError`, `objident.Builtin`, `objident.Predeclared`, `scope.Files`, `gover.FileAtLeast` (existing).
- Produces: `exprident.OwnType(info *types.Info, e ast.Expr) bool` and `exprident.CallFree(info *types.Info, n ast.Node) bool` (both moved from `newval` unchanged, which now calls them); `objident.PackageAt(pkg *types.Package, pos token.Pos, path string) bool` (whether writing the std package's name at `pos` means that package; used by Tasks 5–6); `cmpor.Analyzer` (name `cmpor`).

- [ ] **Step 1: Write the failing tests.** `exprident`'s probe test gains `OwnType` cases (`testdata/a/owntype.go`); `objident` gains the `testdata/pkgat` probe module. `cmpor` has `testdata/go122` (every message variant and every Ignores bullet, including plan rulings R8, R9 and R14: captured or address-taken locals, float variables as fallbacks, interface zeros, type parameters, shadowed `cmp`, and the unfolded message when the initializer has a call and a fallback is a variable) and `testdata/go121` (below the gate, silent).

In `internal/exprident/exprident_test.go`, make these 3 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 3. Replace

```go
// Indexable, and the second pair(key, e) with a given key reports Same for the
// two e.
```

with

```go
// Indexable, owntype(e) and owntypeOf[F](e) OwnType, callfree(e) CallFree,
// and the second pair(key, e) with a given key reports Same for the two e.
```

Replacement 2 of 3. Replace

```go
				id, ok := call.Fun.(*ast.Ident)
```

with

```go
				fun := call.Fun
				if ix, ok := fun.(*ast.IndexExpr); ok {
					fun = ix.X // owntypeOf[F](e)
				}
				id, ok := fun.(*ast.Ident)
```

Replacement 3 of 3. Replace

```go
					pass.Reportf(call.Pos(), "%s", Indexable(call.Args[0]))
```

with

```go
					pass.Reportf(call.Pos(), "%s", Indexable(call.Args[0]))
				case "owntype", "owntypeOf":
					pass.Reportf(call.Pos(), "%s", verdict(OwnType(info, call.Args[0]), "own type"))
				case "callfree":
					pass.Reportf(call.Pos(), "%s", verdict(CallFree(info, call.Args[0]), "call free"))
```

In `internal/objident/objident_test.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```go

func TestPredeclaredAt(t *testing.T) {
```

with

```go

// reportPackage reports, at every return statement, whether PackageAt finds
// that cmp written there would mean the standard library's cmp.
var reportPackage = &analysis.Analyzer{
	Name: "reportpackage",
	Doc:  "reports whether PackageAt finds cmp usable at each return",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if ret, ok := n.(*ast.ReturnStmt); ok {
					if PackageAt(pass.Pkg, ret.Pos(), "cmp") {
						pass.Reportf(ret.Pos(), "cmp usable")
					} else {
						pass.Reportf(ret.Pos(), "cmp not usable")
					}
				}
				return true
			})
		}
		return nil, nil
	},
}

func TestPackageAt(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "pkgat"), reportPackage, "./...")
}

func TestPackageAtOutsideAnyScope(t *testing.T) {
	if PackageAt(types.NewPackage("p", "p"), token.NoPos, "cmp") {
		t.Error(`PackageAt(empty package, NoPos, "cmp") = true, want false: no scope holds the position`)
	}
}

func TestPredeclaredAt(t *testing.T) {
```

Create `analyzers/cmpor/cmpor_test.go`:

```go
package cmpor_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/cmpor"
)

func TestCmpor(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go122"), cmpor.Analyzer, "./...")
}

func TestCmporBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go121"), cmpor.Analyzer, "./...")
}
```

Create `analyzers/cmpor/testdata/go121/a.go`:

```go
package a

func belowGate(name string) string {
	if name == "" {
		name = "anon"
	}
	return name
}
```

Create `analyzers/cmpor/testdata/go121/go.mod`:

```
module a

go 1.21
```

Create `analyzers/cmpor/testdata/go122/a.go`:

```go
package a

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

const defaultName = "anon"

type Opts struct {
	Name    string
	Timeout time.Duration
	Client  *http.Client
	Inner   struct{ Port int }
	Dflt    *Opts
}

// Val is used by value: a field of a local Val is not shared.
type Val struct {
	Name  string
	Port  int
	Inner struct{ Port int }
	Dflt  struct{ Name string }
	*Opts
}

type Level int

const levelInfo Level = 1

var defaultStringer fmt.Stringer = time.UTC

func singles(name string, n int, lv Level, ok bool, ratio float64, s fmt.Stringer, c *http.Client, fallback string) (string, int, Level, bool, float64, fmt.Stringer, *http.Client) {
	if name == "" { // want `^name is set to "anon" when zero; use name = cmp\.Or\(name, "anon"\) \(Go 1\.22\)$`
		name = "anon"
	}
	if n == 0 { // want `^n is set to 8 when zero; use n = cmp\.Or\(n, 8\) \(Go 1\.22\)$`
		n = 8
	}
	if lv == 0x0 { // want `^lv is set to levelInfo when zero; use lv = cmp\.Or\(lv, levelInfo\) \(Go 1\.22\)$`
		lv = levelInfo
	}
	if ok == false { // want `^ok is set to true when zero; use ok = cmp\.Or\(ok, true\) \(Go 1\.22\)$`
		ok = true
	}
	if ratio == 0.0 { // want `^ratio is set to 0\.5 when zero; use ratio = cmp\.Or\(ratio, 0\.5\) \(Go 1\.22\)$`
		ratio = 0.5
	}
	if (s) == nil { // want `^s is set to defaultStringer when zero; use s = cmp\.Or\(s, defaultStringer\) \(Go 1\.22\)$`
		s = defaultStringer
	}
	if c == nil { // want `^c is set to http\.DefaultClient when zero; use c = cmp\.Or\(c, http\.DefaultClient\) \(Go 1\.22\)$`
		c = http.DefaultClient
	}
	if name == "" { // want `^name is set to fallback when zero; use name = cmp\.Or\(name, fallback\) \(Go 1\.22\)$`
		name = fallback
	}
	return name, n, lv, ok, ratio, s, c
}

// A constant expression is a fallback; x may be a field of a local value.
func fields(v Val) Val {
	if v.Name == "" { // want `^v\.Name is set to v\.Dflt\.Name when zero; use v\.Name = cmp\.Or\(v\.Name, v\.Dflt\.Name\) \(Go 1\.22\)$`
		v.Name = v.Dflt.Name
	}
	if v.Inner.Port == 0 { // want `^v\.Inner\.Port is set to 80 when zero; use v\.Inner\.Port = cmp\.Or\(v\.Inner\.Port, 80\) \(Go 1\.22\)$`
		v.Inner.Port = 80
	}
	var o Opts
	if o.Timeout == 0 { // want `^o\.Timeout is set to 30 \* time\.Second when zero; use o\.Timeout = cmp\.Or\(o\.Timeout, 30 \* time\.Second\) \(Go 1\.22\)$`
		o.Timeout = 30 * time.Second
	}
	return v
}

func chains(name, host string, port int) (string, string, int) {
	if name == "" { // want `^name is set from 2 fallbacks in turn when zero; use name = cmp\.Or\(name, "a", defaultName\) \(Go 1\.22\)$`
		name = "a"
	}
	if name == "" {
		name = defaultName
	}
	if host == "" { // want `^host is set from 3 fallbacks in turn when zero; use host = cmp\.Or\(host, "h1", "h2", "h3"\) \(Go 1\.22\)$`
		host = "h1"
	}
	if host == "" {
		host = "h2"
	}
	if host == "" {
		host = "h3"
	}
	// A guard on another variable ends the chain.
	if port == 0 { // want `^port is set to 1 when zero; use port = cmp\.Or\(port, 1\) \(Go 1\.22\)$`
		port = 1
	}
	if name == "" { // want `^name is set to "z" when zero; use name = cmp\.Or\(name, "z"\) \(Go 1\.22\)$`
		name = "z"
	}
	// A guard on the same variable that does not qualify ends the chain.
	if host == "" { // want `^host is set to "x" when zero; use host = cmp\.Or\(host, "x"\) \(Go 1\.22\)$`
		host = "x"
	}
	if host == "" {
		host = os.Getenv("HOST")
	}
	return name, host, port
}

func folded() (string, string, string, time.Duration) {
	name := os.Getenv("NAME")
	if name == "" { // want `^name is set to defaultName when zero; use name := cmp\.Or\(os\.Getenv\("NAME"\), defaultName\) \(Go 1\.22\)$`
		name = defaultName
	}
	host := os.Getenv("HOST")
	if host == "" { // want `^host is set from 2 fallbacks in turn when zero; use host := cmp\.Or\(os\.Getenv\("HOST"\), "a", "b"\) \(Go 1\.22\)$`
		host = "a"
	}
	if host == "" {
		host = "b"
	}
	// An initializer longer than 40 characters prints as an ellipsis.
	long := fmt.Sprint("a fairly long initializer", "that runs on")
	if long == "" { // want `^long is set to "x" when zero; use long := cmp\.Or\(…, "x"\) \(Go 1\.22\)$`
		long = "x"
	}
	// A constant initializer is not folded, typed or not.
	d := time.Second
	if d == 0 { // want `^d is set to time\.Minute when zero; use d = cmp\.Or\(d, time\.Minute\) \(Go 1\.22\)$`
		d = time.Minute
	}
	return name, host, long, d
}

// An initializer that takes its type from the declaration would take another
// type in cmp.Or (cmp.Or(0, 2.0) is a float64; cmp.Or(1<<s, 'a') a rune), so
// the message does not fold it.
func notFolded(s uint) (int, int, string) {
	n := 0
	if n == 0 { // want `^n is set to 2 when zero; use n = cmp\.Or\(n, 2\) \(Go 1\.22\)$`
		n = 2
	}
	b := 1 << s
	if b == 0 { // want `^b is set to 'a' when zero; use b = cmp\.Or\(b, 'a'\) \(Go 1\.22\)$`
		b = 'a'
	}
	c := defaultName
	if c == "" { // want `^c is set to "x" when zero; use c = cmp\.Or\(c, "x"\) \(Go 1\.22\)$`
		c = "x"
	}
	// Not adjacent: a statement sits between the declaration and the guard.
	mode := os.Getenv("MODE")
	fmt.Println(mode)
	if mode == "" { // want `^mode is set to "dev" when zero; use mode = cmp\.Or\(mode, "dev"\) \(Go 1\.22\)$`
		mode = "dev"
	}
	// The statement before the guard assigns x, or declares another variable.
	mode = os.Getenv("MODE")
	if mode == "" { // want `^mode is set to "prod" when zero; use mode = cmp\.Or\(mode, "prod"\) \(Go 1\.22\)$`
		mode = "prod"
	}
	other := os.Getenv("OTHER")
	if mode == "" { // want `^mode is set to other when zero; use mode = cmp\.Or\(mode, other\) \(Go 1\.22\)$`
		mode = other
	}
	return n, b, c + mode
}

func nested(n int, name, dflt string) (string, func() string) {
	switch {
	case n > 0:
		if name == "" { // want `^name is set to "c" when zero; use name = cmp\.Or\(name, "c"\) \(Go 1\.22\)$`
			name = "c"
		}
	}
	select {
	default:
		if name == "" { // want `^name is set to "d" when zero; use name = cmp\.Or\(name, "d"\) \(Go 1\.22\)$`
			name = "d"
		}
	}
	return name, func() string {
		local := os.Getenv("LOCAL")
		if local == "" { // want `^local is set to dflt when zero; use local = cmp\.Or\(local, dflt\) \(Go 1\.22\)$`
			local = dflt
		}
		return local
	}
}

// A float fallback that is a constant cannot be a negative zero.
func floats(f float64) float64 {
	if f == 0 { // want `^f is set to 1\.5 when zero; use f = cmp\.Or\(f, 1\.5\) \(Go 1\.22\)$`
		f = 1.5
	}
	return f
}

func next() int { return 0 }

// The spec leaves a variable read unordered against a call: cmp.Or(next(), d)
// may read d before next() runs, and next may write d. An initializer with a
// call or receive folds only when every fallback is a constant.
func callOrder(v Val, n int, d int, ch chan int) (int, int, string, int64, int) {
	x := next()
	if x == 0 { // want `^x is set to d when zero; use x = cmp\.Or\(x, d\) \(Go 1\.22\)$`
		x = d
	}
	y := next()
	if y == 0 { // want `^y is set from 2 fallbacks in turn when zero; use y = cmp\.Or\(y, 3, d\) \(Go 1\.22\)$`
		y = 3
	}
	if y == 0 {
		y = d
	}
	name := v.Name
	if name == "" { // want `^name is set to defaultName when zero; use name := cmp\.Or\(v\.Name, defaultName\) \(Go 1\.22\)$`
		name = defaultName
	}
	wide := int64(n)
	if wide == 0 { // want `^wide is set to w when zero; use wide := cmp\.Or\(int64\(n\), w\) \(Go 1\.22\)$`
		wide = w
	}
	r := <-ch
	if r == 0 { // want `^r is set to d when zero; use r = cmp\.Or\(r, d\) \(Go 1\.22\)$`
		r = d
	}
	return x, y, name, wide, r
}

var w int64 = 9
```

Create `analyzers/cmpor/testdata/go122/a_test.go`:

```go
package a

import "testing"

func TestDefault(t *testing.T) {
	name := t.Name()
	if name == "" { // want `^name is set to "t" when zero; use name := cmp\.Or\(t\.Name\(\), "t"\) \(Go 1\.22\)$`
		name = "t"
	}
	t.Log(name)
}
```

Create `analyzers/cmpor/testdata/go122/gen.go`:

```go
// Code generated by hand; DO NOT EDIT.

package a

func genned(name string) string {
	if name == "" {
		name = "anon"
	}
	return name
}
```

Create `analyzers/cmpor/testdata/go122/go.mod`:

```
module a

go 1.22
```

Create `analyzers/cmpor/testdata/go122/gocmp/cmp.go`:

```go
// Package cmp is not the standard library's cmp; only its name is the same.
package cmp

func Diff(a, b any) string { return "" }
```

Create `analyzers/cmpor/testdata/go122/ignored.go`:

```go
package a

import (
	"cmp"
	"io"
	"os"
	"strings"
	"time"
)

type Mode int

const ModeUnset Mode = 0

var pkgName string

// Only x == <zero>, with the zero written as a literal, is a guard.
func guards(name string, n int, ok bool, m Mode, d time.Duration, other string) {
	if n <= 0 {
		n = 8
	}
	if len(name) == 0 {
		name = defaultName
	}
	if !ok {
		ok = true
	}
	if name != "" {
		name = defaultName
	}
	if 0 == n {
		n = 8
	}
	if name == other {
		name = "b"
	}
	if n == 1 {
		n = 8
	}
	if name == "x" {
		name = "y"
	}
	if m == ModeUnset {
		m = 1
	}
	if d == time.Duration(0) {
		d = time.Second
	}
	if n == -0 {
		n = 8
	}
	_, _, _, _, _ = name, n, ok, m, d
}

// The if must be exactly one assignment of x, with no init and no else.
func shapes(name string, n int, get func() string) {
	if name == "" {
		name = "a"
	} else {
		name += "!"
	}
	if x := get(); name == "" {
		name = x
	}
	if name == "" {
		name = "a"
		n++
	}
	if name == "" {
		name += "a"
	}
	if name == "" {
		name, n = "a", 1
	}
	if name == "" {
		other := "a"
		_ = other
	}
	var other string
	if name == "" {
		other = "a"
	}
	_, _, _ = name, n, other
}

// A fallback with a call, an index, a conversion, a dereference, an
// allocation, x itself, or a field reached through a pointer.
func fallbacks(name string, o *Opts, v Val, get func() string, m map[string]string, p *string, n int) {
	if name == "" {
		name = get()
	}
	if name == "" {
		name = m["k"]
	}
	if name == "" {
		name = string(rune(n))
	}
	if name == "" {
		name = *p
	}
	if v.Name == "" {
		v.Name = o.Dflt.Name
	}
	if v.Port == 0 {
		v.Port = v.Opts.Inner.Port
	}
	if name == "" {
		name = name
	}
	if name == "" {
		name = strings.ToLower("X")
	}
	if p == nil {
		p = new(string)
	}
	_, _, _ = name, v, p
}

// x and the fallback must have identical types.
func mismatched(w io.Writer, a any, b any) {
	if w == nil {
		w = os.Stdout
	}
	if a == nil {
		a = 7
	}
	_, _ = w, a
}

// An interface compared with 0, false or "" is not compared with its zero
// value, nil: cmp.Or would keep an a that holds 0.
func ifaceZero(a, b any) any {
	if a == 0 {
		a = b
	}
	if a == false {
		a = b
	}
	if a == "" {
		a = b
	}
	return a
}

// x must be comparable, not error, and not a type parameter.
func kinds(ps []string, other []string, fn func(), m map[string]int, firstErr, err2 error) {
	if ps == nil {
		ps = other
	}
	if fn == nil {
		fn = func() {}
	}
	if m == nil {
		m = map[string]int{}
	}
	if firstErr == nil {
		firstErr = err2
	}
	_, _, _, _ = ps, fn, m, firstErr
}

func generic[T ~int](v, d T) T {
	if v == 0 {
		v = d
	}
	return v
}

// x must be a local reached without a pointer: a package-level variable, a
// qualified one, a field through a pointer (explicit or embedded), an index
// or a call is skipped.
func shared(o *Opts, v Val, ps []string, m map[string]string, get func() *Opts) {
	if pkgName == "" {
		pkgName = "p"
	}
	if os.Args == nil {
		os.Args = []string{}
	}
	if o.Timeout == 0 {
		o.Timeout = time.Second
	}
	if o.Inner.Port == 0 {
		o.Inner.Port = 80
	}
	if v.Timeout == 0 {
		v.Timeout = time.Second
	}
	if ps[0] == "" {
		ps[0] = "x"
	}
	if m["a"] == "" {
		m["a"] = "x"
	}
	if get().Name == "" {
		get().Name = "x"
	}
}

// cmp.Or writes x even when it is set. A local captured by a function literal
// or whose address is taken can be read elsewhere at the same time, so the
// extra write could race.
func escaping(name string, n int, v Val, port int) {
	done := make(chan bool)
	go func() {
		_ = name
		done <- true
	}()
	if name == "" {
		name = "a"
	}
	<-done
	p := &n
	if n == 0 {
		n = 1
	}
	pp := &v.Inner
	if v.Inner.Port == 0 {
		v.Inner.Port = 1
	}
	func() {
		if port == 0 {
			port = 1
		}
	}()
	_, _ = p, pp
}

// A pointer-receiver method call takes the address of its operand.
type counter struct{ n int }

func (c *counter) bump() { c.n++ }

func implicitAddr() counter {
	var c counter
	c.bump()
	if c.n == 0 {
		c.n = 1
	}
	return c
}

// A float x whose last fallback is a variable is skipped: when every value is
// zero, the if leaves x as that fallback, which may be -0.0, while cmp.Or
// returns +0.0.
func floatVar(f, g float64) float64 {
	if f == 0 {
		f = g
	}
	return f
}

// cmp.Compare chains have a call in every fallback.
func compare(a, b, c, d int) int {
	r := cmp.Compare(a, b)
	if r == 0 {
		r = cmp.Compare(c, d)
	}
	return r
}
```

Create `analyzers/cmpor/testdata/go122/othercmp.go`:

```go
package a

import "a/gocmp"

// An import of another package named cmp takes the name.
func otherCmp(name string) string {
	if name == "" {
		name = cmp.Diff(1, 2)
	}
	if name == "" {
		name = "x"
	}
	return name
}
```

Create `analyzers/cmpor/testdata/go122/shadow.go`:

```go
package a

// A local cmp takes the name the suggestion would write.
func localCmp(name string) string {
	cmp := 1
	_ = cmp
	if name == "" {
		name = "x"
	}
	return name
}
```

Create `internal/exprident/testdata/a/callfree.go`:

```go
package a

func callfree(e any) {}

func callfreeNext() int { return 0 }

type cfT struct{ n int }

func (cfT) get() int { return 0 }

func callfrees(x int, s []int, t cfT, p *int, ch chan int, f func() int) {
	callfree(x + 1)                   // want `^call free$`
	callfree(t.n * *p)                // want `^call free$`
	callfree(int64(x))                // want `^call free$`
	callfree(len(s) + cap(s))         // want `^call free$`
	callfree(s[x:])                   // want `^call free$`
	callfree(callfreeNext())          // want `^not call free$`
	callfree(t.get())                 // want `^not call free$`
	callfree(f())                     // want `^not call free$`
	callfree(min(x, 1))               // want `^not call free$`
	callfree(<-ch)                    // want `^not call free$`
	callfree(x + int(float64(<-ch)))  // want `^not call free$`
	callfree(func() int { return x }) // want `^not call free$`
}
```

Create `internal/exprident/testdata/a/owntype.go`:

```go
package a

import (
	"slices"
	"time"
)

const typedConst time.Duration = 5

func owntype(e any) {}

type ownT struct{ f int }

func ownG[T any](T) {}

func ownG2[A, B any](A, B) {}

func owntypes(n uint, x int, s []int, p *int, t ownT, i any, ch chan int, m map[string]int) {
	owntype(x)             // want `^own type$`
	owntype((x))           // want `^own type$`
	owntype(t.f)           // want `^own type$`
	owntype(s[0])          // want `^own type$`
	owntype(m["k"])        // want `^own type$`
	owntype(*p)            // want `^own type$`
	owntype(i.(int))       // want `^own type$`
	owntype(s[1:])         // want `^own type$`
	owntype(time.Now())    // want `^own type$`
	owntype(int64(x))      // want `^own type$`
	owntype(time.UTC)      // want `^own type$`
	owntype(5)             // want `^not own type$`
	owntype(typedConst)    // want `^not own type$`
	owntype(1 << n)        // want `^not own type$`
	owntype(x < 2)         // want `^not own type$`
	owntype(x + 1)         // want `^not own type$`
	owntype(-x)            // want `^not own type$`
	owntype(<-ch)          // want `^not own type$`
	owntype(&x)            // want `^not own type$`
	owntype(ownT{})        // want `^not own type$`
	owntype(func() {})     // want `^not own type$`
	owntype(complex(1, 2)) // want `^not own type$`
	owntype(len("abc"))    // want `^not own type$`
	owntype(nil)           // want `^not own type$`
}

// A generic function takes its type arguments from where it is written unless
// they are all explicit. A partial instantiation counts even when constraint
// inference completes it (slices.Sort[[]int]). owntypeOf's explicit type
// argument gives the generic operand a type to infer from.
func owntypesGeneric() {
	owntype(ownG[int])                       // want `^own type$`
	owntype(ownG2[int, string])              // want `^own type$`
	owntype(slices.Sort[[]int, int])         // want `^own type$`
	owntype(slices.Sort[[]int])              // want `^not own type$`
	owntypeOf[func(int)](ownG)               // want `^not own type$`
	owntypeOf[func([]int)](slices.Sort)      // want `^not own type$`
	owntypeOf[func(int, string)](ownG2[int]) // want `^not own type$`
}

func owntypeOf[F any](e F) {}
```

Create `internal/objident/testdata/pkgat/decl/decl.go`:

```go
package decl

// A package-level declaration takes the name in every file of the package.
func cmp() {}

func f() {
	return // want `^cmp not usable$`
}
```

Create `internal/objident/testdata/pkgat/go.mod`:

```
module pkgat

go 1.26
```

Create `internal/objident/testdata/pkgat/gocmp/cmp.go`:

```go
// Package cmp is not the standard library's cmp; only its name is the same.
package cmp

var V = 1
```

Create `internal/objident/testdata/pkgat/other.go`:

```go
package pkgat

import "pkgat/gocmp"

// An import named cmp from another path takes the name.
func other() int {
	return cmp.V // want `^cmp not usable$`
}
```

Create `internal/objident/testdata/pkgat/renamed.go`:

```go
package pkgat

import c "cmp"

// The standard cmp under another name leaves cmp itself unbound.
func renamed() int {
	return c.Compare(1, 2) // want `^cmp usable$`
}
```

Create `internal/objident/testdata/pkgat/std.go`:

```go
package pkgat

import "cmp"

func std() int {
	return cmp.Compare(1, 2) // want `^cmp usable$`
}
```

Create `internal/objident/testdata/pkgat/unbound.go`:

```go
package pkgat

// No cmp is in scope: a suggestion can add the import.
func unbound() int {
	return 0 // want `^cmp usable$`
}

func local() int {
	cmp := 1
	return cmp // want `^cmp not usable$`
}

// A name declared after pos does not shadow the package at pos.
func declaredLater() int {
	if true {
		return 0 // want `^cmp usable$`
	}
	cmp := 2
	return cmp // want `^cmp not usable$`
}

func param(cmp int) int {
	return cmp // want `^cmp not usable$`
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy go test -count=1 ./internal/exprident ./internal/objident ./analyzers/newval ./analyzers/cmpor
```
Expected: `undefined: OwnType` and `undefined: CallFree` (`internal/exprident`), `undefined: PackageAt` (`internal/objident`), `no non-test Go files` (for `analyzers/cmpor`), and three `[build failed]` lines; `ok  	github.com/jacaudi/tricorder/analyzers/newval`.

- [ ] **Step 3: Implement.**

In `analyzers/newval/newval.go`, make these 6 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 6. Replace

```go

	"github.com/jacaudi/tricorder/internal/gover"
```

with

```go

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/gover"
```

Replacement 2 of 6. Replace

```go
// a type of its own (ownType) qualifies: a constant (var x int64 = 5), a
// comparison, a shift or a generic function (var f func(int) = g) would give
// new a different type, or none.
```

with

```go
// a type of its own (exprident.OwnType) qualifies: a constant (var x int64 =
// 5), a comparison, a shift or a generic function (var f func(int) = g) would
// give new a different type, or none.
```

Replacement 3 of 6. Replace

```go
	return types.Identical(obj.Type(), info.TypeOf(value)) && ownType(info, value)
}

// ownType reports whether e has a type of its own, which it keeps wherever it
// is written: e is not a constant, nil or a generic function left to type
// inference, and through parentheses it is a call, an identifier, a selector,
// an index or instantiation, a dereference, a type assertion or a slice
// expression. The others can take their type from where they are written:
// var x int64 = 1 << n makes the shift an int64, where new(1 << n) does not,
// and new(g) of a generic g does not compile.
func ownType(info *types.Info, e ast.Expr) bool {
	e = ast.Unparen(e)
	if info.Types[e].Value != nil || objident.Predeclared(info, e, "nil") || inferred(info, e) {
		return false
	}
	switch e.(type) {
	case *ast.CallExpr, *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr, *ast.IndexListExpr, *ast.StarExpr, *ast.TypeAssertExpr, *ast.SliceExpr:
		return true
	}
	return false
}

// inferred reports whether e names a generic function and leaves some of its
// type arguments to inference: g or pkg.G, or g[int] when g has more type
// parameters, which only the context may supply (new(g[int]) cannot infer the
// rest; probed). A partial instantiation that constraint inference completes
// (slices.Sort[[]int]) counts too: a miss, never a false positive.
func inferred(info *types.Info, e ast.Expr) bool {
	explicit := 0
	switch x := e.(type) {
	case *ast.IndexExpr:
		e, explicit = x.X, 1
	case *ast.IndexListExpr:
		e, explicit = x.X, len(x.Indices)
	}
	if sel, ok := ast.Unparen(e).(*ast.SelectorExpr); ok {
		e = sel.Sel
	}
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return false
	}
	inst, ok := info.Instances[id]
	return ok && inst.TypeArgs.Len() > explicit
```

with

```go
	return types.Identical(obj.Type(), info.TypeOf(value)) && exprident.OwnType(info, value)
```

Replacement 4 of 6. Replace

```go
	pure := callFree(info, c.value)
```

with

```go
	pure := exprident.CallFree(info, c.value)
```

Replacement 5 of 6. Replace

```go
			ok = callFree(info, n) // (c)
```

with

```go
			ok = exprident.CallFree(info, n) // (c)
```

Replacement 6 of 6. Replace

```go
}

// callFree reports whether n runs no call, receive or function literal, other
// than conversions and the builtins len and cap: it only reads variables.
func callFree(info *types.Info, n ast.Node) bool {
	ok := true
	ast.Inspect(n, func(m ast.Node) bool {
		switch m := m.(type) {
		case *ast.FuncLit:
			ok = false
		case *ast.UnaryExpr:
			if m.Op == token.ARROW {
				ok = false
			}
		case *ast.CallExpr:
			if !info.Types[m.Fun].IsType() && !objident.Builtin(info, m, "len") && !objident.Builtin(info, m, "cap") {
				ok = false
			}
		}
		return ok
	})
	return ok
}

```

with

```go
}

```

In `internal/exprident/doc.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```go
// written as a given integer literal, which operand's address it takes, and
// whether it is a part of a variable reached without a pointer; and how to
// print an operand a message indexes.
```

with

```go
// written as a given integer literal, which operand's address it takes,
// whether it is a part of a variable reached without a pointer, whether it
// runs no call, and whether it has a type of its own; and how to print an
// operand a message indexes.
```

In `internal/exprident/exprident.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```go
	}
}
```

with

```go
	}
}

// CallFree reports whether n runs no call, receive or function literal, other
// than conversions and the builtins len and cap: it only reads variables.
func CallFree(info *types.Info, n ast.Node) bool {
	ok := true
	ast.Inspect(n, func(m ast.Node) bool {
		switch m := m.(type) {
		case *ast.FuncLit:
			ok = false
		case *ast.UnaryExpr:
			if m.Op == token.ARROW {
				ok = false
			}
		case *ast.CallExpr:
			if !info.Types[m.Fun].IsType() && !objident.Builtin(info, m, "len") && !objident.Builtin(info, m, "cap") {
				ok = false
			}
		}
		return ok
	})
	return ok
}

// OwnType reports whether e has a type of its own, which it keeps wherever it
// is written: e is not a constant, nil or a generic function left to type
// inference, and through parentheses it is a call, an identifier, a selector,
// an index or instantiation, a dereference, a type assertion or a slice
// expression. The others can take their type from where they are written:
// var x int64 = 1 << n makes the shift an int64, where new(1 << n) does not,
// and new(g) of a generic g does not compile.
func OwnType(info *types.Info, e ast.Expr) bool {
	e = ast.Unparen(e)
	if info.Types[e].Value != nil || objident.Predeclared(info, e, "nil") || inferred(info, e) {
		return false
	}
	switch e.(type) {
	case *ast.CallExpr, *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr, *ast.IndexListExpr, *ast.StarExpr, *ast.TypeAssertExpr, *ast.SliceExpr:
		return true
	}
	return false
}

// inferred reports whether e names a generic function and leaves some of its
// type arguments to inference: g or pkg.G, or g[int] when g has more type
// parameters, which only the context may supply (new(g[int]) cannot infer the
// rest; probed). A partial instantiation that constraint inference completes
// (slices.Sort[[]int]) counts too: a miss, never a false positive.
func inferred(info *types.Info, e ast.Expr) bool {
	explicit := 0
	switch x := e.(type) {
	case *ast.IndexExpr:
		e, explicit = x.X, 1
	case *ast.IndexListExpr:
		e, explicit = x.X, len(x.Indices)
	}
	if sel, ok := ast.Unparen(e).(*ast.SelectorExpr); ok {
		e = sel.Sel
	}
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return false
	}
	inst, ok := info.Instances[id]
	return ok && inst.TypeArgs.Len() > explicit
}
```

In `internal/objident/doc.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```go
// functions.
```

with

```go
// functions, and what a name a suggestion writes would denote where it is
// written.
```

In `internal/objident/objident.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```go
	return obj != nil && obj == types.Universe.Lookup(name)
}
```

with

```go
	return obj != nil && obj == types.Universe.Lookup(name)
}

// PackageAt reports whether a suggestion that writes path.F at pos in pkg
// (cmp.Or, slices.Sorted) means the standard library package path, whose name
// is its path: the name is either unbound there, so the file can import the
// package, or it already names that import. A local variable, a package-level
// declaration or an import of another package with that name takes it.
func PackageAt(pkg *types.Package, pos token.Pos, path string) bool {
	sc := pkg.Scope().Innermost(pos)
	if sc == nil {
		return false
	}
	_, obj := sc.LookupParent(path, pos)
	if obj == nil {
		return true
	}
	name, ok := obj.(*types.PkgName)
	return ok && name.Imported().Path() == path
}
```

Create `analyzers/cmpor/cmpor.go`:

```go
package cmpor

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
	"github.com/jacaudi/tricorder/internal/typeident"
)

const gate = "go1.22"

// maxFold is the longest initializer, in characters, a folded message quotes;
// a longer one prints as an ellipsis.
const maxFold = 40

// Analyzer reports if x == <zero> { x = d }, singly or in a chain on the same
// x, which x = cmp.Or(x, d, ...) replaces.
var Analyzer = &analysis.Analyzer{
	Name: "cmpor",
	Doc:  "reports a zero-value default written as an if statement; use cmp.Or (Go 1.22)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-cmpor",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		if !gover.FileAtLeast(pass, f, gate) {
			continue
		}
		escaped := escapes(pass.TypesInfo, f)
		stmtident.Lists(f, func(list []ast.Stmt) {
			checkList(pass, list, escaped)
		})
	}
	return nil, nil
}

// guard is one if x == <zero> { x = d }.
type guard struct {
	x, d ast.Expr
}

// checkList reports each run of guards on the same x in list once, at its
// first if.
func checkList(pass *analysis.Pass, list []ast.Stmt, escaped map[types.Object]bool) {
	for i := 0; i < len(list); {
		g, ok := match(pass, list[i], escaped)
		if !ok {
			i++
			continue
		}
		ds := []ast.Expr{g.d}
		j := i + 1
		for ; j < len(list); j++ {
			next, ok := match(pass, list[j], escaped)
			if !ok || !exprident.Same(pass.TypesInfo, g.x, next.x) {
				break
			}
			ds = append(ds, next.d)
		}
		report(pass, list, i, g.x, ds)
		i = j
	}
}

// match recognizes stmt as if x == <zero> { x = d } (design §6.1 conditions 1
// to 6) where x = cmp.Or(x, d) is equivalent and compiles at stmt.
func match(pass *analysis.Pass, stmt ast.Stmt, escaped map[types.Object]bool) (guard, bool) {
	info := pass.TypesInfo
	ifs, ok := stmt.(*ast.IfStmt)
	if !ok || ifs.Init != nil || ifs.Else != nil || len(ifs.Body.List) != 1 {
		return guard{}, false
	}
	cond, ok := ast.Unparen(ifs.Cond).(*ast.BinaryExpr)
	if !ok || cond.Op != token.EQL || !isZero(info, cond.Y, info.TypeOf(cond.X)) {
		return guard{}, false
	}
	as, ok := ifs.Body.List[0].(*ast.AssignStmt)
	if !ok || as.Tok != token.ASSIGN || len(as.Lhs) != 1 || !exprident.Same(info, cond.X, as.Lhs[0]) {
		return guard{}, false
	}
	x, d := ast.Unparen(cond.X), as.Rhs[0]
	if !local(info, x, escaped) || !fallback(info, x, d) || !objident.PackageAt(pass.Pkg, ifs.Pos(), "cmp") {
		return guard{}, false
	}
	return guard{x: x, d: d}, true
}

// isZero reports whether e is the zero value of t written as a literal: nil,
// or false or a basic literal whose value is zero ("", 0, 0.0, 0x0), of type
// t. A named constant is never a zero, since it can be re-pointed later
// (D144), and an interface compared with 0 or false is not compared with its
// zero value, nil.
func isZero(info *types.Info, e ast.Expr, t types.Type) bool {
	e = ast.Unparen(e)
	if objident.Predeclared(info, e, "nil") {
		return true
	}
	if !types.Identical(info.TypeOf(e), t) {
		return false
	}
	if objident.Predeclared(info, e, "false") {
		return true
	}
	v := info.Types[e].Value
	if _, ok := e.(*ast.BasicLit); !ok || v == nil {
		return false
	}
	if v.Kind() == constant.String {
		return constant.StringVal(v) == ""
	}
	return constant.Sign(v) == 0
}

// local reports whether x is a comparable, non-error variable of the
// enclosing function, or a field of one reached without a pointer, that no
// other code can be reading while cmp.Or writes it (D138): its root is a
// local variable or parameter, not captured by a function literal and with
// its address never taken. A type parameter is skipped.
func local(info *types.Info, x ast.Expr, escaped map[types.Object]bool) bool {
	t := info.TypeOf(x)
	if _, param := types.Unalias(t).(*types.TypeParam); param || !types.Comparable(t) || typeident.IsError(t) {
		return false
	}
	if !exprident.Direct(info, x) {
		return false
	}
	root := x
	for {
		sel, ok := ast.Unparen(root).(*ast.SelectorExpr)
		if !ok {
			break
		}
		root = sel.X
	}
	v, ok := info.Uses[ast.Unparen(root).(*ast.Ident)].(*types.Var)
	return ok && v.Parent() != v.Pkg().Scope() && !escaped[v]
}

// fallback reports whether cmp.Or can evaluate d even when x is set: d is a
// constant, or a reference other than x that dereferences no pointer, so it
// has no effect and cannot panic; and d has x's type. A float or complex x
// needs a constant d: when x and a variable d are both zero, the if leaves x
// as d, which may be -0.0, where cmp.Or returns +0.0 (probed).
func fallback(info *types.Info, x, d ast.Expr) bool {
	t := info.TypeOf(x)
	if !types.Identical(info.TypeOf(d), t) {
		return false
	}
	if info.Types[d].Value != nil {
		return true
	}
	if b, ok := t.Underlying().(*types.Basic); ok && b.Info()&(types.IsFloat|types.IsComplex) != 0 {
		return false
	}
	return exprident.Direct(info, d) && !exprident.Same(info, x, d)
}

// escapes returns the variables of f that code other than their own function
// body can reach: those a function literal captures, and those whose address,
// or the address of a part of which, is taken, explicitly or implicitly
// (exprident.AddressOf).
func escapes(info *types.Info, f *ast.File) map[types.Object]bool {
	escaped := map[types.Object]bool{}
	mark := func(e ast.Expr) bool {
		if id, ok := e.(*ast.Ident); ok {
			escaped[info.Uses[id]] = true
		}
		return false
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if x := exprident.AddressOf(info, n); x != nil {
			exprident.PartOf(info, x, mark)
		}
		lit, ok := n.(*ast.FuncLit)
		if !ok {
			return true
		}
		ast.Inspect(lit.Body, func(m ast.Node) bool {
			if id, ok := m.(*ast.Ident); ok {
				if v, ok := info.Uses[id].(*types.Var); ok && (v.Pos() < lit.Pos() || v.Pos() >= lit.End()) {
					escaped[v] = true
				}
			}
			return true
		})
		return true
	})
	return escaped
}

// report reports the guards list[i:] on x, with fallbacks ds in order. When
// the statement before the first guard is x := a, the message folds it.
func report(pass *analysis.Pass, list []ast.Stmt, i int, x ast.Expr, ds []ast.Expr) {
	xs := types.ExprString(x)
	args := make([]string, len(ds))
	for k, d := range ds {
		args[k] = types.ExprString(d)
	}
	what := fmt.Sprintf("%s is set to %s when zero", xs, args[0])
	if len(ds) > 1 {
		what = fmt.Sprintf("%s is set from %d fallbacks in turn when zero", xs, len(ds))
	}
	use := fmt.Sprintf("%s = cmp.Or(%s, %s)", xs, xs, strings.Join(args, ", "))
	if a := declared(pass.TypesInfo, list, i, x, ds); a != nil {
		src := types.ExprString(a)
		if utf8.RuneCountInString(src) > maxFold {
			src = "…"
		}
		use = fmt.Sprintf("%s := cmp.Or(%s, %s)", xs, src, strings.Join(args, ", "))
	}
	pass.Reportf(list[i].Pos(), "%s; use %s (Go 1.22)", what, use)
}

// declared returns a when the statement before list[i] is x := a, declaring
// x (info.Defs has x only for a declaration, never for x = a), so cmp.Or(a,
// ds...) can replace both. a must have a type of its own (exprident.OwnType):
// an untyped initializer would take another type in cmp.Or, which infers its
// type from its arguments (cmp.Or(0, 2.0) is a float64). And a must run no
// call or receive (exprident.CallFree) unless every fallback is a constant:
// the spec leaves a variable read unordered against a call, so cmp.Or(f(), d)
// may read d before f writes it.
func declared(info *types.Info, list []ast.Stmt, i int, x ast.Expr, ds []ast.Expr) ast.Expr {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok || i == 0 {
		return nil
	}
	as, ok := list[i-1].(*ast.AssignStmt)
	if !ok || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
		return nil
	}
	def, ok := as.Lhs[0].(*ast.Ident)
	a := as.Rhs[0]
	if !ok || info.Defs[def] != info.Uses[id] || !exprident.OwnType(info, a) {
		return nil
	}
	if !exprident.CallFree(info, a) && slices.ContainsFunc(ds, func(d ast.Expr) bool { return info.Types[d].Value == nil }) {
		return nil
	}
	return a
}
```

Create `analyzers/cmpor/doc.go`:

```go
// Package cmpor reports an if statement that gives a local variable a default
// when it is the zero value, which Go 1.22 cmp.Or replaces
// (modern-go-guidelines; Phase 4 design §6.1).
package cmpor
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy go test -count=1 ./internal/exprident ./internal/objident ./analyzers/newval ./analyzers/cmpor
```
Expected: `ok  	github.com/jacaudi/tricorder/internal/exprident`, `ok  	github.com/jacaudi/tricorder/internal/objident`, `ok  	github.com/jacaudi/tricorder/analyzers/newval`, `ok  	github.com/jacaudi/tricorder/analyzers/cmpor` (one line per package).

- [ ] **Step 5: Register it, and add its `current/` fixture, golden line and RULES.md rows.**

Create `e2e/testdata/current/cmpor.go`:

```go
package fixture

// Port returns port, or 8080 when it is zero; cmpor wants cmp.Or.
func Port(port int) int {
	if port == 0 {
		port = 8080
	}
	return port
}
```

Line 5 is the `if`; it fires `cmpor` only.

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-clearloop"></a>TR-clearloop | Loop that deletes every key of a map or zeroes every element of a slice → `clear` (no auto-fix) | modern-go-guidelines Go 1.21; D132, D144, D146; Phase 4 design §5.1 | tricorder `clearloop` | ENFORCED | P4 |
```

with

```markdown
| <a id="tr-clearloop"></a>TR-clearloop | Loop that deletes every key of a map or zeroes every element of a slice → `clear` (no auto-fix) | modern-go-guidelines Go 1.21; D132, D144, D146; Phase 4 design §5.1 | tricorder `clearloop` | ENFORCED | P4 |
| <a id="tr-cmpor"></a>TR-cmpor | `if x == <zero> { x = d }` default on a local, singly or in a chain → `cmp.Or` (no auto-fix) | modern-go-guidelines Go 1.22; D132, D138; Phase 4 design §6.1 | tricorder `cmpor` | ENFORCED | P4 |
```

Replacement 2 of 2. Replace

```markdown
| GS-77 | `cmp.Or` | modern-go-guidelines Go 1.22 | — | GAP | P4 |
```

with

```markdown
| GS-77 | `cmp.Or` | modern-go-guidelines Go 1.22 | tricorder `cmpor` — missing: package-level and pointer-reached variables (declined, D138: `cmp.Or` writes unconditionally) | PARTIAL | — |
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
optionstyle: optionstyle.go:9
persistflag: persistflag.go:7
reverseloop: reverseloop.go:5
secretfield: secretfield.go:6
sliceindex: sliceindex.go:5
sprintfbytes: gated.go:11
sprintfbytes: gated.go:15
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
testifymix: testifymix_test.go:12
testpanic: testpanic_test.go:7
testrelpath: testrelpath_test.go:9
tlsfloor: net.go:10
versionvars: cmd/tool/main.go:3
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/clearloop"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/clearloop"
	"github.com/jacaudi/tricorder/analyzers/cmpor"
```

Replacement 2 of 2. Replace

```go
		clearloop.Analyzer,
```

with

```go
		clearloop.Analyzer,
		cmpor.Analyzer,
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```
Expected: `ok  	github.com/jacaudi/tricorder/e2e`, then no diff output, then `223 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. A diff line here is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy mkdir -p /tmp/go-tricorder-phase4b
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase4b/lint-cache.XXXXXX) bin/custom-gcl run"
```
Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy bash /tmp/go-tricorder-phase4b/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b /tmp/go-tricorder-phase4b/churn-out cmpor
```
Expected: `stormglass … cmpor=4`, `fleet-cli … cmpor=2`, `diyddns … cmpor=5` (design §4.2 says 4/2/4; plan ruling R2 explains diyddns `store/sessions.go:62`).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy git add RULES.md analyzers/cmpor analyzers/cmpor/cmpor.go analyzers/cmpor/cmpor_test.go analyzers/cmpor/doc.go analyzers/newval/newval.go e2e/testdata/current/cmpor.go e2e/testdata/current/expected.txt internal/exprident internal/exprident/doc.go internal/exprident/exprident.go internal/exprident/exprident_test.go internal/objident internal/objident/doc.go internal/objident/objident.go internal/objident/objident_test.go tricorder.go
rtk proxy git commit -m "feat(cmpor): report zero-value defaults that cmp.Or replaces" -m "Phase 4 design §6.1, D132, D134, D138: if x == <zero> { x = d }, with no init and no else and a body of exactly that one assignment, is reported at the if with x = cmp.Or(x, d), and a run of such ifs on the same x in one statement list is reported once, at the first, with every fallback in order. The zero is written as a literal of x's own type (\"\", 0, 0.0, 0x0, false) or is nil; a named constant, a conversion, and an interface compared with 0, false or \"\" (whose zero is nil, so cmp.Or would keep an interface holding 0) are not zeros. x is comparable, not error and not a type parameter, and is a local variable or parameter, or a field chain rooted in one that dereferences no pointer (exprident.Direct); a package-level or qualified variable is skipped, as is a local that a function literal captures or whose address, or a part's, is taken explicitly or implicitly (a pointer-receiver call), because cmp.Or writes x even when it is set and another goroutine may be reading it (probed with -race). d is a constant expression or a Direct reference other than x, of a type identical to x's; a float or complex x needs a constant d, because when x and a variable d are both zero the if leaves x as d, which may be -0.0, where cmp.Or returns +0.0 (probed). When the statement before the first if is x := a declaring x and a has a type of its own, the message folds it: x := cmp.Or(a, d), with a over 40 characters printed as an ellipsis; a constant, comparison or shift initializer is not folded, since cmp.Or infers its type from its arguments (cmp.Or(0, 2.0) is a float64, cmp.Or(1<<s, 'a') a rune; probed). An initializer that runs a call or receive is folded only when every fallback is a constant: the spec leaves a variable read unordered against a call, so cmp.Or(f(), d) may read d before f writes it. Nothing is reported where cmp written at the if would not mean the standard library's cmp: a local cmp, or an import of another package named cmp." -m "Three helpers land with this first consumer. exprident.OwnType is newval's ownType moved unchanged (a non-constant, non-nil call, identifier, selector, index or instantiation, dereference, type assertion or slice expression that is not a generic function left to type inference), which newval now calls (DRY tier A: one rule, \"this expression's type does not come from its context\", in two places). exprident.CallFree is newval's callFree moved unchanged (no call, receive or function literal, other than conversions, len and cap): the spec's evaluation-order rule that newval's condition 6 and cmpor's fold both apply. objident.PackageAt reports whether a suggestion that writes a standard package name at a position means that package. All three have analysistest probes." -m "The current/ fixture adds cmpor.go:5. RULES.md gains TR-cmpor, and GS-77 becomes PARTIAL with Phase —. The upstream golden stays at 223. Churn: stormglass 4, fleet-cli 2, diyddns 5; the design expected 4/2/4, and the fifth, store/sessions.go:62, guards a field of a value parameter, which §6.1 condition 3 reports." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(cmpor): report zero-value defaults that cmp.Or replaces`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 5: `testident.CanStop` and `oncefunc` (design §6.2, D139; GS-74)

**Files:**
- Create: `analyzers/oncefunc/doc.go`, `analyzers/oncefunc/oncefunc.go`, `analyzers/oncefunc/oncefunc_test.go`, `analyzers/oncefunc/testdata/go120/a.go`, `analyzers/oncefunc/testdata/go120/go.mod`, `analyzers/oncefunc/testdata/go121/a.go`, `analyzers/oncefunc/testdata/go121/a_test.go`, `analyzers/oncefunc/testdata/go121/cmd/main.go`, `analyzers/oncefunc/testdata/go121/gen.go`, `analyzers/oncefunc/testdata/go121/go.mod`, `analyzers/oncefunc/testdata/go121/ignored.go`, `analyzers/oncefunc/testdata/go121/local.go`, `analyzers/oncefunc/testdata/go121/shadow.go`, `analyzers/oncefunc/testdata/go121/stop.go`, `e2e/testdata/current/oncefunc.go`, `internal/testident/testdata/stop/go.mod`, `internal/testident/testdata/stop/stop.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `internal/testident/doc.go`, `internal/testident/testident.go`, `internal/testident/testident_test.go`, `tricorder.go`

**Interfaces:**
- Consumes: `objident.PackageAt` (Task 4); `objident.PkgFunc`, `testident.IsPtr`, `typeident`, `scope.Files`, `gover.FileAtLeast` (existing).
- Produces: `testident.CanStop(t types.Type) bool` (whether a value of type `t` can stop its goroutine with `runtime.Goexit`: `*testing.T`, `*testing.B`, `*testing.F`, `testing.TB`); `oncefunc.Analyzer` (name `oncefunc`).

- [ ] **Step 1: Write the failing tests.** `oncefunc` has `testdata/go121` (package-level and function-local shapes, every message variant, every Ignores bullet including struct fields, parameters, loops and literals around the `Do`, shadowed `sync`, and plan ruling R11's skips: `stop.go` holds `Do` literals that can stop a test (a `testing` value, a call result such as `s.T()`, a `TestingT`-like interface, a `TB`-constrained type parameter, `runtime.Goexit`), `ignored.go` holds `init`, generic wrappers and the rest, `cmd/` holds `main` in package `main`, and `a_test.go` is now a negative because test files are not checked) and `testdata/go120` (below the gate, silent). `testident` gains the `testdata/stop` probe module for `CanStop`'s interface and type-parameter cases. and `testdata/go120` (below the gate, silent).

In `internal/testident/testident_test.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```go
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportMethods, "./...")
}
```

with

```go
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportMethods, "./...")
}

// reportCanStop reports, at every call canstop(e) in the testdata, whether
// CanStop accepts e's type.
var reportCanStop = &analysis.Analyzer{
	Name: "reportcanstop",
	Doc:  "reports what testident.CanStop finds",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				if id, ok := call.Fun.(*ast.Ident); ok && id.Name == "canstop" {
					verdict := "cannot stop"
					if CanStop(pass.TypesInfo.TypeOf(call.Args[0])) {
						verdict = "can stop"
					}
					pass.Reportf(call.Pos(), "%s", verdict)
				}
				return true
			})
		}
		return nil, nil
	},
}

func TestCanStop(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "stop"), reportCanStop, "./...")
}
```

Create `analyzers/oncefunc/oncefunc_test.go`:

```go
package oncefunc_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/oncefunc"
)

func TestOncefunc(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go121"), oncefunc.Analyzer, "./...")
}

func TestOncefuncBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go120"), oncefunc.Analyzer, "./...")
}
```

Create `analyzers/oncefunc/testdata/go120/a.go`:

```go
package a

import "sync"

var once sync.Once

func Init() {
	once.Do(func() {})
}
```

Create `analyzers/oncefunc/testdata/go120/go.mod`:

```
module a

go 1.20
```

Create `analyzers/oncefunc/testdata/go121/a.go`:

```go
package a

import (
	"errors"
	"sync"
)

type Config struct{ N int }

func load() *Config             { return &Config{} }
func loadErr() (*Config, error) { return &Config{}, errors.New("x") }
func setup()                    {}

// Package-level shape: a package-level Once guarding one package-level
// function.
var (
	initOnce sync.Once
	cfgOnce  sync.Once
	cfg      *Config
	pairOnce sync.Once
	pairCfg  *Config
	pairErr  error
)

func Init() {
	initOnce.Do(func() { setup() }) // want `^sync\.Once initOnce only guards Init; use sync\.OnceFunc\(func\(\) { … }\), which re-panics on every call after a panic where Once\.Do returns silently \(Go 1\.21\)$`
}

func Get() *Config {
	cfgOnce.Do(func() { cfg = load() }) // want `^sync\.Once cfgOnce only guards Get; use sync\.OnceValue\(func\(\) \*Config { … }\), which re-panics on every call after a panic where Once\.Do returns silently \(Go 1\.21\)$`
	return cfg
}

func Pair() (*Config, error) {
	pairOnce.Do(func() { pairCfg, pairErr = loadErr() }) // want `^sync\.Once pairOnce only guards Pair; use sync\.OnceValues\(func\(\) \(\*Config, error\) { … }\), which re-panics on every call after a panic where Once\.Do returns silently \(Go 1\.21\)$`
	return pairCfg, pairErr
}

// Function-local shape: a local Once guarding one function literal that is
// returned, assigned or declared.
func returned(ch chan int) func() {
	var once sync.Once
	return func() {
		once.Do(func() { close(ch) }) // want `^sync\.Once once only guards the function literal; use sync\.OnceFunc\(func\(\) { … }\), which re-panics on every call after a panic where Once\.Do returns silently \(Go 1\.21\)$`
	}
}

func assigned(ch chan int) (func(), func()) {
	var once, again sync.Once
	cleanup := func() {
		once.Do(func() { close(ch) }) // want `^sync\.Once once only guards the function literal; use sync\.OnceFunc\(`
	}
	var other func()
	other = func() {
		again.Do(func() { close(ch) }) // want `^sync\.Once again only guards the function literal; use sync\.OnceFunc\(`
	}
	return cleanup, other
}

func declared(ch chan int) func() {
	var once sync.Once
	var cleanup = func() {
		once.Do(func() { close(ch) }) // want `^sync\.Once once only guards the function literal; use sync\.OnceFunc\(`
	}
	return cleanup
}

func localValue() func() *Config {
	var once sync.Once
	var c *Config
	return func() *Config {
		once.Do(func() { c = load() }) // want `^sync\.Once once only guards the function literal; use sync\.OnceValue\(func\(\) \*Config { … }\)`
		return c
	}
}

func localValues() func() (*Config, error) {
	var once sync.Once
	var (
		c   *Config
		err error
	)
	return func() (*Config, error) {
		once.Do(func() { c, err = loadErr() }) // want `^sync\.Once once only guards the function literal; use sync\.OnceValues\(func\(\) \(\*Config, error\) { … }\)`
		return c, err
	}
}

// A Once declared inside a loop body is a new Once on every iteration, as
// the literal is.
func perIteration(chs []chan int) []func() {
	var fns []func()
	for _, ch := range chs {
		var once sync.Once
		f := func() {
			once.Do(func() { close(ch) }) // want `^sync\.Once once only guards the function literal; use sync\.OnceFunc\(`
		}
		fns = append(fns, f)
	}
	return fns
}

// Inside a block that runs once per call, such as an if.
func inIf(ok bool, ch chan int) func() {
	var once sync.Once
	if ok {
		return func() {
			once.Do(func() { close(ch) }) // want `^sync\.Once once only guards the function literal; use sync\.OnceFunc\(`
		}
	}
	return nil
}

// main outside package main is an ordinary function.
var mainOnce sync.Once

func main() {
	mainOnce.Do(func() {}) // want `^sync\.Once mainOnce only guards main; use sync\.OnceFunc\(`
}
```

Create `analyzers/oncefunc/testdata/go121/a_test.go`:

```go
package a

import (
	"sync"
	"testing"
)

// _test.go files are not checked: a test can stop inside a Do literal in
// ways no type shows (a closure, require.New(t) made outside it, a suite's
// s.Require()), and the Once functions turn the runtime.Goexit that t.Skip
// and t.Fatal call into panic(nil). Outside a test file this is reported.
var (
	fixtureOnce sync.Once
	fixture     *Config
)

func sharedFixture() *Config {
	fixtureOnce.Do(func() { fixture = load() })
	return fixture
}

func TestFixture(t *testing.T) {
	if sharedFixture() == nil {
		t.Fatal("nil fixture")
	}
}
```

Create `analyzers/oncefunc/testdata/go121/cmd/main.go`:

```go
package main

import "sync"

var (
	mainOnce sync.Once
	helpOnce sync.Once
)

// main in package main is not a function a variable can replace.
func main() {
	mainOnce.Do(func() { help() })
}

func help() {
	helpOnce.Do(func() {}) // want `^sync\.Once helpOnce only guards help; use sync\.OnceFunc\(`
}
```

Create `analyzers/oncefunc/testdata/go121/gen.go`:

```go
// Code generated by hand; DO NOT EDIT.

package a

import "sync"

var genOnce sync.Once

func Genned() {
	genOnce.Do(func() {})
}
```

Create `analyzers/oncefunc/testdata/go121/go.mod`:

```
module a

go 1.21
```

Create `analyzers/oncefunc/testdata/go121/ignored.go`:

```go
package a

import (
	"runtime"
	"sync"
)

// Two wrappers share one Once.
var (
	sharedOnce sync.Once
	shared     *Config
)

func SharedA() *Config {
	sharedOnce.Do(func() { shared = load() })
	return shared
}

func SharedB() { sharedOnce.Do(func() {}) }

// An exported Once, or an exported result variable, can be used elsewhere.
var ExportedOnce sync.Once

func Exp() { ExportedOnce.Do(func() {}) }

var (
	expValOnce sync.Once
	ExpVal     *Config
)

func GetExpVal() *Config {
	expValOnce.Do(func() { ExpVal = load() })
	return ExpVal
}

// The result variable is read elsewhere.
var (
	readOnce sync.Once
	readBack *Config
)

func ReadOnce() *Config {
	readOnce.Do(func() { readBack = load() })
	return readBack
}

func Peek() bool { return readBack != nil }

// The result variable has an initial value the Once might not overwrite.
var (
	initValOnce sync.Once
	initVal     = &Config{N: 1}
)

func InitVal() *Config {
	initValOnce.Do(func() {
		if false {
			initVal = load()
		}
	})
	return initVal
}

// The Once has an initial value, or its address is taken.
var (
	litOnce = sync.Once{}
	ptrOnce sync.Once
)

func Lit() { litOnce.Do(func() {}) }

func Ptr() {
	use(&ptrOnce)
	ptrOnce.Do(func() {})
}

func use(*sync.Once) {}

// The wrapper has an extra statement, a parameter, a named result, three
// results, or a second statement that is not return of variables.
var (
	extraOnce, afterOnce, paramOnce, namedOnce, threeOnce, callOnce sync.Once
	namedVal, threeA, threeB, threeC, callVal                       *Config
)

func Extra() {
	setup()
	extraOnce.Do(func() {})
}

func After() int {
	afterOnce.Do(func() {})
	return 1
}

func Param(n int) { paramOnce.Do(func() { _ = n }) }

func Named() (c *Config) {
	namedOnce.Do(func() { namedVal = load() })
	return namedVal
}

func Three() (*Config, *Config, *Config) {
	threeOnce.Do(func() { threeA, threeB, threeC = load(), load(), load() })
	return threeA, threeB, threeC
}

func Call() *Config {
	callOnce.Do(func() { callVal = load() })
	return callVal.self()
}

func (c *Config) self() *Config { return c }

// The result variable's type differs from the result type.
var (
	typeOnce sync.Once
	typeVal  *Config
)

func Type() any {
	typeOnce.Do(func() { typeVal = load() })
	return typeVal
}

// A named function passed to Do.
var namedFnOnce sync.Once

func NamedFn() { namedFnOnce.Do(setup) }

// A method is not a package-level function.
type Svc struct{}

var methodOnce sync.Once

func (Svc) Start() { methodOnce.Do(func() {}) }

// sync.Once struct fields, pointers and embedding are never reported (D139).
type Client struct {
	closeOnce sync.Once
	err       error
	errOnce   sync.Once
}

func (c *Client) Close() { c.closeOnce.Do(func() {}) }

func (c *Client) Err() error {
	c.errOnce.Do(func() { c.err = nil })
	return c.err
}

type Holder struct{ once *sync.Once }

func (h *Holder) Run() { h.once.Do(func() {}) }

type Embedded struct{ sync.Once }

func (e *Embedded) Run() { e.Do(func() {}) }

var (
	ptrVar  = new(sync.Once)
	nilOnce *sync.Once
)

func PtrVar() { ptrVar.Do(func() {}) }

func NilOnce() { nilOnce.Do(func() {}) }

// A package-level function literal is not a declared function, and a
// package-level Once is not local to a literal.
var (
	varOnce    sync.Once
	pkgLitOnce sync.Once
)

var viaVar = func() {
	varOnce.Do(func() {})
}

func pkgOnceLocalLit() func() {
	return func() {
		pkgLitOnce.Do(func() {})
	}
}

// A bare return, or a statement after the return.
var bareOnce, deadOnce sync.Once

func Bare() {
	bareOnce.Do(func() {})
	return
}

var deadVal *Config

func Dead() *Config {
	deadOnce.Do(func() { deadVal = load() })
	return deadVal
	panic("unreachable")
}

// A Do literal that calls runtime.Goexit: the Once* functions turn it into
// panic(nil).
var exitOnce sync.Once

func exitOnly() { exitOnce.Do(func() { runtime.Goexit() }) }

// init and a generic function: neither can become a package-level
// sync.OnceFunc variable. A generic wrapper shares its Once across every
// instantiation.
var (
	pkgInitOnce sync.Once
	genericOnce sync.Once
)

func init() { pkgInitOnce.Do(func() { setup() }) }

func Generic[T any]() { genericOnce.Do(func() {}) }
```

Create `analyzers/oncefunc/testdata/go121/local.go`:

```go
package a

import "sync"

// A literal that is not kept for later calls: run at once, started as a
// goroutine, or passed on.
func notKept(ch chan int, run func(func())) {
	var a, b, c sync.Once
	func() {
		a.Do(func() { close(ch) })
	}()
	go func() {
		b.Do(func() { close(ch) })
	}()
	run(func() {
		c.Do(func() { close(ch) })
	})
}

// The Once is used outside the literal.
func usedOutside() func() {
	var once sync.Once
	once.Do(setup)
	return func() { once.Do(func() {}) }
}

// A literal evaluated on every iteration of a loop, or on every call of an
// enclosing literal, shares the Once declared outside it: one sync.OnceFunc
// per evaluation would run the function once per closure, not once.
func inLoop(chs []chan int) []func() {
	var once sync.Once
	var fns []func()
	for range chs {
		f := func() {
			once.Do(func() { setup() })
		}
		fns = append(fns, f)
	}
	return fns
}

func inLiteral() func() func() {
	var once sync.Once
	return func() func() {
		return func() {
			once.Do(func() { setup() })
		}
	}
}

// The same for a result variable declared outside the loop: each closure's
// Once sets the one shared variable.
func sharedResult(n int) []func() *Config {
	var c *Config
	var fns []func() *Config
	for i := 0; i < n; i++ {
		var once sync.Once
		fns = append(fns, nil)
		get := func() *Config {
			once.Do(func() { c = load() })
			return c
		}
		fns[len(fns)-1] = get
	}
	return fns
}

// A local result variable read elsewhere, or with an initial value.
func localRead() (func() *Config, *Config) {
	var once sync.Once
	var c *Config
	get := func() *Config {
		once.Do(func() { c = load() })
		return c
	}
	return get, c
}

func localInit() func() *Config {
	var once sync.Once
	c := &Config{}
	return func() *Config {
		once.Do(func() {})
		return c
	}
}

// A local Once declared with := sync.Once{} has an initial value.
func localLit() func() {
	once := sync.Once{}
	return func() { once.Do(func() {}) }
}

// A parameter is set by the caller: a Once passed in may already have run,
// and a result variable passed in already holds a value.
func onceParam(once sync.Once) func() {
	return func() { once.Do(func() {}) }
}

func paramResult(c *Config) func() *Config {
	var once sync.Once
	return func() *Config {
		once.Do(func() { c = load() })
		return c
	}
}
```

Create `analyzers/oncefunc/testdata/go121/shadow.go`:

```go
package a

import gosync "sync"

// sync is unbound here, so a suggestion can import it.
func aliased() func() {
	var once gosync.Once
	return func() {
		once.Do(func() {}) // want `^sync\.Once once only guards the function literal; use sync\.OnceFunc\(`
	}
}

// A local sync takes the name the suggestion would write.
func shadowed() func() {
	sync := 1
	_ = sync
	var once gosync.Once
	return func() {
		once.Do(func() {})
	}
}
```

Create `analyzers/oncefunc/testdata/go121/stop.go`:

```go
package a

import (
	"runtime"
	"sync"
	"testing"
)

// A Do literal that touches anything able to stop a test is not reported:
// t.Skip, t.Fatal and require.X(t, ...) call runtime.Goexit, which
// sync.OnceFunc and OnceValue turn into panic(nil). Test helpers outside
// _test.go files hold such values.
func skipInDo(t *testing.T) func() *Config {
	var once sync.Once
	var c *Config
	return func() *Config {
		once.Do(func() {
			if testing.Short() {
				t.Skip("no server")
			}
			c = load()
		})
		return c
	}
}

func fatalInDo(t *testing.T) func() {
	var once sync.Once
	return func() {
		once.Do(func() {
			if _, err := loadErr(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func mustLoad(tb testing.TB) *Config {
	tb.Helper()
	return load()
}

func helperInDo(t *testing.T) func() *Config {
	var once sync.Once
	var c *Config
	return func() *Config {
		once.Do(func() { c = mustLoad(t) })
		return c
	}
}

// A package-level testing.TB counts too.
var (
	tbOnce sync.Once
	tbVal  testing.TB
)

func useTB() { tbOnce.Do(func() { tbVal.Log("once") }) }

// A *testing.T that is a call result, as a suite's s.T() is.
type suite struct{ t *testing.T }

func (s *suite) T() *testing.T { return s.t }

func (s *suite) skipViaCall() func() {
	var once sync.Once
	return func() {
		once.Do(func() { s.T().Skip("no server") })
	}
}

// An interface whose method set can stop a test, as require.TestingT's
// FailNow does.
type testingT interface {
	Errorf(format string, args ...any)
	FailNow()
}

func requireLike(t testingT) func() {
	var once sync.Once
	return func() {
		once.Do(func() { t.FailNow() })
	}
}

// A type parameter constrained by testing.TB.
func generic[T testing.TB](t T) func() {
	var once sync.Once
	return func() {
		once.Do(func() { t.Skip("x") })
	}
}

// runtime.Goexit in a local literal.
func goexitInDo() func() {
	var once sync.Once
	return func() {
		once.Do(func() { runtime.Goexit() })
	}
}

// An interface that can only mark a test failed, as assert.TestingT, does
// not stop it: reported.
type assertT interface {
	Errorf(format string, args ...any)
}

func assertLike(t assertT) func() {
	var once sync.Once
	return func() {
		once.Do(func() { t.Errorf("x") }) // want `^sync\.Once once only guards the function literal; use sync\.OnceFunc\(`
	}
}
```

Create `internal/testident/testdata/stop/go.mod`:

```
module stop

go 1.26
```

Create `internal/testident/testdata/stop/stop.go`:

```go
package stop

import "testing"

func canstop(e any) {}

type embeds struct{ testing.TB }

type wrapper struct{ *testing.T }

func values(t *testing.T, b *testing.B, f *testing.F, tb testing.TB, e embeds, w wrapper, pb *testing.PB, m *testing.M) {
	canstop(t)  // want `^can stop$`
	canstop(b)  // want `^can stop$`
	canstop(f)  // want `^can stop$`
	canstop(tb) // want `^can stop$`
	canstop(*t) // want `^cannot stop$`
	canstop(e)  // want `^cannot stop$`
	canstop(w)  // want `^cannot stop$`
	canstop(pb) // want `^cannot stop$`
	canstop(m)  // want `^cannot stop$`
}

// Interfaces with a method that stops a test, as require.TestingT has
// FailNow, and ones without.
type (
	failNow interface{ FailNow() }
	skipNow interface{ SkipNow() }
	fatal   interface{ Fatal(args ...any) }
	skip    interface{ Skip(args ...any) }
	errorf  interface {
		Errorf(format string, args ...any)
	}
	embedded interface{ failNow }
)

// A concrete type with a FailNow method is not an interface.
type concrete struct{}

func (concrete) FailNow() {}

func interfaces(a failNow, b skipNow, c fatal, d skip, e embedded, f errorf, g error, h concrete) {
	canstop(a) // want `^can stop$`
	canstop(b) // want `^can stop$`
	canstop(c) // want `^can stop$`
	canstop(d) // want `^can stop$`
	canstop(e) // want `^can stop$`
	canstop(f) // want `^cannot stop$`
	canstop(g) // want `^cannot stop$`
	canstop(h) // want `^cannot stop$`
}

// A type parameter whose constraint has a method that stops a test.
func typeParams[TB testing.TB, F failNow, E errorf, A any](tb TB, f F, e E, a A) {
	canstop(tb) // want `^can stop$`
	canstop(f)  // want `^can stop$`
	canstop(e)  // want `^cannot stop$`
	canstop(a)  // want `^cannot stop$`
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy go test -count=1 ./internal/testident ./analyzers/oncefunc
```
Expected: `internal/testident/testident_test.go:…: undefined: CanStop` with `FAIL	github.com/jacaudi/tricorder/internal/testident [build failed]`, and `no non-test Go files` with `[build failed]` (for `analyzers/oncefunc`).

- [ ] **Step 3: Implement.**

In `internal/testident/doc.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```go
// Package testident identifies calls on the testing package's types and
// names testify's assertion packages, for the analyzers that check tests.
```

with

```go
// Package testident identifies calls on the testing package's types and the
// values that can stop a test, and names testify's assertion packages, for the
// analyzers that check tests.
```

In `internal/testident/testident.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```go
	return ok && typeident.Is(ptr.Elem(), testingPath, string(recv))
}
```

with

```go
	return ok && typeident.Is(ptr.Elem(), testingPath, string(recv))
}

// CanStop reports whether a value of type t can stop the running test with
// runtime.Goexit: t is *testing.T, *testing.B, *testing.F or testing.TB, or
// an interface or type parameter whose method set has a FailNow, SkipNow,
// Fatal or Skip method, as testify's require.TestingT and a type parameter
// constrained by testing.TB do. A struct that embeds a testing type is not
// recognised (D115), nor is a concrete type with such a method.
func CanStop(t types.Type) bool {
	if t == nil {
		return false
	}
	if IsPtr(t, T) || IsPtr(t, B) || IsPtr(t, F) {
		return true
	}
	// A type parameter's underlying type is its constraint's interface.
	iface, ok := t.Underlying().(*types.Interface)
	if !ok {
		return false
	}
	for m := range iface.Methods() {
		switch m.Name() {
		case "FailNow", "SkipNow", "Fatal", "Skip":
			return true
		}
	}
	return false
}
```

Create `analyzers/oncefunc/doc.go`:

```go
// Package oncefunc reports a package-level or local sync.Once that only
// guards one parameterless function, which Go 1.21 sync.OnceFunc, OnceValue
// and OnceValues replace (modern-go-guidelines; Phase 4 design §6.2).
//
// It does not check _test.go files, nor a Do literal that can stop a test:
// the Once functions turn runtime.Goexit, which t.Fatal and t.Skip call,
// into a panic.
package oncefunc
```

Create `analyzers/oncefunc/oncefunc.go`:

```go
package oncefunc

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
	"github.com/jacaudi/tricorder/internal/typeident"
)

const gate = "go1.21"

// Analyzer reports a package-level or local sync.Once that only guards one
// parameterless function, which sync.OnceFunc, OnceValue or OnceValues
// replaces.
var Analyzer = &analysis.Analyzer{
	Name: "oncefunc",
	Doc:  "reports a sync.Once that only guards one function; use sync.OnceFunc, OnceValue or OnceValues (Go 1.21)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-oncefunc",
	Run:  run,
}

type checker struct {
	pass *analysis.Pass
	uses map[types.Object]int  // references to each object in the package
	zero map[types.Object]bool // variables declared as var x T, with no value
}

func run(pass *analysis.Pass) (any, error) {
	c := &checker{pass: pass, uses: map[types.Object]int{}, zero: map[types.Object]bool{}}
	for _, obj := range pass.TypesInfo.Uses {
		c.uses[obj]++
	}
	for _, f := range pass.Files {
		ast.Inspect(f, func(n ast.Node) bool {
			if vs, ok := n.(*ast.ValueSpec); ok && len(vs.Values) == 0 {
				for _, name := range vs.Names {
					c.zero[pass.TypesInfo.Defs[name]] = true
				}
			}
			return true
		})
	}
	for _, f := range scope.Files(pass, false) {
		if !gover.FileAtLeast(pass, f, gate) {
			continue
		}
		var stack []ast.Node
		ast.Inspect(f, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			switch n := n.(type) {
			case *ast.FuncDecl:
				if n.Recv == nil && n.Body != nil && replaceable(pass, n) {
					c.check(n.Type, n.Body, n.Name.Name, nil)
				}
			case *ast.FuncLit:
				if kept(stack[len(stack)-1]) {
					c.check(n.Type, n.Body, "the function literal", append(stack, n))
				}
			}
			stack = append(stack, n)
			return true
		})
	}
	return nil, nil
}

// replaceable reports whether a package-level variable can replace fn: fn is
// not init, not main in package main, and not generic, since a generic
// wrapper shares its Once across every instantiation.
func replaceable(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	name := fn.Name.Name
	return name != "init" && (name != "main" || pass.Pkg.Name() != "main") && fn.Type.TypeParams == nil
}

// kept reports whether parent keeps a function literal for later calls: the
// literal is assigned, declared or returned, not called at once, started or
// passed on.
func kept(parent ast.Node) bool {
	switch parent.(type) {
	case *ast.AssignStmt, *ast.ValueSpec, *ast.ReturnStmt:
		return true
	}
	return false
}

// check reports a wrapper function whose body is once.Do(func() { ... }),
// optionally followed by return of the variables the Do literal sets (design
// §6.2). stack is nil for a package-level function declaration; for a
// function literal it is the path from the file down to the literal.
func (c *checker) check(ftype *ast.FuncType, body *ast.BlockStmt, wrapper string, stack []ast.Node) {
	if ftype.Params.NumFields() != 0 || len(body.List) < 1 || len(body.List) > 2 {
		return
	}
	call, once := c.doCall(body.List[0])
	if call == nil || c.uses[once] != 1 || !c.owned(once, stack) || mayExit(c.pass.TypesInfo, call.Args[0]) {
		return
	}
	var results []string
	if len(body.List) == 2 {
		var ok bool
		if results, ok = c.memoized(ftype.Results, body.List[1], call.Args[0], stack); !ok {
			return
		}
	}
	if !objident.PackageAt(c.pass.Pkg, call.Pos(), "sync") {
		return
	}
	use := "sync.OnceFunc(func() { … })"
	switch len(results) {
	case 1:
		use = "sync.OnceValue(func() " + results[0] + " { … })"
	case 2:
		use = "sync.OnceValues(func() (" + strings.Join(results, ", ") + ") { … })"
	}
	c.pass.Reportf(call.Pos(), "sync.Once %s only guards %s; use %s, which re-panics on every call after a panic where Once.Do returns silently (Go 1.21)", once.Name(), wrapper, use)
}

// mayExit reports whether the Do literal lit can call runtime.Goexit, which
// the Once functions turn into panic(nil): it calls runtime.Goexit, or any
// expression in it, a call result included, has a type that can stop a test
// (testident.CanStop), as t.Skip, s.T().Fatal and require.X(t, ...) do.
func mayExit(info *types.Info, lit ast.Expr) bool {
	found := false
	ast.Inspect(lit, func(n ast.Node) bool {
		if found {
			return false
		}
		if e, ok := n.(ast.Expr); ok {
			call, isCall := e.(*ast.CallExpr)
			found = isCall && objident.PkgFunc(info, call, "runtime") == "Goexit" || testident.CanStop(info.TypeOf(e))
		}
		return !found
	})
	return found
}

// doCall returns the call and its Once when stmt is once.Do(func() { ... })
// on a variable, not a field or a pointer, of type sync.Once, whose one
// method is Do.
func (c *checker) doCall(stmt ast.Stmt) (*ast.CallExpr, *types.Var) {
	info := c.pass.TypesInfo
	es, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return nil, nil
	}
	call, ok := es.X.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return nil, nil
	}
	if _, lit := call.Args[0].(*ast.FuncLit); !lit {
		return nil, nil
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil, nil
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil, nil
	}
	once, ok := info.Uses[id].(*types.Var)
	if !ok || !typeident.Is(once.Type(), "sync", "Once") {
		return nil, nil
	}
	return call, once
}

// owned reports whether v, declared as var v T with no value (so not a
// field, a parameter or a := variable), lives where the wrapper does. A
// declaration (stack nil) can only reach package-level variables, and v is
// unexported. For a literal, v is a local, so declared outside the literal
// (the literal's own statements are the Do call and the return), and no loop
// or other function literal between v's declaration and the literal can
// evaluate the literal more than once per v.
func (c *checker) owned(v *types.Var, stack []ast.Node) bool {
	if !c.zero[v] {
		return false
	}
	if stack == nil {
		return !v.Exported()
	}
	if v.Parent() == c.pass.Pkg.Scope() {
		return false
	}
	for _, n := range stack[:len(stack)-1] {
		switch n.(type) {
		case *ast.ForStmt, *ast.RangeStmt, *ast.FuncLit:
			if n.Pos() > v.Pos() {
				return false
			}
		}
	}
	return true
}

// memoized returns the wrapper's result types as written when stmt is return
// v or return v, e, with one unnamed result per variable, and each variable
// is owned by the wrapper, has its result's type, and is referenced only in
// the Do literal and this return. A variable is an identifier, so a valid
// return lists one per result.
func (c *checker) memoized(results *ast.FieldList, stmt ast.Stmt, lit ast.Expr, stack []ast.Node) ([]string, bool) {
	info := c.pass.TypesInfo
	ret, ok := stmt.(*ast.ReturnStmt)
	if !ok || len(ret.Results) == 0 || len(ret.Results) > 2 {
		return nil, false
	}
	var written []string
	for i, res := range ret.Results {
		field := results.List[i]
		id, ok := ast.Unparen(res).(*ast.Ident)
		if !ok || len(field.Names) != 0 {
			return nil, false
		}
		v, ok := info.Uses[id].(*types.Var)
		if !ok || !c.owned(v, stack) || !types.Identical(v.Type(), info.TypeOf(field.Type)) {
			return nil, false
		}
		inside := 0
		ast.Inspect(lit, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && info.Uses[id] == v {
				inside++
			}
			return true
		})
		if c.uses[v] != inside+1 {
			return nil, false
		}
		written = append(written, types.ExprString(field.Type))
	}
	return written, true
}
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy go test -count=1 ./internal/testident ./analyzers/oncefunc
```
Expected: `ok  	github.com/jacaudi/tricorder/internal/testident`, `ok  	github.com/jacaudi/tricorder/analyzers/oncefunc` (one line per package).

- [ ] **Step 5: Register it, and add its `current/` fixture, golden line and RULES.md rows.**

Create `e2e/testdata/current/oncefunc.go`:

```go
package fixture

import "sync"

var (
	nameOnce sync.Once
	name     string
)

// Name computes the name once; oncefunc wants sync.OnceValue.
func Name() string {
	nameOnce.Do(func() { name = "fixture" })
	return name
}
```

Line 12 is the `nameOnce.Do` call; it fires `oncefunc` only.

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-nogoinctor"></a>TR-nogoinctor | Goroutine started in a `New*` function or `Build` method | go-standards §13, §5.2; design §6.8 | tricorder `nogoinctor` | ENFORCED | P1 |
```

with

```markdown
| <a id="tr-nogoinctor"></a>TR-nogoinctor | Goroutine started in a `New*` function or `Build` method | go-standards §13, §5.2; design §6.8 | tricorder `nogoinctor` | ENFORCED | P1 |
| <a id="tr-oncefunc"></a>TR-oncefunc | Package-level or local `sync.Once` that only guards one parameterless function → `sync.OnceFunc` / `OnceValue` / `OnceValues` (no auto-fix). Not reported in `_test.go` files, nor for a `Do` literal that can stop a test (it calls `runtime.Goexit`, or uses a value of a testing type, or of an interface or type parameter with `FailNow`, `SkipNow`, `Fatal` or `Skip`): the `Once*` functions turn `runtime.Goexit` into a panic. "Referenced nowhere else in the package" sees test files only under golangci-lint's `run.tests: true`, the default and this repo's config | modern-go-guidelines Go 1.21; D132, D139; Phase 4 design §6.2 | tricorder `oncefunc` | ENFORCED | P4 |
```

Replacement 2 of 2. Replace

```markdown
| GS-74 | `maps.DeleteFunc`, `sync.OnceFunc`/`OnceValue` | modern-go-guidelines Go 1.21 | tricorder `deletefunc` — missing: `sync.OnceFunc`/`OnceValue` (Phase 4 slice 4b task 5) | PARTIAL | P4 |
```

with

```markdown
| GS-74 | `maps.DeleteFunc`, `sync.OnceFunc`/`OnceValue` | modern-go-guidelines Go 1.21 | tricorder `deletefunc`, `oncefunc` — missing: `sync.Once` struct fields (declined, D139: the rewrite breaks zero-value structs) | PARTIAL | — |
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
sprintfbytes: gated.go:11
sprintfbytes: gated.go:15
srvtimeout: srvtimeout.go:5
strenumcodec: strenumcodec.go:12
testifymix: testifymix_test.go:12
testpanic: testpanic_test.go:7
testrelpath: testrelpath_test.go:9
tlsfloor: net.go:10
versionvars: cmd/tool/main.go:3
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/nogoinctor"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/nogoinctor"
	"github.com/jacaudi/tricorder/analyzers/oncefunc"
```

Replacement 2 of 2. Replace

```go
		nogoinctor.Analyzer,
```

with

```go
		nogoinctor.Analyzer,
		oncefunc.Analyzer,
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```
Expected: `ok  	github.com/jacaudi/tricorder/e2e`, then no diff output, then `223 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. A diff line here is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy mkdir -p /tmp/go-tricorder-phase4b
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase4b/lint-cache.XXXXXX) bin/custom-gcl run"
```
Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy bash /tmp/go-tricorder-phase4b/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b /tmp/go-tricorder-phase4b/churn-out oncefunc
```
Expected: `stormglass … oncefunc=0`, `fleet-cli … oncefunc=0`, `diyddns … oncefunc=0` (design §4.2).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy git add RULES.md analyzers/oncefunc analyzers/oncefunc/doc.go analyzers/oncefunc/oncefunc.go analyzers/oncefunc/oncefunc_test.go e2e/testdata/current/expected.txt e2e/testdata/current/oncefunc.go internal/testident internal/testident/doc.go internal/testident/testident.go internal/testident/testident_test.go tricorder.go
rtk proxy git commit -m "feat(oncefunc): report a sync.Once that only guards one function" -m "Phase 4 design §6.2, D132, D134, D139: a wrapper with no parameters, no named results and one or two statements, whose first statement is once.Do(func() { ... }), is reported at the Do call. The wrapper is a package-level function without a receiver whose once is an unexported package-level variable, or a function literal that is assigned, declared or returned (not run at once, started or passed on) whose once is a local of the enclosing function. once is declared as var once sync.Once with no value, so never a field, a pointer, an embedded Once, a parameter (a Once passed in may already have run) or a := variable, and it is referenced nowhere else in the package. A second statement return v or return v, e asks for variables of the same kind, of exactly the corresponding result types, declared with no value and referenced only in the Do literal and that return. One statement suggests sync.OnceFunc, return v sync.OnceValue and return v, e sync.OnceValues, with the result types printed as written; the message names the one difference, that the Once functions re-panic on every call after a panic where Once.Do returns silently (probed). A literal that a loop or an enclosing function literal can evaluate more than once per once (or per result variable) is skipped: those closures share the one Once, where a sync.OnceFunc per evaluation would run the function once per closure (probed: 1 run against 3). A named function passed to Do, a method, three results, a bare return and an exported Once or result variable are ignored. Nothing is reported where sync written at the Do call would not mean the standard library's sync (objident.PackageAt). _test.go files are not checked (jacaudi's 2026-10-15 ruling after plan gate 2, superseding D151 for oncefunc): a test can stop inside a Do literal in ways no type shows, such as a closure that calls t.Skip, require.New(t) made outside the literal, or a suite's s.Require(). Elsewhere a Do literal that can call runtime.Goexit is skipped, because the Once functions turn it into panic(nil): one that calls runtime.Goexit, or in which any expression, a call result included, has a type that can stop a test (the new testident.CanStop: *testing.T, *testing.B, *testing.F, testing.TB, or an interface or type parameter whose method set has FailNow, SkipNow, Fatal or Skip, as require.TestingT and a type parameter constrained by testing.TB do). init, main in package main and a generic wrapper, which shares its Once across instantiations, are not replaceable by a package-level variable and are skipped too." -m "The current/ fixture adds oncefunc.go:12. RULES.md gains TR-oncefunc, noting that _test.go files and a Do literal that can stop a test are not reported, and that \"referenced nowhere else in the package\" sees test files only under golangci-lint's run.tests: true (the default and this repo's config), and GS-74 becomes PARTIAL with Phase —, missing the declined struct-field shape. The upstream golden stays at 223. Churn: stormglass 0, fleet-cli 0, diyddns 0, as the design expected." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(oncefunc): report a sync.Once that only guards one function`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 6: `sortedkeys` (design §6.3, D140; GS-79)

**Files:**
- Create: `analyzers/sortedkeys/doc.go`, `analyzers/sortedkeys/sortedkeys.go`, `analyzers/sortedkeys/sortedkeys_test.go`, `analyzers/sortedkeys/testdata/go122/a.go`, `analyzers/sortedkeys/testdata/go122/go.mod`, `analyzers/sortedkeys/testdata/go123/a.go`, `analyzers/sortedkeys/testdata/go123/a_test.go`, `analyzers/sortedkeys/testdata/go123/gen.go`, `analyzers/sortedkeys/testdata/go123/go.mod`, `analyzers/sortedkeys/testdata/go123/ignored.go`, `analyzers/sortedkeys/testdata/go123/shadow.go`, `e2e/testdata/current/sortedkeys.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `tricorder.go`

**Interfaces:**
- Consumes: `objident.PackageAt` (Task 4); `exprident` and `stmtident` helpers, `scope.Files`, `gover.FileAtLeast` (existing).
- Produces: `sortedkeys.Analyzer` (name `sortedkeys`).

- [ ] **Step 1: Write the failing tests.** `sortedkeys` has `testdata/go123` (nil and `make` seeds, keys and values, sorted and unsorted, every message variant, every Ignores bullet including `[]K{}` seeds, `for k, _ := range m`, a map expression that names the slice, shadowed `slices`/`maps`) and `testdata/go122` (below the gate, silent).

Create `analyzers/sortedkeys/sortedkeys_test.go`:

```go
package sortedkeys_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/sortedkeys"
)

func TestSortedkeys(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go123"), sortedkeys.Analyzer, "./...")
}

func TestSortedkeysBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go122"), sortedkeys.Analyzer, "./...")
}
```

Create `analyzers/sortedkeys/testdata/go122/a.go`:

```go
package a

import "sort"

func belowGate(m map[string]int) []string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
```

Create `analyzers/sortedkeys/testdata/go122/go.mod`:

```
module a

go 1.22
```

Create `analyzers/sortedkeys/testdata/go123/a.go`:

```go
package a

import (
	"slices"
	"sort"
)

type ID string

type set map[string]bool

type pt struct{ x, y int }

// Nil seeds: the rewrite returns nil for an empty map, as the loop does.
func nilVar(m map[string]int) []string {
	var keys []string
	for k := range m { // want `^keys of m are appended and sorted by hand; use slices\.Sorted\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func nilConv(m map[int]bool) []int {
	keys := []int(nil)
	for k := range m { // want `^keys of m are appended and sorted by hand; use slices\.Sorted\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	sort.Ints(keys)
	return keys
}

func nilCollect(m map[string]int) []string {
	var keys []string
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	return keys
}

func slicesSort(m map[ID]int) []ID {
	var keys []ID
	for k := range m { // want `^keys of m are appended and sorted by hand; use slices\.Sorted\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// Float keys are reported: slices.Sorted orders NaNs first, as
// sort.Float64s does since Go 1.22.
func floats(m map[float64]int) ([]float64, []float64) {
	var keys []float64
	for k := range m { // want `^keys of m are appended and sorted by hand; use slices\.Sorted\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	sort.Float64s(keys)
	var less []float64
	for k := range m { // want `^keys of m are appended and sorted by hand; use slices\.Sorted\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		less = append(less, k)
	}
	sort.Slice(less, func(i, j int) bool { return less[i] < less[j] })
	return keys, less
}

func values(m map[string]int) ([]int, []int) {
	var vals []int
	for _, v := range m { // want `^values of m are appended and sorted by hand; use slices\.Sorted\(maps\.Values\(m\)\) \(Go 1\.23\)$`
		vals = append(vals, v)
	}
	sort.Ints(vals)
	var more []int
	for _, v := range m { // want `^values of m are collected in a loop; use slices\.Collect\(maps\.Values\(m\)\) \(Go 1\.23\)$`
		more = append(more, v)
	}
	return vals, more
}

// Any key type is collected; a struct key cannot be sorted by slices.Sorted,
// so a custom sort.Slice gets the Collect message.
func structKeys(m map[pt]int) []pt {
	var keys []pt
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i].x < keys[j].x })
	return keys
}

// A sort other than the five forms is not slices.Sorted.
func descending(m map[string]int) []string {
	var keys []string
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] > keys[j] })
	return keys
}

func swappedLess(m map[string]int) []string {
	var keys []string
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[j] < keys[i] })
	return keys
}

// The map may be a field, a named map type or a call, which both forms
// evaluate once.
func operands(s struct{ m map[string]int }, named set, f func() map[string]int) ([]string, []string, []string) {
	var a []string
	for k := range s.m { // want `^keys of s\.m are appended and sorted by hand; use slices\.Sorted\(maps\.Keys\(s\.m\)\) \(Go 1\.23\)$`
		a = append(a, k)
	}
	sort.Strings(a)
	var b []string
	for k := range named { // want `^keys of named are collected in a loop; use slices\.Collect\(maps\.Keys\(named\)\) \(Go 1\.23\)$`
		b = append(b, k)
	}
	var c []string
	for k := range f() { // want `^keys of f\(\) are collected in a loop; use slices\.Collect\(maps\.Keys\(f\(\)\)\) \(Go 1\.23\)$`
		c = append(c, k)
	}
	return a, b, c
}

// make seeds: the rewrite returns nil, not an empty slice, for an empty map.
func makeCap(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m { // want `^keys of m are appended and sorted by hand; use slices\.Sorted\(maps\.Keys\(m\)\), which returns nil rather than an empty slice for an empty map \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func makeZero(m map[string]int) []string {
	keys := make([]string, 0)
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\), which returns nil rather than an empty slice for an empty map \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	return keys
}

// Loops in a case clause and in a function literal are found like any other.
func nested(m map[string]int, n int) func() []string {
	switch n {
	case 1:
		var keys []string
		for k := range m { // want `^keys of m are collected in a loop`
			keys = append(keys, k)
		}
		_ = keys
	}
	return func() []string {
		var keys []string
		for k := range m { // want `^keys of m are collected in a loop`
			keys = append(keys, k)
		}
		return keys
	}
}
```

Create `analyzers/sortedkeys/testdata/go123/a_test.go`:

```go
package a

import (
	"sort"
	"testing"
)

func TestKeys(t *testing.T) {
	m := map[string]int{"b": 1, "a": 2}
	var keys []string
	for k := range m { // want `^keys of m are appended and sorted by hand; use slices\.Sorted\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if len(keys) != 2 {
		t.Fatal(keys)
	}
}
```

Create `analyzers/sortedkeys/testdata/go123/gen.go`:

```go
// Code generated by hand; DO NOT EDIT.

package a

func genned(m map[string]int) []string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
```

Create `analyzers/sortedkeys/testdata/go123/go.mod`:

```
module a

go 1.23
```

Create `analyzers/sortedkeys/testdata/go123/ignored.go`:

```go
package a

import (
	"slices"
	"sort"
	"strings"
)

type IDs []ID

// An empty composite literal is a deliberate non-nil seed (D140).
func emptyLit(m map[string]int) []string {
	keys := []string{}
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// Any other capacity or length, a named constant length, or a seed with a
// value.
const zero = 0

func otherSeeds(m, n map[string]int) ([]string, []string, []string, []string, []string, []string) {
	a := make([]string, 0, 10)
	for k := range m {
		a = append(a, k)
	}
	b := make([]string, 0, len(n))
	for k := range m {
		b = append(b, k)
	}
	c := make([]string, zero)
	for k := range m {
		c = append(c, k)
	}
	d := make([]string, 1)
	for k := range m {
		d = append(d, k)
	}
	e := []string{"first"}
	for k := range m {
		e = append(e, k)
	}
	var f = []string(nil)
	for k := range m {
		f = append(f, k)
	}
	return a, b, c, d, e, f
}

func size(m map[string]int) int { return len(m) }

func otherSeeds2(m map[string]int, other []string, line string) ([]string, []string, []string, []string, []string, int) {
	a := []string(other)
	for k := range m {
		a = append(a, k)
	}
	b := make([]string, 0, size(m))
	for k := range m {
		b = append(b, k)
	}
	c := strings.Fields(line)
	for k := range m {
		c = append(c, k)
	}
	var (
		d []string
		n int
	)
	for k := range m {
		d = append(d, k)
	}
	e, n := []string(nil), 1
	for k := range m {
		e = append(e, k)
	}
	return a, b, c, d, e, n
}

// The statement before the loop declares another slice.
func otherSeeded(m map[string]int, keys []string) ([]string, []string) {
	other := []string(nil)
	for k := range m {
		keys = append(keys, k)
	}
	return keys, other
}

// The seed's element type must be the key's, and the slice type unnamed.
func seedTypes(m map[ID]int, s map[string]int) (IDs, []any, []string) {
	var keys IDs
	for k := range m {
		keys = append(keys, k)
	}
	var anys []any
	for k := range s {
		anys = append(anys, k)
	}
	var vals []string
	for _, v := range m {
		vals = append(vals, string(rune(v)))
	}
	return keys, anys, vals
}

// The loop body must be exactly the append of the loop variable.
func bodies(m map[string]int) ([]string, []string, []string, []string) {
	var a []string
	for k := range m {
		if k == "" {
			continue
		}
		a = append(a, k)
	}
	var b []string
	for k, v := range m {
		if v > 0 {
			b = append(b, k)
		}
	}
	var c []string
	for k := range m {
		c = append(c, k, k)
	}
	var d []string
	for k := range m {
		d = append(d, k+"!")
	}
	return a, b, c, d
}

func add(s []string, k string) []string { return append(s, k) }

func bodies2(m map[string]int, other []string) ([]string, []string, []string, int) {
	n := 0
	var a []string
	for k := range m {
		a = append(a, k)
		n++
	}
	var b []string
	for k := range m {
		b = add(b, k)
	}
	var c []string
	for k := range m {
		c = append(other, k)
	}
	return a, b, c, n
}

// Both loop variables, a blank-value key form, the = form, or no :=.
func loops(m map[string]int) ([]string, []string, []string, []int) {
	var a []string
	for k, v := range m {
		_ = v
		a = append(a, k)
	}
	var b []string
	for k, _ := range m {
		b = append(b, k)
	}
	var k string
	var v int
	var c []string
	for k = range m {
		c = append(c, k)
	}
	var d []int
	for _, v = range m {
		d = append(d, v)
	}
	return a, b, c, d
}

// A statement between the seed and the loop, or no seed at all.
func gaps(m map[string]int, keys []string) ([]string, []string) {
	var a []string
	_ = len(m)
	for k := range m {
		a = append(a, k)
	}
	for k := range m {
		keys = append(keys, k)
	}
	return a, keys
}

// Not a map: a slice, a channel, a type parameter.
func notMaps(s []string, c chan string) ([]string, []string) {
	var a []string
	for _, k := range s {
		a = append(a, k)
	}
	var b []string
	for k := range c {
		b = append(b, k)
	}
	return a, b
}

func typeParam[M ~map[string]int](m M) []string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// The ranged map names the seed, which the rewrite would read before it is
// declared.
func namesSeed(ms map[int]map[string]int) []string {
	var keys []string
	for k := range ms[len(keys)] {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// After the loop, a statement that sorts another slice, sorts in another
// order or compares other elements is not a sort of the keys: the loop is
// still a collect loop.
func notSorts(m map[string]int, other []string) ([]string, []string, []string, []string) {
	var a []string
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		a = append(a, k)
	}
	sort.Strings(other)
	var b []string
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		b = append(b, k)
	}
	slices.Reverse(b)
	var c []string
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		c = append(c, k)
	}
	sort.Slice(c, func(i, j int) bool { return c[i] < c[0] })
	var f []string
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		f = append(f, k)
	}
	sort.Slice(f, func(i, j int) bool { return f[0] < f[j] })
	var d []string
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		d = append(d, k)
	}
	sort.Slice(d, func(i, j int) bool { return other[i] < other[j] })
	var e []string
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		e = append(e, k)
	}
	sort.SliceStable(e, func(i, j int) bool { return e[i] < e[j] })
	return a, b, c, append(append(d, e...), f...)
}
```

Create `analyzers/sortedkeys/testdata/go123/shadow.go`:

```go
package a

// A local slices or maps takes the name the suggestion would write.
func localSlices(m map[string]int) []string {
	slices := 0
	_ = slices
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func localMaps(m map[string]int) []string {
	maps := 0
	_ = maps
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy go test -count=1 ./analyzers/sortedkeys
```
Expected: `no non-test Go files` and `[build failed]` (for `analyzers/sortedkeys`).

- [ ] **Step 3: Implement.**

Create `analyzers/sortedkeys/doc.go`:

```go
// Package sortedkeys reports a loop that collects the keys or values of a
// map into a slice, which Go 1.23 slices.Collect and slices.Sorted with
// maps.Keys or maps.Values replace (modern-go-guidelines; Phase 4 design
// §6.3).
package sortedkeys
```

Create `analyzers/sortedkeys/sortedkeys.go`:

```go
package sortedkeys

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
)

const gate = "go1.23"

// Analyzer reports a seed, a loop that appends every key or value of a map to
// it, and optionally a sort, which slices.Collect or slices.Sorted with
// maps.Keys or maps.Values replaces.
var Analyzer = &analysis.Analyzer{
	Name: "sortedkeys",
	Doc:  "reports a loop that collects map keys or values; use slices.Collect or slices.Sorted with maps.Keys or maps.Values (Go 1.23)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-sortedkeys",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		if !gover.FileAtLeast(pass, f, gate) {
			continue
		}
		stmtident.Lists(f, func(list []ast.Stmt) {
			for i := 1; i < len(list); i++ {
				check(pass, list, i)
			}
		})
	}
	return nil, nil
}

// check reports list[i] when it is a collect loop over a map whose slice is
// seeded by list[i-1] (design §6.3).
func check(pass *analysis.Pass, list []ast.Stmt, i int) {
	info := pass.TypesInfo
	loop, ok := list[i].(*ast.RangeStmt)
	if !ok {
		return
	}
	s, elem, which := collect(info, loop)
	if s == nil {
		return
	}
	made, ok := seed(info, list[i-1], s, elem, loop.X)
	if !ok || !objident.PackageAt(pass.Pkg, loop.Pos(), "slices") || !objident.PackageAt(pass.Pkg, loop.Pos(), "maps") {
		return
	}
	m := types.ExprString(loop.X)
	what, use := "collected in a loop", "slices.Collect"
	if i+1 < len(list) && sorts(info, list[i+1], s) {
		what, use = "appended and sorted by hand", "slices.Sorted"
	}
	note := ""
	if made {
		note = ", which returns nil rather than an empty slice for an empty map"
	}
	pass.Reportf(loop.Pos(), "%s of %s are %s; use %s(maps.%s(%s))%s (Go 1.23)", strings.ToLower(which), m, what, use, which, m, note)
}

// collect matches for k := range m { s = append(s, k) }, or the value form
// for _, v := range m { s = append(s, v) }, over a map (not a type
// parameter) that does not name s, and returns s, the appended loop variable
// and "Keys" or "Values". info.Defs has the loop variable only when the loop
// declares it with := and it is not blank, which rejects for k = range m and
// for k, _ := range m; a body that appends one variable cannot use the other.
func collect(info *types.Info, loop *ast.RangeStmt) (*types.Var, *ast.Ident, string) {
	if _, ok := info.TypeOf(loop.X).Underlying().(*types.Map); !ok || len(loop.Body.List) != 1 {
		return nil, nil, ""
	}
	e, which := loop.Key, "Keys"
	if loop.Value != nil {
		e, which = loop.Value, "Values"
	}
	elem, _ := e.(*ast.Ident)
	s := appended(info, loop.Body.List[0], info.Defs[elem])
	if s == nil || stmtident.Mentions(info, loop.X, s) {
		return nil, nil, ""
	}
	return s, elem, which
}

// appended returns s when stmt is s = append(s, x), with x denoting obj.
func appended(info *types.Info, stmt ast.Stmt, obj types.Object) *types.Var {
	as, ok := stmt.(*ast.AssignStmt)
	if !ok || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
		return nil
	}
	call, ok := as.Rhs[0].(*ast.CallExpr)
	if !ok || !objident.Builtin(info, call, "append") || len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return nil
	}
	lhs, _ := ast.Unparen(as.Lhs[0]).(*ast.Ident)
	s, _ := info.Uses[lhs].(*types.Var)
	if s == nil || !stmtident.IsVar(info, call.Args[0], s) || !stmtident.IsVar(info, call.Args[1], obj) {
		return nil
	}
	return s
}

// seed reports whether stmt declares s as an empty slice of elem's type: var
// s []K, s := []K(nil), s := make([]K, 0) or s := make([]K, 0, len(m)). made
// is true for the make forms, which are not nil. s's type is an unnamed slice
// whose element is identical to elem's type, so slices.Collect returns the
// same type; []K{} is not a seed (D140).
func seed(info *types.Info, stmt ast.Stmt, s *types.Var, elem *ast.Ident, m ast.Expr) (made, ok bool) {
	sl, isSlice := types.Unalias(s.Type()).(*types.Slice)
	if !isSlice || !types.Identical(sl.Elem(), info.TypeOf(elem)) {
		return false, false
	}
	switch stmt := stmt.(type) {
	case *ast.DeclStmt:
		return false, varSeed(info, stmt, s)
	case *ast.AssignStmt:
		return assignSeed(info, stmt, s, m)
	}
	return false, false
}

// varSeed reports whether stmt is var s T, with no value.
func varSeed(info *types.Info, stmt *ast.DeclStmt, s *types.Var) bool {
	gd, _ := stmt.Decl.(*ast.GenDecl)
	if gd.Tok != token.VAR || len(gd.Specs) != 1 {
		return false
	}
	vs, _ := gd.Specs[0].(*ast.ValueSpec)
	return len(vs.Names) == 1 && len(vs.Values) == 0 && info.Defs[vs.Names[0]] == s
}

// assignSeed reports whether stmt is s := T(nil), or s := make(T, 0) or s :=
// make(T, 0, len(m)), for which made is true.
func assignSeed(info *types.Info, stmt *ast.AssignStmt, s *types.Var, m ast.Expr) (made, ok bool) {
	if len(stmt.Lhs) != 1 || len(stmt.Rhs) != 1 {
		return false, false
	}
	id, _ := stmt.Lhs[0].(*ast.Ident)
	call, isCall := ast.Unparen(stmt.Rhs[0]).(*ast.CallExpr)
	if id == nil || info.Defs[id] != s || !isCall {
		return false, false
	}
	if info.Types[call.Fun].IsType() {
		return false, info.Types[call.Args[0]].IsNil()
	}
	return true, objident.Builtin(info, call, "make") && makesEmpty(info, call, m)
}

// makesEmpty reports whether call, a make of a slice, is make(T, 0) or
// make(T, 0, len(m)), with the length written as the literal 0.
func makesEmpty(info *types.Info, call *ast.CallExpr, m ast.Expr) bool {
	if !exprident.IsInt(info, call.Args[1], 0) {
		return false
	}
	if len(call.Args) == 2 {
		return true
	}
	capCall, ok := ast.Unparen(call.Args[2]).(*ast.CallExpr)
	return ok && objident.Builtin(info, capCall, "len") && exprident.Same(info, capCall.Args[0], m)
}

// sorts reports whether stmt sorts s in ascending order as slices.Sorted
// does: sort.Strings(s), sort.Ints(s), sort.Float64s(s), slices.Sort(s), or
// sort.Slice(s, func(i, j int) bool { return s[i] < s[j] }).
func sorts(info *types.Info, stmt ast.Stmt, s *types.Var) bool {
	es, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := es.X.(*ast.CallExpr)
	if !ok || len(call.Args) == 0 || !stmtident.IsVar(info, call.Args[0], s) {
		return false
	}
	switch objident.PkgFunc(info, call, "sort") {
	case "Strings", "Ints", "Float64s":
		return true
	case "Slice":
		return ascending(info, call.Args[1], s)
	}
	return objident.PkgFunc(info, call, "slices") == "Sort"
}

// ascending reports whether e is func(i, j int) bool { return s[i] < s[j] }.
func ascending(info *types.Info, e ast.Expr, s *types.Var) bool {
	lit, ok := e.(*ast.FuncLit)
	if !ok || len(lit.Body.List) != 1 || len(lit.Type.Params.List) != 1 || len(lit.Type.Params.List[0].Names) != 2 {
		return false
	}
	ret, ok := lit.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return false
	}
	less, ok := ret.Results[0].(*ast.BinaryExpr)
	if !ok || less.Op != token.LSS {
		return false
	}
	names := lit.Type.Params.List[0].Names
	index := func(e ast.Expr, param *ast.Ident) bool {
		ix, ok := e.(*ast.IndexExpr)
		return ok && stmtident.IsVar(info, ix.X, s) && stmtident.IsVar(info, ix.Index, info.Defs[param])
	}
	return index(less.X, names[0]) && index(less.Y, names[1])
}
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy go test -count=1 ./analyzers/sortedkeys
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/sortedkeys` (one line per package).

- [ ] **Step 5: Register it, and add its `current/` fixture, golden line and RULES.md rows.**

Create `e2e/testdata/current/sortedkeys.go`:

```go
package fixture

import "sort"

// Names returns the keys of m in order; sortedkeys wants slices.Sorted.
func Names(m map[string]int) []string {
	var names []string
	for name := range m {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
```

Line 8 is the `for` loop; it fires `sortedkeys` only.

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-sliceindex"></a>TR-sliceindex | Loop that returns the index of the first matching slice element, or -1 → `slices.Index` / `slices.IndexFunc` (no auto-fix) | modern-go-guidelines Go 1.21; D132, D146; Phase 4 design §5.2 | tricorder `sliceindex` | ENFORCED | P4 |
```

with

```markdown
| <a id="tr-sliceindex"></a>TR-sliceindex | Loop that returns the index of the first matching slice element, or -1 → `slices.Index` / `slices.IndexFunc` (no auto-fix) | modern-go-guidelines Go 1.21; D132, D146; Phase 4 design §5.2 | tricorder `sliceindex` | ENFORCED | P4 |
| <a id="tr-sortedkeys"></a>TR-sortedkeys | Loop that appends every key or value of a map to an empty slice, optionally sorted → `slices.Collect` / `slices.Sorted` with `maps.Keys` / `maps.Values` (no auto-fix) | modern-go-guidelines Go 1.23; D132, D140; Phase 4 design §6.3 | tricorder `sortedkeys` | ENFORCED | P4 |
```

Replacement 2 of 2. Replace

```markdown
| GS-79 | `slices.Collect(maps.Keys)` / `slices.Sorted` | modern-go-guidelines Go 1.23 | — | GAP | P4 |
```

with

```markdown
| GS-79 | `slices.Collect(maps.Keys)` / `slices.Sorted` | modern-go-guidelines Go 1.23 | tricorder `sortedkeys` — missing: `[]K{}` seeds (declined, D140: not nil-preserving) | PARTIAL | — |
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
versionvars: cmd/tool/main.go:3
```

In `tricorder.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 2. Replace

```go
	"github.com/jacaudi/tricorder/analyzers/sliceindex"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/sliceindex"
	"github.com/jacaudi/tricorder/analyzers/sortedkeys"
```

Replacement 2 of 2. Replace

```go
		sliceindex.Analyzer,
```

with

```go
		sliceindex.Analyzer,
		sortedkeys.Analyzer,
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```
Expected: `ok  	github.com/jacaudi/tricorder/e2e`, then no diff output, then `223 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. A diff line here is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy mkdir -p /tmp/go-tricorder-phase4b
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase4b/lint-cache.XXXXXX) bin/custom-gcl run"
```
Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy bash /tmp/go-tricorder-phase4b/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b /tmp/go-tricorder-phase4b/churn-out sortedkeys
```
Expected: `stormglass … sortedkeys=0`, `fleet-cli … sortedkeys=2`, `diyddns … sortedkeys=0` (design §4.2; the fleet-cli sites are `internal/creds/pat.go:52` and `renew.go:81`, both `make` seeds).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy git add RULES.md analyzers/sortedkeys analyzers/sortedkeys/doc.go analyzers/sortedkeys/sortedkeys.go analyzers/sortedkeys/sortedkeys_test.go e2e/testdata/current/expected.txt e2e/testdata/current/sortedkeys.go tricorder.go
rtk proxy git commit -m "feat(sortedkeys): report loops that collect map keys or values" -m "Phase 4 design §6.3, D132, D134, D140: for k := range m { s = append(s, k) }, or the value form for _, v := range m { s = append(s, v) }, over a map (not a type parameter), immediately preceded in the same statement list by a seed of s, is reported at the for keyword. Seeds are var s []K, s := []K(nil), s := make([]K, 0) and s := make([]K, 0, len(m)), with the length written as the literal 0 and m the same effect-free expression as the ranged map (exprident.Same); s's type is an unnamed slice whose element is identical to the loop variable's type. When the next statement is sort.Strings(s), sort.Ints(s), sort.Float64s(s), slices.Sort(s) or sort.Slice(s, func(i, j int) bool { return s[i] < s[j] }), the message suggests slices.Sorted(maps.Keys(m)); otherwise, including any other sort, slices.Collect. The value form says values and maps.Values. A make seed's message adds that the suggestion returns nil rather than an empty slice for an empty map (probed); float keys are reported, since slices.Sorted orders NaNs first as sort.Float64s does (probed). Ignored, each pinned by a fixture: []K{} seeds (D140), other lengths and capacities, a named constant length, var s = []K(nil), grouped var declarations, := seeds declaring more than one name, named slice types, element types that convert, extra or different body statements, both loop variables, for k, _ := range m, the = forms, a statement between the seed and the loop, slices and channels, a ranged map that names s (the rewrite would read s before declaring it), and a local slices or maps at the loop (objident.PackageAt)." -m "The current/ fixture adds sortedkeys.go:8. RULES.md gains TR-sortedkeys, and GS-79 becomes PARTIAL with Phase —, missing the declined []K{} seeds. The upstream golden stays at 223. Churn: stormglass 0, fleet-cli 2 (internal/creds/pat.go:52, renew.go:81, both make seeds sorted with sort.Strings), diyddns 0, as the design expected." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(sortedkeys): report loops that collect map keys or values`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 7: Slice-4b closing: local deltas, Phase 4 done, README and amendment notes (design §11, §12)

**Files:**
- Modify: `README.md`, `docs/designs/2026-09-27-go-tricorder-design.md`, `docs/designs/2026-10-14-go-tricorder-phase4-design.md`, `docs/proposed/modern-go-guidelines.md`, `docs/roadmap.md`

Test note: documentation only, no behaviour. The proof is Step 2's checks and `task ci` (whose `docs` snippet tests and `floor:check` still pass).

- [ ] **Step 1: Write the text.**

1. In `docs/proposed/modern-go-guidelines.md` (design §11: the 4b local deltas and the three amended bullets; plus the carried 4a wording notes), make these 4 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 4. Replace

```markdown
  `//nolint:tricorder // benchloop: <why>`.
```

with

```markdown
  `//nolint:tricorder // benchloop: <why>`. After the loop, `b.N` holds the total iteration
  count, so reading it there (for `b.ReportMetric`) is fine.
```

Replacement 2 of 4. Replace

```markdown
  also without a fix.
- **`time.Tick` (Go 1.23).** Unreferenced tickers are only collected when the main module's
  `go.mod` says `go 1.23` or later.
- **`new(expr)` (Go 1.26).** go-tricorder's `newval` reports `x := <constant>; ... &x` and
  auto-fixes literal cases.
```

with

```markdown
  also without a fix. `Appendf(nil, …)` returns nil, not an empty slice, when the output is
  empty.
- **`time.Tick` (Go 1.23).** Unreferenced tickers are only collected when the main module's
  `go.mod` says `go 1.23` or later.
- **`new(expr)` (Go 1.26).** go-tricorder's `newval` reports `x := <constant>; ... &x`, and
  `x := <value>` immediately followed by the one statement that takes `&x`. It auto-fixes literal
  cases only.
```

Replacement 3 of 4. Replace

```markdown
  `delete` loop cannot. For an array, write `clear(a[:])`; it is not reported.
```

with

```markdown
  `delete` loop cannot. An array loop is not reported; write `clear(a[:])`.
```

Replacement 4 of 4. Replace

```markdown
- **`maps.DeleteFunc` (Go 1.21).** `deletefunc` reports `for k, v := range m { if cond { delete(m, k) } }`.
```

with

```markdown
- **`maps.DeleteFunc` (Go 1.21).** `deletefunc` reports
  `for k, v := range m { if cond { delete(m, k) } }`.
- **`sync.OnceFunc` / `OnceValue` / `OnceValues` (Go 1.21).** `oncefunc` reports a package-level
  or local `sync.Once` that guards one parameterless getter. Unlike `Once.Do`, the `Once*`
  functions re-panic on every call after the function panics. A `sync.Once` struct field is not
  reported: the replacement needs a func field set in a constructor, which breaks zero-value use.
  The rewrite of the package-level shape still leaves one package-level variable, which
  gochecknoglobals reports outside `cmd/` and tests. Nothing is reported in `_test.go` files, nor
  for a `Do` literal that can stop a test, because the `Once*` functions turn `runtime.Goexit`
  (`t.Fatal`, `t.Skip`) into a panic.
- **`cmp.Or` (Go 1.22).** `cmpor` reports `if x == <zero> { x = d }` and chains of them. `cmp.Or`
  writes `x` even when it is already set, so it is reported only for locals, parameters and
  fields of local values; a package-level variable or a field reached through a pointer may be
  shared, and the extra write can race. An `error` accumulator is not a default and is not
  reported.
- **`slices.Collect` / `slices.Sorted` with `maps.Keys` (Go 1.23).** `sortedkeys` reports the
  append-keys loop, sorted or not. Both functions return nil for an empty map, where a
  `make(…)` seed gives an empty slice. A `[]K{}` seed is not reported, for the same reason as
  `append([]T{}, …)`.
```

2. In `docs/roadmap.md` (design §12: Phase 4 done, and its unscheduled follow-ups), make these 4 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 4. Replace

```markdown
## Phase 4: Modern-idiom gaps
```

with

```markdown
## Phase 4: Modern-idiom gaps (done 2026-10-15)
```

Replacement 2 of 4. Replace

```markdown
  `appendclone`; their `modern-go-guidelines` local deltas.
```

with

```markdown
  `appendclone`; their `modern-go-guidelines` local deltas.
- **Slice 4b done** (`docs/plans/2026-10-14-go-tricorder-phase4b-implementation.md`): the
  Phase 1 forms (`sprintfbytes` spread calls and the form-2 nil note, D141; `benchloop` with
  `b.N` after the loop, D142; `newval` non-constant initializers, D143); the analyzers `cmpor`,
  `oncefunc` and `sortedkeys`; `exprident.OwnType` and `CallFree`, `objident.PackageAt` and
  `testident.CanStop`; their `modern-go-guidelines` local deltas. Phase 4 is done: no RULES.md
  row is left GAP or PARTIAL with Phase `P4`.
```

Replacement 3 of 4. Replace

```markdown
  D53): spread-argument `fmt.Sprint*(format, args...)` for `fmt.Appendf`; benchmarks where
  `b.N` also appears outside the loop; `new(expr)` for non-constant values and other `&tmp`
  forms.
```

with

```markdown
  D53): spread-argument `fmt.Sprint*(format, args...)` for `fmt.Appendf`, benchmarks that read
  `b.N` after the loop, and `new(expr)` for non-constant values, all shipped in slice 4b. The
  remaining `newval` forms are follow-ups, below.
```

Replacement 4 of 4. Replace

```markdown
hasn't added it. If it has, mark it ENFORCED instead of writing it.
```

with

```markdown
hasn't added it. If it has, mark it ENFORCED instead of writing it.

Follow-ups (unscheduled):
- `clear(a[:])` for arrays (`clearloop`, D144).
- `newval`'s composite-literal form (`x := T{…}; f(&x)` → `&T{…}`) and `var x T; … &x` →
  `new(T)` (D143).
- `newval` misses found in slice 4b: a non-constant initializer holding a keyed composite
  literal (`x := f(T{A: 1})`), whose field keys fail condition 5's scope lookup; and
  declarations in `case` and `select` clause bodies, which are never reported.
- D132's fix candidates: `clear(m)` for maps whose key type cannot hold NaN, and `slices.Index`.
- `objident.PackageAt` for the five slice-4a rules that name `slices`, `maps` or `bytes`
  (`sliceindex`, `minmaxloop`, `reverseloop`, `deletefunc`, `appendclone`).
```

3. In `README.md` (design §12: the rule count), make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```markdown
The thirty-six tricorder rules are listed in `RULES.md` under "go-tricorder analyzers". golangci-lint
reports all of them as the linter `tricorder`, with the rule ID as a message prefix:
```

with

```markdown
The thirty-nine tricorder rules are listed in `RULES.md` under "go-tricorder analyzers".
golangci-lint reports all of them as the linter `tricorder`, with the rule ID as a message prefix:
```

4. In `docs/designs/2026-09-27-go-tricorder-design.md` (design §12: amendment notes on §6.7, §6.9 and §6.10), make these 3 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 3. Replace

```markdown

### 6.8 `nogoinctor` (§13: no goroutines in library constructors; gate S2)
```

with

```markdown

**Amended by Phase 4 D143:** a non-constant initializer whose `&x` is in the very next statement
is now reported, so "never reported" above holds only outside condition 6, and `var x = e` and
`var x T = e` are no longer ignored (`docs/designs/2026-10-14-go-tricorder-phase4-design.md` §7.3).

### 6.8 `nogoinctor` (§13: no goroutines in library constructors; gate S2)
```

Replacement 2 of 3. Replace

```markdown

### 6.10 `sprintfbytes` (modern Go 1.19: `fmt.Appendf`; D7, D32)
```

with

```markdown

**Amended by Phase 4 D142:** condition 2 is replaced by a three-part condition that allows a
`b.N` after the loop unless it bounds another loop
(`docs/designs/2026-10-14-go-tricorder-phase4-design.md` §7.2).

### 6.10 `sprintfbytes` (modern Go 1.19: `fmt.Appendf`; D7, D32)
```

Replacement 3 of 3. Replace

```markdown
  D7 and §9.1; D7 is the user's decision and governs.)
- **Test files:** checked.

```

with

```markdown
  D7 and §9.1; D7 is the user's decision and governs.)
- **Test files:** checked.

**Amended by Phase 4 D141:** a call with a spread final argument (`args...`) is reported like
any other, and form 2's message adds that `Append*(nil, …)` returns nil, not an empty slice,
when the output is empty (`docs/designs/2026-10-14-go-tricorder-phase4-design.md` §7.1).

```

5. In `docs/designs/2026-10-14-go-tricorder-phase4-design.md` (amendment notes: the carried slice-4a note on §5.2's known false positives, D138's `sessions.go:62` miscount, and the plan-gate changes to §6.2 and §7.3), make these 4 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 4. Replace

```markdown
  `IndexFunc` searches the original. Suppress with a justified nolint.
```

with

```markdown
  `IndexFunc` searches the original. Suppress with a justified nolint.

  **Amended after slice 4a:** the same false positive also applies to `for i := range s` when
  `C` reads `s[i]` (the range evaluates `s` once, but each `s[i]` re-reads it), and to a call in
  `C` that mutates `s`.
```

Replacement 2 of 4. Replace

```markdown

### 6.2 `oncefunc` (GS-74; go1.21; D139)
```

with

```markdown

  **Amended after slice 4b:** D138's skip list misfiles diyddns `store/sessions.go:62`, a field
  of a value parameter, which condition 3 reports; the measured churn is 4/2/5. The fold also
  needs an `a` with no call or receive, unless every `d` is a constant: the spec leaves a
  variable read unordered against a call, so `cmp.Or(f(), d)` may read `d` before `f` writes it.

### 6.2 `oncefunc` (GS-74; go1.21; D139)
```

Replacement 3 of 4. Replace

```markdown
  named function passed to `Do`.
```

with

```markdown
  named function passed to `Do`.

  **Amended after slice 4b:** `_test.go` files are not checked, by jacaudi's 2026-10-15 ruling after
  plan gate 2, which supersedes D151 for `oncefunc`: a test can stop inside a `Do` literal in ways
  no type shows (a closure that calls `t.Skip`, `require.New(t)` made outside the literal, a
  suite's `s.Require()`), and the `Once*` functions turn the `runtime.Goexit` that `t.Fatal` and
  `t.Skip` call into `panic(nil)`. Elsewhere, also ignored: a `Do` literal that calls
  `runtime.Goexit`, or in which any expression, a call result included, has type `*testing.T`,
  `*testing.B`, `*testing.F` or `testing.TB`, or is an interface or type parameter whose method set
  has `FailNow`, `SkipNow`, `Fatal` or `Skip` (`require.TestingT`, a `testing.TB`-constrained type
  parameter); and `init`, `main` in package `main` and generic wrappers, which no package-level
  variable can replace.
```

Replacement 4 of 4. Replace

```markdown
  untyped, so `new(e)` could be `*bool` or `*int`, not `*T`.
```

with

```markdown
  untyped, so `new(e)` could be `*bool` or `*int`, not `*T`.

  **Amended after slice 4b:** a generic function left to type inference (`var f func(int) = g`,
  or `g2[int]` of a two-parameter `g2`) is excluded too, since `new(g)` does not compile.
```

- [ ] **Step 2: Check the text.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy grep -c 'The thirty-nine tricorder rules' README.md
rtk proxy sh -c "grep -cE '^\t\t[a-z]+\.Analyzer,$' tricorder.go"
rtk proxy sh -c "grep -E '\| (GAP|PARTIAL) \| P4' RULES.md | cut -d'|' -f2"
```
Expected: `1`; then `39` (the README count matches `All()`); then no output (design §10.3, criterion 4).

- [ ] **Step 3: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

- [ ] **Step 4: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy git add docs/proposed/modern-go-guidelines.md docs/roadmap.md README.md docs/designs/2026-09-27-go-tricorder-design.md docs/designs/2026-10-14-go-tricorder-phase4-design.md
rtk proxy git commit -m "docs: slice-4b local deltas, Phase 4 done, README and amendment notes" -m "Phase 4 design §11 and §12: docs/proposed/modern-go-guidelines.md gains the three slice-4b local deltas (sync.OnceFunc, OnceValue and OnceValues; cmp.Or; slices.Collect and slices.Sorted with maps.Keys) and amends the b.Loop, fmt.Appendf and new(expr) bullets; the clear bullet now reads \"An array loop is not reported; write clear(a[:]).\" and the maps.DeleteFunc bullet is wrapped. The roadmap marks slice 4b and Phase 4 done (2026-10-15), replaces the stale Phase 1 forms bullet, and adds a Follow-ups (unscheduled) sub-list: clear(a[:]) for arrays; newval's composite-literal and var x T; &x forms; the two newval misses found in slice 4b (a keyed composite inside a non-constant initializer, and declarations in case and select bodies); D132's fix candidates; and objident.PackageAt for the five slice-4a rules that name slices, maps or bytes (sliceindex, minmaxloop, reverseloop, deletefunc, appendclone). The README counts thirty-nine rules, wrapped to 100 columns. The Phase 1 design's §6.7, §6.9 and §6.10 gain amendment notes for D143, D142 and D141, and the Phase 4 design's §5.2 known false positive gains a note that it also applies to for i := range s with s[i] in the condition, and to a call in the condition that mutates s; §6.1 notes that D138's skip list misfiles diyddns store/sessions.go:62 (a value parameter, reported per condition 3; churn 4/2/5) and the fold's call-order condition; §6.2 notes that oncefunc does not check _test.go files (jacaudi's 2026-10-15 ruling after plan gate 2, superseding D151 for oncefunc) and the runtime.Goexit, init, main and generic-wrapper ignores; §7.3 notes the generic-function exclusion. The oncefunc local delta notes that nothing is reported in _test.go files, nor for a Do literal that can stop a test, because the Once functions turn runtime.Goexit into a panic. No RULES.md row is left GAP or PARTIAL with Phase P4. No finding changes." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `docs: slice-4b local deltas, Phase 4 done, README and amendment notes`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

## Slice done criteria (design §10.3)

The controller runs these itself after Task 7's review is clean, and shows each output in the
handoff.

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4b
rtk proxy task ci
rtk proxy go test -count=1 ./analyzers/... ./internal/...
rtk proxy go test -tags e2e -count=1 ./e2e
rtk proxy go test -tags e2e -count=1 ./e2e
rtk proxy go test -tags e2e -count=1 ./e2e
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy sh -c "grep -E '\| (GAP|PARTIAL) \| P4' RULES.md | cut -d'|' -f2"
rtk proxy bin/custom-gcl config verify -c config/golangci.yml
rtk proxy task floor:check
```
Expected:
1. `task ci` exits 0 with no `task: Failed to run task` line. (After the merge into `main`,
   `finishing-a-development-branch` runs it once more on the merged result.)
2. Every package line starts `ok`.
3. Three `ok  	github.com/jacaudi/tricorder/e2e` lines.
4. `223 e2e/testdata/upstream/expected.txt`.
5. No output: every row design §9.3 assigns to Phase 4 has left `GAP | P4` and `PARTIAL | P4`.
6. `config verify` prints nothing and exits 0; `floor:check` prints ten `ok` lines.

## Parked findings

Each is recorded here with why it is not fixed in this slice; the slice handoff lists them.

| Finding | Why parked |
|---|---|
| Five slice-4a rules name `slices`, `maps` and `bytes` in messages without `objident.PackageAt` (R13) | Report-only rules: a shadowed name makes the advice less literal, never wrong code. A follow-up once a fix is offered (D132's fix candidates) |
| `newval` misses an initializer holding a keyed composite (`x := f(T{A: 1})`) and declarations inside `case`/`select` clause bodies | Present before this slice, not regressions; listed in the roadmap's follow-ups by Task 7 |
| `oncefunc` still reports a non-test helper file whose `Do` literal stops a test through a concrete wrapper (`require.New(t)`, `s.Require()`, a struct holding `t`) or a closure defined outside the literal | Outside jacaudi's 2026-10-15 ruling (test files and test-stopping values); such helpers live in `_test.go` files almost always. Suppress with `//nolint:tricorder // oncefunc: <why>` |
| `benchloop` misses a helper that reads `b.N` before the loop (R7) | §7.2 is lexical by design; detecting it needs interprocedural analysis |
| Churn totals (not per-rule counts) vary by one or two between runs on diyddns | revive's `package-naming` and `epoch-naming` are nondeterministic; tricorder counts are stable, and only those are compared |
| Slice-4a deferred minors not touched here (`~/src/github/go-tricorder/.superpowers/sdd/2026-10-14-go-tricorder-phase4a-implementation/final-review-ledger-items.md`: `Same`/`Pure` accept allocating conversions, doc wording in `exprident`/`stmtident`, the `deletefunc` map-root reassignment false positive) | The 4a final review triaged each as fine to carry; Task 3's `clearloop.go` edit only moves its shadowed-`clear` check onto `objident.PredeclaredAt` |
