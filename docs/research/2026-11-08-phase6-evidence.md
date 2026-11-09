# go-tricorder Phase 6, module-wide rules: evidence pack

**Date:** 2026-11-08, against `phase6-design` at `baaeef8`.
**Use:** input to the Phase 6 brainstorm and design. Nothing here is a decision. It answers canon,
coverage, churn and rule shape for the four `P6` rows. *How* the module-wide view is obtained
(module plugin vs standalone command) is a separate question, not covered here; §4 lists one
measured fact that bears on it. Settled points are not reopened: D153 (reporting bar), D154 (no
auto-fixes), D172 (message form), D173 (test files checked by default), D176 (interplay), D207
(UP-21 within a package, renames only), D216 (importas `no-extra-aliases` not enabled).

**Scratch (not shipped, git-ignored):** `.superpowers/research/2026-11-08-phase6/evidence/`
(`git check-ignore -v` → `.gitignore:4:.superpowers/`). Paths below are relative to it.
- `src/`: the primary sources, downloaded 2026-11-08 with `curl` and converted to text with each
  heading's HTML `id` (`gd`, `gb`, `gg`: Google style Decisions, Best Practices, Guide; `crc`:
  Go Code Review Comments; `eg`: Effective Go; `uber.txt`: Uber `style.md`; `gen`: the Go blog's
  "When To Use Generics"). Every quote below was copied from these files, and every anchor was
  checked against the HTML `id`s.
- `fixture/`: module `example.com/fx`, 15 packages, one evidence line per missing clause (listed
  per row in §3).
- `probe/main.go`: a type-checked `golang.org/x/tools/go/packages` probe (`Tests: true`,
  `NeedTypes|NeedTypesInfo|NeedSyntax|NeedName|NeedFiles|NeedImports|NeedDeps|NeedModule`). It
  loads `./...` of one module and prints the four rows' buckets with `file:line` lists. Its output
  on the fixture (`out/fixture.probe.txt`) has every planted line in the expected bucket.
- `out/<corpus>.probe.txt` for `stormglass`, `fleet-cli`, `diyddns` and `self` (this worktree).
  All four loaded with 0 package errors.
- `base.yml` (a copy of `config/golangci.yml`) and `cand.yml`, made by `mkcand.py`: the baseline
  plus iface with all five analyzers (`identical`, `unused`, `opaque`, `unexported`,
  `unusedmethod`), interfacebloat `max: 1`, ireturn rejecting everything, unused, importas with
  `no-unaliased`, `no-extra-aliases` and a two-entry alias map, revive `enable-all-rules`,
  gocritic `enable-all`, unparam, inamedparam and dupl.
- `out/fixture.{base,cand,cand-iface-only}.txt`: the coverage runs.
  `out/<corpus>.base-iface-tricorder.txt`: the baseline with `--enable-only iface,ireturn,tricorder`
  over each corpus, to see which probe hits the shipped linters already report.

**Corpora:** `/tmp/go-tricorder-5dg/corpora/{stormglass,fleet-cli,diyddns}`, re-extracted
from `aef62c4`, `b06d236` and `0d476ac` with `git archive` and compared with `diff -rq`: 0
differences. The corpora were only read.

**Binary:** `bin/custom-gcl` (not rebuilt): golangci-lint v2.14.0, go1.27.3, iface v1.5.1,
ireturn v0.4.1, interfacebloat v1.1.0, importas v0.2.0, revive v1.17.0, staticcheck v0.8.1,
unparam `v0.0.0-20260823230713`, x/tools v0.50.0 (`go version -m bin/custom-gcl`).

**Commands** (run from `fixture/`, or from the corpus directory):
```
GOLANGCI_LINT_CACHE=<scratch>/gcl-cache <repo>/bin/custom-gcl run --config <repo>/config/golangci.yml \
  --output.text.path stdout --output.text.print-issued-lines=false --show-stats=false \
  --max-issues-per-linter=0 --max-same-issues=0 ./...            # → out/fixture.base.txt
… run --config <scratch>/cand.yml … ./...                        # → out/fixture.cand.txt
… run --config <scratch>/base.yml --enable-only iface,ireturn,tricorder … ./...   # corpora
<scratch>/probe/probe <module dir>                               # → out/<name>.probe.txt
```

**Notation:** counts are `sg/hc/dd` (stormglass / fleet-cli / diyddns), then `self`. `p` is
production, `t` is test files. Counts are interfaces, paths or generic declarations, as each row
says, not diagnostics.

---

## 1. Summary

### 1.1 Recommendations

| Row | Coverage by a bundled linter (verified by run) | Churn under the recommended shape, sg/hc/dd, self | Outcome |
|---|---|---|---|
| GS-43 | **NONE** for the missing clause. iface `opaque` fires only on a same-package constructor that returns the interface (`gs43/opaque/opaque.go:15`); nothing fires on `gs43/port/port.go:6` or `internal/svc/svc.go:6` | 0/0/0, self 0 (test types count, Q2). Without test types: 3/1/15 | **CUSTOM** |
| UP-74 | **NONE**. Nothing fires on `up74/worker/worker.go:6`. iface `unexported` reports the *opposite* shape (`up74/hidden/hidden.go:10`) | 0/0/0, self 0 (interfaces in the exported API excluded, Q3). Naive reading: 3/1/16 | **CUSTOM** |
| UP-21 module-wide | **NONE**. tricorder `importalias` does not fire on `up21/delta/delta.go:5` vs `up21/epsilon/epsilon.go:6` (both allowed collision renames). importas fires only on paths listed centrally, and is already rejected (D216) | 0/0/0 p; 1/0/0 with tests (1 path, 2 sites); self 0 | **CUSTOM** |
| UP-82 | **NONE**. Nothing fires on `up82/gen/gen.go:5` or `:19` | 0/0/0, self 0. The module declares 3/0/0 generics, all with ≥2 instantiations | **CUSTOM, narrowed** (Q5); low priority |

No row has a full bundled cover, so no ENABLE outcome. No DECLINE is recommended.

**The finding that matters most:** under the canon-consistent shapes, all four rows cost the three
corpora and go-tricorder almost nothing (one UP-21 path, in stormglass, with tests counted). The
corpora's interfaces are consumer-side interfaces with test fakes, which is the pattern Go Code
Review Comments recommends. The shapes that *would* produce churn (3/1/15 for GS-43, 3/1/16 for
UP-74) would contradict that canon, the personal Go standards' own §8.4, and a shipped iface
analyzer. See Q2 and Q3.

### 1.2 List check (brief vs `RULES.md` vs `docs/roadmap.md`)

- `grep -nE '\| P6 \|' RULES.md` prints exactly GS-43 (`:219`), UP-21 (`:469`), UP-74 (`:522`) and
  UP-82 (`:530`). The roadmap's "Phase 6: Module-wide analysis" lists the same four. **No
  mismatch.**
- **Wording, GS-43 coverage cell:** "iface `opaque` (one package only)" is accurate but
  understates the difference. `opaque` checks a *function* that returns an interface and returns
  only one concrete type. It never counts the implementations of an interface (`opaque/opaque.go`
  Doc: "Detects functions that return an interface type, but only ever return a single concrete
  implementation"). An interface with one implementation and no such constructor is never
  reported, even when both are in one package.
- **Wording, UP-82 status:** NOT-STATIC says "needs a whole-program view". With a module-wide view
  the count is static for everything except exported generics in importable packages (Q5).

---

## 2. Open design questions

Each question gives the canon (quotes from `src/`), jacaudi's position (the personal Go standards
or an earlier ruling), where the two differ, the options with churn and a cited recommendation.
Precedence is D5: personal standards, then the Go team, then Google, then Uber.

### Q1. GS-43 in an importable package

- **Canon.**
  - GB#interface-ownership-and-visibility: "Exporting an interface commits you to maintaining
    that API for external callers." It also lists when the producer should export: "The interface
    is the product: When a package's primary purpose is to provide a common protocol that many
    different implementations must follow, the producer defines the interface. For example,
    io.Writer, hash.Hash."
  - GD#interfaces: "The producer package may export the interface if the interface is the product
    (a common protocol) to prevent interface redefinition bloat."
  - EG#generality goes the other way for one shape: "If a type exists only to implement an
    interface and will never have exported methods beyond that interface, there is no need to
    export the type itself. Exporting just the interface makes it clear the value has no
    interesting behavior beyond what is described in the interface."
- **jacaudi.** Personal Go standards §12: "Do not export an interface if only one implementation
  exists within the same module. Extract the interface when a second consumer appears, not
  before." §12's carve-out for EG#generality covers *standard-library* interfaces only. §2:
  "Default to `internal/` when unsure — it's easier to promote later than to demote." D153/D135:
  a heuristic may report, but a suggested rewrite never changes behaviour unless the message names
  the difference.
- **Difference.** The standard is module-scoped by its own words; the canon's "interface is the
  product" exception is about implementations *outside* the module, which no static check of one
  module can see. In an importable package, unexporting or deleting the interface breaks every
  importer: a behaviour change the message must name.
- **Options** (churn is exported interfaces in importable packages with one in-module
  implementation):
  - (a) Report everywhere, one message. 0/0/0, self 0. Fixture `gs43/port/port.go:6`.
  - (b) Report only in `internal/` and `main` packages. Same corpus churn (every corpus
    interface is under `internal/`), but a library never hears the rule.
  - (c) Report everywhere; in an importable package the message says that unexporting breaks
    importers outside the module, and that an interface that is the product keeps a justified
    `//nolint`.
- **Recommendation: (c).** It enforces the standard as written (module scope, no library
  carve-out) and meets D135 by naming the API break. GB's "interface is the product" becomes the
  documented known false positive (D153). Corpus and self churn is 0 under every option, so the
  choice only matters for future libraries.

### Q2. GS-43: do test-file types (fakes) count as implementations?

- **Canon.** CRC#interfaces: "Go interfaces generally belong in the package that uses values of
  the interface type, not the package that implements those values." "Do not define interfaces on
  the implementor side of an API "for mocking"; instead, design the API so that it can be tested
  using the public API of the real implementation." Its own example defines `type Thinger
  interface { Thing() bool }` in `package consumer` and the fake in `consumer_test.go`
  (`type fakeThinger struct{ … }`). GB#avoid-unnecessary-interfaces: "Export an interface for a
  test double when you have a material need to support substitution."
- **jacaudi.** Personal Go standards §12: "Define interfaces at the consumer site". §8.4: "Prefer
  interface-based fakes over mock-generation libraries. A hand-written fake that implements the
  interface is easier to read". §12's rule counts implementations "within the same module", and
  test files are in the module.
- **Difference.** None on consumer-side interfaces with fakes: both canon and §12 bless them. CRC
  forbids the *implementor-side* interface that exists for mocking.
- **Evidence** (probe; exported, non-generic, non-empty method-set interfaces): 6/3/21 total, self 0.
  - Production implementations only: 0 impl 0/0/0; **1 impl 3/1/15**; ≥2 impl 3/2/6.
  - Every one of the 3/1/15 has at least one test-file implementation (1–6 fakes each), so
    counting test types moves **all** of them to ≥2: 0/0/0 left. No interface's only
    implementation is a test type (0/0/0).
  - Where the sole production implementation lives: another package 3/0/11, the interface's own
    package 0/1/4 (fleet-cli `index.GHRunner`; diyddns `enroll.Clock`, `ipdiscovery.Provider`,
    `service.AuditSink`, `stale.Channel`).
  - The baseline's iface `opaque` already reports 4 of those 5 at their constructors (diyddns
    `oidc.go:96`, `httpprovider.go:27`, `enrollment.go:51`, `mail.go:15`;
    `out/diyddns.base-iface-tricorder.txt`).
- **Options.**
  - (a) Test-file types count. 0/0/0, self 0. Fixture `gs43/fakeonly/fakeonly.go:6` (one real
    type plus a fake) is not reported; `gs43/port/port.go:6` is.
  - (b) Test-file types do not count. 3/1/15, every one a consumer-side interface with fakes,
    which is CRC's own example and §8.4's practice.
  - (c) Test types count only when the sole production implementation is in another package
    (consumer side); an interface whose sole production implementation is in its own package is
    reported even with fakes (CRC's implementor-side clause). 0/1/4, of which `opaque` already
    reports 0/0/4: 0/1/0 new.
- **Recommendation: (a).** A fake is an implementation by §8.4's own words, and (b) would report
  the pattern both §12 and CRC recommend in 19 places. (c) is defensible from CRC but adds one
  net hit over `opaque`, and it reads "for mocking" into the code, which a static check cannot
  see. If jacaudi wants CRC's implementor-side clause, (c) is the shape.

### Q3. UP-74: what counts as "used only internally"

- **Canon.** GD#interfaces: "Keep interface types unexported if they are only used internally
  within a package." GB#interface-ownership-and-visibility: "If an interface is only used
  internally within a package to satisfy a specific logic flow, keep the interface unexported.
  Exporting an interface commits you to maintaining that API for external callers."
- **jacaudi.** RULES.md UP-74 ("unexported if only used internally"). Personal Go standards §12 is silent
  on visibility beyond GS-43.
- **Difference.** None on the rule. The question is what "used" means.
- **Evidence** (exported interfaces whose name no other package's code references, decl excluded;
  6/3/21 considered, self 0):
  - Naive (name not referenced outside the package): **3/1/16**.
  - Of those, appearing in an exported signature, field or method of their own package: **3/1/16**
    (every one; e.g. diyddns `auth.DeviceReader` in `func NewVerifier`, stormglass
    `httpserver.ObservationReader` in field `Deps.Observations`). Not exposed: **0/0/0**.
  - Referenced only by the package's own external `_test` package: 0/0/0. Only by other packages'
    tests: 0/0/0.
  - Verified by run: an unexported interface in an exported signature is reported by iface
    `unexported` (`up74/hidden/hidden.go:10: unexported: unexported interface 'step' used as
    parameter in exported function 'Run' (iface)`, `out/fixture.cand-iface-only.txt`). The naive
    fix would trade a UP-74 report for that one.
- **Options.**
  - (a) Naive: report when no other package names the interface. 3/1/16. Callers satisfy these
    interfaces without naming them, so the interface *is* used externally.
  - (b) Report only when no other package (production or test, including the own external
    `_test` package) names it **and** it appears in no exported function, method, field, variable
    or exported type of its package. 0/0/0, self 0. Fixture `up74/worker/worker.go:6`.
- **Recommendation: (b).** An interface in an exported signature is the package's API contract,
  not something "only used internally". A `_test` package reference counts as external use, since
  the external test package sees only the exported API (personal Go standards §8.1 puts examples
  there), and unexporting would break it.

### Q4. UP-21 module-wide: canonical alias, ties, default names

- **Canon.** GD#package-names: "If a given import is renamed in multiple files, particularly in
  the same or nearby packages, the same local name should be used wherever possible for
  consistency." GD#import-renaming: "Try to be consistent by always using the same local name for
  the same imported package." "In the event of a name collision, prefer to rename the most local
  or project-specific import."
- **jacaudi.** D207 (option (a) of the 5dg pack's Q3): only renames count, default names do not;
  `importalias` report 1 reports **every** spec of an inconsistent path "naming the other aliases
  and files, so the result does not depend on file order". The personal Go standards are silent.
- **Difference.** None. GD says "wherever possible": a collision rename in one file may force a
  name that another file does not need.
- **Evidence** (paths with ≥2 local names across the module; `importalias`'s rule that an alias
  equal to the package name is no rename):
  - (a) Renames only: 1/0/0 p, 2/0/0 with tests; self 0. Both stormglass paths are cross-package.
    - `go.opentelemetry.io/otel/log/global`: `logglobal` (`internal/otel/setup.go:27`) vs
      `otellogglobal` (`cmd/stormglass/main.go:36`). `importalias` report 3 ("drop the alias")
      already fires on **both** sites (`out/stormglass.base-iface-tricorder.txt`).
    - `github.com/prometheus/client_golang/prometheus`: `promclient` (`cmd/stormglass/main.go:33`)
      vs `prom` (`internal/otel/promnames_test.go:11`). Both are collision renames, and
      `importalias` reports neither. **This is the one residual: 0/0/0 p, 1/0/0 with tests
      (2 sites), self 0.** It is a tie (1:1).
  - (b) Default names count as well: 4/1/1 p, 4/1/2 with tests. It adds, with test sites
    counted, stormglass `promclient` vs default `prometheus` ×13, `dto` ×4 vs default `io_prometheus_client` ×2,
    `otelapi` vs default `otel` ×3; fleet-cli `talosconfig` vs default `config` (already reported
    by report 3); diyddns `emailpkg` vs `email` and `metricnoop` vs `noop` (both within one
    package, which D207 already excluded). `promclient` is a forced collision rename in `main`, so
    (b) would demand the impossible there.
- **Options.**
  - (a) Majority alias is canonical; report the minority sites; on a tie, report every site.
  - (b) The first site in path order is canonical. The result depends on file layout.
  - (c) Report every site of an inconsistent path, naming the other aliases and their files, as
    `importalias` report 1 does within a package.
- **Recommendation: (c), renames only, and only renames that `importalias` report 3 does not
  already flag.** (c) has no tie rule to invent and matches the shipped within-package report
  (DRY: one wording, one rule ID); the message may name the most common alias as a hint. Renames
  only follows D207 and GD's "is renamed". Skipping report-3 sites follows D176: a rename that
  should be dropped is reported once, with the fix that removes the inconsistency too.

### Q5. UP-82: ship, decline, or keep NOT-STATIC

- **Canon.** GD#generics: "Do not use generics just because you are implementing an algorithm or
  data structure that does not care about the type of its member elements. If there is only one
  type being instantiated in practice, start by making your code work on that type without using
  generics at all. Adding polymorphism later will be straightforward compared to removing
  abstraction that is found to be unnecessary." Also "be wary of premature use. See the
  discussion on least mechanism." Go blog, "When To Use Generics" (#write-code): "Start by writing
  functions. It's easy to add type parameters later when it's clear that they will be useful";
  (#one-simple-guideline): "avoid type parameters until you notice that you are about to write
  the exact same code multiple times." CRC, EG and Uber say nothing on generics (searched).
- **jacaudi.** The personal Go standards are silent on generics. RULES.md marks UP-82 NOT-STATIC, Phase P6, and
  the roadmap calls it "Low priority".
- **Difference.** GD says "start by", advice on how to begin, and "in practice" means the code's
  real uses. Within one module, the uses are countable. Exported generics in an importable
  package are not: other modules may instantiate them.
- **Evidence** (probe; generic funcs and types declared in production files, distinct concrete
  type-argument lists over the module, tests included): 3/0/0 declared, self 0 (go-tricorder's
  generics are all under `testdata/`, outside `./...`). Bucketed 0 / 1 / ≥2: 0/0/0, 0/0/0,
  3/0/0. The three are stormglass `httpserver.deref` (2), `postgres.drainChannel` (5) and
  `sqlite.execBatch` (6), all unexported. Exported generics in importable packages: 0/0/0.
- **Options.**
  - (a) Ship narrowed: report a generic func or type that is unexported, or exported from an
    `internal/` or `main` package, with exactly one distinct concrete instantiation in the module
    (tests included). An instantiation whose type argument is another generic's type parameter
    makes the count unknown, so the declaration is skipped. 0/0/0, self 0. Fixture
    `up82/gen/gen.go:19` (`first`, only `int`).
  - (b) As (a), plus exported generics in importable packages, with a message naming the risk to
    other modules (Q1's pattern). Fixture `up82/gen/gen.go:5` (`Map`) and `:14` (`Box`). 0/0/0.
  - (c) Keep NOT-STATIC or DECLINE, citing GD's "start by" (advice, not a prohibition).
- **Recommendation: (a)**, as the last analyzer of the Phase 6 slice, with RULES.md moving from
  NOT-STATIC to ENFORCED (exported generics in importable packages noted as not static). The
  count is exact, it costs nothing today, and it enforces GD's only concrete test ("only one type
  being instantiated in practice"). It differs from D190's decline of UP-90: that rule needed a
  clarity judgement no check can make, while this is a count. If jacaudi rates "start by" as
  advice only, (c) has a primary-source reason.

### Q6. GS-43 and UP-74 on the same interface

- **Canon.** Both rows come from the same guidance (§12; GD#interfaces), and their fixes differ:
  GS-43 says unexport *or remove* the interface; UP-74 says unexport it.
- **Evidence.** Under the naive shapes (Q2 (b), Q3 (a)) the two overlap on 2/1/13 interfaces.
  Under the recommended shapes, both are 0/0/0, so the overlap is 0. A fixture interface that is
  unexposed, unreferenced elsewhere and singly implemented trips both.
- **Options.** (a) Two diagnostics at one line. (b) One analyzer reports at most once per
  interface: GS-43's message wins when both hold, because "use the concrete type" subsumes
  "unexport". (c) UP-74 skips interfaces GS-43 reports.
- **Recommendation: (b), with the two rules as clauses of one analyzer** (working name `ifaceuse`).
  They need the same module-wide facts (implementations and references per exported interface),
  so one analyzer is DRY tier A, and one diagnostic per line matches the D176 practice of never
  reporting a line twice.

### Q7. GS-43 vs iface `opaque` (new)

- **Evidence.** In the fixture, `gs43/opaque/opaque.go` gets `opaque` at the constructor (`:15`),
  and GS-43 would report the declaration (`:6`). In the corpora under Q2 (a), GS-43 reports 0 of
  the 7 interfaces `opaque` reports on (each has ≥2 implementations once fakes count).
- **Options.** (a) Report anyway: a different line and fix (the interface vs the constructor's
  return type). (b) Skip interfaces with a same-package constructor that `opaque` would report.
  That couples the analyzer to another linter's internals, which the 5dg pack's Q10 rejected.
- **Recommendation: (a).** The two reports agree (both say the abstraction is not needed), and
  under the recommended Q2 the overlap is 0 in every measured module.

### Q8. GS-43: what is "an implementation" (new)

- **Evidence and choices the probe made, for the design to confirm.**
  - Concrete named types (not interfaces, not type parameters, not aliases), where `T` or `*T`
    satisfies `types.Implements`. Types declared inside functions count; test fakes often are.
  - A struct that embeds the interface counts (Go says it implements it); this is a common fake
    shape.
  - A generic type was skipped, because it implements only once instantiated. Corpus count
    affected: 0.
  - An empty interface, a constraint-only interface (type terms) and a generic interface are not
    method-set interfaces in the GS-43 sense; all 0/0/0, self 0.
- **Recommendation:** keep those choices. Constraint and generic interfaces stay out of GS-43;
  generic constraints are UP-82's area.

---

## 3. Rows

### GS-43: no exported interface with a single implementation in the module

1. **Rule:** personal Go standards §12 (quoted in Q1). Canon in support: CRC#interfaces "Do not
   define interfaces before they are used"; GB#avoid-unnecessary-interfaces "The most common
   mistake is creating an interface before a real need exists", and its first case for an
   interface, "Multiple implementations: When there are two or more concrete types that must be
   handled by the same logic". Uber is silent on single-implementation interfaces (searched).
2. **Coverage: NONE for the missing clause** (verified by run).
   - Baseline (`out/fixture.base.txt`): iface `opaque` and ireturn fire on
     `gs43/opaque/opaque.go:15` only. Nothing fires on `gs43/port/port.go:6` (sole
     implementation `gs43/adapter/adapter.go:7`) or `internal/svc/svc.go:6` (sole implementation
     in `internal/svcimpl`).
   - Candidate (`out/fixture.cand.txt`, all five iface analyzers and the rest): the same two
     declarations get no single-implementation report. `unusedmethod` fires on
     `opaque.go:7`, which is a different rule.
   - golangci-lint's `unused` cannot help: it hard-codes `ExportedIsUsed: true`
     (`pkg/golinters/unused/unused.go:92`, v2.14.0).
3. **Churn** (interfaces): Q2. Recommended shape 0/0/0 p+t, self 0; production-only counting
   3/1/15.
4. **Recommendation: CUSTOM**, the GS-43 clause of one interface analyzer (Q6), test types
   counting (Q2), all packages with the risk named in importable ones (Q1). Message:
   - `exported interface Store has one implementation in the module (adapter.Map); use the
     concrete type, or unexport the interface until a second implementation exists (personal Go
     standards §12)`
   - in an importable package, appended: `unexporting it breaks importers outside the module; if
     the interface is the product, keep it with a justified nolint (personal Go standards §12;
     Google style: interface ownership and visibility)`.
   - Known false positive (D153): a protocol interface meant for other modules to implement.

### UP-74: keep interfaces small, and unexported if only used internally

1. **Rule:** GD#interfaces "Design interfaces to be small for easier implementation and
   composition … Keep interface types unexported if they are only used internally within a
   package." GB#interface-ownership-and-visibility (quoted in Q3). GB#designing-effective-interfaces:
   "Keep interfaces small". EG#interfaces: "Interfaces with only one or two methods are common in
   Go code".
2. **Coverage: PARTIAL** (verified by run). interfacebloat (`max: 5`, enabled) covers "small". For
   the missing clause nothing fires on `up74/worker/worker.go:6` in either run. iface `unused`
   reports an interface unused *in* its package, which is not this clause. iface `unexported`
   reports the inverse (`up74/hidden/hidden.go:10`, Q3).
3. **Churn** (interfaces): Q3. Recommended shape 0/0/0, self 0; naive 3/1/16.
4. **Recommendation: CUSTOM**, the UP-74 clause of the same analyzer (Q6), with Q3's definition.
   Message: `exported interface Step is used only inside package worker; unexport it (Google
   style: interfaces)`.

### UP-21: import-alias consistency across the module (within-package and `pkg` suffix shipped, D207)

1. **Rule:** GD#package-names and GD#import-renaming (quoted in Q4). Uber#import-aliasing: "Import
   aliasing must be used if the package name does not match the last element of the import
   path … In all other scenarios, import aliases should be avoided unless there is a direct
   conflict between imports."
2. **Coverage: NONE for the module-wide clause** (verified by run).
   - Baseline: `importalias` does not fire on `up21/delta/delta.go:5` (`crand`) or
     `up21/epsilon/epsilon.go:6` (`cryptorand`), two packages renaming `crypto/rand` to avoid a
     collision with `math/rand/v2`. It does fire on `up21/alpha` and `up21/beta`'s renames
     (`str`/`stx`, `p`/`storeport`), but as report 3 ("without a collision; drop the alias"),
     not as an inconsistency.
   - Candidate: importas fires on `epsilon.go:6` only because the candidate config lists
     `crypto/rand: crand` centrally. It infers nothing and reports every unlisted import
     (`gamma.go:4`, `delta.go:6`, …). D216 already rejects it.
3. **Churn:** Q4. Paths: renames only 1/0/0 p, 2/0/0 with tests, self 0. Net of report 3:
   0/0/0 p, 1/0/0 with tests (stormglass `prometheus`: `promclient` `cmd/stormglass/main.go:33`,
   `prom` `internal/otel/promnames_test.go:11`), self 0.
4. **Recommendation: CUSTOM**, the module-wide extension of `importalias` report 1 (Q4 (c)),
   skipping renames report 3 flags. The row then ends ENFORCED. Message, at every site: `import
   "crypto/rand" is renamed to cryptorand here and to crand in up21/delta/delta.go; use one alias
   across the module (Google style: import renaming)`.

### UP-82: don't write generics with only one instantiation

1. **Rule:** GD#generics and the Go blog (quoted in Q5); GG#least-mechanism: "It is easy to add
   complexity to code as needed, whereas it is much harder to remove existing complexity after it
   has been found to be unnecessary."
2. **Coverage: NONE** (verified by run). Nothing reports `up82/gen/gen.go:5` (`Map`, one
   instantiation from `up82/use`), `:14` (`Box`, one) or `:19` (`first`, one). ireturn's
   "returns generic interface (T)" on `:17`/`:19` and revive `confusing-naming` on `:22` are
   unrelated rules.
3. **Churn:** Q5. 0/0/0 under every option, self 0.
4. **Recommendation: CUSTOM, narrowed** (Q5 (a)); low priority. Message: `generic function first
   is instantiated only with int in this module; write it for int without type parameters
   (Google style: generics)`.

---

## 4. Found along the way (not open questions)

- **Where the single implementations live, for the "how" question.** Of the 14 consumer-side
  interfaces whose sole production implementation is in another package (3/0/11), the
  interface's package imports the implementation's package in 10 cases, the implementation's
  package imports the interface's in 2, and **neither imports the other in 2** (diyddns
  `feed.Authenticator` ← `service.FeedService`, `service.TokenCloser` ← `feed.Hub`; checked with
  `go list -deps`). Go's structural typing means implementations need no import of the interface.
  Analysis facts flow only from a dependency to its importers, so no per-package fact can link
  those two pairs. This bears on GS-43's mechanism and is passed on without a recommendation.
- **Zero self churn.** go-tricorder has no exported interface outside `testdata/`, no generics
  outside `testdata/`, and no inconsistent alias. D184 (self stays at 0) costs nothing here.
- **The corpora all follow §12 already.** Every exported interface in the three corpora is under
  `internal/`, and every singly-implemented one has fakes. That is why Q2 and Q3 decide churn
  between 0 and 19 interfaces.
- **iface `unexported` is a natural companion, not enabled.** It would report an unexported
  interface in an exported signature, the mirror image of UP-74. Enabling it is outside the P6
  rows; it is noted for jacaudi, and its churn was not measured.
- **GD#interfaces has been rewritten** since the Phase 2 catalogue: it now carries "Keep interface
  types unexported if they are only used internally within a package" (UP-74's source) and the
  "interface is the product" exception. RULES.md's `GD#interfaces` code is still right.

## 5. Could not verify

- **Implementations and instantiations in other modules.** No check of one module can see them;
  Q1 and Q5 depend on that.
- **The probe's UP-21 "allowed rename" test is approximate.** It reproduces `importalias`
  allowances (1) import or package-scope collision, (2) name differs from path and (5)
  uninformative name, but not (3) a local-identifier collision or (4) the same alias elsewhere in
  the package. The residual (1/0/0 with tests) was therefore checked against a real
  `importalias` run, not the probe.
- **UP-74 API exposure** is a type walk (depth 6) over exported funcs, vars, fields, interface
  methods and embeddeds, and exported methods. Exposure through an exported *unnamed* composite
  nested deeper than that was not tested.
- **Generic methods.** The probe skips functions with receivers. Whether go1.27 accepts methods
  with their own type parameters was not checked; if it does, UP-82 must count them.
- **"Extract the interface when a second consumer appears"** (§12's second sentence) is about
  consumers, not implementations. It was not measured or shaped; RULES.md GS-43 covers only the
  implementation count.
- **iface `unexported` churn** on the corpora and on self (§4) was not measured.
