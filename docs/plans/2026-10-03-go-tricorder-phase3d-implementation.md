# go-tricorder Phase 3, slice 3d: constructors and build — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development
> (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use
> checkbox (`- [ ]`) syntax for tracking.

**Goal:** Land slice 3d, the last slice of Phase 3: the four text fixes carried from the slice-3c
review (design D119), three new tricorder analyzers (`optionstyle`, `buildererr`, `versionvars`),
revive `argument-limit`, the go-standards text they need, and the RULES.md rows that prove them,
so that no RULES.md row is left at `GAP | P3` and Phase 3 is done.

**Architecture:**
- **Text fixes (design D119).** Task 0 changes two comments, one local name and two RULES.md
  cells. No finding changes.
- **Analyzers (design §8.1, §8.3, §8.4).** Each is one `analyzers/<rule>/` package plus one line
  in `All()` (Phase 1 §4.1), and lands with its analysistest data, its `e2e/testdata/current/`
  fixture and golden line, its RULES.md rows and the upstream-golden check. No new helper
  package: Task 1 adds `typeident.IsError` (design D126), which `optionstyle` and `buildererr`
  share with `enumtext` and `fatalloop`.
- **Config (design §8.2, §8.3, D61, D76, D82).** Task 2 enables revive `argument-limit` with
  `arguments: [5]` and excludes it in `_test.go`; Task 4 lets gochecknoglobals accept `commit` and
  `date`. Each exclusion carries a `# deviation:` head comment (`task floor:check` item 10).
- **Text (design §10.6, §10.11, §10.12, §12).** Task 3 writes §5.2 and Appendix D (sticky
  errors), Task 4 the §13.1 server snippet and its text, and Task 5's script the §5.1 and §9.2
  wording, the roadmap (Phase 3 done), the README rule count and the decision range.

**Tech Stack:**
- Go 1.27.1 host toolchain; the module targets `go 1.26.0`.
- `golang.org/x/tools v0.50.0`.
- golangci-lint v2.14.0 (revive v1.17.0, gochecknoglobals v0.2.2), built as `bin/custom-gcl`
  with the tricorder plugin.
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
> - No task in this slice is `Kind: refactor` or `Kind: rewrite`, so there is no blind A/B.
> - For Task 5, also paste **Slice done criteria**. The controller runs those criteria itself after
>   Task 5's review is clean; the builder does not.
> - **The final whole-branch review (owner's instructions, 2026-09-30 and 2026-10-02, carried to
>   this slice).** In addition to the usual integration review: (1) instruct the reviewer to verify
>   every decision this slice rests on (design D61, D68, D70, D76, D81, D82, D89, D118, D119–D127, and
>   this plan's rulings) and every factual claim in the branch against Go best practice and
>   industry standards, with sources, and to list what it could not verify; (2) vet the branch
>   against KISS, DRY, SOLID, YAGNI and Patchbay with the `ponytail:ponytail` skill loaded, with a
>   verdict per principle.
> - At the handoff, show jacaudi the D72 go-standards diff: run
>   `rtk proxy git -C ~/src/github/go-tricorder diff main...feat/go-tricorder-phase3d -- docs/proposed`
>   before the merge.

**Run contract:** (verbatim from the design, §14, with `<x>` = `d`; agreed with jacaudi 2026-09-28)
- **Integration:** (a) merge locally into `main` when green, then remove the worktree.
- **Base branch:** `main`. Each slice forks from `main` after the previous slice has merged (D57).
- **Remote / forge:** none. `git remote get-url origin` prints "No such remote 'origin'", so there is no push and no PR.
- **Ownership:** github.com/jacaudi/tricorder (the intended path) is owned by the user; moot for option (a).
- **Direct push to base branch:** never.
- **Branch / worktree:** `feat/go-tricorder-phase3d` at `.worktrees/feat/go-tricorder-phase3d`.
- **Sanctioned test command:** `task ci`. The detector's first match is `task test`; `ci` is the full gate, as in Phase 2.
- **Sanctioned environment:** host toolchain (Go 1.27.1, task 3.53.1, git 2.50.1). There is no `.devcontainer/`.
- **New dependencies:** none in the root module. Test-only: `e2e/testdata/current/go.mod` gains `github.com/stretchr/testify v1.12.1` in slice 3c (§11.1).
- **Outside the worktree:** read-only churn copies of stormglass, fleet-cli and diyddns, made in the session scratchpad from the D58 commits. Never write to those repos, and never run their tasks. `~/.config/reference/` and `~/.claude/` are never written; D72 needs jacaudi's yes before any copy to `~/.config/reference/`.
- **Network:** allowed for `golangci-lint custom`, module downloads and `govulncheck`.
- **Boundaries:** 8 h wall clock per run; dispatch cap 6 × tasks + 6; 2 h without a task completing.
- **Between slices:** each run ends with its handoff (the Rulings list and the D72 go-standards diff). jacaudi starts the next slice's session.

## Global Constraints

These apply to every task. The per-task briefs repeat none of them, so read this section first.

- **Worktree.** `WT` is `~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d`.
  - Every relative path in this plan is relative to `$WT`.
  - When you create or edit a file with an editing tool, give it the absolute path under `$WT`.
  - Write only inside `$WT`. The one exception is the scratch directory
    `/tmp/go-tricorder-phase3d/`, for the edit script, the churn script, the churn
    copies and reports, and the fresh lint caches.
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
  fixture file that was added, so a cached run can report a stale result. Every `go test` in this
  plan carries the flag; keep it when you re-run a test yourself.
- **Pins.**
  - The root `go.mod` stays `go 1.26.0`. Its direct requires are exactly
    `golang.org/x/tools v0.50.0` and `github.com/golangci/plugin-module-register v0.1.2`;
    `pins_test.go` enforces this.
  - This slice adds no dependency anywhere.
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
    again, report BLOCKED with the task's changes staged.
  - After every commit, `git cat-file -p HEAD | grep -c '^gpgsig '` must print `1`.
  - Every commit message ends with exactly this trailer line:
    `Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>`.
    This line wins over any attribution your own harness suggests; do not add a second one, and
    add no other trailer.
  - No `https://claude.ai/code/session_` link anywhere in a commit message.
- **Tests first.** Every task that changes behaviour shows its failing test before the
  implementation (TDD). Task 0 changes no behaviour: the proof is that every existing test passes
  unchanged, and its Test note says so. Task 2 is configuration: its test is the upstream golden,
  which fails on the new `argument-limit` line before `-update`. Task 5 is documentation only;
  its Test note says what proves it.
- **Golden files.**
  - `e2e/testdata/upstream/expected.txt` is only ever written by
    `go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update`.
    Never hand-edit it.
  - `e2e/testdata/current/expected.txt` is hand-maintained. Each task gives its full new content;
    replace the whole file with it.
- **Config.** Only Task 2 (revive `argument-limit` and its `_test.go` exclusion) and Task 4 (the
  gochecknoglobals exclusion) change `config/golangci.yml`, each exactly as its steps show. Never
  enable revive `string-format`, `gofumpt`, `gci`, `funcorder`, `decorder` or revive
  `bare-return`.
- **Analyzer boundaries (design D65, D94, D96, D106, D110).** An analyzer imports only
  `golang.org/x/tools`, the standard library and
  `internal/{gover,scope,typeident,enumident,cobraident,flagident,varident,constident,objident,testident,panicident}`.
  It never imports another analyzer.
- **Go style.** The code in this plan already follows the Go 1.26 modern-Go guidelines and lints
  clean under `config/golangci.yml`. Type it exactly; change it only where a step tells you to.
- **Done.** Every task ends with `task ci` passing: `fmt:check`, `tidy:check`, `lint`, `vuln`,
  `test`, `floor:check` and `e2e`. Tasks 0–4 also run the self-lint once more on a fresh cache,
  and so does a fix round that changes Go code:
  `rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3d/lint-cache.XXXXXX) bin/custom-gcl run"`,
  which must print `0 issues.`. Each block that runs it starts with
  `rtk proxy mkdir -p /tmp/go-tricorder-phase3d`, so the cache directory can always be made.
- **Churn (design D58, §11.2).** The run contract's "session scratchpad" for this run is the
  fixed directory `/tmp/go-tricorder-phase3d/`, because a builder has no access to
  the planning session's scratchpad path.
  - Churn is measured only with `/tmp/go-tricorder-phase3d/churn.sh`, whose content is
    below. Before each use, write the file with an editing tool (overwrite if present); it is the
    same file every time.
  - It takes the worktree, a report directory and one or more rules, and prints one line per
    corpus: `<corpus> total=<n> <rule>=<n> …`. A rule of another linter is written
    `linter:prefix`: `revive:argument-limit` counts revive's `argument-limit: ` findings (design
    §11.2).
  - It lints `git archive` copies at pinned commits, made under `/tmp/go-tricorder-phase3d/corpora/` on first
    use, so the corpus repos are only ever read.
  - Compare only the per-rule counts with the task's `Expected:`, never the totals.
  - Run one churn at a time: two runs with the same report directory clobber each other.

```bash
#!/usr/bin/env bash
# churn.sh WT OUT RULE [RULE...] prints, for each Phase 3 churn corpus (design D58),
# the total findings and the count of each named rule, linting a read-only copy
# made with git archive at the pinned commit under
# /tmp/go-tricorder-phase3d/corpora. A RULE is a tricorder rule name, or linter:prefix for another
# linter (revive:argument-limit selects FromLinter=="revive" with the prefix
# "argument-limit: ", design §11.2). OUT is a directory for the JSON reports, so
# runs with different OUT directories do not clobber each other.
set -euo pipefail
wt=$1
outdir=$2
shift 2
root=/tmp/go-tricorder-phase3d/corpora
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
		case $rule in
		*:*) linter=${rule%%:*}; prefix=${rule#*:} ;;
		*) linter=tricorder; prefix=$rule ;;
		esac
		count=$(jq --arg l "$linter" --arg p "$prefix: " '[.Issues[] | select(.FromLinter == $l and (.Text | startswith($p)))] | length' "$out")
		line="$line $rule=$count"
	done
	echo "$line"
done
```

- **Starting or resuming a task.**
  - A fresh dispatch of a task starts with this check. Run:
    ```bash
    # raw output
    cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
    rtk proxy mkdir -p /tmp/go-tricorder-phase3d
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
    (design §9.2). The four suppressions Task 4 makes go on lines that end in no comment, and
    the scratch build produced no unpredicted line.
  - If `task ci` fails after a task's changes, fix only within that task's files. If the failure
    is elsewhere, report BLOCKED with the failing command's output.
  - `git revert` of a task's commits undoes it. Never force-push; there is no remote.

## File structure

| File | Task | Responsibility |
|---|---|---|
| `RULES.md`, `analyzers/integtag/integtag.go`, `analyzers/cobrahelp/cobrahelp.go`, `internal/objident/objident.go` | 0 | The slice-3c text fixes (design D119) |
| `internal/typeident/{typeident,typeident_test}.go` | 1 | `IsError`, "the type is exactly `error`" (design D126), and its table test |
| `analyzers/enumtext/enumtext.go`, `analyzers/fatalloop/fatalloop.go` | 1 | The two existing copies of that check, switched to `typeident.IsError` |
| `analyzers/optionstyle/**` | 1 | Option constructors (design §8.1, D68, D121) |
| `e2e/testdata/upstream/up083/up083.go`, `config/golangci.yml` | 2 | `ConnectAll` and revive `argument-limit` with its `_test.go` exclusion (design §8.2, D82, D125) |
| `analyzers/buildererr/**`, `docs/proposed/go-standards.md` (§5.2, Appendix D) | 3 | Builders with sticky errors (design §8.4, §10.6, D122) |
| `analyzers/versionvars/**`, `config/golangci.yml`, `docs/proposed/snippets/cmd/server/main.go`, `docs/proposed/go-standards.md` (§13.1) | 4 | Version variables in `main` (design §8.3, §10.12, D70, D76, D81, D123, D124) |
| `e2e/testdata/upstream/{up028/mainform/main.go,up049/cmd/up049/main.go,up050/up050.go,up068/cmd/tool/main.go}` | 4 | Design §9.2's four suppressions |
| `tricorder.go` | 1, 3, 4 | One import and one `All()` line per analyzer |
| `e2e/testdata/current/{optionstyle.go,buildererr.go,cmd/tool/main.go}`, `e2e/testdata/current/expected.txt` | 1, 3, 4 | The `current/` fixtures and their golden |
| `e2e/testdata/upstream/expected.txt` | 1, 2 | Upstream golden (+2 lines, then +1: 220 → 222 → 223) |
| `RULES.md` | 0–5 | TR, GS and UP rows (design §9, D119); the header's decision range |
| `docs/proposed/go-standards.md`, `docs/roadmap.md`, `README.md` | 5 | Slice-3d text (design §10.11, §12, D127) |

**Plan-level rulings.** These are recorded here so that no builder has to decide them. Each one
that reads the design's wording one particular way says so; the slice handoff lists them for jacaudi.
Every question about what a rule reports was decided by jacaudi before execution (design
D119–D127); none is left as a ruling.
- **No task replaces an existing file whole, and none carries a `Kind:` mark.** Every edit to an
  existing file is a targeted replace step. The one exception is `e2e/testdata/current/expected.txt`,
  replaced whole in Tasks 1, 3 and 4 by the Global Constraints' golden rule: each replacement is
  the previous content plus that task's one line, kept sorted, as a registry entry is (Phase 1
  D42(8)), as in slices 3a–3c. It is not a rewrite.
- **`typeident.IsError` lands in Task 1** (design D126), with its own red and green step before
  `optionstyle`'s. Task 1 is still one commit (D73).
- **Test layout** follows design D91: the three analyzers need only the standard library and use a
  module-layout `testdata/a/go.mod`. `versionvars` has a second fixture module, `testdata/b`, whose
  module path holds an exempt element. Analyzer tests are external `<rule>_test` packages;
  `TestIsError` sits in package `typeident`, beside `TestIsAndIsOrPtr`.
- **Red-step text.** An external analyzer test fails with `no non-test Go files`, and the
  in-package `TestIsError` fails to compile with `undefined: IsError`: in both, the code under
  test does not exist yet. Task 2's red step is the upstream golden test.
- **Report positions.** `optionstyle` reports the naming and no-value findings at the
  constructor's name, and a pointer parameter at its name, or at its type when it is unnamed
  (design §8.1). `buildererr` reports at the method's name (§8.4). `versionvars` reports at
  `func main`'s name (§8.3, gate B3).
- **The `current/` fixtures fire only their own rule.** `optionstyle.go`'s line 9 is `Retries`,
  `buildererr.go`'s line 13 is `Build`, and `cmd/tool/main.go`'s line 3 is `func main`.
- **TR Source cells** follow design §9.5. `buildererr`'s is §9.5's literal text,
  `go-standards §5.2; Phase 3 design §8.4`. The other two follow §9.5's form and name the
  decisions that shape each rule: `go-standards §5.1; D68, D121; Phase 3 design §8.1` and
  `go-standards §9.2; D70, D76, D81, D123, D124; Phase 3 design §8.3`.
- **UP-83's interim cells after Task 1** are design §9.3's; Task 2 gives it §9.1's.
- **Task 2 changes no Go code**, so it has no mutation pass: its proof is the golden line, the
  churn, and a count showing no `argument-limit` finding in a test file.
- **The RULES.md header and the roadmap's status line say `D57–D127`** after Task 5, the design's
  current decision range. Design §9.5's "closing tasks touch no RULES.md row" still holds: the
  header is not a row.
- **D89 holds:** UP-19's call-site clause is already on the roadmap's Phase 5 list, so Task 5
  adds nothing for it, although design §12 still says "3d … adds UP-19's call-site clause".
- **Fix rounds add commits.** Design D73's "one commit per task" is the task's own commit; a fix
  round after a critic's review adds a signed commit on top, so the review loop can diff the fix
  (SDD). Never amend or squash.
- **Churn numbers in commit bodies** are the task's `Expected:` values. If the measured values
  differ, report them; the controller rules on it, and the commit body then carries the measured
  numbers. Measured against the design's estimates: `optionstyle` 0 / 0 / 0 (0),
  `argument-limit` 5 / 10 / 26 (5 / 10 / 26), `buildererr` 0 / 0 / 0 (~0), `versionvars`
  1 / 1 / 2 (1 / 1 / 2). go-tricorder itself stays at 0 for each.
- **Verified before writing.** Every file in this plan was built in a scratch copy of the branch
  base, one signed commit per task. With all six tasks applied, `task ci` passed there, the
  upstream golden had 223 lines, and `grep -E '\| GAP \| P3' RULES.md` printed nothing. Each
  analyzer's guards were mutation-tested there with the scratch copy's own mutants and both gate
  reviews' (about 130 in all): every guard's mutant is killed, and the survivors are a guard that
  cannot fail on type-checked code, the report order (which analysistest does not observe; a
  comment says why the slice stays) and an equivalent control. Every fixture case kills a mutant
  or pins a reading of design D121, D122 or D124. The plan text was generated from those commits, and its step
  objects were replayed on a second clean clone: after every task the replayed tree was
  identical to the scratch copy's commit for that task.

## Plan gate 1 dispositions

Plan gate 1 was two `sr-eng-review` reviews of the plan's first revision. The correctness review
replayed the plan from its rendered text on a fresh clone: all six trees were identical to the
scratch copy's, every `Expected:` matched, every anchor was unique, and 70 mutants left five
survivors. The principles review (jacaudi's instruction: KISS, DRY, SOLID, YAGNI and Patchbay, with
the ponytail skill loaded) read the built code, re-ran the scratch copy's 57 mutants and its own.
Neither found a Blocking issue. Their findings, and what this revision did:

| Finding | Disposition |
|---|---|
| Principles S1 (KISS): `optionstyle` walked the syntax tree's parameter list beside the `types.Signature` it already had | Fixed: one loop over `sig.Params().Variables()`, reporting at `types.Var.Pos()`; the messages and report lines are unchanged |
| Principles S2: `optionstyle`'s one-method interface guard had no fixture for an interface with no method, whose mutant panics | Fixed: `MakeEmpty` returns an empty interface type and is not reported |
| Correctness S1, principles M4: five guards survived mutation (the `types.Unalias` calls in `optionstyle` and `buildererr`, and `buildererr`'s two-result check) | Fixed: alias fixtures in both analyzers (`Through`, `WithAliasPtr`, `AliasB`) and `Wide.Mixed`; every mutant from both reviews is killed |
| Correctness S2: the final-review instruction named D119–D125 only | Fixed: it names D118 and D119–D127 |
| Principles M1 (DRY): `versionvars` spelled the three names twice | Fixed: the message is built from the one list |
| Principles M2, correctness M1: the roadmap cited D118 for `typeident.IsError` | Fixed: D126 |
| Principles M3: the Architecture section said no new helper | Fixed: it names `typeident.IsError` |
| Principles M5: `buildererr`'s report order depends on its `order` slice, which no test observes | Fixed: a comment says why it exists (x/tools sorts no diagnostics) |
| Principles M6: `typeident`'s package doc predated `IsError` and `SecretName` | Fixed in Task 1 |
| Correctness M2: the parked list called the decision range parked while Task 5 updates it | Fixed: see Parked gate findings |
| Correctness M3: the TR-buildererr Source cell added D122 to design §9.5's text | Fixed: §9.5's text |
| Correctness M5: two commit bodies claimed facts no step produces (Task 0's churn, Task 3's appendix lint) | Fixed: both sentences removed; the planning session verified both |
| Correctness M6: "each `want` pattern is the whole message" | Fixed: a regular expression matched against the message |
| Correctness M4, M7, M8 and principles M7, M8 | Parked below, with the reason |

---

### Task 0: Slice-3c text fixes: GS-29 cell, `integtag` and `Builtin` docs, `cobrahelp` name (design D119)

**Files:**
- Modify: `RULES.md`, `analyzers/integtag/integtag.go`, `analyzers/cobrahelp/cobrahelp.go`,
  `internal/objident/objident.go`

**Interfaces:**
- Consumes: nothing.
- Produces: nothing. No exported name, signature or message changes.

**Test note:** no behaviour changes (design D119): two doc comments, one local variable name and
two RULES.md cells. The proof is that the existing tests of the three packages and `task ci` pass
unchanged, and that the upstream golden stays at 220 lines.

- [ ] **Step 1: Edit the four files.**

1. In `RULES.md`, the GS-29 row's Enforced-by cell names the writes `testrelpath` does not report,
   and the TR-integtag Rule cell says why a legacy `// +build` line alone is reported (design §4.4,
   Task 0's wording). Make these 2 replacements, in this order.

   Replacement 1 of 2. Replace

```
| <a id="tr-httptimeout"></a>TR-httptimeout | `http.Client` literal without `Timeout` | go-standards §15.1; design §6.4 | tricorder `httptimeout` | ENFORCED | P1 |
| <a id="tr-integtag"></a>TR-integtag | `_integration_test.go` file whose `//go:build` line does not require the `integration` tag | go-standards §8.1; Phase 3 design §7.1 | tricorder `integtag` | ENFORCED | P3 |
| <a id="tr-libpanic"></a>TR-libpanic | `panic` in library code outside `Must*`, `init` and recovering functions | go-standards §4.5; D36, D79, D85, D87; Phase 3 design §5.6 | tricorder `libpanic` | ENFORCED | P3 |
```

   with

```
| <a id="tr-httptimeout"></a>TR-httptimeout | `http.Client` literal without `Timeout` | go-standards §15.1; design §6.4 | tricorder `httptimeout` | ENFORCED | P1 |
| <a id="tr-integtag"></a>TR-integtag | `_integration_test.go` file whose `//go:build` line does not require the `integration` tag (a legacy `// +build` line alone is reported: go-standards §8.1 requires the `//go:build` form) | go-standards §8.1; Phase 3 design §7.1 | tricorder `integtag` | ENFORCED | P3 |
| <a id="tr-libpanic"></a>TR-libpanic | `panic` in library code outside `Must*`, `init` and recovering functions | go-standards §4.5; D36, D79, D85, D87; Phase 3 design §5.6 | tricorder `libpanic` | ENFORCED | P3 |
```

   Replacement 2 of 2. Replace

```
| GS-28 | `*_integration_test.go` has `//go:build integration` | go-standards §8.1 | tricorder `integtag` | ENFORCED | P3 |
| GS-29 | `t.TempDir`; never write to the repo from tests | go-standards §8.1 | usetesting (MkdirTemp, CreateTemp, Chdir); tricorder `testrelpath` — missing: computed relative paths (concatenations and other non-constant forms) | PARTIAL | — |
| GS-30 | Test file next to code, same package | go-standards §8.1 | — | GAP | unscheduled |
```

   with

```
| GS-28 | `*_integration_test.go` has `//go:build integration` | go-standards §8.1 | tricorder `integtag` | ENFORCED | P3 |
| GS-29 | `t.TempDir`; never write to the repo from tests | go-standards §8.1 | usetesting (MkdirTemp, CreateTemp, Chdir); tricorder `testrelpath` — missing: computed relative paths (concatenations and other non-constant forms), the `os` writers it does not list (`os.Link`, `os.Truncate`, `os.Chmod`, `os.Chtimes`), `ioutil.WriteFile`, and a write before `t.Chdir` in the same function | PARTIAL | — |
| GS-30 | Test file next to code, same package | go-standards §8.1 | — | GAP | unscheduled |
```

2. In `analyzers/integtag/integtag.go`, the `Analyzer` doc comment says why a legacy `// +build`
   line alone is reported. The `Doc` string and the message do not change. Replace

```

// Analyzer reports integration test files that build without the
// integration tag.
var Analyzer = &analysis.Analyzer{
```

   with

```

// Analyzer reports an _integration_test.go file whose //go:build line does not
// require the integration tag. A file with only a legacy // +build line is
// reported too: go-standards §8.1 requires the //go:build form, which gofmt has
// written since Go 1.17.
var Analyzer = &analysis.Analyzer{
```

3. In `analyzers/cobrahelp/cobrahelp.go`, the string of missing field names no longer shadows the
   `fields` map. Replace

```
	if len(missing) > 0 {
		fields := strings.Join(missing, " and ")
		pass.Reportf(lit.Pos(), "runnable command without %s; set %s, agents read help text (go-standards §6.2)", fields, fields)
	}
```

   with

```
	if len(missing) > 0 {
		names := strings.Join(missing, " and ")
		pass.Reportf(lit.Pos(), "runnable command without %s; set %s, agents read help text (go-standards §6.2)", names, names)
	}
```

4. In `internal/objident/objident.go`, `Builtin`'s doc comment says a predeclared type name matches a
   conversion. Replace

```

// Builtin reports whether call invokes the predeclared function name, such
// as panic, looking through parentheses around the callee.
func Builtin(info *types.Info, call *ast.CallExpr, name string) bool {
```

   with

```

// Builtin reports whether call invokes the predeclared identifier name,
// looking through parentheses around the callee. name is normally a builtin
// function such as panic; a predeclared type name such as string matches a
// conversion.
func Builtin(info *types.Info, call *ast.CallExpr, name string) bool {
```

- [ ] **Step 2: Run the existing tests**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy go test -count=1 ./analyzers/integtag/ ./analyzers/cobrahelp/ ./internal/objident/
```
Expected: three lines, `ok  	github.com/jacaudi/tricorder/analyzers/integtag`, `ok  	github.com/jacaudi/tricorder/analyzers/cobrahelp`
and `ok  	github.com/jacaudi/tricorder/internal/objident`. No test changed, so they pass unchanged.

- [ ] **Step 3: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.
Run the block exactly as written (Global Constraints, "Reading `task ci`").

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy mkdir -p /tmp/go-tricorder-phase3d
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3d/lint-cache.XXXXXX) bin/custom-gcl run"
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected: `0 issues.` (the self-lint again on a fresh cache: `task lint` reuses a cache keyed on
package sources, so only a fresh one proves the new code runs on every package), then
`220 e2e/testdata/upstream/expected.txt`.

- [ ] **Step 4: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy git add RULES.md analyzers/integtag/integtag.go analyzers/cobrahelp/cobrahelp.go internal/objident/objident.go
rtk proxy git commit -m "fix: slice-3c text fixes (GS-29 cell, integtag and Builtin docs, cobrahelp name)" -m "Phase 3 design D119, task 3d-0. RULES.md GS-29 names the writes testrelpath does not report: the os writers it does not list (os.Link, os.Truncate, os.Chmod, os.Chtimes), ioutil.WriteFile, and a write before t.Chdir in the same function. integtag's Analyzer comment and TR Rule cell say a legacy +build line alone is reported because go-standards 8.1 requires the go:build form; the message is unchanged. cobrahelp's string of missing field names is renamed names, so it no longer shadows the fields map. objident.Builtin's doc says a predeclared type name matches a conversion. No finding changes: the upstream golden stays at 220 lines." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `fix: slice-3c text fixes (GS-29 cell, integtag and Builtin docs, cobrahelp name)`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 1: `typeident.IsError` and `optionstyle` (design §8.1, D68, D121, D126; GS-14, GS-15, UP-83)

**Files:**
- Create: `analyzers/optionstyle/doc.go`, `analyzers/optionstyle/optionstyle.go`, `analyzers/optionstyle/optionstyle_test.go`, `analyzers/optionstyle/testdata/a/go.mod`,
  `analyzers/optionstyle/testdata/a/a.go`, `analyzers/optionstyle/testdata/a/a_test.go`, `analyzers/optionstyle/testdata/a/other/other.go`,
  `e2e/testdata/current/optionstyle.go`
- Modify: `internal/typeident/typeident.go`, `internal/typeident/typeident_test.go`,
  `internal/typeident/doc.go`,
  `analyzers/enumtext/enumtext.go`, `analyzers/fatalloop/fatalloop.go`, `tricorder.go`,
  `e2e/testdata/current/expected.txt`, `e2e/testdata/upstream/expected.txt` (by `-update` only),
  `RULES.md`

**Interfaces:**
- Consumes: `scope.Files(pass *analysis.Pass, tests bool) []*ast.File` (existing): the pass's files,
  generated files excluded, and `_test.go` files only when `tests` is true; all three analyzers
  pass `false` (design §8.1, §8.3, §8.4: `_test.go` is ignored).
- Produces:
  - `typeident.IsError(t types.Type) bool` (design D126): true for the predeclared `error` type
    or an alias of it; false for a named type whose underlying type is `error` and for a concrete
    type that implements `error`. Task 3's `buildererr` uses it.
  - `optionstyle.Analyzer` (name `optionstyle`).

- [ ] **Step 1: Write the failing `IsError` test.**

In `internal/typeident/typeident_test.go`, add `TestIsError` at the end of the file. Replace

```
	}
}
```

   with

```
	}
}

func TestIsError(t *testing.T) {
	errType := types.Universe.Lookup("error").Type()
	pkg := types.NewPackage("example.com/e", "e")
	alias := types.NewAlias(types.NewTypeName(token.NoPos, pkg, "Err", nil), errType)
	named := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "MyErr", nil), errType.Underlying(), nil)

	tests := []struct {
		name string
		typ  types.Type
		want bool
	}{
		{name: "error", typ: errType, want: true},
		{name: "alias", typ: alias, want: true},
		{name: "named_error_underlying", typ: named, want: false},
		{name: "pointer", typ: types.NewPointer(errType), want: false},
		{name: "basic", typ: types.Typ[types.String], want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsError(tt.typ); got != tt.want {
				t.Errorf("IsError(%s) = %t, want %t", tt.typ, got, tt.want)
			}
		})
	}
}
```

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy go test -count=1 ./internal/typeident/
```
Expected: a failure whose output contains `undefined: IsError` and `FAIL`.

- [ ] **Step 3: Implement `IsError`.**

1. In `internal/typeident/typeident.go`, add `IsError` at the end of the file. Replace

```
	return Is(t, path, name)
}
```

   with

```
	return Is(t, path, name)
}

// IsError reports whether t is the predeclared error type, or an alias of it.
// A named type whose underlying type is error, and a concrete type that
// implements error, are not.
func IsError(t types.Type) bool {
	return types.Identical(t, types.Universe.Lookup("error").Type())
}
```

2. In `internal/typeident/doc.go`, the package doc covers `IsError` and `SecretName` as well
   as the named-type checks. Replace

```
// Package typeident identifies named types by import path and type name,
// looking through type aliases.
package typeident
```

   with

```
// Package typeident identifies types for the analyzers that check them: named
// types by import path and type name, looking through type aliases, the
// predeclared error type, and the Secret type's name.
package typeident
```

- [ ] **Step 4: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy go test -count=1 ./internal/typeident/
```
Expected: `ok  	github.com/jacaudi/tricorder/internal/typeident`.

- [ ] **Step 5: Switch `enumtext` and `fatalloop` to it.** Design D126: `optionstyle` is the third copy of the check, so the two
existing copies call the helper. No finding changes; their existing tests prove it.

1. In `analyzers/enumtext/enumtext.go`, import `typeident`, call it in `isMarshalText` and
   `isUnmarshalText`, and delete the local `isError`. Make these 4 replacements, in this order.

   Replacement 1 of 4. Replace

```
	"github.com/jacaudi/tricorder/internal/scope"
)
```

   with

```
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)
```

   Replacement 2 of 4. Replace

```
	return sig.Params().Len() == 0 && sig.Results().Len() == 2 &&
		isByteSlice(sig.Results().At(0).Type()) && isError(sig.Results().At(1).Type())
}
```

   with

```
	return sig.Params().Len() == 0 && sig.Results().Len() == 2 &&
		isByteSlice(sig.Results().At(0).Type()) && typeident.IsError(sig.Results().At(1).Type())
}
```

   Replacement 3 of 4. Replace

```
	return sig.Params().Len() == 1 && !sig.Variadic() && sig.Results().Len() == 1 &&
		isByteSlice(sig.Params().At(0).Type()) && isError(sig.Results().At(0).Type())
}
```

   with

```
	return sig.Params().Len() == 1 && !sig.Variadic() && sig.Results().Len() == 1 &&
		isByteSlice(sig.Params().At(0).Type()) && typeident.IsError(sig.Results().At(0).Type())
}
```

   Replacement 4 of 4. Replace

```
}

func isError(t types.Type) bool {
	return types.Identical(t, types.Universe.Lookup("error").Type())
}
```

   with

```
}
```

2. In `analyzers/fatalloop/fatalloop.go`, import `typeident` and call it in `isSetup`. Make these 2 replacements, in this order.

   Replacement 1 of 2. Replace

```
	"github.com/jacaudi/tricorder/internal/testident"
)
```

   with

```
	"github.com/jacaudi/tricorder/internal/testident"
	"github.com/jacaudi/tricorder/internal/typeident"
)
```

   Replacement 2 of 2. Replace

```
	}
	return types.Identical(info.TypeOf(id), types.Universe.Lookup("error").Type())
}
```

   with

```
	}
	return typeident.IsError(info.TypeOf(id))
}
```

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy go test -count=1 ./analyzers/enumtext/ ./analyzers/fatalloop/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/enumtext` and `ok  	github.com/jacaudi/tricorder/analyzers/fatalloop`. No test
changed, so they pass unchanged.

- [ ] **Step 6: Write the failing `optionstyle` test.**

Create `analyzers/optionstyle/optionstyle_test.go`:

```go
package optionstyle_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/optionstyle"
)

func TestOptionstyle(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), optionstyle.Analyzer, "./...")
}
```

Create `analyzers/optionstyle/testdata/a/go.mod`:

```
module a

go 1.26
```

Create `analyzers/optionstyle/testdata/a/other/other.go`, another package of the fixture module: a struct the
fixture points at, and an option type that is not the analyzed package's:

```go
package other

// Peer is a struct from another package.
type Peer struct{ Addr string }

// Option is an option type declared in this package; a.Remote returns it.
type Option func(*Peer)
```

Create `analyzers/optionstyle/testdata/a/a.go`. Each `want` pattern is a regular expression matched against the message:

```go
package a

import "a/other"

type config struct{ n int }

// Option is a func option type.
type Option func(*config)

// ErrOption is a func option type with an error result.
type ErrOption func(*config) error

// IfaceOption is an interface option type.
type IfaceOption interface{ apply(*config) }

// marker carries the one unexported method; EmbedOption's method set is that
// method alone.
type marker interface{ apply(*config) }

// EmbedOption is an interface option type through an embedded interface.
type EmbedOption interface{ marker }

// GenOption is a generic func type: its declared parameter *T is not a
// pointer to a struct, so it is not an option type.
type GenOption[T any] func(*T)

// OptAlias is an alias of an option type.
type OptAlias = Option

// Not option types.
type (
	ValOption  func(config)
	TwoParams  func(*config, int)
	BoolResult func(*config) bool
	PtrInt     func(*int)
	Exported   interface{ Apply(*config) }
	TwoMethods interface {
		apply(*config)
		check(*config)
	}
	NoParamIface interface{ apply() }
	Empty        any
)

// cfgPtr and intPtr are aliases of pointer types: the checks look through them.
type (
	cfgPtr           = *config
	AliasParamOption func(cfgPtr)
	intPtr           = *int
)

func With2(n int) Option { return nil }

func WithPeer(p *other.Peer) Option { return nil }

func WithPtrs(ps ...*int) Option { return nil }

func SetName(name string) Option { return nil } // want `option SetName implies mutation after construction; name it WithName \(go-standards §5\.1\)`

func Name(name string) Option { return nil } // want `option Name is not named With…; name it WithName \(go-standards §5\.1\)`

func Setup(n int) Option { return nil } // want `option Setup is not named With…; name it WithSetup \(go-standards §5\.1\)`

func Set(n int) Option { return nil } // want `option Set is not named With…; name it WithSet \(go-standards §5\.1\)`

func WithoutTLS(n int) Option { return nil } // want `option WithoutTLS is not named With…; name it WithWithoutTLS \(go-standards §5\.1\)`

func Retries(n int) ErrOption { return nil } // want `option Retries is not named With…; name it WithRetries`

func Level(n int) IfaceOption { return nil } // want `option Level is not named With…; name it WithLevel`

func Embedded(n int) EmbedOption { return nil } // want `option Embedded is not named With…; name it WithEmbedded`

func Aliased(n int) OptAlias { return nil } // want `option Aliased is not named With…; name it WithAliased`

func Verbose() Option { return nil } // want `option Verbose is not named With…; name it WithVerbose` `option Verbose takes no value; take one, as in WithFailFast\(enable bool\) \(Google Go style: variadic options\)`

func WithDebug() Option { return nil } // want `option WithDebug takes no value`

type Mode int

func WithLimit(n *int) Option { return nil } // want `option WithLimit takes a pointer to int; take the value \(go-standards §5\.1\)`

func WithMode(m *Mode) Option { return nil } // want `option WithMode takes a pointer to Mode; take the value`

func WithErr(e *error) Option { return nil } // want `option WithErr takes a pointer to error; take the value`

func WithDouble(c **config) Option { return nil } // want `option WithDouble takes a pointer to \*config; take the value`

func WithAny[T any](v *T) Option { return nil } // want `option WithAny takes a pointer to T; take the value`

func WithBoth(a, b *int) Option { return nil } // want `option WithBoth takes a pointer to int` `option WithBoth takes a pointer to int`

func WithUnnamed(*int) Option { return nil } // want `option WithUnnamed takes a pointer to int`

func Remote() other.Option { return nil }

func Generic() GenOption[config] { return nil }

func withHidden() Option { return nil }

func (c *config) Clone() Option { return nil }

func MakeVal() ValOption        { return nil }
func MakeTwo() TwoParams        { return nil }
func MakeBool() BoolResult      { return nil }
func MakePtrInt() PtrInt        { return nil }
func MakeExp() Exported         { return nil }
func MakeTwoM() TwoMethods      { return nil }
func MakeNoParam() NoParamIface { return nil }
func MakeEmpty() Empty          { return nil }
func Pair() (Option, error)     { return nil, nil }

func Through(n int) AliasParamOption { return nil } // want `option Through is not named With…; name it WithThrough \(go-standards §5\.1\)`

func WithAliasPtr(p intPtr) Option { return nil } // want `option WithAliasPtr takes a pointer to int; take the value \(go-standards §5\.1\)`

// WithSplit's parameter is on its own line, so the report must be at the
// parameter, not at the function's name.
func WithSplit(
	n *int, // want `option WithSplit takes a pointer to int; take the value \(go-standards §5\.1\)`
) Option {
	return nil
}
```

What the cases prove, by function:
- `SetName`, `Name`, `Setup`, `Set`, `WithoutTLS`: the `Set` message only for the word `Set`
  (`^Set[A-Z0-9]`); every other name that does not start with the word `With` gets the generic
  message (design D121). `With2`: a digit after `With` ends the word.
- `Retries`, `Level`, `Embedded`, `Aliased`: the option types — a func with an `error` result, an
  interface of one unexported method, that interface through an embedded interface, and a
  result that is an alias of an option type (D121).
- `Verbose`, `WithDebug`: the no-value report, alone and beside the naming report.
- `WithLimit`, `WithMode`, `WithErr`, `WithDouble`, `WithAny`, `WithBoth`, `WithUnnamed`,
  `WithSplit`: a
  pointer to a non-struct type is reported, per parameter name, at the type when unnamed, with
  the element printed relative to the package; `WithSplit` puts its parameter on its own line, so
  the report's line is the parameter's, not the function's; a pointer to a type parameter, an interface or a
  pointer counts (D121).
- `WithPeer`, `WithPtrs`: a pointer to another package's struct is allowed, and a variadic
  parameter is a slice, not a pointer (D121).
- `Through`, `WithAliasPtr`: types are looked through aliases — an option type whose parameter
  is an alias of `*config`, and a parameter whose type is an alias of `*int`.
- `Remote`, `Generic`, `withHidden`, `Clone`, `Pair`: not constructors of this package's option
  types — another package's option type, a generic option type judged by its declaration, an
  unexported function, a method, two results (D121).
- `MakeVal`, `MakeTwo`, `MakeBool`, `MakePtrInt`, `MakeExp`, `MakeTwoM`, `MakeNoParam`: types that
  are not option types, one for each part of design §8.1's definition. `MakeEmpty`: an interface
  with no method is not one either, and must not crash the check.

Create `analyzers/optionstyle/testdata/a/a_test.go`, which the rule must skip:

```go
package a

func SetTest() Option { return nil }
```

- [ ] **Step 7: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy go test -count=1 ./analyzers/optionstyle/
```
Expected: a failure whose output contains `no non-test Go files` and `FAIL`.

- [ ] **Step 8: Implement.**

Create `analyzers/optionstyle/doc.go`:

```go
// Package optionstyle reports functional-option constructors that are not
// named With…, that take a pointer to a non-struct type, or that take no
// value (go-standards §5.1).
package optionstyle
```

Create `analyzers/optionstyle/optionstyle.go`:

```go
package optionstyle

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports option constructors that break go-standards §5.1.
var Analyzer = &analysis.Analyzer{
	Name: "optionstyle",
	Doc:  "reports an option constructor not named With…, taking a pointer to a non-struct, or taking no value (go-standards §5.1)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-optionstyle",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Recv != nil || !fd.Name.IsExported() {
				continue
			}
			fn, ok := pass.TypesInfo.Defs[fd.Name].(*types.Func)
			if !ok {
				continue
			}
			if res := fn.Signature().Results(); res.Len() != 1 || !isOption(pass.Pkg, res.At(0).Type()) {
				continue
			}
			check(pass, fn)
		}
	}
	return nil, nil
}

// check reports option constructor fn. A parameter is reported at its name,
// or at its type when it has none: go/types positions an unnamed parameter
// there.
func check(pass *analysis.Pass, fn *types.Func) {
	name := fn.Name()
	switch {
	case startsWord(name, "With"):
	case startsWord(name, "Set"):
		pass.Reportf(fn.Pos(), "option %s implies mutation after construction; name it With%s (go-standards §5.1)", name, strings.TrimPrefix(name, "Set"))
	default:
		pass.Reportf(fn.Pos(), "option %s is not named With…; name it With%s (go-standards §5.1)", name, name)
	}
	params := fn.Signature().Params()
	if params.Len() == 0 {
		pass.Reportf(fn.Pos(), "option %s takes no value; take one, as in WithFailFast(enable bool) (Google Go style: variadic options)", name)
	}
	for v := range params.Variables() {
		if elem, ok := nonStructPointer(v.Type()); ok {
			pass.Reportf(v.Pos(), "option %s takes a pointer to %s; take the value (go-standards §5.1)", name, types.TypeString(elem, types.RelativeTo(pass.Pkg)))
		}
	}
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
// whose underlying type is not a struct.
func nonStructPointer(t types.Type) (types.Type, bool) {
	ptr, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return nil, false
	}
	if _, isStruct := ptr.Elem().Underlying().(*types.Struct); isStruct {
		return nil, false
	}
	return ptr.Elem(), true
}

// startsWord reports whether name is prefix followed by an upper-case ASCII
// letter or a digit, so Setup does not start with the word Set.
func startsWord(name, prefix string) bool {
	rest, ok := strings.CutPrefix(name, prefix)
	return ok && rest != "" && ('A' <= rest[0] && rest[0] <= 'Z' || '0' <= rest[0] && rest[0] <= '9')
}
```

- [ ] **Step 9: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy go test -count=1 ./analyzers/optionstyle/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/optionstyle`.

- [ ] **Step 10: Register it, add its fixture, golden lines and RULES rows.**

1. In `tricorder.go`:

   - insert `	"github.com/jacaudi/tricorder/analyzers/optionstyle"` directly after the line `	"github.com/jacaudi/tricorder/analyzers/nogoinctor"`
     (in the import block);

   - insert `		optionstyle.Analyzer,` directly after the line `		nogoinctor.Analyzer,`
     (in `All()`).

2. Create `e2e/testdata/current/optionstyle.go`:

```go
package fixture

type dialSettings struct{ retries int }

// DialOption configures a dial.
type DialOption func(*dialSettings)

// Retries sets the retry count; optionstyle wants WithRetries.
func Retries(n int) DialOption {
	return func(s *dialSettings) { s.retries = n }
}
```

   Line 9 is `Retries`, which is not named `With…`.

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
```

4. In `RULES.md`, add the TR-optionstyle row, mark GS-14 and GS-15 enforced, and give UP-83 its
   interim cells (design §9.3, §9.4). Make these 3 replacements, in this order.

   Replacement 1 of 3. Replace

```
| <a id="tr-nogoinctor"></a>TR-nogoinctor | Goroutine started in a `New*` function or `Build` method | go-standards §13, §5.2; design §6.8 | tricorder `nogoinctor` | ENFORCED | P1 |
| <a id="tr-persistflag"></a>TR-persistflag | Persistent cobra flag other than `json`, `verbose`, `config` and `log-format` → define it with `cmd.Flags()` | go-standards §6, §7; D80; Phase 3 design §6.2 | tricorder `persistflag` | ENFORCED | P3 |
```

   with

```
| <a id="tr-nogoinctor"></a>TR-nogoinctor | Goroutine started in a `New*` function or `Build` method | go-standards §13, §5.2; design §6.8 | tricorder `nogoinctor` | ENFORCED | P1 |
| <a id="tr-optionstyle"></a>TR-optionstyle | Option constructor not named `With…`, taking a pointer to a non-struct type, or taking no value | go-standards §5.1; D68, D121; Phase 3 design §8.1 | tricorder `optionstyle` | ENFORCED | P3 |
| <a id="tr-persistflag"></a>TR-persistflag | Persistent cobra flag other than `json`, `verbose`, `config` and `log-format` → define it with `cmd.Flags()` | go-standards §6, §7; D80; Phase 3 design §6.2 | tricorder `persistflag` | ENFORCED | P3 |
```

   Replacement 2 of 3. Replace

```
| GS-13 | Actionable error messages | go-standards §4.4 | revive `error-strings`/ST1005 (format only) | PARTIAL | unscheduled |
| GS-14 | Options named `WithFoo`, never `SetFoo` | go-standards §5.1 | — | GAP | P3 |
| GS-15 | Options take values, not pointers | go-standards §5.1 | — | GAP | P3 |
| GS-16 | Builder chains ≤ ~6 calls | go-standards §5.2 | — | GAP | unscheduled |
```

   with

```
| GS-13 | Actionable error messages | go-standards §4.4 | revive `error-strings`/ST1005 (format only) | PARTIAL | unscheduled |
| GS-14 | Options named `WithFoo`, never `SetFoo` | go-standards §5.1 | tricorder `optionstyle` | ENFORCED | P3 |
| GS-15 | Options take values, not pointers | go-standards §5.1 | tricorder `optionstyle` | ENFORCED | P3 |
| GS-16 | Builder chains ≤ ~6 calls | go-standards §5.2 | — | GAP | unscheduled |
```

   Replacement 3 of 3. Replace

```
| UP-82 | Don't write generics with only one instantiation | GD#generics | — (single instantiation needs a whole-program view) | NOT-STATIC | P6 |
| UP-83 | Many params → option struct or functional options (Uber: ≥3 args); options take a value (`FailFast(bool)`) | U#functional-options, GB#function-argument-lists, GB#variadic-options | — (argument count, option values; open conflict: builders vs option structs) | GAP | P3 |
| UP-84 | Copy slices/maps at API boundaries | U#copy-slices-and-maps-at-boundaries | — (copying slices and maps at API boundaries) | GAP | P5 |
```

   with

```
| UP-82 | Don't write generics with only one instantiation | GD#generics | — (single instantiation needs a whole-program view) | NOT-STATIC | P6 |
| UP-83 | Many params → option struct or functional options (Uber: ≥3 args); options take a value (`FailFast(bool)`) | U#functional-options, GB#function-argument-lists, GB#variadic-options | tricorder `optionstyle` — missing: argument count (revive `argument-limit`, Phase 3 slice 3d task 2) | PARTIAL | P3 |
| UP-84 | Copy slices/maps at API boundaries | U#copy-slices-and-maps-at-boundaries | — (copying slices and maps at API boundaries) | GAP | P5 |
```

5. Regenerate the upstream golden:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
```
Expected: the last line starts with `ok  	github.com/jacaudi/tricorder/e2e`, and the block exits 0.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected:
- the diff adds exactly these two identical lines and removes none:
  - `+tricorder/optionstyle up083/up083.go:19`
  - `+tricorder/optionstyle up083/up083.go:19`
- `wc -l` prints `222 e2e/testdata/upstream/expected.txt`.

Line 19 is `FailFast`, which is reported twice: it is not named `With…` and it takes no value.
Both are UP-83's evidence (design §9.1), so they are never suppressed. Any other new line
falls under the Global Constraints' failure rule.

- [ ] **Step 11: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.
Run the block exactly as written (Global Constraints, "Reading `task ci`"). `TestUpstreamStatusMatchesEvidence` passes: UP-83 is
PARTIAL and has golden lines.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy mkdir -p /tmp/go-tricorder-phase3d
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3d/lint-cache.XXXXXX) bin/custom-gcl run"
```
Expected: `0 issues.` (the self-lint again on a fresh cache: `task lint` reuses a cache keyed on
package sources, so only a fresh one proves the new code runs on every package).

- [ ] **Step 12: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy bash /tmp/go-tricorder-phase3d/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d /tmp/go-tricorder-phase3d/churn-out optionstyle enumtext fatalloop
```
Expected: `stormglass … optionstyle=0 enumtext=0 fatalloop=18`,
`fleet-cli … optionstyle=0 enumtext=3 fatalloop=34`, `diyddns … optionstyle=0 enumtext=4 fatalloop=32`.
`enumtext` and `fatalloop` are unchanged from slice 3c: the `IsError` switch changes no finding.

- [ ] **Step 13: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy git add analyzers/optionstyle internal/typeident analyzers/enumtext/enumtext.go analyzers/fatalloop/fatalloop.go tricorder.go e2e/testdata/current/optionstyle.go e2e/testdata/current/expected.txt e2e/testdata/upstream/expected.txt RULES.md
rtk proxy git commit -m "feat(optionstyle): report option constructors not named With, taking a non-struct pointer or no value" -m "Phase 3 design 8.1, D68 and D121: an exported package-level function whose one result is an option type of its package (a func taking a pointer to a struct, with no result or an error result, or an interface of one unexported method taking one) is reported when its name does not start with the word With (a Set name gets the mutation message), for each parameter that is a pointer to a non-struct type, and when it takes no value. Parameters are walked through go/types, each reported at its own position. The D121 readings are pinned by fixtures: a generic option type is judged by its declaration, an embedded interface counts, a variadic parameter is not a pointer, Setup, Set and WithoutTLS get the generic message, an alias of an option type counts, aliases of pointer types are looked through, and an empty interface is not an option type. D126: this is the third copy of the is-exactly-error check (D118), so it moves to typeident.IsError, which enumtext and fatalloop now call; their findings are unchanged, and the typeident package doc names it. GS-14 and GS-15 ENFORCED; UP-83 PARTIAL until task 2 (design 9.3). The upstream golden gains 2 identical lines at up083.go:19 (220 -> 222). Churn: stormglass 0, fleet-cli 0, diyddns 0; enumtext 0/3/4 and fatalloop 18/34/32 unchanged." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(optionstyle): report option constructors not named With, taking a non-struct pointer or no value`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 2: revive `argument-limit` (design §8.2, D61, D82, D125; UP-83)

**Files:**
- Modify: `e2e/testdata/upstream/up083/up083.go`, `config/golangci.yml`,
  `e2e/testdata/upstream/expected.txt` (by `-update` only), `RULES.md`

**Interfaces:**
- Consumes: nothing.
- Produces: nothing for later tasks. From this task on, revive reports a function declaration
  with 6 or more named parameters outside `_test.go` files.

**Test note:** configuration. The test is the upstream golden: with the fixture and the setting
in place it fails on exactly the new `argument-limit` line before `-update` (red), and passes
after it (green). revive v1.17.0 counts parameter names in function declarations only, so an
unnamed parameter counts 0 (design §8.2).

- [ ] **Step 1: Add the fixture function.**

In `e2e/testdata/upstream/up083/up083.go`, append `ConnectAll` at the end of the file. Its six
parameters take a `timeoutSeconds int`, so the file keeps its single `import "fmt"` and no existing
line moves (design D125). Replace

```
	return s.failFast && addr != ""
}
```

   with

```
	return s.failFast && addr != ""
}

// ConnectAll returns a connection string with every setting spelled out.
func ConnectAll(host string, port int, user string, retries int, tls bool, timeoutSeconds int) string { // UP-83: 6 parameters (reported at the D61 threshold)
	return fmt.Sprintf("%s@%s:%d?retries=%d&tls=%t&timeout=%ds", user, host, port, retries, tls, timeoutSeconds)
}
```

- [ ] **Step 2: Enable the setting.**

In `config/golangci.yml`, add the revive rule after `max-control-nesting`, and its `_test.go`
exclusion, with its `# deviation:` head comment, after the `dot-imports` test exclusion. Make these 2 replacements, in this order.

   Replacement 1 of 2. Replace

```
            - 5

```

   with

```
            - 5
        # UP-83 (U#functional-options, GB#function-argument-lists; Phase 3 D61): 6+ parameters
        # need an option struct, functional options or a builder.
        - name: argument-limit
          arguments: [5]

```

   Replacement 2 of 2. Replace

```
        text: "^dot-imports: "
      # deviation: var Analyzer is the go/analysis idiom; inert in consumer repos (D27).
```

   with

```
        text: "^dot-imports: "
      # deviation: argument-limit targets APIs; wide test helpers are not flagged (UP-83, Phase 3 D82).
      - path: _test\.go
        linters:
          - revive
        text: "^argument-limit: "
      # deviation: var Analyzer is the go/analysis idiom; inert in consumer repos (D27).
```

- [ ] **Step 3: Run the golden test to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected
```
Expected: a failure whose output contains these two lines, and `FAIL`:
```
        reported, not in the golden:
        revive/argument-limit up083/up083.go:33
```
and no other line under `reported, not in the golden:` or `in the golden, not reported:`.

- [ ] **Step 4: Update the golden and the UP-83 row.**

1. Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected: `ok  	github.com/jacaudi/tricorder/e2e`, then a diff that adds exactly this one line and removes none:
- `+revive/argument-limit up083/up083.go:33`

then `223 e2e/testdata/upstream/expected.txt`. `optionstyle`'s two lines stay at `up083.go:19`.
The line is UP-83's evidence (design §9.1), so it is never suppressed.

2. In `RULES.md`, give the UP-83 row its final cells (design §9.1): `revive argument-limit` joins
   `optionstyle`, and the Phase becomes `—`. Replace

```
| UP-82 | Don't write generics with only one instantiation | GD#generics | — (single instantiation needs a whole-program view) | NOT-STATIC | P6 |
| UP-83 | Many params → option struct or functional options (Uber: ≥3 args); options take a value (`FailFast(bool)`) | U#functional-options, GB#function-argument-lists, GB#variadic-options | tricorder `optionstyle` — missing: argument count (revive `argument-limit`, Phase 3 slice 3d task 2) | PARTIAL | P3 |
| UP-84 | Copy slices/maps at API boundaries | U#copy-slices-and-maps-at-boundaries | — (copying slices and maps at API boundaries) | GAP | P5 |
```

   with

```
| UP-82 | Don't write generics with only one instantiation | GD#generics | — (single instantiation needs a whole-program view) | NOT-STATIC | P6 |
| UP-83 | Many params → option struct or functional options (Uber: ≥3 args); options take a value (`FailFast(bool)`) | U#functional-options, GB#function-argument-lists, GB#variadic-options | revive `argument-limit` (6+ parameters outside tests, D61, D82); tricorder `optionstyle` — missing: Uber's heuristic of reaching for options at 3+ arguments (not adopted, D61) | PARTIAL | — |
| UP-84 | Copy slices/maps at API boundaries | U#copy-slices-and-maps-at-boundaries | — (copying slices and maps at API boundaries) | GAP | P5 |
```

- [ ] **Step 5: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.
Run the block exactly as written (Global Constraints, "Reading `task ci`"). `floor:check` accepts the new exclusion: its head comment
starts with `deviation:`.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy mkdir -p /tmp/go-tricorder-phase3d
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3d/lint-cache.XXXXXX) bin/custom-gcl run"
```
Expected: `0 issues.` (the self-lint again on a fresh cache: `task lint` reuses a cache keyed on
package sources, so only a fresh one proves the new code runs on every package). go-tricorder has no function with 6 or more
parameters.

- [ ] **Step 6: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy bash /tmp/go-tricorder-phase3d/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d /tmp/go-tricorder-phase3d/churn-out revive:argument-limit
```
Expected: `stormglass … revive:argument-limit=5`, `fleet-cli … revive:argument-limit=10`,
`diyddns … revive:argument-limit=26` (design D82's figures).

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy sh -c "jq -s '[.[].Issues[] | select(.FromLinter == \"revive\" and (.Text | startswith(\"argument-limit: \")) and (.Pos.Filename | endswith(\"_test.go\")))] | length' /tmp/go-tricorder-phase3d/churn-out/*.json"
```
Expected: `0`: across the three corpora, no `argument-limit` finding is in a test file
(design D82).

- [ ] **Step 7: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy git add e2e/testdata/upstream/up083/up083.go config/golangci.yml e2e/testdata/upstream/expected.txt RULES.md
rtk proxy git commit -m "config(revive): enable argument-limit at 5 parameters outside tests" -m "Phase 3 design 8.2, D61, D82 and D125: revive argument-limit with arguments [5] reports a function declaration with 6 or more named parameters, and an exclusion with a deviation head comment keeps it out of _test.go files. The up083 fixture gains ConnectAll, 6 parameters with a timeoutSeconds int so its single fmt import stays and no existing line moves (D125). UP-83 PARTIAL, Phase none: revive argument-limit plus tricorder optionstyle; Uber's 3-argument heuristic is not adopted (D61). The upstream golden gains 1 line at up083.go:33 (222 -> 223); optionstyle's two lines stay at up083.go:19. Churn: stormglass 5, fleet-cli 10, diyddns 26, none in a test file." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `config(revive): enable argument-limit at 5 parameters outside tests`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 3: `buildererr` and the sticky-error text (design §8.4, §10.6, D122)

**Files:**
- Create: `analyzers/buildererr/doc.go`, `analyzers/buildererr/buildererr.go`, `analyzers/buildererr/buildererr_test.go`, `analyzers/buildererr/testdata/a/go.mod`,
  `analyzers/buildererr/testdata/a/a.go`, `analyzers/buildererr/testdata/a/a_test.go`, `e2e/testdata/current/buildererr.go`
- Modify: `tricorder.go`, `e2e/testdata/current/expected.txt`, `RULES.md`,
  `docs/proposed/go-standards.md`

**Interfaces:**
- Consumes:
  - `typeident.IsError(t types.Type) bool` (Task 1): true for the predeclared `error` type or an
    alias of it.
  - `scope.Files(pass *analysis.Pass, tests bool) []*ast.File` (existing): the pass's files,
    generated files excluded, and `_test.go` files only when `tests` is true; all three analyzers
    pass `false` (design §8.1, §8.3, §8.4: `_test.go` is ignored).
- Produces: `buildererr.Analyzer` (name `buildererr`).

- [ ] **Step 1: Write the failing test.**

Create `analyzers/buildererr/buildererr_test.go`:

```go
package buildererr_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/buildererr"
)

func TestBuildererr(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), buildererr.Analyzer, "./...")
}
```

Create `analyzers/buildererr/testdata/a/go.mod`:

```
module a

go 1.26
```

Create `analyzers/buildererr/testdata/a/a.go`. Each `want` pattern is a regular expression matched against the message:

```go
package a

import "errors"

// Out is the value the builders below construct.
type Out struct{ name string }

// errList is an alias, so a field of this type is a []error field.
type errList = []error

// --- flag 1: an error field, and Build does not return error ---

// ErrField records errors in an error field; chain methods use a pointer
// receiver, Build a pointer receiver.
type ErrField struct {
	out Out
	err error
}

func (b *ErrField) Name(n string) *ErrField {
	if n == "" {
		b.err = errors.New("empty name")
	}
	b.out.name = n
	return b
}

func (b *ErrField) Build() Out { return b.out } // want `builder ErrField records errors but Build does not return one; return \(Out, error\) from Build \(go-standards §5\.2\)`

// ErrsField records errors in a []error field; its chain uses value
// receivers and returns the value type, and Build returns two results.
type ErrsField struct {
	out  Out
	errs []error
}

func (b ErrsField) Name(n string) ErrsField { b.out.name = n; return b }

func (b ErrsField) Build() (Out, int) { return b.out, len(b.errs) } // want `builder ErrsField records errors but Build does not return one; return \(Out, int, error\) from Build \(go-standards §5\.2\)`

// aliasErrs is unexported, and its field's type is an alias of []error.
type aliasErrs struct {
	out  Out
	errs errList
}

func (b *aliasErrs) Name(n string) *aliasErrs { b.out.name = n; return b }

func (b *aliasErrs) Build() {} // want `builder aliasErrs records errors but Build does not return one; return \(error\) from Build \(go-standards §5\.2\)`

// Embedded embeds error, so it has a field of type error.
type Embedded struct {
	error
	out Out
}

func (b *Embedded) Name(n string) *Embedded { b.out.name = n; return b }

func (b *Embedded) Build() Out { return b.out } // want `builder Embedded records errors but Build does not return one`

// Generic is a generic builder with a value-receiver Build.
type Generic[T any] struct {
	v   T
	err error
}

func (b *Generic[T]) Set(v T) *Generic[T] { b.v = v; return b }

func (b Generic[T]) Build() T { return b.v } // want `builder Generic records errors but Build does not return one`

// Staged's Build takes a parameter, as go-standards §5.3's Build(stack)
// does; only its last result is compared with error.
type Staged struct {
	out Out
	err error
}

func (b *Staged) Name(n string) *Staged { b.out.name = n; return b }

func (b *Staged) Build(stage string) Out { return b.out } // want `builder Staged records errors but Build does not return one; return \(Out, error\) from Build`

// AliasB is reached through aliases: its chain method returns an alias of
// *AliasB, and Build's receiver is a pointer to an alias of AliasB.
type AliasB struct {
	out Out
	err error
}

type (
	aliasB    = AliasB
	aliasBPtr = *AliasB
)

func (b *AliasB) Name(n string) aliasBPtr { b.out.name = n; return b }

func (b *aliasB) Build() Out { return b.out } // want `builder AliasB records errors but Build does not return one; return \(Out, error\) from Build \(go-standards §5\.2\)`

// --- flag 2: a chain method returns (T or *T, error) ---

// ChainPtr returns (*ChainPtr, error) mid-chain.
type ChainPtr struct{ out Out }

func (b *ChainPtr) Name(n string) (*ChainPtr, error) { // want `builder method Name returns an error mid-chain; record it in the builder and return it from Build \(go-standards §5\.2\)`
	if n == "" {
		return nil, errors.New("empty name")
	}
	b.out.name = n
	return b, nil
}

func (b *ChainPtr) Build() (Out, error) { return b.out, nil }

// ChainValue returns (ChainValue, error) mid-chain, beside a clean chain
// method.
type ChainValue struct{ out Out }

func (b ChainValue) Tag(string) ChainValue { return b }

func (b ChainValue) Name(n string) (ChainValue, error) { b.out.name = n; return b, nil } // want `builder method Name returns an error mid-chain`

func (b ChainValue) Build() Out { return b.out }

// Both has an error field, a Build without error, and an erroring chain
// method: both flags.
type Both struct {
	out Out
	err error
}

func (b *Both) Name(n string) (*Both, error) { b.out.name = n; return b, b.err } // want `builder method Name returns an error mid-chain`

func (b *Both) Build() Out { return b.out } // want `builder Both records errors but Build does not return one`

// --- not reported ---

// Sticky is go-standards §5.2's pattern: an error field and Build returning
// (T, error).
type Sticky struct {
	out Out
	err error
}

func (b *Sticky) Name(n string) *Sticky { b.out.name = n; return b }

func (b *Sticky) Build() (Out, error) { return b.out, b.err }

// Clean has no error field and a chain that cannot fail.
type Clean struct{ out Out }

func (b *Clean) Name(n string) *Clean { b.out.name = n; return b }

func (b *Clean) Build() Out { return b.out }

// NoBuild has an error field and an erroring chain method, but no Build.
type NoBuild struct {
	out Out
	err error
}

func (b *NoBuild) Name(n string) (*NoBuild, error) { b.out.name = n; return b, b.err }

func (b *NoBuild) Finish() Out { return b.out }

// NoChain has an error field and Build, but no method returning NoChain.
type NoChain struct {
	out Out
	err error
}

func (b *NoChain) SetName(n string) { b.out.name = n }

func (b *NoChain) Build() Out { return b.out }

// NotFirst's only method returning NoFirst returns it second, so it is not
// a chain method.
type NotFirst struct {
	out Out
	err error
}

func (b *NotFirst) Name(n string) (int, *NotFirst) { b.out.name = n; return 0, b }

func (b *NotFirst) Build() Out { return b.out }

// ErrPtr's field is a *error, not an error.
type ErrPtr struct {
	out Out
	err *error
}

func (b *ErrPtr) Name(n string) *ErrPtr { b.out.name = n; return b }

func (b *ErrPtr) Build() Out { return b.out }

// Errs is a named slice type: a field of this type is not a []error field.
type Errs []error

// NamedErrs records errors in an Errs field, which does not count.
type NamedErrs struct {
	out  Out
	errs Errs
}

func (b *NamedErrs) Name(n string) *NamedErrs { b.out.name = n; return b }

func (b *NamedErrs) Build() Out { return b.out }

// MyErr is a concrete error type.
type MyErr struct{}

func (*MyErr) Error() string { return "my error" }

// ConcreteErr's field has a concrete error type, which does not count.
type ConcreteErr struct {
	out Out
	err *MyErr
}

func (b *ConcreteErr) Name(n string) *ConcreteErr { b.out.name = n; return b }

func (b *ConcreteErr) Build() Out { return b.out }

// IfaceChain's other method returns an interface, so it is not a chain
// method and IfaceChain is not a builder.
type IfaceChain struct {
	out Out
	err error
}

func (b *IfaceChain) Name(n string) any { b.out.name = n; return b }

func (b *IfaceChain) Build() Out { return b.out }

// List is not a struct, so it is not a builder.
type List []string

func (l List) Add(s string) (List, error) { return append(l, s), nil }

func (l List) Build() []string { return l }

// buildBase gives Promoted a Build by embedding.
type buildBase struct{ out Out }

func (b buildBase) Build() Out { return b.out }

// Promoted declares a chain method and gets Build only by embedding; only
// declared methods count, so it is not a builder.
type Promoted struct {
	buildBase
	err error
}

func (p *Promoted) Name(n string) *Promoted { p.out.name = n; return p }

// Wide's chain methods return two values that are not (Wide, error), or
// three values; only exactly (T or *T, error) is reported.
type Wide struct{ out Out }

func (b *Wide) Count() (*Wide, int) { return b, 0 }

func (b *Wide) Check() (*Wide, int, error) { return b, 0, nil }

func (b *Wide) Mixed() (*Wide, error, int) { return b, nil, 0 }

func (b *Wide) Build() (Out, error) { return b.out, nil }
```

What the cases prove, by type:
- `ErrField`, `ErrsField`, `aliasErrs`, `Embedded`, `Generic`, `Staged`: flag 1 — an `error`,
  `[]error`, alias-of-`[]error` or embedded `error` field while `Build`'s last result is not
  `error`. `<R>` lists `Build`'s results relative to the package: `(Out, error)`,
  `(Out, int, error)`, and `(error)` for a `Build` with none. An unexported builder, a generic
  builder with a value-receiver `Build`, and a `Build` with a parameter are all in scope
  (design D122).
- `ChainPtr`, `ChainValue`, `Both`: flag 2 — a chain method whose results are exactly
  (`*T` or `T`, `error`); one type can get both reports (D122).
- `Sticky`, `Clean`: §5.2's pattern, and a builder whose chain cannot fail, are not reported.
- `NoBuild`, `NoChain`, `NotFirst`, `IfaceChain`, `List`, `Promoted`: not builders — no `Build`;
  no chain method; the type returned second; a method returning `any`; not a struct; `Build`
  only promoted from an embedded field (D122).
- `ErrPtr`, `NamedErrs`, `ConcreteErr`: `*error`, a named slice type and a concrete error type
  are not error fields (D122).
- `Wide`: `(*T, int)`, `(*T, int, error)` and `(*T, error, int)` are not flag 2 (D122).
- `AliasB`: receivers and chain results written through aliases (`aliasB`, `aliasBPtr`) belong
  to the aliased builder.

Create `analyzers/buildererr/testdata/a/a_test.go`, which the rule must skip:

```go
package a

// TestOnly would be reported in a non-test file.
type TestOnly struct {
	out Out
	err error
}

func (b *TestOnly) Name(n string) (*TestOnly, error) { b.out.name = n; return b, nil }

func (b *TestOnly) Build() Out { return b.out }
```

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy go test -count=1 ./analyzers/buildererr/
```
Expected: a failure whose output contains `no non-test Go files` and `FAIL`.

- [ ] **Step 3: Implement.**

Create `analyzers/buildererr/doc.go`:

```go
// Package buildererr reports a fluent builder that does not use a sticky
// error: a chain method that returns an error, or a builder that records
// errors while its Build returns none (go-standards §5.2).
package buildererr
```

Create `analyzers/buildererr/buildererr.go`:

```go
package buildererr

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports builders that return errors mid-chain, or that record
// errors which Build does not return.
var Analyzer = &analysis.Analyzer{
	Name: "buildererr",
	Doc:  "reports a builder whose chain returns an error or whose Build drops the error it records (go-standards §5.2)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-buildererr",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	// order keeps the reports deterministic: map iteration order is random.
	var order []*types.TypeName
	methods := map[*types.TypeName][]*types.Func{}
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Recv == nil {
				continue
			}
			fn, ok := pass.TypesInfo.Defs[fd.Name].(*types.Func)
			if !ok {
				continue
			}
			tn := named(fn.Signature().Recv().Type())
			if tn == nil {
				continue
			}
			if _, seen := methods[tn]; !seen {
				order = append(order, tn)
			}
			methods[tn] = append(methods[tn], fn)
		}
	}
	for _, tn := range order {
		check(pass, tn, methods[tn])
	}
	return nil, nil
}

// named returns the type name of t or of the type t points to, or nil when
// that is not a named type.
func named(t types.Type) *types.TypeName {
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		t = ptr.Elem()
	}
	if n, ok := types.Unalias(t).(*types.Named); ok {
		return n.Obj()
	}
	return nil
}

// check reports tn when it is a builder: a struct type with a Build method
// and at least one other method whose first result is tn or *tn. methods
// are the methods declared in the pass's non-test files, in source order.
func check(pass *analysis.Pass, tn *types.TypeName, methods []*types.Func) {
	st, ok := tn.Type().Underlying().(*types.Struct)
	if !ok {
		return
	}
	var build *types.Func
	var chain []*types.Func
	for _, fn := range methods {
		res := fn.Signature().Results()
		switch {
		case fn.Name() == "Build":
			build = fn
		case res.Len() > 0 && named(res.At(0).Type()) == tn:
			chain = append(chain, fn)
		}
	}
	if build == nil || len(chain) == 0 {
		return
	}
	if res := build.Signature().Results(); hasErrorField(st) && (res.Len() == 0 || !typeident.IsError(res.At(res.Len()-1).Type())) {
		pass.Reportf(build.Pos(), "builder %s records errors but Build does not return one; return (%s) from Build (go-standards §5.2)", tn.Name(), withError(pass, res))
	}
	for _, fn := range chain {
		if res := fn.Signature().Results(); res.Len() == 2 && typeident.IsError(res.At(1).Type()) {
			pass.Reportf(fn.Pos(), "builder method %s returns an error mid-chain; record it in the builder and return it from Build (go-standards §5.2)", fn.Name())
		}
	}
}

// hasErrorField reports whether st has a field, named or embedded, of type
// error or []error (or an alias of either): the sticky error a builder
// records. A named slice type and a concrete error type do not count.
func hasErrorField(st *types.Struct) bool {
	for field := range st.Fields() {
		t := field.Type()
		if sl, ok := types.Unalias(t).(*types.Slice); ok {
			t = sl.Elem()
		}
		if typeident.IsError(t) {
			return true
		}
	}
	return false
}

// withError lists res's types, relative to the package, followed by error.
func withError(pass *analysis.Pass, res *types.Tuple) string {
	names := make([]string, 0, res.Len()+1)
	for v := range res.Variables() {
		names = append(names, types.TypeString(v.Type(), types.RelativeTo(pass.Pkg)))
	}
	return strings.Join(append(names, "error"), ", ")
}
```

- [ ] **Step 4: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy go test -count=1 ./analyzers/buildererr/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/buildererr`.

- [ ] **Step 5: Register it, add its fixture, golden line and RULES row.**

1. In `tricorder.go`:

   - insert `	"github.com/jacaudi/tricorder/analyzers/buildererr"` directly after the line `	"github.com/jacaudi/tricorder/analyzers/benchloop"`
     (in the import block);

   - insert `		buildererr.Analyzer,` directly after the line `		benchloop.Analyzer,`
     (in `All()`).

2. Create `e2e/testdata/current/buildererr.go`:

```go
package fixture

type Shape struct {
	name string
	err  error
}

func (b *Shape) Named(n string) *Shape {
	b.name = n
	return b
}

func (b *Shape) Build() string { return b.name }
```

   Line 13 is `Build`, which drops the error `Named` records.

3. Replace the whole of `e2e/testdata/current/expected.txt` with:

```
assertreuse: assertreuse_test.go:12
benchloop: gated_test.go:6
buildererr: buildererr.go:13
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
```

4. In `RULES.md`, add the TR-buildererr row (design §9.5: `buildererr` has no GS row). Replace

```
| <a id="tr-benchloop"></a>TR-benchloop | Suggest `for b.Loop()` over a `b.N` loop (no auto-fix) | modern-go-guidelines Go 1.24; D7; design §6.9 | tricorder `benchloop` | ENFORCED | P1 |
| <a id="tr-chandir"></a>TR-chandir | Bidirectional channel parameter used in one direction → `chan<-` / `<-chan` | go-standards §13; Google best practices #channel-direction; design §6.3 | tricorder `chandir` | ENFORCED | P1 |
```

   with

```
| <a id="tr-benchloop"></a>TR-benchloop | Suggest `for b.Loop()` over a `b.N` loop (no auto-fix) | modern-go-guidelines Go 1.24; D7; design §6.9 | tricorder `benchloop` | ENFORCED | P1 |
| <a id="tr-buildererr"></a>TR-buildererr | Builder (a struct with `Build` and a chain method returning it) that returns an error mid-chain, or records errors in an `error`/`[]error` field while `Build` returns no error | go-standards §5.2; Phase 3 design §8.4 | tricorder `buildererr` | ENFORCED | P3 |
| <a id="tr-chandir"></a>TR-chandir | Bidirectional channel parameter used in one direction → `chan<-` / `<-chan` | go-standards §13; Google best practices #channel-direction; design §6.3 | tricorder `chandir` | ENFORCED | P1 |
```

- [ ] **Step 6: Write the go-standards text.** Design §10.6: §5.2's example checks the `Build` error, §5.2 gains the
sticky-error rule, and Appendix D's builder records the first invalid input and returns it from `Build`.
No snippet file pins Appendix D (`TestSnippetsAppearVerbatimInProposedStandards` walks only
`docs/proposed/snippets/`).

In `docs/proposed/go-standards.md`: Make these 10 replacements, in this order.

   Replacement 1 of 10. Replace

````
```go
deploy := workload.NewDeployment("myapp").
    Image(image).
````

   with

````
```go
deploy, err := workload.NewDeployment("myapp").
    Image(image).
````

   Replacement 2 of 10. Replace

````
    Build()
```
````

   with

````
    Build()
if err != nil {
    return fmt.Errorf("configure myapp: %w", err)
}
```
````

   Replacement 3 of 10. Replace

```
- `New*` returns the builder; `Build()` returns the constructed value. Builders are one-shot — do not reuse a builder after `Build()`.
- Method chains end at the same indent level. If a chain exceeds ~6 calls, split into multiple statements.
```

   with

```
- `New*` returns the builder; `Build()` returns the constructed value. Builders are one-shot — do not reuse a builder after `Build()`.
- **Sticky errors.** Chain methods never return an error. A method that gets invalid input records the first error in the builder, and `Build()` returns `(T, error)`, as §5.3's `Build(stack)` does. A builder whose chain cannot fail may return `T` alone (enforced by tricorder `buildererr`).
- Method chains end at the same indent level. If a chain exceeds ~6 calls, split into multiple statements.
```

   Replacement 4 of 10. Replace

```

This shows a deployment builder: `New*` returns the builder, method calls configure it, and `Build()` finalizes.

```

   with

```

This shows a deployment builder: `New*` returns the builder, method calls configure it and record the first invalid input, and `Build()` finalizes, returning that error.

```

   Replacement 5 of 10. Replace

```
package workload

```

   with

```
package workload

import (
    "errors"
    "fmt"
)

```

   Replacement 6 of 10. Replace

```

// DeploymentBuilder constructs a Deployment via a fluent API.
type DeploymentBuilder struct {
    d Deployment
}
```

   with

```

// DeploymentBuilder constructs a Deployment via a fluent API. A chain method
// that gets invalid input records the first error, and Build returns it
// (sticky error, §5.2); the chain itself never returns an error.
type DeploymentBuilder struct {
    d   Deployment
    err error
}
```

   Replacement 7 of 10. Replace

```
func (b *DeploymentBuilder) Image(image string) *DeploymentBuilder {
    b.d.image = image
```

   with

```
func (b *DeploymentBuilder) Image(image string) *DeploymentBuilder {
    if image == "" {
        b.fail(errors.New("image must not be empty"))
    }
    b.d.image = image
```

   Replacement 8 of 10. Replace

```
func (b *DeploymentBuilder) Replicas(n int) *DeploymentBuilder {
    b.d.replicas = n
```

   with

```
func (b *DeploymentBuilder) Replicas(n int) *DeploymentBuilder {
    if n < 1 {
        b.fail(fmt.Errorf("replicas must be at least 1, got %d", n))
    }
    b.d.replicas = n
```

   Replacement 9 of 10. Replace

```
func (b *DeploymentBuilder) Port(name string, port int) *DeploymentBuilder {
    b.d.ports[name] = port
```

   with

```
func (b *DeploymentBuilder) Port(name string, port int) *DeploymentBuilder {
    if _, dup := b.d.ports[name]; dup {
        b.fail(fmt.Errorf("port %q is already mapped", name))
    }
    b.d.ports[name] = port
```

   Replacement 10 of 10. Replace

```

// Build returns the constructed Deployment. The builder should not be reused.
func (b *DeploymentBuilder) Build() Deployment {
    return b.d
}
```

   with

```

// fail records err unless an earlier error is already recorded.
func (b *DeploymentBuilder) fail(err error) {
    if b.err == nil {
        b.err = err
    }
}

// Build returns the constructed Deployment, or the first error the chain
// recorded. The builder should not be reused.
func (b *DeploymentBuilder) Build() (Deployment, error) {
    if b.err != nil {
        return Deployment{}, fmt.Errorf("build deployment %q: %w", b.d.name, b.err)
    }
    return b.d, nil
}
```

- [ ] **Step 7: Check the upstream golden**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected: `ok  	github.com/jacaudi/tricorder/e2e`, then `223 e2e/testdata/upstream/expected.txt`. No upstream
fixture declares a builder, so the golden does not change and needs no `-update`.

- [ ] **Step 8: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.
Run the block exactly as written (Global Constraints, "Reading `task ci`").

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy mkdir -p /tmp/go-tricorder-phase3d
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3d/lint-cache.XXXXXX) bin/custom-gcl run"
```
Expected: `0 issues.` (the self-lint again on a fresh cache: `task lint` reuses a cache keyed on
package sources, so only a fresh one proves the new code runs on every package).

- [ ] **Step 9: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy bash /tmp/go-tricorder-phase3d/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d /tmp/go-tricorder-phase3d/churn-out buildererr
```
Expected: `stormglass … buildererr=0`, `fleet-cli … buildererr=0`, `diyddns … buildererr=0`. None of
the three corpora declares a `Build` method (design D122), so the fixtures alone show the rule's
precision.

- [ ] **Step 10: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy git add analyzers/buildererr tricorder.go e2e/testdata/current/buildererr.go e2e/testdata/current/expected.txt RULES.md docs/proposed/go-standards.md
rtk proxy git commit -m "feat(buildererr): report builders that return errors mid-chain or drop the error they record" -m "Phase 3 design 8.4, D122 and 10.6: a builder is a struct type with a Build method and another declared method whose first result is the type or a pointer to it. It is reported at Build when it has an error or []error field, named or embedded, and Build's last result is not error, and at a chain method whose results are exactly the type or its pointer and error. The D122 readings are pinned by fixtures: only declared methods count, unexported builders are in scope, a named slice type, a pointer to error and a concrete error type are not error fields, Build may take parameters, a chain method returning an interface does not count, generic builders are covered, a builder reached through aliases is reported, and a chain method returning three results with error second is not. It is the fourth user of typeident.IsError. go-standards 5.2 gains the sticky-error rule and an example that checks the Build error, and Appendix D records the first invalid input and returns it from Build. The upstream golden is unchanged at 223. Churn: stormglass 0, fleet-cli 0, diyddns 0; none of the corpora declares a Build method." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(buildererr): report builders that return errors mid-chain or drop the error they record`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 4: `versionvars`, its config and the §13.1 snippet (design §8.3, §10.12, D70, D76, D81, D123, D124; GS-35)

**Files:**
- Create: `analyzers/versionvars/doc.go`, `analyzers/versionvars/versionvars.go`, `analyzers/versionvars/versionvars_test.go`, the 25 files under
  `analyzers/versionvars/testdata/` that Step 1 lists, `e2e/testdata/current/cmd/tool/main.go`
- Modify: `tricorder.go`, `e2e/testdata/current/expected.txt`, `RULES.md`, `config/golangci.yml`,
  `docs/proposed/snippets/cmd/server/main.go`, `docs/proposed/go-standards.md`,
  `e2e/testdata/upstream/up028/mainform/main.go`, `e2e/testdata/upstream/up049/cmd/up049/main.go`, `e2e/testdata/upstream/up050/up050.go`, `e2e/testdata/upstream/up068/cmd/tool/main.go`

**Interfaces:**
- Consumes: `scope.Files(pass *analysis.Pass, tests bool) []*ast.File` (existing): the pass's files,
  generated files excluded, and `_test.go` files only when `tests` is true; all three analyzers
  pass `false` (design §8.1, §8.3, §8.4: `_test.go` is ignored).
- Produces: `versionvars.Analyzer` (name `versionvars`).

- [ ] **Step 1: Write the failing test.** Two fixture modules: `testdata/a` (module `a`) holds every case, and
`testdata/b` (module `example.com/tools/b`) proves that an exempt element in the module path itself exempts
(design D124). Create these files:

Create `analyzers/versionvars/versionvars_test.go`:

```go
package versionvars_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/versionvars"
)

func TestVersionvars(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), versionvars.Analyzer, "./...")
}

// TestExemptModulePath checks that an exempt element in the module path
// itself, not only below the module root, exempts a main package.
func TestExemptModulePath(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "b"), versionvars.Analyzer, "./...")
}
```

Create `analyzers/versionvars/testdata/a/cmd/all/main.go`:

```go
package main

var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

func main() {
	_, _, _ = version, commit, date
}
```

Create `analyzers/versionvars/testdata/a/cmd/constver/main.go`:

```go
package main

const version = "dev"

var (
	commit = "unknown"
	date   = "unknown"
)

func main() { // want `main package lacks version \(of version, commit, date\)`
	_, _, _ = version, commit, date
}
```

Create `analyzers/versionvars/testdata/a/cmd/local/main.go`:

```go
package main

func main() { // want `main package lacks version, commit, date`
	var (
		version = "dev"
		commit  = "unknown"
		date    = "unknown"
	)
	_, _, _ = version, commit, date
}
```

Create `analyzers/versionvars/testdata/a/cmd/method/main.go`:

```go
package main

func main() { // want `main package lacks version, commit, date`
	app{}.main()
}

type app struct{}

func (app) main() {}
```

Create `analyzers/versionvars/testdata/a/cmd/multi/main.go`:

```go
package main

var version, commit, date = "dev", "unknown", "unknown"

func main() {
	_, _, _ = version, commit, date
}
```

Create `analyzers/versionvars/testdata/a/cmd/nomain/nomain.go`:

```go
package main

// helper keeps a main package with no func main, which the go command builds
// only as a test.
func helper() {}
```

Create `analyzers/versionvars/testdata/a/cmd/none/main.go`:

```go
package main

func main() {} // want `main package lacks version, commit, date \(of version, commit, date\); declare them for -ldflags -X injection \(go-standards §9\.2\)`
```

Create `analyzers/versionvars/testdata/a/cmd/some/main.go`:

```go
package main

var version = "dev"

func main() { // want `main package lacks commit, date \(of version, commit, date\)`
	_ = version
}
```

Create `analyzers/versionvars/testdata/a/cmd/split/build.go`:

```go
package main

var (
	commit = "unknown"
	date   = "unknown"
)
```

Create `analyzers/versionvars/testdata/a/cmd/split/main.go`:

```go
package main

var version = "dev"

func main() {
	_, _, _ = version, commit, date
}
```

Create `analyzers/versionvars/testdata/a/cmd/tagged/main.go`:

```go
package main

func main() {} // want `main package lacks version, commit, date`
```

Create `analyzers/versionvars/testdata/a/cmd/tagged/vars.go`:

```go
//go:build never

package main

var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)
```

Create `analyzers/versionvars/testdata/a/cmd/testonly/main.go`:

```go
package main

func main() {} // want `main package lacks version, commit, date`
```

Create `analyzers/versionvars/testdata/a/cmd/testonly/main_test.go`:

```go
package main

var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)
```

Create `analyzers/versionvars/testdata/a/cmd/typed/main.go`:

```go
package main

import "strings"

var (
	version = strings.ToLower("DEV")
	commit  int
	date    = []string{}
)

func main() {
	_, _, _ = version, commit, date
}
```

Create `analyzers/versionvars/testdata/a/cmd/upper/main.go`:

```go
package main

var (
	Version = "dev"
	Commit  = "unknown"
	Date    = "unknown"
)

func main() { // want `main package lacks version, commit, date`
	_, _, _ = Version, Commit, Date
}
```

Create `analyzers/versionvars/testdata/a/devtools/gen/main.go`:

```go
package main

func main() {} // want `main package lacks version, commit, date`
```

Create `analyzers/versionvars/testdata/a/examples/demo/main.go`:

```go
package main

func main() {}
```

Create `analyzers/versionvars/testdata/a/go.mod`:

```
module a

go 1.26
```

Create `analyzers/versionvars/testdata/a/hack/fix/main.go`:

```go
package main

func main() {}
```

Create `analyzers/versionvars/testdata/a/internal/helper/main.go`:

```go
package main

func main() {}
```

Create `analyzers/versionvars/testdata/a/lib/lib.go`:

```go
// Package lib is not a main package.
package lib

func main() {}
```

Create `analyzers/versionvars/testdata/a/tools/gen/main.go`:

```go
package main

func main() {}
```

Create `analyzers/versionvars/testdata/b/cmd/tool/main.go`:

```go
// Package main is under a module path with the element tools, so it is exempt.
package main

func main() {}
```

Create `analyzers/versionvars/testdata/b/go.mod`:

```
module example.com/tools/b

go 1.26
```

What the cases prove, by package:
- `cmd/none`, `cmd/some`: the message lists the missing names in order — all three, or only
  `commit, date`.
- `cmd/all`, `cmd/split`, `cmd/multi`, `cmd/typed`: all three declared, in one file, across two
  files, in one multi-name spec, or with a call initializer and non-string types (type and
  initializer are not checked: a known gap, design D124) — not reported.
- `cmd/constver`, `cmd/local`, `cmd/upper`, `cmd/tagged`, `cmd/testonly`: a `const`, variables
  local to `main`, the capitalised names, variables only in a constraint-excluded file, and
  variables only in a `_test.go` file do not count (D124).
- `cmd/method`: a method named `main` is not `func main`; the report is at the function's name.
- `cmd/nomain`: a `main` package without `func main` is skipped (D124).
- `examples/demo`, `tools/gen`, `hack/fix`, `internal/helper`: each exempt element (D81);
  `devtools/gen`: an element that only contains `tools` is not exempt (D124).
- `lib`: not a `main` package, though it declares a `func main`.
- `testdata/b/cmd/tool`: `tools` in the module path exempts (D124), run by
  `TestExemptModulePath`.

- [ ] **Step 2: Run it to verify it fails**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy go test -count=1 ./analyzers/versionvars/
```
Expected: a failure whose output contains `no non-test Go files` and `FAIL`.

- [ ] **Step 3: Implement.**

Create `analyzers/versionvars/doc.go`:

```go
// Package versionvars reports a main package that does not declare the
// version, commit and date variables -ldflags -X sets (go-standards §9.2).
package versionvars
```

Create `analyzers/versionvars/versionvars.go`:

```go
package versionvars

import (
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a main package that lacks a package-level version,
// commit or date variable.
var Analyzer = &analysis.Analyzer{
	Name: "versionvars",
	Doc:  "reports a main package that does not declare the version, commit and date variables for -ldflags -X injection (go-standards §9.2)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-versionvars",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Name() != "main" || exempt(pass.Pkg.Path()) {
		return nil, nil
	}
	mainName, declared := scan(scope.Files(pass, false))
	if mainName == nil {
		return nil, nil
	}
	names := []string{"version", "commit", "date"}
	var missing []string
	for _, name := range names {
		if !declared[name] {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		pass.Reportf(mainName.Pos(), "main package lacks %s (of %s); declare them for -ldflags -X injection (go-standards §9.2)", strings.Join(missing, ", "), strings.Join(names, ", "))
	}
	return nil, nil
}

// scan returns the name of func main and the names of the package-level
// variables declared in files.
func scan(files []*ast.File) (*ast.Ident, map[string]bool) {
	var mainName *ast.Ident
	declared := make(map[string]bool)
	for _, f := range files {
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil && d.Name.Name == "main" {
					mainName = d.Name
				}
			case *ast.GenDecl:
				if d.Tok != token.VAR {
					continue
				}
				for _, spec := range d.Specs {
					if vs, ok := spec.(*ast.ValueSpec); ok {
						for _, name := range vs.Names {
							declared[name.Name] = true
						}
					}
				}
			}
		}
	}
	return mainName, declared
}

// exempt reports whether path, the module path included, has an element
// examples, tools, hack or internal: example programs, generators and
// helpers, not released binaries.
func exempt(path string) bool {
	for elem := range strings.SplitSeq(path, "/") {
		switch elem {
		case "examples", "tools", "hack", "internal":
			return true
		}
	}
	return false
}
```

- [ ] **Step 4: Run it to verify it passes**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy go test -count=1 ./analyzers/versionvars/
```
Expected: `ok  	github.com/jacaudi/tricorder/analyzers/versionvars`.

- [ ] **Step 5: Register it, and add its fixture, golden line, RULES rows, config and snippet.**

1. In `tricorder.go`:

   - insert `	"github.com/jacaudi/tricorder/analyzers/versionvars"` directly after the line `	"github.com/jacaudi/tricorder/analyzers/tlsfloor"`
     (in the import block);

   - insert `		versionvars.Analyzer,` directly after the line `		tlsfloor.Analyzer,`
     (in `All()`).

2. Create `e2e/testdata/current/cmd/tool/main.go` (design §11.1: a new `package main` with no
   variables):

```go
package main

func main() {}
```

   Line 3 is `func main`.

3. Replace the whole of `e2e/testdata/current/expected.txt` with:

```
assertreuse: assertreuse_test.go:12
benchloop: gated_test.go:6
buildererr: buildererr.go:13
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

4. In `RULES.md`, add the TR-versionvars row and mark GS-35 enforced (design §9.4). Make these 2 replacements, in this order.

   Replacement 1 of 2. Replace

```
| <a id="tr-tlsfloor"></a>TR-tlsfloor | `tls.Config` `MinVersion` missing or below TLS 1.3 | go-standards §15.1; D22; design §6.5 | tricorder `tlsfloor` | ENFORCED | P1 |

```

   with

```
| <a id="tr-tlsfloor"></a>TR-tlsfloor | `tls.Config` `MinVersion` missing or below TLS 1.3 | go-standards §15.1; D22; design §6.5 | tricorder `tlsfloor` | ENFORCED | P1 |
| <a id="tr-versionvars"></a>TR-versionvars | `main` package without package-level `version`, `commit` and `date` variables (outside `examples/`, `tools/`, `hack/`, `internal/`) | go-standards §9.2; D70, D76, D81, D123, D124; Phase 3 design §8.3 | tricorder `versionvars` | ENFORCED | P3 |

```

   Replacement 2 of 2. Replace

```
| GS-34 | goleak in packages that start goroutines | go-standards §8.6 | goleak runs at test time; external test packages make it undecidable per package (D64) | NOT-STATIC | — |
| GS-35 | `version`/`commit`/`date` vars in main | go-standards §9.2 | — | GAP | P3 |
| GS-36 | No cgo (`import "C"`) | go-standards §9.3 | repo-structure checker (`go list -f '{{.CgoFiles}}'`) | NOT-STATIC | repo checker |
```

   with

```
| GS-34 | goleak in packages that start goroutines | go-standards §8.6 | goleak runs at test time; external test packages make it undecidable per package (D64) | NOT-STATIC | — |
| GS-35 | `version`/`commit`/`date` vars in main | go-standards §9.2 | tricorder `versionvars` | ENFORCED | P3 |
| GS-36 | No cgo (`import "C"`) | go-standards §9.3 | repo-structure checker (`go list -f '{{.CgoFiles}}'`) | NOT-STATIC | repo checker |
```

5. In `config/golangci.yml`, add the gochecknoglobals exclusion for `commit` and `date`, with its
   `# deviation:` head comment, after the `^Analyzer is a global variable` exclusion (design D76). Replace

```
        text: ^Analyzer is a global variable
    # deviation: examples$ is linted (design D24; go-standards §8.3 "a broken example is a broken release").
```

   with

```
        text: ^Analyzer is a global variable
      # deviation: version vars live in main outside cmd/ too (go-standards §9.2; Phase 3 D76).
      - linters:
          - gochecknoglobals
        text: ^(commit|date) is a global variable$
    # deviation: examples$ is linted (design D24; go-standards §8.3 "a broken example is a broken release").
```

6. Design §10.12 and D70: the §13.1 reference server declares the three variables and logs them
   at startup, so the standard's own example satisfies `versionvars`. The snippet and the text change
   together, so `TestSnippetsAppearVerbatimInProposedStandards` stays green.

   In `docs/proposed/snippets/cmd/server/main.go`: Replace

```

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	// Pass the real TracerProvider.Shutdown / MeterProvider.Shutdown here;
```

   with

```

// Set at build time with -ldflags -X (§9.2).
var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("starting", "version", version, "commit", commit, "date", date)
	// Pass the real TracerProvider.Shutdown / MeterProvider.Shutdown here;
```

   In `docs/proposed/go-standards.md`, in §13.1's reference implementation: Replace

````
```go
func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	// Pass the real TracerProvider.Shutdown / MeterProvider.Shutdown here;
````

   with

````
```go
// Set at build time with -ldflags -X (§9.2).
var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("starting", "version", version, "commit", commit, "date", date)
	// Pass the real TracerProvider.Shutdown / MeterProvider.Shutdown here;
````

- [ ] **Step 6: Regenerate the upstream golden and suppress the incidental lines.**

1. Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
```
Expected: `ok  	github.com/jacaudi/tricorder/e2e`, then a diff that adds exactly these four lines and removes none:
- `+tricorder/versionvars up028/mainform/main.go:4`
- `+tricorder/versionvars up049/cmd/up049/main.go:9`
- `+tricorder/versionvars up050/up050.go:11`
- `+tricorder/versionvars up068/cmd/tool/main.go:10`

They are design §9.2's predicted incidental lines: none is evidence for its row, and none
of those lines ends in a comment.

2. In `e2e/testdata/upstream/up028/mainform/main.go`, append the suppression to the `func main` line. Replace

```

func main() {}
```

   with

```

func main() {} //nolint:tricorder // versionvars: incidental, not UP-28 evidence
```

3. In `e2e/testdata/upstream/up049/cmd/up049/main.go`, append the suppression to the `func main` line. Replace

```

func main() {
	if len(os.Args) > 2 {
```

   with

```

func main() { //nolint:tricorder // versionvars: incidental, not UP-49 evidence
	if len(os.Args) > 2 {
```

4. In `e2e/testdata/upstream/up050/up050.go`, append the suppression to the `func main` line. Replace

```

func main() {
	ctx, cancel := context.WithCancel(context.Background())
```

   with

```

func main() { //nolint:tricorder // versionvars: incidental, not UP-50 evidence
	ctx, cancel := context.WithCancel(context.Background())
```

5. In `e2e/testdata/upstream/up068/cmd/tool/main.go`, append the suppression to the `func main` line. Replace

```

func main() {
	verbose := flag.Bool("verbose", false, "print more detail")
```

   with

```

func main() { //nolint:tricorder // versionvars: incidental, not UP-68 evidence
	verbose := flag.Bool("verbose", false, "print more detail")
```

6. Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
```
Expected: `ok  	github.com/jacaudi/tricorder/e2e`, then no diff output, then
`223 e2e/testdata/upstream/expected.txt`: the golden is back to Task 3's.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.
Run the block exactly as written (Global Constraints, "Reading `task ci`"). `floor:check` accepts the new exclusion, and the snippet
test passes.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy mkdir -p /tmp/go-tricorder-phase3d
rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3d/lint-cache.XXXXXX) bin/custom-gcl run"
```
Expected: `0 issues.` (the self-lint again on a fresh cache: `task lint` reuses a cache keyed on
package sources, so only a fresh one proves the new code runs on every package).

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy bash /tmp/go-tricorder-phase3d/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d /tmp/go-tricorder-phase3d/churn-out versionvars
```
Expected: `stormglass … versionvars=1`, `fleet-cli … versionvars=1`, `diyddns … versionvars=2`.
fleet-cli and diyddns inject their version into an `internal/version` package, which is still
reported (design D123).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy git add analyzers/versionvars tricorder.go e2e/testdata/current/cmd/tool/main.go e2e/testdata/current/expected.txt RULES.md config/golangci.yml docs/proposed e2e/testdata/upstream
rtk proxy git commit -m "feat(versionvars): report main packages without version, commit and date variables" -m "Phase 3 design 8.3, D70, D76, D81, D123 and D124: a main package with a func main whose non-test files declare no package-level variable named version, commit or date, or only some, is reported once at the name of func main, listing the missing names. Packages whose import path, the module path included, has an element examples, tools, hack or internal are exempt. The D124 readings are pinned by fixtures: a multi-name var spec counts, a const or a variable local to main does not, type and initializer are not checked, only the exact lower-case names count, a package with no func main is skipped, and a variable in a constraint-excluded file is not seen. A main whose version is injected into another package is still reported (D123). config: gochecknoglobals excludes commit and date, with a deviation head comment (D76). go-standards 13.1 and its snippet declare the three variables and log them at startup (D70, design 10.12). The upstream golden gains the four lines of design 9.2 at up028, up049, up050 and up068, each suppressed with a trailing nolint, so it stays at 223. Churn: stormglass 1, fleet-cli 1, diyddns 2." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `feat(versionvars): report main packages without version, commit and date variables`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

---

### Task 5: Slice-3d closing: go-standards text, roadmap Phase 3 done, README (design §10.11, §12, D89, D127)

**Files:**
- Modify: `docs/proposed/go-standards.md`, `docs/roadmap.md`, `README.md`, `RULES.md`

**Interfaces:**
- Consumes: nothing.
- Produces: nothing.

**Test note:** documentation only, with no observable behaviour (design §11.1 does not apply).
The proof is the script's all-or-nothing guard, `TestSnippetsAppearVerbatimInProposedStandards`
(no snippet region is edited) and `task ci`.

- [ ] **Step 1: Write the edit script.** With an editing tool, create

`/tmp/go-tricorder-phase3d/task5_edits.py` (overwrite it if it exists) with exactly
this content:

````python
"""Phase 3 slice 3d, Task 5: closing docs edits.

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

# Design §10.11: §5.1 rules.
edit(GS,
"- Options are named `WithFoo`, never `SetFoo` (which implies post-construction mutation).\n"
"- Options take values, not pointers, unless the value is meant to be shared/mutable.\n",
"- Options are named `WithFoo`, never `SetFoo` (which implies post-construction mutation) (tricorder `optionstyle`).\n"
"- Options take values, not pointers to basic, slice, map or func types; a pointer to a struct (a shared dependency such as `*Queue` or `*sql.DB`) is fine (tricorder `optionstyle`).\n"
"- Every option takes a value — `WithFailFast(bool)`, not a presence-only `FailFast()` — so callers can pass a configured value straight through (tricorder `optionstyle`).\n")

# Design §10.11: §9.2, after the var snippet that follows "`main.go` declares:".
edit(GS,
"```go\n"
"var (\n"
"    version = \"dev\"\n"
"    commit  = \"unknown\"\n"
"    date    = \"unknown\"\n"
")\n"
"```\n"
"\n"
"Every binary exposes a `version` subcommand",
"```go\n"
"var (\n"
"    version = \"dev\"\n"
"    commit  = \"unknown\"\n"
"    date    = \"unknown\"\n"
")\n"
"```\n"
"\n"
"tricorder `versionvars` checks that every `package main` declares all three; programs under `examples/`, `tools/`, `hack/` and `internal/` are exempt. "
"A binary built without `-ldflags` (`go install module@vX`, or a plain `go build`, which stamps the VCS tag since Go 1.24) falls back to its build info:\n"
"\n"
"```go\n"
"// buildVersion returns the -ldflags version, or the module version from the build info.\n"
"func buildVersion() string {\n"
"    if version != \"dev\" {\n"
"        return version\n"
"    }\n"
"    if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != \"(devel)\" {\n"
"        return info.Main.Version\n"
"    }\n"
"    return version\n"
"}\n"
"```\n"
"\n"
"The build info's `vcs.revision` and `vcs.time` settings carry the commit and date in the same way.\n"
"\n"
"Every binary exposes a `version` subcommand")

# Design §12: roadmap. Phase 3 is done; UP-19's call-site clause is already on Phase 5's list (D89).
RM = "docs/roadmap.md"
edit(RM,
"## Phase 3: Remaining go-standards gaps\n",
"## Phase 3: Remaining go-standards gaps (done 2026-10-03)\n")
edit(RM,
"`docs/designs/2026-09-28-go-tricorder-phase3-design.md` (D57–D118) and\n",
"`docs/designs/2026-09-28-go-tricorder-phase3-design.md` (D57–D127) and\n")
edit(RM,
"  `cobrahelp`'s `Short` edge cases; D104, D105, D108, D109, D116); the go-standards §8 text.\n",
"  `cobrahelp`'s `Short` edge cases; D104, D105, D108, D109, D116); the go-standards §8 text.\n"
"- **Slice 3d done** (`docs/plans/2026-10-03-go-tricorder-phase3d-implementation.md`): the\n"
"  slice-3c text fixes (D119); the analyzers `optionstyle`, `buildererr` and `versionvars`;\n"
"  revive `argument-limit` at 5 parameters outside tests (D61, D82); `typeident.IsError` (D126);\n"
"  the go-standards §5.1, §5.2, §9.2 and §13.1 text and Appendix D. Phase 3 is done: no RULES.md\n"
"  row is left GAP with Phase `P3`.\n")

# Design §12: README rule count.
edit("README.md",
"The twenty-seven tricorder rules are listed in `RULES.md`",
"The thirty tricorder rules are listed in `RULES.md`")

# The RULES.md header names the design's final decision range.
edit("RULES.md",
"`docs/designs/2026-09-28-go-tricorder-phase3-design.md` (D57–D118).\n",
"`docs/designs/2026-09-28-go-tricorder-phase3-design.md` (D57–D127).\n")

if errors:
    print("\n".join(errors), file=sys.stderr)
    print("task5 edits NOT applied: no file was written", file=sys.stderr)
    sys.exit(1)
for path, content in staged.items():
    pathlib.Path(path).write_text(content)
print(f"task5 edits applied to {len(staged)} files")
````

- [ ] **Step 2: Apply it**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy uvx python /tmp/go-tricorder-phase3d/task5_edits.py
rtk proxy git diff --stat
```
Expected: `task5 edits applied to 4 files`, then a stat listing exactly these 4 files:
- `README.md`, `RULES.md`;
- `docs/proposed/go-standards.md`;
- `docs/roadmap.md`.

If it prints `task5 edits NOT applied`, report BLOCKED with the output. The script writes nothing
in that case. Design D89: UP-19's call-site clause is already on the roadmap's Phase 5 list, so
the script adds nothing for it.

- [ ] **Step 3: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.
Run the block exactly as written (Global Constraints, "Reading `task ci`").

- [ ] **Step 4: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
rtk proxy git add docs/proposed docs/roadmap.md README.md RULES.md
rtk proxy git commit -m "docs(standards): slice-3d go-standards text; mark Phase 3 done" -m "Phase 3 design 10.11 and 12: go-standards 5.1 names optionstyle in its option rules, allows a pointer to a struct and requires every option to take a value; 9.2 says versionvars checks every main package outside examples, tools, hack and internal, and gives the debug.ReadBuildInfo fallback for a binary built without ldflags. Roadmap: slice 3d done and Phase 3 done; UP-19's call-site clause is already on Phase 5's list (D89). README: thirty rules. 9.2 tests the build info against (devel), which the go command stamps when no version is known (D127). The RULES.md header and the roadmap name the design range D57-D127. No RULES.md row is left GAP with Phase P3." -m "Co-Authored-By: Claude Opus 5.5 (1M context) <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `docs(standards): slice-3d go-standards text; mark Phase 3 done`, then nothing from `git status --porcelain`, then `1`.
If the subject is a different commit's, the commit failed: read the `git commit` output
(for a signing error, follow the Commits rule).

## Slice done criteria (design §11.3)

The controller runs these on the branch after Task 5's review is clean; Task 5's builder does
not. Criterion 1 is repeated on the merged result in the main checkout during finishing (run
contract (a)).

1. **Gate.** Run:
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
   rtk proxy task ci
   ```
   Expected: exit 0, and no `task: Failed to run task` line. Then run, as its own block:
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
   rtk proxy mkdir -p /tmp/go-tricorder-phase3d
   rtk proxy sh -c "GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase3d/lint-cache.XXXXXX) bin/custom-gcl run"
   ```
   Expected: `0 issues.` (the self-lint on a fresh cache).
2. **Unit tests.** Run:
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
   rtk proxy go test -count=1 ./analyzers/... ./internal/...
   ```
   Expected: every line starts with `ok  ` or `?   `, and none with `FAIL`.
3. **e2e, three times in a row, and the golden size.** Run:
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
   rtk proxy go test -tags e2e -count=1 ./e2e
   rtk proxy go test -tags e2e -count=1 ./e2e
   rtk proxy go test -tags e2e -count=1 ./e2e
   rtk proxy wc -l e2e/testdata/upstream/expected.txt
   ```
   Expected: three lines starting `ok  	github.com/jacaudi/tricorder/e2e`, then
   `223 e2e/testdata/upstream/expected.txt`.
4. **RULES.md rows** (design §9, slice 3d). Run:
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
   rtk proxy grep -cE '^[|] <a id=.tr-(optionstyle|buildererr|versionvars).></a>' RULES.md
   rtk proxy grep -cE '^[|] (GS-14|GS-15|GS-35) [|].*[|] tricorder `(optionstyle|versionvars)` [|] ENFORCED [|] P3 [|]$' RULES.md
   rtk proxy grep -cE '^[|] UP-83 [|].*revive `argument-limit`.*tricorder `optionstyle`.*[|] PARTIAL [|] — [|]$' RULES.md
   rtk proxy grep -c 'ioutil.WriteFile`, and a write before `t.Chdir`' RULES.md
   rtk proxy grep -c 'D57–D127' RULES.md
   rtk proxy grep -c '^| <a id="tr-' RULES.md
   ```
   Expected: `3`, then `3`, then `1`, then `1`, then `1`, then `30`. Then run, as its own block:
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
   rtk proxy grep -E '\| GAP \| P3' RULES.md
   ```
   Expected: no output (grep exits 1 when nothing matches): no RULES.md row is left at GAP with
   Phase P3, which is Phase 3's exit (design §1, §11.3).
5. **Config.** Run:
   ```bash
   # raw output
   cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase3d
   rtk proxy bin/custom-gcl config verify -c config/golangci.yml
   rtk proxy task floor:check
   ```
   Expected: `config verify` prints nothing and exits 0; `floor:check` prints `ok` for all 10
   items.

## Parked gate findings

From the planning session, deliberately not changed:
- **Four follow-ups stay parked (design D120):** the rule URL and `Doc` sentence in each analyzer,
  the hand-synced decision range (Task 5 moves it to `D57–D127` for the last time, as D120 says),
  `assertreuse`'s "(samber testing)" citation, and design D106's two narrow spots.
- **For jacaudi, design wording (gate 1, correctness M4 and M8):** design §8.4 says `buildererr`'s
  known gap "§9.4 records it", but §9.4 has no `buildererr` row (§9.5: it has no GS row), so the
  gap is recorded only in §8.4; and the §5.1 text of design §10.11 names "basic, slice, map or func
  types" while `optionstyle` also reports pointers to interfaces, arrays, channels, type parameters
  and pointers (D121). Both are approved design text, so this slice writes them as they are; the
  handoff lists them.
- **The roadmap's "(done 2026-10-03)"** is the planning date (correctness M7). A run that crosses
  midnight records the plan's date, which is still the day the slice was planned.
- **`Build` is matched by name in two analyzers** (principles M7): `nogoinctor` checks any method
  named `Build`, and `buildererr` a builder's. They share the literal, not the concept, so no
  constant is extracted. `strenumcodec.receiverType` and `buildererr.named` are the second copy of
  one receiver lookup; a third copy extracts it, as D118 and D126 did for the `error` check.
- **Two edit mechanisms** (principles M8): Task 5 uses an all-or-nothing script and the other tasks
  use replace steps, and `current/expected.txt` is replaced whole. Both are slices 3a–3c's
  conventions.
- **The README rule count is hand-synced.** No test pins "thirty"; Task 5's script changes it, as
  the earlier slices' did.
- **`buildererr`'s churn is 0 because no corpus has a builder** (design D122), so its precision
  rests on its fixtures.
- **`churn.sh` writes one fixed file per corpus in its report directory,** so two runs at once
  would clobber each other. Builders run serially.
- **Churn totals drift by a few findings between runs** with identical per-rule counts; the plan
  compares per-rule counts only.

The planning session could not verify these, and they stay open questions for the run itself:
- The commit steps in a builder's harness: SSH signing through the signing agent and its retry path. The
  scratch copy's commits were signed the same way.
- That the builders' harness applies the RTK hook and the permission rules as the planning
  session's did.
- Network steps on a cold cache (`golangci-lint custom`'s clone).
