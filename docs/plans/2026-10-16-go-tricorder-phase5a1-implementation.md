# go-tricorder Phase 5, slice 5a.1: `mustcall` messages and `errstrcmp` coverage — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development
> (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use
> checkbox (`- [ ]`) syntax for tracking.

**Goal:** Land slice 5a.1, the follow-up jacaudi approved after slice 5a: `mustcall` picks one of
three fixed-input messages (file read, compiled-in template, other `Must*`) instead of one
(addendum D186); `errstrcmp` checks both arguments of `strings.EqualFold`/`Compare` and testify's
`EqualErrorf`/`ErrorContainsf` (D187); the Phase 5 design, roadmap and RULES.md describe what slice
5a shipped (D188).

**Architecture:**
- **Two rule changes (addendum §4.1, §4.2).** Tasks 1 and 2 each change one existing analyzer in
  place, with fixtures for every new class or argument position, and the TR rows that state the old
  behaviour. Neither changes a corpus count, a corpus message, the upstream golden (235 lines) or
  `e2e/testdata/current/expected.txt`.
- **Docs (addendum §4.3, §5 task 3).** Task 3 writes the "Amended after slice 5a" notes from the
  addendum's source map, the roadmap lines, and the RULES.md header sentence.

**Tech Stack:**
- Go 1.27.2 host toolchain; the module targets `go 1.26.0`; analysistest fixture modules say
  `go 1.27`.
- `golang.org/x/tools v0.50.0`.
- golangci-lint v2.14.0, built as `bin/custom-gcl` with the tricorder plugin.
- Task 3.54.0, git 2.50.1, jq.

**Spec:** docs/designs/2026-10-16-go-tricorder-phase5a1-addendum.md (amending docs/designs/2026-10-16-go-tricorder-phase5-design.md §6.4, §6.5)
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
> - No task is `Kind: refactor` or `Kind: rewrite` (tasks 1 and 2 change behaviour by design), so
>   there is no blind A/B.
> - A subagent that returns a safety-classifier refusal instead of a result is
>   `PLAN: BLOCKED — security-sensitive: refusal` (feature-workflow boundaries): never retry or
>   rephrase it.
> - For Task 3, also paste **Slice done criteria**. The controller runs those criteria itself after
>   Task 3's review is clean; the builder does not.
> - **The final whole-branch review (owner's standing instructions).** In addition to the usual
>   integration review: (1) verify every decision this slice rests on (addendum D186–D189 and this
>   plan's rulings) and every factual claim in the branch against Go best practice and the Go source,
>   with sources, listing what could not be verified; (2) vet the branch against KISS, DRY, SOLID,
>   YAGNI and Patchbay with the `ponytail:ponytail` skill loaded, with a verdict per principle.

**Run contract:** (verbatim from the Phase 5 design, §15, with `<x>` = `a1`; approved by jacaudi 2026-10-16)
- **Integration:** (a) merge locally into `main` when green, then remove the worktree.
- **Base branch:** `main`. Each slice forks from `main` after the previous slice has merged (D152).
- **Remote / forge:** none (`git remote get-url origin` prints "No such remote 'origin'"), so there
  is no push and no PR.
- **Ownership:** github.com/jacaudi/tricorder (the intended path) is owned by the user; moot for
  option (a).
- **Direct push to base branch:** never.
- **Branch / worktree:** `feat/go-tricorder-phase5a1` at `.worktrees/feat/go-tricorder-phase5a1`.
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

- **Worktree.** `WT` is `~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1`.
  - Every relative path in this plan is relative to `$WT`.
  - When you create or edit a file with an editing tool, give it the absolute path under `$WT`.
  - Write only inside `$WT`. The one exception is the scratch directory
    `/tmp/go-tricorder-phase5a1/`, for the churn script, the churn copies and reports, and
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
  implementation (TDD). Task 3 has no Go behaviour; its Test note says what proves it.
- **Golden files.**
  - `e2e/testdata/upstream/expected.txt` is only ever written by
    `go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update`.
    Never hand-edit it. It stays at 235 lines through this slice (addendum §4.1, §4.2).
  - `e2e/testdata/current/expected.txt` is hand-maintained; no task in this slice changes it
    (addendum §4.1, §4.2).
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
  written (D72). This slice changes no go-standards text (addendum non-goals).
- **Done.** Every task ends with `task ci` passing: `fmt:check`, `tidy:check`, `lint`, `vuln`,
  `test`, `floor:check` and `e2e`. Every task also runs the self-lint once more on a fresh cache,
  and so does a fix round that changes Go code:
  `rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5a1/lint-cache.XXXXXX) bin/custom-gcl run'`,
  which must print `0 issues.`. Each block that runs it starts with
  `rtk proxy mkdir -p /tmp/go-tricorder-phase5a1`, so the cache directory can always be made.
- **Churn (design D58, D175, §12.2).** The run contract's "session scratchpad" for this run is the
  fixed directory `/tmp/go-tricorder-phase5a1/`, because a builder has no access to
  the planning session's scratchpad path.
  - Churn is measured only with `/tmp/go-tricorder-phase5a1/churn.sh`, whose content is
    below. Before each use, write the file with an editing tool (overwrite if present); it is the
    same file every time.
  - It takes the worktree, a report directory and one or more rules, and prints one line per
    corpus: `<corpus> total=<n> <rule>=<n> …`.
  - It lints `git archive` copies at pinned commits, made under
    `/tmp/go-tricorder-phase5a1/corpora/` on first use, so the corpus repos are only ever read.
  - Compare only the per-rule counts with the task's `Expected:`, never the totals.
  - Run one churn at a time: two runs with the same report directory clobber each other.

```bash
#!/usr/bin/env bash
# churn.sh WT OUT RULE [RULE...] prints, for each Phase 5 churn corpus (design D58,
# D149), the total findings and the count of each named tricorder rule, linting a
# read-only copy made with git archive at the pinned commit under
# /tmp/go-tricorder-phase5a1/corpora. OUT is a directory for the JSON
# reports, so runs with different OUT directories do not clobber each other.
set -euo pipefail
wt=$1
outdir=$2
shift 2
root=/tmp/go-tricorder-phase5a1/corpora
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
    cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1
    rtk proxy mkdir -p /tmp/go-tricorder-phase5a1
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
    `cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1`), and run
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
| `analyzers/mustcall/mustcall.go`, `analyzers/mustcall/testdata/a/**` | 1 | The four Must-call message classes (addendum §4.1) |
| `analyzers/errstrcmp/**`, `internal/testident/testdata/testify/{assert,require}` | 2 | Both arguments of `EqualFold`/`Compare`; testify `…f` names (addendum §4.2) |
| `RULES.md` | 1–3 | TR-mustcall (1); TR-errstrcmp, UP-43 (2); header sentence (3) |
| `docs/designs/2026-10-16-go-tricorder-phase5-design.md`, `docs/roadmap.md` | 3 | Amendment notes (addendum §4.3) and roadmap lines |

## Plan-level rulings

These come from the reference implementation this plan reproduces (built, tested, linted, churned
and run through `task ci` per task in a scratch clone of `main`). Each line: what was decided — why
— what it costs if wrong. Slice 5a's Plan-level rulings 1–47 still bind the two rules except where
the addendum or these rulings say otherwise.

1. `mustcall`'s file-read test (`readsFiles`) walks the already-fixed inputs with `ast.Inspect`
   instead of recording what the fixed-input test visited — a fixed input holds only constants,
   embed variables, template calls whose receiver and arguments the test visits, and `FuncMap`
   values that are identifiers or selectors, so every call found is one the test visited, except
   calls inside a constant expression the test never walks (an `unsafe.Sizeof` operand: a contrived
   `MustX(unsafe.Sizeof(template.Must(template.ParseFiles("a"))))` gets the file-read message) —
   message text only, never a count.
1a. The zero-input rule (a call with no inputs is runtime input) applies to the Must call itself,
   as slice 5a ruling 28 scopes it; a nested `template.ParseFiles()` with no names inside a fixed
   chain still marks a file read, so `template.Must(template.ParseFiles())` gets the file-read
   message although it reads nothing and always fails — degenerate code, unchanged in kind from
   slice 5a — message text only.
2. `templateFunc` single-sources "declared in `text/template` or `html/template`" for the
   fixed-input test and the two new classes (DRY tier A) — one helper, three users — none.
3. `ParseFiles`/`ParseGlob` are matched by object through `typeutil.Callee`, covering the package
   function and the `*Template` method — the addendum says "matched by object" — none.
4. Nested Must calls are classified each on its own and both reported (slice 5a ruling 32): in
   `template.Must(template.Must(template.New("x").Parse(p)).ParseGlob("*.t"))` the inner call is
   a compiled-in template and the outer one reads files — the addendum's order applies per call —
   one fixture line.
5. `analyzers/mustcall/doc.go` is unchanged (it states no message); `analyzers/errstrcmp/doc.go` is
   updated (it named the old testify coverage) — addendum §5's file lists name the files a task may
   touch, not files it must change — cost if wrong: a one-line edit.
6. testify's four new names are listed explicitly rather than by stripping a trailing `f` —
   D187's exact set — none.
7. RULES.md Source(s) cells gain the addendum's text after their last entry — easier to transcribe
   and check — a cosmetic reorder.
8. The Phase 5 design's Status paragraph keeps its later sentences ("Decisions D152–D185 were made
   with jacaudi…", the "settled here" rule); only the status sentence is replaced by addendum §4.3's
   text — the kept text still describes that design's own decisions — cost if wrong: the whole
   paragraph is replaced instead.
9. The roadmap's "run as seven slices, 5a–5g" stays — 5a.1 is a follow-up branch, not a slice of
   the count (the addendum amends D152 for it) — one word.
10. Churn totals move by ±1 between runs because revive's `epoch-naming` and `package-naming`
    findings are nondeterministic on the corpora; compare only the per-rule counts (Global
    Constraints already say so) — none.
11. Plan file name: this plan is `docs/plans/2026-10-16-go-tricorder-phase5a1-implementation.md`;
    Task 3's roadmap text links it by that name.

---

### Task 1: `mustcall` fixed-input message classes (addendum §4.1, D186)

**Files:**
- Modify: `RULES.md`, `analyzers/mustcall/mustcall.go`, `analyzers/mustcall/testdata/a/a.go`

**Interfaces:**
- Consumes: the shipped `mustcall` analyzer (slice 5a), `typeutil.Callee`, `typeident.Is`.
- Produces: no new API; `mustcall.Analyzer` picks one of four Must-call messages.

- [ ] **Step 1: Write the failing tests.** Every class gets a positive fixture; every shipped runtime and regexp expectation is unchanged, and every shipped fixed-input expectation moves to its class's message.

In `analyzers/mustcall/testdata/a/a.go`, make these 7 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 7. Replace

```go
	htmltemplate "html/template"
```

with

```go
	htmltemplate "html/template"
	"net/netip"
```

Replacement 2 of 7. Replace

```go
func upper(s string) string { return strings.ToUpper(s) }
```

with

```go
func upper(s string) string { return strings.ToUpper(s) }

func funcMap() template.FuncMap { return template.FuncMap{"upper": upper} }
```

Replacement 3 of 7. Replace

```go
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
```

with

```go
// File reads: a ParseFiles or ParseGlob call anywhere in a fixed chain reads
// files relative to the working directory, not input fixed at build time.

func ParseFiles() *template.Template {
	return template.Must(template.ParseFiles("a.html")) // want `^… reads files relative to the working directory inside ParseFiles; embed them with //go:embed and parse once with template\.ParseFS in a package-level var, or call the error-returning form and return the error \(Google style: Must functions\)$`
}

func ParseGlob() *template.Template {
	return template.Must(template.New("x").ParseGlob("*.tmpl")) // want `^… reads files relative to the working directory inside ParseGlob;`
}

func HTMLParseFiles() *htmltemplate.Template {
	return htmltemplate.Must(htmltemplate.ParseFiles("a.html", "b.html")) // want `^… reads files relative to the working directory inside HTMLParseFiles;`
}

func HTMLParseGlob() *htmltemplate.Template {
	return htmltemplate.Must(htmltemplate.New("x").ParseGlob("*.html")) // want `^… reads files relative to the working directory inside HTMLParseGlob;`
}

// Each Must call gets its own class: the inner one parses a compiled-in
// template, the outer one's chain reads files.
func ParseThenGlob() *template.Template {
	return template.Must(template.Must(template.New("x").Parse(page)).ParseGlob("*.tmpl")) // want `^… reads files relative to the working directory inside ParseThenGlob;` `^… runs inside ParseThenGlob on input fixed at build time;`
}

// A file read deep in the receiver chain still reads files.
func CloneParsed() *template.Template {
	return template.Must(template.Must(template.ParseFiles("a.html")).Clone()) // want `^… reads files relative to the working directory inside CloneParsed;` `^… reads files relative to the working directory inside CloneParsed;`
}

// A file read on runtime input is runtime input.
func ParseFilesParam(name string) *template.Template {
	return template.Must(template.ParseFiles(name)) // want `^template\.Must\(template\.ParseFiles\(name\)\) can panic at run time inside ParseFilesParam;`
}

func ParseFilesReceiver(t *template.Template) *template.Template {
	return template.Must(t.ParseFiles("a")) // want `^template\.Must\(t\.ParseFiles\("a"\)\) can panic at run time inside ParseFilesReceiver;`
}

func ParseGlobFuncs() *template.Template {
	return template.Must(template.New("x").Funcs(funcMap()).ParseGlob("*.tmpl")) // want `^… can panic at run time inside ParseGlobFuncs;`
}

// Compiled-in templates: a text/template or html/template Must on input
// fixed at build time that reads no files.

func ParseFS() *template.Template {
	return template.Must(template.ParseFS(files, "tmpl/*.tmpl")) // want `^… runs inside ParseFS on input fixed at build time; build it once in a package-level var that callers only read or Execute, so a bad input fails at startup and in go test \(Google style: Must functions\)$`
}

func HTMLParseFS() *htmltemplate.Template {
	return htmltemplate.Must(htmltemplate.ParseFS(files, "tmpl/*.tmpl")) // want `^… runs inside HTMLParseFS on input fixed at build time; build it once in a package-level var that callers only read or Execute,`
}

func Chain() *template.Template {
	return template.Must(template.New("x").Funcs(template.FuncMap{"upper": upper, "lower": strings.ToLower}).Parse(page)) // want `^… runs inside Chain on input fixed at build time; build it once in a package-level var that callers only read or Execute,`
}

func HTMLChain() *htmltemplate.Template {
	return htmltemplate.Must(htmltemplate.New("x").Funcs(htmltemplate.FuncMap{"upper": upper}).Parse("{{.}}")) // want `^… runs inside HTMLChain on input fixed at build time; build it once in a package-level var that callers only read or Execute,`
}

// Other Must* calls on fixed input: a user's own MustX, a method Must, and a
// non-template standard-library Must*, regexp's on a fixed pattern that is not
// a constant included.

func Constant() int {
	return MustParse("42") // want `^MustParse\("42"\) runs inside Constant on constant arguments; unless it reads files or the environment or Constant changes the result, build it once in a package-level var so a bad input fails at startup and in go test; otherwise call the error-returning form and return the error \(Google style: Must functions\)$`
}

func ConstantExpr() int {
	return MustParse(word + "x") // want `^MustParse\(word \+ "x"\) runs inside ConstantExpr on constant arguments;`
}

func Embedded() int {
	return MustParse(page) + MustParse(grouped) // want `^MustParse\(page\) runs inside Embedded on constant arguments;` `^MustParse\(grouped\) runs inside Embedded on constant arguments;`
}

// Code has a Must method; a constant receiver is fixed.
type Code string

func (c Code) Must(s string) int { return len(c) + len(s) }

func Method() int {
	return Code("a").Must("b") // want `^Code\("a"\)\.Must\("b"\) runs inside Method on constant arguments;`
}

func EmbeddedPattern() *regexp.Regexp {
	return regexp.MustCompile(page) // want `^regexp\.MustCompile\(page\) runs inside EmbeddedPattern on constant arguments;`
}

func Stdlib() netip.Addr {
	return netip.MustParseAddr("127.0.0.1") // want `^netip\.MustParseAddr\("127\.0\.0\.1"\) runs inside Stdlib on constant arguments;`
```

Replacement 4 of 7. Replace

```go
	return MustParse("1") // want `^MustParse\("1"\) runs inside Serve on input fixed`
```

with

```go
	return MustParse("1") // want `^MustParse\("1"\) runs inside Serve on constant arguments;`
```

Replacement 5 of 7. Replace

```go
		return MustParse("1") // want `^MustParse\("1"\) runs inside Later on input fixed`
```

with

```go
		return MustParse("1") // want `^MustParse\("1"\) runs inside Later on constant arguments;`
```

Replacement 6 of 7. Replace

```go
	_ = MustParse("1") // want `^MustParse\("1"\) runs inside main on input fixed`
```

with

```go
	_ = MustParse("1") // want `^MustParse\("1"\) runs inside main on constant arguments;`
```

Replacement 7 of 7. Replace

```go
	_ = MustParse("1") // want `^MustParse\("1"\) runs inside init on input fixed`
```

with

```go
	_ = MustParse("1") // want `^MustParse\("1"\) runs inside init on constant arguments;`
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1
rtk proxy go test -count=1 ./analyzers/mustcall
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
--- FAIL: TestMustcall (0.34s)
    analysistest.go:656: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:108:9: diagnostic "… runs inside ParseFiles on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)" does not match pattern `^… reads files relative to the working directory inside ParseFiles; embed them with //go:embed and parse once with template\.ParseFS in a package-level var, or call the error-returning form and return the error \(Google style: Must functions\)$`
    analysistest.go:656: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:112:9: diagnostic "… runs inside ParseGlob on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)" does not match pattern `^… reads files relative to the working directory inside ParseGlob;`
    analysistest.go:656: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:116:9: diagnostic "… runs inside HTMLParseFiles on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)" does not match pattern `^… reads files relative to the working directory inside HTMLParseFiles;`
    analysistest.go:656: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:120:9: diagnostic "… runs inside HTMLParseGlob on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)" does not match pattern `^… reads files relative to the working directory inside HTMLParseGlob;`
    analysistest.go:656: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:126:23: diagnostic "… runs inside ParseThenGlob on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)" does not match pattern `^… reads files relative to the working directory inside ParseThenGlob;`
    analysistest.go:656: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:131:9: diagnostic "… runs inside CloneParsed on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)" does not match pattern `^… reads files relative to the working directory inside CloneParsed;` or `^… reads files relative to the working directory inside CloneParsed;`
    analysistest.go:656: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:131:23: diagnostic "… runs inside CloneParsed on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)" does not match pattern `^… reads files relative to the working directory inside CloneParsed;` or `^… reads files relative to the working directory inside CloneParsed;`
    analysistest.go:656: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:151:9: diagnostic "… runs inside ParseFS on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)" does not match pattern `^… runs inside ParseFS on input fixed at build time; build it once in a package-level var that callers only read or Execute, so a bad input fails at startup and in go test \(Google style: Must functions\)$`
    analysistest.go:656: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:155:9: diagnostic "… runs inside HTMLParseFS on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)" does not match pattern `^… runs inside HTMLParseFS on input fixed at build time; build it once in a package-level var that callers only read or Execute,`
    analysistest.go:656: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:159:9: diagnostic "… runs inside Chain on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)" does not match pattern `^… runs inside Chain on input fixed at build time; build it once in a package-level var that callers only read or Execute,`
    analysistest.go:656: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:163:9: diagnostic "… runs inside HTMLChain on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)" does not match pattern `^… runs inside HTMLChain on input fixed at build time; build it once in a package-level var that callers only read or Execute,`
    analysistest.go:656: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:171:9: diagnostic "MustParse(\"42\") runs inside Constant on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)" does not match pattern `^MustParse\("42"\) runs inside Constant on constant arguments; unless it reads files or the environment or Constant changes the result, build it once in a package-level var so a bad input fails at startup and in go test; otherwise call the error-returning form and return the error \(Google style: Must functions\)$`
    analysistest.go:656: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:175:9: diagnostic "MustParse(word + \"x\") runs inside ConstantExpr on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)" does not match pattern `^MustParse\(word \+ "x"\) runs inside ConstantExpr on constant arguments;`
    analysistest.go:656: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:179:9: diagnostic "MustParse(page) runs inside Embedded on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)" does not match pattern `^MustParse\(page\) runs inside Embedded on constant arguments;` or `^MustParse\(grouped\) runs inside Embedded on constant arguments;`
    analysistest.go:656: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:179:27: diagnostic "MustParse(grouped) runs inside Embedded on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)" does not match pattern `^MustParse\(page\) runs inside Embedded on constant arguments;` or `^MustParse\(grouped\) runs inside Embedded on constant arguments;`
    analysistest.go:656: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:188:9: diagnostic "Code(\"a\").Must(\"b\") runs inside Method on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)" does not match pattern `^Code\("a"\)\.Must\("b"\) runs inside Method on constant arguments;`
    analysistest.go:656: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:192:9: diagnostic "regexp.MustCompile(page) runs inside EmbeddedPattern on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)" does not match pattern `^regexp\.MustCompile\(page\) runs inside EmbeddedPattern on constant arguments;`
    analysistest.go:656: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:196:9: diagnostic "netip.MustParseAddr(\"127.0.0.1\") runs inside Stdlib on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)" does not match pattern `^netip\.MustParseAddr\("127\.0\.0\.1"\) runs inside Stdlib on constant arguments;`
    analysistest.go:656: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:216:9: diagnostic "MustParse(\"1\") runs inside Serve on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)" does not match pattern `^MustParse\("1"\) runs inside Serve on constant arguments;`
    analysistest.go:656: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:221:10: diagnostic "MustParse(\"1\") runs inside Later on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)" does not match pattern `^MustParse\("1"\) runs inside Later on constant arguments;`
    analysistest.go:656: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:228:6: diagnostic "MustParse(\"1\") runs inside main on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)" does not match pattern `^MustParse\("1"\) runs inside main on constant arguments;`
    analysistest.go:656: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:234:6: diagnostic "MustParse(\"1\") runs inside init on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)" does not match pattern `^MustParse\("1"\) runs inside init on constant arguments;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:108: no diagnostic was reported matching `^… reads files relative to the working directory inside ParseFiles; embed them with //go:embed and parse once with template\.ParseFS in a package-level var, or call the error-returning form and return the error \(Google style: Must functions\)$`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:112: no diagnostic was reported matching `^… reads files relative to the working directory inside ParseGlob;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:116: no diagnostic was reported matching `^… reads files relative to the working directory inside HTMLParseFiles;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:120: no diagnostic was reported matching `^… reads files relative to the working directory inside HTMLParseGlob;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:126: no diagnostic was reported matching `^… reads files relative to the working directory inside ParseThenGlob;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:131: no diagnostic was reported matching `^… reads files relative to the working directory inside CloneParsed;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/mustcall/testdata/a/a.go:131: no diagnostic was reported matching `^… reads files relative to the working directory inside CloneParsed;`
```

- [ ] **Step 3: Implement.** The message `switch` in addendum §4.1's order, with `readsFiles` and `templateFunc`.

In `analyzers/mustcall/mustcall.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
	if in := inputs(info, call); len(in) > 0 && c.allFixed(in) {
		c.pass.Reportf(call.Pos(), "%s runs inside %s on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)", exprident.Print(call), fn)
		return
	}
	// Hoisting a call on runtime input would change what it computes: every
	// uuid.Must(uuid.NewV7()) in a package-level var is the same ID.
	c.pass.Reportf(call.Pos(), "%s can panic at run time inside %s; call the error-returning form and return the error (Google style: Must functions)", exprident.Print(call), fn)
```

with

```go
	// The message classes, in the order the slice 5a.1 addendum §4.1 picks
	// them.
	in := inputs(info, call)
	switch {
	case len(in) == 0 || !c.allFixed(in):
		// Hoisting a call on runtime input would change what it computes:
		// every uuid.Must(uuid.NewV7()) in a package-level var is the same ID.
		c.pass.Reportf(call.Pos(), "%s can panic at run time inside %s; call the error-returning form and return the error (Google style: Must functions)", exprident.Print(call), fn)
	case readsFiles(info, in):
		c.pass.Reportf(call.Pos(), "%s reads files relative to the working directory inside %s; embed them with //go:embed and parse once with template.ParseFS in a package-level var, or call the error-returning form and return the error (Google style: Must functions)", exprident.Print(call), fn)
	case templateFunc(callee):
		c.pass.Reportf(call.Pos(), "%s runs inside %s on input fixed at build time; build it once in a package-level var that callers only read or Execute, so a bad input fails at startup and in go test (Google style: Must functions)", exprident.Print(call), fn)
	default:
		c.pass.Reportf(call.Pos(), "%s runs inside %s on constant arguments; unless it reads files or the environment or %s changes the result, build it once in a package-level var so a bad input fails at startup and in go test; otherwise call the error-returning form and return the error (Google style: Must functions)", exprident.Print(call), fn, fn)
	}
}

// readsFiles reports whether the fixed inputs es call ParseFiles or ParseGlob
// of text/template or html/template, as a function or a method. Every call in
// a fixed input is part of the chain, except inside a constant expression such
// as an unsafe.Sizeof operand, which the fixed-input test never walks.
func readsFiles(info *types.Info, es []ast.Expr) bool {
	found := false
	for _, e := range es {
		ast.Inspect(e, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				fn, _ := typeutil.Callee(info, call).(*types.Func)
				found = found || templateFunc(fn) && (fn.Name() == "ParseFiles" || fn.Name() == "ParseGlob")
			}
			return !found
		})
	}
	return found
}

// templateFunc reports whether fn, which may be nil, is a function or method
// declared in text/template or html/template.
func templateFunc(fn *types.Func) bool {
	return fn != nil && fn.Pkg() != nil && (fn.Pkg().Path() == "text/template" || fn.Pkg().Path() == "html/template")
```

Replacement 2 of 2. Replace

```go
		fn, ok := typeutil.Callee(info, e).(*types.Func)
		if !ok || fn.Pkg() == nil || fn.Pkg().Path() != "text/template" && fn.Pkg().Path() != "html/template" {
			return false
		}
		return c.allFixed(inputs(info, e))
```

with

```go
		fn, _ := typeutil.Callee(info, e).(*types.Func)
		return templateFunc(fn) && c.allFixed(inputs(info, e))
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1
rtk proxy go test -count=1 ./analyzers/mustcall
```

Expected:

```
ok  	github.com/jacaudi/tricorder/analyzers/mustcall
```

- [ ] **Step 5: Update the TR-mustcall row.**

In `RULES.md`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```markdown
| <a id="tr-mustcall"></a>TR-mustcall | `Must*` call, or `regexp` compile of a constant pattern, inside a function body other than `init`, `main` in package `main` and `Must*` functions; a call on input fixed at build time (constants, `//go:embed` variables, `text/template` and `html/template` chains of them) is told to move to a package-level `var`, a call on runtime input to return the error. Not checked in `_test.go` files, which are an allowed place | GD#must-functions; go-standards §4.5, §5.4; D155, D156, D173, D178; Phase 5 design §6.5 | tricorder `mustcall` | ENFORCED | P5 |
```

with

```markdown
| <a id="tr-mustcall"></a>TR-mustcall | `Must*` call, or `regexp` compile of a constant pattern, inside a function body other than `init`, `main` in package `main` and `Must*` functions; four messages: a call on runtime input is told to return the error; on input fixed at build time (constants, `//go:embed` variables, `text/template` and `html/template` chains of them), a chain that reads files (`ParseFiles`, `ParseGlob`) is told to embed them or return the error, a compiled-in `text/template` or `html/template` `Must` to move to a package-level `var` that callers only read or `Execute`, and any other `Must*` to move to a package-level `var` unless it reads files or the environment or its function changes the result. Not checked in `_test.go` files, which are an allowed place | GD#must-functions; go-standards §4.5, §5.4; D155, D156, D173, D178; Phase 5 design §6.5; D186; Phase 5a.1 addendum §4.1 | tricorder `mustcall` | ENFORCED | P5 |
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output with no `task: Failed to run task` line, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then no diff output, then `235 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1
rtk proxy mkdir -p /tmp/go-tricorder-phase5a1
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5a1/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1
rtk proxy bash /tmp/go-tricorder-phase5a1/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1 /tmp/go-tricorder-phase5a1/churn-out mustcall
```

Expected: `stormglass … mustcall=39`, `fleet-cli … mustcall=3`, `diyddns … mustcall=3`. Unchanged from slice 5a: every corpus hit is runtime input or a constant regexp (addendum §4.1).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1
rtk proxy git add RULES.md analyzers/mustcall/mustcall.go analyzers/mustcall/testdata
rtk proxy git commit -m "feat(mustcall): pick the fixed-input message by what the input is" -m "Slice 5a.1 addendum §4.1, D186: a fixed Must-call chain that contains a text/template or html/template ParseFiles or ParseGlob call gets a file-read message (embed and ParseFS, or the error-returning form); a fixed Must callee from text/template or html/template gets the hoist advice qualified with callers only reading or executing the shared value; any other fixed Must* gets the hoist advice qualified for file, environment and mutation effects. Runtime-input and regexp messages, the fixed-input test (receiver first, no-input calls runtime) and every report position are unchanged." -m "RULES.md: TR-mustcall names the four messages and cites D186. Upstream golden 235 lines and current/ unchanged. Churn unchanged: stormglass 39, fleet-cli 3, diyddns 3." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(mustcall): pick the fixed-input message by what the input is`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 2: `errstrcmp` coverage: both arguments of `EqualFold`/`Compare`, testify `…f` names (addendum §4.2, D187)

**Files:**
- Modify: `RULES.md`, `analyzers/errstrcmp/doc.go`, `analyzers/errstrcmp/errstrcmp.go`, `analyzers/errstrcmp/testdata/a/a.go`, `analyzers/errstrcmp/testdata/a/testify_test.go`, `internal/testident/testdata/testify/assert/assert.go`, `internal/testident/testdata/testify/require/require.go`

**Interfaces:**
- Consumes: the shipped `errstrcmp` analyzer (slice 5a), the shared testify stub.
- Produces: no new API; the testify stub gains `EqualErrorf`/`ErrorContainsf` (functions and `*Assertions` methods).

- [ ] **Step 1: Write the failing tests.** Fixtures cover both arguments (direct, through `ToLower`, through a local), the five first-argument-only functions' second argument (negative), each `…f` name as function and method, and two error texts in one call.

In `analyzers/errstrcmp/testdata/a/a.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
// Only the first argument is the error's text in the design's reading.
func secondArgument(err error) bool {
	return strings.Contains("x", err.Error())
```

with

```go
// EqualFold and Compare are symmetric, so their second argument is checked
// too: directly, through a fold, and through one variable.
func symmetric(err error) []bool {
	msg := err.Error() // want `^error compared by its text;`
	return []bool{
		strings.EqualFold("x", err.Error()),                    // want `^error compared by its text;`
		strings.Compare("x", err.Error()) == 0,                 // want `^error compared by its text;`
		strings.EqualFold("eof", strings.ToLower(err.Error())), // want `^error compared by its text;`
		strings.Compare("x", msg) < 0,
	}
}

// Both arguments are Error() calls: each is reported.
func sameFold(a, b error) []bool {
	return []bool{
		strings.EqualFold(a.Error(), b.Error()),    // want `^error compared by its text;` `^error compared by its text;`
		strings.Compare(a.Error(), b.Error()) == 0, // want `^error compared by its text;` `^error compared by its text;`
	}
}

// One Error() call through a variable in both arguments is reported once.
func sameVar(err error) bool {
	msg := err.Error() // want `^error compared by its text;`
	return strings.EqualFold(msg, msg)
}

// One multi-value call passes both arguments; neither is an Error() call.
func spread(a, b error) bool {
	return strings.EqualFold(texts(a, b))
}

func texts(a, b error) (string, string) { return a.Error(), b.Error() }

// The other matchers' second argument searches for the error's text inside
// other text, which does not distinguish errors.
func secondArgument(err error) []bool {
	return []bool{
		strings.Contains("x", err.Error()),
		strings.ContainsAny("xy", err.Error()),
		strings.HasPrefix("x", err.Error()),
		strings.HasSuffix("x", err.Error()),
		strings.Index("x", err.Error()) >= 0,
	}
```

Replace the whole of `analyzers/errstrcmp/testdata/a/testify_test.go` with:

```go
package a

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testify's EqualError and ErrorContains and their …f forms, as functions and
// as *Assertions methods of assert and require; the report is at the call.
func TestTestify(t *testing.T) {
	err := errNotFound
	assert.EqualError(t, err, "not found")                 // want `^error compared by its text;`
	assert.ErrorContains(t, err, "not")                    // want `^error compared by its text;`
	require.EqualError(t, err, "not found")                // want `^error compared by its text;`
	require.ErrorContains(t, err, "not")                   // want `^error compared by its text;`
	assert.EqualErrorf(t, err, "not found", "case %d", 1)  // want `^error compared by its text;`
	assert.ErrorContainsf(t, err, "not", "case %d", 1)     // want `^error compared by its text;`
	require.EqualErrorf(t, err, "not found", "case %d", 1) // want `^error compared by its text;`
	require.ErrorContainsf(t, err, "not", "case %d", 1)    // want `^error compared by its text;`
	a := assert.New(t)
	a.EqualError(err, "not found")                // want `^error compared by its text;`
	a.ErrorContains(err, "not")                   // want `^error compared by its text;`
	a.EqualErrorf(err, "not found", "case %d", 1) // want `^error compared by its text;`
	a.ErrorContainsf(err, "not", "case %d", 1)    // want `^error compared by its text;`
	r := require.New(t)
	r.EqualError(err, "not found")                // want `^error compared by its text;`
	r.ErrorContains(err, "not")                   // want `^error compared by its text;`
	r.EqualErrorf(err, "not found", "case %d", 1) // want `^error compared by its text;`
	r.ErrorContainsf(err, "not", "case %d", 1)    // want `^error compared by its text;`
	assert.NoError(t, nil)
	require.NoError(t, nil)
}
```

In `internal/testident/testdata/testify/assert/assert.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
func ErrorContains(t TestingT, theError error, contains string, msgAndArgs ...any) bool { return false }

// Assertions holds the TestingT the methods report to.
```

with

```go
func ErrorContains(t TestingT, theError error, contains string, msgAndArgs ...any) bool { return false }

// EqualErrorf marks the test failed when theError's text is not errString.
func EqualErrorf(t TestingT, theError error, errString, msg string, args ...any) bool { return false }

// ErrorContainsf marks the test failed when theError's text does not contain
// contains.
func ErrorContainsf(t TestingT, theError error, contains, msg string, args ...any) bool { return false }

// Assertions holds the TestingT the methods report to.
```

Replacement 2 of 2. Replace

```go
func (a *Assertions) ErrorContains(theError error, contains string, msgAndArgs ...any) bool {
	return false
}
```

with

```go
func (a *Assertions) ErrorContains(theError error, contains string, msgAndArgs ...any) bool {
	return false
}

// EqualErrorf marks the test failed when theError's text is not errString.
func (a *Assertions) EqualErrorf(theError error, errString, msg string, args ...any) bool {
	return false
}

// ErrorContainsf marks the test failed when theError's text does not contain
// contains.
func (a *Assertions) ErrorContainsf(theError error, contains, msg string, args ...any) bool {
	return false
}
```

In `internal/testident/testdata/testify/require/require.go`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```go
func ErrorContains(t TestingT, theError error, contains string, msgAndArgs ...any) {}

// Assertions holds the TestingT the methods report to.
```

with

```go
func ErrorContains(t TestingT, theError error, contains string, msgAndArgs ...any) {}

// EqualErrorf stops the test when theError's text is not errString.
func EqualErrorf(t TestingT, theError error, errString, msg string, args ...any) {}

// ErrorContainsf stops the test when theError's text does not contain
// contains.
func ErrorContainsf(t TestingT, theError error, contains, msg string, args ...any) {}

// Assertions holds the TestingT the methods report to.
```

Replacement 2 of 2. Replace

```go
func (a *Assertions) ErrorContains(theError error, contains string, msgAndArgs ...any) {}
```

with

```go
func (a *Assertions) ErrorContains(theError error, contains string, msgAndArgs ...any) {}

// EqualErrorf stops the test when theError's text is not errString.
func (a *Assertions) EqualErrorf(theError error, errString, msg string, args ...any) {}

// ErrorContainsf stops the test when theError's text does not contain
// contains.
func (a *Assertions) ErrorContainsf(theError error, contains, msg string, args ...any) {}
```

- [ ] **Step 2: Run them to verify they fail**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1
rtk proxy go test -count=1 ./analyzers/errstrcmp
```

Expected: the command fails, and its output contains each of these lines, in any order (other lines may appear too):

```
--- FAIL: TestErrstrcmp (0.33s)
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/errstrcmp/testdata/a/a.go:50: no diagnostic was reported matching `^error compared by its text;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/errstrcmp/testdata/a/a.go:52: no diagnostic was reported matching `^error compared by its text;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/errstrcmp/testdata/a/a.go:53: no diagnostic was reported matching `^error compared by its text;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/errstrcmp/testdata/a/a.go:54: no diagnostic was reported matching `^error compared by its text;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/errstrcmp/testdata/a/a.go:62: no diagnostic was reported matching `^error compared by its text;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/errstrcmp/testdata/a/a.go:63: no diagnostic was reported matching `^error compared by its text;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/errstrcmp/testdata/a/a.go:50: no diagnostic was reported matching `^error compared by its text;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/errstrcmp/testdata/a/a.go:52: no diagnostic was reported matching `^error compared by its text;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/errstrcmp/testdata/a/a.go:53: no diagnostic was reported matching `^error compared by its text;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/errstrcmp/testdata/a/a.go:54: no diagnostic was reported matching `^error compared by its text;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/errstrcmp/testdata/a/a.go:62: no diagnostic was reported matching `^error compared by its text;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/errstrcmp/testdata/a/a.go:63: no diagnostic was reported matching `^error compared by its text;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/errstrcmp/testdata/a/testify_test.go:18: no diagnostic was reported matching `^error compared by its text;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/errstrcmp/testdata/a/testify_test.go:19: no diagnostic was reported matching `^error compared by its text;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/errstrcmp/testdata/a/testify_test.go:20: no diagnostic was reported matching `^error compared by its text;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/errstrcmp/testdata/a/testify_test.go:21: no diagnostic was reported matching `^error compared by its text;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/errstrcmp/testdata/a/testify_test.go:25: no diagnostic was reported matching `^error compared by its text;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/errstrcmp/testdata/a/testify_test.go:26: no diagnostic was reported matching `^error compared by its text;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/errstrcmp/testdata/a/testify_test.go:30: no diagnostic was reported matching `^error compared by its text;`
    analysistest.go:713: ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1/analyzers/errstrcmp/testdata/a/testify_test.go:31: no diagnostic was reported matching `^error compared by its text;`
FAIL
FAIL	github.com/jacaudi/tricorder/analyzers/errstrcmp	0.605s
FAIL
```

- [ ] **Step 3: Implement.** Both arguments for `EqualFold`/`Compare`, and the two `…f` names.

In `analyzers/errstrcmp/doc.go`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```go
// ErrorContains (Google style: error structure; Phase 5 design §6.4).
```

with

```go
// ErrorContains and their …f forms (Google style: error structure; Phase 5
// design §6.4).
```

In `analyzers/errstrcmp/errstrcmp.go`, make these 3 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 3. Replace

```go
// call reports a strings matcher whose first argument is an error's text, and
// testify's EqualError and ErrorContains.
func (c *checker) call(call *ast.CallExpr) {
	info := c.pass.TypesInfo
	switch objident.PkgFunc(info, call, "strings") {
	case "Contains", "ContainsAny", "HasPrefix", "HasSuffix", "EqualFold", "Index", "Compare":
		c.report(c.text(call.Args[0]))
```

with

```go
// call reports a strings matcher whose first argument is an error's text,
// either argument for the symmetric EqualFold and Compare, and testify's
// EqualError and ErrorContains with their …f forms. The other matchers'
// second argument looks for the error's text inside other text, which does
// not tell errors apart.
func (c *checker) call(call *ast.CallExpr) {
	info := c.pass.TypesInfo
	switch objident.PkgFunc(info, call, "strings") {
	case "Contains", "ContainsAny", "HasPrefix", "HasSuffix", "Index":
		c.report(c.text(call.Args[0]))
		return
	case "EqualFold", "Compare":
		// One multi-value argument, EqualFold(pair()), is not an Error() call.
		for _, arg := range call.Args {
			c.report(c.text(arg))
		}
```

Replacement 2 of 3. Replace

```go
// testifyText reports whether call is testify's EqualError or ErrorContains,
// an assert or require function or *Assertions method.
```

with

```go
// testifyText reports whether call is testify's EqualError, EqualErrorf,
// ErrorContains or ErrorContainsf, an assert or require function or
// *Assertions method.
```

Replacement 3 of 3. Replace

```go
		return fn.Name() == "EqualError" || fn.Name() == "ErrorContains"
```

with

```go
		switch fn.Name() {
		case "EqualError", "EqualErrorf", "ErrorContains", "ErrorContainsf":
			return true
		}
```

- [ ] **Step 4: Run them to verify they pass**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1
rtk proxy go test -count=1 ./analyzers/errstrcmp ./internal/testident ./analyzers/oncefunc
```

Expected:

```
ok  	github.com/jacaudi/tricorder/analyzers/errstrcmp
ok  	github.com/jacaudi/tricorder/internal/testident
ok  	github.com/jacaudi/tricorder/analyzers/oncefunc
```

- [ ] **Step 5: Update the TR-errstrcmp row and the UP-43 cell.**

In `RULES.md`, make these 2 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 2. Replace

```markdown
| <a id="tr-errstrcmp"></a>TR-errstrcmp | Error distinguished by its `Error()` text: an operand of `==`/`!=`, a `switch` tag, or the first argument of a `strings` matcher, directly, through `strings.ToLower`/`ToUpper`/`TrimSpace` or one `:=` variable; testify `EqualError`/`ErrorContains`; `_test.go` files included | GB#error-structure, TC#test-error-semantics, GD#test-error-semantics; D153, D162, D184; Phase 5 design §6.4 | tricorder `errstrcmp` | ENFORCED | P5 |
```

with

```markdown
| <a id="tr-errstrcmp"></a>TR-errstrcmp | Error distinguished by its `Error()` text: an operand of `==`/`!=`, a `switch` tag, or the first argument of a `strings` matcher (either argument of `EqualFold`/`Compare`), directly, through `strings.ToLower`/`ToUpper`/`TrimSpace` or one `:=` variable; testify `EqualError`/`ErrorContains` and their `…f` forms; `_test.go` files included | GB#error-structure, TC#test-error-semantics, GD#test-error-semantics; D153, D162, D184; Phase 5 design §6.4; D187; Phase 5a.1 addendum §4.2 | tricorder `errstrcmp` | ENFORCED | P5 |
```

Replacement 2 of 2. Replace

```markdown
| UP-43 | Don't distinguish errors by their string | GB#error-structure, TC#test-error-semantics, GD#test-error-semantics | tricorder `errstrcmp` (`Error()` text in comparisons, `switch` tags and `strings` matchers; testify `EqualError`/`ErrorContains`; tests included, D162) | ENFORCED | P5 |
```

with

```markdown
| UP-43 | Don't distinguish errors by their string | GB#error-structure, TC#test-error-semantics, GD#test-error-semantics | tricorder `errstrcmp` (`Error()` text in comparisons, `switch` tags and `strings` matchers; testify `EqualError`/`ErrorContains` and their `…f` forms; tests included, D162) | ENFORCED | P5 |
```

- [ ] **Step 6: Check the e2e goldens.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1
rtk proxy task go:gcl:build
rtk proxy go test -tags e2e -count=1 ./e2e -run TestUpstreamCatalogueMatchesExpected -update
rtk proxy git diff --unified=0 e2e/testdata/upstream/expected.txt
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy go test -tags e2e -count=1 ./e2e
```

Expected: the build output with no `task: Failed to run task` line, then `ok  	github.com/jacaudi/tricorder/e2e` from the `-update` run, then no diff output, then `235 e2e/testdata/upstream/expected.txt`, then `ok  	github.com/jacaudi/tricorder/e2e`. Any new golden line is the Global Constraints' "One exception" case.

- [ ] **Step 7: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1
rtk proxy task ci
```

Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1
rtk proxy mkdir -p /tmp/go-tricorder-phase5a1
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5a1/lint-cache.XXXXXX) bin/custom-gcl run'
```

Expected: `0 issues.`

- [ ] **Step 8: Measure churn.** Write the churn script (Global Constraints), then:

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1
rtk proxy bash /tmp/go-tricorder-phase5a1/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1 /tmp/go-tricorder-phase5a1/churn-out errstrcmp
```

Expected: `stormglass … errstrcmp=22`, `fleet-cli … errstrcmp=64`, `diyddns … errstrcmp=27`. Unchanged from slice 5a (tests included): no corpus uses these shapes (addendum §4.2).

- [ ] **Step 9: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1
rtk proxy git add RULES.md analyzers/errstrcmp/doc.go analyzers/errstrcmp/errstrcmp.go analyzers/errstrcmp/testdata internal/testident/testdata
rtk proxy git commit -m "feat(errstrcmp): check both arguments of EqualFold and Compare, and testify's f assertions" -m "Slice 5a.1 addendum §4.2, D187: strings.EqualFold and strings.Compare are symmetric, so either argument holding an error's text (directly, through ToLower/ToUpper/TrimSpace, or through one := local) is reported; Contains, ContainsAny, HasPrefix, HasSuffix and Index stay first-argument-only, because the error text as their second argument is searched for, not compared. testify EqualErrorf and ErrorContainsf (functions and *Assertions methods) are matched like EqualError and ErrorContains; the shared testify stub gains them." -m "RULES.md: TR-errstrcmp and UP-43 name the wider coverage and cite D187. Upstream golden 235 lines and current/ unchanged. Churn unchanged: stormglass 22, fleet-cli 64, diyddns 27." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```

Expected: the subject line `feat(errstrcmp): check both arguments of EqualFold and Compare, and testify's f assertions`, then nothing from `git status --porcelain`, then `1` (or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a signing error, follow the Commits rule).

---

### Task 3: Docs: Phase 5 design amendment notes, roadmap and RULES.md header (addendum D188, §4.3, §5)

**Files:**
- Modify: `RULES.md`, `docs/designs/2026-10-16-go-tricorder-phase5-design.md`, `docs/roadmap.md`

**Interfaces:**
- Consumes: nothing; documentation only.
- Produces: the Phase 5 design text slice 5b's plan is written against.

Test note: documentation only, no behaviour. The proof is Step 2's checks and `task ci` (its docs
snippet tests and `TestUpstreamStatusMatchesEvidence` still pass).

- [ ] **Step 1: Write the text.**

In `RULES.md`, make this replacement. The "Replace" text appears exactly once in the file.

Replace

```markdown
`docs/designs/2026-10-14-go-tricorder-phase4-design.md` (D131–D151) and
`docs/designs/2026-10-16-go-tricorder-phase5-design.md` (D152–D185).
```

with

```markdown
`docs/designs/2026-10-14-go-tricorder-phase4-design.md` (D131–D151),
`docs/designs/2026-10-16-go-tricorder-phase5-design.md` and its addendum
`docs/designs/2026-10-16-go-tricorder-phase5a1-addendum.md` (D152–D189).
```

In `docs/designs/2026-10-16-go-tricorder-phase5-design.md`, make these 8 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 8. Replace

```markdown
**Status:** Draft, revised after design gate 1 (2 blocking, 11 significant findings, all addressed in place). Decisions D152–D185 were made with jacaudi in the brainstorming
```

with

```markdown
**Status:** Approved 2026-10-16 together with its run contract; amended after slice 5a by the notes
below and by [`docs/designs/2026-10-16-go-tricorder-phase5a1-addendum.md`](2026-10-16-go-tricorder-phase5a1-addendum.md)
(D186–D189). Decisions D152–D185 were made with jacaudi in the brainstorming
```

Replacement 2 of 8. Replace

```markdown
  `up038/up038.go:17`; incidental `up089/up089.go:12` (§10.2).

### 6.2 `logandreturn` (UP-44, SR-15)
```

with

```markdown
  `up038/up038.go:17`; incidental `up089/up089.go:12` (§10.2).

**Amended after slice 5a:** an unexported package-level variable of the package counts as
provably non-nil when every assignment to it in `pass.Files` is one of the non-nil forms and its
address is never taken (exported variables stay unproven), so diyddns's sentinels in
`internal/server/feed/hub.go:54-58` are not reported (slice 5a plan ruling 3). A declaration-clause
last result whose type is not `Nillable` gets the message without the nil clause:
`<F> returns the concrete error type <T>; return error (Google style: returning errors)` (ruling 12;
both in `d4ac3d7`).

### 6.2 `logandreturn` (UP-44, SR-15)
```

Replacement 3 of 8. Replace

```markdown
  three error types with error fields all have `Unwrap`.

### 6.4 `errstrcmp` (UP-43)
```

with

```markdown
  three error types with error fields all have `Unwrap`.

**Amended after slice 5a:** a method `Is(error) bool` or `As(any) bool` on `T` or `*T`, declared or
promoted, counts as reaching the cause like `Unwrap`, because `errors.Is` and `errors.As` call
them (slice 5a final review, `40815a9`).

### 6.4 `errstrcmp` (UP-43)
```

Replacement 4 of 8. Replace

```markdown
  (D184); upstream `up043/up043.go:8`, `:13`.
```

with

```markdown
  (D184); upstream `up043/up043.go:8`, `:13`.

**Amended after slice 5a:** the slice 5a.1 addendum §4.2 (D187) replaces Reports clause 3 and the
testify clause: either argument of `EqualFold` and `Compare` is checked, and testify's
`EqualErrorf` and `ErrorContainsf` are matched like `EqualError` and `ErrorContains`.
```

Replacement 5 of 8. Replace

```markdown
  input). Upstream `up019/up019.go:25` (runtime input: `MustParse(s)`).

### 6.6 `mainexit` (UP-49, SR-6; D159)
```

with

```markdown
  input). Upstream `up019/up019.go:25` (runtime input: `MustParse(s)`).

**Amended after slice 5a:** the slice 5a.1 addendum §4.1 (D186) replaces the fixed-input message
with three, picked in order: a file read (a `ParseFiles` or `ParseGlob` in the chain), a compiled-in
template (a `text/template` or `html/template` `Must`), and any other `Must*`. The regexp and
runtime-input messages are unchanged. The Evidence's diyddns `webui.go:158, 162` are runtime input
(slice 5a plan ruling 31), not fixed input.

### 6.6 `mainexit` (UP-49, SR-6; D159)
```

Replacement 6 of 8. Replace

```markdown
  upstream `up049/cmd/up049/main.go:14`.

### 6.7 `libloglevel` (GS-27; D179)
```

with

```markdown
  upstream `up049/cmd/up049/main.go:14`.

**Amended after slice 5a:** decode-once checks condition 1's `Execute` across the whole decoder
set, not only in `main` or the exiting function (slice 5a plan ruling 33, `7067cf4`). For an
`os.Exit` in `main` the unit is `main` plus every same-package function `main` calls directly, so
the canonical `main` that calls `run()`, which calls `Execute`, and then `os.Exit(1)` is reported;
an `os.Exit` in a callee keeps the unit `main` plus that callee (slice 5a final review, `05af689`).

### 6.7 `libloglevel` (GS-27; D179)
```

Replacement 7 of 8. Replace

```markdown
  `internal/server/server.go:188`). Accepted churn: these are §7 violations.
```

with

```markdown
  `internal/server/server.go:188`). Accepted churn: these are §7 violations.

**Amended after slice 5a:** the `cmd` boundary is the package's import path below its module path
(`pass.Pkg.Path()` without `pass.Module.Path` and its `/`; the whole import path when
`pass.Module` is nil), not the absolute file path, which silenced every package of a checkout under
any directory named `cmd`. forbidigo applies `(^|/)cmd/` to paths relative to `go.mod`, so the
boundary is the same (slice 5a plan ruling 37, `42f78d3`).
```

Replacement 8 of 8. Replace

```markdown
No RULES.md row changes.

## 10. RULES.md
```

with

```markdown
No RULES.md row changes.

**Amended after slice 5a:** the cache path is a task var, `GCL_CACHE: '{{.ROOT_DIR}}/bin/gcl-cache'`,
prefixed on each `bin/custom-gcl` command (`GOLANGCI_LINT_CACHE='{{.GCL_CACHE}}' bin/custom-gcl run`),
not a top-level `env:`, because a task's `env:` loses to a `GOLANGCI_LINT_CACHE` already exported
in the shell; `gcl:build` clears `{{.GCL_CACHE}}`, and `go:test` and `e2e` no longer see the
variable (slice 5a final review, `5a0e4da`).

## 10. RULES.md
```

In `docs/roadmap.md`, make these 3 replacements, in this order. Each "Replace" text appears exactly once in the file at the time it is made.

Replacement 1 of 3. Replace

```markdown
**Status:** designed in `docs/designs/2026-10-16-go-tricorder-phase5-design.md` (D152–D185) and
run as seven slices, 5a–5g, each with its own plan and local merge; 5c–5g each start from a design
addendum (D152).
```

with

```markdown
**Status:** designed in `docs/designs/2026-10-16-go-tricorder-phase5-design.md` and its addendum
`docs/designs/2026-10-16-go-tricorder-phase5a1-addendum.md` (D152–D189), and run as seven slices,
5a–5g, each with its own plan and local merge; 5c–5g each start from a design addendum (D152).
```

Replacement 2 of 3. Replace

```markdown
  §4.5 and §6.3 to match; UP-11 and UP-91 declined (D160, D163).
```

with

```markdown
  §4.5 and §6.3 to match; UP-11 and UP-91 declined (D160, D163).
- **Slice 5a.1 done** (`docs/plans/2026-10-16-go-tricorder-phase5a1-implementation.md`), from the
  addendum `docs/designs/2026-10-16-go-tricorder-phase5a1-addendum.md`: `mustcall`'s file-read,
  compiled-in-template and other-`Must*` messages (D186); `errstrcmp` on either argument of
  `EqualFold`/`Compare` and testify's `EqualErrorf`/`ErrorContainsf` (D187); the Phase 5 design's
  Status and "Amended after slice 5a" notes (D188).
```

Replacement 3 of 3. Replace

```markdown
- The golangci-lint cache-salt defect (`golangci-lint custom`'s version hash ignores
  subdirectories, `pkg/commands/internal/dirhash.go:62`): jacaudi decides whether to report it
  upstream (D171).
```

with

```markdown
- `mustcall`: report a package-level `template.Must(template.ParseFiles(…))` in library code (the
  hoisted file read).
- The golangci-lint cache-salt defect (`golangci-lint custom`'s version hash ignores
  subdirectories, `pkg/commands/internal/dirhash.go:62`; D171): noted, not reported upstream
  (jacaudi, 2026-10-16).
```

- [ ] **Step 2: Check the text.**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1
rtk proxy sh -c "grep -c '^\*\*Amended after slice 5a:\*\*' docs/designs/2026-10-16-go-tricorder-phase5-design.md"
rtk proxy sh -c "grep -c 'D152–D189' RULES.md docs/roadmap.md"
rtk proxy sh -c "grep -c 'noted, not reported upstream' docs/roadmap.md"
```
Expected: `7`, then `RULES.md:1` and `docs/roadmap.md:1`, then `1`.

- [ ] **Step 3: Run the gate**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1
rtk proxy task ci
```
Expected: `task ci` exits 0, and its output contains no `task: Failed to run task` line.

Then run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1
rtk proxy mkdir -p /tmp/go-tricorder-phase5a1
rtk proxy sh -c 'GOLANGCI_LINT_CACHE=$(mktemp -d /tmp/go-tricorder-phase5a1/lint-cache.XXXXXX) bin/custom-gcl run'
```
Expected: `0 issues.`

- [ ] **Step 4: Commit**

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1
rtk proxy git add RULES.md docs/designs/2026-10-16-go-tricorder-phase5-design.md docs/roadmap.md
rtk proxy git commit -m "docs: close slice 5a.1: Phase 5 design amendment notes, roadmap and RULES.md header" -m "Slice 5a.1 addendum D188, §4.3: the Phase 5 design's Status records jacaudi's approval and the addendum, and §6.1, §6.3–§6.7 and §9 each gain an Amended after slice 5a note naming the behaviour slice 5a shipped. Roadmap: the Phase 5 Status names D152–D189 and the addendum, a Slice 5a.1 done bullet, an unscheduled follow-up to report a package-level template.Must(template.ParseFiles(…)) in library code, and the golangci-lint cache-salt defect noted, not reported upstream (jacaudi, 2026-10-16). RULES.md: the header sentence names the addendum and D152–D189." -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
rtk proxy git log -1 --format=%s
rtk proxy git status --porcelain
rtk proxy sh -c "git cat-file -p HEAD | grep -c '^gpgsig '"
```
Expected: the subject line `docs: close slice 5a.1: Phase 5 design amendment notes, roadmap and RULES.md header`, then nothing from `git status --porcelain`, then `1`
(or `0` after the Commits rule's unsigned fallback, which your report names).
If the subject is a different commit's, the commit failed: read the `git commit` output (for a
signing error, follow the Commits rule).

---

## Slice done criteria

The controller runs these itself after Task 3's review is clean, from `$WT`, showing each output.

Run:
```bash
# raw output
cd ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1
rtk proxy task ci
rtk proxy go test -count=1 ./analyzers/... ./internal/...
rtk proxy go test -tags e2e -count=1 ./e2e
rtk proxy go test -tags e2e -count=1 ./e2e
rtk proxy go test -tags e2e -count=1 ./e2e
rtk proxy wc -l e2e/testdata/upstream/expected.txt
rtk proxy bin/custom-gcl config verify -c config/golangci.yml
rtk proxy task floor:check
rtk proxy bash /tmp/go-tricorder-phase5a1/churn.sh ~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase5a1 /tmp/go-tricorder-phase5a1/churn-slice mustcall errstrcmp
```
Expected: `task ci` passes; every `go test` line is `ok` (three e2e runs in a row);
`235 e2e/testdata/upstream/expected.txt`; `config verify` prints nothing and exits 0; `floor:check`
passes; churn `stormglass … mustcall=39 errstrcmp=22`, `fleet-cli … mustcall=3 errstrcmp=64`,
`diyddns … mustcall=3 errstrcmp=27`.

## Parked gate findings

From plan gate 1 (2026-10-16). B1 (an `EqualFold(pair())` spread call indexed `Args[1]` and
panicked) is fixed in Task 2's code and pinned by the `spread` fixture; minors 1–5 are folded into
the rulings and steps above.

1. **Minor, wording (pass 2).** The TR-mustcall row says "four messages" next to the regexp
   compile, which has a fifth; "four `Must*`-call messages" would be exact. The text follows the
   addendum; kept.
2. **For jacaudi (addendum scope, pass 2).** After Task 3 the Phase 5 design's Status says Approved,
   but §15 still opens "To be agreed with jacaudi … Proposed", and §10.3's UP-43 cell lacks the `…f`
   assertions. Both are outside addendum §4.3's source map; a one-line note each in a later docs
   change.
(Pass 1's style note on `readsFiles` was withdrawn in pass 2: its `found` flag with `ast.Inspect`
is the tree's own convention.)
