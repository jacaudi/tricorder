# go-tricorder: speed and over-engineering review (2026-11-05)

Reviewer: Fable 5.1, senior-reviewer brief from jacaudi. Read-only on `main` at `add7c9e` and the
5c worktree at `7c33780`. Skills applied: `sr-eng-core`, `ponytail:ponytail-audit`,
`ponytail:ponytail`, `modern-go-guidelines:use-modern-go`, `feature-workflow` (read to cost the
process), `~/.claude/rules/engineering-principles.md`. The critical-thinking tool was available and
ran once (4 thoughts) on the top conclusions before this was written; its counter-arguments are
folded into §3 and §6.

Every figure below comes from a command run in this session (shown in §2) or a `file:line`. Items
no command could settle are in §6 and are marked **unverified** where they appear.

---

## 1. Verdict

**(a) Speed.** Execution is already fast and is not the bottleneck: the last two slices landed 9
analyzers each in 93 and 95 minutes of unattended run (about 10 min per analyzer). Calendar time
goes to (1) idle gaps (a 10.3-day gap between phases 3 and 4; the 5c plan has sat unexecuted for
17 days) and (2) per-slice ceremony: a design addendum with 2+ adversarial gates, a 400 KB plan
that is a verbatim serialization of a reference implementation already written in scratch, 2 plan
gates, a replay, then builders re-typing the same code. The fastest path to the stated goal (a lint
gate the fleet uses: roadmap `docs/roadmap.md:178-207`) is to tag `v0.1.0` and wire the fleet now
with the 57 shipped rules, then treat 5c–5g as small incremental releases built without the plan
layer. Estimated saving: 40–60% of session time per slice, and the goal arrives weeks earlier.

**(b) Over-engineering.** Split verdict. The Go is lean and should be kept as is: 57 analyzers,
9,000 production LOC, median 139 LOC per rule, a uniform 14-line test harness, no speculative
interfaces, no reinvented x/tools. The paper and process are heavy: 2.69 MB of implementation
plans for 359 KB of production Go (7.5:1), 202 numbered decisions for 57 rules, each rule's
one-line description kept by hand in five places, and a 5c plan whose ten analyzers include seven
that fire zero times on every corpus measured (the addendum says so itself, §10). The 80/20 cut
for 5c is two analyzers plus one revive rule enabled in `config/golangci.yml`.

---

## 2. Measurements

All paths relative to `~/src/github/go-tricorder` unless stated.

### 2.1 Bytes: documentation versus code

| Artifact | Bytes | LOC / files | Command |
|---|---|---|---|
| Production Go (non-test, non-testdata) | 359,136 | 11,079 LOC | `find . -name '*.go' ! -name '*_test.go' -not -path '*/testdata/*' -not -path './.worktrees/*' \| xargs wc -c` |
| `_test.go` | 93,180 | 3,191 LOC | same with `-name '*_test.go'` |
| Test fixtures (`testdata/`) | 552,498 | 686 files | `find . -path '*/testdata/*' -type f -not -path './.worktrees/*' \| xargs wc -c` |
| `docs/plans/` (main, 11 plans) | 2,287,219 | — | `wc -c docs/plans/*.md` |
| 5c plan (worktree) | 398,725 | 10,731 lines | `wc -c .worktrees/feat/go-tricorder-phase5c/docs/plans/2026-10-18-*.md` |
| `docs/designs/` (7 docs) | 450,459 | — | `wc -c docs/designs/*.md` |
| `docs/research/` | 823,982 | of which `sources/` 574,992 in 9 files | `find docs/research -type f \| xargs wc -c`; `git ls-files docs/research/sources \| xargs wc -c` |
| `docs/proposed/` | 103,631 | `go-standards.md` 74,483 | `find docs/proposed -type f \| xargs wc -c` |
| `RULES.md` + `README.md` + `docs/roadmap.md` | 116,652 | RULES.md 440 table rows | `wc -c RULES.md README.md docs/roadmap.md`; `grep -cE '^\| ' RULES.md` |
| **All `docs/` on main** | **3,804,398** | | `find docs -type f \| xargs wc -c` |

Ratios: plans (incl. 5c) : production Go = 2,685,944 : 359,136 = **7.5 : 1**. Plans + designs :
production Go = **8.7 : 1**. All docs (main + 5c plan) : all Go source (prod + test) = 4,203,123 :
452,316 = **9.3 : 1**. Fixtures alone outweigh production code 1.5 : 1, which is normal for
go/analysis rules (the fixture is the spec).

### 2.2 Per slice: rules, plan size, gates, wall clock

Source: `git log --format='%ad %h %s' --date=format:'%m-%d %H:%M' --reverse`, plus
`wc -c docs/plans/*.md` and `grep -cE '^#{2,3} +Task [0-9]+'`. "Gates→exec" is the gap from the
`plan:` commit to the first `feat`/`build` commit; "Exec" is first to last task commit; both are
commit-timestamp spans, so they include any pause inside them.

| Slice | Analyzers shipped | Plan KB | Tasks | Gate rounds (design / plan) | Gates→exec | Exec span | Post-run fixes |
|---|---|---|---|---|---|---|---|
| P1 | 10 + skeleton | 322 | 17 | 3 / 2 | 1 h 44 | 00:53–09:45 incl. a 6 h gap (~2 h 50 active) | 1 commit |
| P2 | 0 (config + 124 fixtures) | 78 | 5 | 1 / 2 | 52 m | 33 m | 1 |
| 3a | 6 | 142 | 10 | — / 2 | 31 h (spans a day off) | 67 m | 0 |
| 3b | 5 | 156 | 7 | — / 3 | 2 h 36 | 39 m | 1 (`481c056`) |
| 3c | 6 | 272 | 9 | — / 2 | 6 h 47 (overnight) | ~52 m in two sittings | 1 |
| 3d | 3 | 135 | 6 | — / 1 | 53 m | 27 m | 0 |
| 4a | 6 | 257 | 8 | 1 doc / 2 | 3 h 48 | 59 m | 1 |
| 4b | 3 + 3 extensions | 252 | 7 | — / 2 | 8 h 20 (overnight) | 81 m | 9 commits, 78 m |
| 5a | 9 | 321 | 11 | design / 2 | 55 m | 93 m | 3 |
| 5a.1 | 2 extensions | 86 | 3 | addendum / 2 | 37 m | 9 m | 3 |
| 5b | 9 | 265 | 10 | — / 2 | 52 m | 95 m | 15 commits in 19 m (`d541db4`..`db513e7`) |
| 5c | 10 planned | 399 | 11 | addendum ≥2 (cites "gate B1…B6", "gate 2 S-2…S-7") / none yet | plan committed 10-18 21:42; **not executed, 17 days** | — | — |

Throughput: 57 rules over **12 active commit days** (`git log --format=%ad --date=short | sort -u | wc -l`)
in a 22-day span (2026-09-27 → 2026-10-18), ≈ 4.75 rules per active day. Idle: **10.3 days**
before 2026-10-14 and **17 days** since the last `main` commit (`git log --format='%at'` diff).
Commit mix (`git log --format='%s' | sed … | sort | uniq -c`): 65 feat, 59 docs, 43 plan, 41 fix,
10 refactor, 7 test. Gate-related commits: 32 of 237 (`git log --format='%s' | grep -ciE gate`).
Decision log: D1–D202 (`grep -ohE '\bD[0-9]{1,3}\b' docs/designs/*.md | sort -u`).

Unattended cost per analyzer, measured: **≈ 10 min** (5a 93 m / 9; 5b 95 m / 9). The remaining
~35 analyzers in 5c–5g are therefore ≈ 6 h of execution. Everything else in the calendar is
ceremony or idle.

### 2.3 Per-analyzer size (production LOC; test LOC; fixture LOC)

```
for d in analyzers/*/; do pp=$(find $d -maxdepth 1 -name '*.go' ! -name '*_test.go' | xargs cat | wc -l); ...
```

n = 57, **sum 9,000, mean 157, median 139, min 35 (`testpanic`), max 500 (`typednilerr`)**.
Fixtures: mean 286 LOC, median 203, max 1,319 (`sliceindex`). Test files: 13–27 lines for 55 of 57
(one `analysistest.Run` call), outliers `errstring` 60 (24-case scanner table) and `integtag` 108.

Outliers worth a glance, none of them wrong:
- `typednilerr` 494 LOC (`analyzers/typednilerr/typednilerr.go`): the one analyzer with
  `FactTypes` (`grep -l FactTypes analyzers/*/*.go`) and a fixed-point solve (`:62-80`). Justified
  by cross-package nil provenance.
- `newval` 475, `cobraout` 343, `cmpor` 313, `lockdefer` 298, `secretfield` 297, `sigchan` 294.
- Zero analyzers use `inspect.Analyzer` or `Requires:`; all 43 that walk the AST use `ast.Inspect`
  over `scope.Files` (`grep -rl 'inspect.Analyzer' analyzers` = 0; `grep -rl ast.Inspect` = 43).
  Simplest working form; CI time says it costs nothing.

### 2.4 `internal/*ident` helpers: size and callers

Package-qualified grep, excluding `_test.go` and the helper's own package
(`grep -rhoE "\b$pkg\.$f\b" --include='*.go' --exclude='*_test.go' analyzers tricorder.go e2e plugin internal`):

| Helper | Prod LOC | Callers (files) | Note |
|---|---|---|---|
| `scope.Files` / `TestFiles` | 39 | 50 / 7 | the `tests bool` flag is the one flag-for-callers; two values, 51 call sites, fine |
| `objident.Builtin` / `PkgFunc` / `Predeclared` / `PackageAt` / `PredeclaredAt` | 75 | 17 / 14 / 5 / 3 / 2 | wraps `typeutil.Callee`; not a reinvention |
| `exprident.*` (12 funcs) | 342 | `Same` 9, `Print` 9, `IsInt` 6, `AddressOf` 4, `PartOf` 3, `OwnType` 2, `CallFree` 2, `Direct` 2, `Pure` 2, `Indexable` 2, **`Instance` 1, `IsRef` 1** | `Print` is a 6-line cap over `types.ExprString` (`exprident.go:19-25`) |
| `stmtident.*` (6 funcs) | 159 | `IsVar` 9, `Lists` 6, `Mentions` 3, `VisitIndexLoop` 2, `HasGoto` 2, **`Body` 1** | `Body` exported in the 5b fix wave (`d541db4`) for one caller |
| `typeident.*` (6 funcs) | 66 | `IsError` 8, `IsOrPtr` 8, `ImplementsError` 6, `Is` 5, `IsContext` 3, **`Nillable` 1 file** | |
| `testident.*` (5 funcs) | 175 | `Method` 4, `CanStop` 2, `IsPtr` 2, **`Stops` 1, `StopsVia` 1** | three stop-variants for three callers (`gofatal`, `oncefunc`, `ctxerr`) |
| `cobraident.*` | 155 | `IsCommand` 6, `FuncDecls` 3 (`cobraout`, `golife`, `mainexit`), `Handlers` 2 | `FuncDecls` is a generic decl index living in a cobra-named package (roadmap `:255-256` already lists it) |
| `varident.SoleValue` | 99 | 4 | |
| `panicident.IsMust` / `Recovered` | 61 | 2 / 2 | |
| `gover.FileAtLeast` | 36 | 12 | |
| `constident.String` / `IsTrue` | 26 | 6 / 2 | |
| `enumident.EnumType` | 80 | 2 | |
| `flagident.Definer` | 51 | 2 | |
| `ctorident.Library` | 28 | 2 | |
| **`ifaceident.Foreign`** | 41 | **1** (`ctxerr`) | built in 5b; 5c `ptrparam` and 5e `canonmethod`/`getter` are the planned 2nd–4th callers |

Verdict: six exported single-caller functions, all under 40 lines, and one helper (`testident`)
that grew three variants for three callers. No helper has accumulated conditionals for diverging
callers. This is below the threshold where extraction costs anything.

### 2.5 CI wall time (5c worktree, host toolchain)

```
cd .worktrees/feat/go-tricorder-phase5c && time task ci
...
task: [e2e] go test -tags e2e -count=1 ./e2e/...
ok  	github.com/jacaudi/tricorder/e2e	12.834s
task ci  363.07s user 175.97s system 657% cpu 1:21.94 total
exit=0
```

**82 s wall**, green (`/tmp/tricorder-ci.log`). Not slow. The e2e suite through the custom binary is
13 s of that. `bin/custom-gcl` was already built (`task: Task "go:gcl:build" is up to date`); a cold
build adds ~13 s per the README.

### 2.6 What the 5c plan is made of

`.worktrees/feat/go-tricorder-phase5c/docs/plans/2026-10-18-go-tricorder-phase5c-implementation.md`:
10,731 lines; **7,465 inside code fences (70%)**; 201 ```` ```go ```` blocks; 78 `# raw output`
blocks; 94 steps in a fixed 9-step cycle per task (write failing tests · run fail · implement ·
run pass · churn · e2e goldens · RULES row · gate · commit); 750 lines of preamble before Task 1
including a 106-item "Plan-level rulings" list and an embedded `churn.sh`. The analyzer sources
are transcribed in full: `printfstyle.go` 342 lines, `timeunit.go` 362, `initstyle.go` 249,
`ptrparam.go` 224, `boundarycopy.go` 220, `constbytes.go` 166, `blankvar.go` 147, `ptrstringer.go`
142, `typealias.go` 133, `testdouble.go` 73, plus `printident` 208 and `optionident` 44 (awk over
"Create `analyzers/…/….go`" fences). Plan lines per task: 1,547 / 790 / 765 / 719 / 1,015 / 919 /
1,174 / 577 / 698 / 1,411 / 365, i.e. **4–5 plan lines per line of analyzer code**.

A memini record from 2026-10-17 (`394f10d3`, "How go-tricorder full-code plans get written, worked
for slice 5a") describes the method: build a reference implementation in scratch clones with
parallel `sr-go-engineer` agents, integrate task by task, "generate plan steps from each task
commit (full content for new files …), capture real fail/pass go test output", then "replay the
plan's blocks mechanically onto main to prove it reproduces each task's tree". The 5c plan's
shape matches this exactly. **Unverified:** that 5c was produced the same way (the memory names
5a; the plan's 78 captured raw-output blocks make it very likely).

---

## 3. Speed-up recommendations, ranked by time saved

### S1. Tag `v0.1.0` and do fleet integration now, with the 57 shipped rules

- **Evidence.** `git tag | wc -l` = 0; `git remote -v` shows `git@github.com:jacaudi/tricorder.git`;
  roadmap `docs/roadmap.md:184-187`: "First, release go-tricorder … no tag, so `config/custom-gcl.yml`'s
  `version: v0.1.0` does not resolve." Fleet integration is listed after 5c–5g and Phase 6
  (`:119-207`) and "not started" (`:11-12`). CI is green in 82 s (§2.5). 57 rules, zero consumers.
- **Change.** Reorder: release → fleet templates (`roadmap.md:191-207`, five concrete edits) →
  5c–5g as incremental tagged releases. Nothing in 5c–5g is a prerequisite for a consumer to run
  the plugin.
- **Saving.** The goal artifact exists the day this is done instead of after five more slices.
  At the measured cadence (one slice ≈ 1–2 attended sessions plus idle gaps of 10–17 days), that is
  on the order of **4–8 calendar weeks** pulled forward. Fleet feedback also replaces the three
  churn corpora as the evidence source for every later rule.
- **Risk.** Consumer churn on each later release (D171 says the lint cache must be cleared on every
  tricorder upgrade; new rules add `//nolint:tricorder` lines). Mitigated by §2.6/§4 F1: seven of
  the ten 5c analyzers fire zero times on the corpora, so later slices add almost no consumer
  findings. The critical-thinking pass raised this counter-argument and it does not survive the
  hit counts.

### S2. Drop the transcribed plan, the plan gates and the replay; commit the reference implementation directly

- **Evidence.** §2.6: the plan is a lossless serialization of code that already exists in
  scratch; builders re-type it; a replay proves the plan reproduces the tree the plan was generated
  from. Gates→exec gaps when the session was continuous: 52 m (5b), 55 m (5a), 2 h 36 (3b, three
  gate rounds), 3 h 48 (4a). The plan-generation and reference-implementation time is **not in
  git and unverified**; the 5c addendum→plan commit gap is 77 min (20:25 → 21:42) but the reference
  implementation preceded it by an unknown amount.
- **Change.** Dispatch `sr-go-engineer` per analyzer straight from the addendum's §5 spec (which
  already carries Reports / Ignores / Files / Message / Interplay / Evidence per rule) onto the
  feature branch, TDD, `task ci` per commit. Keep a fresh critic per commit for analyzers with facts
  or cross-package behaviour; keep the Fable whole-branch review and one fix wave (it is where the
  catches come from: 5b's run passed every per-task critic, then the final review produced 15 fix
  commits in 19 minutes). The addendum becomes the only spec; `feature-workflow`'s "decisions, not
  code" ruling (dated 2026-10-29, so after this plan was written: not a violation then) points the
  same way.
- **Saving.** Per slice: plan generation + 2 plan gates + replay + builder re-typing. Measured
  parts: 1–4 h of gate wait per slice; unmeasured parts: reference-implementation-to-plan
  serialization and replay. Estimate **2–5 h of session time per slice**, and no 400 KB artifact to
  maintain. Over 5d–5g (and a reduced 5c): roughly 10–20 h.
- **Risk.** The plan gate has caught real things: 3b needed three rounds and produced D96–D102;
  5a and 5b each needed a "pass 2". Those were design decisions surfacing late, which the per-rule
  addendum spec (new since 5a.1) now absorbs. The other loss is the replayable audit trail of how
  each file came to be; `git log` on the branch is that trail.

### S3. Cut 5c to its 80/20 and run it this week

- **Evidence.** Addendum §10 (`docs/designs/2026-10-18-go-tricorder-phase5c-addendum.md:638-650`):
  "`ptrstringer`, `ptrparam`, `testdouble` and the EG-D3/EG-D8 clauses found 0 corpus hits; their
  value is preventive." §5 per-rule Evidence lines: UP-106 0/0/0, UP-107 0/0/0 (§5.1), `ptrstringer`
  0/0/0 (§5.2), `constbytes` 0/0/1 in a test (§5.3), `blankvar` 0/0/0 (§5.4), `initstyle` EG-D8 0,
  EG-D3 0, UP-85 0, UP-86 2/0/5 (§5.5), `boundarycopy` 2/0/0 both test helpers (§5.6), `timeunit`
  instant 13/0/7 (§5.7), `testdouble` 0/0/0 (§5.8), `typealias` 0/0/1 "that known false positive"
  (§5.9), `ptrparam` 0/0/0 (§5.10). `printfstyle` 15/7/6, all clause 3a (§5.1), and §5.1 Interplay:
  "revive `unnecessary-format` (v1.17.0) would cover 3a for fmt, log and testing but is not
  enabled." The bundled revive is v1.17.0 (`go version -m bin/custom-gcl | grep revive`).
- **Change.** Ship `timeunit` and `initstyle` (UP-86 clause only); add `unnecessary-format` to
  the revive list in `config/golangci.yml` (the 5c `up108` fixture then pins it); mark the other
  11 rows `GAP` / `unscheduled (preventive; 0 corpus hits)`, which the roadmap's exit rule allows
  (`roadmap.md:129-131`: rows may end "declined or deferred"). Sized by the measured rate this is
  ≈ 25 min of execution instead of ≈ 100.
- **Saving.** Small on 5c itself because the plan exists (≈ 1 h of run time); large downstream:
  ~1,650 fewer production LOC plus fixtures to carry, seven fewer false-positive surfaces
  (`typealias`'s only corpus hit is a documented false positive), and the precedent for 5d–5g
  (S4). Maintenance is the real cost of a rule nobody's code triggers.
- **Risk.** Reopens D191, D194–D196, D199–D200, which the owner approved on 2026-10-18 with
  research. The owner's call; the data to make it is in the addendum they approved. If the owner
  wants the preventive rules anyway, run the existing plan as-is (S6) and skip this item.

### S4. Merge 5d–5g into one or two evidence-triaged slices; let existing linters close the PARTIAL rows

- **Evidence.** Phase 5 design §8.2–8.5 (`docs/designs/2026-10-16-go-tricorder-phase5-design.md`):
  5d `gotwant` 104/34/129, `subtestname` spaces 46/116/191 (real, high churn), `fatalloop`
  extension 0/0/1, `fieldcompare` 0/0/7 "low priority", `tablerow` unmeasured; 5e `printfname`
  1/0/0, `ctorname` 1/1/0, the rest unmeasured; 5g `emptyslice` 0/2/6 "mostly nil-meaningful",
  owner already weighing a decline. RULES.md rows for 5e/5f/5g are mostly PARTIAL with an existing
  linter named: UP-1 (ST1006, revive `receiver-naming`), UP-4/UP-5 (`var-naming`, ST1003), UP-13
  (revive `exported`), UP-17 (`import-shadowing`, gocritic `importShadow`), UP-20
  (`goprintffuncname`), UP-21/22 (`import-alias-naming`, `redundant-import-alias`), UP-24
  (`blank-imports`), UP-28 (godoclint, `package-comments`, ST1000), UP-30 (`deprecatedComment`),
  UP-31 (gofmt), UP-87 (`enforce-slice-style`), UP-97 (`yodaStyleExpr`, ST1017), UP-100
  (`nakedret`). The "missing" clause in each is a corner case with no hit count.
- **Change.** One slice "tests + docs" (`gotwant`, `subtestname`, `tablerow`, `docphrase`,
  `pkgdocfile`, maybe `cmddoc`), then decide the remaining ~20 rows by the same rule as S3: a
  production hit count ≥ 5 on a corpus, or a canon conflict the owner wants enforced, or it closes
  as "existing linter covers the common case; residual clause declined".
- **Saving.** Three slices of ceremony (≈ 3 × 1–2 attended sessions plus their idle gaps) and
  ~25 analyzers not written. At 10 min per analyzer the execution saving is only ~4 h; the
  attended time and the maintenance are the saving.
- **Risk.** The ledger ends with more PARTIAL/DECLINED rows. If "codify my standards" means "close
  every row", this trades the goal, not just the schedule.

### S5. One gate per slice, on the addendum

- **Evidence.** 32 gate commits in 237; 3b ran three plan-gate rounds; 5a/5a.1/5b each ran a
  "pass 2". The addendum is where the decisions live (13 for 5c); the plan only serializes them.
- **Change.** One `sr-eng-review` pass on the addendum; no plan gate (no plan, per S2). Keep the
  Fable whole-branch review.
- **Saving.** 1–3 h per slice (the measured gate→exec spans).
- **Risk.** A design defect reaches code; the measured cost of fixing one after the final review
  is about one commit of ~10 minutes (5b: 15 commits in 19 min).

### S6. Stop letting plans age

- **Evidence.** 5c plan committed 2026-10-18 21:42; 17 days idle. The plan pins `go1.27.2`,
  golangci-lint v2.14.0, x/tools v0.50.0 (`plan:…:Tech Stack`); each pin ages.
- **Change.** Whichever of S3 or "run as planned" the owner picks, run it now; the run is ≈ 2 h.

### S7. Phase 6 and the repo-structure checker: defer one, shell-script the other

- **Evidence.** Roadmap `:150-158` Phase 6 is "low priority" by its own text and needs a different
  analysis mode. `:160-176` lists 12 structure checks, most of which are one-liners (`go mod tidy
  -diff`, `govulncheck`, `go list -f '{{.CgoFiles}}'`, `test ! -d vendor`, `test ! -d pkg`).
- **Change.** `native:` a 30-line `scripts/repo-check.sh` wired into `task ci`, not "a separate
  sub-project … not yet designed". Phase 6: unscheduled.
- **Saving.** One design/plan cycle avoided (≈ a session). **Risk:** none material.

### S8. Measure churn once per slice, not once per task

- **Evidence.** 5c plan: a "Measure churn" step in each of 10 tasks (`grep -n 'Measure churn'`),
  each linting three corpora. The addendum probe already measured the same numbers.
- **Saving.** ~15–30 min of run time per slice. Minor.

**Leaner slice, end to end:** brainstorm with the owner (keep: this is where "research before
asking" and the decision log happen) → addendum with per-rule spec → one adversarial gate →
implement on the branch, one analyzer per commit, TDD, `task ci` → Fable whole-branch review →
one fix wave → churn once → merge → **tag**. Estimated 40–60% of session time saved per slice;
the unattended run stays ≈ 10 min per analyzer.

---

## 4. Over-engineering findings (ponytail-audit format), ranked

One line each, then the evidence. Scope is complexity only; no correctness claims.

| # | Finding |
|---|---|
| F1 | `delete:` 7 of 10 planned 5c analyzers with zero true-positive corpus hits (`ptrstringer`, `ptrparam`, `testdouble`, `blankvar`, `constbytes`, `typealias`, `boundarycopy`). Replace with rows marked `GAP · unscheduled (preventive)`. [`docs/designs/2026-10-18-go-tricorder-phase5c-addendum.md` §5.2–5.4, §5.6, §5.8–5.10, §10] |
| F2 | `native:` `printfstyle` (342 LOC) + `internal/printident` (208 LOC) for one clause that has hits. Replace with revive `unnecessary-format` in `config/golangci.yml:199-205` (bundled revive v1.17.0). Drop UP-106/UP-107 clauses (0/0/0). [addendum §5.1 Interplay] |
| F3 | `yagni:` the implementation plan as a verbatim serialization of a reference implementation (398 KB, 70% code fences, 4–5 plan lines per code line, replayed to prove it reproduces itself). Replace with the reference implementation committed on the branch. [§2.6; memini `394f10d3`] |
| F4 | `shrink:` 2–3 design gates + 2–3 plan gates per slice (32 gate commits / 237). Replace with one gate on the addendum plus the Fable whole-branch review. [`git log`] |
| F5 | `shrink:` each analyzer's one-line description hand-synced in five places: `doc.go`, `Analyzer.Doc`, the `TR-` row, the `GS-`/`UP-`/`EG-` row(s), the README list. Replace: generate the TR table and README list from `All()` (`Analyzer.Doc` + `URL`) with an `-update` golden like `expected.txt`. [`analyzers/chandir/chandir.go:Doc`, `analyzers/chandir/doc.go:1-3`, `RULES.md:73,150`, `README.md`] |
| F6 | `yagni:` `docs/proposed/go-standards.md` is byte-identical to `~/.config/reference/go-standards.md` (`diff … \| wc -l` = 0) while D72 and addendum §2 treat them as two documents needing a permissioned copy. Replace: one home, one pointer. |
| F7 | `yagni:` 106 "Plan-level rulings" and 750 lines of preamble in the 5c plan, re-pasted verbatim into every builder, critic and re-review dispatch (`plan:…"For the controller"`). Replace: nothing; the addendum §5 spec is the brief. |
| F8 | `delete:` 575 KB of snapshotted Google/Uber/Effective Go text committed under `docs/research/sources/` (9 files, `git ls-files`). Replace with URL + commit/date pins in `upstream-rules.md`. **Caveat, see §5:** the addendum cites these by line (`uber.md:3963-3967`); if line-anchored citation matters, keep them. Low severity. |
| F9 | `yagni:` 202 numbered decisions for 57 rules, cross-referenced by number from RULES.md, roadmap, plans and code comments. Keep the log (it is the owner's "research before asking" output); stop numbering shape details the analyzer's `doc.go` and `// want` fixtures already pin. Low severity. |
| F10 | `shrink:` `gofatal.go:54-59` and `nogoinctor.go:62-65` each spell `(*sync.WaitGroup).Go` / `(*…errgroup.Group).Go`; `golife`, `mainexit`, `cobraout` take a generic decl index from a cobra-named package (`cobraident.FuncDecls`). Tier-A DRY on external contract strings; roadmap `:255-256` already lists it. ~15 lines. Low severity. |
| F11 | `yagni:` single-caller exports `ifaceident.Foreign`, `stmtident.Body`, `testident.Stops`/`StopsVia`, `exprident.Instance`/`IsRef`, `typeident.Nillable` (§2.4). All < 40 lines; `Foreign` has three planned callers. Leave; do not add more until the second caller exists. Lowest severity. |

`net:` on the Go side, **−≈1,650 planned LOC** (F1, F2) and **−≈15 existing LOC** (F10); zero
dependencies to drop (`go.mod` has two direct requires, both load-bearing: `pins_test.go:14-17`).
On the paper side: −1 plan layer (≈ 400 KB per slice), −1–2 gate rounds per slice, −575 KB of
snapshots if F8 is accepted, −1 duplicate 74 KB standards document.

### Evidence detail

**F1/F2 — rules with no hits, and a revive rule already present.** Addendum §10: "`ptrstringer`,
`ptrparam`, `testdouble` and the EG-D3/EG-D8 clauses found 0 corpus hits; their value is
preventive." §5.9: `typealias` "Evidence: 0/0/1, that known false positive". §5.6: `boundarycopy`
"2/0/0 (stormglass `cmd/stormglass/main_test.go:95`, `internal/otel/logbridge_test.go:36`)", both
tests. §5.1 Interplay: "revive `unnecessary-format` (v1.17.0) would cover 3a for fmt, log and
testing but is not enabled", and the only measured `printfstyle` hits are "15/7/6 … all clause 3a".
`go version -m bin/custom-gcl` → `dep github.com/mgechev/revive v1.17.0`. Rung 3/4 of the ponytail
ladder (already-installed dependency does it) beats rung 7 (write the analyzer). **Unverified:**
whether `unnecessary-format`'s exact scope matches clause 3a's sibling-signature gate and `\n`
rule; the addendum asserts coverage for fmt/log/testing; the `up108` fixture would settle it in one
e2e run.

**F3 — the plan is the code, twice.** §2.6 numbers. The `feature-workflow` skill's own gate text
now says "a step that transcribes a body the signature and tests already determine is
Significant" (ruling 2026-10-29). Every analyzer body in the 5c plan is such a transcription. The
builder adds no design; the critic reviews a copy; the Fable review then reviews the branch. One
engineering pass, three review passes, two serializations.

**F4 — gates.** `git log --format='%s' | grep -iE gate` → 32 commits. 3b: `33f52d2`, `d555952`,
`ad96aa7` (three plan-gate rounds). 5a: `c770536`, `9f03b8a` ("pass 2"). 5b: `6a2479d`, `b6655c4`.
P1: three design gates (`665e49d`, `f209a78`, `ddb9eff`) and two plan gates. The 5b final review
then still produced 15 fixes in 19 minutes, so the gates did not make the final review redundant;
the final review may make most of the gates redundant.

**F5 — five homes for one sentence.** `analyzers/chandir/chandir.go` `Doc: "reports a bidirectional
channel parameter used in only one direction (go-standards §13)"`; `analyzers/chandir/doc.go:1-2`
"Package chandir reports a bidirectional channel parameter that is only sent on or only received
from (go-standards §13)"; `RULES.md:73`-style `TR-chandir` row; `RULES.md` `GS-` row "Enforced by:
tricorder `chandir`"; README "Concurrency and context" bullet. `ls analyzers/*/doc.go | wc -l` = 57.
The TR table and README list are derivable from `All()`.

**F6 — duplicate standards document.** `diff ~/.config/reference/go-standards.md
docs/proposed/go-standards.md | wc -l` → 0. Roadmap `:74` and addendum §2 ("Copying
`docs/proposed/go-standards.md` to `~/.config/reference/`: it needs jacaudi's fresh yes (D72)")
describe a one-way proposed→reference flow that, by the bytes, has already happened or was
reversed. **Unverified:** which direction.

**F7 — preamble.** `sed -n '110,135p'` and `awk '/^## Plan-level rulings/…'` → 106 numbered
rulings; the "For the controller" block instructs pasting Global Constraints and Plan-level rulings
"verbatim into every builder, critic and re-review dispatch".

**F8 — snapshots.** `git ls-files docs/research/sources | xargs wc -c` → 574,992 B in 9 files
(`g_best.md` 137,785, `g_decisions.md` 123,759, `effective_go.md` 112,689, `uber.md` 87,321, …).
They are 15% of the repository's tracked bytes and are copies of documents with stable URLs.

---

## 5. Keep list: what is justified and should not be cut

- **`analyzers/` as it is.** One package per rule, one line in `All()` (`tricorder.go:61-64`
  comment states the contract), median 139 LOC, `ast.Inspect` over `scope.Files`, no `Requires`,
  no interfaces, no factories. A 14-line `analysistest.Run` per rule with the fixture as the spec
  (`analyzers/cobrarune/cobrarune_test.go`). This is the shape ponytail would produce.
- **`internal/*ident`.** Small, mostly 5–50 callers, built with their second consumer (D170 pattern,
  e.g. `ctorident` for `nogoinctor` + `golife`, `typeident` replacing "five private copies",
  roadmap `:52`). `exprident.Print` wrapping `types.ExprString` with a 40-rune cap is a legitimate
  message-length contract, not a reinvention.
- **`typednilerr`'s facts and fixed point** (`typednilerr.go:62-80`). The one complex analyzer;
  cross-package nil provenance needs it.
- **Version gating** (`gover.FileAtLeast`, 12 callers) with separate `go 1.20`/`go1.21` fixture
  modules (21 analyzers with 2–4 modules). The only way to test a gate is a second module.
- **The e2e harness and the upstream golden** (`e2e/e2e_test.go` 504 lines, 127 fixture dirs,
  `expected.txt` 244 lines, `TestUpstreamStatusMatchesEvidence`). It pins the claim "linter X
  enforces upstream rule Y" that RULES.md makes 124 times, and it catches golangci bumps. 13 s.
- **`config/golangci.yml` + `scripts/floor-check.sh` + `pins_test.go`.** Single-sourcing the fleet
  lint contract and the x/tools/golangci version pair (`pins_test.go:11-17`) is Tier-A DRY on an
  external contract.
- **Churn measurement on real corpora before shipping a rule.** It is exactly what makes F1 and S3
  decidable. Keep it; use it to decline, not just to size.
- **RULES.md as the ledger and the decision log with reasons.** The ledger is the goal artifact;
  the owner's "research before asking, cited recommendation" preference produces the D-log. Trim
  the duplication (F5, F9), not the artifacts.
- **`docs_test.go` and `snippetenums_test.go`** (3 KB + 4 KB): they prove the standards document's
  code compiles and behaves. Cheap and load-bearing for a standards repo.
- **The Fable whole-branch review and one fix wave.** Measured to find things the per-task layers
  missed (5b). If one review layer survives, this is the one.
- **Brainstorming with the owner.** Attended by design; the decisions are the product.

---

## 6. Unverified items and open questions for the owner

1. **What is "the goal"?** This review takes the roadmap's fleet-integration section as the goal
   (`roadmap.md:178-207`). If the goal is "every RULES.md row closed", S3/S4 change the goal rather
   than speed it. One sentence from you settles which recommendations apply.
2. **Attended and scratch time are not in git.** How long the brainstorm (5c: 10-17 → 10-18) and
   the scratch reference implementation take per slice is unmeasured; S2's 2–5 h estimate covers
   only the measurable gate spans plus a guess.
3. **Was the 5c plan produced by the scratch-reference method?** The memini record names 5a; the
   plan's shape (78 captured raw-output blocks, full file bodies) matches. Treated as very likely.
4. **revive `unnecessary-format` coverage** versus `printfstyle` clause 3a's sibling-signature
   gate and `\n` rule: asserted in the addendum, not run here. One e2e run on `up108` decides it.
5. **Corpus representativeness.** The three churn corpora (stormglass, fleet-cli, diyddns) stand in
   for the fleet; if the fleet differs, F1's zero-hit list could change.
6. **Direction of the `go-standards.md` sync** (F6): proposed → reference or the reverse.
7. **Design-gate count on the 5c addendum.** The text cites "gate B1…B6, S1…S12" and "gate 2
   S-2…S-7" (≥ 2 rounds), but no gate report for it is committed under `docs/research/`.
8. **Does the fleet want the "preventive" rules?** Zero hits today may be exactly why you want
   them enforced. If so, run the 5c plan as written (S6) and apply S1/S2/S4/S5 from 5d onward.

---

### Appendix: commands run (abridged, in order)

```bash
# orientation
git log --oneline | wc -l; git log -1 --format='%h %ad' --date=short; wc -c docs/roadmap.md RULES.md README.md
# bytes
find . -name '*.go' ! -name '*_test.go' -not -path '*/testdata/*' -not -path './.worktrees/*' | xargs wc -c | tail -1
find . -name '*_test.go' -not -path '*/testdata/*' -not -path './.worktrees/*' | xargs wc -c | tail -1
find . -path '*/testdata/*' -type f -not -path './.worktrees/*' | xargs wc -c | tail -1
wc -c docs/plans/*.md docs/designs/*.md; find docs/research docs/proposed docs -type f | xargs wc -c
# per analyzer / per helper
for d in analyzers/*/; do … wc -l … done | sort
for pkg in internal/*; do for f in $(grep -hoE '^func [A-Z]\w*' …); do grep -rhoE "\b$pkg\.$f\b" … ; done; done
# timeline
git log --format='%ad %h %s' --date=format:'%m-%d %H:%M' --reverse
git log --format='%at %ad' --date=short --reverse | awk '…gap>2 days…'
git log --format='%s' | sed -E 's/^([a-z]+)(\([^)]*\))?!?:.*/\1/' | sort | uniq -c | sort -rn
# plan composition (5c worktree)
wc -l plan; grep -c '^# raw output' plan; awk '/^```/{f=!f;next} f{n++} END{print n}' plan
awk '/^Create `analyzers\/[a-z]+\/[a-z]+\.go`/ … count fenced lines …' plan
# linters
go version -m bin/custom-gcl | grep -E 'revive|x/tools'; awk '/revive:/{f=1} f&&/- name:/{print $3}' config/golangci.yml
# CI
cd .worktrees/feat/go-tricorder-phase5c && time task ci     # 1:21.94 total, exit 0
# duplication
diff ~/.config/reference/go-standards.md docs/proposed/go-standards.md | wc -l   # 0
```
