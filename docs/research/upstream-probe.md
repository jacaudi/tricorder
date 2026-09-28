# Upstream catalogue probe (Phase 2 design evidence)

> **Provenance:** produced 2026-09-28 during the Phase 2 design (decision D44), with
> go-tricorder at `049b913`: `bin/custom-gcl` (golangci-lint v2.14.0 plus tricorder), Go 1.27.1,
> and linter sources read at the versions v2.14.0 pins (revive v1.17.0, go-critic v0.15.0,
> staticcheck v0.8.1, x/tools v0.50.0). Seven workers wrote the fixtures, one per section of
> `upstream-rules.md`. The controller merged them, removed incidental findings, and re-ran
> everything. The fixture module is `docs/research/testdata/upstream/` (the `testdata`
> segment keeps it out of the root `./...` and `fmt`). Phase 2 Task 2 moves it to
> `e2e/testdata/upstream/`.

## Method

- **Layout.** One package per row, `up<NNN>/`, holding the bad code the rule forbids. There is
  one violation per clause, each tagged with a `// UP-n: <clause>` comment. Rows whose subject
  is a package name nest one level (`up010/util/`). A second file appears only where the rule
  needs one (cross-file alias consistency, `package main` exit, a test file, and so on).
  `up124` (a same-package test importing its own package) is a **nested module**, because the
  import cycle breaks type-checking for every package loaded with it (D52).
- **Clean except the plant.** Under both the baseline and the Phase 2 config, every finding
  sits on a planted line, the declaration it names, or a related-info line of a planted
  finding. Three incidental findings were removed by rewriting fixtures: perfsprint on
  `up039`, the filler rule on `up108`, and thelper on `up123`.
- **Run.** `bin/custom-gcl run --output.json.path stdout --show-stats=false -c <config> ./...`
  in the module, with `up124` run separately. Each issue renders as `linter[/rule] path:line`.
  The rule is the leading `<id>: ` of the message, for revive, gocritic, staticcheck, gosec,
  tricorder, govet, modernize, perfsprint and iface (D45).
- **Candidates.** For every PARTIAL or GAP clause, the worker looked for an existing
  golangci-lint v2.14.0 setting, tested it as an overlay on a copy of `config/golangci.yml`,
  and counted extra fixture findings.
- **Churn.** Each candidate ran read-only on `~/src/github/stormglass` (439 findings under
  the baseline) and on go-tricorder (0). The counts below are new findings against those
  baselines.

## Result

| | ENFORCED | PARTIAL | GAP | DECLINED | NOT-STATIC |
|---|---|---|---|---|---|
| Baseline at `049b913` | 28 | 33 | 52 | 10 | 1 |
| After the Phase 2 config (D48–D50) | 42 | 33 | 35 | 13 | 1 |

**Status rules (D46):**
- `ENFORCED`: every statically checkable clause is reported. Clauses that no static check can
  judge (intent, "full sentence") are noted but don't count.
- `PARTIAL`: some clauses are reported; the missing ones are listed with their phase, or with
  the decision that declines them.
- `DECLINED`: a settled decision says not to enforce the rule.

## Row mapping (final, after the Phase 2 config)

Columns: final status · baseline status (only where it differs) · what reports it · what is
missing and where it goes. `+` marks a setting added in Phase 2.

| ID | Status | Enforced by | Missing → phase / decision |
|---|---|---|---|
| UP-1 | PARTIAL | staticcheck ST1006 (`this`, `_`); revive `receiver-naming` +max-length 2 (length, generic names) | `me`; abbreviates the type → P5 |
| UP-2 | ENFORCED | staticcheck ST1016 | — |
| UP-3 | ENFORCED | revive `var-naming`, staticcheck ST1003 | — (Test/Example exemption holds; cgo/syscall untested) |
| UP-4 | PARTIAL | revive `var-naming`, ST1003 (ALL_CAPS) | `k` prefix → P5 |
| UP-5 | ENFORCED (was PARTIAL) | revive `var-naming` +initialisms DB, DDOS, IOS, GRPC; ST1003 | — (suggests `DDOS`, not GD's `DDoS`) |
| UP-6 | GAP | — | getters without `Get` → P5 |
| UP-7 | GAP | — | one-method interface `-er` name → P5 |
| UP-8 | GAP | — | canonical method signatures (vet `stdmethods` silent on all six) → P5 |
| UP-9 | ENFORCED | ST1003; revive `package-naming` | — |
| UP-10 | ENFORCED (was GAP) | revive `package-naming` +extra bad names | — (also flags stdlib-colliding package names) |
| UP-11 | GAP | — | plural package names → P5 |
| UP-12 | ENFORCED | revive `package-directory-mismatch` | — (`/vN` untested) |
| UP-13 | PARTIAL | revive `exported` (stutter) | `NewWidget` → `New` → P5 |
| UP-14 | GAP | — | name repeats receiver/param/result type → P5 |
| UP-15 | GAP | — | variable name repeats its type → P5 |
| UP-16 | ENFORCED | gocritic `builtinShadow`, `builtinShadowDecl` | — |
| UP-17 | PARTIAL | revive `import-shadowing`, gocritic `importShadow` | package named like a common variable → P5 |
| UP-18 | ENFORCED | errname; revive `error-naming`; ST1012 | — |
| UP-19 | GAP | — | `Must*` naming and call sites → P5 (open conflict: validate at first use) |
| UP-20 | PARTIAL | goprintffuncname (no-result wrappers) | value-returning wrappers → P5 |
| UP-21 | PARTIAL (was GAP) | revive `import-alias-naming`+; `importas` +`pb` alias | alias consistency across files; `pkg` suffix on collisions → P5 |
| UP-22 | PARTIAL (was GAP) | revive `redundant-import-alias`+ | alias with no collision → P5 (`importas no-extra-aliases` flags real collision renames) |
| UP-23 | PARTIAL | goimports (mixed groups) | stdlib first when groups are already separated: `gci` not added (C03, D50) |
| UP-24 | PARTIAL | revive `blank-imports` | a commented blank import in a library → P5 |
| UP-25 | ENFORCED | revive `dot-imports`, ST1001 | — (`_test.go` allowed, C04) |
| UP-26 | ENFORCED | revive `exported`, godoclint `require-doc` | — |
| UP-27 | ENFORCED (was PARTIAL) | revive `exported`, ST1020, godoclint `start-with-name`, `godot`+ (period) | — ("full sentence" approximated by the period; `capital` declined, D49) |
| UP-28 | PARTIAL | godoclint `single-pkg-doc`, `pkg-doc`, `require-pkg-doc`; revive `package-comments`; ST1000 | command-form comment for `package main` → P5 |
| UP-29 | GAP | — | "reports whether", no "or not" → P5 |
| UP-30 | PARTIAL | gocritic `deprecatedComment`; godoclint `deprecated` | `@deprecated`; notice mid-paragraph → P5 |
| UP-31 | PARTIAL | gofmt, goimports (Go 1.19 doc-comment reformat) | `MARKER(uid):` note form → P5 (`godox` bans notes; rejected) |
| UP-32 | DECLINED | — | comment wrapping is line length (C02, D50) |
| UP-33 | GAP | — | `Example*` in a non-test file → P5; "packages should have examples" is not static |
| UP-34 | ENFORCED (was PARTIAL) | ST1005; revive `error-strings`; revive `string-format`+ (`?`) | — |
| UP-35 | DECLINED (was GAP) | — | origin prefix vs go-standards §4.4 / Appendix B (D50) |
| UP-36 | ENFORCED | errcheck (`check-blank`, D38) | — |
| UP-37 | ENFORCED | revive `error-return`, ST1008 | — |
| UP-38 | GAP | — | exported func returns a concrete error type → P5 (with `typednilerr`; ruleguard excluded, D51) |
| UP-39 | ENFORCED | revive `indent-error-flow`, `superfluous-else` | — |
| UP-40 | GAP | — | in-band `-1`/`""` sentinels → P5 |
| UP-41 | ENFORCED (was GAP) | revive `string-format`+ (filler prefix) | — (prefix filler only) |
| UP-42 | GAP | — | `%w` at the end, sentinel exception → P5 (the regex false-positives on the exception) |
| UP-43 | GAP | — | errors compared by string → P5 |
| UP-44 | GAP | — | log and return → P5 `logandreturn` |
| UP-45 | DECLINED | — | C08 |
| UP-46 | ENFORCED | forcetypeassert | — |
| UP-47 | GAP | — | library panics → P3 `libpanic` (D36) |
| UP-48 | GAP | — | panic in tests → P3 (tests rules) |
| UP-49 | PARTIAL | revive `deep-exit` | exit once in `main` → P5 (compatible with go-standards §6.3) |
| UP-50 | ENFORCED | gocritic `exitAfterDefer` | — |
| UP-51 | ENFORCED | revive `context-as-argument` | — |
| UP-52 | ENFORCED | containedctx | — |
| UP-53 | PARTIAL | containedctx; embeddedstructfieldcheck+ | custom context interface or signature type → P5 |
| UP-54 | PARTIAL | contextcheck (library); usetesting (tests) | cobra `cmd.Context()` → P3 (Cobra rules; go-standards §13.1's `main` uses `Background`) |
| UP-55 | GAP | — | ctx param without an `error` result → P5 (low value: "usually") |
| UP-56 | DECLINED | — | C17 |
| UP-57 | PARTIAL | gocritic `exposedSyncMutex`; embeddedstructfieldcheck+ `forbid-mutex` | `*sync.Mutex` field → P5 |
| UP-58 | PARTIAL | govet `copylocks` | copying values with pointer-only methods (`bytes.Buffer`) → P5 |
| UP-59 | PARTIAL | govet `copylocks`; staticcheck SA4005; recvcheck | pointer receiver on a map type → P5 |
| UP-60 | ENFORCED | gochecknoinits (C13) | — |
| UP-61 | GAP | — | fire-and-forget goroutines outside constructors → P5 (low precision; `nogoinctor` covers constructors) |
| UP-62 | PARTIAL | govet `testinggoroutine`; staticcheck SA2002 | `t.Fatal` inside `wg.Go`/`errgroup.Go` closures, where revive `use-waitgroup-go` sends code → P5 |
| UP-63 | ENFORCED | tricorder `chandir` | — |
| UP-64 | ENFORCED (was PARTIAL) | modernize `atomictypes`; forbidigo+ raw atomics | — |
| UP-65 | GAP | — | `Lock()` without `defer Unlock()` → P5. `defer f.Close()` form follows D38 |
| UP-66 | ENFORCED | gochecknoinits (C13) | — |
| UP-67 | ENFORCED | gochecknoglobals | — |
| UP-68 | ENFORCED (was GAP) | depguard+ `flag$` outside `cmd/` (import level) | — |
| UP-69 | ENFORCED (was GAP) | revive `var-declaration`+ | — |
| UP-70 | DECLINED | — | C01 |
| UP-71 | PARTIAL | gocritic `ptrToRefParam` (`*io.Reader`) | `*string` only dereferenced → P5 |
| UP-72 | GAP | — | zero-value RHS in `var _ I = …` → P5 |
| UP-73 | PARTIAL | ireturn; iface | exported test doubles outside `<pkg>test` → P5 |
| UP-74 | PARTIAL | interfacebloat (> 5 methods) | exported but only used internally → P6 |
| UP-75 | DECLINED | — | D39 |
| UP-76 | ENFORCED (was GAP) | embeddedstructfieldcheck+ `empty-line` | — |
| UP-77 | DECLINED | — | design §5 / D15 |
| UP-78 | PARTIAL (was GAP) | revive `epoch-naming`+ | int durations and unit-less names → P5 |
| UP-79 | ENFORCED (was PARTIAL) | musttag (+ `sigs.k8s.io/yaml` entries) | — |
| UP-80 | ENFORCED | revive `use-any`; modernize `any` | — |
| UP-81 | GAP | — | type aliases outside migration → P5 |
| UP-82 | NOT-STATIC | — | single instantiation needs a whole-program view → P6 |
| UP-83 | GAP | — | argument count / option values → P3 (open conflict: builders vs option structs) |
| UP-84 | GAP | — | copying slices and maps at boundaries → P5 |
| UP-85 | GAP | — | `var x = v` inside a func → P5 (`gofumpt` not added, D50) |
| UP-86 | PARTIAL (was GAP) | revive `enforce-slice-style`+ `nil` (slices) | `x := T{}` for structs → P5 |
| UP-87 | PARTIAL (was GAP) | revive `enforce-slice-style`+ (`return []T{}`) | `s == nil` emptiness tests → P5 (heuristic) |
| UP-88 | DECLINED | — | C08 |
| UP-89 | ENFORCED | govet `composites` (other packages' types) | — (local types not required: C16) |
| UP-90 | GAP | — | zero-value fields in keyed literals → P5 |
| UP-91 | GAP | — | closing-brace placement → P5 (`gofumpt` not added, D50) |
| UP-92 | ENFORCED | gofmt (`simplify`) | — |
| UP-93 | PARTIAL | goimports (imports) | const/var/type grouping → P5 (`grouper` over-reaches) |
| UP-94 | GAP | — | same variable assigned in both branches → P5 |
| UP-95 | GAP | — | variable scope reducible with if-init → P5 |
| UP-96 | GAP | — | raw strings to avoid escapes → P5 |
| UP-97 | PARTIAL | gocritic `yodaStyleExpr`; ST1017 (literals) | named constant on the left → P5 |
| UP-98 | GAP | — | line-broken signatures, conditions, cases → P5 |
| UP-99 | ENFORCED | staticcheck S1023 | — |
| UP-100 | PARTIAL | nakedret | result name repeats its type → P5; "named only for naked returns" is intent (`bare-return` declined, D37) |
| UP-101 | DECLINED | — | C07 |
| UP-102 | PARTIAL | gocritic `typeDefFirst` | Uber file ordering declined (`funcorder`, D49) |
| UP-103 | ENFORCED (was GAP) | revive `max-control-nesting`+ 5 | — |
| UP-104 | ENFORCED | gofmt, goimports | — |
| UP-105 | DECLINED | — | C02 |
| UP-106 | ENFORCED (was PARTIAL) | gocritic `sprintfQuotedString`; revive `string-format`+ | — (scopes match identifiers by name) |
| UP-107 | PARTIAL | govet `printf`; SA1006 | format held in a non-const variable → P5 |
| UP-108 | PARTIAL | staticcheck S1039; perfsprint+ | `Fprintf` with nothing to format → P5; the `Errorf` clause is C08 |
| UP-109 | ENFORCED (was GAP) | perfsprint+ (`errorf: false`, C08) | — |
| UP-110 | GAP | — | `[]byte("const")` inside loops → P5 |
| UP-111 | ENFORCED | modernize `stringsbuilder`; gocritic `preferFprint`; QF1012 | — |
| UP-112 | PARTIAL | prealloc (slices) | map size hints are out of scope (C09/D14) |
| UP-113 | ENFORCED | gosec G404 | — (fires on any `math/rand`; depguard bans `math/rand` v1 too) |
| UP-114 | DECLINED | — | C11/D23 |
| UP-115 | PARTIAL (was GAP) | revive `string-format`+ (got/want wording and order) | "name the function" → P5 (regex: +765 on stormglass) |
| UP-116 | GAP | — | rows identified by index → P5 |
| UP-117 | GAP | — | `t.Fatal` in a non-subtest loop → P3 (tests rules) |
| UP-118 | ENFORCED | thelper | — |
| UP-119 | DECLINED (was GAP) | — | go-cmp vs testify (D23, D50) |
| UP-120 | GAP | — | whole-struct comparison → P5 (low priority, D50) |
| UP-121 | ENFORCED (was GAP) | revive `string-format`+ (`t.Run`/`b.Run` names) | — |
| UP-122 | DECLINED (was GAP) | — | Uber-only table naming (D5, D50) |
| UP-123 | GAP | — | branching bools / func fields in test tables → P5 |
| UP-124 | ENFORCED | the Go compiler (`typecheck`: import cycle not allowed in test) | — |

## Candidates tested

| Candidate | Rows | stormglass | go-tricorder | Outcome |
|---|---|---|---|---|
| revive `receiver-naming {max-length: 2}` | UP-1 | +0 | +0 | enabled (D48) |
| revive `var-naming [[], [DB, DDOS, IOS, GRPC]]` | UP-5 | +0 | +0 | enabled (D48) |
| staticcheck `initialisms` (full list + DDOS, IOS, GRPC) | UP-5 | +0 | +0 | not used: the whole default list must be restated |
| revive `package-naming {check-extra-bad-name, user-defined-bad-names}` | UP-10 | +0 | +0 | enabled (D48) |
| revive `import-alias-naming` | UP-21 | +2 | +0 | enabled (D48) |
| `importas` `^(.*/)?(\w+pb)$` → `${2}` | UP-21 | +0 | +0 | enabled (D48) |
| `importas no-extra-aliases` | UP-22 | — | — | rejected: flags real collision renames |
| revive `redundant-import-alias` | UP-22 | +0 | +0 | enabled (D48) |
| revive `string-format`: `?` ending, filler prefix, `%q` | UP-34, 41, 106 | +1 | +0 | enabled (D48) |
| revive `string-format`: `%w` at the end | UP-42 | +6 | +0 | rejected: false positive on the sentinel exception |
| revive `string-format`: origin prefix | UP-35 | — | — | rejected: conflicts with go-standards §4.4 (D50) |
| revive `string-format`: t.Errorf wording and order | UP-115 | +70 | +2 | enabled, own commit (D49) |
| revive `string-format`: "name the function" | UP-115 | +765 | +32 | rejected |
| revive `string-format`: subtest names | UP-121 | +16 | +0 | enabled with the Appendix F fix (D50) |
| forbidigo raw `atomic.*Int*` functions | UP-64 | +0 | +0 | enabled (D48) |
| forbidigo `^context\.(Background\|TODO)$` | UP-54 | +4 | +1 | deferred to P3 (D50) |
| forbidigo `^panic$` / `^error\.Error$` | UP-47, 43 | — | — | rejected: too blunt (P3 `libpanic`, P5) |
| depguard deny `flag$` outside `cmd/` | UP-68 | +0 | +0 | enabled (D48) |
| depguard `reflect` in tests | UP-119 | — | — | rejected with UP-119 (D50) |
| revive `var-declaration` | UP-69 | +0 | +0 | enabled (D48) |
| revive `epoch-naming` | UP-78 | +5 | +0 | enabled (D48) |
| musttag `sigs.k8s.io/yaml.Marshal`/`Unmarshal` (tag `json`) | UP-79 | +0 | +0 | enabled (D48) |
| `embeddedstructfieldcheck {forbid-mutex, empty-line}` | UP-57, 76 | +2 | +0 | enabled (D48) |
| revive `enforce-slice-style [nil]` | UP-86, 87 | +9 | +0 | enabled (D48) |
| revive `max-control-nesting [5]` | UP-103 | +0 | +0 | enabled (D48) |
| `nestif` (default) | UP-103 | +2 | +0 | not used: `max-control-nesting` suffices |
| `perfsprint {errorf: false}` | UP-109 | +0 | +0 | enabled (D48) |
| `godot {scope: declarations}` | UP-27 | +13 | +0 | enabled (D49) |
| `godot` with `capital: true` | UP-27 | +127 | +3 | declined: ~114 flag sentences that start with an identifier (D49) |
| `funcorder` / `decorder` | UP-102 | +134 / +128 | +23 (both) | declined (D49); `decorder`'s fixed order is stricter than Uber |
| `grouper` single-block settings | UP-93 | — | — | rejected: one block per file, not "adjacent related" |
| `gci [standard, default, localmodule]` | UP-23 | +27 | +0 | not added: second import checker (C03, D50) |
| `gofumpt` | UP-85, 91, 98 | +5 | +0 | not added now: fleet-wide formatter change (D50) |
| revive `argument-limit [3]` | UP-83 | +45 | +5 | deferred to P3 (D50) |
| revive `unnecessary-format` | UP-108 | — | — | rejected: flags verb-free `Errorf` (C08) |
| revive `bare-return` | UP-100 | — | — | D37 |
| gocritic ruleguard rules | UP-38, 42, 43, 44, 48 | — | — | excluded by D3 (D51) |
| `godox` / `lll` / godoclint `max-len` | UP-31, 32, 105 | — | — | rejected: bans correct notes / C02 |

## Findings the design records without a new decision

- **UP-65.** Uber's canonical `defer f.Close()` fails errcheck `check-blank`. D38 already
  prescribes `defer f.Close() //nolint:errcheck // read-only` for read-only closes.
- **UP-62.** revive `use-waitgroup-go` moves goroutines into `wg.Go`, where vet
  `testinggoroutine` cannot see a `t.Fatal`. That is a P5 gap, not a conflict.
- **Churn sample.** stormglass findings for the enabled settings were reviewed by hand: epoch
  names (`now`, `to` holding Unix seconds), `[]T{}`/`make([]T, 0)` literals, `io_prometheus_client`
  aliases, missing periods, and `"expected X, got Y"` test messages. All are genuine.
- **go-tricorder self-lint.** Only the got/want entry fires, twice, on `e2e/e2e_test.go`
  messages that mention `expected.txt`. The regex has no lookahead (RE2), so a file name
  containing `expected` is a known false-positive class.
