# go-tricorder: Design

**Date:** 2026-09-27
**Status:** Approved design, Phase 1 scope
**Module:** `github.com/jacaudi/tricorder`
**Roadmap (all phases):** [`docs/roadmap.md`](../../roadmap.md)

## 1. Goal

Codify personal Go standards, modern-Go idioms, and the upstream idiomatic-Go canon into one lint
setup that fails CI when code drifts from them.

Inputs, in precedence order:

1. `~/.config/reference/go-standards.md`: personal Go standards (§1–§17 plus appendices).
2. `~/.config/reference/modern-go-guidelines.md`: version-specific idioms.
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

## 2. Non-goals

- Reimplementing rules that a maintained linter already enforces. Those are switched on in the
  baseline config instead (DRY).
- A standalone binary or `go vet -vettool` entrypoint. The user chose golangci-lint only. The
  analyzers are plain `*analysis.Analyzer` values, so a `multichecker` main can be added later
  in about 10 lines.
- Repo-structure checks (layout, taskfile contract, README, cgo, vendor, tidy, govulncheck). These are
  outside go/analysis and are a separate sub-project on the roadmap.
- Auto-fixes for contested idioms (§6.9 and §6.10).

## 3. Decisions log

| # | Decision | Chosen | Why |
|---|---|---|---|
| D1 | Delivery | golangci-lint module plugin plus baseline config | Standards §8.5 make golangci-lint the linter everywhere |
| D2 | Stack/library rules (Cobra, slog, depguard bans) | Always on | User choice. Projects can still switch a rule off with the plugin's `disable` setting or in their own `.golangci.yml` |
| D3 | Architecture | A: baseline config for existing linters, plus a plugin for the gaps only, plus `RULES.md` | B (everything custom) duplicates about 60 maintained rules. C (ruleguard) can't version-gate under golangci-lint (verified) and its upstream is dormant |
| D4 | Delivery shape | Phased; the whole roadmap is committed for future sessions | Too large for a single plan |
| D5 | Precedence | personal Go standards, then Go team, then Google, then Uber | Your standards are the authority; upstream fills gaps |
| D6 | Inter-source conflicts | See §5 | Approved |
| D7 | `b.Loop` / `fmt.Appendf` | Reported and failing, worded as suggestions, **with no auto-fix** | Upstream disabled both rewrites: golang/go#74967 (StopTimer breakage, benchmark skew) and golang/go#77581 (a better fix is usually `fmt.Fprintf`). Failing the check is acceptable to the user |
| D8 | Reference-doc corrections | Part of Phase 1; the diff is shown to the user before saving | So the docs and the linter agree |
| D9 | golangci-lint version | v2.14.0 in `.custom-gcl.yml` | It is built on x/tools v0.50.0, which gives `strings.CutLast` via modernize for free. v2.13.2 is on v0.49.0 |
| D10 | Name | `go-tricorder`; plugin/linter name `tricorder` | User choice (Star Trek scanner) |
| D11 | Task runner | **Lowercase `taskfile.yml` plus `.taskfiles/`**, following the `github-actions-align` contract (`task ci` is what CI runs). Not Makefile, not mise | User decision, 2026-09-27. It supersedes the Makefile references in go-standards §2, §8.5, §9.2 and Appendix G (§9 below) |
| D12 | Relationship to the fleet lint floor | `config/golangci.yml` is a **superset** of the `github-actions-align` template `templates/lint/.golangci.yml` (the "floor, not a ceiling"). Every linter in the floor stays enabled; any tricorder deviation carries a comment saying why | One baseline per fleet, not two competing ones (DRY) |

## 4. Architecture

```
go-tricorder/
  analyzers/<rule>/       one package per rule: <rule>.go, <rule>_test.go, testdata/
  internal/gover/         file-level Go version gate
  tricorder.go            func All() []*analysis.Analyzer: the single registry list
  plugin/                 register.Plugin("tricorder", New); LoadModeTypesInfo; settings
  config/golangci.yml     baseline config for consuming repos (existing linters + tricorder)
  config/custom-gcl.yml   template: golangci-lint v2.14.0 + this plugin
  .custom-gcl.yml         this repo's own build (plugin by local path: .)
  .golangci.yml           this repo lints itself, using config/golangci.yml content
  e2e/                    fixture module + expected findings, run through the real binary
  RULES.md                rule catalogue (§7)
  docs/roadmap.md         all phases
  taskfile.yml            LOWERCASE; github-actions-align contract (`task ci`, lint, test, build)
  .taskfiles/             repo.yml + go.yml from the github-actions-align templates, plus a
                          tricorder.yml adding custom-gcl build and e2e tasks
```

### 4.1 Adding a rule (Patchbay)

A new rule is a new `analyzers/<rule>/` package plus one line in `All()`. No existing analyzer
is edited. Analyzers depend only on `x/tools` and `internal/gover`, never on each other.

### 4.2 Contracts every analyzer follows (single-sourced)

- **Name:** `Analyzer.Name` is the rule ID: lowercase, no separators, and unique in `All()`. A
  test checks uniqueness.
- **Message:** `"<rule>: <what is wrong>; <what to do> (<source ref>)"`, for example
  `cobrarune: Run swallows errors; use RunE (go-standards §6)`. The prefix is what lets
  `issues.exclusions` and `severity.rules` target one rule, because golangci-lint reports every
  plugin analyzer under the single linter name `tricorder` (verified).
- **Version gate:** idiom rules call `gover.FileAtLeast(pass, file, "go1.NN")`. It reads
  `pass.TypesInfo.FileVersions[file]` and compares with `go/version`. **A missing entry means
  "do not report"**, which matches x/tools modernize's `FileUsesGoVersion`.
- **Generated files:** skipped via `ast.IsGenerated`.

### 4.3 Plugin

- `register.Plugin("tricorder", New)`, with `GetLoadMode()` returning
  `register.LoadModeTypesInfo`. Syntax mode leaves `pass.TypesInfo` nil (verified).
- Settings struct, decoded with `register.DecodeSettings` (which rejects unknown keys):
  ```go
  type Settings struct {
      Disable []string `json:"disable"` // rule IDs to switch off
  }
  ```
  `BuildAnalyzers` returns `All()` minus `Disable`. A name in `Disable` that isn't in `All()` is
  an error listing the valid names, so the linter fails loudly and never silently ignores a
  typo.

### 4.4 Pins

- `go.mod`: `go 1.26.0` and `golang.org/x/tools v0.50.0`, the same as golangci-lint v2.14.0.
  The plugin's dependency versions silently override the host binary's (verified gotcha), so
  they must never exceed the host's.
- `github.com/golangci/plugin-module-register v0.1.2`.
- A test asserts that go.mod's x/tools version equals the one pinned in `.custom-gcl.yml`'s
  golangci-lint version. The expected value is a constant, updated together with the golangci
  pin.

### 4.5 Consumer workflow

1. Copy `config/custom-gcl.yml` to `.custom-gcl.yml` and `config/golangci.yml` to `.golangci.yml`.
2. `task lint` runs `golangci-lint custom` (cached; about 9 s warm) and then `bin/custom-gcl run ./...`.
   The fleet `github-actions-align` template `.taskfiles/go.yml` runs the stock `golangci-lint run`,
   so repos adopting tricorder need that task changed. That is a roadmap item: "Fleet integration".
3. Point the editor's golangci integration at `bin/custom-gcl`. The stock binary hard-fails with
   `plugin "tricorder" not found` (verified), so it can't be used with this config.

## 5. Rule policy

**Your standards settle these conflicts:**
- testify is permitted (§8.2). The rule is "don't mix testify and stdlib asserts in one file",
  not a ban.
- `%w` wrapping (§4.4).
- Avoid `init()` (§5.4).
- Doc comments start with the symbol name (§11.2).
- Accept interfaces, return structs (§12).

**Defaults where the upstream sources conflict and your standards say nothing (approved):**

| Conflict | Default | Enforced by |
|---|---|---|
| `_` prefix on unexported globals (Uber) | Not enforced | — |
| Line length (Uber's 99 columns) | Not enforced | `lll` stays off |
| `iota + 1`, channel size 0/1, `&T{}` vs `new(T)`, capacity hints, naked bool args | Not enforced | — (Appendix A uses a meaningful zero value) |
| Dot imports | Banned, except in external `_test` packages | revive `dot-imports` plus a test-file exclusion |
| `os.Exit` / `log.Fatal` | Only in `main` | revive `deep-exit` |

The full 17-conflict list, with sources, is recorded in `RULES.md`.

## 6. Phase 1 analyzers

Every analyzer: skips generated files; has analysistest positive and negative cases (plus a
version-gated case where relevant); and reports with the §4.2 message contract.

### 6.1 `cobrarune` (go-standards §6)
- **Flags:**
  - a composite literal of type `github.com/spf13/cobra.Command` (including `&cobra.Command{}`)
    with a `Run` key;
  - an assignment to `.Run` on a `*cobra.Command` or `cobra.Command`.
- **Ignores:** `RunE`, `PreRun`/`PostRun` and their `E` variants. Also any package that doesn't
  import cobra; the analyzer resolves the type through `types`, never by name.
- **Fix:** none.

### 6.2 `ctxname` (§13)
- **Flags:** a function or method (`FuncDecl` or `FuncLit`) with exactly one parameter of type
  `context.Context` (compared by identity), where that parameter is named but its name isn't
  `ctx`.
- **Ignores:** unnamed and `_` parameters; functions with two or more context parameters.
- **Fix:** none. A rename touches the whole body; leave it to gopls.

### 6.3 `chandir` (§13; Google best practices #channel-direction)
- **Flags:** a `FuncDecl` parameter of bidirectional type `chan T` whose every use in the body is
  a send (`ch <- v`, `close(ch)`), or whose every use is a receive (`<-ch`, `range ch`, a select
  receive case). `len`/`cap` are neutral.
- **Ignores:** a parameter with any other use (passed on, assigned, returned, stored, captured by
  a `FuncLit`), since its direction is unknown. Functions without a body.
- **Message:** suggests `chan<- T` or `<-chan T`.
- **Fix:** none.
- **Known false positive:** a signature forced by an interface. Suppress with a justified
  `//nolint:tricorder`.

### 6.4 `httptimeout` (§15.1)
- **Flags:** a composite literal of type `net/http.Client` with no `Timeout` key, or with
  `Timeout` set to a constant zero.
- **Ignores:** a non-constant `Timeout` value.
- **Fix:** none.
- **Scope note:** this doesn't track assignments after construction. Use of `http.DefaultClient`
  is already covered by forbidigo/noctx in the baseline.

### 6.5 `tlsfloor` (§15.1)
- **Flags:** a composite literal of type `crypto/tls.Config` whose `MinVersion` key is missing,
  or is a constant below `tls.VersionTLS13` (0x0304).
- **Ignores:** a non-constant `MinVersion`.
- **Fix:** none.

### 6.6 `enumstringer` (§4.2, §4.3)
- **Flags:** a package-level named type whose underlying type is a basic integer or string type,
  with at least two package-level constants of that type, whose value method set lacks
  `String() string`. Reported at the type spec.
- **Ignores:** types that already have `String` (including one generated by `stringer`, since
  generated files are type-checked with the package); `_test.go` files.
- **Fix:** none.

### 6.7 `newval` (modern Go 1.26: `new(expr)`)
- **Precondition, checked first during implementation:** confirm that x/tools v0.50.0's
  modernize `newexpr` does not already flag `x := v; p := &x`. The research found that v0.49.0
  catches only pointer-helper functions. If v0.50.0 covers this pattern, drop `newval` and mark
  the rule ENFORCED by modernize in `RULES.md`.
- **Gate:** go1.26.
- **Flags:** `x := <expr>` (a single identifier on the LHS and a single value on the RHS) where
  the only reference to `x` anywhere in the enclosing function is one `&x`. Reported at `&x`.
- **Fix:** offered only when `<expr>` is a compile-time constant (`TypeAndValue.Value != nil`),
  because otherwise moving evaluation to the use site could reorder side effects. The fix
  replaces `&x` with `new(<expr>)` and deletes the declaration. The golden file is `.go.golden`.
- **Ignores:** `var` declarations and multi-assignments.

### 6.8 `nogoinctor` (§13: no goroutines in library constructors)
- **Flags:** a `go` statement executed directly in a function named `New` or matching
  `^[Nn]ew[A-Z0-9_]`. The walk doesn't descend into `FuncLit` bodies.
- **Ignores:** `package main`; `_test.go` files.
- **Fix:** none.

### 6.9 `bloop` (modern Go 1.24: `b.Loop`; D7)
- **Gate:** go1.24. `_test.go` files only.
- **Flags:** a `for` loop over `b.N`, where `b` is a `*testing.B`: either
  `for i := 0; i < b.N; i++` or `for range b.N` / `for i := range b.N`. The loop index must be
  unused in the body.
- **Ignores:**
  - loops whose body calls `StopTimer`, `StartTimer` or `ResetTimer` on `b` (that rewrite
    breaks; golang/go#74967);
  - benchmarks that already call `b.Loop`.
- **Message:** suggests `for b.Loop() { … }`, and notes that it can skew nanosecond-scale
  benchmarks; for those, suppress with a justified `//nolint:tricorder`.
- **Fix:** none.

### 6.10 `fmtappendf` (modern Go 1.19: `fmt.Appendf`; D7)
- **Gate:** go1.19.
- **Flags:** the conversion `[]byte(fmt.Sprintf(…))`, and likewise for `Sprint` and `Sprintln`.
- **Message:** the wording depends on context.
  - When the conversion is the sole argument to a `Write` method whose receiver implements
    `io.Writer`, suggest `fmt.Fprintf(w, …)`. golang/go#77581 found this is the better fix in
    most cases.
  - Otherwise suggest `fmt.Appendf(nil, …)` (or `Append`/`Appendln`).
- **Fix:** none. The nil semantics differ (golang/go#77557).

## 7. `RULES.md`

`RULES.md` is the codified standard. Its columns are:

`ID | Rule | Source(s) (URL#anchor or go-standards §) | Enforced by (linter + setting) | Status | Phase`

The Status values are:
- `ENFORCED`
- `PARTIAL` (with what's missing)
- `GAP`
- `NOT-STATIC` (handled outside go/analysis)
- `DECLINED` (with the decision reference)
- `UNMAPPED` (an upstream rule that still needs mapping; that work is P2)

It also records the 17 upstream conflicts with their resolutions.

Phase 1 fills in rows from `coverage.md` (sources 1–2) and adds every `upstream-rules.md` row
as `UNMAPPED`.

## 8. Baseline config (`config/golangci.yml`)

- **Starting point:** `docs/research/baseline.golangci.yml`, merged with the fleet floor
  (`~/.claude/skills/github-actions-align/templates/lint/.golangci.yml`, D12). The result must
  enable every floor linter, keep the floor's `formatters` (gofmt + goimports) and its
  test-file exclusions, and carry a comment on every deviation from the floor.
- **Validation:** `golangci-lint config verify` is **not sufficient**. It validates structure,
  not linter names, and accepted a homoglyph linter name with exit 0 (the github-actions-align
  README, "config verify blind spot"). The gate is an actual `run`.
- **Changes from the starting point:**
  - Add the `tricorder` custom-linter block.
  - Keep `issues.uniq-by-line: false` and `max-same-issues: 0`. The defaults hide findings
    (verified).
  - Keep `intrange` and `testpackage` off; they contradict the modern-Go rules and §8.1
    respectively.
  - Add the §5 conflict defaults if they're missing: revive `dot-imports` and `deep-exit`.
- Every linter setting carries a comment giving the go-standards section or source it enforces.

## 9. Reference-doc corrections (Phase 1; the diff is shown to the user before saving)

### `~/.config/reference/modern-go-guidelines.md`
1. **`omitzero`:**
   - Remove the false "doesn't work for Duration!" claim; `omitempty` omits a zero Duration
     (verified).
   - Limit "ALWAYS" to `time.Time` and struct-typed fields.
   - Warn that on slices and maps, `omitzero` emits `[]` or `{}` for empty non-nil values.
2. **`strings.Clone`:** it is Go 1.18 (`api/go1.18.txt`), not 1.20. Re-check `bytes.Clone`
   against `$GOROOT/api` when making the edit.
3. **`b.Loop`:** replace "ALWAYS" with "prefer", plus the StopTimer and nanosecond-skew caveats.
   tricorder reports it without an auto-fix.
4. **`fmt.Appendf`:** note that upstream removed the rewrite (golang/go#77581); prefer
   `fmt.Fprintf` to a writer.
5. **`time.Tick`:** add the caveat that the collection behavior requires `go 1.23`+ in go.mod.
6. **Add a Go 1.27 section and update the header to 1.0–1.27.** Candidates: `strings`/`bytes`
   `CutLast`, the stdlib `uuid` package, `url.URL.Clone`/`url.Values.Clone`, generic methods,
   and encoding/json v2 as the default. Every item must be verified against `api/go1.27.txt` and
   the release notes when the section is written.

### `~/.config/reference/go-standards.md`
1. **Toolchain "Linting" row and §8.5:** golangci-lint plus the go-tricorder plugin. The
   minimum linter list points to `config/golangci.yml`.
2. **Task runner (D11):** replace Makefile with the lowercase `taskfile.yml` +
   `.taskfiles/` contract (`task ci`) in these places:
   - the toolchain table "Build" row;
   - §2 layout and rules;
   - §8.1 (`make test-integration`);
   - §8.5 (`lint` target);
   - §9.2;
   - Appendix G, which becomes a taskfile example with `-ldflags` version injection,
     `-trimpath`, and `go test -race`, consistent with the github-actions-align `go.yml`.
3. **§17:** add a changelog row.

## 10. Testing and done criteria

Phase 1 is done when each of the following is shown with real command output:

1. `task test` passes: analysistest for all 10 analyzers (fewer if `newval` is dropped under
   §6.7), plus registry-uniqueness, disable-validation and pin tests.
2. `task e2e` builds `bin/custom-gcl` from `.custom-gcl.yml` and runs it on `e2e/fixture`. It
   passes when:
   - the sorted `rule:` prefixes in the JSON output match `e2e/expected.txt`;
   - a second run with `disable: [cobrarune]` drops exactly that rule;
   - a fixture whose go.mod says `go 1.18` produces no gated-rule findings.
3. `task ci` is clean for go-tricorder's own code under its own baseline config. This covers
   format, tidy, lint, vuln and test.
4. `config/golangci.yml` passes an actual `bin/custom-gcl run` with no `unknown linters` error
   (not just `config verify`, per §8), and enables every linter in the fleet floor (D12).
5. The reference-doc diffs (§9) have been shown to the user and saved.

## 11. Risks and gotchas (from research)

| Risk | Mitigation |
|---|---|
| The stock golangci-lint fails on this config | Documented consumer workflow (§4.5); the custom binary is the only entrypoint |
| Plugin dependency versions silently override the host's | Pins plus a pin test (§4.4) |
| golangci-lint hides findings by default | `uniq-by-line: false`, `max-same-issues: 0` |
| `//nolint:<rule>` for individual plugin analyzers is unverified | Phase 1 verifies it in e2e. If it doesn't work, document `//nolint:tricorder` plus `issues.exclusions` on the message prefix |
| Cold `golangci-lint custom` build time is unmeasured | Measure it in Phase 1 and record it in the README |
| `chandir` false positives on interface-forced signatures | Documented; justified `//nolint` (nolintlint requires the justification) |
