# go-tricorder Phase 5, slice 5a.1: `mustcall` and `errstrcmp` follow-ups — Design addendum

**Date:** 2026-10-16
**Status:** Approved by jacaudi 2026-10-16 ("approve 2, 3.1–3.3 and the follow-up branch"), after the
research summarised in §2; revised after design gate 1 (1 blocking, 5 significant, 12 minor findings,
all addressed in place; none changes an approved decision or message text). Decisions D186–D189
continue the Phase 5 log.
**Amends:** [`2026-10-16-go-tricorder-phase5-design.md`](2026-10-16-go-tricorder-phase5-design.md)
§6.4 (`errstrcmp`) and §6.5 (`mustcall`), as merged in slice 5a (`main` at `5a0e4da`); it also
amends D152 (which named seven slices) and §14's "an addendum may only close §8's open points" for
this one slice, on jacaudi's approval. Every other Phase 5 decision stands, and slice 5a's plan rulings
(`docs/plans/2026-10-16-go-tricorder-phase5a-implementation.md`, Plan-level rulings 1–47) still bind
the two rules except where §4 says otherwise. Slice 5b starts after this branch merges.
**Non-goals:** no go-standards text changes (the handoff's go-standards diff is empty); no new
analyzer; `mustcall` still never reports a package-level `var t = template.Must(template.ParseFiles(…))`
(the hoisted form of the hazard §2 cites) — a follow-up the roadmap records (§5, task 3).

## 1. Goal

Make two slice-5a rules match verified Go practice before slice 5b builds on them:
- `mustcall`'s fixed-input advice no longer tells authors to hoist a call that reads files, and
  names the read-only condition a shared value needs (D186);
- `errstrcmp` sees the symmetric comparisons and testify's formatted assertions it missed (D187).

It also brings the Phase 5 design's text in line with what slice 5a shipped (D188).

## 2. Evidence (research, 2026-10-16; primary sources)

- `Must` is meant for package-level variable initialization: `text/template/helper.go:19-23`,
  `html/template/template.go:364-368`, `regexp/regexp.go:306-308` (Go 1.27.2).
- A parsed template executes safely in parallel (`text/template/doc.go:27`), but construction is not
  concurrent-safe (`text/template/template.go:56-58`); `html/template` refuses `Parse`, `Clone` and
  `AddParseTree` after execution (`html/template/template.go:91, 217, 251`); `Funcs` after parsing
  replaces functions used at execution (`text/template/template.go:170-173`), so on a shared template
  it changes every caller's output (inference from the doc text).
- `ParseFiles` and `ParseGlob` read through `os.ReadFile` and `filepath.Glob`
  (`text/template/helper.go:124, 166-168`).
- Google decisions "Must functions": "only be called early on program startup, not on things like
  user input"; best practices: initialization errors such as configuration go back to `main`. Uber
  "Avoid init()" (about `init`, applied here to package-variable initializers, which run in the same
  phase): avoid filesystem and working-directory dependence at initialization.
- `go test` runs each test binary in its package directory (`cmd/go/internal/test/test.go:1673`
  sets `cmd.Dir = a.Package.Dir`), so a hoisted relative `template.ParseFiles` in a library panics
  at package initialization in importers' tests. Go 1.16's `//go:embed` plus `template.ParseFS`
  reads the same files from the binary (`api/go1.16.txt`); embed patterns are relative to the
  package directory and may not start with `/` or contain `..` (`embed/embed.go:66-69`).
- `strings.EqualFold` reports whether its two arguments are equal under case folding, and
  `strings.Compare` orders them (`strings/strings.go:1182-1185`, `strings/compare.go:9-10`, Go
  1.27.2): either argument may carry the text being compared. `Contains`, `ContainsAny`,
  `HasPrefix`, `HasSuffix` and `Index` with the error text as the second argument search for the error
  inside other text, which is not distinguishing errors by text.
- testify `EqualErrorf` and `ErrorContainsf` exist as `assert` and `require` functions and
  `*Assertions` methods, with the error at the same argument position as `EqualError` and
  `ErrorContains` (testify v1.11.1 and v1.12.1: `assert/assertion_format.go:92, 152`,
  `assert/assertion_forward.go:166, 289`, `require/require.go:203, 356`,
  `require/require_forward.go:167, 290`; v1.7.0 has no `ErrorContainsf`). testifylint treats a `…f`
  name as its base name (`call_meta.go:56-59` at testifylint commit `720065d`).
- No mainstream linter treats `ParseFiles` as fixed input (gochecknoglobals, go-critic `regexpMust`,
  staticcheck, revive read), and none checks error-text comparison (errorlint `comparison` covers only
  `error`-typed operands; testifylint never flags `EqualError`).

## 3. Decisions

| # | Decision | Chosen | Why |
|---|---|---|---|
| D186 | `mustcall` fixed-input messages | Three classes replace §6.5's single fixed-input message (§4.1). The regexp-compile message and the runtime-input message are unchanged | jacaudi (decision 2). A file read is not input fixed at build time; a shared value is safe only while callers treat it as read-only. Amended 2026-10-16 (jacaudi): class 2 also says "that callers only read or Execute" (final review S1). |
| D187 | `errstrcmp` coverage | Both arguments of `strings.EqualFold` and `strings.Compare` are checked; the other five `strings` functions stay first-argument-only; testify `EqualErrorf` and `ErrorContainsf` are matched exactly like `EqualError` and `ErrorContains` (§4.2) | jacaudi (decision 3.1–3.3) |
| D188 | Phase 5 design text | The Phase 5 design's Status becomes Approved, and its §6.1, §6.3–§6.7 and §9 gain "Amended after slice 5a" notes from the source map in §4.3; the roadmap's cache-salt follow-up records jacaudi's decision (noted, not reported upstream) | jacaudi (decision 5, decision 4). Slice 5b's plan is written against this design; it must describe the shipped code |
| D189 | Further `errstrcmp` shapes | Resolved 2026-10-16 (jacaudi, after the probe of all 31 personal Go repos): testify `Contains`/`NotContains` (error text as the container) and `Equal`/`NotEqual` (error text as either value), as functions and `*Assertions` methods with their `…f` forms, are reported (§4.2); the regexp shapes stay deferred (0 hits) | Probe: `Contains` 112 hits in 5 repos, all distinguishing errors by text (the testify spelling of `strings.Contains`, already reported); `Equal` 1 (a stored message compared with the error text, a known false positive); regexp 0 |

## 4. Rules

### 4.1 `mustcall` (amends Phase 5 design §6.5)

§6.5's Reports, Ignores and Files stay, and so does the shipped fixed-input test, which is §6.5's
text as slice 5a's plan ruling 28 reads it: **a call's inputs are its receiver (for a method call)
followed by its arguments, at every level of a template chain; a call with no inputs at all is
runtime input** (pinned by the shipped fixtures `MustLoad()`, `r.MustWith("1")` and
`template.Must(t.Parse(page))`, all runtime). A "fixed chain" is every call that test visits while
deciding the input is fixed.

The test gains one distinction: a `text/template` or `html/template` `ParseFiles` or `ParseGlob`
call (package function or `*Template` method, matched by object) that the fixed-input test visits in
a fixed chain marks the input as a **file read**. Its own inputs must still be fixed: a
`t.ParseFiles("a.tmpl")` whose receiver `t` is a parameter is runtime input (class 1).

For clause 1 (Must call), the message is picked in this order, first match wins:
1. **Runtime input** (the call has no inputs, or any input is not fixed): unchanged —
   `<call> can panic at run time inside <F>; call the error-returning form and return the error (Google style: Must functions)`.
2. **File read** (fixed, with a `ParseFiles`/`ParseGlob` in the chain):
   `<call> reads files relative to the working directory inside <F>; embed them with //go:embed and parse once with template.ParseFS in a package-level var that callers only read or Execute, or call the error-returning form and return the error (Google style: Must functions)`.
   For an absolute path or a file outside the package directory, "relative to the working
   directory" is loose and `//go:embed` cannot reach the file; the second remedy still holds (D133
   holds).
3. **Compiled-in template** (fixed, no file read, and the Must callee is a function or method
   declared in `text/template` or `html/template`):
   `<call> runs inside <F> on input fixed at build time; build it once in a package-level var that callers only read or Execute, so a bad input fails at startup and in go test (Google style: Must functions)`.
4. **Other `Must*`** (fixed, and the callee declared anywhere else: a user's own `MustX`, a method
   `Must` on a type, or a non-template standard-library `Must*`):
   `<call> runs inside <F> on constant arguments; unless it reads files or the environment or <F> changes the result, build it once in a package-level var so a bad input fails at startup and in go test; otherwise call the error-returning form and return the error (Google style: Must functions)`.
   For a fixed input that is not a constant (a `//go:embed` variable, a template chain, a
   `template.FuncMap` literal, a constant receiver's method call), "constant arguments" is loose
   wording; the advice is still correct (D133 holds).

Clause 2 (regexp compile) keeps its message and precedence:
`<call> compiles a constant pattern on every call to <F>; compile it once in a package-level var (Google style: Must functions)`.
A call matching both clauses still gets the regexp message.

**Evidence and churn:** every corpus hit is runtime input (stormglass 39; diyddns 3, including
`webui.go:158, 162` per slice 5a ruling 31) or a constant regexp (fleet-cli 3). None is fixed input,
so neither the counts (39/3/3) nor any corpus message changes; the fixtures alone exercise the new
classes. Golden lines carry no message text: the upstream golden (235 lines) and
`e2e/testdata/current/expected.txt` are unchanged. Every existing fixture expectation that matches
the old fixed-input message moves to its class's new message; runtime and regexp expectations do
not change.

### 4.2 `errstrcmp` (amends Phase 5 design §6.4)

§6.4's Reports clause 3 becomes: the first argument of `strings.Contains`, `ContainsAny`,
`HasPrefix`, `HasSuffix` or `Index`, or **either argument** of `strings.EqualFold` or
`strings.Compare` — in each case directly, through `strings.ToLower`, `ToUpper` or `TrimSpace`, or
through one never-reassigned `:=` local, exactly as §6.4 already reads the first argument. The
testify clause becomes: `assert`/`require` `EqualError`, `EqualErrorf`, `ErrorContains` and
`ErrorContainsf` (function or `*Assertions` method). Everything else in §6.4 stays, including the
message, the Ignores and D184's suppressions.

Reporting is once per distinct `x.Error()` call, as today: `strings.EqualFold(a.Error(), b.Error())`
gives two diagnostics (as `==` already does), and `strings.EqualFold(msg, msg)` over one local gives
one.

**Known false positives (D153), added:** `strings.Compare(a.Error(), b.Error())` in a sort
comparator only orders errors by text and now gets two diagnostics; suppress with
`//nolint:tricorder // errstrcmp: <why>`.

**Evidence and churn:** a grep of the three corpora finds no `EqualErrorf`/`ErrorContainsf` and no
`EqualFold`/`Compare` whose second argument is error text, and go-tricorder's only `EqualFold`
(`analyzers/errstring/errstring.go:97`) is not error text. Predicted: churn unchanged at
22/64/27 (tests included), self-lint 0, upstream golden 235 lines and `current/expected.txt`
unchanged. The builder confirms with the churn script and `-update`; a changed count is listed hit
by hit in the task report, and an unpredicted golden line follows D185.

**testify value assertions (D189, resolved 2026-10-16):** `assert`/`require` `Contains`,
`Containsf`, `NotContains` and `NotContainsf` (function or `*Assertions` method) are reported when
the container argument is an error's text, and `Equal`, `Equalf`, `NotEqual` and `NotEqualf` when
either value argument is, resolved as above. The `Contains` needle is not checked. Known false
positive: `Equal` comparing a stored or transmitted message with the error text, where the text is
the data under test (fleet-api `internal/queue/classifier_test.go:410`); suppress with
`//nolint:tricorder // errstrcmp: <why>`.

### 4.3 D188's source map (task 3)

| Phase 5 design section | Note text says | Source |
|---|---|---|
| Status line | `Approved 2026-10-16 together with its run contract; amended after slice 5a by the notes below and by docs/designs/2026-10-16-go-tricorder-phase5a1-addendum.md (D186–D189).` | jacaudi's approval, 2026-10-16 |
| §6.1 `typednilerr` | an unexported package-level variable of the package whose every assignment is non-nil and whose address is never taken is provably non-nil; a last result that is not nillable gets the message without "a nil <T>" | slice 5a plan rulings 3 and 12 (`d4ac3d7`) |
| §6.3 `errunwrap` | a declared or promoted `Is(error) bool` or `As(any) bool` also counts as reaching the cause | `40815a9` |
| §6.4 `errstrcmp` | amended by the slice 5a.1 addendum §4.2 | this addendum |
| §6.5 `mustcall` | amended by the slice 5a.1 addendum §4.1; the Evidence's diyddns `webui.go:158, 162` are runtime input (slice 5a ruling 31), not fixed input | this addendum; ruling 31 |
| §6.6 `mainexit` | decode-once checks `Execute` across the decoder set (ruling 33), and for an exit in `main` the unit is `main` plus every same-package function `main` calls directly | ruling 33 (`7067cf4`), `05af689` |
| §6.7 `libloglevel` | the `cmd` boundary is the package's import path below its module path | slice 5a plan ruling 37 (`42f78d3`) |
| §9 lint cache | the path is the `GCL_CACHE` task var, set on each `bin/custom-gcl` command line so an exported `GOLANGCI_LINT_CACHE` cannot override it; `go:test` and `e2e` no longer see the variable | `5a0e4da` |

Each note is one paragraph starting `**Amended after slice 5a:**`, appended at the end of its
section (the Status line is replaced instead).

## 5. Tasks (slice 5a.1)

| # | Task | Files | Golden |
|---|---|---|---|
| 1 | `mustcall` message classes (§4.1): fixtures for each class (`template.Must(template.ParseFiles("a.html"))`; `template.Must(template.New("x").ParseGlob("*.tmpl"))`; html/template; `ParseFS` on an embed var; a user `MustX("c")`; a method `Must` with constant input; `t.ParseFiles("a")` with `t` a parameter, runtime), with every old fixed-input expectation moved to its new message | `analyzers/mustcall/mustcall.go`, `doc.go`, `testdata/a/**`; RULES.md TR-mustcall | 235 |
| 2 | `errstrcmp` coverage (§4.2): fixtures for both arguments (direct, through `ToLower`, through a local), the five first-argument-only functions' second argument (negative), each `…f` name as function and method, two error texts in one call (two diagnostics) | `analyzers/errstrcmp/errstrcmp.go` (incl. its "first argument" comment), `doc.go`, `testdata/a/**`; `internal/testident/testdata/testify/{assert,require}` gain `EqualErrorf`/`ErrorContainsf` (functions and `*Assertions` methods; `oncefunc`'s tests keep passing); RULES.md TR-errstrcmp and UP-43 | 235 |
| 3 | Docs: §4.3's notes in the Phase 5 design; the roadmap's cache-salt line becomes "noted, not reported upstream (jacaudi, 2026-10-16)", a "Slice 5a.1 done" status bullet after "Slice 5a done" linking `docs/plans/2026-10-16-go-tricorder-phase5a1-implementation.md`, and an unscheduled follow-up "`mustcall`: report a package-level `template.Must(template.ParseFiles(…))` in library code (the hoisted file read)"; the RULES.md header sentence and the roadmap Phase 5 Status say `D152–D189` and name this addendum | `docs/designs/2026-10-16-go-tricorder-phase5-design.md`, `docs/roadmap.md`, `RULES.md` | 235 |

RULES.md row outcomes (no Status or Phase cell moves): **TR-mustcall** Rule cell names the four
message classes, Source(s) gains `D186; Phase 5a.1 addendum §4.1`; **TR-errstrcmp** Rule cell says
"either argument of `EqualFold`/`Compare`" and names the `…f` assertions, Source(s) gains `D187;
Phase 5a.1 addendum §4.2`; **UP-43** Enforced-by note names the `…f` assertions; **UP-19** and
**SR-15** unchanged.

## 6. Run contract

Phase 5 design §15 is copied verbatim into the plan header with `<x>` = `a1`; that copy binds, and
this summary does not: integration (a) merge locally into `main`, then remove the worktree; base
`main`; no remote, no push, no PR; ownership moot; direct push to base never; branch
`feat/go-tricorder-phase5a1` at `.worktrees/feat/go-tricorder-phase5a1`; sanctioned test command
`task ci`; host toolchain; no new dependencies; corpora read-only; `~/.config/reference/` and
`~/.claude/` never written; nothing filed upstream; network for `golangci-lint custom`, modules and
`govulncheck`; commit signing with the unsigned fallback and a re-sign before the merge; boundaries
8 h, dispatch cap 6 × tasks + 6, 2 h without a task completing; the run ends with its handoff.
**Precondition:** this addendum is committed on `main` before the worktree forks.
