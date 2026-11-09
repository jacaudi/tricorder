# go-tricorder Phase 6: module-wide analysis — Design

**Date:** 2026-11-08
**Status:** Revised after the builder check (4 questions) and design gate 1 (4 blocking, 6
significant, 12 minor) and its scoped re-review (1 blocking, 5 significant, 7 minor). Every
finding is addressed in place; §11 maps each one to its fix. Then walked with jacaudi header by
header (2026-11-08): each decision was researched against industry standards, best practice and
the community trend (three research packages, git-ignored under
`.superpowers/research/2026-11-08-phase6/review/`: `command.md`, `interfaces.md`,
`aliases-generics.md`). Then every decision went through the loop twice (Opus `sr-eng-review`, then Opus `sr-go-engineer`), each failure was fixed by the flow or decided by jacaudi, and every changed item was re-verified on Fable (all PASS). **Approved by jacaudi 2026-11-08 together with the run contract (§9)**, on the condition that every decision passes the loop, which it did (D233 and D249 as his recorded overrides of feature-workflow).
**How each decision was taken.** "jacaudi" marks a decision he took: D232 and D250 in the
brainstorm, D234–D242 and D247 in the header-by-header review, D233 and D249 after the loop check. The rest went through jacaudi's
decision flow ([`docs/research/2026-11-08-decision-flow.svg`](../research/2026-11-08-decision-flow.svg)),
and each row says which step settled it: **step 1**, an industry standard or best practice,
applied; **step 2**, a custom standard (personal Go standards, the engineering principles),
applied; **step 3**, neither, so it was dropped and the industry standard researched; the
researched standard then re-entered the flow at step 1 and was re-verified by a different model
(an independent subagent briefed cold) before it was applied, and the row names that model and
its verdict.
Decisions D232–D252 continue the log after the Phase 5 slices 5d–5g addendum (D203–D231).
**Parents:** [`2026-09-27-go-tricorder-design.md`](2026-09-27-go-tricorder-design.md) (architecture,
message contract, one package per rule), [`2026-10-16-go-tricorder-phase5-design.md`](2026-10-16-go-tricorder-phase5-design.md)
(D135 rewrite safety, D153 known false positives, D168 deferring UP-21's module-wide clause),
[`2026-11-06-go-tricorder-phase5dg-addendum.md`](2026-11-06-go-tricorder-phase5dg-addendum.md)
(D204 lean delivery, D207 UP-21 within a package, D215 rename allowances, the §9 run contract
form). Against `main` at `baaeef8` (`v0.4.0`, 91 rules, golden 314 lines).
**Evidence:**
- [`docs/research/2026-11-08-phase6-evidence.md`](../research/2026-11-08-phase6-evidence.md) (the
  "pack"): per row, canon quotes, existing-linter coverage verified by `bin/custom-gcl` runs on a
  15-package fixture, corpus churn from a `go/packages` probe, and eight researched questions
  (Q1–Q8).
- Git-ignored, in the worktree that wrote this design, under `.superpowers/research/2026-11-08-phase6/`:
  `architecture.md` (why a plugin cannot see a module, with file:line citations into x/tools
  v0.50.0 and golangci-lint v2.14.0; claims tagged [read], [run] or [inferred]) and its `spike/`;
  `evidence/` (the probe `evidence/probe/main.go`, the fixture, raw outputs including
  `out/upstream-fixtures.probe.txt`); `dirtest/` (the directive probe); `gm/` (the generic-method
  probe). Design gate 1's scratch runs are in `/tmp/p6-gate/` (`ts/`, `d236/`, `vt/`,
  `dirtest2/`, `gm/`), which may be cleared.

Churn figures are probe counts `sg/hc/dd` (stormglass, fleet-cli, diyddns) then self; `p`/`t`
split production and tests.

## 1. Goal

Close the four `RULES.md` rows at P6 (`grep -nE '\| P6 \|' RULES.md` lists them) with a second
command, `tricorder-module`, that sees the whole module:

| Row | Today | After |
|---|---|---|
| GS-43 no exported interface with a single implementation in the module (personal Go standards §12) | PARTIAL: iface `opaque` (one function's returns) | ENFORCED: `singleimpl` |
| UP-74 keep interfaces unexported if only used internally (GD#interfaces) | PARTIAL: interfacebloat (size clause) | ENFORCED: interfacebloat + `localiface` |
| UP-21 the same local name for the same import path (GD#import-renaming) | PARTIAL: `importalias` within a package | ENFORCED: `importalias` + `modalias` |
| UP-82 no generics with only one instantiation (GD#generics) | NOT-STATIC | ENFORCED: `geninst` (exported generics in importable packages noted as not static) |

**Exit:** `grep -cE '\| (GAP|PARTIAL|NOT-STATIC) \| P6' RULES.md` prints 0 (the four rows keep
`P6` as the phase that completed them, per RULES.md's Phase column); `go run ./cmd/tricorder-module
--tags integration,e2e` exits 0 on go-tricorder.

## 2. Non-goals

- The repo-structure checker. D234's layout lets its checks join `tricorder-module` later as new
  rule packages, but none are designed or built here.
- Fleet integration: wiring `tricorder-module` into `github-actions-align`'s templates and the
  consumer install path (D247 records the evidence for it).
- Auto-fixes (D154). Reopening D1–D231.
- Analysis of other modules: implementations, references and instantiations in modules that
  import this one are invisible to a one-module check (pack Q1, Q5).
- Copying `docs/proposed/go-standards.md` to `~/.config/reference/` (D72).

## 3. Decisions

| # | Decision | Chosen | Why |
|---|---|---|---|
| D232 | Mechanism for module-wide rules | **A separate command, `cmd/tricorder-module`**, in go-tricorder, built on `golang.org/x/tools/go/packages` (whole-module load), with its own suppression directive. Not the golangci-lint plugin | jacaudi. A v2.14.0 module plugin gets one package per pass, can export facts only to importers, has no end-of-run hook, and in-plugin global state goes stale: on a warm cache `Run` is not called and a sibling's edit re-runs only that sibling (architecture Q1, Q2, Q4; spike-verified). `go/analysis/checker`'s doc names this use: drivers that "need to insert additional steps before or after the analysis" (`checker/checker.go:22-26`). A root-package fact trick fails because `main` and `_test` packages cannot be imported (Q1). No bundled linter covers any row (pack §1.1) |
| D233 | Delivery | One slice, lean process (D204): no transcribed plan, no plan gate; this design is the spec. One commit per §8 task with `task ci` green. Worker `sr-go-engineer` with the ponytail and TDD skills loaded; after each worker an Opus review for spec compliance plus an adversarial code review; a Fable `sr-eng-review` whole-branch review before integration, then one fix wave (§9) | jacaudi (2026-11-08 loop check). The loop failed the earlier "flow step 2" label: the feature-workflow skill requires a plan and a plan gate (`SKILL.md:414-415`), so the lean process is jacaudi's override (D204, the 2026-11-05 lean delivery plan), not a custom standard, and he kept it with the review roles above. Four rows, four rules and one driver: 8 tasks (M0–M7, §8), inside the 8 h boundary at 5dg's rate |
| D234 | Layout | `cmd/tricorder-module/main.go` (Cobra wiring and the exit-code switch only, go-standards §6); `internal/modcheck` (load, the `Module` view, `Rule`, `Finding`, directives, output); one package per rule at `internal/modrules/<rule>/`, importing `modcheck` and never a sibling; the registry `modrules.All() []modcheck.Rule` in `internal/modrules/modrules.go`, in name order, used by `cmd` and by the root RULES.md test | jacaudi (2026-11-08 review, kept). go.dev/doc/modules/layout: "It's recommended to keep packages in `internal` as much as possible"; staticcheck's per-check packages (`staticcheck/sa1000/`) with a parent registry (`staticcheck/analysis.go:104`) and x/tools' 55 `go/analysis/passes/<name>/` packages are the same shape. Patchbay: a later rule (or a repo-structure check) is a new package plus one `All()` line. go-standards §2: `internal/` by default. The registry is importable so `generated_test.go` can render its table (gate B2) |
| D235 | Loading | **Always the whole main module; the command takes no arguments** (an argument is a usage error). The module root is `go env GOMOD` run in the working directory (in workspace mode it still names the working directory's module); an empty result or `os.DevNull` is a failure, "not inside a Go module". `packages.Load` of `<module root>/...` with `LoadAllSyntax \| NeedModule`, `Tests: true`, `BuildFlags` `-tags=<--tags>`, `Dir` the module root, and `go.work` honoured as the go command honours it. The analysed set is the initial packages whose `Module.Path` is the main module's, minus the generated test mains (ID ending `.test`; their `Module.Main` is true, so they are dropped by ID). Any package or type error is a failure, printed once as D237 says (stderr in text mode, a JSON `message` on stdout under `--json`) | jacaudi (2026-11-08 review: whole module, no arguments; after the second loop check, go.work honoured). The second loop check (Opus `sr-go-engineer`) failed the earlier `GOWORK=off`: personal Go standards §3 says "Use `go.work` for multi-module development locally", go vet calls `InitWorkfile()` (`vet.go:133`) as every surveyed tool honours workspaces, and with `GOWORK=off` a module that uses unreleased sibling code fails to load ("could not import", probe `/tmp/p6-sge-loop/ws/`) while `go vet` passes; the `Module.Path` filter already keeps analysis and counting to the current module. Every surveyed linter (vet, staticcheck, golangci-lint, deadcode, govulncheck, gosec) takes package patterns and honours `go.work`; `go mod tidy` is the precedent for a whole-module command with no arguments. Builder check 4; gate B4g. Every rule counts across the module, so a subset would report false findings. `deadcode` loads the same way (`cmd/deadcode/deadcode.go:116-120`). `checker.Analyze` needs `LoadAllSyntax` (`checker.go:138-141`). Test variants are needed because test fakes count (D240). A load that does not type-check cannot be judged |
| D236 | Identity and "implements" across test variants | A declaration (interface, named type, generic, type parameter) is keyed by its position from `fset.PositionFor(pos, false)` (`file:line:col`, `//line` directives ignored), so `p` and `p [p.test]` give one key. **"T implements I"** is `types.Implements(T, I) \|\| types.Implements(*T, I)` with the interface object chosen from T's own type universe: a type declared in a non-test file is taken from the plain package (not a test variant) and checked against the interface from the plain package; a type declared in a `_test.go` file is taken from its test variant and checked against the interface looked up by package path and name in that variant's import closure (the variant's package and every package it imports, transitively), falling back to the plain package's interface when the closure lacks it. This is the evidence probe's method (`evidence/probe/main.go:157-224`) | jacaudi (2026-11-08 review, kept). It is gopls' precise "local" algorithm ("type-checker data structures for a single package plus variants … more precise as it tests function-local types too", `gopls@v0.22.0/internal/cache/methodsets/methodsets.go:9-13`), which gopls runs on the declaring package's variants, re-finding the declaration "based on (URI, offset)" (`gopls/internal/golang/implementation.go:244-266`); for other packages it uses its string "fingerprint" index, which misses function-local types, where fakes often live. Gate B1. Variants type-check the same source twice, so `types.Object` identity fails across them (gate verified: `Implements` across `p` and `p [p.test]` is false when a signature mentions `p.Item`). A signature-string comparison is wrong: `types.TypeString` keeps parameter names, prints aliases by name and `byte` apart from `uint8`; it reports 2/1/11 GS-43 hits, every one a fake with renamed parameters, against 0/0/0 with the probe's method (gate `d236/`) |
| D237 | CLI, output and exit status (go-standards §6) | A Cobra root command built by `newRootCmd()`, with one subcommand, `version` (personal Go standards §9.2; §4.2), `RunE`, `SilenceUsage: true`, output through `cmd.OutOrStdout()`/`cmd.ErrOrStderr()`, context from `cmd.Context()`, `Short`/`Long`/`Example` per §6.2. Flags are per-command and kebab-case: `--tags` (string slice), `--disable` (string slice), `--format text\|json\|sarif` (default `text`), and `--json` (bool), the §6.1 shorthand for `--format json` (both given and disagreeing is a usage error). **Text output** (stdout): one line per finding, `<path>:<line>:<col>: <rule>: <message> (tricorder-module)`, path relative to the working directory, sorted by path, line, column, rule; findings identical across variants printed once; each related location is printed on its own line below the finding, tab-indented, `\t<path>:<line>:<col>: <message>` (staticcheck's text form, `lintcmd/format.go:52-58`). Printed positions are `fset.Position` (adjusted by `//line`, as the plugin prints); keys are unadjusted (D236). **`--json`** (stdout, two-space indent): `{"message": "<n> findings", "findings": [{"path", "line", "column", "rule", "message", "related": [{"path", "line", "column", "message"}]}]}` (`related` omitted when empty); `findings` is `[]`, never `null`, when there are none; `path` in text and JSON is relative to the working directory (the e2e run sets the command's `Dir` to the copied module root, so its paths are module-relative), same order. **`--format sarif`** (stdout): one OASIS SARIF 2.1.0 log (`"version": "2.1.0"`, `"$schema"` the 2.1.0 schema URL) with one run whose `tool.driver` has `name` `tricorder-module`, `version` (the `versionvars` version), `informationUri` the repository URL, and `rules[]` with each registry rule's `id`, `shortDescription.text` (its `Doc` title) and `helpUri` (`…/RULES.md#tm-<rule>`, built from the name), plus `ignore`; `results[]` in the same order, each with `ruleId`, `level` `"warning"` (SARIF 2.1.0 §3.27.10: "a problem was found"; also the spec's default and staticcheck's), `message.text`, `suppressions: []` (SARIF distinguishes an empty array, "not suppressed", from absent; staticcheck emits it), `relatedLocations` from the finding's related information (D252), and one `physicalLocation` (`artifactLocation.uri` module-relative with `uriBaseId` `"%SRCROOT%"`, `region.startLine` and `startColumn`, the column converted from Go's 1-based byte column `col` to UTF-16 code units, `1 + len(utf16.Encode([]rune(line[:col-1])))` where `line` is the source line's bytes, with `runs[0].columnKind` `"utf16CodeUnits"`, which SARIF 2.1.0 §3.14.27 requires ("the run object SHALL contain a property named columnKind") and GitHub's SARIF example uses; the same conversion applies to related locations). Suppressed findings are not emitted. **Errors:** the root command always sets `SilenceUsage` and `SilenceErrors`; `main` prints every failure exactly once, as `tricorder-module: <error>` on stderr, or under `--json` or `--format json` as `{"message": "<error>"}` on stdout. Usage errors are one typed error, `usageError`, split as §4.2 states: the root command's `Args` returns it for any positional argument, `SetFlagErrorFunc` wraps pflag's parse errors (Cobra calls it only when flag parsing fails), and `PreRunE` returns it for values that parse but are wrong (an unknown `--disable` name, an unknown `--format`, `--json` with another `--format`). Findings return the sentinel `errFindings`, which `main` does not print (the findings already are). **Exit:** 0 no findings; 1 `errFindings` or a failure (load, type error, not in a module), **in every format, SARIF included**; 2 `usageError`. One function `exitCode(err error) int` holds the single `errors.Is`/`errors.As` switch (§6.3, `mainexit`) and is unit-tested | jacaudi (2026-11-08 review): SARIF now, exit 1 on findings in every format. Standards: GNU `sourcefile:lineno:column: message`; OASIS SARIF 2.1.0, the only version GitHub code scanning accepts; Go's 2 = usage (`flag.ExitOnError`). Five of six popular Go linters emit SARIF (staticcheck, golangci-lint, govulncheck, gosec, revive); staticcheck and govulncheck exit 0 under SARIF, golangci-lint and gosec exit 1 in every format, which jacaudi chose (a CI upload step uses `if: always()`). 1 for findings and type errors matches go vet, staticcheck and gosec (golangci-lint uses 3 for usage and runner failures); x/tools calls multi-code exits "reading tea-leaves" (`go/analysis/internal/checker/checker.go:88-91`). go-tricorder enforces §6, so its own CLI follows it. The text line is the plugin's shape (observed: `dirtest.go:1:1: pkgdocfile: … (tricorder)`). Gate S4; re-review N5 |
| D238 | Suppression | **`//tricorder:ignore <rule>[,<rule>] // <reason>`**, trailing on the reported line, or alone on the line directly above it. A directive with no reason, or naming an unknown rule, is itself a finding of rule `ignore`, which no directive suppresses. **An unused directive (one that suppresses no finding) is not reported**: every rule is module-wide, so whether a directive is used can change with GOOS or build tags. `ignore` is built into `modcheck`, not a `modrules.All()` entry and not a `TM-` table row, and **can never be disabled**: `--disable ignore` is a usage error like any unknown name, and RULES.md's Suppression paragraph documents the directive and its checks. Directives are parsed with `ast.ParseDirective` (Go 1.26; `Tool` `tricorder`, `Name` `ignore`, `Args` split at the first `//`), as `internal/dirident/dirident.go:15` already does. Directives in generated files are not read. `docs/proposed/go-standards.md` §8.5 gains the directive, showing the gofmt form for a directive after doc text (gofmt inserts a `//` line between them) | jacaudi (2026-11-08 review; after the second loop check, unused directives not reported): the `ignore` checks are never disable-able (staticcheck's model: its directive diagnostics always count, `lintcmd/cmd.go:721-723,739`), so every suppression carries a reason (go-standards §8.5). Go defines only the directive syntax ("Tools may define their own directive comments using the form `//toolname:directive arguments`", go.dev/doc/comment); required reasons are always-on in staticcheck and opt-in in nolintlint, revive and (since 2026) gosec; only staticcheck and nolintlint report unused directives. The second loop check (Opus `sr-go-engineer`) failed the earlier "unused directive" finding: with module-wide rules it depends on GOOS and tags, and with `ignore` never disable-able it would leave local and CI runs disagreeing with no escape. staticcheck never flags unused ignores for its one non-local check: "To avoid spurious 'useless ignore' warnings, just never flag U1000" (`lint.go:277-285`). golangci-lint's `//nolint` and exclusions never see a second binary (`pkg/lint/runner.go:82-124`). `//nolint:tricorder` would be reported by nolintlint as unused (`allow-unused` defaults to false, `linters_settings.go:127-131`) and an unknown `//nolint:` name warns on every run (`nolint_filter.go:97-105`). `//tricorder:ignore` is a go/ast directive (`//word:word`); the baseline reports nothing on it in five placements (verified 2026-11-08, `dirtest/`; gate `dirtest2/`). The `ignore` findings mirror nolintlint's `require-explanation` and its unknown-linter warning |
| D239 | Switching a rule off | `--disable <rule>[,<rule>]`; an unknown name is a usage error whose message lists the valid rules. Follow-up (roadmap, unscheduled): if per-repo disabling becomes common across the fleet, read tricorder's settings block (`linters.settings.custom.tricorder.settings`) and `run.build-tags` from the repo's existing `.golangci.yml`, not a new config file | jacaudi (2026-11-08 review, kept). Go-team commands use flags only (go vet `-NAME=false`); aggregators add a config file (golangci-lint, staticcheck.conf, revive). Parity with the plugin's `disable:` setting and `tricorder.Select`'s error (`TestSelectErrorListsValidRules`), which go-standards §8.5 promises per repo |
| D240 | GS-43 shape: rule `singleimpl` | Report an exported, non-generic interface with a non-empty method set and no type terms, declared in a non-test file, when exactly one implementation exists in the module. An implementation is a named, non-generic, non-interface, non-alias type, at any scope, for which D236 holds; structs that embed the interface count (pack Q8). **Test-like types count**: types declared in a `_test.go` file, in a generated file, or in a package whose name ends in `test` (the test-double package `testdouble` advises). **Not reported** when: there are zero implementations; the one implementation is test-like (production code then receives a type from outside the module, a dependency's `*http.Client`, which the consumer-side interface abstracts); or the implementation is declared in another package (not the interface's own) that imports the interface's package, directly or transitively, over the plain packages' imports (the interface breaks an import cycle). An implementation in the interface's own package is never skipped by this clause. **Reported in every package**; in an importable package (no `internal` path element and not `package main`) the message adds that removing the interface breaks modules that name it (pack Q1 (c)) | jacaudi (2026-11-08 review: fakes and mocks count; test-like sole implementation skipped; visible cycles only; libraries reported with the semver warning). No existing tool counts an interface's implementations (iface, ireturn, interfacebloat, gopls, staticcheck, go-critic, revive, GoLand checked); iface v1.5.3 reports exported interfaces but dropped its auto-fix (iface#60, #63). Pack Q1, Q2, Q8; builder check 1; gate S2. Personal Go standards §12 scopes the rule to the module; §8.4 calls a hand-written fake an implementation; CRC's own example puts the fake in `consumer_test.go`. Without test types the rule reports 3/1/15 consumer-side interfaces with fakes, the pattern §12 and CRC recommend; with them, 0/0/0, self 0. GB#interface-ownership-and-visibility lists "resolve circular dependency" as a reason to export: 2 of the pack's 14 cross-package cases. D135: the message names the API break |
| D241 | UP-74 shape: rule `localiface` | Report an exported interface (D240's kinds) that its own package references at least once, that no other package of the module references (production or test, the package's own external `_test` package included), that appears nowhere in its package's exported API, and for which `singleimpl`'s condition (D240) does not hold. The exported API is computed on types, conservatively: the signatures of exported package-level functions; the types of exported variables and constants; and, for **every** package-level named or alias type T in the package, exported or not (an exported alias of an unnamed struct, `type Opts = struct{ W Walker }`, included), the type of each of its exported fields (fields promoted through embedded fields included), the signature of every exported method in the method sets of T and *T (`types.NewMethodSet`, promoted methods included), the methods and embedded types of T when T is an exported interface, and the type-parameter constraints of exported generics. An unexported type counts because a client can reach its exported fields and methods through an exported constructor, variable or embedding (Go's `apidiff`: "even though `u1` and `u2` are unexported, their exported fields and methods are visible to clients, so they are part of the API"); counting every such type, rather than only the exposed ones, is the conservative choice staticcheck makes ("(2.1) exported methods" are used, `unused.go:62`) and D244 makes for methods. The interface is "in the exported API" when it occurs anywhere inside one of those types (as a parameter, result, field, element, key or type argument). Known miss: an interface that appears only in an exported method of an unexported type that no exported API ever reaches is not reported. In an importable package the message adds that unexporting breaks modules that name the interface | jacaudi (2026-11-08 review, kept; enabling iface `unexported` is an unscheduled follow-up that first measures its churn). The API definition failed the loop check (Opus, 2026-11-08): the earlier syntactic walk ("methods of unexported types are not API") missed an exported method promoted from an embedded unexported type, which another package calls without naming the interface (probe `/tmp/p6-loop/reach/`). Flow step 3: replaced by the standard, an exported type's API is its full method set (`cmd/api` walks `types.NewMethodSet(T)` and `*T`, `main_test.go:1005,1020`; staticcheck counts embedded fields with exported methods as used, `unused.go:96` "(6.4)"); re-verification by a different model in §11. The second loop check (Opus `sr-go-engineer`) failed that type-based walk too: it covered only exported types, missing `func New() impl` with `impl.Visit(w Walker)` called as `lib.New().Visit(w{})` (probe `/tmp/p6-sge-loop/expose/`). Flow step 3 again: Go's `apidiff` defines the API to include exposed unexported types (README 202-205); the design takes the conservative form, every package-level type's exported fields and methods, which matches staticcheck (2.1) and D244. GD and GB state the rule (2026-03-18); the std library keeps 126 top-level interfaces unexported against 196 exported (go1.27.3). Pack Q3 (b); gate B4f, S3. The naive reading reports 3/1/16, every one in an exported constructor's signature: unexporting those would leave callers unable to name a parameter type. An interface no code references is unused, not "used only internally": `up073.Store` is not reported (§6). The precedence keeps one line per interface (D176). 0/0/0, self 0 |
| D242 | Two rules, shared facts | GS-43 and UP-74 are separate rules, `singleimpl` and `localiface`, so each golden line and each `--disable` names its row. The facts both need are computed once in `modcheck`: `Implementations(iface)` (D236, D240's counting), `References(iface)` (by package) and `SingleImpl(iface)` (D240's whole reporting condition, §4.1). `localiface` defers to D240's condition only while `singleimpl` is enabled: `Module` carries the disabled set (`Module.Enabled(rule) bool`), so a repo that disables GS-43 still gets UP-74 on every interface. Interfaces iface `opaque` reports are not skipped | jacaudi (2026-11-08 review: the recommendation). Separate IDs are the norm (iface's five analyzers, staticcheck, revive). Gate S5; replaces the gate-1 draft's single `ifaceuse`. One rule ID per row makes the UP-74 evidence line provable (D45: a line without the rule "can't prove which rule fired"). Two consumers make the helpers DRY tier A. Skipping `opaque`'s lines would couple to another linter's internals (5dg pack Q10) |
| D243 | UP-21 module-wide shape: rule `modalias` | Renamed imports only (D207: a default name, an alias equal to the package's own name, `_` and `.` are not renames), in non-generated files (as `importalias`, `scope.Files`). Import specs that `importalias` reports (reports 1–3) are removed first: `importalias.Analyzer` is run on the analysed packages with `go/analysis/checker`, and its diagnostics' positions are the removed specs. If the remaining renames of one path use two or more aliases, every remaining spec of that path is reported, naming the other aliases; each other remaining spec is a related location (D252) | Flow step 1: GD#import-renaming "Try to be consistent by always using the same local name for the same imported package", GD#package-names counts renames ("If a given import is renamed in multiple files"); the report-every-site shape is `importalias` report 1's (D207). The central alias list (importas, Kubernetes `hack/.import-aliases`) is the community direction, parked until a module needs it. Pack Q4 (c); builder check 4; gate B4c, S6. It matches `importalias` report 1's wording and needs no tie rule. Removing reported specs follows D176. Because report 1 removes every within-package disagreement, what remains differs across packages only. Running the shipped analyzer instead of copying its allowances is DRY tier A. The input is `importalias`'s raw output, not what golangci-lint shows after `//nolint` and `disable:`: a spec suppressed for `importalias` is left out of the comparison too. 0/0/0 p, 1/0/0 t (stormglass `promclient` in `cmd/stormglass/main.go:33` vs `prom` in `internal/otel/promnames_test.go:11`), self 0 |
| D244 | UP-82 shape: rule `geninst` | Report a generic declared in a non-test file: a package-level function with type parameters, a generic type, or a method with its own type parameters (go1.27), when its own name is unexported or it is declared in a non-importable package (a method is judged by its own name, never its receiver's: an exported method of an unexported type is reachable from other modules through an exported constructor or embedding), and the module instantiates it with exactly one distinct type-argument list. Instantiations are `types.Info.Instances` over every analysed package and variant (inferred ones included), each attributed to its declaration by the D236 key of the instantiated object's origin (`Named.Origin().Obj()`, `Func.Origin()`); lists are compared as `types.TypeString` with the package-path qualifier. An instance whose arguments mention one of the declaration's **own** type parameters is ignored: for a function or method, its `Signature.TypeParams()`; for a type, its `TypeParams()` and the `RecvTypeParams()` of each of its methods (a receiver `Box[T]` and `Box[T]` in method bodies use the method's receiver type parameter, a different object). Own is decided by the D236 key of the type parameter's `Obj()`. If any other instance's arguments mention a type parameter (an instantiation inside another generic), the declaration is skipped. Zero instantiations is not reported. Exported generics in importable packages, exported generic methods included whatever their receiver, are not reported | Flow step 1: GD#generics. The receiver clause failed the loop check (Opus, 2026-11-08): another package instantiated `impl.Map`, an exported method of an unexported type, through `lib.New().Map[int]` (probe in `/tmp/p6-loop/`); flow step 3 replaced it with the standard of judging a method by its own name (staticcheck "(2.1) exported methods" are used, `unused.go:62`; unparam `ast.IsExported(fn.Name())`, `check.go:439`; gopls "A method is considered unused if it is unexported", `unusedfunc/doc.go:18`), re-verified by a different model (§11); no linter flags single-instantiation generics, and vet declined a related check (golang/go#50914). Pack Q5 (a); builder check 2; gate B4e, S1. GD#generics: "If there is only one type being instantiated in practice, start by making your code work on that type without using generics at all." Verified 2026-11-08 (`gm/`, go1.27.3, x/tools v0.50.0): `Instances` records a generic method's instantiation (`mapOne -> func(x int) int args=[int]`) and the receiver instance `Box[T]` with the receiver's `T`. Within the module the count is exact. 0/0/0, self 0 (stormglass's three generics have 2, 5 and 6) |
| D245 | Upstream evidence | `upstreamLines` (`e2e/e2e_test.go`, its only consumer) builds `./cmd/tricorder-module` on each call (`go build -o <t.TempDir()>/tricorder-module`, from the repo root), and runs it with `--json` in the copied upstream module only (expected exit 1, findings), adding each finding as `tricorder-module/<rule> <path>:<line>`. The nested `up124` module is not run: its test imports its own package (`up124_test.go:6`), so a `Tests: true` load fails with "import cycle not allowed in test" (loop check, 2026-11-08), and it carries no `tricorder-module` evidence. `./...` from the outer module excludes it, and the probe loaded the outer module with 0 errors. Fixture amendments in §6.1; golden lines in §6.2. The done criteria check the exact §6.2 lines, not only the count | Flow step 2: golden files, personal Go standards §8.1. Gate B3, B4a, S5. `TestUpstreamStatusMatchesEvidence` requires an ENFORCED row to have a golden line (UP-82 moves from NOT-STATIC). `go run` cannot be used: the command loads the module of its working directory, which is the fixture copy |
| D246 | Docs | **RULES.md:** a new section, "## tricorder-module rules", after "go-tricorder analyzers", with ID prefix `TM-`, anchors `tm-<rule>`, and a table between `<!-- BEGIN GENERATED: tm-table -->` and `<!-- END GENERATED: tm-table -->`. `TestRulesTableIsCurrent` (root `generated_test.go`) renders it from `modrules.All()` with the same `rewriteSection` and `-update` flag; the renderer `trTable` is generalized to take the ID prefix, the row-ID pattern (today `trRowID` hard-codes `tr-`), the "Enforced by" label (`tricorder` or `tricorder-module`) and the rules' names and titles. Generated cells: ID, Rule (the title of `Rule.Doc`), Enforced by (`tricorder-module <rule>`); hand cells: Source(s), Status, Phase. `TestDocTitlesAreOneSentence` covers `Rule.Doc` too. Also: the Columns prefix list gains `TM-`; the intro (line 4) mentions the command; the UP-82 sentence at lines 39–40 and the header's decision range (line 17: the Phase 5 range stays, and a Phase 6 link with D232–D252 is added) are updated; the Suppression paragraph gains the directive; NOT-STATIC means "no go/analysis pass or `tricorder-module` rule". **README:** a short section on the command and its directive; the Development paragraph also names `internal/modrules/<rule>` and `modrules.All()`, and the `-update` flag's help says it rewrites both generated tables. **`docs/proposed/go-standards.md` §8.5:** the command and its directive, and that go-tricorder's own `lint` task runs it (the fleet-wide wiring is fleet integration's, §2) | Flow step 2: engineering principles, DRY "Generate, don't hand-sync". Gate B2, m3. Single-source rule descriptions (`99243cc`). `Rule` has no URL field: nothing prints one (gate m1) |
| D247 | Running it | go-tricorder's `.taskfiles/go.yml` `lint` task gains a second command, `go run ./cmd/tricorder-module --tags integration,e2e`, after `bin/custom-gcl run`, so `task lint` (static checks) and `task ci` both run it. `gcl:build`'s `sources:` exclude `cmd/tricorder-module/**`, `internal/modcheck/**` and `internal/modrules/**` (the plugin imports none of them). A root test checks that the `--tags` value equals `config/golangci.yml`'s `run.build-tags`. A deviation from the github-actions-align template beside D25, adopted fleet-wide in fleet integration. **Consumers (the default fleet integration adopts):** `go run github.com/jacaudi/tricorder/cmd/tricorder-module@<version>` from the module root, pinned in the taskfile (`go help run`: it builds "without affecting the dependencies of the main module"); not `go get -tool` in the main `go.mod` | jacaudi (2026-11-08 review): `go run …@version` for consumers. Kubernetes runs in-repo checkers with `go run ./cmd/...` (`verify-import-aliases.sh:33`) and keeps external tools in a separate `hack/tools/go.mod`; golangci-lint warns that `tool` directives let "the dependencies of a tool … modify the dependencies of … your project"; staticcheck, govulncheck and deadcode document `@version` installs. Whether Renovate bumps a version in a taskfile `go run …@vX` line is checked in fleet integration. Gate m9, m10. Same tags so the command and the plugin judge the same files; the guard stops the hand-synced pair drifting. The excludes stop a modcheck-only edit from rebuilding custom-gcl over the network |
| D248 | Version | The local merge is tagged `v0.5.0`, signed and local; pushing needs jacaudi's word | Flow step 1: Go modules reference (go.dev/ref/mod#versions), "The minor version must be incremented and the patch version set to zero after a backwards compatible change, for example, after a new function is added"; personal Go standards §9.1. (SemVer item 7 covers only x > 0; at 0.y.z "Anything MAY change at any time".) The tag follows the final review and fix wave (§8) |
| D249 | Run contract | §9 | jacaudi (2026-11-08 loop check). The loop failed the signing clause against feature-workflow (`SKILL.md:318`: "`PLAN: PAUSED — signing` … never `-c commit.gpgsign=false`"); jacaudi re-confirmed his D231 fallback for Phase 6, with the re-sign always on the branch before the local merge, so `main` is never rewritten. Integration stays (a), a local merge (jacaudi, same day). The rest is the feature-workflow rule's run contract, adapted from the 5dg addendum's §9 |
| D250 | New dependency; **amends Phase 1 §4.4** | `github.com/spf13/cobra v1.10.2` and `github.com/spf13/pflag v1.0.10` become requires at the versions golangci-lint v2.14.0 requires (its `go.mod:126-127`); `go mod tidy` adds `github.com/inconshreveable/mousetrap v1.1.0 // indirect` (golangci-lint's own, `go.mod:201`). cobra is the one new direct require; pflag (`// indirect`, since nothing imports it directly; verified by `go mod tidy`, loop check 2026-11-08) and mousetrap are indirect. Steps: `go get github.com/spf13/cobra@v1.10.2 github.com/spf13/pflag@v1.0.10`, then `go mod tidy` (cobra v1.10.2's own `go.mod` asks only for pflag v1.0.9, so without the explicit `go get` tidy would pin v1.0.9; verified by the Fable re-check). §4.4's "exactly two direct requires" becomes three. `TestGoModPins` (`pins_test.go`) asserts exactly the three direct requires, with a constant `cobraVersion` beside `xtoolsVersion`; a golangci-lint bump updates them together (roadmap, Maintenance) | jacaudi (re-review N1). go-standards §6 requires Cobra. §4.4's reason is that a plugin's dependency versions silently override the host binary's, so they must never exceed the host's; golangci-lint's own versions meet it, and a consumer's `golangci-lint custom` build graph is unchanged under MVS. The count of two came from Phase 1's run contract (§12), which named the deps expected then |
| D251 | Test-double package notion | "A package whose name ends in `test`" is extracted from `analyzers/testdouble/testdouble.go:52` into `testident.IsDoublePackage(name string) bool`, used by `testdouble` and `modcheck` | Flow step 2: engineering principles, DRY tier A. Gate S2. DRY tier A: one definition of where test doubles live |
| D252 | Related locations | A finding may carry related locations, each a position and a short message, x/tools' `analysis.RelatedInformation` model. `singleimpl` adds the one implementation's declaration (`implementation adapter.Port`); `modalias` adds every other remaining spec of the path (`imported as texttemplate`) and names no files in its message. Output: **text**, one line per related location below the finding, `\t<path>:<line>:<col>: <message>` (the Go compiler's form, `x redeclared in this block` then `\t…: other declaration of x`, and staticcheck's); **JSON**, a `related` array of `{"path", "line", "column", "message"}`, the findings' own field shape (x/tools uses `posn`/`end`, staticcheck `location`; neither is a standard); **SARIF**, `relatedLocations` whose `location` objects each carry `id` (1, 2, … unique within the result, §3.28.2; 1-based as staticcheck numbers them, since id 0 is dropped by Go's usual `omitempty`, and a test checks every embedded link resolves) and `message.text`, and `result.message.text` references each one with a SARIF embedded link appended on its own line, `\n\t[<message>](<id>)` with `[`, `]` and `\` in the link text escaped with a backslash (§3.11.6), because GitHub code scanning and the VS Code SARIF viewer do not display `relatedLocations` (staticcheck does the same, `lintcmd/sarif.go:9-14,45-47`). Related locations never count as findings and are not matched by directives. The plugin's analyzers set no `Related` (golangci-lint would turn each into a separate issue, `pkg/goanalysis/runners.go:146-159` in v2.14.0) | Flow step 3, then re-verified from step 1 by a different model (**Fable**, 2026-11-08): **confirmed with corrections**, all applied here (the text form's citation, the JSON shape not being a standard, SARIF `id`s and embedded links, the golangci-lint counterexample). Gate S6's three-file cap had no standard behind it, so it was dropped. The standard: LSP 3.7.0 `DiagnosticRelatedInformation` ("e.g. when duplicating a symbol in a scope"), SARIF 2.1.0 §3.27.22 ("a location relevant to understanding the result"), x/tools `Diagnostic.Related` (`go/analysis/diagnostic.go:50-58`; gopls maps it to LSP, `gopls@v0.22.0/internal/cache/diagnostics.go:112`), gc's and clang's secondary-location lines |

## 4. The command

### 4.1 `internal/modcheck`

- **`Load(ctx context.Context, dir string, tags []string) (*Module, error)`**: D235. The error
  carries every package error, each as `path:line:col: message`.
- **`Module`** holds the main module's path and directory, the analysed packages (all variants),
  and the helpers more than one rule needs, each written once:
  - `Importable(pkg) bool`: no `internal` path element and not `package main`;
  - `Key(pos) string`: D236's declaration key;
  - `Implementations(iface) []*types.TypeName` and `References(iface) map[string]int`
    (package path → count, declaration excluded): D242;
  - `SingleImpl(iface) (impl *types.TypeName, ok bool)`: D240's whole reporting condition
    (exactly one implementation, not test-like, no visible-cycle skip), called by `singleimpl` to
    report and by `localiface` to defer (D242), so neither rule copies it or imports the other;
  - `TestLike(obj) bool`: D240's test-like test, using `scope.IsTestFilename(name string) bool`,
    the `_test.go` suffix test extracted from `scope.isTestFile` (`internal/scope/scope.go:34-36`,
    which then calls it; added in M0), and D251;
  - iteration over each declaration once across variants (first variant seen wins).
- **`Rule`**: `Name`, `Doc` (the first sentence is the RULES.md title, as for `Analyzer.Doc`),
  `Run func(*Module) []Finding`.
- **`Finding`**: `Pos token.Position`, `Rule`, `Message`, `Related []Related` (`Pos`, `Message`;
  D252).
- **`Report(m *Module, rules []Rule, disabled []string) ([]Finding, error)`** records the
  disabled set on `m` (read through `Module.Enabled`, D242), runs the enabled rules,
  applies directives (D238), adds `ignore` findings, sorts and dedups. Printing is also `modcheck`'s (D234): `Write(w io.Writer, m *Module, findings []Finding, format string) error` renders text, JSON or SARIF (D237, D252), so `main.go` stays wiring;
  the command only picks the format.
- Findings are never placed in a generated file. Generated code still counts as an
  implementation (test-like, D240), a reference and an instantiation. cgo files, which
  go/packages presents as generated, are therefore never reported in; the fleet bans cgo
  (RULES.md GS-36).

### 4.2 `cmd/tricorder-module`

`tricorder-module [--tags a,b] [--disable r1,r2] [--format text|json|sarif] [--json]` and
`tricorder-module version [--json]`. `main.go` is wiring only: `newRootCmd()` builds the Cobra
command, whose `Args` rejects any positional argument with `usageError` (D235) and whose `RunE`
calls `modcheck.Load`, `modcheck.Report` with `modrules.All()` and `modcheck.Write`;
`newVersionCmd()` is its one subcommand (`CompletionOptions.DisableDefaultCmd` is set so Cobra adds no `completion` command; Cobra's built-in `help` stays), has the same `Args` as the root so `version foo` is a usage error (Cobra's default `legacyArgs` would accept it, `args.go:30`), and prints the `versionvars` version, commit and date in
text or, with `--json`, as JSON (personal Go standards §9.2: "Every binary exposes a `version`
subcommand that prints these in both text and `--json` form"); `main` runs `ExecuteContext` and
maps the error to the D237 exit code. **Usage errors:** `SetFlagErrorFunc` wraps pflag's parse
errors in `usageError` (Cobra calls it only when flag parsing fails, `cobra@v1.10.2/command.go:919-922`);
the root command's `PreRunE` checks the values that parse fine but are wrong (an unknown
`--disable` name, an unknown `--format`, `--json` together with an explicitly set `--format` other than `json`, tested with `Flags().Changed("format")` because `--format` defaults to `text`) and
returns `usageError` itself. A flag error that pflag raises before it reaches `--json` (`--bogus --json`) is printed as text: a documented limit of parse order. It must pass go-tricorder's own rules for commands: `versionvars`,
`cmddoc`, `mainexit`, `cobravar`, `cobrarune`, `cobraout`, `cobractx`, `cobrahelp`,
`persistflag`, `flagname`.

### 4.3 Tests

- Each rule package tests against fixture modules under its own `testdata/`: a table of
  `file:line` and an **anchored** message regexp per expected finding, plus cases that must not
  report. Every reported clause and every skip in §5 has a case, and a mutation of each guard
  (removing it) must fail a test (lean-run lesson, 5dg-a). Required cases beyond §5's lists:
  `singleimpl` with one production type plus a fake (not reported), a fake only (not reported),
  a fake in a `<pkg>test` package only (not reported), a generated mock only (not reported), one
  production type in another package that does not import the interface's package (reported),
  an implementation in another package that imports the interface's package (not reported), an
  implementation in the interface's own package (reported); `localiface` on an interface with
  one implementation, with `singleimpl` enabled (not reported) and disabled (reported);
  `geninst` on a generic type with a method and on a recursive generic function, each with one
  outside instantiation (reported), on a generic method instantiated once (reported), and on a
  generic instantiated only from inside another generic (skipped).
- `modcheck` tests: D236's key across `p`/`p [p.test]`; `Implementations` for the four signature
  shapes the gate measured (named vs unnamed parameters and results, `interface{}` vs `any`,
  `byte` vs `uint8`, a promoted method with named results), each counted; across variants with a
  method whose signature mentions a type of `p`, for an in-package fake and an external-test
  fake; every D238 directive form (trailing, line above, several rules, missing reason, unknown
  rule, an unused directive (never reported), for a disabled rule, in a generated file); output order and dedup; related
  locations in each format (text tab-indented lines, JSON `related`, SARIF `relatedLocations` with `id`s and their embedded links in `message.text`) and
  SARIF `level` `"warning"` with `suppressions: []`; the SARIF column conversion on a line whose prefix holds a 2-byte (`é`) and a 4-byte (`𝄞`) UTF-8 character, so the byte, code-point and UTF-16 answers all differ.
- `cmd/tricorder-module` tests (through `newRootCmd()` with `SetOut`/`SetErr`/`SetArgs`, plus
  `exitCode` directly): the error and exit code for findings, a failure and each usage error;
  `--json` and `--format json` shape for findings and for a failure, and a flag error with `--json` printed once; `--format sarif`: the SARIF required fields (`version`, `runs[0].tool.driver.name`, `rules[].id`, each result's `ruleId`, `message.text` and location) and exit 1 with findings; `--json` with `--format text` (usage error);
  `--disable` of each rule, `--disable ignore` and an unknown `--disable` name (usage errors listing the valid rules),
  an argument, an unknown flag, a type error, a directory outside any module.

## 5. Rules

Message form is D172: `"<what is wrong>; <what to do> (<source>)"`. Type names in messages are
qualified by package name when they live in another package (`adapter.Port`). Each rule's `Doc`
carries its clauses, exemptions and known false positives (D153), as an analyzer's does.

### 5.1 `singleimpl` (GS-43)

- D240, at the interface's name:
  - non-importable package: `exported interface Port has one implementation in the module, adapter.Port; use the concrete type and add the interface when a second implementation appears (personal Go standards §12)`
  - importable package: `exported interface Port has one implementation in the module, adapter.Port; use the concrete type and add the interface when a second implementation appears, unless other modules use it: removing it is a breaking change for modules that name it (personal Go standards §12)`
  - Related information (D252): the one implementation's declaration, `implementation adapter.Port`.
- **Not reported:** generic, constraint (type terms) and empty interfaces; interfaces declared in
  `_test.go` files; zero implementations; a test-like sole implementation; a sole implementation
  whose package imports the interface's package.
- **Known false positives (D153):** an interface that is the product other modules implement
  (GB#interface-ownership-and-visibility); one in-module production implementation that
  production code also satisfies with another module's type (finding those conversions needs an
  assignability walk over every expression, not justified at 0/0/0); a generic type that
  implements the interface is not counted, so one non-generic plus one generic implementation
  reads as one; Google's own "avoiding circular dependencies" example (GB, `plugin.Configurer`
  implemented by `plugin.localConfig` in the same package), whose cycle is hypothetical and not
  visible in code. Suppress with `//tricorder:ignore singleimpl // <why>`.
- **Not enforced (stated in the Doc):** GD's "Do not wrap RPC clients in new manual interfaces
  just for the sake of abstraction or testing": a test-like sole implementation is skipped
  (D240), and intent is not visible.
- **Known misses:** a production type in a package whose name merely ends in `test` (`latest`,
  `fastest`) is test-like (D251's single definition); a generated production type that is the
  sole implementation (an sqlc `*Queries`) is test-like, so the interface is not reported. An implementor-side interface whose only production type sits beside it, plus a generated mock (Go Code Review Comments' "DO NOT DO IT" case), is not reported, because the mock counts (D240); that case belongs to GS-40 (unscheduled). An interface kept in a standalone package of its own (a GB pattern) is judged by that package's imports, not its consumers', so the visible-cycle skip can miss it.
- **Churn:** 0/0/0, self 0 (pack Q2; gate `d236/` with the probe's method).

### 5.2 `localiface` (UP-74)

- D241, at the interface's name:
  - non-importable package: `exported interface Walker is used only inside package up074; unexport it (Google style: interfaces)`
  - importable package: `exported interface Walker is used only inside package up074; unexport it unless other modules use it: unexporting breaks modules that name it (Google style: interfaces)`
- **Not reported:** D240's excluded kinds; interfaces with no reference at all; interfaces in the
  exported API; interfaces `singleimpl`'s condition covers.
- **Known false positives (D153):** an exported interface that other modules name (an
  importable package's "used only internally" cannot see them). Suppress with
  `//tricorder:ignore localiface // <why>`.
- **Churn:** 0/0/0, self 0 (pack Q3).

### 5.3 `modalias` (UP-21, module-wide)

- D243, at each remaining import spec:
  `"text/template" is imported as ttemplate here and as texttemplate elsewhere in the module; use one name (Google style: import renaming)`
  (several other aliases are sorted and joined with ", " and a final " and "). The message names
  no files: each other remaining spec of the path is a related location (D252), `imported as
  texttemplate`, so the length of the message does not grow with the module.
- **Not reported:** default names; generated files; specs `importalias` reports; paths renamed
  one way everywhere.
- **Known false positives (D153):** a file where the other alias is already taken (by another
  import or a declaration), so "use one name" cannot be followed there.
- **Known misses:** specs `importalias` reports are removed before comparing, from its raw output; in a repo that disables `importalias` in the plugin (or suppresses it on a line), those specs are reported by neither rule.
- **Churn:** 0/0/0 p, 1/0/0 t, self 0. The stormglass pair `promclient`/`prom` is a true
  positive under GD's "the same local name should be used wherever possible".

### 5.4 `geninst` (UP-82)

- D244, at the declaration's name:
  `generic func last is instantiated only with string in the module; write it for string and add type parameters when a second type appears (Google style: generics)`
  (`generic type Box …`, `generic method S.mapOne …`; several type arguments read `[int, string]`).
- **Not reported:** exported generics in importable packages (every exported generic method there,
  whatever its receiver type, included: a method is judged by its own name, D244); generics declared in test files; zero instantiations; a declaration
  instantiated through another generic's type parameter.
- **Known false positives (D153):** two function-local types with the same name in one package
  print alike, so two instantiations can read as one.
- **Known misses:** a nested module (its own `go.mod`) inside an `internal/` tree can instantiate
  the generic unseen, since only the main module is loaded (D235).
- **Counting:** a multi-parameter type-argument list counts as one shape (`[int, string]` once).
- **Tests:** generic-method cases live in their own testdata module declaring `go 1.27`; go-tricorder's
  own `go.mod` is `go 1.26.0`, where a generic method does not compile ("generic method requires
  go1.27 or later", golang/go#77273, accepted 2026-02-25).
- **Churn:** 0/0/0, self 0.

## 6. Upstream evidence

### 6.1 Fixture amendments (M3 and M6)

- **`up074/up074.go`** (M3): append exactly this after line 39, so `Walker` has two
  implementations and GS-43 never takes `Walker`'s line from UP-74 (D242). Lines 1–39 are
  unchanged, so `interfacebloat up074/up074.go:5` does not move:

  ```go

  type printer struct {
  	out []string
  }

  func (p *printer) Walk(node string) { p.out = append(p.out, "visit "+node) }

  // Printed returns nodes in visit order, prefixed for display.
  func Printed(nodes []string) []string {
  	p := &printer{}
  	visit(p, nodes)
  	return p.out
  }
  ```
- **`up021/xa/xa.go`, `up021/xb/xb.go`** (M6, new): each a package with a doc comment that
  imports `html/template` by default and `text/template` renamed, `ttemplate` in `xa` and
  `texttemplate` in `xb` (both allowed by D215 (1)), and uses both in one exported function.
- **Any line another linter or tricorder rule reports on amended or new fixture code is a defect
  of the fixture, not a golden line**: the builder adjusts the fixture code (never the evidence
  lines) until only the §6.2 lines are added, and verifies it by run.

### 6.2 Golden lines

Measured by the evidence probe on the current fixtures (`out/upstream-fixtures.probe.txt`) and
re-checked by design gate 1:

| Task | Line | Why |
|---|---|---|
| M3 | `tricorder-module/singleimpl up007/up007.go:5` | incidental GS-43: `Reading`'s only implementation is `up075.Log` (UP-75 is DECLINED; the line lives in up007's directory, whose row is ENFORCED) |
| M3 | `tricorder-module/singleimpl up053/up053.go:7` | incidental GS-43: `Context`, one implementation |
| M3 | `tricorder-module/singleimpl up073/up073.go:18` | incidental GS-43: `Cache`, one implementation |
| M4 | `tricorder-module/localiface up074/up074.go:15` | UP-74 evidence |
| M5 | `tricorder-module/geninst up082/up082.go:4` | UP-82 evidence |
| M6 | `tricorder-module/modalias up021/xa/xa.go:<n>` and `…/xb/xb.go:<n>` | UP-21 module-wide evidence (`<n>`: the renamed spec's line) |

`wc -l e2e/testdata/upstream/expected.txt` goes from 314 to 317 (M3), 318 (M4), 319 (M5) and
321 (M6). `up073.Store` (two implementations, no references) and `up074.Repo` (no implementation,
in `Count`'s signature) are not reported. A different set is a defect to explain in the task
report, never a count to accept.

## 7. RULES.md

Cells are written as RULES.md writes them, with backticks around linter and rule names:

- GS-43 → `ENFORCED | P6`, Enforced by: ``tricorder-module `singleimpl` ``.
- UP-74 → `ENFORCED | P6`, Enforced by: ``interfacebloat; tricorder-module `localiface` ``.
- UP-21 → `ENFORCED | P6`, Enforced by: ``revive `import-alias-naming`; importas (`pb` alias); tricorder `importalias`; tricorder-module `modalias` ``.
- UP-82 → `ENFORCED | P6`, Enforced by: ``tricorder-module `geninst` — exported generics in importable packages are not static (other modules may instantiate them)``.
- Each `TM-` row's hand cells follow the TR pattern: Source(s) is the source, the decisions and
  this design's section (for example `personal Go standards §12; D240, D242; Phase 6 design
  §5.1`); Status `ENFORCED`; Phase `P6`.
- D246's section, prefix list, intro, UP-82 sentence, header range, Suppression paragraph and
  NOT-STATIC wording.

## 8. Tasks, docs and done criteria

Branch `feat/go-tricorder-phase6`. Each task is one commit with `task ci` green (D73). A rule task
writes its package, registers it in `modrules.All()`, adds its RULES.md `TM-` row and its row
cells (§7), its golden lines (§6.2) and its self fixes.

Each task is self-contained: it leaves `task ci` green and adds one reviewable concern (Google
eng-practices, small CLs: "just one part of a feature").

- **M0** `testident.IsDoublePackage` (D251) and `scope.IsTestFilename` (§4.1), each with its
  unit test, and `testdouble` and `scope.isTestFile` calling them. `Kind: rewrite` for
  `analyzers/testdouble/testdouble.go` and `internal/scope/scope.go` (each gains an exported
  function with tests, so no A/B). No golden or RULES.md change.
- **M1** `internal/modcheck` (§4.1): `Load`, `Module` and its helpers, `Rule`, `Finding`,
  `Report`, the `ignore` directive checks (D238) and `Write` for text, JSON and SARIF (D237,
  D252), each tested against fixture modules under `internal/modcheck/testdata/`. No rule yet.
- **M2** `internal/modrules` with an empty `All()`; `cmd/tricorder-module` (§4.2) with the
  `version` subcommand; cobra (D250; `Kind: rewrite` for `pins_test.go`); the `lint` task,
  `gcl:build` excludes and the tags guard (D247; `Kind: rewrite` for `.taskfiles/go.yml`). The
  command runs clean on go-tricorder.
- **M3** `singleimpl` (§5.1); the generated `tm-table` section and the generalized `trTable`
  (D246; `Kind: rewrite` for `generated_test.go`); the e2e wiring (D245; `Kind: rewrite` for
  `e2e/e2e_test.go`); the `up074` amendment (§6.1); M3's golden lines; GS-43 cells.
- **M4** `localiface` (§5.2); golden line; UP-74 cells.
- **M5** `geninst` (§5.4); golden line; UP-82 cells.
- **M6** `modalias` (§5.3); `up021/xa`, `up021/xb`; golden lines; UP-21 cells.
- **M7** closing: README section, `docs/proposed/go-standards.md` §8.5, RULES.md prose (D246),
  roadmap (Phase 6 done, link to this design); README and `config/custom-gcl.yml` drop the stale "`v0.1.0` … No release is tagged yet" text (tags `v0.1.0`–`v0.4.0` exist; the consumer `version:` line names the current release).

After M7: the Fable whole-branch review, its one fix wave and scoped re-review, then the local
merge and the signed tag `v0.5.0` on the merged result (D248).

**Done criteria:** `task ci` green on the merged result; `go test -tags e2e -count=1 ./e2e` passes
three times; `e2e/testdata/upstream/expected.txt` has 321 lines and contains every §6.2 line;
§1's exit grep prints 0; `bin/custom-gcl config verify -c config/golangci.yml` and
`task floor:check` pass; self-lint 0; `go run ./cmd/tricorder-module --tags integration,e2e` exits
0.

## 9. Run contract (D249)

- **Integration:** (a) merge locally into `main` when green, remove the worktree, tag `v0.5.0`
  (D248).
- **Base branch:** `main`.
- **Remote / forge:** `origin` is `git@github.com:jacaudi/tricorder.git`, owned by jacaudi.
  The run never pushes and opens no PR; pushing `main` and the tag waits for jacaudi's word.
- **Direct push to base branch:** never.
- **Branch / worktree:** `feat/go-tricorder-phase6` at `.worktrees/feat/go-tricorder-phase6` in
  the main checkout; when the harness confines the session to its own linked worktree (as in 5dg-b, ledger line 8), the branch is created there instead, and "remove the worktree" applies only to a worktree the run created.
- **Sanctioned test command:** `task ci`. **Environment:** host toolchain; no `.devcontainer/`.
  Run `task go:gcl:build --force` before `task ci` when plugin code changed.
- **New dependencies:** cobra v1.10.2 as a direct require, and pflag v1.0.10 and mousetrap
  v1.1.0 as `go mod tidy`'s indirect requires, only (D250); nothing else.
- **Outside the worktree:** read-only `git archive` copies of the D58 corpora at
  `aef62c4`/`b06d236`/`0d476ac`; `~/.config/reference/` and `~/.claude/` are never written;
  nothing is filed upstream.
- **Commit signing (jacaudi, D231, re-confirmed for Phase 6 over feature-workflow's pause):** if the signing agent signing fails, commit unsigned (`-c commit.gpgsign=false`)
  and re-sign the branch with `git rebase --exec "git commit --amend --no-edit -S" main` (the base named explicitly: a bare `rebase --exec` fails on a branch without tracking information) before the local
  merge, testing the signer first with `git commit-tree -S -m t HEAD^{tree}` and checking each commit with `git cat-file commit <sha> | grep -c '^gpgsig'` (= 1); if signing still
  fails at merge time, stop with `PLAN: PAUSED — signing` and leave the branch unmerged (feature-workflow's pause, at the one point it protects `main`; 5dg-b's unsigned merge forced a later rewrite of `main`). The re-sign happens only on the feature branch before the merge; `main` is never rewritten. Ledger commit ranges are re-read after the re-sign. The tag is signed; an unsigned tag waits
  for jacaudi.
- **Process (D233, jacaudi):**
  - **Worker:** `sr-go-engineer` on Sonnet, with the `ponytail:ponytail` and
    `superpowers:test-driven-development` skills loaded (named in every brief); TDD with
    failing-test-first evidence in each report.
  - **After each worker:** one Opus review that checks the commit against this design (spec
    compliance, rule text quoted, never paraphrased) and does an adversarial code review of the
    diff; findings get up to five fix rounds (1–3 resume the worker, 4–5 a fresh worker on Opus),
    then the controller rules.
  - **Final:** a Fable `sr-eng-review` whole-branch review before integration, then one fix wave
    and one scoped re-review.
  - SDD's workspace scripts are not used (they need a `PLAN_FILE`; no plan exists under D204): the controller keeps the ledger by hand, as 5dg-b ruled (its ledger line 9).
  - No subagent calls the critical-thinking MCP tool.
- **Boundaries:** 8 h wall clock; dispatch cap 6 × tasks + 6 + A/B files; 2 h without a task
  completing.
- **Precondition:** this design, the evidence pack, `docs/research/2026-11-08-decision-flow.svg` and the roadmap pointer are committed on
  `main` before the branch forks.

## 10. Open questions and unverified claims

- D236's cross-variant method is the probe's, measured on the corpora; a test fake in a variant
  whose closure lacks the interface's package falls back to the plain interface and may be
  missed. M1's `modcheck` tests settle the cases in §4.3.
- UP-74, UP-21 and UP-82 churn under the final algorithms is the probe's approximation; only
  GS-43 was re-measured by the gate. The one UP-21 residual was confirmed by a real `importalias`
  run (pack Q4).
- Code in other modules (implementations, references, instantiations) is out of reach by
  construction; the known false positives in §5 cover it.
- The consumer install path (D247) is read from `go help run` and `go help get` on go1.27.3,
  not tried in a consumer repo.
- Spike runs 2–4 (warm cache, sibling edit, subset load) were not re-run by the gate; D232 is
  settled on the source reading plus run 1.

## 11. Review findings and their fixes

| Finding | Fix |
|---|---|
| Builder check 1: a dependency type plus one fake reported as one implementation | D240 test-like skip; §5.1 known false positive for the mixed case |
| Builder check 2: `geninst` blinded by self-references | D244 own type parameters |
| Builder check 3: exit grep contradicts the Phase column | §1 |
| Builder check 4: subset loads; `modalias` input | D235 whole module, no arguments; D243 raw `importalias` input |
| Gate B1: signature-string "implements" wrong (2/1/11) | D236 probe method; §4.3 four shapes |
| Gate B2: registry in `main` cannot feed the RULES.md test | D234 `modrules.All()`; D246 `TM-` section |
| Gate B3: M1 golden prediction missed `up074:15` | `up074` amendment moved into the GS-43 task (now M3); §6.2 per task |
| Gate B4a–g: executability gaps | D245 (binary, exits, `--json`); D238 (disabled rules, `ignore`); D243 (generated files); §6.1 verbatim code and the fixture-defect rule; D244 (own type parameters); D241 (API walk); D235 (module root) |
| Gate S1: generic methods exist in go1.27 | D244 counts them (verified `gm/`) |
| Gate S2: GS-43 false-positive classes | D240 test-like (`<pkg>test`, generated), import-cycle skip; D251; §5.1 generic implementations |
| Gate S3: UP-74 message ignores the API break | D241; §5.2 importable message |
| Gate S4: CLI drifts from go-standards §6 | D237 Cobra, kebab-case, `--json`, §6.3 exits; D250 |
| Gate S5: one rule ID cannot prove UP-74 | D242 two rules; done criteria check exact lines |
| Gate S6: no known false positives; unbounded file list | §5.3, §5.4; the three-file cap was later dropped for related locations (D252, review flow step 3) |
| Gate m1 `Rule.URL` unused; `Implements` single consumer | URL dropped; `Implementations` has two consumers (D242) |
| Gate m2 `TestFile` duplicates `scope` | §4.1 uses `scope`'s test |
| Gate m3 stale RULES.md text; ellipsis in §7 | D246; §7 cells written in full |
| Gate m4 header counts | Status line |
| Gate m5 iface `unexported` not enabled | D241 rationale reworded |
| Gate m6 "implement it … breaks their imports" | §5.1 "modules that name it" |
| Gate m7 gofmt form of the directive | D238 |
| Gate m8 unknown `--disable` lists rules | D239 |
| Gate m9 tags hand-synced; `task lint` misses the command | D247 tags guard; the command runs in `lint` |
| Gate m10 self-lint rules; custom-gcl rebuilds | §4.2 rule list; D247 excludes |
| Gate m11 cgo and `//line` | §4.1 cgo note; D236 `PositionFor(pos, false)` |
| Gate m12 up007 depends on up075 | §6.2 note |
| Re-review N1: Cobra breaks `TestGoModPins` and §4.4 | D250, jacaudi: §4.4 amended to three direct requires (cobra direct; pflag and mousetrap indirect, loop check); M2 edits `pins_test.go` |
| Re-review N2: where `ignore` lives | D238: built into `modcheck`, never disable-able (jacaudi, review stop 2), no `TM-` row |
| Re-review N3: disabling `singleimpl` hides UP-74 | D242: defer only while `singleimpl` is enabled (`Module.Enabled`); §4.3 case |
| Re-review N4: the cycle skip could swallow same-package implementations | D240 "another package (not the interface's own)"; §4.3 case |
| Re-review N5: Cobra exit mapping | D237: `usageError` via `Args` and `SetFlagErrorFunc`, `errFindings` not printed, `SilenceErrors` always, `exitCode` tested |
| Re-review N6: task count; M1 overloaded | §8 M0 carries the extraction; the run is eight tasks, M0–M7, after the loop check split M1 |
| Re-review minors 1–7 | D245 build per call; D243/§5.3 wording (superseded by D252); D241 "exported methods"; §7 backticks and `TM-` cells; §5.1 known misses; §4.3 `exitCode`; D237 printed positions |
| Loop check (Opus `sr-eng-review`, 2026-11-08) D241: syntactic API walk missed promoted methods | D241 type-based API (`types.NewMethodSet`); Fable re-check PASS |
| Loop check D244: "receiver type is unexported" clause | D244 judges a method by its own name; Fable re-check PASS |
| Loop check D237: SARIF without `columnKind`; no `version` subcommand | D237 `columnKind` `utf16CodeUnits` with conversion; §4.2 `version` (personal Go standards §9.2); Fable re-check PASS |
| Loop check D250: pflag is indirect | three direct requires, explicit `go get` of pflag v1.0.10; Fable re-check PASS |
| Loop check D245: nested `up124` cannot load | not run (D245); Fable re-check PASS |
| Loop check D233, D249: contrary to feature-workflow | jacaudi: lean process with the named review roles (D233); D231 signing fallback re-confirmed, local merge kept (D249) |
| Loop check minors (citations, §4.1 printing, usage-error split, tag timing, M-split, SARIF ids/escaping, tags-dependent unused directive) | applied; Fable re-check PASS, its five text defects fixed |

## 12. Amendments made during the run (2026-11-08 to 2026-11-09)

The run's controller ruled these against the spec; each is in the run ledger with its reason. The
code is authoritative where the text above differs. §1–§11 are unchanged.

- **§4.1 `Write`:** it takes the tool version as a fifth parameter,
  `Write(w, m, findings, format, version)`. D237 puts the `versionvars` version in the SARIF
  `tool.driver`, and that variable lives in package `main`, which `modcheck` cannot import.
- **§4.1 `Report` and `CheckDisabled`:** `Report` records every rule it is given on `Module`,
  disabled ones included, which SARIF's `rules[]` needs (D237: each registry rule's `id`; a run
  with `--disable geninst --format sarif` still lists `geninst`). The unknown-`--disable` check
  is one exported function, `modcheck.CheckDisabled(rules, disabled) error`, used by `Report` and
  by the command's `PreRunE`, so the error and its list of valid rules have one definition
  (D239).
- **D238 `ignore` messages:** the design names the findings but gives no text. They read
  `directive has no reason; write //tricorder:ignore <rule> // <why> (personal Go standards §8.5)`,
  `directive names no rule; write //tricorder:ignore <rule> // <why> (personal Go standards §8.5)`
  and `directive names unknown rule "<name>"; use one of: <rules> (personal Go standards §8.5)`.
  A directive with any problem suppresses nothing, as in staticcheck, where a malformed directive
  does not suppress.
- **§4.1 generated files:** `Report` drops every finding in a generated file, including a finding
  whose `//line`-adjusted position falls in one and cgo files, which go/packages presents as
  generated. SARIF never fails on a position: it omits `startColumn` when the column is below 1 and
  falls back to the byte column when the source line cannot be read.
- **D241 `References`:** a use inside the interface's own type declaration is not a reference
  ("An interface no code references is unused").
- **D241 API walk:** for a named type that is neither a struct nor an interface the walk includes
  its underlying type (`type Middleware func(W) W`, `type Walkers []W`), and it includes the type
  of every embedded field, exported or not, so type arguments of an unexported generic embedded
  type are walked. The target interface's own declaration does not put it in the API (`type Self
  interface{ Next() Self }` would otherwise never be reported); any real exposure is found by the
  other paths. Both additions are D241's own text ("anywhere inside one of those types", "fields
  promoted through embedded fields included").
- **D244 own type parameters:** an instance is ignored only when it is the identity instance:
  every argument `i` is the declaration's own type parameter with `Index() == i` (`Box[T]` in
  `Box`'s methods, `f[T]` in an in-order recursion). Any other instance that mentions a type
  parameter (an own one in another order, as `Pair[V, K]` inside `Pair`'s `Swap`, a mix of own and
  other, or another generic's) makes the declaration skipped. Otherwise `geninst` would report one
  list whose advice does not compile, against D135. The cost: a generic used only as `Pair[V, K]`
  inside itself plus one outside list is not reported.
- **Shared helpers (DRY tier A, D242):** `modcheck.Title` (the `Doc` title algorithm, used by
  `Rule` and the root `generated_test.go`), `modcheck.EncodeJSON` (one JSON encoder for `Write`, the
  command's error output and `version --json`), `modcheck.Formats` (the format list `PreRunE`
  validates against), `Module.ExportedInterface` (D240's interface kinds, used by `singleimpl` and
  `localiface`), `Module.InTestFile`, and `Children` and `Constraints` in `modcheck/typewalk.go`
  (the type walk, from `localiface`, which `geninst` also needs).
- **D243 rename test:** the D207 "is a rename" test is one helper, `objident.ImportName` and
  `objident.Renamed`, extracted from `importalias` and called by it and by `modalias`. It touches
  plugin code, so the plugin is rebuilt in that commit.
- **D243 invariant:** an error from `checker.Analyze`, or from an `importalias` action, after a
  successful `Load` is a broken invariant. `checker.Analyze` fails only when `analysis.Validate`
  rejects the analyzers (x/tools v0.50.0 `checker.go:152-153`), and `importalias.Analyzer` is valid
  (no `Requires`, no facts); an action fails only if the analyzer's `run` returns an error, which
  `importalias`'s never does, and `Load` type-checked every package. `modalias` panics, naming the
  error and D243, rather than dropping it; `Rule.Run` keeps the signature `func(*Module) []Finding`
  (§4.1). No test reaches the panic.
- **§5.1–§5.4 build configuration (known false positives and misses):** the command loads the
  files the build configuration selects (`--tags`, GOOS/GOARCH). An implementation, a reference
  or an instantiation in an excluded file is never seen, so each rule can report what the
  excluded file would have satisfied (`singleimpl`, `localiface`, `geninst`) or miss what it
  would have shown (`modalias`). The fix is to pass the repo's `run.build-tags`; README and the
  RULES.md `tricorder-module` intro say so.
- **§5.4 `geninst` Doc fill-ins:** a generic alias is not judged; two instantiations
  whose type-argument lists differ only by an alias name count as two lists; an instantiation
  with a function-local type declared in a generic function's body counts as open, so the
  declaration is skipped. A method declared on an alias of a pointer type (`type P = *S`) is
  named by its base type (`generic method S.PP`).
- **§5.1 `singleimpl` naming:** the implementation is named as declared, so a function-local
  type in another package reads `pkg.name`, which no code can refer to; the Doc says to move it to
  package level before using the name.
- **D240 visibility skip (amends §5.1):** `SingleImpl` also skips a sole implementation in a
  package the interface's package cannot import: `package main`, or an internal package whose
  parent the interface's package is not under (cmd/go's `findInternal` takes the final `internal`
  element: an import of a path with parent P is allowed only from P or a path under `P/`). The
  advice to use the concrete type could not be followed there, so D135 (advice never changes
  behaviour) rules, as it does for the cycle skip. The probe: `internal/core.Port`, implemented
  only by `cmd/tool/internal/adapter.Impl` and wired by `cmd/tool`. The adapter does not import
  core, so the cycle skip does not fire. An implementation in the interface's own package is never
  skipped, `package main` included. One helper, `Module.CanImport(from, to)`, holds the rule, and
  `Importable` shares its `internalParent` helper.
- **§5.3 `modalias` known miss:** the removal of the specs `importalias` reports is the union over
  a package and its test variant (D243 "run on the analysed packages"). A rename that only the
  plain package judges unneeded, because the one declaration that justifies it is in a `_test.go`
  file, is removed too, though golangci-lint, which keeps only the test variant, does not report
  it, so a disagreement with another package's alias can go unreported.
- **D248 version:** the current release named by `config/custom-gcl.yml` and the README is
  `v0.5.0`, the tag the run puts on the merged result that contains those files; the template
  names an unpublished tag until jacaudi pushes it.
