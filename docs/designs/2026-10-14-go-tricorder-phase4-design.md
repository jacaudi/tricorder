# go-tricorder Phase 4: modern-idiom gaps — Design

**Date:** 2026-10-14
**Status:** Draft, revised after design gate 1 (4 blocking, 11 significant findings, all addressed in place). Decisions D131–D151 were made with jacaudi in the brainstorming
session, or are settled defaults his approval of this design settles (§3 marks which). Phase 3's
rule holds: **every call is settled here, before any plan executes.** A plan that meets a question
this design does not answer has found a design defect, not a ruling.
**Builds on:** the Phase 1 design [`2026-09-27-go-tricorder-design.md`](2026-09-27-go-tricorder-design.md)
(D1–D42), the Phase 2 design [`2026-09-28-go-tricorder-phase2-design.md`](2026-09-28-go-tricorder-phase2-design.md)
(D43–D56) and the Phase 3 design [`2026-09-28-go-tricorder-phase3-design.md`](2026-09-28-go-tricorder-phase3-design.md)
(D57–D130). Every earlier decision stands. This design amends the Phase 1 design's §6.7, §6.9 and
§6.10 (D141–D143) and D65's helper list (D136).
**Roadmap:** [`docs/roadmap.md`](../roadmap.md), Phase 4, plus the parked `gcl:build` freshness fix.
**Evidence:** four throwaway prototypes, built in the session scratchpad on 2026-10-13 and
2026-10-14 from `main` at `83dcc4a`, with TDD, `go vet` and `go test -race` green. Every churn
figure and reading below comes from running them. The prototypes are not shipped; the plans
rebuild each rule from this design.

## 1. Goal

Close the RULES.md rows the roadmap assigns to Phase 4:
- the modern-idiom GAP rows GS-65, GS-68, GS-70, GS-72, GS-74, GS-77 and GS-79;
- the missing clauses of the Phase 1 idiom rules: GS-63 (`sprintfbytes`), GS-83 (`benchloop`),
  and GS-86 and EG-D2 (`newval`).

It also makes `task go:gcl:build` rebuild `bin/custom-gcl` when the Go toolchain changes.

The work is nine new tricorder analyzers, two new internal helpers, three Phase 1 analyzer
extensions, one Taskfile fix, and the `modern-go-guidelines` local-delta text those rules need.
Every rule's final status is proven the way Phases 2 and 3 proved them: analysistest cases, the
`current/` e2e golden, the upstream golden and `TestUpstreamStatusMatchesEvidence`.

**Exit:** no RULES.md row is left with Phase `P4` or `P4 (candidate)` and status GAP. Each P4 row
becomes ENFORCED, or PARTIAL with its missing clause named and its Phase set to `unscheduled` or
`—`, as §9 lists.

## 2. Non-goals

- **Auto-fixes.** No Phase 4 rule offers a `SuggestedFix` (D132). `newval`'s existing
  literal-only fix is unchanged.
- **Shapes that change meaning when rewritten:**
  - `append([]T{}, s...)` and `append(make([]T, 0, len(s)), s...)` (D137);
  - `[]K{}` map-key seeds (D140);
  - float Max/Min loops and NaN-capable map keys (D144, D145);
  - benchmarks with a `b.N` before the loop (D142);
  - `cmp.Or` on shared variables (D138);
  - `sync.Once` struct fields (D139).
- **Non-canonical loop spellings.** Each loop rule matches the shapes its section lists and
  nothing else (D133).
- **`newval`'s other `&tmp` forms.** A composite-literal initializer (`x := T{…}; f(&x)` → `&T{…}`)
  and `var x T; … &x` → `new(T)` are separate follow-ups, recorded as unscheduled (D143).
- **Editing a consumer repo.** The corpora are measured read-only (D58).
- **Fleet integration.** Unchanged roadmap item.
- **Never enabled, restated:**
  - revive `string-format` (D54);
  - `gofumpt`, `gci`, `funcorder`, `decorder`;
  - revive `bare-return` (D37);
  - ruleguard (D3, D51).

## 3. Decisions (continuing the log)

"jacaudi" marks a decision jacaudi made in this session. "Default" marks a settled default that his
approval of this design settles; each was stated to him as "my call" before this document was
written, unless the row says otherwise.

| # | Decision | Chosen | Why |
|---|---|---|---|
| D131 | Phase structure | **One design, two plans run in sequence** (§4): 4a is the `gcl:build` fix, the helpers and the six simpler idiom analyzers; 4b is the three remaining analyzers and the three Phase 1 extensions. Each slice has its own plan, plan gate, worktree, run and local merge into `main`. The 4b plan is written only after 4a has merged, against the merged `main` | Default (D57's precedent). 9 analyzers + 3 extensions + 1 fix is 15 tasks; Phase 3's slices of 6–10 tasks each fitted the 8 h boundary |
| D132 | No auto-fixes | Every Phase 4 rule is report-only. Recorded fix candidates for a later phase: `clear(m)` on maps whose key type cannot hold NaN, and `slices.Index` | jacaudi ("proceed" on the recommendation, 2026-10-13). golangci-lint `--fix` drops overlapping edits between linters with only a warning (`pkg/result/processors/fixer.go:146-168`). Several of these rewrites differ subtly in nil or panic semantics. Phase 1 D7 set the same bar for `b.Loop` and `Appendf` |
| D133 | Loop and statement matching | Each rule matches only the canonical shapes its section lists, with an exact body, and prefers a miss to a false positive. Anything not listed is ignored | Default (D30's precedent). vet's bar for a check is precision (`cmd/vet/README`). The prototypes found no false positive on the three corpora, golangci-lint v2.14.0, or the x/ modules sampled |
| D134 | Version gates | `gover.FileAtLeast(pass, file, "go1.NN")` per file, at the version that introduced the API: go1.21 for `clearloop`, `sliceindex`, `minmaxloop`, `reverseloop`, `deletefunc`, `oncefunc` and `appendclone`; go1.22 for `cmpor`; go1.23 for `sortedkeys`. `appendclone`'s `bytes.Clone` message (Go 1.20) shares the go1.21 gate. Tests use the in-tree two-module layout (§5) | Default. One gate per analyzer keeps one pair of test modules per rule. A go1.20 file loses only the `bytes.Clone` advice. Gate versions verified against `$GOROOT/api` |
| D135 | Message form | Phase 1 §4.2's form, ending `(Go 1.NN)` as `sprintfbytes`, `benchloop` and `newval` do. When the suggested call is not identical to the code it replaces, the message names the difference in one clause | Default. Matches the three existing idiom rules. Every non-identical rewrite is named, so a reader can decide without opening the docs |
| D136 | Shared helpers (amends D65, D94, D96, D106, D110) | Two new internal packages (§5.0). **`internal/exprident`** holds `Same`, `Pure`, `IsRef` and `IntConst`. **`internal/stmtident`** holds `IndexLoop`, `VisitIndexLoop`, `IsVar` and `Lists`. Analyzers may depend on both, as well as on the existing helper list | Default. Two prototype helpers overlapped: `purex.Same` (effect-free expression equality) and `refident.Same` (same identifier or selector chain); `refident` is `purex` restricted to references, so the two merge. When this was described to jacaudi, the statement package was called `loopident`; it is named `stmtident` because `Lists` also serves `sortedkeys` and `cmpor`, which are not loop rules. `Lists` hands each rule a whole statement list, because `cmpor` needs a run of `if`s plus the statement before it and `sortedkeys` needs seed, loop and sort (gate S6); both prototypes walked whole lists. DRY tier A: equality of effect-free expressions is one named algorithm used by eight rules |
| D137 | `appendclone` forms (GS-65) | Report `append(s[:0:0], s...)`, which is identical to `slices.Clone(s)`. Report `append([]T(nil), s...)`; its message says `Clone` returns an empty non-nil slice where this returns nil for an empty non-nil `s`. **Skip** `append([]T{}, s...)` and `append(make([]T, 0, len(s)), s...)`. Exactly `[]byte` suggests `bytes.Clone`. No package is skipped | jacaudi (2026-10-13, form choice). No package skip (Default, gate S2): std files carry no Go version, so the gate already silences them, and no consumer package can have std's paths. `[]T{}` is often a deliberate `[]` for JSON, and upstream's rewrite of it broke callers (golang/go#73557). `bytes.Clone` has the same nil semantics as `slices.Clone` (verified in `$GOROOT`) |
| D138 | `cmpor` scope (GS-77) | Report single defaults and chains of `if x == <zero> { x = d }`. The guard is exactly `x == <zero>`. Each `d` is an identifier, a literal, a constant expression or a field selector, with no call, of a type identical to `x`'s. `x` is comparable and not `error`. **`x` is a local variable or parameter, or a field selector chain rooted in one that crosses no pointer**; a package-level `x`, or a chain through a pointer, is skipped. A `d` selector chain that crosses a pointer is skipped. `cmp.Compare` chains can never match | jacaudi (2026-10-13: singles, chains, the guard and fallback lists; 2026-10-14: skip shared `x`). Default: the `error` skip (6 of 26 raw hits were "first error wins" accumulators, not defaults), constant-expression fallbacks (`10 * time.Second` is a constant), and the pointer skip on `d` (eager evaluation of `d` can nil-panic where the `if` never evaluated it). The shared-`x` skip exists because `cmp.Or` writes `x` even when it is set, and on shared state that write can race; it drops 5 corpus hits (stormglass `sqlite/writer.go:245`; diyddns `middleware/middleware.go:117, 152, 356` and `store/sessions.go:62`) and 1 golangci-lint hit |
| D139 | `oncefunc` scope (GS-74) | Narrow: a package-level or function-local `sync.Once` that guards exactly one parameterless getter (§6.5). A `sync.Once` struct field is never reported | jacaudi (2026-10-14, "ship narrow"). The struct-field shape gave 7 false positives out of 7 in x/tools and go-critic: replacing it needs a func field set in a constructor, which breaks zero-value structs (`new(gocommand.Runner)` at x/tools `internal/testenv/testenv.go:369`) |
| D140 | `sortedkeys` seeds (GS-79) | Report nil seeds (`var s []K`, `s := []K(nil)`) and `make` seeds (`make([]K, 0)`, `make([]K, 0, len(m))`). For a `make` seed the message adds that `Sorted`/`Collect` returns nil, not an empty slice, for an empty map. **Skip** `s := []K{}` | jacaudi (2026-10-14, recommendation accepted). prealloc (in the baseline) pushes `var s []K` towards `make(…, len(m))`, so nil-only seeds found 0 hits on the corpora against 2 true positives with `make` seeds. `[]K{}` is skipped for D137's reason |
| D141 | `sprintfbytes` (amends Phase 1 §6.10) | (1) A spread final argument (`fmt.Sprintf(format, args...)`) is reported like any other call; only the `call.Ellipsis.IsValid()` skip at `sprintfbytes.go:123` goes. (2) Form 2's message adds that `Append*(nil, …)` returns nil, not an empty slice, when the output is empty | jacaudi (2026-10-14: the form-2 note, a defect in a settled decision; the spread form is roadmap scope). `Append`, `Appendf` and `Appendln` take the same `...any` as `Sprint*`, so a spread call compiles unchanged. Form 1 is identical (verified by running it); form 2 is not (`[]byte("")` is non-nil, `Appendf(nil, "")` is nil, verified) |
| D142 | `benchloop` condition 2 (amends Phase 1 §6.9) | §7.2's three-part condition replaces "`b.N` appears exactly once in the whole benchmark function". A `b.N` after the loop is allowed unless it bounds a later loop. A benchmark with a `b.N` before the loop stays skipped (declined: setup sized by `b.N` changes meaning under `b.Loop`) | Default. `go doc testing.B.Loop`: "After Loop returns false, b.N contains the total number of iterations". A probe benchmark printed `before=1 inside=0 after=27400314`. Upstream's `usesBenchmarkNOnce` (x/tools v0.50.0 `modernize/bloop.go`) is conservative, not semantic: its comments cite multiple loops, never after-loop reads. `k8s.io/apiserver@v0.37.0` `responsewriters/writers_test.go:690-701` already uses `b.ReportMetric(…/b.N)` after `for b.Loop()` |
| D143 | `newval` non-constant values (amends Phase 1 §6.7) | A non-constant initializer is reported only under §7.3's condition 6: the `&x` statement is the very next statement, `&x` is reached only through call arguments, composite elements, `&T{}` and parentheses, and nothing in that statement could be evaluated in a different order relative to `e`. Condition 6(d) is not relaxed. The composite-literal message and `var x T; &x` → `new(T)` are unscheduled follow-ups | Default. Design gate 3 (Phase 1, S-4) named this exact fix. The spec orders calls but leaves the order of variable reads against calls unspecified, so (c) and (d) keep only provable cases; relaxing (d) would recover 3 fleet-cli hits (`s3.go:64, 79, 120`) on gc's unspecified order |
| D144 | `clearloop` details (GS-68) | Maps whose key type can hold NaN are skipped: float, complex, interface and type-parameter keys, and structs or arrays containing them. Arrays are skipped (`clear(a[:])` is recorded as unscheduled). A named constant is never a zero value | Default. `clear(m)` also deletes NaN keys, which a `delete` loop cannot reach, so the two differ. Arrays were the only misses in the x/ modules (x/net `trace.go:760`, x/crypto `xts.go:88`). A named constant (`LevelUnknown`) can be re-pointed later; `cmpor`'s guard follows the same rule (§6.1) |
| D145 | `minmaxloop` details (GS-72) | Integer and string elements only. Reports at the seed statement. The message names the empty-slice panic | Default. A NaN seed or element makes the hand loop and `slices.Max` disagree. `s[0]` and `slices.Max` both panic on an empty slice, with different panic text. Premise corrected by the prototype: modernize `minmax` does **not** rewrite `if v > m { m = v }` inside a loop body, because it needs a preceding sibling statement |
| D146 | Loop spellings kept | `clearloop` and `sliceindex` match `range s`, `range len(s)` and the three-clause loop; `reverseloop` matches the two-index loop and the half-length loop, including `range len(s)/2` | Default. On go1.22+ files rangeint also reports the three-clause spellings, at a different column; both reports stand, because the final answer is `clear` or `Index`, not `range len`. gocritic `sliceClear` (enabled in `config/golangci.yml`) also reports `clearloop`'s three-clause slice-zeroing spelling; the advice is compatible, because `clear(s)` satisfies all three reports |
| D147 | Statuses (§9) | D67 and D74 apply. A row whose only unreported shapes are ones this design declines (D137–D140, D142, D144, D145) is PARTIAL, Phase `—`, with the declined shape named. A row with a planned but unscheduled clause is PARTIAL, Phase `unscheduled` | Default. D67: "A clause that is declined or not decidable leaves a row PARTIAL" |
| D148 | `gcl:build` freshness | `.taskfiles/go.yml`'s `gcl:build` gains a `status:` check that the binary's Go version equals `go env GOVERSION` (§8). It lands as **task 4a-1**, not in 4b | jacaudi ("add parked to the phase 4 brainstorm"). Placement is Default; it was described to jacaudi as part of 4b, and it moves first because every later task in both runs builds through it. Root cause, 2026-10-13: after `brew upgrade go` (1.27.1 → 1.27.2), the stale binary silently dropped two type-aware revive findings, which broke the e2e golden. Task 3.53.1 behaviour verified in a scratch Taskfile: with both `sources` and `status`, the task is up to date only when both pass |
| D149 | Churn corpora | D58 unchanged: stormglass `aef62c4`, fleet-cli `b06d236`, diyddns `0d476ac`, and go-tricorder itself. The golangci-lint and x/ module figures in this design are design evidence only; runs do not re-measure them | Default. The three corpora are already fairly modern (loop rules: 0 hits), so the wider sample is what showed precision |
| D150 | Overlap with upstream | Re-checked as the roadmap requires, against x/tools v0.50.0 (the golangci-lint v2.14.0 pin), staticcheck v0.8.1, go-critic v0.15.0 and revive v1.17.0. None of the nine new rules is in `modernize.Suite`, and no enabled linter reports their shapes. Notes: modernize `appendclipped` and `fmtappendf` exist but are outside the suite; `slicessort` and revive `use-slices-sort` fire on the sort line `sortedkeys` also covers; prealloc flags `sortedkeys`' nil seeds; go-critic `badSyncOnceFunc` is complementary | Default. Roadmap Phase 4: "re-check that the current x/tools modernize suite (at the golangci-lint pin) hasn't added it" |
| D151 | Test files | All nine new rules check `_test.go` files (except `oncefunc`; see the §6.2 amendment), as `newval` and `sprintfbytes` do | Default. The idioms apply equally in tests. prealloc is excluded in `_test.go`, so there `sortedkeys` is the only report on a nil seed |

## 4. Slices and task order

Each slice is one plan and one run. Tasks run serially (SDD), and every task ends with `task ci`
green and one commit (D73). The churn column is the prototype's measured figure (stormglass /
fleet-cli / diyddns / go-tricorder); the builder measures the real figure (§10.2). The golden column
is the expected upstream golden size after the task. The prototypes found **no** finding on
`e2e/testdata/upstream`, so the golden stays at 223 lines throughout. A different count means
some line is neither evidence nor a §9.2 suppression, and the builder investigates it; it never
forces the count.

### 4.1 Slice 4a — tooling, helpers and simple idioms (8 tasks)

| # | Task | Kind | Churn | Golden |
|---|---|---|---|---|
| 1 | `gcl:build` freshness (§8, D148) | tooling | — | 223 |
| 2 | `internal/exprident` and `internal/stmtident` (§5.0, D136), and `clearloop` (§5.1) | new | 0/0/0/0 | 223 |
| 3 | `sliceindex` (§5.2) | new | 0/0/0/0 | 223 |
| 4 | `minmaxloop` (§5.3) | new | 0/0/0/0 | 223 |
| 5 | `reverseloop` (§5.4) | new | 0/0/0/0 | 223 |
| 6 | `deletefunc` (§5.5) | new | 0/0/1/0 | 223 |
| 7 | `appendclone` (§5.6) | new | 0/0/0/0 | 223 |
| 8 | 4a closing: §11's 4a text, roadmap, README rule count and internal-package list (§12) | docs | — | 223 |

Task 2 lands both helpers with their first consumer, as D110 and D113 did. Each helper gets its own
test in the same commit. Each helper function lands with its first consumer: `stmtident.Lists`,
`exprident.IsRef` and `exprident.Direct` with task 3 (`sliceindex`).

### 4.2 Slice 4b — the remaining idioms and the Phase 1 forms (7 tasks)

| # | Task | Kind | Churn | Golden |
|---|---|---|---|---|
| 1 | `sprintfbytes`: spread arguments and the form-2 nil note (§7.1, D141) | fix | 0/0/0/0 | 223 |
| 2 | `benchloop`: condition 2 (§7.2, D142) | fix | 0/0/0/0 | 223 |
| 3 | `newval`: non-constant values (§7.3, D143) | fix | 0/1/1/0 | 223 |
| 4 | `cmpor` (§6.1) | new | 4/2/5/0 | 223 |
| 5 | `oncefunc` (§6.2) | new | 0/0/0/0 | 223 |
| 6 | `sortedkeys` (§6.3) | new | 0/2/0/0 | 223 |
| 7 | 4b closing: §11's 4b text, roadmap Phase 4 done, README rule count, Phase 1 design amendment notes (§12) | docs | — | 223 |

The three fixes run first, so the Phase 1 tests they flip (§7) are settled before the new rules
land. `cmpor`'s figures are the prototype's 5/2/8 minus the 5 hits D138 skips (stormglass
`sqlite/writer.go:245`; diyddns `middleware/middleware.go:117, 152, 356`, `store/sessions.go:62`).

## 5. Slice 4a

These points apply to every analyzer in this design (Phase 1 §4.2):
- The rule ID is `Analyzer.Name`, and the message has the form `"<what is wrong>; <what to do> (Go 1.NN)"` (D135).
- Generated files are skipped via `scope.Files`. `_test.go` files are checked (D151) (except `oncefunc`; see the §6.2 amendment).
- `URL` is `https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-<name>`.
- Each analyzer has the version gate D134 gives it, checked per file with `gover.FileAtLeast`.
  analysistest uses two sibling modules, as `sprintfbytes`, `benchloop` and `newval` do:
  `testdata/go1NN/` at the gate version (positive and negative cases) and `testdata/go1MM/` one
  minor version below (silent), each with its own `go.mod`. One module cannot hold both, because
  go/types type-checks every file at least at its module's version (`go/types/check.go:332-344`).
- Types are resolved through `go/types`, never by identifier text. Builtins (`delete`, `clear`,
  `append`, `len`, `max`, `min`, `make`) are matched with `objident.Builtin`, so a shadowed name
  never matches.
- Source text in a message is printed with `types.ExprString`.
- No analyzer offers a fix (D132).
- "Reports at" is the `pass.Reportf` position.

### 5.0 Shared helpers (D136)

**`internal/exprident`** (package doc: "Package exprident decides whether expressions are
effect-free and the same, for the idiom rules that move or merge them"):
- `func Same(info *types.Info, a, b ast.Expr) bool` reports whether `a` and `b` are the same
  effect-free expression: the same syntax, with every identifier resolving to the same object.
  Parentheses are ignored. It accepts:
  - identifiers denoting a variable, a function or `nil`;
  - constants, compared by value and identical type;
  - field selections (`x.f`, compared field object by field object) and qualified package
    members (`pkg.V`);
  - indexing of a non-function value, and dereference;
  - the unary operators `-`, `+`, `!` and `^`, and every binary operator;
  - conversions `T(e)` with one argument and no spread, and the builtins `len` and `cap`.

  It rejects every other call, method values (a method value binds its receiver), function
  literals, `&`, `<-`, slicing and composite literals.
- `func Pure(info *types.Info, e ast.Expr) bool` is `Same(info, e, e)`.
- `func IsRef(e ast.Expr) bool` reports whether `e`, through parentheses, is an identifier or a
  chain of selectors rooted in one (`a`, `a.b.c`, `pkg.V`): no call, index, slice, dereference or
  conversion.
- `func Direct(info *types.Info, e ast.Expr) bool` reports whether `e` is `IsRef` and no selector
  in its chain dereferences a pointer, explicitly or implicitly (`types.Selection.Indirect`). The
  root identifier may itself have pointer type; only a dereference through it counts. Used for
  "crosses no pointer" in `sliceindex` (§5.2) and `cmpor` (§6.1).
- `func IntConst(info *types.Info, e ast.Expr) (int64, bool)` returns `e`'s value when it is an
  integer constant expression.
- Tests: as for `objident` and `varident`, through analysistest with a probe analyzer over
  `testdata` that reports each judgement, covering each accepted kind, each rejected kind, two
  identifiers with the same name and different objects (not same), a method value (not same),
  and `IsRef` and `Direct` on each form (a value field, a pointer field, an embedded pointer).

**`internal/stmtident`** (package doc: "Package stmtident recognizes statement shapes the idiom
rules share: loops over every index of a slice, and statement lists"):
- `type IndexLoop struct { Index, Value *ast.Ident; Slice ast.Expr; Body *ast.BlockStmt }`.
  `Value` is nil when absent or blank.
- `func VisitIndexLoop(info *types.Info, stmt ast.Stmt) (IndexLoop, bool)` recognizes, for an
  expression `s` whose underlying type is a slice (not an array, not a string):
  - `for i := range s` and `for i, v := range s`;
  - `for i := range len(s)`;
  - `for i := 0; i < len(s); i++`.

  The loop must declare its variables with `:=`; `len` must be the builtin. It does not look at
  the body.
- `func IsVar(info *types.Info, e ast.Expr, obj types.Object) bool` reports whether `e`,
  through parentheses, is an identifier denoting `obj`.
- `func Lists(root ast.Node, fn func(list []ast.Stmt))` calls `fn` once for every statement list
  under `root`: the body of a block, a `case` clause or a `select` clause, nested lists included.
  Each rule scans the list itself for its own run of statements (seed then loop, loop then
  `return`, a run of `if`s). (Added by task 4a-3.)
- Tests: through analysistest with a probe analyzer, as above: each loop spelling, `range s[1:]`
  (not an index loop), an array (no), `for i = range` (no), `<=` in the condition (no), a
  shadowed `len` (no); `Lists` over a block, a case clause, a comm clause and a nested block.

### 5.1 `clearloop` (GS-68; go1.21)
- **Flags**, one of:
  - **Map:** `for k := range m { delete(m, k) }`, where `m`'s underlying type is a map, `k` is
    declared with `:=` and there is no value variable.
  - **Slice:** a `stmtident.VisitIndexLoop` loop whose body is `s[i] = <zero>`, where `i` is the
    loop index.
- In both forms the body is exactly that one statement, and the expression after `range`, in
  `delete(…)`, in `s[…]` and in `len(…)` is `exprident.Same` across every use.
- **Zero** means: a basic literal of the element's own type whose value is zero (`0`, `0.0`, `""`,
  `0x0`), `false` for a boolean element, `nil` for an element type that can be nil, or an empty
  composite literal `T{}` for a struct or array element.
- **Ignores:**
  - maps whose key can hold NaN (D144): float, complex, interface and type-parameter keys, and
    structs or arrays containing such a field or element;
  - arrays and pointers to arrays (D144);
  - a named constant as the zero (D144), `T(0)`, `T{a: 0}`, and `0` stored into an `[]any`;
  - a loop body that does anything else, or a range expression that differs from the indexed one
    (`range s[:n]` with `s[i] = 0`);
  - a range expression that is not `exprident.Pure` (a call, for example);
  - type-parameter maps and slices.
- **Reports at:** the `for` keyword.
- **Message:**
  - map: `loop deletes every key of <m> one at a time; use clear(<m>) (Go 1.21)`;
  - slice: `loop zeroes every element of <s> one at a time; use clear(<s>) (Go 1.21)`.
- **Evidence:** 0 on the corpora and golangci-lint; 5 true positives in the x/ modules (x/net
  `webdav/file.go:596`, x/crypto `chacha20poly1305_generic.go:79`, `otr/otr.go:1420`, x/mod
  `sumdb/note/example_test.go:76`, `zip/zip_test.go:202`).

### 5.2 `sliceindex` (GS-70; go1.21)
- **Flags**, all must hold:
  1. A loop from `stmtident.VisitIndexLoop` over slice `s`.
  2. The body is exactly `if C { return i }`, with no init and no else, where `i` is the loop
     index.
  3. The statement after the loop, in the same list (`stmtident.Lists`), is `return -1`
     with the constant `-1`. The enclosing function has exactly one result.
  4. `C` mentions the element (`v`, or `s[i]`) at least once. `i` appears in `C` only as `s[i]`.
     `C` contains no function literal, `&` or `<-`.
  5. In the index form (no value variable), `C` calls no pointer-receiver method on any operand
     of non-pointer type rooted in `s[i]` (`s[i].bump()`, `s[i].f.bump()`): in the loop the call
     mutates the element, while `IndexFunc` would mutate a copy.
- **Message choice:** when `C` is `elem == x` or `x == elem`, `x` does not mention the element or
  `i`, `x`'s type is identical to the element type, and `x` is either a constant or
  `exprident.Direct`, the message suggests
  `slices.Index`. Otherwise it suggests `slices.IndexFunc`. Reason: `slices.Index(s, x)` evaluates
  `x` before searching, while the loop evaluates it only when `s` is non-empty, so an `x` that can
  panic (`o.name` with a nil `o`, `a[k]`, `p / q`) would panic on an empty `s` (gate B1; probed).
  Calls in `C` are allowed: `IndexFunc` calls the predicate in the same order and the same number
  of times.
- **Ignores:** functions with more than one result, any not-found value other than `-1`, a
  statement between the loop and the return, strings, maps and arrays, the `idx = i; break` form,
  and the contains form (`return true` / `return false`, which modernize `slicescontains`
  reports).
- **Reports at:** the `for` keyword.
- **Message:**
  - `loop returns the index of the first element of <s> equal to <x>, or -1; use slices.Index(<s>, <x>) (Go 1.21)`;
  - `loop returns the index of the first element of <s> that matches, or -1; use slices.IndexFunc(<s>, <predicate>) (Go 1.21)`.
    The text `<predicate>` is printed verbatim, as a placeholder; `<s>` and `<x>` are source text.
- **Known false negative:** `v == nil` takes the IndexFunc message, because `nil` is untyped.
- **Known false positive:** in the `range len(s)` and three-clause spellings, a `C` that reassigns
  `s` (a package-level or captured variable, through a call) makes the loop re-read `s`, while
  `IndexFunc` searches the original. Suppress with a justified nolint.

  **Amended after slice 4a:** the same false positive also applies to `for i := range s` when
  `C` reads `s[i]` (the range evaluates `s` once, but each `s[i]` re-reads it), and to a call in
  `C` that mutates `s`.
- **Evidence:** 0 on the corpora and golangci-lint; 1 true positive in x/tools
  (`go/ssa/interp/external.go:130`, IndexFunc).

### 5.3 `minmaxloop` (GS-72; go1.21)
- **Flags**, all must hold:
  1. A seed `m := s[0]` or `m = s[0]` immediately followed (found with `stmtident.Lists`) by
     `for _, v := range s` or `for _, v := range s[1:]`. `s` is a slice, `exprident.Pure`, and
     `exprident.Same` in the seed and the loop.
  2. The element type's underlying type is an integer or string type (D145).
  3. The loop body is exactly one of:
     - `if v > m { m = v }`, or the same with `<`, `>=` or `<=`, with the operands in either
       order (the direction decides Max or Min);
     - `m = max(m, v)` or `m = min(m, v)`, in either argument order, with the builtin and two
       arguments.
- **Ignores:** sentinel seeds (`m := math.MinInt`), seeds other than `s[0]`, a statement between
  the seed and the loop, extra body statements, an `else` or an `if` init, `range s[2:]` and
  `range s[:n]`, struct, array, map and type-parameter elements, and the index-loop spelling
  (`for i := 1; i < len(s); i++`).
- **Reports at:** the seed statement.
- **Message:** `loop scans <s> for its maximum; use slices.Max(<s>), which panics on an empty slice as <s>[0] does (Go 1.21)`.
  `minimum` and `slices.Min` for the Min direction.
- **Evidence:** 0 on every sample. The rule guards new code.

### 5.4 `reverseloop` (GS-72; go1.21)
- **Flags**, one of:
  1. `for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1` (the condition may be `j > i`).
  2. `for i := 0; i < len(s)/2; i++` or `for i := range len(s)/2`.

  The body is exactly `s[a], s[b] = s[b], s[a]`, where `{a, b}` is `{i, j}` in form 1, and
  `{a, b}` is `{i, len(s)-1-i}` or `{i, len(s)-i-1}` in form 2. In both forms the pair may be
  listed in either order, provided the right side is the left side swapped. `s` is a slice and `exprident.Same` in every use;
  constants are read with `exprident.IntConst`.
- **Ignores:** `i <= j`; a bound of `len(s)` (which swaps every pair twice and does nothing);
  `(len(s)-1)/2` (which leaves one pair of an even-length slice unswapped); `len(s)-2-i` and other
  bounds; arrays; a shadowed `len`.
- **Reports at:** the `for` keyword.
- **Message:** `loop reverses <s> one swap at a time; use slices.Reverse(<s>) (Go 1.21)`.
- **Evidence:** 0 on the corpora and golangci-lint; 6 true positives in the x/ modules (x/tools
  `internal/gcimporter/iexport.go:1381`, `iexport_test.go:381`, `cmd/godex/print.go:219`; x/text
  `unicode/bidi/bidi.go:335`; x/crypto `acme/pebble_test.go:207`; x/mod `modfile/read.go:767`).

### 5.5 `deletefunc` (GS-74; go1.21)
- **Flags**, all must hold:
  1. `for k := range m` or `for k, v := range m`, with `:=`, where `m` is `exprident.IsRef` and its
     underlying type is a map (not a type parameter).
  2. The body is exactly one `if`, with no init and no else.
  3. The `if` body is exactly the builtin `delete(m2, k)`, where `m2` is `exprident.Same` as `m`
     and the key is the loop key.
  4. The condition never assigns, increments, decrements or takes the address of `k` or `v`.
     A condition with other side effects is fine: `maps.DeleteFunc` runs the same loop
     (`go doc -src maps.DeleteFunc`), so the predicate runs once per entry either way.
- **Ignores:** the `for k = range` assignment form, a call as the map operand, type-parameter
  maps, negated or `continue` forms.
- **Reports at:** the `for` keyword.
- **Message:** `loop deletes the entries of <m> that match a condition; use maps.DeleteFunc(<m>, <predicate>) (Go 1.21)`,
  where `<predicate>` is printed verbatim, as a placeholder, and `<m>` is source text.
- **Known false positive:** a condition that reassigns `m` itself; not detected.
- **Evidence:** diyddns `service/passkey.go:171` (true positive); 4 true positives in x/tools
  (`cmd/deadcode/deadcode.go:258`, `internal/graph/allpaths.go:18`, `cmd/fiximports/main.go:294`,
  `internal/modindex/lookup.go:52`).

### 5.6 `appendclone` (GS-65; go1.21; D137)
- **Flags**, all must hold:
  1. A call to the builtin `append` with exactly two arguments and a spread: `append(X, s...)`.
  2. `s`'s underlying type is a slice, and its type is identical to the call's result type, so a
     named slice type never changes.
  3. `s` is not a call to the builtin `make`. Std uses `append([]byte(nil), make([]byte, n)...)` as
     an allocation idiom (`bytes/buffer.go:267`, `io/io.go:734` and `:746`).
  4. `X` is one of:
     - **clip form:** `s2[:0:0]`, where `s2` is `exprident.Same` as `s` (so `s` is effect-free);
     - **nil form:** the conversion `[]T(nil)`.
- **Ignores:** `append([]T{}, s...)`, `append(make(…), s...)`, `append(s[:0], s...)`, appends of
  more than one element, string-to-`[]byte` appends (`append([]byte(nil), str...)`).
- **Reports at:** the `append` call.
- **Message** (`<clone>` is `bytes.Clone` when the type is exactly `[]byte`, else `slices.Clone`):
  - clip form: `append(<s>[:0:0], <s>...) copies <s>; use <clone>(<s>) (Go 1.21)`;
  - nil form: `append(<T>(nil), <s>...) copies <s>; use <clone>(<s>), which returns an empty non-nil slice where this returns nil for an empty non-nil <s> (Go 1.21)`.
- **Evidence:** 0 on the corpora and golangci-lint, all of which already use `slices.Clone`. On
  std with the gate bypassed, 46 hits, about 36 true positives; the other 10 are
  `runtime/slice_test.go`, which tests append growth on purpose (std is never reached in practice: its files carry no Go version, so the gate is silent). Not reported by design: 37
  `append([]T{}, …)` in std and 4 in fleet-cli, two of them (`index/tier_seed.go:59-60`,
  `curation.go:80, 82`) deliberately nil-versus-empty sensitive.

## 6. Slice 4b: new analyzers

§5's common points apply.

### 6.1 `cmpor` (GS-77; go1.22; D138)
- **Flags**, all must hold:
  1. `if x == <zero> { x = d }`, with `x` on the left of `==`, no init and no else. `<zero>` is
     written as a literal: the basic literal `0` (or `0.0`, `0x0`), `""`, or the predeclared
     `false` or `nil`. A named constant whose value is zero (`ModeUnset`) or a conversion
     (`time.Duration(0)`) is not a zero, as in D144: a named constant can be re-pointed later.
  2. `x` is `exprident.IsRef`, comparable, and not of type `error` (`typeident.IsError`).
  3. `x` is a local variable or parameter of the enclosing function, or a field selector chain
     rooted in one that dereferences no pointer, explicitly or implicitly. A package-level
     variable, or a chain through a pointer, is skipped (D138).
  4. The body is exactly one assignment `x2 = d`, where `x2` is `exprident.Same` as `x`.
  5. `d` is a constant expression, or `exprident.IsRef` and not `x` itself. A selector chain in
     `d` dereferences no pointer.
  6. `d`'s type is identical to `x`'s type. (An interface `x` with a concrete `d` would not
     compile: `cmp.Or`'s type parameter must match both.)
- **Chains:** consecutive qualifying `if`s on the same `x` in one statement list are reported
  once, at the first, with every `d` in order.
- **Fold:** when the statement immediately before the first `if` (found with `stmtident.Lists`) is
  `x := a`, declaring `x`, and `a` is not an untyped constant, the message gives the folded form.
  An untyped constant `a` would change the type: `cmp.Or(0, 2.0)` is `float64` (gate; probed).
  With an untyped constant `a`, the unfolded message is used.
- **Ignores:** a guard of any other shape (`x != 0`, `len(x) == 0`, `x == y`), a call anywhere in
  `d`, `error`-typed `x` (accumulators), and therefore every `cmp.Compare` chain:
  `if c == 0 { c = cmp.Compare(…) }` has a call in `d`.
- **Reports at:** the first `if`.
- **Message:**
  - single: `<x> is set to <d> when zero; use <x> = cmp.Or(<x>, <d>) (Go 1.22)`;
  - chain: `<x> is set from <N> fallbacks in turn when zero; use <x> = cmp.Or(<x>, <d1>, …, <dN>) (Go 1.22)`;
  - fold: `<x> is set to <d> when zero; use <x> := cmp.Or(<a>, <d>) (Go 1.22)` (a chain folds the
    same way), with `<a>` printed as `…` when longer than 40 characters.
- **Known false positive:** latch idioms such as `if loopAssign == nil { loopAssign = assign }`
  are equivalent but are not defaults; suppress with `//nolint:tricorder // cmpor: <why>`.
- **Evidence** (after D138's skips): stormglass 4 (`config/station.go:248`,
  `httpserver/almanac.go:68`, `cmd/stormglass/main.go:314, 328`), fleet-cli 2
  (`nodeimages/nodeimages.go:147`, `upstream/github.go:178`), diyddns 4 (`client/checkin/checkin.go:105`,
  `client/enroll/client.go:93`, `service/checkin.go:92, 96`), golangci-lint 3. All true positives. The builder re-measures; §6.1's literal-zero reading (condition 1) may lower these.

  **Amended after slice 4b:** D138's skip list misfiles diyddns `store/sessions.go:62`, a field
  of a value parameter, which condition 3 reports; the measured churn is 4/2/5. The fold also
  needs an `a` with no call or receive, unless every `d` is a constant: the spec leaves a
  variable read unordered against a call, so `cmp.Or(f(), d)` may read `d` before `f` writes it.
  A variable `d` is also skipped when its root is a local that a function literal captures or
  whose address is taken, and that is written after its declaration (named results count, since
  every return writes them): `cmp.Or` reads `d` even when `x` is set, where the `if` did not, so
  the rewrite could race (probed with `-race`). A package-level `d` is reported unless a function literal in the file reads it and the file writes it.

**Amended by Phase 5 D170:** the folded initializer is shortened by `exprident.Print`, shared
with the Phase 5 rules; the messages are unchanged (`docs/designs/2026-10-16-go-tricorder-phase5-design.md`
§5.0).

### 6.2 `oncefunc` (GS-74; go1.21; D139)
- **Shapes reported**, in a file at go1.21 or later:
  - **package-level:** a package-level `func` with no receiver and no parameters whose `once` is a
    package-level `var once sync.Once`;
  - **function-local:** a function literal with no parameters whose `once` is a `var once
    sync.Once` declared in the enclosing function, where the literal is assigned, declared or
    returned in that function.
- **Flags**, all must hold:
  1. The wrapper has no parameters, no named results, and one or two statements.
  2. The first statement is `once.Do(<func literal>)`, a call of `(*sync.Once).Do` whose argument
     is a function literal.
  3. `once` is unexported (package-level) or local, its type is exactly `sync.Once` (not a pointer,
     not a struct field), and it is referenced nowhere else in the package.
  4. A second statement, if present, is `return v` or `return v, e`. Each returned variable is
     unexported or local, has exactly the corresponding result type, has no initial value, and is
     referenced only inside the `Do` literal and that `return`.
- **Message choice:** one statement → `sync.OnceFunc`; `return v` → `sync.OnceValue`;
  `return v, e` → `sync.OnceValues`.
- **Ignores:** a `sync.Once` struct field (D139); wrappers with parameters (`Close(ctx)`,
  `Shutdown(ctx)`, which `OnceFunc` cannot replace: stormglass `otel/setup.go:147`, fleet-cli
  `bmc/client.go:78`); more than two memoized values; a result variable read anywhere else; a
  named function passed to `Do`.

  **Amended after slice 4b:** `_test.go` files are not checked, by jacaudi's 2026-10-15 ruling after
  plan gate 2, which supersedes D151 for `oncefunc`: a test can stop inside a `Do` literal in ways
  no type shows (a closure that calls `t.Skip`, `require.New(t)` made outside the literal, a
  suite's `s.Require()`), and the `Once*` functions turn the `runtime.Goexit` that `t.Fatal` and
  `t.Skip` call into `panic(nil)`. Elsewhere, also ignored: a `Do` literal that calls
  `runtime.Goexit`, or in which any expression, a call result included, has type `*testing.T`,
  `*testing.B`, `*testing.F` or `testing.TB`, or is an interface or type parameter whose method
  set has a method that stops a test, `testing.TB`'s `FailNow`, `Fatal`, `Fatalf`, `SkipNow`,
  `Skip` or `Skipf` (`require.TestingT`, gomock's `TestReporter`, a `testing.TB`-constrained type
  parameter), or that calls a method of package `testing` or testify's `require` reached through
  any value (an embedded `testing` field, `require.New(t)`, a suite's `s.Require()`), or a `require`
  function called with any first argument, or testify's `assert.FailNow` / `FailNowf`; a local `Once` in a function that contains a `goto`, which can evaluate the literal
  more than once, as a loop does; and `init`, `main` in package `main` and generic wrappers, which
  no package-level variable can replace.

  **Amended after slice 4b (jacaudi, 2026-10-15):** the message also names the `runtime.Goexit`
  difference (D135), so a `Do` literal that stops a test through a closure defined outside it,
  which no type shows, is warned about.
- **Reports at:** the `once.Do(…)` call.
- **Message:** `sync.Once <once> only guards <wrapper>; use sync.<OnceFunc|OnceValue|OnceValues>(func() … { … }), which re-panics on every call after a panic, where Once.Do returns silently, and turns runtime.Goexit (t.Fatal, t.Skip) into a panic (Go 1.21)`.
  The re-panic wording is from `go doc sync.OnceFunc`.
- **Known interplay:** outside `cmd/` and `_test.go`, gochecknoglobals already reports the
  package-level shape's variables. The rewrite leaves one package-level variable
  (`var getX = sync.OnceValue(…)`), which gochecknoglobals still reports; it replaces two or three
  globals with one.
- **Evidence:** 0 on the corpora, golangci-lint, and the local-closure shape everywhere. 4 true
  positives of the package-level shape: x/tools `internal/testenv/testenv.go:368` and `:437`
  (`:437` has early returns in the `Do` body, so the rewrite is not mechanical), staticcheck
  `lintcmd/cache/default.go:69` and `debug/debug.go:55`.

### 6.3 `sortedkeys` (GS-79; go1.23; D140)
- **Flags**, all must hold:
  1. In one statement list, a **seed** immediately followed (found with `stmtident.Lists`) by the loop.
     Seeds: `var s []K`, `s := []K(nil)`, `s := make([]K, 0)`, and `s := make([]K, 0, len(m))`,
     where `m` is `exprident.Same` as the ranged map.
  2. The seed type is an unnamed `[]K` whose element type is identical to the map's key type (or
     its value type, for the value form).
  3. The loop is `for k := range m` (key form) or `for _, v := range m` (value form), with `:=`,
     over an expression whose underlying type is a map (not a type parameter). The body is
     exactly `s = append(s, k)` (or `v`).
  4. Optionally, the statement after the loop sorts `s` with `sort.Strings(s)`, `sort.Ints(s)`,
     `sort.Float64s(s)`, `slices.Sort(s)`, or `sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })`.
- **Ignores:** a `s := []K{}` seed (D140); the `for k = range` form; loops using both key and
  value; named slice types; any other capacity; any extra body statement; a statement between
  the seed and the loop.
- **Reports at:** the `for` keyword.
- **Message:**
  - with a sort: `keys of <m> are appended and sorted by hand; use slices.Sorted(maps.Keys(<m>)) (Go 1.23)`;
  - without: `keys of <m> are collected in a loop; use slices.Collect(maps.Keys(<m>)) (Go 1.23)`;
  - the value form says `values` and `maps.Values`;
  - for a `make` seed, `, which returns nil rather than an empty slice for an empty map` follows
    the suggestion, before `(Go 1.23)`.
- **Float keys:** reported. `sort.Float64s` is `slices.Sort` since Go 1.22 (NaNs first), and
  `sort.Slice` with `<` gives a run-dependent order when a NaN is present; `slices.Sorted` is
  deterministic, so the rewrite only fixes a previously unspecified order.
- **Known gaps:** a sort other than the five forms (`slices.SortFunc`, a descending sort) gets the
  `Collect` message, because the loop is still a collect loop. `Collect` takes no size hint, so a
  `make(…, len(m))` seed's preallocation is lost; the message does not say so.
- **Interplay:** revive `use-slices-sort` and modernize `slicessort` fire on the sort line; the
  rewrite removes that line. prealloc flags the nil seeds outside `_test.go`; after the rewrite
  there is no loop to preallocate.
- **Evidence:** fleet-cli 2 true positives (`internal/creds/pat.go:52`, `internal/creds/renew.go:81`,
  both `make` seeds sorted with `sort.Strings`, both only ranged over afterwards). On std with the
  gate bypassed, 62 true positives; of the 39 non-nil seeds, none is compared to nil or marshalled
  in its function, and 7 return the slice to callers.

## 7. Slice 4b: Phase 1 extensions

### 7.1 `sprintfbytes` (GS-63; amends Phase 1 §6.10; D141)
- Delete the `call.Ellipsis.IsValid()` skip in `sprintCall` (`sprintfbytes.go:123`). Everything
  else is unchanged: the go1.19 gate, forms 1 and 2, the `Write` skip (D34), the qualified-call
  rule (D106).
- Form 2's message becomes
  `[]byte(<name>(...)) builds a throwaway string; use <append>(nil, ...), which returns nil, not an empty slice, when the output is empty (Go 1.19)`.
  Form 1's message is unchanged.
- A spread call inside `append(b, fmt.Sprintf(f, args...)...)` is form 1. A named wrapper
  (`sprintf(format, args...)`) is not `fmt` and is not reported.
- **Tests:** a spread case for each form and for `Sprint`/`Sprintln`; the existing form-2 `want`
  patterns change to the new message.
- **Evidence:** 0 on the corpora and golangci-lint. One true positive outside them:
  `gopkg.in/check.v1 check.go:186`.

### 7.2 `benchloop` condition 2 (GS-83; amends Phase 1 §6.9; D142)
Condition 2, "`b.N` appears exactly once in the whole benchmark function", is replaced by:
- **2a.** The loop's own header `b.N` is the only `b.N` inside the loop statement.
- **2b.** No `b.N` appears lexically before the loop, including inside function literals.
- **2c.** A `b.N` after the loop is not in the init, condition or post of a `for` statement, or in
  the expression of a `range` statement. A later `b.N`-bounded loop would run unmeasured, because
  `Loop` stops the timer when it returns false.

Conditions 1, 3, 4 and 5 and the message are unchanged.
- **Readings:**
  - `b.ReportMetric(x/float64(b.N), …)` after the loop is reported; the existing test
    `BenchmarkReportsN` changes from not reported to reported.
  - A `b.N` inside a function literal after the loop is allowed, except that 2c applies inside
    the literal too: a `for`/`range` header there that mentions `b.N` makes the benchmark skipped.
  - `n := b.N` after the loop is allowed. A false positive appears only if `n` later bounds a
    loop.
  - Known false positives: post-loop cleanup is measured in the `b.N` form and not in the
    `b.Loop` form; a backward `goto` is not guarded (the old rule has the same hole).
- **Evidence:** 0 on every sample; the corpora contain no `b.N` at all.

### 7.3 `newval` non-constant values (GS-86, EG-D2; amends Phase 1 §6.7; D143)
Conditions 1–5 are unchanged. The constant path is unchanged for `x := <constant>`: reported at
any distance, with the literal fix as it is.
- **Declarations:** `x := e` and `var x = e` (treated alike, except that a `var` declaration never
  gets the fix: D132 adds no fixes, so `var x = <constant>` is reported at any distance, diagnostic
  only), and `var x T = e` only when `e` is
  non-constant, `types.Identical(T, type of e)`, and the top-level `e` is a call, identifier,
  selector, index, dereference, type assertion or slice expression. A comparison or shift can be
  untyped, so `new(e)` could be `*bool` or `*int`, not `*T`.

  **Amended after slice 4b:** a generic function left to type inference (`var f func(int) = g`,
  or `g2[int]` of a two-parameter `g2`) is excluded too, since `new(g)` does not compile.

  **Amended after slice 4b, task review:** condition (d) also rejects, among the other operands of
  the next statement, a receive, a dereference, a slice expression, a type assertion and an index
  that does not instantiate a generic function. A receive can block before `new(e)` runs, so `e`'s
  effects would be lost (probed with `<-(chan int)(nil)`). The others can panic, which the spec
  leaves unordered against the calls in `e`.
- **Ignores:** composite-literal and `&T{}` initializers (unscheduled follow-up), and
  `var x T = <constant>` (`var x int64 = 5` would become `*int`).
- **Condition 6**, for a non-constant `e` only:
  - **(a)** S2, the statement holding `&x`, is the next statement in the same block as the
    declaration. S2 is an expression statement, a `return`, an `=`/`:=` assignment whose left
    side is plain identifiers, or a `var` declaration.
  - **(b)** The path from S2 down to `&x` passes only through call arguments, composite-literal
    elements, key-value values, `&T{}` and parentheses: no `&&` or `||`, no nested block, no
    `defer` or `go`.
  - **(c)** If `e` has no call or receive (it only reads variables), S2 contains no other call or
    receive. Variable reads are fine. Conversions `T(v)`, `len` and `cap` count as pure.
  - **(d)** If `e` has a call or receive, S2 contains no call or receive other than the calls on
    the path to `&x`, and no variable read. The callees of those path calls may only be
    identifiers or qualified identifiers naming a package-level function or a type (a
    conversion); a method call (whose receiver is a read) is rejected. Every other operand in S2
    is a constant or a type. Plain identifiers on the left of an assignment or `var` are not
    reads. Example rejected: `x := f(); return g(h(), &x)` would run `h` before `f` after the
    rewrite (gate B2; probed).
- **Readings:** `x := <-ch; return &x` is reported. The existing `start := time.Now(); return &start`
  case is now reported, because S2 immediately follows; `start := time.Now(); mutate(); return &start`
  is not. The message keeps its form; in the **message only**, an initializer over 80 characters
  or spanning lines is shown as `new(...)`. The fix text, when there is one, always carries the
  full literal.
- **Phase 1 §6.7** gains an amendment note (task 4b-7, §12) covering two sentences: "Non-constant
  expressions like `time.Now()` … are never reported" now holds only outside condition 6, and
  "Ignores: `var` declarations" no longer holds (`var x = e` and `var x T = e` as above).
- **Evidence:** fleet-cli +1 (`expiry_test.go:136`), diyddns +1 (`feed/snapshot.go:65`,
  `s := a.String(); return &s`), golangci-lint +1, x/tools +13; all true positives. The dominant
  real shape is `c := *p; return &c`. Condition 6 rejects 4 unprovable candidates (fleet-cli
  `s3.go:64, 79, 120`; diyddns `webui/admin.go:136`).

## 8. `gcl:build` freshness (task 4a-1; D148)

`.taskfiles/go.yml`'s `gcl:build` task gains, after `generates:`:

```yaml
    status:
      # Rebuild when the Go toolchain changes: a binary built by an older Go silently drops
      # type-aware findings (D148).
      - test "$(go version bin/custom-gcl | cut -d' ' -f2-)" = "$(go env GOVERSION)"
```

- `cut -d' ' -f2-` keeps the whole version string, so a toolchain whose version contains a space
  (a development build, or an `X:` experiment suffix) still matches `go env GOVERSION`.
- With both `sources` and `status`, Task 3.53.1 treats the task as up to date only when both pass
  (verified in a scratch Taskfile). A missing binary makes `go version` fail, so `test` fails and
  the build runs.
- **Verify**, showing each output:
  1. `task go:gcl:build` then `task --status go:gcl:build; echo $?` prints `0` (up to date).
  2. `GOTOOLCHAIN=go1.27.1 task --status go:gcl:build; echo $?` prints a non-zero status: under
     the older toolchain `go env GOVERSION` differs from the binary's version. (This downloads the
     go1.27.1 toolchain; network is allowed by the run contract.)
  3. `rm bin/custom-gcl; task --status go:gcl:build; echo $?` prints a non-zero status, then
     `task go:gcl:build` rebuilds it.
- No RULES.md row changes.

## 9. RULES.md

### 9.1 Upstream evidence and incidental lines (D66)
No Phase 4 rule produced a finding on `e2e/testdata/upstream` or on go-tricorder itself when the
four prototype multicheckers (`cmd/proto`, which analyze `_test.go` files too) ran over
`./...` in each, on 2026-10-14; this is a go/analysis run, not a golangci-lint run, so the builder
still confirms it with `-update`, so no golden line is expected and §9.2 is empty. Any unpredicted
incidental line is suppressed per Phase 3 §9.2's rules, with the text
` //nolint:tricorder // <rule>: incidental, not UP-<n> evidence`, and listed in the task report.

### 9.2 Predicted incidental lines
None.

### 9.3 GS and EG rows

| Row | Status → | Phase → | Enforced by / note | Task |
|---|---|---|---|---|
| GS-63 | PARTIAL → ENFORCED | P4 | tricorder `sprintfbytes` | 4b-1 |
| GS-65 | GAP → PARTIAL | P4 (candidate) → — | tricorder `appendclone` (`append(s[:0:0], s...)`, `append([]T(nil), s...)`) — missing: `append([]T{}, s...)` and `append(make([]T, 0, len(s)), s...)` (declined, D137: not nil-preserving) | 4a-7 |
| GS-68 | GAP → PARTIAL | P4 → unscheduled | tricorder `clearloop` — missing: arrays (`clear(a[:])`, unscheduled); maps with NaN-capable keys (declined, D144) | 4a-2 |
| GS-70 | GAP → ENFORCED | P4 | tricorder `sliceindex` | 4a-3 |
| GS-72 | GAP → PARTIAL | P4 → — | tricorder `minmaxloop`, `reverseloop` — missing: float Max/Min loops (declined, D145: NaN makes the loop and `slices.Max` disagree) | 4a-4, 4a-5 |
| GS-74 | GAP → PARTIAL | P4 → — | tricorder `deletefunc`, `oncefunc` — missing: `sync.Once` struct fields (declined, D139: the rewrite breaks zero-value structs) | 4a-6, 4b-5 |
| GS-77 | GAP → PARTIAL | P4 → — | tricorder `cmpor` — missing: package-level and pointer-reached variables (declined, D138: `cmp.Or` writes unconditionally) | 4b-4 |
| GS-79 | GAP → PARTIAL | P4 → — | tricorder `sortedkeys` — missing: `[]K{}` seeds (declined, D140: not nil-preserving) | 4b-6 |
| GS-83 | PARTIAL (stays) | P4 → — | tricorder `benchloop` (the three `b.N` loop forms; `b.N` after the loop is allowed unless it bounds another loop) — missing: loops that call `StopTimer`/`StartTimer`/`ResetTimer` (declined, Phase 1 D7, golang/go#74967), and benchmarks that use `b.N` before the loop (declined, D142: setup sized by `b.N` changes meaning under `b.Loop`) | 4b-2 |
| GS-86, EG-D2 | PARTIAL (stays) | P4 → unscheduled | tricorder `newval` (constant initializers at any distance; non-constant initializers whose `&x` is in the next statement, D143); modernize `newexpr` (`func f(x T) *T { return &x }` helpers only) — missing: composite-literal initializers (`&T{…}`) and `var x T; &x` → `new(T)` (unscheduled) | 4b-3 |

Transitional cells (status PARTIAL in both): between 4a-4 and 4a-5, GS-72 reads `tricorder \`minmaxloop\` — missing:
float Max/Min loops (declined, D145); \`slices.Reverse\` loops (Phase 4 slice 4a task 5)` with
Phase `P4`. Between 4a-6 and 4b-5, GS-74 reads `tricorder \`deletefunc\` — missing:
\`sync.OnceFunc\`/\`OnceValue\` (Phase 4 slice 4b task 5)` with Phase `P4`.

No Rule or Source(s) cell of a GS row changes.

### 9.4 Who writes what
- **Each analyzer task** writes:
  - its TR row: `ENFORCED | P4` (D75), inserted alphabetically, with `<a id="tr-<name>"></a>`,
    Source(s) `modern-go-guidelines Go 1.NN; <D-numbers>; Phase 4 design §<n>`;
  - its §9.3 row (or transitional cell).
- **Each fix task (4b-1 to 4b-3)** writes its §9.3 row and adds its D-number and `Phase 4 design
  §7.<n>` to the TR row's Source(s) cell. TR-sprintfbytes, TR-benchloop and TR-newval stay
  `ENFORCED | P1`. Task 4b-3 also rewrites TR-newval's Rule cell to: "Suggest `new(expr)` for a
  variable declared only to take its address: `x := <constant>` or `var x = <constant>` at any
  distance, or a non-constant initializer whose `&x` is in the next statement (Go 1.26; fix for
  basic literals in `:=` only)".
- **Task 4a-8** changes the header sentence to add "and
  `docs/designs/2026-10-14-go-tricorder-phase4-design.md` (D131–D151)".

## 10. Testing

### 10.1 Per analyzer
Phase 3 §11.1 applies unchanged, with these notes:
- **analysistest** has a package at the gate version and one below it (silent). Negative cases
  cover every Ignores bullet in the rule's section. Positive cases cover every message variant.
- **`current/` fixture:** `e2e/testdata/current/<rule>.go` (the module is `go 1.27`), firing each
  rule once, with its line in `current/expected.txt`. Phase 3 §11.1's "the `go118/` fixture is
  untouched" holds for the analyzer tasks.
- **Fix tasks (4b-1 to 4b-3)** add a case that only the new form reports to `current/gated.go`
  (`sprintfbytes`, `newval`) or `current/gated_test.go` (`benchloop`), **appended at the end of
  the file**, so the existing `newval: gated.go:7`, `sprintfbytes: gated.go:11` and
  `benchloop: gated_test.go:6` lines do not move. Each adds one expected line. Each copies the
  edited file **byte for byte** to `e2e/testdata/go118/`: `TestVersionGateWithPositiveControl`
  (`e2e/e2e_test.go:244-257`, Phase 1 D42(4)) requires the two copies to be identical. The added
  code must compile at go1.18 (no `new(expr)` syntax, no `b.Loop`, no `min`/`max`), and the gated
  rules stay silent there. For example, `benchloop`'s case is a benchmark whose `b.N` loop is
  followed by `_ = b.N`.
- **Upstream golden:** run with `-update`; the line count must stay 223 (§4).
- **Self-lint:** go-tricorder stays at 0 findings. The prototypes found no self-hit; any self-hit
  the builder finds is rewritten in go-tricorder's code in the same commit, never suppressed.
- **Helpers** (tasks 4a-2, 4a-3): analysistest probe tests per §5.0.

### 10.2 Churn measurement (D58, D149)
Phase 3 §11.2 applies unchanged: copies made once per run with `git archive` from the D58
commits, linted with the worktree's `bin/custom-gcl` and a fresh `GOLANGCI_LINT_CACHE`, counted
with
`jq '[.Issues[] | select(.FromLinter=="tricorder" and (.Text | startswith("<rule>: ")))] | length'`.
For the fix tasks the figure is the **delta** against the same count on `main`.

### 10.3 Done criteria (each slice)
Show each with real command output:
1. `task ci` passes on the merged result.
2. `go test ./analyzers/... ./internal/...` passes.
3. `go test -tags e2e -count=1 ./e2e` passes three times in a row, and
   `wc -l e2e/testdata/upstream/expected.txt` prints 223.
4. Every row §9.3 assigns to the slice has its new cells. After slice 4b,
   `grep -E '\| (GAP|PARTIAL) \| P4' RULES.md` prints nothing.
5. `bin/custom-gcl config verify -c config/golangci.yml` passes, and `task floor:check` passes.

## 11. `modern-go-guidelines` local deltas (D72)

Each slice's closing task writes its part into `docs/proposed/modern-go-guidelines.md`'s "Local
deltas" section. Nothing is copied to `~/.config/reference/` except on jacaudi's explicit yes, in a
later attended message (D72).

**4a-8 adds, after the existing bullets:**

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

**4b-7 adds:**

- **`sync.OnceFunc` / `OnceValue` / `OnceValues` (Go 1.21).** `oncefunc` reports a package-level
  or local `sync.Once` that guards one parameterless getter. Unlike `Once.Do`, the `Once*`
  functions re-panic on every call after the function panics. A `sync.Once` struct field is not
  reported: the replacement needs a func field set in a constructor, which breaks zero-value use.
  The rewrite of the package-level shape still leaves one package-level variable, which
  gochecknoglobals reports outside `cmd/` and tests.
- **`cmp.Or` (Go 1.22).** `cmpor` reports `if x == <zero> { x = d }` and chains of them. `cmp.Or`
  writes `x` even when it is already set, so it is reported only for locals, parameters and
  fields of local values; a package-level variable or a field reached through a pointer may be
  shared, and the extra write can race. An `error` accumulator is not a default and is not
  reported.
- **`slices.Collect` / `slices.Sorted` with `maps.Keys` (Go 1.23).** `sortedkeys` reports the
  append-keys loop, sorted or not. Both functions return nil for an empty map, where a
  `make(…)` seed gives an empty slice. A `[]K{}` seed is not reported, for the same reason as
  `append([]T{}, …)`.

**4b-7 also amends three existing bullets:**

- `b.Loop()` gains, at its end: "After the loop, `b.N` holds the total iteration count, so reading
  it there (for `b.ReportMetric`) is fine."
- `fmt.Appendf` gains, after "without a fix.": "`Appendf(nil, …)` returns nil, not an empty slice,
  when the output is empty."
- `new(expr)` becomes: "go-tricorder's `newval` reports `x := <constant>; ... &x`, and
  `x := <value>` immediately followed by the one statement that takes `&x`. It auto-fixes literal
  cases only."

## 12. Roadmap and documentation
- **Roadmap.** 4a's closing task marks its items done under "Phase 4" with the design and plan
  links. 4b's marks Phase 4 done and adds, at the end of the "Phase 4" section, a
  sub-list headed `Follow-ups (unscheduled):` listing: `clear(a[:])` for arrays; `newval`'s composite-literal and
  `var x T; &x` forms; and D132's fix candidates (`clear(m)` for non-NaN keys, `slices.Index`).
- **README.**
  - "The thirty tricorder rules" becomes "The thirty-six tricorder rules" after 4a and "The
    thirty-nine tricorder rules" after 4b.
  - Task 4a-8 adds `internal/exprident/` and `internal/stmtident/` to the layout list, each with a
    one-line description, as Phase 3 did.
- **Phase 1 design.** Task 4a-8 extends the D42(1) amendment note with D136 and its two packages.
  Task 4b-7 adds amendment notes to §6.7 (D143), §6.9 (D142) and §6.10 (D141), each one sentence
  pointing at this design's §7.

## 13. Risks

| Risk | Mitigation |
|---|---|
| A rule fires on a shape whose rewrite changes meaning | Every non-identical rewrite is named in the message (D135); declined shapes are listed in §2 and RULES.md; no fixes (D132) |
| Low yield on modern code makes the rules look like noise-free dead weight | Accepted: the corpora show the rules guard new code; the x/ modules and std show they find real cases. Each rule costs one package and no config |
| rangeint double-reports a three-clause `clearloop`/`sliceindex` loop | Accepted (D146): the two reports suggest compatible rewrites; following ours removes both |
| `oncefunc`'s package-level rewrite still trips gochecknoglobals | Stated in §6.2 and in §11's `oncefunc` delta; the rewrite still reduces the global count |
| The Phase 1 extensions flip existing tests | §7 names each flipped case; the fix tasks run first in 4b |
| The `status:` check reports "stale" on every run | Happens if `golangci-lint custom` builds with a different toolchain than `go env GOVERSION` names: when golangci-lint's `go` line (1.26.0 at v2.14.0) exceeds the host Go, `GOTOOLCHAIN=auto` downloads a newer one, and the binary never matches. Today the host (1.27.2) is newer, so it does not happen. The symptom is a rebuild on every `task` run; the fix then is to upgrade the host Go. §8 strips nothing from either version string, so a space or `X:` suffix does not cause it |

## 14. Run contract

To be agreed with jacaudi with this design. Copy it verbatim into both plan headers, replacing `<x>`
with the slice letter. Proposed (Phase 3 §14's contract, updated):

- **Integration:** (a) merge locally into `main` when green, then remove the worktree.
- **Base branch:** `main`. 4b forks from `main` after 4a has merged (D131).
- **Remote / forge:** none (`git remote get-url origin` prints "No such remote 'origin'"), so there
  is no push and no PR.
- **Ownership:** github.com/jacaudi/tricorder (the intended path) is owned by the user; moot for
  option (a).
- **Direct push to base branch:** never.
- **Branch / worktree:** `feat/go-tricorder-phase4<x>` at `.worktrees/feat/go-tricorder-phase4<x>`.
- **Sanctioned test command:** `task ci`.
- **Sanctioned environment:** host toolchain (Go 1.27.2, task 3.53.1, git 2.50.1). There is no
  `.devcontainer/`.
- **New dependencies:** none.
- **Outside the worktree:** read-only churn copies of stormglass, fleet-cli and diyddns, made in the
  session scratchpad from the D58 commits. Never write to those repos, and never run their tasks.
  `~/.config/reference/` and `~/.claude/` are never written; D72 needs jacaudi's yes before any copy
  to `~/.config/reference/`.
- **Network:** allowed for `golangci-lint custom`, module downloads and `govulncheck`.
- **Boundaries:** 8 h wall clock per run; dispatch cap 6 × tasks + 6; 2 h without a task
  completing.
- **Between slices:** each run ends with its handoff (the Rulings list and the D72 text diff).
  jacaudi starts the 4b session.
