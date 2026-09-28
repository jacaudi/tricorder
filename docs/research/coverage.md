> **Provenance:** research report produced 2026-09-27 during go-tricorder design (Go 1.27.1, golangci-lint 2.13.2 local; target v2.14.0). Paths under `/tmp/claude-501/...scratchpad/` referenced below were throwaway and no longer exist; re-run the described commands to reproduce.

## Coverage research: existing Go linters vs go-standards.md and modern-go-guidelines.md

**Answer:** Existing tools already enforce about 60% of the checkable rules. golangci-lint 2.13.2 plus `go fix` 1.27.1 cover all of the error, doc, context, interface-size, global, logging-level and dependency rules, and about 25 modern idioms. The custom linter needs about 20 small analyzers, listed at the end. Four of them already exist in `golang.org/x/tools` but are not switched on anywhere (details under "Key tool facts"), so we only need to wire them in.

Everything below comes from real runs, which you can re-check. Files are in `/tmp/claude-501/-tmp-spike-go-lint/22482401-cfad-4f66-bc41-bf9df9229df1/scratchpad/coverage/`:
- `fx/`: the bad-code test files, with a `go 1.27` go.mod and a local `replace`.
- `fx/.golangci.yml`: the config used to probe the linters.
- `run2.txt` and `run3.txt`: the raw linter output.
- `probe/`: two small checker programs built on x/tools v0.49.0 and v0.50.0.
- `omit/`: a JSON behavior test.
- `baseline.golangci.yml`: the recommended config. `golangci-lint config verify` accepts it, and it produced 117 findings on the test files.

The critical-thinking tool was available and I ran it on the conclusions.

### Key tool facts (verified)
- **Same modernize set in both tools.** `go tool fix help` in Go 1.27.1 lists 26 analyzers. golangci-lint's `modernize` linter runs exactly `modernize.Suite` from x/tools v0.49.0 (I checked the linter's source in the module cache). The 26: any, atomictypes, embedlit, errorsastype, forvar, mapsloop, minmax, newexpr, omitzero, rangeint, reflecttypefor, slicesbackward, slicescontains, slicessort, stditerators, stringsbuilder, stringscut, stringscutprefix, stringsseq, testingcontext, unsafefuncs, waitgroupgo, plus plusbuild, buildtag, hostport and inline.
- **Four analyzers exist in x/tools but are deliberately left out.** From the Suite source:
  - `BLoopAnalyzer` (b.Loop): "may skew benchmark results, see golang/go#74967"
  - `FmtAppendfAnalyzer` (fmt.Appendf): "makes code less clear, see golang/go#77581"
  - `AppendClippedAnalyzer` (slices.Clone/bytes.Clone): "not nil-preserving"
  - `SlicesDeleteAnalyzer`: "not nil-preserving"

  All four are exported. My test checker fired on them: `b.N can be modernized using b.Loop()`, `Replace []byte(fmt.Sprintf...) with fmt.Appendf`, `Replace append with slices.Clone` and `…bytes.Clone`.
- **golangci-lint v2 hides findings by default.** It reports only one issue per line, which hid about 40 of 121 findings on the first run. The baseline must set `issues.uniq-by-line: false`.
- **Don't enable `intrange`.** It suggests `for range b.N`, which contradicts the b.Loop rule. `modernize rangeint` does the same job without that problem.
- **Don't enable `testpackage`.** It enforces the opposite of §8.1.
- **Watch `gochecknoglobals` in `cmd/`.** It already allows `version` and `Err*` variables but flags `commit`. The baseline excludes `cmd/` from it, which also drops its coverage of the global `rootCmd` rule (§6).
- **The `depguard` ban on `"C"` never fired.** Use a repo check instead: `go list -f '{{.CgoFiles}}' ./...` found it (`example.com/fx/cgopkg [cgo.go]`).

### Rule to coverage map
The last column says whether the test file fired: Y = yes, N = no, — = not tested.

| Rule | Std § | Covered by | Status | Fired |
|---|---|---|---|---|
| No local `replace` | 3 | gomoddirectives `replace-local:false` | COVERED | Y `go.mod:5:1 local replacement are not allowed` |
| Package names: no underscores | 3 | staticcheck ST1003 | COVERED | Y |
| Package name carries the prefix (no stutter) | 3 | revive `exported` | COVERED | Y `core.CoreStatus … stutters` |
| Named types instead of `string` params | 4.1 | — | GAP (heuristic only) | N |
| iota enum implements Stringer | 4.2 | — | GAP | N |
| iota enum marshals to its string form in JSON | 4.2 | — (musttag only checks tags) | GAP | N |
| Grouped const block, type on first entry | 4.2/4.3 | iotamixing; staticcheck SA9004 | PARTIAL | Y iotamixing |
| String enum: Stringer, and no custom Marshal/UnmarshalJSON | 4.3 | — | GAP | N |
| Enum switches are exhaustive (supports §1) | 4 | exhaustive | COVERED | Y |
| Wrap errors with `%w` | 4.4 | errorlint `errorf` | COVERED | Y `non-wrapping format verb` |
| No `==` or type assertions on errors | 4.4 | errorlint `comparison`/`asserts` | COVERED | Y |
| Sentinels named `ErrFoo`; error types named `XxxError` | 4.4 | errname, revive `error-naming`, ST1012 | COVERED | Y |
| Actionable error messages | 4.4 | revive `error-strings`/ST1005 (format only) | PARTIAL | Y (format) |
| Options named `WithFoo`, never `SetFoo` | 5.1 | — | GAP | N |
| Options take values, not pointers | 5.1 | — | GAP (heuristic) | — |
| Builder chains ≤ ~6 calls | 5.2 | — | GAP | — |
| No reflection-driven config | 5.4 | depguard bans `reflect` outside tests and `cmd/` | PARTIAL (blunt) | Y |
| No global singletons | 5.4 | gochecknoglobals, gochecknoinits | COVERED | Y |
| `newXxxCmd()`, no global `var cmd` | 6 | gochecknoglobals (lost if `cmd/` is excluded) | PARTIAL | Y `rootCmd` |
| `Flags()` rather than `PersistentFlags()` | 6 | forbidigo `^cobra\.Command\.PersistentFlags$` | PARTIAL (can't allow `--json`/`--verbose`/`--config` on root) | Y |
| Kebab-case long flags, 1-char short flags | 6 | — | GAP | N |
| `RunE`, never `Run` | 6 | forbidigo `^Run$` hits the struct key but matches every `Run` identifier; the typed pattern `^cobra\.Command\.Run$` does not fire | GAP | typed N |
| Cobra `Short`/`Long`/`Example` format | 6.2 | — | GAP | N |
| `--json` mode, 2-space indent, `message` field | 6.1 | — | GAP / NOT-STATIC | — |
| No logrus/zerolog/echo/gin/mattn-sqlite/yaml.v*/gomock | 7, 9.3, 10 | depguard deny list | COVERED | Y logrus |
| No package-level loggers | 7 | sloglint `no-global:all`, gochecknoglobals | COVERED | Y |
| Library code doesn't log at Info or above | 7 | forbidigo `^slog\.(Info\|Warn\|Error)(Context)?$` and `^slog\.Logger\.…`, with `cmd/` excluded | PARTIAL (slog only; "library" decided by path) | Y |
| `*_integration_test.go` has `//go:build integration` | 8.1 | — | GAP | N |
| `t.TempDir`; never write to the repo from tests | 8.1 | usetesting (MkdirTemp, CreateTemp, Chdir) | PARTIAL (writes to relative paths not caught) | Y MkdirTemp / N `WriteFile("out.txt")` |
| Test file next to code, same package | 8.1 | — | GAP (low value) | — |
| Don't mix testify and stdlib asserts in one file | 8.2 | — (testifylint only checks testify usage) | GAP | N |
| Fakes over mock libraries; one mock library | 8.4 | depguard | PARTIAL | — |
| `//nolint` must name a linter and explain why | 8.5, 15 | nolintlint `require-explanation`/`require-specific` | COVERED | Y |
| goleak in packages that start goroutines | 8.6 | — | GAP | — |
| `version`/`commit`/`date` vars in main | 9.2 | — | GAP (small custom check) | — |
| No cgo (`import "C"`) | 9.3 | `go list` CgoFiles (depguard doesn't work) | GAP → repo check | N depguard |
| Every exported symbol has a doc comment | 11.2 | revive `exported`, godoclint `require-doc` | COVERED | Y |
| Doc comment starts with the name | 11.2 | revive, ST1020/ST1021, godoclint `start-with-name` | COVERED | Y |
| Package doc exists (in `doc.go`) | 11.2 | godoclint `require-pkg-doc`, revive `package-comments`; nothing checks the `doc.go` file name | PARTIAL | Y |
| Interfaces defined where they're used | 12 | iface `unused`/`opaque` | PARTIAL | Y opaque |
| ≤ 5 methods per interface | 12 | interfacebloat `max:5` | COVERED | Y `more than 5 methods: 6` |
| Accept interfaces, return structs | 12 | ireturn | COVERED | Y |
| No exported interface with a single implementation in the module | 12 | iface `opaque` (one package only) | PARTIAL (needs a module-wide check) | Y |
| ctx is the first parameter | 13 | revive `context-as-argument` | COVERED | Y |
| ctx parameter is named `ctx` | 13 | — | GAP | N |
| No context stored in a struct | 13 | containedctx | COVERED | Y |
| Pass ctx down; respect cancellation | 13 | contextcheck, noctx, fatcontext (`ctx.Err()` in loops is not checked) | PARTIAL | Y |
| `context.Value` not used for parameters | 13 | revive `context-keys-type`/SA1029 (key type only) | PARTIAL | Y |
| Every goroutine can be shut down | 13 | — (goleak catches it at runtime) | GAP (heuristic) | N |
| Channel direction in signatures | 13 | — | GAP | N |
| No goroutines in `New*` constructors | 13 | — | GAP | N |
| Server timeouts / graceful shutdown | 13.1 | gosec G114/G112, vet sigchanyzer | PARTIAL | Y G114 |
| `slog.*Context` wherever ctx is in scope | 14.2 | sloglint `context: scope` | COVERED | Y `InfoContext should be used` |
| No hard-coded secrets | 15 | gosec G101 | PARTIAL (flagged a `const`, missed `var Password`) | Y/N |
| TLS for all network traffic | 15 | gosec G402, revive `unsecure-url-scheme` | PARTIAL | Y |
| TLS 1.3 minimum | 15.1 | — (G402 accepts TLS 1.2) | GAP | N |
| Never use `http.DefaultClient` / `http.Get` | 15.1 | forbidigo, noctx | COVERED | Y |
| `http.Client` sets a Timeout | 15.1 | — | GAP | N |

**Modern-Go idioms**

| Idiom | Go | Covered by | Status | Fired |
|---|---|---|---|---|
| `time.Since` / `time.Until` | 1.0/1.8 | staticcheck S1012/S1024 | COVERED | Y |
| `errors.Is` | 1.13 | errorlint | COVERED | Y |
| `any` | 1.18 | modernize `any`, revive `use-any` | COVERED | Y |
| `strings.Cut` / `bytes.Cut` | 1.18 | stringscut | COVERED | Y |
| `fmt.Appendf` | 1.19 | removed upstream; `FmtAppendfAnalyzer` can be reused | GAP | Y (test checker) |
| `atomic.Int32` etc. | 1.19 | atomictypes | COVERED | Y |
| `slices.Clone` / `bytes.Clone` | 1.20/1.21 | `AppendClippedAnalyzer` (excluded upstream) | GAP (reusable) | Y (test checker) |
| `CutPrefix` | 1.20 | stringscutprefix | COVERED | Y |
| `min` / `max` | 1.21 | minmax | COVERED | Y |
| `clear` | 1.21 | — | GAP | N |
| `slices.Contains` | 1.21 | slicescontains | COVERED | Y |
| `slices.Index` / `IndexFunc` | 1.21 | — | GAP | N |
| `slices.Sort` / `SortFunc` | 1.21 | slicessort (basic types), revive `use-slices-sort` (custom sorts) | COVERED | Y |
| `slices.Max`/`Min` loops, `slices.Reverse` | 1.21 | — | GAP | N |
| `maps.Copy` / `maps.Clone` | 1.21 | mapsloop | COVERED | Y |
| `maps.DeleteFunc`, `sync.OnceFunc`/`OnceValue` | 1.21 | — | GAP | N |
| Range over int | 1.22 | rangeint | COVERED | Y |
| Loop-variable copy | 1.22 | forvar, copyloopvar | COVERED | Y |
| `cmp.Or` | 1.22 | — | GAP | N |
| `reflect.TypeFor` | 1.22 | reflecttypefor | COVERED | Y |
| `slices.Collect(maps.Keys)` / `slices.Sorted` | 1.23 | — | GAP | N |
| `time.Tick` allowed | 1.23 | SA1015 only fires below Go 1.23 | COVERED (no false positive) | Y (silent) |
| `t.Context()` | 1.24 | testingcontext, usetesting | COVERED | Y |
| `omitzero` | 1.24 | modernize omitzero (time.Time and struct fields only) | PARTIAL (correct scope, see corrections) | Y |
| `b.Loop()` | 1.24 | `BLoopAnalyzer` (excluded upstream) | GAP (reusable) | Y (test checker) |
| `SplitSeq` / `FieldsSeq` | 1.24 | stringsseq | COVERED | Y |
| `wg.Go` | 1.25 | waitgroupgo, revive `use-waitgroup-go` | COVERED | Y |
| `new(expr)` | 1.26 | newexpr catches pointer-helper functions only; `x := v; &x` is not caught | PARTIAL | Y/N |
| `errors.AsType` | 1.26 | errorsastype | COVERED | Y |
| `strings.CutLast` | 1.27 | stringscut, but only from x/tools v0.50.0; golangci 2.13.2 has v0.49.0 and `go fix` 1.27.1 has v0.45.1-pre | GAP until upgrade | Y (v0.50 test checker) |

### Not statically checkable
Handle these with a repo-structure check or CI, not go/analysis:
- **Layout and files:** no `pkg/`, `cmd/<bin>/main.go`, `examples/` with its own go.mod plus README, Makefile targets, `.golangci.yml` at the root, README sections, `.claude/CLAUDE.md`, no `vendor/`, `testdata/fuzz` committed.
- **CI steps:** `go mod tidy -diff`, govulncheck, SemVer tags, cross-compile matrix, `CGO_ENABLED=0` / CgoFiles check.
- **Judgement calls:** TDD, table-driven tests, golden `-update` flag, fuzz coverage, zero-arg constructors that work, `(T, error)` only for runtime inputs, `MarkFlagRequired`, errgroup preference, validating at boundaries, error messages that don't leak internals, OTel/metrics/health endpoints, Secret type.

### Corrections to modern-go-guidelines.md
1. **The `omitzero` section is wrong in two ways.** The `omit/` test printed `omitempty: {"t":"0001-01-01T00:00:00Z","s":{"X":0}}` and `omitzero: {"l":[],"m":{}}`.
   - `omitempty` does work for `time.Duration`: the zero Duration was left out. The "doesn't work for Duration!" comment is false.
   - "ALWAYS use omitzero for slices, maps" changes output: empty non-nil slices and maps are then written as `[]` and `{}`.
   - The rule should limit `omitzero` to `time.Time` and struct fields, which is exactly what modernize flags. Also note that `go fix`'s default fix removes `omitempty` rather than adding `omitzero`.
2. **`strings.Clone` is Go 1.18, not 1.20** (found in `api/go1.18.txt`).
3. **`time.Tick` needs two caveats.** The garbage-collection behavior only applies when the main module's go.mod says `go 1.23` or later. Go 1.27 permanently removes the `asynctimerchan` GODEBUG.
4. **"ALWAYS b.Loop" goes further than upstream,** which excluded that fix because it may skew benchmarks (golang/go#74967). Keep the rule if you want it, but mark it as a deliberate choice.
5. **Soften `fmt.Appendf`.** Go 1.27 removed that fix from `go fix` ("stylistic concerns", golang/go#77581).
6. **The header says Go 1.0–1.26** and has no 1.27 section.

The other version claims checked out against the release notes and `$GOROOT/api` files: `new(expr)` and `errors.AsType` in 1.26, `wg.Go` in 1.25, `B.Loop`/`T.Context`/`omitzero`/`SplitSeq` in 1.24, and the timer GC change in 1.23.

### Go 1.27 items worth adding
Released 2026-08-19; 1.27.1 on 2026-09-01. I confirmed the API items in `api/go1.27.txt`. The language, vet and `go mod tidy` items come from the release notes only.
- **New APIs:**
  - `strings.CutLast` and `bytes.CutLast`.
  - The standard-library `uuid` package, which can replace `github.com/google/uuid` (add that to depguard for go ≥ 1.27).
  - `url.URL.Clone` and `url.Values.Clone`.
  - `synctest.Sleep` and `httptest.NewTestServer`.
- **Language:** generic methods, and struct literals whose keys are field selectors (the new `embedlit` fix targets these).
- **`encoding/json`** now uses the v2 implementation; `encoding/json/v2` and `jsontext` are available.
- **`go fix` changes:** added atomictypes, embedlit, slicesbackward and unsafefuncs; removed fmtappendf; renamed waitgroup to waitgroupgo.
- **Tooling:** `go test` now runs the `stdversion` vet check by default, and `go mod tidy` merges duplicate require blocks when go.mod says 1.27.
- **Earlier releases, also missing from the guidelines:** 1.26 `slog.NewMultiHandler`, reflect `Fields()`/`Methods()` iterators and `T.ArtifactDir`; 1.25 `T.Output`/`T.Attr`, `testing/synctest` and `reflect.TypeAssert`; 1.24 `os.Root`, `t.Chdir` and `strings.Lines`.

### Recommended baseline
The config is at `/tmp/claude-501/-tmp-spike-go-lint/22482401-cfad-4f66-bc41-bf9df9229df1/scratchpad/coverage/baseline.golangci.yml`, in golangci-lint v2 format.
- **Linters enabled:** govet (all except fieldalignment and shadow), errcheck, staticcheck (`all`), gosec, unused, gocritic (all except unnamedResult, hugeParam, whyNoLint), revive with 13 named rules, godoclint (basic + `require-doc` + `require-pkg-doc`), modernize, usetesting, errorlint, errname, exhaustive, iotamixing, gochecknoglobals, gochecknoinits, depguard, gomoddirectives, interfacebloat (`max:5`), ireturn, iface, containedctx, contextcheck, noctx, fatcontext, sloglint (`context:scope`, `no-global:all`), forbidigo (`analyze-types`), nolintlint (require explanation and specific linter), testifylint.
- **Exclusions:** `cmd/` for the globals/init and Info-level logging rules; test files for forbidigo and globals.
- **Output setting:** `uniq-by-line: false`.

### What the custom linter needs to build
1. **Reuse from x/tools v0.50+:** `BLoopAnalyzer`, `FmtAppendfAnalyzer` (optional), `AppendClippedAnalyzer`, and `StringsCutAnalyzer` for CutLast.
2. **Enums and options:** iota/string-enum Stringer and JSON rules; `WithX` option naming and value-type option parameters.
3. **Cobra:** `RunE`, no global command vars, kebab-case flags, `Short`/`Long`/`Example` format.
4. **Context and goroutines:** ctx parameter named `ctx`; no `go` statements in `New*`; channel direction; goleak required where a package starts goroutines.
5. **Tests and HTTP:** integration build tag, testify/stdlib mixing, test writes to relative paths, `http.Client` without Timeout, TLS 1.3 floor.
6. **Idiom rules:** `x := v; &x` → `new(v)`, `clear`, `cmp.Or`, `slices.Index`/`Max`/`Reverse`, `maps.DeleteFunc`, `slices.Collect`/`Sorted`, `sync.OnceFunc`.
7. **Module-wide check:** an exported interface with only one implementation.

Repo-level checks (layout, Makefile, README, cgo, vendor, tidy) belong outside go/analysis.

