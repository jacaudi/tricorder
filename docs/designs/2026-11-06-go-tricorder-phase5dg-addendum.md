# go-tricorder Phase 5, slices 5d–5g: tests, naming, imports and docs, declarations — Design addendum

**Date:** 2026-11-06
**Status:** Revised after the builder check (4 questions) and design gate 1 (4 blocking, 10
significant, 10 minor), every finding addressed in place; one (the D205 corpus count) went back
to jacaudi, who kept the recommendation. **Approved by jacaudi 2026-11-06 ("Approve") together
with the run contract (§9).** The Phase 5 design's §8.2 and §15 and the roadmap carry the pointers,
added in the approval commit.
Each decision marked "jacaudi" was taken in the 2026-11-06 brainstorm, one question at a time, with
the canon, jacaudi's standards, where they differ, both sides and a cited recommendation; every
one took the recommendation. With the answer to the eleventh question (D214) jacaudi said "going
forward, go with your rec unless you feel it needs my answer": decisions marked "call" are those recommendations, taken
from the evidence pack and stated here for review. Decisions D203–D231 continue the Phase 5 log.
**Amends:** [`2026-10-16-go-tricorder-phase5-design.md`](2026-10-16-go-tricorder-phase5-design.md)
§8.2–§8.5 (slices 5d–5g) and D152 (D203), against `main` at `99243cc`. Every other Phase 5
decision (D153–D202) stands.
**Evidence:** [`docs/research/2026-11-06-phase5dg-evidence.md`](../research/2026-11-06-phase5dg-evidence.md)
(the "pack"): per row, the rule and its source, existing-linter coverage verified by a
`custom-gcl` v2.14.0 run on the row's fixture, churn on the D58 corpora, and §2's seventeen
researched questions with primary-source quotes. The probe source, the planted fixtures and the
tallies are kept, git-ignored, in the main checkout at
`.superpowers/research/2026-11-06-phase5dg/` (`probe/main.go`, `plant/`, `fixtures.probe.tsv`,
`agg.out`). Churn figures here are probe counts `sg/hc/dd` (stormglass, fleet-cli, diyddns), then
self; `p`/`t` split production and tests. The builder measures the real figure (Phase 5 design
§12.2).

## 1. Goal

Close the 37 open Phase 5 rows (`grep -cE '\| (GAP|PARTIAL) \| P5' RULES.md` prints 37 at
`99243cc`) with 24 new analyzers, one extension of `fatalloop`, two config changes, two new
helpers and one extracted helper, in two slices run in sequence (D203):

| Slice | Rows | Analyzers |
|---|---|---|
| **5dg-a**, function bodies (13 rows) | UP-115, UP-116, UP-117, UP-120, UP-121, UP-123, UP-87, UP-94, UP-95, UP-96, UP-97, UP-98, UP-100 | `subtestname`, `tablerow`, `fatalloop` (extended), `gotwant`, `fieldcompare`, `emptyslice`, `ifassign`, `rawstring`, `yodaconst`, `linebreak`, `resultname` |
| **5dg-b**, declarations and comments (24 rows) | UP-1, UP-4, UP-5, UP-6, EG-N8, UP-7, EG-N10, UP-8, EG-N11, UP-13, EG-N6, UP-14, UP-15, UP-17, UP-20, UP-21, UP-22, UP-24, UP-28, UP-29, UP-30, UP-31, UP-33, GS-39 | `pkgdocfile`, `cmddoc`, `docphrase`, `examplefile`, `blankimport`, `importalias`, `namecase`, `recvname`, `namerepeat`, `getter`, `canonmethod`, `ifacename`, `ctorname`, `printfname`; config: revive `package-naming` (UP-17), goprintffuncname off (UP-20) |

**Exit, slice 5dg-a:**
`grep -E '^\| UP-(115|116|117|120|121|123|87|94|95|96|97|98|100) ' RULES.md | grep -cE '\| (GAP|PARTIAL) \| P5'`
prints 0; `All()` holds 77 rules.
**Exit, slice 5dg-b (and Phase 5):** `grep -cE '\| (GAP|PARTIAL) \| P5' RULES.md` prints 0; `All()`
holds 91 rules.

## 2. Non-goals

- Auto-fixes (D154). No reopening of D153–D202.
- Phase 6 work: UP-21's module-wide consistency (D168); a data-driven `pkgname` that reports a
  package whose name its importers shadow (D206 follow-up).
- Clauses already declined: UP-14's param/result and UP-15's named-type clauses (D164); UP-115's
  "name the function" and UP-123's branching-bools clauses (D168). UP-33's "new packages should have
  examples" is not static (D174) and is noted, not counted.
- Removing the baseline's duplicate pairs (gocritic `importShadow` and revive `import-shadowing`;
  revive `receiver-naming` and ST1006; revive `var-naming` and ST1003): an unscheduled cleanup
  (pack §7), not this phase.
- Copying `docs/proposed/go-standards.md` to `~/.config/reference/` (D72).

## 3. Decisions

| # | Decision | Chosen | Why |
|---|---|---|---|
| D203 | Phase structure (amends D152) | **One addendum and one design gate for all 37 rows, run as two slices in sequence**: 5dg-a (5d + 5g) then 5dg-b (5e + 5f). Each slice has its own branch, run, final review, fix wave, local merge and minor tag. No new helper is shared across the two slices | jacaudi. One run would be about 27 tasks: at 5c's lean rate (about 4 h for 11 tasks) that is about 10 h, past the 8 h boundary, with a final review twice 5c's size. As two runs, about 4.5 h and 6 h. Slice A's rules read statements inside function bodies and tests; slice B's read declarations, imports and comments (pack §1.2) |
| D204 | Delivery process (lean plan steps 3–4) | No transcribed plan and no plan gate. The builder writes a reference implementation on the slice branch, one commit per §8 task, each with `task ci` green, each reviewed by a fresh critic. A `Kind: refactor` task also gets a blind A/B on each moved file. One Fable whole-branch review per slice, then one fix wave and one scoped re-review. This addendum is the spec | `docs/plans/2026-11-05-lean-delivery-plan.md`, approved 2026-11-05. 5c ran this way with zero fix rounds |
| D205 | EG-N6, UP-13 constructor names | **Strict** EG-N6 trigger: the package exports exactly one type, the type is named after the package, and its constructor is `New<Pkg>` → `New`. The loose trigger (any sole exported type `T` with `NewT`) is not shipped. UP-13's missing clause is the same check without the sole-type condition: a function whose words after `New` start with the package name as a whole word repeats the package name → `New<Rest>` (§5.15) | jacaudi (Q2) for EG-N6; jacaudi again for the UP-13 clause after gate 1 measured it. EG#package-names and GD#repetitive-with-package state both conditions; std's `tabwriter.NewWriter` breaks the loose form. The UP-13 half is a correctness fix (call): the strict trigger alone does not fire on UP-13's own fixture (`up013/widget` exports `WidgetFile`, not `Widget`), while GD's table lists `widget.NewWidget → widget.New` and `widget.NewWidgetWithName → widget.NewWithName` as repetition with the package. Gate 1: with a word boundary the clause hits 2/1/0 (`postgres.NewPostgresWriter`, `prometheus.NewPrometheusWriter`, `index.NewIndexCmd`), not the probe's exact-match 0/0/0; jacaudi kept it. Self 0 |
| D206 | UP-17 package names | **ENABLE**: revive `package-naming` `user-defined-bad-names` gains `count, user, name, value, item, data, result, buf, key, msg, req, resp`. `path` and `url` stay off (std names: a collision with std, not shadowing). The planned `pkgname` analyzer is dropped; a data-driven form is a Phase 6 follow-up | jacaudi (Q3). GD#package-names ("usercount is a better package name than count"), GB#shadowing. Verified by run: revive reports `up017/count/count.go:2`. No corpus package has any of these names; the only self hit is the fixture |
| D207 | UP-21 alias consistency | Within one package, report a path renamed to two different aliases (default names don't count), plus GD's `pkg`-suffix clause. The row ends PARTIAL `P6` (D168) | jacaudi (Q4). GD#package-names: "If a given import is **renamed** in multiple files…". `pkg` suffix: GD#import-renaming. 0/0/0 consistency; `pkg` 0/0/0 p, 0/0/2 t (`sdklog`, `otellog`: known false positives, D153) |
| D208 | UP-87 emptiness clause | **Ship `emptyslice`, narrowed**: report `x == nil` / `x != nil` only when `x`'s type is an unnamed slice type, `x` is a parameter or local, and no assignment to `x` in the function comes from a call | jacaudi (Q5). U#nil-is-a-valid-slice ("always use len(s) == 0. Do not check for nil"). The narrowing removes 7 of 8 production hits, all nil-meaningful (named `net.IP`, `regexp` call results); the one left, fleet-cli `index/transform.go:77`, is fixed by `len` |
| D209 | UP-95 scope | Error-typed variables only, single-line assignment | jacaudi (Q6). U#reduce-scope-of-variables's example is `err := os.WriteFile(…)`; GD#table-driven-tests and CRC#useful-test-failures write `got := f()` then `if got != want` themselves (D5 ranks them above Uber). 4/1/2 p, 29/14/30 t, self 0/2 |
| D210 | UP-29 bool docs | Exported functions with a single `bool` result must say "reports whether"; every documented single-`bool` function is reported for "returns true if/when", "returns whether" or "whether or not" | jacaudi (Q7). DC#func: "typically use the phrase 'reports whether' … The phrase 'or not' is unnecessary". 0/2/1, self 0. A bare "or not" matcher hits 2 self false positives |
| D211 | UP-7, EG-N10 | Ship `ifacename`: a one-method interface whose name does not end in `er` or `or` | jacaudi (Q8). EG#interface-names. std counterexamples (`fs.FS`, `rand.Source`, `error`) and the 8 corpus role nouns (3/1/4) are known false positives (D153) |
| D212 | UP-1 clauses | Ship `me` and the abbreviation clause, skipping `w`/`r` on writer and reader types | jacaudi (Q9). CRC#receiver-names, GD#receiver-names; GD#single-letter-variable-names blesses `w` for a `ResponseWriter`. 0/0/5 p, 3/0/8 t, self 1 |
| D213 | UP-6, UP-8 scope (fills D161's gap) | Also check method names in interface type declarations; skip a concrete method whose signature a same-package interface fixes (`ifaceident.Local`), so the violation is reported once, at the interface | jacaudi (Q10). Interface `Get` methods 0/5/3; non-canonical interface methods 2/0/0 (stormglass `sink.MetricsWriter`) |
| D214 | UP-20 | `printfname` reports every printf or errorf wrapper (`printf.Result.Kind`) whose name lacks the `f`; goprintffuncname is disabled | jacaudi (Q11). goprintffuncname returns early for functions with results (`analyzer.go:29`) and requires a parameter named `format` (`:48`); "is a printf wrapper" is printf's knowledge (DRY tier A) |
| D215 | UP-22 allowances | A rename is allowed when (1) the package's name collides in the file with another import's name or a package- or file-level declaration; (2) the package name differs from the import path's last element; (3) the package name is declared as a local identifier in the file (a collision GD allows; UP-21 then wants the `pkg` suffix); (4) the same alias is used for the path in another file of the package where (1)–(3) hold; (5) the package name is uninformative: `util, utils, common, misc, helper, helpers, lib, model, types, client, api, shared` or `v<N>` | Call (pack Q11 (a)). CRC#imports: "except to avoid a name collision"; U#import-aliasing: "must be used if the package name does not match the last element of the import path"; GD#import-renaming allows "an uninformative name (e.g. util or v1)". 5/6/4 p, 8/3/4 t before the allowances; how many of the 19 OpenTelemetry aliases (4) and (1) cover is measured by the builder |
| D216 | Partial covers | godox, importas `no-extra-aliases`, nonamedreturns and whitespace `multi-if`/`multi-func` are **not enabled**. On every PARTIAL row the new analyzer reports only the missing clause (D176) | Call (pack Q12). Each was verified by run to fire on the evidence line and also on code the canon allows: godox on DC#notes' own `TODO(user1):`; importas on GD's collision renames; nonamedreturns on CRC's `(lat, long float64, err error)`; whitespace accepts the line break and asks for a blank line |
| D217 | UP-30 shape | In doc comments only: `@deprecated` (any case), and `Deprecated: ` mid-paragraph right after a sentence end (`. Deprecated: `) | Call (pack Q13). DC#deprecations. gocritic `deprecatedComment` skips mid-line notices on purpose; the sentence-end anchor avoids the self mention in `analyzers/typealias/doc.go:4`. Doc comments only, so the fixture's own annotation comments (`// UP-30: @deprecated`) are not read |
| D218 | UP-98 forms | Report a function or method **declaration** whose parameter list or results span lines; an `if`, `for` or `switch` header broken outside every composite and function literal it contains; a `case` list whose first expression is on the `case` line and continues onto later lines. Call sites and the GD form (`case` alone, every expression indented) are not reported | Call (pack Q14). GD#function-formatting, GD#conditionals-and-loops. Upper bounds: signatures 8/0/15 p, 0/0/3 t; conditions 1/1/0 p, 1/2/6 t, self 5/1; cases 0/2/2, self 4 |
| D219 | UP-100 `error` results | `err error` is not a repeat; other results whose name equals their type's name are reported, with a "rename" message | Call (pack Q15). GD#named-result-parameters: naming is "always acceptable … if its value must be changed in a deferred closure", and telling that use apart needs flow analysis. Design §8.5: revive `confusing-results` wants names |
| D220 | UP-94 filter | Report only when neither branch's right-hand side mentions the variable and the else value (the new default) is call-free | Call (pack Q16). D135: a suggested rewrite never changes behaviour; an eager default changes cost and side effects. 1/0/4 p → 0/0/1 after the filter |
| D221 | UP-117 | `fatalloop` loses its `if err != nil { t.Fatal }` setup exemption inside a non-subtest loop over table rows whose body reads a `want*` field of the row. RULES.md's "statically indistinguishable from setup" is reworded | Call (pack Q17). TC#keep-going: setup belongs "before the test loop"; inside it, a failure that "affect[s] a single entry" is `t.Error` + `continue`. 0/0/1 t, self 3 t, all true positives |
| D222 | `pkgdocfile` in the upstream catalogue | The upstream catalogue run (`upstreamLines` in `e2e/e2e_test.go`) lints with `configWithDisable(t, "[pkgdocfile]")` instead of the raw config | Call. Nearly every upstream fixture keeps its package doc in `upNNN.go` (probe: about 120 lines), all incidental. GS-39 is a go-standards row with no UP fixture; its evidence is the analyzer's tests and its `e2e/testdata/current` case. The catalogue measures UP evidence |
| D223 | New and extracted helpers (D170 pattern) | **New** `testident.Table` (slice A, with `subtestname`); **new** `internal/nameident` (slice B, with `namecase`); **extracted** `internal/docident` from `typealias` and `testdouble` (slice B, `Kind: refactor`). Each lands with its first consumer | Call. DRY tier A: "the rows a table test ranges over" has three consumers (`subtestname`, `tablerow`, `fatalloop`); "the words of a MixedCaps name" three (`namecase`, `recvname`, `namerepeat`); "the doc comment go/doc reads for a spec" gets its third reader (`docphrase`), the extraction point the slice 5c follow-ups named |
| D224 | UP-15 exception | `namerepeat` skips `limitStr` when `limit` is declared in the same scope | Call (pack UP-15). GD#repetitive-with-type: "If the value appears in multiple forms, this can be clarified … with the underlying representation" (`limitStr`, `limit`) |
| D225 | UP-24 shape | Report a **commented** blank import in a non-`main`, non-test file; the uncommented case stays revive `blank-imports`; `_ "embed"` is exempt in a file with a `//go:embed` directive | Call (pack UP-24). GD#import-blank-import-_ forbids library blank imports "even if the library indirectly depends on them"; revive accepts a commented one. 2/0/0 p (stormglass `time/tzdata`, `modernc.org/sqlite`) |
| D226 | UP-120 message | "compare the whole value" or "compare the decoded values"; never names go-cmp | Call. go-cmp is declined (UP-119, D23) |
| D227 | Fixture amendments (D66, D198) | `up005`, `up117` and `up120` gain the decided shape their fixture lacks; `up049`, `up050`, `up068` (two files) and `up059` get doc wording that no new rule reports (§6.1). Beyond §6.1, a builder may amend a fixture's non-evidence text only when every existing golden line keeps its rule and `file:line`, and lists the edit in the task report. A D185 `//nolint:tricorder` is never placed on a line that carries another rule's golden line, since it silences every tricorder rule on the line (RULES.md:52) | Call; gate 1 B1–B3. Without the first three, `namecase`'s unexported `gRPC`/`iOS` forms, the D221 extension and `fieldcompare`'s three-field threshold have no evidence; without the doc edits, `cmddoc` and `docphrase` fire on comment-only lines (no trailing `//nolint` possible) or on `refrecv`'s evidence line. Verified: §6.1's edits, linted with the baseline, add no line from any enabled linter and move no golden line |
| D228 | `subtestname` names and Appendix F | Underscores replace spaces in the renamed subtests (`empty_base_and_override`), which is what `go test` prints for them; `docs/proposed/go-standards.md` Appendix F renames its four rows that way (D167) | Call. GD#subtest-names: "The test runner replaces spaces with underscores" |
| D229 | `canonmethod` names | EG's five canonical names `Read`, `Write`, `Close`, `Flush`, `String` with their std signatures, plus `ToString` | Call. EG#interface-names lists those five "and so on" and names `ToString`; govet `stdmethods` (enabled) already covers `ReadByte`, `WriteTo`, `Seek`, `Format`, `MarshalJSON` and the rest of its list |
| D230 | Versions | Slice 5dg-a's local merge is tagged `v0.3.0` (77 rules), slice 5dg-b's `v0.4.0` (91 rules), signed and local; pushing either needs jacaudi's word | Call. The lean plan: "later slices ship as minor releases" |
| D231 | Run contract | §9 | Phase 5 design §15 with D202, adapted to D203–D204. Commit signing keeps §15's unsigned-then-re-sign fallback: jacaudi chose it over the feature-workflow skill's pause |

## 4. Helpers

### 4.1 `testident.Table` (slice A, task A1)

Added to `internal/testident` (package doc gains: "and the rows of a table-driven test").

```go
// Table is a table-driven test's row set: the composite literals a range
// statement iterates over, the row struct type, and the loop's variables.
type Table struct {
	Rows  []*ast.CompositeLit // one per row, in source order
	Keys  []ast.Expr          // a map table's keys, parallel to Rows; nil otherwise
	IsMap bool                // the table is a map literal
	Row   *types.Struct       // the row type's underlying struct
	Key   *types.Var          // nil for `for _, tt := range`
	Value *types.Var          // the row variable (`tt`)
}

// TableOf reports the table rng ranges over: a slice, array or map
// literal of struct rows, either written in the range expression or held
// in a local variable whose only value is that literal (varident.SoleValue
// over body).
func TableOf(info *types.Info, body *ast.BlockStmt, rng *ast.RangeStmt) (Table, bool)

// Field returns the expression row gives field name, keyed or positional,
// or nil when the row leaves it zero.
func (t Table) Field(row *ast.CompositeLit, name string) ast.Expr
```

`&T{…}` rows (slice of pointers) count; a map literal's rows are its values and its keys are in
`Keys`. A row that is not a
composite literal (a call, a variable) makes `TableOf` return false, so no rule guesses.

### 4.2 `internal/nameident` (slice B, task B9)

Package doc: "Package nameident splits a Go identifier into the words its MixedCaps spelling
marks."

```go
// Words splits name at case changes and underscores. A run of upper-case
// letters is one word, except that its last letter starts the next word
// when a lower-case letter follows (HTTPServer: HTTP, Server). Digits stay
// with the word before them, and a digit followed by an upper-case letter
// ends the word (s3Dest: s3, Dest).
func Words(name string) []string
```

The digit rule is the probe's fix (pack §7): without it `s3Dest` is one word and `recvname`
reports five false hits in fleet-cli.

### 4.3 `internal/docident` (slice B, task B1, `Kind: refactor`)

Package doc: "Package docident finds the doc comments go/doc reads."

```go
// Of returns spec's doc comment: the spec's own, or its declaration's
// when the spec has none, as go/doc/reader.go readType does for types.
// spec is an *ast.TypeSpec or *ast.ValueSpec; for values it gives the
// comment a reader sees above the name, which go/doc's readValue (decl
// only) can drop.
func Of(gd *ast.GenDecl, spec ast.Spec) *ast.CommentGroup

// PackageDocs returns the non-test, non-generated files of files that
// carry a package doc comment, in the order given.
func PackageDocs(files []*ast.File) []*ast.File
```

`typealias.doc` and `testdouble.doc` are deleted and their call sites call `docident.Of`; their
goldens and tests do not change (the A/B and the critic check that). `PackageDocs` lands in B2
with its first consumer, `pkgdocfile`.

## 5. Rules

Every rule: report-only (D154); message form `"<what is wrong>; <what to do> (<source>)"`
(D172), the source written out in the shipped rules' readable form, not as a code (gate 1 S1):
`(Google style: <topic>)`, `(Google best practices: <topic>)`, `(Uber: <topic>)`,
`(Effective Go: <topic>)`, `(Go code review comments: <topic>)`, `(Go test comments: <topic>)`,
`(Go doc comments: <topic>)`, `(go-standards §<n>)`, where `<topic>` is the anchor's words (the
messages below give each one); `_test.go` files checked unless **Files** says otherwise (D173); module-mode layout
`analyzers/<rule>/{<rule>.go,doc.go,<rule>_test.go,testdata/…}`; registered in `All()`
alphabetically; `Doc` is a one-sentence title, a blank line, then detail
(`TestDocTitlesAreOneSentence`). Each rule's `e2e/testdata/current/<rule>.go` case is chosen so
that no other enabled linter or rule fires on it; any line a new rule adds to an existing
`current` case goes into `current/expected.txt`, never behind a suppression (5c's rule; gate 1
S6: `recvname` fires on `current/buildererr.go:8, 13`, and `cmddoc`'s case must be a `package
main` with no version variables, or `versionvars` fires). **Evidence** names the golden lines the rule adds in
`e2e/testdata/upstream` (§6.2). **Self** is the go-tricorder code the rule's commit fixes so
self-lint stays at 0 (D184).

### Slice 5dg-a: function bodies

#### 5.1 `subtestname` (UP-121; D167, D228)

- **Reports:** a `t.Run` or `b.Run` call (`testident.Method`) whose name argument is a constant
  string, or `tt.<field>` where `tt` is the row variable of `testident.TableOf` and the field is a
  constant string in a row, or the key variable of a map table (`Table.IsMap`) whose row keys
  are constant strings (gate 1 S10), when the string contains a space, `/`, or a rune that is not
  `unicode.IsPrint`. One diagnostic per offending string, at the constant (the row's field or
  key expression for table names); the message names the first of space, slash, non-printing
  that the string contains.
- **Files:** `_test.go` only.
- **Message:** `subtest name %q contains a space; name subtests without spaces, slashes or non-printing characters (Google style: subtest names)`, with "a slash" or "a non-printing character" in place of "a space".
- **Interplay:** tparallel, paralleltest and thelper check other things (verified by run).
- **Evidence:** `up121/up121_test.go:15, 16, 17`.
- **Churn:** constant 18/15/108 spaces, 1/0/0 slash; table 28/108/86 spaces, 0/7/3 slash; about
  375 corpus renames (D167 said about 350). **Self:** 32 table names renamed per D228.
- **Also:** `docs/proposed/go-standards.md` Appendix F's rows become `empty_base_and_override`,
  `override_wins_on_conflict`, `disjoint_keys_are_merged`, `nil_override_preserves_base`, with a
  §17 Changelog row (D228).

#### 5.2 `tablerow` (UP-116, UP-123)

- **Reports (UP-116):** the key variable of a range over a slice or array `testident.TableOf`
  table (not a map: a map key is the row's name, which TC#identify-the-input asks for; gate 1 B4)
  when every
  use of it is inside the arguments of a `t`/`b` `Error*`, `Fatal*`, `Log*` or `Skip*` call, or
  the name argument of `t.Run`. At the key.
- **Reports (UP-123):** a func-typed field of a row struct declared in the same test file, when
  the loop body (or a `t.Run` literal in it) calls `tt.<field>`. At the field declaration in the
  struct type. The bools clause is declined (D168).
- **Files:** `_test.go` only.
- **Messages:** `table row is identified by its index %s; print the inputs or name the row instead (Go test comments: identify the input)`; `table field %s is a function the loop calls; put the logic in the loop or write separate tests (Uber: test tables)`.
- **Evidence:** `up116/up116_test.go:15`, `up123/up123_test.go:23`.
- **Churn:** index 0/0/0 p, 7/0/8 t; func fields 0/2/2 t. **Self:** 1 index (t) and the 2 func
  fields at `snippetenums_test.go:44, 102`.

#### 5.3 `fatalloop` extension (UP-117; D221)

- **Changes:** `fatalloop`'s `isSetup` exemption (`if err != nil { t.Fatal… }`) does not apply in
  a loop that is not a `t.Run` subtest when the loop is a range over a `testident.TableOf` table
  and its body reads a field of the row variable whose name starts with `want`. Everything else
  in `fatalloop` is unchanged; its existing message is used.
- **Kind:** `rewrite` (`analyzers/fatalloop/fatalloop.go`, its tests and testdata).
- **Evidence:** `up117/setup_test.go:19`, the file §6.1 adds (D227).
- **Churn:** 0/0/1 t (diyddns `store/migration008_test.go:143`). **Self:** 3, at
  `internal/stmtident/stmtident_test.go:113, 117, 140`.
- **RULES.md:** UP-117's Enforced-by cell drops "statically indistinguishable from setup" (§7).

#### 5.4 `gotwant` (UP-115)

- **Reports:** a stdlib `t`/`b`/`tb` `Error`, `Errorf`, `Fatal` or `Fatalf` call whose format
  (through `printident.Split`; `Requires: printf.Analyzer`) or, for the non-`f` forms, first
  operand is a constant string that (a) contains `expected` or `actual` as a whole word, any case,
  or (b) has `want` before `got` as whole words. A whole word is a maximal run of letters; a run
  followed by `.` and a letter is part of a file name and does not count (gate 1 S3: `e2e_test.go:148,
  190` print "expected.txt"). One diagnostic per call, at the call; (a) wins.
- **Skips:** testify calls (testifylint `expected-actual` is enabled and covers them; verified by
  run).
- **Files:** `_test.go` only.
- **Message:** `failure message says "expected"; print got before want, using the words got and want (Go test comments: got before want; Google style: got before want)`; for (b) `failure message prints want before got; …`.
- **Evidence:** `up115/up115_test.go:10, 17`.
- **Churn:** wording 103/34/129, order 2/10/25, about 300 lines. **Self:** 0.

#### 5.5 `fieldcompare` (UP-120; D226)

- **Reports:** (a) in one test function, comparisons `a.F op b.F` (`==`/`!=`) between the same two
  variables `a` and `b` on three or more distinct fields (design §8.2's threshold), once, at the
  first; (b) `bytes.Equal(x, y)` where both `x` and `y` are locals assigned from
  `encoding/json` `Marshal`/`MarshalIndent` results in the function, at the `bytes.Equal` call.
- **Files:** `_test.go` only.
- **Messages:** `compares %d fields of %s and %s one by one; compare the whole value (Go test comments: compare full structures)`; `compares JSON bytes; compare the decoded values (Go test comments: compare stable results)`.
- **Known false positives:** GD#full-structure-comparisons' exception for irrelevant fields
  (D153).
- **Evidence:** `up120/up120_test.go:20` and `:34` (§6.1's amendment adds field `Z` on line 12).
- **Churn:** fields 0/1/8, bytes 0/0/1. **Self:** 0.

#### 5.6 `emptyslice` (UP-87; D208)

- **Reports:** `x == nil` or `x != nil` (either operand order) where `x` is an identifier whose
  type is an unnamed slice type (`*types.Slice`, not a named type), whose object is a parameter or
  a local variable of the enclosing function, and no assignment or definition of which in that
  function has a call expression on its right-hand side (multi-value assignments included).
- **Message:** `tests slice emptiness with %s; use len(%s) == 0 (Uber: nil is a valid slice)`.
- **Interplay:** revive `enforce-slice-style` reports the `[]T{}` clause; no shared line.
- **Known false positives:** JSON normalisation `if s == nil { s = []T{} }` (where `len` works
  too).
- **Evidence:** `up087/up087.go:14`.
- **Churn:** 0/1/0 p after the narrowing. **Self:** 0–4 by the probe's raw shape; the builder
  measures the narrowed shape and fixes what remains.

#### 5.7 `ifassign` (UP-94, UP-95; D209, D220)

- **Reports (UP-94):** `if c { x = A } else { x = B }` with exactly one assignment statement in
  each branch, both to the same identifier `x` (same object, plain `=`), no `else if`, no init
  statement; neither `A` nor `B` mentions `x` (`stmtident.Mentions`); `B` is call-free
  (`exprident.CallFree`). At the `if`.
- **Reports (UP-95):** a `:=` statement on a single line whose declared variables, ignoring `_`
  (go/types records `_` with the operand's type; gate 1 S4), are at least one and all of type
  `error`, immediately followed in the same block by an `if` without an init statement whose
  condition uses them, when none of them is used after that `if` statement. At the assignment.
- **Messages:** `assigns %s in both branches; assign the else value first and drop the else (Uber: unnecessary else)`; `%s is used only by the next if; declare it in the if statement (Uber: reduce scope of variables)`.
- **Evidence:** `up094/up094.go:7`, `up095/up095.go:17`.
- **Churn:** UP-94 0/0/1 p; UP-95 4/1/2 p, 29/14/30 t. **Self:** UP-95 0/2.

#### 5.8 `rawstring` (UP-96)

- **Reports:** (a) an interpreted string literal with at least one escape, whose only escapes are
  `\"` and `\\`, and whose value contains no backtick and no newline; (b) a constant whose value
  is a `+` chain of two or more interpreted literals each ending in `\n`.
- **Skips:** struct tags (already raw), import paths, and a literal in which an escaped quote is
  next to a `%` verb (`"open \"%s\": %w"`): printfstyle's UP-106 advises `%q` there (gate 1 B2,
  `up106/up106.go:18`). Reported (b) at the chain's first literal.
- **Messages:** `string literal escapes quotes or backslashes; use a raw string literal (Uber: use raw string literals to avoid escaping)`; `multi-line constant is built from \n-terminated literals; use a raw string literal (Google best practices: constant strings)`.
- **Interplay:** printfstyle (UP-106) owns quoted verbs; gocritic has no raw-string check
  (verified by run).
- **Evidence:** `up096/up096.go:5, 8, 11`.
- **Churn:** (a) 2/0/2 p, 10/9/35 t; (b) 0/0/0. **Self:** 0/2.

#### 5.9 `yodaconst` (UP-97)

- **Reports:** `==` or `!=` whose left operand is a named constant (an identifier or qualified
  identifier resolving to `*types.Const`) and whose right operand is not constant.
- **Interplay:** gocritic `yodaStyleExpr` and ST1017 report the literal case; this reports only
  named constants (D216), so no shared line.
- **Message:** `constant %s is on the left of the comparison; put the variable on the left (Google style: conditionals and loops)`.
- **Evidence:** `up097/up097.go:14`.
- **Churn:** 0/0/0, self 0.

#### 5.10 `linebreak` (UP-98; D218)

- **Reports:** (a) an `*ast.FuncDecl` whose type-parameter list, parameter list or result list
  spans more than one line, at the function name; (b) an `if`, `for` or `switch` statement whose header (init, condition, post or tag) has a
  line break outside every `*ast.CompositeLit` and `*ast.FuncLit` it contains; (c) a `case` clause
  whose first expression is on the `case` keyword's line and whose last expression is on a later
  line.
- **Skips:** call sites, function literals' signatures, a `case` whose expressions all start on
  lines after the `case` keyword (GD's long-case form).
- **Messages:** `signature of %s is broken across lines; keep it on one line (Google style: function formatting)`; `%s condition is broken across lines; keep it on one line, extracting locals if it is long (Google style: conditionals and loops)`; `case list continues from the case line; keep it on one line, or put every expression on its own indented line (Google style: conditionals and loops)`.
- **Interplay:** whitespace `multi-if`/`multi-func` is not enabled (D216).
- **Evidence:** `up098/up098.go:5, 12, 22`.
- **Churn:** upper bounds in D218. **Self:** conditions 5/1 and cases 4, fixed in the task.

#### 5.11 `resultname` (UP-100; D219)

- **Reports:** a named result whose name equals, case-insensitively, the name of its type's named
  type after pointer removal (`node *Node`, `db *sql.DB`), unless the type is `error`.
- **Interplay:** nakedret reports the naked-return clause; revive `confusing-results` wants names,
  so the message says rename.
- **Message:** `result %s repeats its type %s; rename it (Go code review comments: named result parameters)`.
- **Evidence:** `up100/up100.go:12`.
- **Churn:** 1/0/0 p, 0/0/1 t. **Self:** 1 (`stmt ast.Stmt`, `analyzers/newval/newval.go:112`).

### Slice 5dg-b: declarations and comments

#### 5.12 `pkgdocfile` (GS-39; D157, D222)

- **Reports:** a package (its non-test files) whose package doc comment is in a file other than
  `doc.go` (`docident.PackageDocs`). At that comment. `package main` included; no single-file
  exemption (D157); generated files skipped.
- **Files:** non-test files only (an external `_test` package's doc is not a package doc).
- **Message:** `package doc is in %s; move it to doc.go (go-standards §11.2)`.
- **Interplay:** godoclint `require-pkg-doc` reports a package with no doc; `single-pkg-doc`
  reports two.
- **Evidence:** none in the upstream catalogue (D222); analyzer tests and its `current` case.
- **Churn:** 16/19/24 packages. **Self:** 0.

#### 5.13 `cmddoc` (UP-28; D158)

- **Reports:** a `package main` doc comment (`docident.PackageDocs`) whose first word is not the
  command name capitalized: the base name of the package directory with its first letter upper
  case (`diyddns-client` → `Diyddns-client`). At the doc comment's first line, a comment-only
  line no trailing `//nolint` can reach: the four upstream fixtures whose docs open "Command …"
  are reworded by §6.1 (gate 1 B1).
- **Message:** `command doc starts with %q; begin it with the command name, %s (Go doc comments: commands)`.
- **Interplay:** godoclint, revive `package-comments` and ST1000 skip `package main`
  (`pkg_doc.go:67-68`).
- **Evidence:** `up028/mainform/main.go:1`.
- **Churn:** 1/0/2. **Self:** `docs/proposed/snippets/cmd/server/doc.go:1` (D158's snippet fix).

#### 5.14 `docphrase` (UP-29, UP-30, UP-31; D166, D210, D217)

- **Reports (UP-29):** a documented function or method with exactly one result, of the
  predeclared `bool` type: (a) its doc contains, case-insensitively with whitespace collapsed,
  `returns true if`, `returns true when`, `returns whether` or `whether or not`; else (b) its
  name is exported and its doc lacks `reports whether`. At the function name. `up059/up059.go:25`
  (`Has`, `refrecv`'s evidence line) is kept clean by §6.1's doc edit, not by a suppression
  (gate 1 B2).
- **Reports (UP-30):** in a doc comment (package, declaration or spec, via `docident.Of`), within
  one comment line (lines are not joined, unlike UP-29; gate 1 S5: joined, `up030.go:23` would
  match): `@deprecated` in any case, or `Deprecated: ` right after a sentence end (`. `) on the
  same line. At that line.
- **Reports (UP-31):** in any comment, a line whose text starts with one of the markers `TODO`,
  `FIXME`, `BUG`, `XXX`, `HACK` followed directly by `:` and a non-empty body (no `(uid)`). The
  list is fixed, not "any upper-case word": it is what the probe measured (`probe/main.go:174`),
  and a wider match would fire on `// DEPRECATED:` (gocritic's UP-30 evidence at
  `up030/up030.go:6`, where a trailing `//nolint` cannot suppress it), `NOTE:` and `WARNING:`
  (builder check). A marker with no body (`// FIXME`) is gocritic `todoCommentWithoutDetail`'s.
  At that comment line.
- **Messages:** `doc says %q; describe a bool result with "reports whether" (Go doc comments: functions)`; `doc of %s does not say "reports whether"; describe a bool result with it (Go doc comments: functions)`; `deprecation notice is not a paragraph starting "Deprecated: "; start a new paragraph with it (Go doc comments: deprecations)`; `note %s: has no owner; write %s(owner): (Go doc comments: notes)`.
- **Interplay:** gocritic `deprecatedComment` and godoclint `deprecated` report the other UP-30
  forms; gofmt the UP-31 headings, code blocks and lists; godox is not enabled (D216).
- **Known false positives:** UP-29 (b) on an exported bool whose doc says what it does in other
  words ("Sent reports a successful delivery", diyddns); UP-31 on a test's
  `// TODO: implement …` placeholder.
- **Evidence:** `up029/up029.go:5, 8`; `up030/up030.go:16, 19`; `up031/note.go:5`.
- **Churn:** UP-29 0/2/1; UP-30 0/0/0; UP-31 0/0/0 p, 3/0/0 t. **Self:** 0.

#### 5.15 `ctorname` (UP-13, EG-N6; D205)

- **Reports:** an exported top-level function whose words (`nameident.Words`) are `New`, then
  words that spell the package name case-insensitively as whole words (`postgres.NewPostgresWriter`
  yes; `log.NewLogger` no: `Logger` is not `log`), then the rest. When the rest is empty and the
  package exports exactly one type, named after the package, the advice is `New` (EG-N6);
  otherwise `New<rest>` (UP-13). With no rest and more than one exported type, the advice is
  still `New`, and the message says so.
- **Skips:** `package main`; test files.
- **Messages:** `constructor %s repeats the package name; call it New (Effective Go: package names)`; `%s repeats the package name; call it New%s (Google style: repetitive with package)`.
- **Interplay:** revive `exported` reports names that start with the package name, not `New…`.
- **Evidence:** `up013/widget/widget.go:11`.
- **Churn:** 2/1/0 (`postgres.NewPostgresWriter`, `prometheus.NewPrometheusWriter`,
  `index.NewIndexCmd`; gate 1, kept by jacaudi), self 0.

#### 5.16 `namecase` (UP-4, UP-5; D165)

- **Reports (UP-4):** a constant whose name is `k` or `K`, then an upper-case letter, then a
  lower-case letter (`kMaxSize`, `KMaxUsersPergroup`, GD's two examples), so `KB` and `K8s` are
  not reported (gate 1 S9).
- **Reports (UP-5):** an identifier with a word (`nameident.Words`) equal, case-insensitively, to
  `ddos` that is spelled neither `DDoS` nor, as the first word of an unexported name, `ddos`; and
  an unexported identifier that starts with `grpc` or `ios` followed by an upper-case letter or
  the end (wants `gRPC…`, `iOS…`). Forms revive `var-naming` (extra `DB`, `IOS`, `GRPC`) and ST1003
  report are not reported again; the builder checks the fixture for shared lines.
- **Messages:** `constant %s has a k prefix; use MixedCaps without it (Google style: constant names)`; `%s spells %s; write %s (Google style: initialisms)`.
- **Evidence:** `up004/up004.go:7`; `up005/up005.go:17, 27, 28` (27 and 28 from §6.1).
- **Churn:** 0/0/0, self 0.

#### 5.17 `recvname` (UP-1; D212)

- **Reports:** (a) a receiver named `me`; (b) a receiver of one or two letters whose first letter,
  case-insensitively, is not the first letter of any word (`nameident.Words`) of the receiver's
  base type name. (b) skips `w` when the type's method set implements `io.Writer` or
  `http.ResponseWriter`, and `r` when it implements `io.Reader`. Unnamed and `_` receivers, and
  names longer than two letters, are revive `receiver-naming`'s. A receiver reported under (a) is
  not also reported under (b): one diagnostic per receiver.
- **Messages:** `receiver name me is generic; use a one or two letter abbreviation of %s (Go code review comments: receiver names)`; `receiver %s does not abbreviate %s; use a one or two letter abbreviation of the type (Google style: receiver names)`.
- **Known false positives:** a role letter instead of the type's (`h` for a handler type, `f` for
  a fake), as in 8 of the 16 corpus hits; suppress with a reason (D153).
- **Evidence:** `up001/up001.go:14, 32`.
- **Churn:** 0/0/5 p, 3/0/8 t. **Self:** 1 (`f nonNil`); in `e2e/testdata/current`,
  `buildererr.go:8, 13` (`b *Shape`) go into `current/expected.txt` (§5 preamble).

#### 5.18 `namerepeat` (UP-14, UP-15; D164, D224)

- **Reports (UP-14):** a method whose name contains, as a contiguous run of words, all the words
  of its receiver's base type name (`(c *Config) WriteConfigTo`). Skips methods that satisfy an
  imported interface (`ifaceident.Foreign`).
- **Reports (UP-15):** a variable, constant or parameter of a predeclared basic type whose last
  word is that type's name or short form (`String`/`Str`, `Int`, `Bool`, `Float`, `Byte`, `Rune`)
  and whose name has another word before it, unless the name without that last word is also
  declared in the same scope (D224).
- **Messages:** `method %s repeats its receiver type %s; drop it from the name (Google best practices: avoid repetition)`; `%s repeats its type %s; drop the suffix (Google style: repetitive with type)`.
- **Evidence:** `up014/up014.go:10`, `up015/up015.go:9`.
- **Churn:** 0/0/0, self 0.

#### 5.19 `getter` (UP-6, EG-N8; D161, D213)

- **Reports:** a function, method or interface method whose name is `Get` or `get` followed by an
  upper-case letter, digit or underscore.
- **Skips:** methods that satisfy an imported interface (`ifaceident.Foreign`); concrete methods
  whose signature a same-package interface fixes (`ifaceident.Local`, applied to concrete methods
  only, never to the interface's own method, which it would match; reported at the interface,
  D213); functions with an `http.ResponseWriter` or `*http.Request` parameter (HTTP GET).
- **Message:** `%s has a Get prefix; name it after what it returns (Effective Go: getters; Google style: getters)`.
- **Evidence:** `up006/up006.go:8`.
- **Churn:** 2/5/15 p and 2/0/4 t not fixed by any interface; interface methods 0/5/3. **Self:**
  0 (`plugin.GetLoadMode` satisfies golangci's `register` interface and is skipped).

#### 5.20 `canonmethod` (UP-8, EG-N11; D213, D229)

- **Reports:** a method or interface method named `Read`, `Write` (`func([]byte) (int, error)`),
  `Close`, `Flush` (`func() error`) or `String` (`func() string`) with any other signature; and a
  method named `ToString` (wants `String() string`).
- **Skips:** as `getter` (Foreign, Local).
- **Message:** `%s has a canonical method name but signature %s; use the signature %s or another name (Effective Go: interface names)`.
- **Interplay:** govet `stdmethods` checks other names.
- **Known false positives:** a std-style `Close()` or `Flush()` with no result in a type that
  implements no interface (std's `httptest.Server.Close`, `csv.Writer.Flush`); reported by design,
  since `up008/up008.go:25` (`Close()`) is the fixture's own evidence; suppress with a reason
  (D153).
- **Evidence:** `up008/up008.go:10, 16, 19, 22, 25, 28`.
- **Churn:** 10/1/0 p (stormglass sink writers' `Flush(ctx) error`/`Close(ctx) error`; std's
  precedent is `http.Server.Shutdown(ctx)`), interface declarations 2/0/0. **Self:** 0.

#### 5.21 `ifacename` (UP-7, EG-N10; D211)

- **Reports:** a named interface type with exactly one method, no embedded elements and no type
  terms, whose name does not end in `er` or `or`.
- **Message:** `one-method interface %s is not named with -er; name it with an agent noun built from its method %s (Effective Go: interface names)` (no generated suggestion: `Close`+`er` is not `Closer`; gate 1 S8).
- **Known false positives:** role nouns in the std style (`FS`, `Source`, `Clock`); suppress with
  a reason (D153).
- **Evidence:** `up007/up007.go:5`.
- **Churn:** 3/1/4. **Self:** 0.

#### 5.22 `printfname` (UP-20; D169, D214)

- **Reports:** a function or method declared in the package whose `printf.Result.Kind` is
  `KindPrintf` or `KindErrorf` (`Requires: printf.Analyzer`) and whose name does not end in `f`.
- **Config:** `goprintffuncname` is removed from `config/golangci.yml`'s enabled linters, with a
  comment naming `printfname`. RULES.md SR-3's Enforced-by cell (`thelper`, `goprintffuncname`)
  becomes `thelper`, tricorder `printfname` (gate 1 S7).
- **Message:** `%s is a printf wrapper; end its name with f (Uber: naming printf style functions)`.
- **Evidence:** `up020/up020.go:10` (replacing goprintffuncname's line) and `:18`.
- **Churn:** 1/0/0 plus goprintffuncname's 0/1/0. **Self:** 0.

#### 5.23 `importalias` (UP-21, UP-22; D168, D207, D215)

- **Reports (UP-21, consistency):** within the package, an import path renamed to two or more
  different aliases; at **every** spec of that path, each naming the other aliases. No spec is
  chosen as the reference, so the result does not depend on file order.
- **Reports (UP-21, `pkg` suffix):** a rename allowed only by D215 (3) whose alias does not end
  in `pkg`.
- **Reports (UP-22):** a rename (not `_` or `.`, and not the package's own name, which is revive
  `redundant-import-alias`'s) that none of D215's allowances covers.
- **Messages:** `%s is imported as %s here and %s in %s; use one name (Google style: import renaming)`; `alias %s avoids a local name; call it %spkg (Google style: import renaming)`; `import %s is renamed to %s without a collision; drop the alias (Go code review comments: imports)`.
- **Interplay:** revive `import-alias-naming` checks the alias spelling; importas checks the `pb`
  rule; importas `no-extra-aliases` is not enabled (D216).
- **Known false positives:** `sdklog`, `otellog` (`pkg` suffix, 0/0/2 t).
- **Evidence (7 lines):** `up021/resolve.go:3` twice (consistency; `pkg` suffix, since `nurl`
  avoids the local `url`); `up021/up021.go:5` twice (consistency; UP-22, `u` avoids nothing);
  `up021/up021.go:6` and `:8` (UP-22: `str_conv` and `dur` avoid nothing; these lines already
  carry revive `import-alias-naming` and importas findings, which judge the alias's spelling, not
  whether it is needed); `up022/up022.go:5`. All are predicted golden lines, none a D185
  suppression.
- **Churn:** UP-22 5/6/4 p, 8/3/4 t before the allowances. **Self:** 0.

#### 5.24 `blankimport` (UP-24; D225)

- **Reports:** a blank import that has a doc or line comment, in a non-test file of a package
  other than `main`, except `_ "embed"` in a file with a `//go:embed` directive.
- **Message:** `blank import of %s in a library package; move it to package main or a test (Google style: blank imports)`.
- **Evidence:** `up024/up024.go:10`.
- **Churn:** 2/0/0 p. **Self:** 0.

#### 5.25 `examplefile` (UP-33)

- **Reports:** a top-level function named `Example`, `Example_<suffix>` or `Example<Upper>…`, with
  no receiver, parameters or results, in a non-test file.
- **Message:** `example %s is in a production file; move it to a _test.go file (Google style: examples)`.
- **Evidence:** `up033/up033.go:8`.
- **Churn:** 0/0/0, self 0.

#### 5.26 UP-17 (config, D206)

`config/golangci.yml` revive `package-naming` `user-defined-bad-names` gains the twelve names,
appended after the existing five in D206's order (the existing list is not alphabetical). **Evidence:** `revive/package-naming up017/count/count.go:2`.

## 6. Upstream evidence

### 6.1 Fixture amendments (D227)

Every edit below was applied to a copy of `e2e/testdata/upstream` and linted with
`config/golangci.yml` at `99243cc`: no enabled linter adds a line, and no golden line moves
(gate 1 B3 found the first draft's package-level `var`s added `gochecknoglobals` and `unused`
lines). Lines are 1-based after the edit.

- **`up005/up005.go`:** append after line 23 (a blank line, then lines 25–30):

  ```go
  // Ports returns the default ports.
  func Ports() int {
  	grpcServer := 1 // UP-5: unexported gRPC (want gRPCServer)
  	iosVersion := 2 // UP-5: unexported iOS (want iOSVersion)
  	return grpcServer + iosVersion
  }
  ```

  Evidence lines 27 and 28.
- **`up117/setup_test.go`** (new file, so `up117_test.go:17` keeps its line):

  ```go
  package up117

  import (
  	"strconv"
  	"testing"
  )

  func TestDoubleParsed(t *testing.T) {
  	tests := []struct {
  		give string
  		want int
  	}{
  		{give: "1", want: 2},
  		{give: "2", want: 4},
  	}
  	for _, tt := range tests {
  		n, err := strconv.Atoi(tt.give)
  		if err != nil {
  			t.Fatal(err) // UP-117: a setup-shaped Fatal for one table entry
  		}
  		if got := double(n); got != tt.want {
  			t.Errorf("double(%d) = %d, want %d", n, got, tt.want)
  		}
  	}
  }
  ```

  Evidence line 19.
- **`up120/up120_test.go`:** after line 11 (`Y int ...`) insert ``Z int `json:"z"` ``, and the
  condition (now line 20) becomes `if got.X != want.X || got.Y != want.Y || got.Z != want.Z {`,
  keeping its trailing comment. Evidence lines 20 and 34.
- **`up059/up059.go:24`:** `// Has reports membership.` becomes `// Has reports whether k is in s.`
- **`cmddoc` docs** (first word becomes the capitalized command name, nothing else changes):
  `up049/cmd/up049/main.go:1` "Command up049 plants" → "Up049 plants"; `up050/up050.go:1`
  "Command up050 plants" → "Up050 plants"; `up068/cmd/tool/main.go:1` "Command tool defines" →
  "Tool defines"; `up068/examples/demo/main.go:1` "Command demo defines" → "Demo defines".

### 6.2 Golden lines

`e2e/testdata/upstream/expected.txt` has 259 lines at `99243cc`. Each rule adds the **Evidence**
lines of §5. Slice 5dg-a adds 21 (`subtestname` 3, `tablerow` 2, `fatalloop` 1, `gotwant` 2,
`fieldcompare` 2, `emptyslice` 1, `ifassign` 2, `rawstring` 3, `yodaconst` 1, `linebreak` 3,
`resultname` 1): **280**. Slice 5dg-b adds 35 and removes 1 (`recvname` 2, `namecase` 4,
`getter` 1, `ifacename` 1, `canonmethod` 6, `ctorname` 1, `namerepeat` 2, UP-17 1, `printfname`
2 and goprintffuncname −1, `importalias` 7, `blankimport` 1, `cmddoc` 1, `docphrase` 5,
`examplefile` 1): **314**. An unpredicted new line is suppressed in its fixture under D185 and
listed in the task report; a predicted line that does not appear is a defect in the rule. The
fixtures are linted with the full baseline, so several new rules will also fire incidentally on
other fixtures' code; every such line is a D185 suppression, never a golden line. A D185
suppression is a trailing `//nolint:tricorder // <rule>: incidental, not UP-<n> evidence` on a
code line; golangci-lint honours `//nolint` only at the start of a comment, so a finding on a
comment-only line cannot be suppressed that way. A rule whose incidental line falls on a comment
line is narrowed in its task instead, and the task report says how. On amended fixture code
(§6.1) an unpredicted line from another linter means the planted code is rewritten (same lines,
same evidence) until that linter is silent; if that is impossible, the line is kept in the golden,
the count moves by one, and the task report lists it (5c addendum §6.2's rule).

## 7. RULES.md

- **TR rows:** generated from `All()` by `go test -run TestRulesTableIsCurrent -update .`; each
  rule's commit regenerates them. Its Source(s), Status and Phase cells are hand-written, in 5c's
  form: the rows' anchors in code form, then the decisions, then this addendum's section, e.g.
  `GD#subtest-names, TC#choose-human-readable-subtest-names; D167, D228; Phase 5dg addendum §5.1 | ENFORCED | P5`.
- **Row cells**, each in its rule's commit, under D74, D147 and D174 (a row whose only unreported
  shapes are declined is PARTIAL `—` with the declined shape named; a clause no static check can
  judge is noted, not counted):
  - **ENFORCED `P5` (28):** UP-116, UP-117, UP-121, UP-94, UP-96, UP-97, UP-98, UP-100, UP-1,
    UP-4, UP-5, UP-6, EG-N8, UP-7, EG-N10, UP-8, EG-N11, UP-13, EG-N6, UP-17, UP-20, UP-22,
    UP-24, UP-28, UP-30, UP-31, GS-39, and UP-33 with "packages have examples" noted as not
    static (D174).
  - **PARTIAL `—` (8):** UP-115 ("name the function", D168); UP-123 (branching bools, D168);
    UP-14 (param/result names, D164); UP-15 (named types, D164); UP-95 (non-`error` variables,
    D209); UP-29 (unexported functions without "reports whether", D210); UP-87 (named slice
    types, fields and call results, D208); UP-120 (fewer than three fields, design §8.2).
  - **PARTIAL `P6` (1):** UP-21 (module-wide consistency, D168).
  - Each row's **Enforced by** gains its analyzer or setting; UP-20 and SR-3 lose
    goprintffuncname (§5.22).
  - UP-117's Enforced-by cell drops "statically indistinguishable from setup" (D221).
- The header's decision range becomes D152–D231 and links this addendum.

## 8. Tasks, docs and done criteria

Each task is one commit with `task ci` green (D73), in this order. Each rule task writes its
analyzer, registers it in `All()`, adds its `e2e/testdata/current/<rule>.go` case and
`current/expected.txt` line, its fixture amendment (§6.1) and golden lines (§6.2), its RULES.md
cells (§7) and its self fixes (§5 **Self**). A helper lands in the task of its first consumer.

**Slice 5dg-a** (branch `feat/go-tricorder-phase5dg-a`): A1 `subtestname` + `testident.TableOf` +
Appendix F (D228); A2 `tablerow`; A3 `fatalloop` extension (`Kind: rewrite`); A4 `gotwant`;
A5 `fieldcompare`; A6 `emptyslice`; A7 `ifassign`; A8 `rawstring`; A9 `yodaconst`;
A10 `linebreak`; A11 `resultname`; A12 closing: roadmap (5dg-a done, links; rows open become 24),
the Phase 5 design's §8.2/§8.5 pointer already present, local merge, tag `v0.3.0`.

**Slice 5dg-b** (branch `feat/go-tricorder-phase5dg-b`, forked from `main` after 5dg-a merges):
B1 `docident.Of` extraction (`Kind: refactor`: `analyzers/typealias/typealias.go`,
`analyzers/testdouble/testdouble.go`); B2 `pkgdocfile` + `docident.PackageDocs` + D222's e2e change; B3 `cmddoc` + the
D158 snippet; B4 `docphrase`; B5 `examplefile`; B6 `blankimport`; B7 `importalias`; B8 UP-17
config; B9 `namecase` + `nameident`; B10 `recvname`; B11 `namerepeat`; B12 `getter`;
B13 `canonmethod`; B14 `ifacename`; B15 `ctorname`; B16 `printfname` + goprintffuncname off;
B17 closing: roadmap (Phase 5 done; the "Kept off the list" sentence loses goprintffuncname; the
unscheduled follow-ups gain the data-driven `pkgname` (D206) and the baseline duplicate-pair
cleanup), RULES.md header (§7), local merge, tag `v0.4.0`.

**Done criteria, each slice** (Phase 5 design §12.3): `task ci` green on the merged result;
`go test -tags e2e -count=1 ./e2e` passes three times; `wc -l e2e/testdata/upstream/expected.txt`
prints 280 (5dg-a) or 314 (5dg-b); a line kept under 5c's rule for amended fixtures (§6.2) moves
that count by one and is listed in the task report; §1's exit
grep prints 0; `bin/custom-gcl config verify -c config/golangci.yml` and `task floor:check` pass;
self-lint 0.

## 9. Run contract (D231)

Phase 5 design §15 with D202, copied into each slice's handoff and briefing, with `<x>` =
`dg-a` or `dg-b`, except:

- **Integration:** (a) merge locally into `main` when green, remove the worktree, tag (D230).
- **Base branch:** `main`; 5dg-b forks after 5dg-a merges.
- **Remote / forge:** `origin` is `git@github.com:jacaudi/tricorder.git`, owned by jacaudi. The
  run never pushes and opens no PR. After a slice's handoff, jacaudi may ask in a later attended
  message for `main` and its tag to be pushed.
- **Direct push to base branch:** never during the run.
- **Branch / worktree:** `feat/go-tricorder-phase5dg-a` (then `-b`) at
  `.worktrees/feat/go-tricorder-phase5dg-a` (then `-b`) in the main checkout.
- **Sanctioned test command:** `task ci`. **Environment:** host toolchain; no `.devcontainer/`.
- **New dependencies:** none.
- **Outside the worktree:** read-only `git archive` copies of the D58 corpora at
  `aef62c4`/`b06d236`/`0d476ac`; `~/.config/reference/` and `~/.claude/` are never written;
  nothing is filed upstream.
- **Commit signing (jacaudi, 2026-11-06, keeps Phase 5 §15 over the feature-workflow skill's
  pause):** if the signing agent signing fails, commit unsigned (`-c commit.gpgsign=false`) and re-sign
  the branch with `rebase --exec "git commit --amend --no-edit -S"` before the local merge,
  testing the signer first with `git commit-tree -S -m t HEAD^{tree}`; if signing still fails
  then, merge unsigned and say so in the handoff. Ledger commit ranges are re-read after the
  re-sign. The tags (D230) are signed; an unsigned tag waits for jacaudi.
- **Process:** D204. Builders `sr-go-engineer` on Sonnet; a commit's critic findings get up to
  five fix rounds, rounds 1–3 resuming the builder and rounds 4–5 a fresh builder on Opus, then
  the controller rules (SDD's breaker); per-commit critics
  Opus; the A/B critic `sr-eng-review` on Opus; the final review `sr-eng-review` on Fable. No
  subagent calls the critical-thinking MCP tool.
- **Boundaries:** 8 h wall clock per slice; dispatch cap 6 × tasks + 6 + A/B files; 2 h without a
  task completing.
- **Between slices:** each run ends with its handoff (Rulings list, go-standards text diff).
  jacaudi starts the 5dg-b session.
- **Precondition:** this addendum, the evidence pack and the roadmap and design pointers are
  committed on `main` before 5dg-a forks.

## 9a. Amended by the slice 5dg-a run (2026-11-07)

The run's controller ruled these against the spec; each is in the run ledger with its reason. The
code is authoritative where the text above differs.

- **§5.1 `subtestname`:** a named constant used by several `t.Run` calls is reported once, at its
  first use. Corpus churn is about 104/279/400 lines (about 783 renames), not about 375: the probe
  read only keyed `name:` fields, and positional table rows are true positives too.
- **§5.2 `tablerow`:** the table body is found with `testident.OuterBody`, shared with
  `subtestname` and `fatalloop`.
- **§5.4 `gotwant`:** (b) compares the first whole-word `got` with the first whole-word `want`; an
  `actual` hit names that word in the message.
- **§5.5 `fieldcompare`:** a `bytes.Equal` operand counts only when every assignment of it is a
  `Marshal`/`MarshalIndent` result (`var x, err = json.Marshal(v)` included).
- **§5.6 `emptyslice`:** the message mirrors the operator (`x != nil` → `len(x) != 0`); range and
  type-switch values from a call, an iterator or a channel count as call results.
- **§5.7 `ifassign`:** UP-94 hoists only a panic-free else value (`exprident.PanicFree`); when the
  condition calls a function, the value must be a constant and `x` a local that no closure or
  pointer reaches (`varident.Escapes`, moved from `cmpor`); when `x` escapes, the condition must
  also be panic-free. UP-94 corpus churn is 0/0/0. UP-95's message uses "are … declare them" for
  several names.
- **§5.9 `yodaconst`:** the predeclared `true`/`false`/`iota` are skipped (staticcheck S1002 owns
  `true == b`); constant resolution is `objident.Const`, shared with `subtestname`.
- **§5.10 `linebreak`:** a break inside a call's arguments or an inline interface/struct type in a
  header is a call site, not a broken header; the case message ends "…or start every expression on
  a line after case (Google style: conditionals and loops)".
- **§5.11 `resultname`:** the comparison uses the type name as written (an alias's own name), and
  every function type is checked (declarations, literals, function types, interface methods);
  universe aliases such as `any` are skipped.

## 9b. Amended by the slice 5dg-b run (2026-11-08)

The run's controller ruled these against the spec; each is in the run ledger with its reason. The
code is authoritative where the text above differs.

- **§4.3 `docident`:** `Of` reads type and value specs only (an import spec's doc is not read, as
  in go/doc). `PackageDocs` cannot tell test files apart from `[]*ast.File`, so callers pass
  `scope.Files(pass, false)`.
- **§5 preamble:** the `versionvars` note is inverted: `versionvars` fires when a command's version
  variables are *missing*, so a `cmddoc` current case declares them.
- **§5.13 `cmddoc`:** the command name is the go command's binary name: the last element of the
  import path, with a `vN` major-version element replaced by the one before it
  (`exeFromImportPath`); the directory is used only for `command-line-arguments`. The
  `/vN` test is `pathident.IsMajorVersion`, cmd/go's `isVersionElement` (N of 2 or more, no
  leading zero: `v02` is a name), shared with `importalias`. The first word
  is compared after trailing punctuation is trimmed ("Asm, typically invoked as …").
- **§5.14 `docphrase`:** UP-29 also checks documented interface methods. UP-30 skips directive
  lines (`//nolint:…`) inside a doc, as go/doc does. UP-31 strips one leading `*` from block-comment
  lines. The directive test is go/ast's `isDirective` exactly,
  `//line ` included. A note whose body is only whitespace (`// TODO:` then a space, tab or
  no-break space) is not a note.
- **§5.15 `ctorname`:** the EG-N6 message is used only when the package exports exactly one type
  and it is named after the package; any other empty rest gets the UP-13 message with `New`. A
  constructor is skipped when the advised name would collide (`objident.Collides`, shared with
  `namerepeat` and `printfname`).
- **§5.16 `namecase`:** methods that satisfy an imported interface are skipped; kilo-unit constants
  (`KHz`, `KBps`) are a known false positive of UP-4.
- **§5.17 `recvname`:** an alias that stands for a pointer type (`type P = *T`) is stripped; the
  writer and reader checks use the `*T` method set.
- **§5.18 `namerepeat`:** D224 also holds when the stem is declared in a nested scope that the
  name can see after its declaration, or (for package-level names) in any file scope, imports
  included; `Error() string` is skipped. A method implementing a same-package interface method
  whose name repeats the type, and a word that names the result type (`TLSConfig() *tls.Config`),
  are known false positives. A method is
  also skipped when the rename its message asks for cannot be followed (D135): the name left
  once the type's words are dropped is empty (`(c *Config) Config`, `Error() string` on
  `Error`, which replaces the `Error() string` special case), is a keyword or not an
  identifier, or is already a field or method of the receiver, promoted ones included
  (`WriteConfigTo` when `WriteTo` exists); for an alias the next name is tried when dropping
  the first collides. UP-15 judges every predeclared basic type by its own name (`Uint8`,
  `Complex128`); short forms exist only for `string` (`Str`), the signed ints (`Int`) and the
  floats (`Float`).
- **§5.19–§5.20 `getter`, `canonmethod`:** the shared skip is `ifaceident.Fixed`: Foreign, Local
  on concrete methods only, or a concrete method that overrides a method promoted from an embedded
  field (renaming it would silently un-override). Generic interfaces match by unifying their type
  parameters. The declaration walk is `ifaceident.Declared`. `canonmethod` renders signatures as
  go/types writes them, relative to the package, and its `ToString` message asks for
  `String() string`. Measured getter churn after the override skip: 2/3/15 p.
- **§5.21 `ifacename`:** the `er`/`or` ending is case-sensitive; `error` ends in `or`, so it is not
  a false positive (D211's text says it is). Sealed marker interfaces (`Node{node()}`) are reported. An
  option interface (`optionident.IsOption`: Uber's `type Option interface{ apply(*options) }`)
  is skipped.
- **§5.22 `printfname`:** methods `ifaceident.Fixed` covers are skipped; a named-interface method is
  reported when printf classifies it or when a same-package method it fixes is a wrapper (printf
  classifies interface methods only in go1.26 files with an in-package conversion). A wrapper is
  skipped when `<name>f` (or `<name>` with a trailing `F` lowercased) would collide. Measured
  churn: 1/1/0 (goprintffuncname's fleet-cli hit included).
- **§5.23 `importalias`:** parameters and results of a bodiless function type or interface method
  are not D215 (3) locals. Measured UP-22 churn after D215: 5/3/2 p, 8/1/2 t; of the pack's 19
  OpenTelemetry hits 17 remain, (4) covers 2 and (1) none. A package name that is a predeclared
  identifier the file uses (`len`, `new`) counts as a D215 (1) collision, since dropping the
  alias would hide the builtin and break the build. The `/vN` element test is shared with
  `cmddoc` (`pathident.IsMajorVersion`): `v02` is not a version element, as in cmd/go.
- **§5.24 `blankimport`:** only the import spec's own comments count (an ungrouped import's
  declaration doc is revive `blank-imports`' finding); `_ "unsafe"` in a file with a
  `//go:linkname` directive is exempt (the compiler requires it). Directive detection is shared
  with `mustcall` in `internal/dirident`. revive skips an uncommented blank import that follows
  another, so a group whose first import is commented hides the rest until it is fixed.
- **§5.25 `examplefile`:** a function with type parameters is skipped, like one with parameters or results.
- **§6.2 (D185):** "another rule's golden line" means another tricorder rule's: `//nolint:tricorder`
  leaves other linters' lines in place (`up073/up073.go:5`).

## 10. Open questions and unverified claims

- Churn figures are probe counts; true-positive rates beyond the hand-read samples are
  unverified. UP-22's count after D215's allowances, and how many OpenTelemetry aliases they
  cover, were not measured.
- `printf.Result.Kind` for wrappers declared in the analyzed package is from 5c's source reading
  (D191) and 5c's shipped `printfstyle`, not from a run of `printfname`.
- The golden totals assume each evidence line is reported once by its rule; two diagnostics on
  one line (`up021/resolve.go:3`) produce two lines.
- The `fieldcompare` threshold of three is design §8.2's, not a canon number; GD and TC object to
  any per-field comparison.
