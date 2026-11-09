# go-tricorder: Roadmap

The multi-phase plan for codifying personal Go standards, modern Go and idiomatic Go into a lint
setup. Every phase reuses the Phase 1 architecture
([`designs/2026-09-27-go-tricorder-design.md`](designs/2026-09-27-go-tricorder-design.md)): one
package per rule, one line in `All()`, the §4.2 message contract, and version gates. Each phase
has a design in `docs/designs/` and one implementation plan per slice in `docs/plans/`, and each
slice runs in its own session and merges locally into `main`.

**Where things stand (2026-11-09):** Phases 1–6 are done (Phase 5 shipped slices 5a, 5a.1, 5b, 5c,
5dg-a and 5dg-b; Phase 6 shipped the `tricorder-module` command, tagged `v0.5.0` after the final
review). The repo-structure checker and fleet integration have not started. `RULES.md` lists every
rule `All()` and `modrules.All()` hold.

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

### Phase 1: Foundation plus first batch (done 2026-09-28)

Design [`2026-09-27-go-tricorder-design.md`](designs/2026-09-27-go-tricorder-design.md) (D1–D42);
plan [`2026-09-27-go-tricorder-implementation.md`](plans/2026-09-27-go-tricorder-implementation.md).
- The repo skeleton, the `tricorder` plugin with its `disable` setting, `internal/gover`, the
  baseline `config/golangci.yml`, the consumer template `config/custom-gcl.yml`, the e2e harness
  and `RULES.md`.
- Ten analyzers: `cobrarune`, `ctxname`, `chandir`, `httptimeout`, `tlsfloor`, `enumstringer`,
  `newval`, `nogoinctor`, `benchloop`, `sprintfbytes`.
- Proposed corrections to `modern-go-guidelines.md` (a generated snapshot), `go-standards.md`
  and `12-factor-go-mapping.md`, in `docs/proposed/` (design §9).

### Phase 2: Map the upstream catalogue (done 2026-09-28)

Design [`2026-09-28-go-tricorder-phase2-design.md`](designs/2026-09-28-go-tricorder-phase2-design.md)
(D43–D56); plan [`2026-09-28-go-tricorder-phase2-implementation.md`](plans/2026-09-28-go-tricorder-phase2-implementation.md);
evidence `docs/research/upstream-probe.md`.
- `internal/typeident` replaced five private copies of named-type identity.
- Every upstream rule became a `UP-` row with a fixture in `e2e/testdata/upstream/`, pinned by
  the golden `expected.txt` and `TestUpstreamStatusMatchesEvidence` (D46). The 124 rows mapped to
  37 ENFORCED, 35 PARTIAL, 38 GAP, 13 DECLINED and 1 NOT-STATIC; no row is `UNMAPPED`.
- Linter settings that closed gaps were enabled (D48, D49).

### Phase 3: Remaining go-standards gaps (done 2026-10-03)

Design [`2026-09-28-go-tricorder-phase3-design.md`](designs/2026-09-28-go-tricorder-phase3-design.md)
(D57–D130), run as four slices. No RULES.md row is left GAP with Phase `P3`.
- **3a** ([plan](plans/2026-09-28-go-tricorder-phase3a-implementation.md)): `internal/enumident`,
  `internal/cobraident`; `cobravar`, `enumtext`, `strenumcodec`, `srvtimeout`, `secretfield`,
  `libpanic`.
- **3b** ([plan](plans/2026-09-30-go-tricorder-phase3b-implementation.md)): `internal/flagident`,
  `internal/varident`, `internal/constident`; `flagname`, `persistflag`, `cobrahelp`, `cobraout`,
  `cobractx`.
- **3c** ([plan](plans/2026-10-02-go-tricorder-phase3c-implementation.md)): `internal/objident`,
  `internal/testident`, `internal/panicident`, `scope.TestFiles`; `integtag`, `testifymix`,
  `testrelpath`, `assertreuse`, `fatalloop`, `testpanic`.
- **3d** ([plan](plans/2026-10-03-go-tricorder-phase3d-implementation.md)): `optionstyle`,
  `buildererr`, `versionvars`; revive `argument-limit` at 5 parameters outside tests (D61, D82);
  `typeident.IsError`.
- Each slice also wrote the go-standards text its rules check into `docs/proposed/`.
- Declined: `viperdefault` (D59), because go-standards §10 builds Viper with
  `ExperimentalBindStruct()`, which keeps env-only keys.

### Phase 4: Modern-idiom gaps (done 2026-10-15)

Design [`2026-10-14-go-tricorder-phase4-design.md`](designs/2026-10-14-go-tricorder-phase4-design.md)
(D131–D151), run as two slices. Every rule is version-gated. No RULES.md row is left GAP or
PARTIAL with Phase `P4`.
- **4a** ([plan](plans/2026-10-14-go-tricorder-phase4a-implementation.md)): the `gcl:build`
  toolchain-freshness check (D148); `internal/exprident`, `internal/stmtident`; `clearloop`,
  `sliceindex`, `minmaxloop`, `reverseloop`, `deletefunc`, `appendclone` (no auto-fix, D137).
- **4b** ([plan](plans/2026-10-14-go-tricorder-phase4b-implementation.md)): the missing Phase 1
  forms (`sprintfbytes` spread calls, D141; `benchloop` with `b.N` after the loop, D142; `newval`
  non-constant initializers, D143); `exprident.OwnType` and `CallFree`, `objident.PackageAt`,
  `testident.CanStop`; `cmpor`, `oncefunc`, `sortedkeys`.

### Phase 5, slices 5a, 5a.1 and 5b (done 2026-10-17)

Design [`2026-10-16-go-tricorder-phase5-design.md`](designs/2026-10-16-go-tricorder-phase5-design.md)
(D152–D185) and addendum
[`2026-10-16-go-tricorder-phase5a1-addendum.md`](designs/2026-10-16-go-tricorder-phase5a1-addendum.md)
(D186–D189).
- **5a errors** ([plan](plans/2026-10-16-go-tricorder-phase5a-implementation.md), 2026-10-16):
  the repo-local lint cache `bin/gcl-cache` (D171); `exprident.Print`,
  `typeident.ImplementsError` and `Nillable`, `panicident.IsMust`; `typednilerr`,
  `logandreturn`, `errunwrap`, `errstrcmp`, `mustcall` (which absorbs the planned `regexpinfunc`,
  D156), `mainexit`, `libloglevel`, `errstring`, `inband`. go-standards §5.4 settled for Go canon
  (D155). UP-11 and UP-91 declined (D160, D163).
- **5a.1** ([plan](plans/2026-10-16-go-tricorder-phase5a1-implementation.md), 2026-10-16):
  `mustcall`'s file-read, compiled-in-template and other-`Must*` messages (D186); `errstrcmp` on
  either argument of `EqualFold`/`Compare` and on testify's `f` assertions (D187).
- **5b concurrency** ([plan](plans/2026-10-17-go-tricorder-phase5b-implementation.md),
  2026-10-17): `testident.Stops`, `internal/ctorident` (now shared by `nogoinctor` and
  `golife`), `internal/ifaceident`; `lockdefer`, `gofatal`, `golife`, `nocopy`, `sigchan`,
  `refrecv`, `mutexfield`, `ctxtype`, `ctxerr`. UP-65 and EG-FN4 end PARTIAL (straight-line
  `Lock`…`Unlock` declined, D180); UP-58 ends PARTIAL (other pointer-method types declined,
  D168). The slice's final fix wave exported `stmtident.Body`, added
  `typeident.IsContext`, made `sigchan` report neither field when one local channel
  is stored in two, made `refrecv` count passing the receiver on as a reassignment
  (narrows design §7.6), and made `ctxtype` compare methods with
  `types.MissingMethod`.

### Phase 5, slice 5c (done 2026-11-05)

Addendum [`2026-10-18-go-tricorder-phase5c-addendum.md`](designs/2026-10-18-go-tricorder-phase5c-addendum.md)
(D190–D202); plan [`2026-10-18-go-tricorder-phase5c-implementation.md`](plans/2026-10-18-go-tricorder-phase5c-implementation.md).
- **5c types and fmt:** `internal/printident` (with `errstring`'s format scanner moved into it,
  D200b), `internal/optionident` (from `optionstyle`), `objident.UsedAsValues` (from `chandir`);
  `printfstyle`, `ptrstringer`, `constbytes`, `blankvar`, `initstyle`, `boundarycopy`,
  `timeunit`, `testdouble`, `typealias`, `ptrparam`. UP-90 declined (D190). go-standards §12
  names Google's interface-return exceptions and §8.4 takes the canon's test-double order, in
  `docs/proposed/` (D197).

### Phase 5, slice 5dg-a (done 2026-11-07)

Addendum [`2026-11-06-go-tricorder-phase5dg-addendum.md`](designs/2026-11-06-go-tricorder-phase5dg-addendum.md)
(D203–D231), built without a transcribed plan (D204).
- **5dg-a tests, declarations and control flow:** `testident.TableOf`, `testident.OuterBody`,
  `exprident.PanicFree`, `objident.Const` and `varident.Escapes` (moved from `cmpor`);
  `subtestname`, `tablerow`, `gotwant`, `fieldcompare`, `emptyslice`, `ifassign`, `rawstring`,
  `yodaconst`, `linebreak`, `resultname`; `fatalloop` reports a setup-shaped `Fatal` for one table
  entry (D221). go-standards Appendix F names its subtests without spaces, in `docs/proposed/`
  (D228). `All()` holds 77 rules; the upstream golden has 280 lines.

### Phase 5, slice 5dg-b (done 2026-11-08)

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

### Phase 6: module-wide analysis (done 2026-11-09)

Design [`2026-11-08-go-tricorder-phase6-design.md`](designs/2026-11-08-go-tricorder-phase6-design.md)
(D232–D252, with §12, the run's amendments), from the evidence pack
[`research/2026-11-08-phase6-evidence.md`](research/2026-11-08-phase6-evidence.md), built without a
transcribed plan (D204) and tagged `v0.5.0`.
- **`tricorder-module`:** a second command that loads the whole module, because a golangci-lint
  plugin sees one package at a time (D232). `internal/modcheck` (load, the `Module` facts, `Report`
  with the `//tricorder:ignore` directive, `Write` for text, JSON and SARIF) and one package per
  rule under `internal/modrules/`, listed by `modrules.All()`: `singleimpl` (GS-43), `localiface`
  (UP-74), `modalias` (UP-21, the module-wide clause) and `geninst` (UP-82). cobra is a direct
  dependency (D250). go-tricorder's own `lint` task runs the command (D247). The upstream golden
  has 321 lines; RULES.md has a `TM-` table and no row is GAP, PARTIAL or NOT-STATIC `P6`.
- The consumer install path is `go run github.com/jacaudi/tricorder/cmd/tricorder-module@v0.5.0`
  from the module root; `config/custom-gcl.yml` now pins the current release.

---

## Remaining work

### Phase 5: slices 5d–5g (done 2026-11-08)

**Designed in one addendum (2026-11-06):**
[`designs/2026-11-06-go-tricorder-phase5dg-addendum.md`](designs/2026-11-06-go-tricorder-phase5dg-addendum.md)
(D203–D231), from the evidence pack
[`research/2026-11-06-phase5dg-evidence.md`](research/2026-11-06-phase5dg-evidence.md). It
amends D152: the 37 rows run as two slices, **5dg-a** (5d + 5g, 13 rows, tag `v0.3.0`, done
2026-11-07) then **5dg-b** (5e + 5f, 24 rows, tag `v0.4.0`), each built on its branch without a transcribed plan
(D204). The table below is the recon the addendum started from; where they differ, the addendum
wins.

The authority before the addendum was the Phase 5 design, §4.1 (rows per slice) and §8 (what is
settled for each). Slices run in this order. Each starts with a design addendum
(`docs/designs/<date>-go-tricorder-phase5<x>-addendum.md`), written against the merged `main`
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

### Separate sub-project: repo-structure checker

These rules are not go/analysis rules, so they need a separate command or CI step. Not yet
designed.
- no `pkg/`;
- `cmd/<bin>/main.go`;
- `examples/<name>/` as `package main` inside the main module, with a README (D24);
- lowercase `taskfile.yml` + `.taskfiles/` per the github-actions-align contract (`task ci`;
  D11);
- `.golangci.yml` at the repo root;
- README section order (go-standards §11.1);
- no `vendor/`;
- `go mod tidy -diff` is clean;
- `govulncheck` passes;
- no cgo (`go list -f '{{.CgoFiles}}'`; depguard cannot do this, verified; RULES.md GS-36);
- a cross-compile matrix;
- `testdata/fuzz` committed.

### Fleet integration

Make tricorder the lint gate that `github-actions-align` rolls out. Its templates live at
`~/.claude/skills/github-actions-align/templates/`, which is not a git repo, so these changes are
tracked here rather than as issues.

- **First, publish the release.** Tags `v0.1.0`–`v0.4.0` exist; `v0.5.0` follows the Phase 6
  merge, and pushing `main` and the tag waits for jacaudi. Then run the live consumer test of
  `config/custom-gcl.yml` that Phase 1 could only check statically (design §2).
- **Consumer lint cache:** a consumer that pins tricorder by `version:` without `path:` gets no
  plugin hash in golangci-lint's cache salt at all (from reading the source, not tested), so its
  lint cache must be cleared on every tricorder upgrade (D171).
- **`templates/taskfiles/go.yml`:** adopt go-tricorder's D25 deviation: `lint` depends on a
  `gcl:build` task (`golangci-lint custom` with `sources:`/`generates:`) and runs
  `bin/custom-gcl run`; `fmt`/`fmt:check` run through `bin/custom-gcl fmt`, so one golangci-lint
  version is used.
- **`templates/lint/.golangci.yml`:** replace it with, or generate it from, go-tricorder's
  `config/golangci.yml`, so the fleet has one baseline and not two (D12). Add
  `templates/.custom-gcl.yml`.
- **`templates/actions/setup/action.yml`:**
  - its golangci-lint pin is 2.12.2; align it with the tricorder pin (v2.14.0), keeping the
    `# renovate:` annotation;
  - confirm that git and network access are available to `golangci-lint custom` in CI;
  - cache `bin/custom-gcl` keyed on `.custom-gcl.yml` plus the plugin version.
- **`templates/ignore/gitignore.base` drift:** the template commits `.worktrees/` to
  `.gitignore`, while feature-workflow keeps it in `.git/info/exclude`. Reconcile the template.
- **Decide:** whether CI builds the custom binary per repo (simple, about 13 s cold and 7 s warm
  locally) or downloads a prebuilt `custom-gcl` released by go-tricorder
  (faster, but adds a release pipeline).

### Standards-vs-canon conflicts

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

## Follow-ups (unscheduled)

Each was checked against the code on 2026-10-17, the slice-5c items on 2026-11-05, the slice-5dg-a
items on 2026-11-07, the slice-5dg-b items on 2026-11-08, and still applies.

**Module-wide analysis (Phase 6 design, 2026-11-08):**
- `tricorder-module` per-repo tuning: if disabling rules becomes common across the fleet, read
  tricorder's settings block and `run.build-tags` from the repo's existing `.golangci.yml`
  instead of `--disable`/`--tags` flags (D239).
- Enable iface `unexported` (an unexported interface in an exported signature) in the baseline,
  after measuring its churn on the D58 corpora (D241).
- A configured canonical alias map for UP-21 (importas or Kubernetes `hack/.import-aliases`
  style), when a fleet module imports versioned paths that need one (D243).
- Baseline config `errcheck.exclude-functions: [errors.AsType]`, which removes the one
  `//nolint:errcheck` in `cmd/tricorder-module/main.go` (a config change, fleet-wide).
- `TestGoModPins` asserts the three direct requires but not the indirect `pflag` and `mousetrap`
  pins (D250), so a `pflag` bump beyond golangci-lint's would pass.
- Fleet integration of `tricorder-module`: its `go run …@vX` line in the fleet taskfile template
  (D247), and whether Renovate bumps a version in that line.

**Naming, imports and docs (slice 5dg-b):**
- A data-driven `pkgname` that reports a package whose name its importers shadow (D206); UP-17
  ships as a revive `package-naming` denylist.
- Baseline duplicate pairs: gocritic `importShadow` with revive `import-shadowing`, revive
  `receiver-naming` with ST1006, revive `var-naming` with ST1003 (evidence pack §7).
- `timeunit.lastWord` splits camel-case words by hand; `nameident.Words` now holds that knowledge.
- `ptrparam` spells `!Foreign && !Local` where `ifaceident.Fixed` now exists.
- `namerepeat.receiverNames` repeats `recvname.namedType`'s receiver-type steps (two copies;
  extract at a third).
- `ifaceident`'s generic-interface matching binds type parameters without checking their
  constraints (it can only lose reports, in contrived code).
- `blankimport`: revive `blank-imports` skips an uncommented blank import that follows another, so
  in a group whose first blank import is commented the rest surface only after it is moved.

**Tests, declarations and control flow (slice 5dg-a):**
- `linebreak`: an `if`/`for`/`switch` header broken only inside a call's arguments
  (`if err := rows.Scan(\n…); err != nil`) is treated as a call site and not reported. Google's
  "an if statement should not be line broken" can be read to cover it; that reading adds about
  100 corpus lines (1/7/7 production, 17/7/62 tests) and needs jacaudi's decision.
- `subtestname`: a `tt := tt` copy is not resolved, so names read through it are not checked.
- `emptyslice` and `fieldcompare` each carry a small `identExprs` adapter; extract it at a third
  copy.

**Modern idioms (Phase 4):**
- `clearloop`: `clear(a[:])` for arrays (D144); `stmtident`'s index loops accept slices only.
- `newval`: the composite-literal form (`x := T{…}; f(&x)` → `&T{…}`) and `var x T; … &x` →
  `new(T)` (D143).
- `newval`: a non-constant initializer holding a keyed composite literal (`x := f(T{A: 1})`),
  whose field keys fail condition 5's scope lookup; and declarations in `case` and `select`
  clause bodies, which are never reported (`newval` only searches block statements).
- D132's fix candidates: `clear(m)` for maps whose key type cannot hold NaN, and `slices.Index`.
  Only `newval` offers a fix today.
- `objident.PackageAt` for the five slice-4a rules that name `slices`, `maps` or `bytes`
  (`sliceindex`, `minmaxloop`, `reverseloop`, `deletefunc`, `appendclone`); only `cmpor`,
  `oncefunc` and `sortedkeys` use it.

**Errors and config (slice 5a):**
- A tricorder replacement for `gochecknoglobals` that knows `Must*` initializers, so a hoisted
  `template.Must(...)` needs no `//nolint:gochecknoglobals` (D178).
- Folding forbidigo's slog patterns into `libloglevel` (D179).
- `mustcall`: report a package-level `template.Must(template.ParseFiles(…))` in library code (the
  hoisted file read); `mustcall` checks function bodies only.
- golangci-lint's cache-salt defect: `golangci-lint custom`'s version hash ignores
  subdirectories (`pkg/commands/internal/dirhash.go:62`; D171). Worked around locally, not
  reported upstream (jacaudi, 2026-10-16); filing it needs jacaudi's explicit permission.

**Concurrency (slice 5b):**
- Enable revive `forbidden-call-in-wg-go` (parked by the slice 5b recon).
- Shared names: `gofatal` and `nogoinctor` each spell the `WaitGroup.Go`/`errgroup` method names,
  and `golife` and `mainexit` borrow `cobraident.FuncDecls`. Give both one neutral home.
- `lockdefer`: recognize a `select` whose every clause unlocks, and a labeled `Lock`; stop
  reporting the re-`Lock` of an unlock-before-blocking loop (`mu.Unlock(); c.Wait(); mu.Lock()`),
  which D180 cites as Go canon.
- `lockdefer`: `t.Fatal`, `t.FailNow` and `runtime.Goexit` are not counted as exits (design
  §7.1's exit list is closed).
- `nocopy`: copies boxed into an interface parameter (`fmt.Println(*b)`) are not reported.
- `nocopy`: a range over a type-parameter slice (`S ~[]bytes.Buffer`) is missed: `rangeValue`
  switches on the constraint's underlying interface.
- `ctxerr`: functions whose job is to inspect cancellation (`context.Cause` classifiers) get the
  cancellation message; consider exempting them.
- `ctxerr`: skip a declaration started with `go` and never called synchronously in non-test
  files (narrows design §7.9).
- `ifaceident.Foreign` misses, which `ctxerr` reports as false positives: a method implementing
  an imported generic interface (`types.Identical` compares it with the uninstantiated `T`), and
  an interface declared by a consumer the implementor does not import.

**Types and fmt (slice 5c):**
- `ptrstringer`: operands nested in slices, maps or structs, and `slog` attributes, are not
  checked (addendum §2).
- `printfstyle`: a tricorder wrapper fact, in the style of `typednilerr`'s, if
  `printf.Result.Kind`'s coverage of wrappers proves short.
- `printfstyle`: `Result.Kind` on a wrapper declared in another package is proven under
  analysistest only; no e2e fixture calls one through `bin/custom-gcl`.
- Erratum: addendum §5.8's "(as go/doc reads it)" one-spec rule contradicts go/doc
  (reader.go:374-377, 619-636); `typealias` and `testdouble` follow go/doc.
- Shared callee text: `printfstyle`, `ptrstringer` and `ctxerr` each name a callee for their
  messages (`check` in `printfstyle` and `ptrstringer`, `callee` in `ctxerr`, which differs on
  a long selector); one `exprident` helper could serve all three, but it changes a shipped
  message.
- `printfstyle`: D191 exempts `fmt.Sprintf` and `fmt.Appendf` by name, so a Sprintf-like wrapper
  (a helper that returns the formatted string) is still reported; narrowing it needs a rule for
  what makes a wrapper Sprintf-like.
- Coverage fixtures the slice-5c task reviews asked for and the final review deferred: the
  untested shapes of Tasks 3.3, 4.2, 6.2, 7.4, 10.2 and 10.3.
- `ptrparam`: `ifaceident.Local` is not tested against generic interface methods.
- `timeunit`: a nested module's same-module declaration is not covered by a test (spec-level
  question, for jacaudi).
- `blankvar`: the `var _ I = f()` advice drops `f`'s side effect (spec-level question, for
  jacaudi).
- `blankvar`: the suggested zero value names a type from another package by its import path
  (`types.RelativeTo`), which is not valid Go source.
- `timeunit`: a field whose defined type carries the unit (`type Seconds int`) is still
  reported; only the declaration's own name is checked.

---

## Maintenance (every phase)

- **Bumping golangci-lint:** update `config/custom-gcl.yml`, `.custom-gcl.yml`, the `go.mod`
  `x/tools` pin and the constants in `pins_test.go` together. Then re-run the modernize-overlap
  check (Phase 4, D150) and `task e2e`.
- **Adding a rule:** update `RULES.md` in the same commit as the analyzer. Write the analyzer's
  `Doc` as a one-sentence title, a blank line and the detail (clauses, exemptions, known false
  positives, citations); add the rule's `RULES.md` row with its Source(s), Status and Phase
  cells, then run `go test -run TestRulesTableIsCurrent -update .`, which fills the rest of the
  row from the title. `TestDocTitlesAreOneSentence` rejects a title that runs past one sentence.
  Before writing an idiom rule, check that the x/tools modernize suite at the golangci-lint pin
  has not added it; if it has, mark the row ENFORCED instead.
- **Enabling a linter setting (churn rule):** run it on go-tricorder and one fleet repo first and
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
