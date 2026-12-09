# tricorder: Design

**Date:** 2026-09-27
**Status:** Approved design, Phase 1 scope. Revised after design gate 1
(`docs/research/design-gate-1.md`), gate 2 (`design-gate-2.md`) and gate 3 (`design-gate-3.md`),
and after the Effective Go audit (`effective-go-audit.md`, D36–D41).
**Module:** `github.com/jacaudi/tricorder`
**Roadmap (all phases):** [`docs/roadmap.md`](../roadmap.md)

## 1. Goal

Codify personal Go standards, modern-Go idioms, and the upstream idiomatic-Go canon into one lint
setup that fails CI when code drifts from them.

Inputs, in precedence order:

1. `~/.config/reference/go-standards.md`: personal Go standards (§1–§17 plus appendices).
2. The `modern-go-guidelines:use-modern-go` CLI: version-specific idioms. The
   `modern-go-guidelines.md` reference file becomes a generated snapshot of it (D29).
3. Go team sources: Effective Go, Code Review Comments, Test Comments, Doc Comments.
4. Google Go Style Guide (guide, decisions, best practices).
5. Uber Go Style Guide.

The verified research behind this design is in `docs/research/`:

| File | Contents |
|---|---|
| `upstream-rules.md` | About 120 checkable rules from sources 3–5, each cited by URL#anchor, plus 17 inter-source conflicts |
| `coverage.md` | Every checkable rule in sources 1–2 mapped to an existing linter, or marked GAP. Proven with fixtures |
| `plugin-mechanics.md` | golangci-lint v2 module-plugin workflow, verified end to end in a throwaway spike, with gotchas |
| `baseline.golangci.yml` | The existing-linter baseline that the coverage research verified |
| `samber-review.md`, `chaski-AGENTS.snapshot.md` | External reviews that fed D13–D20 |
| `design-gate-1.md`, `design-gate-2.md`, `design-gate-3.md` | The adversarial reviews this revision answers |
| `effective-go-audit.md` | All 131 Effective Go practices classified against the standards and configs; source of D36–D41 |
| `sources/` | Snapshots of the upstream style documents |

## 2. Non-goals

- Reimplementing rules that a maintained linter already enforces. Those are switched on in the
  baseline config instead (DRY).
- A standalone binary or `go vet -vettool` entrypoint. The user chose golangci-lint only. The
  analyzers are plain `*analysis.Analyzer` values, so a `multichecker` main can be added later
  in about 10 lines.
- Repo-structure checks (layout, taskfile contract, README, cgo, vendor, tidy, govulncheck).
  These are outside go/analysis and are a separate sub-project on the roadmap.
- Auto-fixes for contested idioms (§6.9 and §6.10).
- An end-to-end test of `config/custom-gcl.yml` as a consumer would use it. That needs a tagged,
  published tricorder version, and there is no remote yet (§12). Phase 1 checks it statically
  (§10.1); the live test belongs to "Fleet integration" on the roadmap.

## 3. Decisions log

| # | Decision | Chosen | Why |
|---|---|---|---|
| D1 | Delivery | golangci-lint module plugin plus baseline config | Standards §8.5 make golangci-lint the linter everywhere |
| D2 | Stack/library rules (Cobra, slog, depguard bans) | Always on | User choice. Projects can still switch a rule off with the plugin's `disable` setting or in their own `.golangci.yml` |
| D3 | Architecture | A: baseline config for existing linters, plus a plugin for the gaps only, plus `RULES.md` | B (everything custom) duplicates about 60 maintained rules. C (ruleguard) can't version-gate under golangci-lint (verified at go-critic v0.15.0) and its upstream is dormant |
| D4 | Delivery shape | Phased; the whole roadmap is committed for future sessions | Too large for a single plan |
| D5 | Precedence | personal Go standards, then Go team, then Google, then Uber | Your standards are the authority; upstream fills gaps |
| D6 | Inter-source conflicts | See §5 | Approved |
| D7 | `b.Loop` / `fmt.Appendf` | Reported and failing, worded as suggestions, **with no auto-fix** | Upstream disabled both rewrites: golang/go#74967 (StopTimer breakage, benchmark skew) and golang/go#77581 (a better fix is usually `fmt.Fprintf`). Failing the check is acceptable to the user |
| D8 | Reference-doc corrections | Part of Phase 1; the diff is shown to the user before saving | So the docs and the linter agree. §10.5 makes this checkable |
| D9 | golangci-lint version | v2.14.0 in `.custom-gcl.yml` | It is built on x/tools v0.50.0, which gives `strings.CutLast` via modernize for free. v2.13.2 is on v0.49.0 |
| D10 | Name | `tricorder`: the repo, module, plugin and linter | User choice (Star Trek scanner) |
| D11 | Task runner | **Lowercase `taskfile.yml` plus `.taskfiles/`**, following the `github-actions-align` contract (`task ci` is what CI runs). Not Makefile, not mise | User decision. It supersedes the Makefile references in go-standards §2, §8.5, §9.2 and Appendix G (§9 below) |
| D12 | Relationship to the fleet lint floor | `config/golangci.yml` is a **superset** of the `github-actions-align` floor, defined at rule and setting level in §8.1 and checked by `task floor:check`. Any deviation carries a comment saying why | One baseline per fleet, not two competing ones (DRY) |
| D13 | Config library (chaski C2) | **Viper everywhere**, with the file-plus-env pattern: `viper.New()`, env prefix and key replacer, `SetDefault` for every key, `Unmarshal`, then validate | User decision. Verified on v1.21.0: without a default, `AutomaticEnv`+`Unmarshal` silently drops env-only keys. Evaluate experimental `BindStruct` later |
| D14 | `prealloc` (fleet floor) vs capacity hints | Keep `prealloc` | The floor wins (D12) |
| D15 | Enum zero value (samber) | New §4.2 rule: the zero value is a meaningful default or an explicit `Unknown`. Not linted; Appendix A is fixed to match | User decision |
| D16 | `%w` vs `%v` (samber, Google) | `%w` by default; `%v` allowed at a deliberate public boundary with `//nolint:errorlint // hide internal chain` | User decision |
| D17 | Example funcs (samber) | §8.1 carve-out: `ExampleXxx` goes in the external `foo_test` package with `// Output:` (enforced by `testableexamples`) | User decision |
| D18 | Cobra output (samber) | Handlers use `cmd.OutOrStdout()`/`ErrOrStderr()`; the root sets `SilenceUsage: true`; with `--json`, also `SilenceErrors: true`, and `main` prints the error once. New §6.3, plus a `cobraout` analyzer in P3 | User decision |
| D19 | `-race` vs `CGO_ENABLED=0` | §9.3 exception: race-enabled test runs set `CGO_ENABLED=1`; built and released binaries stay `CGO_ENABLED=0` | On linux, `-race` needs cgo (verified: `go: -race requires cgo`) |
| D20 | Everything else from the chaski and samber reviews | Keep yours: explicit loggers (no global slog), OTel metrics on a separate port, §16 DI closed as manual constructors plus a dig/fx ban, no blanket `recover()`, always `doc.go`, deliberate dependency updates, and the "keep yours" rows in `docs/research/samber-review.md` §2 | User decision ("accept all") |
| D21 | String enums and `String()` (§4.3 vs canon) | `enumstringer` flags **integer** enums only. The §4.3 "implement Stringer … even though it is technically redundant" line is deleted | User decision after pros/cons: `fmt` already prints the value, so the method is boilerplate that breaks KISS/YAGNI |
| D22 | TLS floor (§15.1 vs Go default 1.2 and Mozilla intermediate) | Keep **TLS 1.3**. Legacy endpoints get a justified `//nolint:tricorder // tlsfloor: <endpoint> needs 1.2` | User decision: every downgrade becomes a visible, justified choice |
| D23 | testify (§8.2 vs Go Test Comments and Google) | Keep it **allowed**, one style per file; `testifylint` stays on | User decision: the fleet already uses it |
| D24 | Examples layout (§2, §11.4 vs §3 no-local-`replace`) | `ExampleXxx` funcs for API usage (D17). Runnable programs go in `examples/<name>/` as `package main` **inside the main module**, with no nested `go.mod`. The baseline must **not** exclude `examples$`, overriding the fleet floor with a comment | User decision: this removes the forced `replace`, and `go test ./...` covers the examples |
| D25 | tricorder's own `.taskfiles/go.yml` (gate B3) | Copied from the fleet template with **one deliberate deviation**: `lint` depends on a `gcl:build` task that runs `golangci-lint custom` with Task `sources:`/`generates:`, then runs `bin/custom-gcl run`. `fmt`/`fmt:check` also run through `bin/custom-gcl fmt`, so formatting and linting use one golangci-lint version (gate 2 m14). This deviation becomes the fleet template under "Fleet integration" | The stock binary exits 3 with `plugin "tricorder" not found`, so `task ci` could never pass unchanged |
| D26 | `init()` for plugin registration | "No `init()` functions" becomes an explicit go-standards rule (`gochecknoinits` on everywhere). **The research baseline's `(^|/)cmd/` exclusion for `gochecknoinits` is removed (gate 2 S3). The single allowed exception** is the one `init()` in `plugin/`, containing only `register.Plugin(...)` and carrying `//nolint:gochecknoinits // module plugins register only via package init` | User decision after pros/cons. golangci-lint's generated `plugins.go` only blank-imports the plugin (`_ "<import>"`, `pkg/commands/internal/imports.go`, v2.14.0), so registration must happen during package initialization. The disguised `var _ = func(){…}()` alternative was rejected as hiding the init |
| D27 | Analyzer descriptors are globals | Keep `var Analyzer = &analysis.Analyzer{…}` (the x/tools idiom: 54 passes in v0.50.0). One scoped exclusion: `gochecknoglobals`, path `^analyzers/`, text `^Analyzer is a global` | User decision. A constructor `New()` would create a distinct analyzer per call, and go/analysis keys results by pointer (`ResultOf map[*Analyzer]any`), which is a footgun |
| D28 | `ireturn` on `plugin.New` | One justified `//nolint:ireturn // signature fixed by register.NewPlugin` | Not a choice: `register.NewPlugin` is `func(conf any) (LinterPlugin, error)` |
| D29 | `modern-go-guidelines.md` | Becomes a **generated snapshot**: `task docs:mgg` writes the CLI's `list --go-version <v>` output (dated) plus a hand-written "local deltas" section. The CLI's `omitzero` wording ("bool, numeric, struct, and time fields; keep omitempty for strings, slices, maps") is accepted as is. Item-by-item corrections are dropped | User decision after pros/cons: "generate, don't hand-sync" (engineering-principles DRY) |
| D30 | `enumstringer` scope (gate S10, gate 2 S4) | Only **sequential** iota groups: the first constant's value expression is exactly `iota` or `iota + <int literal>`. Bitmasks (`1 << iota`) and computed units (`1 << (10 * (iota + 1))`) are excluded | User decision: matches go-standards §4.2 "iota enums" and avoids false positives on unit types, ports and bitmasks |
| D31 | Remaining upstream conflicts (gate S11) | #3 imports: goimports with `local-prefixes` set to the module (three groups). #6 compile-time interface assertions: allowed, not required. #16 keyed literals: required for other packages' types only (vet `composites`). #17b underscores in test package names: not enforced | User decision ("accept all four"). With D31, all 17 upstream conflicts are resolved |
| D32 | Rule IDs next to x/tools names (gate minor) | Rename the D7 analyzers `benchloop` (was `bloop`) and `sprintfbytes` (was `fmtappendf`) | Avoids output that reads like the x/tools modernize analyzers of the same names |
| D33 | Config path base (gate 2 N-B1) | `config/golangci.yml` sets `run.relative-path-mode: gomod` | golangci-lint resolves the `.golangci.yml` symlink, so the default `cfg` mode makes every path `../…`. That broke the `^analyzers/` exclusion and editor output (reproduced). `gomod` fixes both, is a no-op for consumers whose config is at the module root, and gives e2e stable `a.go`-style paths |
| D34 | `sprintfbytes` and `w.Write([]byte(fmt.Sprintf(…)))` (gate 2 S2) | Not reported by tricorder. It already fires staticcheck `QF1012` and gocritic `preferFprint` | §2 non-goal: don't duplicate maintained linters |
| D35 | Standards code snippets (gate 2 N-B3) | Compilable snippets with `// doc:begin` / `// doc:end` markers; stubs in `zz_stubs.go`; the fixed layout in §9.2 item 5. Exported snippet symbols carry doc comments and avoid stutter (`health.State`, `health.Checker`), because the standards' own examples must obey §11.2 and revive `exported` | So D8 ("docs and linter agree") needs no judgment call |
| D36 | Effective Go conflicts (audit §2) | Keep go-standards, and write each rule with its Effective Go counterpoint cited: **no `init()`** (EG#init; D26); **return structs**, with the carve-out that returning a *stdlib* interface (`hash.Hash32`, `io.Reader`, `cipher.Block`) from a constructor is fine (EG#generality; ireturn `allow: [stdlib]` already permits it); **no blanket `recover()`**, allowing only a panic converted to an error inside one package and a log-then-re-panic (EG#recover; D20); the `1 << (10 * (iota + 1))` form for computed units (EG#constants vs `iotamixing`); and a new **§4.4 rule: no `panic` in library code except `Must*` functions** | User decision after pros/cons |
| D37 | Effective Go practices enforceable by existing linters (audit §3a) | Enable in the baseline: `nakedret` (default `max-func-lines: 30`); revive `superfluous-else`, `confusing-results`, `defer`, `package-directory-mismatch`, `blank-imports`; forbidigo `^runtime\.NumCPU$` (use `runtime.GOMAXPROCS(0)`), `^os\.Is(NotExist\|Exist\|Permission\|Timeout)$` (use `errors.Is` with `fs.Err*`), `^http\.(Handle\|HandleFunc)$` (use an explicit `ServeMux`); depguard `log$` (use `log/slog`, §7) | User decision. Each fired on Effective Go's own code (audit fixtures). revive `bare-return` is **not** used: it flags EG's `ReadFull` |
| D38 | Discarded errors (EG#blank_assign, CRC, Google) | errcheck `check-blank: true`. go-standards documents two idioms: for writes, `defer func() { err = errors.Join(err, f.Close()) }()`; for read-only closes, `defer f.Close() //nolint:errcheck // read-only` | User decision after pros/cons |
| D39 | Embedding exported types in exported structs (EG vs Uber) | **Allowed**, not enforced. go-standards notes that promoted methods become permanent public API, so prefer a named field unless the promotion is the point | User decision |
| D40 | `Secret` type (go-standards §15.2) | **The standard's claim is false** (verified: `%#v` prints `"hunter2"`, `%d` leaks, and a `Secret` in an unexported struct field leaks via `%v`, `%+v` and slog). `docs/proposed/go-standards.md` fixes §15.2: `Secret` adds `Format(fmt.State, rune)` and `LogValue() slog.Value`, each redacting (`Format` takes precedence over `GoString` in fmt, so `GoString` is unnecessary); plus a rule that any struct holding a `Secret` in an unexported field implements `Format` and `LogValue`. **Revised by the plan gate:** the earlier wording (`String`/`GoString`/`LogValue` on the struct) still leaked through `%d` (`{%!d(main.Secret=hunter2)}`, verified), so it is unsafe. The fixed type is compiled and lint-checked as `docs/proposed/snippets/secret`. A `secretfield` analyzer for the struct rule is on the roadmap (P3) | Factual security bug; the user reviews the diff (D8) |
| D41 | Self-lint conventions for the analyzers (gate 3 S-5) | No exclusions. Analyzer code uses comma-ok assertions (`insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector); if !ok { return nil, errors.New("tricorder: inspector result missing") }`, and `n, ok := node.(*ast.UnaryExpr)`) to satisfy `forcetypeassert`, and `if` comparisons instead of `switch` on `go/token.Token` values to satisfy `exhaustive` | Keeps the baseline unmodified for the tool's own code |
| D42 | Plan-gate rulings (`docs/research/plan-gate-1.md`) | (1) `internal/scope` single-sources "skip generated files; test files per rule" (§4.2), so analyzers depend on x/tools, `internal/gover`, `internal/scope` and (amended by Phase 2 D43, Phase 3 D65, D88, D94, D96, D106 and D110, and Phase 4 D136) `internal/typeident`, `internal/enumident`, `internal/cobraident`, `internal/flagident`, `internal/varident`, `internal/constident`, `internal/objident`, `internal/testident`, `internal/panicident`, `internal/exprident` and `internal/stmtident`. (2) Shell logic lives in `scripts/floor-check.sh` and `scripts/mgg-snapshot.sh`. (3) A fourth snippet, `docs/proposed/snippets/secret` (D40). (4) e2e fixtures `current/` and `go118/` both use package `fixture` (byte-identical gated files). (5) `task ci` also runs `e2e`. (6) `httptimeout` and `tlsfloor` report at the offending key when one is present (`Timeout: 0`, `MinVersion` below 1.3) and at the literal otherwise, and skip positional literals (vet `composites` already reports those). (7) §13.2's snippet writes `{"status":%q}`, not `%s`, so the JSON string is quoted and escaped. (8) Registering an analyzer is an additive edit (one import, one list entry), not a rewrite, so no `Kind:` mark or blind A/B applies. (9) The Viper pattern decodes with `viper.DecodeHook(mapstructure.TextUnmarshallerHookFunc(), …)`; without it `slog.Level` fails to decode from `"info"` (verified) | Each keeps the design's intent; recorded so the reviewers and the D8 diff see them |

## 4. Architecture

```
tricorder/
  analyzers/<rule>/            one package per rule: <rule>.go, <rule>_test.go, testdata/
  internal/gover/              file-level Go version gate (§4.2)
  internal/scope/              which files a rule inspects: generated never, tests per rule (D42)
  internal/typeident/          named-type identity through aliases (Phase 2 D43)
  internal/enumident/          sequential iota enum detection, D30 (Phase 3 D65)
  internal/cobraident/         cobra command and handler identification (Phase 3 D65)
  internal/flagident/          pflag flag-definer identification (Phase 3 D94)
  internal/varident/           the one value a local variable is assigned (Phase 3 D94)
  internal/constident/         constant values of expressions (Phase 3 D96)
  internal/objident/           predeclared identifiers and package-level functions (Phase 3 D106)
  internal/testident/          calls on the testing package's types (Phase 3 D110)
  internal/panicident/         functions that recover a panic (Phase 3 D88)
  scripts/                     floor-check.sh, mgg-snapshot.sh (D42)
  tricorder.go                 func All() []*analysis.Analyzer: the single registry list
  plugin/                      register.Plugin("tricorder", New) in the one allowed init() (D26)
  config/golangci.yml          baseline config for consuming repos AND for this repo (single source)
  config/custom-gcl.yml        consumer template: golangci-lint v2.14.0 + this plugin at
                               `version: v0.1.0`, the planned first tag; a comment says so, and the
                               live test waits for Fleet integration (§2)
  config/fleet-floor.golangci.yml  pinned snapshot of the github-actions-align floor, with provenance
  .golangci.yml                symlink to config/golangci.yml (editors and tools find it at the root)
  .custom-gcl.yml              this repo's own build (plugin by local path: .)
  .gitignore                   bin/ and .task/
  e2e/                         Go test harness (build tag e2e) + testdata/ fixture modules
  docs/proposed/               corrected reference docs and compilable snippets (§9, §10.5)
  RULES.md                     rule catalogue (§7)
  README.md                    Quick start, consumer workflow, measured build times
  taskfile.yml                 LOWERCASE; github-actions-align contract
  .taskfiles/                  repo.yml + go.yml (template, D25 deviation) + tricorder.yml, included
                               with `flatten: true` so its tasks are `task e2e`, `task floor:check`,
                               `task docs:mgg` (verified on task 3.51.1)
```

The root `taskfile.yml`'s `ci` runs `repo:ci`, `go:ci`, `floor:check` and `e2e` (D42). The root taskfile is
generated per repo, so this is not a template deviation. `.worktrees/` goes in
`.git/info/exclude`, never in the committed `.gitignore` (feature-workflow). The fleet
`gitignore.base` commits `.worktrees/`; this repo doesn't. That known drift is left to Fleet
integration.

### 4.1 Adding a rule (Patchbay)

A new rule is a new `analyzers/<rule>/` package plus one line in `All()`. No existing analyzer
is edited. Analyzers depend only on `x/tools`, `internal/gover`, `internal/scope`, `internal/typeident`, `internal/enumident`, `internal/cobraident`, `internal/flagident`, `internal/varident`, `internal/constident`, `internal/objident`, `internal/testident` and `internal/panicident` (D42; Phase 2 D43; Phase 3 D65, D88, D94, D96, D106, D110), never on each other.

### 4.2 Contracts every analyzer follows (single-sourced)

- **Name:** `Analyzer.Name` is the rule ID: lowercase, no separators, and unique in `All()`. A
  test checks uniqueness.
- **Message:** `"<what is wrong>; <what to do> (<source ref>)"`, for example
  `Run swallows errors; use RunE (go-standards §6)`. There is **no** rule-ID prefix in the
  message. golangci-lint adds `<Analyzer.Name>: ` itself whenever the analyzer name differs from
  the linter name (`pkg/goanalysis/runners.go:93-97`, v2.14.0; gate B2). So output reads
  `file.go:7:2: cobrarune: Run swallows errors; use RunE (go-standards §6) (tricorder)`.
  analysistest `// want` patterns match the message without a prefix; e2e expectations match
  golangci-lint's output with the prefix.
- **Targeting one rule:** `linters.exclusions.rules: [{linters: [tricorder], text: "^<rule>: "}]`
  suppresses exactly one rule, because it matches golangci-lint's own prefix (verified, gate B2).
- **Suppression:** only `//nolint:tricorder` works. `//nolint:<rule>` warns "unknown linters"
  and suppresses nothing (verified, gate S7). `//nolint:tricorder` silences **all** tricorder
  rules for the node it annotates. On its own line above a statement it covers the whole
  statement, including closures inside it. The justification always names the rule:
  `//nolint:tricorder // <rule>: <why>`.
- **Report position:** each analyzer's position is listed in §6. It determines where a
  `//nolint` goes and what e2e expects.
- **Version gate:** idiom rules call `gover.FileAtLeast(pass, file, gate)`, where `gate` is a
  bare `"go1.NN"` constant.
  - `FileAtLeast` reads `pass.TypesInfo.FileVersions[file]`.
  - A **missing entry or an empty string** means "do not report". This deliberately differs
    from x/tools, which treats `""` as "future" and reports; golangci-lint never produces `""`
    (it falls back to the runtime version), while analysistest's GOPATH layout does (gate S3).
  - Otherwise it compares `version.Compare(version.Lang(fv), gate) >= 0`. `version.Lang` strips
    the patch, because `Compare("go1.26", "go1.26.0")` is `-1`.
- **Gated analyzers' testdata:** must use module layout, with a `go.mod` for each case
  directory declaring its `go` version. Never the GOPATH `testdata/src` layout.
- **Generated files:** skipped via `ast.IsGenerated`.
- **Test files:** each §6 entry states whether `_test.go` files are checked.

### 4.3 Plugin

- `register.Plugin("tricorder", New)` in the single allowed `init()` (D26). `New` carries the
  D28 nolint. `GetLoadMode()` returns `register.LoadModeTypesInfo`; syntax mode leaves
  `pass.TypesInfo` nil (verified).
- Settings struct, decoded with `register.DecodeSettings` (which rejects unknown keys, verified
  as fatal: exit 3):
  ```go
  type Settings struct {
      Disable []string `json:"disable"` // rule IDs to switch off
  }
  ```
  `BuildAnalyzers` returns `All()` minus `Disable`. A name in `Disable` that isn't in `All()` is
  an error listing the valid names. That error is fatal in golangci-lint (exit 3, verified).

### 4.4 Pins

- `go.mod`: `go 1.26.0` and `golang.org/x/tools v0.50.0`, the same as golangci-lint v2.14.0.
  The plugin's dependency versions silently override the host binary's (verified gotcha), so
  they must never exceed the host's. Exactly two **direct** requires are allowed (the §12
  contract). Indirect requires added by `go mod tidy` are fine only at versions ≤ golangci-lint
  v2.14.0's (for example `golang.org/x/mod`, `golang.org/x/sync`, verified). The pin test
  asserts the direct-require count.
- `github.com/golangci/plugin-module-register v0.1.2`.
- **Pin test** (`pins_test.go`, stdlib only, no YAML library). It holds two constants,
  `golangciVersion = "v2.14.0"` and `xtoolsVersion = "v0.50.0"`, and checks with line regexps:
  - `^version: v2.14.0$` in `.custom-gcl.yml` and in `config/custom-gcl.yml`;
  - `golang.org/x/tools v0.50.0` in `go.mod`;
  - `config/custom-gcl.yml` imports `github.com/jacaudi/tricorder/plugin`.

  A golangci-lint bump updates the constants, both YAML files and go.mod together (roadmap,
  Maintenance).

### 4.5 Build and consumer workflow

- **Build.** `golangci-lint custom` **clones golangci-lint over the network on every run**
  (`pkg/commands/internal/builder.go:91-108`). "Warm" only means the Go build cache is warm.
  Measured: about 7.5 s warm. The cold time is measured in Phase 1 and recorded in the README
  (§10.6).
- **`gcl:build` task.** Uses Task `sources:` (`.custom-gcl.yml`, `go.mod`, `go.sum`,
  `**/*.go`, with `exclude:` entries for `**/testdata/**`, `e2e/**` and `docs/**`, which task
  3.51.1 honors; verified) and `generates: [bin/custom-gcl]`, so the binary is rebuilt, and the network used, only when an
  input changes.
- **Consumer steps:**
  1. Copy `config/custom-gcl.yml` to `.custom-gcl.yml` and `config/golangci.yml` to
     `.golangci.yml`.
  2. `task lint` builds (when needed) and runs `bin/custom-gcl run ./...`. The fleet template's
     stock `lint` task must change as in D25; that is the "Fleet integration" roadmap item.
  3. Point the editor's golangci integration at `bin/custom-gcl`. The stock binary hard-fails
     with `plugin "tricorder" not found` (verified).

## 5. Rule policy

**Your standards settle these conflicts:**
- testify is permitted (§8.2, D23). The rule is "don't mix testify and stdlib asserts in one
  file", not a ban.
- `%w` wrapping (§4.4, D16).
- No `init()` (§5.4, D26), with the single plugin-registration exception.
- Doc comments start with the symbol name (§11.2).
- Accept interfaces, return structs (§12).

**Defaults where the upstream sources conflict and your standards say nothing (approved; all 17
resolved with D31):**

| Conflict | Default | Enforced by |
|---|---|---|
| `_` prefix on unexported globals (Uber) | Not enforced | — |
| Line length (Uber's 99 columns) | Not enforced | `lll` stays off |
| `iota + 1`, channel size 0/1, `&T{}` vs `new(T)`, naked bool args | Not enforced | — (but §4.2 now requires a meaningful zero value, D15) |
| Capacity hints | **Enforced in simple cases** | `prealloc`, in the fleet floor (D14) |
| Dot imports | Banned, except in `_test.go` files | revive `dot-imports` plus the exclusion `{path: _test\.go, linters: [revive], text: "^dot-imports: "}`. The `text:` is required: without it the rule silences every floor revive rule in tests. Known looseness: this also exempts same-package tests, where the canon allows only external tests. Superseded 2026-12-09: the exclusion is gone; dot imports are reported in tests too, and the CRC cycle case uses //nolint:revive. |
| `os.Exit` / `log.Fatal` | Only in `main` | revive `deep-exit` |
| Import grouping | std / third-party / local | goimports `local-prefixes` set to the module (D31) |
| Compile-time interface assertions | Allowed, not required | — (D31) |
| Keyed struct literals | Required for other packages' types | vet `composites` (D31) |
| Underscores in test package names | Not enforced | — (D31) |

## 6. Phase 1 analyzers

Every analyzer skips generated files, has analysistest positive and negative cases, and reports
with the §4.2 message contract. Gated analyzers also have a below-gate case (module layout).

### 6.1 `cobrarune` (go-standards §6)
- **Flags:**
  - a composite literal of type `github.com/spf13/cobra.Command` (including `&cobra.Command{}`)
    with a `Run` key;
  - an assignment to `.Run` on a `*cobra.Command` or `cobra.Command`.
- **Ignores:** `RunE`, `PreRun`/`PostRun` and their `E` variants. The type is resolved through
  `types` (package path plus name), never by identifier text.
- **Reports at:** the `Run` key of the literal, or the assignment's left-hand selector.
- **Test files:** checked.
- **Fixtures:** analysistest uses a GOPATH-layout stub,
  `testdata/src/github.com/spf13/cobra/cobra.go`, with a minimal `Command` struct. This rule
  isn't gated, so the GOPATH layout is allowed. e2e uses real `github.com/spf13/cobra v1.10.2`.
- **Fix:** none.

### 6.2 `ctxname` (§13)
- **Flags:** a `FuncDecl` or `FuncLit` with exactly one parameter of type `context.Context`
  (compared by type identity), where that parameter is named but its name isn't `ctx`.
- **Ignores:** unnamed and `_` parameters; functions with two or more context parameters;
  interface method specs and func types (not covered). A `FuncLit` parameter named `ctx` that
  shadows an outer `ctx` is intended, and not reported.
- **Reports at:** the parameter's name.
- **Test files:** checked.
- **Fix:** none. A rename touches the whole body; leave it to gopls.

### 6.3 `chandir` (§13; Google best practices #channel-direction)
- **Flags:** a `FuncDecl` parameter of bidirectional type `chan T` with **at least one**
  directional use, where every use is:
  - a send (`ch <- v`, `close(ch)`), or
  - a receive (`<-ch`, `range ch`, a select receive case).

  `len` and `cap` are neutral.
- **Ignores:**
  - a parameter with any other use (passed on, assigned, returned, stored, captured by a
    `FuncLit`);
  - a parameter with no directional use;
  - functions without a body;
  - any `FuncDecl` whose object is referenced anywhere in the package other than as the callee
    of a call expression (used as a value, so the signature may be forced by a func type).
- **Reports at:** the parameter's name.
- **Message:** suggests `chan<- T` or `<-chan T`.
- **Test files:** checked.
- **Fix:** none.
- **Known false positives:** a signature forced by an interface, or an exported function used as
  a value in another package (a per-package analyzer can't see that). Suppress with a justified
  `//nolint:tricorder // chandir: <why>`.

### 6.4 `httptimeout` (§15.1)
- **Flags:** a composite literal of type `net/http.Client` with no `Timeout` key, or with
  `Timeout` set to a constant ≤ 0 (a negative `Timeout` also means no deadline).
- **Ignores:** a non-constant `Timeout`; `_test.go` files (httptest clients).
- **Reports at:** the `Timeout` key when it is present with a constant ≤ 0, otherwise the composite literal (D42). Positional literals are skipped; vet `composites` reports them.
- **Fix:** none.
- **Scope note:** assignments after construction are not tracked. `http.DefaultClient` is already
  covered by forbidigo/noctx.

### 6.5 `tlsfloor` (§15.1, D22)
- **Flags:** a composite literal of type `crypto/tls.Config` whose `MinVersion` key is missing,
  or is a constant below `tls.VersionTLS13` (0x0304).
- **Ignores:** a non-constant `MinVersion`; `_test.go` files.
- **Reports at:** the `MinVersion` key if present, otherwise the composite literal.
- **Fix:** none.
- **Known overlap:** gosec G402 also reports a missing `MinVersion`. Both findings are accepted:
  G402 is satisfied by 1.2, and `tlsfloor` then still requires 1.3.

### 6.6 `enumstringer` (§4.2; D21, D30)
- **Flags:** a package-level named type with a basic **integer** underlying type, declared with
  at least two constants in a **sequential iota group** (D30: the group's first constant's value
  expression is exactly `iota` or `iota + <int literal>`), whose value method set lacks
  `String() string`.
- **Ignores:**
  - string enums (D21);
  - integer types whose constants aren't a sequential iota group: no iota (ports), bitmasks
    (`1 << iota`) and computed units (`1 << (10 * (iota + 1))`) (D30);
  - types that already have `String`, including one generated by `stringer` (generated files are
    type-checked with the package);
  - `_test.go` files.
- **Reports at:** the type spec's name.
- **Fix:** none.

### 6.7 `newval` (modern Go 1.26: `new(expr)`; gate B1)
The precondition is resolved: v0.50.0 modernize `newexpr` handles only helper functions of the
form `func varOf(x T) *T { return &x }` (`newexpr.go:40-60`), so `newval` stays.
- **Gate:** go1.26.
- **Flags:** `x := <expr>` (one identifier on the left, one value on the right) where **all** of
  these hold:
  1. The only reference to `x` in the enclosing function is exactly one `&x`.
  2. No `ForStmt`, `RangeStmt` or `FuncLit` lies between the declaration and the `&x`. In other
     words, `&x` runs at most once per execution of the declaration, so one shared variable
     never becomes many (gate B1: `7 7 7` became `7 0 0`).
  3. The identifier `new` at the `&x` position resolves to the builtin: `new` is not shadowed,
     matching upstream's `lookup(info, cur, "new") == builtinNew`.
  4. The enclosing function contains **no labeled statement** (so no backward `goto` can re-run
     the `&x`; gate 2 N-B2: `goto` turned `7 7 7` into `7 0 0`).
     **Amended after slice 4b (jacaudi, 2026-10-15):** no `goto` statement, via the shared
     `stmtident.HasGoto` that `oncefunc` also uses. A label used only by `break` or `continue`
     stays within its loop, which condition 2 already covers.
  5. Every identifier in `<expr>` resolves, via `Scope.LookupParent` at the `&x` position, to the
     **same object** it resolves to at the declaration (gate 2 N-B2: a shadowing `limit := 20`
     turned `10` into `20`).
- **Reports at:** the `&x` expression.
- **Reported only when `<expr>` is a compile-time constant** (`TypeAndValue.Value != nil`).
  Constants have no evaluation order, so moving them is safe. Non-constant expressions like
  `time.Now()`, or a variable reassigned between the declaration and `&x`, change meaning
  (gate 3 S-4, verified) and are never reported.
- **Fix:** offered only when the declaration shares none of its lines with a sibling statement or its block's braces (so deleting the line removes nothing else; plan gate 1 S4), and only when `<expr>` is a **basic literal**, optionally with a unary `-` or `+`
  (`30`, `-1`, `"s"`, `2.5`). Such an expression has no identifiers and no side effects, so it
  can move safely. Named constants and `true`/`false` get the diagnostic only (condition 5
  guards their resolution). The
  fix replaces `&x` with `new(<expr>)` and deletes the declaration. It has a `.go.golden` test,
  plus negative tests for the loop, closure, `goto`, shadowed-`new` and shadowed-identifier
  cases.
- **Ignores:** `var` declarations and multi-assignments.
- **Test files:** checked.

**Amended by Phase 4 D143:** a non-constant initializer whose `&x` is in the very next statement
is now reported, so "never reported" above holds only outside condition 6, and `var x = e` and
`var x T = e` are no longer ignored (`docs/designs/2026-10-14-tricorder-phase4-design.md` §7.3).

### 6.8 `nogoinctor` (§13: no goroutines in library constructors; gate S2)
- **Scope:** a **function** (no receiver) named `New` or matching `^[Nn]ew[A-Z0-9_]`, or a
  **method** named exactly `Build` (§5.2 says `Build()` only finalizes). Methods named `New…`
  and plain functions named `Build` are not in scope.
- **Flags:** directly in the body (the walk doesn't descend into `FuncLit` bodies):
  - a `go` statement;
  - a call to `(*sync.WaitGroup).Go`;
  - a call to `(*golang.org/x/sync/errgroup.Group).Go` (matched by type path, with no import
    needed);
  - a call to `time.AfterFunc`.

  `wg.Go` is what modernize's `waitgroupgo` rewrites `go` statements into, so it must be caught.
- **Ignores:** `package main`; `_test.go` files.
- **Reports at:** the `go` statement or the call.
- **Known false positive:** a pipeline-style `Build(ctx)` method that legitimately starts work.
  Suppress with a justified nolint.
- **Fix:** none.

**Amended by Phase 5 D170:** the scope test is `ctorident.Library`, shared with `golife`, which
judges the goroutines this rule skips; the rule's behaviour is unchanged
(`docs/designs/2026-10-16-tricorder-phase5-design.md` §5.0, §7.3).

### 6.9 `benchloop` (modern Go 1.24: `b.Loop`; D7, D32; gate S1)
- **Gate:** go1.24. `_test.go` files only.
- **Conditions.** 1 and 2 come from upstream's `usesBenchmarkNOnce` (x/tools v0.50.0
  `modernize/bloop.go`); 3–5 are ours. All must hold:
  1. The loop sits **directly** in a `func BenchmarkXxx(b *testing.B)` declaration's body, not
     inside a `FuncLit`.
  2. `b.N` appears **exactly once** in the whole benchmark function: the loop condition.
  3. The loop is `for i := 0; i < b.N; i++`, `for range b.N` or `for i := range b.N`, and the
     index is unused in the body.
  4. The body does not call `StopTimer`, `StartTimer` or `ResetTimer` on `b` (golang/go#74967;
     this condition is ours).
  5. The benchmark doesn't already call `b.Loop`.
- **Why not wrap upstream `BLoopAnalyzer`:** condition 4, the message and the stripped fix would
  each require intercepting `pass.Report` and re-walking the AST. That is as much code as the
  conditions themselves, and harder to read.
- **Reports at:** the `for` statement.
- **Message:** suggests `for b.Loop() { … }`, notes that it can skew nanosecond-scale
  benchmarks, and gives the suppression `//nolint:tricorder // benchloop: <why>`.
- **Fix:** none.

**Amended by Phase 4 D142:** condition 2 is replaced by a three-part condition that allows a
`b.N` after the loop unless it bounds another loop
(`docs/designs/2026-10-14-tricorder-phase4-design.md` §7.2).

### 6.10 `sprintfbytes` (modern Go 1.19: `fmt.Appendf`; D7, D32)
- **Gate:** go1.19.
- **Not flagged (D34):** a `[]byte(fmt.Sprintf(…))` conversion that is the sole argument of a
  call to any method named `Write`. staticcheck `QF1012` and gocritic `preferFprint` already
  report `w.Write([]byte(fmt.Sprintf(…)))` (verified).
- **Flags, with context-dependent messages:**
  1. `append(b, []byte(fmt.Sprintf(…))...)` or `append(b, fmt.Sprintf(…)...)`. Suggests
     `fmt.Appendf(b, …)`, using the existing slice, never `nil` (#77581's example).
  2. Any other `[]byte(fmt.Sprintf(…))`. Suggests `fmt.Appendf(nil, …)`.

  `Sprint` and `Sprintln` map to `Append` and `Appendln` the same way.
- **Reports at:** the conversion or the `append` call.
- **Fix:** none (D7). Upstream removed the rewrite (golang/go#77581), and form 2 would also
  change nil semantics (golang/go#77557). A `.go.golden` identical to the input pins that no
  fix is emitted. (Execution ruling, Task 12: an earlier revision fixed form 1, contradicting
  D7 and §9.1; D7 is the user's decision and governs.)
- **Test files:** checked.

**Amended by Phase 4 D141:** a call with a spread final argument (`args...`) is reported like
any other, and form 2's message adds that `Append*(nil, …)` returns nil, not an empty slice,
when the output is empty (`docs/designs/2026-10-14-tricorder-phase4-design.md` §7.1).

## 7. `RULES.md`

`RULES.md` is the codified standard. Its columns are:

`ID | Rule | Source(s) (URL#anchor or go-standards §) | Enforced by (linter + setting) | Status | Phase`

**ID format:**
- `GS-<n>` for go-standards and modern-guideline rows, numbered in `coverage.md` order;
- `UP-<n>` for `upstream-rules.md` rows, numbered in file order;
- `SR-<n>` for samber-review additions, numbered by the `#` column of `samber-review.md` §3;
- `EG-<id>` for Effective Go practices, using `effective-go-audit.md` §5's IDs (F1, N1, CS3, …)
  and its classes. ENFORCED rows cite the linter;
- `TR-<rule>` for tricorder analyzers (for example `TR-ctxname`). When an analyzer closes a
  `GS-`/`UP-`/`EG-` gap, that row becomes `ENFORCED` with "Enforced by: tricorder `<rule>`";
  the `TR-` row stays as the analyzer's catalogue entry.

The conflicts table uses `C01`–`C17`, in `upstream-rules.md`'s conflict order. C14
(`recover`) resolves via D20.

The Status values are:
- `ENFORCED`
- `PARTIAL` (with what's missing)
- `GAP`
- `NOT-STATIC` (handled outside go/analysis)
- `DECLINED` (with the decision reference)
- `UNMAPPED` (an upstream rule that still needs mapping; that work is P2)

A second table records all 17 upstream conflicts with their resolution and decision ID (§5,
D31). Phase 1 fills in rows from `coverage.md` (sources 1–2), `samber-review.md` §3 and this
design's analyzers, and adds every `upstream-rules.md` row as `UNMAPPED`.

## 8. Baseline config (`config/golangci.yml`)

- **Single source.** Consumers copy it. tricorder lints itself through the root symlink
  `.golangci.yml`, and e2e uses it with `--enable-only tricorder` (§10.2). There is no second
  copy (gate S4, DRY).
- **Starting point:** `docs/research/baseline.golangci.yml` merged with the fleet floor snapshot
  `config/fleet-floor.golangci.yml`. That snapshot is copied verbatim from
  `~/.claude/skills/github-actions-align/templates/lint/.golangci.yml`, with a provenance header.
- **Paths:** `run.relative-path-mode: gomod` (D33).
- **The tricorder block:** exactly this shape. The `disable: []` line is the e2e substitution
  marker (§10.2):
  ```yaml
      custom:
        tricorder:
          type: module
          description: tricorder standards analyzers
          original-url: github.com/jacaudi/tricorder
          settings:
            disable: []
  ```
- **Validation requires both commands (gate S5), both run with the 2.14.0 binary:** each misses
  the other's class of error. `config verify` uses the schema embedded in the binary that runs it
  (gate 2 S10).
  - `bin/custom-gcl config verify`: rejects invalid settings keys, such as `forbidigo.files`.
  - `bin/custom-gcl run`: rejects unknown linter names, such as homoglyphs.
- **Issue caps:** `issues.uniq-by-line: false`, `max-same-issues: 0` and
  `max-issues-per-linter: 0`. All ten analyzers share the one `tricorder` linter's cap (default
  50).
- **Keep off:** `intrange` (contradicts the modern-Go rules) and `testpackage` (contradicts
  §8.1).
- **§5 defaults:** revive `dot-imports` (with the text-pinned `_test\.go` exclusion from §5; superseded 2026-12-09: the exclusion is gone, see §5) and `deep-exit`;
  goimports `local-prefixes: [github.com/jacaudi/tricorder]`. Consumers change that value to
  their own module path; a comment says so.
- **Additions from the samber review:**
  - linters: `bodyclose`, `sqlclosecheck`, `rowserrcheck`, `nilerr`, `ineffassign`, `thelper`,
    `goprintffuncname`, `forcetypeassert`, `recvcheck`, `musttag`, `testableexamples`;
  - `musttag` `functions:` entries `{name: "(*github.com/spf13/viper.Viper).Unmarshal", tag: mapstructure, arg-pos: 0}`
    and `{name: "(*github.com/spf13/viper.Viper).UnmarshalKey", tag: mapstructure, arg-pos: 1}`.
    musttag matches `callee.FullName()` (gate 2 S12); firing was verified in gate 3, and the
    e2e musttag fixture (§10.2) keeps it proven;
  - `spancheck` with `checks: [end, set-status]`;
  - sloglint `forbidden-keys: [password, passwd, secret, token, api_key, apikey, authorization,
    cookie, ssn, credit_card]` and `key-naming-case: snake`;
  - `run.build-tags: [integration, e2e]`, so `e2e_test.go` gets linted too (gate 2 m11);
  - a `_test\.go` exclusion for godoclint (`require-doc` flags `TestXxx`).
- **depguard bans:**
  - `math/rand$` (use `math/rand/v2`);
  - `go.uber.org/dig`, `go.uber.org/fx`;
  - `github.com/samber/lo`, `github.com/samber/mo`, `github.com/samber/ro`,
    `github.com/samber/oops`;
  - `github.com/gofiber/fiber`, `github.com/swaggo/`, `go.uber.org/mock`,
    `github.com/pkg/errors`;
  - `go.uber.org/automaxprocs`;
  - `golang.org/x/crypto/sha3`, `golang.org/x/crypto/hkdf`, `golang.org/x/crypto/pbkdf2`;
  - `github.com/hashicorp/go-multierror`, `go.uber.org/multierr`.
- **Viper and cobra outside `cmd/` (D13, go-standards §6):**
  - depguard supports per-list `files:`. A list with `files: ["!**/cmd/**", "!$test"]` denies
    `github.com/spf13/viper` and `github.com/spf13/cobra` outside `cmd/`.
  - **forbidigo has no `files:` setting** (verified, gate S5), and the ban applies everywhere,
    so no path scoping is needed. "No global `viper.*`" is one forbidigo pattern naming
    **every** package-level function of viper v1.21.0. The list is generated from
    `go doc -short github.com/spf13/viper`'s top-level `func` lines, plus `GetViper` and `Sub`
    (gate 2 S9). It excludes `New`, `NewWithOptions` and the `Option` constructors, because Go
    regexps have no lookahead. The pattern, verbatim:
    ```
    ^viper\.(AddConfigPath|AddRemoteProvider|AddSecureRemoteProvider|AllKeys|AllowEmptyEnv|AllSettings|AutomaticEnv|BindEnv|BindFlagValue|BindFlagValues|BindPFlag|BindPFlags|ConfigFileUsed|Debug|DebugTo|Get|GetBool|GetDuration|GetEnvPrefix|GetFloat64|GetInt|GetInt32|GetInt64|GetIntSlice|GetSizeInBytes|GetString|GetStringMap|GetStringMapString|GetStringMapStringSlice|GetStringSlice|GetTime|GetUint|GetUint16|GetUint32|GetUint64|GetUint8|GetViper|InConfig|IsSet|MergeConfig|MergeConfigMap|MergeInConfig|MustBindEnv|OnConfigChange|ReadConfig|ReadInConfig|ReadRemoteConfig|RegisterAlias|Reset|SafeWriteConfig|SafeWriteConfigAs|Set|SetConfigFile|SetConfigName|SetConfigPermissions|SetConfigType|SetDefault|SetEnvKeyReplacer|SetEnvPrefix|SetFs|SetOptions|SetTypeByDefaultValue|Sub|Unmarshal|UnmarshalExact|UnmarshalKey|WatchConfig|WatchRemoteConfig|WriteConfig|WriteConfigAs|WriteConfigTo)$
    ```
    The message is `use a viper.New() instance, not global viper state (go-standards §10, D13)`.
    With the baseline's `analyze-types: true`, this flags `viper.GetString` and aliased
    `vp.GetString`, and not `(*viper.Viper)` methods or a shadowed `viper` variable (verified,
    gate 2 m1).
- **Self-lint exceptions (D26–D28):**
  - the scoped `gochecknoglobals` exclusion for `^analyzers/` Analyzer vars, with a comment that
    it is inert in consumer repos;
  - the two justified nolints live in `plugin/`.
- **`prealloc`** stays enabled (D14).
- **Effective Go additions (D37, D38):**
  - `nakedret` (defaults);
  - revive rules `superfluous-else`, `confusing-results`, `defer`, `package-directory-mismatch`,
    `blank-imports`;
  - errcheck `check-blank: true`;
  - depguard deny `log$` (message: use `log/slog`, go-standards §7);
  - forbidigo patterns, verbatim:
    ```
    ^runtime\.NumCPU$
    ^os\.Is(NotExist|Exist|Permission|Timeout)$
    ^http\.(Handle|HandleFunc)$
    ```
    with messages `use runtime.GOMAXPROCS(0) (Effective Go #parallel)`,
    `use errors.Is(err, fs.ErrNotExist) etc. (Effective Go #blank_assign)`, and
    `use an explicit http.ServeMux (Effective Go #web_server)`.
- **forbidigo PersistentFlags message:** it lists the allowed persistent flags as `--json`,
  `--verbose`, `--config` and `--log-format` (go-standards §6/§7, gate 2 m13).
- **Comments:** every linter setting carries a comment giving the go-standards section or source
  it enforces. Comments go on the line **above** the setting (a YAML head comment), never
  inline. This keeps the e2e marker line `disable: []` bare, as the §10.2 regex needs.

### 8.1 "Superset of the fleet floor" (D12), checked by `task floor:check` (uses `yq` v4)

`config/golangci.yml` must hold every one of these relative to `config/fleet-floor.golangci.yml`:

1. Every floor linter in `.linters.enable` is enabled, and none is listed in `.linters.disable`
   (golangci-lint accepts a linter in both lists and disables it; Task 13 ruling).
2. Every floor revive rule name in `.linters.settings.revive.rules[].name` is present:
   `var-naming`, `package-comments`, `exported`, `error-return`, `error-naming`,
   `indent-error-flow`, `unexported-return`, `comment-spacings`, `import-shadowing`.
3. Every floor formatter (`gofmt`, `goimports`) is enabled.
4. Numeric thresholds are equal or stricter: `gocyclo.min-complexity` ≤ 15.
5. Boolean checks stay on: `errorlint.asserts`/`comparison`/`errorf` and
   `nolintlint.require-explanation`/`require-specific` are true.
6. `gosec.excludes` ⊆ the floor's (`G104`).
7. `issues.max-issues-per-linter` and `max-same-issues` are 0.
8. `examples$` is removed from **both** `linters.exclusions.paths` and
   `formatters.exclusions.paths` (D24). No other floor exclusion path is removed.
9. `run.tests` is `true`, and `linters.exclusions.generated` and
   `formatters.exclusions.generated` are `lax`, as in the floor.
10. Every `linters.exclusions.rules` entry and every exclusion path in ours that is not in the
    floor carries a YAML **head comment on the sequence item** (the line(s) directly above `- `)
    in which **some line begins with `deviation:`**. This is checked with yq `head_comment` on
    the item (supported on v4.53.2, verified); inline comments are not accepted. This makes "every deviation is commented"
    and "no added exclusion silently disables a floor linter" checkable.

`floor:check` prints each failed item and exits non-zero. It is part of `task ci` in this repo.

## 9. Reference-doc corrections (Phase 1; the diff is shown to the user before saving)

Builders write the corrected **full files** to `docs/proposed/` and never touch
`~/.config/reference/` (§12).

### 9.1 `docs/proposed/modern-go-guidelines.md` (D29)

- Generated by `task docs:mgg`. It resolves the CLI as the highest-version match of
  `~/.claude/plugins/cache/goland-claude-marketplace/modern-go-guidelines/*/skills/use-modern-go/scripts/run-tool.sh`
  (`sort -V | tail -1`), fails loudly if none exists, and runs `sh <path> list --go-version 1.27`.
- **Structure:**
  - between `<!-- BEGIN GENERATED -->` and `<!-- END GENERATED -->`: a header naming the CLI,
    the resolved plugin version and the generation date, then the CLI output verbatim. The date
    sits inside the block, so it is refreshed on every regeneration (gate 2 m7);
  - a hand-written **Local deltas** section:
    - D7: `b.Loop` and `fmt.Appendf` are reported by tricorder (`benchloop`, `sprintfbytes`)
      without an auto-fix. Include the StopTimer and nanosecond-skew caveats and the `Fprintf`
      preference.
    - The `time.Tick` collection behavior requires `go 1.23`+ in go.mod.
- **Regeneration** replaces only the generated block.

### 9.2 `docs/proposed/go-standards.md`

1. **Toolchain "Linting" row and §8.5:** golangci-lint plus the tricorder plugin. The
   minimum linter list points to `config/golangci.yml`.
2. **Task runner (D11):** replace Makefile with the lowercase `taskfile.yml` + `.taskfiles/`
   contract (`task ci`) in these places:
   - the toolchain "Build" row;
   - §2;
   - §8.1 (`make test-integration`);
   - §8.5;
   - §9.2;
   - Appendix G, which becomes a taskfile example with `-ldflags`, `-trimpath` and
     `go test -race`, matching the fleet `go.yml`;
   - Appendix H's `make build` becomes `task build` (gate 2 m8).
3. **Decisions D21–D24 and D26:**
   - delete the §4.3 redundant-Stringer line (D21);
   - add the TLS downgrade note to §15.1 (D22);
   - rewrite §2, §8.3 and §11.4 for examples in the main module (D24);
   - add the explicit "no `init()` functions" rule to §5.4, stating the plugin-registration
     exception (D26).
4. **Decisions D13–D19:**
   - §10: the Viper file-plus-env pattern and its `SetDefault` trap (D13);
   - §4.2: the zero-value rule, with Appendix A fixed to match (D15);
   - §4.4: the `%v` boundary exception (D16);
   - §8.1: the Example-func carve-out (D17);
   - §6.1: `cmd.OutOrStdout()`, plus a new §6.3 for `SilenceUsage`/`SilenceErrors` and exit
     codes (D18);
   - §9.3: the race-test cgo exception (D19).
5. **Code in the standards that fails its own linters** (verified, gates 1 and 2). Each fixed
   version lives in `docs/proposed/snippets/`, laid out as follows (D35):
   - **Layout:**
     - `snippets/cmd/server/main.go`, `package main`. It sits under `cmd/` so the baseline's
       `(^|/)cmd/` exemption for Info-level logging applies, as it does for real services.
     - `snippets/health/health.go`, `package health`.
     - `snippets/core/errors.go`, `package core`.
     - `snippets/core/zz_stubs.go`, holding Appendix A's `ResourceRef` and `LifecycleStatus`
       (with `String()`) so Appendix B compiles.
   - **Build output:** the fleet `task build` (`go build -o bin/ ./...`) also emits `bin/server`
     from this snippet. That is accepted; `bin/` is git-ignored.
   - **Markers:** each snippet file except `zz_stubs.go` holds exactly one
     `// doc:begin` … `// doc:end` region. The package clause and imports sit **outside** it,
     and the region's text is what the doc shows.
   - **No new dependencies:** OTel flushing is shown as a `shutdown func(context.Context) error`
     parameter with a comment naming the tracer/meter provider's `Shutdown`. There is no OTel
     import, keeping §4.4's dependency rule.
   - **Formatting:** every region is gofmt'd with tabs. The doc's fenced blocks change from
     4-space indentation to match.
   - **What gets fixed:**
   - **§13.1 reference server:**
     - set `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout` and
       `MaxHeaderBytes` (gosec G112);
     - handle the `w.Write` error (errcheck);
     - no `os.Exit` while `defer stop()` is pending; use the `run() error` pattern (gocritic
       `exitAfterDefer`);
     - call `stop()` after the first signal so a second one force-kills;
     - flush OTel providers after the drain;
     - **the shutdown context is `context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)`**
       and is never derived directly from the signal context. That context is already cancelled
       when shutdown starts: a lint-clean `context.WithTimeout(ctx, …)` dropped the in-flight
       request (`curl: (52) Empty reply`, gate 3 B-1). `contextcheck` rejects
       `context.Background()` here, so `WithoutCancel` is the only form that is both correct and
       lint-clean;
     - `main` passes `shutdown` as a no-op closure `func(context.Context) error { return nil }`,
       with a comment naming `TracerProvider.Shutdown` / `MeterProvider.Shutdown` as the real
       value;
     - logging inside `run` uses the `…Context` slog variants (sloglint).
   - **§13.2 health checker:** rename `HealthState` → `State` and `HealthChecker` → `Checker`
     (revive stutter); handle both `fmt.Fprintf` errors (errcheck); give `State` a `String()`
     (enumstringer) and report it with `%q` (D42); add doc comments to every exported symbol
     (godoclint, revive `exported`).
   - **Appendix B:** `fmt.Fprintf(&sb, …)` instead of `sb.WriteString(fmt.Sprintf(…))`
     (staticcheck QF1012); add doc comments on `Error`, `Unwrap` and the enum constants.
   - **Stopping rule:** the builder applies **exactly** the items listed in this item 5 plus
     whatever `bin/custom-gcl run` reports on the snippets, and nothing else. Each change is
     applied to the doc text too.
6. **Text fixes:**
   - §6: the persistent-flag allowlist gains `--log-format`;
   - the toolchain "Logging (large) | Zap" row is reworded as a benchmark-justified exception.
7. **Adopted from chaski (text only):**
   - §3 go-directive policy: lowest `1.N.0`, raise only when needed, run `go fix ./...` after a
     toolchain bump;
   - idempotent reconcilers, generators and subcommands;
   - classify errors in one `errors.Is` switch at the boundary;
   - comments explain constraints and never describe the change;
   - `main.go` is wiring only;
   - `GOMEMLIMIT` in containers.
8. **§16:** close DI (manual constructors plus functional options, dig/fx banned); the logging
   and flag-inheritance questions resolve to the current text.
9. **Effective Go decisions (D36–D40), as go-standards text:**
   - §5.4: the no-`init()` rule with EG#init cited as the counterpoint (D26, D36);
   - §12: the stdlib-interface return carve-out (D36);
   - §4.4 or a new §4.5 "Panics":
     - no `panic` in library code except `Must*`;
     - no blanket `recover()`; allowed are panic converted to an error inside one package, and
       log-then-re-panic;
     - re-panic with `pe, ok := e.(Error); if !ok { panic(e) }` (D36, and the audit's CONFLICT
       #7);
   - §4.2: the computed-unit iota form `KB ByteSize = 1 << (10 * (iota + 1))` (D36);
   - §4.4: the two `Close` idioms under errcheck `check-blank` (D38);
   - §4.1 or §12: the embedding note (D39);
   - §15.2: the `Secret` fix (D40): `Format` and `LogValue`, plus the unexported-field struct rule
     (the struct implements `Format` and `LogValue`);
   - practices the audit found missing from go-standards:
     - make the zero value useful (EG#allocation_new);
     - multiple returns instead of in-band errors (EG#multiple-returns);
     - name length vs doc comments (EG#package-names);
     - use an explicit `ServeMux` (EG#web_server).
10. **§17:** add a changelog row.

### 9.3 `docs/proposed/12-factor-go-mapping.md`

Factor III row and the Config quick reference: the Viper pattern with `viper.New()`,
`SetEnvKeyReplacer` and `SetDefault` for every key (D13).

## 10. Testing and done criteria

Phase 1 is done when each of the following is shown with real command output:

1. **`task test` passes:**
   - analysistest for all 10 analyzers;
   - a golden-fix test for `newval`, plus a `sprintfbytes` golden pinning that no fix is emitted;
   - the `newval` loop, closure, `goto`, shadowed-`new`, shadowed-identifier and non-constant
     (`time.Now()`, reassigned variable) negatives;
   - the `internal/gover` table test, including a missing entry, `""`, `go1.26` vs
     `go1.26.0`, and below and above the gate;
   - the registry-uniqueness test;
   - the disable-validation test (unknown name → error listing valid names);
   - the pin test (§4.4).
2. **`task e2e` passes.** It builds `bin/custom-gcl` from `.custom-gcl.yml`, then runs
   `go test -tags e2e ./e2e/...`. `e2e/e2e_test.go` executes the binary with
   **`cmd.Dir` = the fixture module directory** and the arguments
   `run --output.json.path stdout --show-stats=false -c <abs repo>/config/golangci.yml --enable-only tricorder ./...`.
   - It decodes stdout with `json.Decoder`, reading one value (gate 2 S1).
   - Expected exit codes: 1 when there are findings, 0 when there are none, 3 for an unknown
     `disable` name (verified, gate 3).
   - The `e2e` task in the flattened `.taskfiles/tricorder.yml` declares `deps: [go:gcl:build]`
     (namespaced; `:go:gcl:build` doesn't resolve, verified).
   - Because of D33, `Issues[].Pos.Filename` is relative to the fixture module (`a.go`).
   - It asserts:
   - `e2e/testdata/current/` (go 1.27, real cobra v1.10.2): the sorted
     `<rule>: <file>:<line>` list equals `e2e/testdata/current/expected.txt`, where `<rule>` is
     the text before the first `: ` of `Issues[].Text`. Every rule fires at least once.
   - **Disable:** the test reads `config/golangci.yml`, replaces the one line matching
     `^\s*disable: \[\]$` with the same indentation plus `disable: [cobrarune]`, writes it to
     `t.TempDir()/golangci.yml`, and runs with that config. The rest of the config, including
     the issue caps, is unchanged; with D33 the config location doesn't affect paths. The
     result must be exactly the first run's lines minus the `cobrarune` lines. Both runs must exit
     1 and the first must contain a `cobrarune` line (positive control), so a run where tricorder
     never loaded cannot pass (Task 14 ruling).
   - **musttag:** `e2e/testdata/musttag/` holds a `(*viper.Viper).Unmarshal` call on an untagged
     struct. A run with the **full** config (without `--enable-only`) reports a `musttag` finding
     there, proving the §8 function entries fire.
   - **Suppression:** a line annotated `//nolint:tricorder // ctxname: e2e` produces no
     finding, and a `//nolint:ctxname` line still does, with golangci-lint's "unknown linters"
     warning (gate S7).
   - **Version gate with a positive control:** `e2e/testdata/go118/` has go.mod `go 1.18`.
     Its files for `benchloop`, `sprintfbytes` and `newval` are **byte-identical copies** of the
     `current/` files whose findings appear in `expected.txt`, and those source files use only
     Go-1.18-valid syntax (classic `for i := 0; i < b.N; i++`, no range over int). A test
     asserts the byte equality, so the negative can't pass vacuously (gate 3 S-6). The test asserts **zero** findings from those three **and at least one**
     `ctxname` and `cobrarune` finding, so a run where tricorder never loaded cannot pass.
3. **`task ci` is clean for tricorder's own code:** `fmt:check`, `tidy:check`, `lint` (via
   the custom binary, D25), `vuln`, `test`, and `floor:check`.
4. **`config/golangci.yml` passes both** `bin/custom-gcl config verify` **and**
   `bin/custom-gcl run` (§8), and `task floor:check` passes (§8.1).
5. **D8 is checkable:**
   - the §9.2 item 5 snippet packages are compilable Go packages in the main module, so
     `task ci` lints them with the baseline, and they must be clean;
   - `docs_test.go` asserts that each snippet's `// doc:begin`…`// doc:end` region (markers
     excluded, leading and trailing blank lines trimmed, `zz_stubs.go` skipped) appears verbatim
     inside a fenced `go` block in `docs/proposed/go-standards.md`. Each `// doc:begin` line is
     followed by a blank line, so it can't merge into a following doc comment;
   - **post-run controller step, not an unattended success condition** (gate 2 m12): the user
     sees the diff between `docs/proposed/*` and `~/.config/reference/*`, and the controller
     applies it only on an explicit yes.
6. **README records the measured `golangci-lint custom` build times**, cold (after
   `go clean -cache` in a throwaway `GOCACHE`) and warm, each with the command used.

## 11. Risks and gotchas

| Risk | Mitigation |
|---|---|
| The stock golangci-lint fails on this config | Documented consumer workflow (§4.5); the custom binary is the only `run` and `fmt` entrypoint (D25) |
| Plugin dependency versions silently override the host's | Pins, no other `require` lines, and the pin test (§4.4) |
| golangci-lint hides findings by default | The three issue caps set to off (§8) |
| `//nolint:<rule>` doesn't work for plugin analyzers | Resolved: only `//nolint:tricorder` works, and it silences every tricorder rule on the node. Documented in §4.2 and the README; asserted in e2e |
| Every `golangci-lint custom` run needs the network | Task `sources:`/`generates:` rebuild only when an input changes (§4.5) |
| `chandir`, `nogoinctor` and `tlsfloor` false positives or overlaps | Documented per analyzer; justified `//nolint:tricorder // <rule>: <why>` |
| `config verify` and `run` each miss a class of config error | Both are required (§8) |
| `yq` availability on CI runners is unverified | `floor:check` runs locally in Phase 1 (no remote). Fleet integration verifies the runner image before relying on it |

## 12. Run contract (feature-workflow, agreed 2026-09-27)

Copy these verbatim into the Phase 1 plan header.

- **Integration:** (a) merge locally into `main` when green, then remove the worktree.
- **Base branch:** `main`.
- **Remote / forge:** none. The repo has no remote (`git remote get-url origin` → "No such remote"), so there is no push and no PR.
- **Ownership:** github.com/jacaudi/tricorder (the intended path) is owned by the user. It is moot for option (a).
- **Direct push to base branch:** never.
- **Branch / worktree:** `feat/tricorder-phase1` at `.worktrees/feat/tricorder-phase1`.
- **Sanctioned test command:** `task test`. Task 1 creates the taskfile; before it exists, use `go test ./...`.
- **Sanctioned environment:** host toolchain (Go 1.27.1, task 3.51.1, yq v4.53.2). There is no `.devcontainer/`.
- **New dependencies:** only with a present requirement, pinned, and named in the report. Expected: `golang.org/x/tools v0.50.0`, `github.com/golangci/plugin-module-register v0.1.2`. The e2e fixture modules (in `testdata/`, outside the main module) may require `github.com/spf13/cobra v1.10.2` and `github.com/spf13/viper v1.21.0`.
- **Reference-doc corrections (§9):** builders write the corrected full files to `docs/proposed/` in the worktree and never touch `~/.config/reference/`. After the run, the controller shows the user the diff and applies it only on an explicit yes (D8).
- **Network:** allowed for `golangci-lint custom` (clones golangci-lint v2.14.0), module downloads, `govulncheck` and the modern-go CLI.
- **Boundaries:** 8 h wall clock; dispatch cap 6 × tasks + 6; 2 h without a task completing.
- **Worktree after merge:** remove it.
