# tricorder: Roadmap

This page explains where tricorder stands and what comes next.
The multi-phase plan for codifying personal Go standards, modern Go and idiomatic Go into a lint
setup. Every phase reuses the Phase 1 architecture
(`docs/designs/2026-09-27-tricorder-design.md`): one
package per rule, one line in `All()`, the §4.2 message contract, and version gates. Each phase
has a design in `docs/designs/` and one implementation plan per slice in `docs/plans/`, and each
slice runs in its own session and merges locally into `main`.

**Where things stand (2026-11-09):** Phases 1–6 are done (Phase 5 shipped slices 5a, 5a.1, 5b, 5c,
5dg-a and 5dg-b; Phase 6 shipped the `tricorder-module` command, tagged `v0.5.0` after the final
review). On 2026-11-09 every follow-up and the repo-structure checker went through the decision
flow; the outcome is the Phase 7 slice plan under Follow-ups. Later that day the 16 open `RULES.md` rows
were closed (GS-4, 7, 13, 16, 17, 30, 32, 40, 47, 48, 54, 55, 68, 82, 86 and EG-D2; the rules are
`strenum`, `enumgroup`, `chainlen`, `xtestfunc`, `omitzeronum`, `onemock` and `ifaceowner`, the rest
config and status changes), so no row is GAP or
`unscheduled`, and Phase 7's D1–D3 shipped with them (7c below). Fleet integration is deferred.
`RULES.md` lists every rule `All()` and `modrules.All()` hold.

**How to pick up a phase or slice:**
1. Read this file and the phase's design.
2. Read `RULES.md` for current status.
3. Read the relevant `docs/research/` report.
4. Brainstorm the open questions. A Phase 5 slice from 5c on starts with a design addendum
   (D152, below).
5. Write a plan with `superpowers:writing-plans`.

Research inputs, verified 2026-09-27:

| File | Use |
|---|---|
| `docs/research/upstream-rules.md` | The upstream rule catalogue (124 rules, 17 conflicts) |
| `docs/research/coverage.md` | go-standards and modern-go-guidelines mapped to existing linters, with the GAP list |
| `docs/research/plugin-mechanics.md` | Plugin workflow and gotchas |
| `docs/research/baseline.golangci.yml` | The verified existing-linter baseline |

---

## Done

### Phase 1: Foundation Plus First Batch (Done 2026-09-28)

Design `docs/designs/2026-09-27-tricorder-design.md` (D1–D42);
plan `docs/plans/2026-09-27-tricorder-implementation.md`.
- The repo skeleton, the `tricorder` plugin with its `disable` setting, `internal/gover`, the
  baseline `config/golangci.yml`, the consumer template `config/custom-gcl.yml`, the e2e harness
  and `RULES.md`.
- Ten analyzers: `cobrarune`, `ctxname`, `chandir`, `httptimeout`, `tlsfloor`, `enumstringer`,
  `newval`, `nogoinctor`, `benchloop`, `sprintfbytes`.
- Proposed corrections to `modern-go-guidelines.md` (a generated snapshot), `go-standards.md`
  and `12-factor-go-mapping.md`, in `docs/proposed/` (design §9).

### Phase 2: Map the Upstream Catalogue (Done 2026-09-28)

Design `docs/designs/2026-09-28-tricorder-phase2-design.md`
(D43–D56); plan `docs/plans/2026-09-28-tricorder-phase2-implementation.md`;
evidence `docs/research/upstream-probe.md`.
- `internal/typeident` replaced five private copies of named-type identity.
- Every upstream rule became a `UP-` row with a fixture in `e2e/testdata/upstream/`, pinned by
  the golden `expected.txt` and `TestUpstreamStatusMatchesEvidence` (D46). The 124 rows mapped to
  37 ENFORCED, 35 PARTIAL, 38 GAP, 13 DECLINED and 1 NOT-STATIC; no row is `UNMAPPED`.
- Linter settings that closed gaps were enabled (D48, D49).

### Phase 3: Remaining go-standards Gaps (Done 2026-10-03)

Design `docs/designs/2026-09-28-tricorder-phase3-design.md`
(D57–D130), run as four slices. No RULES.md row is left GAP with Phase `P3`.
- **3a** (plan `docs/plans/2026-09-28-tricorder-phase3a-implementation.md`): `internal/enumident`,
  `internal/cobraident`; `cobravar`, `enumtext`, `strenumcodec`, `srvtimeout`, `secretfield`,
  `libpanic`.
- **3b** (plan `docs/plans/2026-09-30-tricorder-phase3b-implementation.md`): `internal/flagident`,
  `internal/varident`, `internal/constident`; `flagname`, `persistflag`, `cobrahelp`, `cobraout`,
  `cobractx`.
- **3c** (plan `docs/plans/2026-10-02-tricorder-phase3c-implementation.md`): `internal/objident`,
  `internal/testident`, `internal/panicident`, `scope.TestFiles`; `integtag`, `testifymix`,
  `testrelpath`, `assertreuse`, `fatalloop`, `testpanic`.
- **3d** (plan `docs/plans/2026-10-03-tricorder-phase3d-implementation.md`): `optionstyle`,
  `buildererr`, `versionvars`; revive `argument-limit` at 5 parameters outside tests (D61, D82);
  `typeident.IsError`.
- Each slice also wrote the go-standards text its rules check into `docs/proposed/`.
- Declined: `viperdefault` (D59), because go-standards §10 builds Viper with
  `ExperimentalBindStruct()`, which keeps env-only keys.

### Phase 4: Modern-Idiom Gaps (Done 2026-10-15)

Design `docs/designs/2026-10-14-tricorder-phase4-design.md`
(D131–D151), run as two slices. Every rule is version-gated. No RULES.md row is left GAP or
PARTIAL with Phase `P4`.
- **4a** (plan `docs/plans/2026-10-14-tricorder-phase4a-implementation.md`): the `gcl:build`
  toolchain-freshness check (D148); `internal/exprident`, `internal/stmtident`; `clearloop`,
  `sliceindex`, `minmaxloop`, `reverseloop`, `deletefunc`, `appendclone` (no auto-fix, D137).
- **4b** (plan `docs/plans/2026-10-14-tricorder-phase4b-implementation.md`): the missing Phase 1
  forms (`sprintfbytes` spread calls, D141; `benchloop` with `b.N` after the loop, D142; `newval`
  non-constant initializers, D143); `exprident.OwnType` and `CallFree`, `objident.PackageAt`,
  `testident.CanStop`; `cmpor`, `oncefunc`, `sortedkeys`.

### Phase 5, Slices 5a, 5a.1 and 5b (Done 2026-10-17)

Design `docs/designs/2026-10-16-tricorder-phase5-design.md`
(D152–D185) and addendum
`docs/designs/2026-10-16-tricorder-phase5a1-addendum.md`
(D186–D189).
- **5a errors** (plan `docs/plans/2026-10-16-tricorder-phase5a-implementation.md`, 2026-10-16):
  the repo-local lint cache `bin/gcl-cache` (D171); `exprident.Print`,
  `typeident.ImplementsError` and `Nillable`, `panicident.IsMust`; `typednilerr`,
  `logandreturn`, `errunwrap`, `errstrcmp`, `mustcall` (which absorbs the planned `regexpinfunc`,
  D156), `mainexit`, `libloglevel`, `errstring`, `inband`. go-standards §5.4 settled for Go canon
  (D155). UP-11 and UP-91 declined (D160, D163).
- **5a.1** (plan `docs/plans/2026-10-16-tricorder-phase5a1-implementation.md`, 2026-10-16):
  `mustcall`'s file-read, compiled-in-template and other-`Must*` messages (D186); `errstrcmp` on
  either argument of `EqualFold`/`Compare` and on testify's `f` assertions (D187).
- **5b concurrency** (plan `docs/plans/2026-10-17-tricorder-phase5b-implementation.md`,
  2026-10-17): `testident.Stops`, `internal/ctorident` (now shared by `nogoinctor` and
  `golife`), `internal/ifaceident`; `lockdefer`, `gofatal`, `golife`, `nocopy`, `sigchan`,
  `refrecv`, `mutexfield`, `ctxtype`, `ctxerr`. UP-65 and EG-FN4 end PARTIAL (straight-line
  `Lock`…`Unlock` declined, D180); UP-58 ends PARTIAL (other pointer-method types declined,
  D168). The slice's final fix wave exported `stmtident.Body`, added
  `typeident.IsContext`, made `sigchan` report neither field when one local channel
  is stored in two, made `refrecv` count passing the receiver on as a reassignment
  (narrows design §7.6), and made `ctxtype` compare methods with
  `types.MissingMethod`.

### Phase 5, Slice 5c (Done 2026-11-05)

Addendum `docs/designs/2026-10-18-tricorder-phase5c-addendum.md`
(D190–D202); plan `docs/plans/2026-10-18-tricorder-phase5c-implementation.md`.
- **5c types and fmt:** `internal/printident` (with `errstring`'s format scanner moved into it,
  D200b), `internal/optionident` (from `optionstyle`), `objident.UsedAsValues` (from `chandir`);
  `printfstyle`, `ptrstringer`, `constbytes`, `blankvar`, `initstyle`, `boundarycopy`,
  `timeunit`, `testdouble`, `typealias`, `ptrparam`. UP-90 declined (D190). go-standards §12
  names Google's interface-return exceptions and §8.4 takes the canon's test-double order, in
  `docs/proposed/` (D197).

### Phase 5, Slice 5dg-a (Done 2026-11-07)

Addendum `docs/designs/2026-11-06-tricorder-phase5dg-addendum.md`
(D203–D231), built without a transcribed plan (D204).
- **5dg-a tests, declarations and control flow:** `testident.TableOf`, `testident.OuterBody`,
  `exprident.PanicFree`, `objident.Const` and `varident.Escapes` (moved from `cmpor`);
  `subtestname`, `tablerow`, `gotwant`, `fieldcompare`, `emptyslice`, `ifassign`, `rawstring`,
  `yodaconst`, `linebreak`, `resultname`; `fatalloop` reports a setup-shaped `Fatal` for one table
  entry (D221). go-standards Appendix F names its subtests without spaces, in `docs/proposed/`
  (D228). `All()` holds 77 rules; the upstream golden has 280 lines.

### Phase 5, Slice 5dg-b (Done 2026-11-08)

Same addendum, §5.12–§5.26 and §9b (the run's amendments), built without a transcribed plan
(D204).
- **5dg-b naming, imports and docs:** `docident.Of` (extracted from `typealias` and `testdouble`)
  and `docident.PackageDocs`, `nameident.Words`, `dirident.Go` (shared with `mustcall`),
  `canonident.Signature` (shared with `recvname`), `ifaceident.Fixed`, `ifaceident.Declared` and
  generic-interface matching, `objident.Collides` (shared by `namerepeat`, `ctorname`,
  `printfname`); `pkgdocfile`, `cmddoc`, `docphrase`, `examplefile`, `blankimport`, `importalias`,
  `namecase`, `recvname`, `namerepeat`, `getter`, `canonmethod`, `ifacename`, `ctorname`,
  `printfname`. revive `package-naming` gains Google's common-variable names (D206), and
  goprintffuncname is off in favour of `printfname` (D214). `All()` holds 91 rules; the upstream
  golden has 314 lines. Phase 5 is done: no RULES.md row is GAP or PARTIAL `P5`.

### Phase 6: Module-Wide Analysis (Done 2026-11-09)

Design `docs/designs/2026-11-08-tricorder-phase6-design.md`
(D232–D252, with §12, the run's amendments), from the evidence pack
`docs/research/2026-11-08-phase6-evidence.md`, built without a
transcribed plan (D204) and tagged `v0.5.0`.
- **`tricorder-module`:** a second command that loads the whole module, because a golangci-lint
  plugin sees one package at a time (D232). `internal/modcheck` (load, the `Module` facts, `Report`
  with the `//tricorder:ignore` directive, `Write` for text, JSON and SARIF) and one package per
  rule under `internal/modrules/`, listed by `modrules.All()`: `singleimpl` (GS-43), `localiface`
  (UP-74), `modalias` (UP-21, the module-wide clause) and `geninst` (UP-82). cobra is a direct
  dependency (D250). tricorder's own `lint` task runs the command (D247). The upstream golden
  has 321 lines; RULES.md has a `TM-` table and no row is GAP, PARTIAL or NOT-STATIC `P6`.
- The consumer install path is `go run github.com/jacaudi/tricorder/cmd/tricorder-module@v0.5.0`
  from the module root; `config/custom-gcl.yml` now pins the current release.

---

## Remaining Work

### Phase 5: Slices 5d–5g (Done 2026-11-08)

**Designed in one addendum (2026-11-06):**
`docs/designs/2026-11-06-tricorder-phase5dg-addendum.md`
(D203–D231), from the evidence pack
`docs/research/2026-11-06-phase5dg-evidence.md`. It
amends D152: the 37 rows run as two slices, **5dg-a** (5d + 5g, 13 rows, tag `v0.3.0`, done
2026-11-07) then **5dg-b** (5e + 5f, 24 rows, tag `v0.4.0`), each built on its branch without a transcribed plan
(D204). The table below is the recon the addendum started from; where they differ, the addendum
wins.

The authority before the addendum was the Phase 5 design, §4.1 (rows per slice) and §8 (what is
settled for each). Slices run in this order. Each starts with a design addendum
(`docs/designs/<date>-tricorder-phase5<x>-addendum.md`), written against the merged `main`
after the previous slice, with its own design gate and jacaudi's approval, before its plan is
written (D152). The addendum may merge or rename the candidate analyzers below.

Phase 5 is done: `grep -cE '\| (GAP|PARTIAL) \| P5' RULES.md` prints 0 since slice 5dg-b; each row ends ENFORCED, PARTIAL with its missing clause declined or
deferred (Phase `—` or `P6`), or DECLINED.

| Slice | Rows | Candidate analyzers (design §8) | Open points for the addendum |
|---|---|---|---|
| **5d** tests | 6: UP-115, UP-116, UP-117, UP-120, UP-121, UP-123 | `gotwant`, `tablerow`, a `fatalloop` extension (UP-117), `subtestname` (D167, with the go-standards Appendix F fix), `fieldcompare` (low priority); a table resolver in `internal/testident` | — |
| **5e** naming | 15: UP-1, UP-4, UP-5, UP-6, EG-N8, UP-7, EG-N10, UP-8, EG-N11, UP-13, EG-N6, UP-14, UP-15, UP-17, UP-20 | `canonmethod` and `getter` (both on `ifaceident.Foreign`; D161), `printfname`, `ctorname`, `namecase` (D165), `recvname`, `ifacename`, `namerepeat` (D164), `pkgname` | The loose EG-N6 trigger (it also flags `tabwriter.NewWriter`); UP-17's denylist |
| **5f** imports and docs | 9: UP-21, UP-22, UP-24, UP-28, UP-29, UP-30, UP-31, UP-33, GS-39 | `blankimport`, `importalias`, `docphrase` (D166), `pkgdocfile` (D157), `cmddoc` (D158, with the snippet fix), `examplefile` | UP-21's module-wide clause goes to Phase 6 (D168) |
| **5g** declarations and control flow | 7: UP-87, UP-94, UP-95, UP-96, UP-97, UP-98, UP-100 | `ifassign`, `linebreak`, `yodaconst`, `rawstring`, `resultname`, `emptyslice` | Whether UP-87 ships or is declined on its evidence (production 0/2/6, mostly nil-meaningful) |

Already settled for these slices: no auto-fixes (D154); the message form (D172); test files are
checked unless a rule's addendum says otherwise (D173); UP-11, UP-91 DECLINED and UP-93 Phase `—`
(D177). Revive `string-format` stays off (D54), so these rows need analyzers.

Kept off the list because existing linters cover them: test helpers calling `t.Helper()`
(`thelper`), exiting with pending defers (gocritic `exitAfterDefer`), goroutines in `init()`
(`gochecknoinits`), and flags defined only in `main` (depguard `flags-in-main-only`).

### Separate Sub-Project: Repo-Structure Checker

**Decided 2026-11-09** through the decision flow
(`docs/research/2026-11-09-followups/decisions.md`, group A,
evidence in `A.md`). Every check has a go-standards section behind it (step 2) or Go-team practice
(step 1); none was dropped. Package-shaped checks become `tricorder-module` rules (D234 left room for
them); file, git and toolchain checks become tasks in tricorder's own `.taskfiles/`, and reach the
fleet templates with fleet integration. Slice 7e below builds them.
- **`tricorder-module` rules:** no `pkg/` path element (`pkgdir`, §2); every released binary at
  `cmd/<bin>/` with a `main.go` (`cmdlayout`, §2 and §6, sharing `versionvars`' exemption list);
  `examples/<name>/` as `package main` with a README and no nested `go.mod` (`examplelayout`, §2,
  §11.4, D24).
- **Tasks:** the taskfile contract checked with `git ls-files` (APFS is case-insensitive; D11);
  `-c .golangci.yml` on the lint and fmt commands, so a missing config fails instead of falling back
  to defaults (§8.5); no tracked `vendor/` (§10); no cgo, by `CGO_ENABLED=1 go list -deps` for linux
  and darwin with a per-repo allowlist, because `go list -f '{{.CgoFiles}}'` misses cgo under
  `CGO_ENABLED=0`, in other-GOOS files and in dependencies (§9.3, GS-36); a four-target
  `CGO_ENABLED=0` cross-compile of `./...` (§9.4); fuzz corpora under `testdata/fuzz` neither ignored
  nor left untracked (§8.6; the directory exists only after a fuzz failure).
- **README section order (§11.1, jacaudi 2026-11-09):** markdownlint MD043 on `README.md`, lenient:
  case-insensitive, other sections allowed between the required ones, `## Examples` required only
  when `examples/` exists. No sampled README complies today; tricorder's is rewritten in 7e, the
  fleet's with fleet integration.
- **README order follows the README standard (#23, 2026-12-01):** #22 moved tricorder's README and
  `readme:check` to the README standard's order, which wins over §11.1 on README layout; §11.1,
  Appendix H and GS-95 now restate it, and `TestReadmeSectionsAgree` keeps them and `readme:check`
  in step. "§11.1's order" in this file means that order from here on; `## Examples` is no longer a
  README section.
- **Already enforced:** `go mod tidy -diff` (`tidy:check`) and `govulncheck` (`vuln`); they gain
  RULES.md GS rows only.

### Fleet Integration

**Deferred by jacaudi (2026-11-09, follow-up B6).** `tricorder module` runs only in tricorder for
now. Facts for when it resumes (evidence `research/2026-11-09-followups/B.md`):
- **Access:** `github.com/jacaudi/tricorder` is a private repository, so consumers' `golangci-lint
  custom` (the plugin) and `go run …/cmd/tricorder@vX module` need `GOPRIVATE` and a read credential
  in every CI, plus Renovate host rules — or the repository made public. Undecided.
- **Renovate:** a bare `go run …@vX` line in a taskfile is not bumped (verified, Renovate 44.7.1).
  Use an annotated `TRICORDER_VERSION` var plus a taskfile regex custom manager in
  jacaudi/renovate-config. The fleet's existing `# renovate:` annotations are not extracted under
  the shared presets either.
- **Release:** published. `v0.1.0`–`v0.7.0` were tagged by hand; later releases come from
  release-please (see Maintenance, "Releasing"). The live consumer test of `docs/examples/custom-gcl.yml` that Phase 1 could only check statically (design §2) is
  still to run.
- **Consumer lint cache:** golangci-lint v2.15.0 hashes `Module@Version` for a version-pinned plugin
  (PR #6827), so a consumer pinned by `version:` gets a fresh cache salt on each tricorder upgrade.
  In effect whenever the `golangci-lint` that runs `golangci-lint custom` is v2.15.0 or later,
  whatever the top-level `version:` says (`pkg/commands/internal/builder.go:258` runs in that CLI and
  feeds `main.version`, the binary salt in `pkg/commands/run.go:652-655`). The setup action and the
  example workflow install 2.15.0; a consumer with an older v2 CLI on `PATH` still gets the old salt.
  A `path:` plugin still hits the subdirectory defect D171 works
  around (kept, not reported upstream: jacaudi, 2026-10-16 and 2026-11-09).
- **`templates/taskfiles/go.yml`:** adopt tricorder's D25 deviation (`lint` through `gcl:build`
  and `bin/custom-gcl run`; `fmt`/`fmt:check` through `bin/custom-gcl fmt`), then the `tricorder module`
  line with the tags derived from `run.build-tags` (B1b), the repo-structure tasks (slice 7e), and the
  `bench` and `bench:compare` tasks (#5). Its `build` task should set `CGO_ENABLED=0` (§9.3).
- **`templates/lint/.golangci.yml`:** replace it with, or generate it from, tricorder's
  `config/golangci.yml`, so the fleet has one baseline and not two (D12). Add
  `templates/.custom-gcl.yml`.
- **`templates/actions/setup/action.yml`:** align its golangci-lint pin (2.12.2) with tricorder's,
  keeping the `# renovate:` annotation; confirm git and network access for `golangci-lint custom` in
  CI; cache `bin/custom-gcl` keyed on `.custom-gcl.yml` plus the plugin version.
- **`templates/ignore/gitignore.base` drift:** the template commits `.worktrees/` to `.gitignore`,
  while feature-workflow keeps it in `.git/info/exclude`. Reconcile the template.
- **READMEs:** stormglass, fleet-cli and diyddns rewritten to §11.1's order (A6).
- **Decide:** whether CI builds the custom binary per repo (about 13 s cold and 7 s warm locally) or
  downloads a prebuilt `custom-gcl` released by tricorder (faster, but adds a release pipeline).

### Standards-vs-Canon Conflicts

Standing instruction (2026-09-27): wherever go-standards contradicts established Go practice,
present the pros and cons to jacaudi and get a decision **before** encoding the rule. A conflict
the Phase 1 design §5 precedence does not settle goes the same way. Phase 1's conflicts are
settled (D21–D24). Every conflict found in the same audit is now settled too:

| Conflict | go-standards | Established practice | Settled |
|---|---|---|---|
| Fluent and composable builders | §5.2, §5.3 bless method chains | Chains can't return errors mid-chain; Google prefers option structs or functional options | 2026-09-28: keep builders with a sticky error, and `Build()` returns `(T, error)`. §5.2 and Appendix D amended in P3; `buildererr` enforces it |
| Validate at first use | §5.4: no `(T, error)` for compile-time inputs; validate at first use | Fail fast; stdlib uses `Must*` for compile-time inputs (`regexp.MustCompile`) | 2026-10-16: Go canon (D155). §5.4 becomes "fail fast on fixed inputs" in `docs/proposed/go-standards.md`; `mustcall` enforces it |
| iota enum JSON | §4.2: implement `MarshalJSON`/`UnmarshalJSON` | `encoding.TextMarshaler` also covers map keys, YAML, flags and slog | 2026-09-28: `MarshalText`/`UnmarshalText`. §4.2, §4.3 and Appendix A reworded in P3; `enumtext` enforces it |
| `doc.go` always | §11.2: package docs live in `doc.go` | Go Doc Comments: any one file; `doc.go` is a convention for large packages | 2026-09-28: keep and enforce (stricter than canon, not contrary); `pkgdocfile` in slice 5f (D157) |
| No global Cobra command vars | §6: `newXxxCmd()` constructors | cobra-cli generates `var rootCmd` + `init()`; the Go canon on globals supports go-standards | 2026-09-28: keep §6 and enforce it; `cobravar` enforces it (GS-19) |

---

## Follow-Ups: Decided 2026-11-09

Every unscheduled follow-up (and the repo-structure checker's checks) went through jacaudi's decision
flow (`docs/research/2026-11-08-decision-flow.svg`): an Opus agent per
group researched each item and quoted its primary sources, and every step-3 item, plus two
cross-checks, was re-verified from step 1 by Fable, briefed cold; all confirmed. The decision table is
`docs/research/2026-11-09-followups/decisions.md`; the evidence
per item is in `A.md`–`F.md` there, the verifications in `verify-*-result.md`. IDs below are the table's.

### Phase 7: Follow-Up Slices (Proposed)

Each slice starts with a short design addendum (D152) that takes the table's decisions as settled
and fixes shapes, messages, tests and golden lines. Order: 7a and 7b first (7b's helpers are used by 7c
and 7d); 7e is independent.

- **7a — baseline config and docs (no analyzer code).** Done 2026-11-28, `a066f77..e74014c` on
  `feat/phase7`, except B5: the tricorder-mcp design's §4.4 amendment already replaced the pin test
  (every require checked against golangci-lint's committed `go.mod`, with `x/mod/semver`), so B5's
  "seven requires, exactly" no longer fits: superseded, with no code change (jacaudi, 2026-11-28).
  `TestGoModPins` checks every require, direct and indirect, against the committed golangci-lint
  v2.14.0 `go.mod`, which is the real invariant (nothing newer than the host). B2 is GS-89; B4 also dropped
  `cmd/tricorder-mcp`'s copy of the nolint. The E9a roadmap clause was already gone.
  - iface `unexported` (B2): enable it, exclude `_test.go`, add a GS row and the §12/D240 carve-out
    (an interface in an exported signature is not a single-use export; go-standards §1 wins).
    Churn 0/10/0, self 0.
  - errcheck `exclude-functions: [errors.AsType]` and drop the `//nolint:errcheck` in
    `cmd/tricorder-module` (B4); the line was deleted on the golangci-lint v2.15.0 bump (#128):
    errcheck v1.30.0 skips `errors.AsType` itself (`errcheck/errcheck.go:434,491-515`).
  - Duplicate pairs: `-ST1006` (revive receiver-naming covers it; C2a); `-ST1003` with its five extra
    initialisms moved into revive var-naming (C2c, its own commit, golden −14); gocritic
    `importShadow` and revive `import-shadowing` kept as complementary and documented (C2b).
  - revive `forbidden-call-in-wg-go` (E1).
  - `--tags` derived from `run.build-tags` with yq in `.taskfiles/go.yml`, replacing the hand-sync
    guard test (B1b). B5 (`TestGoModPins` asserting all seven requires exactly) is superseded, above.
  - Docs: the 5c addendum §5.8 erratum (F4); RULES.md GS-76 (copyloopvar is not enabled); Doc
    rewordings — `timeunit` unit-bearing types are reported on purpose (F12), `printfstyle`'s local
    func-literal wrapper miss (F2), `ctxerr` and consumer-site interfaces (E9b), `ptrparam`'s reason
    not to use `ifaceident.Fixed` (C4), `subtestname` defers `tt := tt` to `forvar` (C9).
- **7b — shared helpers (DRY tier A).** Done 2026-11-28, `56c9349..6ab4a00` on `feat/phase7`.
  Golden −2: 7e's incidental `cmdlayout` lines on `up028/mainform` and `up050` are silenced with
  `//tricorder:ignore cmdlayout`, as the fixtures already silence `versionvars`. No other golden
  line changed: no corpus or fixture holds `type P = *T`, `TryGo`, `AfterFunc` or a constrained
  generic interface, and goldens carry no message text.
  - `typeident.ReceiverBase` for the seven receiver-base-type copies (C5); fixes `refrecv`'s miss and
    a `ptrstringer` false positive on `type P = *T`.
  - One spawner matcher and `objident.FuncDecls` (E2; `nogoinctor` gains `TryGo`, `gofatal` gains
    `time.AfterFunc`).
  - `exprident.Callee` for the four callee namers (F5); `timeunit` uses `nameident.Words` (C3).
    A callee over 40 runes is now `….Name` in `printfstyle`, `ptrstringer` and `libloglevel`, and
    `ctxerr` strips an index expression (`calls fns`); addendum §5.1 amended.
  - `ifaceident` validates bound type parameters against their constraints (C6); `getter` and
    `printfname` tests cover the implementer a constraint excludes.
- **7c — idioms, errors and imports analyzers.** Done 2026-11-28, `7a32c6e..0bc2102` on
  `feat/phase7`, except D4 (parked by jacaudi) and H1 (ruled below, built 2026-11-29 in `eda658c`). D1–D3
  shipped 2026-11-09 with the 16 rows. Golden +1: `up098.go:32`, C8's call-argument case.
  - D4, D132's fixes for `clearloop` maps and `sliceindex`: parked by jacaudi.
  - `mustcall` reports a package-level `Must*` initializer that reads files, outside package main
    (D8). gochecknoglobals skips a `Must*` initializer through a `source:` exclusion, and go-standards
    §5.4 drops its nolint sentence (D6). The tree had no `//nolint:gochecknoglobals` to remove.
  - `libloglevel` reports slog's `Info`/`Warn`/`Error` (and `Context` forms) by name, called or as a
    value. forbidigo's two slog patterns and its `cmd/` text exclusion are gone (D7). The forbidigo
    and sloglint pair on a library `slog.Info` line becomes `libloglevel` and sloglint `no-global`:
    two faults, the level and the global logger. H1 (library code is code another module can
    import) is not built in Phase 7: a per-package analyzer cannot tell whether the module builds a
    binary. jacaudi ruled on 2026-11-28 that H1 becomes a tricorder setting: `application: true`
    exempts `internal/` from libloglevel's Info+ check. Built 2026-11-29 in the review-adoptions
    batch (`eda658c`). A `tricorder module` rule follows after B6 (issue #7).
  - `blankimport` reports the later blank imports of a group, which revive skips (C7). `linebreak`
    reports a header broken inside a call's arguments (C8: D218's text; self 0); RULES.md UP-98
    (PARTIAL while C8 was open) now has golden evidence for it.
  - `cmpor`, `oncefunc` and `sortedkeys` report when the package name is shadowed (D5).
- **7d — concurrency and types/fmt analyzers.** Concurrency half done 2026-11-28,
  `9b6f9e5..9dea3fc` on `feat/phase7`; the types/fmt half (F1, F3, F6–F11) is parked by jacaudi.
  No golden line changed: no upstream or current fixture holds a `select` release, labeled `Lock`,
  restoring re-`Lock`, a lock held at `t.Fatal`/`Goexit`, a copy into a non-print interface
  parameter, a type-parameter range, or a function only started with `go`.
  - `lockdefer`: a `select` whose every clause unlocks releases the lock; a labeled `Lock` is
    checked; a re-`Lock` that restores a lock taken outside its list is not checked on its own,
    and `unlockedBefore` decides by ownership, the nearest earlier unlock or re-`Lock` (E3). Exits
    include `runtime.Goexit` and `testident.Stops` calls (`t.Fatal`), with the
    `runtime/crash_test.go:143` shape as a fixture; `os.Exit` and `log.Fatal` stay out (E4).
    Design §7.1 amended (plan rulings 5, 6 and 31's re-Lock false positive reversed).
  - `nocopy`: a copy passed to an interface parameter is reported, except a print call's
    interface operands (`printident.Split`, ptrstringer's), so it requires `printf.Analyzer` (E5);
    the range value over a type parameter whose type terms are all slices, arrays or maps (E6).
    Design §7.4 amended (plan ruling 18 reversed).
  - `ctxerr`: for a function the package's non-test code only ever starts with `go` (new
    `objident.GoOnly`; never on zero references), the advice names Go on a zero-value
    `errgroup.Group`, whose `Wait` blocks (E8; amends D181 under go-standards §13). The
    goroutine-entry known false positive is dropped from the Doc. Design §7.9 amended.
  - Parked by jacaudi: `ptrstringer` nested operands and slog attributes (F1); `printfstyle`
    cross-package e2e fixture (F3) and Sprintf-like wrappers (F6); `timeunit` module-path fact for
    nested modules (F9); `blankvar` side-effect clause (F10) and file-qualified zero values (F11);
    the deferred 5c fixtures (F7) and `ptrparam`'s generic-interface fixture (F8).
- **7e — repo-structure checks in tricorder.** Done 2026-11-28, `762cf24..6d1b50e` on
  `feat/phase7`. The repo-structure checker section above:
  `pkgdir`, `cmdlayout`, `examplelayout` and `pkgname` (C1, importer-shadowed package names) as
  `tricorder-module` rules; the taskfile, vendor, cgo, cross-compile, fuzz-corpus and README-order
  tasks; tricorder's README rewritten to §11.1.
  - `versionvars`' exemption is `pathident.Unreleased`, shared with `cmdlayout`; the module-rule
    tests share `internal/modcheck/modchecktest` (the extraction trigger, now met). Self hits fixed:
    two locals renamed for `pkgname`. Golden +2: `cmdlayout` on the `up028/mainform` and `up050`
    main packages.
  - The tasks are in `repo:ci` (`taskfile:check`, `readme:check`) and `go:ci` (`vendor:check`,
    `cgo:check` with an empty `CGO_ALLOW`, `cross:check`, `fuzz:check`); `lint`, `fmt` and
    `fmt:check` pass `-c .golangci.yml`. `readme:check` needs Node.js (`npx`, markdownlint-cli2
    0.24.2). The README's Skills and MCP server sections moved to `docs/skills.md` and
    `docs/mcp-server.md`.

### Resolved Without New Work

Dropped as stated; the researched replacement was confirmed by Fable (evidence in the table).
- B1a `--disable` stays a flag (reopen if two fleet repos carry the same `--disable`). B3 no
  baseline alias map (only `pb` is mandated; a repo adds importas entries if it wants fixed names).
- D5 replaced by "report always" (7c, done). E7 no cancellation-inspector exemption (D153 nolint route).
  E8 replaced by the errgroup message (7d). E9a already shipped (6a44193). E9b, F2, F12, C4, C9:
  doc lines only (7a). C2b: both linters kept (7a).

### Deferred by jacaudi (2026-11-09)

- Fleet integration of `tricorder module` (B6); see Fleet integration above.
- Filing the golangci-lint `dirhash.go` cache-salt defect upstream (D9): kept not reported.

### Triggers

- `identExprs` (emptyslice, fieldcompare): extract at a third copy, if the extraction gate still
  holds (C10).

---

## Considered and Not Taken (2026-11-28 Reviews)

From the home-operations review §5 and the samber/cc-skills-golang review §5 (both 2026-11-28),
ruled by jacaudi; one line each, with the reason.

- **A global default logger** (`slog.SetDefault`, then `slog.Info` anywhere): it costs testability
  and per-request context; §7 injects the logger, and sloglint `no-global` enforces it (GS-26).
- **`_ =` for fire-and-forget calls:** errcheck `check-blank` found 483 unchecked production errors
  in the org's code, mostly real `Close` and write errors (UP-36).
- **The `"<package>: %w"` origin prefix:** UP-35 stays DECLINED (D50); the org's own code mostly
  does not follow it.
- **Black-box `_test` packages by default:** Google style decisions default to the same package,
  as `xtestfunc` does (GS-30).
- **No forcetypeassert in tests:** an unchecked assertion panics and aborts the whole test binary,
  which `testpanic` already rejects.
- **A TLS 1.2 floor and `pkg/`:** `tlsfloor`, with a justified per-endpoint exception, and §2 with
  `pkgdir` are stricter.
- **govulncheck as a daily job:** ours runs in `task ci`, a merge gate (GS-98).
- **The kubebuilder lint scaffold and `default: all`:** the first is weak (17 linters, and a regex
  used as a glob in `path: internal/*`); the second adds every new linter on each golangci-lint bump.
- **`warn-unused` in the shared baseline:** it warned 9 times on echo and 8 on konflate, because most
  baseline exclusions are preventive; it fits a consumer's own overlay.
- **samber's always-on router skill, `--fix` in agents, DI containers and samber's own libraries:**
  the router over-triggers by samber's own guide; `--fix` breaks D154 and samber's own guide; dig, fx,
  `lo`, `mo`, `ro` and `oops` stay banned (SR-9, §16).
- **samber's canon-conflicting advice:** nil-free slices, error strings lowercased through acronyms,
  `is` prefixes on bool fields, an `In` suffix, `input`/`expected`, no pointers on channels, and a
  mandatory interface assertion all contradict Go canon.
- **caarlos0/env instead of Viper:** kept Viper per §10 and D13, settled at decision-flow step 2. For
  it: zero dependencies against viper's 10, a struct that doubles as the config reference, built-in
  `,unset` and `,file`, no decode-hook ceremony. Against it: reflection-driven tag injection (GS-17),
  no file or flag precedence, and v11 retracted three releases for accidental breaking changes.

---

## Maintenance (Every Phase)

- **The standards are canonical in this repository** (`docs/standards/`, jacaudi 2026-11-09):
  `go-standards.md`, `modern-go-guidelines.md`, `12-factor-go-mapping.md` and the compiled
  `snippets/`. Edit them here, in the same commit as the rule or config change that follows from
  the edit. This is the only copy (jacaudi 2026-11-29, issue #9): tools outside the repo read it from
  GitHub, or through the `go-standards` skill that `tricorder mcp` serves. Do not install a copy
  in `~/.config/reference/`: the agent image re-syncs that directory at every start, so a local copy
  is lost at the next restart.
- **Skills copies:** `internal/skills/{tricorder-lint,go-standards}/references/` holds copies of
  `RULES.md` and `docs/standards/*.md` without a page's trailing `[← Back to README]` line, which
  would point outside an installed skill. After editing a source, run
  `go test -run TestSkillReferencesAreCurrent ./internal/repo -update` and commit the copies in the same
  commit. `internal/skills/use-modern-go/` is JetBrains' skill, unmodified (`SKILL.md`, `scripts/`);
  `references/` and the generated block of `docs/standards/modern-go-guidelines.md` come from
  `go generate ./...`: `internal/gen/mgg` runs the skill's own `scripts/run-tool.sh` (the CLI version
  is its `scripts/VERSION`), and `task generate:check` is in `task ci`. To take a newer guideline set,
  install the newer plugin and run `task skills:sync` (`internal/gen/mggsync` re-copies the skill from the
  newest installed plugin and rewrites `PROVENANCE.md` with each file's sha256; it is not a
  `go:generate` step), then `go generate ./...`, then the `-update` command.
- **tricorder mcp:** `cmd/tricorder` is in the main module, so `task ci` covers it. Bump
  `github.com/modelcontextprotocol/go-sdk` deliberately: re-run the Inspector check in
  `docs/mcp-server.md`, and `TestGoModPins` must stay green: no require newer than golangci-lint's,
  except the modules in `hostOverrides` (`internal/repo/pins_test.go`) at exactly their version.
- **Releasing (jacaudi 2026-11-29, commit 3de1ea4):** releases come from release-please PRs, never a hand-cut
  tag. On each push to `main`, the `release` job of `.github/workflows/ci.yaml` (which replaced
  `release.yml`; it runs only after `test`, `build` and `smoke` pass) opens or updates a release PR from the
  Conventional Commits since the last release; nothing is tagged until that PR is merged. Merging it
  creates the tag and GitHub release through the API, so release tags are unsigned (accepted). The
  PR writes `CHANGELOG.md`, `.github/.release-please-manifest.json` and the plugin `version:` in
  `docs/examples/custom-gcl.yml`, the line marked `x-release-please-version` (the generic updater;
  `TestConsumerPluginPinAnnotated` keeps the marker on that line alone), README.md's pins, each
  in an `x-release-please-start-version` block or behind an inline marker (`TestReadmePinsAnnotated`
  fails on an unmarked pin), the tricorder pins of `docs/deployment.md` and `docs/examples/`, marked
  the same way (`TestTricorderPinsAnnotated` fails on an unmarked pin or a file missing from
  `extra-files`), and the `metadata.version` line of the `tricorder-lint` and
  `go-standards` SKILL.md files, marked `x-release-please-version` (`TestSkillVersionsFollowRelease`
  holds it to the manifest). `bump-minor-pre-major`
  makes a breaking change before v1.0.0 bump the minor version, so v1.0.0 stays a deliberate
  `Release-As` commit. The workflow uses a GitHub App token when the `APP_ID` and `APP_PRIVATE_KEY`
  secrets exist, else `GITHUB_TOKEN`; a release PR opened with `GITHUB_TOKEN` triggers no workflows.
- **Bumping golangci-lint:** update the top-level `version:` of `docs/examples/custom-gcl.yml` by hand
  (release-please sets only the plugin `version:` below it), `.custom-gcl.yml`, README.md's Quick
  Start line (`golangci-lint custom` clones golangci-lint vX; `TestReadmePinsAnnotated` fails on a
  stale one), the golangci-lint
  `VERSION:` in `docs/examples/github-actions.yml` (`TestExampleInstallerPinned` holds it to the setup
  action's Renovate-moved pin), the `go.mod`
  `x/tools` pin, the `golangciVersion` constant in `internal/repo/pins_test.go` and the copy of
  golangci-lint's own `go.mod` at `internal/repo/testdata/golangci-lint-<version>.go.mod` together. Fetch
  the copy with `gh api -H 'Accept: application/vnd.github.raw' 'repos/golangci/golangci-lint/contents/go.mod?ref=<version>' > internal/repo/testdata/golangci-lint-<version>.go.mod`
  and delete the old one; `TestGoModPins` derives its limits from it, so it fails on a missing file or on
  any require newer than the new release's, except the modules in `hostOverrides`
  (`internal/repo/pins_test.go`) at exactly their version. Drop each override `TestGoModPins` reports
  as redundant (golangci-lint now requires it at or above that version, or not at all), and re-measure
  the consumer effect of the overrides left as `docs/designs/2026-12-01-tricorder-restructure-design.md`
  describes. Renovate leaves the capped modules alone (the `enabled: false` rule for the golangci-lint pins
  in `.github/renovate.json`), so raise the direct requires it lists toward the new release's versions by
  hand, add any module `TestRenovateSkipsCappedModules` names to that rule, and drop the entries
  golangci-lint no longer requires. Raise the floor in `config/golangci.yml`'s header when a config
  change needs the new release (as B4's did at v2.15.0). Then re-run the modernize-overlap check
  (Phase 4, D150) and `task e2e`.
- **Adding a rule:** update `RULES.md` in the same commit as the analyzer. Write the analyzer's
  `Doc` as a one-sentence title, a blank line and the detail (clauses, exemptions, known false
  positives, citations); add the rule's `RULES.md` row with its Source(s), Status and Phase
  cells, then run `go test -run TestRulesTableIsCurrent ./internal/repo -update`, which fills the rest of the
  row from the title. `TestDocTitlesAreOneSentence` rejects a title that runs past one sentence.
  Before writing an idiom rule, check that the x/tools modernize suite at the golangci-lint pin
  has not added it; if it has, mark the row ENFORCED instead.
- **Enabling a linter setting (churn rule):** run it on tricorder and one fleet repo first and
  record the new finding counts. A setting with more than 20 new findings in the fleet repo ships
  in its own clearly labelled commit (a Phase 2 user decision; D47 names the fleet repo).
- **Upstream golden:** after a golangci-lint bump or a config change, run
  `go test -tags e2e ./e2e -run TestUpstreamCatalogueMatchesExpected -update` and review the
  `e2e/testdata/upstream/expected.txt` diff. A removed line under an ENFORCED row re-statuses
  that row in the same commit (D46). Keep each package-name fixture directory (`up009/*`,
  `up010/*`, `up012/foo`) to a single `.go` file: revive `package-naming` reports once per
  directory, on whichever file it reaches first.
- **revive `string-format`:** do not enable it while its data race is unfixed upstream
  (`rule/string_format.go`, D54).

[← Back to README](../README.md)
