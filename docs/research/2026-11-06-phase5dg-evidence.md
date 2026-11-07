# go-tricorder Phase 5, slices 5d–5g: evidence pack

**Date:** 2026-11-06, against `main` at `99243cc` (branch `phase5dg-design`).
**Use:** input to the combined 5d–5g brainstorm and design addendum (lean delivery plan, step 5).
Nothing here is a decision. Settled points are not reopened: D154 (no auto-fixes), D172 (message
form), D173 (test files checked by default), D54 (revive `string-format` off), D177 (UP-11, UP-91
DECLINED; UP-93 Phase `—`), and D157, D158, D161, D164–D168.

**Scratch (not shipped):** `/tmp/go-tricorder-5dg/`
- `corpora/{stormglass,fleet-cli,diyddns}`: `git archive` copies at `aef62c4`, `b06d236`, `0d476ac`.
  Each was re-extracted into `verify/` and compared with `diff -rq`: 0 differences.
- `probe/main.go`: a type-checked go/packages probe, one emitter per candidate shape. It runs over
  each corpus, over go-tricorder itself ("self", this worktree) and over the fixture module.
  On the fixtures it fires on every planted evidence line (`fixtures.probe.tsv`). Its word splitter
  had a digit bug (`s3Dest` came out as one word). That bug is fixed, and every count below is
  from the fixed probe (`agg.out`).
- `fixtures/`: a copy of `e2e/testdata/upstream`, plus `fixtures/plant/` for the rows that have no
  UP fixture (EG-N6, GS-39) and for the missing clauses the UP fixtures lack (UP-117's
  setup-shaped Fatal, a testify order case, UP-20's non-`format` wrapper, UP-31 note forms).
- `<ROW>/` (one per row, 37 directories): the row's fixture packages, `go.mod`/`go.sum`, a minimal
  `lint.yml` and `out.json`. They come from `bin/rowrun.py`, and its output is `rowrun.out`. Each row
  enables only revive (all rules, plus the baseline's arguments), gocritic (all), staticcheck (all),
  govet (baseline set) and the row's own plausible linters. The run command is the same for every
  row:
  `cd /tmp/go-tricorder-5dg/<ROW> && GOLANGCI_LINT_CACHE=$(mktemp -d) ~/src/github/go-tricorder/bin/custom-gcl run -c lint.yml ./...`
- `base.yml` (`config/golangci.yml` as it stands) and `cand.yml`, produced by `patch.py`. `cand.yml`
  is the baseline plus godox, nonamedreturns, wastedassign, noinlineerr, varnamelen, predeclared,
  whitespace (multi-if, multi-func), testpackage, paralleltest, tparallel, nestif, asciicheck,
  bidichk, dupword and lll, with these settings changed: revive `enable-all-rules`, godoclint
  `default: all`, testifylint `enable-all`, nakedret `max-func-lines: 0`, importas
  `no-extra-aliases`, and a revive `package-naming` denylist extended with
  `count, user, buf, path, url`.
  Both configs were run on the fixtures (`fix-{base,cand}.json`), on the three corpora and on self
  (`runs/*.json`; `bin/count.py` tallies them).
- `src/`: the eight primary sources, downloaded 2026-11-06 and converted to text. Every quote below
  was copied from these files. Every anchor in this file was checked against the HTML `id`s.

**Binary:** `custom-gcl` go1.27.3: golangci-lint v2.14.0, revive v1.17.0, staticcheck
(honnef.co/go/tools) v0.8.1, go-critic v0.15.0, testifylint v1.6.4, thelper v0.7.1, tparallel
v0.3.2, paralleltest v1.0.15, nonamedreturns v1.0.8, importas v0.2.0, godot v1.5.6, godox v1.1.0,
godoclint v0.11.4, nakedret v2.0.6, varnamelen v0.8.0, go-printf-func-name v0.1.1, x/tools v0.50.0.

**Notation:** counts are `sg/hc/dd` (stormglass / fleet-cli / diyddns), then `self`. Production and
tests are split as `p/t` where it matters, so `0/2/6 p` means production only. All counts come from
the probe or a bundled-linter run, not from a tricorder analyzer, because no analyzer exists yet.
Each row says which source it used.

---

## 1. Summary

### 1.1 Recommendations

| Outcome | Rows | Count |
|---|---|---|
| **ENABLE** (a bundled linter, verified by run) | UP-17 (its missing clause, through revive `package-naming` `user-defined-bad-names`) | 1 |
| **CUSTOM** | the other 36 | 36 |
| **DECLINE** (whole row) | none | 0 |

Clause-level outcomes inside CUSTOM rows:
- UP-21's module-wide clause → Phase 6 (D168; the row ends PARTIAL `P6`).
- UP-33's "new packages should have examples" is noted as not static (D174), not counted.
- Already declined and not reopened: UP-14's param/result clause and UP-15's named-type clause
  (D164); UP-115's "name the function" clause and UP-123's branching-bools clause (D168).
- Offered for decline, with canon, in §2: UP-87's emptiness clause (Q4), UP-7/EG-N10 (Q7) and
  UP-1's abbreviation clause (Q8). The recommendation is to ship each, narrowed.

**Coverage check result:** for 30 rows, no bundled linter fires on the missing evidence
line. The other 7 (UP-17, UP-21, UP-22, UP-31, UP-98, UP-100, UP-115) each have a linter that fires
on part of the evidence:
- UP-17 is the one full cover.
- UP-115's testify half is already covered by testifylint `expected-actual`, which is already
  enabled. It fired on the testify plant (`plant/tests/testify_test.go:11`).
- Four candidates fire but are rejected, because they also report code the canon allows (Q12):
  godox (UP-31), importas `no-extra-aliases` (UP-21, UP-22), nonamedreturns (UP-100), and
  whitespace `multi-if`/`multi-func` (UP-98).

### 1.2 Proposed split: two combined slices

| Slice | Rows | New analyzers | Helpers shared |
|---|---|---|---|
| **A: function bodies (5d + 5g)**, 13 rows | UP-115, UP-116, UP-117, UP-120, UP-121, UP-123, UP-87, UP-94, UP-95, UP-96, UP-97, UP-98, UP-100 | `gotwant`, `tablerow`, `subtestname`, `fieldcompare`, a `fatalloop` extension; `emptyslice`, `ifassign`, `rawstring`, `yodaconst`, `linebreak`, `resultname` (10 new + 1 extension) | **new** `testident` table resolver (`range` value → row literal, field → per-row constant), used by `subtestname`, `tablerow` and the `fatalloop` extension; existing `printident.Split` (`gotwant` reads `t.Errorf` formats), `stmtident.Lists`/`Mentions`, `exprident.CallFree`/`Pure` and `varident.SoleValue` (`ifassign`, `emptyslice`) |
| **B: declarations and comments (5e + 5f)**, 24 rows | UP-1, UP-4, UP-5, UP-6, EG-N8, UP-7, EG-N10, UP-8, EG-N11, UP-13, EG-N6, UP-14, UP-15, UP-17, UP-20, UP-21, UP-22, UP-24, UP-28, UP-29, UP-30, UP-31, UP-33, GS-39 | `recvname`, `namecase`, `getter`, `ifacename`, `canonmethod`, `ctorname`, `namerepeat`, `printfname`; `importalias`, `blankimport`, `cmddoc`, `docphrase`, `examplefile`, `pkgdocfile` (14 new); config: the revive denylist (UP-17) and goprintffuncname off (Q10) | **new** `internal/nameident` (words of a MixedCaps identifier, initialisms and digit runs kept whole), used by `namecase`, `namerepeat` and `recvname`; **extracted** `internal/docident` (`Of(gd, spec)` from the `doc()` readers in `typealias.go:127` and `testdouble.go:76`, whose third reader is `docphrase`; `PackageDoc(files)` for `pkgdocfile` and `cmddoc`); existing `ifaceident.Foreign`/`Local` (`getter`, `canonmethod`) and `printf.Analyzer` (`printfname`) |

**Why the split falls here.** Slice A's rules read statements and expressions inside function
bodies and test calls. Slice B's rules read declarations, import specs and comments. No new
helper crosses the boundary, so the two slices can run, gate and review separately. Each is about
10–14 analyzers, about the size of the 5c slice (10). One 24-analyzer slice is possible, but its
single review would be twice the size of 5c's.

**Order:** A then B. A's only new helper is self-contained. B carries the one refactor of shipped
code: the `docident` extraction, two `Kind: refactor` commits with unchanged behaviour, in D200b's
pattern.

**Why each analyzer stays additive (Patchbay):** each rule is its own package plus one line in
`All()`. Each new helper lands in the first commit of its first consumer, as D170 does. Siblings
depend on the helper, never on each other. The two edits to shipped code are the `fatalloop`
extension (its own rule) and the `docident` extraction (behaviour unchanged; `typealias` and
`testdouble` keep their goldens). The ENABLE row and the goprintffuncname switch are lines in
`config/golangci.yml`.

### 1.3 List check (task brief vs `RULES.md` vs `docs/roadmap.md`)

- `grep -cE '\| (GAP|PARTIAL) \| P5' RULES.md` prints 37. The rows are exactly the 37 in the brief
  and in the roadmap table ("Phase 5: slices 5d–5g"): 6 / 15 / 9 / 7. **No mismatch.**
- The Phase 5 design §4.1 counts 5e as 16 rows and 5g as 9, because it still includes UP-11, UP-91
  and UP-93, which 5a's closing task already closed (D177). This is consistent, not a defect.
- **Mismatch, file name:** `docs/plans/2026-11-05-lean-delivery-plan.md` step 5 names the pack
  `docs/research/2026-11-05-phase5dg-evidence.md`. This file is dated 2026-11-06, as the brief asks,
  so the plan's link needs that date.
- **Mismatch, wording:** RULES.md UP-117 calls the missing clause "statically indistinguishable
  from setup". TC#keep-going settles it statically: inside a non-subtest loop over table rows, a
  per-entry failure is `t.Error` + `continue`, and setup belongs "before the test loop". Design
  §8.2's extension already uses that shape (Q17).
- **Drift in recon figures** (design §8, D161), all small. UP-115 is 103/34/129 + 2/10/25 (design:
  104/34/129 + 2/9/22). UP-121 spaces are 46/123/194 (design: 46/116/191). UP-120 is 0/1/8 fields +
  0/0/1 bytes (design: 0/0/7). UP-6 broad is 2/5/15 p (D161: 1/2/14). The figures here are the
  current measurement.

---

## 2. Open design questions

Every question below has the canon (primary-source quotes, `src/` copies), jacaudi's position
(go-standards or an earlier ruling), where the two differ, both options and a cited
recommendation. Precedence is D5: personal standards, then the Go team, then Google, then Uber.

### Q1. EG-N6: strict or loose constructor trigger (roadmap open point)

- **Canon.** EG#package-names: "the function to make new instances of ring.Ring … would normally
  be called NewRing, but since Ring is the only type exported by the package, and since the
  package is called ring, it's called just New". Both conditions are stated.
  GD#repetitive-with-package: "If a package exports only one type and it is named after the
  package itself, the canonical name for the constructor is New if one is required"
  (`widget.NewWidget -> widget.New`, `widget.NewWidgetWithName -> widget.NewWithName`).
- **jacaudi.** go-standards §3 says "Let the package name carry the prefix"; there is no
  constructor ruling.
- **Difference.** None on the strict form. The loose form (sole exported type `T`, `NewT`, with
  `T` not named after the package) has no canon support. The standard library contradicts it:
  `text/tabwriter` exports `Writer` and `NewWriter`.
- **Options.**
  - (a) Strict: the package exports one type, that type is named after the package
    (case-insensitive), and the constructor is `New<Pkg><Rest>`, reported as `New<Rest>`.
    0/0/0, self 0. Fixture `plant/widget/widget.go:8`.
  - (b) Loose: 1/1/0 (`gitlabmr.NewMerger`, `postgres.NewPostgresWriter`), self 0. Its known
    false positive is std's own `tabwriter.NewWriter` (`plant/tab/tab.go:8`).
- **Recommendation: (a).** It is the only form both guides state; the loose form's own
  standard-library counterexample (`tabwriter.NewWriter`) rules it out. One analyzer, `ctorname`,
  closes UP-13's missing clause and EG-N6.

### Q2. UP-17: the package-name denylist (roadmap open point)

- **Canon.** GD#package-names: "Avoid selecting package names that are likely to be shadowed by
  commonly used local variable names. For example, usercount is a better package name than
  count". GB#shadowing: "when picking a name for your package, avoid names that are likely to
  require import renaming or cause shadowing of otherwise good variable names at the client side".
- **jacaudi.** go-standards §3 says only that package names are "short, lowercase". The baseline
  already enables revive `package-naming` with `user-defined-bad-names: [utility, helper, lib,
  model, testhelper]` (UP-10).
- **Difference.** go-standards is silent; this follows the canon.
- **Options.**
  - (a) **ENABLE**: extend revive `package-naming` `user-defined-bad-names` with a fixed list of
    common local-variable names. Verified by run (`UP-17/`):
    `count/count.go:2 revive: package-naming: don't use "count" because it is a bad package name (user-defined)`.
    With `count, user, buf, path, url` added there are 0/0/0 new corpus hits and self 0 (the two
    diyddns hits, `api` and `shared`, are already reported by the baseline's
    `check-extra-bad-name`).
  - (b) CUSTOM `pkgname`, data-driven: report a package whose name some importer uses as a local
    variable. The probe's module-wide form finds 3/1/9 (`metrics` ×18, `email` ×30, `auth` ×8,
    `config`, `feed`, …), but it needs cross-package facts, which is Phase 6 work.
- **Recommendation: (a)**, with a short list taken from the canon's examples and Go's common short
  locals: `count`, `user`, `name`, `value`, `item`, `data`, `result`, `buf`, `key`, `msg`, `req`,
  `resp`. `path` and `url` stay off the list: they are standard-library names, and a package
  named that way is a collision with std, not a shadowing problem.
  (b) can be recorded as a Phase 6 follow-up. The list is the decision jacaudi needs to make.

### Q3. UP-21: within-package alias consistency, and the module-wide clause (roadmap open point; D168)

- **Canon.** GD#package-names: "If a given import is renamed in multiple files, particularly in
  the same or nearby packages, the same local name should be used wherever possible".
  GD#import-renaming: "Try to be consistent by always using the same local name for the same
  imported package." That a collision with a local variable should be fixed with a `pkg` suffix
  is in GD#import-renaming: "If you need to import a package whose name collides with a common
  local variable name that you want to use (e.g. url, ssh) and you wish to rename the package,
  the preferred way to do so is with the pkg suffix (e.g. urlpkg)."
- **jacaudi.** D168 sends the module-wide clause to Phase 6. go-standards is silent.
- **Difference.** None on what the rule asks. The open part is which local names count toward
  consistency.
- **Options for consistency within a package.**
  - (a) Compare only renamed imports. Report the same path imported under two different aliases.
    0/0/0, self 0. Fixture: `up021.go:5` `u` vs `resolve.go:3` `nurl`.
  - (b) Also count the default name. 0/0/1: diyddns imports `internal/email` as `emailpkg` in one
    file and unaliased in `service/admin.go:14`.
- **`pkg` suffix:** 0/0/0 p, 0/0/2 t. The two test hits are `sdklog` and `otellog`, which collide
  with a local `log`. They carry meaning beyond the collision, and GD says "preferred", not "must".
- **Recommendation:**
  - (a), because GD's sentence is about renames: "is renamed in multiple files".
  - Ship the `pkg`-suffix clause as GD words it, listing the 2 test hits as known false positives
    (D153).
  - The row ends PARTIAL `P6`, as D168 decides.

### Q4. UP-87: ship or decline the `s == nil` emptiness clause (roadmap open point)

- **Canon.** U#nil-is-a-valid-slice: "To check if a slice is empty, always use `len(s) == 0`. Do
  not check for `nil`." GD#nil-slices: "For most purposes, there is no functional difference
  between nil and the empty slice … Do not create APIs that force their clients to make
  distinctions between nil and the empty slice."
- **jacaudi.** D153: "Staying silent is not what I want". A heuristic is acceptable with a
  justified `//nolint`. The lean plan adds that zero hits is never by itself a reason to decline.
- **Difference.** Uber says "always". GD's "for most purposes" leaves room: the standard library
  does give nil a meaning. `regexp`'s `Find*` methods return nil for no match, `net.ParseIP`
  returns nil on failure, and `encoding/json` encodes a nil slice as `null`.
- **Evidence.** The probe finds every `== nil` / `!= nil` on a slice operand. 0/2/6 production
  and 1/5/16 tests; self 3/1. All 8 production hits were read:
  - `regexp` `FindStringSubmatch` result (fleet-cli `forgejo/source.go:107`).
  - JSON normalisation `if x == nil { x = []string{} }` (fleet-cli `index/transform.go:77`, diyddns
    `notify/payload.go:90`).
  - `net.IP` from `ParseIP` (diyddns `config.go:672,686`, `webui/devices.go:333`).
  - Provider lists assigned from calls in a `switch` (diyddns `run.go:129` ×2).
  - Self includes `clause.List == nil` (`lockdefer.go:212`), where a nil `ast.CaseClause.List`
    means the `default` clause.
  None of the 8 is an emptiness test.
- **Options.**
  - (a) DECLINE the clause, citing GD's "for most purposes" and the standard library's
    nil-meaning APIs. The row ends PARTIAL `—`.
  - (b) CUSTOM `emptyslice`, narrowed. Report only when (1) the operand's type is an unnamed
    slice type, which skips `net.IP` and `json.RawMessage`; (2) the operand is a parameter or local
    variable, not a field or a call; and (3) no assignment of the variable in the function comes
    from a call (`varident.SoleValue`). The narrowed shape fires on `up087.go:14` and both plant
    lines, and on 1 of the 8 production hits: fleet-cli `index/transform.go:77`, whose operand comes
    from a field. It is a JSON normalisation, a known false positive to suppress (D153).
- **Recommendation: (b).** Uber's rule is unconditional, and the narrowing removes 7 of the 8
  measured nil-meaningful hits (named types, call results). What is left is mainly the
  parameter-emptiness shape that Uber's Bad example shows
  (`func isEmpty(s []string) bool { return s == nil }`), plus one suppressible JSON
  normalisation.

### Q5. UP-95: scope of the if-init rule (new)

- **Canon.** U#reduce-scope-of-variables: "Where possible, reduce scope of variables and
  constants. Do not reduce the scope if it conflicts with Reduce Nesting." Uber's example is
  `err := os.WriteFile(…); if err != nil`. GD's own table-driven example writes
  `got := Compare(test.a, test.b)` and then `if got != test.want {` (GD#table-driven-tests).
  CRC#useful-test-failures shows the same `if got != tt.want` shape.
- **jacaudi.** Design §8.5 says "UP-95 single-line only". go-standards is silent.
- **Difference.** Under D5, Google and the Go team rank above Uber. Their canonical
  `got := f(); if got != want { … got … }` form uses the variable in both the condition and the
  body, and stays legal.
- **Evidence** (variables used only by the next `if`, single-line assignment):
  - error-only variables: 4/1/2 p, 29/14/30 t, self 0/2;
  - any variables: 10/15/17 p, 72/73/241 t, self 43/8;
  - multi-line assignments, excluded by §8.5: 9/7/26 p (error-only).
- **Options.**
  - (a) Error-only. Every declared variable has type `error`, so this is Uber's example.
  - (b) Any variable: about 430 corpus and 51 self lines. It contradicts GD's own example.
- **Recommendation: (a).** It enforces exactly Uber's shape and no more, and it avoids the
  conflict with GD's `got` idiom.

### Q6. UP-29: which bool docs to report (new)

- **Canon.** DC#func: "Doc comments typically use the phrase 'reports whether' to describe
  functions that return a boolean. The phrase 'or not' is unnecessary."
- **jacaudi.** D166 puts UP-29 into `docphrase`. go-standards §11.2 governs doc comments generally.
- **Difference.** None on what is wrong. DC says "typically", so a doc without the phrase is not
  always wrong.
- **Evidence:**
  - Broad, any documented single-bool function without "reports whether": 0/5/7 p, 0/0/4 t, self
    10. Sampled hits are deliberate prose: "sameCall compares two conversions", "onlyAfter
    implements condition 2".
  - Exported only: 0/0/1 (diyddns `Sent`: "Sent reports a successful delivery").
  - Wrong phrasings ("returns true if/when", "returns whether", "whether or not") in bool-func
    docs: 0/2/0 (fleet-cli `isOwnerRepo`, `isStderrTTY`), self 0.
  - A bare "or not" matcher hits 2 self false positives: "exported or not"
    (`ifaceident.go:24`) and "the error interface or not" (`errstrcmp.go:184`). Only "whether or
    not" is DC's phrase.
- **Options.**
  - (a) Broad.
  - (b) Exported bool functions lacking "reports whether", plus the wrong-phrasing list for all
    documented bool functions.
  - (c) The phrasing list only.
- **Recommendation: (b).** Hits are 0/2/1, self 0, and the fixture is fully covered (`IsEven`
  "returns true if", `IsOdd` "whether or not"). The rest of (a) has no canon force under
  "typically", and is noted.

### Q7. UP-7 / EG-N10: one-method interface names (new)

- **Canon.** EG#interface-names: "By convention, one-method interfaces are named by the method
  name plus an -er suffix or similar modification to construct an agent noun: Reader, Writer,
  Formatter, CloseNotifier etc."
- **jacaudi.** RULES.md EG-N10 calls it "Low value". go-standards §12 uses `Reader` as its example.
- **Difference.** The standard library breaks the convention for some one-method interfaces:
  `io/fs.FS{Open}`, `net/http.FileSystem{Open}`, `math/rand/v2.Source{Uint64}` and the predeclared
  `error{Error}`.
- **Evidence:**
  - A name that is not exactly method+`er`: 5/2/14.
  - Excluding names that already end in `-er`/`-or` ("similar modification"): 3/1/4 (`Report`,
    `ObservationSource`, `RadarProxy`, `Source`, `Clock`, `AuditSink` ×2, `Channel`). All 8 are
    role nouns written deliberately.
- **Options.**
  - (a) CUSTOM `ifacename`: report a one-method interface whose name does not end in `-er` or
    `-or`. Known false positives are role nouns in the std style (`FS`, `Source`), suppressed per
    D153.
  - (b) DECLINE, citing EG's "or similar modification" and the standard library's
    counterexamples.
- **Recommendation: (a).** The goal is full enforcement (the lean plan) and D153 accepts a
  heuristic. The -er/-or test is the only mechanical reading of "agent noun". The 8 corpus hits
  cost one rename or one justified `//nolint` each. If jacaudi rates the std counterexamples above
  the convention, (b) has a primary-source reason.

### Q8. UP-1: the "abbreviates the type" clause (new)

- **Canon.** GD#receiver-names: "Abbreviations for the type itself". CRC#receiver-names: "often a
  one or two letter abbreviation of its type suffices … Don't use generic names such as 'me',
  'this' or 'self'". GD#single-letter-variable-names blesses `w` for an `http.ResponseWriter`.
- **jacaudi.** The baseline sets revive `receiver-naming` `max-length: 2` (UP-1, Phase 2).
- **Difference.** None on `me`, which CRC names. "Abbreviates" is a judgement.
- **Evidence** (after the splitter fix, receiver's first letter matches no word of the type):
  0/0/5 p, 3/0/8 t, self 1.
  - `(w notFoundInterceptor)` ×3 wraps a ResponseWriter, where `w` is canonical.
  - `(h rateLimited)` ×2 is a handler.
  - `(h sweepFixture)` ×8 is a test harness.
  - `(f ctxHonoringObsInserter)` ×3 is a fake.
  - Self: `(f nonNil)`.
  `me` is 0/0/0.
- **Options.**
  - (a) Ship `me` plus the abbreviation clause, skipping `w`/`r` on types that implement
    `io.Writer`/`http.ResponseWriter`/`io.Reader`.
  - (b) Ship `me` only; the abbreviation clause becomes Phase `—` (NOT-STATIC).
- **Recommendation: (a).** D153's bar accepts the heuristic. The `w`/`r` skip follows GD's own
  familiar-names list. 16 corpus lines and 1 self line are a small rename cost.

### Q9. UP-6/UP-8: interface method declarations and local-interface implementers (new)

- **Canon.** EG#Getters and GD#getters ("Function and method names should not use a Get or get
  prefix"). EG#interface-names: "don't give your method one of those names unless it has the
  same signature and meaning".
- **jacaudi.** D161: a broad Get rule that exempts HTTP GET and methods that satisfy an
  *imported* interface (`ifaceident.Foreign`).
- **Difference.** D161 does not say what happens to the interface's own method. If only
  `FuncDecl`s are checked, a non-canonical interface method is never reported once its
  implementers are exempt. For example, stormglass `sink.MetricsWriter.Flush(ctx)`/`Close(ctx)`
  is implemented across the module.
- **Evidence:**
  - Get methods in interface types: 0/5/3 (`orgAPI.GetOrg`, `auth.DeviceReader.GetByID`, …).
  - Non-canonical `Read`/`Write`/`Close`/`Flush`/`String` in interface types: 2/0/0.
  - Implementers of a same-package interface: Get 0/1/0 p + 0/9/5 t (fakes); canonical-name
    1/0/0 p + 2/0/0 t.
  - Concrete methods that no interface fixes: Get 2/5/15 p + 2/0/4 t; canonical-name 10/1/0 p
    (`Close(ctx) error`, `Flush(ctx) error`).
- **Options.**
  - (a) Also check method names in interface type declarations, and skip implementers whose
    signature a same-package interface fixes (`ifaceident.Local`), so one rename at the
    interface fixes the pair.
  - (b) `FuncDecl`s only, as D161 is worded.
- **Recommendation: (a).** It reports each violation once, at its source. The skip uses the
  `Local` helper that already exists (`ifaceident.go:26`).

### Q10. UP-20: complement goprintffuncname or replace it (PARTIAL choice)

- **Canon.** U#naming-printf-style-functions: "If using the predefined names is not an option,
  end the name you choose with f".
- **jacaudi.** goprintffuncname is enabled ("naming and receivers"); D169 allows
  `Requires: printf.Analyzer`.
- **Difference.** None.
- **Evidence** (verified by run, `UP-20/`): goprintffuncname reports `up020.go:10` (`Log`) but
  misses two shapes:
  - `up020.go:18` (`Message`, value-returning). Source: `pkg/analyzer/analyzer.go:29` returns
    early when the function has results.
  - `plant/printfname/printfname.go:10` (`Note(msg string, args ...any)`). Source: `:48` requires
    the format parameter to be named `format`.
  Corpus: probe 1/0/0 value-returning (stormglass `usageErr`); goprintffuncname 0/1/0.
- **Options.**
  - (a) `printfname` reports every function that `printf.Result.Kind` classes as a printf or
    errorf wrapper and whose name does not end in `f`; goprintffuncname is disabled.
  - (b) `printfname` reports only what goprintffuncname misses. That couples one analyzer to
    another's internals (the `format` parameter name).
- **Recommendation: (a).** One rule with one message (DRY tier A: "is a printf wrapper" is
  printf's knowledge). It closes the gap that (b) would need to describe in terms of
  goprintffuncname's internals.

### Q11. UP-22: which renames are allowed without a collision (PARTIAL choice)

- **Canon.**
  - CRC#imports: "Avoid renaming imports except to avoid a name collision".
  - GD#import-renaming: "an imported, non-autogenerated package can be renamed if it has an
    uninformative name (e.g. util or v1) Do this sparingly".
  - U#import-aliasing: "Import aliasing must be used if the package name does not match the last
    element of the import path … In all other scenarios, import aliases should be avoided unless
    there is a direct conflict between imports."
- **jacaudi.** go-standards is silent. The baseline has revive `redundant-import-alias` (the
  alias equals the name).
- **Difference.** GD allows renaming an uninformative name; CRC and Uber do not mention it.
- **Evidence** (the probe treats a collision as file-local, against imports or declarations):
  5/6/4 p, 8/3/4 t, self 0. By kind:
  - OpenTelemetry `sdktrace`/`sdkmetric`/`sdklog`/`otellog`/`logglobal`/`otellogglobal`: 19
    (8 production, 11 tests), the OpenTelemetry ecosystem's usual aliases.
  - `ipmitypes`/`ipmiclient`/`ipmisensor`/`ipmichassis`: 7. These rename uninformative names
    (`types`, `client`).
  - `machineapi`, `talosconfig` and `emailpkg` make up the rest.
- **Options.**
  - (a) Allow a rename when (1) the alias collides in the file; (2) the package name differs from
    the path base (Uber); (3) the same alias is used for that path in another file of the package
    where it does collide (keeps UP-21 consistent); or (4) the package name is on revive's
    uninformative-name list plus `types`, `client`, `api` and `v<N>` (GD).
  - (b) CRC's strict reading: only (1) and (2).
- **Recommendation: (a).** It honours GD's explicit exception and keeps UP-21 and UP-22 from
  contradicting each other. How many of the 19 OTel hits allowance (3) covers was not measured;
  the addendum's probe should measure it.

### Q12. Bundled linters that fire on a missing clause but are not full covers (PARTIAL choice)

Each was verified by run. Each fires on the evidence line, but it also reports code the canon
allows, so enabling it would contradict a canon or a decision.

| Row | Linter (setting) | Fires on | Also reports (canon-allowed) | Corpus cost if enabled sg/hc/dd p/t, self | Recommendation |
|---|---|---|---|---|---|
| UP-31 | godox (keywords TODO, FIXME, BUG) | `up031/note.go:5` | `TODO(jacaudi): owned note` (`plant/notes/notes.go:12`), which is DC#notes' own form ("// TODO(user1): …") | 2/3, 0, 0; self 0 | do not enable; `docphrase` reports the D166 form only |
| UP-21, UP-22 | importas `no-extra-aliases` | `up021.go:5,6`, `resolve.go:3`, `up022.go:5` | `crand "crypto/rand"` beside `math/rand/v2` (`plant/collide/collide.go:5`), a GD-mandated collision rename; and every consumer would have to list each alias centrally | 12/13, 10/3, 18/19; self 0 | do not enable |
| UP-100 | nonamedreturns | `up100.go:12` (`node *Node`) | every named result: `(lo, hi int)`, and CRC's own `(lat, long float64, err error)`; GD blesses `(ctx Context, cancel func())` | 24/0, 25/0, 53/55; self 32/2 | do not enable |
| UP-98 | whitespace `multi-if`, `multi-func` | `up098.go:6,13` | it *accepts* the line break and asks for a blank line after it; misses `case` lists (`:23`) | 9/1, 1/2, 17/9; self 5/1 | do not enable (a different rule) |

**General rule for every PARTIAL row** (UP-1, UP-4, UP-5, UP-13, UP-21, UP-22, UP-24, UP-28,
UP-30, UP-31, UP-87, UP-97, UP-100, UP-117): the custom analyzer reports **only the missing
clause**. The enabled linter keeps its clause, so no line is reported twice. That is D176's
interplay rule. UP-20 is the one exception (Q10).

### Q13. UP-30: mid-line notices and `@deprecated` (PARTIAL choice)

- **Canon.** DC#deprecations: "Paragraphs starting with Deprecated: are treated as deprecation
  notices."
- **Existing cover** (verified by run, `UP-30/`):
  - gocritic `deprecatedComment` reports `DEPRECATED:` (`:6`), `Deprecated.` (`:11`) and a
    next-line notice (`:23`).
  - godoclint `deprecated` reports `:4`.
  - Both miss `@deprecated` (`:16`) and the mid-line notice (`:19`). gocritic skips mid-line
    notices on purpose (`checkers/deprecatedComment_checker.go:79-80`: "'Deprecated: ' may not
    even be the comment prefix there").
- **Evidence.**
  - `@deprecated`: 0/0/0, self 0.
  - Any mid-line `Deprecated:`: 0/0/0, plus 1 self false positive (`analyzers/typealias/doc.go:4`,
    "doc comment says Deprecated: (Google style…", a mention, not a notice).
- **Recommendation:** report `@deprecated` (any case), and `Deprecated:` mid-line only when it
  follows a sentence end (`. Deprecated: `). The fixture line `:19` matches, and the self mention
  does not.

### Q14. UP-98: the line-break forms GD allows (new)

- **Canon.**
  - GD#conditionals-and-loops: "An if statement should not be line broken", but "if statements
    that contain closures or multi-line struct literals should ensure that the braces match".
  - The same section: "switch and case statements should also remain on a single line", and "If
    the line is excessively long, indent all cases and separate them with a blank line", which
    shows `case` on a line of its own followed by every expression indented.
  - GD#function-formatting: "The signature of a function or method declaration should remain on
    a single line".
- **jacaudi.** D163 keeps UP-98 for 5g; gofmt leaves both forms alone.
- **Evidence:**
  - Line-broken signatures: 8/0/15 p, 0/0/3 t, self 0.
  - `if` conditions: 1/1/0 p, 1/2/6 t, self 5/1.
  - `case` lists: 0/2/2, self 4.
  The probe does not yet exempt literal-induced breaks or the `case`-alone form, so these are
  upper bounds.
- **Recommendation:** report a signature whose parameter list or results span lines. Report an
  `if` or `for` condition broken at a binary operator or argument list, but not one that spans
  lines only inside a composite or func literal. Report a `case` list whose first expression is on
  the `case` line when the list continues onto later lines. Call sites are not reported, because
  GD allows breaks there.

### Q15. UP-100: does `err error` count as a repeating name? (new)

- **Canon.** CRC#named-result-parameters and GD#named-result-parameters treat
  `(node *Node, err error)` as repetitive. GD: "It is always acceptable to name a result parameter
  if its value must be changed in a deferred closure."
- **Evidence:**
  - `name` = type name, `err error` excluded: 1/0/0 p, 0/0/1 t, self 1 (`stmt ast.Stmt`,
    `newval.go:112`).
  - `err error`: 1/4/6 p.
- **Recommendation:** exclude `error` results. `err error` is the deferred-closure idiom GD
  blesses, and telling the two uses apart would need flow analysis. Report the other repeats
  (`node *Node`, `db *sql.DB`). The message says "rename" (design §8.5), because revive
  `confusing-results` wants names.

### Q16. UP-94: which right-hand sides allow the default-plus-if rewrite (new)

- **Canon.** U#unnecessary-else: "If a variable is set in both branches of an if, it can be
  replaced with a single if" (`a := 10; if b { a = 100 }`).
- **Evidence.** The probe's shape (one assignment per branch, same variable) finds 1/0/4 p, self
  1. Read by hand:
  - The right-hand side reads the variable (`notices = append(notices, …)`, stormglass
    `config/station.go:333`; `rows = append(rows, …)`, diyddns `webui/admin.go:721`). The rewrite
    would change behaviour.
  - Both branches call functions (diyddns `run.go:114,120`; self `newval.go:375`). The rewrite
    would evaluate the default eagerly, which changes cost and side effects.
  - One valid hit: diyddns `webui/feed.go:49` (`by = u.Email` / `by = t.CreatedBy`).
- **Recommendation:** report only when neither right-hand side mentions the variable
  (`stmtident.Mentions`), and the right-hand side that would become the default is call-free
  (`exprident.CallFree`). That is D135's rule: a suggested rewrite never changes behaviour. After
  the filter, applied by hand to the 6 hits: 0/0/1, self 0.

### Q17. UP-117: the setup-shaped Fatal inside a table loop (new; RULES wording)

- **Canon.** TC#keep-going: "In a table-driven test, t.Fatal is appropriate for failures that set
  up the whole test function before the test loop. Failures that affect a single entry in the
  test table, which make it impossible to continue with that entry, should be reported as
  follows: If you're not using t.Run subtests, you should use t.Error followed by a continue
  statement".
- **jacaudi.** go-standards §8.1: "In a loop that is not a `t.Run` subtest, report with `t.Error`
  and `continue`; `t.Fatal` is for setup (tricorder `fatalloop`)." Shipped `fatalloop` exempts
  `if err != nil { t.Fatal }` (`fatalloop.go` `isSetup`).
- **Difference.** None. Inside the loop, a setup-shaped Fatal is per-entry by TC's definition, so
  RULES.md's "statically indistinguishable" overstates it.
- **Evidence.** Plant `plant/tests/setup_test.go:19` is not reported by `fatalloop` or any other
  linter (verified by run, `UP-117/`). The probe finds 0/0/1 t (diyddns
  `store/migration008_test.go:143`) and self 3 t (`internal/stmtident/stmtident_test.go:113, 117,
  140`); all 4 are true positives on reading.
- **Recommendation:** the design §8.2 extension. When the loop ranges over table rows (resolved
  by the new `testident` table helper) and the body reads a `want*` field, the setup exemption
  does not apply. The RULES.md cell is reworded. Self needs 3 fixes (D184).

---

## 3. Rows: slice 5d, tests

### UP-115: got before want, got/want wording (name-the-function clause declined, D168)

1. **Rule:**
   - TC#got-before-want: "Test outputs should output the actual value that the function returned
     before printing the value that was expected."
   - GD#got-before-want: "Where you would write 'actual' and 'expected', prefer using the words
     'got' and 'want', respectively."
   - Also CRC#useful-test-failures.
2. **Coverage: NONE for stdlib** (verified by run, `UP-115/`). No hit on `up115_test.go:10, 17,
   24`, or on the plants `tests_test.go:22, 50`, with revive (all), gocritic (all), staticcheck,
   govet, testifylint (all) and thelper. Testify calls are already covered: testifylint
   `expected-actual` (enabled) fired on `plant/tests/testify_test.go:11`.
3. **Churn** (probe, stdlib `t.Error*`/`t.Fatal*` with a constant message, tests only):
   - wording `expected`/`actual`: 103/34/129;
   - `want` before `got`: 2/10/25;
   - self 0.
   About 300 lines, mostly "expected X, got Y".
4. **Recommendation: CUSTOM `gotwant`.** It reads the format through `printident.Split` (this
   covers `t.Errorf`; `t.Error`'s first operand when constant). It reports "expected"/"actual" as
   whole words, and "want" before "got". One diagnostic per call.

### UP-116: table rows identified by index

1. **Rule:** TC#identify-the-input: "Do not use the index of the test in the test table as a
   substitute for naming your tests or printing the inputs." Also GD#identifying-the-row.
2. **Coverage: NONE** (verified by run, `UP-116/`). Nothing fires on `up116_test.go:17`;
   paralleltest's hit at `:7` is unrelated.
3. **Churn** (probe: range key used only inside `t.Error*/Fatal*/Log*/Run` arguments): 0/0/0 p,
   7/0/8 t, self 1 t.
4. **Recommendation: CUSTOM `tablerow`**, on the new `testident` table resolver. It reports a
   range key over a table whose only uses are in failure messages or `t.Run` names.

### UP-117: keep going; no `t.Fatal` per entry in a non-subtest loop

1. **Rule:** TC#keep-going (quoted in Q17), GD#keep-going, GB#terror-vs-tfatal.
2. **Coverage: PARTIAL** (verified by run, `UP-117/`):
   - tricorder `fatalloop` reports `up117_test.go:17`.
   - Nothing reports `plant/tests/setup_test.go:19` (`if err != nil { t.Fatal(err) }` in the
     loop).
3. **Churn** (probe): 0/0/1 t, self 3 t (Q17).
4. **Recommendation: CUSTOM, a `fatalloop` extension** (Q17), using the `testident` table resolver.

### UP-120: compare full structures; don't compare serialized bytes (low priority, D50)

1. **Rule:**
   - TC#compare-full-structures: "don't write test code that performs an individual comparison
     for each field of the struct. Instead, construct the struct that you're expecting".
   - GD#full-structure-comparisons; its note: "This does not apply if your data contains
     irrelevant fields that obscure the intention of the test".
   - TC#compare-stable-results: "json.Marshal makes no guarantee about the exact bytes".
2. **Coverage: NONE** (verified by run, `UP-120/`). No hit on `up120_test.go:19, 33` or plant
   `tests_test.go:40`.
3. **Churn** (probe, tests):
   - 3+ fields compared between the same two values: 0/1/8;
   - `bytes.Equal` on two `Marshal` results: 0/0/1;
   - self 0.
4. **Recommendation: CUSTOM `fieldcompare`.** It covers both shapes. The message must not
   prescribe `cmp`, because go-cmp is declined (UP-119, D23); it says "compare the whole value".

### UP-121: subtest names without spaces, slashes or non-printing characters (D167)

1. **Rule:** GD#subtest-names: "The test runner replaces spaces with underscores, and escapes
   non-printing characters … it is recommended to avoid using these characters in subtest names
   … Slash characters are particularly unfriendly". Also TC#choose-human-readable-subtest-names.
2. **Coverage: NONE** (verified by run, `UP-121/`; tparallel, paralleltest and thelper fire only
   on parallelism). No hit on `up121_test.go:15-17` or on the table-resolved plant
   `tests_test.go:16-17`.
3. **Churn** (probe, tests):
   - constant names, spaces / slash / non-printing: 18/15/108, 1/0/0, 0;
   - table-resolved names, spaces / slash: 28/108/86, 0/7/3;
   - self 32 (table, spaces).
   D167's "about 350" is now about 375 corpus renames. go-tricorder renames 32 (D184).
4. **Recommendation: CUSTOM `subtestname`**, on the `testident` table resolver. The 5d addendum also
   writes D167's Appendix F fix: go-standards Appendix F names its rows "empty base and
   override", etc.

### UP-123: no func-typed fields in test tables (branching-bools clause declined, D168)

1. **Rule:** U#test-tables ("Avoid Unnecessary Complexity in Table Tests"): "place functions
   inside the table (e.g. `setupMocks func(*FooMock)`)" is a named anti-pattern, and "it's
   acceptable to have a single branching pathway … like `shouldErr`". Also GD#table-driven-tests
   and TC#table-driven-tests-vs-multiple-test-functions.
2. **Coverage: NONE** (verified by run, `UP-123/`). No hit on `up123_test.go:23`.
3. **Churn** (probe: table literal whose row struct has a func-typed field): 0/2/2 t, self 2 t
   (`snippetenums_test.go:44, 102`). The declined bools clause would have been 6/26/10.
4. **Recommendation: CUSTOM, in `tablerow`.** It reports a func-typed row field that the loop
   calls, for row types declared in the test (design §8.2).

---

## 4. Rows: slice 5e, naming

### UP-1: receiver names

1. **Rule:** CRC#receiver-names and GD#receiver-names (quoted in Q8): never `me`/`this`/`self`,
   never `_`, short, abbreviates the type.
2. **Coverage: PARTIAL** (verified by run, `UP-1/`):
   - revive `receiver-naming` (`max-length: 2`) and staticcheck ST1006 report `this` (`:8`),
     `_` (`:20`), `charlie` (`:26`) and `self` (`:38`).
   - Both miss `me` (`:14`) and the non-abbreviation `q *Delta` (`:32`). recvcheck does not
     apply.
3. **Churn** (probe): `me` 0/0/0; abbreviation 0/0/5 p, 3/0/8 t, self 1 (Q8).
4. **Recommendation: CUSTOM `recvname`**, on `nameident.Words` (the abbreviation test). Missing
   clauses only (Q12 general rule); Q8 decides the abbreviation clause.

### UP-4: no ALL_CAPS or k-prefixed constants

1. **Rule:** GD#constant-names: "Do not use non-MixedCaps constant names or constants with a K
   prefix" (`kMaxBufferSize`, `KMaxUsersPergroup`). Also CRC#mixed-caps and GG#mixedcaps.
2. **Coverage: PARTIAL** (verified by run, `UP-4/`):
   - revive `var-naming` and ST1003 report `MAX_SIZE` (`:5`).
   - Nothing reports `kMaxSize` (`:7`). Source confirms: revive v1.17.0 `rule/var_naming.go`
     has no leading-k check (grep finds none).
3. **Churn** (probe, `^k[A-Z0-9]` const names): 0/0/0, self 0.
4. **Recommendation: CUSTOM `namecase`.** It reports a `k` or `K` prefix followed by an upper-case
   letter or digit, on constants.

### UP-5: initialisms keep one case (DDoS, iOS, gRPC per GD; D165)

1. **Rule:** GD#initialisms table:
   - DDoS: exported `DDoS`, unexported `ddos` (incorrect `DDOS`, `Ddos`, `dDoS`).
   - iOS: exported `IOS`, unexported `iOS` (incorrect `ios`).
   - gRPC: exported `GRPC`, unexported `gRPC` (incorrect `grpc`).
   Also CRC#initialisms.
2. **Coverage: PARTIAL** (verified by run, `UP-5/`):
   - revive `var-naming` (extra DB, IOS, GRPC) reports `:5, 8, 11, 14, 20, 23`; ST1003 reports
     `:5, 8, 11, 14`.
   - Nothing reports `BlockDdos` (`:17`; D56: listing DDOS would suggest `DDOS`), or the plants
     `grpcServer` and `iosVersion` (`plant/names/names.go:15, 17`).
3. **Churn** (probe): 0/0/0, self 0.
4. **Recommendation: CUSTOM `namecase`** (with UP-4), on `nameident.Words`. It handles only the
   three mixed-case initialisms GD lists.

### UP-6 and EG-N8: no `Get` prefix (D161)

1. **Rule:**
   - EG#Getters: "it's neither idiomatic nor necessary to put Get into the getter's name".
   - GD#getters: "Function and method names should not use a Get or get prefix, unless the
     underlying concept uses the word 'get' (e.g. an HTTP GET)".
   - GB#naming-conventions.
2. **Coverage: NONE** (verified by run, `UP-6/` and `EG-N8/`, revive all rules incl.
   `get-return`). No hit on `up006.go:8` or `plant/names/names.go:10`.
3. **Churn** (probe, `^[Gg]et[A-Z0-9_]`, `Test*` excluded, D161's exemptions):
   - not fixed by any interface: 2/5/15 p, 2/0/4 t;
   - same-package interface implementers: 0/1/0 p, 0/9/5 t;
   - interface method declarations: 0/5/3;
   - imported-interface implementers (exempt): self 1 (`plugin.GetLoadMode`, which golangci's
     `register` interface fixes);
   - self otherwise 0.
4. **Recommendation: CUSTOM `getter`**, on `ifaceident.Foreign` and `Local` (Q9). It skips HTTP
   handlers (an `http.ResponseWriter` or `*http.Request` parameter). EG-N8 shares it.

### UP-7 and EG-N10: one-method interfaces named with `-er`

1. **Rule:** EG#interface-names (quoted in Q7).
2. **Coverage: NONE** (verified by run, `UP-7/` and `EG-N10/`; revive all, iface, interfacebloat,
   inamedparam). No hit on `up007.go:5`.
3. **Churn** (probe): not ending in `-er`/`-or`: 3/1/4; ending in `-er` but not method+`er`:
   2/1/10. Self 0.
4. **Recommendation: CUSTOM `ifacename`** (Q7 shape). EG-N10 shares it.

### UP-8 and EG-N11: canonical method names and signatures

1. **Rule:** EG#interface-names: "Read, Write, Close, Flush, String and so on have canonical
   signatures and meanings. To avoid confusion, don't give your method one of those names unless
   it has the same signature and meaning … call your string-converter method String not
   ToString."
2. **Coverage: NONE** (verified by run, `UP-8/` and `EG-N11/`). govet's `stdmethods` (enabled)
   does not list these names; no hit on `up008.go:10, 16, 19, 22, 25, 28`.
3. **Churn** (probe):
   - concrete methods no interface fixes: 10/1/0 p. These are stormglass's sink writers,
     `Flush(ctx) error` / `Close(ctx) error`, and fleet-cli's `bmc.Client.Close(ctx)`.
   - same-package interface implementers: 1/0/0 p, 2/0/0 t;
   - imported-interface implementers (exempt): 1/0/0 (`prometheus.Metric.Write`);
   - interface declarations: 2/0/0 (`sink.MetricsWriter.Flush/Close`);
   - `ToString`: 0/0/0;
   - self 0.
   The `(ctx) error` forms have a standard-library precedent for renaming: `http.Server.Shutdown`.
4. **Recommendation: CUSTOM `canonmethod`**, on `ifaceident.Foreign` and `Local` (Q9). EG-N11
   shares it.

### UP-13 and EG-N6: no stutter; sole type's constructor is `New`

1. **Rule:** CRC#package-names (`chubby.ChubbyFile`), EG#package-names and
   GD#repetitive-with-package (quoted in Q1), GB#avoid-repetition.
2. **Coverage: PARTIAL for UP-13, NONE for EG-N6** (verified by run, `UP-13/`, `EG-N6/`):
   - revive `exported` reports `WidgetFile` (`:5`) and `WidgetCount` (`:8`).
   - Nothing reports `NewWidget` (`up013/widget/widget.go:11`, `plant/widget/widget.go:8`) or the
     loose `tab.NewWriter` (`plant/tab/tab.go:8`).
3. **Churn** (probe): strict `New<Pkg>` 0/0/0, self 0; loose 1/1/0 (Q1).
4. **Recommendation: CUSTOM `ctorname`**, strict trigger (Q1). It closes UP-13's missing clause and
   EG-N6.

### UP-14: method name repeats the receiver type (param/result clauses declined, D164)

1. **Rule:** GB#avoid-repetition: "For methods, do not repeat the name of the method receiver.
   `func (c *Config) WriteConfigTo(w io.Writer) (int64, error)` → `func (c *Config) WriteTo(…)`".
   It also allows "When it is necessary to disambiguate functions of a similar name … extra
   information".
2. **Coverage: NONE** (verified by run, `UP-14/`; revive all, varnamelen). No hit on
   `up014.go:10`.
3. **Churn** (probe, the receiver type's words appear in order in the method name): 0/0/0,
   self 0.
4. **Recommendation: CUSTOM `namerepeat`**, on `nameident.Words`.

### UP-15: variable name repeats its basic type (named-type clause declined, D164)

1. **Rule:** GD#repetitive-with-type: "var nameString string → var name string". The same section
   gives the exception: "If the value appears in multiple forms, this can be clarified either
   with an extra word like raw and parsed or with the underlying representation"
   (`limitStr := r.FormValue("limit")`, `limit, err := strconv.Atoi(limitStr)`). GD#variable-names:
   "It is acceptable to include a type-like qualifier if there are two versions of a value in
   scope, for example … ageString and use age".
2. **Coverage: NONE** (verified by run, `UP-15/`; revive all, varnamelen). No hit on
   `up015.go:9` or `plant/names/names.go:21`.
3. **Churn** (probe, basic-type suffix `String`/`Str`/`Int`/…): 0/0/0, self 0.
4. **Recommendation: CUSTOM, in `namerepeat`.** It skips a name whose de-suffixed form (`limit`)
   is also declared in the same scope (GD's exception; new finding).

### UP-17: no shadowing imports; package names avoid common variable names

1. **Rule:** GB#shadowing and GD#package-names (quoted in Q2).
2. **Coverage:**
   - **Clause 1 (a local shadows an import): already ENFORCED.** gocritic `importShadow` and
     revive `import-shadowing` both report `up017.go:17`. They double-report; recorded in §7.
   - **Clause 2: FULL with ENABLE** (verified by run, `UP-17/`). revive `package-naming` with
     `user-defined-bad-names` extended reports `count/count.go:2`.
3. **Churn:** with the extended list, 0/0/0 and self 0 (Q2). The probe's module-wide alternative
   finds 3/1/9.
4. **Recommendation: ENABLE** revive `package-naming`, adding the Q2 list to
   `user-defined-bad-names`. The planned `pkgname` analyzer is dropped.

### UP-20: printf-style functions end in `f`

1. **Rule:** U#naming-printf-style-functions (quoted in Q10).
2. **Coverage: PARTIAL** (verified by run, `UP-20/`, two runs): goprintffuncname reports
   `up020.go:10`, and misses `:18` and `plant/printfname/printfname.go:10` (source lines in Q10).
3. **Churn** (probe, value-returning wrappers that forward the format): 1/0/0, self 0.
   goprintffuncname today: 0/1/0.
4. **Recommendation: CUSTOM `printfname`** (`Requires: printf.Analyzer`, reading
   `printf.Result.Kind`; D169), with goprintffuncname disabled (Q10).

---

## 5. Rows: slice 5f, imports and docs

### UP-21: import-alias naming, consistency and `pkg` suffix (module-wide clause → P6, D168)

1. **Rule:** GD#import-renaming and GD#package-names (quoted in Q3), and
   GB#protocol-buffer-messages-and-stubs: "The pb suffix is generally used for go_proto_library
   rules".
2. **Coverage: PARTIAL** (verified by run, `UP-21/`):
   - revive `import-alias-naming` reports `str_conv` (`:6`); importas (pb rule) reports `dur`
     (`:8`).
   - Nothing reports the `u`/`nurl` inconsistency (`up021.go:5`, `resolve.go:3`) or the missing
     `pkg` suffix (`resolve.go:3`), except importas `no-extra-aliases`, which is rejected (Q12).
3. **Churn** (probe): consistency per Q3 (a) 0/0/0, (b) 0/0/1; `pkg` suffix 0/0/0 p, 0/0/2 t;
   self 0.
4. **Recommendation: CUSTOM `importalias`.** It covers within-package consistency (Q3 (a)) and the
   `pkg` suffix. The row ends PARTIAL `P6`.

### UP-22: rename only to resolve a collision

1. **Rule:** CRC#imports, GD#import-renaming and U#import-aliasing (quoted in Q11).
2. **Coverage: PARTIAL** (verified by run, `UP-22/`): revive `redundant-import-alias` reports
   `strings "strings"` (`:6`). Nothing reports `fp "path/filepath"` (`:5`), except the rejected
   importas setting (Q12).
3. **Churn** (probe, file-local collision test): 5/6/4 p, 8/3/4 t, self 0. Q11 breaks the hits
   down by kind.
4. **Recommendation: CUSTOM, in `importalias`**, with Q11's (a) allowances.

### UP-24: blank imports only in `main` or tests (embed exception)

1. **Rule:** GD#import-blank (`import-blank-import-_` in the RULES cell): "may only be imported in
   a main package, or in tests that require them … Avoid blank imports in library packages, even
   if the library indirectly depends on them … You may use a blank import of the embed package in
   a source file which uses the //go:embed compiler directive." Also CRC#import-blank and
   EG#blank_import.
2. **Coverage: PARTIAL** (verified by run, `UP-24/`): revive `blank-imports` reports the
   uncommented `_ "image/gif"` (`:9`). It accepts the commented `_ "image/png"` (`:10`), which GD
   still forbids.
3. **Churn:**
   - commented blank imports in libraries (probe): 2/0/0 p. These are stormglass `time/tzdata` in
     `internal/config/station.go:18` and `modernc.org/sqlite` in `internal/sqlite/db.go:15`. GD
     names `time/tzdata` as an example to keep in `main`.
   - uncommented, already reported by revive: 0/2/1.
   - self 0.
4. **Recommendation: CUSTOM `blankimport`.** It reports only the commented library case (Q12
   general rule), and exempts `embed` when the file has `//go:embed`. Its fixture is
   `plant/embedlib`.

### UP-28: package comment form; commands start with the capitalized name (D158)

1. **Rule:** DC#cmd: "The first sentence conventionally begins with the name of the program
   itself, capitalized because it is at the start of a sentence" (`Gofmt formats Go programs.`).
   DC#package: "For multi-file packages, the package comment should only be in one source file".
   Also GD#package-comments and CRC#package-comments.
2. **Coverage: PARTIAL** (verified by run, `UP-28/`):
   - Detached, two docs and no "Package X" prefix are each reported by godoclint, revive
     `package-comments` and/or ST1000.
   - Nothing reports `mainform/main.go` ("This command prints nothing."). godoclint skips
     commands by design (`pkg/check/pkg_doc/pkg_doc.go:67-68`, "Skip command packages"), as do
     ST1000 and revive.
3. **Churn** (probe, a `package main` doc whose first word is not the capitalized directory name):
   1/0/2, self 1.
   - stormglass `cmd/stormglass/backfill_cmd.go:1` "Package main runs the";
   - diyddns `cmd/diyddns-{client,server}/main.go:1` "Command diyddns-client is the";
   - self `docs/proposed/snippets/cmd/server/doc.go:1`, the snippet D158 fixes.
4. **Recommendation: CUSTOM `cmddoc`**, on `docident.PackageDoc`.

### UP-29: bool functions documented with "reports whether"

1. **Rule:** DC#func (quoted in Q6).
2. **Coverage: NONE** (verified by run, `UP-29/`; godoclint all, godot). No hit on `up029.go:5, 8`
   or `plant/docs/docs.go:5, 8`.
3. **Churn:** Q6 (recommended shape: 0/2/1, self 0).
4. **Recommendation: CUSTOM, in `docphrase`** (D166), with Q6 (b).

### UP-30: deprecation notice is a paragraph starting `Deprecated: `

1. **Rule:** DC#deprecations (quoted in Q13).
2. **Coverage: PARTIAL** (verified by run, `UP-30/`; Q13): `@deprecated` (`:17`) and the mid-line
   notice (`:20`) are missed.
3. **Churn:** 0/0/0 under Q13's shape, self 0.
4. **Recommendation: CUSTOM, in `docphrase`.** It reads type and value docs through
   `docident.Of`, the third reader (§1.2).

### UP-31: headings, `MARKER(uid):` notes, accidental code blocks, nested lists (D166)

1. **Rule:** DC#notes: "Notes are special comments of the form MARKER(uid): body. MARKER should
   consist of 2 or more upper case [A-Z] letters … uid is at least 1 character". Also
   DC#headings and DC#mistakes.
2. **Coverage: PARTIAL** (verified by run, `UP-31/`):
   - gofmt and goimports report the heading (`up031.go:7`), the code block (`codeblock.go:4`)
     and the nested list (`list.go:6`).
   - Only godox reports `BUG: …` (`note.go:5`), and godox is rejected (Q12).
   - gocritic `todoCommentWithoutDetail` (enabled) reports only a bare `// FIXME` (`plant :18`).
3. **Churn** (probe, a 2+ upper-case marker not followed by `(`): 0/0/0 p, 3/0/0 t (stormglass
   `// TODO: implement with testcontainers` ×3), self 0.
4. **Recommendation: CUSTOM, in `docphrase`.** It reports D166's bare `TODO:`/`FIXME:` notes (any
   2+ upper-case marker without `(uid)`) in all comments, because go/doc collects notes from every
   comment.

### UP-33: runnable `Example*` functions belong in `_test.go`

1. **Rule:** GD#examples: "Runnable examples belong in the test file, not the production source
   file." CRC#examples: "When adding a new package, include examples of intended usage".
2. **Coverage: NONE** (verified by run, `UP-33/`; testableexamples, govet `tests`, godoclint all).
   No hit on `up033.go:8`; the godoclint hit at `:1` is line length.
3. **Churn** (probe, `func Example*` without a receiver in a non-test file): 0/0/0, self 0.
4. **Recommendation: CUSTOM `examplefile`.** "Packages should have examples" is noted, not
   counted (D174). go-standards §8.1 agrees: examples go in `foo_test`.

### GS-39: package doc lives in `doc.go` (D157)

1. **Rule:** go-standards §11.2: "Package-level docs live in a `doc.go` file in the package." This
   is stricter than DC#package ("only be in one source file"); the roadmap records it as kept and
   enforced.
2. **Coverage: NONE** (verified by run, `GS-39/`; godoclint `default: all` incl. `single-pkg-doc`
   and `require-pkg-doc`). The plants `names`, `docs` and `widget`, each documented in a
   non-`doc.go` file, are not reported.
3. **Churn** (probe, the package doc is in a non-test file other than `doc.go`): 16/19/24
   packages, self 0. Packages with no doc: 0/2/0, already reported by godoclint. D157's recon
   figure was 60.
4. **Recommendation: CUSTOM `pkgdocfile`**, on `docident.PackageDoc`, with no single-file exemption
   (D157).

---

## 6. Rows: slice 5g, declarations and control flow

### UP-87: return `nil`, not `[]T{}`; test emptiness with `len`

1. **Rule:** U#nil-is-a-valid-slice and GD#nil-slices (quoted in Q4).
2. **Coverage: PARTIAL** (verified by run, `UP-87/`): revive `enforce-slice-style` (`nil`)
   reports `up087.go:7`. Nothing reports `:14`, or the plants `plant/slices/slices.go:6, 13`.
3. **Churn** (probe, any slice-typed operand of `== nil`/`!= nil`): 0/2/6 p, 1/5/16 t, self
   3/1. Under Q4 (b), applied by hand to the 8 production hits: 0/1/0 p.
4. **Recommendation: CUSTOM `emptyslice`**, narrowed (Q4 (b)); roadmap open point.

### UP-94: same variable assigned in both branches

1. **Rule:** U#unnecessary-else (quoted in Q16).
2. **Coverage: NONE** (verified by run, `UP-94/`; ineffassign, wastedassign, nestif, revive all).
   No hit on `up094.go:9`. The plant variant `plant/slices/slices.go:17` is reported by
   ineffassign and wastedassign only because of its wasted `a := 10`, which is a different rule.
3. **Churn** (probe): 1/0/4 p, self 1. After Q16's filter, applied by hand: 0/0/1, self 0.
4. **Recommendation: CUSTOM `ifassign`** (with UP-95), on `stmtident.Mentions` and
   `exprident.CallFree`.

### UP-95: reduce scope with if-init, without adding nesting

1. **Rule:** U#reduce-scope-of-variables (quoted in Q5).
2. **Coverage: NONE** (verified by run, `UP-95/`; ineffassign, wastedassign, noinlineerr). No hit
   on `up095.go:17`.
3. **Churn:** Q5 (recommended error-only single-line: 4/1/2 p, 29/14/30 t, self 0/2).
4. **Recommendation: CUSTOM, in `ifassign`** (Q5 (a)).

### UP-96: raw strings to avoid escaping; backticks for multi-line constants

1. **Rule:** U#use-raw-string-literals-to-avoid-escaping: "Use these to avoid hand-escaped
   strings which are much harder to read." GB#constant-strings: "Prefer to use backticks (`) when
   constructing constant, multi-line string literals."
2. **Coverage: NONE** (verified by run, `UP-96/`; gocritic all, revive all, staticcheck, dupword).
   No hit on `up096.go:5, 8, 11`.
3. **Churn** (probe):
   - an interpreted literal whose only escapes are `\"`/`\\`, with no backtick: 2/0/2 p,
     10/9/35 t, self 0/2.
   - a constant made of 2+ concatenated `\n`-terminated literals: 0/0/0.
4. **Recommendation: CUSTOM `rawstring`.**

### UP-97: no Yoda conditions

1. **Rule:** GD#conditionals-and-loops: "In conditionals comparing a variable to a constant, place
   the variable value on the left hand side of the equality operator".
2. **Coverage: PARTIAL** (verified by run, `UP-97/`): gocritic `yodaStyleExpr` and ST1017 report
   the literal case (`:9`). Nothing reports the named constant (`Limit == x`, `:14`).
3. **Churn** (probe, a named constant on the left of a comparison with a non-constant): 0/0/0,
   self 0.
4. **Recommendation: CUSTOM `yodaconst`**, for named constants only (Q12 general rule).

### UP-98: no line-broken `if` conditions, signatures or `case` lines

1. **Rule:** GD#conditionals-and-loops, GD#function-formatting and GD#indentation-confusion
   (quoted in Q14).
2. **Coverage: NONE** (verified by run, `UP-98/`). whitespace `multi-if`/`multi-func` fires on
   `:6` and `:13` but checks something else (Q12). gofmt accepts all three lines, and nothing
   reports the `case` list at `:23`.
3. **Churn:** Q14.
4. **Recommendation: CUSTOM `linebreak`**, with Q14's allowed forms.

### UP-100: naked returns only in short functions; no result name that repeats its type

1. **Rule:** CRC#named-result-parameters, CRC#naked-returns and GD#named-result-parameters (quoted
   in Q15). "Named only for naked returns" is intent: revive `bare-return` is not used (D37).
2. **Coverage: PARTIAL** (verified by run, `UP-100/`): nakedret (default 30 lines) reports `:56`.
   `node *Node` (`:12`) is reported only by the rejected nonamedreturns (Q12).
3. **Churn:** Q15 (1/0/0 p, 0/0/1 t, self 1).
4. **Recommendation: CUSTOM `resultname`**, which excludes `error` results (Q15).

---

## 7. Found along the way (not open questions)

- **Self churn the slices must absorb (D184 keeps go-tricorder at 0).** Each count holds under the
  shape §2 recommends:
  - `subtestname` 32;
  - `fatalloop` extension 3;
  - `tablerow` 1 index + 2 func fields;
  - `resultname` 1;
  - `recvname` 1;
  - `cmddoc` 1, the D158 snippet;
  - `emptyslice` 0–4, depending on Q4.
- **Duplicate reports already in the baseline:** gocritic `importShadow` and revive
  `import-shadowing` (UP-17 clause 1); revive `receiver-naming` and ST1006 (`this`, `self`, `_`);
  revive `var-naming` and ST1003 (initialisms, ALL_CAPS). D176 covers only new rules. Dropping one
  of each pair would be a separate, unscheduled cleanup.
- **The `nameident` word splitter needs a digit boundary.** The probe's first splitter read
  `s3Dest` as one word and produced 5 false `recvname` hits in fleet-cli. A digit followed by an
  upper-case letter ends a word.
- **godoclint pkg-doc and main:** godoclint's `pkg-doc` never checks `package main`
  (`pkg_doc.go:67-68`), so `cmddoc` cannot be replaced by a godoclint setting.
