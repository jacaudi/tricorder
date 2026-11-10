# Items (verbatim from docs/roadmap.md at d44891f)

## Group A — repo-structure checker (roadmap 'Separate sub-project: repo-structure checker')
These rules are not go/analysis rules, so they need a separate command or CI step. Not yet
designed.
- A1: no `pkg/`;
- A2: `cmd/<bin>/main.go`;
- A3: `examples/<name>/` as `package main` inside the main module, with a README (D24);
- A4: lowercase `taskfile.yml` + `.taskfiles/` per the github-actions-align contract (`task ci`;
  D11);
- A5: `.golangci.yml` at the repo root;
- A6: README section order (go-standards §11.1);
- A7: no `vendor/`;
- A8: `go mod tidy -diff` is clean;
- A9: `govulncheck` passes;
- A10: no cgo (`go list -f '{{.CgoFiles}}'`; depguard cannot do this, verified; RULES.md GS-36);
- A11: a cross-compile matrix;
- A12: `testdata/fuzz` committed.

## Group B — Phase 6 module-wide follow-ups
- B1: `tricorder-module` per-repo tuning: if disabling rules becomes common across the fleet, read
  tricorder's settings block and `run.build-tags` from the repo's existing `.golangci.yml`
  instead of `--disable`/`--tags` flags (D239).
- B2: Enable iface `unexported` (an unexported interface in an exported signature) in the baseline,
  after measuring its churn on the D58 corpora (D241).
- B3: A configured canonical alias map for UP-21 (importas or Kubernetes `hack/.import-aliases`
  style), when a fleet module imports versioned paths that need one (D243).
- B4: Baseline config `errcheck.exclude-functions: [errors.AsType]`, which removes the one
  `//nolint:errcheck` in `cmd/tricorder-module/main.go` (a config change, fleet-wide).
- B5: `TestGoModPins` asserts the three direct requires but not the indirect `pflag` and `mousetrap`
  pins (D250), so a `pflag` bump beyond golangci-lint's would pass.
- B6: Fleet integration of `tricorder-module`: its `go run …@vX` line in the fleet taskfile template
  (D247), and whether Renovate bumps a version in that line.


## Group C — naming/imports/docs (5dg-b) and tests/control flow (5dg-a)
- C1: A data-driven `pkgname` that reports a package whose name its importers shadow (D206); UP-17
  ships as a revive `package-naming` denylist.
- C2: Baseline duplicate pairs: gocritic `importShadow` with revive `import-shadowing`, revive
  `receiver-naming` with ST1006, revive `var-naming` with ST1003 (evidence pack §7).
- C3: `timeunit.lastWord` splits camel-case words by hand; `nameident.Words` now holds that knowledge.
- C4: `ptrparam` spells `!Foreign && !Local` where `ifaceident.Fixed` now exists.
- C5: `namerepeat.receiverNames` repeats `recvname.namedType`'s receiver-type steps (two copies;
  extract at a third).
- C6: `ifaceident`'s generic-interface matching binds type parameters without checking their
  constraints (it can only lose reports, in contrived code).
- C7: `blankimport`: revive `blank-imports` skips an uncommented blank import that follows another, so
  in a group whose first blank import is commented the rest surface only after it is moved.

**Tests, declarations and control flow (slice 5dg-a):**
- C8: `linebreak`: an `if`/`for`/`switch` header broken only inside a call's arguments
  (`if err := rows.Scan(\n…); err != nil`) is treated as a call site and not reported. Google's
  "an if statement should not be line broken" can be read to cover it; that reading adds about
  100 corpus lines (1/7/7 production, 17/7/62 tests) and needs jacaudi's decision.
- C9: `subtestname`: a `tt := tt` copy is not resolved, so names read through it are not checked.
- C10: `emptyslice` and `fieldcompare` each carry a small `identExprs` adapter; extract it at a third
  copy.

## Group D — modern idioms (Phase 4) and errors/config (5a)
- D1: `clearloop`: `clear(a[:])` for arrays (D144); `stmtident`'s index loops accept slices only.
- D2: `newval`: the composite-literal form (`x := T{…}; f(&x)` → `&T{…}`) and `var x T; … &x` →
  `new(T)` (D143).
- D3: `newval`: a non-constant initializer holding a keyed composite literal (`x := f(T{A: 1})`),
  whose field keys fail condition 5's scope lookup; and declarations in `case` and `select`
  clause bodies, which are never reported (`newval` only searches block statements).
- D4: D132's fix candidates: `clear(m)` for maps whose key type cannot hold NaN, and `slices.Index`.
  Only `newval` offers a fix today.
- D5: `objident.PackageAt` for the five slice-4a rules that name `slices`, `maps` or `bytes`
  (`sliceindex`, `minmaxloop`, `reverseloop`, `deletefunc`, `appendclone`); only `cmpor`,
  `oncefunc` and `sortedkeys` use it.

**Errors and config (slice 5a):**
- D6: A tricorder replacement for `gochecknoglobals` that knows `Must*` initializers, so a hoisted
  `template.Must(...)` needs no `//nolint:gochecknoglobals` (D178).
- D7: Folding forbidigo's slog patterns into `libloglevel` (D179).
- D8: `mustcall`: report a package-level `template.Must(template.ParseFiles(…))` in library code (the
  hoisted file read); `mustcall` checks function bodies only.
- D9: golangci-lint's cache-salt defect: `golangci-lint custom`'s version hash ignores
  subdirectories (`pkg/commands/internal/dirhash.go:62`; D171). Worked around locally, not
  reported upstream (jacaudi, 2026-10-16); filing it needs jacaudi's explicit permission.


## Group E — concurrency (5b)
- E1: Enable revive `forbidden-call-in-wg-go` (parked by the slice 5b recon).
- E2: Shared names: `gofatal` and `nogoinctor` each spell the `WaitGroup.Go`/`errgroup` method names,
  and `golife` and `mainexit` borrow `cobraident.FuncDecls`. Give both one neutral home.
- E3: `lockdefer`: recognize a `select` whose every clause unlocks, and a labeled `Lock`; stop
  reporting the re-`Lock` of an unlock-before-blocking loop (`mu.Unlock(); c.Wait(); mu.Lock()`),
  which D180 cites as Go canon.
- E4: `lockdefer`: `t.Fatal`, `t.FailNow` and `runtime.Goexit` are not counted as exits (design
  §7.1's exit list is closed).
- E5: `nocopy`: copies boxed into an interface parameter (`fmt.Println(*b)`) are not reported.
- E6: `nocopy`: a range over a type-parameter slice (`S ~[]bytes.Buffer`) is missed: `rangeValue`
  switches on the constraint's underlying interface.
- E7: `ctxerr`: functions whose job is to inspect cancellation (`context.Cause` classifiers) get the
  cancellation message; consider exempting them.
- E8: `ctxerr`: skip a declaration started with `go` and never called synchronously in non-test
  files (narrows design §7.9).
- E9: `ifaceident.Foreign` misses, which `ctxerr` reports as false positives: a method implementing
  an imported generic interface (`types.Identical` compares it with the uninstantiated `T`), and
  an interface declared by a consumer the implementor does not import.


## Group F — types and fmt (5c)
- F1: `ptrstringer`: operands nested in slices, maps or structs, and `slog` attributes, are not
  checked (addendum §2).
- F2: `printfstyle`: a tricorder wrapper fact, in the style of `typednilerr`'s, if
  `printf.Result.Kind`'s coverage of wrappers proves short.
- F3: `printfstyle`: `Result.Kind` on a wrapper declared in another package is proven under
  analysistest only; no e2e fixture calls one through `bin/custom-gcl`.
- F4: Erratum: addendum §5.8's "(as go/doc reads it)" one-spec rule contradicts go/doc
  (reader.go:374-377, 619-636); `typealias` and `testdouble` follow go/doc.
- F5: Shared callee text: `printfstyle`, `ptrstringer` and `ctxerr` each name a callee for their
  messages (`check` in `printfstyle` and `ptrstringer`, `callee` in `ctxerr`, which differs on
  a long selector); one `exprident` helper could serve all three, but it changes a shipped
  message.
- F6: `printfstyle`: D191 exempts `fmt.Sprintf` and `fmt.Appendf` by name, so a Sprintf-like wrapper
  (a helper that returns the formatted string) is still reported; narrowing it needs a rule for
  what makes a wrapper Sprintf-like.
- F7: Coverage fixtures the slice-5c task reviews asked for and the final review deferred: the
  untested shapes of Tasks 3.3, 4.2, 6.2, 7.4, 10.2 and 10.3.
- F8: `ptrparam`: `ifaceident.Local` is not tested against generic interface methods.
- F9: `timeunit`: a nested module's same-module declaration is not covered by a test (spec-level
  question, for jacaudi).
- F10: `blankvar`: the `var _ I = f()` advice drops `f`'s side effect (spec-level question, for
  jacaudi).
- F11: `blankvar`: the suggested zero value names a type from another package by its import path
  (`types.RelativeTo`), which is not valid Go source.
- F12: `timeunit`: a field whose defined type carries the unit (`type Seconds int`) is still
  reported; only the declaration's own name is checked.

---
