# go-tricorder Phase 4, slice 4a: tooling, helpers and simple idioms — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development
> (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use
> checkbox (`- [ ]`) syntax for tracking.

**Goal:** Land slice 4a of Phase 4: the `gcl:build` toolchain-freshness fix, the two shared
helpers `internal/exprident` and `internal/stmtident`, and six report-only idiom analyzers
(`clearloop`, `sliceindex`, `minmaxloop`, `reverseloop`, `deletefunc`, `appendclone`), with the
RULES.md rows, `modern-go-guidelines` local deltas, roadmap and README text that prove them.

**Architecture:**
- **Tooling (design §8, D148).** Task 1 adds a `status:` check to `.taskfiles/go.yml`'s
  `gcl:build`, so a Go toolchain change rebuilds `bin/custom-gcl`. Every later task builds through it.
- **Helpers (design §5.0, D136).** `internal/exprident` decides whether expressions are
  effect-free and the same; `internal/stmtident` recognizes index loops and hands each rule its
  statement lists. Each helper function lands with its first consumer: Task 2 adds `Same`, `Pure`,
  `IsInt`, `IndexLoop`, `VisitIndexLoop` and `IsVar`; Task 3 adds `IsRef`, `Direct`, `AddressOf`,
  `PartOf` and `Lists`; Task 4 adds `Indexable`. `AddressOf` and `PartOf` single-source "this takes the address of a part
  of that value" for `sliceindex` and `deletefunc` (plan gate 1, principles DRY note).
- **Analyzers (design §5.1–§5.6).** Each is one `analyzers/<rule>/` package plus one line in
  `All()` (Phase 1 §4.1), gated per file with `gover.FileAtLeast(pass, f, "go1.21")`, and lands with
  its two-module analysistest data (`testdata/go121`, `testdata/go120`), its
  `e2e/testdata/current/` fixture and golden line, its RULES.md rows and the upstream-golden check
  (which stays at 223 lines). No analyzer offers a fix (D132).
- **Text (design §11, §12).** Task 8 writes the 4a local deltas into
  `docs/proposed/modern-go-guidelines.md`, marks the 4a items done on the roadmap, updates the
  README rule count and layout list, and extends the Phase 1 design's D42(1) amendment note.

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
> - Paste this plan's **Global Constraints** section verbatim, including the churn script, into
>   every builder, critic and re-review dispatch.
> - No task in this slice is `Kind: refactor` or `Kind: rewrite`, so there is no blind A/B.
> - For Task 8, also paste **Slice done criteria**. The controller runs those criteria itself after
>   Task 8's review is clean; the builder does not.
> - **The final whole-branch review (owner's standing instructions, carried from Phase 3).** In
>   addition to the usual integration review: (1) instruct the reviewer to verify every decision
>   this slice rests on (design D131–D137, D144–D151 and this plan's rulings) and every factual
>   claim in the branch against Go best practice and the Go source, with sources, and to list what
>   it could not verify; (2) vet the branch against KISS, DRY, SOLID, YAGNI and Patchbay with the
>   `ponytail:ponytail` skill loaded, with a verdict per principle.
> - At the handoff, show jacaudi the D72 text diff: run
>   `rtk proxy git -C ~/src/github/go-tricorder diff main...feat/go-tricorder-phase4a -- docs/proposed`
>   before the merge.

**Run contract:** (verbatim from the design, §14, with `<x>` = `a`; approved by jacaudi 2026-10-14)
- **Integration:** (a) merge locally into `main` when green, then remove the worktree.
- **Base branch:** `main`. 4b forks from `main` after 4a has merged (D131).
- **Remote / forge:** none (`git remote get-url origin` prints "No such remote 'origin'"), so there is no push and no PR.
- **Ownership:** github.com/jacaudi/tricorder (the intended path) is owned by the user; moot for option (a).
- **Direct push to base branch:** never.
- **Branch / worktree:** `feat/go-tricorder-phase4a` at `.worktrees/feat/go-tricorder-phase4a`.
- **Sanctioned test command:** `task ci`.
- **Sanctioned environment:** host toolchain (Go 1.27.2, task 3.53.1, git 2.50.1). There is no `.devcontainer/`.
- **New dependencies:** none.
- **Outside the worktree:** read-only churn copies of stormglass, fleet-cli and diyddns, made in the session scratchpad from the D58 commits. Never write to those repos, and never run their tasks. `~/.config/reference/` and `~/.claude/` are never written; D72 needs jacaudi's yes before any copy to `~/.config/reference/`.
- **Network:** allowed for `golangci-lint custom`, module downloads and `govulncheck`.
- **Boundaries:** 8 h wall clock per run; dispatch cap 6 × tasks + 6; 2 h without a task completing.
- **Between slices:** each run ends with its handoff (the Rulings list and the D72 text diff). jacaudi starts the 4b session.

## Global Constraints

These apply to every task. The per-task briefs repeat none of them, so read this section first.

- **Worktree.** `WT` is `~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a`.
  - Every relative path in this plan is relative to `$WT`.
  - When you create or edit a file with an editing tool, give it the absolute path under `$WT`.
  - Write only inside `$WT`. The one exception is the scratch directory
    `/tmp/go-tricorder-phase4a/`, for the churn script, the churn copies and reports, and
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
  - This slice adds no dependency anywhere. Every analysistest fixture module (`testdata/go121`,
    `testdata/go120`, the helpers' `testdata/a`) has a `go.mod` with no `require`.
- **golangci-lint.**
  - Always run `bin/custom-gcl` (golangci-lint v2.14.0 plus tricorder), never a stock
    `golangci-lint`.
  - `task go:gcl:build` rebuilds it when Go sources change, and (after Task 1) when the Go
    toolchain changes. That needs the network: it clones golangci-lint. `task ci` runs it too.
- **Commits.**
  - Every task lands as exactly one commit (design D73), plus any fix-round commits.
  - Every commit is SSH-signed through the global git config. Never pass
    `-c commit.gpgsign=false`, `--no-gpg-sign` or `--no-verify`.
  - If signing fails with "the signing agent: failed to fill whole buffer", retry once. If it fails
    again, report BLOCKED with the task's changes staged.
  - After every commit, `git cat-file -p HEAD | grep -c '^gpgsig '` must print `1`.
  - Every commit message ends with exactly this trailer line:
    `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
    This line wins over any attribution your own harness suggests; do not add a second one, and
    add no other trailer.
  - No `https://claude.ai/code/session_` link anywhere in a commit message.
- **Tests first.** Every task that changes behaviour shows its failing test before the
  implementation (TDD). Task 1 is build configuration: its test is the three `task --status`
  checks, the first of which fails before the change. Task 8 is documentation only; its Test note
  says what proves it.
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
  `test`, `floor:check` and `e2e`. Tasks 2–7 also run the self-lint once more on a fresh cache,
  and so does a fix round that changes Go code:
  `rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase4a/lint-cache.XXXXXX) bin/custom-gcl run"`,
  which must print `0 issues.`. Each block that runs it starts with
  `rtk proxy mkdir -p /tmp/go-tricorder-phase4a`, so the cache directory can always be made.
- **Churn (design D58, D149, §10.2).** The run contract's "session scratchpad" for this run is the
  fixed directory `/tmp/go-tricorder-phase4a/`, because a builder has no access to
  the planning session's scratchpad path.
  - Churn is measured only with `/tmp/go-tricorder-phase4a/churn.sh`, whose content is
    below. Before each use, write the file with an editing tool (overwrite if present); it is the
    same file every time.
  - It takes the worktree, a report directory and one or more rules, and prints one line per
    corpus: `<corpus> total=<n> <rule>=<n> …`.
  - It lints `git archive` copies at pinned commits, made under
    `/tmp/go-tricorder-phase4a/corpora/` on first use, so the corpus repos are only ever read.
  - Compare only the per-rule counts with the task's `Expected:`, never the totals.
  - Run one churn at a time: two runs with the same report directory clobber each other.

```bash
#!/usr/bin/env bash
# churn.sh WT OUT RULE [RULE...] prints, for each Phase 4 churn corpus (design D58,
# D149), the total findings and the count of each named tricorder rule, linting a
# read-only copy made with git archive at the pinned commit under
# /tmp/go-tricorder-phase4a/corpora. OUT is a directory for the JSON
# reports, so runs with different OUT directories do not clobber each other.
set -euo pipefail
wt=$1
outdir=$2
shift 2
root=/tmp/go-tricorder-phase4a/corpora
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
    cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
    rtk proxy mkdir -p /tmp/go-tricorder-phase4a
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
| `.taskfiles/go.yml` | 1 | `gcl:build`'s toolchain `status:` check (design §8, D148) |
| `internal/exprident/**` | 2, 3 | Effect-free expressions, their equality, and address-taking: `Same`, `Pure`, `IsInt` (Task 2); `IsRef`, `Direct`, `AddressOf`, `PartOf` (Task 3); `Indexable` (Task 4) |
| `internal/stmtident/**` | 2, 3 | Index loops: `IndexLoop`, `VisitIndexLoop`, `IsVar` (Task 2); statement lists: `Lists` (Task 3) |
| `analyzers/clearloop/**` | 2 | `clear(m)` / `clear(s)` loops (design §5.1) |
| `analyzers/sliceindex/**` | 3 | `slices.Index` / `IndexFunc` loops (design §5.2) |
| `analyzers/minmaxloop/**` | 4 | `slices.Max` / `Min` loops (design §5.3) |
| `analyzers/reverseloop/**` | 5 | `slices.Reverse` swap loops (design §5.4) |
| `analyzers/deletefunc/**` | 6 | `maps.DeleteFunc` loops (design §5.5) |
| `analyzers/appendclone/**` | 7 | `slices.Clone` / `bytes.Clone` appends (design §5.6) |
| `tricorder.go` | 2–7 | One import and one `All()` line per analyzer |
| `e2e/testdata/current/<rule>.go`, `e2e/testdata/current/expected.txt` | 2–7 | The `current/` fixture, firing its rule once, and its golden line |
| `RULES.md` | 2–8 | TR rows, GS-65/68/70/72/74 cells (design §9.3), and the header's decision range (Task 8) |
| `docs/proposed/modern-go-guidelines.md`, `docs/roadmap.md`, `README.md`, `docs/designs/2026-09-27-go-tricorder-design.md` | 8 | Slice-4a text (design §11, §12) |

## Plan-level rulings

These are recorded here so that no builder has to decide them. Each was made while building the
reference implementation (below); the slice handoff lists them for jacaudi. None changes what a rule
reports beyond the design's text except where the ruling says so.

1. **A third fixture module where a spelling needs it.** Design §5 and §10.1 describe two sibling
   modules (`testdata/go121`, `testdata/go120`). `for i := range len(s)` and
   `for i := range len(s)/2` do not compile below Go 1.22, so `clearloop`, `sliceindex` and
   `reverseloop` also have `testdata/go122` (module `go 1.22`) for those spellings. The gate is
   unchanged (go1.21); the extra module only holds cases a go1.21 module cannot type-check.
2. **`VisitIndexLoop` requires `exprident.Pure(s)`.** This is what makes design §5.0's test bullet
   "`range s[1:]` (not an index loop)" hold, and it rejects `range f()` (design §5.1, "a range
   expression that is not `exprident.Pure`").
3. **`Lists` also hands `fn` the clause list of a `switch` or `select` body.** Those lists hold
   only clauses, never statements a rule matches, so no rule sees a difference; the probe pins it.
4. **`sliceindex` condition 5 applies in both forms.** Design §5.2 scopes it to the index form, but
   in the value form `C` can still call `cs[i].bump()`, which mutates the real element while
   `IndexFunc` would mutate a copy. Only an address taken of `s[i]` or a part of it reached
   without a pointer (`exprident.AddressOf` and `PartOf`) rejects the loop; `local.bump()`,
   `hs[i].p.bump()` and `cs[i].bump()` on a `[]*counter` still report (IndexFunc), because the loop
   and the predicate mutate the same pointee.
5. **`Direct` and a pointer root.** Design §5.0: "the root identifier may itself have pointer type;
   only a dereference through it counts". So `po` alone is `Direct`, and `po.f` is not (the
   selector dereferences `po`). `sliceindex` therefore suggests `IndexFunc` for `x == cfg.ID` when
   `cfg` is a pointer.
6. **Messages print operands without outer parentheses.** `range (m)` reports
   `maps.DeleteFunc(m, <predicate>)`, and `(v) == (x)` reports `slices.Index(s, x)`.
7. **Integers are matched as literals only** (`exprident.IsInt`; plan gate 2, principles S1).
   Every integer a rule matches (`i := 0`, `return -1`, the seed `s[0]`, `range s[1:]`,
   `len(s)-1`, `i+1`, `len(s)/2`, `s[:0:0]`) must be written as that literal: a named constant
   (`const one = 1`) is not matched. The rewrite would bake in the constant's current value, D144's
   reason for not treating a named constant as a zero, and D133 prefers a miss. This replaces
   design §5.4's "constants are read with `exprident.IntConst`" and D136's `IntConst`, which has no
   consumer left and is not added.
8. **`deletefunc` reports maps reached through a pointer and package-level maps.** Design §5.5 asks
   for `exprident.IsRef`, not `Direct`, and excludes neither; the condition reads the map in both
   forms anyway. (diyddns `passkey.go:171` is `s.used`, through a pointer receiver.)
9. **`appendclone` reports a named nil conversion.** `append(S(nil), s...)` with `s` of named slice
   type `S` is reported as `S(nil)`: it is still a conversion of nil, and the type-identity check
   (design §5.6 condition 2) keeps the result type. `s[0:0:0]` is not the canonical `s[:0:0]` and is
   not reported (D133).
10. **Guards the type checker already guarantees were removed**, each with a code comment where it
    is not obvious (for example `appendclone`'s two-argument check: a spread `append` has exactly two
    arguments to type-check). Mutation testing showed each was unreachable.
11. **Extra ignored loop spellings** (D133): `reverseloop` ignores a two-variable loop with a
    blank and the backwards loop `for i, j := len(s)-1, 0; i > j; …`.
12. **TR Source cells** cite `modern-go-guidelines Go 1.21`, the D-numbers that shape each rule
    (D132 always; D144 and D146 for `clearloop`; D146 for `sliceindex` and `reverseloop`; D145 for
    `minmaxloop`; D137 for `appendclone`) and `Phase 4 design §5.n`, in the form of design §9.4.
13. **GS-72 between Tasks 4 and 5, and GS-74 after Task 6,** carry design §9.3's transitional cells;
    Task 5 writes GS-72's final cells.
14. **Task 1's third check** moves the binary aside and back instead of design §8's `rm` and
    rebuild: it proves the same status result without a second network build.
15. **No README or docs test checks the rule count**; Task 8's Step 2 checks it by hand.
16. **Fix rounds add commits.** Design D73's "one commit per task" is the task's own commit; a fix
    round after a critic's review adds a signed commit on top (SDD). Never amend or squash.
17. **Churn numbers in commit bodies** are the task's `Expected:` values. If the measured values
    differ, report them; the controller rules on it.
18. **`clearloop` is silent where `clear` is shadowed.** Design §5.1 does not say so, but
    suggesting `clear(m)` where `clear` names something else would be wrong advice; the check
    mirrors `newval`'s "the builtin at this position" lookup (plan gate 1, principles S2).
19. **`deletefunc` treats a pointer-receiver method call on `k` or `v`, or a part of them reached
    without a pointer, as taking its address** (`exprident.AddressOf`, `PartOf`).
    `k.norm()` with a `*K` receiver is `(&k).norm()` (Go spec, Calls), which design §5.5
    condition 4 already rejects in its explicit form; the loop would delete the mutated key, while
    `maps.DeleteFunc` deletes the original (plan gate 1, principles S1).
20. **`appendclone`'s clip form needs a constant zero high bound as well as max.**
    `append(s[:n:0], s...)` with a variable `n` compiles and panics when `n != 0`, while
    `slices.Clone` does not; it is not reported (plan gate 1, principles minor 1).
21. **Slicing an array takes its address.** `deletefunc` treats `k[:]` or `v[:]` on an array key or
    value in the condition as taking its address, and `sliceindex` rejects slicing an array that
    is `s[i]` or a part of it reached without a pointer (`fill(s[i][:])`). Design §5.2 condition 5
    and §5.5 condition 4 name pointer-receiver calls and `&`; slicing an array is the same
    mutation through an implicit `&` (Go spec, Slice expressions), and the rewrite would change
    behaviour (plan gate 1, correctness S1).

22. **Type-parameter operands may be arrays** (plan gate 2, both reviews). `exprident.AddressOf`
    treats slicing as taking the operand's address unless its underlying type is a slice, pointer
    or basic type, and `PartOf` treats an index on a type parameter as an array element, so
    `fill(s[i][:])` with `s []A`, `A ~[4]byte`, is not reported. `S ~[]byte` is also treated
    as addressable: that only adds silence (D133).
23. **`deletefunc` in files below Go 1.22** skips a condition whose function literal mentions `k`
    or `v`: before Go 1.22 the loop shares one `k` across iterations, while `maps.DeleteFunc`'s
    predicate gets a fresh one, so an escaping closure would see different values (plan gate 2,
    correctness M2). Its fixtures need a `testdata/go122` module. It also counts `for k = range …`
    inside the condition as a write (design §5.5 condition 4; gate 2 correctness S2).
24. **`minmaxloop` rejects `m = s[0]` when `m` occurs in `s`** (`m = rows[m][0]; for _, v := range
    rows[m]`): the loop reads `rows[m]` with the new `m` (plan gate 2, principles minor 2).
25. **Receivers are unaliased** in `AddressOf` (`type PT = *T; func (p PT) bump()` is a pointer
    receiver; plan gate 2, principles minor 1), as `strenumcodec` does.
26. **Messages parenthesize a dereference before an index suffix** (`exprident.Indexable`):
    `(*p)[0]`, not `*p[0]` (plan gate 2, correctness M3).

**Verified before writing.** Every file in this plan was built in a scratch clone of the branch
base, one commit per task, by test-first development. With each task applied, `task ci` passed
there, and the upstream golden stayed at 223 lines. Each analyzer's and helper's guards were
mutation-tested there (about 300 mutants by the builders, about 105 more by plan gate 1's two
reviews, about 175 more by plan gate 2's). Plan gate 1 found two guards no fixture pinned (`sliceindex`'s needle check and
`clearloop`'s `T(0)` skip) and one defect the fixtures could not see (`sliceindex` let a later
call reset a rejection); each now has fixtures that fail without the fix. The remaining survivors are equivalent (an early return, or a walk
that stops early). The plan text was
generated from those commits, and its file steps were replayed on a second clean clone: after
every task the replayed tree was identical to the reference commit for that task.

## Plan gate 1 dispositions

Plan gate 1 was two `sr-eng-review` reviews of the plan's first revision (`9c4c382`). The
correctness review replayed the plan literally on a fresh clone and ran every task's steps; the
principles review (KISS, DRY, SOLID, YAGNI, Patchbay, with the `ponytail` skill) read the built
code and mutation-tested it. Both found the same Blocking `sliceindex` defect.

| Finding | Disposition |
|---|---|
| Correctness B1: Task 1's `"…; echo status=$?"` let the outer shell expand `$?` | Fixed: single quotes, and a Global Constraints rule for `$?` |
| Correctness B2: Task 1's Replace text matched four lines as a substring | Fixed: every Replace text is now checked unique as a substring when the plan is generated |
| Correctness B3, principles B1: `sliceindex`'s `scan` let a later call or unary reset a rejection | Fixed: `ok = ok && …`; nine fixtures put a call or unary after each rejected construct |
| Correctness S1, principles S1: implicit `&` through a pointer-method call or array slicing | Fixed in `deletefunc` and `sliceindex` (rulings 19, 21) |
| Correctness S2: named `-1` (and ruling 7's named `0`) bake in a constant's value | Fixed: literal only (ruling 7) |
| Correctness S3, principles S2: unpinned guards (needle, `T(0)`, `idx = i; break`), and the mutation claim | Fixed: fixtures added; the claim above corrected |
| Principles S2: `clearVisible` not in the rulings | Fixed: ruling 18 |
| Principles minor 1: `append(s[:n:0], s...)` | Fixed: ruling 20 |
| Principles minor 2, correctness minor: `Same` asymmetric for a conversion against a call | Fixed: both sides must be a type |
| Principles minor 3: `Pure`'s and `Direct`'s doc comments over-claimed | Fixed: narrowed |
| Principles minor 4: dead `minmaxloop` key guard and `deletefunc.defOf` | Fixed: removed |
| Principles minor 5: `writes`' variadic parameter, `reverseloop.is` | Fixed; `swapsEnds` parked below |
| Principles minor 6: `clearloop` printed `(m)` | Fixed: operand unparenthesized |
| Correctness minor: `Direct` duplicated `IsRef`'s walk | Fixed: `Direct` calls `IsRef` |
| Correctness minor: commit bodies said "design 5.3", "design 5.5" | Fixed: `§` added |
| Correctness minor: D136 lists `exprident` without `Direct` | Design text only; the plan follows §5.0, which lists it |
| Principles minors 7, 8, 9 and 5 (`swapsEnds`); correctness minor on §5.2's false-positive scope | Parked below |
| Correctness minor: ruling 14 does not show a rebuild | Accepted by the reviewer; kept |

## Plan gate 2 dispositions

Plan gate 2 re-ran both reviews on revision 2 (`2a8874f`). Neither found a Blocking issue: the
correctness review replayed all eight tasks literally and every `Expected:` and slice done
criterion matched. Per the workflow the gate is passed; these findings were fixed before Task 1:

| Finding | Disposition |
|---|---|
| Principles S1: literal-only applied at 2 of 8 integer sites; `IntConst(e) == n` open-coded 6 times | Fixed: `exprident.IsInt` at every site (ruling 7) |
| Principles S2, correctness S1: type-parameter arrays got past `AddressOf`/`PartOf` | Fixed (ruling 22) |
| Principles S3, correctness M1: `PartOf`'s `sel != nil` and `sliceindex`'s root test unpinned | Fixed: probe and fixture |
| Correctness S2: `for k = range …` in the condition not a write | Fixed (ruling 23) |
| Correctness M2: Go 1.21 per-loop variables | Fixed (ruling 23) |
| Principles minor 1: alias receiver | Fixed (ruling 25) |
| Principles minor 2: `m = rows[m][0]` | Fixed (ruling 24) |
| Principles minor 5, correctness M1: dead `ptrOperand` | Fixed: removed, with a comment citing go.dev/issue/8353 |
| Correctness M3: `*p[0]` in messages | Fixed (ruling 26); the one helper is `exprident.Indexable` |
| Principles minor 6, correctness M4: package and `Pure` docs | Fixed |
| Principles minor 4: a call in `C` mutates `s[i]` before `C` reads it | Parked with minor 8 below |
| Principles minor 7: tier-B pairs (`lenOf`/`lenArg`, the delete-key check) | Parked below |
| Polish: Step 6's Expected omits the `golangci-lint custom` line; churn totals vary | Harmless; per-rule counts are compared |

## Review Focus

The five input classes most likely to reach these rules in real code that the design does not
spell out, and where each is pinned:

1. **Type aliases for map and slice types** (`type KeySet = map[string]bool`): reported like the
   aliased type, since Go 1.27 always materialises aliases. Pinned by
   `analyzers/clearloop/testdata/go121/alias.go` (Task 2) and the `indexAlias` case in
   `analyzers/sliceindex/testdata/go121/generic.go` (Task 3).
2. **Type-parameter element types in `sliceindex`** (`func f[T comparable](s []T, x T) int`):
   reported with `slices.Index`, which accepts any comparable element. Pinned by `indexT` in
   `analyzers/sliceindex/testdata/go121/generic.go` (Task 3). (`clearloop`, `minmaxloop` and
   `deletefunc` skip type-parameter maps and elements, design §5.1, §5.3, §5.5; their fixtures pin
   the skip.)
3. **Shadowed builtins** (`len`, `delete`, `append`, `max`, `min` redeclared locally): never
   matched (design §5). Pinned by the shadow fixtures of `clearloop`, `minmaxloop`, `reverseloop`,
   `deletefunc` and `appendclone`, and by `stmtident`'s probe case `shadowedLen`, which covers the
   loop matching `sliceindex` uses.
4. **Loops inside closures, nested blocks and `case`/`select` clauses**: found, because rules walk
   every statement list (`stmtident.Lists`, design §5.0) or every node. Pinned by `stmtident`'s
   `testdata/lists` probe and by each analyzer's `testdata/go121/nested.go`, which has one case in
   a `case` clause and one in a function literal (Tasks 2–7).
5. **Files below the gate**: silent. Pinned by each analyzer's `testdata/go120` module, and by
   `internal/gover`'s own tests for per-file versions.

---

### Task 1: `gcl:build` toolchain freshness (design §8, D148)

**Files:**
- Modify: `.taskfiles/go.yml`

No RULES.md row changes. Test note: this is build configuration; its test is Step 1's check, which reports up to date before the change, and Step 3's three checks after it.

- [ ] **Step 1: Show the failing check.** Under an older toolchain the current `gcl:build` still reports up to date, which is the defect (design D148).

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy task go:gcl:build
rtk proxy sh -c 'GOTOOLCHAIN=go1.27.1 task --status go:gcl:build; echo status=$?'
```
Expected: the last line is `status=0`: Task calls the binary up to date although `go env GOVERSION` is now `go1.27.1`. (`GOTOOLCHAIN=go1.27.1` downloads that toolchain on first use; the run contract allows the network.)

- [ ] **Step 2: Add the status check.**

In `.taskfiles/go.yml`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```yaml
    generates:
      - bin/custom-gcl
```

with

```yaml
    generates:
      - bin/custom-gcl
    status:
      # Rebuild when the Go toolchain changes: a binary built by an older Go silently drops
      # type-aware findings (D148).
      - test "$(go version bin/custom-gcl | cut -d' ' -f2-)" = "$(go env GOVERSION)"
```

- [ ] **Step 3: Verify the three cases (design §8).**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy task go:gcl:build
rtk proxy sh -c 'task --status go:gcl:build; echo status=$?'
rtk proxy sh -c 'GOTOOLCHAIN=go1.27.1 task --status go:gcl:build; echo status=$?'
rtk proxy mv bin/custom-gcl bin/custom-gcl.moved
rtk proxy sh -c 'task --status go:gcl:build; echo status=$?'
rtk proxy mv bin/custom-gcl.moved bin/custom-gcl
rtk proxy sh -c 'task --status go:gcl:build; echo status=$?'
```
Expected, in order: `status=0` (up to date); `task: Task "go:gcl:build" is not up-to-date` then `status=1` (older toolchain); `task: Task "go:gcl:build" is not up-to-date` then `status=1` (binary missing); `status=0` (binary back). The `mv` pair stands in for design §8's `rm` and rebuild, without a second network build.

- [ ] **Step 4: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

- [ ] **Step 5: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy git add .taskfiles/go.yml
rtk proxy git commit -m "build(task): rebuild bin/custom-gcl when the Go toolchain changes (D148)" -m "Phase 4 design §8: go:gcl:build gains a status check that the binary's Go version equals go env GOVERSION, so a toolchain upgrade rebuilds it. A binary built by an older Go silently dropped two type-aware revive findings after the 1.27.1 to 1.27.2 upgrade. With sources and status both set, Task treats the task as up to date only when both pass; a missing binary fails the check." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `build(task): rebuild bin/custom-gcl when the Go toolchain changes (D148)`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 2: `internal/exprident`, `internal/stmtident` and `clearloop` (design §5.0, §5.1, D136, D144, D146; GS-68)

**Files:**
- Create: `analyzers/clearloop/clearloop.go`, `analyzers/clearloop/clearloop_test.go`, `analyzers/clearloop/doc.go`, `analyzers/clearloop/testdata/go120/a.go`, `analyzers/clearloop/testdata/go120/go.mod`, `analyzers/clearloop/testdata/go121/a_test.go`, `analyzers/clearloop/testdata/go121/alias.go`, `analyzers/clearloop/testdata/go121/gen.go`, `analyzers/clearloop/testdata/go121/go.mod`, `analyzers/clearloop/testdata/go121/maps.go`, `analyzers/clearloop/testdata/go121/nested.go`, `analyzers/clearloop/testdata/go121/parens.go`, `analyzers/clearloop/testdata/go121/slices.go`, `analyzers/clearloop/testdata/go122/a.go`, `analyzers/clearloop/testdata/go122/go.mod`, `e2e/testdata/current/clearloop.go`, `internal/exprident/doc.go`, `internal/exprident/exprident.go`, `internal/exprident/exprident_test.go`, `internal/exprident/testdata/a/a.go`, `internal/exprident/testdata/a/go.mod`, `internal/exprident/testdata/a/other/other.go`, `internal/stmtident/doc.go`, `internal/stmtident/stmtident.go`, `internal/stmtident/stmtident_test.go`, `internal/stmtident/testdata/a/a.go`, `internal/stmtident/testdata/a/go.mod`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `tricorder.go`

**Interfaces:**
- Consumes: `scope.Files(pass *analysis.Pass, tests bool) []*ast.File` (existing; `true` here: `_test.go` files are checked, D151); `gover.FileAtLeast(pass *analysis.Pass, f *ast.File, version string) bool` (existing); `objident.Builtin(info *types.Info, call *ast.CallExpr, name string) bool` (existing).
- Produces, for Tasks 3–7:
  - `exprident.Same(info *types.Info, a, b ast.Expr) bool`, `exprident.Pure(info *types.Info, e ast.Expr) bool`, `exprident.IsInt(info *types.Info, e ast.Expr, n int64) bool` (true only for the integer literal `n`, through parentheses, with a unary minus for negative `n`);
  - `stmtident.IndexLoop` (`struct { Index, Value *ast.Ident; Slice ast.Expr; Body *ast.BlockStmt }`), `stmtident.VisitIndexLoop(info *types.Info, stmt ast.Stmt) (IndexLoop, bool)`, `stmtident.IsVar(info *types.Info, e ast.Expr, obj types.Object) bool`;
  - `clearloop.Analyzer` (name `clearloop`).

- [ ] **Step 1: Write the failing tests.** The helpers are tested in-package through a probe analyzer over `testdata/a`, as `objident` is (design §5.0). `clearloop` has three fixture modules: `testdata/go121` (every message and every Ignores bullet of design §5.1, a `_test.go` case and a generated file), `testdata/go120` (below the gate, silent) and `testdata/go122` (the `for i := range len(s)` spelling, which needs Go 1.22 to compile).

Create `analyzers/clearloop/clearloop_test.go`:

```go
package clearloop_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/clearloop"
)

func TestClearloop(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go121"), clearloop.Analyzer, "./...")
}

// TestClearloopRangeInt covers for i := range len(s), which needs Go 1.22.
func TestClearloopRangeInt(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go122"), clearloop.Analyzer, "./...")
}

func TestClearloopBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go120"), clearloop.Analyzer, "./...")
}
```

Create `analyzers/clearloop/testdata/go120/a.go`:

```go
package a

func belowGate(s []int, m map[string]int) {
	for i := range s {
		s[i] = 0
	}
	for k := range m {
		delete(m, k)
	}
}
```

Create `analyzers/clearloop/testdata/go120/go.mod`:

```
module a

go 1.20
```

Create `analyzers/clearloop/testdata/go121/a_test.go`:

```go
package a

import "testing"

func TestReset(t *testing.T) {
	s := []int{1, 2}
	for i := range s { // want `use clear\(s\)`
		s[i] = 0
	}
	m := map[int]int{1: 1}
	for k := range m { // want `use clear\(m\)`
		delete(m, k)
	}
}
```

Create `analyzers/clearloop/testdata/go121/alias.go`:

```go
package a

// KeySet and Grid are aliases: the map and slice forms see through them.
type (
	KeySet = map[string]bool
	Grid   = []int
)

func resetSet(m KeySet) {
	for k := range m { // want `^loop deletes every key of m one at a time; use clear\(m\) \(Go 1.21\)$`
		delete(m, k)
	}
}

func zeroGrid(g Grid) {
	for i := range g { // want `^loop zeroes every element of g one at a time; use clear\(g\) \(Go 1.21\)$`
		g[i] = 0
	}
}
```

Create `analyzers/clearloop/testdata/go121/gen.go`:

```go
// Code generated by hand; DO NOT EDIT.

package a

func genned(s []int, m map[string]int) {
	for i := range s {
		s[i] = 0
	}
	for k := range m {
		delete(m, k)
	}
}
```

Create `analyzers/clearloop/testdata/go121/go.mod`:

```
module a

go 1.21
```

Create `analyzers/clearloop/testdata/go121/maps.go`:

```go
package a

import "strings"

type Cache struct {
	m     map[string]int
	items []int
}

type Set map[string]struct{}

type floatKey struct{ f float64 }

type wrapped struct {
	name string
	k    [2]floatKey
}

func positives(m map[string]int, c *Cache, nested map[string]map[int]bool, set Set, ids map[int][]string) {
	for k := range m { // want `^loop deletes every key of m one at a time; use clear\(m\) \(Go 1.21\)$`
		delete(m, k)
	}
	for k := range c.m { // want `use clear\(c\.m\)`
		delete(c.m, k)
	}
	for k := range nested["x"] { // want `use clear\(nested\["x"\]\)`
		delete(nested["x"], k)
	}
	for k := range set { // want `use clear\(set\)`
		delete(set, k)
	}
	for k, _ := range ids { // want `use clear\(ids\)`
		delete(ids, k)
	}
	for k := range m { // want `use clear\(m\)`
		delete((m), k)
	}
}

func notMaps(m map[string]int, other map[string]int, c *Cache) {
	var outer string
	for outer = range m { // assigned, not defined: outer outlives the loop
		delete(m, outer)
	}
	_ = outer
	for k := range m { // deletes from a different map
		delete(other, k)
	}
	for k := range m { // deletes a different key
		delete(m, strings.ToUpper(k))
	}
	for k := range m { // more than the delete
		delete(m, k)
		c.items = append(c.items, 1)
	}
	for k := range m { // conditional
		if len(k) > 2 {
			delete(m, k)
		}
	}
	for k, v := range m { // value is read
		_ = v
		delete(m, k)
	}
	for k := range getMap() { // the range expression has an effect
		delete(getMap(), k)
	}
	for k := range m {
		delete(m, k)
		break
	}
}

func getMap() map[string]int { return nil }

func shadowed(m map[string]int) {
	delete := func(map[string]int, string) {}
	for k := range m { // delete is not the builtin
		delete(m, k)
	}
}

func shadowedClear(m map[string]int) {
	clear := 1
	_ = clear
	for k := range m { // clear is not the builtin here, so clear(m) would not compile
		delete(m, k)
	}
}

// NaN keys are never found by delete, so a delete loop leaves them in the map
// and clear removes them: key types that may hold NaN are not reported.
func nanKeys(f map[float64]int, c map[complex128]int, i map[any]bool, w map[wrapped]bool, fk map[floatKey]int, arr map[[2]float32]int) {
	for k := range f {
		delete(f, k)
	}
	for k := range c {
		delete(c, k)
	}
	for k := range i {
		delete(i, k)
	}
	for k := range w {
		delete(w, k)
	}
	for k := range fk {
		delete(fk, k)
	}
	for k := range arr {
		delete(arr, k)
	}
}

func generic[K comparable, V any](m map[K]V) {
	for k := range m { // K may be a float type
		delete(m, k)
	}
}

func genericString[M ~map[string]int](m M) {
	for k := range m { // type parameters are skipped
		delete(m, k)
	}
}

type ptrKey map[*int]bool

func pointerKeys(p ptrKey, ch map[chan int]bool, b map[bool]int, s map[string][]int) {
	for k := range p { // want `use clear\(p\)`
		delete(p, k)
	}
	for k := range ch { // want `use clear\(ch\)`
		delete(ch, k)
	}
	for k := range b { // want `use clear\(b\)`
		delete(b, k)
	}
	for k := range s { // want `use clear\(s\)`
		delete(s, k)
	}
}
```

Create `analyzers/clearloop/testdata/go121/nested.go`:

```go
package a

// Loops inside a closure and a case clause are found like any other.
func nestedClear(m map[string]int, s []int, op int) func() {
	switch op {
	case 1:
		for k := range m { // want `use clear\(m\)`
			delete(m, k)
		}
	}
	return func() {
		for i := range s { // want `use clear\(s\)`
			s[i] = 0
		}
	}
}
```

Create `analyzers/clearloop/testdata/go121/parens.go`:

```go
package a

// Operands are printed without their parentheses, as every rule does.
func parenthesised(m map[string]int, s []int) {
	for k := range (m) { // want `^loop deletes every key of m one at a time; use clear\(m\) \(Go 1.21\)$`
		delete(m, k)
	}
	for i := 0; i < len((s)); i++ { // want `^loop zeroes every element of s one at a time; use clear\(s\) \(Go 1.21\)$`
		s[i] = 0
	}
}
```

Create `analyzers/clearloop/testdata/go121/slices.go`:

```go
package a

type pair struct{ a, b int }

type grid [3]int

type Level int

const LevelUnknown Level = 0

type Dur int64

func zero() int { return 0 }

func slicePositives(ss [][]int, chans []chan int, cs []complex128, s []int, bs []byte, strs []string, bools []bool, ptrs []*pair, pairs []pair, grids []grid, durs []Dur, fs []float64, errs []error, ifaces []any, fns []func(), c *Cache, ms []map[string]int, levels []Level, hex []uint8) {
	for i := range s { // want `^loop zeroes every element of s one at a time; use clear\(s\) \(Go 1.21\)$`
		s[i] = 0
	}
	for i := range bs { // want `use clear\(bs\)`
		bs[i] = 0
	}
	for i := range strs { // want `use clear\(strs\)`
		strs[i] = ""
	}
	for i := range bools { // want `use clear\(bools\)`
		bools[i] = false
	}
	for i := range ptrs { // want `use clear\(ptrs\)`
		ptrs[i] = nil
	}
	for i := range pairs { // want `use clear\(pairs\)`
		pairs[i] = pair{}
	}
	for i := range grids { // want `use clear\(grids\)`
		grids[i] = grid{}
	}
	for i := range durs { // want `use clear\(durs\)`
		durs[i] = 0
	}
	for i := range fs { // want `use clear\(fs\)`
		fs[i] = 0.0
	}
	for i := range errs { // want `use clear\(errs\)`
		errs[i] = nil
	}
	for i := range ifaces { // want `use clear\(ifaces\)`
		ifaces[i] = nil
	}
	for i := range fns { // want `use clear\(fns\)`
		fns[i] = nil
	}
	for i := range c.items { // want `use clear\(c\.items\)`
		c.items[i] = 0
	}
	for i := 0; i < len(s); i++ { // want `use clear\(s\)`
		s[i] = 0
	}
	for i, _ := range hex { // want `use clear\(hex\)`
		hex[i] = 0x0
	}
	for i := range ss { // want `use clear\(ss\)`
		ss[i] = nil
	}
	for i := range ms { // want `use clear\(ms\)`
		ms[i] = nil
	}
	for i := range chans { // want `use clear\(chans\)`
		chans[i] = nil
	}
	for i := range cs { // want `use clear\(cs\)`
		cs[i] = 0i
	}
}

func notZero(s []int, strs []string, ifaces []any, ms []map[string]int, ss [][]int, ptrs []*pair, pairs []pair, levels []Level, other []int, x int) {
	for i := range s { // not zero
		s[i] = 1
	}
	for i := range s {
		s[i] = -1
	}
	for i := range s {
		s[i] = x
	}
	for i := range s {
		s[i] = i
	}
	for i := range s { // a call
		s[i] = zero()
	}
	for i := range strs {
		strs[i] = "x"
	}
	for i := range ifaces { // an int 0 is not the nil interface
		ifaces[i] = 0
	}
	for i := range ifaces {
		ifaces[i] = ""
	}
	for i := range ifaces { // false stored in an any is not the nil interface
		ifaces[i] = false
	}
	for i := range ifaces { // nor is an empty struct
		ifaces[i] = pair{}
	}
	for i := range s { // two assignments
		s[i], x = 0, 1
	}
	for i := range ms { // an empty map is not the nil map
		ms[i] = map[string]int{}
	}
	for i := range ss { // an empty slice is not the nil slice
		ss[i] = []int{}
	}
	for i := range ptrs {
		ptrs[i] = &pair{}
	}
	for i := range pairs { // not an empty literal
		pairs[i] = pair{a: 0}
	}
	for i := range levels { // a named constant may be re-pointed later
		levels[i] = LevelUnknown
	}
	for i := range s { // a different slice
		other[i] = 0
	}
	for i := range s {
		s[i+1] = 0
	}
	for i := range s { // more than the assignment
		s[i] = 0
		x++
	}
	for i := range s { // op-assign
		s[i] += 0
	}
	for i := range s { // conditional
		if x > 0 {
			s[i] = 0
		}
	}
	for i := range s[:3] { // range expression differs from the indexed one
		s[i] = 0
	}
	for i := range s[:3] {
		s[:3][i] = 0
	}
	var j int
	for j = range s { // assigned, not defined
		s[j] = 0
	}
	for i := 1; i < len(s); i++ { // does not start at 0
		s[i] = 0
	}
	for i := 0; i < len(s)-1; i++ { // stops early
		s[i] = 0
	}
	for i := 0; i < len(s); i += 2 { // strided
		s[i] = 0
	}
}

func arrays(arr [4]int, p *[4]int, str string, m map[int]int) {
	for i := range arr { // clear does not take arrays
		arr[i] = 0
	}
	for i := range p {
		p[i] = 0
	}
	for i := range m { // not a slice
		m[i] = 0
	}
}

func generics[S ~[]int](s S, g []int) {
	for i := range s { // type parameters are skipped
		s[i] = 0
	}
	for i := range g { // want `use clear\(g\)`
		g[i] = 0
	}
}

func getSlice() []int { return nil }

func effects() {
	for i := range getSlice() { // the range expression has an effect
		getSlice()[i] = 0
	}
}

func shadowedClearSlice(s []int) {
	clear := 1
	_ = clear
	for i := range s { // clear is not the builtin here
		s[i] = 0
	}
}

// A conversion is not a zero literal (design §5.1 Ignores).
func conversionZero(levels []Level, durs []Dur) {
	for i := range levels {
		levels[i] = Level(0)
	}
	for i := range durs {
		durs[i] = Dur(0)
	}
}
```

Create `analyzers/clearloop/testdata/go122/a.go`:

```go
package a

func rangeInt(s, other []int, arr [3]int) {
	for i := range len(s) { // want `^loop zeroes every element of s one at a time; use clear\(s\) \(Go 1.21\)$`
		s[i] = 0
	}
	for i := range len(other) { // bound of another slice
		s[i] = 0
	}
	for i := range len(arr) { // arrays are not cleared by clear
		arr[i] = 0
	}
	for i := range 10 { // a constant bound
		s[i] = 0
	}
}
```

Create `analyzers/clearloop/testdata/go122/go.mod`:

```
module a

go 1.22
```

Create `internal/exprident/exprident_test.go`:

```go
package exprident

import (
	"fmt"
	"go/ast"
	"go/constant"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportJudgements reports, at every call of the testdata's probe functions,
// what this package decides about the call's arguments: same(a, b) reports
// Same, pure(e) Pure, isint(e, n) IsInt, and the second pair(key, e) with a
// given key reports Same for the two e. analysistest checks each report.
var reportJudgements = &analysis.Analyzer{
	Name: "reportjudgements",
	Doc:  "reports what exprident decides for each probe call",
	Run: func(pass *analysis.Pass) (any, error) {
		info := pass.TypesInfo
		pairs := map[string]ast.Expr{}
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				id, ok := call.Fun.(*ast.Ident)
				if !ok {
					return true
				}
				switch id.Name {
				case "same":
					pass.Reportf(call.Pos(), "%s", verdict(Same(info, call.Args[0], call.Args[1]), "same"))
				case "pure":
					pass.Reportf(call.Pos(), "%s", verdict(Pure(info, call.Args[0]), "pure"))
				case "isint":
					n, _ := constant.Int64Val(info.Types[call.Args[1]].Value)
					pass.Reportf(call.Pos(), "%s", verdict(IsInt(info, call.Args[0], n), fmt.Sprintf("int %d", n)))
				case "pair":
					key := constant.StringVal(info.Types[call.Args[0]].Value)
					if first, ok := pairs[key]; ok {
						pass.Reportf(call.Pos(), "%s", verdict(Same(info, first, call.Args[1]), "same"))
					} else {
						pairs[key] = call.Args[1]
					}
				}
				return true
			})
		}
		return nil, nil
	},
}

func verdict(ok bool, word string) string {
	if ok {
		return word
	}
	return "not " + word
}

func TestJudgements(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportJudgements, "./...")
}
```

Create `internal/exprident/testdata/a/a.go`:

```go
package a

import "a/other"

type T struct {
	f int
	p *T
}

func (T) M() int { return 0 }

const c = 3

const typed int64 = 3

var global int

func same(a, b any)          {}
func pure(e any)             {}
func isint(e any, n int64)   {}
func pair(key string, e any) {}
func call() int              { return 0 }

func accepted(x, y int, t T, p, q *T, s, u []int, m map[string]int, b bool, arr [3]int) {
	same(x, x)               // want `^same$`
	same(x, y)               // want `^not same$`
	same((x), x)             // want `^same$`
	same(global, global)     // want `^same$`
	same(call, call)         // want `^same$`
	same(nil, nil)           // want `^same$`
	same(c, c)               // want `^same$`
	same(c, 3)               // want `^same$`
	same(c, 4)               // want `^not same$`
	same(typed, 3)           // want `^not same$`
	same(c, x)               // want `^not same$`
	same(other.C, 3)         // want `^same$`
	same(t.f, t.f)           // want `^same$`
	same(t.f, t.p.f)         // want `^not same$`
	same(p.f, p.f)           // want `^same$`
	same(other.V, other.V)   // want `^same$`
	same(other.V, other.W)   // want `^not same$`
	same(other.V, t.f)       // want `^not same$`
	same(s[x], s[x])         // want `^same$`
	same(s[x], s[y])         // want `^not same$`
	same(m["k"], m["k"])     // want `^same$`
	same(*p, *p)             // want `^same$`
	same(*p, *q)             // want `^not same$`
	same(s[x], u[x])         // want `^not same$`
	same(-x, -y)             // want `^not same$`
	same(x+y, y+y)           // want `^not same$`
	same(x+y, x+x)           // want `^not same$`
	same(int64(x), int64(y)) // want `^not same$`
	same(len(s), len(u))     // want `^not same$`
	same(t.f, t.p)           // want `^not same$`
	same(-x, -x)             // want `^same$`
	same(+x, +x)             // want `^same$`
	same(-x, +x)             // want `^not same$`
	same(!b, !b)             // want `^same$`
	same(^x, ^x)             // want `^same$`
	same(x+y, x+y)           // want `^same$`
	same(x+y, y+x)           // want `^not same$`
	same(x+y, x-y)           // want `^not same$`
	same(int64(x), int64(x)) // want `^same$`
	same(int64(x), int32(x)) // want `^not same$`
	same(len(s), len(s))     // want `^same$`
	same(cap(s), cap(s))     // want `^same$`
	same(len(s), cap(s))     // want `^not same$`
	same(len(arr), 3)        // want `^same$`
	same(x, s)               // want `^not same$`
	same(*p, p)              // want `^not same$`
	same(s[x], m)            // want `^not same$`
	same(-x, x)              // want `^not same$`
	same(x+y, x)             // want `^not same$`
	same(len(s), x)          // want `^not same$`
	same(t.f, x)             // want `^not same$`
}

func rejected(x int, t T, s []int, ch chan int) {
	same(t.M, t.M)                               // want `^not same$`
	same(&x, &x)                                 // want `^not same$`
	same(<-ch, <-ch)                             // want `^not same$`
	same(s[1:], s[1:])                           // want `^not same$`
	same(T{}, T{})                               // want `^not same$`
	same(func() {}, func() {})                   // want `^not same$`
	same(call(), call())                         // want `^not same$`
	same(other.Generic[int], other.Generic[int]) // want `^not same$`
	same(min(x, 1), min(x, 1))                   // want `^not same$`
	same(len(s), cap(s[:]))                      // want `^not same$`
}

func shadow(x int) {
	pair("shadow", x)
	{
		x := 2
		pair("shadow", x) // want `^not same$`
	}
	pair("again", x)
	pair("again", x) // want `^same$`
}

func pureAndConst(x int, s []int, arr [3]int) {
	pure(x)            // want `^pure$`
	pure(s[x])         // want `^pure$`
	pure(call())       // want `^not pure$`
	isint(3, 3)        // want `^int 3$`
	isint((3), 3)      // want `^int 3$`
	isint(0x3, 3)      // want `^int 3$`
	isint(3, 4)        // want `^not int 4$`
	isint(c, 3)        // want `^not int 3$`
	isint(len(arr), 3) // want `^not int 3$`
	isint(1+2, 3)      // want `^not int 3$`
	isint(x, 3)        // want `^not int 3$`
	isint(3.0, 3)      // want `^not int 3$`
	isint("s", 3)      // want `^not int 3$`
	isint(-1, -1)      // want `^int -1$`
	isint((-(1)), -1)  // want `^int -1$`
	isint(-1, 1)       // want `^not int 1$`
	isint(+1, -1)      // want `^not int -1$`
	isint(-c, -3)      // want `^not int -3$`
	isint(1, -1)       // want `^not int -1$`
}

// F is a func type: F(h) converts h, g(h) calls g, a variable of type F.
// Same is false in both orders.
type F func(any) any

func conversionAgainstCall(g F, h func(any) any) {
	same(F(h), g(h)) // want `^not same$`
	same(g(h), F(h)) // want `^not same$`
	same(F(h), F(h)) // want `^same$`
}
```

Create `internal/exprident/testdata/a/go.mod`:

```
module a

go 1.26
```

Create `internal/exprident/testdata/a/other/other.go`:

```go
package other

// V and W are package-level variables for qualified-member cases.
var V, W int

// C is a package-level constant.
const C = 3

// Generic is a generic function; Generic[int] indexes a function value.
func Generic[T any](T) {}
```

Create `internal/stmtident/stmtident_test.go`:

```go
package stmtident

import (
	"go/ast"
	"go/types"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportLoops reports, at every for and range statement, whether
// VisitIndexLoop recognizes it, with the index, slice and value it finds.
var reportLoops = &analysis.Analyzer{
	Name: "reportloops",
	Doc:  "reports what stmtident finds for each loop",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.ForStmt:
					pass.Reportf(n.Pos(), "%s", describe(pass.TypesInfo, n))
				case *ast.RangeStmt:
					pass.Reportf(n.Pos(), "%s", describe(pass.TypesInfo, n))
				}
				return true
			})
		}
		return nil, nil
	},
}

func describe(info *types.Info, stmt ast.Stmt) string {
	loop, ok := VisitIndexLoop(info, stmt)
	if !ok {
		return "not index loop"
	}
	desc := "index loop " + loop.Index.Name + " over " + types.ExprString(loop.Slice)
	if loop.Value != nil {
		desc += " value " + loop.Value.Name
	}
	return desc
}

func TestIndexLoops(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportLoops, "./...")
}

func TestIsVarNilObject(t *testing.T) {
	info := &types.Info{Uses: map[*ast.Ident]types.Object{}}
	if IsVar(info, ast.NewIdent("x"), nil) {
		t.Error("IsVar(info, x, nil) = true for an unresolved identifier, want false")
	}
}
```

Create `internal/stmtident/testdata/a/a.go`:

```go
package a

type T struct{ s []int }

func loops(s, t []int, arr [3]int, p *[3]int, str string, m map[int]int, x T) {
	for i := range s { // want `^index loop i over s$`
		_ = i
	}
	for i, v := range s { // want `^index loop i over s value v$`
		_, _ = i, v
	}
	for i, _ := range s { // want `^index loop i over s$`
		_ = i
	}
	for i := range len(s) { // want `^index loop i over s$`
		_ = i
	}
	for i := 0; i < len(s); i++ { // want `^index loop i over s$`
		_ = i
	}
	for i := 0; i < len(t); i++ { // want `^index loop i over t$`
		_ = i
	}
	for i := range x.s { // want `^index loop i over x.s$`
		_ = i
	}
	for i := range s { // want `^index loop i over s$`
		_ = i
	}
}

func notIndexLoops(s []int, arr [3]int, p *[3]int, str string, m map[int]int, f func() []int) {
	for i := range s[1:] { // want `^not index loop$`
		_ = i
	}
	for i := range f() { // want `^not index loop$`
		_ = i
	}
	for i := range arr { // want `^not index loop$`
		_ = i
	}
	for i := range p { // want `^not index loop$`
		_ = i
	}
	for i := range str { // want `^not index loop$`
		_ = i
	}
	for i := range m { // want `^not index loop$`
		_ = i
	}
	for _, v := range s { // want `^not index loop$`
		_ = v
	}
	for range s { // want `^not index loop$`
	}
	for i := range len(arr) { // want `^not index loop$`
		_ = i
	}
	for i := range 10 { // want `^not index loop$`
		_ = i
	}
	var i int
	for i = range s { // want `^not index loop$`
	}
	for i = 0; i < len(s); i++ { // want `^not index loop$`
	}
	for j := 0; j <= len(s); j++ { // want `^not index loop$`
		_ = j
	}
	for j := 1; j < len(s); j++ { // want `^not index loop$`
		_ = j
	}
	for j := 0; j < len(s); j += 1 { // want `^not index loop$`
		_ = j
	}
	for j := 0; j < len(s); j-- { // want `^not index loop$`
		_ = j
	}
	for j := 0; len(s) > j; j++ { // want `^not index loop$`
		_ = j
	}
	for j := 0; i < len(s); j++ { // want `^not index loop$`
		_ = j
	}
	for j := 0; j < len(s); i++ { // want `^not index loop$`
		_ = j
	}
	for j, k := 0, 0; j < len(s); j++ { // want `^not index loop$`
		_ = k
	}
	for j := 0; j < len(arr); j++ { // want `^not index loop$`
		_ = j
	}
	for j := 0; j < 3; j++ { // want `^not index loop$`
		_ = j
	}
	for j := 0; j < len(f()); j++ { // want `^not index loop$`
		_ = j
	}
	for j := 0; j < len(s); { // want `^not index loop$`
		_ = j
	}
	for j := 0; ; j++ { // want `^not index loop$`
		_ = j
	}
	for { // want `^not index loop$`
	}
}

func shadowedLen(s []int) {
	len := func([]int) int { return 0 }
	for i := 0; i < len(s); i++ { // want `^not index loop$`
		_ = i
	}
}

const zero = 0

// A named start is not the literal 0 (D144).
func namedStart(s []int) {
	for i := zero; i < len(s); i++ { // want `^not index loop$`
		_ = i
	}
}
```

Create `internal/stmtident/testdata/a/go.mod`:

```
module a

go 1.26
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy go test -count=1 ./internal/exprident ./internal/stmtident ./analyzers/clearloop
```
Expected: a failure whose output contains `no non-test Go files` (for `analyzers/clearloop`), `undefined: Same`, `undefined: VisitIndexLoop`, and three `[build failed]` lines.

- [ ] **Step 3: Implement.**

Create `analyzers/clearloop/clearloop.go`:

```go
package clearloop

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
)

const gate = "go1.21"

// Analyzer reports loops that empty a map or zero a slice one element at a time.
var Analyzer = &analysis.Analyzer{
	Name: "clearloop",
	Doc:  "reports a loop that deletes every map key or zeroes every slice element; use clear (Go 1.21)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-clearloop",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		if !gover.FileAtLeast(pass, f, gate) {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch loop := n.(type) {
			case *ast.RangeStmt:
				checkMap(pass, loop)
				checkSlice(pass, loop)
			case *ast.ForStmt:
				checkSlice(pass, loop)
			}
			return true
		})
	}
	return nil, nil
}

// checkMap reports for k := range m { delete(m, k) }. info.Defs has k only
// when the loop declares it with :=, so the IsVar check also rejects
// for k = range m. A value variable needs no check: delete(m, k) cannot use
// it, and an unused loop variable does not compile.
func checkMap(pass *analysis.Pass, loop *ast.RangeStmt) {
	info := pass.TypesInfo
	m, ok := info.TypeOf(loop.X).Underlying().(*types.Map)
	if !ok || mayHoldNaN(m.Key()) {
		return
	}
	key, _ := loop.Key.(*ast.Ident)
	call := soleCall(loop.Body)
	if call == nil || !objident.Builtin(info, call, "delete") {
		return
	}
	if !exprident.Same(info, call.Args[0], loop.X) || !stmtident.IsVar(info, call.Args[1], info.Defs[key]) || !clearVisible(pass, loop.Pos()) {
		return
	}
	x := types.ExprString(ast.Unparen(loop.X))
	pass.Reportf(loop.Pos(), "loop deletes every key of %s one at a time; use clear(%s) (Go 1.21)", x, x)
}

// checkSlice reports for i := range s { s[i] = <zero> }, and the range-over-len
// and three-clause spellings of the same loop.
func checkSlice(pass *analysis.Pass, stmt ast.Stmt) {
	info := pass.TypesInfo
	// A value variable needs no check: s[i] = <zero> cannot use it, and an
	// unused loop variable does not compile.
	loop, ok := stmtident.VisitIndexLoop(info, stmt)
	if !ok || len(loop.Body.List) != 1 {
		return
	}
	assign, ok := loop.Body.List[0].(*ast.AssignStmt)
	if !ok || assign.Tok != token.ASSIGN || len(assign.Lhs) != 1 {
		return
	}
	index, ok := ast.Unparen(assign.Lhs[0]).(*ast.IndexExpr)
	if !ok || !exprident.Same(info, index.X, loop.Slice) || !stmtident.IsVar(info, index.Index, info.Defs[loop.Index]) {
		return
	}
	if !isZero(info, assign.Rhs[0], info.TypeOf(index)) || !clearVisible(pass, stmt.Pos()) {
		return
	}
	s := types.ExprString(loop.Slice)
	pass.Reportf(stmt.Pos(), "loop zeroes every element of %s one at a time; use clear(%s) (Go 1.21)", s, s)
}

// soleCall returns the call when body is exactly one expression statement
// holding a call.
func soleCall(body *ast.BlockStmt) *ast.CallExpr {
	if len(body.List) != 1 {
		return nil
	}
	stmt, ok := body.List[0].(*ast.ExprStmt)
	if !ok {
		return nil
	}
	call, _ := stmt.X.(*ast.CallExpr)
	return call
}

// clearVisible reports whether the name clear at pos is the builtin, so the
// suggested clear(...) compiles there.
func clearVisible(pass *analysis.Pass, pos token.Pos) bool {
	_, obj := pass.Pkg.Scope().Innermost(pos).LookupParent("clear", pos)
	return obj == types.Universe.Lookup("clear")
}

// mayHoldNaN reports whether a map key of type t can be NaN (design D144):
// delete never finds a NaN key, so a delete loop leaves it behind and clear
// removes it. An interface key can hold a float dynamically.
func mayHoldNaN(t types.Type) bool {
	switch t := t.Underlying().(type) {
	case *types.Basic:
		return t.Info()&(types.IsFloat|types.IsComplex) != 0
	case *types.Struct:
		for field := range t.Fields() {
			if mayHoldNaN(field.Type()) {
				return true
			}
		}
	case *types.Array:
		return mayHoldNaN(t.Elem())
	case *types.Interface:
		return true
	}
	return false
}

// isZero reports whether e is written as the zero value of elem: a zero basic
// literal of elem's own type, false, nil for an elem that can be nil, or an
// empty composite literal of a struct or array elem. A named constant is not
// a zero (design D144): its value can be re-pointed later.
func isZero(info *types.Info, e ast.Expr, elem types.Type) bool {
	e = ast.Unparen(e)
	tv := info.Types[e]
	switch e := e.(type) {
	case *ast.BasicLit:
		return zeroConst(tv.Value) && types.Identical(tv.Type, elem)
	case *ast.Ident:
		switch info.Uses[e] {
		case types.Universe.Lookup("false"):
			return types.Identical(tv.Type, elem)
		case types.Universe.Lookup("nil"):
			return true // nil compiles only for an elem that can be nil
		}
	case *ast.CompositeLit: // any literal assignable to elem has elem's underlying type
		if len(e.Elts) > 0 {
			return false
		}
		switch elem.Underlying().(type) {
		case *types.Struct, *types.Array:
			return true
		}
	}
	return false
}

// zeroConst reports whether the value of a basic literal, a string or a
// number, is zero.
func zeroConst(v constant.Value) bool {
	if v.Kind() == constant.String {
		return constant.StringVal(v) == ""
	}
	return constant.Sign(v) == 0
}
```

Create `analyzers/clearloop/doc.go`:

```go
// Package clearloop reports a loop that deletes every key of a map or zeroes
// every element of a slice one at a time, which Go 1.21 clear does in one
// call (modern-go-guidelines; Phase 4 design §5.1).
package clearloop
```

Create `internal/exprident/doc.go`:

```go
// Package exprident decides whether expressions are effect-free and the
// same, for the idiom rules that move or merge them.
package exprident
```

Create `internal/exprident/exprident.go`:

```go
package exprident

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"github.com/jacaudi/tricorder/internal/objident"
)

// Same reports whether a and b are the same effect-free expression: the same
// syntax, with every identifier resolving to the same object. Parentheses are
// ignored. It accepts identifiers denoting a variable, a function or nil;
// constants, compared by value and identical type; field selections and
// qualified package members; indexing of a non-function value and
// dereference; the unary operators - + ! ^ and every binary operator; and
// conversions and the builtins len and cap with one argument. Every other
// call, a method value (which binds its receiver), a function literal, &, <-,
// slicing and composite literals are not the same as anything.
func Same(info *types.Info, a, b ast.Expr) bool {
	a, b = ast.Unparen(a), ast.Unparen(b)
	if va, ok := constValue(info, a); ok {
		vb, ok := constValue(info, b)
		return ok && types.Identical(info.TypeOf(a), info.TypeOf(b)) && constant.Compare(va, token.EQL, vb)
	}
	switch a := a.(type) {
	case *ast.Ident:
		b, ok := b.(*ast.Ident)
		return ok && sameObject(info, a, b)
	case *ast.SelectorExpr:
		b, ok := b.(*ast.SelectorExpr)
		return ok && sameSelector(info, a, b)
	case *ast.CallExpr:
		b, ok := b.(*ast.CallExpr)
		return ok && sameCall(info, a, b)
	}
	return sameOperation(info, a, b)
}

// sameOperation compares two indexings, dereferences or operator expressions.
func sameOperation(info *types.Info, a, b ast.Expr) bool {
	switch a := a.(type) {
	case *ast.IndexExpr:
		b, ok := b.(*ast.IndexExpr)
		return ok && Same(info, a.X, b.X) && Same(info, a.Index, b.Index)
	case *ast.StarExpr:
		b, ok := b.(*ast.StarExpr)
		return ok && Same(info, a.X, b.X)
	case *ast.UnaryExpr:
		b, ok := b.(*ast.UnaryExpr)
		return ok && a.Op == b.Op && pureUnary(a.Op) && Same(info, a.X, b.X)
	case *ast.BinaryExpr:
		b, ok := b.(*ast.BinaryExpr)
		return ok && a.Op == b.Op && Same(info, a.X, b.X) && Same(info, a.Y, b.Y)
	}
	return false
}

// Pure reports whether e is an effect-free expression Same understands, so
// evaluating it twice gives the same value unless something writes to its
// operands in between: an assignment, a write through another pointer to the
// same variable (*q = 1 changes *p), a map store (m[k] = v), or another
// goroutine changing len or cap of a channel.
func Pure(info *types.Info, e ast.Expr) bool { return Same(info, e, e) }

// IsInt reports whether e, through parentheses, is written as the integer
// literal n, with a unary minus when n is negative. A named constant or a
// constant expression is not n: its value can be re-pointed later, and the
// rewrite would bake in the current one (D144).
func IsInt(info *types.Info, e ast.Expr, n int64) bool {
	e = ast.Unparen(e)
	want := constant.MakeInt64(n)
	if n < 0 {
		neg, ok := e.(*ast.UnaryExpr)
		if !ok || neg.Op != token.SUB {
			return false
		}
		e, want = ast.Unparen(neg.X), constant.UnaryOp(token.SUB, want, 0)
	}
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.INT {
		return false
	}
	v, ok := constValue(info, lit)
	return ok && constant.Compare(v, token.EQL, want)
}

func constValue(info *types.Info, e ast.Expr) (constant.Value, bool) {
	v := info.Types[e].Value
	return v, v != nil
}

func pureUnary(op token.Token) bool {
	return op == token.SUB || op == token.ADD || op == token.NOT || op == token.XOR
}

// sameObject reports whether a and b denote the same variable, function or nil.
func sameObject(info *types.Info, a, b *ast.Ident) bool {
	obj := info.Uses[a]
	if obj != info.Uses[b] {
		return false
	}
	switch obj.(type) {
	case *types.Var, *types.Func, *types.Nil:
		return true
	}
	return false
}

// sameSelector compares two field selections field by field, or two
// qualified package members by object.
func sameSelector(info *types.Info, a, b *ast.SelectorExpr) bool {
	sa, sb := info.Selections[a], info.Selections[b]
	if sa == nil && sb == nil { // two qualified identifiers, pkg.Name
		return sameObject(info, a.Sel, b.Sel)
	}
	if sa == nil || sb == nil || sa.Kind() != types.FieldVal || sa.Obj() != sb.Obj() {
		return false
	}
	return Same(info, a.X, b.X)
}

// sameCall compares two conversions, or two calls of the builtin len or cap.
// Each takes exactly one argument, or the package would not type-check. A
// generic instantiation f[T] is an index whose operand is a type, never the
// same as anything, so indexing never matches a function value either.
func sameCall(info *types.Info, a, b *ast.CallExpr) bool {
	if ta, tb := info.Types[a.Fun], info.Types[b.Fun]; ta.IsType() {
		return tb.IsType() && types.Identical(ta.Type, tb.Type) && Same(info, a.Args[0], b.Args[0])
	}
	for _, name := range []string{"len", "cap"} {
		if objident.Builtin(info, a, name) && objident.Builtin(info, b, name) {
			return Same(info, a.Args[0], b.Args[0])
		}
	}
	return false
}
```

Create `internal/stmtident/doc.go`:

```go
// Package stmtident recognizes statement shapes the idiom rules share: loops
// over every index of a slice, and statement lists.
package stmtident
```

Create `internal/stmtident/stmtident.go`:

```go
package stmtident

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/objident"
)

// IndexLoop is a loop that visits every index of Slice from 0 upward.
type IndexLoop struct {
	Index *ast.Ident // the index variable the loop declares
	Value *ast.Ident // the element variable of for i, v := range s; nil when absent or blank
	Slice ast.Expr   // s, without parentheses
	Body  *ast.BlockStmt
}

// VisitIndexLoop recognizes, for an effect-free expression s (exprident.Pure)
// whose underlying type is a slice:
//
//	for i := range s        (and for i, v := range s)
//	for i := range len(s)
//	for i := 0; i < len(s); i++
//
// The loop must declare its variables with :=, and len must be the builtin.
// VisitIndexLoop does not look at the body.
func VisitIndexLoop(info *types.Info, stmt ast.Stmt) (IndexLoop, bool) {
	switch loop := stmt.(type) {
	case *ast.RangeStmt:
		return visitRange(info, loop)
	case *ast.ForStmt:
		return visitFor(info, loop)
	}
	return IndexLoop{}, false
}

func visitRange(info *types.Info, loop *ast.RangeStmt) (IndexLoop, bool) {
	key, ok := loop.Key.(*ast.Ident)
	if !ok || key.Name == "_" || loop.Tok != token.DEFINE {
		return IndexLoop{}, false
	}
	var val *ast.Ident
	if v, _ := loop.Value.(*ast.Ident); v != nil && v.Name != "_" {
		val = v
	}
	x := ast.Unparen(loop.X)
	if s, ok := lenArg(info, x); ok {
		return IndexLoop{key, nil, s, loop.Body}, true
	}
	if isSlice(info, x) {
		return IndexLoop{key, val, x, loop.Body}, true
	}
	return IndexLoop{}, false
}

func visitFor(info *types.Info, loop *ast.ForStmt) (IndexLoop, bool) {
	init, ok := loop.Init.(*ast.AssignStmt)
	if !ok || len(init.Lhs) != 1 {
		return IndexLoop{}, false
	}
	// info.Defs has i only when the loop declares it with :=, so the IsVar
	// checks below also reject for i = 0; ...
	i, _ := init.Lhs[0].(*ast.Ident)
	obj := info.Defs[i]
	if !exprident.IsInt(info, init.Rhs[0], 0) {
		return IndexLoop{}, false
	}
	cond, ok := loop.Cond.(*ast.BinaryExpr)
	if !ok || cond.Op != token.LSS || !IsVar(info, cond.X, obj) {
		return IndexLoop{}, false
	}
	s, ok := lenArg(info, ast.Unparen(cond.Y))
	post, isInc := loop.Post.(*ast.IncDecStmt)
	if !ok || !isInc || post.Tok != token.INC || !IsVar(info, post.X, obj) {
		return IndexLoop{}, false
	}
	return IndexLoop{i, nil, s, loop.Body}, true
}

// IsVar reports whether e, through parentheses, is an identifier denoting obj.
func IsVar(info *types.Info, e ast.Expr, obj types.Object) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)
	return ok && obj != nil && info.Uses[id] == obj
}

// lenArg returns s when e is the builtin len(s) of a slice s.
func lenArg(info *types.Info, e ast.Expr) (ast.Expr, bool) {
	call, ok := e.(*ast.CallExpr)
	if !ok || !objident.Builtin(info, call, "len") {
		return nil, false
	}
	s := ast.Unparen(call.Args[0])
	return s, isSlice(info, s)
}

// isSlice reports whether e is effect-free and its underlying type is a slice.
func isSlice(info *types.Info, e ast.Expr) bool {
	_, ok := info.TypeOf(e).Underlying().(*types.Slice)
	return ok && exprident.Pure(info, e)
}
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy go test -count=1 ./internal/exprident ./internal/stmtident ./analyzers/clearloop
```
Expected: `ok  	github.com/jacaudi/tricorder/internal/exprident`, `ok  	github.com/jacaudi/tricorder/internal/stmtident`, `ok  	github.com/jacaudi/tricorder/analyzers/clearloop` (one line per package).

- [ ] **Step 5: Register it, and add its `current/` fixture, golden line and RULES.md rows.**

Create `e2e/testdata/current/clearloop.go`:

```go
package fixture

// Reset empties m; clearloop wants clear(m).
func Reset(m map[string]int) {
	for k := range m {
		delete(m, k)
	}
}
```

Line 5 is the `for` loop; it fires `clearloop` only.

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-chandir"></a>TR-chandir | Bidirectional channel parameter used in one direction → `chan<-` / `<-chan` | go-standards §13; Google best practices #channel-direction; design §6.3 | tricorder `chandir` | ENFORCED | P1 |
```

with

```markdown
| <a id="tr-chandir"></a>TR-chandir | Bidirectional channel parameter used in one direction → `chan<-` / `<-chan` | go-standards §13; Google best practices #channel-direction; design §6.3 | tricorder `chandir` | ENFORCED | P1 |
| <a id="tr-clearloop"></a>TR-clearloop | Loop that deletes every key of a map or zeroes every element of a slice → `clear` (no auto-fix) | modern-go-guidelines Go 1.21; D132, D144, D146; Phase 4 design §5.1 | tricorder `clearloop` | ENFORCED | P4 |
```

Replacement 2 of 2. Replace

```markdown
| GS-68 | `clear` | modern-go-guidelines Go 1.21 | — | GAP | P4 |
```

with

```markdown
| GS-68 | `clear` | modern-go-guidelines Go 1.21 | tricorder `clearloop` — missing: arrays (`clear(a[:])`, unscheduled); maps with NaN-capable keys (declined, D144) | PARTIAL | unscheduled |
```

Replace the whole of `e2e/testdata/current/expected.txt` with:

```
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
optionstyle: optionstyle.go:9
persistflag: persistflag.go:7
secretfield: secretfield.go:6
sprintfbytes: gated.go:11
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
	"github.com/jacaudi/tricorder/analyzers/chandir"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/chandir"
	"github.com/jacaudi/tricorder/analyzers/clearloop"
```

Replacement 2 of 2. Replace

```go
		chandir.Analyzer,
```

with

```go
		chandir.Analyzer,
		clearloop.Analyzer,
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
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
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy mkdir -p /tmp/go-tricorder-phase4a
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase4a/lint-cache.XXXXXX) bin/custom-gcl run"
```
Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy bash /tmp/go-tricorder-phase4a/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a /tmp/go-tricorder-phase4a/churn-out clearloop
```
Expected: `stormglass … clearloop=0`, `fleet-cli … clearloop=0`, `diyddns … clearloop=0` (design §4.1).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy git add RULES.md analyzers/clearloop analyzers/clearloop/clearloop.go analyzers/clearloop/clearloop_test.go analyzers/clearloop/doc.go e2e/testdata/current/clearloop.go e2e/testdata/current/expected.txt internal/exprident internal/exprident/doc.go internal/exprident/exprident.go internal/exprident/exprident_test.go internal/stmtident internal/stmtident/doc.go internal/stmtident/stmtident.go internal/stmtident/stmtident_test.go tricorder.go
rtk proxy git commit -m "feat(clearloop): report loops that delete every map key or zero every slice element" -m "Phase 4 design §5.0, §5.1, D132-D134, D136, D144, D146: a for k := range m { delete(m, k) } loop, or an index loop whose only statement is s[i] = <zero>, is reported at the for keyword with clear(m) or clear(s) (Go 1.21, no fix). Index loops are range s, range len(s) and the three-clause for i := 0; i < len(s); i++. A zero is a zero basic literal of the element's own type, false, nil, or an empty struct or array literal; a named constant is not (D144). Maps whose key can hold NaN (float, complex, interface and type-parameter keys, and structs or arrays containing them) are skipped, as are arrays, type parameters, a range expression with an effect, and a clear the code shadows." -m "Two helpers land with clearloop. internal/exprident: Same and Pure, effect-free expression equality, and IsInt, which matches an integer written as a literal (a named constant is not, D144). internal/stmtident: IndexLoop, VisitIndexLoop and IsVar. VisitIndexLoop requires an effect-free slice operand (exprident.Pure), so range s[1:] is not an index loop. Each has an analysistest probe test. The range len(s) spelling is tested in a third, go1.22 module, because range over an int needs Go 1.22." -m "The current/ fixture adds clearloop.go:5. The upstream golden stays at 223 lines. Churn: stormglass 0, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(clearloop): report loops that delete every map key or zero every slice element`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 3: `exprident.IsRef`, `Direct`, `AddressOf`, `PartOf`, `stmtident.Lists` and `sliceindex` (design §5.0, §5.2, D146; GS-70)

**Files:**
- Create: `analyzers/sliceindex/doc.go`, `analyzers/sliceindex/sliceindex.go`, `analyzers/sliceindex/sliceindex_test.go`, `analyzers/sliceindex/testdata/go120/a.go`, `analyzers/sliceindex/testdata/go120/go.mod`, `analyzers/sliceindex/testdata/go121/a.go`, `analyzers/sliceindex/testdata/go121/a_test.go`, `analyzers/sliceindex/testdata/go121/gen.go`, `analyzers/sliceindex/testdata/go121/generic.go`, `analyzers/sliceindex/testdata/go121/go.mod`, `analyzers/sliceindex/testdata/go121/needles.go`, `analyzers/sliceindex/testdata/go121/neg.go`, `analyzers/sliceindex/testdata/go121/nested.go`, `analyzers/sliceindex/testdata/go122/a.go`, `analyzers/sliceindex/testdata/go122/go.mod`, `e2e/testdata/current/sliceindex.go`, `internal/exprident/testdata/a/addr.go`, `internal/exprident/testdata/a/refs.go`, `internal/stmtident/testdata/lists/go.mod`, `internal/stmtident/testdata/lists/lists.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `internal/exprident/doc.go`, `internal/exprident/exprident.go`, `internal/exprident/exprident_test.go`, `internal/stmtident/stmtident.go`, `internal/stmtident/stmtident_test.go`, `tricorder.go`

**Interfaces:**
- Consumes: Task 2's `exprident.Same`, `exprident.Pure`, `stmtident.VisitIndexLoop`, `stmtident.IsVar`; `objident.Builtin` (existing).
- Produces, for Tasks 4–7:
  - `exprident.IsRef(e ast.Expr) bool`, `exprident.Direct(info *types.Info, e ast.Expr) bool`;
  - `exprident.AddressOf(info *types.Info, n ast.Node) ast.Expr` (the operand whose address `n` takes: `&x`, a pointer-receiver method on a non-pointer `x`, or slicing an array `x`; nil otherwise) and `exprident.PartOf(info *types.Info, e ast.Expr, root func(ast.Expr) bool) bool` (whether `e` is a root, or a field or array element reached from one without a pointer dereference);
  - `stmtident.Lists(root ast.Node, fn func(list []ast.Stmt))`;
  - `sliceindex.Analyzer` (name `sliceindex`).

- [ ] **Step 1: Write the failing tests.** Task 2's probe tests gain `IsRef`, `Direct`, `AddressOf`, `PartOf` and `Lists` cases (`Lists` has its own fixture module, `testdata/lists`). `sliceindex` has the same three fixture modules as `clearloop`.

In `internal/exprident/exprident_test.go`, make these 4 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 4. Replace

```go
	"go/constant"
```

with

```go
	"go/constant"
	"go/types"
```

Replacement 2 of 4. Replace

```go
// Same, pure(e) Pure, isint(e, n) IsInt, and the second pair(key, e) with a
// given key reports Same for the two e. analysistest checks each report.
```

with

```go
// Same, pure(e) Pure, isint(e, n) IsInt, ref(e) IsRef and Direct, addr(e)
// AddressOf, part(root, e) PartOf with root as the root, and the
// second pair(key, e) with a given key reports Same for the two e.
// analysistest checks each report.
```

Replacement 3 of 4. Replace

```go
					pass.Reportf(call.Pos(), "%s", verdict(IsInt(info, call.Args[0], n), fmt.Sprintf("int %d", n)))
```

with

```go
					pass.Reportf(call.Pos(), "%s", verdict(IsInt(info, call.Args[0], n), fmt.Sprintf("int %d", n)))
				case "ref":
					pass.Reportf(call.Pos(), "%s", refVerdict(info, call.Args[0]))
				case "addr":
					if x := AddressOf(info, call.Args[0]); x != nil {
						pass.Reportf(call.Pos(), "address of %s", types.ExprString(x))
					} else {
						pass.Reportf(call.Pos(), "no address")
					}
				case "part":
					root := call.Args[0]
					isRoot := func(e ast.Expr) bool { return Same(info, e, root) }
					pass.Reportf(call.Pos(), "%s", verdict(PartOf(info, call.Args[1], isRoot), "part"))
```

Replacement 4 of 4. Replace

```go

func verdict(ok bool, word string) string {
```

with

```go

// refVerdict asks IsRef and Direct separately, so a Direct that accepted a
// non-reference would show as "not ref, direct".
func refVerdict(info *types.Info, e ast.Expr) string {
	ref, direct := IsRef(e), Direct(info, e)
	switch {
	case !ref && direct:
		return "not ref, direct"
	case !ref:
		return "not ref"
	case direct:
		return "ref direct"
	}
	return "ref indirect"
}

func verdict(ok bool, word string) string {
```

In `internal/stmtident/stmtident_test.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```go
	}
}
```

with

```go
	}
}

// reportLists reports, at the first statement of every non-empty list Lists
// finds, the length of the list.
var reportLists = &analysis.Analyzer{
	Name: "reportlists",
	Doc:  "reports each statement list stmtident.Lists finds",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			Lists(f, func(list []ast.Stmt) {
				if len(list) > 0 {
					pass.Reportf(list[0].Pos(), "list of %d", len(list))
				}
			})
		}
		return nil, nil
	},
}

func TestLists(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "lists"), reportLists, "./...")
}
```

Create `analyzers/sliceindex/sliceindex_test.go`:

```go
package sliceindex_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/sliceindex"
)

func TestSliceindex(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go121"), sliceindex.Analyzer, "./...")
}

// TestSliceindexRangeInt covers for i := range len(s), which needs Go 1.22.
func TestSliceindexRangeInt(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go122"), sliceindex.Analyzer, "./...")
}

func TestSliceindexBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go120"), sliceindex.Analyzer, "./...")
}
```

Create `analyzers/sliceindex/testdata/go120/a.go`:

```go
package a

func belowGate(s []string, x string) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return -1
}
```

Create `analyzers/sliceindex/testdata/go120/go.mod`:

```
module a

go 1.20
```

Create `analyzers/sliceindex/testdata/go121/a.go`:

```go
package a

import (
	"errors"
	"strings"
)

type item struct {
	ID   int
	Name string
}

type Names []string

type Registry struct {
	items []item
	names Names
}

func isShort(s string) bool { return len(s) < 3 }

func next() string { return "" }

var errNotFound = errors.New("not found")

const notFound = -1

func indexForms(s []string, x string, fs []float64, f float64, bs [][]byte) int {
	for i, v := range s { // want `^loop returns the index of the first element of s equal to x, or -1; use slices\.Index\(s, x\) \(Go 1\.21\)$`
		if v == x {
			return i
		}
	}
	return -1
}

func reversed(s []string, x string) int {
	for i, v := range s { // want `use slices\.Index\(s, x\)`
		if x == v {
			return i
		}
	}
	return -1
}

func indexed(s []string, x string) int {
	for i := range s { // want `use slices\.Index\(s, x\)`
		if s[i] == x {
			return i
		}
	}
	return -1
}

func parenthesised(s []string, x string) int {
	for i, v := range s { // want `use slices\.Index\(s, x\)`
		if (v) == (x) {
			return i
		}
	}
	return -1
}

func threeClause(s []string, x string) int {
	for i := 0; i < len(s); i++ { // want `use slices\.Index\(s, x\)`
		if s[i] == x {
			return i
		}
	}
	return -1
}

func (r *Registry) fieldSlice(x string) int {
	for i, v := range r.names { // want `use slices\.Index\(r\.names, x\)`
		if v == x {
			return i
		}
	}
	return -1
}

func literalNeedle(s []string, ns []int) (int, int) {
	var a, b int
	a = func() int {
		for i, v := range s { // want `use slices\.Index\(s, "go"\)`
			if v == "go" {
				return i
			}
		}
		return -1
	}()
	b = func() int {
		for i, v := range ns { // want `use slices\.Index\(ns, 42\)`
			if v == 42 {
				return i
			}
		}
		return (-1)
	}()
	return a, b
}

// Floats are fine: slices.Index compares with ==, so NaN never matches in
// either form.
func floats(fs []float64, f float64) int {
	for i, v := range fs { // want `use slices\.Index\(fs, f\)`
		if v == f {
			return i
		}
	}
	return -1
}

func comparableStructs(s []item, x item) int {
	for i, v := range s { // want `use slices\.Index\(s, x\)`
		if v == x {
			return i
		}
	}
	return -1
}

func interfaces(s []any, x any, errs []error) int {
	for i, v := range s { // want `use slices\.Index\(s, x\)`
		if v == x {
			return i
		}
	}
	return -1
}

func nested(s []string, x string, ok bool) int {
	if ok {
		for i, v := range s { // want `use slices\.Index\(s, x\)`
			if v == x {
				return i
			}
		}
		return -1
	}
	switch {
	case !ok:
		for i, v := range s { // want `use slices\.Index\(s, x\)`
			if v == x {
				return i
			}
		}
		return -1
	}
	return 0
}

func predicates(items []item, names []string, ns []int, id int, prefix string) (int, int, int, int, int) {
	var a, b, c, d, e int
	a = func() int {
		for i, v := range items { // want `^loop returns the index of the first element of items that matches, or -1; use slices\.IndexFunc\(items, <predicate>\) \(Go 1\.21\)$`
			if v.ID == id {
				return i
			}
		}
		return -1
	}()
	b = func() int {
		for i := range items { // want `use slices\.IndexFunc\(items, <predicate>\)`
			if items[i].Name == prefix && items[i].ID > id {
				return i
			}
		}
		return -1
	}()
	c = func() int {
		for i, v := range names { // want `use slices\.IndexFunc\(names, <predicate>\)`
			if strings.HasPrefix(v, prefix) {
				return i
			}
		}
		return -1
	}()
	d = func() int {
		for i, v := range ns { // want `use slices\.IndexFunc\(ns, <predicate>\)`
			if v > 3 {
				return i
			}
		}
		return -1
	}()
	e = func() int {
		for i, v := range names { // want `use slices\.IndexFunc\(names, <predicate>\)`
			if isShort(v) {
				return i
			}
		}
		return -1
	}()
	return a, b, c, d, e
}

// The needle is not slices.Index material when its type differs from the
// element type, when it is evaluated per element (a call), or when the
// element type is not comparable: the predicate form still applies.
func predicateFallbacks(anys []any, x string, strs []string, funcs []func(), maps []map[string]int) (int, int, int, int) {
	var a, b, c, d int
	a = func() int {
		for i, v := range anys { // want `use slices\.IndexFunc\(anys, <predicate>\)`
			if v == x {
				return i
			}
		}
		return -1
	}()
	b = func() int {
		for i, v := range strs { // want `use slices\.IndexFunc\(strs, <predicate>\)`
			if v == next() {
				return i
			}
		}
		return -1
	}()
	c = func() int {
		for i, v := range funcs { // want `use slices\.IndexFunc\(funcs, <predicate>\)`
			if v == nil {
				return i
			}
		}
		return -1
	}()
	d = func() int {
		for i, v := range maps { // want `use slices\.IndexFunc\(maps, <predicate>\)`
			if v == nil {
				return i
			}
		}
		return -1
	}()
	return a, b, c, d
}

type counter struct{ n int }

func (c *counter) bump() bool { c.n++; return c.n > 2 }

func (c counter) big() bool { return c.n > 2 }

// A method call with a pointer receiver on a value-form element mutates the
// loop's copy in the loop and the predicate's copy in slices.IndexFunc alike.
func valueFormPointerMethod(cs []counter) int {
	for i, v := range cs { // want `use slices\.IndexFunc\(cs, <predicate>\)`
		if v.bump() {
			return i
		}
	}
	return -1
}

func valueFormPointerElements(cs []*counter) int {
	for i := range cs { // want `use slices\.IndexFunc\(cs, <predicate>\)`
		if cs[i].bump() {
			return i
		}
	}
	return -1
}

func indexFormValueMethod(cs []counter) int {
	for i := range cs { // want `use slices\.IndexFunc\(cs, <predicate>\)`
		if cs[i].big() {
			return i
		}
	}
	return -1
}

type holder struct{ p *counter }

// A pointer method on a value that is not part of the element mutates the
// same variable in the loop and in the predicate.
func pointerMethodOutsideElement(cs []counter, local counter, hs []holder) (int, int) {
	var a, b int
	a = func() int {
		for i := range cs { // want `use slices\.IndexFunc\(cs, <predicate>\)`
			if cs[i].n > 0 && local.bump() {
				return i
			}
		}
		return -1
	}()
	b = func() int {
		for i := range hs { // want `use slices\.IndexFunc\(hs, <predicate>\)`
			if hs[i].p.bump() {
				return i
			}
		}
		return -1
	}()
	return a, b
}

func parenthesisedElement(s []string, x string) int {
	for i := range s { // want `use slices\.Index\(s, x\)`
		if (s[i]) == x {
			return i
		}
	}
	return -1
}

type task struct {
	done func() bool
	g    *group
}

// A func field is not a method, and a pointer method on a value reached
// through a pointer field mutates the shared value in both forms.
func callsThroughFields(ts []task) (int, int) {
	var a, b int
	a = func() int {
		for i := range ts { // want `use slices\.IndexFunc\(ts, <predicate>\)`
			if ts[i].done() {
				return i
			}
		}
		return -1
	}()
	b = func() int {
		for i := range ts { // want `use slices\.IndexFunc\(ts, <predicate>\)`
			if ts[i].g.inner.bump() {
				return i
			}
		}
		return -1
	}()
	return a, b
}

// The element on both sides of == is no needle: v is out of scope at the call.
func elementBothSides(s []int) int {
	for i, v := range s { // want `use slices.IndexFunc\(s, <predicate>\)`
		if s[i] == v {
			return i
		}
	}
	return -1
}

// The element compared with itself is no needle.
func selfCompare(s []int) int {
	for i, v := range s { // want `use slices.IndexFunc\(s, <predicate>\)`
		if v == v {
			return i
		}
	}
	return -1
}

// Slicing a copy of the element (the value variable) or an element reached
// through a pointer changes nothing the predicate does not also change.
func slicedCopy(s [][4]byte, ps []*[4]byte) (int, int) {
	a := func() int {
		for i, v := range s { // want `use slices.IndexFunc\(s, <predicate>\)`
			if fill(v[:]) {
				return i
			}
		}
		return -1
	}()
	b := func() int {
		for i := range ps { // want `use slices.IndexFunc\(ps, <predicate>\)`
			if fill(ps[i][:]) {
				return i
			}
		}
		return -1
	}()
	return a, b
}

// A pointer method on a pointer element takes no address of the element: the
// loop and the predicate mutate the same pointee.
func pointerElements(cs []*counter) int {
	for i := range cs { // want `use slices.IndexFunc\(cs, <predicate>\)`
		if cs[i].bump() {
			return i
		}
	}
	return -1
}

// A pointer method on another slice's element takes no address of s[i].
func otherSliceMethod(cs, others []counter, x int) int {
	for i := range cs { // want `use slices.IndexFunc\(cs, <predicate>\)`
		if cs[i].n == x && others[0].bump() {
			return i
		}
	}
	return -1
}
```

Create `analyzers/sliceindex/testdata/go121/a_test.go`:

```go
package a

import "testing"

func TestIndex(t *testing.T) {
	s := []string{"a"}
	idx := func() int {
		for i, v := range s { // want `use slices\.Index\(s, "a"\)`
			if v == "a" {
				return i
			}
		}
		return -1
	}()
	_ = idx
}
```

Create `analyzers/sliceindex/testdata/go121/gen.go`:

```go
// Code generated by hand; DO NOT EDIT.

package a

func genned(s []string, x string) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return -1
}
```

Create `analyzers/sliceindex/testdata/go121/generic.go`:

```go
package a

// NameList is an alias; T is a type parameter. slices.Index accepts both:
// its element type only has to be comparable.
type NameList = []string

func indexT[T comparable](s []T, x T) int {
	for i, v := range s { // want `^loop returns the index of the first element of s equal to x, or -1; use slices.Index\(s, x\) \(Go 1.21\)$`
		if v == x {
			return i
		}
	}
	return -1
}

func indexAlias(s NameList, x string) int {
	for i, v := range s { // want `use slices.Index\(s, x\)`
		if v == x {
			return i
		}
	}
	return -1
}
```

Create `analyzers/sliceindex/testdata/go121/go.mod`:

```
module a

go 1.21
```

Create `analyzers/sliceindex/testdata/go121/needles.go`:

```go
package a

type Config struct {
	Name string
	Item *item
	item
}

type ptrWrap struct {
	*item
}

var defaultName = "x"

// slices.Index evaluates its needle before the search, where the loop
// evaluates it only for a non-empty slice: a needle that can panic takes the
// IndexFunc message (design §5.2, gate B1).
func directNeedles(s []string, ids []int, cfg Config, pcfg *Config) (int, int, int, int) {
	var a, b, c, d int
	a = func() int {
		for i, v := range s { // want `use slices\.Index\(s, cfg\.Name\)`
			if v == cfg.Name {
				return i
			}
		}
		return -1
	}()
	b = func() int {
		for i, v := range s { // want `use slices\.Index\(s, defaultName\)`
			if v == defaultName {
				return i
			}
		}
		return -1
	}()
	c = func() int {
		for i, v := range s { // want `use slices\.Index\(s, "a" \+ "b"\)`
			if v == "a"+"b" {
				return i
			}
		}
		return -1
	}()
	d = func() int {
		for i, v := range ids { // want `use slices\.IndexFunc\(ids, <predicate>\)`
			if v == pcfg.Item.ID {
				return i
			}
		}
		return -1
	}()
	return a, b, c, d
}

func panickyNeedles(s []string, ids []int, o *item, m map[int]string, k int, p, q int, w ptrWrap, cfg Config) (int, int, int, int, int) {
	var a, b, c, d, e int
	a = func() int {
		for i, v := range s { // want `use slices\.IndexFunc\(s, <predicate>\)`
			if v == o.Name {
				return i
			}
		}
		return -1
	}()
	b = func() int {
		for i, v := range s { // want `use slices\.IndexFunc\(s, <predicate>\)`
			if v == m[k] {
				return i
			}
		}
		return -1
	}()
	c = func() int {
		for i, v := range ids { // want `use slices\.IndexFunc\(ids, <predicate>\)`
			if v == p/q {
				return i
			}
		}
		return -1
	}()
	d = func() int {
		for i, v := range ids { // want `use slices\.IndexFunc\(ids, <predicate>\)`
			if v == w.ID {
				return i
			}
		}
		return -1
	}()
	e = func() int {
		for i, v := range ids { // want `use slices\.IndexFunc\(ids, <predicate>\)`
			if v == cfg.Item.ID {
				return i
			}
		}
		return -1
	}()
	return a, b, c, d, e
}
```

Create `analyzers/sliceindex/testdata/go121/neg.go`:

```go
package a

func notFollowedByMinusOne(s []string, x string) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return len(s)
}

func otherNotFound(s []string, x string) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return -2
}

func statementBetween(s []string, x string) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	println("missing")
	return -1
}

func noReturnAfter(s []string, x string) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	panic("missing")
}

func twoResults(s []string, x string) (int, bool) {
	for i, v := range s {
		if v == x {
			return i, true
		}
	}
	return -1, false
}

func twoResultsErr(s []string, x string) (int, error) {
	for i, v := range s {
		if v == x {
			return i, nil
		}
	}
	return -1, errNotFound
}

func returnsElement(s []int, x int) int {
	for _, v := range s {
		if v == x {
			return v
		}
	}
	return -1
}

func returnsOffset(s []int, x int) int {
	for i, v := range s {
		if v == x {
			return i + 1
		}
	}
	return -1
}

func condUsesIndex(s []int, x int) int {
	for i, v := range s {
		if v == x && i > 0 {
			return i
		}
	}
	return -1
}

func condIgnoresElement(s []int, ok bool) int {
	for i := range s {
		if ok {
			return i
		}
	}
	return -1
}

func condUsesOtherSlice(s, other []int, x int) int {
	for i := range s {
		if other[i] == x {
			return i
		}
	}
	return -1
}

func needleUsesIndex(s []int) int {
	for i := range s {
		if s[i] == s[i+1] {
			return i
		}
	}
	return -1
}

func extraStatement(s []int, x int) int {
	n := 0
	for i, v := range s {
		if v == x {
			n++
			return i
		}
	}
	return -1
}

func extraStatementAfterIf(s []int, x int) int {
	for i, v := range s {
		if v == x {
			return i
		}
		x++
	}
	return -1
}

func withElse(s []int, x int) int {
	for i, v := range s {
		if v == x {
			return i
		} else {
			continue
		}
	}
	return -1
}

func withInit(s []int, x int) int {
	n := 0
	for i, v := range s {
		if n++; v == x {
			return i
		}
	}
	return -1
}

func notSlices(m map[string]int, str string, arr [3]int, p *[3]int, ch chan int, x int) int {
	for i, v := range arr {
		if v == x {
			return i
		}
	}
	return -1
}

func overString(str string, x rune) int {
	for i, c := range str {
		if c == x {
			return i
		}
	}
	return -1
}

func overMap(m map[int]int, x int) int {
	for i, v := range m {
		if v == x {
			return i
		}
	}
	return -1
}

func assignedIndex(s []int, x int) int {
	var i int
	var v int
	for i, v = range s {
		if v == x {
			return i
		}
	}
	return -1
}

func funcLitInCondition(s []int, x int) int {
	for i, v := range s {
		if func() bool { return v == x }() {
			return i
		}
	}
	return -1
}

func addressInCondition(s []int, keep func(*int) bool) int {
	for i, v := range s {
		if keep(&v) {
			return i
		}
	}
	return -1
}

func receiveInCondition(s []int, ch chan int) int {
	for i, v := range s {
		if v == <-ch {
			return i
		}
	}
	return -1
}

func labelled(s []int, x int) int {
outer:
	for i, v := range s {
		if v == x {
			return i
		}
	}
	_ = 0
	goto outer
}

func shadowedLoopVar(s []int, x int) int {
	for i, v := range s {
		i := i + 1
		if v == x {
			return i
		}
	}
	return -1
}

func containsForm(s []int, x int) bool {
	for _, v := range s {
		if v == x {
			return true
		}
	}
	return false
}

func blankKey(s []int, x int) int {
	for _, v := range s {
		if v == x {
			return 0
		}
	}
	return -1
}

func threeClauseOffset(s []int, x int) int {
	for i := 1; i < len(s); i++ {
		if s[i] == x {
			return i
		}
	}
	return -1
}

func threeClauseStride(s []int, x int) int {
	for i := 0; i < len(s); i += 2 {
		if s[i] == x {
			return i
		}
	}
	return -1
}

func threeClauseShorter(s []int, x int) int {
	for i := 0; i < len(s)-1; i++ {
		if s[i] == x {
			return i
		}
	}
	return -1
}

// s[i].bump() takes the address of the element in the slice and mutates it;
// the predicate of slices.IndexFunc would mutate a copy.
func indexFormPointerMethod(cs []counter) int {
	for i := range cs {
		if cs[i].bump() {
			return i
		}
	}
	return -1
}

type group struct{ inner counter }

func indexFormNestedPointerMethod(gs []group) int {
	for i := range gs {
		if gs[i].inner.bump() {
			return i
		}
	}
	return -1
}

type grid struct{ cells [2]counter }

func indexFormArrayPointerMethod(gs []grid) int {
	for i := range gs {
		if gs[i].cells[0].bump() {
			return i
		}
	}
	return -1
}

// In the value form, a pointer method on s[i] still mutates the slice element.
func valueFormElementPointerMethod(cs []counter) int {
	for i, v := range cs {
		if v.n > 0 && cs[i].bump() {
			return i
		}
	}
	return -1
}

func bareReturnInLoop(s []int, x int) (idx int) {
	for i := range s {
		if s[i] == x {
			return
		}
	}
	return -1
}

func bareReturnAfterLoop(s []int, x int) (idx int) {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return
}

func unreachableAfterReturn(s []int, x int) int {
	for i, v := range s {
		if v == x {
			return i
			x++
		}
	}
	return -1
}

func parenthesisedPointerMethod(cs []counter) int {
	for i := range cs {
		if (cs[i]).bump() {
			return i
		}
	}
	return -1
}

// A forbidden node before a call in the condition still rejects the loop.

func check(int) bool { return true }

func keepCounter(*counter) bool { return true }

func indexBeforeCall(s []int) int {
	for i, v := range s {
		if i > 0 && check(v) {
			return i
		}
	}
	return -1
}

func addressBeforeCall(s []counter) int {
	for i := range s {
		if keepCounter(&s[i]) && check(s[i].n) {
			return i
		}
	}
	return -1
}

func pointerMethodBeforeCall(s []counter) int {
	for i := range s {
		if s[i].bump() && check(s[i].n) {
			return i
		}
	}
	return -1
}

func funcLitBeforeCall(s []int) int {
	for i, v := range s {
		if func() bool { return true }() && check(v) {
			return i
		}
	}
	return -1
}

// A named not-found constant is not -1 for good: the rewrite would bake in
// its current value (D144).
func namedNotFound(s []int, x int) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return notFound
}

const one = 1

func plusOne(s []int, x int) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return +1
}

func minusNamedOne(s []int, x int) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return -one
}

// A rejected construct followed by a call or unary operator still rejects
// the loop.

func later() bool { return true }

func eqLater(a, b int, _ bool) bool { return a == b }

func keepLater(*int, bool) bool { return true }

func fill([]byte) bool { return true }

func indexBeforeTrailingCall(s, want []int) int {
	for i, v := range s {
		if eqLater(v, want[i], later()) {
			return i
		}
	}
	return -1
}

func addressWithTrailingCall(s []int) int {
	for i := range s {
		if s[i] > 0 && keepLater(&s[i], later()) {
			return i
		}
	}
	return -1
}

func pointerMethodThenOr(cs []counter) int {
	for i := range cs {
		if cs[i].n > 0 && cs[i].bump() || later() {
			return i
		}
	}
	return -1
}

func capturingFuncLitThenCall(s []int) int {
	for i, v := range s {
		if func() bool { return i > v }() && later() {
			return i
		}
	}
	return -1
}

func receiveThenNot(s []int, ch chan int, b bool) int {
	for i, v := range s {
		if v == <-ch || !b {
			return i
		}
	}
	return -1
}

// Slicing an array element takes its address: fill mutates the slice
// element in the loop and a copy in the predicate.

type block struct{ data [4]byte }

func slicedArrayElement(s [][4]byte) int {
	for i := range s {
		if fill(s[i][:]) {
			return i
		}
	}
	return -1
}

func slicedArrayField(s []block) int {
	for i := range s {
		if fill(s[i].data[:]) {
			return i
		}
	}
	return -1
}

// The assignment-and-break form is not matched (design §5.2 Ignores).
func breakForm(s []int, x int) int {
	idx := -1
	for i, v := range s {
		if v == x {
			idx = i
			break
		}
	}
	return idx
}

func pairLater(int, []byte) bool { return true }

func indexBeforeSlice(s [][4]byte) int {
	for i, v := range s {
		if pairLater(i, v[:]) {
			return i
		}
	}
	return -1
}

// A type-parameter element may be an array: slicing it takes its address.
func typeParamArray[A ~[4]byte](s []A) int {
	for i := range s {
		if fill(s[i][:]) {
			return i
		}
	}
	return -1
}

// A pointer receiver spelled through an alias still takes the element's
// address.
type tally struct{ n int }

type tallyPtr = *tally

func (t tallyPtr) bump() bool { t.n++; return t.n > 2 }

func aliasReceiver(s []tally) int {
	for i := range s {
		if s[i].bump() {
			return i
		}
	}
	return -1
}
```

Create `analyzers/sliceindex/testdata/go121/nested.go`:

```go
package a

// Loops inside a case clause and a closure are found like any other.
func nestedIndex(s []string, x string, op int) int {
	switch op {
	case 1:
		for i, v := range s { // want `use slices.Index\(s, x\)`
			if v == x {
				return i
			}
		}
		return -1
	}
	find := func() int {
		for i, v := range s { // want `use slices.Index\(s, x\)`
			if v == x {
				return i
			}
		}
		return -1
	}
	return find()
}
```

Create `analyzers/sliceindex/testdata/go122/a.go`:

```go
package a

func rangeInt(s []string, x string) int {
	for i := range len(s) { // want `use slices\.Index\(s, x\)`
		if s[i] == x {
			return i
		}
	}
	return -1
}

func rangeIntPredicate(s []string, x string) int {
	for i := range len(s) { // want `use slices\.IndexFunc\(s, <predicate>\)`
		if len(s[i]) > len(x) {
			return i
		}
	}
	return -1
}

func rangeConstant(s []string, x string) int {
	for i := range 3 {
		if s[i] == x {
			return i
		}
	}
	return -1
}
```

Create `analyzers/sliceindex/testdata/go122/go.mod`:

```
module a

go 1.22
```

Create `internal/exprident/testdata/a/addr.go`:

```go
package a

import "a/other"

type Val struct {
	n   int
	arr [2]int
	in  Inner
	ptr *Inner
	fn  func()
}

func (v *Val) Ptr() int  { return 0 }
func (v Val) Plain() int { return 0 }
func (i *Inner) Bump()   {}

type Embeds struct{ *Inner }

func addr(e any)       {}
func part(root, e any) {}

func addresses(v Val, pv *Val, a [3]int, pa *[3]int, s []int, e Embeds, ch chan int) {
	addr(&v)         // want `^address of v$`
	addr(&v.n)       // want `^address of v\.n$`
	addr(-v.n)       // want `^no address$`
	addr(<-ch)       // want `^no address$`
	addr(v.Ptr)      // want `^address of v$`
	addr(v.in.Bump)  // want `^address of v\.in$`
	addr(v.Plain)    // want `^no address$`
	addr(pv.Ptr)     // want `^no address$`
	addr(v.ptr.Bump) // want `^no address$`
	addr(e.Bump)     // want `^no address$`
	addr(a[:])       // want `^address of a$`
	addr(v.arr[1:])  // want `^address of v\.arr$`
	addr(pa[:])      // want `^no address$`
	addr(s[1:])      // want `^no address$`
	addr(v)          // want `^no address$`
	addr(v.fn)       // want `^no address$`
}

func parts(v Val, pv *Val, a [3]int, s []int, x int) {
	part(v, v)         // want `^part$`
	part(v, (v))       // want `^part$`
	part(v, (v.n))     // want `^part$`
	part(v, v.n)       // want `^part$`
	part(v, v.in.n)    // want `^part$`
	part(v, v.arr[1])  // want `^part$`
	part(v, v.arr[x])  // want `^part$`
	part(v, v.ptr.n)   // want `^not part$`
	part(pv, pv.n)     // want `^not part$`
	part(a, a[0])      // want `^part$`
	part(s, s[0])      // want `^not part$`
	part(v, x)         // want `^not part$`
	part(v.in, v.in.n) // want `^part$`
	part(v.in, v.n)    // want `^not part$`
}

// Counter's pointer receiver is spelled through an alias.
type Counter struct{ n int }

type CounterPtr = *Counter

func (c CounterPtr) Inc() {}

// A type parameter may be an array: slicing one, or indexing one, counts.
func generic[A ~[4]byte, S ~[]byte](a A, s S, str string, c Counter, pc *Counter, x int) {
	addr(a[:])       // want `^address of a$`
	addr(s[:])       // want `^address of s$`
	addr(str[1:])    // want `^no address$`
	addr(c.Inc)      // want `^address of c$`
	addr(pc.Inc)     // want `^no address$`
	part(a, a[x])    // want `^part$`
	part(x, other.V) // want `^not part$`
}
```

Create `internal/exprident/testdata/a/refs.go`:

```go
package a

import "a/other"

type Inner struct{ n int }

type Outer struct {
	Inner
	val Inner
	ptr *Inner
}

type Wrap struct {
	*Inner
}

func ref(e any) {}

func refs(x int, o Outer, po *Outer, w Wrap, s []int, p *int) {
	ref(x)           // want `^ref direct$`
	ref((x))         // want `^ref direct$`
	ref(other.V)     // want `^ref direct$`
	ref(o.val)       // want `^ref direct$`
	ref(o.val.n)     // want `^ref direct$`
	ref((o).val.n)   // want `^ref direct$`
	ref(o.n)         // want `^ref direct$`
	ref(po)          // want `^ref direct$`
	ref(po.val)      // want `^ref indirect$`
	ref(po.val.n)    // want `^ref indirect$`
	ref(o.ptr)       // want `^ref direct$`
	ref(o.ptr.n)     // want `^ref indirect$`
	ref(w.n)         // want `^ref indirect$`
	ref(w.Inner)     // want `^ref direct$`
	ref(call())      // want `^not ref$`
	ref(s[0])        // want `^not ref$`
	ref(s[1:])       // want `^not ref$`
	ref(*p)          // want `^not ref$`
	ref(int64(x))    // want `^not ref$`
	ref(o.ptr.n + 1) // want `^not ref$`
	ref(s[0:1][0])   // want `^not ref$`
	ref(Outer{}.val) // want `^not ref$`
}
```

Create `internal/stmtident/testdata/lists/go.mod`:

```
module a

go 1.26
```

Create `internal/stmtident/testdata/lists/lists.go`:

```go
package lists

func f(x int) {
	_ = x // want `^list of 4$`
	if x > 0 {
		_ = x // want `^list of 1$`
	}
	{
		_ = x // want `^list of 2$`
		_ = x
	}
	// The list of a switch body holds its case clauses.
	switch x {
	case 1: // want `^list of 2$`
		_ = x // want `^list of 1$`
	default:
		_ = x // want `^list of 2$`
		_ = x
	}
}

func g(ch chan int) {
	// The list of a select body holds its comm clauses.
	select { // want `^list of 4$`
	case v := <-ch: // want `^list of 1$`
		_ = v // want `^list of 1$`
	}
	fn := func() {
		_ = 1 // want `^list of 1$`
	}
	_ = fn
	for range ch {
		_ = 2 // want `^list of 1$`
	}
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy go test -count=1 ./internal/exprident ./internal/stmtident ./analyzers/sliceindex
```
Expected: a failure whose output contains `no non-test Go files` (for `analyzers/sliceindex`), `undefined: IsRef`, `undefined: Lists`, and three `[build failed]` lines.

- [ ] **Step 3: Implement.**

In `internal/exprident/doc.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```go
// Package exprident decides whether expressions are effect-free and the
// same, for the idiom rules that move or merge them.
```

with

```go
// Package exprident judges expressions for the idiom rules that move, merge or
// rewrite them: whether an expression is effect-free and the same as another,
// whether it is a reference that dereferences no pointer, whether it is
// written as a given integer literal, which operand's address it takes, and
// whether it is a part of a variable reached without a pointer.
```

In `internal/exprident/exprident.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 2. Replace

```go
func Pure(info *types.Info, e ast.Expr) bool { return Same(info, e, e) }
```

with

```go
func Pure(info *types.Info, e ast.Expr) bool { return Same(info, e, e) }

// AddressOf returns the operand whose address n takes, explicitly or
// implicitly, or nil when n takes none: x in &x; x in x.m, a method value or
// call whose pointer receiver takes &x from a non-pointer x (x.m() is
// (&x).m()); and x in x[i:j] unless x is a slice, a pointer or a string, so an
// array or a type parameter (which may be an array) counts. A method reached
// through a pointer, or called on a pointer, takes no address of x.
func AddressOf(info *types.Info, n ast.Node) ast.Expr {
	switch n := n.(type) {
	case *ast.UnaryExpr:
		if n.Op == token.AND {
			return n.X
		}
	case *ast.SelectorExpr:
		if addressedReceiver(info, n) {
			return n.X
		}
	case *ast.SliceExpr:
		switch info.TypeOf(n.X).Underlying().(type) {
		case *types.Slice, *types.Pointer, *types.Basic:
		default:
			return n.X
		}
	}
	return nil
}

// addressedReceiver reports whether sel selects a pointer-receiver method on
// an operand that is not itself a pointer, so selecting it takes the operand's
// address. The receiver type may be an alias of a pointer (type PT = *T).
func addressedReceiver(info *types.Info, sel *ast.SelectorExpr) bool {
	method := info.Selections[sel]
	// Indirect is also true for a pointer x itself (go.dev/issue/8353), so a
	// pointer operand needs no separate check.
	if method == nil || method.Kind() != types.MethodVal || method.Indirect() {
		return false
	}
	fn, _ := method.Obj().(*types.Func)
	_, ptrRecv := types.Unalias(fn.Signature().Recv().Type()).(*types.Pointer)
	return ptrRecv
}

// PartOf reports whether e, through parentheses, is a root, as root reports
// it, or a field or array element of a part reached without a pointer
// dereference: writing to e, or taking its address, changes the root. An
// element of a type parameter counts, since the type parameter may be an
// array.
func PartOf(info *types.Info, e ast.Expr, root func(ast.Expr) bool) bool {
	e = ast.Unparen(e)
	if root(e) {
		return true
	}
	switch e := e.(type) {
	case *ast.SelectorExpr:
		sel := info.Selections[e]
		return sel != nil && !sel.Indirect() && PartOf(info, e.X, root)
	case *ast.IndexExpr:
		t := info.TypeOf(e.X)
		_, isArray := t.Underlying().(*types.Array)
		_, isParam := types.Unalias(t).(*types.TypeParam)
		return (isArray || isParam) && PartOf(info, e.X, root)
	}
	return false
}
```

Replacement 2 of 2. Replace

```go
		}
	}
	return false
}
```

with

```go
		}
	}
	return false
}

// IsRef reports whether e, through parentheses, is an identifier or a chain
// of selectors rooted in one (a, a.b.c, pkg.V): no call, index, slice,
// dereference or conversion.
func IsRef(e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		return true
	case *ast.SelectorExpr:
		return IsRef(e.X)
	}
	return false
}

// Direct reports whether e is IsRef and no selector in its chain dereferences
// a pointer, explicitly or implicitly through an embedded pointer field. The
// root identifier may itself be a pointer; only a dereference through it
// counts. Evaluating a Direct e that selects only fields never panics; a
// method value on a nil interface (r.Read) still does.
func Direct(info *types.Info, e ast.Expr) bool {
	if !IsRef(e) {
		return false
	}
	for {
		sel, ok := ast.Unparen(e).(*ast.SelectorExpr)
		if !ok {
			return true // the root identifier
		}
		if s := info.Selections[sel]; s != nil && s.Indirect() { // nil for a qualified identifier, pkg.V
			return false
		}
		e = sel.X
	}
}
```

In `internal/stmtident/stmtident.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```go
	return ok && exprident.Pure(info, e)
}
```

with

```go
	return ok && exprident.Pure(info, e)
}

// Lists calls fn once for every statement list under root: the body of a
// block, a case clause or a select clause, nested lists included. The list of
// a switch or select body holds its clauses.
func Lists(root ast.Node, fn func(list []ast.Stmt)) {
	ast.Inspect(root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BlockStmt:
			fn(n.List)
		case *ast.CaseClause:
			fn(n.Body)
		case *ast.CommClause:
			fn(n.Body)
		}
		return true
	})
}
```

Create `analyzers/sliceindex/doc.go`:

```go
// Package sliceindex reports a loop that returns the index of the first
// matching element of a slice, or -1, which Go 1.21 slices.Index and
// slices.IndexFunc replace (modern-go-guidelines; Phase 4 design §5.2).
package sliceindex
```

Create `analyzers/sliceindex/sliceindex.go`:

```go
package sliceindex

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
)

const gate = "go1.21"

// Analyzer reports a search loop that returns the index of the first match, or -1.
var Analyzer = &analysis.Analyzer{
	Name: "sliceindex",
	Doc:  "reports a loop that returns the index of the first matching slice element, or -1; use slices.Index or slices.IndexFunc (Go 1.21)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-sliceindex",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		if !gover.FileAtLeast(pass, f, gate) {
			continue
		}
		stmtident.Lists(f, func(list []ast.Stmt) {
			for j := range len(list) - 1 {
				check(pass, list[j], list[j+1])
			}
		})
	}
	return nil, nil
}

// check reports stmt when it is a search loop and next is return -1.
func check(pass *analysis.Pass, stmt, next ast.Stmt) {
	info := pass.TypesInfo
	loop, ok := stmtident.VisitIndexLoop(info, stmt)
	if !ok || !returnsMinusOne(info, next) {
		return
	}
	cond, ok := foundCondition(info, loop)
	if !ok {
		return
	}
	if refs, ok := scan(info, loop, cond); !ok || refs == 0 {
		return
	}
	s := types.ExprString(loop.Slice)
	if x, ok := needle(info, loop, cond); ok {
		pass.Reportf(stmt.Pos(), "loop returns the index of the first element of %s equal to %s, or -1; use slices.Index(%s, %s) (Go 1.21)", s, types.ExprString(x), s, types.ExprString(x))
		return
	}
	pass.Reportf(stmt.Pos(), "loop returns the index of the first element of %s that matches, or -1; use slices.IndexFunc(%s, <predicate>) (Go 1.21)", s, s)
}

// returnsMinusOne reports whether stmt returns the literal -1 alone, so the
// enclosing function has exactly one result.
func returnsMinusOne(info *types.Info, stmt ast.Stmt) bool {
	ret, ok := stmt.(*ast.ReturnStmt)
	return ok && len(ret.Results) == 1 && exprident.IsInt(info, ret.Results[0], -1)
}

// foundCondition returns C when the loop body is exactly if C { return i }.
func foundCondition(info *types.Info, loop stmtident.IndexLoop) (ast.Expr, bool) {
	if len(loop.Body.List) != 1 {
		return nil, false
	}
	stmt, ok := loop.Body.List[0].(*ast.IfStmt)
	if !ok || stmt.Init != nil || stmt.Else != nil || len(stmt.Body.List) != 1 {
		return nil, false
	}
	ret, ok := stmt.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 || !stmtident.IsVar(info, ret.Results[0], info.Defs[loop.Index]) {
		return nil, false
	}
	return stmt.Cond, true
}

// scan counts the references in e to the current element: the value variable
// or s[i]. ok is false when e uses the index any other way, contains a
// function literal, & or <-, or takes the element's address implicitly, by a
// pointer-method call or by slicing an array in it.
func scan(info *types.Info, loop stmtident.IndexLoop, e ast.Expr) (refs int, ok bool) {
	ok = true
	index := info.Defs[loop.Index]
	var value types.Object
	if loop.Value != nil {
		value = info.Defs[loop.Value]
	}
	ast.Inspect(e, func(n ast.Node) bool {
		if rejects(info, loop, n) {
			ok = false
		}
		switch n := n.(type) {
		case *ast.IndexExpr:
			if isIndexed(info, loop, n) {
				refs++
				return false
			}
		case *ast.Ident:
			switch obj := info.Uses[n]; {
			case obj == index:
				ok = false
			case value != nil && obj == value:
				refs++
			}
		}
		return ok
	})
	return refs, ok
}

// rejects reports whether n bars the rewrite: a function literal, & or <-,
// or an implicit address of the element (a pointer-method value or call, or
// slicing an array in it), which the loop takes of the slice element and the
// IndexFunc predicate of a copy. scan only ever clears ok, so a later node
// cannot undo it.
func rejects(info *types.Info, loop stmtident.IndexLoop, n ast.Node) bool {
	switch n := n.(type) {
	case *ast.FuncLit:
		return true
	case *ast.UnaryExpr:
		return n.Op == token.AND || n.Op == token.ARROW
	}
	x := exprident.AddressOf(info, n)
	return x != nil && exprident.PartOf(info, x, func(e ast.Expr) bool {
		index, ok := e.(*ast.IndexExpr)
		return ok && isIndexed(info, loop, index)
	})
}

// needle returns x when cond is elem == x or x == elem and slices.Index can
// take x: x does not involve the element, has the element type, and cannot
// panic when evaluated before the search (a constant, or a reference that
// dereferences no pointer, design §5.2).
func needle(info *types.Info, loop stmtident.IndexLoop, cond ast.Expr) (ast.Expr, bool) {
	eq, ok := cond.(*ast.BinaryExpr)
	if !ok || eq.Op != token.EQL {
		return nil, false
	}
	for _, pair := range [][2]ast.Expr{{eq.X, eq.Y}, {eq.Y, eq.X}} {
		elem, x := pair[0], ast.Unparen(pair[1])
		if !isElem(info, loop, elem) {
			continue
		}
		if refs, _ := scan(info, loop, x); refs != 0 { // the scan of cond already passed
			continue
		}
		safe := info.Types[x].Value != nil || exprident.Direct(info, x)
		if safe && types.Identical(info.TypeOf(elem), info.TypeOf(x)) {
			return x, true
		}
	}
	return nil, false
}

// isElem reports whether e is exactly the current element.
func isElem(info *types.Info, loop stmtident.IndexLoop, e ast.Expr) bool {
	e = ast.Unparen(e)
	if stmtident.IsVar(info, e, info.Defs[loop.Value]) { // false when there is no value variable
		return true
	}
	index, ok := e.(*ast.IndexExpr)
	return ok && isIndexed(info, loop, index)
}

// isIndexed reports whether e is s[i].
func isIndexed(info *types.Info, loop stmtident.IndexLoop, e *ast.IndexExpr) bool {
	return exprident.Same(info, e.X, loop.Slice) && stmtident.IsVar(info, e.Index, info.Defs[loop.Index])
}
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy go test -count=1 ./internal/exprident ./internal/stmtident ./analyzers/sliceindex
```
Expected: `ok  	github.com/jacaudi/tricorder/internal/exprident`, `ok  	github.com/jacaudi/tricorder/internal/stmtident`, `ok  	github.com/jacaudi/tricorder/analyzers/sliceindex` (one line per package).

- [ ] **Step 5: Register it, and add its `current/` fixture, golden line and RULES.md rows.**

Create `e2e/testdata/current/sliceindex.go`:

```go
package fixture

// Find returns the index of name in names; sliceindex wants slices.Index.
func Find(names []string, name string) int {
	for i, n := range names {
		if n == name {
			return i
		}
	}
	return -1
}
```

Line 5 is the `for` loop; it fires `sliceindex` only.

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-secretfield"></a>TR-secretfield | `Secret` in an unexported field of a struct without `Format`/`LogValue`; `%p` on a string `Secret`; secret-named plain field in a `mapstructure` config struct | go-standards §15.2; D40, D60; Phase 3 design §5.5 | tricorder `secretfield` | ENFORCED | P3 |
```

with

```markdown
| <a id="tr-secretfield"></a>TR-secretfield | `Secret` in an unexported field of a struct without `Format`/`LogValue`; `%p` on a string `Secret`; secret-named plain field in a `mapstructure` config struct | go-standards §15.2; D40, D60; Phase 3 design §5.5 | tricorder `secretfield` | ENFORCED | P3 |
| <a id="tr-sliceindex"></a>TR-sliceindex | Loop that returns the index of the first matching slice element, or -1 → `slices.Index` / `slices.IndexFunc` (no auto-fix) | modern-go-guidelines Go 1.21; D132, D146; Phase 4 design §5.2 | tricorder `sliceindex` | ENFORCED | P4 |
```

Replacement 2 of 2. Replace

```markdown
| GS-70 | `slices.Index` / `IndexFunc` | modern-go-guidelines Go 1.21 | — | GAP | P4 |
```

with

```markdown
| GS-70 | `slices.Index` / `IndexFunc` | modern-go-guidelines Go 1.21 | tricorder `sliceindex` | ENFORCED | P4 |
```

Replace the whole of `e2e/testdata/current/expected.txt` with:

```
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
optionstyle: optionstyle.go:9
persistflag: persistflag.go:7
secretfield: secretfield.go:6
sliceindex: sliceindex.go:5
sprintfbytes: gated.go:11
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
	"github.com/jacaudi/tricorder/analyzers/secretfield"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/secretfield"
	"github.com/jacaudi/tricorder/analyzers/sliceindex"
```

Replacement 2 of 2. Replace

```go
		secretfield.Analyzer,
```

with

```go
		secretfield.Analyzer,
		sliceindex.Analyzer,
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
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
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy mkdir -p /tmp/go-tricorder-phase4a
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase4a/lint-cache.XXXXXX) bin/custom-gcl run"
```
Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy bash /tmp/go-tricorder-phase4a/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a /tmp/go-tricorder-phase4a/churn-out sliceindex
```
Expected: `stormglass … sliceindex=0`, `fleet-cli … sliceindex=0`, `diyddns … sliceindex=0` (design §4.1).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy git add RULES.md analyzers/sliceindex analyzers/sliceindex/doc.go analyzers/sliceindex/sliceindex.go analyzers/sliceindex/sliceindex_test.go e2e/testdata/current/expected.txt e2e/testdata/current/sliceindex.go internal/exprident internal/exprident/doc.go internal/exprident/exprident.go internal/exprident/exprident_test.go internal/stmtident internal/stmtident/stmtident.go internal/stmtident/stmtident_test.go tricorder.go
rtk proxy git commit -m "feat(sliceindex): report search loops that return the first matching index or -1" -m "Phase 4 design §5.0, §5.2, D132-D134, D136, D146: an index loop whose body is exactly if C { return i }, directly followed by return of the literal -1 (a named constant is not -1 for good, D144), is reported at the for keyword. C must mention the element (v or s[i]), use i only as s[i], and contain no function literal, & or <-. When C is elem == x and x has the element type, mentions neither the element nor i, and is a constant or a reference that dereferences no pointer (exprident.Direct), the message suggests slices.Index(s, x); otherwise slices.IndexFunc(s, <predicate>). slices.Index evaluates x before the search, so a needle that can panic on an empty slice (o.name with a pointer o, m[k], p/q) takes the IndexFunc message (gate B1). Taking the address of s[i], or of a field or array element of it reached without a pointer, implicitly rejects the loop too: a pointer-receiver method value or call, or slicing such an array (fill(s[i][:])). The loop mutates the slice element, the predicate a copy (gate S5). A type-parameter element that may be an array counts as one, and a pointer receiver spelled through an alias is still a pointer receiver. A pointer method on a pointer element is still reported: both mutate the same pointee. This check also applies in the value form, where C can still name s[i]." -m "Helpers: exprident.IsRef, exprident.Direct, exprident.AddressOf (the operand whose address a node takes, explicitly or implicitly) and exprident.PartOf (a part of a root reached without a pointer), and stmtident.Lists, each with analysistest probe cases. deletefunc shares AddressOf and PartOf. A switch or select body's list holds its clauses, which no rule matches." -m "The current/ fixture adds sliceindex.go:5. The upstream golden stays at 223 lines. Churn: stormglass 0, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(sliceindex): report search loops that return the first matching index or -1`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 4: `minmaxloop` (design §5.3, D145; GS-72)

**Files:**
- Create: `analyzers/minmaxloop/doc.go`, `analyzers/minmaxloop/minmaxloop.go`, `analyzers/minmaxloop/minmaxloop_test.go`, `analyzers/minmaxloop/testdata/go120/a.go`, `analyzers/minmaxloop/testdata/go120/go.mod`, `analyzers/minmaxloop/testdata/go121/a.go`, `analyzers/minmaxloop/testdata/go121/a_test.go`, `analyzers/minmaxloop/testdata/go121/gen.go`, `analyzers/minmaxloop/testdata/go121/go.mod`, `analyzers/minmaxloop/testdata/go121/neg.go`, `analyzers/minmaxloop/testdata/go121/nested.go`, `analyzers/minmaxloop/testdata/go121/shapes.go`, `e2e/testdata/current/minmaxloop.go`, `internal/exprident/testdata/a/indexable.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `internal/exprident/doc.go`, `internal/exprident/exprident.go`, `internal/exprident/exprident_test.go`, `tricorder.go`

**Interfaces:**
- Consumes: Task 2's `exprident.Same`, `exprident.Pure`, `exprident.IsInt`, `stmtident.IsVar`; Task 3's `stmtident.Lists`; `objident.Builtin` (existing).
- Produces, for Task 7: `exprident.Indexable(e ast.Expr) string` (`e`'s source text, parenthesized when it is a unary or binary operation, so an appended `[...]` keeps its meaning)
- Produces: `minmaxloop.Analyzer` (name `minmaxloop`).

- [ ] **Step 1: Write the failing tests.** `exprident`'s probe test gains `Indexable` cases. Two fixture modules: `testdata/go121` (both directions, both body forms, every Ignores bullet of design §5.3, a `_test.go` case and a generated file) and `testdata/go120` (below the gate, silent). GS-72 gets design §9.3's transitional cells until Task 5.

In `internal/exprident/exprident_test.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 2. Replace

```go
// AddressOf, part(root, e) PartOf with root as the root, and the
// second pair(key, e) with a given key reports Same for the two e.
```

with

```go
// AddressOf, part(root, e) PartOf with root as the root, indexable(e)
// Indexable, and the second pair(key, e) with a given key reports Same for the
// two e.
```

Replacement 2 of 2. Replace

```go
					pass.Reportf(call.Pos(), "%s", verdict(PartOf(info, call.Args[1], isRoot), "part"))
```

with

```go
					pass.Reportf(call.Pos(), "%s", verdict(PartOf(info, call.Args[1], isRoot), "part"))
				case "indexable":
					pass.Reportf(call.Pos(), "%s", Indexable(call.Args[0]))
```

Create `analyzers/minmaxloop/minmaxloop_test.go`:

```go
package minmaxloop_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/minmaxloop"
)

func TestMinmaxloop(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go121"), minmaxloop.Analyzer, "./...")
}

func TestMinmaxloopBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go120"), minmaxloop.Analyzer, "./...")
}
```

Create `analyzers/minmaxloop/testdata/go120/a.go`:

```go
package a

func belowGate(s []int) int {
	m := s[0]
	for _, v := range s {
		if v > m {
			m = v
		}
	}
	return m
}
```

Create `analyzers/minmaxloop/testdata/go120/go.mod`:

```
module a

go 1.20
```

Create `analyzers/minmaxloop/testdata/go121/a.go`:

```go
package a

type Level int

type Levels []Level

type Stats struct{ vals []int }

func maxTail(s []int) int {
	m := s[0] // want `loop scans s for its maximum; use slices\.Max\(s\), which panics on an empty slice as s\[0\] does \(Go 1\.21\)`
	for _, v := range s[1:] {
		if v > m {
			m = v
		}
	}
	return m
}

func maxWhole(s []int) int {
	m := s[0] // want `use slices\.Max\(s\)`
	for _, v := range s {
		if v > m {
			m = v
		}
	}
	return m
}

func minTail(s []int) int {
	m := s[0] // want `loop scans s for its minimum; use slices\.Min\(s\), which panics on an empty slice as s\[0\] does \(Go 1\.21\)`
	for _, v := range s[1:] {
		if v < m {
			m = v
		}
	}
	return m
}

// Every spelling of the comparison, with the element on either side.
func comparisons(s []int) (a, b, c, d, e, f, g, h int) {
	a = s[0] // want `use slices\.Max\(s\)`
	for _, v := range s {
		if v >= a {
			a = v
		}
	}
	b = s[0] // want `use slices\.Max\(s\)`
	for _, v := range s {
		if b < v {
			b = v
		}
	}
	c = s[0] // want `use slices\.Max\(s\)`
	for _, v := range s {
		if c <= v {
			c = v
		}
	}
	d = s[0] // want `use slices\.Min\(s\)`
	for _, v := range s {
		if v <= d {
			d = v
		}
	}
	e = s[0] // want `use slices\.Min\(s\)`
	for _, v := range s {
		if e > v {
			e = v
		}
	}
	f = s[0] // want `use slices\.Min\(s\)`
	for _, v := range s {
		if f >= v {
			f = v
		}
	}
	return
}

// The builtin form is what modernize minmax produces from the if form.
func builtins(s []int) (a, b, c, d int) {
	a = s[0] // want `use slices\.Max\(s\)`
	for _, v := range s[1:] {
		a = max(a, v)
	}
	b = s[0] // want `use slices\.Max\(s\)`
	for _, v := range s {
		b = max(v, b)
	}
	c = s[0] // want `use slices\.Min\(s\)`
	for _, v := range s[1:] {
		c = min(c, v)
	}
	d = s[0] // want `use slices\.Min\(s\)`
	for _, v := range s {
		d = min(v, d)
	}
	return
}

func elementTypes(strs []string, lv Levels, bs []byte, us []uint64, st *Stats) (string, Level, byte, uint64, int) {
	a := strs[0] // want `use slices\.Max\(strs\)`
	for _, v := range strs[1:] {
		if v > a {
			a = v
		}
	}
	b := lv[0] // want `use slices\.Min\(lv\)`
	for _, v := range lv[1:] {
		if v < b {
			b = v
		}
	}
	c := bs[0] // want `use slices\.Max\(bs\)`
	for _, v := range bs {
		if v > c {
			c = v
		}
	}
	d := us[0] // want `use slices\.Max\(us\)`
	for _, v := range us {
		d = max(d, v)
	}
	e := st.vals[0] // want `use slices\.Max\(st\.vals\)`
	for _, v := range st.vals[1:] {
		if v > e {
			e = v
		}
	}
	return a, b, c, d, e
}

// A seed assigned with = to an existing variable is the same pattern.
func assignedSeed(s []int) int {
	var m int
	m = s[0] // want `use slices\.Max\(s\)`
	for _, v := range s {
		if v > m {
			m = v
		}
	}
	return m
}

func nested(s []int, ok bool) int {
	if ok {
		m := s[0] // want `use slices\.Max\(s\)`
		for _, v := range s[1:] {
			if v > m {
				m = v
			}
		}
		return m
	}
	return 0
}

// Parentheses around the slice are looked through.
func parens(s []int) int {
	m := (s)[0] // want `use slices\.Max\(s\)`
	for _, v := range (s)[1:] {
		if (v) > (m) {
			m = v
		}
	}
	return m
}
```

Create `analyzers/minmaxloop/testdata/go121/a_test.go`:

```go
package a

import "testing"

func TestMax(t *testing.T) {
	s := []int{1}
	m := s[0] // want `use slices\.Max\(s\)`
	for _, v := range s {
		if v > m {
			m = v
		}
	}
}
```

Create `analyzers/minmaxloop/testdata/go121/gen.go`:

```go
// Code generated by hand; DO NOT EDIT.

package a

func genned(s []int) int {
	m := s[0]
	for _, v := range s {
		if v > m {
			m = v
		}
	}
	return m
}
```

Create `analyzers/minmaxloop/testdata/go121/go.mod`:

```
module a

go 1.21
```

Create `analyzers/minmaxloop/testdata/go121/neg.go`:

```go
package a

import "math"

func sentinelSeeds(s []int) (int, int, int) {
	a := 0
	for _, v := range s {
		if v > a {
			a = v
		}
	}
	b := math.MinInt
	for _, v := range s {
		if v > b {
			b = v
		}
	}
	var c int
	for _, v := range s {
		c = max(c, v)
	}
	return a, b, c
}

func otherSeeds(s, other []int, i int) (int, int, int, int, int) {
	a := s[1]
	for _, v := range s[1:] {
		if v > a {
			a = v
		}
	}
	b := s[len(s)-1]
	for _, v := range s {
		if v > b {
			b = v
		}
	}
	c := s[i]
	for _, v := range s {
		if v > c {
			c = v
		}
	}
	d := other[0] // the seed is not from the scanned slice
	for _, v := range s {
		if v > d {
			d = v
		}
	}
	e := s[0] + 1
	for _, v := range s {
		if v > e {
			e = v
		}
	}
	return a, b, c, d, e
}

func otherRanges(s, other []int, n int) (int, int, int, int) {
	a := s[0]
	for _, v := range other {
		if v > a {
			a = v
		}
	}
	b := s[0]
	for _, v := range s[2:] {
		if v > b {
			b = v
		}
	}
	c := s[0]
	for _, v := range s[:n] {
		if v > c {
			c = v
		}
	}
	d := s[0]
	for _, v := range s[1:n] {
		if v > d {
			d = v
		}
	}
	return a, b, c, d
}

// NaN: a float scan keeps the seed when a NaN is compared, and slices.Max
// propagates NaN.
func floats(f []float64, g []float32, h []Celsius) (float64, float32, Celsius) {
	a := f[0]
	for _, v := range f {
		if v > a {
			a = v
		}
	}
	b := g[0]
	for _, v := range g[1:] {
		b = max(b, v)
	}
	c := h[0]
	for _, v := range h {
		if v < c {
			c = v
		}
	}
	return a, b, c
}

type Celsius float64

type point struct{ x, y int }

func notOrdered(ps []point, bs [][]byte, cs []complex128) point {
	m := ps[0]
	for _, v := range ps {
		if v.x > m.x { // picks the struct by one field
			m = v
		}
	}
	return m
}

func notDirect(s []int) (int, int, int) {
	a := s[0]
	for _, v := range s {
		if v > a+1 {
			a = v
		}
	}
	b := s[0]
	for _, v := range s {
		if v*2 > b {
			b = v
		}
	}
	c := s[0]
	for _, v := range s {
		c = max(c, v+1)
	}
	return a, b, c
}

func biggerBody(s []int) (int, int) {
	idx := 0
	m := s[0]
	for _, v := range s {
		if v > m {
			m = v
			idx++
		}
	}
	n := s[0]
	for _, v := range s {
		if v > n {
			n = v
		}
		println(v)
	}
	return m, idx + n
}

func wrongAssignment(s []int) (int, int, int) {
	other := 0
	a := s[0]
	for _, v := range s {
		if v > a {
			other = v
		}
	}
	b := s[0]
	for _, v := range s {
		if v > b {
			b = 0
		}
	}
	c := s[0]
	for _, v := range s {
		if v > c {
			c = c
		}
	}
	return a + other, b, c
}

func withElse(s []int) int {
	m := s[0]
	for _, v := range s {
		if v > m {
			m = v
		} else {
			println(v)
		}
	}
	return m
}

func withInit(s []int) int {
	n := 0
	m := s[0]
	for _, v := range s {
		if n++; v > m {
			m = v
		}
	}
	return m
}

func gap(s []int) int {
	m := s[0]
	println("scanning")
	for _, v := range s {
		if v > m {
			m = v
		}
	}
	return m
}

func indexLoops(s []int) (int, int) {
	m := s[0]
	for i := 1; i < len(s); i++ {
		if s[i] > m {
			m = s[i]
		}
	}
	n := s[0]
	for i := range s {
		if s[i] > n {
			n = s[i]
		}
	}
	return m, n
}

func assignedLoopVar(s []int) int {
	m := s[0]
	var v int
	for _, v = range s {
		if v > m {
			m = v
		}
	}
	return m
}

func keyUsed(s []int) (int, int) {
	m := s[0]
	best := 0
	for i, v := range s {
		if v > m {
			m = v
			best = i
		}
	}
	return m, best
}

func shadowedBuiltin(s []int) int {
	max := func(a, b int) int { return a }
	m := s[0]
	for _, v := range s {
		m = max(m, v)
	}
	return m
}

func threeArgs(s []int) int {
	m := s[0]
	for _, v := range s {
		m = max(m, v, 3)
	}
	return m
}

func array(a [3]int) int {
	m := a[0]
	for _, v := range a {
		if v > m {
			m = v
		}
	}
	return m
}

func impureSlice(get func() []int) int {
	m := get()[0]
	for _, v := range get() {
		if v > m {
			m = v
		}
	}
	return m
}

func interfaceAccumulator(s []int) any {
	var m any
	m = s[0]
	for _, v := range s {
		if v > m.(int) {
			m = v
		}
	}
	return m
}

func mapValues(m map[int]int) int {
	best := m[0]
	for _, v := range m {
		if v > best {
			best = v
		}
	}
	return best
}

func stringRange(str string) rune {
	m := rune(str[0])
	for _, v := range str {
		if v > m {
			m = v
		}
	}
	return m
}

func mixedDirection(s []int) int {
	m := s[0]
	for _, v := range s {
		if v > m {
			m = v
		}
		if v < m {
			m = v
		}
	}
	return m
}
```

Create `analyzers/minmaxloop/testdata/go121/nested.go`:

```go
package a

// Loops inside a closure and a case clause are found like any other.
func nestedMax(s []int, op int) func() int {
	switch op {
	case 1:
		m := s[0] // want `use slices.Max\(s\)`
		for _, v := range s {
			m = max(m, v)
		}
		_ = m
	}
	return func() int {
		m := s[0] // want `use slices.Min\(s\)`
		for _, v := range s {
			if v < m {
				m = v
			}
		}
		return m
	}
}
```

Create `analyzers/minmaxloop/testdata/go121/shapes.go`:

```go
package a

// typeParam is not reported: the element type is a type parameter.
func typeParam[T int | string](s []T) T {
	m := s[0]
	for _, v := range s {
		if v > m {
			m = v
		}
	}
	return m
}

// opSeed is not reported: the seed adds to m instead of setting it.
func opSeed(s []int) int {
	m := 1
	m += s[0]
	for _, v := range s {
		if v > m {
			m = v
		}
	}
	return m
}

// multiSeed is not reported: the seed sets two variables.
func multiSeed(s []int) (int, int) {
	m, n := s[0], 0
	for _, v := range s {
		if v > m {
			m = v
		}
	}
	return m, n
}

// opBody is not reported: the body adds to m instead of setting it.
func opBody(s []int) int {
	m := s[0]
	for _, v := range s {
		m += max(m, v)
	}
	return m
}

// multiBody is not reported: the body sets two variables.
func multiBody(s []int) (int, int) {
	n := 0
	m := s[0]
	for _, v := range s {
		m, n = max(m, v), n+1
	}
	return m, n
}

// sameArgs is not reported: max does not take both m and v.
func sameArgs(s []int) int {
	m := s[0]
	for _, v := range s {
		m = max(v, v)
	}
	return m
}

// otherCall is not reported: the body calls a function that is neither max nor min.
func otherCall(s []int, pick func(int, int) int) int {
	m := s[0]
	for _, v := range s {
		m = pick(m, v)
	}
	return m
}

// notEqualOp is not reported: != keeps neither the largest nor the smallest.
func notEqualOp(s []int) int {
	m := s[0]
	for _, v := range s {
		if v != m {
			m = v
		}
	}
	return m
}

// blankValue is not reported: the loop has no value variable.
func blankValue(s []int) int {
	m := s[0]
	for range s {
		m++
	}
	return m
}

// keyOnly is not reported: the loop ranges over indexes only.
func keyOnly(s []int) int {
	m := s[0]
	for i := range s {
		if s[i] > m {
			m = s[i]
		}
	}
	return m
}

// emptyIf is not reported: the if body is empty.
func emptyIf(s []int) int {
	m := s[0]
	for _, v := range s {
		if v > m {
		}
	}
	return m
}

// emptyBody is not reported: the loop body is empty.
func emptyBody(s []int) int {
	m := s[0]
	for _, v := range s {
		_ = v
	}
	return m
}

// fieldSeed is not reported: m is a field, not a variable.
func fieldSeed(s []int, st *struct{ m int }) {
	st.m = s[0]
	for _, v := range s {
		if v > st.m {
			st.m = v
		}
	}
}

// fullSlice is not reported: s[1:len(s):len(s)] is a three-index slice.
func fullSlice(s []int) int {
	m := s[0]
	for _, v := range s[1:len(s):len(s)] {
		if v > m {
			m = v
		}
	}
	return m
}

// constZero is not reported: a named index is not 0 for good, and the
// rewrite would bake in its current value (D144).
func constZero(s []int) int {
	const first = 0
	m := s[first]
	for _, v := range s {
		if v > m {
			m = v
		}
	}
	return m
}

// otherTail is not reported: the loop scans the tail of another slice.
func otherTail(s, other []int) int {
	m := s[0]
	for _, v := range other[1:] {
		if v > m {
			m = v
		}
	}
	return m
}

// callCond is not reported: the condition is a call, not a comparison.
func callCond(s []int, bigger func(a, b int) bool) int {
	m := s[0]
	for _, v := range s {
		if bigger(v, m) {
			m = v
		}
	}
	return m
}

// notAssign is not reported: the if body is not an assignment.
func notAssign(s []int) int {
	m := s[0]
	for _, v := range s {
		if v > m {
			println(v)
		}
	}
	return m
}

// otherTarget is not reported: max's result goes to another variable.
func otherTarget(s []int) (int, int) {
	x := 0
	m := s[0]
	for _, v := range s {
		x = max(m, v)
	}
	return m, x
}

// A parenthesised literal 0 is still the seed index.
func parenZero(s []int) int {
	m := s[(0)] // want `use slices\.Max\(s\)`
	for _, v := range s {
		if v > m {
			m = v
		}
	}
	return m
}

const one = 1

// namedTail is not reported: s[one:] is not the literal s[1:] (D144).
func namedTail(s []int) int {
	m := s[0]
	for _, v := range s[one:] {
		if v > m {
			m = v
		}
	}
	return m
}

// seedInSlice is not reported: the seed changes m, which picks the slice the
// loop ranges over, so the loop scans a different slice than s[0] came from.
func seedInSlice(rows [][]int, m int) int {
	m = rows[m][0]
	for _, v := range rows[m] {
		if v > m {
			m = v
		}
	}
	return m
}

// deref's message parenthesizes *p before indexing it.
func deref(p *[]int) int {
	m := (*p)[0] // want `^loop scans \*p for its maximum; use slices\.Max\(\*p\), which panics on an empty slice as \(\*p\)\[0\] does \(Go 1\.21\)$`
	for _, v := range *p {
		if v > m {
			m = v
		}
	}
	return m
}
```

Create `internal/exprident/testdata/a/indexable.go`:

```go
package a

func indexable(e any) {}

func indexed(p *[]int, s []int, x int, t T, b bool) {
	indexable(s)      // want `^s$`
	indexable(t.f)    // want `^t\.f$`
	indexable(s[1:])  // want `^s\[1:\]$`
	indexable(*p)     // want `^\(\*p\)$`
	indexable((*p))   // want `^\(\*p\)$`
	indexable(-x)     // want `^\(-x\)$`
	indexable(!b)     // want `^\(!b\)$`
	indexable(x + 1)  // want `^\(x \+ 1\)$`
	indexable(call()) // want `^call\(\)$`
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy go test -count=1 ./internal/exprident ./analyzers/minmaxloop
```
Expected: a failure whose output contains `undefined: Indexable`, `no non-test Go files` (for `analyzers/minmaxloop`), and two `[build failed]` lines.

- [ ] **Step 3: Implement.**

In `internal/exprident/doc.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```go
// whether it is a part of a variable reached without a pointer.
```

with

```go
// whether it is a part of a variable reached without a pointer; and how to
// print an operand a message indexes.
```

In `internal/exprident/exprident.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```go

// IsInt reports whether e, through parentheses, is written as the integer
```

with

```go

// Indexable returns e's source text for a message that appends an index or
// slice suffix to it, parenthesized when e is a unary or binary operation, so
// the suffix keeps its meaning: (*p)[0], not *p[0].
func Indexable(e ast.Expr) string {
	switch e.(type) {
	case *ast.StarExpr, *ast.UnaryExpr, *ast.BinaryExpr:
		return "(" + types.ExprString(e) + ")"
	}
	return types.ExprString(e)
}

// IsInt reports whether e, through parentheses, is written as the integer
```

Create `analyzers/minmaxloop/doc.go`:

```go
// Package minmaxloop reports a loop that scans a slice for its largest or
// smallest element, seeded with the first, which Go 1.21 slices.Max and
// slices.Min replace (modern-go-guidelines; Phase 4 design §5.3).
package minmaxloop
```

Create `analyzers/minmaxloop/minmaxloop.go`:

```go
package minmaxloop

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
)

const gate = "go1.21"

// Analyzer reports a scan of a slice, seeded with its first element, that
// keeps the largest or smallest element.
var Analyzer = &analysis.Analyzer{
	Name: "minmaxloop",
	Doc:  "reports a loop that scans a slice for its largest or smallest element; use slices.Max or slices.Min (Go 1.21)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-minmaxloop",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		if !gover.FileAtLeast(pass, f, gate) {
			continue
		}
		stmtident.Lists(f, func(list []ast.Stmt) {
			for j := range len(list) - 1 {
				check(pass, list[j], list[j+1])
			}
		})
	}
	return nil, nil
}

// check reports seed when it is m := s[0] (or m = s[0]) and next scans s,
// keeping the largest or smallest element in m.
func check(pass *analysis.Pass, seed, next ast.Stmt) {
	info := pass.TypesInfo
	m, s, ok := seedOf(info, seed)
	loop, isRange := next.(*ast.RangeStmt)
	if !ok || !isRange || mentions(info, s, info.ObjectOf(m)) || !scans(info, loop, s) {
		return // m = rows[m][0] changes the slice the loop then ranges over
	}
	v, _ := loop.Value.(*ast.Ident)
	larger, ok := keeps(info, loop.Body, info.ObjectOf(m), info.Defs[v])
	if !ok {
		return
	}
	word, fn := "minimum", "Min"
	if larger {
		word, fn = "maximum", "Max"
	}
	text := types.ExprString(s)
	pass.Reportf(seed.Pos(), "loop scans %s for its %s; use slices.%s(%s), which panics on an empty slice as %s[0] does (Go 1.21)", text, word, fn, text, exprident.Indexable(s))
}

// mentions reports whether e refers to obj.
func mentions(info *types.Info, e ast.Expr, obj types.Object) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			found = stmtident.IsVar(info, id, obj)
		}
		return !found
	})
	return found
}

// seedOf matches m := s[0] and m = s[0] for an effect-free slice s whose
// element type is an integer or string type. The index is the literal 0: a
// named constant is not 0 for good, and the rewrite would bake in its current
// value (D144).
func seedOf(info *types.Info, stmt ast.Stmt) (m *ast.Ident, s ast.Expr, ok bool) {
	assign, ok := stmt.(*ast.AssignStmt)
	if !ok || (assign.Tok != token.DEFINE && assign.Tok != token.ASSIGN) || len(assign.Lhs) != 1 {
		return nil, nil, false
	}
	// A non-identifier m (a field, st.m) is nil here and has no object, so
	// keeps rejects it.
	m, _ = assign.Lhs[0].(*ast.Ident)
	first, isIndex := ast.Unparen(assign.Rhs[0]).(*ast.IndexExpr)
	if !isIndex {
		return nil, nil, false
	}
	s = ast.Unparen(first.X)
	slice, isSlice := info.TypeOf(s).Underlying().(*types.Slice)
	if !isSlice || !exprident.IsInt(info, first.Index, 0) || !orderedNonFloat(slice.Elem()) {
		return nil, nil, false
	}
	return m, s, true
}

// scans matches for _, v := range s and for _, v := range s[1:], where the
// ranged slice is exprident.Same as s. A loop with no value variable, or one
// that assigns v (=, not :=), leaves v out of info.Defs, so keeps rejects it.
// The key needs no check: keeps accepts only a body that never uses it, and a
// declared key that is never used does not compile.
func scans(info *types.Info, loop *ast.RangeStmt, s ast.Expr) bool {
	x := ast.Unparen(loop.X)
	tail, ok := x.(*ast.SliceExpr)
	if !ok {
		return exprident.Same(info, x, s)
	}
	return exprident.IsInt(info, tail.Low, 1) && tail.High == nil && exprident.Same(info, tail.X, s)
}

// keeps matches a body that keeps the largest or smallest element seen in m:
// if v > m { m = v } (with any of the four comparisons, the operands in
// either order) or m = max(m, v) / min(m, v) (in either argument order). It
// returns true for the largest.
func keeps(info *types.Info, body *ast.BlockStmt, m, v types.Object) (larger, ok bool) {
	if len(body.List) != 1 {
		return false, false
	}
	switch stmt := body.List[0].(type) {
	case *ast.IfStmt:
		return keepsIf(info, stmt, m, v)
	case *ast.AssignStmt:
		call, ok := setsM(info, stmt, m).(*ast.CallExpr)
		if !ok || !pair(info, call.Args, m, v) {
			return false, false
		}
		switch {
		case objident.Builtin(info, call, "max"):
			return true, true
		case objident.Builtin(info, call, "min"):
			return false, true
		}
	}
	return false, false
}

// keepsIf matches if v > m { m = v } and its three other comparisons, with
// the operands in either order.
func keepsIf(info *types.Info, stmt *ast.IfStmt, m, v types.Object) (larger, ok bool) {
	cond, ok := ast.Unparen(stmt.Cond).(*ast.BinaryExpr)
	if !ok || stmt.Init != nil || stmt.Else != nil || len(stmt.Body.List) != 1 {
		return false, false
	}
	assign, ok := stmt.Body.List[0].(*ast.AssignStmt)
	if !ok || !stmtident.IsVar(info, setsM(info, assign, m), v) || !pair(info, []ast.Expr{cond.X, cond.Y}, v, m) {
		return false, false
	}
	greater := cond.Op == token.GTR || cond.Op == token.GEQ
	if !greater && cond.Op != token.LSS && cond.Op != token.LEQ {
		return false, false
	}
	// v > m keeps the largest, and so does m < v.
	return greater == stmtident.IsVar(info, cond.X, v), true
}

// setsM returns e when stmt is m = e, and nil otherwise.
func setsM(info *types.Info, stmt *ast.AssignStmt, m types.Object) ast.Expr {
	if stmt.Tok != token.ASSIGN || len(stmt.Lhs) != 1 || !stmtident.IsVar(info, stmt.Lhs[0], m) {
		return nil
	}
	return stmt.Rhs[0]
}

// pair reports whether args is a and b, in either order.
func pair(info *types.Info, args []ast.Expr, a, b types.Object) bool {
	if len(args) != 2 {
		return false
	}
	return stmtident.IsVar(info, args[0], a) && stmtident.IsVar(info, args[1], b) ||
		stmtident.IsVar(info, args[0], b) && stmtident.IsVar(info, args[1], a)
}

// orderedNonFloat reports whether t is an integer or string type: cmp.Ordered
// without the floats, whose NaN makes the scan and slices.Max disagree (the
// scan never replaces a NaN seed, slices.Max returns NaN, D145).
func orderedNonFloat(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Info()&(types.IsInteger|types.IsString) != 0
}
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy go test -count=1 ./internal/exprident ./analyzers/minmaxloop
```
Expected: `ok  	github.com/jacaudi/tricorder/internal/exprident`, `ok  	github.com/jacaudi/tricorder/analyzers/minmaxloop` (one line per package).

- [ ] **Step 5: Register it, and add its `current/` fixture, golden line and RULES.md rows.**

Create `e2e/testdata/current/minmaxloop.go`:

```go
package fixture

// Largest returns the largest of scores; minmaxloop wants slices.Max.
func Largest(scores []int) int {
	best := scores[0]
	for _, v := range scores[1:] {
		if v > best {
			best = v
		}
	}
	return best
}
```

Line 5 is the seed statement `best := scores[0]`; it fires `minmaxloop` only.

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-libpanic"></a>TR-libpanic | `panic` in library code outside `Must*`, `init` and recovering functions | go-standards §4.5; D36, D79, D85, D87; Phase 3 design §5.6 | tricorder `libpanic` | ENFORCED | P3 |
```

with

```markdown
| <a id="tr-libpanic"></a>TR-libpanic | `panic` in library code outside `Must*`, `init` and recovering functions | go-standards §4.5; D36, D79, D85, D87; Phase 3 design §5.6 | tricorder `libpanic` | ENFORCED | P3 |
| <a id="tr-minmaxloop"></a>TR-minmaxloop | Loop that scans a slice, seeded with its first element, for its largest or smallest integer or string element → `slices.Max` / `slices.Min` (no auto-fix) | modern-go-guidelines Go 1.21; D132, D145; Phase 4 design §5.3 | tricorder `minmaxloop` | ENFORCED | P4 |
```

Replacement 2 of 2. Replace

```markdown
| GS-72 | `slices.Max`/`Min` loops, `slices.Reverse` | modern-go-guidelines Go 1.21 | — | GAP | P4 |
```

with

```markdown
| GS-72 | `slices.Max`/`Min` loops, `slices.Reverse` | modern-go-guidelines Go 1.21 | tricorder `minmaxloop` — missing: float Max/Min loops (declined, D145); `slices.Reverse` loops (Phase 4 slice 4a task 5) | PARTIAL | P4 |
```

Replace the whole of `e2e/testdata/current/expected.txt` with:

```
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
secretfield: secretfield.go:6
sliceindex: sliceindex.go:5
sprintfbytes: gated.go:11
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
	"github.com/jacaudi/tricorder/analyzers/libpanic"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/libpanic"
	"github.com/jacaudi/tricorder/analyzers/minmaxloop"
```

Replacement 2 of 2. Replace

```go
		libpanic.Analyzer,
```

with

```go
		libpanic.Analyzer,
		minmaxloop.Analyzer,
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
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
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy mkdir -p /tmp/go-tricorder-phase4a
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase4a/lint-cache.XXXXXX) bin/custom-gcl run"
```
Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy bash /tmp/go-tricorder-phase4a/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a /tmp/go-tricorder-phase4a/churn-out minmaxloop
```
Expected: `stormglass … minmaxloop=0`, `fleet-cli … minmaxloop=0`, `diyddns … minmaxloop=0` (design §4.1).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy git add RULES.md analyzers/minmaxloop analyzers/minmaxloop/doc.go analyzers/minmaxloop/minmaxloop.go analyzers/minmaxloop/minmaxloop_test.go e2e/testdata/current/expected.txt e2e/testdata/current/minmaxloop.go internal/exprident internal/exprident/doc.go internal/exprident/exprident.go internal/exprident/exprident_test.go tricorder.go
rtk proxy git commit -m "feat(minmaxloop): report loops that scan a slice for its largest or smallest element" -m "Phase 4 design §5.3, D132, D144 and D145: a seed m := s[0] or m = s[0], with the literal index 0, immediately followed by for _, v := range s or range s[1:] (literal indices), whose body is exactly if v > m { m = v } (any of >, >=, <, <=, the operands in either order) or m = max(m, v) / min(m, v) (the builtin, in either argument order), is reported at the seed with slices.Max or slices.Min. s is an effect-free slice, the same in the seed and the loop, and its element type is an integer or string type: a NaN makes a float scan and slices.Max disagree. The message names the empty-slice panic, which s[0] and slices.Max share with different text. Not reported: sentinel seeds, seeds other than s[0] (a named constant index is not 0 for good, D144), a statement between seed and loop, extra body statements, an else or if init, range s[2:] or s[:n], a three-index slice, struct, array, map, float and type-parameter elements, the index-loop spellings, a field as m, a seed m = s[0] whose s mentions m (it changes the slice the loop ranges over), and a shadowed max. The message parenthesizes a dereference, (*p)[0], with exprident.Indexable, a helper that lands here and that appendclone shares. No fix (D132). RULES.md: TR-minmaxloop, and GS-72's transitional cells until reverseloop lands. The upstream golden stays at 223. Churn: stormglass 0, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(minmaxloop): report loops that scan a slice for its largest or smallest element`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 5: `reverseloop` (design §5.4, D146; GS-72)

**Files:**
- Create: `analyzers/reverseloop/doc.go`, `analyzers/reverseloop/reverseloop.go`, `analyzers/reverseloop/reverseloop_test.go`, `analyzers/reverseloop/testdata/go120/a.go`, `analyzers/reverseloop/testdata/go120/go.mod`, `analyzers/reverseloop/testdata/go121/a.go`, `analyzers/reverseloop/testdata/go121/a_test.go`, `analyzers/reverseloop/testdata/go121/gen.go`, `analyzers/reverseloop/testdata/go121/go.mod`, `analyzers/reverseloop/testdata/go121/named.go`, `analyzers/reverseloop/testdata/go121/neg.go`, `analyzers/reverseloop/testdata/go121/nested.go`, `analyzers/reverseloop/testdata/go122/a.go`, `analyzers/reverseloop/testdata/go122/go.mod`, `e2e/testdata/current/reverseloop.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `tricorder.go`

**Interfaces:**
- Consumes: Task 2's `exprident.Same`, `exprident.IsInt`, `stmtident.IsVar`; `objident.Builtin` (existing).
- Produces: `reverseloop.Analyzer` (name `reverseloop`).

- [ ] **Step 1: Write the failing tests.** Three fixture modules: `testdata/go121` (both loop forms, both swap orders, every Ignores bullet of design §5.4, a `_test.go` case and a generated file), `testdata/go120` (below the gate, silent) and `testdata/go122` (the `for i := range len(s)/2` spelling, which needs Go 1.22). GS-72 gets its final cells (design §9.3).

Create `analyzers/reverseloop/reverseloop_test.go`:

```go
package reverseloop_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/reverseloop"
)

func TestReverseloop(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go121"), reverseloop.Analyzer, "./...")
}

// TestReverseloopRangeInt covers for i := range len(s)/2, which needs Go 1.22.
func TestReverseloopRangeInt(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go122"), reverseloop.Analyzer, "./...")
}

func TestReverseloopBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go120"), reverseloop.Analyzer, "./...")
}
```

Create `analyzers/reverseloop/testdata/go120/a.go`:

```go
package a

func belowGate(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
	for i := 0; i < len(s)/2; i++ {
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
}
```

Create `analyzers/reverseloop/testdata/go120/go.mod`:

```
module a

go 1.20
```

Create `analyzers/reverseloop/testdata/go121/a.go`:

```go
package a

type Stack struct{ items []string }

type Names []string

func twoIndexes(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 { // want `^loop reverses s one swap at a time; use slices\.Reverse\(s\) \(Go 1\.21\)$`
		s[i], s[j] = s[j], s[i]
	}
}

func twoIndexesOtherOrder(s []int) {
	for i, j := 0, len(s)-1; j > i; i, j = i+1, j-1 { // want `use slices\.Reverse\(s\)`
		s[j], s[i] = s[i], s[j]
	}
}

func otherNames(b []byte) {
	for lo, hi := 0, len(b)-1; lo < hi; lo, hi = lo+1, hi-1 { // want `use slices\.Reverse\(b\)`
		b[lo], b[hi] = b[hi], b[lo]
	}
}

func parenthesized(s []int) {
	for i, j := 0, len((s))-1; (i) < (j); i, j = (i)+1, (j)-1 { // want `^loop reverses s one swap at a time; use slices\.Reverse\(s\) \(Go 1\.21\)$`
		(s)[i], (s[j]) = s[(j)], (s[i])
	}
}

func halfLength(s []int) {
	for i := 0; i < len(s)/2; i++ { // want `^loop reverses s one swap at a time; use slices\.Reverse\(s\) \(Go 1\.21\)$`
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
}

func halfLengthOtherSpelling(s []int) {
	for i := 0; i < len(s)/2; i++ { // want `use slices\.Reverse\(s\)`
		s[len(s)-i-1], s[i] = s[i], s[len(s)-i-1]
	}
}

func fields(st *Stack, n Names) {
	for i, j := 0, len(st.items)-1; i < j; i, j = i+1, j-1 { // want `use slices\.Reverse\(st\.items\)`
		st.items[i], st.items[j] = st.items[j], st.items[i]
	}
	for i := 0; i < len(n)/2; i++ { // want `use slices\.Reverse\(n\)`
		n[i], n[len(n)-1-i] = n[len(n)-1-i], n[i]
	}
}

func elementTypes(fs []float64, ps []*Stack, ss [][]int) {
	for i, j := 0, len(fs)-1; i < j; i, j = i+1, j-1 { // want `use slices\.Reverse\(fs\)`
		fs[i], fs[j] = fs[j], fs[i]
	}
	for i, j := 0, len(ps)-1; i < j; i, j = i+1, j-1 { // want `use slices\.Reverse\(ps\)`
		ps[i], ps[j] = ps[j], ps[i]
	}
	for i, j := 0, len(ss)-1; i < j; i, j = i+1, j-1 { // want `use slices\.Reverse\(ss\)`
		ss[i], ss[j] = ss[j], ss[i]
	}
}

func fromString(str string) string {
	r := []rune(str)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 { // want `use slices\.Reverse\(r\)`
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}
```

Create `analyzers/reverseloop/testdata/go121/a_test.go`:

```go
package a

import "testing"

func TestReverse(t *testing.T) {
	s := []int{1, 2}
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 { // want `use slices\.Reverse\(s\)`
		s[i], s[j] = s[j], s[i]
	}
}
```

Create `analyzers/reverseloop/testdata/go121/gen.go`:

```go
// Code generated by hand; DO NOT EDIT.

package a

func genned(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}
```

Create `analyzers/reverseloop/testdata/go121/go.mod`:

```
module a

go 1.21
```

Create `analyzers/reverseloop/testdata/go121/named.go`:

```go
package a

// Named constants are not the literals the loop shapes need (D144).
const (
	zero = 0
	one  = 1
	two  = 2
)

func namedPairStart(s []int) {
	for i, j := zero, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func namedPairEnd(s []int) {
	for i, j := 0, len(s)-one; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func namedStep(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+one, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func namedHalfStart(s []int) {
	for i := zero; i < len(s)/2; i++ {
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
}

func namedHalf(s []int) {
	for i := 0; i < len(s)/two; i++ {
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
}

func namedMirror(s []int) {
	for i := 0; i < len(s)/2; i++ {
		s[i], s[len(s)-i-one] = s[len(s)-i-one], s[i]
	}
}

func namedMirrorFirst(s []int) {
	for i := 0; i < len(s)/2; i++ {
		s[i], s[len(s)-one-i] = s[len(s)-one-i], s[i]
	}
}
```

Create `analyzers/reverseloop/testdata/go121/neg.go`:

```go
package a

func extraStatement(s []int) int {
	n := 0
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
		n++
	}
	return n
}

func logsEachSwap(s []int) {
	for i := 0; i < len(s)/2; i++ {
		println(i)
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
}

// i <= j also reverses (the middle element swaps with itself); the canonical
// loop is i < j.
func inclusive(s []int) {
	for i, j := 0, len(s)-1; i <= j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func wrongStart(s []int) {
	for i, j := 1, len(s)-1; i < j; i, j = i+1, j-1 { // leaves s[0] in place
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s); i < j; i, j = i+1, j-1 { // j starts out of range
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-2; i < j; i, j = i+1, j-1 { // leaves the last element in place
		s[i], s[j] = s[j], s[i]
	}
}

func wrongStep(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+2, j-2 { // swaps every other pair
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-2 {
		s[i], s[j] = s[j], s[i]
	}
}

// A full-length bound swaps every pair twice, which is the identity.
func fullLength(s []int) {
	for i := 0; i < len(s); i++ {
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
}

// An even-length slice keeps its middle pair in place.
func shortHalf(s []int) {
	for i := 0; i < (len(s)-1)/2; i++ {
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
}

func notASwap(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[j]
	}
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[i], s[j]
	}
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[i] = s[j], s[j]
	}
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j+0], s[i+1]
	}
}

func twoSlices(s, t []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], t[j] = t[j], s[i]
	}
	for i, j := 0, len(t)-1; i < j; i, j = i+1, j-1 { // bound of another slice
		s[i], s[j] = s[j], s[i]
	}
	for i := 0; i < len(s)/2; i++ {
		s[i], s[len(t)-1-i] = s[len(t)-1-i], s[i]
	}
	for i := 0; i < len(s)/2; i++ {
		s[i], s[len(t)-i-1] = s[len(t)-i-1], s[i]
	}
}

func notSlices(arr [4]int, p *[4]int, m map[int]int, str string) {
	for i, j := 0, len(arr)-1; i < j; i, j = i+1, j-1 { // slices.Reverse takes a slice
		arr[i], arr[j] = arr[j], arr[i]
	}
	for i := 0; i < len(p)/2; i++ {
		p[i], p[len(p)-1-i] = p[len(p)-1-i], p[i]
	}
}

func impureSlice(get func() []int) {
	for i, j := 0, len(get())-1; i < j; i, j = i+1, j-1 {
		get()[i], get()[j] = get()[j], get()[i]
	}
}

func assignedVars(s []int) {
	var i, j int
	for i, j = 0, len(s)-1; i < j; i, j = i+1, j-1 { // the indexes outlive the loop
		s[i], s[j] = s[j], s[i]
	}
	_, _ = i, j
}

func differentBound(s []int, n int) {
	for i, j := 0, n-1; i < j; i, j = i+1, j-1 { // n may not be len(s)
		s[i], s[j] = s[j], s[i]
	}
	for i := 0; i < n/2; i++ {
		s[i], s[n-1-i] = s[n-1-i], s[i]
	}
}

func shadowedLen(s []int) {
	len := func([]int) int { return 4 }
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func conditionOnOtherIndex(s []int) {
	for i, j := 0, len(s)-1; i < len(s); i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func backwards(s []int) {
	for i, j := len(s)-1, 0; i > j; i, j = i-1, j+1 { // not a spelling design §5.4 lists
		s[i], s[j] = s[j], s[i]
	}
}

func wrongMirror(s []int) {
	for i := 0; i < len(s)/2; i++ { // one short of the far end
		s[i], s[len(s)-2-i] = s[len(s)-2-i], s[i]
	}
	for i := 0; i < len(s)/2; i++ {
		s[i], s[len(s)-i-2] = s[len(s)-i-2], s[i]
	}
	for i := 0; i < len(s)/2; i++ { // one past the far end
		s[i], s[len(s)-i] = s[len(s)-i], s[i]
	}
	for i := 0; i < len(s)/2; i++ { // neighbours, not ends
		s[i], s[i+1] = s[i+1], s[i]
	}
}

func pair(s []int) (int, int) { return 0, len(s) - 1 }

func next(i, j int) (int, int) { return i + 1, j - 1 }

func pairShapes(s []int, k int) {
	for i, j := pair(s); i < j; i, j = i+1, j-1 { // indexes from a call
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)+1; i < j; i, j = i+1, j-1 { // len(s)+1, not len(s)-1
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; k < j; i, j = i+1, j-1 { // condition on another variable
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; j >= i; i, j = i+1, j-1 { // j >= i is i <= j
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; k > i; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; j > k; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; i < j; i = i + 1 { // j never moves
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; i < j; i, j = next(i, j) { // steps from a call
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; i < j; k, j = i+1, j-1 { // i never moves
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; i < j; i, k = i+1, j-1 { // j never moves
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; i < j; i, j = i+2, j-1 {
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; i < j; i, j = i-1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j+1 {
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; i < j; i, j = k+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func swapShapes(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 { // a copy, not a swap
		s[i] = s[j]
	}
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[i], s[i]
	}
}

func halfShapes(s []int, k int) {
	for i, _ := 0, 0; i < len(s)/2; i++ { // two loop variables
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
	for i := 1; i < len(s)/2; i++ { // leaves s[0] in place
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
	for i := 0; i <= len(s)/2; i++ { // swaps the middle pair back on odd lengths
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
	for i := 0; k < len(s)/2; i++ {
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
	for i := 0; i < len(s)/2; i-- {
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
	for i := 0; i < len(s)/2; k++ {
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
	for i := 0; i < len(s)-2; i++ { // len(s)-2, not len(s)/2
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
	for i := 0; i < len(s)/2; i++ { // len(s)-1+i is past the end
		s[i], s[len(s)-1+i] = s[len(s)-1+i], s[i]
	}
	for i := 0; i < len(s)/2; i++ {
		s[i], s[len(s)+i-1] = s[len(s)+i-1], s[i]
	}
	for i := 0; i < len(s)/2; i++ {
		s[i], s[len(s)-k-1] = s[len(s)-k-1], s[i]
	}
}
```

Create `analyzers/reverseloop/testdata/go121/nested.go`:

```go
package a

// Loops inside a closure and a case clause are found like any other.
func nestedReverse(s []int, op int) func() {
	switch op {
	case 1:
		for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 { // want `use slices.Reverse\(s\)`
			s[i], s[j] = s[j], s[i]
		}
	}
	return func() {
		for i := 0; i < len(s)/2; i++ { // want `use slices.Reverse\(s\)`
			s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
		}
	}
}
```

Create `analyzers/reverseloop/testdata/go122/a.go`:

```go
package a

// modernize rangeint turns the half-length loop into this spelling.
func halfRange(s []int) {
	for i := range len(s) / 2 { // want `use slices\.Reverse\(s\)`
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
}

func fullRange(s []int) {
	for i := range len(s) { // swaps every pair twice
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
}

func halfOfOther(s, t []int) {
	for i := range len(t) / 2 {
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
}

func thirds(s []int) {
	for i := range len(s) / 3 {
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
}

func constantBound(s []int) {
	for i := range 2 {
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
}

func assignedIndex(s []int) {
	var i int
	for i = range len(s) / 2 { // i outlives the loop
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
	_ = i
}

func noIndex(s []int) {
	for range len(s) / 2 {
		s[0], s[len(s)-1] = s[len(s)-1], s[0]
	}
}
```

Create `analyzers/reverseloop/testdata/go122/go.mod`:

```
module a

go 1.22
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy go test -count=1 ./analyzers/reverseloop
```
Expected: a failure whose output contains `no non-test Go files` and `[build failed]` (for `analyzers/reverseloop`).

- [ ] **Step 3: Implement.**

Create `analyzers/reverseloop/doc.go`:

```go
// Package reverseloop reports a loop that reverses a slice one swap at a
// time, which Go 1.21 slices.Reverse does in one call (modern-go-guidelines;
// Phase 4 design §5.4).
package reverseloop
```

Create `analyzers/reverseloop/reverseloop.go`:

```go
package reverseloop

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
)

const gate = "go1.21"

// Analyzer reports loops that reverse a slice by swapping its ends.
var Analyzer = &analysis.Analyzer{
	Name: "reverseloop",
	Doc:  "reports a loop that reverses a slice one swap at a time; use slices.Reverse (Go 1.21)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-reverseloop",
	Run:  run,
}

// reversal is a loop that walks inward from both ends of slice: lo and hi
// recognize the index of the element taken from each end.
type reversal struct {
	slice  ast.Expr
	body   *ast.BlockStmt
	lo, hi func(ast.Expr) bool
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		if !gover.FileAtLeast(pass, f, gate) {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if stmt, ok := n.(ast.Stmt); ok {
				check(pass, stmt)
			}
			return true
		})
	}
	return nil, nil
}

func check(pass *analysis.Pass, stmt ast.Stmt) {
	info := pass.TypesInfo
	var (
		r  reversal
		ok bool
	)
	switch loop := stmt.(type) {
	case *ast.ForStmt:
		r, ok = pairLoop(info, loop)
		if !ok {
			r, ok = halfFor(info, loop)
		}
	case *ast.RangeStmt:
		r, ok = halfRange(info, loop)
	}
	if !ok || !swapsEnds(info, r) {
		return
	}
	s := types.ExprString(r.slice)
	pass.Reportf(stmt.Pos(), "loop reverses %s one swap at a time; use slices.Reverse(%s) (Go 1.21)", s, s)
}

// pairLoop matches for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1, with the
// condition also written j > i. info.Defs has i and j only when the loop
// declares them with :=, so the IsVar checks also reject for i, j = 0, ...
// Two right-hand values mean two left-hand names, and a two-name post
// statement can only be a plain assignment.
func pairLoop(info *types.Info, loop *ast.ForStmt) (reversal, bool) {
	init, ok := loop.Init.(*ast.AssignStmt)
	if !ok || len(init.Rhs) != 2 || !exprident.IsInt(info, init.Rhs[0], 0) {
		return reversal{}, false
	}
	i, _ := init.Lhs[0].(*ast.Ident)
	j, _ := init.Lhs[1].(*ast.Ident)
	iObj, jObj := info.Defs[i], info.Defs[j]
	s, ok := lenMinusOne(info, init.Rhs[1])
	if !ok {
		return reversal{}, false
	}
	if !before(info, loop.Cond, iObj, jObj) || !closeIn(info, loop.Post, iObj, jObj) {
		return reversal{}, false
	}
	return reversal{s, loop.Body, func(e ast.Expr) bool { return stmtident.IsVar(info, e, iObj) }, func(e ast.Expr) bool { return stmtident.IsVar(info, e, jObj) }}, true
}

// before reports whether cond is i < j or j > i.
func before(info *types.Info, cond ast.Expr, i, j types.Object) bool {
	b, ok := cond.(*ast.BinaryExpr)
	if !ok {
		return false
	}
	if b.Op == token.LSS {
		return stmtident.IsVar(info, b.X, i) && stmtident.IsVar(info, b.Y, j)
	}
	return b.Op == token.GTR && stmtident.IsVar(info, b.X, j) && stmtident.IsVar(info, b.Y, i)
}

// closeIn reports whether post is i, j = i+1, j-1.
func closeIn(info *types.Info, post ast.Stmt, i, j types.Object) bool {
	a, ok := post.(*ast.AssignStmt)
	return ok && len(a.Rhs) == 2 &&
		stmtident.IsVar(info, a.Lhs[0], i) && stmtident.IsVar(info, a.Lhs[1], j) &&
		step(info, a.Rhs[0], i, token.ADD) && step(info, a.Rhs[1], j, token.SUB)
}

// halfFor matches for i := 0; i < len(s)/2; i++.
func halfFor(info *types.Info, loop *ast.ForStmt) (reversal, bool) {
	init, ok := loop.Init.(*ast.AssignStmt)
	if !ok || len(init.Lhs) != 1 || !exprident.IsInt(info, init.Rhs[0], 0) {
		return reversal{}, false
	}
	i, _ := init.Lhs[0].(*ast.Ident)
	iObj := info.Defs[i]
	cond, ok := loop.Cond.(*ast.BinaryExpr)
	if !ok || cond.Op != token.LSS || !stmtident.IsVar(info, cond.X, iObj) {
		return reversal{}, false
	}
	post, ok := loop.Post.(*ast.IncDecStmt)
	if !ok || post.Tok != token.INC || !stmtident.IsVar(info, post.X, iObj) {
		return reversal{}, false
	}
	return half(info, iObj, cond.Y, loop.Body)
}

// halfRange matches for i := range len(s)/2. A range over an integer has no
// value variable. info.Defs has i only when the loop declares it with :=, and
// a nil object never matches the swap's indexes.
func halfRange(info *types.Info, loop *ast.RangeStmt) (reversal, bool) {
	i, _ := loop.Key.(*ast.Ident)
	return half(info, info.Defs[i], loop.X, loop.Body)
}

// half builds the reversal of a loop over i from 0 to bound, when bound is
// len(s)/2: the high end of each swap is len(s)-1-i or len(s)-i-1.
func half(info *types.Info, iObj types.Object, bound ast.Expr, body *ast.BlockStmt) (reversal, bool) {
	div, ok := ast.Unparen(bound).(*ast.BinaryExpr)
	if !ok || div.Op != token.QUO || !exprident.IsInt(info, div.Y, 2) {
		return reversal{}, false
	}
	s, ok := lenOf(info, div.X)
	if !ok {
		return reversal{}, false
	}
	return reversal{s, body, func(e ast.Expr) bool { return stmtident.IsVar(info, e, iObj) }, func(e ast.Expr) bool { return mirrorOf(info, e, s, iObj) }}, true
}

// swapsEnds reports whether the loop body is exactly s[a], s[b] = s[b], s[a],
// with one of a and b the low index and the other the high one. Index
// expressions on the left rule out :=.
func swapsEnds(info *types.Info, r reversal) bool {
	if len(r.body.List) != 1 {
		return false
	}
	assign, ok := r.body.List[0].(*ast.AssignStmt)
	if !ok || len(assign.Lhs) != 2 {
		return false
	}
	var idx [4]ast.Expr // a, b, then the right side's first and second index
	for k, e := range append(assign.Lhs[:2:2], assign.Rhs...) {
		index, ok := ast.Unparen(e).(*ast.IndexExpr)
		if !ok || !exprident.Same(info, index.X, r.slice) {
			return false
		}
		idx[k] = index.Index
	}
	a, b := idx[0], idx[1]
	return exprident.Same(info, a, idx[3]) && exprident.Same(info, b, idx[2]) &&
		(r.lo(a) && r.hi(b) || r.hi(a) && r.lo(b))
}

// lenMinusOne returns s when e is len(s)-1.
func lenMinusOne(info *types.Info, e ast.Expr) (ast.Expr, bool) {
	sub, ok := ast.Unparen(e).(*ast.BinaryExpr)
	if !ok || sub.Op != token.SUB || !exprident.IsInt(info, sub.Y, 1) {
		return nil, false
	}
	return lenOf(info, sub.X)
}

// mirrorOf reports whether e is len(s)-1-i or len(s)-i-1.
func mirrorOf(info *types.Info, e, s ast.Expr, i types.Object) bool {
	outer, ok := ast.Unparen(e).(*ast.BinaryExpr)
	if !ok || outer.Op != token.SUB {
		return false
	}
	if stmtident.IsVar(info, outer.Y, i) { // (len(s)-1)-i
		inner, ok := lenMinusOne(info, outer.X)
		return ok && exprident.Same(info, inner, s)
	}
	inner, ok := ast.Unparen(outer.X).(*ast.BinaryExpr) // (len(s)-i)-1
	if !ok || inner.Op != token.SUB || !stmtident.IsVar(info, inner.Y, i) || !exprident.IsInt(info, outer.Y, 1) {
		return false
	}
	arg, ok := lenOf(info, inner.X)
	return ok && exprident.Same(info, arg, s)
}

// lenOf returns s, without parentheses, when e is the builtin len(s) of a
// slice s.
func lenOf(info *types.Info, e ast.Expr) (ast.Expr, bool) {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || !objident.Builtin(info, call, "len") {
		return nil, false
	}
	s := ast.Unparen(call.Args[0])
	_, isSlice := info.TypeOf(s).Underlying().(*types.Slice)
	return s, isSlice
}

// step matches v+1 (op ADD) or v-1 (op SUB).
func step(info *types.Info, e ast.Expr, v types.Object, op token.Token) bool {
	b, ok := ast.Unparen(e).(*ast.BinaryExpr)
	return ok && b.Op == op && stmtident.IsVar(info, b.X, v) && exprident.IsInt(info, b.Y, 1)
}
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy go test -count=1 ./analyzers/reverseloop
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/reverseloop` (one line per package).

- [ ] **Step 5: Register it, and add its `current/` fixture, golden line and RULES.md rows.**

Create `e2e/testdata/current/reverseloop.go`:

```go
package fixture

// Reverse reverses s in place; reverseloop wants slices.Reverse.
func Reverse(s []string) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}
```

Line 5 is the `for` loop; it fires `reverseloop` only.

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-persistflag"></a>TR-persistflag | Persistent cobra flag other than `json`, `verbose`, `config` and `log-format` → define it with `cmd.Flags()` | go-standards §6, §7; D80; Phase 3 design §6.2 | tricorder `persistflag` | ENFORCED | P3 |
```

with

```markdown
| <a id="tr-persistflag"></a>TR-persistflag | Persistent cobra flag other than `json`, `verbose`, `config` and `log-format` → define it with `cmd.Flags()` | go-standards §6, §7; D80; Phase 3 design §6.2 | tricorder `persistflag` | ENFORCED | P3 |
| <a id="tr-reverseloop"></a>TR-reverseloop | Loop that reverses a slice one swap at a time → `slices.Reverse` (no auto-fix) | modern-go-guidelines Go 1.21; D132, D146; Phase 4 design §5.4 | tricorder `reverseloop` | ENFORCED | P4 |
```

Replacement 2 of 2. Replace

```markdown
| GS-72 | `slices.Max`/`Min` loops, `slices.Reverse` | modern-go-guidelines Go 1.21 | tricorder `minmaxloop` — missing: float Max/Min loops (declined, D145); `slices.Reverse` loops (Phase 4 slice 4a task 5) | PARTIAL | P4 |
```

with

```markdown
| GS-72 | `slices.Max`/`Min` loops, `slices.Reverse` | modern-go-guidelines Go 1.21 | tricorder `minmaxloop`, `reverseloop` — missing: float Max/Min loops (declined, D145: NaN makes the loop and `slices.Max` disagree) | PARTIAL | — |
```

Replace the whole of `e2e/testdata/current/expected.txt` with:

```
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
	"github.com/jacaudi/tricorder/analyzers/persistflag"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/persistflag"
	"github.com/jacaudi/tricorder/analyzers/reverseloop"
```

Replacement 2 of 2. Replace

```go
		persistflag.Analyzer,
```

with

```go
		persistflag.Analyzer,
		reverseloop.Analyzer,
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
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
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy mkdir -p /tmp/go-tricorder-phase4a
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase4a/lint-cache.XXXXXX) bin/custom-gcl run"
```
Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy bash /tmp/go-tricorder-phase4a/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a /tmp/go-tricorder-phase4a/churn-out reverseloop
```
Expected: `stormglass … reverseloop=0`, `fleet-cli … reverseloop=0`, `diyddns … reverseloop=0` (design §4.1).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy git add RULES.md analyzers/reverseloop analyzers/reverseloop/doc.go analyzers/reverseloop/reverseloop.go analyzers/reverseloop/reverseloop_test.go e2e/testdata/current/expected.txt e2e/testdata/current/reverseloop.go tricorder.go
rtk proxy git commit -m "feat(reverseloop): report loops that reverse a slice one swap at a time" -m "Phase 4 design §5.4, D132-D134, D146: the two-index loop for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 (the condition may be j > i) and the half-length loop for i := 0; i < len(s)/2; i++ or for i := range len(s)/2, whose body is exactly s[a], s[b] = s[b], s[a] with the pair {i, j}, or {i, len(s)-1-i} or {i, len(s)-i-1}, in either order, are reported at the for keyword with slices.Reverse(s). s is a slice and exprident.Same in every use; the integers are literals, matched with exprident.IsInt (a named constant is not, D144); len must be the builtin. Ignored: i <= j, a len(s) bound, (len(s)-1)/2, len(s)-2-i and other bounds, arrays, a shadowed len, and any loop whose header or body differs from the canonical shape. The range len(s)/2 spelling is tested in a go1.22 fixture module, since range over an int needs Go 1.22. No fix (D132)." -m "RULES.md: TR-reverseloop, and GS-72 PARTIAL with Phase — (float Max/Min loops declined, D145). The current/ fixture adds reverseloop.go:5. The upstream golden stays at 223 lines. Churn: stormglass 0, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(reverseloop): report loops that reverse a slice one swap at a time`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 6: `deletefunc` (design §5.5; GS-74)

**Files:**
- Create: `analyzers/deletefunc/deletefunc.go`, `analyzers/deletefunc/deletefunc_test.go`, `analyzers/deletefunc/doc.go`, `analyzers/deletefunc/testdata/go120/a.go`, `analyzers/deletefunc/testdata/go120/go.mod`, `analyzers/deletefunc/testdata/go121/a.go`, `analyzers/deletefunc/testdata/go121/a_test.go`, `analyzers/deletefunc/testdata/go121/gen.go`, `analyzers/deletefunc/testdata/go121/go.mod`, `analyzers/deletefunc/testdata/go121/loopvar.go`, `analyzers/deletefunc/testdata/go121/nested.go`, `analyzers/deletefunc/testdata/go121/writes.go`, `analyzers/deletefunc/testdata/go122/closures.go`, `analyzers/deletefunc/testdata/go122/go.mod`, `e2e/testdata/current/deletefunc.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `tricorder.go`

**Interfaces:**
- Consumes: Task 2's `exprident.Same`, `stmtident.IsVar`; Task 3's `exprident.IsRef`, `exprident.AddressOf`, `exprident.PartOf`; `objident.Builtin` (existing).
- Produces: `deletefunc.Analyzer` (name `deletefunc`).

- [ ] **Step 1: Write the failing tests.** Three fixture modules: `testdata/go121` (the key and key-value forms, every Ignores bullet of design §5.5, the implicit-`&` cases, a `_test.go` case and a generated file), `testdata/go120` (below the gate, silent) and `testdata/go122` (conditions with function literals, which ruling 23 reports only from Go 1.22). GS-74 gets design §9.3's transitional cells until slice 4b.

Create `analyzers/deletefunc/deletefunc_test.go`:

```go
package deletefunc_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/deletefunc"
)

func TestDeletefunc(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go121"), deletefunc.Analyzer, "./...")
}

// TestDeletefuncPerIteration covers conditions with function literals, which
// are judged only from Go 1.22, when each iteration has its own k and v.
func TestDeletefuncPerIteration(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go122"), deletefunc.Analyzer, "./...")
}

func TestDeletefuncBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go120"), deletefunc.Analyzer, "./...")
}
```

Create `analyzers/deletefunc/testdata/go120/a.go`:

```go
package a

func belowGate(m map[string]int) {
	for k, v := range m {
		if v < 0 {
			delete(m, k)
		}
	}
}
```

Create `analyzers/deletefunc/testdata/go120/go.mod`:

```
module a

go 1.20
```

Create `analyzers/deletefunc/testdata/go121/a.go`:

```go
package a

import "strings"

type Cache struct {
	items map[string]int
	inner struct{ m map[int]bool }
}

type Named map[string]int

func limit() int { return 3 }

func shouldDrop(k string, v int) bool { return v < 0 }

var global = map[string]int{}

func flagged(m map[string]int, c *Cache, n Named, k0 string) {
	for k, v := range m { // want `^loop deletes the entries of m that match a condition; use maps\.DeleteFunc\(m, <predicate>\) \(Go 1\.21\)$`
		if v < 0 {
			delete(m, k)
		}
	}
	for k := range m { // want `use maps\.DeleteFunc\(m, <predicate>\)`
		if strings.HasPrefix(k, "tmp-") {
			delete(m, k)
		}
	}
	for k, _ := range m { // want `use maps\.DeleteFunc\(m, <predicate>\)`
		if k == k0 {
			delete(m, k)
		}
	}
	for k, v := range c.items { // want `^loop deletes the entries of c\.items that match a condition; use maps\.DeleteFunc\(c\.items, <predicate>\)`
		if shouldDrop(k, v) {
			delete(c.items, k)
		}
	}
	for k := range c.inner.m { // want `use maps\.DeleteFunc\(c\.inner\.m, <predicate>\)`
		if k > 3 {
			delete(c.inner.m, k)
		}
	}
	for k, v := range n { // want `use maps\.DeleteFunc\(n, <predicate>\)`
		if v > limit() {
			delete(n, k)
		}
	}
	for k, v := range m { // want `use maps\.DeleteFunc\(m, <predicate>\)`
		if -v > 3 {
			delete(m, k)
		}
	}
	for k, v := range global { // want `use maps\.DeleteFunc\(global, <predicate>\)`
		if v == 0 {
			delete(global, k)
		}
	}
	// Below Go 1.22 the loop shares one k and v across iterations, so a
	// closure that mentions them is skipped (the go122 module reports it).
	for k, v := range m {
		if func() bool { return v > len(k) }() {
			delete(m, k)
		}
	}
	// Parenthesized operands name the same map and key.
	for k := range (m) { // want `use maps\.DeleteFunc\(m, <predicate>\)`
		if len(k) > 3 {
			delete((m), (k))
		}
	}
	// The condition may read k, v and the map itself; only writes to k or v matter.
	for k, v := range m { // want `use maps\.DeleteFunc\(m, <predicate>\)`
		if m[k+"x"] > v {
			delete(m, k)
		}
	}
}

func notFlagged(m, other map[string]int, c *Cache, get func() map[string]int, s []int, k0 string, mm map[string]map[string]int) {
	// Another statement in the loop body.
	for k, v := range m {
		if v < 0 {
			delete(m, k)
		}
		k0 = k
	}
	// Else branch.
	for k, v := range m {
		if v < 0 {
			delete(m, k)
		} else {
			_ = v
		}
	}
	// Init statement in the if.
	for k := range m {
		if v := m[k]; v < 0 {
			delete(m, k)
		}
	}
	// More than the delete in the if body.
	for k, v := range m {
		if v < 0 {
			delete(m, k)
			k0 = k
		}
	}
	// The if body is not a call.
	for k, v := range m {
		if v < 0 {
			k0 = k
		}
	}
	// The if body calls something other than delete.
	for k, v := range m {
		if v < 0 {
			println(k)
		}
	}
	// The if body is an expression statement that is not a call.
	for k, v := range m {
		if v < 0 {
			<-done(k)
		}
	}
	// Deleting from a different map.
	for k, v := range m {
		if v < 0 {
			delete(other, k)
		}
	}
	// Deleting a different key.
	for _, v := range m {
		if v < 0 {
			delete(m, k0)
		}
	}
	// Deleting the value, not the key.
	for k, v := range other {
		if k == "" {
			delete(m, k0+string(rune(v)))
		}
	}
	// The map operand is a call, so naming it twice is not provably the same map.
	for k := range get() {
		if k == "" {
			delete(get(), k)
		}
	}
	// The map operand is an index expression, not a reference.
	for k := range mm["x"] {
		if k == "" {
			delete(mm["x"], k)
		}
	}
	// Assignment form reuses outer variables.
	var k string
	for k = range m {
		if k == "x" {
			delete(m, k)
		}
	}
	// The condition writes the key through its address.
	for k, v := range m {
		if clobber(&k) && v > 0 {
			delete(m, k)
		}
	}
	// The condition takes the value's address.
	for k, v := range m {
		if keep(&v) {
			delete(m, k)
		}
	}
	// The condition assigns the key in a closure.
	for k := range m {
		if func() bool { k = "y"; return true }() {
			delete(m, k)
		}
	}
	// The condition increments the value in a closure.
	for k, v := range m {
		if func() bool { v++; return v > 3 }() {
			delete(m, k)
		}
	}
	// The condition decrements the value in a closure.
	for k, v := range m {
		if func() bool { v--; return v > 3 }() {
			delete(m, k)
		}
	}
	// Not a map.
	for i := range s {
		if s[i] < 0 {
			delete(c.items, "x")
		}
	}
	// A shadowed delete is not the builtin.
	delete := func(map[string]int, string) {}
	for k, v := range m {
		if v < 0 {
			delete(m, k)
		}
	}
}

// The negated and continue forms are ignored (design §5.5).
func otherForms(m map[string]int) {
	for k, v := range m {
		if v >= 0 {
			continue
		}
		delete(m, k)
	}
}

func clobber(*string) bool { return false }

func keep(*int) bool { return false }

func done(string) chan struct{} { return nil }

func typeParam[M ~map[string]int](m M) {
	for k, v := range m {
		if v < 0 {
			delete(m, k)
		}
	}
}
```

Create `analyzers/deletefunc/testdata/go121/a_test.go`:

```go
package a

import "testing"

func TestPrune(t *testing.T) {
	m := map[string]int{"a": -1, "b": 1}
	for k, v := range m { // want `use maps\.DeleteFunc\(m, <predicate>\)`
		if v < 0 {
			delete(m, k)
		}
	}
	if len(m) != 1 {
		t.Fatal(m)
	}
}
```

Create `analyzers/deletefunc/testdata/go121/gen.go`:

```go
// Code generated by hand; DO NOT EDIT.

package a

func genned(m map[string]int) {
	for k, v := range m {
		if v < 0 {
			delete(m, k)
		}
	}
}
```

Create `analyzers/deletefunc/testdata/go121/go.mod`:

```
module a

go 1.21
```

Create `analyzers/deletefunc/testdata/go121/loopvar.go`:

```go
package a

// Below Go 1.22 one k and one v serve every iteration, so a closure that
// mentions either is skipped.

func closureMentionsKey(m map[string]int) {
	for k, v := range m {
		if v > 0 && func() bool { return len(k) > 3 }() {
			delete(m, k)
		}
	}
}

func closureMentionsValue(m map[string]int) {
	for k, v := range m {
		if len(k) > 3 && func() bool { return v > 0 }() {
			delete(m, k)
		}
	}
}

// A closure that mentions neither is fine.
func closureMentionsNeither(m map[string]int, limit int) {
	for k := range m { // want `use maps\.DeleteFunc\(m, <predicate>\)`
		if len(k) > func() int { return limit }() {
			delete(m, k)
		}
	}
}
```

Create `analyzers/deletefunc/testdata/go121/nested.go`:

```go
package a

// Loops inside a closure and a case clause are found like any other.
func nestedDelete(m map[string]int, op int) func() {
	switch op {
	case 1:
		for k, v := range m { // want `use maps.DeleteFunc\(m, <predicate>\)`
			if v < 0 {
				delete(m, k)
			}
		}
	}
	return func() {
		for k := range m { // want `use maps.DeleteFunc\(m, <predicate>\)`
			if k == "" {
				delete(m, k)
			}
		}
	}
}
```

Create `analyzers/deletefunc/testdata/go121/writes.go`:

```go
package a

// A condition that can change the key or value, explicitly or through an
// implicit &, is not reported: maps.DeleteFunc passes its own copies.

type key struct {
	n     int
	inner part
}

type part struct{ n int }

func (k *key) norm() bool  { k.n = 0; return true }
func (p *part) norm() bool { p.n = 0; return true }
func (k key) plain() bool  { return k.n > 0 }

func keepKey(*key) bool  { return true }
func keepPart(*part) bool { return true }
func normalize([]byte) bool { return true }

func pointerMethodOnKey(m map[key]int) {
	for k := range m {
		if k.norm() {
			delete(m, k)
		}
	}
}

func pointerMethodOnKeyField(m map[key]int) {
	for k := range m {
		if k.inner.norm() {
			delete(m, k)
		}
	}
}

func pointerMethodOnValue(m map[string]key) {
	for k, v := range m {
		if v.norm() {
			delete(m, k)
		}
	}
}

func addressOfKeyField(m map[key]int) {
	for k := range m {
		if keepPart(&k.inner) {
			delete(m, k)
		}
	}
}

func closureWritesKeyField(m map[key]int) {
	for k := range m {
		if func() bool { k.n++; return true }() {
			delete(m, k)
		}
	}
}

func closureAssignsKeyField(m map[key]int) {
	for k := range m {
		if func() bool { k.inner.n = 1; return true }() {
			delete(m, k)
		}
	}
}

func slicedArrayKey(m map[[4]byte]int) {
	for k := range m {
		if normalize(k[:]) {
			delete(m, k)
		}
	}
}

func slicedArrayValue(m map[string][4]byte) {
	for k, v := range m {
		if normalize(v[:]) {
			delete(m, k)
		}
	}
}

// A value-receiver method and a pointer reached through a field copy no
// part of k: these are reported.

type ref struct{ p *part }

func valueMethodOnKey(m map[key]int) {
	for k := range m { // want `use maps.DeleteFunc\(m, <predicate>\)`
		if k.plain() {
			delete(m, k)
		}
	}
}

func methodThroughPointerField(m map[ref]int) {
	for k := range m { // want `use maps.DeleteFunc\(m, <predicate>\)`
		if k.p.norm() {
			delete(m, k)
		}
	}
}

func addressOfOther(m map[key]int, other key) {
	for k := range m { // want `use maps.DeleteFunc\(m, <predicate>\)`
		if keepKey(&other) && k.n > 0 {
			delete(m, k)
		}
	}
}

type viaEmbedded struct{ *part }

func promotedThroughPointer(m map[viaEmbedded]int) {
	for k := range m { // want `use maps.DeleteFunc\(m, <predicate>\)`
		if k.norm() {
			delete(m, k)
		}
	}
}

func sliceValue(m map[string][]byte) {
	for k, v := range m { // want `use maps.DeleteFunc\(m, <predicate>\)`
		if normalize(v[:]) {
			delete(m, k)
		}
	}
}

// A type-parameter key may be an array: slicing it takes its address.
func tpFill([]byte) bool { return true }

func typeParamArrayKey[K ~[2]byte](m map[K]int) {
	for k := range m {
		if tpFill(k[:]) {
			delete(m, k)
		}
	}
}
```

Create `analyzers/deletefunc/testdata/go122/closures.go`:

```go
package a

// From Go 1.22 each iteration has its own k and v, as each predicate call
// does, so a closure in the condition is judged by what it writes.

type key struct {
	n     int
	inner part
}

type part struct{ n int }

type ref struct{ p *part }

func readsOnly(m map[string]int) {
	for k, v := range m { // want `^loop deletes the entries of m that match a condition; use maps\.DeleteFunc\(m, <predicate>\) \(Go 1\.21\)$`
		if func() bool { return v > len(k) }() {
			delete(m, k)
		}
	}
}

func writesThroughPointer(m map[ref]int) {
	for k := range m { // want `use maps\.DeleteFunc\(m, <predicate>\)`
		if func() bool { k.p.n++; return true }() {
			delete(m, k)
		}
	}
}

func writesSliceElement(m map[string][]byte) {
	for k, v := range m { // want `use maps\.DeleteFunc\(m, <predicate>\)`
		if func() bool { v[0] = 0; return true }() {
			delete(m, k)
		}
	}
}

func writesOther(m map[string]int, n int) {
	for k := range m { // want `use maps\.DeleteFunc\(m, <predicate>\)`
		if func() bool { n++; return len(k) > n }() {
			delete(m, k)
		}
	}
}

func assignsKey(m map[string]int) {
	for k := range m {
		if func() bool { k = "y"; return true }() {
			delete(m, k)
		}
	}
}

func incrementsValue(m map[string]int) {
	for k, v := range m {
		if func() bool { v++; return v > 3 }() {
			delete(m, k)
		}
	}
}

func writesKeyField(m map[key]int) {
	for k := range m {
		if func() bool { k.n++; return true }() {
			delete(m, k)
		}
	}
}

func assignsKeyField(m map[key]int) {
	for k := range m {
		if func() bool { k.inner.n = 1; return true }() {
			delete(m, k)
		}
	}
}

func rangeAssignsKey(m, other map[string]int) {
	for k := range m {
		if func() bool {
			for k = range other {
			}
			return true
		}() {
			delete(m, k)
		}
	}
}

func rangeAssignsValue(m map[string]int, xs []int) {
	for k, v := range m {
		if func() bool {
			for _, v = range xs {
			}
			return v > 0
		}() {
			delete(m, k)
		}
	}
}

func typeParamArrayKey[K ~[2]int](m map[K]int) {
	for k := range m {
		if func() bool { k[0] = 1; return true }() {
			delete(m, k)
		}
	}
}
```

Create `analyzers/deletefunc/testdata/go122/go.mod`:

```
module a

go 1.22
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy go test -count=1 ./analyzers/deletefunc
```
Expected: a failure whose output contains `no non-test Go files` and `[build failed]` (for `analyzers/deletefunc`).

- [ ] **Step 3: Implement.**

Create `analyzers/deletefunc/deletefunc.go`:

```go
package deletefunc

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
)

const gate = "go1.21"

// perIteration is the version from which each loop iteration has its own k
// and v, as each call of the maps.DeleteFunc predicate does.
const perIteration = "go1.22"

// Analyzer reports for k, v := range m { if cond { delete(m, k) } }, which
// maps.DeleteFunc replaces.
var Analyzer = &analysis.Analyzer{
	Name: "deletefunc",
	Doc:  "reports a map loop that deletes only the entries matching a condition; use maps.DeleteFunc (Go 1.21)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-deletefunc",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		if !gover.FileAtLeast(pass, f, gate) {
			continue
		}
		fresh := gover.FileAtLeast(pass, f, perIteration)
		ast.Inspect(f, func(n ast.Node) bool {
			if loop, ok := n.(*ast.RangeStmt); ok {
				check(pass, loop, fresh)
			}
			return true
		})
	}
	return nil, nil
}

// check reports loop when it is for k[, v] := range m { if cond { delete(m, k) } }.
// info.Defs has k and v only when the loop declares them with :=, so the
// IsVar check on the delete key also rejects for k = range m. Before Go 1.22
// (fresh false) the loop shares one k and v across iterations, so a function
// literal in cond that mentions them could see a later iteration's values,
// which the predicate's own k and v never do; such a loop is skipped.
func check(pass *analysis.Pass, loop *ast.RangeStmt, fresh bool) {
	info := pass.TypesInfo
	if !exprident.IsRef(loop.X) {
		return
	}
	if _, ok := info.TypeOf(loop.X).Underlying().(*types.Map); !ok {
		return // a type-parameter map's underlying type is an interface
	}
	key, _ := loop.Key.(*ast.Ident)
	val, _ := loop.Value.(*ast.Ident)
	cond, call := soleDelete(info, loop.Body)
	if call == nil || !exprident.Same(info, call.Args[0], loop.X) || !stmtident.IsVar(info, call.Args[1], info.Defs[key]) {
		return
	}
	if writes(info, cond, info.Defs[key], info.Defs[val]) {
		return
	}
	if !fresh && captures(info, cond, info.Defs[key], info.Defs[val]) {
		return
	}
	m := types.ExprString(ast.Unparen(loop.X))
	pass.Reportf(loop.Pos(), "loop deletes the entries of %s that match a condition; use maps.DeleteFunc(%s, <predicate>) (Go 1.21)", m, m)
}

// soleDelete returns the condition and the delete call when body is exactly
// if cond { delete(...) }, with no init and no else.
func soleDelete(info *types.Info, body *ast.BlockStmt) (ast.Expr, *ast.CallExpr) {
	if len(body.List) != 1 {
		return nil, nil
	}
	ifs, ok := body.List[0].(*ast.IfStmt)
	if !ok || ifs.Init != nil || ifs.Else != nil || len(ifs.Body.List) != 1 {
		return nil, nil
	}
	stmt, ok := ifs.Body.List[0].(*ast.ExprStmt)
	if !ok {
		return nil, nil
	}
	call, ok := stmt.X.(*ast.CallExpr)
	if !ok || !objident.Builtin(info, call, "delete") {
		return nil, nil
	}
	return ifs.Cond, call
}

// writes reports whether cond can change key or val (design §5.5 condition
// 4): it assigns to, increments, decrements or takes the address of either, or
// of a part of either reached without a pointer, explicitly or implicitly
// (exprident.AddressOf). The predicate passed to maps.DeleteFunc gets its own
// copies, so the delete would see a different key.
func writes(info *types.Info, cond ast.Expr, key, val types.Object) bool {
	in := func(e ast.Expr) bool {
		return exprident.PartOf(info, e, func(root ast.Expr) bool {
			return stmtident.IsVar(info, root, key) || stmtident.IsVar(info, root, val)
		})
	}
	found := false
	ast.Inspect(cond, func(n ast.Node) bool {
		found = found || changes(info, n, in)
		return !found
	})
	return found
}

// captures reports whether cond holds a function literal that mentions key
// or val.
func captures(info *types.Info, cond ast.Expr, key, val types.Object) bool {
	found := false
	ast.Inspect(cond, func(n ast.Node) bool {
		if lit, ok := n.(*ast.FuncLit); ok {
			ast.Inspect(lit.Body, func(m ast.Node) bool {
				if id, ok := m.(*ast.Ident); ok {
					found = found || stmtident.IsVar(info, id, key) || stmtident.IsVar(info, id, val)
				}
				return !found
			})
		}
		return !found
	})
	return found
}

// changes reports whether n writes to, or takes the address of, an operand
// for which in is true.
func changes(info *types.Info, n ast.Node, in func(ast.Expr) bool) bool {
	switch n := n.(type) {
	case *ast.AssignStmt:
		return slices.ContainsFunc(n.Lhs, in)
	case *ast.IncDecStmt:
		return in(n.X)
	case *ast.RangeStmt:
		return n.Tok == token.ASSIGN && (in(n.Key) || in(n.Value))
	}
	x := exprident.AddressOf(info, n)
	return x != nil && in(x)
}
```

Create `analyzers/deletefunc/doc.go`:

```go
// Package deletefunc reports a map loop that deletes only the entries
// matching a condition, which Go 1.21 maps.DeleteFunc replaces
// (modern-go-guidelines; Phase 4 design §5.5).
package deletefunc
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy go test -count=1 ./analyzers/deletefunc
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/deletefunc` (one line per package).

- [ ] **Step 5: Register it, and add its `current/` fixture, golden line and RULES.md rows.**

Create `e2e/testdata/current/deletefunc.go`:

```go
package fixture

// Prune drops the negative entries of m; deletefunc wants maps.DeleteFunc.
func Prune(m map[string]int) {
	for k, v := range m {
		if v < 0 {
			delete(m, k)
		}
	}
}
```

Line 5 is the `for` loop; it fires `deletefunc` only.

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-ctxname"></a>TR-ctxname | `context.Context` parameter not named `ctx` | go-standards §13; design §6.2 | tricorder `ctxname` | ENFORCED | P1 |
```

with

```markdown
| <a id="tr-ctxname"></a>TR-ctxname | `context.Context` parameter not named `ctx` | go-standards §13; design §6.2 | tricorder `ctxname` | ENFORCED | P1 |
| <a id="tr-deletefunc"></a>TR-deletefunc | Map loop that deletes only the entries matching a condition → `maps.DeleteFunc` (no auto-fix) | modern-go-guidelines Go 1.21; D132; Phase 4 design §5.5 | tricorder `deletefunc` | ENFORCED | P4 |
```

Replacement 2 of 2. Replace

```markdown
| GS-74 | `maps.DeleteFunc`, `sync.OnceFunc`/`OnceValue` | modern-go-guidelines Go 1.21 | — | GAP | P4 |
```

with

```markdown
| GS-74 | `maps.DeleteFunc`, `sync.OnceFunc`/`OnceValue` | modern-go-guidelines Go 1.21 | tricorder `deletefunc` — missing: `sync.OnceFunc`/`OnceValue` (Phase 4 slice 4b task 5) | PARTIAL | P4 |
```

Replace the whole of `e2e/testdata/current/expected.txt` with:

```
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
	"github.com/jacaudi/tricorder/analyzers/ctxname"
```

with

```go
	"github.com/jacaudi/tricorder/analyzers/ctxname"
	"github.com/jacaudi/tricorder/analyzers/deletefunc"
```

Replacement 2 of 2. Replace

```go
		ctxname.Analyzer,
```

with

```go
		ctxname.Analyzer,
		deletefunc.Analyzer,
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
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
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy mkdir -p /tmp/go-tricorder-phase4a
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase4a/lint-cache.XXXXXX) bin/custom-gcl run"
```
Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy bash /tmp/go-tricorder-phase4a/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a /tmp/go-tricorder-phase4a/churn-out deletefunc
```
Expected: `stormglass … deletefunc=0`, `fleet-cli … deletefunc=0`, `diyddns … deletefunc=1` (design §4.1: `internal/server/service/passkey.go:171`).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy git add RULES.md analyzers/deletefunc analyzers/deletefunc/deletefunc.go analyzers/deletefunc/deletefunc_test.go analyzers/deletefunc/doc.go e2e/testdata/current/deletefunc.go e2e/testdata/current/expected.txt tricorder.go
rtk proxy git commit -m "feat(deletefunc): report map loops that delete only the entries matching a condition" -m "Phase 4 design §5.5, D132: for k := range m or for k, v := range m, declared with :=, over a map operand that is an identifier or selector chain, whose body is exactly if cond { delete(m, k) } with no init and no else, on the same map and the loop key, is reported at the for keyword with maps.DeleteFunc(<m>, <predicate>). A condition that can change k or v is skipped, because the predicate would get its own copies: one that assigns, increments, decrements or takes the address of k, v or a part of either reached without a pointer, explicitly or through an implicit & (a pointer-receiver method call such as k.norm(), or slicing an array key such as k[:]), as exprident.AddressOf and exprident.PartOf decide; a for k = range or for _, v = range inside a closure counts, and an element of a type-parameter key counts as an array element. Below Go 1.22 the loop shares one k and v across iterations, so a function literal in the condition that mentions either is skipped; a go1.22 fixture module covers the closures that are reported. Other side effects in the condition are fine, because maps.DeleteFunc runs the same loop. Ignored, each pinned by a fixture: the k = range form, a call or index as the map operand, type-parameter maps, a shadowed delete, a different map or key, extra statements, and negated or continue forms. Gated at go1.21; _test.go files are checked and generated files skipped. RULES.md gains TR-deletefunc, and GS-74 becomes PARTIAL until oncefunc lands in slice 4b. The upstream golden stays at 223. Churn: stormglass 0, fleet-cli 0, diyddns 1 (service/passkey.go:171)." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(deletefunc): report map loops that delete only the entries matching a condition`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 7: `appendclone` (design §5.6, D137; GS-65)

**Files:**
- Create: `analyzers/appendclone/appendclone.go`, `analyzers/appendclone/appendclone_test.go`, `analyzers/appendclone/doc.go`, `analyzers/appendclone/testdata/go120/a.go`, `analyzers/appendclone/testdata/go120/go.mod`, `analyzers/appendclone/testdata/go121/a.go`, `analyzers/appendclone/testdata/go121/a_test.go`, `analyzers/appendclone/testdata/go121/gen.go`, `analyzers/appendclone/testdata/go121/go.mod`, `analyzers/appendclone/testdata/go121/nested.go`, `e2e/testdata/current/appendclone.go`
- Modify: `RULES.md`, `e2e/testdata/current/expected.txt`, `tricorder.go`

**Interfaces:**
- Consumes: Task 2's `exprident.Same`, `exprident.IsInt`; Task 4's `exprident.Indexable`; `objident.Builtin` (existing).
- Produces: `appendclone.Analyzer` (name `appendclone`).

- [ ] **Step 1: Write the failing tests.** Two fixture modules: `testdata/go121` (the clip and nil forms, the `bytes.Clone` and `slices.Clone` messages, every Ignores bullet of design §5.6, a `_test.go` case and a generated file) and `testdata/go120` (below the gate, silent).

Create `analyzers/appendclone/appendclone_test.go`:

```go
package appendclone_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/appendclone"
)

func TestAppendclone(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go121"), appendclone.Analyzer, "./...")
}

func TestAppendcloneBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go120"), appendclone.Analyzer, "./...")
}
```

Create `analyzers/appendclone/testdata/go120/a.go`:

```go
package a

func belowGate(s []int) ([]int, []int) {
	return append(s[:0:0], s...), append([]int(nil), s...)
}
```

Create `analyzers/appendclone/testdata/go120/go.mod`:

```
module a

go 1.20
```

Create `analyzers/appendclone/testdata/go121/a.go`:

```go
package a

type T struct{ a int }

type S []int

type B []byte

func f() []int { return nil }

func id(s []int) []int { return s }

type holder struct{ items []T }

// Reported: the clip form, append(s[:0:0], s...).

func clip(s []int) []int {
	return append(s[:0:0], s...) // want `^append\(s\[:0:0\], s\.\.\.\) copies s; use slices\.Clone\(s\) \(Go 1\.21\)$`
}

func clipField(h holder) []T {
	return append(h.items[:0:0], h.items...) // want `^append\(h\.items\[:0:0\], h\.items\.\.\.\) copies h\.items; use slices\.Clone\(h\.items\) \(Go 1\.21\)$`
}

func clipIndex(m map[string][]int, k string) []int {
	return append(m[k][:0:0], m[k]...) // want `use slices\.Clone\(m\[k\]\) \(Go 1\.21\)$`
}

func clipNamed(s S) S {
	return append(s[:0:0], s...) // want `use slices\.Clone\(s\) \(Go 1\.21\)$`
}

func clipBytes(b []byte) []byte {
	return append(b[:0:0], b...) // want `^append\(b\[:0:0\], b\.\.\.\) copies b; use bytes\.Clone\(b\) \(Go 1\.21\)$`
}

func clipNamedBytes(b B) B {
	return append(b[:0:0], b...) // want `use slices\.Clone\(b\) \(Go 1\.21\)$`
}

func clipParen(s []int) []int {
	return append((s)[:0:0], (s)...) // want `^append\(s\[:0:0\], s\.\.\.\) copies s; use slices\.Clone\(s\) \(Go 1\.21\)$`
}

// Reported: the nil form, append([]T(nil), s...).

func nilConv(s []int) []int {
	return append([]int(nil), s...) // want `^append\(\[\]int\(nil\), s\.\.\.\) copies s; use slices\.Clone\(s\), which returns an empty non-nil slice where this returns nil for an empty non-nil s \(Go 1\.21\)$`
}

func nilConvCall() []int {
	return append([]int(nil), f()...) // want `copies f\(\); use slices\.Clone\(f\(\)\), which returns an empty non-nil slice where this returns nil for an empty non-nil f\(\) \(Go 1\.21\)$`
}

func nilConvStruct(s []T) []T {
	return append([]T(nil), s...) // want `use slices\.Clone\(s\), which returns`
}

func nilConvBytes(b []byte) []byte {
	return append([]byte(nil), b...) // want `^append\(\[\]byte\(nil\), b\.\.\.\) copies b; use bytes\.Clone\(b\), which returns an empty non-nil slice where this returns nil for an empty non-nil b \(Go 1\.21\)$`
}

func nilConvParen(s []int) []int {
	return append(([]int)(nil), s...) // want `^append\(\[\]int\(nil\), s\.\.\.\) copies s; use slices\.Clone\(s\), which returns`
}

func nilConvNamed(s S) S {
	return append(S(nil), s...) // want `^append\(S\(nil\), s\.\.\.\) copies s; use slices\.Clone\(s\), which returns`
}

func subSlice(s []int) []int {
	return append([]int(nil), s[1:]...) // want `use slices\.Clone\(s\[1:\]\), which returns`
}

// Not reported.

func emptyLiteral(s []int) []int {
	return append([]int{}, s...) // D137: non-nil for a nil s, often deliberate (JSON [])
}

func makeCopy(s []int) []int {
	return append(make([]int, 0, len(s)), s...) // D137: non-nil for a nil s
}

func growIdiom(n int) []byte {
	return append([]byte(nil), make([]byte, n)...) // an allocation idiom, not a copy
}

func sideEffect() []int {
	return append(f()[:0:0], f()...) // two calls: not effect-free
}

func differentSlices(a, b []int) []int {
	return append(a[:0:0], b...)
}

func twoElems(a, b int) []int {
	return append([]int(nil), a, b)
}

func noSpread(s []int, x int) []int {
	return append(s[:0:0], x)
}

func noSpreadAny(s []any) []any {
	return append(s[:0:0], s) // appends s as one element
}

func inPlace(s []int) []int {
	return append(s[:0], s...)
}

func lowBound(s []int) []int {
	return append(s[0:0:0], s...) // not the canonical s[:0:0]
}

func nonZeroHigh(s []int) []int {
	return append(s[:1:1], s...)
}

func nonZeroMax(s []int) []int {
	return append(s[:0:1], s...)
}

func namedConv(s S) []int {
	return append([]int(nil), s...) // the result type []int would become S
}

func fromString(str string) []byte {
	return append([]byte(nil), str...) // not a slice copy
}

func appendOnto(dst, src []int) []int {
	return append(dst, src...)
}

func nonNilConv(s []int, base []int) []int {
	return append([]int(base), s...) // the conversion of a value, not of nil
}

func callNotConv(s []int) []int {
	return append(id(nil), s...) // a call, not a conversion
}

func shadowed(s []int) []int {
	append := func(dst []int, src ...int) []int { return dst }
	return append(s[:0:0], s...)
}

// s[:n:0] compiles with a variable n but panics unless n is 0, where
// slices.Clone would not: not the clip form.
func variableHigh(s []int, n int) []int {
	return append(s[:n:0], s...)
}

const zero = 0

// s[:zero:zero] is not the literal clip form (D144).
func namedBounds(s []int) []int {
	return append(s[:zero:zero], s...)
}

// deref's message parenthesizes *p before slicing it.
func deref(p *[]int) []int {
	return append((*p)[:0:0], *p...) // want `^append\(\(\*p\)\[:0:0\], \*p\.\.\.\) copies \*p; use slices\.Clone\(\*p\) \(Go 1\.21\)$`
}
```

Create `analyzers/appendclone/testdata/go121/a_test.go`:

```go
package a

import "testing"

func TestCopy(t *testing.T) {
	s := []int{1, 2}
	c := append(s[:0:0], s...) // want `use slices\.Clone\(s\)`
	_ = c
}
```

Create `analyzers/appendclone/testdata/go121/gen.go`:

```go
// Code generated by hand; DO NOT EDIT.

package a

func genned(s []int) ([]int, []int) {
	return append(s[:0:0], s...), append([]int(nil), s...)
}
```

Create `analyzers/appendclone/testdata/go121/go.mod`:

```
module a

go 1.21
```

Create `analyzers/appendclone/testdata/go121/nested.go`:

```go
package a

// Calls inside a closure and a case clause are found like any other.
func nestedClone(s []int, op int) (func() []int, []int) {
	switch op {
	case 1:
		return nil, append(s[:0:0], s...) // want `use slices.Clone\(s\)`
	}
	return func() []int {
		return append([]int(nil), s...) // want `use slices.Clone\(s\)`
	}, nil
}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy go test -count=1 ./analyzers/appendclone
```
Expected: a failure whose output contains `no non-test Go files` and `[build failed]` (for `analyzers/appendclone`).

- [ ] **Step 3: Implement.**

Create `analyzers/appendclone/appendclone.go`:

```go
package appendclone

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
)

const gate = "go1.21"

// Analyzer reports append calls that copy a slice.
var Analyzer = &analysis.Analyzer{
	Name: "appendclone",
	Doc:  "reports append(s[:0:0], s...) and append([]T(nil), s...); use slices.Clone or bytes.Clone (Go 1.21)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-appendclone",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		if !gover.FileAtLeast(pass, f, gate) {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				check(pass, call)
			}
			return true
		})
	}
	return nil, nil
}

// check reports append(X, s...) when X is s[:0:0] or a conversion of nil. A
// spread append takes exactly two arguments, or it would not type-check.
func check(pass *analysis.Pass, call *ast.CallExpr) {
	info := pass.TypesInfo
	if !objident.Builtin(info, call, "append") || !call.Ellipsis.IsValid() {
		return
	}
	base, s := ast.Unparen(call.Args[0]), ast.Unparen(call.Args[1])
	if c, ok := s.(*ast.CallExpr); ok && objident.Builtin(info, c, "make") {
		return // append([]byte(nil), make([]byte, n)...) allocates; it copies nothing
	}
	// append's result has the type of its first argument, a slice; a string
	// s (append([]byte(nil), str...)) is never identical to it.
	if !types.Identical(info.TypeOf(s), info.TypeOf(call)) {
		return // not a copy of s, or the result type would change
	}
	clone := "slices.Clone"
	if types.Identical(info.TypeOf(s), types.NewSlice(types.Typ[types.Byte])) {
		clone = "bytes.Clone"
	}
	src := types.ExprString(s)
	if isClip(info, base, s) {
		pass.Reportf(call.Pos(), "append(%s[:0:0], %s...) copies %s; use %s(%s) (Go 1.21)", exprident.Indexable(s), src, src, clone, src)
		return
	}
	if typ, ok := nilConversion(info, base); ok {
		pass.Reportf(call.Pos(), "append(%s(nil), %s...) copies %s; use %s(%s), which returns an empty non-nil slice where this returns nil for an empty non-nil %s (Go 1.21)", types.ExprString(typ), src, src, clone, src, src)
	}
}

// isClip reports whether base is s2[:0:0] with s2 the same effect-free
// expression as s. Both the high and the max bound must be the constant 0:
// s[:n:0] with a variable n compiles but panics unless n is 0.
func isClip(info *types.Info, base, s ast.Expr) bool {
	se, ok := base.(*ast.SliceExpr)
	if !ok || se.Low != nil {
		return false
	}
	if !exprident.IsInt(info, se.High, 0) || !exprident.IsInt(info, se.Max, 0) {
		return false // s[:0] has no max; s[:1:1] keeps an element
	}
	return exprident.Same(info, se.X, s)
}

// nilConversion returns the type T when e converts nil to it, as []T(nil)
// does. A conversion takes exactly one argument, or it would not type-check.
func nilConversion(info *types.Info, e ast.Expr) (ast.Expr, bool) {
	c, ok := e.(*ast.CallExpr)
	if !ok || !info.Types[c.Fun].IsType() || !info.Types[c.Args[0]].IsNil() {
		return nil, false
	}
	return ast.Unparen(c.Fun), true
}
```

Create `analyzers/appendclone/doc.go`:

```go
// Package appendclone reports append(s[:0:0], s...) and append([]T(nil), s...),
// which copy a slice the way Go 1.21 slices.Clone does (modern-go-guidelines;
// Phase 4 design §5.6).
package appendclone
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy go test -count=1 ./analyzers/appendclone
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/appendclone` (one line per package).

- [ ] **Step 5: Register it, and add its `current/` fixture, golden line and RULES.md rows.**

Create `e2e/testdata/current/appendclone.go`:

```go
package fixture

// Copy returns a copy of names; appendclone wants slices.Clone.
func Copy(names []string) []string {
	return append(names[:0:0], names...)
}
```

Line 5 is the `append` call; it fires `appendclone` only.

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 2. Replace

```markdown
|---|---|---|---|---|---|
| <a id="tr-assertreuse"></a>TR-assertreuse | testify `assert.New(t)` / `require.New(t)` value bound to a parent test and used inside a `t.Run` subtest | samber/cc-skills-golang `testing SKILL.md:121`; go-standards §8.2; Phase 3 design §7.4 | tricorder `assertreuse` | ENFORCED | P3 |
```

with

```markdown
|---|---|---|---|---|---|
| <a id="tr-appendclone"></a>TR-appendclone | `append(s[:0:0], s...)` / `append([]T(nil), s...)` → `slices.Clone` / `bytes.Clone` (no auto-fix) | modern-go-guidelines Go 1.21; D132, D137; Phase 4 design §5.6 | tricorder `appendclone` | ENFORCED | P4 |
| <a id="tr-assertreuse"></a>TR-assertreuse | testify `assert.New(t)` / `require.New(t)` value bound to a parent test and used inside a `t.Run` subtest | samber/cc-skills-golang `testing SKILL.md:121`; go-standards §8.2; Phase 3 design §7.4 | tricorder `assertreuse` | ENFORCED | P3 |
```

Replacement 2 of 2. Replace

```markdown
| GS-65 | `slices.Clone` / `bytes.Clone` | modern-go-guidelines Go 1.20/1.21 | — (upstream fix not nil-preserving) | GAP | P4 (candidate) |
```

with

```markdown
| GS-65 | `slices.Clone` / `bytes.Clone` | modern-go-guidelines Go 1.20/1.21 | tricorder `appendclone` (`append(s[:0:0], s...)`, `append([]T(nil), s...)`) — missing: `append([]T{}, s...)` and `append(make([]T, 0, len(s)), s...)` (declined, D137: not nil-preserving) | PARTIAL | — |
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

	"github.com/jacaudi/tricorder/analyzers/assertreuse"
```

with

```go

	"github.com/jacaudi/tricorder/analyzers/appendclone"
	"github.com/jacaudi/tricorder/analyzers/assertreuse"
```

Replacement 2 of 2. Replace

```go
	return []*analysis.Analyzer{
```

with

```go
	return []*analysis.Analyzer{
		appendclone.Analyzer,
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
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
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy mkdir -p /tmp/go-tricorder-phase4a
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase4a/lint-cache.XXXXXX) bin/custom-gcl run"
```
Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy bash /tmp/go-tricorder-phase4a/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a /tmp/go-tricorder-phase4a/churn-out appendclone
```
Expected: `stormglass … appendclone=0`, `fleet-cli … appendclone=0`, `diyddns … appendclone=0` (design §4.1).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy git add RULES.md analyzers/appendclone analyzers/appendclone/appendclone.go analyzers/appendclone/appendclone_test.go analyzers/appendclone/doc.go e2e/testdata/current/appendclone.go e2e/testdata/current/expected.txt tricorder.go
rtk proxy git commit -m "feat(appendclone): report append calls that copy a slice" -m "Phase 4 design §5.6, D132, D134, D137: a spread append(X, s...) whose result type is identical to s's is reported at the call when X is s[:0:0], with literal bounds and s the same effect-free expression (exprident.Same), or a conversion of nil such as []T(nil). The clip form is identical to slices.Clone(s); the nil-form message names the one difference: Clone returns an empty non-nil slice where the append returns nil for an empty non-nil s. Exactly []byte suggests bytes.Clone, which has the same nil semantics. append([]T{}, s...) and append(make([]T, 0, len(s)), s...) are not reported (D137: not nil-preserving), nor append([]byte(nil), make([]byte, n)...), an allocation idiom, nor a string spread, nor s[:n:0], which panics unless n is 0. The message parenthesizes a dereference: (*p)[:0:0]. No package is skipped: std files carry no Go version, so the gate already silences them." -m "The current/ fixture adds appendclone.go:5. The upstream golden stays at 223 lines. Churn: stormglass 0, fleet-cli 0, diyddns 0." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(appendclone): report append calls that copy a slice`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 8: Slice-4a closing: local deltas, roadmap, README and decision range (design §9.4, §11, §12)

**Files:**
- Modify: `README.md`, `RULES.md`, `docs/designs/2026-09-27-go-tricorder-design.md`, `docs/proposed/modern-go-guidelines.md`, `docs/roadmap.md`

Test note: documentation only, no behaviour. The proof is Step 2's checks and `task ci` (whose `docs` snippet tests and `floor:check` still pass).

- [ ] **Step 1: Write the text.**

1. In `docs/proposed/modern-go-guidelines.md` (design §11: the 4a local deltas, after the existing bullets), make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```markdown
  auto-fixes literal cases.
```

with

```markdown
  auto-fixes literal cases.
- **`slices.Clone` / `bytes.Clone` (Go 1.21).** go-tricorder's `appendclone` reports
  `append(s[:0:0], s...)` and `append([]T(nil), s...)`, without a fix. The second differs for an
  empty non-nil `s`: `Clone` returns an empty non-nil slice, the append returns nil.
  `append([]T{}, s...)` is not reported: it returns a non-nil empty slice for a nil `s`, which is
  often deliberate (JSON `[]`), and upstream's rewrite of it broke callers (golang/go#73557).
- **`clear` (Go 1.21).** `clearloop` reports a delete-every-key loop and a zero-every-element
  loop. Maps whose keys can hold NaN are not reported: `clear` also removes NaN keys, which a
  `delete` loop cannot. For an array, write `clear(a[:])`; it is not reported.
- **`slices.Index` / `IndexFunc`, `slices.Max` / `Min`, `slices.Reverse` (Go 1.21).**
  `sliceindex`, `minmaxloop` and `reverseloop` report the canonical hand loops. Float Max/Min
  loops are not reported: a NaN makes the loop and `slices.Max` disagree. `slices.Max` panics on
  an empty slice, as `s[0]` does.
- **`maps.DeleteFunc` (Go 1.21).** `deletefunc` reports `for k, v := range m { if cond { delete(m, k) } }`.
```

2. In `docs/roadmap.md` (design §12: the Phase 4 status and slice 4a done), make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```markdown
version-gated.
```

with

```markdown
version-gated.

**Status:** designed in `docs/designs/2026-10-14-go-tricorder-phase4-design.md` (D131–D151) and
run as two slices, 4a and 4b, each with its own plan and local merge.
- **Slice 4a done** (`docs/plans/2026-10-14-go-tricorder-phase4a-implementation.md`): the
  `gcl:build` toolchain-freshness check (D148); `internal/exprident` and `internal/stmtident`;
  the analyzers `clearloop`, `sliceindex`, `minmaxloop`, `reverseloop`, `deletefunc` and
  `appendclone`; their `modern-go-guidelines` local deltas.
```

3. In `README.md` (design §12: the rule count and the layout list), make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file.

Replacement 1 of 2. Replace

```markdown
  internal/panicident/ functions that recover a panic
```

with

```markdown
  internal/panicident/ functions that recover a panic
  internal/exprident/  effect-free expressions, their equality, and address-taking
  internal/stmtident/  index loops and statement lists the idiom rules share
```

Replacement 2 of 2. Replace

```markdown
The thirty tricorder rules are listed in `RULES.md` under "go-tricorder analyzers". golangci-lint
```

with

```markdown
The thirty-six tricorder rules are listed in `RULES.md` under "go-tricorder analyzers". golangci-lint
```

4. In `docs/designs/2026-09-27-go-tricorder-design.md` (design §12: the D42(1) amendment note), make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```markdown
| D42 | Plan-gate rulings (`docs/research/plan-gate-1.md`) | (1) `internal/scope` single-sources "skip generated files; test files per rule" (§4.2), so analyzers depend on x/tools, `internal/gover`, `internal/scope` and (amended by Phase 2 D43 and Phase 3 D65, D88, D94, D96, D106 and D110) `internal/typeident`, `internal/enumident`, `internal/cobraident`, `internal/flagident`, `internal/varident`, `internal/constident`, `internal/objident`, `internal/testident` and `internal/panicident`. (2) Shell logic lives in `scripts/floor-check.sh` and `scripts/mgg-snapshot.sh`. (3) A fourth snippet, `docs/proposed/snippets/secret` (D40). (4) e2e fixtures `current/` and `go118/` both use package `fixture` (byte-identical gated files). (5) `task ci` also runs `e2e`. (6) `httptimeout` and `tlsfloor` report at the offending key when one is present (`Timeout: 0`, `MinVersion` below 1.3) and at the literal otherwise, and skip positional literals (vet `composites` already reports those). (7) §13.2's snippet writes `{"status":%q}`, not `%s`, so the JSON string is quoted and escaped. (8) Registering an analyzer is an additive edit (one import, one list entry), not a rewrite, so no `Kind:` mark or blind A/B applies. (9) The Viper pattern decodes with `viper.DecodeHook(mapstructure.TextUnmarshallerHookFunc(), …)`; without it `slog.Level` fails to decode from `"info"` (verified) | Each keeps the design's intent; recorded so the reviewers and the D8 diff see them |
```

with

```markdown
| D42 | Plan-gate rulings (`docs/research/plan-gate-1.md`) | (1) `internal/scope` single-sources "skip generated files; test files per rule" (§4.2), so analyzers depend on x/tools, `internal/gover`, `internal/scope` and (amended by Phase 2 D43, Phase 3 D65, D88, D94, D96, D106 and D110, and Phase 4 D136) `internal/typeident`, `internal/enumident`, `internal/cobraident`, `internal/flagident`, `internal/varident`, `internal/constident`, `internal/objident`, `internal/testident`, `internal/panicident`, `internal/exprident` and `internal/stmtident`. (2) Shell logic lives in `scripts/floor-check.sh` and `scripts/mgg-snapshot.sh`. (3) A fourth snippet, `docs/proposed/snippets/secret` (D40). (4) e2e fixtures `current/` and `go118/` both use package `fixture` (byte-identical gated files). (5) `task ci` also runs `e2e`. (6) `httptimeout` and `tlsfloor` report at the offending key when one is present (`Timeout: 0`, `MinVersion` below 1.3) and at the literal otherwise, and skip positional literals (vet `composites` already reports those). (7) §13.2's snippet writes `{"status":%q}`, not `%s`, so the JSON string is quoted and escaped. (8) Registering an analyzer is an additive edit (one import, one list entry), not a rewrite, so no `Kind:` mark or blind A/B applies. (9) The Viper pattern decodes with `viper.DecodeHook(mapstructure.TextUnmarshallerHookFunc(), …)`; without it `slog.Level` fails to decode from `"info"` (verified) | Each keeps the design's intent; recorded so the reviewers and the D8 diff see them |
```

5. In `RULES.md` (design §9.4: the header's decision range), make this replacement. The "Replace" text appears exactly once in the file.

Replacement 1 of 1. Replace

```markdown
`docs/designs/2026-09-28-go-tricorder-phase2-design.md` (D43–D56) and
`docs/designs/2026-09-28-go-tricorder-phase3-design.md` (D57–D130).
```

with

```markdown
`docs/designs/2026-09-28-go-tricorder-phase2-design.md` (D43–D56),
`docs/designs/2026-09-28-go-tricorder-phase3-design.md` (D57–D130) and
`docs/designs/2026-10-14-go-tricorder-phase4-design.md` (D131–D151).
```

- [ ] **Step 2: Check the text.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy grep -c 'The thirty-six tricorder rules' README.md
rtk proxy sh -c "grep -cE '^\t\t[a-z]+\.Analyzer,$' tricorder.go"
rtk proxy sh -c "grep -E '\| (GAP|PARTIAL) \| P4' RULES.md | cut -d'|' -f2"
```
Expected: `1`; then `36` (the README count matches `All()`); then exactly these seven row IDs, all slice 4b's (design §9.3): `GS-63`, `GS-74`, `GS-77`, `GS-79`, `GS-83`, `GS-86`, `EG-D2`.

- [ ] **Step 3: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

- [ ] **Step 4: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
rtk proxy git add docs/proposed/modern-go-guidelines.md docs/roadmap.md README.md docs/designs/2026-09-27-go-tricorder-design.md RULES.md
rtk proxy git commit -m "docs: slice-4a local deltas, roadmap, README and decision range" -m "Phase 4 design §11, §12 and §9.4: docs/proposed/modern-go-guidelines.md gains the four slice-4a local deltas (slices.Clone and bytes.Clone; clear; slices.Index, Max, Min and Reverse; maps.DeleteFunc). The roadmap's Phase 4 section records the design (D131-D151) and slice 4a done. The README counts thirty-six rules and lists internal/exprident and internal/stmtident. The Phase 1 design's D42(1) note names D136 and the two packages, and the RULES.md header names the Phase 4 design. No finding changes." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `docs: slice-4a local deltas, roadmap, README and decision range`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

## Slice done criteria (design §10.3)

The controller runs these itself after Task 8's review is clean, and shows each output in the
handoff.

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase4a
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
5. Exactly the seven slice-4b row IDs `GS-63`, `GS-74`, `GS-77`, `GS-79`, `GS-83`, `GS-86`,
   `EG-D2`: every row design §9.3 assigns to 4a has its new cells, and no 4a row is left at
   `GAP | P4` or `PARTIAL | P4` (GS-74 is PARTIAL `P4` until 4b-5, by design).
6. `config verify` prints nothing and exits 0; `floor:check` prints ten `ok` lines.

## Parked gate findings

From plan gates 1 and 2. Each is recorded here with why it is not fixed in this
slice; the slice handoff lists them.

| Finding | Why parked |
|---|---|
| Minor 7 (DRY): `clearloop`'s shadowed-`clear` check repeats `newval`'s "predeclared name is the builtin at pos" lookup; an `objident` helper fits | Two copies (tier A, but the second consumer is an existing analyzer): the natural time is task 4b-3, which edits `newval` |
| Minor 8 (spec text): design §5.2's known false positive ("C reassigns s") also applies to `for i := range s` with `s[i]` in C, not only to the `range len(s)` and three-clause spellings | Design text, not code; the false positive is the same and is suppressible. Recorded for the 4b closing task's design notes |
| Minor 9 (cohesion): `IsInt` could live in `constident` and `IsVar` in `objident` | D136 settled the two packages with jacaudi's approval; moving them is a later refactor if a third consumer appears |
| Minor 5 (KISS): `reverseloop`'s `swapsEnds` builds a `[4]ast.Expr` with `append` | Readability preference; correct and tested |
| Gate 2 principles minor 4: in `sliceindex`'s index form, a call in `C` can mutate `s[i]` before `C` reads it, while `IndexFunc` passes the element read before the call | Same class as minor 8 (a call in `C` with side effects on `s`); rare and suppressible. Recorded with minor 8 for the design notes |
| Gate 2 principles minor 7: `reverseloop.lenOf` / `stmtident.lenArg`, and the "delete removes the loop's key" check in `clearloop` and `deletefunc` | Tier B, two copies each, similar shape: decide on a third |
