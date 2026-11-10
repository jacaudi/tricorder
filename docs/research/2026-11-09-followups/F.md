# Group F: types and fmt (slice 5c), run through the decision flow

Base: `main` at d44891f, extracted to `/tmp/p6-followups/F`. All probes live under `/tmp/p6-followups/F/probe/`:
- `mc` is a multichecker of the group's analyzers.
- `modpath` is a package-fact probe.
- `custom-gcl` is a copy of the main checkout's `bin/custom-gcl`, built 2026-11-08 07:33.

### F1: ptrstringer on nested operands and slog attributes
- Objective: Make `ptrstringer` check values nested in slices, maps or structs, and `slog` attribute values, not only direct operands.
- Step: 1
- Verdict: APPLY
- Evidence:
  - Effective Go #printing (https://go.dev/doc/effective_go): "If you need to print values of type T as well as pointers to T, the receiver for String must be of value type".
  - fmt prints nested values through the same method check, on a copy of type T. GOROOT go1.27.3 `src/fmt/print.go:758-762`: `if depth > 0 && value.IsValid() && value.CanInterface() { arg := value.Interface() … if p.handleMethods(arg, value, verb) {`.
  - slog's TextHandler formats Any values with fmt: `src/log/slog/text_handler.go:126`, `s.appendString(fmt.Sprintf("%+v", v.Any()))`. The JSONHandler calls `Error()` only when the value is an error (`json_handler.go:131-132`).
  - Probe `probe/f1`:
    - At runtime, `[]ID{id}` prints `[{7}]`, `Rec{ID: id}` prints `{{7}}` and `[]*ID` prints `[id-7]`.
    - The slog text handler prints `id={N:7} p=id-7`.
    - `ptrstringer` reports only the direct operand (`f1.go:19`).
- What to do: Extend `ptrstringer`. Size L (two shapes, about M each); lands in the plugin analyzer, plus a short addendum for the new messages.
  - (a) Nested values:
    - Walk the printed operand's type: slice and array elements, map keys and values, exported struct fields, and a pointer to a struct at depth 0.
    - Skip unexported fields: fmt never calls methods on them (`CanInterface` is false).
    - "pass a pointer" does not fit these shapes, so the message needs its own advice: hold `*T` in the container, or declare `String` on `T`. The second conflicts with recvcheck when T has pointer methods; the addendum has to decide.
  - (b) slog: check the values of key-value args, and of `slog.Any` and `slog.Group` attrs, in the `slog` package functions and the `*slog.Logger` methods.
  - Related shape, not in this item: `LogValue` declared only on `*T`.
- Unverified: I did not run JSONHandler; its behaviour is read from source. The `LogValuer` analog is untested.

### F2: printfstyle wrapper fact "if printf.Result.Kind's coverage proves short"
- Objective: Build a tricorder wrapper fact in the style of typednilerr's, if `Result.Kind` misses wrappers.
- Step: 3
- Verdict: DROP→RESEARCHED (needs re-verification)
- Evidence:
  - x/tools v0.50.0 `go/analysis/passes/printf/printf.go:72-73`: "Result is the printf analyzer's result type. Clients may query the result to learn whether a function behaves like fmt.Print or fmt.Printf."
  - The same package's `doc.go:70-130` says printf infers wrappers, local function values, and interface methods (in Go 1.26+ files) when an implementation is assigned in the interface's package.
  - Probes:
    - `probe/f3`, through `custom-gcl`: `dep.Warnf("ready")`, `dep.Warnf("name '%s'", name)` and `dep.Warnf("%v", id)` from another package are all reported.
    - `probe/f2`: an interface method call `l.Logf("ready")` is reported.
    - `probe/f2`: a local func-literal wrapper (`logf := func(format string, args ...any)…`) is not reported. `printident.Split` takes `*types.Func` only, and `Kind(fn *types.Func)` cannot be asked about a variable. A fact declared in another package would not reach that case either.
  - YAGNI: the condition the item names has not occurred, so there is no consumer.
- What to do: The researched standard is the x/tools printf `Result`, which already does this.
  - Replacement objective: no wrapper fact. Keep `Result.Kind`, and let F3's e2e fixture be the tripwire.
  - Reopen only if that fixture fails after a golangci-lint or x/tools bump.
  - Local func-literal wrappers remain a documented miss.
- Unverified: The probe binary was built before d44891f. `git log` shows printfstyle, ptrstringer and printident unchanged since then, but I did not confirm which commit the binary was built from.

### F3: printfstyle cross-package Result.Kind has no e2e fixture
- Objective: Add an e2e fixture that calls a printf wrapper declared in another package through `bin/custom-gcl`.
- Step: 2
- Verdict: APPLY
- Evidence:
  - go-standards §8: "Test-driven design is mandatory … You write code that conforms to tests."
  - Phase 5c addendum §10 lists this claim as "shown by reading the source, not by a run under custom-gcl".
  - Probe `probe/f3`: it works today. printfstyle reports at `f3.go:8`, `:9` and `:10`, and ptrstringer at `:10:18`.
- What to do: S; lands in `e2e/testdata/current`.
  - Add `e2e/testdata/current/printfdep/{doc.go,printfdep.go}` declaring `Notef(format string, args ...any)` and `Note(args ...any)`.
  - Call `printfdep.Notef("ready")` from `current/printfstyle.go` and add its `expected.txt` line.
  - List any incidental lines, as gate B6 requires.
  - Write the fixture from the Doc's claim ("wrappers in any package"), not from the code.
- Unverified: none.

### F4: Erratum, addendum §5.8 "(as go/doc reads it)"
- Objective: Correct the addendum's one-spec doc rule, which contradicts go/doc.
- Step: 1
- Verdict: APPLY
- Evidence:
  - GOROOT go1.27.3 `src/go/doc/reader.go:374-377`: `doc := spec.Doc; if doc == nil { // no doc associated with the spec, use the declaration doc, if any; doc = decl.Doc }`.
  - The same file at `:619-636` gives each spec in a group a fake declaration that carries `d.Doc`.
  - The code already follows go/doc: `internal/docident/docident.go:5-20`.
  - Addendum §5.8 (lines 383-385) still says "or the `GenDecl`'s when the declaration has one spec and the spec has none (as go/doc reads it)", and §5.9 (line 398) points to it.
- What to do: S; lands in docs.
  - Add a dated in-place erratum at addendum §5.8 that states go/doc's rule and cites the 5c handoff ruling 16. This follows the repo's in-place amendment-pointer practice.
  - Then delete the roadmap bullet.
- Unverified: none.

### F5: One shared callee namer for printfstyle, ptrstringer and ctxerr
- Objective: Extract one `exprident` helper that names a call's callee in messages, accepting that a shipped message changes.
- Step: 2
- Verdict: APPLY
- Evidence:
  - DRY tier A ("one named algorithm verbatim"):
    - `printfstyle.go:295-298` and `ptrstringer.go:148-151` are identical. They implement addendum §5.1's rule ("When `exprident.Print` returns `…` … the bare names").
    - `ctxerr.go:110-118` is a variant that prints `….Sel`.
    - A fourth site, found by searching: `libloglevel.go:43` prints `exprident.Print(call.Fun)` with no fallback.
  - Extraction gate: the shared knowledge is how a tricorder message names a call's callee, and it changes when that message convention changes.
  - The message change is cheap. Goldens carry no message text (D45), and `current/expected.txt` holds only `rule: file:line`.
  - The existing fixtures show the divergence:
    - `ctxerr/testdata/a/a.go:103` expects "calls …\.DeleteUnusedByUser".
    - `printfstyle/testdata/a/nothing.go:63` expects "Infof … call Info".
- What to do: S; lands in `internal/exprident`, three or four analyzers and their wants, plus an amendment to addendum §5.1's message sentence.
  - Add `exprident.Callee(fun ast.Expr) string`.
  - I recommend ctxerr's form: `….Name` for a selector that is too long, the identifier's own name, and stripping index expressions. It works for function values, which have no `*types.Func`, and it marks the elision.
  - Use it in printfstyle, ptrstringer, ctxerr and libloglevel.
  - Update the long-callee wants: `printfstyle nothing.go:63`, `ptrstringer a.go:55`, and a new libloglevel case.
- Unverified: I did not probe libloglevel's long-callee output; I only read the code.

### F6: printfstyle exempts Sprintf/Appendf by name, not Sprintf-like wrappers
- Objective: Narrow UP-106 so a wrapper that returns the formatted text is exempt, as `fmt.Sprintf` is.
- Step: 1
- Verdict: APPLY
- Evidence:
  - Google decisions #use-percent-q (raw `go/decisions.md:2733-2735`): "Using `%q` is recommended in output intended for humans where the input value could possibly be empty or contain control characters."
  - D191 already limits UP-106 to human-output calls. A function that returns the text, rather than printing it, is in the same position as Sprintf.
  - Probe `probe/f6`: `sqlf("SELECT * FROM t WHERE n = '%s'", name)` is reported at `f6.go:15`, while `fmt.Sprintf` with the same text is not.
- What to do: S; lands in the plugin analyzer.
  - Replace the by-name check (`printfstyle.go:104`) with a signature test: skip when the callee's first result has underlying type `string` or `[]byte`. This covers `fmt.Sprintf`, `fmt.Appendf` and their wrappers.
  - Errorf-kind calls (which return `error`) stay reported, as today.
  - Update the Doc, D191's RULES wording, and add a fixture.
- Unverified: none.

### F7: Deferred slice-5c coverage fixtures (Tasks 3.3, 4.2, 6.2, 7.4, 10.2, 10.3)
- Objective: Add the fixtures the task reviews asked for.
- Step: 2
- Verdict: APPLY
- Evidence:
  - go-standards §8 (TDD mandatory).
  - Each shape is a plan ruling with no test. I confirmed each is absent from testdata by grep:
    - **constbytes:** a store to a for-init variable; a qualified `pkg.V` store; an inner loop's Post judged against the outer loop; an outer-body variable assigned in an inner loop.
    - **blankvar:**
      - ruling 36: multi-name `var _, _ I = …` and `var _, _ = a, b`;
      - ruling 39: `var _ pair` (a named array);
      - ruling 41: `new(expr)`;
      - ruling 42: a named pointer type giving `T(nil)`.
    - **boundarycopy:** ruling 53's `:=` redeclaration, and reassign-after-store (`t.f = b; b = nil`).
    - **timeunit:** ruling 72's `*time.Time` receiver, and ruling 71's non-`:=` loop variable.
    - **ptrparam:**
      - a value use from `gen.go` (today `gen.go` holds only a generated function);
      - ruling 98: a bound literal with an Option result.
- What to do: M; lands in those five analyzers' `testdata/a`.
  - Write each fixture from the ruling's text, not from the code's output. Where the code disagrees, change the code; this keeps §8's "code conforms to tests".
  - Do the blankvar fixtures after F11, which changes their messages.
- Unverified: I did not run each shape to see current behaviour.

### F8: ptrparam: ifaceident.Local untested against generic interface methods
- Objective: Pin, at the ptrparam level, that a method implementing a local generic interface is skipped.
- Step: 2
- Verdict: APPLY
- Evidence:
  - go-standards §8.
  - Probe `probe/f8`: `func (ints) Read(p *int) int`, which implements the local `Reader[int]`, is not reported. `func (loose) Read(p *string) int` is reported. Behaviour is correct.
  - `ifaceident` covers generic `Local` only through `Fixed` (`internal/ifaceident/testdata/fixed/generic.go:18-29, 67-75`). Its direct `a` testdata has no generic case, and `ptrparam` has no generic-interface fixture.
- What to do: S; lands in the plugin testdata.
  - Add a local generic interface, an implementer (no want) and a mismatched control to `ptrparam/testdata/a`.
  - Optionally add a generic `not foreign, local` case to `internal/ifaceident/testdata/a/a.go`.
- Unverified: none.

### F9: timeunit: a nested module's declaration counted as same-module (spec-level, for jacaudi)
- Objective: Cover the nested-module case with a test, deciding first what the test should expect.
- Step: 1 (plus jacaudi's own ruling D193)
- Verdict: APPLY. The flow settles it; no ASK.
- Evidence:
  - go.dev/ref/mod:
    - "Files within directories containing `go.mod` files, other than the module root directory, are ignored when creating zip files, since they are not part of the module."
    - "Module zip files do not include the contents of `vendor` directories or any nested modules (subdirectories that contain `go.mod` files)."
  - D193 (jacaudi, Q13): "other modules are skipped".
  - `timeunit.go:142-148` decides membership by path prefix.
  - Probe `probe/f9`: `sub.Store.TTL (declared in sub.go:5) holds a duration…` is reported at `use/use.go:15`, although `m/sub` has its own `go.mod`.
  - x/tools `go/analysis/doc.go` (Facts section): "associate facts of these types with objects … or with the package as a whole".
  - Probe `probe/modpath` (singlechecker, go/packages): a package fact records `module=m/sub` for the nested module and `module=m` for `m/decl`.
  - golangci-lint v2.14.0:
    - `pkg/goanalysis/runner.go:153-170` runs fact-using analyzers on dependencies.
    - `runner.go:317` takes diagnostics from root actions only.
    - typednilerr already ships a fact this way.
- What to do: M; lands in the plugin analyzer and the 5c addendum §5.7.
  - timeunit gains `FactTypes: []analysis.Fact{new(moduleFact)}` and exports `{Path: pass.Module.Path}` on each pass.
  - `sameModule` compares the imported fact's path with `pass.Module.Path`.
  - Add a fixture: `testdata/a/sub` (module `a/sub`, with a replace in `a/go.mod`), plus a conversion in `use` with no want.
  - Amend §5.7's definition of "same module".
  - Cost: timeunit's walk now also runs on dependency packages.
  - Fallback if jacaudi rejects the fact: keep the prefix test, pin it with the same fixture expecting the report, and list it as a known false positive.
  - Counter-argument for the controller: a nested module's field that flows only in the parent module is reported nowhere after the fix. D193's module boundary accepts that, as it does for sibling modules (`ab`).
- Unverified:
  - That golangci-lint fills `Module.Path` per package for a replaced nested module, and propagates this fact. Verified only under the go/packages driver; printf's fact path through golangci-lint is verified by F3.
  - The runtime cost on dependencies, which I did not measure.

### F10: blankvar: the `var _ I = f()` advice drops f's side effect (spec-level, for jacaudi)
- Objective: Decide whether blankvar keeps reporting a call on the right-hand side, given that the zero-value advice drops the call.
- Step: 1 and 2
- Verdict: APPLY. The flow settles it; no ASK.
- Evidence:
  - Uber, `src/interface-compliance.md:54-55`: "The right hand side of the assignment should be the zero value of the asserted type."
  - Uber, `src/init.md:16-20`: code with side effects "likely belongs as a helper to be called as part of `main()` … libraries … should … not perform 'init magic'."
  - go-standards §5.4: no `init()`, and "build lookup tables with pure `var x = f()` expressions".
  - go-standards §12: the assertion form is `var _ I = (*T)(nil)`.
  - Probe `probe/f11`, line 14: `_ fmt.Stringer = st.Register(&st.Handler{})` is reported, and the advice silently drops `Register`.
- What to do: S; lands in the plugin analyzer, the Doc and the RULES row.
  - Keep the report.
  - For the call form only, add a clause naming the callee, along the lines of "if `<callee>` must run for a side effect, call it from main or a constructor instead (Uber: avoid init())".
  - At function level (plan ruling 37), say "keep the call as its own statement".
- Unverified: none.

### F11: blankvar's zero value names another package's type by import path
- Objective: Print the suggested zero value as valid Go source.
- Step: 1
- Verdict: APPLY
- Evidence:
  - Go spec, Qualified identifiers (GOROOT `doc/go_spec.html`): "A qualified identifier is an identifier qualified with a package name prefix" and `QualifiedIdent = PackageName "." identifier .`
  - `go/types/typestring.go:33-34`: `RelativeTo` "fully qualifies members of all packages other than pkg" (by path).
  - x/tools prints types into code text with a per-file qualifier: `modernize/errorsastype.go:112` calls `typesinternal.FileQualifier(file, pass.Pkg)`, defined in `internal/typesinternal/qualifier.go:26-53`.
  - Probe `probe/f11`: `use the zero value (*example.com/f11/inner/store.Handler)(nil)`, although the file imports that package as `st`.
- What to do: S; lands in the plugin analyzer and `internal/objident`.
  - Add a file qualifier in `internal/objident`, beside `ImportName`. It returns the name the file binds for the package, else the package name, and "" for the own package or a dot import.
  - blankvar uses it for both `<T>` and `<zero>`.
  - Add a fixture with a renamed non-stdlib import.
  - Edge case: a type whose package the file does not import falls back to the package name, so the user must add the import.
  - The other analyzers that print types by path do so in prose, not code; leave them. Cosmetic, parked: ptrstringer prints "a example.com/… value".
- Unverified: none.

### F12: timeunit reports a field whose defined type carries the unit (`type Seconds int`)
- Objective: Stop reporting a declaration whose defined type's name carries a unit.
- Step: 3
- Verdict: DROP→RESEARCHED (needs re-verification)
- Evidence:
  - Uber, `src/time.md:123-124`: "When it is not possible to use `time.Duration` in these interactions, use `int` or `float64` and include the unit in the name of the field."
  - Kubernetes API conventions, used for direction only: "Units must either be explicit in the field name (e.g., `timeoutSeconds`), or must be specified as part of the value (e.g., `resource.Quantity`)." A `Seconds int` serializes as a bare number, so it is neither.
  - No Go-team or Google source exempts unit-typed fields: I searched Google's decisions, best-practices and guide. go-standards is silent.
  - Probe `probe/f12`: `Timeout holds a duration as Seconds with no unit in its name…` is reported.
- What to do: The researched standard keeps the report.
  - Replacement objective: no exemption.
  - Reword timeunit's Doc and `doc.go`, which list this as a "known false positive" (`timeunit.go:42-44`), to say it is reported on purpose: internally the value should be a `time.Duration`, and at an external boundary the field name carries the unit.
  - Size S; lands in docs.
- Unverified: none.

### Summary table

| ID | Step | Verdict | Size | Lands in |
|---|---|---|---|---|
| F1 | 1 | APPLY | L | plugin `ptrstringer` + addendum |
| F2 | 3 | DROP→RESEARCHED | — | none (rely on printf `Result`; F3 pins it) |
| F3 | 2 | APPLY | S | `e2e/testdata/current` |
| F4 | 1 | APPLY | S | docs (5c addendum §5.8, roadmap) |
| F5 | 2 | APPLY | S | `internal/exprident`, printfstyle, ptrstringer, ctxerr, libloglevel |
| F6 | 1 | APPLY | S | plugin `printfstyle` |
| F7 | 2 | APPLY | M | testdata of constbytes, blankvar, boundarycopy, timeunit, ptrparam |
| F8 | 2 | APPLY | S | `ptrparam` testdata (optionally `ifaceident`) |
| F9 | 1 | APPLY | M | plugin `timeunit` + addendum §5.7 |
| F10 | 1+2 | APPLY | S | plugin `blankvar` message |
| F11 | 1 | APPLY | S | plugin `blankvar` + `internal/objident` |
| F12 | 3 | DROP→RESEARCHED | S | docs (timeunit Doc) |

- **Step-3 items:** F2, F12.
- **ASK items:** none. F9 and F10 were settled by the flow.
- **Ordering:**
  - F5 before F6 (both edit printfstyle).
  - F11 before F7's blankvar fixtures.
  - F10 and F11 together (both change blankvar's message).
  - F9 touches timeunit with group C's C3.
  - F2's replacement depends on F3.
