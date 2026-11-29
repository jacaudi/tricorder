# go-tricorder Phase 5: upstream-catalogue gaps — Design

**Date:** 2026-10-16
**Status:** Approved 2026-10-16 together with its run contract; amended after slice 5a by the notes
below and by [`docs/designs/2026-10-16-go-tricorder-phase5a1-addendum.md`](2026-10-16-go-tricorder-phase5a1-addendum.md)
(D186–D189). Decisions D152–D185 were made with jacaudi in the brainstorming
session, or are settled defaults his approval of this design settles (§3 marks which). Phase 3's
rule holds for the slices this design specifies in full (5a, 5b): **every call is settled here,
before any plan executes.** A plan that meets a question this design does not answer has found a
design defect, not a ruling. Slices 5c–5g are settled to the level §8 states; each gets a design
addendum and its own design gate before its plan is written (D152).
**Builds on:** the Phase 1 design [`2026-09-27-go-tricorder-design.md`](2026-09-27-go-tricorder-design.md)
(D1–D42), the Phase 2 design [`2026-09-28-go-tricorder-phase2-design.md`](2026-09-28-go-tricorder-phase2-design.md)
(D43–D56), the Phase 3 design [`2026-09-28-go-tricorder-phase3-design.md`](2026-09-28-go-tricorder-phase3-design.md)
(D57–D130) and the Phase 4 design [`2026-10-14-go-tricorder-phase4-design.md`](2026-10-14-go-tricorder-phase4-design.md)
(D131–D151). Every earlier decision stands except where a row below says it amends one: D133 is
narrowed for reporting (D153), D50's UP-121 ruling is revived (D167), and `libpanic`'s and
`nogoinctor`'s private predicates move to `internal/` (D170).
**Roadmap:** [`docs/roadmap.md`](../roadmap.md), "Phase 5: Upstream-catalogue gaps", and the
"Validate at first use" row of "Standards-vs-canon conflicts still to pros/con".
**Evidence:** read-only recon on 2026-10-16 from `main` at `1528ab9`, kept in the session scratchpad
(not shipped, not needed by a plan):
- four type-checked go/packages and go/analysis probes, one per theme, run over the three D58
  corpora (stormglass `aef62c4`, fleet-cli `b06d236`, diyddns `0d476ac`), with tests, and
  cross-checked on x/tools v0.50.0 and golangci-lint v2.14.0;
- a baseline lint of the corpora at `main` (487 / 722 / 877 findings);
- two spikes that built `custom-gcl` from a throwaway copy with toy analyzers (§3 D169, D171).

Every churn figure below is a probe count, not a lint count; the builder measures the real figure
(§12.2). "sg/hc/dd" means stormglass / fleet-cli / diyddns.

## 1. Goal

go-tricorder is the enforcement layer for jacaudi's Go fleet (stormglass, fleet-cli, diyddns and the
repos after them): Go best practice plus go-standards, reported where agents and people read it.
Phase 5 closes the 82 RULES.md rows tagged `P5` (48 GAP, 34 PARTIAL; counted with
`grep -cE '\| (GAP|PARTIAL) \| P5' RULES.md`), including the named rules `typednilerr`,
`logandreturn`, `regexpinfunc` (now part of `mustcall`, D156) and `pkgdocfile`, and the Effective
Go gaps of `docs/research/effective-go-audit.md` §3b.

It also settles the go-standards §5.4 "validate at first use" conflict (D155), and fixes a
golangci-lint cache defect the facts spike found (D171).

**Exit (whole phase):** `grep -E '\| (GAP|PARTIAL) \| P5' RULES.md` prints nothing. Each P5 row is
ENFORCED, PARTIAL with its missing clause declined or deferred (Phase `—` or `P6`), or DECLINED, as
§4.1 assigns it.

**Exit (this design's slices):** slices 5a and 5b close the 25 rows §4.1 gives them, with 18 new
analyzers (§6, §7).

## 2. Non-goals

- **Auto-fixes.** No Phase 5 rule offers a `SuggestedFix` (D154).
- **Module-wide analysis.** Import-alias consistency across a module (UP-21's cross-package
  clause) needs whole-program state; it goes to Phase 6 (D168).
- **Formatter-owned layout.** UP-91 (closing braces) and UP-93's const/var/type grouping are
  declined (D163); `gofumpt` stays off (D50).
- **Editing a consumer repo.** The corpora are measured read-only (D58).
- **Publishing and fleet integration.** Unchanged roadmap items; publishing gates fleet
  integration, not Phase 5.
- **Reporting the cache defect upstream.** D171 works around golangci-lint's cache-salt defect
  locally. Filing it on golangci-lint is not part of this phase and needs jacaudi's explicit
  per-instance permission.
- **Never enabled, restated:** revive `string-format` (D54); `gofumpt`, `gci`, `funcorder`,
  `decorder`; revive `bare-return` (D37); ruleguard (D3, D51).

## 3. Decisions (continuing the log)

"jacaudi" marks a decision jacaudi made in this session. "Default" marks a settled default that his
approval of this design settles; each was stated to him as "my call" before this document was
written, unless the row says otherwise.

| # | Decision | Chosen | Why |
|---|---|---|---|
| D152 | Phase structure | **One design, seven slices run in sequence** (§4): 5a errors, 5b concurrency, 5c types and fmt, 5d tests, 5e naming, 5f imports and docs, 5g declarations and control flow. 5a and 5b are specified in full here. Each of 5c–5g gets a **design addendum** (`docs/designs/<date>-go-tricorder-phase5<x>-addendum.md`) with its own design gate and jacaudi's approval, written after the previous slice merges, against the merged `main`, before its plan. Each slice has its own plan, plan gate, worktree, run and local merge into `main` | jacaudi ("full detail for 5a and 5b with an addendum per later slice"; errors and concurrency first). The split into seven, not the six shown to jacaudi, is Default: naming (16 rows) and imports/docs (9 rows) are about 15 analyzers together, past the 8 h boundary at Phase 4b's ~35 min per task. Slice order is by runtime bugs caught (recon) |
| D153 | Reporting bar (narrows D133 for Phase 5) | A rule may report a heuristic shape that catches the bug class even when some hits are fine code. Each rule's section lists its **known false positives** and the suppression `//nolint:tricorder // <rule>: <why>`. D133 still binds what a message **suggests**: a suggested rewrite never changes behaviour unless the message names the difference (D135) | jacaudi (2026-10-16): "Staying silent is not what I want." Fleet enforcement favours catching the class; a justified nolint documents the exception where the code is |
| D154 | No auto-fixes | Every Phase 5 rule is report-only | Default (D132's reasons: golangci-lint `--fix` drops overlapping edits; several rewrites here change semantics) |
| D155 | go-standards §5.4 "validate at first use" | **Go canon.** Constructors that can fail return `(T, error)`. For compile-time or embedded inputs, call a `Must*` form from a package-level `var` initializer, `init`, `main.main`, another `Must*` function, or a test, so a bad input fails at startup and in `go test`. `Validate()` stays for expensive checks. 5a's closing task writes the amended §5.4 into `docs/proposed/go-standards.md` (§11); copying it to `~/.config/reference/` needs jacaudi's fresh yes (D72) | jacaudi (2026-10-16, "Proceed with recommendation", after pros/cons). go-standards already leans canon: §15.3 fail fast, §16 rejects lazy init, §5.4's own "never subtly wrong", §4.5 blesses `Must*`. Corpus cost of the lazy form: diyddns `internal/email/apprise.go:232` recovers a third-party library's first-use panic |
| D156 | `mustcall` (UP-19 + `regexpinfunc`) | One analyzer reports a `Must*` call outside D155's allowed places, and a constant-pattern `regexp` compile inside a function body (§6.5). It replaces the planned `regexpinfunc` | jacaudi (with D155). Both rows mean "fixed input, checked at the wrong time" |
| D157 | GS-39 `pkgdocfile` | No exemption for single-file packages: the package doc lives in `doc.go` (slice 5f) | jacaudi ("all rec", batch 1). Recon: 60 packages hit, 26 single-file |
| D158 | UP-28 command docs | A `package main` doc begins with the capitalized command name (Go Doc Comments, "Gofmt formats…"), not "Command X is…". 5f also fixes `docs/proposed/snippets/cmd/server/doc.go` | jacaudi ("all rec", batch 1) |
| D159 | SR-6 exit codes | **At least 0/1/2.** Extra documented codes are allowed (fleet-cli's 3 for BMC errors). The rule checks that `main` decodes the error once with `errors.As`/`errors.AsType`/`errors.Is` (§6.6) | jacaudi ("all rec", batch 1) |
| D160 | UP-11 plural package names | **DECLINED** | jacaudi ("all rec", batch 1). The standard library uses `bytes`, `strings`, `errors`, `slices`; go-tricorder's own `sortedkeys` would fail |
| D161 | UP-6 getters | Google's broad rule: no `Get` prefix on any function or method, exempting HTTP GET handlers and methods that satisfy an imported interface (slice 5e) | jacaudi ("all rec", batch 1). The narrow Effective Go shape finds 0 corpus hits; the broad one finds 1/2/14 |
| D162 | UP-43 in tests | Reported in `_test.go` files too | jacaudi ("all rec", batch 2). GD#test-error-semantics |
| D163 | UP-91, UP-93 | **Declined** (formatter-owned; `gofumpt` declined in D50). UP-98 (line-broken `if`, signatures, `case` lists) is kept for 5g | jacaudi ("all rec", batch 2) |
| D164 | UP-14, UP-15 | Only the precise clauses: a method name repeating its receiver type; basic-type suffix names (`nameString`). The param/result and named-type clauses are declined (slice 5e) | jacaudi ("all rec", batch 2). Recon: about 0 of 3 sampled hits were real; the param clause also conflicts with D121's `WithFoo(foo)` |
| D165 | UP-5 unexported initialisms | Google's table: `gRPCServer`, `iOSVersion` (slice 5e) | jacaudi ("all rec", batch 2). 0 corpus hits |
| D166 | UP-31 notes | `TODO(owner):`-style notes; a bare `TODO:`/`FIXME:` is reported (slice 5f) | jacaudi ("all rec", batch 2) |
| D167 | UP-121 subtest names (revives D50) | Subtest names without spaces, slashes or non-printing characters, and go-standards Appendix F fixed to match (slice 5d). About 350 corpus renames | Settled: D50 ("enforce plus the Appendix F fix", jacaudi "accept all") was superseded only by D54's revive race, which a tricorder analyzer does not have. Stated to jacaudi on 2026-10-16 as not reopened |
| D168 | Controller declines and deferrals | Declined: UP-58's generic clause (any type whose methods are all on `*T`); the strict "always `defer Unlock`" reading of UP-65; UP-115's "name the function" clause; UP-123's branching-bools clause. Deferred to Phase 6: UP-21's module-wide alias consistency | jacaudi ("all rec", batch 2, which listed them). Evidence: UP-58 generic 0 of 6 sampled hits were bugs; strict UP-65 11/1/12 hits, all idiomatic short sections; "name the function" has no static judgement; branching bools 0 hits |
| D169 | Facts and `Requires` | Allowed. `typednilerr` exports an object fact (§6.1). Slices 5c and 5e may require `printf.Analyzer` and read `printf.Result.Kind`; call-site rules there carry their own exported fact, because printf's `isWrapper` fact is unexported | Default, from two spikes against `custom-gcl` v2.14.0: object facts flow across packages and survive the persisted cache; `Requires: printf.Analyzer` works with govet's printf on or off, without duplicate govet findings (one shared analyzer pointer). `LoadModeTypesInfo` is enough for both |
| D170 | Shared helpers (amends D65, D136) | §5.0: `panicident.IsMust` (moved from `libpanic`), `exprident.Print` (moved from `cmpor`), `testident.Stops`, new `internal/ifaceident`, new `internal/ctorident` (moved from `nogoinctor`), and `typeident.ImplementsError` / `typeident.Nillable`. Each lands with its first consumer. The logger set stays private to `logandreturn` | Default; revised after gate S-logident (`libloglevel` needs only slog, so the logger set has one consumer). DRY tier A: the `Must*` name convention, message-text shortening, "stops a test", "satisfies an imported interface" and "is a library constructor" are each one convention with two consumers (the second for `ifaceident` arrives in 5e) |
| D171 | Lint cache freshness (task 5a-1) | `.taskfiles/go.yml` points `GOLANGCI_LINT_CACHE` at `bin/gcl-cache` for every task that runs `bin/custom-gcl`, and `gcl:build` deletes that directory after `golangci-lint custom` (§9) | Default. Facts spike S7–S9: `golangci-lint custom`'s version hash, which salts the lint cache, ignores every subdirectory (`pkg/commands/internal/dirhash.go:62` joins `go.mod` to the root, not the walked directory), so a rebuilt plugin served stale issues and stale facts from a warm cache. A repo-local cache keeps the clean from touching other projects' caches. e2e (`t.TempDir()`) and churn (fresh cache) are already safe. The symptom has been known since 2026-09-30, when self-lint proofs switched to a fresh `GOLANGCI_LINT_CACHE`; the spike found the cause, and this makes `task lint` itself trustworthy |
| D172 | Message form | Phase 3's form: `"<what is wrong>; <what to do> (<source>)"`, with the source a go-standards section or an upstream guide anchor. No rule-name prefix: golangci-lint adds `<rule>: ` itself | Default. Matches `libpanic`, `chandir`, `fatalloop`. Both spikes confirmed the prefix |
| D173 | Test files | Per rule, in each section's **Files** line. Default: `_test.go` files are checked. Not checked: `mustcall` (tests are an allowed place), `libloglevel` (§7 governs library code), `inband` | Default |
| D174 | Statuses | D67, D74 and D147 apply. A clause no static check can judge is noted, not counted (RULES.md status vocabulary) | Default |
| D175 | Churn corpora | D58 and D149 unchanged | Default |
| D176 | Overlap with enabled linters | Each section's **Interplay** names the enabled linter nearest to the rule and why the two do not double-report, checked against the baseline config and sources (revive v1.17.0, staticcheck v0.8.1, go-critic v0.15.0, x/tools v0.50.0) | Default |
| D177 | Rows decided now, closed in 5a | 5a's closing task writes the cells of rows whose outcome needs no analyzer: UP-11 and UP-91 → DECLINED; UP-93 stays PARTIAL with Phase `—`; and the three stale `P2` rows UP-23, UP-102, UP-112 get Phase `—` (their missing clauses were declined in Phase 2) | Default. Keeps RULES.md consistent with D160 and D163 from the first merge. Recon: UP-23/102/112 are PARTIAL with declined clauses, which D74 gives Phase `—` |
| D178 | `mustcall` and `gochecknoglobals` | `gochecknoglobals` (v0.2.2, no settings) allows only `regexp.MustCompile` at package level, so outside `cmd/` a hoisted `template.Must(...)` needs `//nolint:gochecknoglobals // built once at startup`. The amended go-standards §5.4 says so (§11); `mustcall`'s message does not, because under `cmd/` the config already excludes `gochecknoglobals` and nolintlint would then report the directive as unused (gate). A tricorder replacement for `gochecknoglobals` that knows `Must*` initializers is recorded as unscheduled | Default (stated to jacaudi with D155). diyddns `internal/email/templates.go` already carries 10 such `gochecknoglobals` findings |
| D179 | `libloglevel` scope | Reports `slog.Log`/`LogAttrs` and `(*slog.Logger).Log`/`LogAttrs` at a constant level ≥ Info outside package `main`. forbidigo's slog patterns stay. Folding them into `libloglevel` is unscheduled | Default. Moving forbidigo's patterns would change existing findings and golden lines outside this phase's scope |
| D180 | `lockdefer` reading of UP-65 | Lenient (§7.1): report a lock still held at a return, panic, goto or outward branch, or past the end of its statement list. Straight-line `Lock`…`Unlock` is not reported | jacaudi (D168 batch). Go canon uses it for short sections and to unlock before blocking; it found a real leak in golangci-lint `internal/go/cache/prog.go:206` |
| D181 | `ctxerr` shape (UP-55) | Report a ctx-taking function with no `error` result whose body reads `ctx.Err()`/`context.Cause` or calls a ctx-taking function that returns an error (§7.9); skip methods that satisfy an imported interface and test helpers that take a `testing.TB`-like parameter | Default; narrowed after gate S3/S4. The bare "ctx param, no error" shape is mostly accessors (`UserFrom(ctx)`). `ctx.Done()` alone is not reported: a `select { case <-ctx.Done(): return }` worker is what `golife` asks for, and its error has nowhere to go when started with `go` (diyddns `notify/worker.go:107`). A helper taking `t` fails through `t` |
| D184 | Self-lint exceptions | go-tricorder stays at 0 findings. Two self-hits are settled here: `errstrcmp`'s five calls on four lines (`tricorder_test.go:43`, `:65` ×2, `snippetenums_test.go:135`, `plugin/plugin_test.go:28`) test that an error **text** lists the valid rules, which is the contract, so each line gets `//nolint:tricorder // errstrcmp: the message text is the contract under test`; `inband`'s hit, `nogoinctor`'s `spawner` (`if !ok { return "" }`), is rewritten to return `(string, bool)` | Default (gate B2, S6). The `errstrcmp` message itself tells authors to suppress when the text is the contract; changing `tricorder.Select`'s and `plugin.New`'s errors to typed errors is a public API change outside a rule task |
| D185 | Unpredicted golden lines | An unpredicted new upstream golden line is suppressed in its fixture per Phase 3 §9.2's rules, with ` //nolint:tricorder // <rule>: incidental, not UP-<n> evidence`, listed in the task report, and the predicted count holds. A predicted evidence line that does not appear is a defect in the rule, fixed in the task | Default (gate S1; Phase 4 §9.1's rule, restored) |
| D182 | `nocopy` type list (UP-58) | `bytes.Buffer`, `bytes.Reader`, `strings.Builder`, `strings.Reader`, `bufio.Reader`, `bufio.Writer`, `bufio.Scanner`, `hash/maphash.Hash`, and structs or arrays holding one by value. Types `copylocks` covers are skipped | Default (D168's narrow form). `strings.Builder` panics when used after a copy; `bytes.Buffer` copies alias the buffer |
| D183 | Upstream evidence | §10.1 lists each new golden line; one fixture gains a planted case (`up065`), and three incidental lines are suppressed (§10.2) | Default. D66's rule |

## 4. Slices, rows and task order

### 4.1 Every P5 row

| Slice | Rows | Analyzers (rows) or outcome |
|---|---|---|
| **5a errors** (14) | SR-5, UP-38, UP-44, SR-15, EG-ER3, UP-43, UP-19, UP-49, SR-6, GS-27, UP-34, UP-41, UP-42, UP-40 | `typednilerr` (SR-5, UP-38), `logandreturn` (UP-44, SR-15), `errunwrap` (EG-ER3), `errstrcmp` (UP-43), `mustcall` (UP-19, SR-15), `mainexit` (UP-49, SR-6), `libloglevel` (GS-27), `errstring` (UP-34, UP-41, UP-42), `inband` (UP-40). SR-15's `nogoinctor` `Build()` clause is already enforced (`nogoinctor.go:41-46`) |
| **5b concurrency** (11) | UP-65, EG-FN4, UP-62, UP-61, GS-49, UP-58, EG-CC6b, UP-59, UP-57, UP-53, UP-55 | `lockdefer` (UP-65, EG-FN4), `gofatal` (UP-62), `golife` (UP-61, GS-49), `nocopy` (UP-58), `sigchan` (EG-CC6b), `refrecv` (UP-59), `mutexfield` (UP-57), `ctxtype` (UP-53), `ctxerr` (UP-55) |
| **5c types and fmt** (17) | EG-D19, UP-84, EG-D8, EG-D3, UP-85, UP-86, UP-90, UP-106, UP-107, UP-108, UP-110, UP-72, EG-B3, UP-78, UP-73, UP-81, UP-71 | §8.1 |
| **5d tests** (6) | UP-115, UP-116, UP-117, UP-120, UP-121, UP-123 | §8.2 |
| **5e naming** (16) | UP-1, UP-4, UP-5, UP-6, EG-N8, UP-7, EG-N10, UP-8, EG-N11, UP-11, UP-13, EG-N6, UP-14, UP-15, UP-17, UP-20 | §8.3; UP-11 DECLINED in 5a's closing task (D160, D177) |
| **5f imports and docs** (9) | UP-21, UP-22, UP-24, UP-28, UP-29, UP-30, UP-31, UP-33, GS-39 | §8.4 |
| **5g declarations and control flow** (9) | UP-87, UP-91, UP-93, UP-94, UP-95, UP-96, UP-97, UP-98, UP-100 | §8.5; UP-91 DECLINED and UP-93 Phase `—` in 5a's closing task (D163, D177) |

14 + 11 + 17 + 6 + 16 + 9 + 9 = 82.

### 4.2 Slice 5a — errors (11 tasks)

Each slice is one plan and one run. Tasks run serially (SDD), and every task ends with `task ci`
green and one commit (D73). Churn is the recon probe's figure (sg/hc/dd/go-tricorder). The probes counted
**production files only**, except `errstrcmp` (production plus tests); rules that also check
`_test.go` files will measure higher. The go-tricorder column is the self-lint count, with `→0` where
D184 settles it. The builder measures the real figures (§12.2). Golden is the upstream golden's line count after the task (§10.1).

| # | Task | Kind | Churn | Golden |
|---|---|---|---|---|
| 1 | Lint cache freshness (§9, D171) | tooling | — | 223 |
| 2 | `typednilerr` (§6.1), with `typeident.ImplementsError`/`Nillable` and `exprident.Print` (moves `cmpor`'s shortening) | new + refactor | 0/0/0/0 | 224 |
| 3 | `logandreturn` (§6.2) | new | 6/0/6/0 | 225 |
| 4 | `errunwrap` (§6.3) | new | 0/0/1/0 | 225 |
| 5 | `errstrcmp` (§6.4), with D184's four suppressions | new | 20/58/28/5→0 | 227 |
| 6 | `mustcall` (§6.5), with `panicident.IsMust` (moves `libpanic`'s `isMust`) | new + refactor | 39/3/3/0 | 228 |
| 7 | `mainexit` (§6.6) | new | 0/0/2/0 | 229 |
| 8 | `libloglevel` (§6.7) | new | 0/0/106/0 | 229 |
| 9 | `errstring` (§6.8) | new | 1/11/2/0 | 233 |
| 10 | `inband` (§6.9), with `nogoinctor`'s `spawner` rewritten (D184) | new + refactor | 0/0/1/1→0 | 235 |
| 11 | 5a closing: §11's go-standards text, D177's row cells, roadmap, README count (§13) | docs | — | 235 |

Tasks 2, 6 and 10 carry `Kind: refactor` for `analyzers/cmpor/cmpor.go`, `analyzers/libpanic/libpanic.go`
and `analyzers/nogoinctor/nogoinctor.go` respectively (D170, D184). Each A/B compares the file before
and after; behaviour is unchanged.

### 4.3 Slice 5b — concurrency (10 tasks)

| # | Task | Kind | Churn | Golden |
|---|---|---|---|---|
| 1 | `lockdefer` (§7.1), with the `up065` planted case | new | 0/0/0/0 | 236 |
| 2 | `gofatal` (§7.2), with `testident.Stops` | new | 0/0/0/0 | 237 |
| 3 | `golife` (§7.3), with `internal/ctorident` (moves `nogoinctor`'s `inScope`) | new + refactor | 1/0/0/0 | 238 |
| 4 | `nocopy` (§7.4) | new | 0/0/0/0 | 239 |
| 5 | `sigchan` (§7.5) | new | 1/0/0/0 | 239 |
| 6 | `refrecv` (§7.6) | new | 0/0/0/0 | 240 |
| 7 | `mutexfield` (§7.7) | new | 0/0/0/0 | 241 |
| 8 | `ctxtype` (§7.8) | new | 0/0/0/0 | 243 |
| 9 | `ctxerr` (§7.9), with `internal/ifaceident` | new | ≥14/3/26/0 | 244 |
| 10 | 5b closing: roadmap, README count (§13) | docs | — | 244 |

Task 3 carries `Kind: refactor` for `analyzers/nogoinctor/nogoinctor.go`. `ctxerr`'s churn is the
"swallows" count; the cancellation clause (§7.9 (a)) was not measured separately.

### 4.4 Later slices

5c–5g run in §4.1's order, each from its addendum (D152). §8 holds what is already settled for
them: analyzers, rows, decisions, recon evidence and open points the addendum must close.

## 5. Common points (5a, 5b)

These apply to every analyzer in §6 and §7 (Phase 1 §4.2, Phase 4 §5):
- The rule ID is `Analyzer.Name`; messages follow D172. `URL` is
  `https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-<name>`.
- Generated files are skipped via `scope.Files(pass, tests)`, with `tests` per the section's
  **Files** line (D173).
- No version gate: none of these rules suggests an API newer than go1.18, except `gofatal`, which
  matches `(*sync.WaitGroup).Go` by object and so is silent where it does not exist.
- analysistest uses the module-mode layout of `nogoinctor` and `oncefunc`: `testdata/a/` with its
  own `go.mod` (`module a`, `go 1.27`), run as
  `analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), A, "./...")`. A rule that needs
  an imported package adds a stub module and a `replace`: `golang.org/x/sync => ./xsync` as
  `nogoinctor/testdata/a` does; testify through
  `replace github.com/stretchr/testify => ../../../../internal/testident/testdata/testify` as
  `oncefunc/testdata/go121` does; cobra and zap as new stubs beside the test module.
- Types and objects are resolved through `go/types`, never by identifier text. Builtins are matched
  with `objident.Builtin`; package functions with `objident.PkgFunc`.
- Source text in a message is printed with `exprident.Print` (§5.0).
- "Reports at" is the `pass.Reportf` position. Upstream incidentals follow D66 and D185.
- No analyzer offers a fix (D154).

### 5.0 Shared helpers (D170)

Each helper lands with its first consumer, with an analysistest probe test in the same commit
(Phase 4 §5.0's pattern). A package whose purpose widens updates its `doc.go`, and the slice's closing
task updates the README layout line to match.

- **`typeident.ImplementsError(t types.Type) bool`** (task 5a-2): reports whether `t` or `*t`
  implements the predeclared `error` interface. **`typeident.Nillable(t types.Type) bool`**: whether
  `t`'s underlying type is a pointer, map, slice, channel or function (not an interface, not a type
  parameter).
- **`exprident.Print(e ast.Expr) string`** (task 5a-2): `types.ExprString(e)`, or `…` when that
  text is longer than 40 runes (`utf8.RuneCountInString`), exactly what `cmpor.go:283-286` does
  today with its `maxFold`. `cmpor` calls it; its messages do not change.
- **`panicident.IsMust(name string) bool`** (task 5a-6): `libpanic`'s `isMust`, moved and exported
  unchanged; `libpanic` calls it. `panicident`'s package doc gains "and the functions allowed to
  panic".
- **`testident.Stops(info *types.Info, call *ast.CallExpr) bool`** (task 5b-2): reports whether
  `call` stops the running test: a `testing` method named in the list `CanStop` already uses
  (`testident.go:98`; `FailNow`, `Fatal`, `Fatalf`, `SkipNow`, `Skip`, `Skipf`), via
  `testident.Method`; any function or method of testify's `require` package; or testify `assert`'s
  `FailNow`/`FailNowf` (function or `*assert.Assertions` method). The name list is shared, not
  copied. Unlike `StopsVia`, a `testing` method that only marks failure (`Error`, `Log`) is not a
  stop.
- **`internal/ctorident`** (task 5b-3; package doc: "Package ctorident recognizes library
  constructors, for the rules that police what they start"): `func Library(pkg *types.Package, fn
  *ast.FuncDecl) bool` is `nogoinctor`'s scope (`nogoinctor.go:41-47`): `pkg` is not `main`, and
  `fn` is `New` or matches `^[Nn]ew[A-Z0-9_]` with no receiver, or is a method named `Build`.
  `nogoinctor` calls it.
- **`internal/ifaceident`** (task 5b-9; package doc: "Package ifaceident decides whether a method
  satisfies an interface declared elsewhere"): `func Foreign(pkg *types.Package, fn *types.Func)
  bool` reports whether `fn` is a method whose name and signature (receiver excluded,
  `types.Identical`) match a method of an exported package-level interface type in a package `pkg`
  imports directly (`pkg.Imports()`). Interfaces embedded in those interfaces count. Slice 5e
  reuses it for `getter` and `canonmethod`.

## 6. Slice 5a: errors

### 6.1 `typednilerr` (SR-5, UP-38)

**Fact.** For every function declared in the package with a result of `Nillable` concrete type
that implements `error`, export the object fact `nonNil{Results []int}` naming each such result
index whose every `return` statement (in the function body, not nested literals) yields a
provably non-nil value for that index: `&T{…}`, `new(T)`, a call carrying `nonNil` for the
corresponding result, or a local variable whose every assignment in the function is one of those
and whose address is not taken; a declaration without an initializer (`var p *T`) counts as an
assignment of nil. Bare `return` with named results is not provably non-nil. The package's own
functions are resolved to a fixed point (iterate until no fact changes). Facts are computed over
every file in `pass.Files`, generated files included; only reporting is limited to `scope.Files`.
The fact
type has an exported field, a pointer receiver for `AFact`, and a `String()` (`nonNil[0]`) for
analysistest's `// want F:"nonNil[0]"` form.

- **Reports (conversion clause, SR-5)**: a value `x` whose static type is `Nillable`, implements
  `error`, and is not an interface, flowing into a destination of type `error`
  (`typeident.IsError`):
  1. `return x` where the corresponding result is `error`;
  2. `return f()` where `f`'s result `i` is such a type and the caller's result `i` is `error`;
  3. `err = x`, `var err error = x`, and `x` as an argument to a parameter of type `error`
     (including variadic `...error`).
- **Ignores:** `x` provably non-nil (the fact's definition, applied at the site); `x` an
  identifier inside the body of `if x != nil { … }` (or `x != nil && …`) with no assignment to
  `x` in that body before the site; the untyped `nil`; interface-typed `x`. "Provably non-nil" at
  the site uses the fact's definition, so `var p *T; …; return p` with no non-nil assignment is
  reported.
- **Reports (declaration clause, UP-38)**: an exported function, or an exported method of an
  exported type, whose **last** result is a non-interface type implementing `error`. A last result
  of another type (`(*E, bool)`) is not reported.
- **Files:** `_test.go` included.
- **Reports at:** the converted expression (conversion); the last result's type expression
  (declaration).
- **Message:**
  - conversion: `<x> has concrete type <T> and may be nil; a nil <T> stored in an error is a non-nil error, so err != nil is true; return a literal nil on the no-error path (Google style: returning errors)`;
  - declaration: `<F> returns the concrete error type <T>; return error, so a nil <T> can never become a non-nil error (Google style: returning errors)`.
- **Interplay:** staticcheck SA4023 (enabled) reports the comparison site when a callee *never*
  returns a nil interface; `typednilerr` reports the conversion site when it *may* be nil, and is
  silent when the fact proves non-nil. Fixture `tnfix` (spike): SA4023 caught 2 of 5 shapes; the
  three it missed (mixed nil/typed nil, `return H()`, `err := H(); return err`) are clauses 1–2
  here. ireturn's `allow: [error]` is the inverse concern and does not fire.
- **Known false positives:** a function that returns a typed nil only on a path the program never
  takes; suppress with `//nolint:tricorder // typednilerr: <why>`.
- **Evidence:** corpora 0/0/0 after the fact (4 raw diyddns hits in `internal/auth/hmac.go:107,114`
  and `session.go:82,90` are removed by `storeRejection` always returning `&rejection{}`); upstream
  `up038/up038.go:17`; incidental `up089/up089.go:12` (§10.2).

**Amended after slice 5a:** an unexported package-level variable of the package counts as
provably non-nil when every assignment to it in `pass.Files` is one of the non-nil forms and its
address is never taken (exported variables stay unproven), so diyddns's sentinels in
`internal/server/feed/hub.go:54-58` are not reported (slice 5a plan ruling 3). A declaration-clause
last result whose type is not `Nillable` gets the message without the nil clause:
`<F> returns the concrete error type <T>; return error (Google style: returning errors)` (ruling 12;
both in `d4ac3d7`).

### 6.2 `logandreturn` (UP-44, SR-15)

- **Logging calls** (private to this analyzer, D170): an expression statement whose call's callee
  (a function or method, resolved with `typeutil.Callee`) is declared in `log/slog`, `log`,
  `go.uber.org/zap`, `github.com/go-logr/logr`, `github.com/sirupsen/logrus`,
  `github.com/rs/zerolog`, `github.com/rs/zerolog/log` or `k8s.io/klog/v2`, and whose name does not
  start with `Fatal`, `Panic`, `Exit`, `New`, `Set`, `With` or `Default`. For a method chain
  (zerolog's `log.Error().Err(err).Msg("…")`) the outermost call is the logging call, and the
  arguments of every call in its receiver chain count as its arguments.
- **Reports**, all must hold, within one statement list (`stmtident.Lists`):
  1. Statement `i` is a logging call.
  2. One of its arguments mentions (`stmtident.Mentions`) a variable `e` whose type implements
     `error` (`typeident.ImplementsError`).
  3. A later statement `j > i` in the same list is a `return` with a result that **carries** `e`:
     the identifier `e`; a `fmt.Errorf` call with `e` among its arguments; an `errors.Join` call
     with `e` among its arguments; or a composite literal, or `&` of one, with `e` as an element or
     field value. `return err != nil` and `return errors.Is(err, X)` do not carry `e`.
  4. No statement between `i` and `j` assigns `e`.
- **Ignores:** a log and a return in different statement lists (a function-scope variant added a
  retry-loop false positive, stormglass `internal/backfill/backfill.go:429`, and nothing else);
  `testing` methods (`t.Log` is not a logger); `Fatal*`/`Panic*` calls.
- **Files:** `_test.go` included.
- **Reports at:** the logging call.
- **Message:** `<e> is logged here and returned on line <n>; handle an error once: return it with context and let the caller log it, or log it and stop returning it (Uber: handle errors once)`.
- **Interplay:** sloglint and forbidigo fire on some of the same lines for other reasons (attribute
  style, level policy); the messages differ and both stand. `libloglevel` (§6.7) may also report the
  same line's level; both stand.
- **Known false positives:** a deliberate audit log of an error that is also returned (diyddns
  `internal/server/service/bootstrap.go:288` "CRITICAL" logs).
- **Evidence:** 6/0/6, 12 of 12 read as true positives (stormglass `cmd/stormglass/backfill_cmd.go:230`,
  `internal/prometheus/server.go:115`; diyddns `internal/email/apprise.go:112`,
  `internal/server/service/grants.go:573`); upstream `up044/up044.go:13`.

### 6.3 `errunwrap` (EG-ER3)

- **Reports:** a named non-interface type `T` declared in the package where `T` or `*T` has a
  declared method `Error() string`, `T`'s underlying type is a struct with a field (named or
  embedded) of type `error`, `[]error`, or a type implementing `error`, and neither `T` nor `*T`
  has a method `Unwrap() error` or `Unwrap() []error`.
- **Ignores:** a field whose type is `T` or `*T` itself; non-struct error types.
- **Files:** `_test.go` included.
- **Reports at:** the type name.
- **Message:** `error type <T> holds a cause in field <f> but has no Unwrap method; add Unwrap() error (or []error) so errors.Is and errors.As reach it (Effective Go: errors)`.
- **Interplay:** errname (enabled) checks naming only.
- **Known false positives:** a deliberately opaque error that hides its cause.
- **Evidence:** 0/0/1 (diyddns `internal/server/feed/hub.go:38` `closeCause{Err error}`); fleet-cli's
  three error types with error fields all have `Unwrap`.

**Amended after slice 5a:** a method `Is(error) bool` or `As(any) bool` on `T` or `*T`, declared or
promoted, counts as reaching the cause like `Unwrap`, because `errors.Is` and `errors.As` call
them (slice 5a final review, `40815a9`).

### 6.4 `errstrcmp` (UP-43)

- **Reports** a call `x.Error()`, where the static type of `x` implements `error` and the selected
  method is that type's `Error() string` (any such method, not only calls through the `error`
  interface), used as:
  1. an operand of `==` or `!=`;
  2. a `switch` tag;
  3. the first argument of `strings.Contains`, `ContainsAny`, `HasPrefix`, `HasSuffix`,
     `EqualFold`, `Index` or `Compare`;

  directly, through `strings.ToLower`, `ToUpper` or `TrimSpace`, or through one local variable
  declared with `:=` from such an expression and never reassigned. Also testify's
  `assert`/`require` `EqualError` and `ErrorContains` (function or `*Assertions` method).
- **Ignores:** `Error()` calls inside a method named `Error`, `String` or `Format`; uses that build
  text (`strings.TrimPrefix(err.Error(), …)`).
- **Files:** `_test.go` included (D162).
- **Reports at:** the `x.Error()` call (the testify call for the testify clause).
- **Message:** `error compared by its text; compare with errors.Is or errors.As against a sentinel or error type, which survives rewording (Google style: error structure). If the text is the contract under test, suppress with a reason`.
- **Interplay:** errorlint `comparison` (enabled) covers `err == ErrX` only.
- **Known false positives:** classifying a third-party SDK's untyped errors (fleet-cli
  `internal/forgejo/client.go:106`); tests whose subject is the message text, including
  go-tricorder's own five (D184).
- **Evidence:** production 0/3/0, tests 20/55/28; go-tricorder 5 calls on 4 lines, suppressed
  (D184); upstream `up043/up043.go:8`, `:13`.

**Amended after slice 5a:** the slice 5a.1 addendum §4.2 (D187) replaces Reports clause 3 and the
testify clause: either argument of `EqualFold` and `Compare` is checked, and testify's
`EqualErrorf` and `ErrorContainsf` are matched like `EqualError` and `ErrorContains`.

### 6.5 `mustcall` (UP-19, SR-15; D155, D156, D178)

- **Reports**, in a non-test file, a call inside a function body whose outermost enclosing
  function is a `FuncDecl` other than `init` (no receiver), `main` in package `main`, or a function
  for which `panicident.IsMust` holds, when either:
  1. **Must call:** the callee (function or method) satisfies `panicident.IsMust`; or
  2. **Regexp compile:** the callee is `regexp.MustCompile`, `MustCompilePOSIX`, `Compile` or
     `CompilePOSIX` and every argument is a constant.

  A call matching both (`regexp.MustCompile("x")`) gets the regexp message.
- **Fixed-input test** (picks the message for clause 1). An argument is **fixed** when it is:
  - a constant expression;
  - a package-level variable declared with a `//go:embed` directive;
  - a call to a function or method declared in `text/template` or `html/template` (including a
    method chain such as `template.New(c).Funcs(m).Parse(c)` or `template.ParseFS(fs, c)`) whose
    arguments, and whose receiver chain's arguments, are all fixed; a `template.FuncMap`
    composite literal whose values are package-level functions is fixed.

  The input is fixed when every argument is fixed. Anything else is runtime input, including any
  other call (`uuid.NewV7()`, `time.Now()`, `os.Getenv("X")`) and any other package-level variable
  (one that `main` or flag parsing may set after initialization).
- **Ignores:** calls inside function literals that sit in a package-level `var` initializer (no
  enclosing `FuncDecl`, D85); every `_test.go` file.
- **Reports at:** the call.
- **Message:**
  - fixed input: `<call> runs inside <F> on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test (Google style: Must functions)`;
  - fixed-input regexp: `<call> compiles a constant pattern on every call to <F>; compile it once in a package-level var (Google style: Must functions)`;
  - runtime input: `<call> can panic at run time inside <F>; call the error-returning form and return the error (Google style: Must functions)`.

  The runtime message never suggests hoisting: moving `uuid.Must(uuid.NewV7())` to a package
  variable would give every row the same ID.
- **Interplay:** `libpanic` reports a panicking function not named `Must*`; `mustcall` reports
  where `Must*` is called. `gochecknoglobals` and the hoist: D178.
- **Known false positives:** prometheus `MustNewConstMetric` inside `Collect` (the library's own
  idiom); a constructor called once from `main`.
- **Evidence:** 39/3/3: stormglass `internal/postgres/writer.go:635` `uuid.Must(uuid.NewV7())` ×15 on
  the write path, `internal/tempestudp/report.go:125` `MustNewConstMetric` ×22; fleet-cli
  `internal/index/classifier.go:242, 261, 267` (constant regexps compiled per call); diyddns
  `internal/server/webui/webui.go:158, 162` (`template.Must(template.ParseFS(embedFS, …))`, fixed
  input). Upstream `up019/up019.go:25` (runtime input: `MustParse(s)`).

**Amended after slice 5a:** the slice 5a.1 addendum §4.1 (D186) replaces the fixed-input message
with three, picked in order: a file read (a `ParseFiles` or `ParseGlob` in the chain), a compiled-in
template (a `text/template` or `html/template` `Must`), and any other `Must*`. The regexp and
runtime-input messages are unchanged. The Evidence's diyddns `webui.go:158, 162` are runtime input
(slice 5a plan ruling 31), not fixed input.

### 6.6 `mainexit` (UP-49, SR-6; D159)

- **Exit calls:** `os.Exit`, `syscall.Exit`, `log.Fatal`/`Fatalf`/`Fatalln`, `(*log.Logger).Fatal*`,
  and `cobra.CheckErr`.
- **Reports (exit once, UP-49):** in package `main`, every exit call in `func main` after the first
  in source order, function literals inside `main` included.
- **Reports (decode once, SR-6):** in a package `main` that imports `github.com/spf13/cobra`, an
  `os.Exit` call in `main`, or in a same-package function `main` calls directly, when all hold:
  1. `main` or that function calls `Execute`, `ExecuteC` or `ExecuteContext` on a `*cobra.Command`;
  2. no **decoder** calls `errors.Is`, `errors.As` or `errors.AsType`, where the decoders are `main`,
     that function, and every same-package function called anywhere inside an `os.Exit` argument
     in either (so `os.Exit(exitCode(err))` with a same-package `exitCode` that switches with
     `errors.As` is compliant);
  3. no `os.Exit` argument in either contains a call to a function of another package (its
     decoding can't be seen; fleet-cli's `os.Exit(cli.Execute())` is skipped).
- **Ignores:** exit calls outside `main` (revive `deep-exit` reports them); codes above 2 (D159).
- **Files:** `_test.go` excluded (package `main` tests do not run `main`).
- **Reports at:** the exit call.
- **Message:**
  - exit once: `main exits in <n> places; exit once: have run() return an error and call os.Exit at the end of main (Uber: exit once)`;
  - decode once: `every Execute error exits with the same code; decode it once with errors.As or errors.Is so usage errors exit 2 (go-standards §6.3)`.
- **Interplay:** revive `deep-exit` reports exits outside `main`/`init`; `mainexit` reports
  inside `main` only, so the two never share a line.
- **Evidence:** exit once 0/0/0; decode once 0/0/2 (diyddns `cmd/diyddns-server/main.go:29`
  `os.Exit(1)`; `cmd/diyddns-client/main.go:12` `os.Exit(run())` where `run` returns constants);
  upstream `up049/cmd/up049/main.go:14`.

**Amended after slice 5a:** decode-once checks condition 1's `Execute` across the whole decoder
set, not only in `main` or the exiting function (slice 5a plan ruling 33, `7067cf4`). For an
`os.Exit` in `main` the unit is `main` plus every same-package function `main` calls directly, so
the canonical `main` that calls `run()`, which calls `Execute`, and then `os.Exit(1)` is reported;
an `os.Exit` in a callee keeps the unit `main` plus that callee (slice 5a final review, `05af689`).

### 6.7 `libloglevel` (GS-27; D179)

- **Reports:** in a non-test file of a package not named `main`, whose file path has no `cmd`
  directory segment (forbidigo's `(^|/)cmd/` exclusion, tested on the slash-separated path), a
  call of `slog.Log`, `slog.LogAttrs`, `(*slog.Logger).Log` or `(*slog.Logger).LogAttrs` (matched by
  object) whose level argument is a constant expression with value ≥ `slog.LevelInfo`.
- **Ignores:** a non-constant level; `Debug` levels; package `main`; files under a `cmd/` directory
  (the same boundary forbidigo uses for GS-27, so Cobra's `cmd/root.go` in package `cmd` is treated
  alike by both).
- **Files:** `_test.go` excluded (D173).
- **Reports at:** the call.
- **Message:** `library code logs at <level> via <call>; return the error, or log at Debug, and let the caller decide (go-standards §7)`, with `<level>` printed as `Info`, `Warn`, `Error`, or the number.
- **Interplay:** forbidigo's patterns (enabled) match `slog.Info/Warn/Error(Context)` by name and
  exclude the `cmd/` path; `libloglevel` covers `Log`/`LogAttrs`, which forbidigo cannot see, with
  the same `cmd/` boundary plus package `main`.
- **Evidence:** 0/0/106 (diyddns, 37 files: 14 Info, 54 Warn, 38 Error; e.g.
  `internal/server/server.go:188`). Accepted churn: these are §7 violations.

**Amended after slice 5a:** the `cmd` boundary is the package's import path below its module path
(`pass.Pkg.Path()` without `pass.Module.Path` and its `/`; the whole import path when
`pass.Module` is nil), not the absolute file path, which silenced every package of a checkout under
any directory named `cmd`. forbidigo applies `(^|/)cmd/` to paths relative to `go.mod`, so the
boundary is the same (slice 5a plan ruling 37, `42f78d3`).

### 6.8 `errstring` (UP-34, UP-41, UP-42)

Calls `errors.New(c)` and `fmt.Errorf(c, …)` whose format `c` is a constant string.

**Operands.** A small scanner in the analyzer walks `c` as `fmt` does: each verb takes the next
operand; `*` for width or precision takes one operand; an explicit index `%[n]` sets the next
operand to `n`; `%%` takes none. A format the scanner cannot parse, or one whose verb count does not
match the operands, is skipped for clauses 2 and 3.

- **Reports**, each a separate diagnostic:
  1. **Trailing `?` (UP-34):** `c` ends in `?`.
  2. **Filler (UP-41):** a `fmt.Errorf` that wraps (`c` has `%w`, or `%v` whose operand
     implements `error`) and whose `c`, after leading spaces and case-insensitively, starts with
     `failed to `, `failed `, `error `, `error:`, `err:`, `unable to ` or `could not `.
  3. **`%w` placement (UP-42):** a `fmt.Errorf` with a `%w` whose operand is not a package-level
     variable and that is not the last verb ending `c` (trailing spaces ignored). With several such
     `%w`, each one before the final position is reported once, in one diagnostic for the call.
- **Ignores:** `.`, `:`, `!` and newline endings (revive `error-strings` and ST1005 own them);
  closing `)` or `"`; a `%w` whose operand is a package-level error variable (the sentinel-category
  exception, GB#sentinel-error-placement).
- **Files:** `_test.go` included.
- **Reports at:** the call.
- **Message:**
  - trailing `?`: `error string ends with "?"; error strings end without punctuation, since they are wrapped into longer messages (Go code review comments: error strings)`;
  - filler: `error wrap starts with "<filler>"; say what was being done ("load config: %w"), since every layer would otherwise repeat "failed to" (Uber: error wrapping)`;
  - placement: `%w is not at the end of the format; put the cause last ("<context>: %w") so the chain reads outer to inner (Google best practices: placement of %w)`.
- **Evidence:** 1/11/2 (fleet-cli `internal/backup/destination.go:58` `?`; stormglass
  `internal/postgres/schema.go:28` "failed to"; fleet-cli `internal/bmc/hosts.go:100` `%w` first; 30
  sentinel-first formats correctly exempt). Upstream `up034/up034.go:21`, `up041/up041.go:9, 17`,
  `up042/up042.go:15`.

### 6.9 `inband` (UP-40)

- **Reports:** in a function (declaration or literal) with **exactly one result**, of integer or
  string type, a `return` whose result is the constant `-1` (integer) or `""` (string), as a
  top-level statement of the body of an `if` whose whole condition is exactly `e != nil` (`e`
  implementing `error`) or exactly `!ok` (`ok` a boolean variable).
- **Ignores:** functions with more than one result (`return "", nil` is not in band); compound
  conditions (`!ok || …`); comparator-shaped functions (two parameters of identical type and one
  `int` result); any other returned value.
- **Files:** `_test.go` excluded (D173).
- **Reports at:** the `return`.
- **Message:** `returns <-1|""> to signal failure in band; add an error or ok result so callers can't mistake it for a value (Google style: in-band errors)`.
- **Evidence:** 0/0/1 (diyddns `internal/server/notify/worker.go:246`); go-tricorder 1
  (`nogoinctor.go:68-70`, `spawner`'s `if !ok { return "" }`), rewritten to return
  `(string, bool)` in the same task (D184); upstream `up040/up040.go:13, 22`.

## 7. Slice 5b: concurrency

### 7.1 `lockdefer` (UP-65, EG-FN4; D180)

- **Lock statements:** an expression statement `x.Lock()` or `x.RLock()` whose method is
  `(*sync.Mutex).Lock`, `(*sync.RWMutex).Lock`/`RLock`, or `sync.Locker.Lock`, where `x` is
  `exprident.Pure` (a lock reached through a call is skipped: its unlock can't be matched). Its
  **unlock** is `Unlock` (for `Lock`) or `RUnlock` (for `RLock`) on a receiver `exprident.Same` as
  `x`.
- **Exits:** a `return`, `goto`, `panic(…)` call, or `break`/`continue` whose target is outside the
  range being checked, nested anywhere except function literals, that is not preceded by an
  unlock in its own innermost statement list.
- **Satisfied** when a later statement in the same list (`stmtident.Lists`) is `defer x.Unlock()`
  or `defer func() { … x.Unlock() … }()` and no exit lies between the lock and that `defer`.
- **Reports**, otherwise, one diagnostic per lock, the first that applies:
  1. **held at an exit:** an exit lies between the lock and the first later unlock (or `defer`) in
     the list; the first such exit is named.
  2. **held past the list:** no later statement in the same list is the unlock (an expression
     statement) or its `defer`, and none is an `if`/`else` chain ending in `else`, or a `switch`
     with `default`, whose every branch has the unlock as a top-level statement.
- **In a loop:** when the lock statement's innermost enclosing loop (`for` or `range`, not crossing
  a function literal) is inside the same function, the advice changes (below): a `defer` there
  would hold every iteration's lock until the function returns and deadlock the next iteration.
- **Ignores:** straight-line lock … unlock with no exit between (D180).
- **Files:** `_test.go` included.
- **Reports at:** the lock call.
- **Message:**
  - exit: `<x>.<Lock> is still held at the <return|panic|goto|break|continue> on line <n>; call defer <x>.<Unlock>() right after it (a deferred unlock runs when the function returns, not where the unlock is now, and also on panic) (Uber: defer to clean up)`;
  - past the list: `<x>.<Lock> has no matching <Unlock> in this block; call defer <x>.<Unlock>() right after it (a deferred unlock runs when the function returns, not where the unlock is now, and also on panic) (Uber: defer to clean up)`;
  - either, in a loop: the advice `call defer … right after it (…)` becomes `move the locked section into a function or closure that calls defer <x>.<Unlock>() (a defer directly in the loop would hold the lock until the function returns)`.
- **Interplay:** gocritic `badLock` (enabled) reports `Lock(); Unlock()` back to back and
  mismatched R/Unlock; no overlap.
- **Known false positives:** a lock handed to another function to release; hand-over-hand
  unlocking not shaped as an `if`/`else` or `switch`.
- **Evidence:** 0/0/0; golangci-lint v2.14.0 `internal/go/cache/prog.go:206` (a real leak: returns
  `errCacheprogClosed` holding `c.mu`). Upstream: the planted `Pop` case (§10.1).

**Amended by Phase 7d (E3; plan rulings 5 and 6 reversed):** a `select` with at least one clause,
every clause of which has the unlock as a top-level statement, ends the checked range like an
`if`/`else` or `switch` (exactly one clause runs); a labeled `Lock` is a lock statement. A re-`Lock`
that restores a lock taken outside its list (the list's first unlock or lock of the receiver is an
unlock: unlock before blocking, then lock again, as `sync/cond.go:70-72`) is not checked on its
own. Ownership replaces ruling 3's "any earlier unlock": in a statement list holding the exit, the
nearest earlier unlock or re-`Lock` decides; an unlock releases the lock, a re-`Lock` checked on its
own owns the exit, and a restoring re-`Lock` leaves the outer lock owning it (`Unlock; <-ch; Lock;
if … { return }` is reported at the outer `Lock`). Ruling 31's unlock-before-blocking false
positive is gone.

**Amended by Phase 7d (E4):** the exits also include `runtime.Goexit` and a call for which
`testident.Stops` holds (`t.Fatal`, `t.FailNow`, testify's `require`), named by the call
(`still held at the t.Fatalf on line <n>`): Goexit "runs all deferred calls before terminating the
goroutine" (`runtime/panic.go:672-673`), so only a deferred unlock runs (`runtime/crash_test.go:143`,
a package-level lock held after `t.Fatalf`, is a real latent hang). `os.Exit` and `log.Fatal` stay
out: they run no deferred call.

### 7.2 `gofatal` (UP-62)

- **Reports:** a call for which `testident.Stops` holds, directly in the body (not nested function
  literals) of a function literal passed as the argument of `(*sync.WaitGroup).Go`,
  `(*golang.org/x/sync/errgroup.Group).Go` or `TryGo`.
- **Ignores:** `go` statements (govet `testinggoroutine` and SA2002 report them); `t.Error*`,
  `t.Log*`.
- **Files:** all files, `_test.go` included.
- **Reports at:** the stopping call.
- **Message:** `<call> inside a <wg.Go|errgroup.Go> goroutine does not stop the test; it ends only this goroutine; record the failure with t.Error and return, or send the error back to the test goroutine (Google best practices: don't call t.Fatal from separate goroutines)`.
- **Interplay:** govet `testinggoroutine` and SA2002 see only `go` statements (x/tools v0.50.0;
  staticcheck v0.8.1 `sa2002.go`; spike fixture: vet silent on `wg.Go`). revive
  `forbidden-call-in-wg-go` is not enabled (parked, §13).
- **Evidence:** 0/0/0; upstream `up062/up062_test.go:24`.

### 7.3 `golife` (UP-61, GS-49)

- **Reports:** a `go` statement, except one `nogoinctor` reports (a non-test file, directly in the
  body of a function `ctorident.Library` matches, not inside a function literal), whose goroutine
  has no way to stop or be waited for: the function literal's body (or, for `go f(…)` / `go
  x.m(…)`, the body of `f`/`m` when declared in this package) and the call's arguments mention
  none of: a value of type `context.Context`; a channel-typed value or a `select` statement;
  `sync.WaitGroup`/`*sync.WaitGroup`; `*errgroup.Group`; `*sync.Cond`. A callee from another
  package is judged by its arguments alone.
- **Ignores:** goroutines `nogoinctor` reports; `wg.Go`/`errgroup.Go` (they provide the wait). A
  `go` inside a function literal inside `NewX`, and a `go` in a `NewX` declared in a `_test.go`
  file, are judged by `golife`, because `nogoinctor` skips both.
- **Files:** `_test.go` included.
- **Reports at:** the `go` keyword.
- **Message:** `goroutine has no way to stop or be waited for; pass it a context.Context or a done channel, and wait for it with sync.WaitGroup or errgroup (go-standards §13)`. When the goroutine's body is an unconditional `for` with no `return` or `break`, the message starts `goroutine loops forever with no exit;`.
- **Interplay:** `nogoinctor` keeps constructors; goleak (go-standards §8.6) catches leaks at run
  time. UP-61's "prefer synchronous APIs" clause is not static (noted, not counted).
- **Known false positives:** a goroutine whose callee in another package closes a channel the
  caller waits on through a method.
- **Evidence:** 1/0/0 (stormglass `cmd/stormglass/main.go:694`, `go func(){ srv.ListenAndServe() }()`
  never waited on); upstream `up061/up061.go:8`; incidental `up060/up060.go:7` (§10.2).

### 7.4 `nocopy` (UP-58; D182)

- **Hazard types:** D182's list, and any struct or array type holding one by value (recursively).
- **Reports** a copy of an existing value of a hazard type:
  1. the right-hand side of `=`, `:=` or a `var` initializer, when it is an identifier, a selector,
     an index expression or a dereference (`c := *b`);
  2. such an expression passed as a call argument to a value parameter;
  3. a `range` value variable over a slice, array or map of a hazard type;
  4. a function or method parameter, or value receiver, declared with a hazard type.
- **Ignores:** `return x`; composite literals and call results (no existing value); types holding
  a `sync.Locker` or `noCopy` (govet `copylocks`, enabled, reports them).
- **Files:** `_test.go` included.
- **Reports at:** the copied expression (1–3); the parameter (4).
- **Message:** `<expr> copies a <T>, whose methods use a pointer receiver; the copy shares or corrupts its buffer (a copied strings.Builder panics on use); use a pointer (Go code review comments: copying)`.
- **Evidence:** 0/0/0; upstream `up058/up058.go:30` (`c := *b`, `bytes.Buffer`).

**Amended by Phase 7d (E5; plan ruling 18 reversed):** item 2 covers interface parameters too
(`m.Store(k, *b)`, `context.WithValue(ctx, k, *b)`), as govet `copylocks` checks every argument,
except the interface operands of a call `printident.Split` classifies as a print call
(`fmt.Println(*b)`): fmt only reads the copy, and `ptrstringer` owns printing (D176). `nocopy`
requires `printf.Analyzer` (D169).

**Amended by Phase 7d (E6):** item 3 also covers a range over a type parameter whose constraint's
type terms are all slices, arrays or maps (`func each[S ~[]bytes.Buffer](s S)`): a type
parameter's underlying type is its constraint interface (`go/types/typeparam.go:95-96`), so the
terms are walked; an embedded interface term is not one, and a range-function term
(`~func(func(int, bytes.Buffer) bool)`) stays out, as a plain range function does.

### 7.5 `sigchan` (EG-CC6b)

- **Reports** a channel object, a local variable, an unexported package-level variable or an
  unexported struct field, of type `chan bool` (any direction) where, across the package:
  1. every send is `ch <- true` or `ch <- false` (a constant);
  2. every receive discards its value: `<-ch` as a statement, `_ = <-ch`, `case <-ch:` with no
     assignment, or `for range ch` with no variables;
  3. the object is never passed as an argument, assigned to another variable, returned or stored,
     except where it is created with `make`.

  `close(ch)` is allowed.
- **Ignores:** exported objects; channels that escape (condition 3).
- **Files:** `_test.go` included.
- **Reports at:** the object's declaration.
- **Message:** `chan bool <name> only signals: its values are never read; use chan struct{} and send struct{}{}; or close it to wake every receiver (a later send then panics); or a context.Context for cancellation (go-standards §13; Effective Go: channels)`.
- **Evidence:** 1/0/0 (stormglass `internal/prometheus/writer.go:33` `more chan bool`); x/tools 3,
  all true positives (`buildutil/allpackages.go:77`, `loader/util.go:22`, `cmd/stress/stress.go:98`).

### 7.6 `refrecv` (UP-59)

- **Reports:** a method with receiver `*T` where `T`'s underlying type is a map, channel or
  function, and no method of `T` in the package assigns through its receiver (`*r = …`, including
  in a multi-assignment). Once per type, at the first such method in source order.
- **Ignores:** slices (`append` needs the pointer); types whose methods reassign `*r` (lazy
  initialization, decoders: x/tools `structtag` `namesSeen`).
- **Files:** `_test.go` included.
- **Reports at:** the receiver.
- **Message:** `<T> is a <map|chan|func> type; its methods don't need a pointer receiver, because the value already refers to shared data; use a value receiver (Go code review comments: receiver type)`.
- **Interplay:** recvcheck (enabled) reports mixed receivers; gocritic `ptrToRefParam` checks
  parameters, not receivers.
- **Evidence:** 0/0/0; upstream `up059/up059.go:25`.

### 7.7 `mutexfield` (UP-57)

- **Reports:** a named struct field (not embedded) of type `*sync.Mutex` or `*sync.RWMutex`.
- **Files:** `_test.go` included.
- **Reports at:** the field name.
- **Message:** `field <f> is a <*sync.Mutex>; use a value (sync.Mutex), whose zero value is ready, and pass the struct by pointer (Uber: zero-value mutexes are valid)`.
- **Interplay:** embeddedstructfieldcheck `forbid-mutex` and gocritic `exposedSyncMutex` (enabled)
  cover embedded mutexes only.
- **Known false positives:** a lock deliberately shared between structs.
- **Evidence:** 0/0/0; upstream `up057/up057.go:19`.

### 7.8 `ctxtype` (UP-53)

- **Reports:**
  1. **Interface:** a named interface type declared in the package, other than
     `context.Context` itself, that embeds `context.Context` or whose method set includes all of
     `context.Context`'s methods.
  2. **Parameter:** a parameter of a function, method or function literal (receivers excluded)
     whose type, after removing one pointer, is a named type declared in this package, is not
     `context.Context`, is not a type parameter, and whose type or pointer implements
     `context.Context`. Interface and struct types both count: containedctx reports a struct's
     declaration, `ctxtype` its use in a signature.
- **Ignores:** receivers (`func (r RequestContext) User()` at `up053/up053.go:20` is not reported);
  types declared in other packages (framework-forced signatures such as `*gin.Context`).
- **Files:** `_test.go` included.
- **Reports at:** the type name (1); the parameter (2).
- **Message:**
  - interface: `interface <I> includes context.Context; pass a context.Context and carry the extra values as explicit parameters (Google style: custom contexts)`;
  - parameter: `parameter <p> has the custom context type <T>; take ctx context.Context instead (Google style: custom contexts)`.
- **Evidence:** 0/0/0; upstream `up053/up053.go:7, 23`.

### 7.9 `ctxerr` (UP-55; D181)

- **Reports:** a function declaration with a parameter of type `context.Context` and no result of
  type `error`, whose body (not nested function literals) either:
  1. **drops cancellation:** calls `Err` on a `context.Context` value, or `context.Cause`
     (`Done` alone is not enough: a `select { case <-ctx.Done(): return }` worker is the shape
     `golife` asks for, D181); or
  2. **swallows:** calls a function or method that takes a `context.Context` argument and returns
     `error` as its last result.
- **Ignores:** methods for which `ifaceident.Foreign` holds (`slog.Handler.Enabled`); functions
  with a parameter whose type satisfies `testident.CanStop` (test helpers fail through `t`;
  `up051/up051_test.go:14`'s `helper(t, ctx)` is not reported); functions using the context only as
  a value bag (`ctx.Value`) or passing it to a logger.
- **Files:** `_test.go` included.
- **Reports at:** the function name.
- **Message:**
  - cancellation: `<F> reads ctx.Err() but returns no error, so the caller can't tell a cancelled run from a finished one; return the error (Google style: returning errors)`;
  - swallows: `<F> takes a context and calls <G>, which can fail, but returns no error; return the error (Google style: returning errors)`.
- **Known false positives:** deliberate best-effort functions that log and drop (stormglass
  `internal/sqlite/writer.go:721`, diyddns `pruner.go:155`).
- **Evidence:** swallows 14/3/26 (fleet-cli `internal/bmc/client.go:246` turns the error into a
  `bool`); cancellation clause not measured (the gate's rough syntactic count for the wider
  `Done`-or-`Err` reading was 1/1/9). Upstream `up055/up055.go:7` (`ctx.Err()`); incidental
  `up050/up050.go:20` (§10.2).

**Amended by Phase 7d (E8; amends D181 under go-standards §13):** D181's "its error has nowhere to
go when started with `go`" is superseded: §13 prescribes `errgroup` for goroutines whose work can
fail, and errgroup's `Wait` returns the error. Both messages keep reporting such a function; when
the package's non-test code references it at least once and only ever as the function a `go`
statement starts (`objident.GoOnly`), the advice `return the error (…)` becomes `return the error
and start <F> with Go on a zero-value errgroup.Group, whose Wait blocks until it returns, then
returns its error (Google style: returning errors; go-standards §13)`. The zero value does not
cancel on error, so the rewrite changes only the waiting, which the message names (D133/D135). Zero
references (an exported function started from another package, diyddns `RetryLoop`) keep the plain
advice. The goroutine-entry known false positive is dropped from the Doc.

## 8. Later slices (5c–5g): what is settled

Each addendum (D152) writes §6's per-rule shape for its slice, re-measures churn, lists its golden
lines and incidentals, and closes the open points below. Candidate analyzer names and detection
specs come from the recon; the addendum may merge or rename them.

### 8.1 Slice 5c — types and fmt (17 rows, about 10 analyzers)

- `ptrstringer` (EG-D19): a `T` value printed (fmt, log, testing, printf wrappers) where `String`
  or `Error` is only on `*T`; exempt inside `T`'s own `String`/`Error`/`Format`. 0/0/0.
- `boundarycopy` (UP-84): (a) a method holding `Lock`/`RLock` that returns a receiver slice or map
  field; (b) an exported function storing a slice or map parameter in a field. (a) 0/0/0 (x/tools
  `event/export/trace.go:106` true positive); (b) 0/0/15.
- `initstyle` (EG-D8, EG-D3, UP-85, UP-86, UP-90): `new([]T)`/`new(map…)`/`new(chan…)`; `new`
  or `&T{}` followed by field assignments; `var x = v` in a function; `x := T{}`; zero-value keyed
  fields outside tests. Open: whether UP-90 (about half deliberate) ships as is.
- `printfstyle` (UP-106, UP-107, UP-108): requires `printf.Analyzer` and its own wrapper fact
  (D169); `Kind(fmt.Errorf)` is `KindPrintf`, so `fmt.Errorf` is matched by object. UP-107 is a
  non-constant format **with** arguments (vet covers the no-argument case). 15/7/6 for UP-108.
- `constbytes` (UP-110): only escaping conversions (the compiler zero-copies the rest, measured on
  go1.27.2). 0/0/5 in tests.
- `blankvar` (UP-72, EG-B3), `timeunit` (UP-78; exclude iota constants; 17/0/44), `testdouble`
  (UP-73), `typealias` (UP-81), `ptrparam` (UP-71).
- Shared: a printed-operand helper over `printf.Result`.

**Amended by the slice 5c addendum**
([`2026-10-18-go-tricorder-phase5c-addendum.md`](2026-10-18-go-tricorder-phase5c-addendum.md),
D190–D202, approved 2026-10-18): UP-90 is declined; `printfstyle` reads `printf.Result.Kind`
without a fact of its own (amends D169 for it); the shapes above are specified and narrowed there
(D191–D200), with the helpers `internal/printident`, `internal/optionident` and
`objident.UsedAsValues`.

### 8.2 Slice 5d — tests (6 rows)

**Amended by the slices 5d–5g addendum**
([`2026-11-06-go-tricorder-phase5dg-addendum.md`](2026-11-06-go-tricorder-phase5dg-addendum.md),
D203–D231): 5d–5g are specified there in one addendum and run as two slices, 5dg-a (5d + 5g) and
5dg-b (5e + 5f) (D203 amends D152). §8.2–§8.5 below are the recon it started from.

- `gotwant` (UP-115): stdlib `t.Error*`/`Fatal*` constant messages with "expected"/"actual", or
  "want" before "got"; testify skipped (testifylint `expected-actual` covers it). "Name the
  function" declined (D168). 104/34/129 + 2/9/22.
- `tablerow` (UP-116, UP-123): an index used only in messages; func-typed row fields called in the
  loop (row types declared in the test). UP-123's bools clause declined (D168).
- `fatalloop` extension (UP-117): a setup-shaped `Fatal` inside a range over struct rows whose
  `want*` field is read. 0/0/1.
- `subtestname` (UP-121, D167): constant or table-resolved `t.Run` names with spaces, slashes or
  non-printing characters; the addendum also writes the Appendix F fix into
  `docs/proposed/go-standards.md`. Slash 1/7/3, spaces 46/116/191.
- `fieldcompare` (UP-120, low priority): three or more fields of the same two values compared in
  one test. 0/0/7.
- Shared: a table resolver (range statement → row literal) in `internal/testident`.

### 8.3 Slice 5e — naming (16 rows)

- `canonmethod` (UP-8, EG-N11), `getter` (UP-6, EG-N8; D161), both using `ifaceident.Foreign`.
- `printfname` (UP-20): requires `printf.Analyzer`; `Result.Kind` printf/errorf and a name not
  ending in `f`. 1/0/0.
- `ctorname` (UP-13, EG-N6 strict: `widget.NewWidget`). Open: the loose EG-N6 trigger (sole
  exported type `T` plus `NewT`, 1/1/0, also flags std `tabwriter.NewWriter`).
- `namecase` (UP-4, UP-5; D165), `recvname` (UP-1), `ifacename` (UP-7, EG-N10), `namerepeat`
  (UP-14, UP-15; D164), `pkgname` (UP-17 only; UP-11 declined, D160). Open: UP-17's denylist.

### 8.4 Slice 5f — imports and docs (9 rows)

- `blankimport` (UP-24), `importalias` (UP-21 within a package and the `pkg` suffix; UP-22),
  `docphrase` (UP-29, UP-30, UP-31; D166), `pkgdocfile` (GS-39; D157), `cmddoc` (UP-28; D158,
  including the snippet fix), `examplefile` (UP-33).
- UP-21's module-wide clause → Phase 6 (D168): its row ends PARTIAL with Phase `P6`.

### 8.5 Slice 5g — declarations and control flow (7 rows left)

- `ifassign` (UP-94, UP-95 single-line only), `linebreak` (UP-98), `yodaconst` (UP-97),
  `rawstring` (UP-96), `resultname` (UP-100; message says "rename", since revive
  `confusing-results` wants names), `emptyslice` (UP-87; production 0/2/6, mostly nil-meaningful).
  Open: whether UP-87 ships or is declined on that evidence.

## 9. Lint cache freshness (task 5a-1; D171)

`.taskfiles/go.yml`:
- gains, at the top level after `version: '3'`:

  ```yaml
  env:
    # Repo-local lint cache: golangci-lint custom's version hash ignores subdirectories, so a
    # rebuilt plugin would reuse stale issues and facts from a shared cache (D171).
    GOLANGCI_LINT_CACHE: '{{.ROOT_DIR}}/bin/gcl-cache'
  ```
- `gcl:build`'s `cmds` gain, after `golangci-lint custom`: `- rm -rf bin/gcl-cache`.

`bin/` is already in `.gitignore`. Task merges an included file's top-level `env` into every
task, including other included files' (verified by the gate), so `go:test` and `e2e` see it too;
that is harmless, because e2e sets its own `GOLANGCI_LINT_CACHE` per command (`e2e_test.go:82`).

**Verify**, showing each output:
1. `mkdir -p bin/gcl-cache && touch bin/gcl-cache/marker`, then `task --force go:gcl:build`, then
   `test ! -e bin/gcl-cache && echo cleared` prints `cleared`. (`--force` runs the build regardless
   of `sources`; a plain `touch` of a source would not, because Task's checksum ignores mtimes.)
2. `task go:lint`, then `test -d bin/gcl-cache && echo used` prints `used`.
3. `task go:lint` a second time passes with the same output (the warm repo-local cache works).

No RULES.md row changes.

**Amended after slice 5a:** the cache path is a task var, `GCL_CACHE: '{{.ROOT_DIR}}/bin/gcl-cache'`,
prefixed on each `bin/custom-gcl` command (`GOLANGCI_LINT_CACHE='{{.GCL_CACHE}}' bin/custom-gcl run`),
not a top-level `env:`, because a task's `env:` loses to a `GOLANGCI_LINT_CACHE` already exported
in the shell; `gcl:build` clears `{{.GCL_CACHE}}`, and `go:test` and `e2e` no longer see the
variable (slice 5a final review, `5a0e4da`).

## 10. RULES.md

### 10.1 Upstream evidence (D66, D183)

New golden lines, each `tricorder/<rule> <file>:<line>`:

| Task | Lines |
|---|---|
| 5a-2 | `typednilerr up038/up038.go:17` |
| 5a-3 | `logandreturn up044/up044.go:13` |
| 5a-5 | `errstrcmp up043/up043.go:8`, `errstrcmp up043/up043.go:13` |
| 5a-6 | `mustcall up019/up019.go:25` |
| 5a-7 | `mainexit up049/cmd/up049/main.go:14` |
| 5a-9 | `errstring up034/up034.go:21`, `errstring up041/up041.go:9`, `errstring up041/up041.go:17`, `errstring up042/up042.go:15` |
| 5a-10 | `inband up040/up040.go:13`, `inband up040/up040.go:22` |
| 5b-1 | `lockdefer up065/up065.go:41` (the appended `Pop`'s `Lock`) |
| 5b-2 | `gofatal up062/up062_test.go:24` |
| 5b-3 | `golife up061/up061.go:8` |
| 5b-4 | `nocopy up058/up058.go:30` |
| 5b-6 | `refrecv up059/up059.go:25` |
| 5b-7 | `mutexfield up057/up057.go:19` |
| 5b-8 | `ctxtype up053/up053.go:7`, `ctxtype up053/up053.go:23` |
| 5b-9 | `ctxerr up055/up055.go:7` |

**The `up065` planted case (task 5b-1).** The existing `Get` (lines 16–21; the lock and its
comment on line 17) is a straight-line section that `lockdefer` does not report (D180); line 17's
comment changes in place to `// UP-65 declined (D180): short straight-line section (control)`. The
file has 37 lines; appended at its end, so `Pop`'s `Lock` lands on line 41:

```go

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

The predictions come from the recon probes run over a copy of `e2e/testdata/upstream` and the
gate's grep of all 124 fixtures, not from a golangci-lint run; the builder confirms with `-update`.
An unpredicted line follows D185. A line that is evidence for its own row is never suppressed: the
builder reports it as a design defect (Phase 3 §9.2's rule).

### 10.2 Predicted incidental lines

Each is suppressed in the same commit as its analyzer, by appending to the line (no line moves):

| Task | Line | Suppression |
|---|---|---|
| 5a-2 | `up089/up089.go:12` (`func Err() *time.ParseError`) | ` //nolint:tricorder // typednilerr: incidental, not UP-38 evidence` |
| 5b-3 | `up060/up060.go:7` (`go tick() // UP-60: goroutine in init`) | the line becomes `go tick() //nolint:tricorder // golife: incidental, not UP-61 evidence; UP-60: goroutine in init` |
| 5b-9 | `up050/up050.go:20` (`func mustRun(ctx context.Context) {`) | ` //nolint:tricorder // ctxerr: incidental, not UP-55 evidence` |

`up060:7` already ends in a comment, so its text moves after the nolint explanation (Phase 3 §9.2's
rule). Neither added directive shares a line with another linter's golden line except `up060:7`'s
neighbour `up060:6` (`gochecknoinits`, a different line).

### 10.3 Row cells (5a, 5b)

| Row | Status → | Phase → | Enforced by / note | Task |
|---|---|---|---|---|
| SR-5 | GAP → ENFORCED | P5 (`typednilerr`) → P5 | tricorder `typednilerr` | 5a-2 |
| UP-38 | GAP → ENFORCED | P5 | tricorder `typednilerr` (exported funcs whose last result is a concrete error type) | 5a-2 |
| UP-44 | GAP → ENFORCED | P5 | tricorder `logandreturn` (a log and a return of the same error in one statement list) | 5a-3 |
| EG-ER3 | GAP → ENFORCED | P5 | tricorder `errunwrap` | 5a-4 |
| UP-43 | GAP → ENFORCED | P5 | tricorder `errstrcmp` (`Error()` text in comparisons, `switch` tags and `strings` matchers; testify `EqualError`/`ErrorContains`; tests included, D162) | 5a-5 |
| UP-19 | PARTIAL → ENFORCED | P5 | tricorder `libpanic` (a panicking function is named `Must*`), `mustcall` (`Must*` called only at package init, in `main`, or in tests) | 5a-6 |
| SR-15 | GAP → ENFORCED | P5 | tricorder `logandreturn`, `mustcall` (constant `regexp` patterns), `nogoinctor` (`Build()`, since Phase 1) | 5a-6 |
| UP-49 | PARTIAL → ENFORCED | P5 | revive `deep-exit`; tricorder `mainexit` (exit once in `main`) | 5a-7 |
| SR-6 | PARTIAL → ENFORCED | P5 | tricorder `cobraout`, `mainexit` (the `Execute` error decoded once in `main` with `errors.As`/`Is`; codes above 2 allowed, D159) | 5a-7 |
| GS-27 | PARTIAL → ENFORCED | P5 | forbidigo (as now); tricorder `libloglevel` (`Log`/`LogAttrs` at a constant level ≥ Info outside package `main`) | 5a-8 |
| UP-34 | PARTIAL → ENFORCED | P5 | revive `error-strings`; staticcheck `ST1005`; tricorder `errstring` (trailing `?`) | 5a-9 |
| UP-41 | GAP → ENFORCED | P5 | tricorder `errstring` | 5a-9 |
| UP-42 | GAP → ENFORCED | P5 | tricorder `errstring` | 5a-9 |
| UP-40 | GAP → ENFORCED | P5 | tricorder `inband` (`-1`/`""` returned inside an error or `ok` guard; other in-band values need intent, not static) | 5a-10 |
| UP-65 | GAP → PARTIAL | P5 → — | tricorder `lockdefer` (a lock held at an exit or past its block) — missing: straight-line `Lock`…`Unlock` with no exit between (declined, D180); `Close` follows D38 | 5b-1 |
| EG-FN4 | GAP → PARTIAL | P5 → — | tricorder `lockdefer` — missing: straight-line `Lock`…`Unlock` (declined, D180); `Close` follows D38 | 5b-1 |
| UP-62 | PARTIAL → ENFORCED | P5 | govet `testinggoroutine`; staticcheck `SA2002`; tricorder `gofatal` (`wg.Go`/`errgroup.Go`/`TryGo` literals) | 5b-2 |
| UP-61 | GAP → ENFORCED | P5 | tricorder `golife`, `nogoinctor` ("prefer synchronous APIs" is not static) | 5b-3 |
| GS-49 | GAP → ENFORCED | P5 | tricorder `golife`, `nogoinctor`; runtime goleak (§8.6) | 5b-3 |
| UP-58 | PARTIAL (stays) | P5 → — | govet `copylocks`; tricorder `nocopy` (D182's types) — missing: other types whose methods are all on `*T` (declined, D168) | 5b-4 |
| EG-CC6b | GAP → ENFORCED | P5 | tricorder `sigchan` | 5b-5 |
| UP-59 | PARTIAL → ENFORCED | P5 | govet `copylocks`; staticcheck `SA4005`; recvcheck; tricorder `refrecv` (map, chan and func types) | 5b-6 |
| UP-57 | PARTIAL → ENFORCED | P5 | gocritic `exposedSyncMutex`; embeddedstructfieldcheck (`forbid-mutex`); tricorder `mutexfield` | 5b-7 |
| UP-53 | PARTIAL → ENFORCED | P5 | containedctx; tricorder `ctxtype` | 5b-8 |
| UP-55 | GAP → ENFORCED | P5 | tricorder `ctxerr` (a ctx-taking func that observes cancellation or calls a failing ctx-taking func; "usually" is judgement, not static) | 5b-9 |

**D177's cells (task 5a-11):** UP-11 GAP → DECLINED, Phase `—`, note `— (declined, D160: the standard library uses plural names)`; UP-91 GAP → DECLINED, Phase `—`, note `— (declined, D163: formatter-owned)`; UP-93 PARTIAL stays, Phase `P5 → —`, note `goimports (imports) — missing: const/var/type grouping (declined, D163: formatter-owned)`; UP-23, UP-102, UP-112 Phase `P2 → —`, notes unchanged. UP-11 and UP-91 have 0 golden lines (checked), as DECLINED requires; UP-93 keeps its goimports line.

No Rule or Source(s) cell of these rows changes.

### 10.4 Who writes what
- **Each analyzer task** writes its TR row, `ENFORCED | P5`, inserted alphabetically, with
  `<a id="tr-<name>"></a>`, Source(s) `<upstream anchors>; <D-numbers>; Phase 5 design §<n>`; and its
  §10.3 rows. SR-15 is shared: task 5a-3 writes the transitional cells: Status PARTIAL, Phase P5,
  Enforced by "tricorder `logandreturn`, `nogoinctor` (`Build()`, since Phase 1) — missing:
  constant `regexp` patterns compiled in function bodies (Phase 5 slice 5a task 6)". Task 5a-6
  writes the final row.
- **Task 5a-11** writes D177's cells and changes the header sentence to add "and
  `docs/designs/2026-10-16-go-tricorder-phase5-design.md` (D152–D185)".

## 11. go-standards text (D72, D155, D159)

Task 5a-11 edits `docs/proposed/go-standards.md` only; nothing is copied to
`~/.config/reference/` without jacaudi's explicit yes in a later attended message.

- **§5.4**, the bullet "No constructors that return `(T, error)` for compile-time-known inputs…"
  becomes:
  > **Fail fast on fixed inputs.** A constructor that can fail returns `(T, error)`, whatever its
  > inputs. When the inputs are fixed at build time (constants, `//go:embed` data), also offer, or
  > call, a `Must*` form at package initialization (a package-level `var`), in `main`, or in a
  > test, so a bad input stops the program at startup and fails `go test` (tricorder `mustcall`;
  > Google style: Must functions). Outside `cmd/`, a package-level `var` built this way, other
  > than `regexp.MustCompile`, carries `//nolint:gochecknoglobals // built once at startup`. If
  > validation is expensive, name it `Validate()` and let callers invoke it.
- **§4.5**, first bullet: "called at package initialization or in tests" becomes "called at package
  initialization, in `main`, or in tests (tricorder `mustcall`)".
- **§6.3**, the last bullet becomes: "`main` maps the returned error to the process exit code with
  one `errors.Is`/`errors.As` switch (§4.4): 0 success, 1 failure, 2 usage error; further codes are
  allowed when documented in the command's help (tricorder `mainexit`)."
- **§17 Changelog** gains a 2026-10-16 row: "go-tricorder Phase 5: fail fast on fixed inputs
  (§5.4, replaces validate at first use); `Must*` in `main` (§4.5); exit codes at least 0/1/2
  (§6.3) | go-tricorder Phase 5 design D155, D159".
- The roadmap's conflicts table row "Validate at first use" becomes **Settled 2026-10-16: Go canon
  (D155)**.

## 12. Testing

### 12.1 Per analyzer
Phase 3 §11.1 and Phase 4 §10.1 apply, with these notes:
- **analysistest** (§5's layout): negative cases cover every Ignores bullet; positive cases cover
  every message variant and every Reports clause. `typednilerr`'s test module `testdata/a` has two
  packages, `a/decl` (declares the error types and functions) and `a/use` (imports `a/decl` and
  converts), proving the fact crosses packages, plus fact expectations (`// want F:"nonNil[0]"`).
- **`current/` fixture:** `e2e/testdata/current/<rule>.go` (or `<rule>_test.go` for `gofatal`)
  firing each rule once, with its line in `current/expected.txt`. `mainexit` needs a `main`
  package: `e2e/testdata/current/cmd/mainexit/main.go`, which declares the package-level
  `version`, `commit` and `date` variables so `versionvars` stays silent. The plan checks how
  `current/` already lays out its `main`-package cases (`versionvars`, `cobraout`) and follows it.
- **Upstream golden:** run with `-update`; the count must match §4.2/§4.3.
- **Self-lint:** go-tricorder stays at 0 findings. Any self-hit is fixed in go-tricorder's code in
  the same commit, never suppressed, except D184's `errstrcmp` lines, which carry the suppression
  D184 gives.
- **Helpers:** analysistest probe tests per §5.0.

### 12.2 Churn measurement (D58, D175)
Phase 4 §10.2 unchanged. The churn script is recreated by the plan (the Phase 4b copy in
`/tmp` may be gone).

### 12.3 Done criteria (each slice)
Show each with real command output:
1. `task ci` passes on the merged result.
2. `go test ./analyzers/... ./internal/...` passes.
3. `go test -tags e2e -count=1 ./e2e` passes three times in a row, and
   `wc -l e2e/testdata/upstream/expected.txt` prints 235 after 5a, 244 after 5b.
4. Every row §10.3 assigns to the slice has its new cells. After 5a,
   `grep -E '^\| (SR-5|SR-6|SR-15|GS-27|EG-ER3|UP-(19|34|38|40|41|42|43|44|49)) ' RULES.md | grep -cE '\| (GAP|PARTIAL) \| P5'`
   prints 0. After 5b,
   `grep -E '^\| (GS-49|EG-FN4|EG-CC6b|UP-(53|55|57|58|59|61|62|65)) ' RULES.md | grep -cE '\| (GAP|PARTIAL) \| P5'`
   prints 0. (Rows ending PARTIAL carry Phase `—`, which this does not match.)
5. `bin/custom-gcl config verify -c config/golangci.yml` passes, and `task floor:check` passes.

## 13. Roadmap and documentation
- **Roadmap.** 5a's closing task marks the 5a items done under "Phase 5" with design and plan
  links, settles the conflicts-table row (§11), and adds a `Follow-ups (unscheduled):` sub-list:
  a tricorder replacement for `gochecknoglobals` that knows `Must*` initializers (D178); folding
  forbidigo's slog patterns into `libloglevel` (D179); enabling revive `forbidden-call-in-wg-go`
  (parked by the 5b recon); the golangci-lint cache-salt defect, for jacaudi to decide whether to
  report it upstream (D171); and, for fleet integration, that a consumer pinning tricorder by
  `version:` without `path:` gets no plugin hash in the cache salt at all (source reading), so its
  lint cache must be cleared on every tricorder upgrade. 5b's closing task marks the 5b items done.
- **README.** "The thirty-nine tricorder rules" becomes "forty-eight" after 5a and "fifty-seven"
  after 5b. 5b-10 adds `internal/ctorident/` and `internal/ifaceident/` to the layout list; each
  slice's closing task updates the layout lines of `panicident`, `typeident`, `exprident` and
  `testident` whose purpose widened (§5.0).
- **Earlier designs.** 5a-11 adds an amendment note to the Phase 3 design's §5.6 (`libpanic`'s
  `isMust` moved to `panicident`, D170) and the Phase 4 design's §6.1 (`cmpor`'s shortening moved to
  `exprident.Print`); 5b-10 adds one to the Phase 1 design's §6.8 (`nogoinctor`'s scope moved to
  `ctorident`).

## 14. Risks

| Risk | Mitigation |
|---|---|
| Heuristic rules annoy the fleet (D153) | Each rule names its known false positives and the suppression; churn is measured per task; `disable: [<rule>]` exists per repo |
| High churn on adoption (`libloglevel` 106, `errstrcmp` 106, `mustcall` 45 on the corpora) | Accepted: these are standard violations. Fleet integration (a later roadmap item) adopts rule by rule |
| `typednilerr`'s fact runs over every dependency, the standard library included | Spike: no measurable cost with govet's fact-based passes already on (0.59–0.65 s vs 0.60–0.68 s cold) |
| Stale lint results after a rebuild | D171; e2e and churn already use fresh caches |
| A consumer that pins tricorder by `version:` without `path:` gets no plugin hash in the cache salt (source reading, not tested) | Recorded for fleet integration (§13 follow-up) |
| `mustcall`'s hoist advice trips `gochecknoglobals` | D178: the message says so; replacement unscheduled |
| Recon counts differ from lint counts | Builders measure real churn; §10.1's counts are confirmed with `-update`, never forced |
| The addenda reopen settled decisions | §3's decisions bind them; an addendum may only close §8's open points and specify shapes |

## 15. Run contract

Approved by jacaudi 2026-10-16 together with this design (see Status). Copy it verbatim into each
slice plan's header, replacing `<x>` with the slice letter (Phase 4 §14's contract, updated):

- **Integration:** (a) merge locally into `main` when green, then remove the worktree.
- **Base branch:** `main`. Each slice forks from `main` after the previous slice has merged (D152).
- **Remote / forge:** none (`git remote get-url origin` prints "No such remote 'origin'"), so there
  is no push and no PR.
- **Ownership:** github.com/jacaudi/tricorder (the intended path) is owned by the user; moot for
  option (a).
- **Direct push to base branch:** never.
- **Branch / worktree:** `feat/go-tricorder-phase5<x>` at `.worktrees/feat/go-tricorder-phase5<x>`.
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

**Amended by the slices 5d–5g addendum (D231):** the contract for 5dg-a and 5dg-b is that
addendum's §9 (two slices, lean process D204; this section's signing fallback kept).

**Amended by the slice 5c addendum (D202):** `origin` now exists (github.com/jacaudi/tricorder,
private, owned by jacaudi). The run never pushes and opens no PR; "Direct push to base branch:
never" holds during the run, and after the handoff jacaudi may ask in a later attended message for
`main` to be pushed.

## 16. Open questions and unverified claims

- The recon counts are probe counts with 3–6 sampled hits per rule read by hand; true-positive rates
  beyond the samples are unverified.
- `ctxerr`'s cancellation clause (§7.9 (a)) was not measured on the corpora.
- golangci-lint's cache salt for a `version:`-only plugin reference was read from source, not run.
- The golangci-lint `prog.go:206` lock leak is shown by reading against upstream Go
  (`$GOROOT/src/cmd/go/internal/cache/prog.go:207` has the `Unlock`); whether it matters at run time
  is unverified.
- `*gin.Context` and urfave `*cli.Context` implementing `context.Context` is from memory; §7.8
  skips other packages' types either way.
