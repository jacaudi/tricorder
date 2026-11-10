# Group D: modern idioms (Phase 4) and errors/config (slice 5a)

Source: `main` at `d44891f` (scratch copy `/tmp/p6-followups/D/src`). Probes ran in the scratch module `/tmp/p6-followups/D/probe` with a copy of `bin/custom-gcl`. That binary was built 2026-11-08 07:33 from the working tree, so I'm not certain it is identical to d44891f. Each probe claim below is also backed by reading the source at d44891f.

### D1: `clearloop` reports array zeroing loops (`clear(a[:])`)
- Objective: report the zero-every-element loop over an array or pointer to array (all three spellings), suggesting `clear(a[:])`. Today `stmtident`'s index loops accept slices only.
- Step: 2
- Verdict: APPLY
- Evidence:
  - Step 1 fails: no primary source recommends this for arrays.
    - Spec (`$GOROOT/doc/go_spec.html:7518-7520`, go1.27.3): "The built-in function clear takes an argument of map, slice, or type parameter type".
    - x/tools v0.50.0 and v0.52.0 `modernize` have no clear analyzer (Suite: `modernize.go:35-61`).
    - gocritic v0.15.0 `sliceClear` (`checkers/rules/rules.go:465-473`) matches only the three-clause loop and advises `for i := range buf`, not `clear`.
  - Step 2: `~/.config/reference/modern-go-guidelines.md:95-97`: "An array loop is not reported; write `clear(a[:])`." That file is the companion reference of `go-standards.md:7` ("Always use modern alternatives when available"). RULES.md:274 GS-68 is PARTIAL: "missing: arrays (`clear(a[:])`, unscheduled)".
  - Safety: spec `go_spec.html:4091`: "If the sliced operand is an array, it must be addressable". `a[i] = …` already requires an addressable `a` (`:6182`), so `clear(a[:])` compiles wherever the loop does.
  - Probe `probe/lib/lib.go:22`: `for i := range a { a[i] = 0 }` with `a *[4]int` is reported by nothing. At `:25`, the three-clause loop over `[4]int` gets only gocritic sliceClear and modernize rangeint. `clear(a[:])` compiles.
  - The misses D144 cites still exist upstream: x/net v0.62.0 `trace/trace.go:760` (`eventsBuf [4]event`, :738) and x/crypto v0.58.0 `xts/xts.go:88` (`*[blockSize]byte`).
- What to do: M, plugin analyzer.
  - `internal/stmtident`: `VisitIndexLoop`, `lenArg` and `isSlice` also accept an operand whose underlying type is an array or a pointer to an array. Add `IndexLoop.Array bool`.
  - `sliceindex` returns early on `loop.Array`, so its behaviour is unchanged. Its array form is not in scope.
  - `clearloop.checkSlice` uses this message when `Array` is set: `loop zeroes every element of <s> one at a time; use clear(<s>[:]) (Go 1.21)`.
  - Fixtures: an array var, an array field and a pointer to array, each in all three spellings, plus a non-zero control.
  - Docs: RULES.md GS-68 → ENFORCED; update `docs/proposed/modern-go-guidelines.md:95-97`. Copying it to the reference needs jacaudi's yes (D72).
- Unverified: corpus churn (not measured).

### D2: `newval` composite-literal form and `var x T; &x` → `new(T)`
- Objective: report `x := T{…}; f(&x)` suggesting `&T{…}`, and `var x T; … &x` suggesting `new(T)` (D143).
- Step: 1
- Verdict: APPLY
- Evidence:
  - Form 1, Effective Go (https://go.dev/doc/effective_go, "Constructors and composite literals"): after `f := File{fd, name, nil, 0}; return &f`: "taking the address of a composite literal allocates a fresh instance each time it is evaluated, so we can combine these last two lines." → `return &File{fd, name, nil, 0}`.
  - Form 2, Google best practices #vardeclzero (raw `google/styleguide` gh-pages `go/best-practices.md`): "if all accesses to it end up needing to take an address anyway, prefer declaring the variable as a pointer type at the outset". The good code is `c := new(Counter) // "&Counter{}" is also fine.`; the bad code is `var c Counter … registerCounter(name, &c)`.
  - Effective Go: "The expressions new(File) and &File{} are equivalent."
  - Not covered upstream: x/tools v0.50.0 `modernize/newexpr.go` handles only new-like functions. `newval.go:136-149` (`newable`) excludes composite literals.
  - Probe `probe/nv/nv.go:15` and `:21` are not reported; the control `:51` is.
- What to do: M, plugin analyzer `newval`.
  - Form 1 (`x := T{…}`, `var x = T{…}`, `var x T = T{…}`):
    - Lift the composite-literal exclusion in `newable`. Keep `x := &T{…}` excluded.
    - Apply conditions 1–5, plus condition 6 (`movable`) when any element is non-constant.
    - Message: `<x> is declared only to take its address; use &<T{…}> (Effective Go: composite literals)`.
  - Form 2 (`var x T` with no value):
    - Extend `singleVar` to a value-less single-name spec with a type.
    - Apply conditions 1, 2 and 5 (on the type expression). It is movable at any distance, because a zero value evaluates nothing.
    - Message: `<x> is declared only to take its address; use new(<T>) (Google style: declaring variables with zero values)`.
  - Neither form needs Go 1.26, so neither takes the `go1.26` file gate; that gate stays on the `new(expr)` forms.
  - Report only, no fix (D132). Long text is elided with `maxShown` as today.
  - Fixtures for both forms, plus multi-reference and loop-crossing controls. Update the RULES.md TR-newval row.
- Unverified: corpus churn.

### D3: `newval` misses keyed composite literals in initializers, and case/select clause bodies
- Objective: report `x := f(T{A: 1})`, whose field key fails condition 5's scope lookup, and declarations in `case`/`select` clause bodies.
- Step: 2
- Verdict: APPLY
- Evidence:
  - `~/.config/reference/modern-go-guidelines.md:20` (new_expression): "Use new(value) for … arguments instead of … temporary variables used only for &value". The local delta at `:87-89` says `newval` reports "`x := <value>` immediately followed by the one statement that takes `&x`", and both missed shapes fit that contract. Companion of `go-standards.md:7`.
  - Root causes:
    - `newval.go:203-217`: `resolvesSame` looks up field key `A` with `LookupParent`, gets nil, and fails.
    - `newval.go:174-198`: `declBlock`/`sameIteration`/`movable` accept only `*ast.BlockStmt`.
  - Probe `probe/nv/nv.go`: keyed `:27` is not reported while unkeyed `:33` is; case clause `:41` is not reported while the block control `:51` is.
- What to do: M, plugin analyzer `newval`.
  - `resolvesSame`: skip identifiers that `fieldKey` (`newval.go:421-428`) classifies as struct field keys. Map-literal keys stay checked.
  - Replace the `*ast.BlockStmt` lookups in `declBlock`, `movable` and `aloneOnLines` with `stmtident.Body` (block, CaseClause, CommClause).
  - In `aloneOnLines`, a clause's `Colon` line plays `Lbrace`. A statement on the same line as the next clause's `case` loses the fix, but the report stays.
  - Fixtures: keyed literal, switch case, select comm clause, and a literal-fix golden inside a case.
- Unverified: corpus churn.

### D4: D132's fix candidates, `clear(m)` (non-NaN keys) and `slices.Index`
- Objective: add SuggestedFixes for these two rewrites. Only `newval` offers a fix today.
- Step: 1
- Verdict: APPLY. This fulfils D132, which recorded both rewrites as candidates for a later phase, so it does not reopen that ruling.
- Evidence:
  - x/tools v0.50.0 `go/analysis/passes/modernize/doc.go:10-11`: "Each diagnostic provides a fix. Our intent is that these fixes may be safely applied en masse without changing the behavior of your program."
  - Go 1.26 release notes (https://go.dev/doc/go1.26): `go fix` "is now the home of Go's modernizers … These fixers should not change the behavior of your program".
  - Behaviour identity: `clear` deletes all entries (spec :7518). The delete loop does too when no key can be NaN (D144's `mayHoldNaN`, `clearloop.go:116-132`). `slices.Index` uses `==` like the loop, and `needle` (`sliceindex.go`) only accepts a constant or pointer-free `x`.
  - Known limitation (D132's concern, verified in golangci-lint v2.14.0):
    - `pkg/result/processors/fixer.go:98,120` returns only unfixable issues, and `:131-163` drops conflicting edits with a warning. A dropped fix's issue therefore vanishes from that `--fix` run.
    - All tricorder rules share one linter name (`lintersdb/builder_plugin_module.go:57`, `goanalysis/runners.go:139`), so one overlap inside tricorder drops every tricorder fix in that file.
    - `task lint` and CI do not pass `--fix`.
- What to do: M, plugin analyzers.
  - `clearloop.checkMap`: replace `[loop.Pos(), loop.End())` with `clear(<m>)`.
  - `sliceindex`, `Index` form only: replace `[stmt.Pos(), next.End())` with `return slices.Index(<s>, <x>)`. Add `import "slices"` when the name is unbound. When the file already imports `slices` visibly, add nothing. When the name is taken, report without a fix (D5's researched rule).
  - Both: no fix when a comment lies inside the replaced range. Messages are unchanged; drop "(no auto-fix)" from the two Doc strings.
  - Golden tests with `analysistest.RunWithSuggestedFixes`, as in `newval_test.go:13`.
  - The slice zero-loop → `clear(s)` is equally behaviour-preserving but outside D132's list, so it is not in scope.
- Unverified: whether goimports, enabled as a formatter (`config/golangci.yml:481-484`), would add the import by itself (not probed; the explicit import edit makes this moot).

### D5: `objident.PackageAt` for the five slice-4a rules
- Objective: guard `sliceindex`, `minmaxloop`, `reverseloop`, `deletefunc` and `appendclone` with `PackageAt`, as `cmpor`, `oncefunc` and `sortedkeys` are.
- Step: 3
- Verdict: DROP→RESEARCHED (needs re-verification)
- Evidence:
  - No industry standard: the Go team's modernizers don't gate the diagnostic on the package name.
    - x/tools v0.50.0 `modernize/slicescontains.go:214`: `Message: fmt.Sprintf("Loop can be simplified using slices.%s", funcName)` is unconditional.
    - Only the fix resolves the name, through `refactor.AddImport` (`:203`; `internal/refactor/imports.go:37-87`). If the name is not available it adds a renamed import: "Ensure we have a fresh name."
    - Upstream skips only when a builtin is shadowed (`minmax.go:109-110,175-176` "min/max function is shadowed"). Tricorder's `PredeclaredAt` matches that.
  - No custom standard: nothing in go-standards, and no DRY duplicate (the five rules hold no copy of the check).
  - Gating as the 4b rules do loses findings. Probe `probe/sh/sh.go`: `sliceindex` reports with `slices` shadowed (`:5`), while `cmpor` silently skips a shadowed `cmp` (`:25`; the control `:33` is reported).
  - The roadmap text is stale: `boundarycopy` also uses `PackageAt` (`boundarycopy.go:232`), and it falls back to a generic message rather than skipping.
- What to do (researched replacement objective): never gate a diagnostic on whether a std package name is free at the report position; gate only a SuggestedFix.
  - The five 4a rules stay as they are.
  - `cmpor` (`cmpor.go:98`), `oncefunc` (`oncefunc.go:132`) and `sortedkeys` (`sortedkeys.go:63`) stop skipping on a shadowed name. Size S, plugin analyzers.
  - D4's `slices.Index` fix follows the rule stated in D4.
- Unverified: how many findings the three skipping rules would add on the corpora.

### D6: Must*-initialized package vars need no `//nolint:gochecknoglobals`
- Objective: a hoisted `template.Must(...)` (any `Must*` initializer) is not reported as a global (D178). The roadmap says "a tricorder replacement for gochecknoglobals".
- Step: 1
- Verdict: APPLY, with a cheaper mechanism than the roadmap names (see What to do).
- Evidence:
  - `$GOROOT/src/text/template/helper.go:19-23`: Must "is intended for use in variable initializations such as `var t = template.Must(template.New("name").Parse("text"))`".
  - Google decisions "Must functions": `var DefaultVersion = MustParse("1.2.3")`, commented "Package level "constant"".
  - Google best practices "Global state": safe when "The global state is logically constant."
  - gochecknoglobals v0.2.2 allows only `regexp.MustCompile` (`checknoglobals/check_no_globals.go:68-69`). It has no golangci-lint settings, and golangci-lint v2.14.0 and v2.15.0 both pin v0.2.2.
  - golangci-lint v2.14.0 supports `source:` exclusions: `pkg/config/base_rule.go:14`, matched against the issue's line in `processors/base_rule.go:81-87`, unanchored and case-sensitive.
  - Probe with the rule below: `grouped`, `typed`, `lower` (mustInt) and `tmpl` are silenced. `notMust`, `mustard` and a line-broken `var split =\n template.Must(…)` stay reported. So the rule never exempts more than the stated objective.
- What to do: S, baseline config plus docs.
  - Add to `config/golangci.yml` `linters.exclusions.rules`:
    `# deviation: a Must* initializer runs once at package initialization (go-standards §5.4; text/template Must doc; GD#must-functions).`
    `- linters: [gochecknoglobals]`
    `  source: '^\s*(var\s+)?\w+(\s+[^=]+)?\s*=\s*(\w+\.)?[Mm]ust([A-Z0-9]\w*)?\('`
    The name test mirrors `panicident.IsMust`.
  - Drop the nolint sentence from `docs/proposed/go-standards.md:294` §5.4. Copying it to `~/.config/reference` needs jacaudi's yes (D72).
  - Update RULES.md GS-18 and the roadmap.
  - **Why not the stated replacement analyzer:**
    - It would have to re-implement gochecknoglobals and its four config exclusions (cmd/, tests, `^Analyzer`, commit/date).
    - Every fleet `//nolint:gochecknoglobals` would have to become `//nolint:tricorder`.
    - The project rule is to prefer configuring an existing linter.
  - **Land after or with D8:** the exclusion also silences `var filesTmpl = template.Must(template.ParseFiles(…))` (probe), which today only gochecknoglobals reports.
- Unverified:
  - Whether exclusion rules run before the nolint processor. If they do, an existing `//nolint:gochecknoglobals` on a Must line becomes a nolintlint "unused" finding; the three corpora have 0 such directives.
  - The Google quotes came through WebFetch.

### D7: Fold forbidigo's slog patterns into `libloglevel`
- Objective: move `^slog\.(Info|Warn|Error)(Context)?$` and `^slog\.Logger\.(…)$` (`config/golangci.yml:393-396`) into `libloglevel` (D179).
- Step: 2
- Verdict: APPLY
- Evidence:
  - DRY tier A (`~/.claude/rules/engineering-principles.md`: "config values, external contracts … two copies is enough"). The "library code" boundary for GS-27 is written twice:
    - forbidigo's path exclusion `(^|/)cmd/` with `text: must not log at Info` (config exclusions);
    - `libloglevel.go:35-37,52-66` (package main or a cmd segment). Its own Doc calls it "forbidigo's boundary for the same rule".
  - The two copies already disagree. Probe `probe/main.go` (root `package main`): forbidigo reports `slog.Info` at `:11` as "library code must not log at Info+", while `libloglevel` exempts `slog.Log(ctx, slog.LevelInfo, …)` at `:12`.
  - go-standards §7 (`go-standards.md:363`, proposed) puts CLI binaries outside "library code", so tricorder's boundary is the correct one. forbidigo (path-only) cannot express "package main", so it does not fully cover the rule, and the prefer-existing-linter rule does not apply.
  - D179 was a Default (scope) decision, not a jacaudi ruling.
- What to do: M, plugin analyzer plus baseline config.
  - `libloglevel` also reports calls and other uses (method or function values) of `log/slog.{Info,Warn,Error}{,Context}` and `(*log/slog.Logger).{Info,Warn,Error}{,Context}`, under its existing boundary. forbidigo matches identifiers and selectors, not just calls (forbidigo v2.3.1 `forbidigo.go:224-225`), so this keeps parity.
  - Message: the existing `library code logs at <L> via <fn>; return the error, or log at Debug, and let the caller decide (go-standards §7)`.
  - Delete the two forbidigo patterns and the cmd/ forbidigo `text:` exclusion. Update RULES.md GS-27, TR-libloglevel and the Doc string.
  - A `package main` outside `cmd/` (root, `examples/<name>/`, D24) stops being reported; that is correct.
  - Fleet `//nolint:forbidigo` on slog lines become `//nolint:tricorder // libloglevel: …`. The three corpora have 0; e2e has no forbidigo slog golden lines.
- Unverified: the fleet-wide nolint count beyond the three corpora.

### D8: `mustcall` reports a package-level `template.Must(template.ParseFiles(…))` in library code
- Objective: report the hoisted file read at package level. Today `mustcall` checks function bodies only.
- Step: 1 (step 2 also satisfied)
- Verdict: APPLY
- Evidence:
  - Uber "Avoid init()" (https://github.com/uber-go/guide/blob/master/style.md): "Avoid accessing or manipulating global or environment state, such as … working directory" and "Avoid I/O, including both filesystem, network, and system calls."
  - Spec `go_spec.html:8415-8417`: "Package initialization—variable initialization and the invocation of init functions—happens in a single goroutine", so var initializers run in the same phase as `init`. This is my inference, stated as such.
  - `$GOROOT/src/cmd/go/internal/test/test.go:1673` `cmd.Dir = a.Package.Dir`, so an importer's tests run in another directory and the relative read panics at package initialization.
  - Step 2: `go-standards.md:190` (§4.5, Must* "exist for compile-time-known inputs") and `:294` (§5.4, "fixed at build time (constants, //go:embed data)").
  - Source: `mustcall.go:47-63` walks only `FuncDecl` bodies. Probe `probe/lib/lib.go:11` is not reported by `mustcall` (only gochecknoglobals reports it).
  - 0 corpus hits; the rule is preventive, as the project goal allows.
- What to do: S, plugin analyzer `mustcall`.
  - In packages not named `main` (non-test files), inspect package-level `var` values. For a `Must*` callee where `allFixed` and `readsFiles` both hold, report at the call: `<call> reads files relative to the working directory at package initialization; embed them with //go:embed and parse them with template.ParseFS (go-standards §5.4)`.
  - No other class at package level. A library `init` is already reported by gochecknoinits (baseline).
  - Fixtures: text and html/template with ParseFiles and ParseGlob in a library; a package main control; a `ParseFS`+embed control.
  - Update the Doc string and RULES.md TR-mustcall. Land before or with D6.
- Unverified: none.

### D9: golangci-lint cache-salt defect (`dirhash.go:62`)
- Objective: report upstream that `golangci-lint custom`'s version hash ignores plugin subdirectories (D171). The roadmap says this needs jacaudi's explicit permission.
- Step: 1
- Verdict: ASK
- Evidence:
  - Defect: golangci-lint v2.14.0 `pkg/commands/internal/dirhash.go:61-63`: `os.Lstat(filepath.Join(dir, "go.mod"))` tests the root, not the walked `file`. The root has a go.mod, so every subdirectory is skipped. The x/mod original tests the walked directory (`zip/zip.go:989` `filepath.Join(filePath, "go.mod")`).
  - The hash becomes `main.version` (`builder.go:181,191,253-273`), which is the cache salt (`commands/run.go:212,625-653`, `computeBinarySalt` returns the version).
  - Still present in v2.15.0 (same line) and on upstream's default branch (contents API, 2026-11-09). The latest release is v2.15.0.
  - The line was introduced by PR #6100 (fixes #6099).
  - Searching gh issues and PRs for "dirhash", "dirhash.go", "custom cache", "hashDir submodules", "custom-gcl stale cache" and three other phrasings found no duplicate.
  - The bug template requires "a binary release within 2 latest releases" (`.github/ISSUE_TEMPLATE/bug_report.yml`).
  - Related: v2.15.0 fixed the version-pinned case (CHANGELOG "fix: compute custom version hash with module versions", PR #6827; `builder.go:256-261` hashes `Module@Version`). So roadmap.md:236-238 ("Consumer lint cache") is stale once the pin moves to v2.15.0.
- What to do: S.
  - **Question:** "May a bug be filed on golangci/golangci-lint, as jacaudi, reporting that `dirhash.go:62` checks the root's `go.mod` instead of the walked directory's, so `golangci-lint custom`'s version hash (the lint-cache salt) ignores every subdirectory of a `path:` plugin?"
  - **Recommendation:** yes. File an issue with a minimal repro on v2.15.0, optionally with a one-token PR (`dir` → `file`). Keep D171's `bin/gcl-cache` workaround until a fixed release is pinned. Note that jacaudi chose "not reported" on 2026-10-16, so this reverses that call.
  - Nothing was filed or commented.
- Unverified: a behavioural repro on v2.15.0 (the source line is identical); GitHub Discussions were not searched.

## Summary

| ID | Step | Verdict | Size | Lands in |
|---|---|---|---|---|
| D1 | 2 | APPLY | M | plugin `clearloop` + `internal/stmtident`; RULES.md GS-68; docs/proposed/modern-go-guidelines.md |
| D2 | 1 | APPLY | M | plugin `newval`; RULES.md |
| D3 | 2 | APPLY | M | plugin `newval` |
| D4 | 1 | APPLY | M | plugin `clearloop`, `sliceindex` |
| D5 | 3 | DROP→RESEARCHED | S | plugin `cmpor`, `oncefunc`, `sortedkeys` (plus D4's fix rule) |
| D6 | 1 | APPLY | S | baseline config; docs/proposed/go-standards.md §5.4; RULES.md GS-18 |
| D7 | 2 | APPLY | M | plugin `libloglevel`; baseline config; RULES.md GS-27 |
| D8 | 1 | APPLY | S | plugin `mustcall` |
| D9 | 1 | ASK | S | upstream issue (jacaudi's permission) |

**Step-3 items:** D5.
**ASK items:** D9, with the question and recommendation above.
**Ordering:** D8 before or with D6. D2 and D3 both touch `newval`. D4's `slices` import handling follows D5's researched rule.

**Claims not verified across the group:**
- Corpus churn for D1, D2, D3 and D5's replacement.
- golangci-lint's processor order for D6's nolintlint effect.
- That the probe binary is identical to d44891f.
- Google-style quotes obtained through WebFetch rather than a local copy.
- A D9 behavioural repro on v2.15.0, and a search of GitHub Discussions.

