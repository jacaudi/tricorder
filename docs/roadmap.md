# go-tricorder: Roadmap

The multi-phase plan for codifying personal Go standards, modern Go, and idiomatic Go into a lint
setup. Each phase gets its own implementation plan (`docs/plans/`) and runs in its own
session. Phase 1's design is in
[`docs/designs/2026-09-27-go-tricorder-design.md`](designs/2026-09-27-go-tricorder-design.md).
Every later phase reuses that architecture: one package per rule, one line in `All()`, the §4.2
message contract, and version gates.

**How to pick up a phase:**
1. Read the design spec and this file.
2. Read `RULES.md` for current status.
3. Read the relevant `docs/research/` report.
4. Brainstorm the phase's open questions.
5. Write a plan with `superpowers:writing-plans`.

Research inputs, verified 2026-09-27:

| File | Use |
|---|---|
| `docs/research/upstream-rules.md` | The upstream rule catalogue (about 120 rules, 17 conflicts) |
| `docs/research/coverage.md` | Your standards and modern guidelines mapped to existing linters, with the GAP list |
| `docs/research/plugin-mechanics.md` | Plugin workflow and gotchas |
| `docs/research/baseline.golangci.yml` | The verified existing-linter baseline |

---

## Phase 1: Foundation plus first batch (done 2026-09-28)

- **Build:** the repo skeleton, the `tricorder` plugin (including the `disable` setting),
  `internal/gover`, the baseline `config/golangci.yml`, `config/custom-gcl.yml`, the e2e harness,
  and `RULES.md` v1.
- **Analyzers:** `cobrarune`, `ctxname`, `chandir`, `httptimeout`, `tlsfloor`, `enumstringer`,
  `newval`, `nogoinctor`, `benchloop`, `sprintfbytes`.
- **Reference docs:** proposed corrections to `modern-go-guidelines.md` (generated snapshot),
  `go-standards.md` and `12-factor-go-mapping.md` in `docs/proposed/` (design §9).

**Exit:** the spec §10 done criteria, shown with real output.

## Phase 2: Map the upstream catalogue (done 2026-09-28)

Most of the upstream catalogue is probably already covered by revive, staticcheck, gocritic and
vet, but that hasn't been proven.

**Result** (design `docs/designs/2026-09-28-go-tricorder-phase2-design.md`, evidence
`docs/research/upstream-probe.md`): the 124 UP rows are 37 ENFORCED, 35 PARTIAL, 38 GAP,
13 DECLINED and 1 NOT-STATIC, each pinned by `e2e/testdata/upstream/` and
`TestUpstreamStatusMatchesEvidence`. The open GAP rows and missing PARTIAL clauses are listed
in Phases 3, 5 and 6 below; the three PARTIAL rows whose missing clauses were declined (UP-23,
UP-102, UP-112) stay at P2.

0. **First, as its own task with its own critic** (user decision 2026-09-28): amend D42 to allow
   a shared `internal/typeident` package (`types.Unalias` plus named-type identity), and replace
   the five copies in `cobrarune`, `ctxname`, `httptimeout`, `tlsfloor` and `benchloop` with it
   (Phase 1 final review S4). It is the phase's only code change; everything after it is
   fixtures, evidence and config.
1. For every `UNMAPPED` row in `RULES.md` (from `upstream-rules.md`), write a bad-code fixture
   and run the baseline config against it. **Commit every fixture** (user decision 2026-09-28)
   as one e2e coverage suite: a fixture module `e2e/testdata/upstream/` with one small file per
   row, a golden `expected.txt` of `linter file:line` (no message text, so it churns only on real
   behaviour changes), and one e2e test comparing the two. It proves each ENFORCED claim and
   flags upstream drift on every golangci-lint bump; GAP and PARTIAL fixtures become P5's
   analyzer testdata.
2. Record ENFORCED / PARTIAL / GAP with evidence.
3. Enable or tune any existing linter settings that close gaps. The settings enabled are in
   the Phase 2 design (D48, D49); revive `bare-return` stays off (D37), and revive
   `string-format` is not used (D54). **Churn rule** (user decision 2026-09-28): before enabling a setting, run it on
   go-tricorder and one fleet repo and record the new finding counts in the task report. A
   setting with more than 20 new findings in the fleet repo ships in its own clearly labelled
   commit, so consumers can see what changed their CI.
4. Apply the §5 precedence to any rule that conflicts with your standards. A conflict §5 does
   not settle goes to the user with pros and cons before it is encoded (standing instruction).

**Exit:** no `UNMAPPED` rows; a list of GAP rows to feed P5.

## Phase 3: Remaining go-standards gaps (done 2026-10-03)

These come from `coverage.md`'s GAP and PARTIAL rows.

**Status:** designed in `docs/designs/2026-09-28-go-tricorder-phase3-design.md` (D57–D130) and
run as four slices, 3a–3d, each with its own plan and local merge.
- **Slice 3a done** (`docs/plans/2026-09-28-go-tricorder-phase3a-implementation.md`):
  `internal/enumident` and `internal/cobraident`; the analyzers `cobravar`, `enumtext`,
  `strenumcodec`, `srvtimeout`, `secretfield` and `libpanic`; the go-standards §4.2, §4.3,
  §4.5, §10, §13 and §15.2 text and the 12-factor mapping's Viper pattern.
- **Slice 3b done** (`docs/plans/2026-09-30-go-tricorder-phase3b-implementation.md`):
  `internal/flagident`, `internal/varident` and `internal/constident`; the analyzers `flagname`,
  `persistflag`, `cobrahelp`, `cobraout` and `cobractx`; `strenumcodec` skips a type named
  `Secret` (D92); `cobraident.Handlers` returns outermost handler bodies (D97); the go-standards
  §4.2, §4.5 and §6 text and the 12-factor mapping's admin-process example.
- **Slice 3c done** (`docs/plans/2026-10-02-go-tricorder-phase3c-implementation.md`):
  `internal/objident`, `internal/testident`, `internal/panicident` and `scope.TestFiles` (D113);
  the analyzers `integtag`,
  `testifymix`, `testrelpath`, `assertreuse`, `fatalloop` and `testpanic`; the cobra follow-ups
  (`cobraout`'s `Stat()` exemption and passed-root rule, three message wordings and
  `cobrahelp`'s `Short` edge cases; D104, D105, D108, D109, D116); the go-standards §8 text.
- **Slice 3d done** (`docs/plans/2026-10-03-go-tricorder-phase3d-implementation.md`): the
  slice-3c text fixes (D119); the analyzers `optionstyle`, `buildererr` and `versionvars`;
  revive `argument-limit` at 5 parameters outside tests (D61, D82); `typeident.IsError` (D126);
  the go-standards §5.1, §5.2, §9.2 and §13.1 text and Appendix D. Phase 3 is done: no RULES.md
  row is left GAP with Phase `P3`.

- **Enums:**
  - exported iota enums implement `MarshalText`/`UnmarshalText` (§4.2; D62, D78, D86);
  - string enums declare no `MarshalText`/`MarshalJSON`/`UnmarshalJSON`, only `UnmarshalText`
    to validate (§4.3; D71).
- **Options (§5.1):** options are named `WithX`, never `SetX`, and option parameters take
  values, not pointers.
- **Cobra:**
  - flags are kebab-case long names with single-character shorts (§6);
  - `Short` has no trailing period and is sentence case; `Long`/`Example` are present (§6.2);
  - `PersistentFlags` only for `--json`, `--verbose`, `--config` or `--log-format` (§6, §7;
    replaces the blunt forbidigo pattern);
  - `cobraout`: handlers write through `cmd.OutOrStdout()`/`ErrOrStderr()`, never `os.Stdout`,
    and the root sets `SilenceUsage` (D18);
  - no package-level `*cobra.Command` vars (§6; today this is lost when `cmd/` is excluded
    from gochecknoglobals).
- **Tests:**
  - `*_integration_test.go` files carry `//go:build integration` (§8.1);
  - no mixing of testify and stdlib assertions in one file (§8.2);
  - tests don't write to relative paths; use `t.TempDir()` (§8.1);
  - `goleak` is present in packages that start goroutines (§8.6);
  - no reuse of a parent test's `assert.New(t)`/`require.New(t)` inside a `t.Run` closure: the
    failure is attributed to the wrong test and the subtest reports PASS. No existing linter
    catches this (confirmed, samber review).
- **HTTP:** `srvtimeout`: an `http.Server` literal sets `ReadHeaderTimeout`, `ReadTimeout`,
  `WriteTimeout` and `IdleTimeout`. It's a sibling of `httptimeout`; gosec G112 covers only
  the read-header side.
- **Config (D13):** `viperdefault` (candidate): every key read from a `viper.New()` instance
  via `Unmarshal` into a struct has a `SetDefault` or `BindEnv`, because otherwise env-only
  overrides are silently dropped (confirmed on v1.21.0). Decide in the brainstorm whether
  static analysis can match struct `mapstructure` tags to defaults reliably.
  **Declined (Phase 3 D59):** go-standards §10 creates the instance with
  `viper.NewWithOptions(viper.ExperimentalBindStruct())`, which keeps env-only keys by
  construction.
- **Build:** `package main` declares the `version`/`commit`/`date` vars (§9.2).
- **Security:** `secretfield`: a struct holding a `Secret` in an unexported field must
  implement `Format` and `LogValue` (design D40); `%p` on a string `Secret`; and secret-named
  `string`/`[]byte` fields in `mapstructure` config structs (D60).
- **Panics:** `libpanic`: no `panic` in non-main, non-test code outside `Must*` functions and
  panic-to-error functions (design D36; Effective Go #panic).
- **From the Phase 2 mapping** (RULES.md rows with Phase `P3`):
  - UP-47: library panics (the `libpanic` item above);
  - UP-48: no `panic` in tests; use `t.Fatal`/`t.FailNow`;
  - UP-117: `t.Fatal` inside a loop that is not inside `t.Run`;
  - UP-54: cobra `RunE` uses `cmd.Context()`, not `context.Background()` (with the Cobra rules;
    go-standards §13.1's `main` legitimately calls `Background`);
  - UP-83: argument count and option values (open conflict: builders vs option structs).

## Phase 4: Modern-idiom gaps (done 2026-10-15)

These are the idioms from `modern-go-guidelines.md` with no existing analyzer. Each is
version-gated.

**Status:** designed in `docs/designs/2026-10-14-go-tricorder-phase4-design.md` (D131–D151) and
run as two slices, 4a and 4b, each with its own plan and local merge.
- **Slice 4a done** (`docs/plans/2026-10-14-go-tricorder-phase4a-implementation.md`): the
  `gcl:build` toolchain-freshness check (D148); `internal/exprident` and `internal/stmtident`;
  the analyzers `clearloop`, `sliceindex`, `minmaxloop`, `reverseloop`, `deletefunc` and
  `appendclone`; their `modern-go-guidelines` local deltas.
- **Slice 4b done** (`docs/plans/2026-10-14-go-tricorder-phase4b-implementation.md`): the
  Phase 1 forms (`sprintfbytes` spread calls and the form-2 nil note, D141; `benchloop` with
  `b.N` after the loop, D142; `newval` non-constant initializers, D143); the analyzers `cmpor`,
  `oncefunc` and `sortedkeys`; `exprident.OwnType` and `CallFree`, `objident.PackageAt` and
  `testident.CanStop`; their `modern-go-guidelines` local deltas. Phase 4 is done: no RULES.md
  row is left GAP or PARTIAL with Phase `P4`.

- `clear(m)` / `clear(s)` (1.21)
- `slices.Index` / `IndexFunc` loops (1.21)
- `slices.Max` / `Min` loops, `slices.Reverse` swap loops (1.21)
- `maps.DeleteFunc` loops (1.21)
- `sync.OnceFunc` / `OnceValue` wrappers around `sync.Once` (1.21)
- `cmp.Or` default-value chains (1.22)
- `slices.Collect(maps.Keys(m))` / `slices.Sorted` instead of append loops (1.23)
- `slices.Clone` / `bytes.Clone`: decided (D137) and shipped in slice 4a as `appendclone`, with
  no auto-fix, because the upstream fix isn't nil-preserving.
- Missing forms of the Phase 1 idiom rules (RULES.md GS-63, GS-83, GS-86, EG-D2; Phase 2
  D53): spread-argument `fmt.Sprint*(format, args...)` for `fmt.Appendf`, benchmarks that read
  `b.N` after the loop, and `new(expr)` for non-constant values, all shipped in slice 4b. The
  remaining `newval` forms are follow-ups, below.

Before each one, re-check that the current x/tools modernize suite (at the golangci-lint pin)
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

## Phase 5: Upstream-catalogue gaps

These are the gaps confirmed by the Phase 2 probe: every RULES.md UP row with Phase `P5`,
grouped by theme (GAP rows and the missing clauses of PARTIAL rows). Revive `string-format`
could have covered several of them but races (Phase 2 D54), so they need analyzers.

**Status:** designed in `docs/designs/2026-10-16-go-tricorder-phase5-design.md` and its addendum
`docs/designs/2026-10-16-go-tricorder-phase5a1-addendum.md` (D152–D189), and run as seven slices,
5a–5g, each with its own plan and local merge; 5c–5g each start from a design addendum (D152).
- **Slice 5a done** (`docs/plans/2026-10-16-go-tricorder-phase5a-implementation.md`): the
  repo-local lint cache (D171); `exprident.Print`, `typeident.ImplementsError` and `Nillable`,
  and `panicident.IsMust`; the analyzers `typednilerr`, `logandreturn`, `errunwrap`,
  `errstrcmp`, `mustcall` (which replaces the planned `regexpinfunc`, D156), `mainexit`,
  `libloglevel`, `errstring` and `inband`; go-standards §5.4 settled for Go canon (D155), with
  §4.5 and §6.3 to match; UP-11 and UP-91 declined (D160, D163).
- **Slice 5a.1 done** (`docs/plans/2026-10-16-go-tricorder-phase5a1-implementation.md`), from the
  addendum `docs/designs/2026-10-16-go-tricorder-phase5a1-addendum.md`: `mustcall`'s file-read,
  compiled-in-template and other-`Must*` messages (D186); `errstrcmp` on either argument of
  `EqualFold`/`Compare` and testify's `EqualErrorf`/`ErrorContainsf` (D187); the Phase 5 design's
  Status and "Amended after slice 5a" notes (D188).
- **Slice 5b done** (`docs/plans/2026-10-17-go-tricorder-phase5b-implementation.md`):
  `testident.Stops`, `internal/ctorident` (which `nogoinctor` now calls) and `internal/ifaceident`;
  the analyzers `lockdefer`, `gofatal`, `golife`, `nocopy`, `sigchan`, `refrecv`, `mutexfield`,
  `ctxtype` and `ctxerr`; UP-65 and EG-FN4 end PARTIAL (straight-line `Lock`…`Unlock` declined,
  D180) and UP-58 stays PARTIAL (other pointer-method types declined, D168). The final fix wave
  made `sigchan` report neither field when one local channel is stored in two (plan ruling 21's
  one hop is into one field), and `refrecv` count passing the receiver on as a reassignment, so
  a decoder handing it to `json.Unmarshal` is not reported (narrows design §7.6).
- **Naming:** getters without `Get` (UP-6); one-method interfaces named `-er` (UP-7);
  canonical method names and signatures (UP-8); plural package names (UP-11); constructor
  `NewT` → `New` (UP-13); names that repeat a receiver, param, result or variable type
  (UP-14, UP-15); a package named like a common variable (UP-17); `Must*` call sites
  (UP-19; the naming clause is enforced by `libpanic` since Phase 3; the call-site clause by
  `mustcall` since slice 5a); value-returning printf wrappers ending
  in `f` (UP-20); receiver `me` and abbreviation (UP-1); the `k` constant prefix (UP-4);
  `DDoS` and the unexported `iOS`/`gRPC` initialism forms (UP-5; revive's `var-naming`
  canonicalises initialisms to one case, D56).
- **Imports:** alias consistency across files and the `pkg` suffix on collisions (UP-21);
  aliases with no collision (UP-22); commented blank imports in libraries (UP-24).
- **Doc comments:** "reports whether" without "or not" (UP-29); `@deprecated` and mid-paragraph
  deprecation notices (UP-30); `MARKER(uid):` notes (UP-31); command-form `package main`
  comments (UP-28); `Example*` in non-test files (UP-33).
- **Errors:** trailing `?` in error strings (UP-34); concrete error result types (UP-38, with
  `typednilerr` below); in-band `-1`/`""` sentinels (UP-40); "failed to"/"error" filler
  (UP-41); `%w` at the end except for sentinel categories (UP-42); errors compared by string
  (UP-43); log and return (UP-44, `logandreturn` below); exit once in `main` (UP-49); the 0/1/2
  exit-code contract decoded once in `main` (SR-6's missing clause; `cobraout` enforces the rest
  since Phase 3).
- **Context and concurrency** (done, slice 5b; UP-58 and UP-65 end PARTIAL): custom context
  types (UP-53); a ctx param without an `error` result (UP-55); `*sync.Mutex` fields (UP-57);
  copying values with pointer-only methods (UP-58); pointer receivers on map types (UP-59);
  fire-and-forget goroutines (UP-61, which also covers GS-49's goroutine exits);
  `t.Fatal` inside `wg.Go`/`errgroup.Go` closures (UP-62); `Lock()` without `defer Unlock()`
  (UP-65).
- **Types and API shape:** `*string` params only dereferenced (UP-71); zero-value RHS in
  `var _ I = …` (UP-72); exported test doubles outside `<pkg>test` (UP-73); int durations and
  unit-less time names (UP-78); type aliases outside migration (UP-81); copying slices and maps
  at boundaries (UP-84).
- **Declarations and control flow:** `var x = v` inside funcs (UP-85); `x := T{}` for structs
  (UP-86); `s == nil` emptiness tests (UP-87); zero-value fields in keyed literals (UP-90);
  brace placement (UP-91); const/var/type grouping (UP-93); the same variable assigned in both
  branches (UP-94); scope reducible with if-init (UP-95); raw strings to avoid escapes
  (UP-96); a named constant on the left of `==` (UP-97); line-broken signatures, conditions and
  case lists (UP-98); a result name that repeats its type (UP-100).
- **Strings and fmt:** `%q` instead of `'%s'` outside `fmt.Sprintf` (UP-106); a format held in
  a non-const variable (UP-107); `Fprintf` with nothing to format (UP-108); `[]byte("const")`
  inside loops (UP-110).
- **Tests:** got before want, got/want wording, name the function (UP-115); table rows
  identified by index (UP-116); whole-struct comparison (UP-120, low priority); subtest names
  without spaces, slashes or escapes (UP-121); branching bools or func fields in test tables
  (UP-123); `if err != nil { t.Fatal }` inside an assertion loop (UP-117's missing clause;
  `fatalloop` enforces the rest since Phase 3).
- **Logging:** library code that logs at Info or above, beyond what forbidigo's slog patterns
  already catch (GS-27; Phase 3 D64).
- `typednilerr`: never return a typed-nil pointer as an `error`. No existing linter catches it
  (confirmed: staticcheck, nilnil, nilnesserr, nilerr and vet nilness all miss it);
- `logandreturn`: don't log an error and also return it (upstream-rules.md);
- `regexpinfunc`: `regexp.MustCompile` with a constant pattern inside a function body belongs
  in a package-level var. SA6000 only covers loops.
- Effective Go gaps (`docs/research/effective-go-audit.md` §3b):
  - getters without a `Get` prefix;
  - canonical method names only with canonical signatures (no `ToString`);
  - error types with an `error` field must implement `Unwrap`;
  - `String` on a pointer receiver while `T` values are printed;
  - `Lock()` without `defer Unlock()`;
  - debug placeholders such as `var _ = pkg.X`;
  - a composite literal instead of `new` followed by field assignments;
  - a sole exported type's constructor is `New`, not `NewT`;
  - a signal-only `chan bool` becomes `chan struct{}`/close or a `context`.
- `pkgdocfile`: the package doc comment lives in `doc.go` (go-standards §11.2; user decision
  2026-09-28). godoclint `require-pkg-doc` and `single-pkg-doc` already ensure exactly one
  package doc; this rule adds only the file-name check (RULES.md GS-39).

(Removed from this list because existing linters cover them: printf wrappers ending in `f`
(`goprintffuncname`, for wrappers without results), test helpers calling `t.Helper()`
(`thelper`), exiting with pending defers (gocritic `exitAfterDefer`), goroutines in `init()`
(`gochecknoinits`), and flags defined only in `main` (depguard `flags-in-main-only`, Phase 2).)

Follow-ups (unscheduled):
- A tricorder replacement for `gochecknoglobals` that knows `Must*` initializers, so a hoisted
  `template.Must(...)` needs no `//nolint:gochecknoglobals` (D178).
- Folding forbidigo's slog patterns into `libloglevel` (D179).
- Enabling revive `forbidden-call-in-wg-go` (parked by the slice 5b recon).
- `mustcall`: report a package-level `template.Must(template.ParseFiles(…))` in library code (the
  hoisted file read).
- The golangci-lint cache-salt defect (`golangci-lint custom`'s version hash ignores
  subdirectories, `pkg/commands/internal/dirhash.go:62`; D171): noted, not reported upstream
  (jacaudi, 2026-10-16).
- Fleet integration: a consumer that pins tricorder by `version:` without `path:` gets no plugin
  hash in the cache salt at all (source reading, not tested), so its lint cache must be cleared on
  every tricorder upgrade.
- Slice 5b leftovers: `gofatal` and `nogoinctor` each spell the `WaitGroup.Go`/`errgroup` method
  names, and `golife` and `mainexit` borrow `cobraident.FuncDecls`; give both one neutral home.
- `lockdefer`: recognize a `select` whose every clause unlocks and a labeled `Lock`, and stop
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
  files (narrows §7.9).
- `ifaceident.Foreign` misses, which `ctxerr` reports as false positives: a method implementing
  an imported generic interface (`types.Identical` compares it with the uninstantiated `T`), and
  an interface declared by a consumer the implementor does not import.

## Phase 6: Module-wide analysis

- An exported interface with only one implementation in the module (§12). This needs analysis
  facts across packages; the `iface` linter only sees one package.
- Revisit any other rule that needs a whole-program view (for example, generics with a single
  instantiation, from Google's decisions: RULES.md UP-82). Low priority.
- An exported interface used only inside its own package (RULES.md UP-74's missing clause).

## Separate sub-project: repo-structure checker

These rules aren't go/analysis rules, so they need a separate command or CI step:
- no `pkg/`;
- `cmd/<bin>/main.go`;
- `examples/<name>/` as `package main` inside the main module, with a README (D24);
- lowercase `taskfile.yml` + `.taskfiles/` per the github-actions-align contract (`task ci`; decision D11);
- `.golangci.yml` at the repo root;
- README section order (§11.1);
- no `vendor/`;
- `go mod tidy -diff` is clean;
- `govulncheck` passes;
- no cgo (checked with `go list -f '{{.CgoFiles}}'`; depguard can't do this, verified);
- cross-compile matrix;
- `testdata/fuzz` committed.

Design it separately when Phase 1 is done.

## Fleet integration (after Phase 1)

- **First, publish go-tricorder** (a remote plus a tag), then run the live consumer test of
  `config/custom-gcl.yml` that Phase 1 could only check statically (design §2).

Make tricorder the lint gate that `github-actions-align` rolls out. The templates live at
`~/.claude/skills/github-actions-align/templates/`, which is not in a git repo, so these changes
are tracked here rather than as issues.

- **`templates/taskfiles/go.yml`:** adopt go-tricorder's own D25 deviation: `lint` depends on a
  `gcl:build` task (`golangci-lint custom` with `sources:`/`generates:`) and runs `bin/custom-gcl run`.
  `fmt`/`fmt:check` also run through `bin/custom-gcl fmt`, so one golangci-lint version is used
  (design D25).
- **`templates/lint/.golangci.yml`:** replace it with, or generate it from, go-tricorder's
  `config/golangci.yml`, so the fleet has one baseline and not two (D12). Also add
  `templates/.custom-gcl.yml`.
- **`templates/actions/setup/action.yml`:**
  - its golangci-lint pin is 2.12.2; align it with the tricorder pin (v2.14.0), keeping the
    `# renovate:` annotation;
  - confirm that git and network access are available to `golangci-lint custom` in CI;
  - cache `bin/custom-gcl` keyed on `.custom-gcl.yml` plus the plugin version.
- **`gitignore.base` drift:** the fleet template commits `.worktrees/` to `.gitignore`, while
  feature-workflow keeps it in `.git/info/exclude`. Reconcile the template.
- **Decide:** whether CI builds the custom binary per repo (simple, but costs build time) or
  downloads a prebuilt `custom-gcl` released by go-tricorder (faster, but adds a release
  pipeline). Measure the cold build time in Phase 1 first.

## Standards-vs-canon conflicts still to pros/con (standing instruction)

Standing instruction (2026-09-27): wherever go-standards contradicts established Go practice,
present the pros and cons to the user and get a decision **before** encoding the rule. Phase 1's
conflicts are settled (spec D21–D24). These were found in the same audit and must be pros/con'd
at the start of the phase that would lint them:

| Conflict | go-standards | Established practice | Phase |
|---|---|---|---|
| Fluent and composable builders | §5.2, §5.3 bless method chains | Chains can't return errors mid-chain. Google best practices prefer option structs or functional options | **Settled 2026-09-28: keep builders; the first error is recorded inside the builder (sticky error) and `Build()` returns `(T, error)`.** §5.2 and Appendix D are amended in P3 to match §5.3; P3 lints that a builder's `Build` returns `error` when any chain method can fail |
| Validate at first use | §5.4: no `(T, error)` for compile-time inputs; validate at first use | Fail fast. Stdlib uses `Must*` for compile-time inputs (`regexp.MustCompile`) | **Settled 2026-10-16: Go canon (D155).** §5.4 becomes "fail fast on fixed inputs" in `docs/proposed/go-standards.md`; P5 `mustcall` reports `Must*` calls outside package init, `main` and tests |
| iota enum JSON | §4.2: implement `MarshalJSON`/`UnmarshalJSON` | `encoding.TextMarshaler` also covers map keys, YAML, flags and slog | **Settled 2026-09-28: `MarshalText`/`UnmarshalText`.** §4.2, §4.3 and Appendix A are reworded in P3; the P3 GS-6 rule checks for `encoding.TextMarshaler` |
| `doc.go` always | §11.2: package docs live in `doc.go` | Go Doc Comments: any one file; `doc.go` is a convention for large packages | **Settled 2026-09-28: keep and enforce** (stricter than canon, not contrary); rule `pkgdocfile` in P5 |
| No global Cobra command vars | §6: `newXxxCmd()` constructors | cobra-cli generates `var rootCmd` + `init()`. The Go canon on globals supports go-standards | **Settled 2026-09-28: keep §6 and enforce it.** A P3 tricorder rule flags package-level `cobra.Command`/`*cobra.Command` vars (GS-19 → ENFORCED) |

## Maintenance (every phase)

- **Bumping golangci-lint:** update `config/custom-gcl.yml`, `.custom-gcl.yml`, the go.mod
  `x/tools` pin, and the pin-test constants together. Then re-run the modernize-overlap check
  (P4) and `task e2e`.
- **Adding a rule:** update `RULES.md` in the same commit as the analyzer.
- **Upstream golden:** after a golangci-lint bump or a config change, run
  `go test -tags e2e ./e2e -run TestUpstreamCatalogueMatchesExpected -update` and review the
  `e2e/testdata/upstream/expected.txt` diff. A removed line under an ENFORCED row re-statuses
  that row in the same commit (Phase 2 D46). Keep each package-name fixture directory
  (`up009/*`, `up010/*`, `up012/foo`) to a single `.go` file: revive `package-naming` reports
  once per directory, on whichever file it reaches first.
- **revive `string-format`:** do not enable it while its data race is unfixed upstream
  (`rule/string_format.go`, Phase 2 D54).
