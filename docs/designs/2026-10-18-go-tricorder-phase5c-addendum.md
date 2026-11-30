# go-tricorder Phase 5, slice 5c: types and fmt — Design addendum

**Date:** 2026-10-18
**Status:** Revised after design gate 1 (6 blocking, 12 significant, about 15 minor) and gate 2 (2
blocking, 7 significant, about 15 minor), every finding addressed in place. None changes a jacaudi
decision; three narrow one as correctness fixes, stated in their rows: D191's `%v` forms and
non-string `%s` operands (UP-106), D194's pointer literals, and D196's doc match (a definition, not
a mention). **Approved by jacaudi 2026-10-18 ("Approve") together with the run contract (§9).**
The Phase 5 design's §8.1 and §15 carry the amendment pointers, added in the approval commit.
Each decision marked "jacaudi" was taken in the 2026-10-17/18 brainstorm, one question at a time.
Each question came with the verified canon, jacaudi's standards, the difference between them,
both sides argued, and a cited recommendation. Every one of those questions took the recommended
option. "Call" marks a call I made from the research evidence and state here for review.
Decisions D190–D202 continue the Phase 5 log.
**Amends:** [`2026-10-16-go-tricorder-phase5-design.md`](2026-10-16-go-tricorder-phase5-design.md)
§8.1 (slice 5c), as D152 provides, against `main` at `b6ef30a`. It also amends D169's "call-site
rules carry their own exported fact" for `printfstyle` (D191), and §15's remote line (D202). Every
other Phase 5 decision (D152–D189) stands, and so do the slice 5b narrowings recorded in the TR
rows.
**Evidence:** research and probes from 2026-10-17, kept in `/tmp/go-tricorder-phase5c/`
(not shipped, not needed by a plan):
- `research/up090.md`, `research/fmt-rows.md` and `research/types-rows.md` hold primary-source
  quotes from Uber, Google decisions and best practices, Code Review Comments, Effective Go and the
  Go 1.24 release notes, downloaded to `research/src/`, plus linter source citations from the module
  cache;
- `research/churn-fmt.md` and `research/churn-types.md` hold two type-checked multichecker probes
  of the decided shapes. They ran over the D58 corpora (stormglass, fleet-cli, diyddns; read-only
  copies in `/tmp/go-tricorder-phase5b/corpora/`), over go-tricorder itself, and over a
  copy of `e2e/testdata/upstream`;
- a custom-gcl v2.14.0 run on a module with one case per shape (`probe-fmt-churn/overlap/`), in
  which no enabled linter fired on any planned shape.

Churn figures are probe counts, sg/hc/dd, tests included unless a rule's **Files** line excludes
them; the builder measures the real figure (Phase 5 design §12.2).

## 1. Goal

Close the 17 slice-5c rows of Phase 5 design §4.1 with ten analyzers: `printfstyle`,
`ptrstringer`, `constbytes`, `blankvar`, `initstyle`, `boundarycopy`, `timeunit`, `testdouble`,
`typealias` and `ptrparam`. The work also includes one shared helper, one declined row (UP-90), four
fixture amendments and two go-standards text changes in `docs/proposed/`.

**Exit:**
`grep -E '^\| (EG-(D19|D8|D3|B3)|UP-(71|72|73|78|81|84|85|86|90|106|107|108|110)) ' RULES.md | grep -cE '\| (GAP|PARTIAL) \| P5'`
prints 0; the upstream golden has 259 lines; README and roadmap say 67 rules.

## 2. Non-goals

- Auto-fixes (D154). No reopening of D152–D189.
- `ptrstringer` on operands nested in slices, maps or structs, and on `slog` attributes: recorded
  as unscheduled (§8).
- A `timeunit` exemption for `Unix`/`Epoch` name suffixes: these name an encoding, not a unit, and
  revive `epoch-naming` (enabled) does not accept them either.
- Copying `docs/proposed/go-standards.md` to `~/.config/reference/`: it needs jacaudi's fresh yes
  (D72).

## 3. Decisions

| # | Decision | Chosen | Why |
|---|---|---|---|
| D190 | UP-90 zero-value fields in keyed literals | **DECLINED** | jacaudi (Q1). Uber: "omit fields that have zero values unless they provide meaningful context" (test tables are its *example*); Google: "may be omitted … when clarity is not lost". Both make clarity the test, and no static check can judge it. Probe: 21 hits, about 18 deliberate (schema mirrors, named zero constants, symmetry). The stdlib writes 176 non-test zero fields deliberately (`net.OpError{Source: nil}` ×72). No mainstream linter enforces it. go-standards is silent. D153 is for bug classes, and this is not one |
| D191 | `printfstyle` shapes and API | UP-106: hand-quoted `'%s'`/`"%s"` in **human-output** calls only, not `fmt.Sprintf`/`Appendf` (Q12); the `%v` forms are not reported, and a quoted `%s` is reported only when its operand is a string, `[]byte`, `error` or `Stringer` (calls, gates B1 and 2 S-2: for any other operand `%q` prints something else). UP-107: a format held in a local, or unexported package-level, variable that could be `const` (Q2; matched through `varident.SoleValue` for locals, gate 2 S-4). UP-108: a literal format with nothing to format, or exactly `"%v"` with one operand, when a non-`f` sibling exists, excluding Errorf (C08) and `fmt.Sprintf` (S1039, perfsprint) (Q3). Calls are classified with `printf.Result.Kind`; no tricorder fact (amends D169 for this rule) | jacaudi (Q2, Q3, Q12). Google decisions#use-percent-q scopes `%q` to "output intended for humans"; all 4 corpus `'%s'` hits are SQL built with `Sprintf`, where `%q` would be wrong. Uber #format-strings-outside-printf: "If you declare format strings … outside a string literal, make them `const`". Google decisions#logging: "Prefer the non-formatting version when you have no formatting to do". Source (x/tools v0.50.0 `printf.go:606-630, 644-674, 79-94`): `checkCalls` runs `callKind` on every call, which imports the callee's `isWrapper` fact and caches its kind in `Result.funcs`, the map `Kind` reads, so `Kind` already answers for every wrapper the package calls, even when another package declares it. The sibling gate (call) removes 22 corpus and 31 self false positives (`pass.Reportf`, `textproto.PrintfLine`, a fleet-cli `progress` wrapper) |
| D192 | `boundarycopy` (UP-84) | (a) as §8.1: a method holding `Lock`/`RLock` that returns a receiver slice or map field. (b) **setter only**: an exported method assigning a non-variadic slice or map parameter directly to a receiver field. Constructors are not reported | jacaudi (Q4). Uber's Bad examples are exactly `SetTrips` and the locked `Snapshot`; Uber says "be wary" and shows no constructor. The stdlib documents ownership transfer instead (`bytes.NewBuffer`: "takes ownership of buf", `bytes/buffer.go:482`). Constructor stores: 0/0/13, mostly deliberate |
| D193 | `timeunit` (UP-78) | **Flow-based, periods and instants** (Q5): a non-`Duration` integer or float, with no unit suffix, that flows into `time.Duration(x)` scaled by a constant, or into `time.Unix`/`UnixMilli`/`UnixMicro`. **Across packages** (Q13): reported at the declaration when the flow is in the same package; a field or variable declared in another package of the same module is reported once per package at its first such conversion, naming the declaration; other modules are skipped | jacaudi (Q5, Q13). Uber: "Use `time.Time` when dealing with instants … `time.Duration` when dealing with periods"; at external boundaries, durations fall back to an int "with the unit in the name" (instants to an RFC 3339 string). jacaudi's config already enables revive `epoch-naming` (unit suffixes on epoch ints), so the message offers a unit suffix for both. Facts flow only downstream, so a declaration in a dependency can't be reported where it is declared; 5 of 20 production hits are such store and wire fields |
| D194 | `typealias` (UP-81) | Report (1) an alias of a predeclared type or an unnamed type literal, and (2) an alias of a type declared in the same package (generic included), skipping aliases whose doc has `Deprecated:`. Cross-package aliases (migration, re-export) are not reported | jacaudi (Q6). Google decisions#type-aliases: "Type aliases are rare; their primary use is to aid migrating packages … Don't use type aliasing when it is not needed". go-standards §4.1 (strong typing so "the compiler catches misuse") argues against `type ID = string`. "Predeclared" covers every universe type name. An alias of `any`, `error` or `comparable` gets "use `<B>` directly", because a defined interface type adds no type safety either. Pointer literals (`type P = *T`) are not reported, because a defined pointer type loses `T`'s methods (calls, gate B5) |
| D195 | `ptrparam` (UP-71) | The canon's usage test: a parameter of pointer-to-basic or pointer-to-interface-alias type (`*any`), read only as `*p`. Signatures fixed elsewhere are skipped through two helpers moved from shipped analyzers: `objident.UsedAsValues` (from `chandir`) and `internal/optionident` (from `optionstyle`) (call, gate 2 B-2; task 5c-10 `Kind: refactor`) | jacaudi (Q7). Code Review Comments and Google #pass-values: "If a function refers to its argument `x` only as `*x` throughout, then the argument shouldn't be a pointer". gocritic `ptrToRefParam` misses `*any` (an alias since `gotypesalias=1` became the default in Go 1.23, `doc/godebug.md:451-452`; the setting was removed in Go 1.27, `internal/godebugs/table.go:105`), misses `*string` and func literals, and flags write-through `*error` |
| D196 | `testdouble` (UP-73) | An exported non-interface type named or documented as a fake, mock, stub, spy, dummy or test double, in a non-`_test.go` file of a package whose name does not end in `test` | jacaudi (Q8). Google decisions#interfaces: "Do not … export test double implementations … solely for testing"; Google best practices: shared doubles in `package creditcardtest` ("a safe choice"). Interfaces are skipped, and the doc comment must define the type as a double (`<T> is a fake …`), not mention one (calls, gate 2 S-7): both corpus hits were consumer-side interfaces whose docs say "tests use a fake" |
| D197 | go-standards text (`docs/proposed/` only, D72) | §12 keeps the standard-library-only carve-out and adds one sentence naming Google's factory, strategy, command and chaining cases as `//nolint:ireturn // <pattern>` exceptions (Q9). §8.4 is re-ordered to the canon: test through the real implementation first; then a hand-written fake against a consumer-defined interface; shared fakes in `<pkg>test` (Q10). §5.1's pointer-option ban is unchanged (Q11) | jacaudi (Q9–Q11). Corpora carry 0 `//nolint:ireturn`. Code Review Comments #interfaces: "design the API so that it can be tested using the public API of the real implementation". Uber's functional options take values (`WithCache(c bool)`, `WithLogger(log *zap.Logger)`, `uber.md:3963-3967`), as §5.1 does |
| D198 | Fixture amendments (D66, Phase 3 §9.2) | `up078`, `up081`, `up084` and `up106` are amended so each decided shape has its evidence line (§6). The old lines that the narrowed rules skip become declined controls | Call. Under the decided shapes those fixtures produce no line: `up078` has no time flow (Uber's own Bad example has `time.Sleep(time.Duration(delay) * time.Millisecond)`); `up081`'s alias is cross-package; `up084:14` holds no lock; `up106:8` is a `Sprintf`. 5b planted `up065` the same way |
| D199 | `initstyle` shapes | EG-D8: `new(T)` with a slice, map or chan *type* argument (Go 1.26 `new(expr)` excluded). EG-D3: `new(T)`/`&T{}` followed by field assignments, skipping a right-hand side that names the variable, and protobuf messages. UP-85: an ungrouped single-name `var x = v` in a function, skipping variables whose address is taken (`newval`'s domain; gate B3). UP-86: `x := T{}` (or `var x = T{}`) with an empty struct or array literal; maps and slices excluded. `var x = T{}` gets one diagnostic (UP-86) | Call. Effective Go calls `new([]int)` "rarely useful", not wrong. Google best practices bless `new(pb.Msg)` plus field sets for protobufs. Uber's own Good example groups `var ( … )` in a function. Uber wants `make` for maps, and revive `enforce-slice-style` already reports slices (`up086:17`) |
| D200 | `constbytes`, `blankvar`, `ptrstringer` shapes | `constbytes`: only syntactically escaping conversions (§5.3). `blankvar`: zero-value RHS (UP-72); placeholders `var _ = x`, `var _ T` and local `_ = x` (EG-B3), skipping parameters and constant-index bounds hints. `ptrstringer`: direct print operands only, and only those fmt formats with `String`/`Error` (`%s %q %x %X` with or without `#`, `%v` without `#`, or a print-kind call) | Call. The compiler allocates on the heap when the conversion escapes; it zero-copies an unmutated non-escaping one (`cmd/compile/internal/escape/escape.go:361-370`). Evidence is the benchmark on go1.27.2 (re-run by the gate): interface `Write` and a store 100 allocs per 100 iterations, hoisted 1, `bytes.Equal` 0. Effective Go #blank_unused: "For debugging; delete when done". A `_ = param` line marks an unused parameter, a different idiom, and would add 2 incidental golden lines. fmt calls `String`/`Error` only for those verbs (`fmt/print.go:651`); `%#v` takes the GoStringer path; only it sets `sharpV` (`print.go:638, 1056, 1151`; gates B2, 2 S-3) |
| D200b | `printident` gains the verb scanner | `errstring`'s private format scanner moves to `printident.Verbs`, gaining the `#` flag, and `errstring` calls it (task 5c-1, `Kind: refactor`; §4 says what moves and what "unchanged" means) | Call (gate B2). DRY tier A: "which operand each directive of a format takes" is one algorithm, now with two consumers (`errstring`'s `%w` checks, `ptrstringer`'s verbs). D170's pattern |
| D201 | RULES.md Rule cells | Eleven rows' Rule cells are reworded to the verified canon (§7.2); no Source(s) cell loses an anchor | Call, from the canon check: EG-D19's "Value receiver for String" overreaches Effective Go (a pointer receiver is "more efficient and idiomatic"; a value receiver is needed only when values are printed). The other rows drop "almost", "rare", "primary use" or a scope that the guides state |
| D202 | Run contract | §15 with `<x>` = `c`, except two lines. **Remote / forge:** `origin` is github.com/jacaudi/tricorder (private, owned by jacaudi); the run never pushes and opens no PR. **Direct push to base branch:** never during the run; after the run's handoff, jacaudi may ask in a later attended message for `main` to be pushed | Default; §15 still says "no remote". The repo was created on 2026-10-17 at jacaudi's request (gate S12: "never" is scoped to the run) |

## 4. Shared helper (D170 pattern)

**`internal/printident`** (task 5c-1; package doc: "Package printident splits a print or printf
call into its format and operands, and a format into the operand each directive takes"):

1. `func Split(info *types.Info, res *printf.Result, call *ast.CallExpr) (Call, bool)` with
   `type Call struct { Fn *types.Func; Kind printf.Kind; Leading []ast.Expr; Format ast.Expr; Operands []ast.Expr; Spread bool }`.
   - `Fn` is `typeutil.Callee(info, call)` as a `*types.Func`, which is already the generic origin
     (`typeutil/callee.go:20-21`). Calls through func values are not matched, and printf's
     anonymous wrappers are not reachable through `Kind`.
   - `Kind` is `res.Kind(Fn)`. `fmt.Errorf` reports `KindPrintf` there (`printf.go:79-94`; only
     the unexported `callKind` maps it to `KindErrorf`), so a caller that must tell Errorf apart
     uses `objident.PkgFunc(info, call, "fmt") == "Errorf"` or `Kind == KindErrorf`.
   - **Signature check (gate S5):** `ok` is false unless `Kind != KindNone` and the callee's
     signature, taken from `info.TypeOf(call.Fun)` as printf's `formatStringIndex` does
     (`printf.go:569-590`, so method expressions index correctly), is variadic with a final
     `...any`/`...interface{}` parameter; for `KindPrintf`/`KindErrorf` the parameter just before
     it must also have a string underlying type. `Kind`'s name-only fallback for
     `-printf.funcs` (`printf.go:81-83`) can otherwise mark any function of that name, whatever
     its signature.
   - `Leading` are the arguments before `Format` (the writer of `Fprintf`, the buffer of
     `Appendf`), or before the variadic position for `KindPrint`. `Format` is nil for `KindPrint`.
   - `Operands` are the arguments in the variadic position. `Spread` is true when the call ends in
     `args...`; `Operands` is then nil.
2. `func Verbs(format string, nargs int) ([]Verb, bool)` with
   `type Verb struct { R rune; Arg int; End int; Sharp bool }`: all of
   `analyzers/errstring/format.go` (lines 9-115: `verb`, `scanner`, `scan` and its methods), moved
   to `internal/printident/verbs.go` with `verb`→`Verb`, its fields exported (`r`→`R`, `arg`→`Arg`,
   `end`→`End`), `scan`→`Verbs`, plus `Sharp`, true when the directive's flags include `#`.
   **What moves and stays (D200b):** `format.go` is deleted; `errstring` keeps `wrapping`, `filler`
   and `packageVar`; `errstring.go:74-85` calls `printident.Verbs` and reads `R`, `Arg`, `End`.
   `analyzers/errstring/format_test.go` (TestScan, 24 cases) moves to
   `internal/printident/verbs_test.go` as TestVerbs with every case kept; the `%-+# 05.2f` case
   gains `Sharp: true`. **Unchanged behaviour** means: `analyzers/errstring/errstring_test.go` and
   its `testdata/` are untouched and pass; the golden lines `errstring up034/up034.go:21`,
   `up041/up041.go:9`, `up041/up041.go:17`, `up042/up042.go:15` and the `current/` line for
   `errstring` are unchanged.

The knowledge shared by `printfstyle`, `ptrstringer` and `errstring` is "which arguments of a
print-family call are its format and operands, and which operand each directive takes". It changes
when printf's `Kind` contract or fmt's directive syntax changes. It is the "printed-operand helper"
§8.1 names. The probe test covers fmt, log, `*testing.T`, a method expression, a same-package
wrapper, a wrapper declared in another package of the test module (proving D191's `Kind` reading
under analysistest), a generic wrapper, a spread call, a same-named non-variadic function under a
`printf.funcs`-style name (ok false; set with `printf.Analyzer.Flags.Set("funcs", …)`,
`printf.go:1226`, and reset after the test), and `Verbs` with `#`, `[n]` indexes and `*` widths.

## 5. Rules

Common points are §5 of the Phase 5 design. Every analyzer walks `scope.Files`, as all 57 do
today; the two that use `printident.Split` (`printfstyle`, `ptrstringer`) declare
`Requires: []*analysis.Analyzer{printf.Analyzer}` and read `pass.ResultOf[printf.Analyzer]`.
"Tests included" means `scope.Files(pass, true)`. **Version gate:** `boundarycopy` is the one rule
that names an API newer than go1.18 (`slices.Clone`, `maps.Clone`, go1.21); it names them only
when `gover.FileAtLeast(pass, file, "go1.21")` holds, and otherwise says "store a copy".

**`current/` fixture (gate B6):** each task adds one `e2e/testdata/current/<rule>.go` case firing
the rule once, with its line in `current/expected.txt`. Any other new `current/` line a rule
produces is added to `current/expected.txt` and listed hit by hit in the task report; it is never
suppressed.

### 5.1 `printfstyle` (UP-106, UP-107, UP-108; D191)

- **Calls:** every call `printident.Split` accepts.
- **Reports:**
  1. **UP-106, hand quoting:** a constant format (`info.Types[Format].Value`) whose value contains
     `'%s'` or `"%s"`, in a call that is not `fmt.Sprintf` or `fmt.Appendf`, where the operand
     that quoted `%s` takes (`printident.Verbs`, matched by the directive's end offset against the
     quote's position) has a type whose underlying type is `string` or `[]byte`, or that
     implements `error` or `fmt.Stringer`. For those operands `%q` prints the same text quoted;
     for others (`[]string`, an `any`) it prints something else (gate 2 S-2). Once per call, naming
     the first such form.
  2. **UP-107, could-be-const format:** a `KindPrintf`/`KindErrorf` call with at least one operand
     and `Spread` false, whose `Format` is an identifier naming either:
     - a **local** variable for which `varident.SoleValue(info, body, v)` (the enclosing function
       declaration's body) returns its declaration's own initializer, and that initializer is a
       constant string (so it has one assignment, no address taken, no `+=`, `range`, `++` or
       multi-value assignment); or
     - an **unexported package-level** variable declared with a constant string initializer, never
       assigned (`=`, op-assignment, `++`, `range`, multi-value) and never the operand of `&` in
       any file of the pass.

     Once per variable, at its declaring identifier. (Q2 covered package-level variables; gate 2
     S-4.)
  3. **UP-108, nothing to format:** a call with `Spread` false that is not Errorf-kind
     (`Kind == KindErrorf`, or `fmt.Errorf` by object) and not `fmt.Sprintf`, whose callee has a
     **non-`f` sibling**, where either:
     - (a) `Format` is a string **literal** (an `*ast.BasicLit`, so constant identifiers stay with
       SA1006, gate S1), its value contains no `%`, there are no operands, and, unless the callee
       is a function or method of package `fmt` or `log`, the value does not end in `\n` (the
       testing siblings format with `Sprintln` and trim one newline, `testing.go:1112-1118`, so the
       text would gain a blank line; other siblings are unknown); or
     - (b) `Format` is the constant `"%v"` and there is exactly one operand.

     The **sibling** is the callee's name minus its final byte, when that byte is `f`
     (`Printf`→`Print`, `Fatalf`→`Fatal`, `Fprintf`→`Fprint`, `Appendf`→`Append`). For a method
     call it is looked up with `types.LookupFieldOrMethod` on the type of the selector's receiver
     expression (so an outer type's method counts); for a function, in the callee's package scope.
     It qualifies when its parameters are exactly the callee's parameters before the format,
     followed by one final `...any`/`...interface{}`. A callee with explicit type arguments is
     skipped.
- **Ignores:** `fmt.Sprintf` and `fmt.Appendf` for UP-106 (their output often feeds SQL, shell or
  JS; gocritic `sprintfQuotedString` keeps `Sprintf` with `"%s"`); `'%v'`/`"%v"` (D191); formats
  from parameters, fields, package variables and call results for UP-107; callees without a
  sibling for UP-108 (`pass.Reportf`, `textproto.PrintfLine`); spread calls.
- **Files:** tests included.
- **Reports at:** the call (1, 3); the variable's declaring identifier (2).
- **Message:**
  - 1: `<form> quotes the value by hand; use %q, which adds double quotes and Go escapes, so an empty or control-character value stays visible (Google style: use %q)`. `<form>` is the format's value text, `'%s'` or `"%s"` (not the source escape `\"%s\"`);
  - 2: `<v> holds a constant format string; declare it const so go vet can check the format against its arguments (Uber: format strings outside Printf)`;
  - 3a: `<callee> has nothing to format; call <sibling> instead (Google style: logging)`;
  - 3b: `<callee> formats one operand with "%v"; call <sibling>(<args>) instead (Google style: logging)`, where `<args>` is the `Leading` arguments followed by the operand, each printed with `exprident.Print` and joined with `, `.

  `<callee>` is `exprident.Print(call.Fun)`; `<sibling>` is the same text with its final `f`
  removed (`t.Errorf` → `t.Error`, `fmt.Fprintf` → `fmt.Fprint`). When `exprident.Print` returns
  `…` (longer than 40 runes), `<callee>` and `<sibling>` are the bare names (`Errorf`, `Error`).
  **Amendment (2026-11-28, follow-up F5):** `<callee>` is `exprident.Callee(call.Fun)`, shared
  with `ptrstringer`, `ctxerr` and `libloglevel`: a selector longer than 40 runes keeps its
  selected name after `….` (`….Errorf`, sibling `….Error`), an identifier keeps its own name, and
  an index expression is stripped first.
- **Interplay:** gocritic `sprintfQuotedString` (Sprintf with `"%s"` only, `rules.go:486-501`);
  govet `printf` and SA1006 (non-constant format with no args, `printf.go:707-735`,
  `sa1006.go:52-89`; clause 3a takes only literals, so a constant identifier stays SA1006's); S1039
  and perfsprint (Sprintf only). revive `unnecessary-format` (v1.17.0) would cover 3a for fmt, log
  and testing but is not enabled.
- **Known false positives (D153):** a human-output call whose text is a protocol or another
  language's literal (`log.Printf("SET x='%s'", v)`); a wrapper sibling that formats differently
  from its `f` form; 3b on a testing callee whose operand's text ends in `\n`; an unexported
  package-level format variable reassigned only in a `_test.go` file (the non-test pass cannot see
  it); suppress with `//nolint:tricorder // printfstyle: <why>`.
- **Evidence:** UP-106 0/0/0 (the 4 raw hits were `Sprintf` SQL); UP-107 0/0/0; UP-108 15/7/6 under
  the probe's sibling gate (`Kind(sibling) == KindPrint`), all true positives (`log.Printf`,
  `fmt.Fprintf`, `t.Errorf`, `t.Fatalf`); self 0. The signature gate and the `\n` rule above may
  move these counts; the builder re-measures. Upstream `up106/up106.go:18, 23`,
  `up107/up107.go:8`, `up108/up108.go:11`.

### 5.2 `ptrstringer` (EG-D19)

- **Reports:** an operand of a call `printident.Split` accepts, whose type is a named non-pointer,
  non-interface type `T` such that `T`'s method set has neither `String() string` nor
  `Error() string`, `*T`'s method set has one of them, and neither has `Format`; and that fmt
  prints through that method: every operand of a `KindPrint` call, or, for `KindPrintf`/`KindErrorf`
  with a constant format, an operand whose directive from `printident.Verbs` is `s`, `q`, `x` or
  `X` (with or without `#`), or `v` without `#` (fmt sets `sharpV` only for `%#v`, so only that
  form skips `String`/`Error`: `fmt/print.go:638, 1056, 1151`; gate 2 S-3).
- **Ignores:** non-constant formats; `%#v`, `%d`, `%T`, `%p` and every other verb; types whose
  underlying type is a map, chan or func (`refrecv` reports their pointer receivers); calls
  lexically inside a `String`, `Error` or `Format` method of `T` or `*T`; nested operands (`[]T`),
  `slog` (non-goals).
- **Files:** tests included.
- **Reports at:** the operand.
- **Message:** `<operand> is a <T> value, but <String|Error> is declared on *<T>, so <callee> prints it without calling <String|Error>; pass a pointer to it (Effective Go: printing)`. When `*T` has both, the message names `Error`, which fmt checks first (`print.go:657`). When `info.Types[operand].Addressable()` holds, "pass a pointer to it" becomes `pass &<operand>`.
- **Interplay:** recvcheck (enabled) reports mixed receivers, which is why the message does not
  suggest moving `String` to `T`. govet's `printf` wrong-type report is incidental.
- **Evidence:** 0/0/0, self 0. fmt copies the operand into an `any` and never takes its address
  (`fmt/print.go:654-668, 758`), so even an addressable `t` prints without `String`.

### 5.3 `constbytes` (UP-110; D200)

- **Reports:** a conversion `[]byte(c)` with `c` a constant string, in the body of a `for` or
  `range` statement of the same function (a conversion inside a function literal counts only when
  that loop is inside the literal), whose result syntactically escapes on each iteration: it is an
  argument of a call through an interface method or a func-typed variable, field or parameter; it
  is assigned to a field, a package-level variable, a map or slice element, or a variable declared
  outside the loop; it is an element (not spread) of `append`; or it is sent on a channel.
- **Ignores:** arguments of concrete functions and methods (`bytes.Equal`, `(*bytes.Buffer).Write`,
  `append(dst, b...)`); a conversion in a `return` (one allocation per call, not per iteration).
- **Files:** tests included.
- **Reports at:** the conversion.
- **Message:** `[]byte(<c>) allocates a new slice on every iteration because it escapes; convert it once before the loop, and then every use shares one array, so no receiver may modify it (Uber: avoid repeated string-to-byte conversions)`.
- **Known false positives:** an interface call the compiler devirtualizes; a func variable bound to
  a concrete closure (diyddns `hub_test.go:105`). **Known misses:** a concrete callee that stores or
  boxes its parameter.
- **Evidence:** 0/0/1 (that test); self 0. Upstream `up110/up110.go:9`.

### 5.4 `blankvar` (UP-72, EG-B3; D200)

- **Zero-value forms:** `nil`; a conversion (`T(x)` where `T` is a type) of `nil` or of a constant
  whose value is the zero value of `T` (`(*T)(nil)`, `T(nil)`, `T(0)`, `T("")`); an empty composite
  literal `T{}`.
- **Reports:**
  1. **UP-72:** `var _ I = <rhs>`, with `I` an interface type, where `<rhs>` is `&T{…}`, `new(T)`, a
     non-empty composite literal, or a call that is not a conversion and whose result type is not
     an interface.
  2. **EG-B3:** a package-level `var _ = <x>` where `<x>` is an identifier or selector (not a
     call); a package-level `var _ T` with no value, for any `T` (an assertion needs a value, so
     this is always a placeholder, as Effective Go's `var _ io.Reader`); a function-scope `_ = <x>`
     where `<x>` is an identifier naming a local variable that is not a parameter or result. A
     package-level `var _ T` whose `T` is an array type is not reported (an array-length
     assertion such as `var _ [N-M]struct{}`).
- **Ignores:** zero-value forms (1); `var _ = f()` (a side effect); `_ = x[i]` with a constant index
  (a bounds-check hint); `_ = <param>` (it marks an unused parameter).
- **Files:** tests included.
- **Reports at:** the `var` spec (1, 2) or the assignment (2).
- **Message:**
  - 1: `interface assertion builds a <T> value; use the zero value <zero> (Uber: verify interface compliance)`, where `<zero>`, from the right-hand side's type `T`, is `(*E)(nil)` for a pointer to `E`, `T{}` for a struct or array, `T(nil)` for a map, slice, chan or func, `T(0)`, `T("")` or `T(false)` for a numeric, string or bool underlying type;
  - 2: `<var _ = x|var _ T|_ = x> is a placeholder that silences the compiler; use <x> or delete it (Effective Go: the blank identifier)`.
- **Interplay:** `var _ error = errors.New(…)` also gets staticcheck ST1012 (a different meaning;
  both are right).
- **Evidence:** 0/0/0, self 0 (all 7 corpus assertions use zero-value forms). Upstream
  `up072/up072.go:14`.

### 5.5 `initstyle` (EG-D8, EG-D3, UP-85, UP-86; D199)

- **Reports:**
  1. **EG-D8:** `new(T)` where the argument is a type expression whose underlying type is a slice,
     map or chan.
  2. **EG-D3:** `p := new(T)`, `p := &T{}`, `var p = new(T)` or `var p = &T{}` (`T` a struct),
     followed directly in the same statement list by one or more `p.f = <expr>` assignments where
     each `f` is a field declared directly in `T` (not promoted, which a composite literal can't
     key), none of whose right-hand sides mentions `p`, and neither `T` nor `*T` has a
     `ProtoReflect` method (generated protobuf messages declare it on `*T`).
  3. **UP-85:** in any block's statement list inside a function (not an `if`/`for`/`switch` init),
     an ungrouped `var x = v` with one name, no type and an initializer, where `x` is never the
     operand of `&` in the function (that shape is `newval`'s domain), the initializer is not an
     empty struct or array literal (clause 4) and is not a `new` call clause 1 reports, and the
     declaration is not reported by clause 2.
  4. **UP-86:** in any block's statement list inside a function (not an `if`/`for`/`switch` init), a single-name
     `x := T{}` or `var x = T{}` where `T{}` is an empty composite literal of a struct or array
     type.
- **Ignores:** grouped `var ( … )` blocks (Uber's own Good example); multi-name declarations; maps
  and slices in clause 4.
- **Files:** tests included.
- **Reports at:** the `new` call (1); the declaration (2, 3, 4).
- **Message:**
  - 1: `new(<T>) returns a pointer to a nil <slice|map|chan>; use make(<T>, …), which returns the <slice|map|chan> itself, not a pointer to it (Effective Go: allocation with make)`;
  - 2: `<p> is built with <new(T)|&T{}> and then filled field by field; set the fields in one composite literal (Effective Go: composite literals)`;
  - 3: `var <x> = <v> inside a function; use <x> := <v> (Uber: local variable declarations)`;
  - 4: `<x> := <T>{} spells out the zero value; declare var <x> <T> (Uber: use var for zero-value structs)`, with `var <x> = <T>{}` in place of `<x> := <T>{}` for that form.
- **Interplay:** ST1023 and QF1011 report the typed `var x T = v`; revive `enforce-slice-style`
  reports `[]T{}`; `newval` reports `var v = 30; … &v`. None overlaps.
- **Evidence:** EG-D8 0/0/0; EG-D3 0/0/0; UP-85 0/0/0; UP-86 2/0/5, all sampled true positives;
  self 0. Upstream `up085/up085.go:6`, `up086/up086.go:11`; incidentals `up083/up083.go:25` and
  `up100/up100.go:51` (§6.2).

### 5.6 `boundarycopy` (UP-84; D192)

- **Reports:**
  1. **locked return:** in a method whose body (not nested function literals) calls `Lock` or
     `RLock` on a `sync.Mutex`/`sync.RWMutex` reached from the receiver, a `return` whose result
     is a receiver field of slice or map type, directly (`return r.f`); with several results, each
     such result is reported.
  2. **setter:** an exported method (D192; any receiver type) that assigns a non-variadic parameter
     of slice or map type directly to a receiver field (`r.f = p`).
- **Ignores:** constructors and struct literals (`&T{f: p}`); unlocked returns (Uber's "be wary"
  is judgement there, noted rather than enforced; diyddns `WebAuthnID` satisfies an interface);
  copies (`slices.Clone`, `maps.Clone`, `append([]T(nil), p...)`).
- **Files:** tests included (the 2 stormglass test helpers are real races by the letter).
- **Reports at:** the returned field (1); the assignment (2).
- **Message:**
  - 1: `<M> locks <mu> but returns <r.f> itself, so the caller reads the <slice|map> without the lock, racing with writers; return a copy (Uber: copy slices and maps at boundaries)`;
  - 2: `<M> stores the caller's <slice|map> <p> in <r.f>, so later changes by the caller alter <T>; store a copy (Uber: copy slices and maps at boundaries)`.

  On go1.21+ files (§5's version gate), when `objident.PackageAt(pass.Pkg, pos, "slices")` (or
  `"maps"`) shows the name is not shadowed at the report position (as `sortedkeys.go:57` checks),
  "return a copy" and "store a copy" become `return slices.Clone(<r.f>)`/`maps.Clone(<r.f>)` and
  `store slices.Clone(<p>)`/`maps.Clone(<p>)`. The go1.20 message is tested with a `go 1.20`
  testdata module beside `testdata/a`, as `oncefunc/testdata/go121` does.
- **Known false positives:** a setter documented as taking ownership of its argument; suppress with
  `//nolint:tricorder // boundarycopy: <why>`.
- **Evidence:** 2/0/0 (stormglass `cmd/stormglass/main_test.go:95`,
  `internal/otel/logbridge_test.go:36`); self 0. Upstream `up084/up084.go:11`,
  `up084/snapshot.go:15` (§6.1).

### 5.7 `timeunit` (UP-78; D193)

- **Unit suffix:** split the name into camel-case words (a run of capitals is one word:
  `timeoutMS` → `timeout`, `MS`); the name has a unit when its final word, compared
  case-insensitively, is one of `ns`, `nano`, `nanos`, `nanosecond`, `nanoseconds`, `us`, `micro`,
  `micros`, `microsecond`, `microseconds`, `usec`, `ms`, `msec`, `milli`, `millis`, `millisecond`,
  `milliseconds`, `nsec`, `sec`, `secs`, `second`, `seconds`, `min`, `mins`, `minute`, `minutes`,
  `hour`, `hours`, `day`, `days`. A one-word name is its own final word (`status` has no unit;
  `ms` has one).
- **Flows:** an identifier or selector `x` naming a field, parameter, local or package-level
  variable, or named constant of integer or float type (not `time.Duration`; not a constant
  declared in a `const` block that uses `iota`; not a `for`/`range` loop variable; not a variable
  any of whose assignments is a call of a `time.Time` method `Unix`, `UnixMilli`, `UnixMicro` or
  `UnixNano`, which revive `epoch-naming` reports, gate 2 S-5) that appears as
  the operand of `time.Duration(x)` whose result is multiplied by a constant, or as
  `time.Duration(x * c)`/`time.Duration(c * x)` with `c` constant (**period**); or as the first
  argument of `time.Unix`, `time.UnixMilli` or `time.UnixMicro` (**instant**).
- **Reports:** a declaration without a unit suffix that flows. When the declaration is in this
  package: once, at the declaration. When it is in another package of the same module: once per
  analyzed package, at the first flowing conversion in source order. "Same module" means
  `pass.Module` is non-nil with a non-empty `Path`, and the declaring package's path equals it or
  has it plus `/` as a prefix; when `pass.Module` is nil or its `Path` is empty, cross-package
  declarations are skipped (as `libloglevel`'s `underCmd` guards, `libloglevel.go:53`). Declarations
  in other modules are skipped.
- **Files:** tests included.
- **Reports at:** the declaring identifier, or the conversion (cross-package).
- **Message:**
  - period: `<name> holds a duration as <type> with no unit in its name; use time.Duration, or at an external boundary name the unit (<name>Ms, <name>Sec) (Uber: use time to handle time)`;
  - instant: `<name> holds a Unix time as <type> with no unit in its name; use time.Time, or at an external boundary name the unit (<name><Unit>) (Uber: use time to handle time)`, where `<Unit>` is `Sec` for `time.Unix`, `Ms` for `time.UnixMilli` and `Us` for `time.UnixMicro`;
  - cross-package: the same text, with `<name>` written `<pkg>.<T>.<f> (declared in <file>:<line>)`, where `<pkg>` is the declaring package's name, `<T>` the struct that declares `f` (for a promoted field, the embedded struct), `<file>` the base name of the declaring file, and `<pkg>.<v>` for a package-level variable.
- **Interplay:** revive `epoch-naming` reports a variable assigned directly from `t.Unix*()`
  (`up078:18`); ST1011 reports a unit suffix on a `time.Duration`. Neither reports these shapes.
- **Known false positives:** a wire or SQL field whose name is fixed elsewhere (rename the Go field
  only, or suppress); a count used as a scale (`time.Duration(attempt) * time.Second`); a cross-package finding is suppressed at each consuming package's conversion;
  a field declared in a generated file of another package is still reported at its use.
- **Evidence:** period 0/0/2, instant 13/0/7 (sg 9 production plus 4 test; dd 7, mostly
  `*At int64` store and API fields), self 0. Upstream `up078/up078.go:8, 12` (§6.1).

### 5.8 `testdouble` (UP-73; D196)

- **Reports:** an exported type, not an interface, declared in a non-`_test.go` file of a package
  whose name does not end in `test`, when either:
  - its name (case-sensitive) starts with `Fake`, `Mock`, `Stub`, `Spy` or `Dummy` followed by the
    end of the name or a capital letter, digit or `_` (`FakeStore`, not `Mockingbird`), or ends
    with `Fake(s)`, `Mock(s)`, `Stub(s)`, `Spy`, `Spies`, `Dummy` or `Dummies` preceded by a
    lowercase letter or digit (`StoreFake`); or
  - its doc comment's first sentence matches `(?i)^<T> is an? (fake|stub|mock|spy|dummy|test double)\b`
    (a definition, not a mention such as "tests inject a fake"; gate 2 S-7). The doc comment is
    the `TypeSpec`'s `Doc`, or the `GenDecl`'s when the declaration has one spec and the spec has
    none (as `go/doc` reads it).
    **Erratum (2026-11-28, follow-up F4):** `go/doc` takes the `GenDecl`'s doc for a spec with
    none whatever the spec count (go1.27 `go/doc/reader.go:374-377`, `readType`; each type of a
    group gets a fake declaration carrying the group's doc, `:619-636`), and the code follows
    `go/doc` (`internal/docident`). Read "when the declaration has one spec and the spec has none"
    as "when the spec has none"; §5.9's "read as in §5.8" takes the same reading.
- **Files:** production files only (the rule is about them).
- **Reports at:** the type name.
- **Message:** `exported <T> is a test double in a production package; move it to package <pkg>test, or to a _test.go file if only this package's tests use it (Google best practices: test doubles)`.
- **Interplay:** ireturn and iface `opaque`/`unused` (enabled) cover the rest of UP-73.
- **Known false positives:** an in-memory production implementation documented as "a fake …".
  **Known miss:** a package whose name merely ends in `test` (`latest`).
- **Evidence:** 0/0/0 after the interface skip, self 0. Upstream `up073/up073.go:34`.

### 5.9 `typealias` (UP-81; D194)

- **Reports:** `type A = B` (generic aliases included) where `B` is a predeclared type (any
  universe-scope type name), an unnamed type literal other than a pointer, or a named type declared
  in this package; skipped when `A`'s doc comment (read as in §5.8) contains `Deprecated:`.
- **Ignores:** aliases of types from other packages; pointer literals (`type P = *T`: a defined
  pointer type has no methods, so the advice would lose `T`'s).
- **Files:** tests included.
- **Reports at:** the alias name.
- **Message.** The first matching branch wins, in this order. `<A>` is the alias name with its
  type parameter list as written (`Set[T comparable]`); `<B>` is `exprident.Print` of the
  right-hand side.
  1. `B` is `any`, `error` or `comparable`: `type <A> = <B> is an alias of a predeclared interface and adds nothing; use <B> directly (Google style: type aliases)`.
  2. `B` is another interface type, literal or named in this package: `type <A> = <B> is an alias; declare the interface as a defined type, type <A> <B-or-its-literal> (Google style: type aliases)`.
  3. `B` is another predeclared type: `type <A> = <B> is an alias, so <A> gives no type safety over <B>; declare a defined type, type <A> <B>, which then needs explicit conversions where a <B> is passed and is a different type to type switches, %T and reflection (Google style: type aliases)`.
  4. `B` is an unnamed type literal: `type <A> = <B> is an alias; declare a defined type, type <A> <B>, for which <B> values still assign, but []<A>, map elements and func signatures become distinct types, as do type switches, %T and reflection (Google style: type aliases)` (the assignability rule: identical underlying types, one side not named; gate 2 B-1).
  5. `B` is a named type of this package: `type <A> = <B> aliases a type of this package; use <B>, or mark the alias // Deprecated: when it serves a migration (Google style: type aliases)`.
- **Known false positives:** an alias of a literal that exists so values of `[]<B>`-typed
  parameters can be written with the short name (diyddns
  `internal/client/enroll/oidc_test.go:71`, `type pb = struct{…}`, passed as `[]pb` to a
  `[]struct{…}` parameter at line 42); suppress with `//nolint:tricorder // typealias: <why>`.
- **Evidence:** 0/0/1, that known false positive; self 0. Upstream `up081/up081.go:10` (§6.1).

### 5.10 `ptrparam` (UP-71; D195)

- **Reports:** a parameter of a function declaration, or of a function literal assigned to a local
  variable whose every use is as a call's function, whose type is a pointer to a basic type
  (including `byte`, `rune` and named types whose underlying type is basic) or to an alias of an
  interface (`*any`), that is used at least once, and whose every use in the body is a read `*p`:
  no comparison with `nil`, no assignment or increment through `*p` (`*p = …`, `*p += …`, `*p++`),
  no use of `p` itself as a value, no `&`.
- **Ignores:**
  - methods for which `ifaceident.Foreign` holds, and methods whose name and signature
    (`types.Identical`, receiver excluded) match a method of an interface type declared in this
    package (a same-package interface also fixes the signature; gate 2 S-6);
  - function declarations in `objident.UsedAsValues` (a handler, callback or comparator, whose
    signature its consumer dictates);
  - function literals not bound as above (passed or stored where a function type is required);
  - functions with a result for which `optionident.IsOption` holds (`optionstyle` already says
    "take the value");
  - pointers to type parameters; `*map`, `*chan` and non-alias `*interface` (gocritic
    `ptrToRefParam`); parameters with no uses (unparam reports them).
- **Shared helpers (gate 2 B-2; D170's pattern, task 5c-10 `Kind: refactor`):**
  - **`objident.UsedAsValues(info *types.Info, files []*ast.File) map[types.Object]bool`** is
    `chandir`'s `funcsUsedAsValues` (`analyzers/chandir/chandir.go:40-88`, with its only helper
    `calleeName`), moved with its doc; the one change is that it takes `pass.TypesInfo` instead of
    `pass`. `chandir` calls it.
  - **`internal/optionident`** (package doc: "Package optionident recognizes functional-option
    types"): `func IsOption(pkg *types.Package, t types.Type) bool` is `optionstyle`'s `isOption`
    with `takesStructPointer` (`analyzers/optionstyle/optionstyle.go:66-100`), moved unchanged;
    `optionstyle` calls it.
- **Files:** tests included.
- **Reports at:** the parameter.
- **Message:** `<p> is a *<T> read only as *<p>; take the <T> value instead, and callers then dereference at the call, so a nil argument panics there (Go code review comments: pass values)`.
- **Known false positives:** a pointee read repeatedly, in a loop or callback, to see changes made
  elsewhere; a value parameter would snapshot it. Suppress with
  `//nolint:tricorder // ptrparam: <why>`.
- **Evidence:** 0/0/0 (all pointer-to-basic parameters are nil-checked or written), self 0.
  Upstream `up071/up071.go:12`; `up071:7` (`*io.Reader`) stays gocritic's.

## 6. Upstream evidence

### 6.1 Fixture amendments (D198)

Each file changes in the task of the rule it serves. Line numbers below are after the change.

- **`up106/up106.go`** (task 5c-1): line 8's comment becomes
  `// UP-106 not reported (D191): Sprintf output may feed SQL or shell (control)`; appended:

  ```go

  // Print prints the name in single quotes.
  func Print(name string) {
  	fmt.Printf("name is '%s'\n", name) // UP-106: '%s' in a human-output call
  }
  ```
  The `Printf` lands on line 23.
- **`up084/up084.go`** (task 5c-6): line 14's comment becomes
  `// UP-84 not reported (D192): no lock held (control; see snapshot.go)`. New file
  **`up084/snapshot.go`**:

  ```go
  package up084

  import "sync"

  // Stats counts events under a lock.
  type Stats struct {
  	mu       sync.Mutex
  	counters map[string]int
  }

  // Snapshot returns the counters.
  func (s *Stats) Snapshot() map[string]int {
  	s.mu.Lock()
  	defer s.mu.Unlock()
  	return s.counters // UP-84: the caller reads the map after the unlock
  }
  ```
- **`up078/up078.go`** (task 5c-7): lines 12–13 become
  `func Poll(timeout int) time.Duration { // UP-78: int for a duration instead of time.Duration`
  and `	return time.Duration(timeout) * time.Second`; appended:

  ```go

  // Every returns the polling interval.
  func (c Config) Every() time.Duration {
  	return time.Duration(c.Interval) * time.Second
  }
  ```
  The `Poll` doc on line 11 becomes `// Poll returns the wait for timeout seconds.`
- **`up081/up081.go`** (task 5c-9): line 7's comment becomes
  `// UP-81 not reported (D194): cross-package alias, the migration and re-export shape (control)`;
  appended:

  ```go

  // ID names a user.
  type ID = string // UP-81: alias of a basic type gives no type safety
  ```

### 6.2 Golden lines

| Task | New lines | Golden after |
|---|---|---|
| 5c-1 `printfstyle`, with `internal/printident` and `errstring`'s scanner moved (`Kind: refactor` for `analyzers/errstring/errstring.go` and `format.go`) | `printfstyle up106/up106.go:18`, `printfstyle up106/up106.go:23`, `printfstyle up107/up107.go:8`, `printfstyle up108/up108.go:11` | 248 |
| 5c-2 `ptrstringer` | — | 248 |
| 5c-3 `constbytes` | `constbytes up110/up110.go:9` | 249 |
| 5c-4 `blankvar` | `blankvar up072/up072.go:14` | 250 |
| 5c-5 `initstyle` | `initstyle up085/up085.go:6`, `initstyle up086/up086.go:11` | 252 |
| 5c-6 `boundarycopy` | `boundarycopy up084/up084.go:11`, `boundarycopy up084/snapshot.go:15` | 254 |
| 5c-7 `timeunit` | `timeunit up078/up078.go:8`, `timeunit up078/up078.go:12` | 256 |
| 5c-8 `testdouble` | `testdouble up073/up073.go:34` | 257 |
| 5c-9 `typealias` | `typealias up081/up081.go:10` | 258 |
| 5c-10 `ptrparam`, with `objident.UsedAsValues` and `internal/optionident` (`Kind: refactor` for `analyzers/chandir/chandir.go` and `analyzers/optionstyle/optionstyle.go`) | `ptrparam up071/up071.go:12` | 259 |
| 5c-11 closing | — | 259 |

None of these lines carries a golden line from another linter today (probe shared-line check). The
amended fixtures' other linters are re-checked with `-update`: an unpredicted tricorder line follows
D185; an unpredicted line from another linter on amended fixture code means the planted code is
rewritten (same lines, same evidence) until that linter is silent, and if that is impossible the
line is kept in the golden, the count moves by one, and the task report lists it.

**Predicted incidentals (task 5c-5)**, suppressed by appending to the line:
`up083/up083.go:25` (`s := settings{}`) and `up100/up100.go:51` (`b := strings.Builder{}`), each
` //nolint:tricorder // initstyle: incidental, not UP-86 evidence`. Neither line ends in a comment
today.

## 7. RULES.md

### 7.1 TR rows

Each analyzer task writes its TR row (`ENFORCED | P5`, alphabetical, `<a id="tr-<name>">`,
Source(s) `<anchors>; <D-numbers>; Phase 5c addendum §5.<n>`), with the Rule cell summarising
§5's Reports, Ignores, Files and known false positives, as the 5b rows do.

### 7.2 Row cells (D201)

| Row | Rule cell → | Status → | Phase → | Enforced by | Task |
|---|---|---|---|---|---|
| EG-D19 | Values printed with fmt need `String`/`Error` on the value type (or are passed by pointer) | GAP → ENFORCED | P5 | tricorder `ptrstringer` | 5c-2 |
| UP-106 | Use `%q` rather than `'%s'` or `"\"%s\""` in output meant for humans | PARTIAL → ENFORCED | P5 | gocritic `sprintfQuotedString`; tricorder `printfstyle` (`'%s'` and `"%s"` in human-output calls; `Sprintf`/`Appendf` output may feed SQL or shell, D191) | 5c-1 |
| UP-107 | A format string declared outside a literal is a `const` | PARTIAL → ENFORCED | P5 | govet `printf`; staticcheck `SA1006`; tricorder `printfstyle` (could-be-const local and unexported package-level variables; formats from parameters, fields and calls are outside Uber's text) | 5c-1 |
| UP-108 | Use the non-`f` variant when there's nothing to format (Google's logging tip, applied to every printf-family call) | PARTIAL → ENFORCED | P5 | staticcheck `S1039`; perfsprint; tricorder `printfstyle` (callees with a non-`f` sibling; the `Errorf` clause is C08) | 5c-1 |
| UP-110 | Don't repeat `[]byte("const")` conversions in hot loops | GAP → ENFORCED | P5 | tricorder `constbytes` (conversions that escape syntactically; a concrete callee that stores or boxes its argument is a known miss) | 5c-3 |
| UP-72 | (unchanged) | GAP → ENFORCED | P5 | tricorder `blankvar` | 5c-4 |
| EG-B3 | (unchanged) | GAP → ENFORCED | P5 | tricorder `blankvar` | 5c-4 |
| EG-D8 | `make` for slices, maps and channels; `new([]T)` is rarely useful | GAP → ENFORCED | P5 | tricorder `initstyle` | 5c-5 |
| EG-D3 | (unchanged) | GAP → ENFORCED | P5 | tricorder `initstyle` (protobuf messages excepted) | 5c-5 |
| UP-85 | `:=` for explicit non-zero initialization in funcs (grouped `var ( … )` blocks excepted) | GAP → ENFORCED | P5 | tricorder `initstyle` | 5c-5 |
| UP-86 | (unchanged) | PARTIAL → ENFORCED | P5 | revive `enforce-slice-style`; tricorder `initstyle` (structs and arrays) | 5c-5 |
| UP-90 | (unchanged) | GAP → DECLINED | P5 → — | — (declined, D190: the guides' exception is judgement; 18 of 21 corpus hits deliberate) | 5c-11 |
| UP-84 | (unchanged) | GAP → ENFORCED | P5 | tricorder `boundarycopy` (locked returns, setters; "be wary" of unlocked returns and constructors is judgement) | 5c-6 |
| UP-78 | `time.Duration` for periods, `time.Time` for instants; at an external boundary, an int period carries its unit in its name (Uber gives instants an RFC 3339 string; the fleet names the unit, as revive `epoch-naming` does) | PARTIAL → ENFORCED | P5 | revive `epoch-naming`; tricorder `timeunit` | 5c-7 |
| UP-73 | Accept interfaces, return concrete types; no producer-side interfaces "for mocking"; no test doubles exported from production packages (shared ones go in `<pkg>test`) | PARTIAL → ENFORCED | P5 | ireturn; iface; tricorder `testdouble` | 5c-8 |
| UP-81 | Type aliases are rare: mainly for migration, not where a defined type is needed | GAP → ENFORCED | P5 | tricorder `typealias` (cross-package aliases are the migration case) | 5c-9 |
| UP-71 | Almost never a pointer to an interface; don't pass `*string` just to save bytes | PARTIAL → ENFORCED | P5 | gocritic `ptrToRefParam`; tricorder `ptrparam` | 5c-10 |

The EG rows' "Enforced by" text replaces the audit note (`GAP #6` etc.), as 5a/5b did for EG rows.
UP-90 has no golden line (checked), as DECLINED requires. Task 5c-11 changes the header sentence to
"`… with its [slice 5a.1](…) and [slice 5c](docs/designs/2026-10-18-go-tricorder-phase5c-addendum.md) addenda (D152–D202)`".

## 8. Tasks, docs and done criteria

**Tasks:** the eleven of §6.2, in that order, each ending with `task ci` green and one commit (D73).
Each task writes its analyzer (`analyzers/<rule>/{<rule>.go,doc.go,<rule>_test.go,testdata/a/…}`
in the module-mode layout), registers it in `tricorder.go` `All()` alphabetically, adds its
`e2e/testdata/current/<rule>.go` case and `current/expected.txt` line, its fixture amendment (§6.1),
its golden lines and incidental suppressions (§6.2), and its RULES.md TR row and §7.2 cells.

**Task 5c-11 (closing):**
- RULES.md: UP-90's cells and the header sentence (§7.2).
- `docs/proposed/go-standards.md`:
  - **§12**, at the end of the "Accept interfaces, return structs" bullet (same bullet), add: "Google style also
    allows a project interface as a result for encapsulation and for the command, chaining,
    factory and strategy patterns; mark each such constructor `//nolint:ireturn // <pattern>`."
  - **§8.4**: the first paragraph becomes: "Test through the real implementation first: real
    types, in-memory backends, `httptest`. When a double is needed, prefer a hand-written fake
    against an interface the consumer defines (§12) over a mock-generation library: it is easier
    to read, debug and maintain than generated expectations. A fake shared across packages lives
    in a `<pkg>test` package, never exported from production code (tricorder `testdouble`; Google
    best practices: test doubles)."
  - **§17 Changelog** gains a 2026-10-18 row: "go-tricorder Phase 5c: interface-return
    exceptions named (§12); test doubles in canon order and `<pkg>test` (§8.4) | go-tricorder
    Phase 5c addendum D197".
- Phase 5 design §8.1 and §15: nothing to do; their amendment pointers were added with this
  addendum's approval commit.
- Roadmap: mark 5c done with design and plan links; update `All()`'s count to 67; add the
  unscheduled follow-ups `ptrstringer` on nested operands and `slog`, and a `typednilerr`-style
  `printfstyle` fact if `Result.Kind`'s coverage proves short. Also: the "Where things stand"
  paragraph (line 10) says slices 5a, 5a.1, 5b and 5c have shipped and 5d–5g remain, with `All()` at
  67; "54 rows are open" (line 129) becomes 37; the 5c row leaves the "Phase 5: slices 5c–5g"
  table, whose heading becomes "slices 5d–5g"; a "Phase 5, slice 5c (done <date>)" section follows
  the 5a/5a.1/5b one, linking this addendum and the plan.
- README: "57" becomes "67" (lines 8, 80, 130). The analyzer list gains
  `blankvar`, `constbytes`, `initstyle`, `printfstyle` and `ptrstringer` in a new **Declarations
  and formatting** bullet, and `boundarycopy`, `ptrparam`, `testdouble`, `timeunit` and
  `typealias` under **Types and API shape**, each list kept alphabetical. The new bullet goes after
  **Types and API shape**. The helpers table gains, in alphabetical position, the row
  ``| `printident` | a print or printf call's format and operands, and the operand each format directive takes |``
  and ``| `optionident` | functional-option types |``; the `objident` row adds "functions used as values".

**Done criteria** (Phase 5 design §12.3, with 5c's numbers): `task ci` green on the merged result;
`go test -tags e2e -count=1 ./e2e` passes three times and `wc -l e2e/testdata/upstream/expected.txt`
prints 259; §1's exit grep prints 0; `bin/custom-gcl config verify -c config/golangci.yml` and
`task floor:check` pass; self-lint 0.

## 9. Run contract

Phase 5 design §15 is copied verbatim into the plan header with `<x>` = `c`, with D202's two lines
in place of "Remote / forge: none …" and "Direct push to base branch: never.", and with
"Ownership:" reading "github.com/jacaudi/tricorder is owned by jacaudi (verified with
`gh repo view`)". That copy binds; this summary does not: integration
(a) merge locally into `main`, then remove the worktree; base `main`; `origin` is the private
github.com/jacaudi/tricorder, the run never pushes and opens no PR; direct push to base never
during the run (after the handoff, jacaudi may ask for `main` to be pushed);
branch `feat/go-tricorder-phase5c` at `.worktrees/feat/go-tricorder-phase5c`; sanctioned test
command `task ci`; host toolchain; no new dependencies; corpora read-only; `~/.config/reference/` and
`~/.claude/` never written; nothing filed upstream; network for `golangci-lint custom`, modules and
`govulncheck`; commit signing with the unsigned fallback and a re-sign before the merge; boundaries
8 h, dispatch cap 6 × tasks + 6, 2 h without a task completing; the run ends with its handoff.
**Precondition:** this addendum is committed on `main` before the worktree forks.

## 10. Open questions and unverified claims

- `printf.Result.Kind` for cross-package and generic wrappers is shown by reading the source, not
  by a run under custom-gcl; task 5c-1's `printident` probe test pins it (§4). If it fails, the run
  stops with `PLAN: BLOCKED` and reports it: a tricorder wrapper fact is a design change, not a ruling.
- Churn figures are probe counts with 3–6 sampled hits per rule read by hand.
- How golangci-lint reports a diagnostic positioned in another package's file was not tested;
  D193 avoids it by reporting cross-package flows at the use site.
- `ptrstringer`, `ptrparam`, `testdouble` and the EG-D3/EG-D8 clauses found 0 corpus hits; their
  value is preventive.
- `constbytes`' escape shapes approximate the compiler's escape analysis; a devirtualized
  interface call is a known false positive.
- The protobuf skip in EG-D3 was never exercised on a real protobuf type.
