# go-tricorder rules

Every rule go-tricorder's lint setup knows about: where it comes from, what enforces it, and how
far. Enforcement comes from a linter in the baseline config (`config/golangci.yml`) or from a
tricorder analyzer. "go-standards" in the tables is the personal Go standards document; its
proposed corrections are in [`docs/proposed/go-standards.md`](docs/proposed/go-standards.md).

The rows come from the research in [`docs/research/`](docs/research/) and from the decisions in
the design documents:
[Phase 1](docs/designs/2026-09-27-go-tricorder-design.md) (D1–D42),
[Phase 2](docs/designs/2026-09-28-go-tricorder-phase2-design.md) (D43–D56),
[Phase 3](docs/designs/2026-09-28-go-tricorder-phase3-design.md) (D57–D130),
[Phase 4](docs/designs/2026-10-14-go-tricorder-phase4-design.md) (D131–D151), and
[Phase 5](docs/designs/2026-10-16-go-tricorder-phase5-design.md) with its
[slice 5a.1](docs/designs/2026-10-16-go-tricorder-phase5a1-addendum.md) and
[slice 5c](docs/designs/2026-10-18-go-tricorder-phase5c-addendum.md) addenda (D152–D202).
A row changes in the same commit as the analyzer or config change that moves it (roadmap,
Maintenance).

**Columns.** Every rule table has the same six columns.
- **ID:** the row's prefix names its section. `TR-` go-tricorder analyzers, one per rule, with a
  `tr-<rule>` anchor that the analyzer's URL points at · `GS-` go-standards and modern-Go rules,
  in `coverage.md` order · `SR-` samber-review additions (`samber-review.md` §3 `#`) · `EG-`
  Effective Go practices (`effective-go-audit.md` §5 IDs) · `UP-` upstream style-guide rules, in
  `upstream-rules.md` order. The last table uses `C01`–`C17` for conflicts between upstream
  guides.
- **Rule:** what the rule asks for.
- **Source(s):** where it comes from: a go-standards or modern-go-guidelines section, an upstream
  guide anchor, and the design decisions (`D<n>`) and sections that shaped it.
- **Enforced by:** the linter, linter setting or tricorder analyzer that reports it. `—` means
  nothing does; `missing:` names the clauses nothing reports yet, often with their phase.
- **Status:** one of the values below.
- **Phase:** for an ENFORCED row, the phase that completed it (`P1 (baseline)` when an existing
  linter in the Phase 1 baseline config covers it); for a PARTIAL row, the phase planned for its
  missing clause; for a GAP row, its planned phase. `—` means nothing is planned: the missing
  clause is declined or not statically decidable, or the row is DECLINED or NOT-STATIC.
  `unscheduled` means a clause is wanted but no phase holds it yet. A few NOT-STATIC rows name
  where the check lives instead (`repo checker`, `go-standards text`, the taskfile), and UP-82
  names the phase that revisits it (`P6`).

**Status values.**
- `ENFORCED`: every statically checkable clause is reported. A clause no static check can judge
  is noted, not counted.
- `PARTIAL`: some clauses are reported; the Enforced by cell names what is missing.
- `GAP`: nothing reports it yet; the Phase cell says which phase will, or `unscheduled`.
- `NOT-STATIC`: go/analysis cannot check it. Standards text, CI or the repo-structure checker
  carries it.
- `DECLINED`: deliberately not enforced; the cell cites the decision.

Phase 2 retired `UNMAPPED`; `TestUpstreamStatusMatchesEvidence` rejects it.

**Suppression.** Suppress a tricorder finding only with `//nolint:tricorder // <rule>: <why>`;
`//nolint:<rule>` does not work. A repo can switch a rule off with `disable: [<rule>]` in the
plugin settings.

## go-tricorder analyzers

One row per analyzer in `All()` (`tricorder.go`). golangci-lint reports each one as the linter
`tricorder`, with the rule ID as the message prefix. The tables below name the analyzer as
`tricorder <rule>` where one enforces their row.

| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-appendclone"></a>TR-appendclone | `append(s[:0:0], s...)` / `append([]T(nil), s...)` → `slices.Clone` / `bytes.Clone` (no auto-fix) | modern-go-guidelines Go 1.21; D132, D137; Phase 4 design §5.6 | tricorder `appendclone` | ENFORCED | P4 |
| <a id="tr-assertreuse"></a>TR-assertreuse | testify `assert.New(t)` / `require.New(t)` value bound to a parent test and used inside a `t.Run` subtest | samber/cc-skills-golang `testing SKILL.md:121`; go-standards §8.2; Phase 3 design §7.4 | tricorder `assertreuse` | ENFORCED | P3 |
| <a id="tr-benchloop"></a>TR-benchloop | Suggest `for b.Loop()` over a `b.N` loop (no auto-fix) | modern-go-guidelines Go 1.24; D7, D142; design §6.9; Phase 4 design §7.2 | tricorder `benchloop` | ENFORCED | P1 |
| <a id="tr-blankvar"></a>TR-blankvar | Interface assertion `var _ I = v` (at any level; `I` an interface type, not a type parameter) whose `v` builds a value: `&T{…}`, `new(T)`, a non-empty composite literal, or a call that is not a conversion and returns a non-interface value → the zero value (`(*T)(nil)`, `T{}`, `T(nil)`, `T(0)`, `T("")` or `T(false)`, by `v`'s type); `nil`, conversions and `T{}` are not reported. Debug placeholder that silences the compiler: a package-level `var _ = x` with `x` an identifier or selector, a package-level `var _ T` with no value, or a function-scope `_ = x` of a local variable → use `x` or delete it. Not reported: `var _ = f()` (a side effect), `var _ T` of an array type (an array-length assertion), `_ = x[i]` (a bounds-check hint), `_ = p` of a parameter, result or receiver (it marks `p` unused on purpose), and specs or assignments with more than one name; `_test.go` files included | U#verify-interface-compliance, Effective Go #blank_unused; D200; Phase 5c addendum §5.4 | tricorder `blankvar` | ENFORCED | P5 |
| <a id="tr-boundarycopy"></a>TR-boundarycopy | A method whose body, outside function literals, calls `Lock` or `RLock` on a `sync.Mutex` / `sync.RWMutex` reached from the receiver (`r.mu`, `r.inner.mu`, or `r` embedding it) and returns a slice or map receiver field directly (`return r.f`; each such result) → return a copy; an exported method (any receiver type) that assigns a non-variadic slice or map parameter directly to a receiver field (`r.f = p`, function literals included), unless the body reassigns the parameter → store a copy. On go1.21+ files the advice names `slices.Clone` / `maps.Clone` when the package name is free or imported at the report. Constructors, struct literals (`&T{f: p}`), unlocked returns (Uber's "be wary" is judgement; diyddns `WebAuthnID` satisfies an interface) and copies (`slices.Clone`, `maps.Clone`, `append([]T(nil), p...)`) are not reported; `_test.go` files included. Known false positive (D153): a setter documented as taking ownership of its argument; suppress with `//nolint:tricorder // boundarycopy: <why>` | U#copy-slices-and-maps-at-boundaries; D153, D192; Phase 5c addendum §5.6 | tricorder `boundarycopy` | ENFORCED | P5 |
| <a id="tr-buildererr"></a>TR-buildererr | Builder (a struct with `Build` and a chain method returning it) that returns an error mid-chain, or records errors in an `error`/`[]error` field while `Build` returns no error | go-standards §5.2; Phase 3 design §8.4 | tricorder `buildererr` | ENFORCED | P3 |
| <a id="tr-chandir"></a>TR-chandir | Bidirectional channel parameter used in one direction → `chan<-` / `<-chan` | go-standards §13; Google best practices #channel-direction; design §6.3 | tricorder `chandir` | ENFORCED | P1 |
| <a id="tr-clearloop"></a>TR-clearloop | Loop that deletes every key of a map or zeroes every element of a slice → `clear` (no auto-fix) | modern-go-guidelines Go 1.21; D132, D144, D146; Phase 4 design §5.1 | tricorder `clearloop` | ENFORCED | P4 |
| <a id="tr-cmpor"></a>TR-cmpor | `if x == <zero> { x = d }` default on a local, singly or in a chain → `cmp.Or` (no auto-fix) | modern-go-guidelines Go 1.22; D132, D138; Phase 4 design §6.1 | tricorder `cmpor` | ENFORCED | P4 |
| <a id="tr-cobractx"></a>TR-cobractx | Cobra handler that calls `context.Background()` or `context.TODO()` → use `cmd.Context()` | GD#contexts, GB#complex-command-line-interfaces; go-standards §6; Phase 3 design §6.5 | tricorder `cobractx` | ENFORCED | P3 |
| <a id="tr-cobrahelp"></a>TR-cobrahelp | `cobra.Command` `Short` that ends with a period or starts lower-case; runnable command without `Long` or `Example` | go-standards §6.2; D109; Phase 3 design §6.3 | tricorder `cobrahelp` | ENFORCED | P3 |
| <a id="tr-cobraout"></a>TR-cobraout | Cobra handler that writes to `os.Stdout`, `os.Stderr`, `fmt.Print*` or `print`; root command executed without `SilenceUsage: true` | go-standards §6, §6.3; D18, D104, D105; Phase 3 design §6.4 | tricorder `cobraout` | ENFORCED | P3 |
| <a id="tr-cobrarune"></a>TR-cobrarune | `cobra.Command` sets `Run` instead of `RunE` | go-standards §6; design §6.1 | tricorder `cobrarune` | ENFORCED | P1 |
| <a id="tr-cobravar"></a>TR-cobravar | Package-level `cobra.Command` / `*cobra.Command` var → build it in a `newXxxCmd()` constructor | go-standards §6; Phase 3 design §5.1 | tricorder `cobravar` | ENFORCED | P3 |
| <a id="tr-constbytes"></a>TR-constbytes | `[]byte(c)` with `c` a constant string (`[]byte` or an alias of it; a named byte-slice type is not matched) in the body of a `for` or `range` statement of the same function (a conversion in a function literal counts only for a loop inside the literal), whose result escapes syntactically on every iteration: an argument of a call through an interface method (a type parameter's included) or a func-typed variable, field or parameter; assigned to a package-level variable, a variable declared before the loop body (range and `for` variables included), a map or slice element, or a field, except a field of a struct or array declared in the loop body and reached without a dereference (it stays on the stack); an element (not spread) of `append`; sent on a channel → convert it once before the loop (every use then shares one array, so no receiver may modify it). Arguments of concrete functions and methods (`bytes.Equal`, `(*bytes.Buffer).Write`, `append(dst, b...)`) and a conversion in a `return` are not reported; `_test.go` files included. Known false positives (D153): an interface call the compiler devirtualizes; a func variable bound to a concrete closure (diyddns `hub_test.go:105`); suppress with `//nolint:tricorder // constbytes: <why>`. Known miss: a concrete callee that stores or boxes its argument (`fmt.Println`) | U#avoid-repeated-string-to-byte-conversions; D200; Phase 5c addendum §5.3 | tricorder `constbytes` | ENFORCED | P5 |
| <a id="tr-ctxerr"></a>TR-ctxerr | Function declaration with a `context.Context` parameter and no `error` result whose body, outside function literals, reads `ctx.Err()` or `context.Cause` (cancellation message), or calls a function, method or function value that takes a `context.Context` and returns `error` last (swallows message, naming the callee); skips methods whose name and signature match a method of an exported interface in a directly imported package (a `slog.Handler`'s `Enabled`) and functions with a parameter that can stop a test (`*testing.T`, `testing.TB`); `ctx.Done()` alone, `ctx.Value` and logger calls are not reported; the call a `go` statement starts is not counted (calls in its arguments are); `_test.go` files included. Known false positives (D153): a goroutine entry function only ever started with `go` (diyddns `RetryLoop`, `runPruner`); a function that returns its error inside a result struct (diyddns `sendAdvisory`'s `Delivery{Err}`); a function that inspects cancellation (diyddns `causeOf`, `runStream`, `storeRejection`; plan ruling 29) or reads `ctx.Err()` only to choose a log message (diyddns `service/grants.go:450`); suppress with `//nolint:tricorder // ctxerr: <why>` | GD#returning-errors; D153, D181; Phase 5 design §7.9 | tricorder `ctxerr` | ENFORCED | P5 |
| <a id="tr-ctxname"></a>TR-ctxname | `context.Context` parameter not named `ctx` | go-standards §13; design §6.2 | tricorder `ctxname` | ENFORCED | P1 |
| <a id="tr-ctxtype"></a>TR-ctxtype | Named interface declared in the package, other than `context.Context`, that embeds `context.Context` or whose method set includes all of its methods; a parameter of a function, method or function literal (not a receiver) whose type, after one pointer, is a named type declared in the package whose value or pointer implements `context.Context` → take `ctx context.Context` | CRC#contexts, GD#custom-contexts; Phase 5 design §7.8 | tricorder `ctxtype` | ENFORCED | P5 |
| <a id="tr-deletefunc"></a>TR-deletefunc | Map loop that deletes only the entries matching a condition → `maps.DeleteFunc` (no auto-fix) | modern-go-guidelines Go 1.21; D132; Phase 4 design §5.5 | tricorder `deletefunc` | ENFORCED | P4 |
| <a id="tr-enumstringer"></a>TR-enumstringer | Sequential iota enum type without `String()` | go-standards §4.2; D21, D30; design §6.6 | tricorder `enumstringer` | ENFORCED | P1 |
| <a id="tr-enumtext"></a>TR-enumtext | Exported sequential iota enum outside `package main` without `MarshalText` / `UnmarshalText` | go-standards §4.2; D62, D78, D86; Phase 3 design §5.2 | tricorder `enumtext` | ENFORCED | P3 |
| <a id="tr-errstrcmp"></a>TR-errstrcmp | Error distinguished by its `Error()` text: an operand of `==`/`!=`, a `switch` tag, or the first argument of a `strings` matcher (either argument of `EqualFold`/`Compare`), directly, through `strings.ToLower`/`ToUpper`/`TrimSpace` or one `:=` variable; testify `EqualError`/`ErrorContains` and their `…f` forms, `Contains`/`NotContains` with the error text as the container, `Equal`/`NotEqual` with it as either value; `_test.go` files included | GB#error-structure, TC#test-error-semantics, GD#test-error-semantics; D153, D162, D184; Phase 5 design §6.4; D187; D189; Phase 5a.1 addendum §4.2 | tricorder `errstrcmp` | ENFORCED | P5 |
| <a id="tr-errstring"></a>TR-errstring | Constant `errors.New` / `fmt.Errorf` string ending in `?`; a wrap (`%w`, or `%v` of an error) whose text starts with `failed to`, `failed`, `error`, `err:`, `unable to` or `could not`; `%w` not at the end of the format, except a package-level sentinel wrapped as a category (a format whose verbs do not match its operands is checked for `?` only) | CRC#error-strings, U#error-wrapping, GB#placement-of-w-in-errors, GB#sentinel-error-placement; Phase 5 design §6.8 | tricorder `errstring` | ENFORCED | P5 |
| <a id="tr-errunwrap"></a>TR-errunwrap | Struct error type (`Error() string` declared on `T` or `*T`) holding a cause in an `error`, `[]error` or error-implementing field, other than a `T` / `*T` link, without an `Unwrap() error`, `Unwrap() []error`, `Is(error) bool` or `As(any) bool` method (declared or promoted) | Effective Go #errors; Phase 5 design §6.3 | tricorder `errunwrap` | ENFORCED | P5 |
| <a id="tr-fatalloop"></a>TR-fatalloop | `t.Fatal`, `t.Fatalf` or `t.FailNow` in a loop outside a `t.Run` subtest, except the `if err != nil` setup shape | TC#keep-going, GD#keep-going, GB#terror-vs-tfatal; go-standards §8.1; D69; Phase 3 design §7.5 | tricorder `fatalloop` | ENFORCED | P3 |
| <a id="tr-flagname"></a>TR-flagname | pflag flag whose name is not kebab-case, or whose shorthand is more than one ASCII character | go-standards §6; Phase 3 design §6.1 | tricorder `flagname` | ENFORCED | P3 |
| <a id="tr-gofatal"></a>TR-gofatal | A call that stops the test (`FailNow`, `Fatal`, `Fatalf`, `SkipNow`, `Skip` or `Skipf` on a `testing` type; any testify `require` function or method except `require.New` and the `require.TestingT` methods other than `FailNow`, which do not stop the test (narrows design §5.0 and plan ruling 9); `assert.FailNow` / `FailNowf`) directly in the body of a function literal passed to `(*sync.WaitGroup).Go` or errgroup's `Go` / `TryGo`, not inside a nested function literal; `go` statements are left to govet `testinggoroutine` and `SA2002`; `_test.go` files included | GB#dont-call-tfatal-from-separate-goroutines; D170, D173; Phase 5 design §7.2 | tricorder `gofatal` | ENFORCED | P5 |
| <a id="tr-golife"></a>TR-golife | `go` statement whose goroutine has no way to stop or be waited for: neither the function literal's body (or, for `go f(…)` / `go x.m(…)`, the body of `f` / `m` when declared in the package) nor the call's arguments mention a `context.Context`, a channel, a `select`, a `sync.WaitGroup`, an `errgroup.Group` or a `sync.Cond` (a callee from another package is judged by its arguments alone); a body with an unconditional `for` holding no `return`, `break` or `goto` is named as looping forever; goroutines `nogoinctor` reports are left to it; `_test.go` files included | CRC#goroutine-lifetimes, GD#goroutine-lifetimes, U#dont-fire-and-forget-goroutines; go-standards §13; D153, D170; Phase 5 design §7.3 | tricorder `golife` | ENFORCED | P5 |
| <a id="tr-httptimeout"></a>TR-httptimeout | `http.Client` literal without `Timeout` | go-standards §15.1; design §6.4 | tricorder `httptimeout` | ENFORCED | P1 |
| <a id="tr-inband"></a>TR-inband | `-1` or `""` returned as the one integer or string result, at the top level of an `if e != nil` (`e` implementing `error`) or `if !ok` body; comparator-shaped functions and `_test.go` files skipped | CRC#in-band-errors, GD#in-band-errors; D153, D173, D184; Phase 5 design §6.9 | tricorder `inband` | ENFORCED | P5 |
| <a id="tr-initstyle"></a>TR-initstyle | `new(T)` with a slice, map or chan type argument (a Go 1.26 `new(expr)` value is not one) → `make`; `p := new(T)`, `p := &T{}`, `var p = new(T)` or `var p = &T{}` (`T` a struct) directly followed by `p.f = <expr>` to a field declared directly in `T` (not promoted) whose right-hand side does not name `p` → one composite literal, protobuf messages (`ProtoReflect` on `T` or `*T`) skipped; an ungrouped single-name untyped `var x = v` in a function → `x := v`, unless `x` is the operand of `&` in the function (`newval`'s domain) or `v` is an empty slice literal (left to revive `enforce-slice-style`, which asks for a nil slice); a single-name `x := T{}` or `var x = T{}` with an empty struct or array literal → `var x T` (`[...]T{}` skipped). One diagnostic per declaration: the field-by-field fill is tried first, then the zero-value literal, then `:=`. Grouped `var ( … )` blocks, multi-name, typed and blank declarations, `x := T{}` with an empty map literal, and empty slice literals (revive `enforce-slice-style` reports them) are not reported by the declaration clauses (`new` of a slice, map or chan type is reported wherever it appears); `_test.go` files included | Effective Go #allocation_make, Effective Go #composite_literals, U#local-variable-declarations, GB#initialization, U#use-var-for-zero-value-structs, GB#declaring-variables-with-zero-values; D199; Phase 5c addendum §5.5 | tricorder `initstyle` | ENFORCED | P5 |
| <a id="tr-integtag"></a>TR-integtag | `_integration_test.go` file whose `//go:build` line does not require the `integration` tag (a legacy `// +build` line alone is reported: go-standards §8.1 requires the `//go:build` form) | go-standards §8.1; Phase 3 design §7.1 | tricorder `integtag` | ENFORCED | P3 |
| <a id="tr-libloglevel"></a>TR-libloglevel | `slog.Log` / `slog.LogAttrs` / `(*slog.Logger).Log` / `LogAttrs` at a constant level ≥ `slog.LevelInfo` in library code: not package `main`, not in a `cmd/` directory of its module (forbidigo's boundary for the same rule, wherever the repo is checked out), not `_test.go` | go-standards §7; D173, D179; Phase 5 design §6.7 | tricorder `libloglevel` | ENFORCED | P5 |
| <a id="tr-libpanic"></a>TR-libpanic | `panic` in library code outside `Must*`, `init` and recovering functions | go-standards §4.5; D36, D79, D85, D87; Phase 3 design §5.6 | tricorder `libpanic` | ENFORCED | P3 |
| <a id="tr-lockdefer"></a>TR-lockdefer | `Lock` / `RLock` of a `sync.Mutex`, `sync.RWMutex` or `sync.Locker` on an effect-free receiver (a lock reached through a call is skipped) still held at a `return`, `goto`, `panic` or a `break` / `continue` that leaves the checked statements, with no unlock before it in its own or an enclosing statement list, or past the end of its statement list with no later unlock, deferred unlock (`defer x.Unlock()` or a deferred closure that calls it), `if`/`else` chain ending in `else` or `switch` with `default` that unlocks in every branch; in a loop the advice is a function or closure that defers the unlock. Straight-line `Lock`…`Unlock` with no exit between is not reported (D180). Known false positive (design §7.1): a lock handed to another function to release, such as a delegating `func (w *wrap) Lock() { w.mu.Lock() }` or a helper that returns the locked value; suppress with `//nolint:tricorder // lockdefer: <why>` | U#defer-to-clean-up, Effective Go #defer; D180; Phase 5 design §7.1 | tricorder `lockdefer` | ENFORCED | P5 |
| <a id="tr-logandreturn"></a>TR-logandreturn | Error passed to a logging call (`log`, `log/slog`, zap, logr, logrus, zerolog, klog; not `Fatal*`, `Panic*`, `Exit*`, `New*`, `Set*`, `With*`, `Default*`; `t.Log` is not a logger) and returned by a later `return` in the same statement list, as itself, a `fmt.Errorf` / `errors.Join` argument or a composite-literal value, with no assignment between | U#handle-errors-once, GB#logging-errors; samber/cc-skills-golang `error-handling ref :14`; D170; Phase 5 design §6.2 | tricorder `logandreturn` | ENFORCED | P5 |
| <a id="tr-mainexit"></a>TR-mainexit | `os.Exit`, `syscall.Exit`, `log.Fatal*` or `cobra.CheckErr` more than once in `func main`; in a cobra `main`, an `os.Exit` (in `main` or a function it calls directly) that gives every `Execute` error the same code, with no `errors.Is`/`errors.As`/`errors.AsType` in `main`, a function it calls directly or a same-package exit-code function (codes above 2 allowed) | U#exit-once; go-standards §6.3; D159; Phase 5 design §6.6 | tricorder `mainexit` | ENFORCED | P5 |
| <a id="tr-minmaxloop"></a>TR-minmaxloop | Loop that scans a slice, seeded with its first element, for its largest or smallest integer or string element → `slices.Max` / `slices.Min` (no auto-fix) | modern-go-guidelines Go 1.21; D132, D145; Phase 4 design §5.3 | tricorder `minmaxloop` | ENFORCED | P4 |
| <a id="tr-mustcall"></a>TR-mustcall | `Must*` call, or `regexp` compile of a constant pattern, inside a function body other than `init`, `main` in package `main` and `Must*` functions; four messages: a call on runtime input is told to return the error; on input fixed at build time (constants, `//go:embed` variables, `text/template` and `html/template` chains of them), a chain that reads files (`ParseFiles`, `ParseGlob`) is told to embed them or return the error, a compiled-in `text/template` or `html/template` `Must` to move to a package-level `var` that callers only read or `Execute`, and any other `Must*` to move to a package-level `var` unless it reads files or the environment or its function changes the result. Not checked in `_test.go` files, which are an allowed place | GD#must-functions; go-standards §4.5, §5.4; D155, D156, D173, D178; Phase 5 design §6.5; D186; Phase 5a.1 addendum §4.1 | tricorder `mustcall` | ENFORCED | P5 |
| <a id="tr-mutexfield"></a>TR-mutexfield | Named (not embedded) struct field of type `*sync.Mutex` or `*sync.RWMutex` → a value `sync.Mutex` / `sync.RWMutex`. Known false positive (design §7.7): a lock deliberately shared between structs; suppress with `//nolint:tricorder // mutexfield: <why>` | U#zero-value-mutexes-are-valid; Phase 5 design §7.7 | tricorder `mutexfield` | ENFORCED | P5 |
| <a id="tr-newval"></a>TR-newval | Suggest `new(expr)` for a variable declared only to take its address: `x := <constant>` or `var x = <constant>` at any distance, or a non-constant initializer whose `&x` is in the next statement (Go 1.26; fix for basic literals in `:=` only) | modern-go-guidelines Go 1.26; D143; design §6.7; Phase 4 design §7.3 | tricorder `newval` | ENFORCED | P1 |
| <a id="tr-nocopy"></a>TR-nocopy | Copy of an existing `bytes.Buffer`, `bytes.Reader`, `strings.Builder`, `strings.Reader`, `bufio.Reader`, `bufio.Writer`, `bufio.Scanner` or `hash/maphash.Hash` value, or of a struct or array holding one by value (recursively): an identifier, selector, index expression or dereference on the right of `=`, `:=` or a `var` initializer, or passed to a non-interface parameter; a `range` value variable over a slice, array or map of one; a function, method or function-literal parameter, or value receiver, of such a type. Not reported: `return x`, composite literals, call results, a copy passed to an interface parameter (`fmt.Println(*b)`, plan ruling 18; `var a any = *b` is reported), and types holding a `sync.Locker` or `noCopy` (govet `copylocks` reports them) | CRC#copying, GD#copying; D182; Phase 5 design §7.4 | tricorder `nocopy` | ENFORCED | P5 |
| <a id="tr-nogoinctor"></a>TR-nogoinctor | Goroutine started in a `New*` function or `Build` method | go-standards §13, §5.2; design §6.8 | tricorder `nogoinctor` | ENFORCED | P1 |
| <a id="tr-oncefunc"></a>TR-oncefunc | Package-level or local `sync.Once` that only guards one parameterless function → `sync.OnceFunc` / `OnceValue` / `OnceValues` (no auto-fix). Not reported in `_test.go` files, nor for a `Do` literal that can stop a test (it calls `runtime.Goexit`, or uses a value of a testing type, or of an interface or type parameter with a method that stops a test: `FailNow`, `Fatal`, `Fatalf`, `SkipNow`, `Skip` or `Skipf`, or a method of package `testing` or testify's `require` reached through any value: an embedded `testing` field, `require.New(t)`, a suite's `s.Require()`; or a `require` function called with any first argument, or testify's `assert.FailNow` / `FailNowf`): the `Once*` functions turn `runtime.Goexit` into a panic. "Referenced nowhere else in the package" sees test files only under golangci-lint's `run.tests: true`, the default and this repo's config. Files excluded by build tags are not loaded, so a reference to the `Once` or a result variable in such a file is not seen; the rewrite then fails to compile on that platform, loudly | modern-go-guidelines Go 1.21; D132, D139; Phase 4 design §6.2 | tricorder `oncefunc` | ENFORCED | P4 |
| <a id="tr-optionstyle"></a>TR-optionstyle | Option constructor not named `With…`, taking a pointer to a non-struct type, or taking no value | go-standards §5.1; D68, D121; Phase 3 design §8.1 | tricorder `optionstyle` | ENFORCED | P3 |
| <a id="tr-persistflag"></a>TR-persistflag | Persistent cobra flag other than `json`, `verbose`, `config` and `log-format` → define it with `cmd.Flags()` | go-standards §6, §7; D80; Phase 3 design §6.2 | tricorder `persistflag` | ENFORCED | P3 |
| <a id="tr-printfstyle"></a>TR-printfstyle | Call that printf's analyzer classifies as a print or printf function, wrappers in any package included, whose signature fits (a final `...any`, after a string format for printf kinds); spread calls skipped. (1) A constant format containing `'%s'` or `"%s"` whose operand is a string, a `[]byte`, or has an `Error` or `String` method (`%q` prints other operands differently), outside `fmt.Sprintf` and `fmt.Appendf` (their output may feed SQL or a shell; D191), once per call, naming the first such form; `'%v'`/`"%v"` not reported. (2) A printf-kind call with operands whose format is a local variable whose one assignment is its declaration's constant string, or an unexported package-level variable declared with a constant string that no file of the package assigns, increments, ranges into or addresses, once per variable at its declaration → `const`; formats from parameters, fields, exported variables and calls not reported. (3) A string-literal format with no `%` and no operands, or the constant `"%v"` with one operand, in a call that is not Errorf-kind (C08) nor `fmt.Sprintf` (S1039, perfsprint), whose callee has a non-`f` sibling (`Printf` → `Print`, looked up on the receiver's type or in the callee's package) taking the callee's parameters without the format; a literal ending in `\n` only for `fmt` and `log` callees; callees with explicit type arguments skipped. `_test.go` files included. Known false positives (D153): a human-output call whose text is a protocol or another language's literal (`log.Printf("SET x='%s'", v)`); a wrapper sibling that formats differently from its `f` form; `"%v"` on a testing callee whose operand's text ends in `\n`; an unexported package-level format variable reassigned only in a `_test.go` file; suppress with `//nolint:tricorder // printfstyle: <why>` | GD#use-q, U#format-strings-outside-printf, GD#logging; D153, D191; Phase 5c addendum §5.1 | tricorder `printfstyle` | ENFORCED | P5 |
| <a id="tr-ptrparam"></a>TR-ptrparam | Parameter of pointer-to-basic type (`byte`, `rune` and named types whose underlying type is basic included) or of pointer to an alias of an interface (`*any`), used at least once and only as a read `*p` (no comparison with `nil`, no `*p = …`, `*p += …`, `*p++` or `range` into `*p`, no `&*p` or pointer method on `*p`, no use of `p` itself) → take the value; checks function declarations and function literals bound to a local variable of unnamed function type whose every use is as a call's function; skips methods whose name and signature match a method of an exported interface in a directly imported package or of an interface declared in this package, functions used as values, unbound function literals, functions with a functional-option result (`optionstyle`'s), pointers to type parameters, and `*map`, `*chan` and non-alias `*interface` parameters (gocritic `ptrToRefParam`); `_test.go` files included. Known false positive: a pointee read repeatedly, in a loop or callback, to see changes made elsewhere; suppress with `//nolint:tricorder // ptrparam: <why>` | U#pointers-to-interfaces, CRC#pass-values, GD#pass-values; D195; Phase 5c addendum §5.10 | tricorder `ptrparam` | ENFORCED | P5 |
| <a id="tr-ptrstringer"></a>TR-ptrstringer | Operand of a call that printf's analyzer classifies as a print or printf function (`fmt`, `log`, `testing`, wrappers in any package) whose type is a named type `T`, not a pointer or interface, with `String() string` or `Error() string` only in `*T`'s method set and no `Format` on `T` or `*T`, when fmt prints it through that method: every operand of a print-kind call, or, with a constant format, the operand of `%s`, `%q`, `%x` or `%X` (with or without `#`) or `%v` without `#` → pass a pointer (`&x` when the operand is addressable); names `Error` when `*T` has both, as fmt checks it first. Non-constant formats, `%#v`, `%d`, `%T`, `%p` and other verbs, types whose underlying type is a map, chan or func (`refrecv` reports their pointer receivers), calls inside `T`'s own `String`, `Error` or `Format` method, operands nested in slices, maps or structs, and `slog` are not reported; `_test.go` files included | Effective Go #printing; D200; Phase 5c addendum §5.2 | tricorder `ptrstringer` | ENFORCED | P5 |
| <a id="tr-refrecv"></a>TR-refrecv | Pointer receiver on a type whose underlying type is a map, channel or function, when no method of the type assigns through its pointer receiver (`*r = …`, or `*r` as a `range` key or value) or passes it on (any use other than `*r`, `r.x`, `r == nil` and `r != nil`: passing the receiver on, as a decoder's `json.Unmarshal(b, (*map[string]string)(r))` does, counts as a reassignment, narrowing design §7.6), once per type at its first such method; slices skipped | CRC#receiver-type, GD#receiver-type; Phase 5 design §7.6 | tricorder `refrecv` | ENFORCED | P5 |
| <a id="tr-reverseloop"></a>TR-reverseloop | Loop that reverses a slice one swap at a time → `slices.Reverse` (no auto-fix) | modern-go-guidelines Go 1.21; D132, D146; Phase 4 design §5.4 | tricorder `reverseloop` | ENFORCED | P4 |
| <a id="tr-secretfield"></a>TR-secretfield | `Secret` in an unexported field of a struct without `Format`/`LogValue`; `%p` on a string `Secret`; secret-named plain field in a `mapstructure` config struct | go-standards §15.2; D40, D60; Phase 3 design §5.5 | tricorder `secretfield` | ENFORCED | P3 |
| <a id="tr-sigchan"></a>TR-sigchan | `chan bool` local, unexported package-level variable or unexported field whose every send is a constant and every receive discards its value (`close` allowed), and which is never handed on except where it is made with `make` (a field may be given a local made so, as a constructor does; a local stored in two fields counts as handed on, so neither field is reported) → `chan struct{}`, `close` or a `context.Context`; parameters, results and exported objects skipped | Effective Go #channels; go-standards §13; Phase 5 design §7.5 | tricorder `sigchan` | ENFORCED | P5 |
| <a id="tr-sliceindex"></a>TR-sliceindex | Loop that returns the index of the first matching slice element, or -1 → `slices.Index` / `slices.IndexFunc` (no auto-fix) | modern-go-guidelines Go 1.21; D132, D146; Phase 4 design §5.2 | tricorder `sliceindex` | ENFORCED | P4 |
| <a id="tr-sortedkeys"></a>TR-sortedkeys | Loop that appends every key or value of a map to an empty slice, optionally sorted → `slices.Collect` / `slices.Sorted` with `maps.Keys` / `maps.Values` (no auto-fix) | modern-go-guidelines Go 1.23; D132, D140; Phase 4 design §6.3 | tricorder `sortedkeys` | ENFORCED | P4 |
| <a id="tr-sprintfbytes"></a>TR-sprintfbytes | `[]byte(fmt.Sprintf(…))` / `append(b, fmt.Sprintf(…)...)` → `fmt.Append*` (no auto-fix, D7) | modern-go-guidelines Go 1.19; D7, D34, D141; design §6.10; Phase 4 design §7.1 | tricorder `sprintfbytes` | ENFORCED | P1 |
| <a id="tr-srvtimeout"></a>TR-srvtimeout | `http.Server` literal without all four timeouts, or with one set ≤ 0 | go-standards §13.1; D83; Phase 3 design §5.4 | tricorder `srvtimeout` | ENFORCED | P3 |
| <a id="tr-strenumcodec"></a>TR-strenumcodec | String enum declares `MarshalJSON`, `MarshalText` or `UnmarshalJSON` | go-standards §4.3; D71, D92; Phase 3 design §5.3 | tricorder `strenumcodec` | ENFORCED | P3 |
| <a id="tr-testdouble"></a>TR-testdouble | Exported type, not an interface, declared in a production file of a package whose name does not end in `test`, whose name starts with `Fake`, `Mock`, `Stub`, `Spy` or `Dummy` followed by the end of the name, a capital, a digit or `_` (`FakeStore`, not `Mockingbird`), or ends with `Fake(s)`, `Mock(s)`, `Stub(s)`, `Spy`, `Spies`, `Dummy` or `Dummies` after a lowercase letter or digit (`StoreFake`), or whose doc comment's first sentence defines it as a fake, stub, mock, spy, dummy or test double (`<T> is a fake …`; a mention such as "tests inject a fake" is not one) → move it to package `<pkg>test`, or to a `_test.go` file; `_test.go` and generated files, unexported and function-local types skipped. Known false positive (D153): an in-memory production implementation documented as "a fake …"; suppress with `//nolint:tricorder // testdouble: <why>`. Known miss: a package whose name merely ends in `test` (`latest`) | GD#interfaces, GB#test-double-and-helper-packages; D153, D196; Phase 5c addendum §5.8 | tricorder `testdouble` | ENFORCED | P5 |
| <a id="tr-testifymix"></a>TR-testifymix | Stdlib assertion (`t.Error`, `t.Fatal`, `t.Fail` and their variants) in a test file that imports testify's `assert` or `require` | go-standards §8.2; Phase 3 design §7.2 | tricorder `testifymix` | ENFORCED | P3 |
| <a id="tr-testpanic"></a>TR-testpanic | `panic` in a test file outside recovering functions → `t.Fatal` / `t.FailNow` | U#dont-panic; go-standards §8.1; D63, D88, D111; Phase 3 design §7.6 | tricorder `testpanic` | ENFORCED | P3 |
| <a id="tr-testrelpath"></a>TR-testrelpath | Test that writes to a constant relative path outside `testdata/` | go-standards §8.1; Phase 3 design §7.3 | tricorder `testrelpath` | ENFORCED | P3 |
| <a id="tr-timeunit"></a>TR-timeunit | Integer or float field, parameter, variable or named constant (not `time.Duration`) whose name's last camel-case word is not a unit of time (`ms`, `Sec`, `minutes` …; a run of capitals is one word, as in `timeoutMS`, or the part after its last underscore, as in `TIMEOUT_MS`), converted with `time.Duration(x)` and scaled by a constant (`time.Duration(x) * time.Second`, `time.Duration(x * c)`; period message) or passed first to `time.Unix`, `time.UnixMilli` or `time.UnixMicro` (instant message, naming the `Sec`, `Ms` or `Us` suffix) → `time.Duration` or `time.Time`, or the unit in the name at an external boundary. Reported once at the declaration when it is in the package; a field or package-level variable of another package of the same module is reported once per package at its first conversion, naming the declaration; constants of other packages, declarations of other modules, and every other package when the module path is unknown are skipped. Constants of a `const` block that uses `iota`, loop variables and variables assigned from a `time.Time`'s `Unix*` methods (revive `epoch-naming`) are skipped; `_test.go` files included. Known false positives (D153): a wire or SQL field whose name is fixed elsewhere; a count used as a scale (`time.Duration(attempt) * time.Second`); a field of a defined type whose name carries the unit (`type Seconds int`), since only the declaration's own name is checked; a field declared in a generated file of another package; suppress with `//nolint:tricorder // timeunit: <why>`, for another package's declaration at each converting package's conversion | U#use-time-to-handle-time; D153, D193; Phase 5c addendum §5.7 | tricorder `timeunit` | ENFORCED | P5 |
| <a id="tr-tlsfloor"></a>TR-tlsfloor | `tls.Config` `MinVersion` missing or below TLS 1.3 | go-standards §15.1; D22; design §6.5 | tricorder `tlsfloor` | ENFORCED | P1 |
| <a id="tr-typealias"></a>TR-typealias | Type alias, generic or not, local ones included, of a predeclared interface (`any`, `error`, `comparable` → use it directly), of another interface, literal or declared in this package (→ a defined interface type), of another predeclared type or an unnamed type literal other than a pointer (→ a defined type), or of another type declared in this package (→ use it, or mark the alias `// Deprecated:`); skipped when the alias's doc comment (the spec's, or its declaration's when the spec has none) contains `Deprecated:`; aliases of other packages' types (the migration and re-export shape, dot imports included) and pointer literals (a defined pointer type loses the pointee's methods) are not reported; `_test.go` files included. Known false positive: a literal aliased so that values of a `[]struct{…}`-typed parameter take the short name (diyddns `internal/client/enroll/oidc_test.go:71`); suppress with `//nolint:tricorder // typealias: <why>` | GD#type-aliases; D194; Phase 5c addendum §5.9 | tricorder `typealias` | ENFORCED | P5 |
| <a id="tr-typednilerr"></a>TR-typednilerr | Concrete error value that may be nil (a pointer, map, slice, channel or function type implementing `error`) returned, assigned or passed as `error`; exported function, or exported method of an exported type, whose last result is a concrete error type (no auto-fix). Not reported: a value that is `&T{…}`, `new(T)`, a call of a function that never returns nil for that result (an object fact, so it crosses packages), or a local, or an unexported package-level variable, whose every assignment in the function (for a package-level variable, in the package) is one of those and whose address is not taken (`var p *T` assigns nil); an identifier inside `if x != nil { … }` not reassigned there before the use; a value assigned to `_`, as in `var _ error = (*T)(nil)` | GD#returning-errors; samber/cc-skills-golang `safety SKILL.md:12; common-go-bugs.md:67`; D153, D154, D169; Phase 5 design §6.1 | tricorder `typednilerr` | ENFORCED | P5 |
| <a id="tr-versionvars"></a>TR-versionvars | `main` package without package-level `version`, `commit` and `date` variables (outside `examples/`, `tools/`, `hack/`, `internal/`) | go-standards §9.2; D70, D76, D81, D123, D124; Phase 3 design §8.3 | tricorder `versionvars` | ENFORCED | P3 |

## go-standards and modern-Go rules

Rules from go-standards and from modern-go-guidelines, mapped to existing linters in
`docs/research/coverage.md`. A modern-Go row's Source names the Go version that introduced the
idiom; tricorder's idiom rules report only in files whose Go version has it.

| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| GS-1 | No local `replace` | go-standards §3 | gomoddirectives `replace-local:false` | ENFORCED | P1 (baseline) |
| GS-2 | Package names: no underscores | go-standards §3 | staticcheck ST1003 | ENFORCED | P1 (baseline) |
| GS-3 | Package name carries the prefix (no stutter) | go-standards §3 | revive `exported` | ENFORCED | P1 (baseline) |
| GS-4 | Named types instead of `string` params | go-standards §4.1 | — | GAP | unscheduled |
| GS-5 | iota enum implements Stringer | go-standards §4.2 | tricorder `enumstringer` | ENFORCED | P1 |
| GS-6 | Exported iota enum implements `encoding.TextMarshaler`/`TextUnmarshaler` (its name in every encoding) | go-standards §4.2 | tricorder `enumtext` — missing: unexported enums (their serialization is not visible) | PARTIAL | — |
| GS-7 | Grouped const block, type on first entry | go-standards §4.2/4.3 | iotamixing; staticcheck SA9004 | PARTIAL | unscheduled |
| GS-8 | String enum: no custom `MarshalText`/`MarshalJSON`/`UnmarshalJSON`; `UnmarshalText` only to validate | go-standards §4.3 | tricorder `strenumcodec` | ENFORCED | P3 |
| GS-9 | Enum switches are exhaustive (supports §1) | go-standards §4 | exhaustive | ENFORCED | P1 (baseline) |
| GS-10 | Wrap errors with `%w` | go-standards §4.4 | errorlint `errorf` | ENFORCED | P1 (baseline) |
| GS-11 | No `==` or type assertions on errors | go-standards §4.4 | errorlint `comparison`/`asserts` | ENFORCED | P1 (baseline) |
| GS-12 | Sentinels named `ErrFoo`; error types named `XxxError` | go-standards §4.4 | errname, revive `error-naming`, ST1012 | ENFORCED | P1 (baseline) |
| GS-13 | Actionable error messages | go-standards §4.4 | revive `error-strings`/ST1005 (format only) | PARTIAL | unscheduled |
| GS-14 | Options named `WithFoo`, never `SetFoo` | go-standards §5.1 | tricorder `optionstyle` | ENFORCED | P3 |
| GS-15 | Options take values, not pointers | go-standards §5.1 | tricorder `optionstyle` | ENFORCED | P3 |
| GS-16 | Builder chains ≤ ~6 calls | go-standards §5.2 | — | GAP | unscheduled |
| GS-17 | No reflection-driven config | go-standards §5.4 | depguard bans `reflect` outside tests and `cmd/` | PARTIAL | unscheduled |
| GS-18 | No global singletons | go-standards §5.4 | gochecknoglobals (it accepts `version`, and `commit` and `date` in any package: D76, D129), gochecknoinits | ENFORCED | P1 (baseline) |
| GS-19 | `newXxxCmd()`, no global `var cmd` | go-standards §6 | tricorder `cobravar` | ENFORCED | P3 |
| GS-20 | `Flags()` rather than `PersistentFlags()` | go-standards §6 | tricorder `persistflag` (replaces the forbidigo pattern) — missing: persistent flag sets passed to helpers or stored in fields (not decidable per function) | PARTIAL | — |
| GS-21 | Kebab-case long flags, 1-char short flags | go-standards §6 | tricorder `flagname` | ENFORCED | P3 |
| GS-22 | `RunE`, never `Run` | go-standards §6 | tricorder `cobrarune` | ENFORCED | P1 |
| GS-23 | Cobra `Short`/`Long`/`Example` format | go-standards §6.2 | tricorder `cobrahelp` — missing: Title Case inside `Short` (not decidable) | PARTIAL | — |
| GS-24 | `--json` mode, 2-space indent, `message` field | go-standards §6.1 | — | NOT-STATIC | — |
| GS-25 | No logrus/zerolog/echo/gin/mattn-sqlite/yaml.v*/gomock | go-standards §7, 9.3, 10 | depguard deny list | ENFORCED | P1 (baseline) |
| GS-26 | No package-level loggers | go-standards §7 | sloglint `no-global:all`, gochecknoglobals | ENFORCED | P1 (baseline) |
| GS-27 | Library code doesn't log at Info or above | go-standards §7 | forbidigo `^slog\.(Info\\|Warn\\|Error)(Context)?$` and `^slog\.Logger\.…`, with `cmd/` excluded; tricorder `libloglevel` (`Log`/`LogAttrs` at a constant level ≥ Info outside package `main`) | ENFORCED | P5 |
| GS-28 | `*_integration_test.go` has `//go:build integration` | go-standards §8.1 | tricorder `integtag` | ENFORCED | P3 |
| GS-29 | `t.TempDir`; never write to the repo from tests | go-standards §8.1 | usetesting (MkdirTemp, CreateTemp, Chdir); tricorder `testrelpath` — missing: computed relative paths (concatenations and other non-constant forms), the `os` writers it does not list (`os.Link`, `os.Truncate`, `os.Chmod`, `os.Chtimes`), `ioutil.WriteFile`, and a write before `t.Chdir` in the same function | PARTIAL | — |
| GS-30 | Test file next to code, same package | go-standards §8.1 | — | GAP | unscheduled |
| GS-31 | Don't mix testify and stdlib asserts in one file | go-standards §8.2 | tricorder `testifymix` | ENFORCED | P3 |
| GS-32 | Fakes over mock libraries; one mock library | go-standards §8.4 | depguard | PARTIAL | unscheduled |
| GS-33 | `//nolint` must name a linter and explain why | go-standards §8.5, 15 | nolintlint `require-explanation`/`require-specific` | ENFORCED | P1 (baseline) |
| GS-34 | goleak in packages that start goroutines | go-standards §8.6 | goleak runs at test time; external test packages make it undecidable per package (D64) | NOT-STATIC | — |
| GS-35 | `version`/`commit`/`date` vars in main | go-standards §9.2 | tricorder `versionvars` | ENFORCED | P3 |
| GS-36 | No cgo (`import "C"`) | go-standards §9.3 | repo-structure checker (`go list -f '{{.CgoFiles}}'`) | NOT-STATIC | repo checker |
| GS-37 | Every exported symbol has a doc comment | go-standards §11.2 | revive `exported`, godoclint `require-doc` | ENFORCED | P1 (baseline) |
| GS-38 | Doc comment starts with the name | go-standards §11.2 | revive, ST1020/ST1021, godoclint `start-with-name` | ENFORCED | P1 (baseline) |
| GS-39 | Package doc exists (in `doc.go`) | go-standards §11.2 | godoclint `require-pkg-doc` and `single-pkg-doc`, revive `package-comments`; the `doc.go` file name is unchecked until tricorder `pkgdocfile` | GAP | P5 (`pkgdocfile`) |
| GS-40 | Interfaces defined where they're used | go-standards §12 | iface `unused`/`opaque` | PARTIAL | unscheduled |
| GS-41 | ≤ 5 methods per interface | go-standards §12 | interfacebloat `max:5` | ENFORCED | P1 (baseline) |
| GS-42 | Accept interfaces, return structs | go-standards §12 | ireturn | ENFORCED | P1 (baseline) |
| GS-43 | No exported interface with a single implementation in the module | go-standards §12 | iface `opaque` (one package only) | PARTIAL | P6 |
| GS-44 | ctx is the first parameter | go-standards §13 | revive `context-as-argument` | ENFORCED | P1 (baseline) |
| GS-45 | ctx parameter is named `ctx` | go-standards §13 | tricorder `ctxname` | ENFORCED | P1 |
| GS-46 | No context stored in a struct | go-standards §13 | containedctx | ENFORCED | P1 (baseline) |
| GS-47 | Pass ctx down; respect cancellation | go-standards §13 | contextcheck, noctx, fatcontext (`ctx.Err()` in loops is not checked) | PARTIAL | unscheduled |
| GS-48 | `context.Value` not used for parameters | go-standards §13 | revive `context-keys-type`/SA1029 (key type only) | PARTIAL | unscheduled |
| GS-49 | Every goroutine can be shut down | go-standards §13 | tricorder `golife`, `nogoinctor`; runtime goleak (§8.6) | ENFORCED | P5 |
| GS-50 | Channel direction in signatures | go-standards §13 | tricorder `chandir` | ENFORCED | P1 |
| GS-51 | No goroutines in `New*` constructors | go-standards §13 | tricorder `nogoinctor` | ENFORCED | P1 |
| GS-52 | Server timeouts / graceful shutdown | go-standards §13.1 | gosec G112/G114; tricorder `srvtimeout` (the graceful-shutdown sequence is not statically checkable: noted, not counted) | ENFORCED | P3 |
| GS-53 | `slog.*Context` wherever ctx is in scope | go-standards §14.2 | sloglint `context: scope` | ENFORCED | P1 (baseline) |
| GS-54 | No hard-coded secrets | go-standards §15 | gosec G101 | PARTIAL | unscheduled |
| GS-55 | TLS for all network traffic | go-standards §15 | gosec G402, revive `unsecure-url-scheme` | PARTIAL | unscheduled |
| GS-56 | TLS 1.3 minimum | go-standards §15.1 | tricorder `tlsfloor` | ENFORCED | P1 |
| GS-57 | Never use `http.DefaultClient` / `http.Get` | go-standards §15.1 | forbidigo, noctx | ENFORCED | P1 (baseline) |
| GS-58 | `http.Client` sets a Timeout | go-standards §15.1 | tricorder `httptimeout` | ENFORCED | P1 |
| GS-59 | `time.Since` / `time.Until` | modern-go-guidelines Go 1.0/1.8 | staticcheck S1012/S1024 | ENFORCED | P1 (baseline) |
| GS-60 | `errors.Is` | modern-go-guidelines Go 1.13 | errorlint | ENFORCED | P1 (baseline) |
| GS-61 | `any` | modern-go-guidelines Go 1.18 | modernize `any`, revive `use-any` | ENFORCED | P1 (baseline) |
| GS-62 | `strings.Cut` / `bytes.Cut` | modern-go-guidelines Go 1.18 | stringscut | ENFORCED | P1 (baseline) |
| GS-63 | `fmt.Appendf` | modern-go-guidelines Go 1.19 | tricorder `sprintfbytes` | ENFORCED | P4 |
| GS-64 | `atomic.Int32` etc. | modern-go-guidelines Go 1.19 | atomictypes | ENFORCED | P1 (baseline) |
| GS-65 | `slices.Clone` / `bytes.Clone` | modern-go-guidelines Go 1.20/1.21 | tricorder `appendclone` (`append(s[:0:0], s...)`, `append([]T(nil), s...)`) — missing: `append([]T{}, s...)` and `append(make([]T, 0, len(s)), s...)` (declined, D137: not nil-preserving) | PARTIAL | — |
| GS-66 | `CutPrefix` | modern-go-guidelines Go 1.20 | stringscutprefix | ENFORCED | P1 (baseline) |
| GS-67 | `min` / `max` | modern-go-guidelines Go 1.21 | minmax | ENFORCED | P1 (baseline) |
| GS-68 | `clear` | modern-go-guidelines Go 1.21 | tricorder `clearloop` — missing: arrays (`clear(a[:])`, unscheduled); maps with NaN-capable keys (declined, D144) | PARTIAL | unscheduled |
| GS-69 | `slices.Contains` | modern-go-guidelines Go 1.21 | slicescontains | ENFORCED | P1 (baseline) |
| GS-70 | `slices.Index` / `IndexFunc` | modern-go-guidelines Go 1.21 | tricorder `sliceindex` | ENFORCED | P4 |
| GS-71 | `slices.Sort` / `SortFunc` | modern-go-guidelines Go 1.21 | slicessort (basic types), revive `use-slices-sort` (custom sorts) | ENFORCED | P1 (baseline) |
| GS-72 | `slices.Max`/`Min` loops, `slices.Reverse` | modern-go-guidelines Go 1.21 | tricorder `minmaxloop`, `reverseloop` — missing: float Max/Min loops (declined, D145: NaN makes the loop and `slices.Max` disagree) | PARTIAL | — |
| GS-73 | `maps.Copy` / `maps.Clone` | modern-go-guidelines Go 1.21 | mapsloop | ENFORCED | P1 (baseline) |
| GS-74 | `maps.DeleteFunc`, `sync.OnceFunc`/`OnceValue` | modern-go-guidelines Go 1.21 | tricorder `deletefunc`, `oncefunc` — missing: `sync.Once` struct fields (declined, D139: the rewrite breaks zero-value structs) | PARTIAL | — |
| GS-75 | Range over int | modern-go-guidelines Go 1.22 | rangeint | ENFORCED | P1 (baseline) |
| GS-76 | Loop-variable copy | modern-go-guidelines Go 1.22 | forvar, copyloopvar | ENFORCED | P1 (baseline) |
| GS-77 | `cmp.Or` | modern-go-guidelines Go 1.22 | tricorder `cmpor` — missing: package-level and pointer-reached variables (declined, D138: `cmp.Or` writes unconditionally) | PARTIAL | — |
| GS-78 | `reflect.TypeFor` | modern-go-guidelines Go 1.22 | reflecttypefor | ENFORCED | P1 (baseline) |
| GS-79 | `slices.Collect(maps.Keys)` / `slices.Sorted` | modern-go-guidelines Go 1.23 | tricorder `sortedkeys` — missing: `[]K{}` seeds (declined, D140: not nil-preserving) | PARTIAL | — |
| GS-80 | `time.Tick` allowed | modern-go-guidelines Go 1.23 | SA1015 only fires below Go 1.23 | ENFORCED | P1 (baseline) |
| GS-81 | `t.Context()` | modern-go-guidelines Go 1.24 | testingcontext, usetesting | ENFORCED | P1 (baseline) |
| GS-82 | `omitzero` | modern-go-guidelines Go 1.24 | modernize omitzero (time.Time and struct fields only) | PARTIAL | unscheduled |
| GS-83 | `b.Loop()` | modern-go-guidelines Go 1.24 | tricorder `benchloop` (the three `b.N` loop forms; `b.N` after the loop is allowed unless it bounds another loop) — missing: loops that call `StopTimer`/`StartTimer`/`ResetTimer` (declined, Phase 1 D7, golang/go#74967), and benchmarks that use `b.N` before the loop (declined, D142: setup sized by `b.N` changes meaning under `b.Loop`) | PARTIAL | — |
| GS-84 | `SplitSeq` / `FieldsSeq` | modern-go-guidelines Go 1.24 | stringsseq | ENFORCED | P1 (baseline) |
| GS-85 | `wg.Go` | modern-go-guidelines Go 1.25 | waitgroupgo, revive `use-waitgroup-go` | ENFORCED | P1 (baseline) |
| GS-86 | `new(expr)` | modern-go-guidelines Go 1.26 | tricorder `newval` (constant initializers at any distance; non-constant initializers whose `&x` is in the next statement, D143); modernize `newexpr` (`func f(x T) *T { return &x }` helpers only) — missing: composite-literal initializers (`&T{…}`) and `var x T; &x` → `new(T)` (unscheduled) | PARTIAL | unscheduled |
| GS-87 | `errors.AsType` | modern-go-guidelines Go 1.26 | errorsastype | ENFORCED | P1 (baseline) |
| GS-88 | `strings.CutLast` | modern-go-guidelines Go 1.27 | modernize `stringscut` (x/tools v0.50.0 via golangci-lint v2.14.0) | ENFORCED | P1 |

## samber-review additions

Practices the review of samber/cc-skills-golang recommended adopting
(`docs/research/samber-review.md` §3). The Source cell cites the skill file and line.

| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| SR-1 | Close response bodies and `sql.Rows`/`Stmt`; check `rows.Err()`; never return nil when `err != nil`; flag ineffectual assignments | samber/cc-skills-golang `security SKILL.md:125; database SKILL.md:43,162; lint assets` | `bodyclose`, `sqlclosecheck`, `rowserrcheck`, `nilerr`, `ineffassign` (baseline, design §8) | ENFORCED | P1 (baseline) |
| SR-2 | Formatting is checked at all | samber/cc-skills-golang `lint assets `formatters:`` | formatters `gofmt` + `goimports` (fleet floor, kept in the baseline) | ENFORCED | P1 (baseline) |
| SR-3 | Test helpers call `t.Helper()`; printf wrappers end in `f` | samber/cc-skills-golang `lint assets (`thelper`); naming functions-methods.md:37` | `thelper`, `goprintffuncname` (baseline) | ENFORCED | P1 (baseline) |
| SR-4 | HTTP servers set `ReadHeaderTimeout`, Read, Write, Idle timeouts and `MaxHeaderBytes` | samber/cc-skills-golang `security network.md:97; perf io-networking.md:64` | gosec G112; tricorder `srvtimeout` — missing: `MaxHeaderBytes` (not required by go-standards; the 1 MB default is safe) | PARTIAL | — |
| SR-5 | Never return a typed-nil pointer as `error` | samber/cc-skills-golang `safety SKILL.md:12; common-go-bugs.md:67` | tricorder `typednilerr` | ENFORCED | P5 |
| SR-6 | Cobra handlers write through `cmd.OutOrStdout()`/`ErrOrStderr()`; root sets `SilenceUsage`; exit-code contract 0/1/2 via a typed error decoded once in `main` | samber/cc-skills-golang `cobra SKILL.md:74,130; cli SKILL.md:151` | tricorder `cobraout`, `mainexit` (the `Execute` error decoded once in `main` with `errors.As`/`Is`; codes above 2 allowed, D159) | ENFORCED | P5 |
| SR-7 | `go test -race` in the `test` task and in CI | samber/cc-skills-golang `testing SKILL.md:36; CI test.yml:45` | `.taskfiles/go.yml` `test` runs `go test ./... -race`; go-standards §9.3 cgo exception (D19) | NOT-STATIC | taskfile `test` (`-race`) |
| SR-8 | Comma-ok type assertions; consistent receiver kinds; tagged marshaled structs; examples have `// Output:` | samber/cc-skills-golang `structs-interfaces SKILL.md:157,225,247; testing examples.md` | `forcetypeassert`, `recvcheck`, `musttag`, `testableexamples` (baseline) | ENFORCED | P1 (baseline) |
| SR-9 | depguard additions | samber/cc-skills-golang `modernize versions.md; DI; libraries.md` | depguard deny list (baseline, design §8) | ENFORCED | P1 (baseline) |
| SR-10 | `append(b, fmt.Sprintf(…)...)` → `fmt.Appendf(b, …)` | samber/cc-skills-golang `modernize versions.md:552` | tricorder `sprintfbytes` (no auto-fix, D7) | ENFORCED | P1 (`sprintfbytes`) |
| SR-11 | Don't reuse a parent-bound `assert.New(t)` inside `t.Run` closures (failures are misattributed; subtest shows PASS) | samber/cc-skills-golang `testing SKILL.md:121` | tricorder `assertreuse` | ENFORCED | P3 |
| SR-12 | Spans are ended and error paths set status; no PII keys in logs; snake_case log keys | samber/cc-skills-golang `observability tracing.md:140; logging.md:196` | `spancheck` `checks: [end, set-status]`; sloglint `forbidden-keys`, `key-naming-case: snake` (baseline) | ENFORCED | P1 (baseline) |
| SR-13 | Config: `viper.New()` decoded into a typed struct in `cmd/`; no global `viper.*`; viper and cobra imported only under `cmd/` | samber/cc-skills-golang `viper SKILL.md:149` | forbidigo global-viper pattern + depguard `cli-config-in-cmd-only` (baseline) | ENFORCED | P1 (baseline) |
| SR-14 | Lint integration-tagged files | samber/cc-skills-golang `derived from gopls settings.md:24` | `run.build-tags: [integration, e2e]` (baseline) | ENFORCED | P1 (baseline) |
| SR-15 | Add to roadmap P5: `logandreturn` (upstream-rules.md:79; not in the P5 list today), `regexpinfunc` (SA6000 only covers loops; gochecknoglobals exempts regexp globals, verified). Extend spec §6.8 `nogoinctor` to builder `Build()` (samber-hot `.WithJanitor().Build()`; §5.2 "Build() only finalizes"). | samber/cc-skills-golang `error-handling ref :14; common-go-bugs.md:802; samber-hot SKILL.md:71` | tricorder `logandreturn`, `mustcall` (constant `regexp` patterns), `nogoinctor` (`Build()`, since Phase 1) | ENFORCED | P5 |
| SR-16 | Doc-only additions | samber/cc-skills-golang `various` | go-standards text (proposed) | NOT-STATIC | go-standards text |

## Effective Go practices

Practices from [Effective Go](https://go.dev/doc/effective_go), with IDs from
`docs/research/effective-go-audit.md` §5; the Source cell gives the anchor. A `DECLINED` row is
either a conflict settled in favor of go-standards (D36–D40) or advice that modern Go has
outdated (audit §4).

| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| EG-F1 | gofmt everything; don't work around it | Effective Go #formatting | Floor formatters gofmt+goimports ([M] `control.go:55`) | ENFORCED | P1 (baseline) |
| EG-F2 | Align field comments | Effective Go #formatting | gofmt (`gf/a.go` diff) | ENFORCED | P1 (baseline) |
| EG-F3 | Tabs | Effective Go #formatting | gofmt | ENFORCED | P1 (baseline) |
| EG-F4 | No line limit; wrap with an extra tab | Effective Go #formatting | Design §5: lll off (agrees) | NOT-STATIC | — |
| EG-F5 | No parens in control clauses; spacing shows precedence | Effective Go #formatting | gofmt removes `(x > 0)`, keeps `x<<8 + y<<16` | ENFORCED | P1 (baseline) |
| EG-C1 | Line comments are the norm | Effective Go #commentary | — | NOT-STATIC | — |
| EG-C2 | Block comments to disable code | Effective Go #commentary | #9 | DECLINED | — |
| EG-C3 | Doc comments precede top-level declarations | Effective Go #commentary | revive exported, godoclint, §11.2 | ENFORCED | P1 (baseline) |
| EG-N1 | Lowercase single-word package names | Effective Go #package-names | ST1003 (`badpkg_name`, `mixedPkg`) | ENFORCED | P1 (baseline) |
| EG-N2 | Package name = directory | Effective Go #package-names | revive `package-directory-mismatch` (D37) | ENFORCED | P1 (baseline) |
| EG-N3 | Short names; don't pre-worry about collisions | Effective Go #package-names | §3 | NOT-STATIC | — |
| EG-N4 | No dot imports except tests | Effective Go #package-names | ST1001 (exempts tests, `st1001.go:65`) + revive dot-imports (`names.go:5`) | ENFORCED | P1 (baseline) |
| EG-N5 | Use the package name to avoid repetition | Effective Go #package-names | revive stutter (`names.go:36`), §3 | ENFORCED | P1 (baseline) |
| EG-N6 | Sole type's constructor is `New` | Effective Go #package-names | GAP #11 | GAP | P5 |
| EG-N7 | Long names ≠ readable; prefer doc comments | Effective Go #package-names | Could go in go-standards | NOT-STATIC | — |
| EG-N8 | No `Get` prefix | Effective Go #Getters | GAP #1 | GAP | P5 |
| EG-N9 | Setter `SetX` | Effective Go #Getters | Compatible with §5.1 | NOT-STATIC | — |
| EG-N10 | One-method interface named with `-er` | Effective Go #interface-names | Low value | GAP | P5 |
| EG-N11 | Canonical method names and signatures | Effective Go #interface-names | GAP #2 | GAP | P5 |
| EG-N12 | MixedCaps | Effective Go #mixed-caps | revive var-naming, ST1003 (`names.go:41`) | ENFORCED | P1 (baseline) |
| EG-S1 | No semicolons; one statement per line | Effective Go #semicolons | gofmt splits `a := 1; b := 2` | ENFORCED | P1 (baseline) |
| EG-S2 | Brace on the same line | Effective Go #semicolons | Compiler + gofmt | ENFORCED | P1 (baseline) |
| EG-CS1 | Multi-line if bodies | Effective Go #if | gofmt | ENFORCED | P1 (baseline) |
| EG-CS2 | if/switch init statement scopes locals | Effective Go #if | Keep `noinlineerr` off (it bans this) | NOT-STATIC | — |
| EG-CS3 | No else after return | Effective Go #if | revive indent-error-flow (`control.go:9`) | ENFORCED | P1 (baseline) |
| EG-CS4 | …after break/continue/goto | Effective Go #if | revive `superfluous-else` (D37) | ENFORCED | P1 (baseline) |
| EG-CS5 | Guard clauses; success path runs down the page | Effective Go #if | indent-error-flow, partial; revive early-return is available | ENFORCED | P1 (baseline) |
| EG-CS6 | `:=` redeclaration and scope | Effective Go #redeclaration | govet `shadow` deliberately disabled in the baseline | NOT-STATIC | — |
| EG-CS7 | Three for forms; prefer range | Effective Go #for | modernize rangeint (`control.go:67`) | ENFORCED | P1 (baseline) |
| EG-CS8 | Drop unused range variables | Effective Go #for | gofmt simplify (default true, `formatters_settings.go:5`) + S1005 (`control.go:55,58`) | ENFORCED | P1 (baseline) |
| EG-CS9 | range over string yields runes | Effective Go #for | — | NOT-STATIC | — |
| EG-CS10 | Parallel assignment (reverse) | Effective Go #for | slices.Reverse; GAP | DECLINED | — |
| EG-CS11 | if-else chain → switch | Effective Go #switch | gocritic ifElseChain (`control.go:42`) | ENFORCED | P1 (baseline) |
| EG-CS12 | Comma-separated cases, no fallthrough | Effective Go #switch | — | NOT-STATIC | — |
| EG-CS13 | Labeled break out of a loop | Effective Go #switch | SA4011 + S1023 (`control.go:87`) | ENFORCED | P1 (baseline) |
| EG-CS14 | Type switch with binding | Effective Go #type_switch | gocritic typeSwitchVar + S1034 (`control.go:95`) | ENFORCED | P1 (baseline) |
| EG-FN1 | Multiple returns instead of in-band errors or out-pointers | Effective Go #multiple-returns | Belongs in §4.4 | NOT-STATIC | — |
| EG-FN2 | Named results as documentation | Effective Go #named-results | revive `confusing-results` (D37) | ENFORCED | P1 (baseline) |
| EG-FN3 | Naked returns | Effective Go #named-results | `nakedret` (D37) | ENFORCED | P1 (baseline) |
| EG-FN4 | Defer Unlock/Close near acquisition | Effective Go #defer | tricorder `lockdefer` — missing: straight-line `Lock`…`Unlock` (declined, D180); `Close` follows D38 | PARTIAL | — |
| EG-FN5 | `defer f.Close()` | Effective Go #defer | #5 | DECLINED | — |
| EG-FN6 | Defer semantics (args evaluated at defer, LIFO) | Effective Go #defer | gocritic deferInLoop flags EG's own loop (`functions.go:97`) | ENFORCED | P1 (baseline) |
| EG-FN7 | `defer un(trace())` idiom | Effective Go #defer | — | NOT-STATIC | — |
| EG-FN8 | Manual read loop | Effective Go #defer | os.ReadFile | DECLINED | — |
| EG-D1 | Make the zero value useful | Effective Go #allocation_new | go-standards §5.4 (proposed): make the zero value useful | NOT-STATIC | — |
| EG-D2 | `new(expr)` | Effective Go #allocation_new | tricorder `newval` (constant initializers at any distance; non-constant initializers whose `&x` is in the next statement, D143); modernize `newexpr` (`func f(x T) *T { return &x }` helpers only) — missing: composite-literal initializers (`&T{…}`) and `var x T; &x` → `new(T)` (unscheduled) | PARTIAL | unscheduled |
| EG-D3 | Composite literal over `new` + assignments | Effective Go #composite_literals | tricorder `initstyle` (protobuf messages excepted) | ENFORCED | P5 |
| EG-D4 | Returning the address of a local is fine | Effective Go #composite_literals | — | NOT-STATIC | — |
| EG-D5 | Keyed fields when omitting | Effective Go #composite_literals | vet composites for imported types (D31); local positional allowed | ENFORCED | P1 (baseline) |
| EG-D6 | `new(T)` ≡ `&T{}` | Effective Go #composite_literals | Design §5 not enforced (agrees) | NOT-STATIC | — |
| EG-D7 | Index-keyed array/slice/map literals | Effective Go #composite_literals | — | NOT-STATIC | — |
| EG-D8 | `make` for slices, maps and channels; `new([]T)` is rarely useful | Effective Go #allocation_make | tricorder `initstyle` | ENFORCED | P5 |
| EG-D9 | Omit redundant make capacity | Effective Go #allocation_make | S1019 (`data.go:37`) | ENFORCED | P1 (baseline) |
| EG-D10 | Slices, not pointers to arrays | Effective Go #arrays | — | NOT-STATIC | — |
| EG-D11 | Slice bounds as Read limit | Effective Go #slices | — | NOT-STATIC | — |
| EG-D12 | Use append's result | Effective Go #append | SA4006/ineffassign (`data.go:64`), gocritic appendAssign | ENFORCED | P1 (baseline) |
| EG-D13 | 2-D allocation strategies | Effective Go #two_dimensional_slices | — | NOT-STATIC | — |
| EG-D14 | Comma-ok for map presence | Effective Go #maps | — | NOT-STATIC | — |
| EG-D15 | delete is safe on a missing key | Effective Go #maps | S1033 (`data.go:69`) | ENFORCED | P1 (baseline) |
| EG-D16 | Verbs match argument types | Effective Go #printing | vet printf, SA5009 (`data.go:99`) | ENFORCED | P1 (baseline) |
| EG-D17 | `%v` / `%+v` / `%#v` / `%T` semantics | Effective Go #printing | #2 (Secret leak) | DECLINED | — |
| EG-D18 | `String()` for custom formatting | Effective Go #printing | §4.2; tricorder enumstringer (int enums, D21) | ENFORCED | P1 (baseline) |
| EG-D19 | Values printed with fmt need `String`/`Error` on the value type (or are passed by pointer) | Effective Go #printing | tricorder `ptrstringer` | ENFORCED | P5 |
| EG-D20 | No recursive Sprintf in String | Effective Go #printing | vet printf (`data.go:78`) | ENFORCED | P1 (baseline) |
| EG-D21 | Forward variadics with `v...` | Effective Go #printing | vet printf (`data.go:94`) | ENFORCED | P1 (baseline) |
| EG-D22 | `...interface{}` | Effective Go #printing | → any; modernize/revive enforce | DECLINED | — |
| EG-D23 | Hand-written Min | Effective Go #printing | → min / slices.Min | DECLINED | — |
| EG-D24 | `append(x, y...)` | Effective Go #append | Compiler | NOT-STATIC | — |
| EG-D25 | "append must be built in" (no generics) | Effective Go #append | Generics, 1.18 | DECLINED | — |
| EG-I1 | iota enumerators | Effective Go #constants | §4.2; exhaustive | NOT-STATIC | — |
| EG-I2 | ByteSize `_ = iota` block | Effective Go #constants | #6 | DECLINED | — |
| EG-I3 | String on scalar types | Effective Go #constants | tricorder `enumstringer` | ENFORCED | P1 |
| EG-I4 | Package vars from runtime expressions | Effective Go #variables | #8 | DECLINED | — |
| EG-I5 | init() for setup, log.Fatal, flags | Effective Go #init | #1 | DECLINED | — |
| EG-M1 | Methods on any named type | Effective Go #pointers_vs_values | — | NOT-STATIC | — |
| EG-M2 | Pointer receiver to mutate | Effective Go #pointers_vs_values | SA4005 (`initmeth.go:68`); recvcheck for mixed kinds (`:53`) | ENFORCED | P1 (baseline) |
| EG-M3 | Match standard interface signatures (Write) | Effective Go #pointers_vs_values | vet stdmethods is partial | NOT-STATIC | — |
| EG-IF1 | Small interfaces named after the method | Effective Go #interfaces | interfacebloat max 5 (§12) | ENFORCED | P1 (baseline) |
| EG-IF2 | One type, several interfaces | Effective Go #interfaces | — | NOT-STATIC | — |
| EG-IF3 | Conversion to reach a method set (sort.IntSlice) | Effective Go #conversions | → slices.Sort | DECLINED | — |
| EG-IF4 | Avoid O(N²) string building | Effective Go #conversions | modernize stringsbuilder (`data.go:127`) | ENFORCED | P1 (baseline) |
| EG-IF5 | Mix concrete and interface cases in a type switch | Effective Go #interface_conversions | — | NOT-STATIC | — |
| EG-IF6 | Comma-ok assertions | Effective Go #interface_conversions | forcetypeassert (`ifaces.go:19`) | ENFORCED | P1 (baseline) |
| EG-IF7 | If-else assertion chain → type switch | Effective Go #interface_conversions | gocritic typeAssertChain (`ifaces.go:23`) | ENFORCED | P1 (baseline) |
| EG-IF8 | Return the interface, hide the type | Effective Go #generality | #3 | DECLINED | — |
| EG-IF9 | Compose through interfaces (Block → Stream) | Effective Go #generality | Matches §12 "accept interfaces" | NOT-STATIC | — |
| EG-IF10 | Methods on func/chan/int types (HandlerFunc) | Effective Go #interface_methods | — | NOT-STATIC | — |
| EG-IF11 | Protect shared counters | Effective Go #interface_methods | `-race` at runtime (D19) | NOT-STATIC | — |
| EG-B1 | `_` for irrelevant values | Effective Go #blank_assign | — | NOT-STATIC | — |
| EG-B2 | Never discard errors | Effective Go #blank_assign | errcheck `check-blank` (D38) | ENFORCED | P1 (baseline) |
| EG-B3 | Delete debug placeholders | Effective Go #blank_unused | tricorder `blankvar` | ENFORCED | P5 |
| EG-B4 | Blank import for side effects only | Effective Go #blank_import | revive `blank-imports` (D37) | ENFORCED | P1 (baseline) |
| EG-B5 | Runtime `_, ok := v.(I)` check | Effective Go #blank_implements | — | NOT-STATIC | — |
| EG-B6 | Compile-time assertion only when needed | Effective Go #blank_implements | #11 (weak) | DECLINED | — |
| EG-B7 | `os.IsNotExist` | Effective Go #blank_assign | forbidigo `^os\.Is…` (D37) | ENFORCED | P1 (baseline) |
| EG-E1 | Interface embedding | Effective Go #embedding | Appendix A uses it | NOT-STATIC | — |
| EG-E2 | Struct embedding to promote methods | Effective Go #embedding | Allowed, not enforced; go-standards §12 notes promoted methods become public API (D39) | NOT-STATIC | — |
| EG-E3 | Embed `*log.Logger` | Effective Go #embedding | #10 | DECLINED | — |
| EG-E4 | Embedded field name = type name | Effective Go #embedding | — | NOT-STATIC | — |
| EG-E5 | Name-conflict rules | Effective Go #embedding | — | NOT-STATIC | — |
| EG-E6 | Named, not embedded, mutex | Effective Go #allocation_new | gocritic exposedSyncMutex (`ifaces.go:96`) | ENFORCED | P1 (baseline) |
| EG-CC1 | Share by communicating; mutex is OK | Effective Go #sharing | Not a conflict with §13 | NOT-STATIC | — |
| EG-CC2 | Goroutine completion signalling | Effective Go #goroutines | §13 no fire-and-forget; §8.6 goleak | NOT-STATIC | — |
| EG-CC3 | Closures and loop variables | Effective Go #goroutines | modernize forvar; 1.22 | ENFORCED | P1 (baseline) |
| EG-CC4 | Buffered channel as semaphore | Effective Go #channels | §13 errgroup (SetLimit) | NOT-STATIC | — |
| EG-CC5 | Bound goroutine creation | Effective Go #channels | §13 | NOT-STATIC | — |
| EG-CC6 | Worker pool over a channel | Effective Go #channels | tricorder `chandir` (flags `handle(queue chan *Request)`) | ENFORCED | P1 |
| EG-CC6b | `quit chan bool` | Effective Go #channels | tricorder `sigchan` | ENFORCED | P5 |
| EG-CC7 | Channels of channels | Effective Go #chan_of_chan | — | NOT-STATIC | — |
| EG-CC8 | GOMAXPROCS(0) | Effective Go #parallel | forbidigo `^runtime\.NumCPU$` (D37) | ENFORCED | P1 (baseline) |
| EG-CC9 | Concurrency ≠ parallelism | Effective Go #parallel | — | NOT-STATIC | — |
| EG-CC10 | Leaky-buffer free list | Effective Go #leaky_buffer | sync.Pool note | NOT-STATIC | — |
| EG-ER1 | Return detailed errors | Effective Go #errors | §4.4 | NOT-STATIC | — |
| EG-ER2 | Custom error types with context | Effective Go #errors | §4.4 / Appendix B; errname enforces naming | NOT-STATIC | — |
| EG-ER3 | Expose wrapped Err (Unwrap) | Effective Go #errors | tricorder `errunwrap` | ENFORCED | P5 |
| EG-ER4 | Error strings name their origin | Effective Go #errors | §4.4 "actionable"; heuristic only | NOT-STATIC | — |
| EG-ER5 | Inspect errors by assertion | Effective Go #errors | errorlint enforces errors.As/Is | DECLINED | — |
| EG-ER6 | Libraries avoid panic | Effective Go #panic | tricorder `libpanic` | ENFORCED | P3 |
| EG-ER7 | Panic in init if setup fails | Effective Go #panic | #1 | DECLINED | — |
| EG-ER8 | Recover in server goroutines | Effective Go #recover | #4 | DECLINED | — |
| EG-ER9 | recover only works in a defer | Effective Go #recover | revive `defer` (D37) | ENFORCED | P1 (baseline) |
| EG-ER10 | Internal panic → error; never expose panics | Effective Go #recover | go-standards §4.5 (proposed): internal panic → error, never exposed (D36) | NOT-STATIC | — |
| EG-ER11 | Re-panic via unchecked assertion | Effective Go #recover | #7 | DECLINED | — |
| EG-ER12 | A method named `error` is fine | Effective Go #recover | — | NOT-STATIC | — |
| EG-W1 | `flag` globals in main | Effective Go #web_server | §6 Cobra; gochecknoglobals is excluded under `cmd/` | NOT-STATIC | — |
| EG-W2 | ListenAndServe with no timeouts or graceful stop | Effective Go #web_server | gosec G114 (`main.go:18`); §13.1 | ENFORCED | P1 (baseline) |
| EG-W3 | DefaultServeMux | Effective Go #web_server | forbidigo `^http\.(Handle\\|HandleFunc)$` (D37) | ENFORCED | P1 (baseline) |
| EG-W4 | Ignored `templ.Execute` error | Effective Go #web_server | errcheck (`main.go:26`) | ENFORCED | P1 (baseline) |
| EG-W5 | html/template auto-escaping | Effective Go #web_server | — | NOT-STATIC | — |
| EG-W6 | chart.apis.google.com over http | Effective Go #web_server | 404; scheme not caught | DECLINED | — |
| EG-W7 | `log.Fatal` only in main | Effective Go #web_server | revive deep-exit | ENFORCED | P1 (baseline) |
| EG-W8 | `log` vs slog | Effective Go #web_server | depguard `log$` (D37) | ENFORCED | P1 (baseline) |

## Upstream style-guide rules (mapped in Phase 2)

The upstream catalogue from `docs/research/upstream-rules.md`. Source cells cite `KEY#anchor`:
`CRC` Go Code Review Comments · `TC` Go Test Comments · `DC` Go Doc Comments · `EG` Effective Go
· `GG`, `GD` and `GB` the Google Go Style Guide's guide, decisions and best practices · `U` the
Uber Go Style Guide.

Each row's evidence is its fixture directory, `e2e/testdata/upstream/up<NNN>/`. The golden file
`e2e/testdata/upstream/expected.txt` pins what the baseline reports there, one `linter file:line`
per finding. `TestUpstreamStatusMatchesEvidence` checks that there are 124 rows, each with a
fixture directory; that every ENFORCED or PARTIAL row has a golden line; and that no GAP,
DECLINED or NOT-STATIC row has one. A golden update that removes a line under an ENFORCED row
re-statuses that row in the same commit. `docs/research/upstream-probe.md` records how each row
was mapped.

| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| UP-1 | Receiver name is short (1–2 letters), abbreviates the type, is never `this`/`self`/`me`, and is never `_` (omit it if unused) | CRC#receiver-names, GD#receiver-names | staticcheck `ST1006`; revive `receiver-naming` (max-length 2) — missing: `me`; abbreviates the type (P5) | PARTIAL | P5 |
| UP-2 | Receiver name is the same across all methods of a type | CRC#receiver-names, GD#receiver-names, DC#func | staticcheck `ST1016`; revive `receiver-naming` | ENFORCED | P2 |
| UP-3 | MixedCaps, no underscores in identifiers (exempt: Test/Benchmark/Example funcs in `_test.go`; cgo/syscall) | EG#mixed-caps, GG#mixedcaps, GD#underscores, CRC#mixed-caps, U#function-names | revive `var-naming`; staticcheck `ST1003` | ENFORCED | P2 |
| UP-4 | No ALL_CAPS or `k`-prefixed constant names | CRC#mixed-caps, GG#mixedcaps, GD#constant-names | revive `var-naming`; staticcheck `ST1003` — missing: `k` prefix (P5) | PARTIAL | P5 |
| UP-5 | Initialisms keep one case (URL, ID, HTTP, DB; DDoS, iOS and gRPC per GD's table); generated protobuf code is exempt | CRC#initialisms, GD#initialisms | revive `var-naming` (extra initialisms DB, IOS, GRPC); staticcheck `ST1003` — missing: `DDoS` (revive canonicalises initialisms to one case, so it would suggest the GD-incorrect `DDOS`); unexported `iOS`/`gRPC` forms (P5) | PARTIAL | P5 |
| UP-6 | No `Get` prefix on getters (exception: HTTP GET) | EG#Getters, GD#getters, GB#naming-conventions | — (getters without `Get`) | GAP | P5 |
| UP-7 | One-method interfaces named with `-er` | EG#interface-names | — (one-method interfaces named with `-er`) | GAP | P5 |
| UP-8 | Canonical method names and signatures (`String` not `ToString`; `Read`/`Write`/`Close`/`Flush`/`String` only with canonical signatures) | EG#interface-names | — (canonical method names and signatures; vet `stdmethods` skips them) | GAP | P5 |
| UP-9 | Package name is lowercase letters/digits only: no `_`, no mixedCaps (`_test` excepted) | EG#package-names, GD#package-names, U#package-names | staticcheck `ST1003`; revive `package-naming` | ENFORCED | P2 |
| UP-10 | No uninformative package names: util, utility, common, misc, helper, shared, lib, api, types, interfaces, model, testhelper | CRC#package-names, GD#package-names, GB#util-packages, U#package-names | revive `package-naming` (extra bad names) | ENFORCED | P2 |
| UP-11 | Package name not plural | U#package-names | — (declined, D160: the standard library uses plural names) | DECLINED | — |
| UP-12 | Package name equals the last import-path element (and the directory) | EG#package-names, U#import-aliasing | revive `package-directory-mismatch` | ENFORCED | P2 |
| UP-13 | No stutter with the package name (`chubby.ChubbyFile`, `widget.NewWidget` → `New`) | CRC#package-names, EG#package-names, GD#repetitive-with-package, GB#avoid-repetition | revive `exported` (stutter) — missing: `NewWidget` → `New` (P5) | PARTIAL | P5 |
| UP-14 | Method name doesn't repeat the receiver type; function name doesn't repeat param/result names | GB#avoid-repetition | — (name repeats receiver, param or result type) | GAP | P5 |
| UP-15 | Variable name doesn't repeat its type (`nameString`, `primaryProject *Project`) | GD#repetitive-with-type | — (variable name repeats its type) | GAP | P5 |
| UP-16 | Don't shadow predeclared identifiers (`len`, `error`, `new`, `string`, …) | U#avoid-using-built-in-names | gocritic `builtinShadow`, `builtinShadowDecl` | ENFORCED | P2 |
| UP-17 | Local variables don't shadow imported package names (`url`, `path`); package names avoid common variable names | GB#shadowing, GD#package-names | revive `import-shadowing`; gocritic `importShadow` — missing: package named like a common variable (P5) | PARTIAL | P5 |
| UP-18 | Error variables prefixed `Err`/`err`; error types end in `Error` | U#error-naming | errname; revive `error-naming`; staticcheck `ST1012` | ENFORCED | P2 |
| UP-19 | Functions that stop the program on error are named `Must*`, and are called only at package init or in tests | GD#must-functions | tricorder `libpanic` (a panicking function is named `Must*`), `mustcall` (`Must*` called only at package init, in `main`, or in tests) | ENFORCED | P5 |
| UP-20 | Printf-style wrappers have names ending in `f` | U#naming-printf-style-functions | goprintffuncname — missing: value-returning wrappers (P5) | PARTIAL | P5 |
| UP-21 | Renamed-import local names follow package-name rules and are the same across files; proto imports use a `pb` suffix; collisions use a `pkg` suffix (`urlpkg`) | GD#import-renaming, GB#protocol-buffer-messages-and-stubs | revive `import-alias-naming`; importas (`pb` alias) — missing: consistency across files; `pkg` suffix on collisions (P5) | PARTIAL | P5 |
| UP-22 | Rename imports only to resolve a collision (or when the package name doesn't match the path) | CRC#imports, GD#import-renaming, U#import-aliasing | revive `redundant-import-alias` — missing: alias with no collision (P5) | PARTIAL | P5 |
| UP-23 | Import groups separated by blank lines, stdlib first (Uber: 2 groups; Google: std / other / proto / side-effect) | CRC#imports, U#import-group-ordering, GD#import-grouping | goimports — missing: stdlib first when groups are already separated (declined: `gci`, C03, D50) | PARTIAL | — |
| UP-24 | Blank imports only in `package main` or tests (exception: `embed` with `//go:embed`) | CRC#import-blank, GD#import-blank-import-_, EG#blank_import | revive `blank-imports` — missing: a commented blank import in a library (P5) | PARTIAL | P5 |
| UP-25 | No dot imports | CRC#import-dot, EG#package-names, GD#import-dot-import- | revive `dot-imports`; staticcheck `ST1001` | ENFORCED | P2 |
| UP-26 | Every exported top-level name has a doc comment | CRC#doc-comments, GD#doc-comments, DC (intro) | revive `exported`; godoclint | ENFORCED | P2 |
| UP-27 | Doc comment begins with the symbol name, is a full sentence, and ends with a period | CRC#comment-sentences, GD#doc-comments, GD#comment-sentences, DC#type, DC#func | revive `exported`; staticcheck `ST1020`; godoclint; godot | ENFORCED | P2 |
| UP-28 | Package comment: exactly one file has it, adjacent to the `package` clause, starts with "Package <name>"; for `main` it starts with the capitalized command name | CRC#package-comments, GD#package-comments, DC#package, DC#cmd | godoclint; revive `package-comments`; staticcheck `ST1000` — missing: command-form comment for `package main` (P5) | PARTIAL | P5 |
| UP-29 | Functions returning bool are documented with "reports whether", without "or not" | DC#func | — ("reports whether", no "or not") | GAP | P5 |
| UP-30 | Deprecation notice is a paragraph starting exactly `Deprecated: ` | DC#deprecations | gocritic `deprecatedComment`; godoclint — missing: `@deprecated`; notice mid-paragraph (P5) | PARTIAL | P5 |
| UP-31 | Headings use `# ` syntax; notes use `MARKER(uid):` with MARKER of 2+ uppercase letters; no accidental code blocks (indented wrapped lines); no nested lists | DC#headings, DC#notes, DC#mistakes | gofmt; goimports (doc-comment reformat) — missing: `MARKER(uid):` note form (P5) | PARTIAL | P5 |
| UP-32 | Wrap long comment lines (80–100 common; no fixed number) | GD#comment-line-length | — (comment wrapping is line length: C02, D50) | DECLINED | — |
| UP-33 | Runnable `Example*` funcs belong in `_test.go` files; new packages should have examples | GD#examples, CRC#examples | — (`Example*` in a non-test file; "packages have examples" is not static) | GAP | P5 |
| UP-34 | Error strings not capitalized (unless proper noun, acronym or exported name) and no trailing punctuation | CRC#error-strings, GD#error-strings | revive `error-strings`; staticcheck `ST1005`; tricorder `errstring` (trailing `?`) | ENFORCED | P5 |
| UP-35 | Error strings identify their origin (`"image: unknown format"`) | EG#errors | — (origin prefix conflicts with go-standards §4.4, Appendix B: D50) | DECLINED | — |
| UP-36 | Don't discard errors with `_`; Google allows it only with a comment explaining why | CRC#handle-errors, GD#handle-errors, EG#blank_assign | errcheck (`check-blank`, D38) | ENFORCED | P2 |
| UP-37 | `error` is the last result | GD#returning-errors | revive `error-return`; staticcheck `ST1008` | ENFORCED | P2 |
| UP-38 | Exported funcs return the `error` interface, not a concrete error type | GD#returning-errors | tricorder `typednilerr` (exported funcs whose last result is a concrete error type) | ENFORCED | P5 |
| UP-39 | No `else` after an if-block that ends in return/break/continue/goto/panic | CRC#indent-error-flow, GD#indent-error-flow, EG#if, U#reduce-nesting | revive `indent-error-flow`, `superfluous-else` | ENFORCED | P2 |
| UP-40 | Use an extra bool/error result instead of in-band sentinels (-1, "") | CRC#in-band-errors, GD#in-band-errors | tricorder `inband` (`-1`/`""` returned inside an error or `ok` guard; other in-band values need intent, not static) | ENFORCED | P5 |
| UP-41 | No "failed to" / "error" filler in wrap context | U#error-wrapping, GB#adding-information-to-errors | tricorder `errstring` | ENFORCED | P5 |
| UP-42 | Put `%w` at the end (`": %w"`), except when wrapping a sentinel as a category | GB#placement-of-w-in-errors, GB#sentinel-error-placement | tricorder `errstring` | ENFORCED | P5 |
| UP-43 | Don't distinguish errors by their string | GB#error-structure, TC#test-error-semantics, GD#test-error-semantics | tricorder `errstrcmp` (`Error()` text in comparisons, `switch` tags and `strings` matchers; testify `EqualError`/`ErrorContains` and their `…f` forms and `Contains`/`Equal` value assertions; tests included, D162) | ENFORCED | P5 |
| UP-44 | Handle an error once: don't log and also return it | U#handle-errors-once, GB#logging-errors | tricorder `logandreturn` (a log and a return of the same error in one statement list) | ENFORCED | P5 |
| UP-45 | Static message → `errors.New`, not `fmt.Errorf` without verbs | U#error-types | — (C08) | DECLINED | — |
| UP-46 | Use comma-ok type assertions | U#handle-type-assertion-failures | forcetypeassert | ENFORCED | P2 |
| UP-47 | No panic for normal error handling or in libraries (init / `Must*` / internal panic-recover excepted); panics must not escape the package | CRC#dont-panic, GD#dont-panic, EG#panic, EG#recover, U#dont-panic, GB#when-to-panic | tricorder `libpanic` (`Must*` functions, recovering functions and `init()` functions (gochecknoinits reports those) are exempt; a helper whose panic its caller recovers needs a justified nolint) | ENFORCED | P3 |
| UP-48 | In tests, use `t.Fatal`/`t.FailNow`, not panic | U#dont-panic | tricorder `testpanic` | ENFORCED | P3 |
| UP-49 | `os.Exit` / `log.Fatal*` only in `main()`, and at most once there (the `run()` pattern) | U#exit-in-main, U#exit-once | revive `deep-exit`; tricorder `mainexit` (exit once in `main`) | ENFORCED | P5 |
| UP-50 | Don't exit in a function that has pending defers (they are skipped) | U#exit-in-main, GB#cleanup (cites GoTip #110) | gocritic `exitAfterDefer` | ENFORCED | P2 |
| UP-51 | `ctx context.Context` is the first parameter; test helpers use ctx, then t, then the rest | CRC#contexts, GD#contexts, GD#test-helpers | revive `context-as-argument` | ENFORCED | P2 |
| UP-52 | No `context.Context` struct fields, including option structs (exemption: signature forced by an interface) | CRC#contexts, GD#contexts, GB#option-structure | containedctx | ENFORCED | P2 |
| UP-53 | No custom context types, and no interfaces other than `context.Context` in signatures | CRC#contexts, GD#custom-contexts | containedctx; tricorder `ctxtype` | ENFORCED | P5 |
| UP-54 | No `context.Background()` mid-callchain in libraries; tests use `t.Context()`; cobra uses `cmd.Context()` | GD#contexts, GB#complex-command-line-interfaces | contextcheck; usetesting; tricorder `cobractx` | ENFORCED | P3 |
| UP-55 | A func taking ctx should usually return `error` | GD#returning-errors | tricorder `ctxerr` (a ctx-taking func that observes cancellation or calls a failing ctx-taking func; "usually" is judgement, not static) | ENFORCED | P5 |
| UP-56 | Channel buffer size is 0 or 1 | U#channel-size-is-one-or-none | — (C17) | DECLINED | — |
| UP-57 | Don't embed `sync.Mutex`/`RWMutex` (even in unexported types); no `*sync.Mutex` fields | U#zero-value-mutexes-are-valid, U#embedding-in-structs | gocritic `exposedSyncMutex`; embeddedstructfieldcheck (`forbid-mutex`); tricorder `mutexfield` | ENFORCED | P5 |
| UP-58 | Don't copy locks, or values whose methods are on `*T` (e.g. `bytes.Buffer`) | CRC#copying, GD#copying | govet `copylocks`; tricorder `nocopy` (D182's types) — missing: other types whose methods are all on `*T` (declined, D168) | PARTIAL | — |
| UP-59 | Pointer receiver when the struct has a mutex or the method mutates it; no pointer receivers on map/func/chan types; don't mix pointer and value receivers | CRC#receiver-type, GD#receiver-type | govet `copylocks`; staticcheck `SA4005`; recvcheck; tricorder `refrecv` (map, chan and func types) | ENFORCED | P5 |
| UP-60 | No goroutines in `init()` | U#no-goroutines-in-init | gochecknoinits (C13) | ENFORCED | P2 |
| UP-61 | Every goroutine has an obvious exit and a way to wait (WaitGroup, done chan, ctx); prefer synchronous APIs | CRC#goroutine-lifetimes, GD#goroutine-lifetimes, U#dont-fire-and-forget-goroutines, CRC#synchronous-functions | tricorder `golife`, `nogoinctor` ("prefer synchronous APIs" is not static) | ENFORCED | P5 |
| UP-62 | No `t.Fatal`/`FailNow` from spawned goroutines | GB#dont-call-tfatal-from-separate-goroutines | govet `testinggoroutine`; staticcheck `SA2002`; tricorder `gofatal` (`wg.Go`/`errgroup.Go`/`TryGo` literals) | ENFORCED | P5 |
| UP-63 | Specify channel direction on parameters | GB#channel-direction | tricorder `chandir` | ENFORCED | P2 |
| UP-64 | Typed atomics instead of raw `atomic.AddInt32`-style calls on plain ints | U#use-gouberorgatomic | modernize `atomictypes`; forbidigo (raw atomic functions) | ENFORCED | P2 |
| UP-65 | `defer` for cleanup (Unlock, Close) | U#defer-to-clean-up | tricorder `lockdefer` (a lock held at an exit or past its block) — missing: straight-line `Lock`…`Unlock` with no exit between (declined, D180); `Close` follows D38 | PARTIAL | — |
| UP-66 | Avoid `init()`; when used, keep it deterministic: no env, I/O, `os.Args` or working directory | U#avoid-init | gochecknoinits (C13) | ENFORCED | P2 |
| UP-67 | Avoid mutable globals (including func vars); libraries shouldn't export behaviour-controlling package vars | U#avoid-mutable-globals, GB#global-state | gochecknoglobals | ENFORCED | P2 |
| UP-68 | Flags defined only in `package main` | GD#flags | depguard (`flag`, `pflag` outside `cmd/`, `examples/`, tests) | ENFORCED | P2 |
| UP-69 | Top-level `var`: omit the type when it matches the expression | U#top-level-variable-declarations | revive `var-declaration` | ENFORCED | P2 |
| UP-70 | Unexported globals prefixed `_` (conflicts with GD#underscores) | U#prefix-unexported-globals-with-_ | — (C01) | DECLINED | — |
| UP-71 | Almost never a pointer to an interface; don't pass `*string` just to save bytes | U#pointers-to-interfaces, CRC#pass-values, GD#pass-values | gocritic `ptrToRefParam`; tricorder `ptrparam` | ENFORCED | P5 |
| UP-72 | Interface assertion `var _ I = (*T)(nil)` uses a zero-value RHS | U#verify-interface-compliance | tricorder `blankvar` | ENFORCED | P5 |
| UP-73 | Accept interfaces, return concrete types; no producer-side interfaces "for mocking"; no test doubles exported from production packages (shared ones go in `<pkg>test`) | CRC#interfaces, GD#interfaces, GB#avoid-unnecessary-interfaces, GB#designing-effective-interfaces | ireturn; iface; tricorder `testdouble` | ENFORCED | P5 |
| UP-74 | Keep interfaces small, and unexported if only used internally | GD#interfaces, GB#interface-ownership-and-visibility | interfacebloat — missing: exported interface used only internally (P6) | PARTIAL | P6 |
| UP-75 | Don't embed types in exported structs | U#avoid-embedding-types-in-public-structs | — (D39) | DECLINED | — |
| UP-76 | Embedded fields first, followed by a blank line | U#embedding-in-structs | embeddedstructfieldcheck | ENFORCED | P2 |
| UP-77 | Enums start at `iota + 1` unless zero is the meaningful default | U#start-enums-at-one | — (design §5, D15) | DECLINED | — |
| UP-78 | `time.Duration` for periods, `time.Time` for instants; at an external boundary, an int period carries its unit in its name (Uber gives instants an RFC 3339 string; the fleet names the unit, as revive `epoch-naming` does) | U#use-time-to-handle-time | revive `epoch-naming`; tricorder `timeunit` | ENFORCED | P5 |
| UP-79 | Tag fields of marshaled structs | U#use-field-tags-in-marshaled-structs | musttag (with `sigs.k8s.io/yaml` entries) | ENFORCED | P2 |
| UP-80 | Use `any`, not `interface{}` | GD#use-any | revive `use-any`; modernize `any` | ENFORCED | P2 |
| UP-81 | Type aliases are rare: mainly for migration, not where a defined type is needed | GD#type-aliases | tricorder `typealias` (cross-package aliases are the migration case) | ENFORCED | P5 |
| UP-82 | Don't write generics with only one instantiation | GD#generics | — (single instantiation needs a whole-program view) | NOT-STATIC | P6 |
| UP-83 | Many params → option struct or functional options (Uber: ≥3 args); options take a value (`FailFast(bool)`) | U#functional-options, GB#function-argument-lists, GB#variadic-options | revive `argument-limit` (6+ parameters outside tests, D61, D82); tricorder `optionstyle` — missing: Uber's heuristic of reaching for options at 3+ arguments (not adopted, D61) | PARTIAL | — |
| UP-84 | Copy slices/maps at API boundaries | U#copy-slices-and-maps-at-boundaries | tricorder `boundarycopy` (locked returns, setters; "be wary" of unlocked returns and constructors is judgement) | ENFORCED | P5 |
| UP-85 | `:=` for explicit non-zero initialization in funcs (grouped `var ( … )` blocks excepted) | U#local-variable-declarations, GB#initialization | tricorder `initstyle` | ENFORCED | P5 |
| UP-86 | Zero values via `var x T`, not `x := T{}` / `[]T{}` (JSON `[]` exception) | CRC#declaring-empty-slices, U#use-var-for-zero-value-structs, GB#declaring-variables-with-zero-values, GD#nil-slices | revive `enforce-slice-style`; tricorder `initstyle` (structs and arrays) | ENFORCED | P5 |
| UP-87 | Return `nil`, not `[]T{}`; test emptiness with `len(s) == 0`, not `s == nil` | U#nil-is-a-valid-slice, GD#nil-slices | revive `enforce-slice-style` — missing: `s == nil` emptiness tests (P5) | PARTIAL | P5 |
| UP-88 | `&T{}` rather than `new(T)`; `make` for empty maps | U#initializing-struct-references, U#initializing-maps | — (C08) | DECLINED | — |
| UP-89 | Keyed struct literals (Google: required for types from other packages) | GD#field-names, U#use-field-names-to-initialize-structs, GB#use-field-names-in-struct-literals | govet `composites` (other packages' types; local types not required, C16) | ENFORCED | P2 |
| UP-90 | Omit zero-value fields in keyed literals (test tables excepted) | U#omit-zero-value-fields-in-structs, GD#zero-value-fields | — (declined, D190: the guides' exception is judgement; 18 of 21 corpus hits deliberate) | DECLINED | — |
| UP-91 | Closing brace of a multi-line literal on its own line; cuddled braces only in limited cases | GD#matching-braces, GD#cuddled-braces | — (declined, D163: formatter-owned) | DECLINED | — |
| UP-92 | Omit repeated type names in slice/map literals | GD#repeated-type-names | gofmt (`simplify`) | ENFORCED | P2 |
| UP-93 | Group adjacent related const/var/type/import declarations | U#group-similar-declarations | goimports (imports) — missing: const/var/type grouping (declined, D163: formatter-owned) | PARTIAL | — |
| UP-94 | Same variable assigned in both branches → default value plus a single `if` | U#unnecessary-else | — (same variable assigned in both branches) | GAP | P5 |
| UP-95 | Reduce variable scope (if-init) without adding nesting | U#reduce-scope-of-variables | — (scope reducible with if-init) | GAP | P5 |
| UP-96 | Raw strings to avoid escaping; backticks for multi-line constants | U#use-raw-string-literals-to-avoid-escaping, GB#constant-strings | — (raw strings to avoid escapes) | GAP | P5 |
| UP-97 | No Yoda conditions (constant on the left) | GD#conditionals-and-loops | gocritic `yodaStyleExpr`; staticcheck `ST1017` — missing: named constant on the left (P5) | PARTIAL | P5 |
| UP-98 | Don't line-break `if` conditions, function signatures or `switch`/`case` lines | GD#conditionals-and-loops, GD#function-formatting, GD#indentation-confusion | — (line-broken signatures, conditions, case lists) | GAP | P5 |
| UP-99 | No redundant unlabeled `break` at the end of a `switch` case | GD#switch-and-break | staticcheck `S1023` | ENFORCED | P2 |
| UP-100 | Naked returns only in short funcs; don't name results just for naked returns or when the name repeats the type | CRC#named-result-parameters, CRC#naked-returns, GD#named-result-parameters | nakedret — missing: result name repeats its type (P5); "named only for naked returns" is intent (`bare-return`, D37) | PARTIAL | P5 |
| UP-101 | Naked bool arguments are unclear (see conflicts for the fix) | U#avoid-naked-parameters | — (C07) | DECLINED | — |
| UP-102 | File order: types/const/var, then exported funcs; constructor after its type; methods grouped by receiver | U#function-grouping-and-ordering | gocritic `typeDefFirst` — missing: Uber file ordering (declined: `funcorder`, D49) | PARTIAL | — |
| UP-103 | Limit nesting depth | U#reduce-nesting | revive `max-control-nesting` (5) | ENFORCED | P2 |
| UP-104 | gofmt-clean | GG#formatting, CRC#gofmt, EG#formatting | gofmt; goimports | ENFORCED | P2 |
| UP-105 | Line length (Uber: soft limit 99) | U#avoid-overly-long-lines | — (C02) | DECLINED | — |
| UP-106 | Use `%q` rather than `'%s'` or `"\"%s\""` in output meant for humans | GD#use-q | gocritic `sprintfQuotedString`; tricorder `printfstyle` (`'%s'` and `"%s"` in human-output calls; `Sprintf`/`Appendf` output may feed SQL or shell, D191) | ENFORCED | P5 |
| UP-107 | A format string declared outside a literal is a `const` | U#format-strings-outside-printf | govet `printf`; staticcheck `SA1006`; tricorder `printfstyle` (could-be-const local and unexported package-level variables; formats from parameters, fields and calls are outside Uber's text) | ENFORCED | P5 |
| UP-108 | Use the non-`f` variant when there's nothing to format (Google's logging tip, applied to every printf-family call) | GD#logging | staticcheck `S1039`; perfsprint; tricorder `printfstyle` (callees with a non-`f` sibling; the `Errorf` clause is C08) | ENFORCED | P5 |
| UP-109 | `strconv` over `fmt` for primitive conversions | U#prefer-strconv-over-fmt | perfsprint (`errorf: false`, C08) | ENFORCED | P2 |
| UP-110 | Don't repeat `[]byte("const")` conversions in hot loops | U#avoid-repeated-string-to-byte-conversions | tricorder `constbytes` (conversions that escape syntactically; a concrete callee that stores or boxes its argument is a known miss) | ENFORCED | P5 |
| UP-111 | `strings.Builder` for piecemeal building; `fmt.Fprintf` to writers | GB#prefer-stringsbuilder-for-constructing-a-string-piecemeal, GB#prefer-fmtsprintf-when-formatting | modernize `stringsbuilder`; gocritic `preferFprint`; staticcheck `QF1012`; perfsprint | ENFORCED | P2 |
| UP-112 | Capacity hints for `make` | U#prefer-specifying-container-capacity, GB#size-hints | prealloc (slices); revive `enforce-slice-style` — missing: map size hints (declined: C09, D14) | PARTIAL | — |
| UP-113 | `crypto/rand`, not `math/rand` (or `/v2`), for keys | CRC#crypto-rand, GD#cryptorand | gosec `G404`; depguard (`math/rand`) | ENFORCED | P2 |
| UP-114 | No assertion libraries or third-party test frameworks | TC#assert-libraries, GD#assertion-libraries, GD#use-package-testing | — (C11, D23) | DECLINED | — |
| UP-115 | Failure message: got before want, using "got/want" (not expected/actual), and name the function: `F(%v) = %v, want %v` | CRC#useful-test-failures, TC#got-before-want, TC#identify-the-function, GD#got-before-want, GD#identify-the-function | — (got before want, got/want wording, name the function) | GAP | P5 |
| UP-116 | Don't identify table rows by index | TC#identify-the-input, GD#identifying-the-row | — (table rows identified by index) | GAP | P5 |
| UP-117 | Keep going: `t.Error` + `continue` in non-subtest loops; `t.Fatal` only for setup or inside `t.Run` | TC#keep-going, GD#keep-going, GB#terror-vs-tfatal | tricorder `fatalloop` — missing: `if err != nil { t.Fatal }` inside an assertion loop, which is statically indistinguishable from setup (P5) | PARTIAL | P5 |
| UP-118 | Helpers that take `testing.TB` and report failures call `t.Helper()` | TC#mark-test-helpers, GD#test-helpers | thelper | ENFORCED | P2 |
| UP-119 | `cmp.Equal`/`cmp.Diff`, not `reflect.DeepEqual`; diffs carry a `(-want +got)` legend | TC#equality-comparison-and-diffs, TC#print-diffs, GD#equality-comparison-and-diffs, GD#print-diffs | — (go-cmp vs testify: D23, D50) | DECLINED | — |
| UP-120 | Compare full structs, not field by field; don't compare serialized bytes | TC#compare-full-structures, TC#compare-stable-results, GD#full-structure-comparisons | — (whole-struct comparison; low priority, D50) | GAP | P5 |
| UP-121 | Subtest names have no spaces, slashes or non-printing characters | TC#choose-human-readable-subtest-names, GD#subtest-names | — (subtest names without spaces, slashes or escapes) | GAP | P5 |
| UP-122 | Table-test conventions: `tests`, `tt`, `give`/`want` | U#test-tables | — (Uber-only table naming: D5, D50) | DECLINED | — |
| UP-123 | No conditional logic or func-typed fields in test tables (one `shouldErr` is OK) | U#test-tables, GD#table-driven-tests, TC#table-driven-tests-vs-multiple-test-functions | — (branching bools or func fields in test tables) | GAP | P5 |
| UP-124 | Same-package tests don't import the package under test | GD#tests-in-the-same-package | the Go compiler (`typecheck`: import cycle not allowed in test) | ENFORCED | P2 |

## Upstream conflicts

Places where the upstream guides disagree with each other (`upstream-rules.md`, "Conflicts
between sources"). go-standards settles a conflict where it speaks; the rest take the defaults
of the Phase 1 design §5 (D31).

| ID | Conflict | Resolution |
|---|---|---|
| C01 | `_` prefix on unexported globals | Not enforced (design §5) |
| C02 | Line length | Not enforced; `lll` off (design §5) |
| C03 | Import groups | goimports `local-prefixes` = module: std / third-party / local (D31) |
| C04 | Dot imports | Banned except in `_test.go` (revive `dot-imports`, design §5) |
| C05 | Constructors returning interfaces | Return structs (go-standards §12, ireturn); stdlib-interface carve-out (D36) |
| C06 | Compile-time interface assertions | Allowed, not required (D31) |
| C07 | Naked bool arguments | Not enforced (design §5) |
| C08 | `&T{}` vs `new(T)`, map literal vs `make`, `errors.New` vs verb-free `fmt.Errorf` | Not enforced (design §5) |
| C09 | Capacity hints | `prealloc` in simple cases (D14) |
| C10 | `%w` default | `%w` default; `%v` at a deliberate public boundary (D16) |
| C11 | Assertion libraries | testify allowed, one style per file (D23) |
| C12 | Where to exit | `os.Exit`/`log.Fatal` only in `main` (revive `deep-exit`) |
| C13 | `init()` | No `init()` except plugin registration (D26, D36) |
| C14 | `recover` | No blanket `recover()` (D20, D36) |
| C15 | Doc comment first word | Doc comments start with the symbol name (go-standards §11.2) |
| C16 | Keyed literals | Keyed literals for other packages' types only (vet `composites`, D31) |
| C17 | Weaker conflicts | Channel size not enforced; underscores in test package names not enforced (D31) |
