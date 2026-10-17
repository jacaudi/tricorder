# go-tricorder Phase 3: remaining go-standards gaps — Design

**Date:** 2026-09-28
**Status:** Approved by jacaudi on 2026-09-28. Revised after design gate 1
([`docs/research/phase3-design-gate-1.md`](../research/phase3-design-gate-1.md)) and after the
canon audit his approval was conditional on
([`docs/research/phase3-canon-audit.md`](../research/phase3-canon-audit.md); "go with all
Recommendations"), after plan gate 1 of slice 3a (D85–D88, jacaudi: "all rec"), after plan gate 2 (D89–D91, settled defaults recorded so the design stays the single authority), after the slice-3a final review (D92, jacaudi), after the slice-3a doc follow-ups (D93, jacaudi), after the slice-3b planning (D94, D95, jacaudi), after slice-3b plan gate 1 (D96–D99, jacaudi), after plan gate 2 (D100–D102, jacaudi), after the slice-3b final review (D103, jacaudi), after the slice-3c planning (D104–D112, jacaudi), after slice-3c plan gate 1 (D113–D118, jacaudi), and after the slice-3d planning (D119–D127, jacaudi), and after the slice-3d final review (D128–D130, jacaudi). Decisions D57–D130 were made with jacaudi in the brainstorming session, or are
settled defaults that his approval settled (§3 marks which). jacaudi's rule for this phase: **every call is
settled here, before any plan executes.** A plan that meets a question this design does not answer
has found a design defect, not a ruling.
**Builds on:** the Phase 1 design [`2026-09-27-go-tricorder-design.md`](2026-09-27-go-tricorder-design.md)
(D1–D42) and the Phase 2 design [`2026-09-28-go-tricorder-phase2-design.md`](2026-09-28-go-tricorder-phase2-design.md)
(D43–D56). Every earlier decision stands. This design amends D42(1)/D43 (D65: two new internal
helpers) and D47 (D58: three churn corpora).
**Roadmap:** [`docs/roadmap.md`](../roadmap.md), Phase 3, plus the conflicts-table rows settled on
2026-09-28 (builders, iota enum serialization, cobra command vars).
**Evidence:** [`docs/research/phase3-probe.md`](../research/phase3-probe.md) holds the corpus
baselines, the viper and forbidigo spikes, the `argument-limit` and `secretfield` measurements, and
the syntax-only churn estimates quoted below.

## 1. Goal

Close the go-standards GAP and PARTIAL rows that the roadmap assigns to Phase 3, and the RULES.md
rows marked `P3`. The work is 20 new tricorder analyzers, one revive setting, one forbidigo removal,
two forbidigo/gochecknoglobals config touches, and the go-standards text those rules need. Every
rule's final status is proven the way Phase 2 proved them: analysistest cases, the `current/` e2e
golden, the upstream golden and `TestUpstreamStatusMatchesEvidence`.

**Exit:** no RULES.md row is left with status GAP and Phase `P3`. Each P3 row becomes ENFORCED,
PARTIAL (its missing clause named, with the phase that will take it or `—`), NOT-STATIC, GAP moved
to a later phase, or DECLINED, as §9 lists.

## 2. Non-goals

- **`viperdefault`.** Declined (D59). The trap is fixed in the go-standards §10 text instead.
- **goleak enforcement (GS-34).** NOT-STATIC (D64).
- **GS-27 (library logging) and GS-49 (goroutine exits).** Re-phased to P5 (D64).
- **Rows not scheduled for P3**, even where a Phase 3 helper would make them cheap (GS-4, GS-7,
  GS-13, GS-16, GS-17, GS-30, …). UP-19 gains a status only because `libpanic` produces its
  evidence (§9.1).
- **Editing a consumer repo.** The corpora are measured read-only (D58).
- **Fleet integration** (publishing, templates). Unchanged roadmap item.
- **Never enabled, restated:**
  - revive `string-format` (D54);
  - `gofumpt`, `gci`, `funcorder`, `decorder`;
  - revive `bare-return` (D37);
  - ruleguard (D3, D51).

## 3. Decisions (continuing the log)

"jacaudi" marks a decision made with jacaudi in this session. "Default" marks a settled default that his
approval of this design settles.

| # | Decision | Chosen | Why |
|---|---|---|---|
| D57 | Phase structure | **One design, four plans run in sequence** (§4): 3a enums, security and panics; 3b Cobra; 3c tests; 3d constructors and build. Each slice has its own plan, plan gate, worktree, run and local merge into `main`. A later plan is written only after the previous slice has merged, against the merged `main` | jacaudi. About 20 rules at Phase 1's rate (17 tasks took about 10 h) is about 35 tasks and 20 h, well past the 8 h run boundary |
| D58 | Churn corpora (amends D47) | Measured read-only on **copies** made with `git -C <repo> archive <commit> \| tar -x -C <copy>`, each linted with a fresh `GOLANGCI_LINT_CACHE`. The corpora and baselines are stormglass `aef62c4` (454), fleet-cli `b06d236` (655) and diyddns `0d476ac` (785), plus go-tricorder itself (0). Findings are counted per corpus and recorded in each task's report and commit message | jacaudi chose the corpora. stormglass has no cobra, viper, testify or goleak, so on its own it proves nothing for 3b–3d. `git archive` leaves out untracked trees such as stormglass's `web/node_modules` (16 stray findings in place) |
| D59 | `viperdefault` | **Declined.** go-standards §10 and the 12-factor mapping switch to `viper.NewWithOptions(viper.ExperimentalBindStruct())` (§10.7) | jacaudi. Verified on viper v1.21.0, the latest: plain `viper.New()` + `AutomaticEnv` + `Unmarshal` drops env-only keys, while BindStruct keeps them. The only real D13 user (diyddns) sets its defaults in a map loop, which a conservative analyzer must skip. Accepted risk: the option is experimental, and removing it would be a compile error |
| D60 | `secretfield` scope | Three checks: the D40 core rule, `%p` on a string-underlying `Secret`, and a **config-struct name heuristic** (§5.5) | jacaudi. The broad heuristic hit 37 diyddns fields, mostly intentional reveals; the config scope hit 2 real ones and no noise |
| D61 | UP-83 argument count | revive `argument-limit` with `arguments: [5]`, which reports functions with 6+ parameters | jacaudi. Churn +5 / +13 / +42 / 0. `[3]` was +256 on diyddns; `[6]` was too weak |
| D62 | `enumtext` scope | **Every exported sequential iota enum** must implement `MarshalText` + `UnmarshalText`. The reference code gains the pair: Appendix A (`LifecycleStatus`, `Mutability`), Appendix B `ValidationIssueType`, §13's `health.State` and the `core/zz_stubs.go` stub | jacaudi. "Appears in serialized output" is invisible across packages. The tagged-struct alternative misses Appendix B, whose untagged `ValidationIssue` is JSON-marshaled and today writes the enum as an int |
| D63 | UP-48 (panic in tests) | tricorder analyzer **`testpanic`**, not forbidigo | Default. forbidigo matches the builtin (verified), but `config/golangci.yml:441` excludes forbidigo from `_test.go`, and narrowing that exclusion would mean enumerating every other forbidigo message |
| D64 | Rows re-phased or not statically enforced | GS-34 goleak → **NOT-STATIC**, Phase `—`: diyddns calls goleak from external `_test` packages, which no per-package analyzer of the library can see. GS-49 stays GAP, Phase → **P5**, pointing at UP-61, whose P5 heuristic covers it. GS-27 stays PARTIAL, Phase → **P5** | Default (gate S3 for GS-49). GS-27 is not in the roadmap's Phase 3 list, and forbidigo already covers slog |
| D65 | Shared helpers (amends D42(1)/D43) | Two new internal packages, both created in slice 3a (§5.0). **`internal/enumident`** holds the D30 sequential-iota detection, moved verbatim out of `enumstringer`, which then calls it. **`internal/cobraident`** holds `IsCommand`, `IsHandlerField` and `Handlers`; `cobrarune`'s `isCommand` is replaced by `cobraident.IsCommand`. Analyzers may depend on `x/tools`, `internal/gover`, `internal/scope`, `internal/typeident`, `internal/enumident` and `internal/cobraident`, and never on each other | Default. DRY tier A: D30 is one named algorithm, and the cobra type and handler-field list are one contract. `enumident` has 2 consumers (`enumstringer`, `enumtext`); `IsCommand` has 6 analyzers (`cobrarune`, `cobravar`, `persistflag`, `cobrahelp`, `cobraout`, `cobractx`) plus `Handlers` |
| D66 | Incidental hits in the upstream suite | Every **new** golden line under `e2e/testdata/upstream/` must be evidence listed in §9.1. Every other new line is suppressed in its fixture exactly as §9.2 lists, in the same commit as the analyzer that produces it (nolintlint reports an unused `//nolint`, verified by the gate). Report positions are chosen so that no incidental line falls on a line that already ends in a comment (§8.3) | Default. Keeps "every golden line is intended evidence" true, so D46's "a removed line under ENFORCED re-statuses the row" stays meaningful, and a GAP row never gains a line by accident |
| D67 | Evidence and statuses | §9. Summary: UP-47, UP-48, UP-54 → ENFORCED; UP-19, UP-83, UP-117 → PARTIAL; GS/SR rows per §9.4 | Default, revised by gate S2/S15. A clause that is declined or not decidable leaves a row PARTIAL (Phase 2 precedent: UP-23, UP-102, UP-112) |
| D68 | `optionstyle` details | Option constructors must start with `With`; a pointer parameter is allowed only to a struct; a zero-parameter option is reported (UP-83's value clause) | jacaudi (section 1). `With` is stricter than Google's `FailFast(bool)` but does not contradict it |
| D69 | `fatalloop` details | Exempt `if <err> != nil { t.Fatal… }` (the setup shape). `*testing.B` receivers and testify `require` are out of scope | jacaudi (section 1). The exemption drops 86 of the 165 raw hits across the three corpora |
| D70 | `versionvars` and the §13.1 snippet | The §13.1 reference server declares §9.2's three vars and logs them at startup (§10.12), so the standard's own example satisfies `versionvars` with no suppression | Default, revised during the gate fixes: a `//nolint` inside the standard's reference code would teach suppression. The revised snippet builds and lints at 0 issues (scratch copy; gochecknoglobals is excluded under `cmd/`) |
| D71 | `strenumcodec` covers `UnmarshalJSON` | On a string enum, `MarshalJSON`, `MarshalText` and `UnmarshalJSON` are reported; only `UnmarshalText` is allowed (for validation) | Default. Follows settled decision 2 (`encoding.Text*` replaces the JSON pair) through to string enums: `encoding/json`, Viper's `TextUnmarshallerHookFunc` (already in §10's DecodeHook) and `flag.TextVar` all call one `UnmarshalText` (canon audit item 23) |
| D72 | go-standards text flow (D8) | The exact wording is in §10 and is approved with this design. Each slice writes its own part into `docs/proposed/` (§10 names the slice). After each slice merges, its handoff shows the `docs/proposed/` diff since the last apply. Nothing is copied to `~/.config/reference/` except on jacaudi's explicit yes, in a later attended message | jacaudi's D8 flow. A run never writes `~/.config/reference/` |
| D73 | Commit granularity | **Every task is exactly one commit.** An analyzer task's commit carries the analyzer, its registry line, its analysistest data, its `current/` fixture and golden lines, its D66 suppressions, the regenerated upstream golden, and its RULES.md rows. The commit body records the churn per corpus. A config setting over 20 findings on any corpus is its own task, and so its own commit | Default (gate S11). The invariant and `TestAnalyzerURLsHaveRulesAnchors` need the pieces together. D47's "own commit" is met because every rule is its own task |
| D74 | RULES.md Phase cell | An ENFORCED row's Phase is the phase that completed it (`P3` here). A PARTIAL row's Phase is the phase planned for its missing clause, or `—` when that clause is declined or not statically decidable. A GAP row's Phase is its planned phase. NOT-STATIC and DECLINED rows get `—` | Default (gate S1). Matches Phase 2's usage (`UP-1 PARTIAL \| P5`) |
| D75 | TR rows | Each new analyzer's TR row reads `ENFORCED \| P3`: it describes that analyzer's own rule, which the analyzer fully checks. Missing clauses live on the GS/SR/UP rows | Default (gate S10). Matches the ten Phase 1 TR rows |
| D76 | gochecknoglobals and version vars | `config/golangci.yml` gains an exclusion `{linters: [gochecknoglobals], text: "^(commit\|date) is a global variable$"}` in slice 3d. gochecknoglobals already allows `version` | Default (gate minor). Outside `cmd/` (fleet-cli's root `main.go`) the vars `versionvars` requires would otherwise be flagged |
| D77 | Twelve-factor mapping | `docs/proposed/12-factor-go-mapping.md` follows §10's Viper change (§10.7), and the forbidigo global-viper message changes to `use a viper instance (viper.NewWithOptions), not global viper state (go-standards §10, D13)` | Default (gate S4). Phase 1 kept the two documents in sync. No test pins the message, and the golden carries no message text (D45) |
| D78 | `enumtext`: out-of-range `MarshalText` | Keep **erroring** on values outside the declared range. §4.2 gains a wire-format migration note (§10.1) | jacaudi (canon audit call 1). Precedent is split: `time.Time` errors; `slog.Level` and enumer never error. Failing loudly matches §4.2's rule that a value never silently reads as a real state. Accepted cost: one bad value fails the whole `json.Marshal`, and slog prints `!ERROR` for that attribute |
| D79 | `libpanic` vs GB#when-to-panic | Keep strict: invariant and API-misuse panics are reported and need `//nolint:tricorder // libpanic: invariant <why>`. **Panics inside `init()` are exempt**, because gochecknoinits already reports every `init`. §4.5 names the divergence (§10.8) | jacaudi (call 2). Google's best practices bless `panic("unreachable")`-style invariants; go-standards §4.5 (D36) does not |
| D80 | `persistflag` allowlist | Keep the fixed four (`json`, `verbose`, `config`, `log-format`); no plugin setting | jacaudi (call 3). kubectl, docker and gh use more global flags, but the three corpora have 0 violations: there is no present need (YAGNI) |
| D81 | `versionvars` and build info | Keep the rule. Also exempt `main` packages whose import path has an element `tools`, `hack` or `internal` (plus `examples`). §9.2 gains a `debug.ReadBuildInfo` fallback (§10.11) | jacaudi (call 4). goreleaser's default ldflags use exactly `main.version/commit/date`; Go 1.24 stamps `Main.Version` from VCS tags, so `go install mod@vX` builds report a real version through the fallback |
| D82 | `argument-limit` in tests | Excluded in `_test.go` with `{path: _test\.go, linters: [revive], text: "^argument-limit: "}` | jacaudi (call 5). Google scopes the advice to exported APIs. Churn becomes 5 / 10 / 26 / 0 |
| D83 | `srvtimeout` and streaming or uploads | Keep all four timeouts. A streaming or large-upload handler extends its own deadline with `http.NewResponseController(w).SetWriteDeadline(time.Time{})` or `SetReadDeadline`; go-standards §13.1 says so (§10.8), and no suppression is needed | jacaudi (call 6). net/http notes most users prefer `ReadHeaderTimeout` over `ReadTimeout`; per-handler deadlines (Go 1.20) cover the exceptions |
| D84 | gosec G117 and `Secret` | go-standards §15.2 documents that G117 reports an exported `Secret` field when its struct is marshaled, although `Secret.MarshalJSON` redacts it, and gives the suppression `//nolint:gosec // G117: Secret redacts itself` on the marshal call (§10.8) | jacaudi (call 7). G117 checks for a marshaler only on the outer type (gosec v2.29.0 `rules/secret_serialization.go`); disabling G117 would lose its real value |
| D85 | `libpanic` package-level exemption (slice-3a plan gate B2) | **Dropped.** `panic` has no value, so it can never appear outside a function body; the case the exemption meant, a panicking IIFE in a package-level `var`, is reported like any other function. The fix is `regexp.MustCompile` or a `mustX` helper, both exempt by name | jacaudi ("all rec"). The exemption was unreachable code with a misleading RULES.md claim |
| D86 | `enumtext` in `package main` | Skipped. Nothing can import `package main`, so "exported" (D62's proxy for "may be serialized elsewhere") says nothing there | jacaudi. stormglass's only hit was `Mode` in `cmd/stormglass/main.go`, a never-serialized flag enum |
| D87 | `libpanic` in test-support packages | Still reported. A non-`_test.go` helper package such as `internal/oidc/oidctest` (or stdlib's `httptest`) is importable, shipped code; exempting by a `*test` name suffix has no canon behind it. The commit body names such hits | jacaudi. Two of diyddns's three hits are in `internal/oidc/oidctest` |
| D88 | Shared recover walk (for slice 3c) | `testpanic` (§7.6) reuses `libpanic`'s recover walk "exactly": one named algorithm, so slice 3c moves it into a new `internal/panicident` (amends D65's helper list), which both analyzers call. Slice 3a is unchanged | Default (jacaudi: "all rec"). DRY tier A, unify on sight |
| D89 | UP-19's Phase 5 roadmap entry | Slice 3a's closing task rewrites Phase 5's "`Must*` naming and call sites (UP-19)" to the call-site clause alone, because `libpanic` enforces the naming clause from slice 3a on. §12's "3d adds UP-19's call-site clause to Phase 5" is therefore already done, and slice 3d does nothing for UP-19 | Default (slice-3a plan gate 2, S5). The entry already existed; only its wording changes |
| D90 | D59 note placement | The "viperdefault declined" note goes on Phase 3's `viperdefault` item, not in Phase 5's list: a declined item is recorded where it was proposed, and Phase 5 lists future gaps | Default (slice-3a plan gate 2, S5). Keeps §12's intent, which is that the roadmap records the decline |
| D91 | analysistest layout | The in-tree convention, not §5's "GOPATH layout" wording: stdlib-only analyzers use a module-layout `testdata/a/go.mod` with `"./..."` (as `enumstringer` and `httptimeout` do); analyzers with third-party stubs use GOPATH `testdata/src/...` (as `cobrarune` does). New test files sit in the package they test, as `gover`, `typeident` and the root tests do; analyzer tests keep their existing external `<rule>_test` packages | Default (slice-3a plan gate 2, S5, S6). Neither layout needs a version gate |
| D92 | `strenumcodec` and `Secret` (slice-3a final review S1) | A type named exactly `Secret` is never a string enum for `strenumcodec`, whatever its constants. Matched by name, as `secretfield` (§5.5) identifies `Secret`. Lands in slice 3b as task 0 (§4.2) | jacaudi (2026-09-30, option 1 of 3). Without it, a redacting `Secret` with two or more constants is told to delete its `MarshalJSON`/`MarshalText`, which would leak the value. 0 hits on the three corpora |
| D93 | Slice-3a doc follow-ups (slice-3a final review minors) | Four wording fixes, none changing an analyzer. (1) go-standards §4.5 names `libpanic`'s `init()` exemption. (2) §4.5 shows the `// libpanic: recovered in <Caller>` nolint for the regexp helper pattern. (3) §4.2's short example starts at `StatusUnknown` and shows the text pair, as Appendix A does. The wording of 1–3 is §10.13, written by task 3b-6. (4) §5's intro states the D91 analysistest layout instead of "GOPATH layout"; applied with this decision | jacaudi (2026-09-30, the recommended option on each of four). Each makes a document match settled behaviour: D79 (1), §5.6's known strictness (2), D62 and §4.2's own zero-value rule (3), D91 (4). No new canon call |
| D94 | Slice-3b shared helpers (amends D65) | Two new internal packages (§6.0). **`internal/flagident`** holds §6.1's definer rule (`Definer`); task 3b-1 creates it, for `flagname` and `persistflag`. **`internal/varident`** holds the only-assignment lookup (`SoleValue`); task 3b-2 creates it, for `persistflag` and `cobraout`. Analyzers may depend on these two as well as on D65's list. Task 3b-6 adds both to the README layout list and to the Phase 1 design's D42(1) note | jacaudi (2026-09-30, option 1 of 3; the others were widening `cobraident`, and copying the code into each analyzer). DRY tier A: each is one named algorithm with two consumers, as D88's `panicident` is. Canon: x/tools v0.50.0 keeps helpers its analyzers share in an internal package, `internal/analysis/analyzerutil` ("implementation helpers for analyzers"; the `printf` pass imports it) |
| D95 | 12-factor mapping's admin-process example | The example's root command gains `SilenceUsage: true` (§10.14, written by task 3b-6) | jacaudi (2026-09-30, option 1 of 3). go-standards §6.3 already requires it, and `cobraout` (§6.4) would report the example as written. Same principle as D70: the standard's own reference code never needs a suppression |
| D96 | Constant reads (amends D65, D94) | A third slice-3b helper, `internal/constident` (§6.0): `String` returns the value of a constant string expression, and `IsTrue` reports the constant `true`. Task 3b-1 creates it; its consumers are `flagname`, `persistflag`, `cobrahelp` and `cobraout`. Analyzers may depend on it. Task 3b-6 lists it with D94's packages | jacaudi (2026-09-30, slice-3b plan gate 1, S4; option 1 of 2). `isTrue` was byte-identical in two analyzers and the constant-string read appeared four times: DRY tier A |
| D97 | `cobraident.Handlers` returns outermost bodies (amends §5.0) | A handler body nested inside another returned body is not returned separately: walking the outer body, nested function literals included, already covers it. Task 3b-4, the first consumer, changes `Handlers` and its fixture. `cobraout` and `cobractx` walk each returned body with no skip logic of their own | jacaudi (plan gate 1, S4; option 1 of 2). Otherwise each consumer must encode the same fact about `Handlers`' output to report a nested handler once |
| D98 | The `Secret` type name is single-sourced | `internal/typeident` gains `const SecretName = "Secret"`. `secretfield` (§5.5) and `strenumcodec`'s D92 guard (§5.3) both use it. Lands in task 3b-0 | jacaudi (plan gate 1, S4; option 1 of 2). D92 matches the name "as `secretfield` identifies `Secret`"; one constant makes that true in code |
| D99 | Two readings of §6.2 and §6.4 | (1) `cobraout`: §6.4's function `C` is the innermost function around the `Execute` call, a declaration or a literal, so a root variable defined outside it is unresolvable. (2) `persistflag`: §6.2's "enclosing function" is the enclosing function declaration; in a package-level initializer only the direct `x.PersistentFlags().<definer>(…)` form is decided | jacaudi (plan gate 1, S2; "approve both"). Both are the conservative reading: they report less, never more. The costs are an `Execute` call inside a closure on an outer variable, and a persistent flag set held in a variable inside a package-level initializer, both unreported |
| D100 | `varident.SoleValue` follows only a variable declared in `body` (§6.0) | It returns nil for any variable that `body` does not declare: a parameter, a named result, a variable of an enclosing function, or a package-level variable. Their values come from outside the function, so one assignment inside it does not make them known | jacaudi (2026-09-30, slice-3b plan gate 2, B1). §6.2 says "a local variable", §6.4 and D99 say a parameter or an outer variable is unresolvable; without this a parameter reassigned once in the function was followed |
| D101 | Members are resolved through `go/types` in three places | (1) `persistflag` counts a `PersistentFlags()` call whose callee is `cobra.Command`'s method, so a call through a struct that embeds a command counts (§6.2). (2) `cobraout`'s constructor `F` may be a method as well as a function (§6.4). (3) `cobraout` recognises a `.SilenceUsage` assignment by the field object, through an embedding struct too; a same-named field of another type does not count (§6.4) | jacaudi (plan gate 2, S3; "approve all three"). §5 says types are resolved through `go/types`, never by identifier text. (1) and (2) report slightly more than the literal wording of §6.2 and §6.4 |
| D102 | `cobrahelp` judges a literal by its own keys (§6.3) | A literal with `Run` or `RunE` whose `Long` and `Example` are assigned afterwards (`cmd.Long = …`) is reported. It is a known false positive, suppressed with `//nolint:tricorder // cobrahelp: Long and Example set below` | jacaudi (plan gate 2, S4; option 1 of 2). Following the variable to its assignments is more code for a shape none of the three corpora contains (YAGNI) |
| D103 | The 12-factor admin-process example runs with `ExecuteContext` (amends D95, §10.14) | `main` makes a `signal.NotifyContext` context, runs `root.ExecuteContext(ctx)`, and calls `stop()` before `os.Exit`. Applied on `main` after the slice-3b merge, before the D72 copy | jacaudi (2026-10-01, "fix the example first"; slice-3b final review S2). go-standards §6's new bullet says `main` passes the root context with `ExecuteContext`, and the example beside it still called `Execute()`. docker (`cmd.ExecuteContext(ctx)`) and gh (`rootCmd.ExecuteContextC(ctx)`) do the same. `stop()` is called explicitly because a `defer` before `os.Exit` never runs (gocritic `exitAfterDefer`). Built and linted in a scratch module: no finding in the example's code |
| D104 | `cobraout` and `Stat()` (slice-3b final review S1) | An `os.Stdout`/`os.Stderr` selector that is the receiver of a `.Stat()` call is exempt, as the receiver of `.Fd()` already is (§6.4). `.Name()` and every other method stay reported. Lands in task 3c-2 | jacaudi (2026-10-02, option 1 of 3). `os.File.Stat` "returns the FileInfo structure describing file" (go doc) and writes nothing; `Stat()` with `Mode()&os.ModeCharDevice` is the stdlib-only TTY and pipe check (fleet-cli `internal/index/output.go:146`). No idiom needs `Name()` in a handler (YAGNI) |
| D105 | `cobraout`: a root command passed to a call (slice-3b final review S3) | In §6.4, a variable that is an argument of any call in the function that defines it is unresolvable, and nothing is reported. This covers the root variable in `C` and the variable a `return` in `F` returns. A method call on the variable (`root.AddCommand(…)`) does not count. Lands in task 3c-2 | jacaudi (2026-10-02, option 1 of 3; the others were the caller only, and no change). The callee may set `SilenceUsage`, which a per-function search cannot see; vet's bar for a check is precision (`cmd/vet/README`). Accepted cost: a root handed to a wrapper (a doc generator, `fang.Execute(ctx, root)`) is not checked. All three corpus roots are built with `root.AddCommand(…)` only, so no finding changes |
| D106 | Shared identity helpers (amends D65, D94, D96; carried from the slice-3a and slice-3b final reviews) | A new `internal/objident` (§7.0) with `Predeclared`, `Builtin` and `PkgFunc`. It replaces `enumident.isIota`, the `isBuiltin` copies in `libpanic` and `sprintfbytes`, the builtin checks in `chandir` and `cobraout`, and the "package-level function of package P" guard in `cobraout`, `cobractx`, `sprintfbytes` and `secretfield`. `cobraident` exports `FuncDecls`, which replaces `cobraout.declOf`. `secretfield`'s `%p` check reads its format with `constident.String`. The refactor changes no finding. Analyzers may depend on `internal/objident` as well as on the D65, D94 and D96 lists. Lands as task 3c-1 | jacaudi (2026-10-02, option 1 of 3; the others were extending `typeident`, and leaving the copies). DRY tier A: five copies of one check and four of the other, and slice 3c's analyzers would add more. Canon: x/tools v0.50.0 single-sources the same checks in `internal/typesinternal/isnamed.go` (`IsTypeNamed`, `IsFunctionNamed`, `IsMethodNamed`). Two narrow spots are kept so that the refactor changes nothing: `sprintfbytes` sees only the qualified `fmt.Sprintf(…)` form, and `enumident` does not look through `(iota)` |
| D107 | Slice 3c's task list (amends §4.3) | Two leading tasks: 3c-1 is the D106 refactor, and 3c-2 the cobra follow-ups (D104, D105, D108, D109). The six test rules follow as 3c-3 to 3c-8, and the closing task is 3c-9 | jacaudi (2026-10-02, option 1 of 3; the others were one combined task, as D92 was for slice 3b, and a later slice). A pure refactor keeps its own review and blind A/B, and the six new analyzers use the shared helpers from their first commit |
| D108 | Three message wordings (slice-3b final review minors) | `flagname`'s shorthand message says "is more than one ASCII character" (§6.1). `cobrahelp`'s says "runnable command without <X>; set <X>, agents read help text", and its `Doc` and TR row say "without `Long` or `Example`" (§6.3). `cobractx`'s says "use cmd.Context(), or context.WithoutCancel(cmd.Context()) for work that must outlive cancellation", and cites Google's best practices (§6.5). No finding changes. Lands in task 3c-2 | jacaudi (2026-10-02, "approve all three"). pflag's own message is `%q shorthand is more than one ASCII character` (`pflag@v1.0.9/flag.go:890`), and the check counts bytes. "add them" did not agree with one missing field. The rule's sentence is in Google's Best Practices under "Complex command-line interfaces": "cobra command functions should use `cmd.Context()` to obtain a context rather than creating their own root context with `context.Background`" |
| D109 | `cobrahelp`: three `Short` edge cases (slice-3b final review minors) | `Short` is judged after its surrounding white space is trimmed. The lower-case check is skipped when the first word contains an upper-case letter (`gRPC`, `iOS`, `eBPF`). A trailing `...` is still a period (§6.3). Lands in task 3c-2 | jacaudi (2026-10-02, option 1 of 4). kubectl conventions: "Short descriptions should start with an uppercase case letter and not have a period at the end of a sentence". Google's Decisions list the English usage as "gRPC" and "iOS". The remaining false positive is an all-lower-case name (`kubectl`, `etcd`) as the first word |
| D110 | `internal/testident` (amends D65) | A new helper (§7.0) for the four test rules that ask "is this call method M of package `testing` on a `testing.T`, `B`, `F` or `TB`". The method is resolved through go/types: the value may be reached through a struct that embeds one of those types, an interface that embeds `testing.TB`, or a type parameter constrained by it. It also holds testify's two assertion package paths. Analyzers may depend on it. Task 3c-4, its first consumer, creates it | jacaudi (2026-10-02, option 1 of 3; the others were the static type of the receiver expression only, and no shared package). `t.Fatal` and `b.Fatal` resolve to the same method of the unexported `testing.common`, so the callee cannot tell `T` from `B`, and `fatalloop` must ignore `B`. The same principle as D101; the narrower reading misses a wrapper struct in three rules |
| D111 | `testpanic` in `Must*` helpers and `init()` | Reported. §7.6 exempts recovering functions only; `libpanic`'s `Must*` and `init()` exemptions (§5.6, D79) do not apply in test files | jacaudi (2026-10-02, option 1 of 3). Uber: "Even in tests, prefer t.Fatal or t.FailNow over panics"; a test helper takes `t`. Accepted cost: a panicking `init()` in a test file is reported twice, by gochecknoinits and by `testpanic`. Exempting both would remove one corpus hit (stormglass `mustTime`) |
| D112 | Readings of §7.1–§7.5, and two corrections | (1) `integtag`: only a `//go:build` line before the package clause counts, a legacy `// +build` line does not, and a line that fails to parse is not reported; one more analysistest run sets the `integration` tag. (2) `testifymix`: any import form counts, and helpers and subtests in the file are checked. (3) `testrelpath`: package-level `os` functions only; flags are tested against the analyzed program's `os` constants; `t.Chdir` exempts its whole function declaration; the message quotes the path as written. (4) `assertreuse`: the variable is a local with exactly one assignment, from `New` on a `*testing.T` parameter; only function declarations are walked; a position is reported once. (5) `fatalloop`: the setup shape is exactly `if <ident> != nil`, with the call directly in that body. The wording is in §7.1–§7.5. Corrections: GS-29's cell keeps `usetesting (MkdirTemp, CreateTemp, Chdir)` (§9.4), and `internal/panicident` exports only the recover walk (§7.0) | jacaudi (2026-10-02, "approve all"). Each reading is the conservative one, which reports less, except the `// +build` case: that follows §7.1's text, and gofmt has written the `//go:build` line since Go 1.17. All were found by building the six analyzers in a scratch copy before the plan was written |
| D113 | `scope.TestFiles` (slice-3c plan gate 1, principles review B1) | `internal/scope` gains `func TestFiles(pass *analysis.Pass) []*ast.File`: the pass's `_test.go` files, generated files excluded (§7). The six test rules and `benchloop` range over it. Task 3c-3 adds it and switches `benchloop` | jacaudi (2026-10-02, option 1 of 3; the others were the new rules only, and leaving the copies). The selection was written into five new analyzers and already existed in `benchloop`: six copies of one rule, past DRY tier A and the Rule of Three. No new package, and no finding changes |
| D114 | `testident.IsPtr` replaces `IsT` (principles review S1; amends D110 and §7.0) | `func IsPtr(t types.Type, recv Receiver) bool` reports whether `t` is a pointer to the testing type `recv` names. `assertreuse` asks for `T`. `benchloop`, whose own copy of the check goes, asks for `B`; task 3c-4 switches it | jacaudi (2026-10-02, option 1 of 2; the other was keeping `IsT` and recording `benchloop` as out of scope). `IsT` had one caller and a twin in `benchloop`, so the `testing` import path had two homes |
| D115 | `testident.Method` uses the static receiver type (principles review S2; amends D110) | The testing type is decided from the static type of the receiver expression, not by walking embedded fields. A struct that embeds `*testing.T`, `B` or `F` is not recognised. An alias, a method expression, an interface that embeds `testing.TB`, a type parameter constrained by it and a struct that embeds `testing.TB` still are. Known gap: a test harness that wraps `*testing.T` in a struct is unchecked by `testifymix`, `assertreuse` and `fatalloop`. In `testrelpath` the same gap reports more: a `Chdir` called through such a wrapper does not exempt its function (§7.3; jacaudi, 2026-10-02, plan gate 2, option 1 of 2) | jacaudi (2026-10-02, option 1 of 2; it reverses D110's reading on new evidence). None of the 264 `_test.go` files in the three corpora embeds a testing type in a struct, and the walk cost 26 lines: YAGNI, as D102 declined a shape "none of the three corpora contains" |
| D116 | D105 covers only the variable passed directly (slice-3c plan gate 1, S1) | A root command that reaches a callee indirectly is still followed and reported: inside a composite literal (`setup(app{root: root})`), through another variable (`alias := root; configure(alias)`), or in a slice. §6.4 lists it as a known false positive with its nolint text | jacaudi (2026-10-02, option 1 of 2; the other was treating any bare use of the variable as an escape). None of the three corpora has these shapes (YAGNI, as D102 and D115), and the wider rule would leave more roots unchecked |
| D117 | `fatalloop`: `else if err != nil` is the setup shape (plan gate 1, S2) | `else if <ident> != nil { t.Fatal… }` is exempt: an `else if` is an `if` with that condition. A plain `else` branch is reported (§7.5) | jacaudi (2026-10-02, option 1 of 2). §7.5's Exempt bullet already covers it, and it reports less; the Readings bullet's "an `else` branch" meant a plain `else` |
| D118 | "The type is exactly `error`" stays at two copies (plan gate 1, S4) | `enumtext.isError` and one line in `fatalloop` are left as they are. A third copy extracts it | jacaudi (2026-10-02, option 1 of 2; the other was `typeident.IsError`). It is one line of go/types idiom, shared shape rather than knowledge that changes; the Rule of Three allows a second copy |
| D119 | Slice 3c's four text fixes (slice-3c final review minors 1–4) | Slice 3d gains a leading task 0 (§4.4) that changes no finding: (1) RULES.md GS-29's cell names the writes `testrelpath` does not report (§9.4). (2) `integtag`'s `Analyzer` doc comment, its TR Rule cell and §7.1 say why a legacy `// +build` line alone is reported; the message is unchanged. (3) `cobrahelp`'s string of missing field names is renamed `names`, so it no longer shadows the `fields` map. (4) `objident.Builtin`'s doc says a predeclared type name matches a conversion (§7.0); the code is unchanged. Wording in §4.4 | jacaudi (2026-10-02, the recommended option on each of three questions). (1) `testrelpath` matches package `os` calls only (`objident.PkgFunc`) from a fixed list, and §7.3's `t.Chdir` exemption covers the whole function. (2) `go/build` (`build.go:1580`) falls back to `+build` when there is no `//go:build` line, so `go test` already skips such a file; the rule reports it because go-standards §8.1 requires the `//go:build` form, which gofmt has written since Go 1.17. (4) `Predeclared` matches any universe object, and `string` is a `*types.TypeName`; no caller passes a type name |
| D120 | Parked follow-ups from slice 3c | All four stay parked: the rule URL and `Doc` sentence in each analyzer; the decision range in RULES.md and the roadmap; `assertreuse`'s "(samber testing)" citation; D106's two narrow spots | jacaudi (2026-10-02, recommended). `TestAnalyzerURLsHaveRulesAnchors` already pins the URL contract; the range is final after task 3d-5; the citation names the canon source, as `fatalloop` and `testpanic` do; revive `dot-imports` already reports a dot-imported `fmt`, and `(iota)` has no corpus instance (YAGNI) |
| D121 | Readings of §8.1 (`optionstyle`) | The conservative or literal reading of each open case, listed under §8.1's Readings. A `Without…` name is reported like any other name that does not start with `With` | jacaudi (2026-10-03, "approve all"; `Without`: option 1 of 2). Found by prototyping the rule in a scratch copy. go-standards §5.1 says "Options are named `WithFoo`"; no canon blesses `Without`, and no corpus has one. Churn 0/0/0: stormglass's two option types comply, and `WithReadDB(db *sql.DB)` exercises the struct-pointer allowance |
| D122 | Readings of §8.4 (`buildererr`) | The conservative or literal reading of each open case, listed under §8.4's Readings | jacaudi (2026-10-03, "approve all"). Found by prototyping. None of the three corpora has a type with a `Build` method, so churn is 0 and only the fixtures show the rule's precision. The sticky error is the "Errors are values" pattern (Pike, Go blog, 2015: `errWriter` keeps the first error), and `bufio.Scanner.Err` works the same way |
| D123 | `versionvars` and a separate version package | Reported. A `package main` whose version information is injected into another package (`-X example.com/x/internal/version.Version=…`) still lacks §9.2's three variables. §8.3 lists it as a known gap with its suppression | jacaudi (2026-10-03, option 1 of 3; the others were exempting a `main` that imports a package declaring the names, and amending §9.2 to allow a version package). Canon allows both layouts: goreleaser's default ldflags are `-s -w -X main.version={{.Version}} -X main.commit={{.Commit}} -X main.date={{.Date}} -X main.builtBy=goreleaser`, while Prometheus (`common/version`, "Populated at build-time") and Kubernetes (`component-base/version`, "set by the build process with ldflags -X") inject into a version package. go-standards §9.2 chooses `main`. Three of the four corpus hits are this shape (fleet-cli `main.go`, diyddns's two `cmd/` mains) |
| D124 | Readings of §8.3 (`versionvars`) | The conservative or literal reading of each open case, listed under §8.3's Readings | jacaudi (2026-10-03, "approve all"). Found by prototyping. A probe confirmed `go doc cmd/link`: `-X` sets only a string variable that is uninitialized or initialized to a constant string, so a `const version` keeps its value, and a variable initialized by a call is silently left unset |
| D125 | `ConnectAll`'s timeout parameter (corrects §8.2) | `ConnectAll` takes `timeoutSeconds int`, not a `time.Duration`, so `up083.go` keeps its single `import "fmt"` | jacaudi (2026-10-03, option 1 of 2; the other was keeping `time.Duration` and correcting the text). §8.2 said the grouped import adds one line; it adds three, which would move `optionstyle`'s two golden lines in task 3d-2. With the import unchanged no existing line moves, as §8.2 intends. The parameter order avoids two adjacent parameters of one type, so gocritic's `paramTypeCombine` has nothing to suggest |
| D126 | D118's third copy ("the type is exactly `error`") | `internal/typeident` gains `func IsError(t types.Type) bool`, true for the predeclared `error` type or an alias of it, with a table test. Task 3d-1 adds it, because `optionstyle` is the third copy, and switches `enumtext` and `fatalloop` to it with no finding change; `buildererr` (task 3d-3) uses it too. Analyzer boundaries are unchanged: `typeident` is already on D65's list | jacaudi (2026-10-03, option 1 of 3; the others were a separate refactor task first, and keeping four copies). D118 said a third copy extracts it and named `typeident.IsError`; the helper lands with its first new consumer, as D113's and D110's did |
| D127 | The §9.2 build-info fallback compares with `(devel)` (corrects §10.11) | `buildVersion` falls back to `info.Main.Version` only when it is not `"(devel)"`, so an unstamped build keeps `version`'s `"dev"` | jacaudi (2026-10-03, option 1 of 2). The go command records the main module's version as `(devel)` whenever none is known, never as `""` (`cmd/go/internal/load/pkg.go`, `setBuildInfo`), so §10.11's `!= ""` test was always true and a `go run` printed `(devel)`. Found by running the snippet in the slice-3d scratch copy |
| D128 | go-standards §5.1's pointer rule names every non-struct type (corrects §10.11) | §5.1 says "Options take values, not pointers to any non-struct type" in place of "not pointers to basic, slice, map or func types". No finding changes | jacaudi (2026-10-03, "§5.1 fix, then D72 yes"; slice-3d final review S2). `optionstyle` reports a pointer to any type whose underlying type is not a struct (§8.1, D121), so a pointer to an interface, array, channel, type parameter or pointer is reported too; the old text let a reader conclude `*io.Reader` is allowed. Applied on `main` after the slice-3d merge, before the D72 copy |
| D129 | The D76 exclusion's scope is stated (slice-3d final review S1) | The exclusion stays as it is: it matches gochecknoglobals' message only, with no `path:`, so `commit` and `date` are accepted in every package, not only in `main`. Its `# deviation:` head comment (§8.3) and RULES.md GS-18's Enforced-by cell say so. No finding changes | jacaudi (2026-10-03, option a of 3; the others were a `path: (^|/)main\.go$` limit, which would flag a `package main` that keeps the vars in another file although `versionvars` accepts it, and no change). The final review's probe showed a library package's `var commit` and `var date` going unreported while `var other` was reported |
| D130 | §8.4's known gap is recorded in §8.4 (corrects a dangling pointer) | §8.4's known-gap bullet says the gap is recorded there, in place of "§9.4 records it". RULES.md TR-buildererr describes only what the rule reports and stays ENFORCED. No finding changes | jacaudi (2026-10-03, option 1 of 3; the others were a "missing:" clause on TR-buildererr with ENFORCED → PARTIAL, and no change). Slice-3d gate finding: §9.4 has no `buildererr` row, because `buildererr` has no GS row (§9.5) |

## 4. Slices and task order

Each slice is one plan and one run. Tasks run serially (SDD), and every task ends with `task ci`
green and one commit (D73). The churn column gives the probe's estimate (stormglass / fleet-cli /
diyddns / go-tricorder); the builder measures the real figure (§11.2). The golden column is the
expected upstream golden size after the task. A different count means some line is neither §9.1
evidence nor a §9.2 suppression, and the builder investigates it; it never forces the count.

### 4.1 Slice 3a — enums, security, panics (10 tasks)

| # | Task | Kind | Est. churn | Golden |
|---|---|---|---|---|
| 1 | `internal/enumident` extracted from `enumstringer` (§5.0) | refactor (A/B on `enumstringer.go`) | 0 | 214 |
| 2 | `internal/cobraident` (§5.0); `cobrarune` switches to `cobraident.IsCommand` | new + refactor (A/B on `cobrarune.go`) | 0 | 214 |
| 3 | 3a docs: §10.1–§10.5, §10.7, §10.8; snippet edits; the 12-factor mapping; the forbidigo Viper message (D77); the RULES.md header line and GS-27/GS-34/GS-49 rows (§9.5); README internal-package list (§12) | docs + snippets + config | 0 | 214 |
| 4 | `cobravar` (§5.1) | new | 0/0/0/0 | 214 |
| 5 | `enumtext` (§5.2) | new | 0/3/4/0 | 214 |
| 6 | `strenumcodec` (§5.3) | new | ~0 | 214 |
| 7 | `srvtimeout` (§5.4) | new | ≤ 2/0/1/0 | 214 |
| 8 | `secretfield` (§5.5) | new | 0/0/2/0 | 214 |
| 9 | `libpanic` (§5.6) | new | 0/1/3/0 | 217 |
| 10 | 3a closing: roadmap, README rule count (§12) | docs | — | 217 |

Task 3 runs before `enumtext`, so go-tricorder's own lint stays at 0 when that analyzer lands.

### 4.2 Slice 3b — Cobra (7 tasks)

| # | Task | Kind | Est. churn | Golden |
|---|---|---|---|---|
| 0 | `strenumcodec` skips a type named `Secret` (D92; §5.3): one guard, a fixture with a two-constant redacting `Secret` (no report), RULES.md TR-strenumcodec Source cell gains D92. The name becomes `typeident.SecretName`, which `secretfield` uses too (D98) | fix | 0 | 217 |
| 1 | `internal/constident` (§6.0, D96), `internal/flagident` (§6.0, D94) and `flagname` (§6.1) | new | 0 | 217 |
| 2 | `internal/varident` (§6.0, D94) and `persistflag` (§6.2), and removal of the forbidigo `^cobra\.Command\.PersistentFlags$` pattern | new + config | 0 | 217 |
| 3 | `cobrahelp` (§6.3) | new | 0/≤ 27/7/0 | 217 |
| 4 | `cobraout` (§6.4), with `cobraident.Handlers` returning outermost bodies (D97) | new | ~0, plus the `Execute` check (unmeasured) | 217 |
| 5 | `cobractx` (§6.5) | new | 0/0/1/0 | 218 |
| 6 | 3b closing: §10.9, §10.13 and §10.14 text, roadmap, README rule count and internal-package list (§12) | docs | — | 218 |

### 4.3 Slice 3c — tests (9 tasks)

| # | Task | Kind | Est. churn | Golden |
|---|---|---|---|---|
| 1 | `internal/objident` (§7.0, D106): `enumident`, `libpanic`, `sprintfbytes`, `chandir`, `cobraout`, `cobractx` and `secretfield` switch to it; `cobraident.FuncDecls` replaces `cobraout.declOf`; `secretfield`'s `%p` check reads its format with `constident.String` | refactor (A/B on the rewritten files) | 0 (no finding changes) | 218 |
| 2 | Cobra follow-ups: `cobraout` exempts `Stat()` (D104) and gives up on a root passed to a call (D105); the three message wordings (D108); `cobrahelp`'s `Short` edge cases (D109) | fix | 0 | 218 |
| 3 | `scope.TestFiles` (§7, D113; `benchloop` switches to it) and `integtag` (§7.1) | new | ≤ 2/0/0/0 | 218 |
| 4 | `internal/testident` (§7.0, D110, D114, D115; `benchloop` switches to `IsPtr`) and `testifymix` (§7.2), and testify added to `e2e/testdata/current/go.mod` | new | 0 | 218 |
| 5 | `testrelpath` (§7.3) | new | low, unmeasured | 218 |
| 6 | `assertreuse` (§7.4) | new | 0 | 218 |
| 7 | `fatalloop` (§7.5) | new | 17/29/33/0 | 219 |
| 8 | `internal/panicident` (§7.0, D88) and `testpanic` (§7.6) | new | 4/0/8/0 | 220 |
| 9 | 3c closing: §10.10 text, roadmap, README rule count and internal-package list (§12) | docs | — | 220 |

Tasks 1 and 2 are follow-ups from the slice-3a and slice-3b final reviews (D107). Task 1 runs
first, so the six new analyzers use the shared helpers from their first commit.

### 4.4 Slice 3d — constructors and build (6 tasks)

| # | Task | Kind | Est. churn | Golden |
|---|---|---|---|---|
| 0 | Slice-3c text fixes (D119), below | fix | 0 (no finding changes) | 220 |
| 1 | `optionstyle` (§8.1) | new | 0 | 222 |
| 2 | revive `argument-limit [5]` with its `_test.go` exclusion (§8.2, D82); the `up083` fixture gains `ConnectAll` (D125) | config | 5/10/26/0 | 223 |
| 3 | `buildererr` (§8.4), with the §10.6 text (§5.2 and Appendix D) | new + docs | ~0 | 223 |
| 4 | `versionvars` (§8.3), with the D70 snippet change (§10.12) and the D76 exclusion | new + config + docs | 1/1/2/0 | 223 |
| 5 | 3d closing: §10.11 text, roadmap Phase 3 done, README rule count | docs | — | 223 |

`buildererr` moved from 3a to 3d (gate review) so that its §5.2 and Appendix D text sits with
§5.1's, in the constructors slice.

Task 0's wording (D119):
- **RULES.md GS-29**, the Enforced-by cell becomes: "usetesting (MkdirTemp, CreateTemp, Chdir);
  tricorder `testrelpath` — missing: computed relative paths (concatenations and other non-constant
  forms), the `os` writers it does not list (`os.Link`, `os.Truncate`, `os.Chmod`, `os.Chtimes`),
  `ioutil.WriteFile`, and a write before `t.Chdir` in the same function". §9.4's GS-29 row is
  amended to match.
- **`integtag`'s `Analyzer` doc comment** becomes: "Analyzer reports an _integration_test.go file
  whose //go:build line does not require the integration tag. A file with only a legacy // +build
  line is reported too: go-standards §8.1 requires the //go:build form, which gofmt has written
  since Go 1.17." The TR-integtag Rule cell gains, at its end: " (a legacy `// +build` line alone
  is reported: go-standards §8.1 requires the `//go:build` form)". The `Doc` string and the message
  are unchanged.
- **`cobrahelp`**: in the function that reports missing help fields, the local
  `fields := strings.Join(missing, " and ")` is renamed `names`, at its declaration and both uses.
- **`objident.Builtin`'s doc comment** becomes: "Builtin reports whether call invokes the
  predeclared identifier name, looking through parentheses around the callee. name is normally a
  builtin function such as panic; a predeclared type name such as string matches a conversion."

## 5. Slice 3a

These points apply to every analyzer in this design (Phase 1 §4.2):
- The rule ID is `Analyzer.Name`, and the message has the form `"<what is wrong>; <what to do> (<source ref>)"`.
- Generated files are skipped via `scope.Files`.
- `URL` is `https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-<name>`.
- No analyzer has a version gate. analysistest follows D91: stdlib-only analyzers use a
  module-layout `testdata/a/go.mod`; analyzers with third-party stubs use GOPATH
  `testdata/src/<pkg>/…` with minimal stubs under `testdata/src/github.com/…`, as `cobrarune`'s
  cobra stub does.
- Types are always resolved through `go/types` (`typeident`, `cobraident`), never by identifier text.
- No analyzer offers a fix.
- "Reports at" is the `pass.Reportf` position.

### 5.0 Shared helpers (D65)

**`internal/enumident`** (package doc: "Package enumident detects sequential iota enum types (design
D30), for the analyzers that check them"):
- `func EnumType(pass *analysis.Pass, gd *ast.GenDecl) *types.TypeName` is `enumstringer`'s
  `enumType`, moved verbatim together with its helpers `localIntegerType`, `countOfType`,
  `isSequentialIota` and `isIota`, which stay unexported. From slice 3c on (D106), `isIota` is
  replaced by `objident.Predeclared`.
- `enumstringer` keeps `run` and `hasString` and calls `enumident.EnumType`. Its behaviour and
  tests are unchanged.
- The package gets its own table test that moves the D30 cases. Those cases stay in
  `enumstringer`'s analysistest data too.

**`internal/cobraident`** (package doc: "Package cobraident identifies cobra commands and their
handler functions, for the analyzers that check them"):
- `func IsCommand(t types.Type) bool` returns `typeident.IsOrPtr(t, "github.com/spf13/cobra", "Command")`.
- `func IsHandlerField(name string) bool` is a `switch` over `Run`, `RunE`, `PreRun`, `PreRunE`,
  `PostRun`, `PostRunE`, `PersistentPreRun`, `PersistentPreRunE`, `PersistentPostRun` and
  `PersistentPostRunE`. It is a function, not a global slice, because gochecknoglobals only
  exempts `Analyzer` under `analyzers/` (`config/golangci.yml:454-458`).
- `func Handlers(pass *analysis.Pass, files []*ast.File) []*ast.BlockStmt` returns every handler
  body found in `files`, deduplicated, in source order. From slice 3b on (D97) a body nested inside
  another returned body is left out, because walking the outer body covers it. A handler is:
  - a key `k` with `IsHandlerField(k)` in a composite literal whose type satisfies `IsCommand`; or
  - an assignment `x.<k> = v` where `IsCommand(type of x)` and `IsHandlerField(k)`.

  For `v`:
  - a `*ast.FuncLit` contributes its body;
  - an identifier, or a selector (method value), resolving to a `*types.Func` whose declaration is
    in `files` contributes that `FuncDecl`'s body;
  - anything else is skipped: a func from another package, a variable, a call.
- `func FuncDecls(pass *analysis.Pass, files []*ast.File) map[*types.Func]*ast.FuncDecl` is
  exported from slice 3c on (D106, §7.0). `Handlers` and `cobraout` use it.
- Tests use analysistest-style fixtures over a cobra stub, covering: a literal handler, a method
  value, a same-package func, a cross-package func (skipped), the assignment form, and dedup of a
  func referenced twice.
- `cobrarune`: `isCommand` is deleted, and its two call sites call `cobraident.IsCommand`.
  Behaviour and tests are unchanged.

### 5.1 `cobravar` (GS-19; go-standards §6)
- **Flags:** each name in a top-level `var` declaration whose object type satisfies
  `cobraident.IsCommand`.
- **Ignores:**
  - `_`;
  - local variables;
  - struct fields;
  - slices, maps and funcs of commands;
  - `_test.go`.
- **Reports at:** the variable's name.
- **Message:** `package-level cobra command var <name>; build it in a newXxxCmd() constructor (go-standards §6)`.

### 5.2 `enumtext` (GS-6; go-standards §4.2; D62)
- **Detection:** `enumident.EnumType`.
- **Flags:** such a type, with an exported name, that lacks either method (matched by name and exact
  signature):
  - `MarshalText() ([]byte, error)` in the **value** method set;
  - `UnmarshalText([]byte) error` in the **pointer** method set.
- **Ignores:** unexported enum types; `package main` (D86); bitmasks and computed units (D30);
  `_test.go`.
- **Reports at:** the type spec's name, once per type. This is the same position as
  `enumstringer`, so one `//nolint:tricorder` covers both rules. That is intended: both describe
  the same enum.
- **Message:** `iota enum <T> lacks <X>; implement encoding.TextMarshaler and TextUnmarshaler so every encoding carries the name (go-standards §4.2)`,
  where `<X>` is `MarshalText`, `UnmarshalText` or `MarshalText and UnmarshalText`.

### 5.3 `strenumcodec` (GS-8; go-standards §4.3; D71)
- **String enum:** a package-level named type declared in the package whose underlying type is
  `string`, with **at least two** package-level constants of that type in non-test files. This is
  D30's two-constant floor, so a type with one constant (for example a `Secret` default) is not an
  enum.
- **Flags:** a method declared on the type (value or pointer receiver) named `MarshalJSON`,
  `MarshalText` or `UnmarshalJSON`.
- **Ignores:** `UnmarshalText` (validation, §4.3); a type named exactly `Secret` (D92, from slice 3b: its
  `MarshalJSON`/`MarshalText` redact, §15.2); `_test.go`.
- **Reports at:** the method's name.
- **Messages:**
  - `MarshalJSON`/`MarshalText`: `string enum <T> declares <M>; a string enum already marshals as its value, so delete it (go-standards §4.3)`.
  - `UnmarshalJSON`: `string enum <T> declares UnmarshalJSON; validate in UnmarshalText, which encoding/json, viper's TextUnmarshallerHookFunc and flag.TextVar all call (go-standards §4.3)`.

### 5.4 `srvtimeout` (GS-52, SR-4; go-standards §13.1)
- **Flags:** a keyed composite literal of type `net/http.Server` (value or `&`) where any of
  `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout` and `IdleTimeout` is missing or set to a
  constant ≤ 0.
- **Reports** (the D42(6) shape, as `httptimeout` does):
  - each key set to a constant ≤ 0, at the key: `<Field> <= 0 leaves it unset (0 falls back to ReadTimeout or no limit; negative disables it); set a positive duration (go-standards §13.1)`.
    The wording is exact for all four fields: a zero `ReadHeaderTimeout` or `IdleTimeout` falls
    back to `ReadTimeout` (`net/http/server.go:3072-3091`, canon audit correction 3);
  - the missing keys, once, at the literal: `http.Server without <missing>; set ReadHeaderTimeout, ReadTimeout, WriteTimeout and IdleTimeout (go-standards §13.1)`.
    `<missing>` lists the missing keys in that order, joined by `, `.
- **Ignores:**
  - non-constant values;
  - positional literals (vet `composites` reports them);
  - `_test.go` (httptest servers);
  - assignments after construction.
- **Known overlap:** gosec G112 reports only when neither `ReadHeaderTimeout` nor `ReadTimeout`
  is keyed. Where both fire, both findings are accepted, as with `tlsfloor` and G402.
- **Streaming and large uploads (D83):** not a false positive. The server keeps all four
  timeouts, and the handler extends its own deadline with
  `http.NewResponseController(w).SetWriteDeadline(time.Time{})` (or `SetReadDeadline` for an
  upload), as go-standards §13.1 says (§10.8). No suppression is needed.

### 5.5 `secretfield` (go-standards §15.2; D40, D60)
- **Secret type:** a named type whose name is exactly `Secret` (`typeident.SecretName` from slice
  3b on, D98) and whose underlying type is `string` or `[]byte`, from any package.
- **Flags:**
  1. **Unexported Secret field.** A package-level named struct type with an unexported field of
     type `Secret` or `*Secret`, whose **value** method set lacks `Format(fmt.State, rune)` or
     `LogValue() log/slog.Value`. Methods are matched by name and signature, with parameter and
     result types checked via `typeident.Is`. The value method set is required because fmt skips
     a pointer-receiver `Format` for a value (verified by the gate).
     - **Reports at:** the struct type's name, once per type, naming the first such field.
     - **Message:** `struct <T> holds a Secret in unexported field <f>; fmt and slog bypass its redaction, so implement Format and LogValue on <T> (go-standards §15.2)`.
  2. **`%p` on a Secret.** A call to `fmt.Printf`, `fmt.Sprintf`, `fmt.Fprintf`, `fmt.Errorf` or
     `fmt.Appendf` where:
     - the format argument is a constant string;
     - the format has no explicit argument index (`[n]`) and no `*` width or precision;
     - a `%p` verb consumes an argument of a Secret type whose underlying type is `string`.

     A `[]byte` Secret under `%p` prints an address, and a `*Secret` prints a pointer; neither
     leaks (verified by the gate).
     - **Reports at:** that argument.
     - **Message:** `%p prints a Secret's raw value; use %v (go-standards §15.2)`.
  3. **Config-struct heuristic.** A package-level named struct type with at least one field whose
     tag has a `mapstructure` key. Each of its fields is reported when all of these hold:
     - its type's underlying type is `string` or `[]byte`, and it is not a Secret type;
     - its lower-cased name contains `password`, `passwd`, `secret`, `token`, `apikey`,
       `privatekey` or `credential`;
     - its lower-cased name does **not** end in `hash`, `sealed`, `id`, `ref`, `url`, `uri`,
       `path`, `file`, `name`, `endpoint` or `env`. These suffixes name a secret's location or
       digest, not its value (`TokenURL`, `PasswordFile`, `SecretName`).
     - **Reports at:** the field's name.
     - **Message:** `config field <f> looks like a secret; make it a Secret (go-standards §15.2)`.

     Measured on the corpora: diyddns `SecretKey` and `ClientSecret`; nothing else.
- **Ignores:**
  - `_test.go`;
  - exported Secret fields (fmt reaches their `Format`, and `encoding/json` their `MarshalJSON`).

### 5.6 `libpanic` (UP-47, EG-ER6, UP-19's naming clause; go-standards §4.5)
- **Flags:** a call to the builtin `panic` in a non-test file of a package whose name is not `main`.
- **Exempt:**
  - **`Must*` functions.** The enclosing `FuncDecl`'s name is `Must` or `must`, or starts with
    `Must`/`must` followed by an upper-case letter or a digit.
  - **Recovering functions.** Walk outward from the call through each enclosing `FuncLit` up to and
    including the enclosing `FuncDecl`. The call is exempt if any of those functions' bodies
    contains a call to the builtin `recover` anywhere, nested literals included. This covers the
    panic-to-error pattern and log-then-re-panic in a deferred literal.
  - **`init()` functions (D79).** A call whose enclosing `FuncDecl` is a package-level `init`
    function. gochecknoinits already reports every `init`, so a second report would be noise.
- **Reported, deliberately:**
  - panics in any `FuncLit` assigned to a package-level var, including an immediately invoked one
    that runs at init time (D85): write `regexp.MustCompile(…)` or a `mustX` helper instead;
  - panics in test-support packages that are not `_test.go` files, such as `oidctest` (D87);
  - invariant and API-misuse panics (`panic("unreachable")`), which Google's GB#when-to-panic
    allows and go-standards §4.5 does not (D79). Suppress a genuine invariant with
    `//nolint:tricorder // libpanic: invariant <why>`.
- **Reports at:** the `panic` call.
- **Message:** `panic in library code; return an error, or move it into a Must* function (go-standards §4.5)`.
- **Known strictness:** Effective Go's `regexp` pattern panics in an internal helper and recovers in
  the exported caller, so the helper is reported. Suppress it with
  `//nolint:tricorder // libpanic: recovered in <Caller>`.
- **From slice 3c on** the recover walk is `panicident.Recovered` and the `panic` check is
  `objident.Builtin` (D88, D106, §7.0). The rule's behaviour is unchanged.

**Amended by Phase 5 D170:** the `Must*` name test is `panicident.IsMust`, shared with
`mustcall`; the rule's behaviour is unchanged (`docs/designs/2026-10-16-go-tricorder-phase5-design.md`
§5.0).

## 6. Slice 3b

### 6.0 Shared helpers (D94, D96)

**`internal/flagident`** (package doc: "Package flagident identifies the calls that define a pflag
flag, for the analyzers that check them"):
- `func Definer(pass *analysis.Pass, call *ast.CallExpr) (name, shorthand ast.Expr, ok bool)`
  implements §6.1's definer rule. It returns the call's `name` argument and its `shorthand`
  argument, which is nil when the definer has no `shorthand` parameter. A call whose argument count
  differs from the callee's parameter count is not a definer.
- Task 3b-1 creates it. Its consumers are `flagname` and `persistflag`.
- Tests use an analysistest-style fixture over a pflag stub, covering: method and package-level
  definers; a value receiver and an alias receiver; the non-definers `Lookup`, `Set`, `GetString`,
  `MarkDeprecated` and `MarkHidden`; a method value called through a variable (not a definer);
  stdlib `flag`; and a same-named method on a local type.

**`internal/varident`** (package doc: "Package varident resolves a local variable to the one value
assigned to it, for the analyzers that follow a value through a variable"):
- `func SoleValue(info *types.Info, body *ast.BlockStmt, v *types.Var) ast.Expr` returns the
  expression assigned to `v` by the only assignment to `v` in `body`, nested function literals
  included. It returns nil when `body` assigns `v` more than once or never, and when the one
  assignment gives `v` no expression of its own: a multi-value call, a range clause, `++`/`--` or
  an op-assignment such as `+=`. `:=`, `=` and `var x = e` are assignments; `var x T` is not.
  It follows only a variable that `body` itself declares (D100): for a parameter, a named result, a
  variable of an enclosing function or a package-level variable it returns nil.
- Task 3b-2 creates it. Its consumers are `persistflag` (§6.2's "local variable whose only
  assignment in the enclosing function is such a call") and `cobraout` (§6.4's identifier cases).
- Tests use an analysistest fixture with one case per shape above.

**`internal/constident`** (D96; package doc: "Package constident reads the constant value of an
expression, for the analyzers that check constant arguments and fields"):
- `func String(info *types.Info, e ast.Expr) (string, bool)` returns `e`'s value when `e` is a
  constant string expression. A nil `e` is not one.
- `func IsTrue(info *types.Info, e ast.Expr) bool` reports whether `e` is the constant `true`.
- Task 3b-1 creates it. Its consumers are `flagname`, `persistflag`, `cobrahelp` and `cobraout`.
- Tests use an analysistest fixture covering literals, named and typed constants, constant
  expressions, and non-constant and non-string values.

### 6.1 `flagname` (GS-21; go-standards §6)
- **Definer** (`flagident.Definer`, §6.0): a call to either:
  - a method whose receiver type is `github.com/spf13/pflag.FlagSet` or a pointer to it; or
  - a package-level function of package `github.com/spf13/pflag`;

  whose signature has parameters named `name` and `usage`. This covers all 157 `FlagSet`
  definers, e.g. `StringVarP(p *string, name, shorthand, value, usage string)`, and none of
  `Lookup`, `Set`, `Get*` or `MarkDeprecated`, as verified by the gate.
- **Flags:**
  1. The `name` argument is a constant string that doesn't match `^[a-z0-9]+(-[a-z0-9]+)*$`.
     - **At** the argument: `flag name <q> is not kebab-case; use lower-case words joined by '-' (go-standards §6)`.
  2. The signature has a `shorthand` parameter, and its argument is a constant string whose
     length in **bytes** is more than one (`len(s) > 1`, pflag's own check, `flag.go:889-892`;
     a single non-ASCII rune also panics).
     - **At** the argument: `flag shorthand <q> is more than one ASCII character; pflag panics on it at startup (go-standards §6)`
       (pflag's own words, D108).

  `<q>` is the Go-quoted value.
- **Ignores:**
  - non-constant arguments;
  - stdlib `flag` (depguard allows it only in `main`, UP-68);
  - `_test.go`.

### 6.2 `persistflag` (GS-20; go-standards §6, §7)
- **Flags:** a definer call (§6.1) on a persistent flag set whose `name` argument is a constant not
  in {`json`, `verbose`, `config`, `log-format`}. A persistent flag set is either:
  - the direct result of calling `PersistentFlags()` on a value satisfying `cobraident.IsCommand`.
    The callee is resolved through `go/types`, so a call through a struct that embeds a command
    counts (D101); or
  - a local variable whose only assignment in the enclosing function is such a call. The enclosing
    function is the enclosing function declaration; in a package-level initializer only the direct
    form above is decided (D99).
- **Ignores:**
  - non-constant names;
  - flag sets passed to another function or stored in a field (not decidable per function; GS-20
    stays PARTIAL for this, §9.4);
  - `_test.go`.
- **Reports at:** the `name` argument.
- **Message:** `persistent flag <q> is not a global concern; define it with cmd.Flags() (go-standards §6)`.
- **Config:** the same commit removes the forbidigo entry (pattern
  `^cobra\.Command\.PersistentFlags$` and its `msg`) from `config/golangci.yml`.

### 6.3 `cobrahelp` (GS-23; go-standards §6.2)
- **Flags**, on composite literals satisfying `cobraident.IsCommand`:
  1. `Short` is a constant string that ends in `.` after its surrounding white space is trimmed
     (D109). A trailing `...` is a period too.
     - **At** the value: `Short ends with a period; drop it (go-standards §6.2)`.
  2. `Short` is a constant string whose first rune, after the same trim, is a lower-case letter,
     unless its first word contains an upper-case letter (`gRPC`, `iOS`, `eBPF`; D109).
     - **At** the value: `Short starts lower-case; use sentence case (go-standards §6.2)`.
  3. The literal has a `Run` or `RunE` key and no `Hidden` key set to constant `true`, and `Long` or
     `Example` is missing or a constant `""`.
     - **At** the literal: `runnable command without <X>; set <X>, agents read help text (go-standards §6.2)` (D108),
       where `<X>` is `Long`, `Example` or `Long and Example`.
- **Known false positive (D102):** a literal with `Run` or `RunE` whose `Long` and `Example` are
  assigned afterwards. The literal is judged by its own keys. Suppress it with
  `//nolint:tricorder // cobrahelp: Long and Example set below`.
- **Known false positive (D109):** a `Short` whose first word is an all-lower-case name
  (`kubectl`, `etcd`). Suppress it with `//nolint:tricorder // cobrahelp: <name> is a proper noun`.
- **Ignores:**
  - non-constant values;
  - commands configured by assignment instead of a literal (their assigned fields are not checked);
  - Title Case inside `Short` (not decidable);
  - `_test.go`.

### 6.4 `cobraout` (SR-6; go-standards §6, §6.3)
**1. Handler writes.** Inside each `cobraident.Handlers` body, nested function literals included,
the analyzer reports:
- a selector resolving to the `os.Stdout` or `os.Stderr` variable of package `os`;
- a call to `fmt.Print`, `fmt.Printf` or `fmt.Println`;
- a call to the builtin `print` or `println`.

**At** the expression: `command handler writes to <X>; write to cmd.OutOrStdout() or cmd.ErrOrStderr(), not cmd.Print*, which goes to stderr (go-standards §6)`,
where `<X>` is `os.Stdout`, `os.Stderr`, `fmt.Print`, `fmt.Printf`, `fmt.Println`, `print` or
`println`.

**Exempt:** an `os.Stdout`/`os.Stderr` selector that is the receiver of a `.Fd()` or `.Stat()`
call: a TTY or pipe check such as `term.IsTerminal(int(os.Stdout.Fd()))`, or `os.Stdout.Stat()`
with `Mode()&os.ModeCharDevice` (canon audit correction 13; D104). Every other method, `.Name()`
included, is reported.

**2. Root `SilenceUsage`.** A call to `Execute`, `ExecuteC`, `ExecuteContext` or
`ExecuteContextC`, where the receiver `E` satisfies `cobraident.IsCommand`, in a function `C`.
`C` is the innermost function around the call, a declaration or a literal (D99).
The analyzer resolves `E` to a set of literals and a constructor function `F`:
- **`E` is a call to a same-package function or method `F` (D101).** Every `return` statement in `F` (nested
  function literals excluded) must return either a cobra.Command composite literal (`&` or not), or
  an identifier whose defining `:=`/`=` assignment in `F` is such a literal. The literals are
  those; otherwise `E` is unresolvable.
- **`E` is an identifier defined in `C`** by `:=` or `=` from:
  - such a literal: the literal set is that one literal, and `F` is `C`;
  - a call to a same-package function: resolved as in the first case.

  Anything else is unresolvable.
- **Unresolvable receivers** (a parameter, a field, a cross-package constructor) are **not
  reported**.
- **A variable passed to a call is unresolvable (D105).** When `E` is an identifier defined in
  `C`, or a `return` in `F` returns an identifier, and that variable is an argument of any call
  in the same function body, `E` is unresolvable: the callee may set `SilenceUsage`. Calls in
  nested function literals, conversions and builtin calls count. A method call on the variable
  (`root.AddCommand(…)`) does not.
- **Known false positive (D116).** Only the variable itself, passed directly, is covered. A root
  that reaches the callee inside a composite literal (`setup(app{root: root})`), through another
  variable (`alias := root; configure(alias)`) or in a slice is still followed and reported.
  Suppress it with `//nolint:tricorder // cobraout: SilenceUsage set in <helper>`.

A resolved call is reported when some literal in the set has no `SilenceUsage` key set to constant
`true`, **and** neither `C`'s body nor `F`'s body (nested function literals excluded) contains an
assignment to a `.SilenceUsage` selector with the constant `true`. The selector is matched by the
field object, `cobra.Command`'s `SilenceUsage`, however it is reached (D101).
- **At** the call's method name: `root command runs without SilenceUsage; set SilenceUsage: true so runtime errors don't print usage (go-standards §6.3)`.

This resolves diyddns's `rootCmd().Execute()` and `newRootCmd().ExecuteContext(ctx)`, and fleet-cli's
`root.ExecuteContext`.

**Ignores:** callees of handlers (only the handler bodies themselves); `_test.go`.

### 6.5 `cobractx` (UP-54's cobra clause; Google Go best practices #complex-command-line-interfaces)
- **Flags:** inside each `cobraident.Handlers` body, nested function literals included, a call to
  `context.Background` or `context.TODO`.
- **Reports at:** the call.
- **Message:** `command handler calls context.<X>(); use cmd.Context(), or context.WithoutCancel(cmd.Context()) for work that must outlive cancellation (Google Go best practices: complex command-line interfaces)`,
  where `<X>` is `Background` or `TODO` (D108).
- **Ignores:**
  - `_test.go`;
  - `main` outside handlers (go-standards §13.1's `main` legitimately calls `Background`).

## 7. Slice 3c

All six analyzers look only at `_test.go` files: each ranges over `scope.TestFiles(pass)`, the
pass's `_test.go` files with generated files excluded (D113). Task 3c-3 adds that function to
`internal/scope` and switches `benchloop`, which held the one earlier copy of the selection.
Tasks 3c-1 and 3c-2 come first (D107): the D106 refactor (§7.0) and the cobra follow-ups (§6.1,
§6.3–§6.5).

### 7.0 Shared helpers (D88, D106, D110, D114, D115)

**`internal/objident`** (D106; package doc: "Package objident identifies the object an expression
or a call denotes, for the analyzers that match predeclared identifiers and package-level
functions"):
- `func Predeclared(info *types.Info, e ast.Expr, name string) bool` reports whether `e` is an
  identifier that denotes the predeclared identifier `name`, such as `iota`. An identifier that a
  declaration shadows is not one. It does not look through parentheses.
- `func Builtin(info *types.Info, call *ast.CallExpr, name string) bool` reports whether `call`
  invokes the predeclared function `name`, such as `panic`, looking through parentheses around
  the callee. A predeclared type name such as `string` matches a conversion; no caller passes one
  (D119).
- `func PkgFunc(info *types.Info, call *ast.CallExpr, path string) string` returns the name of the
  function `call` invokes when that is a package-level function of the package whose import path
  is `path`. It returns `""` for anything else: a method, a builtin, a conversion, a function held
  in a variable, or a function of another package.
- Task 3c-1 creates it and switches the existing copies to it, changing no finding:
  - `Predeclared`: `enumident` (for `iota`).
  - `Builtin`: `libpanic` (`panic`, `recover`), `sprintfbytes` (`append`), `chandir` (`close`,
    `len`, `cap`) and `cobraout` (`print`, `println`).
  - `PkgFunc`: `cobraout` and `sprintfbytes` and `secretfield` (package `fmt`), and `cobractx`
    (package `context`).
- Two guards stay where they are, because they test something else: `flagident` matches a pflag
  method or function, and `cobraout`'s `os.Stdout` check matches a variable.
- Two narrow spots are kept, so the refactor changes nothing: `sprintfbytes` matches only the
  qualified `fmt.Sprintf(…)` form (not a dot import or a parenthesised callee), and `enumident`
  does not look through `(iota)`.
- Tests use an analysistest fixture with a probe analyzer, as `varident` does, covering: a builtin
  call, a parenthesised callee, a shadowed builtin, `iota` and a shadowed `iota`; a package-level
  function, a method of the same package, a same-named function of another package, a dot import,
  a function held in a variable, a conversion and a builtin.

**`cobraident.FuncDecls`** (D106): `func FuncDecls(pass *analysis.Pass, files []*ast.File)
map[*types.Func]*ast.FuncDecl` maps each function and method declared with a body in `files` to
its declaration. It is `Handlers`' existing lookup, exported; `cobraout` uses it to find its
constructor `F` (§6.4), in place of its own `declOf`.

**`internal/testident`** (D110, D114, D115; package doc: "Package testident identifies calls on the testing
package's types and names testify's assertion packages, for the analyzers that check tests"):
- `func Method(info *types.Info, call *ast.CallExpr) (recv Receiver, name string)` returns the
  testing type `call`'s method is called on and the method's name, when `call` invokes a method of
  package `testing` on a `testing.T`, `testing.B`, `testing.F` or `testing.TB` value. Otherwise
  `recv` is `""`. `Receiver` is a string type with the constants `T`, `B`, `F` and `TB`.
  - The method is resolved through go/types (`types.Info.Selections`). The static type of the
    receiver expression decides `recv` when it is, or points to, `testing.T`, `B` or `F`;
    otherwise a method whose own receiver is `testing.TB` gives `TB` (D115).
  - So these count: an alias; a method expression `(*testing.T).Fatal(t, …)`; an interface that
    embeds `testing.TB`; a type parameter constrained by `testing.TB`; a struct that embeds
    `testing.TB`.
  - These do not: a struct that embeds `*testing.T`, `B` or `F` (D115; a known gap, since no
    corpus has one); a method value called through a variable (`fail := t.Fatal; fail()`); a
    same-named method of another type; `testing.M` and `testing.PB` methods.
- `func IsPtr(t types.Type, recv Receiver) bool` reports whether `t` is a pointer to the testing
  type `recv` names (D114). `assertreuse` asks for `T`, and `benchloop` for `B`.
- `AssertPath` and `RequirePath` are the import paths `github.com/stretchr/testify/assert` and
  `github.com/stretchr/testify/require`.
- Task 3c-4 creates it. Its consumers are `testifymix`, `testrelpath`, `assertreuse`,
  `fatalloop` and `benchloop` (`IsPtr` only, D114).
- Tests use a module-layout analysistest fixture with a probe analyzer, with one case per shape
  above.

**`internal/panicident`** (D88, D112; package doc: "Package panicident finds the functions that
recover a panic, for the analyzers that report panics"):
- `func Recovered(info *types.Info, stack []ast.Node) bool` reports whether any function in
  `stack` recovers: each enclosing `FuncLit` and the enclosing `FuncDecl` whose body contains a
  call to the builtin `recover` anywhere, nested literals included. `stack` is the list of
  ancestors that `ast.PreorderStack` passes. It is `libpanic`'s walk (§5.6), moved with its
  behaviour unchanged.
- It exports nothing else: `libpanic` and `testpanic` find `panic` calls with `objident.Builtin`.
- Task 3c-8 creates it. Before moving the walk, the task adds fixtures to `libpanic` for a
  package-level recovering literal and for a walk that passes through a non-recovering literal
  (slice-3a handoff), and `libpanic`'s tests pass unchanged after it.
- Tests use a module-layout analysistest fixture with a probe analyzer.

### 7.1 `integtag` (GS-28; go-standards §8.1)
- **Flags:** a file whose base name ends in `_integration_test.go` where either:
  - it has no `//go:build` line before its package clause; or
  - `requiresTag(expr, "integration")` is false.

  `expr` is that line parsed with `go/build/constraint.Parse`.
- **`requiresTag(expr, tag)`:**
  - Let `others` be the other tags in `expr`.
  - It returns true iff `expr` evaluates **false** for every assignment of true/false to `others`
    when `tag` is false.
  - If `len(others) > 12` it returns true (no report), to bound the 2^n evaluation.
  - So `integration`, `integration && linux` and `integration && !windows` require the tag, while
    `integration || e2e`, `!windows` and `!integration` do not.
- **Why a truth table:** `config/golangci.yml:16-18` builds with `integration` and `e2e`, so tagged
  files **are** loaded and checked (the gate verified this). Analysistest loads no tags.
  `requiresTag` is therefore unit-tested directly with a table of those six expressions. Analysistest
  covers an untagged `x_integration_test.go` (reported) and an untagged plain `_test.go`
  (not reported). The `current/` fixture covers the tagged negative case under the real config.
  One more analysistest run sets `GOFLAGS=-tags=integration`, so a tagged file is loaded and
  proven unreported in the unit tests too (D112).
- **The constraint line (D112).** It is a `//go:build` line among the comments before the package
  clause. A line after the package clause, a line inside a `/* */` block and a legacy
  `// +build` line are not one, so such a file is reported. A `//go:build` line that fails to
  parse is not reported: the go command rejects that file. The go command still honours a
  `// +build` line when there is no `//go:build` line (`go/build`), so `go test` already skips
  such a file; it is reported because go-standards §8.1 requires the `//go:build` form, which
  gofmt has written since Go 1.17 (D119).
- **Reports at:** the package clause.
- **Message:** `integration test file lacks a //go:build integration constraint; add it so go test ./... skips it (go-standards §8.1)`.

### 7.2 `testifymix` (GS-31; go-standards §8.2)
- **Flags:** in a file that imports `github.com/stretchr/testify/assert` or
  `github.com/stretchr/testify/require`, a call to `Error`, `Errorf`, `Fatal`, `Fatalf`, `Fail` or
  `FailNow` whose receiver type is `*testing.T`, `*testing.B`, `*testing.F` or `testing.TB`.
- **Reports at:** the call.
- **Message:** `stdlib assertion t.<M> in a file that uses testify; use assert or require throughout the file (go-standards §8.2)`.
  It prints `t.` whatever the receiver is named.
- **Readings (D110, D112):**
  - the receiver is decided by `testident.Method` (§7.0);
  - any import of either package counts: renamed, dot and blank imports included;
  - a file that imports only another testify package (`mock`, `suite`) is not checked;
  - every such call in the file is reported, in helpers and subtests too.

### 7.3 `testrelpath` (GS-29; go-standards §8.1)
- **Path arguments checked:**
  - the first argument of `os.WriteFile`, `os.Create`, `os.Mkdir`, `os.MkdirAll`, `os.Remove` and
    `os.RemoveAll`;
  - the first argument of `os.OpenFile`, only when its flag argument is a constant that includes
    `os.O_WRONLY`, `os.O_RDWR`, `os.O_CREATE`, `os.O_APPEND` or `os.O_TRUNC`;
  - both arguments of `os.Rename`;
  - the second argument of `os.Symlink`.
- **Flags:** a checked argument that is either a constant string, or a `filepath.Join`/`path.Join`
  call whose arguments are all constant strings, when the resulting path, after
  `filepath.Clean(filepath.FromSlash(p))`, is relative (`!filepath.IsAbs`) and its first element is
  not `testdata`.
- **Ignores:**
  - any call inside a `FuncDecl` whose body calls `Chdir` on a `*testing.T`, `*testing.B`,
    `*testing.F` or `testing.TB` (Go 1.24's `t.Chdir` makes relative writes land in a directory
    the test owns, canon audit correction 11);
  - non-constant paths (anything built from `t.TempDir()`, or a concatenation; GS-29 stays PARTIAL
    for computed paths, §9.4);
  - `os.OpenFile` with a non-constant flag;
  - paths under `testdata/` (golden `-update`, §8.1).
- **Reports at:** the path argument.
- **Message:** `test writes to relative path <q>; use t.TempDir() (go-standards §8.1)`.
  `<q>` is the Go-quoted path as written, or the `Join` result, before it is cleaned.
- **Readings (D112):**
  - only the package-level functions are matched (`objident.PkgFunc`), never a method of the
    same name such as `os.Root`'s; a call whose arguments are one multi-value call is ignored;
  - the `os.OpenFile` flag is tested bitwise against the flag constants of the analyzed
    program's `os` package, because their values differ per GOOS;
  - the `Chdir` exemption (`testident.Method`) covers the whole function declaration, nested
    function literals included, wherever in it the `Chdir` call is; a call outside any function
    declaration has no exemption, and `os.Chdir` does not exempt;
  - a `Chdir` called through a struct that embeds `*testing.T` is not recognised (D115), so the
    function's relative writes are reported. Suppress it with
    `//nolint:tricorder // testrelpath: t.Chdir called through <wrapper>`.

### 7.4 `assertreuse` (SR-11; go-standards §8.2)
- **Flags:** all three of these hold:
  - a variable `v` is assigned from `assert.New(x)` or `require.New(x)` (testify, matched by
    package path), where `x` is a `*testing.T` parameter `P`;
  - `v` is referenced inside a function literal that is the second argument of a `Run` call on a
    `*testing.T`;
  - that literal's first parameter is a `*testing.T` other than `P`.
- **Reports at:** the first reference to `v` inside each such literal.
- **Messages:**
  - `assert.New`: `<v> is bound to the parent test; failures inside this t.Run are reported against the parent and the subtest shows PASS, so call assert.New(t) inside the closure (samber testing)`.
  - `require.New`: `<v> is bound to the parent test; a failure inside this t.Run stops the subtest and the rest of the parent, and is reported against the parent, so call require.New(t) inside the closure (samber testing)`.
    Verified by the canon audit: the subtest fails with "subtest may have called FailNow on a
    parent test", and the parent's remaining code and later subtests never run.
- **Readings (D110, D112):**
  - `v` is a local variable whose only assignment in the enclosing function declaration's body is
    the `New` call (`varident.SoleValue`, D100); a variable assigned again is not followed;
  - `x` is an identifier that denotes a parameter of type `*testing.T` (`testident.IsPtr`); a local
    copy of it, and a `testing.TB` parameter, are not followed;
  - the `Run` call is one where `testident.Method` returns `T` and `Run`, with two arguments;
  - only function declarations are walked: a test function held in a package-level variable, an
    assertion object held in a struct field, and a literal held in a variable and then passed
    to `Run` are not followed;
  - a position is reported once, however many qualifying literals enclose it.

### 7.5 `fatalloop` (UP-117; D69)
- **Flags:** a call to `Fatal`, `Fatalf` or `FailNow` with receiver type `*testing.T` or
  `testing.TB`, where walking outward from the call reaches a `for` or `range` statement before any
  `*ast.FuncLit`. A function literal is a boundary: `t.Run` closures, goroutines and helpers are not
  "in the loop".
- **Exempt:** the setup shape. The call is a statement directly in the body of an `if` whose
  condition is `<ident> != nil`, where `<ident>` has type `error`. An `else if` with that
  condition is such an `if` (D117).
- **Ignores:** `*testing.B` (benchmark loops); `*testing.F`; testify `require`.
- **Readings (D110, D112):**
  - the receiver is decided by `testident.Method` (§7.0): `T` and `TB` are checked;
  - the setup shape is exact: the condition, with parentheses removed, is `<ident> != nil`,
    `<ident>`'s type is `error` itself, and the call is an expression statement directly in the
    `if` body. `nil != err`, a plain `else` branch, a nested block, a compound condition, a selector
    (`res.err`) and a concrete error type are all reported.
- **Reports at:** the call.
- **Message:** `t.<M> in a loop stops at the first failing case; use t.Error and continue, or a t.Run subtest (Go test comments: keep going)`.
  It prints `t.` whatever the receiver is named.
- **Known false positive:** a poll loop that fails on timeout (`for { if time.Now().After(d) { t.Fatal("timeout") } }`).
  Suppress it with `//nolint:tricorder // fatalloop: poll-loop timeout`.

### 7.6 `testpanic` (UP-48; D63)
- **Flags:** a call to the builtin `panic` (`objident.Builtin`) in any `_test.go` file: `package
  main` and external test packages included.
- **Exempt:** recovering functions, walked exactly as in `libpanic` (§5.6), through the shared
  `internal/panicident` that slice 3c extracts from `libpanic` (D88, §7.0).
- **Reported, deliberately (D111):** panics in `Must*` helpers and in `init()`, which `libpanic`
  exempts, and panics in `TestMain`, `Example*` and `Benchmark*` functions.
- **Reports at:** the call.
- **Message:** `panic in a test; use t.Fatal or t.FailNow (Uber Go style: don't panic)`.
- **Known false positives:**
  - a test that panics inside a handler to exercise recover middleware (the `recover` lives in
    non-test code): `//nolint:tricorder // testpanic: exercises recover middleware`;
  - a hand-written fake whose unused methods `panic("not implemented")`:
    `//nolint:tricorder // testpanic: fake method never called`.

## 8. Slice 3d

### 8.1 `optionstyle` (GS-14, GS-15, UP-83's value clause; go-standards §5.1; D68)
- **Option type:** a package-level named type whose underlying type is either:
  - a func signature with exactly one parameter, of pointer-to-struct type, and either no results or
    one `error` result; or
  - an interface whose method set is exactly one unexported method with one parameter of
    pointer-to-struct type.
- **Option constructor:** an exported package-level `FuncDecl` with exactly one result whose type is
  an option type declared in the same package.
- **Flags**, each reported separately:
  1. **Naming.** The name does not match `^With[A-Z0-9]`. **At** the name:
     - if the name starts with `Set`: `option <name> implies mutation after construction; name it With<rest> (go-standards §5.1)`,
       where `<rest>` is the name without its `Set` prefix;
     - otherwise: `option <name> is not named With…; name it With<name> (go-standards §5.1)`.
  2. **Pointer parameter.** A parameter whose type is a pointer whose element's underlying type is
     not a struct. **At** the parameter's name (or its type, if the parameter is unnamed):
     `option <name> takes a pointer to <elem>; take the value (go-standards §5.1)`, where `<elem>`
     is `types.TypeString` of the element, relative to the package.
  3. **No value.** Zero parameters. **At** the name: `option <name> takes no value; take one, as in WithFailFast(enable bool) (Google Go style: variadic options)`.
     The source is GB#variadic-options (`rpc.FailFast(enable bool)` over `rpc.EnableFailFast()`).
     Known false positive: a preset bundle in the style of zap's `Development()`; suppress it with
     `//nolint:tricorder // optionstyle: preset bundle`.
- **Ignores:**
  - unexported constructors;
  - option types from other packages;
  - `_test.go`.
- **Readings (D121):**
  - a generic option type (`type Option[T any] func(*T)`) is judged by its declaration, whose
    parameter is a pointer to a type parameter, so it is not an option type;
  - an interface option's method set includes methods from embedded interfaces (Go spec, method
    sets);
  - a variadic parameter (`tags ...*T`) has a slice type, so it is not a pointer parameter;
  - the `Set` message applies only to a name matching `^Set[A-Z0-9]`; any other name, including
    `Setup`, `Set` and `WithoutTLS`, gets the generic message;
  - a pointer to a type parameter, an interface or another pointer is reported (its element's
    underlying type is not a struct); a pointer to a struct type of another package (`*sql.DB`) is
    not;
  - a constructor whose result is an alias of an option type counts (types are compared through
    `types.Unalias`);
  - a method that returns an option is not a constructor (it is not a package-level function), and
    neither is a function with more than one result.

### 8.2 revive `argument-limit` (UP-83's count clause; D61)
Add this to `config/golangci.yml` under `linters.settings.revive.rules`:

```yaml
        # UP-83 (U#functional-options, GB#function-argument-lists; Phase 3 D61): 6+ parameters
        # need an option struct, functional options or a builder.
        - name: argument-limit
          arguments: [5]
```

and this to `linters.exclusions.rules` (D82):

```yaml
      # deviation: argument-limit targets APIs; wide test helpers are not flagged (UP-83, Phase 3 D82).
      - path: _test\.go
        linters:
          - revive
        text: "^argument-limit: "
```

revive counts parameter **names** in `FuncDecl`s only, unexported functions included (revive
v1.17.0 `rule/argument_limit.go`), so an unnamed parameter counts as 0.

The `up083` fixture keeps `Connect`, with its 4 parameters and its `// UP-83:` comment: it is
evidence of the declined 3–5 range and produces no line. The fixture gains a new function at the
end of `up083/up083.go`, so no existing line moves:

```go
// ConnectAll returns a connection string with every setting spelled out.
func ConnectAll(host string, port int, user string, retries int, tls bool, timeoutSeconds int) string { // UP-83: 6 parameters (reported at the D61 threshold)
	return fmt.Sprintf("%s@%s:%d?retries=%d&tls=%t&timeout=%ds", user, host, port, retries, tls, timeoutSeconds)
}
```

The import stays `import "fmt"`, so no existing line moves (D125), and the golden is regenerated,
as always.

### 8.3 `versionvars` (GS-35; go-standards §9.2; D70, D76)
- **Flags:** a `package main` whose non-test files declare no package-level variable named
  `version`, `commit` or `date`, or only some of them.
- **Ignores:**
  - packages whose import path has an element `examples` (UP-68's exemption), `tools`, `hack` or
    `internal` (generators and helper programs, not released binaries; D81);
  - `_test.go`.
- **Reports at:** the name of `func main`, once per package. Never the package clause, which
  fixtures often annotate with a trailing comment (gate B3).
- **Message:** `main package lacks <missing> (of version, commit, date); declare them for -ldflags -X injection (go-standards §9.2)`,
  where `<missing>` lists the missing names in that order, joined by `, `.
- **Config (D76):** add this exclusion to `config/golangci.yml`'s `linters.exclusions.rules`, with
  the head comment `# deviation: version vars live in main outside cmd/ too; matched by text, so commit and date pass in any package (go-standards §9.2; Phase 3 D76, D129).` (D129)
  (`task floor:check` item 10 requires every added exclusion's head comment to start with
  `deviation:`):

  ```yaml
      - linters:
          - gochecknoglobals
        text: ^(commit|date) is a global variable$
  ```
- **Readings (D124):**
  - a variable counts when a package-level `var` declaration in a non-test file names it, in any
    form (`var version, commit, date = …` declares all three); its type and initializer are not
    checked;
  - a `const version` does not count (`-X` sets only variables), and neither does a variable
    declared inside a function;
  - only the exact lower-case names count (`Version` does not);
  - a `package main` with no `func main` declaration (a method named `main` is not one) is
    skipped: there is no position to report at;
  - an exempt element is matched against every `/`-separated element of the package's full
    import path, the module path included, as an exact string (`devtools` is not `tools`);
  - a variable declared only in a file that the build constraints exclude is not seen.
- **Known gaps and false positives:**
  - a `main` package whose version is injected into another package
    (`-X example.com/x/internal/version.Version=…`) is reported (D123). Suppress it at `func main`
    with `//nolint:tricorder // versionvars: version injected into <pkg>`;
  - a variable initialized by a function call counts as declared, although `-X` leaves it unset
    (`go doc cmd/link`), and a non-string variable counts too, although linking it with `-X`
    fails;
  - a variable declared only in a constraint-excluded file is reported as missing.

### 8.4 `buildererr` (the settled builders decision; go-standards §5.2)
- **Builder:** a package-level named struct type `T` with a method named `Build` (value or pointer
  receiver) and at least one other method whose **first** result is `T` or `*T` (a chain method).
- **Flags:**
  1. `T` has a field of type `error` or `[]error` (the sticky error), and `Build`'s last result is
     not `error`.
     - **At** `Build`'s name: `builder <T> records errors but Build does not return one; return (<R>, error) from Build (go-standards §5.2)`,
       where `<R>` is `Build`'s current result list.
  2. A chain method whose results are exactly (`T` or `*T`, `error`).
     - **At** the method's name: `builder method <m> returns an error mid-chain; record it in the builder and return it from Build (go-standards §5.2)`.
- **Ignores:**
  - types without `Build`;
  - a builder with no error field and no error-returning chain method (a chain that cannot fail
    may return `T` alone);
  - `_test.go`.
- **Known gap:** a chain method that silently drops a failure, with no error field, is not
  detectable. This bullet is its record; RULES.md TR-buildererr describes only what the rule
  reports (D130).
- **Readings (D122):**
  - the methods are those declared in non-test files with `T` or `*T` as the receiver; methods
    promoted from an embedded field do not count;
  - unexported builder types and `package main` are in scope (§8.4 has no "exported" condition);
  - an error field is a field, named or embedded, whose type is `error`, `[]error` or an alias of
    either; a named slice type, `*error` and a concrete error type are not;
  - `Build` may take parameters (§5.3's `Build(stack)`); only its last result is compared with
    `error`;
  - a value-receiver `Build` and pointer-receiver chain methods belong to one builder; a generic
    builder is judged like any other (`Origin()`);
  - a method whose first result is an interface or another type is not a chain method, so a type
    whose only other methods return one is not a builder;
  - flag 2 needs exactly two results; `(*T, int, error)` is not reported;
  - one type can get both reports;
  - `<R>` is `Build`'s result types joined by `, `, relative to the package, so a `Build` with no
    result gives `(error)` and one with two gives `(A, B, error)`.

## 9. RULES.md

### 9.1 Upstream evidence map (D66, D67)
Only these new golden lines are evidence:

| Row | Evidence (new golden lines) | Status → | Phase → | Enforced by (new cell) |
|---|---|---|---|---|
| UP-19 | `libpanic` at `up019.go:10` (`ParseOrDie`); `MustParse` stays silent | GAP → PARTIAL | P5 | tricorder `libpanic` (a panicking function must be named `Must*`) — missing: `Must*` call sites only at init or in tests (P5; the §5.4 validate-at-first-use conflict is still open) |
| UP-47 | `libpanic` at `up047.go` `Parse` and `check`; `MustParse` stays silent | GAP → ENFORCED | P3 | tricorder `libpanic` (`Must*` functions, recovering functions and `init()` functions (gochecknoinits reports those) are exempt; a helper whose panic its caller recovers needs a justified nolint) |
| UP-48 | `testpanic` at `up048_test.go` | GAP → ENFORCED | P3 | tricorder `testpanic` |
| UP-54 | `cobractx` at `cmd/up054.go` (the contextcheck and usetesting lines stay) | PARTIAL → ENFORCED | P3 | contextcheck; usetesting; tricorder `cobractx` |
| UP-83 | `optionstyle` **twice** at `up083.go`'s `FailFast` line (naming and no-value; the golden keeps both identical lines); revive `argument-limit` at `ConnectAll` | GAP → PARTIAL | — | revive `argument-limit` (6+ parameters outside tests, D61, D82); tricorder `optionstyle` — missing: Uber's heuristic of reaching for options at 3+ arguments (not adopted, D61) |
| UP-117 | `fatalloop` at `up117_test.go` | GAP → PARTIAL | P5 | tricorder `fatalloop` — missing: `if err != nil { t.Fatal }` inside an assertion loop, which is statically indistinguishable from setup (P5) |

### 9.2 Predicted incidental lines and their suppressions (D66)
These come from reading the fixtures, as the gate did. Each suppression goes on the reported line,
appended as a trailing comment, in the analyzer's commit:

| Analyzer | Fixture line | Append |
|---|---|---|
| `libpanic` | `up039/up039.go:57` (`up066`'s two panics are inside `init()` and exempt, D79) | ` //nolint:tricorder // libpanic: incidental, not UP-39 evidence` |
| `enumtext` | `up077/up077.go:5` (a DECLINED row) | ` //nolint:tricorder // enumtext: incidental, not UP-77 evidence` |
| `cobrahelp` | `up054/cmd/up054.go:12` (the `return &cobra.Command{` line) | ` //nolint:tricorder // cobrahelp: incidental, not UP-54 evidence` |
| `versionvars` | the `func main` lines of `up028/mainform/main.go` (line 4), `up049/cmd/up049/main.go` (9), `up050/up050.go` (11), `up068/cmd/tool/main.go` (10) | ` //nolint:tricorder // versionvars: incidental, not UP-<n> evidence` |

**Rules:**
- **A predicted line that already ends in a comment.** The suppression replaces nothing. The
  builder moves the existing comment's text after the nolint's `// ` explanation, so the line
  reads `<code> //nolint:tricorder // <rule>: incidental; <original comment text>`. None of the
  lines above ends in a comment today.
- **An unpredicted incidental line** is handled the same way. The builder lists it in the report
  with the exact text appended.
- **A line that is evidence for its own row** (for example, a new rule firing in a directory whose
  row the rule genuinely enforces) is never suppressed. The builder stops and reports it as a
  design defect (§3's rule). This is not a ruling.

### 9.3 UP-83 between 3d tasks (gate B2)
After 3d task 1 (`optionstyle`), UP-83 is `PARTIAL`, Phase `P3`, with Enforced by
`tricorder \`optionstyle\` — missing: argument count (revive \`argument-limit\`, Phase 3 slice 3d task 2)`.
After task 2 it takes its §9.1 cells.

### 9.4 GS, SR and EG rows

| Row | Status → | Phase → | Enforced by / note | Task |
|---|---|---|---|---|
| GS-6 | GAP → PARTIAL | — | tricorder `enumtext` — missing: unexported enums (their serialization is not visible) | 3a-5 |
| GS-8 | GAP → ENFORCED | P3 | tricorder `strenumcodec` | 3a-6 |
| GS-14, GS-15 | GAP → ENFORCED | P3 | tricorder `optionstyle` | 3d-1 |
| GS-19 | PARTIAL → ENFORCED | P3 | tricorder `cobravar` | 3a-4 |
| GS-20 | PARTIAL (stays) | — | tricorder `persistflag` (replaces the forbidigo pattern) — missing: persistent flag sets passed to helpers or stored in fields (not decidable per function) | 3b-2 |
| GS-21 | GAP → ENFORCED | P3 | tricorder `flagname` | 3b-1 |
| GS-23 | GAP → PARTIAL | — | tricorder `cobrahelp` — missing: Title Case inside `Short` (not decidable) | 3b-3 |
| GS-27 | PARTIAL (stays) | P3 → P5 | unchanged (D64) | 3a-3 |
| GS-28 | GAP → ENFORCED | P3 | tricorder `integtag` | 3c-3 |
| GS-29 | PARTIAL (stays) | unscheduled → — | usetesting (MkdirTemp, CreateTemp, Chdir); tricorder `testrelpath` — missing: computed relative paths (concatenations and other non-constant forms), the `os` writers it does not list (`os.Link`, `os.Truncate`, `os.Chmod`, `os.Chtimes`), `ioutil.WriteFile`, and a write before `t.Chdir` in the same function (cell amended by D119, task 3d-0) | 3c-5 |
| GS-31 | GAP → ENFORCED | P3 | tricorder `testifymix` | 3c-4 |
| GS-34 | GAP → NOT-STATIC | — | goleak runs at test time; external test packages make it undecidable per package (D64) | 3a-3 |
| GS-35 | GAP → ENFORCED | P3 | tricorder `versionvars` | 3d-4 |
| GS-49 | GAP (stays) | P3 → P5 | — (see UP-61's P5 heuristic; runtime goleak §8.6) | 3a-3 |
| GS-52 | PARTIAL → ENFORCED | P3 | gosec G112/G114; tricorder `srvtimeout` (the graceful-shutdown sequence is not statically checkable: noted, not counted) | 3a-7 |
| SR-4 | PARTIAL (stays) | P3 (`srvtimeout`) → — | gosec G112; tricorder `srvtimeout` — missing: `MaxHeaderBytes` (not required by go-standards; the 1 MB default is safe) | 3a-7 |
| SR-6 | GAP → PARTIAL | P3 (`cobraout`) → P5 | tricorder `cobraout` — missing: the 0/1/2 exit-code contract decoded once in `main` (P5) | 3b-4 |
| SR-11 | GAP → ENFORCED | P3 | tricorder `assertreuse` | 3c-6 |
| EG-ER6 | GAP → ENFORCED | P3 | tricorder `libpanic` | 3a-9 |

**Rule cells that change:**
- GS-6's Rule becomes "Exported iota enum implements `encoding.TextMarshaler`/`TextUnmarshaler`
  (its name in every encoding)".
- GS-8's Rule becomes "String enum: no custom `MarshalText`/`MarshalJSON`/`UnmarshalJSON`;
  `UnmarshalText` only to validate".

No other Rule or Source(s) cell changes.

### 9.5 Who writes what
- **Each analyzer task** writes three things:
  - its TR row: `ENFORCED | P3` (D75), inserted alphabetically, with `<a id="tr-<name>"></a>`;
  - its §9.1 and §9.4 rows;
  - its §9.2 suppressions.

  The TR Source(s) cell names the go-standards sections and the design section, e.g.
  `go-standards §4.2; D62; Phase 3 design §5.2`.
- **Task 3a-3** writes:
  - the header sentence, which gains "and `docs/designs/2026-09-28-go-tricorder-phase3-design.md` (D57–D91)";
  - GS-27, GS-34 and GS-49.
- **`buildererr` and `secretfield`** have no GS row. They get TR rows only, with Source(s)
  `go-standards §5.2; Phase 3 design §8.4` and `go-standards §15.2; D40, D60; Phase 3 design §5.5`.
- **Task 3c-2** rewrites two TR Rule cells for D108: TR-flagname's ends "or whose shorthand is
  more than one ASCII character", and TR-cobrahelp's ends "runnable command without `Long` or
  `Example`". It adds `D104, D105` to TR-cobraout's Source(s) cell and `D109` to TR-cobrahelp's.
- **Closing tasks** touch no RULES.md row.

## 10. go-standards and reference text (D72)

All edits land in `docs/proposed/`. A snippet edit and the matching text in
`docs/proposed/go-standards.md` change in the same commit, so
`TestSnippetsAppearVerbatimInProposedStandards` stays green. Appendix code in the document uses the
document's 4-space indentation; snippet files use gofmt tabs, and their pinned regions appear in the
document as the test requires. The wording below is final.

### 10.1 §4.2 Iota enums (3a-3)
Replace the bullet "Implement `MarshalJSON` / `UnmarshalJSON` if the type appears in serialized
output. JSON must use the string form, not the int." with:

> - Implement `encoding.TextMarshaler` and `encoding.TextUnmarshaler` (`MarshalText` /
>   `UnmarshalText`), not `MarshalJSON` / `UnmarshalJSON`. One pair is used by `encoding/json`
>   for values and map keys (so also by `sigs.k8s.io/yaml`, which goes through JSON), by both slog
>   handlers, by `flag.TextVar` / `pflag.TextVar`, and by Viper through §10's
>   `TextUnmarshallerHookFunc`. Every encoding carries the name, never the int. Exported iota
>   enums always implement both (enforced by tricorder `enumtext`). `MarshalText` rejects values
>   outside the declared range, and `UnmarshalText` rejects unknown names; see
>   [Appendix A](#appendix-a-iota-enum-reference).
> - Adding the pair to an enum that is already serialized changes its wire format from the int to
>   the name. Data stored as ints needs a migration, during which `UnmarshalText` may also accept
>   the decimal form.

### 10.2 §4.3 String enums (3a-3)
In the paragraph, replace the second sentence ("String enums marshal to JSON correctly by default —
do not add custom `MarshalJSON` / `UnmarshalJSON` unless you need to reject unknown values on
decode.") with:

> String enums marshal correctly by default in every encoding — do not add `MarshalText` or
> `MarshalJSON`. Add `UnmarshalText` only when decoding must reject unknown values.

Replace the first rule ("Do **not** implement `MarshalJSON` / `UnmarshalJSON` unless the type needs
custom validation during deserialization.") with:

> - Do **not** implement `MarshalText`, `MarshalJSON` or `UnmarshalJSON` (enforced by tricorder
>   `strenumcodec`). Validate with `UnmarshalText`, which `encoding/json`, Viper's
>   `TextUnmarshallerHookFunc` (§10) and `flag.TextVar` all call.

### 10.3 Appendix A (3a-3)
Replace `import "context"` with:

```go
import (
    "context"
    "fmt"
)
```

After `LifecycleStatus`'s `String` method, insert:

```go
// MarshalText encodes the status as its name, so every encoding carries the
// string form (§4.2).
func (s LifecycleStatus) MarshalText() ([]byte, error) {
    if s < StatusUnknown || s > Tainted {
        return nil, fmt.Errorf("invalid lifecycle status %d", int(s))
    }
    return []byte(s.String()), nil
}

// UnmarshalText decodes a status name and rejects unknown names.
func (s *LifecycleStatus) UnmarshalText(text []byte) error {
    for c := range Tainted + 1 {
        if c.String() == string(text) {
            *s = c
            return nil
        }
    }
    return fmt.Errorf("unknown lifecycle status %q", text)
}
```

After `Mutability`'s `String` method, insert:

```go
// MarshalText encodes the mutability as its name (§4.2).
func (m Mutability) MarshalText() ([]byte, error) {
    if m < Mutable || m > Computed {
        return nil, fmt.Errorf("invalid mutability %d", int(m))
    }
    return []byte(m.String()), nil
}

// UnmarshalText decodes a mutability name and rejects unknown names.
func (m *Mutability) UnmarshalText(text []byte) error {
    for c := range Computed + 1 {
        if c.String() == string(text) {
            *m = c
            return nil
        }
    }
    return fmt.Errorf("unknown mutability %q", text)
}
```

The `LifecycleStatus` pair was linted clean under `config/golangci.yml` during the brainstorm, and
again by the gate (recvcheck v0.3.1 exempts `*.UnmarshalText`).

### 10.4 Appendix B and `snippets/core` (3a-3)
In `docs/proposed/snippets/core/errors.go`, insert this directly before
`// Error lists every issue, one per line when there is more than one.`, and make the same insertion
in Appendix B's text:

```go
// MarshalText encodes the issue type as its name, so every encoding carries
// the string form (§4.2).
func (t ValidationIssueType) MarshalText() ([]byte, error) {
	if t < CyclicDependency || t > InvalidConfiguration {
		return nil, fmt.Errorf("invalid validation issue type %d", int(t))
	}
	return []byte(t.String()), nil
}

// UnmarshalText decodes an issue type name and rejects unknown names.
func (t *ValidationIssueType) UnmarshalText(text []byte) error {
	for c := range InvalidConfiguration + 1 {
		if c.String() == string(text) {
			*t = c
			return nil
		}
	}
	return fmt.Errorf("unknown validation issue type %q", text)
}
```

In `docs/proposed/snippets/core/zz_stubs.go`, which has no doc region:
- insert `import "fmt"` after `package core`, with a blank line on each side;
- append:

```go
// MarshalText encodes the status as its name.
func (s LifecycleStatus) MarshalText() ([]byte, error) {
	if s < StatusUnknown || s > Destroying {
		return nil, fmt.Errorf("invalid lifecycle status %d", int(s))
	}
	return []byte(s.String()), nil
}

// UnmarshalText decodes a status name and rejects unknown names.
func (s *LifecycleStatus) UnmarshalText(text []byte) error {
	for c := range Destroying + 1 {
		if c.String() == string(text) {
			*s = c
			return nil
		}
	}
	return fmt.Errorf("unknown lifecycle status %q", text)
}
```

### 10.5 §13 health snippet (3a-3)
In `docs/proposed/snippets/health/health.go`, insert this directly before
`// Checker serves liveness and readiness probes from the current State.`, and make the same
insertion in §13's text:

```go
// MarshalText encodes the state as its name, so every encoding carries the
// string form (§4.2).
func (s State) MarshalText() ([]byte, error) {
	if s < Starting || s > Stopped {
		return nil, fmt.Errorf("invalid state %d", int(s))
	}
	return []byte(s.String()), nil
}

// UnmarshalText decodes a state name and rejects unknown names.
func (s *State) UnmarshalText(text []byte) error {
	for c := range Stopped + 1 {
		if c.String() == string(text) {
			*s = c
			return nil
		}
	}
	return fmt.Errorf("unknown state %q", text)
}
```

§10.4 and §10.5 were applied to a scratch copy of the repo at `ef318a0` during the gate revision.
`go build ./docs/...` passed. `bin/custom-gcl run -c config/golangci.yml ./docs/...` reported 0
issues. A throwaway JSON round-trip test passed: `map[State]State{Ready: Draining}` encodes as
`{"ready":"draining"}`, and `State(9)` and `"bogus"` are rejected.

### 10.6 §5.2 and Appendix D, sticky errors (3d-3)
Replace §5.2's example with:

```go
deploy, err := workload.NewDeployment("myapp").
    Image(image).
    Replicas(3).
    Port("http", 8080).
    Build()
if err != nil {
    return fmt.Errorf("configure myapp: %w", err)
}
```

Replace §5.2's first rule with these two:

> - `New*` returns the builder; `Build()` returns the constructed value. Builders are one-shot — do
>   not reuse a builder after `Build()`.
> - **Sticky errors.** Chain methods never return an error. A method that gets invalid input records
>   the first error in the builder, and `Build()` returns `(T, error)`, as §5.3's `Build(stack)`
>   does. A builder whose chain cannot fail may return `T` alone (enforced by tricorder
>   `buildererr`).

Appendix D's intro sentence becomes: "This shows a deployment builder: `New*` returns the builder,
method calls configure it and record the first invalid input, and `Build()` finalizes, returning
that error." Its code block is replaced with:

```go
package workload

import (
    "errors"
    "fmt"
)

// Deployment represents a container deployment specification.
type Deployment struct {
    name     string
    image    string
    replicas int
    ports    map[string]int
}

// DeploymentBuilder constructs a Deployment via a fluent API. A chain method
// that gets invalid input records the first error, and Build returns it
// (sticky error, §5.2); the chain itself never returns an error.
type DeploymentBuilder struct {
    d   Deployment
    err error
}

// NewDeployment starts building a deployment with the given name.
func NewDeployment(name string) *DeploymentBuilder {
    return &DeploymentBuilder{
        d: Deployment{
            name:     name,
            replicas: 1,
            ports:    make(map[string]int),
        },
    }
}

// Image sets the container image.
func (b *DeploymentBuilder) Image(image string) *DeploymentBuilder {
    if image == "" {
        b.fail(errors.New("image must not be empty"))
    }
    b.d.image = image
    return b
}

// Replicas sets the desired replica count.
func (b *DeploymentBuilder) Replicas(n int) *DeploymentBuilder {
    if n < 1 {
        b.fail(fmt.Errorf("replicas must be at least 1, got %d", n))
    }
    b.d.replicas = n
    return b
}

// Port adds a named port mapping.
func (b *DeploymentBuilder) Port(name string, port int) *DeploymentBuilder {
    if _, dup := b.d.ports[name]; dup {
        b.fail(fmt.Errorf("port %q is already mapped", name))
    }
    b.d.ports[name] = port
    return b
}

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

This is the brainstorm's tested file, with tabs converted to 4 spaces and the original field order
kept. `fieldalignment` is disabled (`config/golangci.yml:108-110`), so the order does not affect
lint. The tabbed version, with a table test covering a valid chain and a `Replicas(0)` failure,
passed `go test` and linted at 0 issues.

### 10.7 §10 Viper pattern and the 12-factor mapping (3a-3; D59, D77)
**go-standards §10.** The bold label "**Viper pattern (file + env).**" stays. The rest of the
sentence becomes: "Use a viper instance in `cmd/`, created with
`viper.NewWithOptions(viper.ExperimentalBindStruct())`, never the global `viper.*` functions
(forbidigo), and pass the typed struct down:". In the snippet:
- `v := viper.New()` becomes these three lines:

  ```go
  // ExperimentalBindStruct makes Unmarshal read every struct key from the environment, even
  // one with no default; plain viper.New() silently drops env-only keys (verified, v1.21.0).
  v := viper.NewWithOptions(viper.ExperimentalBindStruct())
  ```
- The two `SetDefault` lines and their trailing comments become one line:
  `v.SetDefault("port", 8080) // defaults only for keys that have one`.

After the snippet's closing fence, before "Precedence is flags, …", add the paragraph:
"`ExperimentalBindStruct` is marked experimental upstream (introduced in v1.18, a runtime option
since v1.20). If a release renames or removes it, the build fails loudly; the
`viper_bind_struct` build tag enables the same behaviour. Keep one config test that sets an
env-only nested key (no default, no config file) and asserts it decodes, so a change in
behaviour also fails loudly."

**`docs/proposed/12-factor-go-mapping.md`:**
- The **III. Config** table row's third cell becomes: "A viper instance
  (`viper.NewWithOptions(viper.ExperimentalBindStruct())`): `SetEnvPrefix()` +
  `SetEnvKeyReplacer()` + `AutomaticEnv()`, a `SetDefault()` for keys that have a default, optional
  config file, `Unmarshal()` → typed struct. Validate at startup, fail fast."
- The **III. Config** bullet under "Requires deliberate pattern choices" becomes: "- **III.
  Config** — Go has no built-in config framework. Use a Viper instance created with
  `viper.NewWithOptions(viper.ExperimentalBindStruct())`, env-var binding and typed structs; with
  BindStruct, `Unmarshal` reads every struct key from the environment even without a default
  (plain `viper.New()` silently drops env-only keys; verified on v1.21.0). Validate all required
  values at startup (§15.3) — a misconfigured service should never start."
- In `LoadConfig`, `v := viper.New() // never the global viper.* functions` becomes
  `v := viper.NewWithOptions(viper.ExperimentalBindStruct()) // never the global viper.* functions; BindStruct keeps env-only keys`.
  The comment `// Every key needs a default (or BindEnv), or APP_* overrides are silently dropped.`
  becomes `// Defaults only for keys that have one; BindStruct already reads env-only keys.`, and
  the `SetDefault("database_url", "")` and `SetDefault("api_key", "")` lines are deleted. The
  `port` and `log_level` defaults stay.

**`config/golangci.yml`:** the global-viper forbidigo `msg` becomes
`use a viper instance (viper.NewWithOptions), not global viper state (go-standards §10, D13)`.

### 10.8 §4.5 and §15.2 (3a-3)
- **§4.5, first bullet:** after "Return errors instead." add "(Enforced by tricorder `libpanic`; a
  function that recovers the panic itself is exempt.) Google's best practices also allow panics
  for internal invariants and API misuse (`panic("unreachable")`); this standard does not exempt
  them automatically. Mark a genuine invariant with
  `//nolint:tricorder // libpanic: invariant <why>`."
- **§13.1:** directly after the reference implementation's closing ```` ``` ```` fence (the one
  before "### 13.2 Health check state machine"), add a new paragraph: "Keep all four timeouts on every `http.Server` (tricorder
  `srvtimeout`). A handler that streams, or accepts a large upload, extends its own deadline with
  `http.NewResponseController(w).SetWriteDeadline(time.Time{})` or `SetReadDeadline`, instead of
  the server dropping the timeout for everyone."
- **§15.2, last paragraph:** replace "(planned tricorder rule `secretfield`, which should also flag
  `%p` on a `Secret`)" with "(tricorder `secretfield`, which also flags `%p` on a `Secret`, and a
  `string` or `[]byte` field in a config struct — one with `mapstructure` tags — whose name says
  password, secret, token, API key, private key or credential)". Then add a new paragraph: "gosec
  G117 reports an exported `Secret` field when its struct is JSON- or YAML-marshaled, even though
  `Secret.MarshalJSON` redacts it, because G117 checks for a marshaler only on the outer type.
  Suppress it on the marshal call: `//nolint:gosec // G117: Secret redacts itself`."

### 10.9 §6 Cobra references (3b-6)
- "No global `var cmd = ...` declarations." gains " (tricorder `cobravar`; this deliberately
  departs from cobra-cli's `var rootCmd` + `init()` scaffold, following Uber's avoid-mutable-globals
  and avoid-`init()` rules and kubectl, gh and docker practice)". This is written in 3b with the
  other §6 references, although `cobravar` ships in 3a.
- The flag-scope bullet gains " (tricorder `persistflag`)" at its end.
- The flag-names bullet gains " (tricorder `flagname`; cobra follows the getopt convention, per
  Google's best practices on complex CLIs, so Google's snake_case `flag` guidance does not apply)"
  at its end.
- The "Handlers write through the command" bullet gains " (tricorder `cobraout`)" at its end.
- A new bullet follows it: "- **Handlers take their context from `cmd.Context()`**, never
  `context.Background()` (tricorder `cobractx`); `main` passes the root context with
  `ExecuteContext`."
- After §6.2's three bullets, add the sentence: "tricorder `cobrahelp` checks the `Short` form, and
  that every runnable command sets `Long` and `Example`."
- §6.3's first bullet gains " (tricorder `cobraout`)" at its end.

### 10.10 §8 test references (3c-9)
- **§8.1:**
  - The integration bullet gains " (tricorder `integtag`)" at its end.
  - The `t.TempDir()` bullet gains " (tricorder `testrelpath` flags writes to literal relative
    paths; `testdata/` is exempt for golden updates)" at its end.
  - After the table-driven bullet, add two new bullets:
    - "- In a loop that is not a `t.Run` subtest, report with `t.Error` and `continue`; `t.Fatal`
      is for setup (tricorder `fatalloop`)."
    - "- Tests fail with `t.Fatal` / `t.FailNow`, never `panic` (tricorder `testpanic`)."
- **§8.2:** after "Do not mix testify and stdlib assertions in the same test file", add
  " (tricorder `testifymix`)". Then add the sentence: "Never use a parent test's `assert.New(t)` /
  `require.New(t)` inside a `t.Run` closure: failures are reported against the parent, or stop the
  parent, instead of the subtest (tricorder `assertreuse`)."
- **§8.6:** the goroutine-leaks bullet gains "Not statically checkable (goleak often lives in an
  external `_test` package), so reviewers check it." at its end.

### 10.11 §5.1 and §9.2 references (3d-5)
- **§5.1 rules:**
  - "Options are named `WithFoo`, never `SetFoo` (which implies post-construction mutation)." gains
    " (tricorder `optionstyle`)".
  - "Options take values, not pointers, unless the value is meant to be shared/mutable." becomes
    "Options take values, not pointers to any non-struct type; a pointer to a struct (a
    shared dependency such as `*Queue` or `*sql.DB`) is fine (tricorder `optionstyle`)."
  - A new last rule: "- Every option takes a value — `WithFailFast(bool)`, not a presence-only
    `FailFast()` — so callers can pass a configured value straight through (tricorder
    `optionstyle`)."
- **§9.2:** after the `var ( … )` snippet that follows "`main.go` declares:", add:

  > tricorder `versionvars` checks that every `package main` declares all three; programs under
  > `examples/`, `tools/`, `hack/` and `internal/` are exempt. A binary built without `-ldflags`
  > (`go install module@vX`, or a plain `go build`, which stamps the VCS tag since Go 1.24) falls
  > back to its build info:
  >
  > ```go
  > // buildVersion returns the -ldflags version, or the module version from the build info.
  > func buildVersion() string {
  >     if version != "dev" {
  >         return version
  >     }
  >     if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "(devel)" {
  >         return info.Main.Version
  >     }
  >     return version
  > }
  > ```
  >
  > The build info's `vcs.revision` and `vcs.time` settings carry the commit and date in the same
  > way.

### 10.12 §13.1 server snippet (3d-4; D70)
In `docs/proposed/snippets/cmd/server/main.go`, and in §13.1's text, the lines between
`// doc:begin` and `func main() {` gain the var block, and `main`'s first statement is followed
by a startup log line:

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
```

The rest of `main` is unchanged. This was applied to a scratch copy and built, and
`bin/custom-gcl run -c config/golangci.yml ./docs/...` reported 0 issues.

### 10.13 Slice-3a doc follow-ups: §4.2 and §4.5 (3b-6; D93)
- **§4.2 short example:** replace the code block that follows the section's first paragraph with:

  ```go
  type LifecycleStatus int

  const (
      StatusUnknown LifecycleStatus = iota // zero value: unset is never a real state
      Active
      Destroying
      Abandoned
      Tainted
  )

  func (s LifecycleStatus) String() string { ... }                // always implement Stringer
  func (s LifecycleStatus) MarshalText() ([]byte, error) { ... }  // and the text pair (enumtext)
  func (s *LifecycleStatus) UnmarshalText(text []byte) error { ... }
  ```
- **§4.5, first bullet:** "(Enforced by tricorder `libpanic`; a function that recovers the panic
  itself is exempt.)" becomes "(Enforced by tricorder `libpanic`; a function that recovers the
  panic itself is exempt, and so is `init()`, which gochecknoinits already reports, §5.4.)"
- **§4.5, second bullet:** append, after "and log-then-re-panic.": " In the first, the helper that
  panics is reported by `libpanic`, because the `recover` is in its caller; mark it
  `//nolint:tricorder // libpanic: recovered in <Caller>`."

### 10.14 12-factor mapping: admin-process example (3b-6; D95)
In `docs/proposed/12-factor-go-mapping.md`, under "Quick Reference: Admin Process Pattern", the
line `root := &cobra.Command{Use: "myservice"}` becomes
`root := &cobra.Command{Use: "myservice", SilenceUsage: true}`. Nothing else in the example
changes.

**Amended by D103 (after the slice-3b merge):** `main` also creates
`ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)` as its
first statement, replaces `if err := root.Execute(); err != nil {` with
`err := root.ExecuteContext(ctx)`, `stop()` and `if err != nil {`, and the `ExecuteContext` line
carries the comment `// handlers read it with cmd.Context() (go-standards §6)`.

## 11. Testing

### 11.1 Per analyzer (every task that adds one)
1. **TDD.** Write the analysistest file (`<rule>_test.go`, `analysistest.Run`) first, with positive
   (`// want`) and negative cases, and run it **red** before writing the analyzer. The negative
   cases cover every Ignores and Exempt bullet in the rule's spec.
2. **Registry.** Add one import and one line to `All()`, alphabetically (Phase 1 §4.1).
3. **`current/` fixture.**
   - Add `e2e/testdata/current/<rule>.go`, or `<rule>_test.go` for the 3c rules, that fires the
     rule at least once, and add the matching lines to `current/expected.txt`. That file is
     hand-maintained and sorted, and lists everything tricorder reports on the fixture.
   - Exceptions: `versionvars` uses a new package, `e2e/testdata/current/cmd/tool/main.go`
     (`package main` with `func main() {}` and no vars). `integtag` uses two files:
     `x_integration_test.go`, untagged and reported, and `y_integration_test.go`, with
     `//go:build integration` and not reported, because the config loads that tag.
   - Incidental hits of the new rule on existing `current/` files are **kept and listed**.
   - `TestCurrentFixtureMatchesExpected` requires every `All()` rule to fire there.
   - Task 3c-4 adds `github.com/stretchr/testify v1.12.1` to `current/go.mod`, and runs
     `go mod tidy` in that directory for `go.sum`.
   - The `go118/` fixture is untouched. `TestVersionGateWithPositiveControl` checks only that the
     three gated rules do not fire and the two controls do, so new rules cannot break it.
4. **Upstream golden.**
   - Run `go test -tags e2e ./e2e -run TestUpstreamCatalogueMatchesExpected -update`.
   - Apply §9.2 to every new line that is not in §9.1, then run `-update` again.
   - Check the line count against §4's Golden column.
   - Never hand-edit the golden.
5. **RULES.md.** Apply the task's rows (§9.5). `TestUpstreamStatusMatchesEvidence` must be green.
6. **Self-lint.** go-tricorder stays at 0 findings (`task lint`). The gate verified the known
   self-hits: `fatalloop`'s two e2e hits are both err-guarded, and there is no `panic` and no
   constant-path test write.
7. **Churn.** Measure per §11.2, and record it in the task report and the commit body.

### 11.2 Churn measurement (D58)
Make the copies once per run, at its start, in the session scratchpad:
`git -C <repo> archive <commit> | tar -x -C <copy>`, using the D58 commits.

For each corpus, lint the copy with the worktree's freshly built `bin/custom-gcl` and
`config/golangci.yml`, using a fresh `GOLANGCI_LINT_CACHE`. Then report the count of the new
rule's findings:

```
jq '[.Issues[] | select(.FromLinter=="tricorder" and (.Text | startswith("<rule>: ")))] | length'
```

For D61, select `FromLinter=="revive"` with the prefix `argument-limit: ` instead.

### 11.3 Done criteria (each slice)
Show each with real command output:
1. `task ci` passes on the merged result.
2. `go test ./analyzers/... ./internal/...` passes.
3. `go test -tags e2e -count=1 ./e2e` passes three times in a row, and `wc -l
   e2e/testdata/upstream/expected.txt` matches §4's last Golden value for the slice.
4. Every row §9 assigns to the slice has its new cells. After slice 3d,
   `grep -E '\| GAP \| P3' RULES.md` prints nothing.
5. `bin/custom-gcl config verify -c config/golangci.yml` passes, and `task floor:check` passes.

## 12. Roadmap and documentation
- **Roadmap.** Each slice's closing task marks its items done under "Phase 3", with the design and
  plan links. It also adds these items to Phase 5's list:
  - 3a: the D59 note (viperdefault declined), GS-27 and GS-49;
  - 3b: SR-6's exit-code clause;
  - 3c: UP-117's err-guard clause.

  3d marks Phase 3 done and adds UP-19's call-site clause to Phase 5.
- **README.**
  - The phrase "The ten tricorder rules" becomes the rule count after each slice: sixteen after 3a,
    twenty-one after 3b, twenty-seven after 3c, thirty after 3d.
  - Task 3a-3 adds `internal/enumident/` and `internal/cobraident/` to the layout list at
    `README.md:40-42`, each with a one-line description. Task 3b-6 adds `internal/flagident/`,
    `internal/varident/` and `internal/constident/` the same way (D94, D96). Task 3c-9 adds
    `internal/objident/`, `internal/testident/` and `internal/panicident/` the same way (D88,
    D106, D110).
- **Phase 1 design.** The D42(1) amendment note names D65 and the two new packages, as D43 did
  (task 3a-3). Task 3b-6 extends it with D94 and D96 and their three packages. Task 3c-9 extends
  it with D88, D106 and D110 and their three packages.

## 13. Risks

| Risk | Mitigation |
|---|---|
| A new analyzer fires on unpredicted upstream fixtures | §9.2's rules are mechanical, the builder lists every suppression, and §4's Golden column exposes any surprise |
| `ExperimentalBindStruct` changes semantics silently | §10.7 states the risk; a rename or removal fails the build. Revisit if viper ships v2 |
| Heuristic rules mis-fire in consumers (`secretfield` names, `fatalloop` err-guard, `cobraout` root resolution) | Each has a justified-nolint escape and a stated known gap, and churn on three corpora is measured before merge |
| Four runs drift from one design | Each plan is written against the merged `main` of the previous slice, carries this design as its `Spec:`, and has its own plan gate |
| A corpus moves between slices | D58 pins the commits, and `git archive` copies from them |

## 14. Run contract

Agreed with jacaudi on 2026-09-28 ("approved"). Copy it verbatim into each of the four plan headers,
replacing `<x>` with the slice letter.

- **Integration:** (a) merge locally into `main` when green, then remove the worktree.
- **Base branch:** `main`. Each slice forks from `main` after the previous slice has merged (D57).
- **Remote / forge:** none. `git remote get-url origin` prints "No such remote 'origin'", so there
  is no push and no PR.
- **Ownership:** github.com/jacaudi/tricorder (the intended path) is owned by the user; moot for
  option (a).
- **Direct push to base branch:** never.
- **Branch / worktree:** `feat/go-tricorder-phase3<x>` at `.worktrees/feat/go-tricorder-phase3<x>`.
- **Sanctioned test command:** `task ci`. The detector's first match is `task test`; `ci` is the
  full gate, as in Phase 2.
- **Sanctioned environment:** host toolchain (Go 1.27.1, task 3.53.1, git 2.50.1). There is no
  `.devcontainer/`.
- **New dependencies:** none in the root module. Test-only: `e2e/testdata/current/go.mod` gains
  `github.com/stretchr/testify v1.12.1` in slice 3c (§11.1).
- **Outside the worktree:** read-only churn copies of stormglass, fleet-cli and diyddns, made in the
  session scratchpad from the D58 commits. Never write to those repos, and never run their tasks.
  `~/.config/reference/` and `~/.claude/` are never written; D72 needs jacaudi's yes before any copy
  to `~/.config/reference/`.
- **Network:** allowed for `golangci-lint custom`, module downloads and `govulncheck`.
- **Boundaries:** 8 h wall clock per run; dispatch cap 6 × tasks + 6; 2 h without a task
  completing.
- **Between slices:** each run ends with its handoff (the Rulings list and the D72 go-standards
  diff). jacaudi starts the next slice's session.
