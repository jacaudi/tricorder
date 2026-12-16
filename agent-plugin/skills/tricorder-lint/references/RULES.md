# tricorder rules

Every rule tricorder's lint setup knows about: where it comes from, what enforces it, and how
far. Enforcement comes from a linter in the baseline config (`config/golangci.yml`), from a
tricorder analyzer, or from a rule of `tricorder module`, the second command that checks the whole
module. "go-standards" in the tables is the personal Go standards document, kept canonically in this
repository at [`go-standards.md`](https://github.com/jacaudi/tricorder/blob/main/agent-plugin/skills/go-standards/references/go-standards.md) with its companions
[`modern-go-guidelines.md`](https://github.com/jacaudi/tricorder/blob/main/agent-plugin/skills/go-standards/references/modern-go-guidelines.md) and
[`12-factor-go-mapping.md`](https://github.com/jacaudi/tricorder/blob/main/agent-plugin/skills/go-standards/references/12-factor-go-mapping.md); a `§N` in a cell is a section there.

The rows come from the research in [`docs/research/`](https://github.com/jacaudi/tricorder/blob/main/docs/research/) and from the decisions in
the design documents:
[Phase 1](https://github.com/jacaudi/tricorder/blob/main/docs/designs/2026-09-27-tricorder-design.md) (D1–D42),
[Phase 2](https://github.com/jacaudi/tricorder/blob/main/docs/designs/2026-09-28-tricorder-phase2-design.md) (D43–D56),
[Phase 3](https://github.com/jacaudi/tricorder/blob/main/docs/designs/2026-09-28-tricorder-phase3-design.md) (D57–D130),
[Phase 4](https://github.com/jacaudi/tricorder/blob/main/docs/designs/2026-10-14-tricorder-phase4-design.md) (D131–D151), and
[Phase 5](https://github.com/jacaudi/tricorder/blob/main/docs/designs/2026-10-16-tricorder-phase5-design.md) with its
[slice 5a.1](https://github.com/jacaudi/tricorder/blob/main/docs/designs/2026-10-16-tricorder-phase5a1-addendum.md) and
[slice 5c](https://github.com/jacaudi/tricorder/blob/main/docs/designs/2026-10-18-tricorder-phase5c-addendum.md) and
[slices 5d–5g](https://github.com/jacaudi/tricorder/blob/main/docs/designs/2026-11-06-tricorder-phase5dg-addendum.md) addenda (D152–D231), and
[Phase 6](https://github.com/jacaudi/tricorder/blob/main/docs/designs/2026-11-08-tricorder-phase6-design.md) (D232–D252).
A row changes in the same commit as the analyzer or config change that moves it (roadmap,
Maintenance).

An `issue #N` in a cell is an issue in this repository; a `commit <sha>` is the commit in its
history that settled a question tracked before the repository was public. Issue numbers inside
such a commit's own message (f858dac's "Closes #36", for example) are from that earlier tracker,
and GitHub links them to unrelated issues here.

**Columns.** Every rule table has the same six columns.
- **ID:** the row's prefix names its section. `TR-` tricorder analyzers, one per rule, with a
  `tr-<rule>` anchor that the analyzer's URL points at · `TM-` `tricorder-module` rules, one per
  rule, with a `tm-<rule>` anchor · `GS-` go-standards and modern-Go rules,
  in `coverage.md` order · `SR-` samber-review additions (`samber-review.md` §3 `#`) · `EG-`
  Effective Go practices (`effective-go-audit.md` §5 IDs) · `UP-` upstream style-guide rules, in
  `upstream-rules.md` order. The last table uses `C01`–`C17` for conflicts between upstream
  guides.
- **Rule:** what the rule asks for.
- **Source(s):** where it comes from: a go-standards or modern-go-guidelines section, an upstream
  guide anchor, and the design decisions (`D<n>`) and sections that shaped it.
- **Enforced by:** the linter, linter setting, tricorder analyzer or `tricorder-module <rule>`
  that reports it. `—` means nothing does; `missing:` names the clauses nothing reports yet,
  often with their phase.
- **Status:** one of the values below.
- **Phase:** for an ENFORCED row, the phase that completed it (`P1 (baseline)` when an existing
  linter in the Phase 1 baseline config covers it); for a PARTIAL row, the phase planned for its
  missing clause; for a GAP row, its planned phase. `—` means nothing is planned: the missing
  clause is declined or not statically decidable, or the row is DECLINED or NOT-STATIC.
  `unscheduled` means a clause is wanted but no phase holds it yet. A few NOT-STATIC rows name
  where the check lives instead (`repo checker`, `go-standards text`, the taskfile).

**Status values.**
- `ENFORCED`: every statically checkable clause is reported. A clause no static check can judge
  is noted, not counted.
- `PARTIAL`: some clauses are reported; the Enforced by cell names what is missing.
- `GAP`: nothing reports it yet; the Phase cell says which phase will, or `unscheduled`.
- `NOT-STATIC`: no go/analysis pass or `tricorder-module` rule can check it. Standards text, CI
  or the repo-structure checker carries it.
- `DECLINED`: deliberately not enforced; the cell cites the decision.

Phase 2 retired `UNMAPPED`; `TestUpstreamStatusMatchesEvidence` rejects it.

**Suppression.** Suppress a tricorder finding only with `//nolint:tricorder // <rule>: <why>`;
`//nolint:<rule>` does not work. A repo can switch a rule off with `disable: [<rule>]` in the
plugin settings, or exclude it by its text with `linters.exclusions.rules: [{linters: [tricorder],
text: "^<rule>: "}]`; an unknown `disable` name fails the run with exit code 3 and lists the valid
rules.

**Settings.** Beside `disable`, the plugin takes `application` (a bool, default `false`): set
`application: true` in a module that builds a binary, and [`libloglevel`](#tr-libloglevel) treats
a package in an `internal/` directory of the module as application code, which may log at Info and
above (go-standards §7 defines library code as code another module can import). An unknown setting
fails the run. A `tricorder-module` rule that finds the boundary from the module itself is planned
after B6 (issue #7).

A `tricorder-module` finding is suppressed with `//tricorder:ignore <rule>[,<rule>] // <why>`,
trailing on the reported line or alone on the line above; `//nolint` never reaches that command,
and `--disable <rule>` switches a rule off. The command checks every directive outside generated
files. A directive with no reason, no rule name or an unknown rule is reported as rule `ignore`,
and a directive with any problem suppresses nothing. `ignore` can be neither disabled nor
suppressed. An unused directive is not reported, because a module-wide finding can depend on GOOS
and build tags.

## tricorder analyzers

One row per analyzer in `All()` (`internal/analyzers/analyzers.go`). golangci-lint reports each one as the linter
`tricorder`, with the rule ID as the message prefix. The tables below name the analyzer as
`tricorder <rule>` where one enforces their row.

This table is generated from `All()`. The ID, Rule and Enforced by cells come from the analyzer:
Rule is the title of its `Doc`, the sentence before the first blank line. The rest of the `Doc`
(clauses, exemptions, known false positives, citations) is in the analyzer's source. Source(s),
Status and Phase are written by hand in the row. After you add a rule or change a `Doc`, run
`go test -run TestRulesTableIsCurrent ./internal/repo -update` and commit the result. For a new rule, first
add its row with those three cells filled in; the other cells can hold anything, since the test
overwrites them.

<!-- BEGIN GENERATED: tr-table -->

| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-appendclone"></a>TR-appendclone | reports a slice copy written with append; use slices.Clone or bytes.Clone | modern-go-guidelines Go 1.21; D132, D137; Phase 4 design §5.6 | tricorder `appendclone` | ENFORCED | P4 |
| <a id="tr-assertreuse"></a>TR-assertreuse | reports a parent test's assert.New(t) or require.New(t) value used inside a t.Run subtest | samber/cc-skills-golang `testing SKILL.md:121`; go-standards §8.2; Phase 3 design §7.4 | tricorder `assertreuse` | ENFORCED | P3 |
| <a id="tr-benchloop"></a>TR-benchloop | suggests b.Loop() for a benchmark loop over b.N | modern-go-guidelines Go 1.24; D7, D142; design §6.9; Phase 4 design §7.2 | tricorder `benchloop` | ENFORCED | P1 |
| <a id="tr-blankimport"></a>TR-blankimport | reports a commented blank import, or one revive skips, in a library package | CRC#import-blank, GD#import-blank-import-_, EG#blank_import; D225; Phase 5dg addendum §5.24; Phase 7 C7 | tricorder `blankimport` | ENFORCED | P5 |
| <a id="tr-blankvar"></a>TR-blankvar | reports an interface assertion var _ I = v that builds a value, and a var _ = x, var _ T or _ = x placeholder that silences the compiler | U#verify-interface-compliance, Effective Go #blank_unused; D200; Phase 5c addendum §5.4 | tricorder `blankvar` | ENFORCED | P5 |
| <a id="tr-boolassert"></a>TR-boolassert | reports a bool assertion whose argument hides the value that failed | CRC#useful-test-failures, GD#got-before-want, TC#got-before-want; go-standards §8.2; commit f858dac (matryer/is#63 still open on 2026-11-29, so the `%` check stays; Equal, NotEqual and Contains advised for basic operands only: they compare with `reflect.DeepEqual`; a `!=` against a constant or nil hides nothing); issue #13 (False, as True of the negation; strings.HasSuffix) | tricorder `boolassert` | ENFORCED | review adoptions (2026-11-29) |
| <a id="tr-boundarycopy"></a>TR-boundarycopy | reports a method that locks and returns a receiver slice or map field, or an exported method that stores a slice or map parameter in one; copy it | U#copy-slices-and-maps-at-boundaries; D153, D192; Phase 5c addendum §5.6 | tricorder `boundarycopy` | ENFORCED | P5 |
| <a id="tr-buildererr"></a>TR-buildererr | reports a builder that returns an error mid-chain or whose Build drops the error it records | go-standards §5.2; Phase 3 design §8.4 | tricorder `buildererr` | ENFORCED | P3 |
| <a id="tr-canonmethod"></a>TR-canonmethod | reports a method or interface method named Read, Write, Close, Flush or String with a non-canonical signature, or named ToString | EG#interface-names; D213, D229; Phase 5dg addendum §5.20 | tricorder `canonmethod` | ENFORCED | P5 |
| <a id="tr-chainlen"></a>TR-chainlen | reports a builder chain of more than six calls in one expression | go-standards §5.2 | tricorder `chainlen` | ENFORCED | P7 |
| <a id="tr-chandir"></a>TR-chandir | reports a bidirectional channel parameter used in only one direction | go-standards §13; Google best practices #channel-direction; design §6.3 | tricorder `chandir` | ENFORCED | P1 |
| <a id="tr-clearloop"></a>TR-clearloop | reports a loop that empties a map or zeroes a slice or array; use clear | modern-go-guidelines Go 1.21; D132, D144, D146; Phase 4 design §5.1 | tricorder `clearloop` | ENFORCED | P4 |
| <a id="tr-cmddoc"></a>TR-cmddoc | reports a package main doc comment that does not start with the command name | CRC#package-comments, GD#package-comments, DC#package, DC#cmd; D158; Phase 5dg addendum §5.13 | tricorder `cmddoc` | ENFORCED | P5 |
| <a id="tr-cmpor"></a>TR-cmpor | reports a zero-value default written as an if statement; use cmp.Or | modern-go-guidelines Go 1.22; D132, D138; Phase 4 design §6.1; Phase 7 D5 (reported when cmp is shadowed, as modernize does) | tricorder `cmpor` | ENFORCED | P4 |
| <a id="tr-cobractx"></a>TR-cobractx | reports a cobra handler that calls context.Background or context.TODO instead of cmd.Context() | GD#contexts, GB#complex-command-line-interfaces; go-standards §6; Phase 3 design §6.5 | tricorder `cobractx` | ENFORCED | P3 |
| <a id="tr-cobrahelp"></a>TR-cobrahelp | reports a cobra.Command with a malformed Short, or a runnable command without Long or Example | go-standards §6.2; D109; Phase 3 design §6.3 | tricorder `cobrahelp` | ENFORCED | P3 |
| <a id="tr-cobraout"></a>TR-cobraout | reports a cobra handler that writes to os.Stdout or os.Stderr, and a root command run without SilenceUsage | go-standards §6, §6.3; D18, D104, D105; Phase 3 design §6.4 | tricorder `cobraout` | ENFORCED | P3 |
| <a id="tr-cobrarune"></a>TR-cobrarune | reports a cobra.Command that sets Run instead of RunE | go-standards §6; design §6.1 | tricorder `cobrarune` | ENFORCED | P1 |
| <a id="tr-cobravar"></a>TR-cobravar | reports a package-level cobra.Command variable | go-standards §6; Phase 3 design §5.1 | tricorder `cobravar` | ENFORCED | P3 |
| <a id="tr-constbytes"></a>TR-constbytes | reports a []byte conversion of a constant string in a loop whose result escapes; convert it once before the loop | U#avoid-repeated-string-to-byte-conversions; D200; Phase 5c addendum §5.3 | tricorder `constbytes` | ENFORCED | P5 |
| <a id="tr-ctorname"></a>TR-ctorname | reports a New function whose name repeats the package name | EG#package-names, GD#repetitive-with-package; D205; Phase 5dg addendum §5.15 | tricorder `ctorname` | ENFORCED | P5 |
| <a id="tr-ctxerr"></a>TR-ctxerr | reports a function that takes a context.Context, returns no error, and hides a cancellation or failure | GD#returning-errors; go-standards §13; D153, D181; Phase 5 design §7.9; Phase 7 E8 | tricorder `ctxerr` | ENFORCED | P5 |
| <a id="tr-ctxname"></a>TR-ctxname | reports a context.Context parameter not named ctx | go-standards §13; design §6.2 | tricorder `ctxname` | ENFORCED | P1 |
| <a id="tr-ctxtype"></a>TR-ctxtype | reports an interface that includes context.Context, and a parameter of a custom context type | CRC#contexts, GD#custom-contexts; Phase 5 design §7.8 | tricorder `ctxtype` | ENFORCED | P5 |
| <a id="tr-deletefunc"></a>TR-deletefunc | reports a map loop that deletes only the matching entries; use maps.DeleteFunc | modern-go-guidelines Go 1.21; D132; Phase 4 design §5.5 | tricorder `deletefunc` | ENFORCED | P4 |
| <a id="tr-docphrase"></a>TR-docphrase | reports a bool function's doc that avoids "reports whether", an inline deprecation notice and an ownerless note | DC#func, DC#deprecations, DC#notes; D166, D210, D217; Phase 5dg addendum §5.14 | tricorder `docphrase` | ENFORCED | P5 |
| <a id="tr-emptyslice"></a>TR-emptyslice | reports a slice parameter or local compared with nil to test whether it is empty | U#nil-is-a-valid-slice, GD#nil-slices; D208; Phase 5dg addendum §5.6 | tricorder `emptyslice` | ENFORCED | P5 |
| <a id="tr-enumgroup"></a>TR-enumgroup | reports an iota enum declared in more than one const block | go-standards §4.2 | tricorder `enumgroup` | ENFORCED | P7 |
| <a id="tr-enumstringer"></a>TR-enumstringer | reports an iota enum type without a String method | go-standards §4.2; D21, D30; design §6.6 | tricorder `enumstringer` | ENFORCED | P1 |
| <a id="tr-enumtext"></a>TR-enumtext | reports an exported iota enum without MarshalText and UnmarshalText | go-standards §4.2; D62, D78, D86; Phase 3 design §5.2 | tricorder `enumtext` | ENFORCED | P3 |
| <a id="tr-errstrcmp"></a>TR-errstrcmp | reports an error compared by its Error() text; use errors.Is or errors.As | GB#error-structure, TC#test-error-semantics, GD#test-error-semantics; D153, D162, D184; Phase 5 design §6.4; D187; D189; Phase 5a.1 addendum §4.2 | tricorder `errstrcmp` | ENFORCED | P5 |
| <a id="tr-errstring"></a>TR-errstring | reports an error string ending in "?", a wrap starting with "failed to", and %w not at the end of the format | CRC#error-strings, U#error-wrapping, GB#placement-of-w-in-errors, GB#sentinel-error-placement; Phase 5 design §6.8 | tricorder `errstring` | ENFORCED | P5 |
| <a id="tr-errunwrap"></a>TR-errunwrap | reports a struct error type that holds a cause but has no Unwrap, Is or As method | Effective Go #errors; Phase 5 design §6.3 | tricorder `errunwrap` | ENFORCED | P5 |
| <a id="tr-examplefile"></a>TR-examplefile | reports an Example function in a production file | GD#examples, CRC#examples; D174; Phase 5dg addendum §5.25 | tricorder `examplefile` | ENFORCED | P5 |
| <a id="tr-fatalloop"></a>TR-fatalloop | reports t.Fatal, t.Fatalf or t.FailNow in a loop outside a t.Run subtest | TC#keep-going, GD#keep-going, GB#terror-vs-tfatal; go-standards §8.1; D69; Phase 3 design §7.5; D221; Phase 5dg addendum §5.3 | tricorder `fatalloop` | ENFORCED | P3 |
| <a id="tr-fieldcompare"></a>TR-fieldcompare | reports a test that compares structs field by field or compares marshaled JSON bytes | TC#compare-full-structures, TC#compare-stable-results, GD#full-structure-comparisons; D226; Phase 5dg addendum §5.5 | tricorder `fieldcompare` | ENFORCED | P5 |
| <a id="tr-fieldiface"></a>TR-fieldiface | reports an exported field of an exported struct type whose type is an unexported interface of the same package | go-standards §12 (carve-out), §1; GD#interfaces, GB#interface-ownership-and-visibility; Go spec, Exported identifiers (a field name is an exported identifier); `net/http` `Client.Jar CookieJar`; issue #160 (iface `unexported` v1.5.3 checks `FuncDecl` signatures only; 0 reports on std and on tricorder) | tricorder `fieldiface` | ENFORCED | v1.0.0 |
| <a id="tr-flagname"></a>TR-flagname | reports a pflag flag whose name is not kebab-case or whose shorthand is longer than one ASCII character | go-standards §6; Phase 3 design §6.1 | tricorder `flagname` | ENFORCED | P3 |
| <a id="tr-getter"></a>TR-getter | reports a function, method or interface method named with a Get prefix | EG#Getters, GD#getters, GB#naming-conventions; D161, D213; Phase 5dg addendum §5.19 | tricorder `getter` | ENFORCED | P5 |
| <a id="tr-gofatal"></a>TR-gofatal | reports t.Fatal or another test-stopping call inside a goroutine run by WaitGroup.Go, errgroup, time.AfterFunc or context.AfterFunc | GB#dont-call-tfatal-from-separate-goroutines; D170, D173; Phase 5 design §7.2; commit f858dac (`context.AfterFunc` added to `objident.Spawner`, owner decision 2026-11-30) | tricorder `gofatal` | ENFORCED | P5 |
| <a id="tr-golife"></a>TR-golife | reports a go statement whose goroutine has no way to stop or be waited for | CRC#goroutine-lifetimes, GD#goroutine-lifetimes, U#dont-fire-and-forget-goroutines; go-standards §13; D153, D170; Phase 5 design §7.3 | tricorder `golife` | ENFORCED | P5 |
| <a id="tr-gotwant"></a>TR-gotwant | reports a test failure message that says expected or actual, or prints want before got | TC#got-before-want, GD#got-before-want, CRC#useful-test-failures; D168; Phase 5dg addendum §5.4 | tricorder `gotwant` | ENFORCED | P5 |
| <a id="tr-httptimeout"></a>TR-httptimeout | reports an http.Client literal without a Timeout | go-standards §15.1; design §6.4 | tricorder `httptimeout` | ENFORCED | P1 |
| <a id="tr-ifacename"></a>TR-ifacename | reports a one-method interface whose name does not end in er or or | EG#interface-names; D211; Phase 5dg addendum §5.21 | tricorder `ifacename` | ENFORCED | P5 |
| <a id="tr-ifassign"></a>TR-ifassign | reports an if/else that assigns one variable in both branches, and an error variable declared just before the only if that uses it | U#unnecessary-else, U#reduce-scope-of-variables; D209, D220; Phase 5dg addendum §5.7 | tricorder `ifassign` | ENFORCED | P5 |
| <a id="tr-importalias"></a>TR-importalias | reports inconsistent and unneeded import aliases | CRC#imports, GD#import-renaming, GD#package-names, U#import-aliasing; D168, D207, D215, D216; Phase 5dg addendum §5.23 | tricorder `importalias` | ENFORCED | P5 |
| <a id="tr-inband"></a>TR-inband | reports -1 or "" returned under an error or ok guard instead of an error or ok result | CRC#in-band-errors, GD#in-band-errors; D153, D173, D184; Phase 5 design §6.9 | tricorder `inband` | ENFORCED | P5 |
| <a id="tr-initstyle"></a>TR-initstyle | reports new([]T), new(T) or &T{} filled field by field, var x = v in a function, and x := T{} for a zero value | Effective Go #allocation_make, Effective Go #composite_literals, U#local-variable-declarations, GB#initialization, U#use-var-for-zero-value-structs, GB#declaring-variables-with-zero-values; D199; Phase 5c addendum §5.5 | tricorder `initstyle` | ENFORCED | P5 |
| <a id="tr-integtag"></a>TR-integtag | reports an _integration_test.go file whose //go:build line does not require the integration tag | go-standards §8.1; Phase 3 design §7.1 | tricorder `integtag` | ENFORCED | P3 |
| <a id="tr-libloglevel"></a>TR-libloglevel | reports library code that logs at Info or above through slog | go-standards §7; D173, D179; Phase 5 design §6.7; Phase 7 D7; home-ops review H1 (`application` setting) | tricorder `libloglevel` | ENFORCED | P5 |
| <a id="tr-libpanic"></a>TR-libpanic | reports a panic in library code outside Must*, init and recovering functions | go-standards §4.5; D36, D79, D85, D87; Phase 3 design §5.6 | tricorder `libpanic` | ENFORCED | P3 |
| <a id="tr-linebreak"></a>TR-linebreak | reports a function signature, if/for/switch header or case list broken across lines | GD#conditionals-and-loops, GD#function-formatting, GD#indentation-confusion; D218; Phase 5dg addendum §5.10; Phase 7 C8 | tricorder `linebreak` | ENFORCED | P5 |
| <a id="tr-lockdefer"></a>TR-lockdefer | reports a sync lock still held at an exit; defer the unlock | U#defer-to-clean-up, Effective Go #defer; D180; Phase 5 design §7.1; Phase 7 E3, E4; commit bf2c1f0 (a labeled unlock reached by goto, and an unlock or defer in a bare block, release the lock); commit f858dac (the release scan shared with txrollback in `stmtident.Held`; a labeled switch, and a goto back to a label after the Lock, no longer report; a deferred unlock in every branch of an if/else chain releases the lock, except in a loop, where a deferred unlock runs at function return, not at the end of the iteration: it releases the lock only where every path after it leaves the loop (return, panic, a break of the loop, a goto out), and is held at a continue or the end of the iteration); issue #15 (every path after a deferred unlock in a loop must leave every loop around the Lock in its function, so a break of an inner loop or a goto to a label in an outer loop is held; a call that never returns (`panic`, `runtime.Goexit`, a test stop that always stops, and a process exit: `os.Exit`, `syscall.Exit`, `log.Fatal*`, owner's ruling 2026-12-04) or an if/else chain ending in else, switch with default or select that leaves in every branch leaves the loop; a require assertion such as `require.NoError`, a break of that switch or select, a fallthrough on its own and a goto back to the loop's label or before it do not); issue #13 (a goto out of a bare block to a label of a list around it is a goto in that list: not an exit ahead to statements that release the lock, also past the end of a block around the label, or back to a label after the Lock; a goto after the Lock back to a label at or before it is a goto loop for the loop rule, so a deferred unlock before it is held there; the Lock's list running past the loop's last goto back, and a break of a statement ending at or after it, leave the loop); issue #85 (path questions answered by a dataflow over the function's `golang.org/x/tools/go/cfg` control-flow graph, built with the calls that never return, instead of AST shape matching: one rule for for, range and goto loops, a deferred unlock covering a function exit but not a path that can run the Lock again; a non-releasing deferred unlock in a loop is reported where the lock is held, at the end of the iteration, a continue, an inner break or the goto back, not at a later return the defer covers; `if c { defer mu.Unlock(); return }`, a defer in a bare block or in every branch before a return, a fallthrough to a clause that returns, and a forward goto that jumps back before the unlock release the lock; a goto past the last goto back that jumps back into the loop, and a deferred unlock registered twice (a loop or a goto back running the defer again, or a second defer after an unlock and a re-Lock, counted across a re-Lock only when the lock was released before it; at return the second runs on a lock that is not held, for a `sync.Mutex` a run-time error, `sync.Mutex.Unlock`: "It is a run-time error if m is not locked on entry to Unlock"; a deferred literal that locks the receiver again is not counted), are reported; a parenthesised call that never returns ends its path; a lock is reported as held for good, with its own message, when a path reaches a point from which no path releases it, defers its unlock or ends the process (`select {}`, an endless loop), also when another path releases it, and the advice is to unlock before that path loops or parks (a deferred unlock would not run there); a path that ends the process does not hold it for good. Remaining: design §7.1's false positive, a lock handed to another function (also to a goroutine that unlocks it while the path parks, `go func() { mu.Unlock() }(); select {}`); a user function that never returns is not known to end a path); issue #126 (an unlock while its deferred `x.Unlock()` call is pending (a deferred closure does not count: it may skip its unlock or lock for itself first, Go spec, Defer statements: "the function value and parameters to the call are evaluated as usual and saved anew but the actual function is not invoked"; known miss: a closure that always unlocks), with no Lock again and no deferred Lock registered after that call (it runs first: deferred calls run "in the reverse order they were deferred", as in `crypto/tls`'s `Config.ticketKeys`; also a deferred literal that locks and does not unlock), reaching an exit in the statements after the Lock in its list that runs deferred calls (a return, falling off the end, panic, `runtime.Goexit` or a test stop; not a process exit) or a path that can run the Lock again (each pass of a for, range or goto loop adds a deferred unlock), is reported, naming both lines (the first of several unlocks): at return the deferred unlock runs on a lock that is not held, `sync.Mutex.Unlock`: "It is a run-time error if m is not locked on entry to Unlock", `sync.RWMutex.RUnlock`: "It is a run-time error if rw is not locked for reading on entry to RUnlock" (the deferred-twice report quotes it too); a Lock held at an exit and then a deferred unlock registered twice are reported first; a Lock again after that unlock, still under the pending deferred unlock, is held at a path back to the Lock: the next Lock blocks (for a read lock, `sync.RWMutex`: "this prohibits recursive read-locking"); known false positives: a lock another function takes back (`defer s.relock()`), or a `TryLock` loop that takes it back (`for !mu.TryLock() { wait() }`)); issue #139 (only a second sure deferred unlock is reported as deferred twice: `defer x.Unlock()`, or a deferred literal with a top-level `x.Unlock()` statement that only statements that cannot leave the literal come before: no `return`, `goto`, call that never returns (`panic`, `runtime.Goexit`, `os.Exit`, `log.Fatal*`) or Lock of it in them, outside nested literals, so an `if`, loop, `switch`, `select`, `go` or labeled statement that falls through, such as `if r := recover(); r != nil { log.Print(r) }`, comes before it (a block is a "sequence of declarations and statements", Go spec, Blocks; a `break` or `continue` label names an enclosing statement, Go spec, Break statements); a sure one registered while the lock is held after any other deferred closure is the pending unlock: that closure may skip its unlock or lock for itself first, Go spec, Defer statements; one registered while the lock is released is deferred twice; the flag idiom, `locked := true; defer func() { if locked { mu.Unlock() } }()`, then an unlock and a second section under `defer mu.Unlock()`, is no longer reported; the report of an unlock while its deferred unlock is pending still counts only `defer x.Unlock()`; known miss, no site in std or a module cache: a literal whose unlock is not top-level: in a nested `defer`, a bare block, an `if` init, or an `if` and its `else` that both unlock; or whose unlock comes after an early `return` that cannot run (telling it from the flag idiom's early return needs alias reasoning), and an unlock under an unlock-first literal registered after a flag literal (it would come back if the pending-unlock report counted closures); also a flag literal whose flag is never cleared, then a second deferred unlock (telling it from the flag idiom needs flag dataflow)); issue #137 (an unlock while its deferred `x.Unlock()` call is pending is reported past the end of the Lock's statement list too: a deferred call runs when the function returns, whichever block registered it (Go spec, Defer statements), so the path goes on to the function's exits through a `break`, a labeled `break`, the end of an `if` block, a `case` or a loop body, and is silent when a Lock again or a process exit comes first; a `defer x.Unlock()` registered while the lock is released, after its unlock, is reported, naming the defer; a Lock after a deferred unlock in its list (`defer x.Unlock()` or a deferred closure that calls it), with no Lock before it there, gets the full check with that defer pending from the start: it covers the exits after the Lock but not a path back to it (`for range xs { defer mu.Unlock(); mu.Lock() }` is held in the loop), a second sure deferred unlock is deferred twice, and an unlock while a pending `defer x.Unlock()` is reported; a Lock again past the end of the list that a path holds back to the Lock is reported as held there, not as the deferred unlock's double unlock: the Lock blocks, `sync.Mutex.Lock`: "If the lock is already in use, the calling goroutine blocks until the mutex is available"; remaining: the `sync.RWMutex` write lock keeps the wording "a lock that is not held", since a lock cannot yet tell `RWMutex.Lock` from `sync.Locker.Lock`) | tricorder `lockdefer` | ENFORCED | P5 |
| <a id="tr-logandreturn"></a>TR-logandreturn | reports an error that is logged and then returned in the same statement list | U#handle-errors-once, GB#logging-errors; samber/cc-skills-golang `error-handling ref :14`; D170; Phase 5 design §6.2 | tricorder `logandreturn` | ENFORCED | P5 |
| <a id="tr-mainexit"></a>TR-mainexit | reports a func main that exits more than once, or exits every cobra Execute error with the same code | U#exit-once; go-standards §6.3; D159; Phase 5 design §6.6 | tricorder `mainexit` | ENFORCED | P5 |
| <a id="tr-minmaxloop"></a>TR-minmaxloop | reports a loop that scans a slice for its largest or smallest element; use slices.Max or slices.Min | modern-go-guidelines Go 1.21; D132, D145; Phase 4 design §5.3 | tricorder `minmaxloop` | ENFORCED | P4 |
| <a id="tr-mustcall"></a>TR-mustcall | reports a Must* call or a constant regexp compile inside a function body, or a package-level Must* that reads files | GD#must-functions; go-standards §4.5, §5.4; Uber "Avoid init()"; D155, D156, D173, D178; Phase 5 design §6.5; D186; Phase 5a.1 addendum §4.1; Phase 7 D8 | tricorder `mustcall` | ENFORCED | P5 |
| <a id="tr-mutexfield"></a>TR-mutexfield | reports a named struct field of type *sync.Mutex or *sync.RWMutex; use a value mutex | U#zero-value-mutexes-are-valid; Phase 5 design §7.7 | tricorder `mutexfield` | ENFORCED | P5 |
| <a id="tr-namecase"></a>TR-namecase | reports a k-prefixed constant name and a DDoS, gRPC or iOS initialism in the wrong case | CRC#mixed-caps, GG#mixedcaps, GD#constant-names, CRC#initialisms, GD#initialisms; D165; Phase 5dg addendum §5.16 | tricorder `namecase` | ENFORCED | P5 |
| <a id="tr-namerepeat"></a>TR-namerepeat | reports a method name that repeats its receiver type and a variable name that repeats its basic type | GB#avoid-repetition, GD#repetitive-with-type; D164, D224; Phase 5dg addendum §5.18 | tricorder `namerepeat` | ENFORCED | P5 |
| <a id="tr-newval"></a>TR-newval | reports a variable declared only to take its address; use new(expr), &T{...} or new(T) | modern-go-guidelines Go 1.26; D143; design §6.7; Phase 4 design §7.3; EG#allocation_new, GB#vardeclzero (follow-up D2, D3); commit bf2c1f0 (no `new(T)` for a slice, map or chan `T`: `initstyle` reports it, and accepts `var x T; &x`) | tricorder `newval` | ENFORCED | P1 |
| <a id="tr-nocopy"></a>TR-nocopy | reports a copy of a value, such as a bytes.Buffer or strings.Builder, whose methods use a pointer receiver | CRC#copying, GD#copying; D182; Phase 5 design §7.4; Phase 7 E5, E6 | tricorder `nocopy` | ENFORCED | P5 |
| <a id="tr-nogoinctor"></a>TR-nogoinctor | reports a goroutine started in a library constructor or Build method | go-standards §13, §5.2; design §6.8; commit f858dac (`context.AfterFunc` in a constructor is reported even when `stop` is kept, since `stop` does not wait for `f`: GD#goroutine-lifetimes, U#dont-fire-and-forget-goroutines; owner decision 2026-11-30) | tricorder `nogoinctor` | ENFORCED | P1 |
| <a id="tr-nolintdupl"></a>TR-nolintdupl | reports a //nolint:dupl off the line before package, or whose reason names no twin file | go-standards §8.5 (twins by design); commit f858dac (the twin pattern from the nextdns v1.0.0 build: one `//nolint:dupl` on the line before `package`, naming the twin and its twin-lock test, or saying the shapes match by coincidence) | tricorder `nolintdupl` | ENFORCED | review adoptions (2026-11-29) |
| <a id="tr-omitzeronum"></a>TR-omitzeronum | reports a json omitempty tag on a bool or numeric field; use omitzero | modern-go-guidelines Go 1.24 | tricorder `omitzeronum` | ENFORCED | P7 |
| <a id="tr-oncefunc"></a>TR-oncefunc | reports a sync.Once that only guards one function; use sync.OnceFunc, OnceValue or OnceValues | modern-go-guidelines Go 1.21; D132, D139; Phase 4 design §6.2; Phase 7 D5 (reported when sync is shadowed, as modernize does) | tricorder `oncefunc` | ENFORCED | P4 |
| <a id="tr-optionstyle"></a>TR-optionstyle | reports an option constructor not named With…, taking a pointer to a non-struct, or taking no value | go-standards §5.1; D68, D121; Phase 3 design §8.1 | tricorder `optionstyle` | ENFORCED | P3 |
| <a id="tr-persistflag"></a>TR-persistflag | reports a persistent cobra flag other than json, verbose, config and log-format | go-standards §6, §7; D80; Phase 3 design §6.2 | tricorder `persistflag` | ENFORCED | P3 |
| <a id="tr-pkgdocfile"></a>TR-pkgdocfile | reports a package doc comment in a file other than doc.go | go-standards §11.2; D157, D222; Phase 5dg addendum §5.12 | tricorder `pkgdocfile` | ENFORCED | P5 |
| <a id="tr-printfname"></a>TR-printfname | reports a printf wrapper whose name does not end in f | U#naming-printf-style-functions; D169, D214; Phase 5dg addendum §5.22 | tricorder `printfname` | ENFORCED | P5 |
| <a id="tr-printfstyle"></a>TR-printfstyle | reports '%s' or "%s" in a printf call where %q fits, a constant format held in a variable, and a printf call with nothing to format | GD#use-q, U#format-strings-outside-printf, GD#logging; D153, D191; Phase 5c addendum §5.1 | tricorder `printfstyle` | ENFORCED | P5 |
| <a id="tr-ptrparam"></a>TR-ptrparam | reports a pointer-to-basic or pointer-to-interface-alias parameter that is only read as *p; take the value | U#pointers-to-interfaces, CRC#pass-values, GD#pass-values; D195; Phase 5c addendum §5.10 | tricorder `ptrparam` | ENFORCED | P5 |
| <a id="tr-ptrstringer"></a>TR-ptrstringer | reports a value printed with a String or Error method declared only on its pointer type, which fmt then skips; pass a pointer | Effective Go #printing; D200; Phase 5c addendum §5.2 | tricorder `ptrstringer` | ENFORCED | P5 |
| <a id="tr-rawstring"></a>TR-rawstring | reports a string literal that escapes only quotes or backslashes, and a constant joined from \n-terminated literals | U#use-raw-string-literals-to-avoid-escaping, GB#constant-strings; Phase 5dg addendum §5.8 | tricorder `rawstring` | ENFORCED | P5 |
| <a id="tr-recvname"></a>TR-recvname | reports a receiver named me and a one or two letter receiver that does not abbreviate its type | CRC#receiver-names, GD#receiver-names; D212; Phase 5dg addendum §5.17 | tricorder `recvname` | ENFORCED | P5 |
| <a id="tr-refrecv"></a>TR-refrecv | reports a pointer receiver on a map, chan or func type that no method reassigns | CRC#receiver-type, GD#receiver-type; Phase 5 design §7.6 | tricorder `refrecv` | ENFORCED | P5 |
| <a id="tr-reqboiler"></a>TR-reqboiler | reports a package where 3 or more functions each build and send an HTTP request inline | go-standards §15.1 (SDKs & Services: one request helper); commit f858dac (threshold 3; an unexported build-and-send function called from elsewhere in the package is the helper and is not counted, an exported one is API; probe 2026-11-30: nextdns-go reports 63 functions at `9ce209c^`, before it adopted the helper, and is silent from `9ce209c` on (`feat/v1-nextdns` silent), diyddns `internal/client/enroll` 3, cwd `internal/sources` 5, kiwix-operator silent) | tricorder `reqboiler` | ENFORCED | review adoptions (2026-11-29) |
| <a id="tr-resultname"></a>TR-resultname | reports a named result whose name repeats its type | CRC#named-result-parameters, GD#named-result-parameters; D219; Phase 5dg addendum §5.11 | tricorder `resultname` | ENFORCED | P5 |
| <a id="tr-reverseloop"></a>TR-reverseloop | reports a loop that reverses a slice one swap at a time; use slices.Reverse | modern-go-guidelines Go 1.21; D132, D146; Phase 4 design §5.4 | tricorder `reverseloop` | ENFORCED | P4 |
| <a id="tr-secretfield"></a>TR-secretfield | reports a Secret that bypasses redaction, and a secret-named plain config field | go-standards §15.2; D40, D60; Phase 3 design §5.5; home-ops review H3(b) (`env`, `envconfig`, `koanf` tags) | tricorder `secretfield` | ENFORCED | P3 |
| <a id="tr-sigchan"></a>TR-sigchan | reports a chan bool whose values are never read; use chan struct{}, close or a context.Context | Effective Go #channels; go-standards §13; Phase 5 design §7.5 | tricorder `sigchan` | ENFORCED | P5 |
| <a id="tr-sliceindex"></a>TR-sliceindex | reports a loop that returns the index of the first matching element, or -1; use slices.Index or slices.IndexFunc | modern-go-guidelines Go 1.21; D132, D146; Phase 4 design §5.2 | tricorder `sliceindex` | ENFORCED | P4 |
| <a id="tr-sortedkeys"></a>TR-sortedkeys | reports a loop that collects map keys or values; use slices.Collect or slices.Sorted with maps.Keys or maps.Values | modern-go-guidelines Go 1.23; D132, D140; Phase 4 design §6.3; Phase 7 D5 (reported when slices or maps is shadowed, as modernize does) | tricorder `sortedkeys` | ENFORCED | P4 |
| <a id="tr-sprintfbytes"></a>TR-sprintfbytes | suggests fmt.Appendf over []byte(fmt.Sprintf(...)) and append(b, fmt.Sprintf(...)...) | modern-go-guidelines Go 1.19; D7, D34, D141; design §6.10; Phase 4 design §7.1 | tricorder `sprintfbytes` | ENFORCED | P1 |
| <a id="tr-srvtimeout"></a>TR-srvtimeout | reports an http.Server literal that does not set all four timeouts, or sets one to zero or less | go-standards §13.1; D83; Phase 3 design §5.4 | tricorder `srvtimeout` | ENFORCED | P3 |
| <a id="tr-strenum"></a>TR-strenum | reports an exported function whose string parameter is compared with fixed strings | go-standards §4.1 | tricorder `strenum` | ENFORCED | P7 |
| <a id="tr-strenumcodec"></a>TR-strenumcodec | reports a string enum that declares MarshalJSON, UnmarshalJSON or a MarshalText without UnmarshalText | go-standards §4.3; D71, D92; Phase 3 design §5.3; issue #150 (MarshalText beside UnmarshalText is not reported: flag.TextVar takes its default as an encoding.TextMarshaler) | tricorder `strenumcodec` | ENFORCED | P3 |
| <a id="tr-subtestname"></a>TR-subtestname | reports a t.Run or b.Run subtest name with a space, a slash or a non-printing character | GD#subtest-names, TC#choose-human-readable-subtest-names; D167, D228; Phase 5dg addendum §5.1; commit a03a82e (spaces-only fix, the one exception to D154) | tricorder `subtestname` | ENFORCED | P5 |
| <a id="tr-tablerow"></a>TR-tablerow | reports a table-driven test that identifies its rows by index or calls a func-typed row field | TC#identify-the-input, GD#identifying-the-row, U#test-tables, GD#table-driven-tests, TC#table-driven-tests-vs-multiple-test-functions; D168, D223; Phase 5dg addendum §5.2 | tricorder `tablerow` | ENFORCED | P5 |
| <a id="tr-testdouble"></a>TR-testdouble | reports an exported fake, mock, stub, spy or dummy type in a production package; move it to a test package or a _test.go file | GD#interfaces, GB#test-double-and-helper-packages; D153, D196; Phase 5c addendum §5.8 | tricorder `testdouble` | ENFORCED | P5 |
| <a id="tr-testifymix"></a>TR-testifymix | reports a stdlib assertion in a test file that imports testify's assert or require | go-standards §8.2; Phase 3 design §7.2 | tricorder `testifymix` | ENFORCED | P3 |
| <a id="tr-testpanic"></a>TR-testpanic | reports a panic in a test file outside functions that recover it | U#dont-panic; go-standards §8.1; D63, D88, D111; Phase 3 design §7.6; home-ops review 2026-11-28 §5 (forcetypeassert kept in tests for the same reason) | tricorder `testpanic` | ENFORCED | P3 |
| <a id="tr-testrelpath"></a>TR-testrelpath | reports a test that writes to a constant relative path outside testdata instead of a t.TempDir() directory | go-standards §8.1; Phase 3 design §7.3 | tricorder `testrelpath` | ENFORCED | P3 |
| <a id="tr-timeunit"></a>TR-timeunit | reports an integer or float with no unit in its name that is scaled into a time.Duration or passed to time.Unix | U#use-time-to-handle-time; D153, D193; Phase 5c addendum §5.7 | tricorder `timeunit` | ENFORCED | P5 |
| <a id="tr-tlsfloor"></a>TR-tlsfloor | reports a tls.Config whose MinVersion is missing or below TLS 1.3 | go-standards §15.1; D22; design §6.5; home-ops review 2026-11-28 §5 (a TLS 1.2 floor not taken) | tricorder `tlsfloor` | ENFORCED | P1 |
| <a id="tr-txrollback"></a>TR-txrollback | reports a transaction from Begin that an exit leaves neither committed nor rolled back | go-standards §10.4 (Databases); `database/sql` Tx doc; `database/sql` DB doc ("Once [DB.Begin] is called, the returned [Tx] is bound to a single connection. Once [Tx.Commit] or [Tx.Rollback] is called on the transaction, that transaction's connection is returned to [DB]'s idle connection pool"); samber/cc-skills-golang `golang-database SKILL.md:45`; commit a03a82e (owner decision 2026-11-29: structural Begin* scope); commit bf2c1f0 (testify's error-asserting family skips a discarded tx in a test; a tx assigned with `=` is checked when it is a local declared without a value earlier in its list and assigned nowhere else; `go tx.Commit()` stays reported: it can run after the function returns); commit f858dac (lockdefer's release scan, shared in `stmtident.Held`: a goto to a later label that ends tx, a defer in a bare block, a labeled switch and a goto loop release it); issue #14 (lockdefer's loop rule after issue #15, shared in `stmtident.LeavingDefer`: in a loop a deferred Rollback or Commit ends tx only where every path after it leaves every loop around Begin (a return, a call that never returns such as `t.Fatal` or `os.Exit`, or a break of the outermost loop), and otherwise covers only an exit after it that leaves every loop when taken: a return, panic, `runtime.Goexit` or test stop (a `require.NoError` that stops runs the deferred Rollback), or such a break; tx is open at a continue, a break of an inner loop, a `require.NoError` last (it returns when it holds) or the end of the iteration after it; a block that ends in a return is not reported at its end; a Commit or Rollback called in the iteration still ends it; a deferred closure before an `=` Begin that ends tx covers the exits after it; a direct `defer tx.Rollback()` before Begin binds a nil tx (Go spec, "Defer statements")); issue #13 (the release scan shared with lockdefer in `stmtident.Held` resolves a goto out of a bare block to a label of a list around it, as lockdefer counts it); issue #85 (path questions answered by lockdefer's dataflow over the function's `golang.org/x/tools/go/cfg` control-flow graph instead of AST shape matching, which removes the #83 scope-out for a function with a goto and #14's known false reports in a loop (a deferred end in every branch, in a bare block or labeled, then a return; a block after the deferred end ending in a switch, an if/else or a panic): a labeled Begin is checked; a deferred end in a goto loop, as in a for or range loop, leaves tx open at a path back to Begin (`GotoRetry`); a deferred closure before an `=` Begin covers Begin's tx on the paths that register it, and a direct Commit or Rollback before such a Begin ends the path (it panics on the nil tx); the error check's else is checked; a Commit in a case expression ends tx. Remaining: the "Not checked" list of the Doc; a user function that never returns is not known to end a path) | tricorder `txrollback` | ENFORCED | review adoptions (2026-11-29) |
| <a id="tr-typealias"></a>TR-typealias | reports a type alias of a predeclared type, a type literal other than a pointer, or a type of this package | GD#type-aliases; D194; Phase 5c addendum §5.9 | tricorder `typealias` | ENFORCED | P5 |
| <a id="tr-typednilerr"></a>TR-typednilerr | reports a concrete error value that may be nil converted to error, and an exported function that returns a concrete error type | GD#returning-errors; samber/cc-skills-golang `safety SKILL.md:12; common-go-bugs.md:67`; D153, D154, D169; Phase 5 design §6.1 | tricorder `typednilerr` | ENFORCED | P5 |
| <a id="tr-versionvars"></a>TR-versionvars | reports a main package that does not declare the version, commit and date variables | go-standards §9.2; D70, D76, D81, D123, D124; Phase 3 design §8.3 | tricorder `versionvars` | ENFORCED | P3 |
| <a id="tr-xtestfunc"></a>TR-xtestfunc | reports a Test, Benchmark or Fuzz function in an external test package | go-standards §8.1; home-ops review 2026-11-28 §5 (black-box `_test` packages by default not taken) | tricorder `xtestfunc` | ENFORCED | P7 |
| <a id="tr-yodaconst"></a>TR-yodaconst | reports a named constant on the left of an equality comparison with a non-constant | GD#conditionals-and-loops; D216; Phase 5dg addendum §5.9 | tricorder `yodaconst` | ENFORCED | P5 |

<!-- END GENERATED: tr-table -->

## tricorder-module rules

`tricorder module` loads the whole Go module, test variants included, and runs the rules a
one-package analyzer cannot judge. It sees only the files the build configuration selects
(`--tags`, GOOS/GOARCH), so a use in an excluded file is invisible: pass the repo's
`run.build-tags`. This table is generated from `modrules.All()` like the analyzer one, so
`go test -run TestRulesTableIsCurrent ./internal/repo -update` refreshes it.

<!-- BEGIN GENERATED: tm-table -->

| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tm-cmdlayout"></a>TM-cmdlayout | reports a released binary's main package that is not at cmd/<binary>/ with func main in main.go | go-standards §2, §6; follow-up A2 | tricorder-module `cmdlayout` | ENFORCED | P7 |
| <a id="tm-examplelayout"></a>TM-examplelayout | reports an example under examples/ that is not package main in the main module with a README | go-standards §2, §11.4; D24; follow-up A3 | tricorder-module `examplelayout` | ENFORCED | P7 |
| <a id="tm-geninst"></a>TM-geninst | reports a generic declaration that the module instantiates with one type list only | GD#generics; D244; Phase 6 design §5.4 | tricorder-module `geninst` | ENFORCED | P6 |
| <a id="tm-ifaceowner"></a>TM-ifaceowner | reports an exported interface declared beside its implementations that its package only returns | personal Go standards §12, CRC#interfaces; D242 | tricorder-module `ifaceowner` | ENFORCED | P7 |
| <a id="tm-localiface"></a>TM-localiface | reports an exported interface that only its own package uses | GD#interfaces, GB#interface-ownership-and-visibility; D241, D242; Phase 6 design §5.2 | tricorder-module `localiface` | ENFORCED | P6 |
| <a id="tm-modalias"></a>TM-modalias | reports an import path that different packages of the module rename differently | GD#import-renaming, GD#package-names; D243, D252; Phase 6 design §5.3 | tricorder-module `modalias` | ENFORCED | P6 |
| <a id="tm-onemock"></a>TM-onemock | reports every import of a mock library in a module that imports two or more distinct mock libraries | personal Go standards §8.4 | tricorder-module `onemock` | ENFORCED | P7 |
| <a id="tm-pkgdir"></a>TM-pkgdir | reports a package whose path in the module has a generic pkg element | go-standards §2; follow-up A1; home-ops review 2026-11-28 §5 (`pkg/` for an SDK not taken) | tricorder-module `pkgdir` | ENFORCED | P7 |
| <a id="tm-pkgname"></a>TM-pkgname | reports a package of the module whose importers declare variables with its name | GB#shadowing, GD#package-names; D206; follow-up C1 | tricorder-module `pkgname` | ENFORCED | P7 |
| <a id="tm-singleimpl"></a>TM-singleimpl | reports an exported interface that has exactly one implementation in the module | personal Go standards §12; D240, D242; Phase 6 design §5.1 | tricorder-module `singleimpl` | ENFORCED | P6 |

<!-- END GENERATED: tm-table -->

## go-standards and modern-Go rules

Rules from go-standards and from modern-go-guidelines, mapped to existing linters in
`docs/research/coverage.md`. A modern-Go row's Source names the Go version that introduced the
idiom; tricorder's idiom rules report only in files whose Go version has it.

| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| GS-1 | No local `replace` | go-standards §3 | gomoddirectives `replace-local:false` | ENFORCED | P1 (baseline) |
| GS-2 | Package names: no underscores | go-standards §3 | revive `package-naming` | ENFORCED | P1 (baseline) |
| GS-3 | Package name carries the prefix (no stutter) | go-standards §3 | revive `exported` | ENFORCED | P1 (baseline) |
| GS-4 | Named types instead of `string` params | go-standards §4.1 | tricorder `strenum` | ENFORCED | P7 |
| GS-5 | iota enum implements Stringer | go-standards §4.2 | tricorder `enumstringer` | ENFORCED | P1 |
| GS-6 | Exported iota enum implements `encoding.TextMarshaler`/`TextUnmarshaler` (its name in every encoding) | go-standards §4.2 | tricorder `enumtext` — missing: unexported enums (their serialization is not visible) | PARTIAL | — |
| GS-7 | Grouped const block, type on first entry | go-standards §4.2/4.3 | iotamixing; staticcheck SA9004; tricorder `enumgroup` (iota blocks; which string constants are related is not static) | ENFORCED | P7 |
| GS-8 | String enum: no custom `MarshalJSON`/`UnmarshalJSON`; `UnmarshalText` only to validate; `MarshalText` only beside `UnmarshalText` | go-standards §4.3 | tricorder `strenumcodec` | ENFORCED | P3 |
| GS-9 | Enum switches are exhaustive (supports §1) | go-standards §4 | exhaustive | ENFORCED | P1 (baseline) |
| GS-10 | Wrap errors with `%w` | go-standards §4.4 | errorlint `errorf` | ENFORCED | P1 (baseline) |
| GS-11 | No `==` or type assertions on errors | go-standards §4.4 | errorlint `comparison`/`asserts` | ENFORCED | P1 (baseline) |
| GS-12 | Sentinels named `ErrFoo`; error types named `XxxError` | go-standards §4.4 | errname, revive `error-naming`, ST1012 | ENFORCED | P1 (baseline) |
| GS-13 | Actionable error messages | go-standards §4.4 | revive `error-strings`/ST1005 (format only) — missing: whether a message is actionable (not static: it is judgement) | PARTIAL | — |
| GS-14 | Options named `WithFoo`, never `SetFoo` | go-standards §5.1 | tricorder `optionstyle` | ENFORCED | P3 |
| GS-15 | Options take values, not pointers | go-standards §5.1 | tricorder `optionstyle` | ENFORCED | P3 |
| GS-16 | Builder chains ≤ ~6 calls | go-standards §5.2 | tricorder `chainlen` | ENFORCED | P7 |
| GS-17 | No reflection-driven config | go-standards §5.4 | depguard bans `reflect`, `kelseyhightower/envconfig`, `caarlos0/env` and both `mapstructure` modules outside tests and `cmd/`; `cli-config-in-cmd-only` bans viper (SR-13) | ENFORCED | P7 |
| GS-18 | No global singletons | go-standards §5.4, GB#global-state | gochecknoglobals (it accepts `version`, and `commit` and `date` in any package: D76, D129; a `Must*` initializer by a baseline `source:` exclusion: D6), gochecknoinits | ENFORCED | P1 (baseline) |
| GS-19 | `newXxxCmd()`, no global `var cmd` | go-standards §6 | tricorder `cobravar` | ENFORCED | P3 |
| GS-20 | `Flags()` rather than `PersistentFlags()` | go-standards §6 | tricorder `persistflag` (replaces the forbidigo pattern) — missing: persistent flag sets passed to helpers or stored in fields (not decidable per function) | PARTIAL | — |
| GS-21 | Kebab-case long flags, 1-char short flags | go-standards §6 | tricorder `flagname` | ENFORCED | P3 |
| GS-22 | `RunE`, never `Run` | go-standards §6 | tricorder `cobrarune` | ENFORCED | P1 |
| GS-23 | Cobra `Short`/`Long`/`Example` format | go-standards §6.2 | tricorder `cobrahelp` — missing: Title Case inside `Short` (not decidable) | PARTIAL | — |
| GS-24 | `--json` mode, 2-space indent, `message` field | go-standards §6.1 | — | NOT-STATIC | — |
| GS-25 | No logrus/zerolog/echo/gin/mattn-sqlite/yaml.v*/`go.yaml.in/yaml/v2`/`go.yaml.in/yaml/v3`/goccy go-yaml/cockroachdb errors/gomock; one YAML library, `go.yaml.in/yaml/v4`, except `sigs.k8s.io/yaml` for Kubernetes types (a scope the standard carries; depguard allows the import) | go-standards §7, 9.3, 10; home-ops review 2026-11-28 §4 item 4 (H4); commit a03a82e; the owner (2026-11-29; 2026-12-09, #154) | depguard deny list (e2e `TestBaselineBansYAMLAndErrorsLibraries`) | ENFORCED | P1 (baseline) |
| GS-26 | No package-level loggers | go-standards §7; home-ops review 2026-11-28 §5 (the org's global logger not taken) | sloglint `no-global:all`, gochecknoglobals | ENFORCED | P1 (baseline) |
| GS-27 | Library code doesn't log at Info or above | go-standards §7 | tricorder `libloglevel` (`Log`/`LogAttrs` at a constant level ≥ Info, and `Info`/`Warn`/`Error` by name, outside package `main` and `cmd/`, and `internal/` with the `application` setting; D7 moved forbidigo's two slog patterns here) | ENFORCED | P5 |
| GS-28 | `*_integration_test.go` has `//go:build integration` | go-standards §8.1 | tricorder `integtag` | ENFORCED | P3 |
| GS-29 | `t.TempDir`; never write to the repo from tests | go-standards §8.1 | usetesting (MkdirTemp, CreateTemp, Chdir); tricorder `testrelpath` — missing: computed relative paths (concatenations and other non-constant forms), the `os` writers it does not list (`os.Link`, `os.Truncate`, `os.Chmod`, `os.Chtimes`), `ioutil.WriteFile`, and a write before `t.Chdir` in the same function | PARTIAL | — |
| GS-30 | Test file next to code, same package | go-standards §8.1 | tricorder `xtestfunc` (a test-only package in another directory, such as `tests/`, is not next to the code: not counted, not reported) | ENFORCED | P7 |
| GS-31 | Don't mix testify and stdlib asserts in one file | go-standards §8.2 | tricorder `testifymix` | ENFORCED | P3 |
| GS-32 | Fakes over mock libraries; one mock library | go-standards §8.4 | depguard (denies `github.com/golang/mock` and `go.uber.org/mock`); tricorder-module `onemock` (one mock library per module) — missing: whether a fake would do instead of a mock library is judgement (not static) | PARTIAL | — |
| GS-33 | `//nolint` must name a linter and explain why | go-standards §8.5, 15 | nolintlint `require-explanation`/`require-specific` | ENFORCED | P1 (baseline) |
| GS-34 | goleak in packages that start goroutines | go-standards §8.6 | goleak runs at test time; external test packages make it undecidable per package (D64) | NOT-STATIC | — |
| GS-35 | `version`/`commit`/`date` vars in main | go-standards §9.2 | tricorder `versionvars` | ENFORCED | P3 |
| GS-36 | No cgo (`import "C"`) | go-standards §9.3; follow-up A10 | `.taskfiles/go.yml` `cgo:check`: `CGO_ENABLED=1 go list -deps` for linux and darwin, any non-standard package with cgo files, the module's or a dependency's, outside the per-repo `CGO_ALLOW` list (each entry with its `# why`); `go list -f '{{.CgoFiles}}'` alone misses cgo under `CGO_ENABLED=0`, in other-GOOS files and in dependencies | NOT-STATIC | taskfile `cgo:check` |
| GS-37 | Every exported symbol has a doc comment | go-standards §11.2 | revive `exported`, godoclint `require-doc` | ENFORCED | P1 (baseline) |
| GS-38 | Doc comment starts with the name | go-standards §11.2 | revive, ST1020/ST1021, godoclint `start-with-name` | ENFORCED | P1 (baseline) |
| GS-39 | Package doc exists (in `doc.go`) | go-standards §11.2 | godoclint `require-pkg-doc` and `single-pkg-doc`, revive `package-comments`, tricorder `pkgdocfile` | ENFORCED | P5 |
| GS-40 | Interfaces defined where they're used | go-standards §12 | iface `unused`/`opaque`; tricorder-module `ifaceowner` (an interface declared beside its implementations and only returned) — missing: an interface the producing package also takes as a parameter, or one implemented across packages, is a judgement about who the consumer is (not static) | PARTIAL | — |
| GS-41 | ≤ 5 methods per interface | go-standards §12 | interfacebloat `max:5` | ENFORCED | P1 (baseline) |
| GS-42 | Accept interfaces, return structs | go-standards §12 | ireturn | ENFORCED | P1 (baseline) |
| GS-43 | No exported interface with a single implementation in the module | go-standards §12 | tricorder-module `singleimpl` | ENFORCED | P6 |
| GS-44 | ctx is the first parameter | go-standards §13 | revive `context-as-argument` | ENFORCED | P1 (baseline) |
| GS-45 | ctx parameter is named `ctx` | go-standards §13 | tricorder `ctxname` | ENFORCED | P1 |
| GS-46 | No context stored in a struct | go-standards §13 | containedctx | ENFORCED | P1 (baseline) |
| GS-47 | Pass ctx down; respect cancellation | go-standards §13 | contextcheck, noctx, fatcontext — missing: `ctx.Err()` in long-running loops (not static: which loops are long-running is judgement, and `ctx.Err()` placement stays a review item) | PARTIAL | — |
| GS-48 | `context.Value` not used for parameters | go-standards §13 | revive `context-keys-type`/SA1029 (key type only) — missing: whether a context value is a parameter or a cross-cutting concern (not static) | PARTIAL | — |
| GS-49 | Every goroutine can be shut down | go-standards §13 | tricorder `golife`, `nogoinctor`; runtime goleak (§8.6) | ENFORCED | P5 |
| GS-50 | Channel direction in signatures | go-standards §13 | tricorder `chandir` | ENFORCED | P1 |
| GS-51 | No goroutines in `New*` constructors | go-standards §13 | tricorder `nogoinctor` | ENFORCED | P1 |
| GS-52 | Server timeouts / graceful shutdown | go-standards §13.1 | gosec G112/G114; tricorder `srvtimeout` (the graceful-shutdown sequence is not statically checkable: noted, not counted) | ENFORCED | P3 |
| GS-53 | `slog.*Context` wherever ctx is in scope | go-standards §14.2 | sloglint `context: scope` | ENFORCED | P1 (baseline) |
| GS-54 | No hard-coded secrets | go-standards §15 | gosec G101 with `ignore_entropy` and a name `pattern` that ends in a secret word, so `var Password = "..."` reports; an exclusion drops a line whose every string literal is empty (`== ""`, `:= ""`, `Password: ""`) — missing: secrets in non-Go config files (not static in a Go linter), names that do not end in a secret word (`Pass`, `Pw`), and a secret on a later line of a multi-line literal whose first line holds only empty strings | PARTIAL | — |
| GS-55 | TLS for all network traffic | go-standards §15 | gosec G402, revive `unsecure-url-scheme`, forbidigo `http.ListenAndServe`, `http.Serve`, `http.Server.ListenAndServe`, `http.Server.Serve` (`ServeTLS` stays legal), `grpc.WithInsecure`, `insecure.NewCredentials` (an opt-out is `//nolint:forbidigo` with a reason) — missing: raw `net.Listen` (whether TLS wraps it is not static) and `ListenAndServe` or `Serve` promoted through an embedded `*http.Server` (forbidigo names the outer type) | PARTIAL | — |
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
| GS-68 | `clear` | modern-go-guidelines Go 1.21 | tricorder `clearloop` (maps, slices, and arrays and pointers to arrays as `clear(a[:])`) — missing: maps with NaN-capable keys: `clear` also removes NaN keys (declined, D144) | PARTIAL | — |
| GS-69 | `slices.Contains` | modern-go-guidelines Go 1.21 | slicescontains | ENFORCED | P1 (baseline) |
| GS-70 | `slices.Index` / `IndexFunc` | modern-go-guidelines Go 1.21 | tricorder `sliceindex` | ENFORCED | P4 |
| GS-71 | `slices.Sort` / `SortFunc` | modern-go-guidelines Go 1.21 | slicessort (basic types), revive `use-slices-sort` (custom sorts) | ENFORCED | P1 (baseline) |
| GS-72 | `slices.Max`/`Min` loops, `slices.Reverse` | modern-go-guidelines Go 1.21 | tricorder `minmaxloop`, `reverseloop` — missing: float Max/Min loops (declined, D145: NaN makes the loop and `slices.Max` disagree) | PARTIAL | — |
| GS-73 | `maps.Copy` / `maps.Clone` | modern-go-guidelines Go 1.21 | mapsloop | ENFORCED | P1 (baseline) |
| GS-74 | `maps.DeleteFunc`, `sync.OnceFunc`/`OnceValue` | modern-go-guidelines Go 1.21 | tricorder `deletefunc`, `oncefunc` — missing: `sync.Once` struct fields (declined, D139: the rewrite breaks zero-value structs) | PARTIAL | — |
| GS-75 | Range over int | modern-go-guidelines Go 1.22 | rangeint | ENFORCED | P1 (baseline) |
| GS-76 | Loop-variable copy | modern-go-guidelines Go 1.22 | modernize `forvar` (copyloopvar is not enabled) | ENFORCED | P1 (baseline) |
| GS-77 | `cmp.Or` | modern-go-guidelines Go 1.22 | tricorder `cmpor` — missing: package-level and pointer-reached variables (declined, D138: `cmp.Or` writes unconditionally) | PARTIAL | — |
| GS-78 | `reflect.TypeFor` | modern-go-guidelines Go 1.22 | reflecttypefor | ENFORCED | P1 (baseline) |
| GS-79 | `slices.Collect(maps.Keys)` / `slices.Sorted` | modern-go-guidelines Go 1.23 | tricorder `sortedkeys` — missing: `[]K{}` seeds (declined, D140: not nil-preserving) | PARTIAL | — |
| GS-80 | `time.Tick` allowed | modern-go-guidelines Go 1.23 | SA1015 only fires below Go 1.23 | ENFORCED | P1 (baseline) |
| GS-81 | `t.Context()` | modern-go-guidelines Go 1.24 | testingcontext, usetesting | ENFORCED | P1 (baseline) |
| GS-82 | `omitzero` | modern-go-guidelines Go 1.24 | modernize omitzero (time.Time and struct fields); tricorder `omitzeronum` (bool and numeric fields) | ENFORCED | P7 |
| GS-83 | `b.Loop()` | modern-go-guidelines Go 1.24 | tricorder `benchloop` (the three `b.N` loop forms; `b.N` after the loop is allowed unless it bounds another loop) — missing: loops that call `StopTimer`/`StartTimer`/`ResetTimer` (declined, Phase 1 D7, golang/go#74967), and benchmarks that use `b.N` before the loop (declined, D142: setup sized by `b.N` changes meaning under `b.Loop`) | PARTIAL | — |
| GS-84 | `SplitSeq` / `FieldsSeq` | modern-go-guidelines Go 1.24 | stringsseq | ENFORCED | P1 (baseline) |
| GS-85 | `wg.Go` | modern-go-guidelines Go 1.25 | waitgroupgo, revive `use-waitgroup-go`; revive `forbidden-call-in-wg-go` (no `panic` or `wg.Done` in the function, as `WaitGroup.Go`'s doc requires; a WaitGroup variable named `wg` only) | ENFORCED | P1 (baseline) |
| GS-86 | `new(expr)` | modern-go-guidelines Go 1.26 | tricorder `newval` (constant initializers at any distance; non-constant initializers whose `&x` is in the next statement, D143; composite-literal initializers as `&T{…}` and `var x T; &x` as `new(T)`, follow-up D2, except for a slice, map or chan `T`, commit bf2c1f0); modernize `newexpr` (`func f(x T) *T { return &x }` helpers only) | ENFORCED | P7 |
| GS-87 | `errors.AsType` | modern-go-guidelines Go 1.26 | errorsastype | ENFORCED | P1 (baseline) |
| GS-88 | `strings.CutLast` | modern-go-guidelines Go 1.27 | modernize `stringscut` (x/tools v0.50.0 via golangci-lint v2.14.0) | ENFORCED | P1 |
| GS-89 | Exported functions, methods and struct fields take, return and hold no unexported interface (supports §1) | go-standards §1, §12 | iface `unexported` (parameters and results; `_test.go` excluded), revive `unexported-return` (results), tricorder `fieldiface` (exported fields of exported structs; generated and `_test.go` excluded) | ENFORCED | v1.0.0 |
| GS-90 | No generic `pkg/` directory: library code in named domain packages | go-standards §2 | tricorder-module `pkgdir` (a `pkg` element at any depth below the module path) | ENFORCED | P7 |
| GS-91 | Each released binary at `cmd/<binary>/`, with `func main` in `main.go` | go-standards §2, §6 | tricorder-module `cmdlayout` (main packages outside `examples/`, `tools/`, `hack/` and `internal/`, the `versionvars` exemption) | ENFORCED | P7 |
| GS-92 | `examples/<name>/` is `package main` inside the main module (no nested `go.mod`) with a README | go-standards §2, §11.4; D24 | tricorder-module `examplelayout`; compiling is `go test ./...` | ENFORCED | P7 |
| GS-93 | Lowercase `taskfile.yml` plus `.taskfiles/`, with `ci`, `lint`, `test` and `build` tasks | go-standards §2; D11; follow-up A4 | `.taskfiles/repo.yml` `taskfile:check`: the file names from `git ls-files` (a case-insensitive file system finds `Taskfile.yml` as `taskfile.yml`), none of Task's other seven names, `.taskfiles/repo.yml` and, with a `go.mod`, `.taskfiles/go.yml`, and the four tasks in `task --list-all` | NOT-STATIC | taskfile `taskfile:check` |
| GS-94 | `.golangci.yml` at the repo root | go-standards §8.5; follow-up A5 | `.taskfiles/go.yml` `lint`, `fmt` and `fmt:check` pass `-c .golangci.yml`: without it golangci-lint falls back to its defaults and passes; with it a missing file exits 3 | NOT-STATIC | taskfile `lint` (`-c`) |
| GS-95 | README has the §11.1 sections that apply, in order: What It Does, Features, Quick Start, How It Works, Documentation, Credits, License, and no others | go-standards §11.1, Appendix H (the README standard, which wins on README layout); follow-up A6 (the owner's answer, 2026-11-09); issue #23 | `.taskfiles/repo.yml` `readme:check`: markdownlint MD043 alone on `README.md`, lenient: headings match case-insensitively, other sections may sit between the required ones, and `## Credits` is not required; `TestReadmeSectionsAgree` keeps its list in §11.1's order — missing: what each section says, and "no other `##` sections" (judgement, not static) | NOT-STATIC | taskfile `readme:check` |
| GS-96 | No committed `vendor/` directory | go-standards §10; follow-up A7 | `.taskfiles/go.yml` `vendor:check`: `git ls-files` at each tracked `go.mod` outside `testdata/`, in any letter case (cmd/go `os.Stat`s `<modroot>/vendor`, so APFS uses a `Vendor/`; commit 05f4881; the `.gitignore` entry does not stop `git add -f`) | NOT-STATIC | taskfile `vendor:check` |
| GS-97 | `go.mod` and `go.sum` are tidy | go-standards §10; Go modules docs; follow-up A8 | `.taskfiles/go.yml` `tidy:check` runs `go mod tidy -diff`, which exits non-zero on any change (a bare `go mod tidy` would rewrite the files) | NOT-STATIC | taskfile `tidy:check` |
| GS-98 | No known vulnerability in the dependencies | go-standards §15; Go security best practices; follow-up A9; home-ops review 2026-11-28 §5 (a daily job instead of a gate not taken) | `.taskfiles/go.yml` `vuln` runs `govulncheck ./...` in text mode: with `-json`, `-format sarif` or `-format openvex` govulncheck exits 0 even when it finds vulnerabilities | NOT-STATIC | taskfile `vuln` |
| GS-99 | Every binary cross-compiles to linux and darwin, amd64 and arm64 | go-standards §9.4; follow-up A11 | `.taskfiles/go.yml` `cross:check`: `CGO_ENABLED=0 go build ./...` per target (a cgo need that shows only at run time is GS-36's) | NOT-STATIC | taskfile `cross:check` |
| GS-100 | Fuzz corpora under `testdata/fuzz/` are committed | go-standards §8.6; follow-up A12 | `.taskfiles/go.yml` `fuzz:check`: no fuzz test's `testdata/fuzz/<FuzzXxx>` is git-ignored, and no corpus file is left untracked (the directory exists only after a fuzz failure, so it is not required) — missing: "parsers get a Fuzz test" (judgement, not static) | NOT-STATIC | taskfile `fuzz:check` |
| GS-101 | Module cache unmodified since download | go-standards §10; samber review 2026-11-28 §4 item 3 (SR-16 text) | `.taskfiles/go.yml` `verify:check` runs `go mod verify`, which fails with "dir has been modified" on an edited module-cache copy | NOT-STATIC | taskfile `verify:check` |
| GS-102 | A goroutine's error reaches the caller (`errgroup`), not a log and a cancel before `return nil` after `wg.Wait()` | go-standards §13; home-ops review 2026-11-28 proposal 10; commit f858dac (fleet probe 2026-11-29: the narrow `wg.Go` log-and-cancel shape 0 times, under its "more than twice" bar) | — (go-standards text; reviewers) | DECLINED | — |
| GS-103 | A module's packages depend one way: no package imports a layer above its own | go-standards §2; home-ops review 2026-11-28 proposal 6; issue #4 | depguard, by `files:`-scoped rules a repo writes from the commented `layer-core` and `layer-engine` example in `config/golangci.yml`, one per layer (e2e `TestLayeringExample` runs the example) — missing: a module without such rules (the baseline cannot know a module's layers), and one declared layer order checked module-wide (issue #89) | PARTIAL | unscheduled |
| GS-104 | Every `uses:` of an action or of another repository's reusable workflow is pinned to a full-length commit SHA with a `# vX.Y.Z` comment; local `./` refs are exempt | go-standards §9.5; issue #6 | `.taskfiles/repo.yml` `actions` runs zizmor: `unpinned-uses` fails a tag or branch ref, and `ref-version-mismatch` (online, so in CI, which passes `ZIZMOR_GITHUB_TOKEN`) a comment that disagrees with the SHA; Renovate `helpers:pinGitHubActionDigestsToSemver` keeps both current — missing: a SHA with no comment (zizmor reports it only under its pedantic persona) | NOT-STATIC | taskfile `actions` |
| GS-105 | Workflows are audited with zizmor in `task ci`; every ignore in `.github/zizmor.yml` gives its reason | go-standards §9.5; issue #6 | `.taskfiles/repo.yml` `actions` runs `zizmor .github` when `.github/workflows`, `.github/actions` or `.github/zizmor.yml` changed since `BASE_REF` — missing: an ignore's reason (review) | NOT-STATIC | taskfile `actions` |
| GS-106 | No attestation manifests in the image index: `provenance: false` and `sbom: false` on `docker/build-push-action`; the SBOM and provenance are required as signed attestations outside it | go-standards §9.5; issue #6 | — (go-standards §9.5 text; a service repo's own ci-build.yml) | NOT-STATIC | — |
| GS-107 | An SBOM for every pushed image, per platform, from syft (`anchore/sbom-action`, SPDX JSON), attached as a signed attestation to each platform manifest digest with `actions/attest` (on Forgejo or Crow CI, `cosign attest --key`); required | go-standards §9.5; issue #6 | — (go-standards §9.5 text; a service repo's own ci-build.yml) | NOT-STATIC | — |
| GS-108 | SLSA build provenance for every pushed image, from `actions/attest`, not `actions/attest-build-provenance` (on Forgejo or Crow CI, `cosign attest --key`); required | go-standards §9.5; issue #6 | — (go-standards §9.5 text; a service repo's own ci-build.yml) | NOT-STATIC | — |
| GS-109 | A cosign signature on the image's index digest, keyless on GitHub; recommended, not required (jacaudi's ruling of 2026-12-12) | go-standards §9.5; issue #6 | — (go-standards §9.5 text; a service repo's own ci-build.yml) | NOT-STATIC | — |
| GS-110 | How to verify that main's run of the build workflow built an image, and signed it where it signs: its provenance and any signature on the index digest, and its SBOM on each platform manifest digest (`gh attestation verify --repo`, `cosign verify`, which needs cosign 2.6.3 or newer, v3 included; on 2.6.0–2.6.2 `--new-bundle-format` works around it) | go-standards §9.5; issue #6 | — (go-standards §9.5 text; a service repo's own ci-build.yml) | NOT-STATIC | — |
| GS-111 | A PR that changes code a benchmark measures shows `benchstat` base against branch; a significant allocs/op increase, or a sec/op slowdown over 5% on a hot path, needs a written justification | go-standards §8.7; home-ops review 2026-11-28 proposal 7; issue #5 | `.taskfiles/go.yml` `bench:compare`: `BASE` (default the branch point, `git merge-base origin/main HEAD`, as a `git archive`) and the working tree run in turn, `COUNT` times each (default 10), then `benchstat`; `bench` runs every benchmark once; neither is in `task ci` (benchmarks need a quiet machine) — missing: whether a slowdown is justified (judgement, not static) | NOT-STATIC | taskfile `bench:compare` |
| GS-112 | Every commit subject is `type(scope): subject` with a non-blank scope: PR titles, squash subjects, branch commits and bot commits (Renovate `deps(<manager>):`, or `deps(<datasource>):` for its custom regex manager, release-please `chore(release): release <version>`); jacaudi's rule on top of Conventional Commits 1.0.0, where the scope is optional | go-standards §9.6; issue #112 | `.taskfiles/repo.yml` `commits:check` and `commits:check-message` run `scripts/commits/check.ts` (CI `commits` job on every push; `task ci` runs only its tests): it fails a subject without a scope (as release-please parses it) or without a description after `: `, and a branch commit whose subject is not conventional; `TestRenovateScopesCommitSubjects` and the release-please title tests in `check.test.ts` hold the bots' config to it | NOT-STATIC | taskfile `commits:check` |
| GS-113 | Every Dockerfile `FROM` image and `# syntax=` frontend is pinned to its manifest-list digest, keeping the tag (`image:tag@sha256:…`), and Renovate keeps the digests current | go-standards §9.5; OpenSSF Scorecard Pinned-Dependencies; issue #107 | — (go-standards §9.5 text; a service repo's own renovate.json) | NOT-STATIC | — |
| GS-114 | The application owner in `cmd/` installs the OpenTelemetry SDK and its exporters and sets `GOMEMLIMIT`; libraries use the OTel API only | go-standards §14, §10.1 | depguard `app-owner-in-cmd-only` (baseline) denies `go.opentelemetry.io/otel/sdk`, `go.opentelemetry.io/otel/exporters` and `github.com/KimMachineGun/automemlimit` outside tests and `cmd/` | ENFORCED | P1 (baseline) |

## samber-review additions

Practices the review of samber/cc-skills-golang recommended adopting
(`docs/research/samber-review.md` §3). The Source cell cites the skill file and line.

| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| SR-1 | Close response bodies and `sql.Rows`/`Stmt`; check `rows.Err()`; never return nil when `err != nil`; flag ineffectual assignments | samber/cc-skills-golang `security SKILL.md:125; database SKILL.md:43,162; lint assets` | `bodyclose`, `sqlclosecheck`, `rowserrcheck`, `nilerr`, `ineffassign` (baseline, design §8) | ENFORCED | P1 (baseline) |
| SR-2 | Formatting is checked at all | samber/cc-skills-golang `lint assets `formatters:`` | formatters `gofmt` + `goimports` (fleet floor, kept in the baseline) | ENFORCED | P1 (baseline) |
| SR-3 | Test helpers call `t.Helper()`; printf wrappers end in `f` | samber/cc-skills-golang `lint assets (`thelper`); naming functions-methods.md:37` | `thelper`, tricorder `printfname` | ENFORCED | P1 (baseline), P5 |
| SR-4 | HTTP servers set `ReadHeaderTimeout`, Read, Write, Idle timeouts and `MaxHeaderBytes` | samber/cc-skills-golang `security network.md:97; perf io-networking.md:64` (Read, Write and Idle; samber names no `ReadHeaderTimeout`, which comes from go-standards §13.1: samber review 2026-11-28 §3.2) | gosec G112; tricorder `srvtimeout` — missing: `MaxHeaderBytes` (not required by go-standards; the 1 MB default is safe) | PARTIAL | — |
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
| SR-16 | Doc-only additions | samber/cc-skills-golang `various`; samber review 2026-11-28 §4 item 3 | go-standards text: `testing/synctest` (§8.6), `go mod verify` and the `go generate` drift check (§10), `sql.Null[T]` (§10.4), a `LICENSE` file (§11.1), `os.Root` and `http.CrossOriginProtection` (§15) | NOT-STATIC | go-standards text |
| SR-17 | Preventive checks: no bidirectional-control characters (Trojan Source); no reassigned package variables of another package (`io.EOF = nil`); no `Duration * Duration`; the stdlib over `golang.org/x/exp` where it has the function; stdlib constants over literals (`http.MethodGet`, not `"GET"`); ASCII identifiers. `dupword` stays off (2 false positives on tricorder) | samber/cc-skills-golang `golang-lint assets/.golangci.yml`; samber review 2026-11-28 §3.4, §4 item 1 | `bidichk`, `reassign`, `durationcheck`, `exptostd`, `usestdlibvars`, `asciicheck` (baseline; 0 findings on tricorder, no upstream-golden change; probes in `e2e/testdata/preventive`). gosec G116 also reports Trojan Source, but once per file and not in tests; bidichk names the position | ENFORCED | baseline (2026-11-29) |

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
| EG-C2 | Block comments to disable code | Effective Go #commentary | audit conflict 9 | DECLINED | — |
| EG-C3 | Doc comments precede top-level declarations | Effective Go #commentary | revive exported, godoclint, §11.2 | ENFORCED | P1 (baseline) |
| EG-N1 | Lowercase single-word package names | Effective Go #package-names | revive `package-naming` (`badpkg_name`, `mixedPkg`) | ENFORCED | P1 (baseline) |
| EG-N2 | Package name = directory | Effective Go #package-names | revive `package-directory-mismatch` (D37) | ENFORCED | P1 (baseline) |
| EG-N3 | Short names; don't pre-worry about collisions | Effective Go #package-names | §3 | NOT-STATIC | — |
| EG-N4 | No dot imports, tests included | Effective Go #package-names | ST1001 (exempts tests, `st1001.go:65`) + revive dot-imports (`names.go:5`), which covers test files too; the import-cycle test carries `//nolint:revive // dot-imports: <the cycle it breaks>` (C04) | ENFORCED | P1 (baseline) |
| EG-N5 | Use the package name to avoid repetition | Effective Go #package-names | revive stutter (`names.go:36`), §3 | ENFORCED | P1 (baseline) |
| EG-N6 | Sole type's constructor is `New` | Effective Go #package-names | tricorder `ctorname` | ENFORCED | P5 |
| EG-N7 | Long names ≠ readable; prefer doc comments | Effective Go #package-names | — (go-standards §11.2: a short name plus a doc comment over a long name) | NOT-STATIC | go-standards text |
| EG-N8 | No `Get` prefix | Effective Go #Getters | tricorder `getter` | ENFORCED | P5 |
| EG-N9 | Setter `SetX` | Effective Go #Getters | Compatible with §5.1 | NOT-STATIC | — |
| EG-N10 | One-method interface named with `-er` | Effective Go #interface-names | tricorder `ifacename` | ENFORCED | P5 |
| EG-N11 | Canonical method names and signatures | Effective Go #interface-names | tricorder `canonmethod` | ENFORCED | P5 |
| EG-N12 | MixedCaps | Effective Go #mixed-caps | revive var-naming (`names.go:41`) | ENFORCED | P1 (baseline) |
| EG-S1 | No semicolons; one statement per line | Effective Go #semicolons | gofmt splits `a := 1; b := 2` | ENFORCED | P1 (baseline) |
| EG-S2 | Brace on the same line | Effective Go #semicolons | Compiler + gofmt | ENFORCED | P1 (baseline) |
| EG-CS1 | Multi-line if bodies | Effective Go #if | gofmt | ENFORCED | P1 (baseline) |
| EG-CS2 | if/switch init statement scopes locals | Effective Go #if | Keep `noinlineerr` off (it bans this). The example also logs the error and returns it, incidental to its point; tricorder `logandreturn` reports that on purpose (UP-44, GB#logging-errors) | NOT-STATIC | — |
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
| EG-FN5 | `defer f.Close()` | Effective Go #defer | audit conflict 5 | DECLINED | — |
| EG-FN6 | Defer semantics (args evaluated at defer, LIFO) | Effective Go #defer | gocritic deferInLoop flags EG's own loop (`functions.go:97`) | ENFORCED | P1 (baseline) |
| EG-FN7 | `defer un(trace())` idiom | Effective Go #defer | — | NOT-STATIC | — |
| EG-FN8 | Manual read loop | Effective Go #defer | os.ReadFile | DECLINED | — |
| EG-D1 | Make the zero value useful | Effective Go #allocation_new | go-standards §5.4: make the zero value useful | NOT-STATIC | — |
| EG-D2 | `new(expr)` | Effective Go #allocation_new | tricorder `newval` (constant initializers at any distance; non-constant initializers whose `&x` is in the next statement, D143; composite-literal initializers as `&T{…}` and `var x T; &x` as `new(T)`, follow-up D2, except for a slice, map or chan `T`, commit bf2c1f0); modernize `newexpr` (`func f(x T) *T { return &x }` helpers only) | ENFORCED | P7 |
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
| EG-D17 | `%v` / `%+v` / `%#v` / `%T` semantics | Effective Go #printing | audit conflict 2 (Secret leak) | DECLINED | — |
| EG-D18 | `String()` for custom formatting | Effective Go #printing | §4.2; tricorder enumstringer (int enums, D21) | ENFORCED | P1 (baseline) |
| EG-D19 | Values printed with fmt need `String`/`Error` on the value type (or are passed by pointer) | Effective Go #printing | tricorder `ptrstringer` | ENFORCED | P5 |
| EG-D20 | No recursive Sprintf in String | Effective Go #printing | vet printf (`data.go:78`) | ENFORCED | P1 (baseline) |
| EG-D21 | Forward variadics with `v...` | Effective Go #printing | vet printf (`data.go:94`) | ENFORCED | P1 (baseline) |
| EG-D22 | `...interface{}` | Effective Go #printing | → any; modernize/revive enforce | DECLINED | — |
| EG-D23 | Hand-written Min | Effective Go #printing | → min / slices.Min | DECLINED | — |
| EG-D24 | `append(x, y...)` | Effective Go #append | Compiler | NOT-STATIC | — |
| EG-D25 | "append must be built in" (no generics) | Effective Go #append | Generics, 1.18 | DECLINED | — |
| EG-I1 | iota enumerators | Effective Go #constants | §4.2; exhaustive | NOT-STATIC | — |
| EG-I2 | ByteSize `_ = iota` block | Effective Go #constants | audit conflict 6 | DECLINED | — |
| EG-I3 | String on scalar types | Effective Go #constants | tricorder `enumstringer` | ENFORCED | P1 |
| EG-I4 | Package vars from runtime expressions | Effective Go #variables | audit conflict 8 | DECLINED | — |
| EG-I5 | init() for setup, log.Fatal, flags | Effective Go #init | audit conflict 1 | DECLINED | — |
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
| EG-IF8 | Return the interface, hide the type | Effective Go #generality | audit conflict 3 | DECLINED | — |
| EG-IF9 | Compose through interfaces (Block → Stream) | Effective Go #generality | Matches §12 "accept interfaces" | NOT-STATIC | — |
| EG-IF10 | Methods on func/chan/int types (HandlerFunc) | Effective Go #interface_methods | — | NOT-STATIC | — |
| EG-IF11 | Protect shared counters | Effective Go #interface_methods | `-race` at runtime (D19) | NOT-STATIC | — |
| EG-B1 | `_` for irrelevant values | Effective Go #blank_assign | — | NOT-STATIC | — |
| EG-B2 | Never discard errors | Effective Go #blank_assign | errcheck `check-blank` (D38) | ENFORCED | P1 (baseline) |
| EG-B3 | Delete debug placeholders | Effective Go #blank_unused | tricorder `blankvar` | ENFORCED | P5 |
| EG-B4 | Blank import for side effects only | Effective Go #blank_import | revive `blank-imports` (D37) | ENFORCED | P1 (baseline) |
| EG-B5 | Runtime `_, ok := v.(I)` check | Effective Go #blank_implements | — | NOT-STATIC | — |
| EG-B6 | Compile-time assertion only when needed | Effective Go #blank_implements | audit conflict 11 (weak) | DECLINED | — |
| EG-B7 | `os.IsNotExist` | Effective Go #blank_assign | forbidigo `^os\.Is…` (D37) | ENFORCED | P1 (baseline) |
| EG-E1 | Interface embedding | Effective Go #embedding | Appendix A uses it | NOT-STATIC | — |
| EG-E2 | Struct embedding to promote methods | Effective Go #embedding | Allowed, not enforced; go-standards §12 notes promoted methods become public API (D39) | NOT-STATIC | — |
| EG-E3 | Embed `*log.Logger` | Effective Go #embedding | audit conflict 10 | DECLINED | — |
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
| EG-ER7 | Panic in init if setup fails | Effective Go #panic | audit conflict 1 | DECLINED | — |
| EG-ER8 | Recover in server goroutines | Effective Go #recover | go-standards §4.5: a server recovers only at the edge of one unit of work (one HTTP request, one MCP tool call, one background job), and repeated panics or a panic under a lock restart the process; audit conflict 4, reversed by jacaudi's ruling of 2026-12-12 | NOT-STATIC | — |
| EG-ER9 | recover only works in a defer | Effective Go #recover | revive `defer` (D37) | ENFORCED | P1 (baseline) |
| EG-ER10 | Internal panic → error; never expose panics | Effective Go #recover | go-standards §4.5: internal panic → error, never exposed (D36) | NOT-STATIC | — |
| EG-ER11 | Re-panic via unchecked assertion | Effective Go #recover | audit conflict 7 | DECLINED | — |
| EG-ER12 | A method named `error` is fine | Effective Go #recover | — | NOT-STATIC | — |
| EG-W1 | `flag` globals in main | Effective Go #web_server | §6 Cobra; gochecknoglobals reports a package-level flag var in any package, `cmd/` included (commit 05f4881) | ENFORCED | P1 (baseline) |
| EG-W2 | ListenAndServe with no timeouts or graceful stop | Effective Go #web_server | gosec G114 (`main.go:18`); §13.1 | ENFORCED | P1 (baseline) |
| EG-W3 | DefaultServeMux | Effective Go #web_server | forbidigo `^http\.(Handle\\|HandleFunc)$` (D37; the reason, `net/http/pprof` registering on the default mux, is in go-standards §13.1) | ENFORCED | P1 (baseline) |
| EG-W4 | Ignored `templ.Execute` error | Effective Go #web_server | errcheck (`main.go:26`) | ENFORCED | P1 (baseline) |
| EG-W5 | html/template auto-escaping | Effective Go #web_server | — | NOT-STATIC | — |
| EG-W6 | chart.apis.google.com over http | Effective Go #web_server | 404; scheme not caught | DECLINED | — |
| EG-W7 | Exit (`log.Fatal`) only in main; with `log` banned (EG-W8), `os.Exit` is the exit call | Effective Go #web_server | revive deep-exit | ENFORCED | P1 (baseline) |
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
| UP-1 | Receiver name is at most two letters (tricorder's cap, D48: the sources say one or two letters "often" and "usually", not a limit), abbreviates the type, is never `this`/`self`/`me`, and is never `_` (omit it if unused) | CRC#receiver-names, GD#receiver-names | revive `receiver-naming` (max-length 2; covers staticcheck `ST1006`, which is off); tricorder `recvname` | ENFORCED | P5 |
| UP-2 | Receiver name is the same across all methods of a type | CRC#receiver-names, GD#receiver-names, DC#func | staticcheck `ST1016`; revive `receiver-naming` | ENFORCED | P2 |
| UP-3 | MixedCaps, no underscores in identifiers (exempt: Test/Benchmark/Example funcs in `_test.go`; cgo/syscall) | EG#mixed-caps, GG#mixedcaps, GD#underscores, CRC#mixed-caps, U#function-names | revive `var-naming` | ENFORCED | P2 |
| UP-4 | No ALL_CAPS or `k`-prefixed constant names | CRC#mixed-caps, GG#mixedcaps, GD#constant-names | revive `var-naming`; tricorder `namecase` | ENFORCED | P5 |
| UP-5 | Initialisms keep one case (URL, ID, HTTP, DB; DDoS, iOS and gRPC per GD's table); generated protobuf code is exempt | CRC#initialisms, GD#initialisms | revive `var-naming` (extra initialisms DB, IOS, GRPC, and staticcheck ST1003's AMQP, GID, RTP, SIP, TS); tricorder `namecase` | ENFORCED | P5 |
| UP-6 | No `Get` prefix on getters (exception: HTTP GET) | EG#Getters, GD#getters, GB#naming-conventions | tricorder `getter` | ENFORCED | P5 |
| UP-7 | One-method interfaces named with `-er` | EG#interface-names | tricorder `ifacename` | ENFORCED | P5 |
| UP-8 | Canonical method names and signatures (`String` not `ToString`; `Read`/`Write`/`Close`/`Flush`/`String` only with canonical signatures) | EG#interface-names | tricorder `canonmethod` | ENFORCED | P5 |
| UP-9 | Package name is lowercase letters/digits only: no `_`, no mixedCaps (`_test` excepted) | EG#package-names, GD#package-names, U#package-names | revive `package-naming` | ENFORCED | P2 |
| UP-10 | No uninformative package names: util, utility, common, misc, helper, shared, lib, api, types, interfaces, model, testhelper | CRC#package-names, GD#package-names, GB#util-packages, U#package-names | revive `package-naming` (extra bad names) | ENFORCED | P2 |
| UP-11 | Package name not plural | U#package-names | — (declined, D160: the standard library uses plural names) | DECLINED | — |
| UP-12 | Package name equals the last import-path element (and the directory) | EG#package-names, U#import-aliasing | revive `package-directory-mismatch` | ENFORCED | P2 |
| UP-13 | No stutter with the package name (`chubby.ChubbyFile`, `widget.NewWidget` → `New`) | CRC#package-names, EG#package-names, GD#repetitive-with-package, GB#avoid-repetition | revive `exported` (stutter); tricorder `ctorname` | ENFORCED | P5 |
| UP-14 | Method name doesn't repeat the receiver type; function name doesn't repeat param/result names | GB#avoid-repetition | tricorder `namerepeat` — missing: parameter and result names (D164) | PARTIAL | — |
| UP-15 | Variable name doesn't repeat its type (`nameString`, `primaryProject *Project`) | GD#repetitive-with-type | tricorder `namerepeat` — missing: named types (D164) | PARTIAL | — |
| UP-16 | Don't shadow predeclared identifiers (`len`, `error`, `new`, `string`, …) | U#avoid-using-built-in-names | gocritic `builtinShadow`, `builtinShadowDecl` | ENFORCED | P2 |
| UP-17 | Local variables don't shadow imported package names (`url`, `path`); package names avoid common variable names | GB#shadowing, GD#package-names | revive `import-shadowing`, `package-naming` (user-defined-bad-names, D206); tricorder-module `pkgname` (a package whose importers declare variables with its name, C1); gocritic `importShadow` (complementary, both kept: revive also checks range variables and func-literal parameters but skips call arguments such as `t.Run` bodies; gocritic reads package names from type information) | ENFORCED | P5 |
| UP-18 | Error variables prefixed `Err`/`err`; error types end in `Error` | U#error-naming | errname; revive `error-naming`; staticcheck `ST1012` | ENFORCED | P2 |
| UP-19 | Functions that stop the program on error are named `Must*`, and are called only at package init or in tests | GD#must-functions | tricorder `libpanic` (a panicking function is named `Must*`), `mustcall` (`Must*` called only at package init, in `main`, or in tests) | ENFORCED | P5 |
| UP-20 | Printf-style wrappers have names ending in `f` | U#naming-printf-style-functions | tricorder `printfname` | ENFORCED | P5 |
| UP-21 | Renamed-import local names follow package-name rules and are the same across files; proto imports use a `pb` suffix; collisions use a `pkg` suffix (`urlpkg`) | GD#import-renaming, GB#protocol-buffer-messages-and-stubs | revive `import-alias-naming`; importas (`pb` alias); tricorder `importalias`; tricorder-module `modalias` | ENFORCED | P6 |
| UP-22 | Rename imports only to resolve a collision (or when the package name doesn't match the path) | CRC#imports, GD#import-renaming, U#import-aliasing | revive `redundant-import-alias`; tricorder `importalias` | ENFORCED | P5 |
| UP-23 | Import groups separated by blank lines, stdlib first (Uber: 2 groups; Google: std / other / proto / side-effect) | CRC#imports, U#import-group-ordering, GD#import-grouping | goimports — missing: stdlib first when groups are already separated (declined: `gci`, C03, D50) | PARTIAL | — |
| UP-24 | Blank imports only in `package main` or tests (exception: `embed` with `//go:embed`) | CRC#import-blank, GD#import-blank-import-_, EG#blank_import | revive `blank-imports` (the first of a group of blank imports); tricorder `blankimport` (a commented one, and the later members of a group, which revive skips: C7) | ENFORCED | P5 |
| UP-25 | No dot imports | CRC#import-dot, EG#package-names, GD#import-dot-import- | revive `dot-imports`, test files included; staticcheck `ST1001` (exempts tests, `st1001.go:65`); the import-cycle test carries `//nolint:revive // dot-imports: <the cycle it breaks>` (C04) | ENFORCED | P2 |
| UP-26 | Every exported top-level name has a doc comment | CRC#doc-comments, GD#doc-comments, DC (intro) | revive `exported`; godoclint | ENFORCED | P2 |
| UP-27 | Doc comment begins with the symbol name, is a full sentence, and ends with a period | CRC#comment-sentences, GD#doc-comments, GD#comment-sentences, DC#type, DC#func | revive `exported`; staticcheck `ST1020`; godoclint; godot | ENFORCED | P2 |
| UP-28 | Package comment: exactly one file has it, adjacent to the `package` clause, starts with "Package <name>"; for `main` it starts with the capitalized command name | CRC#package-comments, GD#package-comments, DC#package, DC#cmd | godoclint; revive `package-comments`; staticcheck `ST1000`; tricorder `cmddoc` | ENFORCED | P5 |
| UP-29 | Functions returning bool are documented with "reports whether", without "or not" | DC#func | tricorder `docphrase` — missing: unexported functions without "reports whether" (D210) | PARTIAL | — |
| UP-30 | Deprecation notice is a paragraph starting exactly `Deprecated: ` | DC#deprecations | gocritic `deprecatedComment`; godoclint; tricorder `docphrase` | ENFORCED | P5 |
| UP-31 | Headings use `# ` syntax; notes use `MARKER(uid):` with MARKER of 2+ uppercase letters; no accidental code blocks (indented wrapped lines); no nested lists | DC#headings, DC#notes, DC#mistakes | gofmt; goimports (doc-comment reformat); tricorder `docphrase` | ENFORCED | P5 |
| UP-32 | Wrap long comment lines (80–100 common; no fixed number) | GD#comment-line-length | — (comment wrapping is line length: C02, D50) | DECLINED | — |
| UP-33 | Runnable `Example*` funcs belong in `_test.go` files; new packages should have examples | GD#examples, CRC#examples | tricorder `examplefile` ("packages have examples" is not static, D174) | ENFORCED | P5 |
| UP-34 | Error strings not capitalized (unless proper noun, acronym or exported name) and no trailing punctuation | CRC#error-strings, GD#error-strings | revive `error-strings`; staticcheck `ST1005`; tricorder `errstring` (trailing `?`) | ENFORCED | P5 |
| UP-35 | Error strings identify their origin (`"image: unknown format"`) | EG#errors; home-ops review 2026-11-28 §5 (the `"<package>: %w"` prefix not taken) | — (go-standards §4.4: a sentinel, or a message naming no operation, starts with `<pkg>: `, and a wrap names the operation without the package; whether a message names an operation is a judgement no analyzer makes. D50 still declines a package prefix on wraps) | NOT-STATIC | go-standards text |
| UP-36 | Don't discard errors with `_`; Google allows it only with a comment explaining why | CRC#handle-errors, GD#handle-errors, EG#blank_assign; home-ops review 2026-11-28 §5 (`_ =` not taken: 483 unchecked production errors) | errcheck (`check-blank`, D38) | ENFORCED | P2 |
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
| UP-49 | `os.Exit` only in `main()`, and at most once there (the `run()` pattern); `log.Fatal*` is out with the `log` ban (EG-W8) | U#exit-in-main, U#exit-once | revive `deep-exit`; tricorder `mainexit` (exit once in `main`) | ENFORCED | P5 |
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
| UP-62 | No `t.Fatal`/`FailNow` from spawned goroutines | GB#dont-call-tfatal-from-separate-goroutines | govet `testinggoroutine`; staticcheck `SA2002`; tricorder `gofatal` (`wg.Go`/`errgroup.Go`/`TryGo`/`time.AfterFunc`/`context.AfterFunc` literals) | ENFORCED | P5 |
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
| UP-73 | Accept interfaces, return concrete types; no producer-side interfaces "for mocking"; no test doubles exported from production packages (shared ones go in `<pkg>test`) | CRC#interfaces, GD#interfaces, GB#avoid-unnecessary-interfaces, GB#designing-effective-interfaces | ireturn; iface; tricorder `testdouble`; tricorder-module `ifaceowner` | ENFORCED | P5 |
| UP-74 | Keep interfaces small, and unexported if only used internally | GD#interfaces, GB#interface-ownership-and-visibility | interfacebloat; tricorder-module `localiface` | ENFORCED | P6 |
| UP-75 | Don't embed types in exported structs | U#avoid-embedding-types-in-public-structs | — (D39) | DECLINED | — |
| UP-76 | Embedded fields first, followed by a blank line | U#embedding-in-structs | embeddedstructfieldcheck | ENFORCED | P2 |
| UP-77 | Enums start at `iota + 1` unless zero is the meaningful default | U#start-enums-at-one | — (design §5, D15) | DECLINED | — |
| UP-78 | `time.Duration` for periods, `time.Time` for instants; at an external boundary, an int period carries its unit in its name (Uber gives instants an RFC 3339 string; the fleet names the unit, as revive `epoch-naming` does) | U#use-time-to-handle-time | revive `epoch-naming`; tricorder `timeunit` | ENFORCED | P5 |
| UP-79 | Tag fields of marshaled structs | U#use-field-tags-in-marshaled-structs | musttag (with `go.yaml.in/yaml/v4` and `sigs.k8s.io/yaml` entries) | ENFORCED | P2 |
| UP-80 | Use `any`, not `interface{}` | GD#use-any | revive `use-any`; modernize `any` | ENFORCED | P2 |
| UP-81 | Type aliases are rare: mainly for migration, not where a defined type is needed | GD#type-aliases | tricorder `typealias` (cross-package aliases are the migration case) | ENFORCED | P5 |
| UP-82 | Don't write generics with only one instantiation | GD#generics | tricorder-module `geninst` — exported generics in importable packages are not static (other modules may instantiate them) | ENFORCED | P6 |
| UP-83 | Many params → option struct or functional options (Uber: ≥3 args); options take a value (`FailFast(bool)`) | U#functional-options, GB#function-argument-lists, GB#variadic-options | revive `argument-limit` (6+ parameters outside tests, D61, D82); tricorder `optionstyle` — missing: Uber's heuristic of reaching for options at 3+ arguments (not adopted, D61) | PARTIAL | — |
| UP-84 | Copy slices/maps at API boundaries | U#copy-slices-and-maps-at-boundaries | tricorder `boundarycopy` (locked returns, setters; "be wary" of unlocked returns and constructors is judgement) | ENFORCED | P5 |
| UP-85 | `:=` for explicit non-zero initialization in funcs (grouped `var ( … )` blocks excepted) | U#local-variable-declarations, GB#initialization | tricorder `initstyle` | ENFORCED | P5 |
| UP-86 | Zero values via `var x T`, not `x := T{}` / `[]T{}` (JSON `[]` exception) | CRC#declaring-empty-slices, U#use-var-for-zero-value-structs, GB#declaring-variables-with-zero-values, GD#nil-slices | revive `enforce-slice-style`; tricorder `initstyle` (structs and arrays) | ENFORCED | P5 |
| UP-87 | Return `nil`, not `[]T{}`; test emptiness with `len(s) == 0`, not `s == nil` | U#nil-is-a-valid-slice, GD#nil-slices | revive `enforce-slice-style`; tricorder `emptyslice` — missing: named slice types, fields and call results (D208) | PARTIAL | — |
| UP-88 | `&T{}` rather than `new(T)`; `make` for empty maps | U#initializing-struct-references, U#initializing-maps | — (C08) | DECLINED | — |
| UP-89 | Keyed struct literals (Google: required for types from other packages) | GD#field-names, U#use-field-names-to-initialize-structs, GB#use-field-names-in-struct-literals | govet `composites` (other packages' types; local types not required, C16) | ENFORCED | P2 |
| UP-90 | Omit zero-value fields in keyed literals (test tables excepted) | U#omit-zero-value-fields-in-structs, GD#zero-value-fields | — (declined, D190: the guides' exception is judgement; 18 of 21 corpus hits deliberate) | DECLINED | — |
| UP-91 | Closing brace of a multi-line literal on its own line; cuddled braces only in limited cases | GD#matching-braces, GD#cuddled-braces | — (declined, D163: formatter-owned) | DECLINED | — |
| UP-92 | Omit repeated type names in slice/map literals | GD#repeated-type-names | gofmt (`simplify`) | ENFORCED | P2 |
| UP-93 | Group adjacent related const/var/type/import declarations | U#group-similar-declarations | goimports (imports) — missing: const/var/type grouping (declined, D163: formatter-owned) | PARTIAL | — |
| UP-94 | Same variable assigned in both branches → default value plus a single `if` | U#unnecessary-else | tricorder `ifassign` | ENFORCED | P5 |
| UP-95 | Reduce variable scope (if-init) without adding nesting | U#reduce-scope-of-variables | tricorder `ifassign` — missing: non-error variables (D209) | PARTIAL | — |
| UP-96 | Raw strings to avoid escaping; backticks for multi-line constants | U#use-raw-string-literals-to-avoid-escaping, GB#constant-strings | tricorder `rawstring` | ENFORCED | P5 |
| UP-97 | No Yoda conditions (constant on the left) | GD#conditionals-and-loops | gocritic `yodaStyleExpr`; staticcheck `ST1017`; tricorder `yodaconst` | ENFORCED | P5 |
| UP-98 | Don't line-break `if` conditions, function signatures or `switch`/`case` lines | GD#conditionals-and-loops, GD#function-formatting, GD#indentation-confusion | tricorder `linebreak` (a header broken inside a call's arguments too, since Phase 7 C8; before it this row was PARTIAL) | ENFORCED | P5 |
| UP-99 | No redundant unlabeled `break` at the end of a `switch` case | GD#switch-and-break | staticcheck `S1023` | ENFORCED | P2 |
| UP-100 | Naked returns only in short funcs; don't name results just for naked returns or when the name repeats the type | CRC#named-result-parameters, CRC#naked-returns, GD#named-result-parameters | nakedret; tricorder `resultname`; "named only for naked returns" is intent (`bare-return`, D37) | ENFORCED | P5 |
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
| UP-115 | Failure message: got before want, using "got/want" (not expected/actual), and name the function: `F(%v) = %v, want %v` | CRC#useful-test-failures, TC#got-before-want, TC#identify-the-function, GD#got-before-want, GD#identify-the-function | tricorder `gotwant`; testifylint `expected-actual` — missing: name the function (declined, D168) | PARTIAL | — |
| UP-116 | Don't identify table rows by index | TC#identify-the-input, GD#identifying-the-row | tricorder `tablerow` | ENFORCED | P5 |
| UP-117 | Keep going: `t.Error` + `continue` in non-subtest loops; `t.Fatal` only for setup or inside `t.Run` | TC#keep-going, GD#keep-going, GB#terror-vs-tfatal | tricorder `fatalloop` | ENFORCED | P5 |
| UP-118 | Helpers that take `testing.TB` and report failures call `t.Helper()` | TC#mark-test-helpers, GD#test-helpers | thelper | ENFORCED | P2 |
| UP-119 | `cmp.Equal`/`cmp.Diff`, not `reflect.DeepEqual`; diffs carry a `(-want +got)` legend | TC#equality-comparison-and-diffs, TC#print-diffs, GD#equality-comparison-and-diffs, GD#print-diffs | — (go-cmp vs testify: D23, D50) | DECLINED | — |
| UP-120 | Compare full structs, not field by field; don't compare serialized bytes | TC#compare-full-structures, TC#compare-stable-results, GD#full-structure-comparisons | tricorder `fieldcompare` — missing: fewer than three fields (design §8.2) | PARTIAL | — |
| UP-121 | Subtest names have no spaces, slashes or non-printing characters | TC#choose-human-readable-subtest-names, GD#subtest-names | tricorder `subtestname` | ENFORCED | P5 |
| UP-122 | Table-test conventions: `tests`, `tt`, `give`/`want` | U#test-tables | — (Uber-only table naming: D5, D50) | DECLINED | — |
| UP-123 | No conditional logic or func-typed fields in test tables (one `shouldErr` is OK) | U#test-tables, GD#table-driven-tests, TC#table-driven-tests-vs-multiple-test-functions | tricorder `tablerow` — missing: branching bool fields (declined, D168) | PARTIAL | — |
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
| C04 | Dot imports | Banned everywhere, tests included (revive `dot-imports`, design §5); the CRC import-cycle case carries `//nolint:revive // dot-imports: <the cycle it breaks>` |
| C05 | Constructors returning interfaces | Return structs (go-standards §12, ireturn); stdlib-interface carve-out (D36) |
| C06 | Compile-time interface assertions | Allowed, not required (D31) |
| C07 | Naked bool arguments | Not enforced (design §5) |
| C08 | `&T{}` vs `new(T)`, map literal vs `make`, `errors.New` vs verb-free `fmt.Errorf` | Not enforced (design §5) |
| C09 | Capacity hints | `prealloc` in simple cases (D14) |
| C10 | `%w` default | `%w` default; `%v` at a deliberate public boundary (D16) |
| C11 | Assertion libraries | testify allowed, one style per file (D23) |
| C12 | Where to exit | `os.Exit` only in `main` (revive `deep-exit`); `log.Fatal` is out with the `log` ban (EG-W8) |
| C13 | `init()` | No `init()` except plugin registration (D26, D36) |
| C14 | `recover` | No blanket `recover()` (D20, D36); a server recovers only at the edge of one unit of work (go-standards §4.5, jacaudi's ruling of 2026-12-12) |
| C15 | Doc comment first word | Doc comments start with the symbol name (go-standards §11.2) |
| C16 | Keyed literals | Keyed literals for other packages' types only (vet `composites`, D31) |
| C17 | Weaker conflicts | Channel size not enforced; underscores in test package names not enforced (D31) |
