# Upstream catalogue probe (Phase 2 design evidence)

> **Provenance:** produced 2026-09-28 during the Phase 2 design (D44) and revised after design
> gate 1. go-tricorder was at `049b913`, with `bin/custom-gcl` (golangci-lint v2.14.0 plus
> tricorder) and Go 1.27.1. Linter sources were read at the versions v2.14.0 pins: revive
> v1.17.0, go-critic v0.15.0, staticcheck v0.8.1, x/tools v0.50.0.
>
> Seven workers wrote the fixtures, one per section of `upstream-rules.md`. The controller
> merged them, removed incidental findings, applied the gate's fixture corrections, and re-ran
> everything from a copy **outside** any `testdata` directory (see "Path sensitivity").
>
> The fixture module now lives at `e2e/testdata/upstream/` (Phase 2 Task 2 moved it from
> `docs/research/testdata/upstream/`), pinned by `expected.txt` and the e2e suite.

## Method

- **Layout.** One package per row, `up<NNN>/`, holding the bad code the rule forbids. Each
  clause gets one violation, tagged `// UP-n: <clause>`.
  - Rows whose subject is a package name nest one level (`up010/util/`).
  - Formatter-backed rows put one clause per file (`up031/`, `up092/`), because gofmt and
    goimports report only the first reformatted region of each file.
  - A second file appears only where the rule needs one: cross-file alias consistency, the
    `pflag` clause, `package main` exits, test files.
  - `up124` is a **nested module** (D52). Its same-package test import is a type error, and a
    type error hides every other finding in its load.
- **Clean except the plant.** Every finding sits on one of these, under both the baseline and
  the Phase 2 config:
  - a planted line;
  - the declaration a planted finding names;
  - a related-information line of a planted finding;
  - the import line of a banned package the plant needs (depguard on `log` in `up049`/`up050`,
    and on `math/rand` in `up113`).

  Three incidental findings were removed by rewriting fixtures (`up039`, `up108`, `up123`).
- **Run.** From a **copy of the module in a temporary directory**:
  `bin/custom-gcl run --output.json.path stdout --show-stats=false -c <config> ./...`, with
  `up124` run separately. Each issue renders as `linter[/rule] path:line` per D45.
- **Stability.** Three fresh-cache runs of each config produced byte-identical output. That
  was after revive `string-format` was dropped (see "Dropped: revive string-format").
- **Candidates.** For each PARTIAL or GAP clause, the worker looked for an existing
  golangci-lint v2.14.0 setting, tested it as an overlay on a copy of `config/golangci.yml`,
  and counted extra fixture findings.
- **Churn.** Each candidate ran read-only on `~/src/github/stormglass` (439 findings under
  the baseline) and on go-tricorder (0). The counts are new findings against those baselines.

## Path sensitivity

revive `package-directory-mismatch` skips any path matching `testdata` by default
(`rule/package_directory_mismatch.go:18`, `defaultIgnoredDirs = "testdata"`). Linted in place
under a `testdata` directory, `up012` reports nothing; linted from a temporary copy, it reports
the mismatch, as it would in a consumer repo. Both the baseline and the Phase 2 config differ
by exactly that one line.

depguard's `!**/cmd/**` globs match the absolute path, so a checkout under a directory named
`cmd` would also change results. The e2e test therefore copies the fixture module into
`t.TempDir()` before linting (design §5.2).

## Dropped: revive `string-format` (D54)

`StringFormatRule.Apply` (`rule/string_format.go:28`) writes a shared `onFailure` callback into
`r.rules` on every call. revive lints a package's files concurrently, so findings are dropped
or attributed to the wrong file and line.

- **Reproduced by the gate:** 4 of 25 revive-only runs lost findings. On stormglass, parallel
  runs gave 40, 75 and 80 got/want hits, against 81 serially.
- **Reproduced by the controller:** 2 of 15 fresh-cache runs gave 10 and 11 findings instead
  of 12.
- **Cache:** golangci-lint's issue cache can replay a bad result.
- **Upstream:** unfixed on revive master.

Five clauses therefore stay open for P5 analyzers: UP-34 (`?`), UP-41, UP-106 (receivers other
than `fmt.Sprintf`), UP-115 and UP-121.

## Result

| | ENFORCED | PARTIAL | GAP | DECLINED | NOT-STATIC |
|---|---|---|---|---|---|
| Baseline at `049b913` | 28 | 33 | 52 | 10 | 1 |
| After Task 3 (decision-only rows final) | 28 | 33 | 49 | 13 | 1 |
| After Task 4 (the Phase 2 config) | 38 | 34 | 38 | 13 | 1 |
| After the final-review fix (D56: UP-5 → PARTIAL) | 37 | 35 | 38 | 13 | 1 |

Goldens from the temporary copy, with the `up124/` line included:
- Task 3 (baseline config): **163 lines**.
- After Task 4: **215 lines**; after the final-review fix (D56): **214 lines**.

The D46 invariant holds for both.

## RULES.md cells

RULES.md's UP rows keep their `ID`, `Rule` and `Source(s)` cells. Phase 2 rewrites the last
three cells: `Enforced by | Status | Phase`.

**Mapping rule:**
- **Enforced by:**
  - the reporting linters, each as `linter` or `` linter `rule` ``, separated by `; `;
  - for PARTIAL, then ` — missing: <clauses> (<phase or decision>)`;
  - for GAP, DECLINED and NOT-STATIC, `— (<reason>)`.
- **Status:** exactly one of `ENFORCED`, `PARTIAL`, `GAP`, `DECLINED`, `NOT-STATIC`, bare.
- **Phase:**
  - ENFORCED is `P2`.
  - PARTIAL names the phase that owns the missing clauses (`P3`, `P5` or `P6`), or `P2` when
    every missing clause is declined.
  - GAP names its phase.
  - DECLINED is `—`.
  - NOT-STATIC names the phase that could handle it, or `—`.

### Final cells (after Task 4)

| ID | Enforced by | Status | Phase |
|---|---|---|---|
| UP-1 | staticcheck `ST1006`; revive `receiver-naming` (max-length 2) — missing: `me`; abbreviates the type (P5) | PARTIAL | P5 |
| UP-2 | staticcheck `ST1016`; revive `receiver-naming` | ENFORCED | P2 |
| UP-3 | revive `var-naming`; staticcheck `ST1003` | ENFORCED | P2 |
| UP-4 | revive `var-naming`; staticcheck `ST1003` — missing: `k` prefix (P5) | PARTIAL | P5 |
| UP-5 | revive `var-naming` (extra initialisms DB, IOS, GRPC); staticcheck `ST1003` — missing: `DDoS` (revive canonicalises initialisms to one case, so it would suggest the GD-incorrect `DDOS`); unexported `iOS`/`gRPC` forms (P5) | PARTIAL | P5 |
| UP-6 | — (getters without `Get`) | GAP | P5 |
| UP-7 | — (one-method interfaces named with `-er`) | GAP | P5 |
| UP-8 | — (canonical method names and signatures; vet `stdmethods` skips them) | GAP | P5 |
| UP-9 | staticcheck `ST1003`; revive `package-naming` | ENFORCED | P2 |
| UP-10 | revive `package-naming` (extra bad names) | ENFORCED | P2 |
| UP-11 | — (plural package names) | GAP | P5 |
| UP-12 | revive `package-directory-mismatch` | ENFORCED | P2 |
| UP-13 | revive `exported` (stutter) — missing: `NewWidget` → `New` (P5) | PARTIAL | P5 |
| UP-14 | — (name repeats receiver, param or result type) | GAP | P5 |
| UP-15 | — (variable name repeats its type) | GAP | P5 |
| UP-16 | gocritic `builtinShadow`, `builtinShadowDecl` | ENFORCED | P2 |
| UP-17 | revive `import-shadowing`; gocritic `importShadow` — missing: package named like a common variable (P5) | PARTIAL | P5 |
| UP-18 | errname; revive `error-naming`; staticcheck `ST1012` | ENFORCED | P2 |
| UP-19 | — (`Must*` naming and call sites; open conflict: validate at first use) | GAP | P5 |
| UP-20 | goprintffuncname — missing: value-returning wrappers (P5) | PARTIAL | P5 |
| UP-21 | revive `import-alias-naming`; importas (`pb` alias) — missing: consistency across files; `pkg` suffix on collisions (P5) | PARTIAL | P5 |
| UP-22 | revive `redundant-import-alias` — missing: alias with no collision (P5) | PARTIAL | P5 |
| UP-23 | goimports — missing: stdlib first when groups are already separated (declined: `gci`, C03, D50) | PARTIAL | P2 |
| UP-24 | revive `blank-imports` — missing: a commented blank import in a library (P5) | PARTIAL | P5 |
| UP-25 | revive `dot-imports`; staticcheck `ST1001` | ENFORCED | P2 |
| UP-26 | revive `exported`; godoclint | ENFORCED | P2 |
| UP-27 | revive `exported`; staticcheck `ST1020`; godoclint; godot | ENFORCED | P2 |
| UP-28 | godoclint; revive `package-comments`; staticcheck `ST1000` — missing: command-form comment for `package main` (P5) | PARTIAL | P5 |
| UP-29 | — ("reports whether", no "or not") | GAP | P5 |
| UP-30 | gocritic `deprecatedComment`; godoclint — missing: `@deprecated`; notice mid-paragraph (P5) | PARTIAL | P5 |
| UP-31 | gofmt; goimports (doc-comment reformat) — missing: `MARKER(uid):` note form (P5) | PARTIAL | P5 |
| UP-32 | — (comment wrapping is line length: C02, D50) | DECLINED | — |
| UP-33 | — (`Example*` in a non-test file; "packages have examples" is not static) | GAP | P5 |
| UP-34 | revive `error-strings`; staticcheck `ST1005` — missing: trailing `?` (P5) | PARTIAL | P5 |
| UP-35 | — (origin prefix conflicts with go-standards §4.4, Appendix B: D50) | DECLINED | — |
| UP-36 | errcheck (`check-blank`, D38) | ENFORCED | P2 |
| UP-37 | revive `error-return`; staticcheck `ST1008` | ENFORCED | P2 |
| UP-38 | — (exported func returns a concrete error type; with `typednilerr`) | GAP | P5 |
| UP-39 | revive `indent-error-flow`, `superfluous-else` | ENFORCED | P2 |
| UP-40 | — (in-band `-1`/`""` sentinels) | GAP | P5 |
| UP-41 | — ("failed to"/"error" filler in wrap context) | GAP | P5 |
| UP-42 | — (`%w` at the end; sentinel-category exception) | GAP | P5 |
| UP-43 | — (errors compared by string) | GAP | P5 |
| UP-44 | — (log and return: `logandreturn`) | GAP | P5 |
| UP-45 | — (C08) | DECLINED | — |
| UP-46 | forcetypeassert | ENFORCED | P2 |
| UP-47 | — (library panics: `libpanic`, D36) | GAP | P3 |
| UP-48 | — (panic in tests) | GAP | P3 |
| UP-49 | revive `deep-exit` — missing: exit once in `main` (P5) | PARTIAL | P5 |
| UP-50 | gocritic `exitAfterDefer` | ENFORCED | P2 |
| UP-51 | revive `context-as-argument` | ENFORCED | P2 |
| UP-52 | containedctx | ENFORCED | P2 |
| UP-53 | containedctx — missing: custom context interface; custom context type in a signature (P5) | PARTIAL | P5 |
| UP-54 | contextcheck; usetesting — missing: cobra `cmd.Context()` (P3) | PARTIAL | P3 |
| UP-55 | — (ctx param without an `error` result) | GAP | P5 |
| UP-56 | — (C17) | DECLINED | — |
| UP-57 | gocritic `exposedSyncMutex`; embeddedstructfieldcheck (`forbid-mutex`) — missing: `*sync.Mutex` field (P5) | PARTIAL | P5 |
| UP-58 | govet `copylocks` — missing: copying values with pointer-only methods (P5) | PARTIAL | P5 |
| UP-59 | govet `copylocks`; staticcheck `SA4005`; recvcheck — missing: pointer receiver on a map type (P5) | PARTIAL | P5 |
| UP-60 | gochecknoinits (C13) | ENFORCED | P2 |
| UP-61 | — (fire-and-forget goroutines outside constructors) | GAP | P5 |
| UP-62 | govet `testinggoroutine`; staticcheck `SA2002` — missing: `t.Fatal` inside `wg.Go`/`errgroup.Go` closures (P5) | PARTIAL | P5 |
| UP-63 | tricorder `chandir` | ENFORCED | P2 |
| UP-64 | modernize `atomictypes`; forbidigo (raw atomic functions) | ENFORCED | P2 |
| UP-65 | — (`Lock()` without `defer Unlock()`; `Close` follows D38) | GAP | P5 |
| UP-66 | gochecknoinits (C13) | ENFORCED | P2 |
| UP-67 | gochecknoglobals | ENFORCED | P2 |
| UP-68 | depguard (`flag`, `pflag` outside `cmd/`, `examples/`, tests) | ENFORCED | P2 |
| UP-69 | revive `var-declaration` | ENFORCED | P2 |
| UP-70 | — (C01) | DECLINED | — |
| UP-71 | gocritic `ptrToRefParam` — missing: `*string` param only dereferenced (P5) | PARTIAL | P5 |
| UP-72 | — (zero-value RHS in `var _ I = …`) | GAP | P5 |
| UP-73 | ireturn; iface — missing: exported test doubles outside `<pkg>test` (P5) | PARTIAL | P5 |
| UP-74 | interfacebloat — missing: exported interface used only internally (P6) | PARTIAL | P6 |
| UP-75 | — (D39) | DECLINED | — |
| UP-76 | embeddedstructfieldcheck | ENFORCED | P2 |
| UP-77 | — (design §5, D15) | DECLINED | — |
| UP-78 | revive `epoch-naming` — missing: int durations; unit-less time names (P5) | PARTIAL | P5 |
| UP-79 | musttag (with `sigs.k8s.io/yaml` entries) | ENFORCED | P2 |
| UP-80 | revive `use-any`; modernize `any` | ENFORCED | P2 |
| UP-81 | — (type aliases outside migration) | GAP | P5 |
| UP-82 | — (single instantiation needs a whole-program view) | NOT-STATIC | P6 |
| UP-83 | — (argument count, option values; open conflict: builders vs option structs) | GAP | P3 |
| UP-84 | — (copying slices and maps at API boundaries) | GAP | P5 |
| UP-85 | — (`var x = v` inside a func; `gofumpt` not added, D50) | GAP | P5 |
| UP-86 | revive `enforce-slice-style` — missing: `x := T{}` for structs (P5) | PARTIAL | P5 |
| UP-87 | revive `enforce-slice-style` — missing: `s == nil` emptiness tests (P5) | PARTIAL | P5 |
| UP-88 | — (C08) | DECLINED | — |
| UP-89 | govet `composites` (other packages' types; local types not required, C16) | ENFORCED | P2 |
| UP-90 | — (zero-value fields in keyed literals) | GAP | P5 |
| UP-91 | — (closing-brace placement; `gofumpt` not added, D50) | GAP | P5 |
| UP-92 | gofmt (`simplify`) | ENFORCED | P2 |
| UP-93 | goimports (imports) — missing: const/var/type grouping (P5) | PARTIAL | P5 |
| UP-94 | — (same variable assigned in both branches) | GAP | P5 |
| UP-95 | — (scope reducible with if-init) | GAP | P5 |
| UP-96 | — (raw strings to avoid escapes) | GAP | P5 |
| UP-97 | gocritic `yodaStyleExpr`; staticcheck `ST1017` — missing: named constant on the left (P5) | PARTIAL | P5 |
| UP-98 | — (line-broken signatures, conditions, case lists) | GAP | P5 |
| UP-99 | staticcheck `S1023` | ENFORCED | P2 |
| UP-100 | nakedret — missing: result name repeats its type (P5); "named only for naked returns" is intent (`bare-return`, D37) | PARTIAL | P5 |
| UP-101 | — (C07) | DECLINED | — |
| UP-102 | gocritic `typeDefFirst` — missing: Uber file ordering (declined: `funcorder`, D49) | PARTIAL | P2 |
| UP-103 | revive `max-control-nesting` (5) | ENFORCED | P2 |
| UP-104 | gofmt; goimports | ENFORCED | P2 |
| UP-105 | — (C02) | DECLINED | — |
| UP-106 | gocritic `sprintfQuotedString` — missing: `'%s'` and `\"%s\"` outside `fmt.Sprintf` (P5) | PARTIAL | P5 |
| UP-107 | govet `printf`; staticcheck `SA1006` — missing: format held in a non-const variable (P5) | PARTIAL | P5 |
| UP-108 | staticcheck `S1039`; perfsprint — missing: `Fprintf` with nothing to format (P5); the `Errorf` clause is C08 | PARTIAL | P5 |
| UP-109 | perfsprint (`errorf: false`, C08) | ENFORCED | P2 |
| UP-110 | — (`[]byte("const")` inside loops) | GAP | P5 |
| UP-111 | modernize `stringsbuilder`; gocritic `preferFprint`; staticcheck `QF1012`; perfsprint | ENFORCED | P2 |
| UP-112 | prealloc (slices); revive `enforce-slice-style` — missing: map size hints (declined: C09, D14) | PARTIAL | P2 |
| UP-113 | gosec `G404`; depguard (`math/rand`) | ENFORCED | P2 |
| UP-114 | — (C11, D23) | DECLINED | — |
| UP-115 | — (got before want, got/want wording, name the function) | GAP | P5 |
| UP-116 | — (table rows identified by index) | GAP | P5 |
| UP-117 | — (`t.Fatal` in a non-subtest loop) | GAP | P3 |
| UP-118 | thelper | ENFORCED | P2 |
| UP-119 | — (go-cmp vs testify: D23, D50) | DECLINED | — |
| UP-120 | — (whole-struct comparison; low priority, D50) | GAP | P5 |
| UP-121 | — (subtest names without spaces, slashes or escapes) | GAP | P5 |
| UP-122 | — (Uber-only table naming: D5, D50) | DECLINED | — |
| UP-123 | — (branching bools or func fields in test tables) | GAP | P5 |
| UP-124 | the Go compiler (`typecheck`: import cycle not allowed in test) | ENFORCED | P2 |

### Task 3 cells for the 23 rows that Task 4 changes

Every other row is written in Task 3 exactly as in the table above.

| ID | Enforced by | Status | Phase |
|---|---|---|---|
| UP-1 | staticcheck `ST1006` — missing: `me`; 1–2 letters; abbreviates the type (P5) | PARTIAL | P5 |
| UP-2 | staticcheck `ST1016` | ENFORCED | P2 |
| UP-5 | revive `var-naming`; staticcheck `ST1003` — missing: DDoS, iOS, gRPC (P5) | PARTIAL | P5 |
| UP-9 | staticcheck `ST1003` | ENFORCED | P2 |
| UP-10 | — (uninformative package names) | GAP | P5 |
| UP-21 | — (import alias naming, consistency, `pb` and `pkg` suffixes) | GAP | P5 |
| UP-22 | — (aliases only for collisions) | GAP | P5 |
| UP-27 | revive `exported`; staticcheck `ST1020`; godoclint — missing: final period (P5) | PARTIAL | P5 |
| UP-57 | gocritic `exposedSyncMutex` — missing: unexported and RW mutex embedding; `*sync.Mutex` field (P5) | PARTIAL | P5 |
| UP-64 | modernize `atomictypes` — missing: exported fields (P5) | PARTIAL | P5 |
| UP-68 | — (flags defined outside `package main`) | GAP | P5 |
| UP-69 | — (top-level `var` type matches the expression) | GAP | P5 |
| UP-76 | — (embedded fields first, then a blank line) | GAP | P5 |
| UP-78 | — (time units in names) | GAP | P5 |
| UP-79 | musttag — missing: `sigs.k8s.io/yaml` (P5) | PARTIAL | P5 |
| UP-86 | — (zero values via `var`) | GAP | P5 |
| UP-87 | — (return `nil` slices; `len(s) == 0`) | GAP | P5 |
| UP-103 | — (nesting depth) | GAP | P5 |
| UP-107 | govet `printf`; staticcheck `SA1006` — missing: format held in a non-const variable (P5) | PARTIAL | P5 |
| UP-108 | staticcheck `S1039` — missing: `Fprintf` with nothing to format (P5); the `Errorf` clause is C08 | PARTIAL | P5 |
| UP-109 | — (`strconv` over `fmt`) | GAP | P5 |
| UP-111 | modernize `stringsbuilder`; gocritic `preferFprint`; staticcheck `QF1012` | ENFORCED | P2 |
| UP-112 | prealloc (slices) — missing: map size hints (declined: C09, D14) | PARTIAL | P2 |

UP-107 gains a perfsprint golden line in Task 4 but its cells stay the same (it is listed so
the Task 3 table is complete). UP-2, UP-9 and UP-111 change only in "Enforced by".

## Candidates tested

| Candidate | Rows | stormglass | go-tricorder | Outcome |
|---|---|---|---|---|
| revive `receiver-naming {max-length: 2}` | UP-1 | +0 | +0 | enabled (D48) |
| revive `var-naming [[], [DB, DDOS, IOS, GRPC]]` | UP-5 | +0 | +0 | enabled (D48); `DDOS` removed by D56 (its fix hint contradicts GD's `DDoS`) |
| staticcheck `initialisms` (full list + DDOS, IOS, GRPC) | UP-5 | +0 | +0 | not used: the whole default list must be restated |
| revive `package-naming {check-extra-bad-name, user-defined-bad-names}` | UP-10 | +0 | +0 | enabled (D48) |
| revive `import-alias-naming` | UP-21 | +2 | +0 | enabled (D48) |
| `importas` `^(.*/)?(\w+pb)$` → `${2}` | UP-21 | +0 | +0 | enabled (D48) |
| `importas no-extra-aliases` | UP-22 | — | — | rejected: flags real collision renames |
| revive `redundant-import-alias` | UP-22 | +0 | +0 | enabled (D48) |
| revive `string-format` (any entry) | UP-34, 35, 41, 42, 106, 115, 121 | — | — | **dropped: data race (D54)** |
| forbidigo raw `atomic.*Int*` functions | UP-64 | +0 | +0 | enabled (D48) |
| forbidigo `^context\.(Background\|TODO)$` | UP-54 | +4 | +1 | deferred to P3 (D50) |
| forbidigo `^panic$` / `^error\.Error$` | UP-47, 43 | — | — | rejected: too blunt (P3 `libpanic`, P5) |
| depguard deny `flag$`, `github.com/spf13/pflag` outside `cmd/`, `examples/`, tests | UP-68 | +0 | +0 | enabled (D48); `examples/` is exempt for D24 |
| depguard `reflect` in tests | UP-119 | — | — | rejected with UP-119 (D50) |
| revive `var-declaration` | UP-69 | +0 | +0 | enabled (D48) |
| revive `epoch-naming` | UP-78 | +5 | +0 | enabled (D48) |
| musttag `sigs.k8s.io/yaml.Marshal`/`Unmarshal` (tag `json`) | UP-79 | +0 | +0 | enabled (D48) |
| `embeddedstructfieldcheck {forbid-mutex: true}` (`empty-line` defaults to true) | UP-57, 76 | +2 | +0 | enabled (D48) |
| revive `enforce-slice-style [nil]` | UP-86, 87 | +9 | +0 | enabled (D48) |
| revive `max-control-nesting [5]` | UP-103 | +0 | +0 | enabled (D48) |
| `nestif` (default) | UP-103 | +2 | +0 | not used: `max-control-nesting` suffices |
| `perfsprint {errorf: false}` | UP-109 | +0 | +0 | enabled (D48) |
| `godot` (defaults: declarations, period only) | UP-27 | +13 | +0 | enabled (D49) |
| `godot` with `capital: true` | UP-27 | +127 | +3 | declined: ~114 flag sentences starting with an identifier (D49) |
| `funcorder` / `decorder` | UP-102 | +134 / +128 | +23 (both) | declined (D49) |
| `grouper` single-block settings | UP-93 | — | — | rejected: one block per file, not "adjacent related" |
| `gci [standard, default, localmodule]` | UP-23 | +27 | +0 | not added: second import checker (C03, D50) |
| `gofumpt` | UP-85, 91, 98 | +5 | +0 | not added now: fleet-wide formatter change (D50) |
| revive `argument-limit [3]` | UP-83 | +45 | +5 | deferred to P3 (D50) |
| revive `unnecessary-format` | UP-108 | — | — | rejected: flags verb-free `Errorf` (C08) |
| revive `bare-return` | UP-100 | — | — | D37 |
| gocritic ruleguard rules | UP-38, 42, 43, 44, 48 | — | — | excluded by D3 (D51) |
| `godox` / `lll` / godoclint `max-len` | UP-31, 32, 105 | — | — | rejected: bans correct notes / C02 |

**Final Phase 2 config:**
- stormglass: 439 → 470 (+31). godot 13, enforce-slice-style 9, epoch-naming 5,
  embeddedstructfieldcheck 2, import-alias-naming 2.
- go-tricorder: +0.

## Findings the design records without a new decision

- **UP-65.** Uber's canonical `defer f.Close()` fails errcheck `check-blank`. D38 already
  prescribes `defer f.Close() //nolint:errcheck // read-only` for read-only closes.
- **UP-62.** revive `use-waitgroup-go` moves goroutines into `wg.Go`, where vet
  `testinggoroutine` cannot see a `t.Fatal`. That is a P5 gap, not a conflict.
- **Churn sample.** The stormglass findings for the enabled settings were reviewed by hand and
  are all genuine:
  - epoch names (`now`, `to` holding Unix seconds);
  - `[]T{}` and `make([]T, 0)` literals;
  - `io_prometheus_client` aliases;
  - missing periods;
  - a blank line missing after embedded fields.
