# tricorder Phase 2: map the upstream catalogue — Design

**Date:** 2026-09-28
**Status:** Revised after design gate 1 (`docs/research/phase2-design-gate-1.md`).
Decisions D43–D55 were made with jacaudi in the brainstorming session; D56 is a controller ruling from the final integration review.
**Builds on:** [`2026-09-27-tricorder-design.md`](2026-09-27-tricorder-design.md), the
Phase 1 design (D1–D42). Every Phase 1 decision stands; this design amends only D42(1) (D43).
**Roadmap:** [`docs/roadmap.md`](../roadmap.md), Phase 2 items 0–4.
**Evidence:** [`docs/research/upstream-probe.md`](../research/upstream-probe.md) and its
fixture module, now [`e2e/testdata/upstream/`](../../e2e/testdata/upstream/) (moved there from
`docs/research/testdata/upstream/` by Task 2). The
probe document is the binding source for every `RULES.md` cell this phase writes.

## 1. Goal

Phase 2 has two goals:
- Turn all 124 `UNMAPPED` rows of `RULES.md` (`UP-1`…`UP-124`, from `upstream-rules.md`)
  into proven statuses. Each status carries committed evidence, and CI fails when that
  evidence drifts.
- Close the gaps that existing golangci-lint v2.14.0 settings can close without
  contradicting a settled decision.

The roadmap's order is kept: item 0 (the `internal/typeident` refactor) runs first, as its own
task.

**Exit (roadmap):** `RULES.md` has no `UNMAPPED` rows, and the GAP rows are listed for P3, P5
and P6.

## 2. Non-goals

- **New analyzers.** GAP rows are recorded for P3, P5 and P6; none is implemented here. The Go
  code this phase changes is limited to three things:
  - `internal/typeident` and its five callers;
  - `e2e/e2e_test.go`;
  - a URL-anchor test in `tricorder_test.go`.
- **Settings that contradict a settled decision, or cannot be made deterministic.** They stay
  out even where they would close a gap:
  - `gofumpt`, `gci`, ruleguard, `funcorder`/`decorder`;
  - revive `bare-return`, `argument-limit`, `unnecessary-format` and `string-format`
    (D49–D51, D54).
- **The P3/P5 standards conflicts from the roadmap table.** UP-19 (validate at first use vs
  `Must*`) and UP-83 (builders vs option structs) stay GAP until those phases.
- **Changes to go-standards.** Phase 2 changes no reference doc. The Appendix F change
  proposed during brainstorming went away with `string-format` (D54).
- **Parked `.project/ISSUES.md` items.** The `floor:check` loosening routes and the
  `mgg-snapshot.sh` marker guard stay parked (D53).

## 3. Decisions (continuing the Phase 1 log)

| # | Decision | Chosen | Why |
|---|---|---|---|
| D43 | Shared type identity (amends D42(1)) | New package `internal/typeident` with `Is(t, path, name)` and `IsOrPtr(t, path, name)`. Analyzers may depend on `x/tools`, `internal/gover`, `internal/scope` and `internal/typeident` | jacaudi, 2026-09-28. Five copies of one named-type check had drifted: `benchloop` lacked `types.Unalias`, and Go 1.27 removed the `gotypesalias` GODEBUG, so aliases are always materialised. Phase 1 final review S4 |
| D44 | When to map | A throwaway probe **during design**. It wrote all 124 fixtures, ran the baseline and every candidate, and measured churn; jacaudi ruled on every conflict before approval. The fixture module is committed as evidence under `docs/research/testdata/upstream/`, and Task 2 `git mv`s it into the suite | jacaudi. The run after approval is unattended, conflicts must reach jacaudi first (standing instruction), and the plan needs real fixtures and real expected output |
| D45 | Golden format | One line per issue: `linter` or `linter/rule`, a space, then `path:line`. Lines are sorted byte-wise with duplicates kept and no message text. **Algorithm:** if `FromLinter` is in the allowlist (`revive, gocritic, staticcheck, gosec, tricorder, govet, modernize, perfsprint, iface`) and `Text` matches `^([A-Za-z0-9-]+): `, the rule is capture 1; otherwise the line is the bare linter name. staticcheck's `SA2002(related information): …` messages don't match, so they render as bare `staticcheck`. Paths are relative to the fixture module (D33). `-update` rewrites the file (go-standards §8.1) | jacaudi. It refines roadmap item 1's `linter file:line`: several linters are rule families, and a linter-only line can't prove which rule fired |
| D46 | Status ↔ evidence invariant | `TestUpstreamStatusMatchesEvidence` (added in Task 3) parses `RULES.md`. It requires exactly 124 `UP-` rows and a Status cell that is exactly one of `ENFORCED`, `PARTIAL`, `GAP`, `DECLINED`, `NOT-STATIC`; anything else fails, `UNMAPPED` included. Each row needs a fixture directory `up<NNN>/`, and every `up*` directory needs a row (no orphans). ENFORCED and PARTIAL rows need ≥ 1 golden line under their directory; GAP, DECLINED and NOT-STATIC rows need 0. ENFORCED means every statically checkable clause is reported; clauses no static check can judge are noted, not counted | Catches a claim without evidence, evidence without a claim, and orphan fixtures. It **cannot** see a clause silently stop firing on an ENFORCED row (the row keeps other lines). The golden diff catches that, so any `-update` that removes a line under an ENFORCED row must re-status that row in the same commit (roadmap Maintenance, §8.3) |
| D47 | Churn rule's fleet repo | `~/src/github/stormglass`, measured **read-only**: `bin/custom-gcl run -c <config>` in that repo, counting new findings against the previous config. The rule applies per setting: more than 20 new findings means its own commit | jacaudi. stormglass is a fleet-contract repo of about 800 `.go` files |
| D48 | Settings enabled (batch A) | The settings in §7: 16 approved, minus the three `string-format` entries (D54), plus godot (D49) and the `pflag` extension of the flag ban. Each adds ≤ 13 findings on stormglass; together +31. tricorder: +0 | jacaudi ("enable all 16"). Each closes a proven clause and contradicts no decision. The flag ban uses its own depguard list, which also exempts `examples/` (D24), per the gate |
| D49 | Churny settings (batch B) | `godot` ships with its **defaults** (declarations, period only; no `capital`) inside batch A: +13. `funcorder` is **declined**. The approved got/want commit was dropped by D54 | jacaudi. `capital: true` flagged sentences that start with an identifier, which Go doc convention allows (about 114 of 127 hits). `funcorder` is Uber-only and caught no bugs (+134) |
| D50 | Conflicts and judgment calls (batch C) | DECLINED: UP-35 origin prefix (go-standards §4.4, Appendix B), UP-119 go-cmp (D23), UP-122 `give`/`want` (Uber-only, D5), UP-32 comment wrapping (C02). UP-120 → GAP P5. `gofumpt` and `gci` not added. revive `argument-limit` (UP-83) and forbidigo `context.Background` (UP-54) deferred to P3. The UP-121 ruling (enforce plus the Appendix F fix) is superseded by D54 | jacaudi ("accept all"). D5 precedence; `gci` duplicates goimports (C03); `gofumpt` would reformat code fleet-wide |
| D51 | ruleguard | Not used, even where a probe rule was precise (UP-38, 42, 43, 44, 48). Those rows go to P3/P5 analyzers | D3 already rejected ruleguard (no version gates, dormant upstream). The probe also found it needs a lint-only dependency in every consumer, and a cache that ignores rule-file edits |
| D52 | UP-124 fixture | `up124/` is a **nested module** (`module example.com/upstream/up124`), linted separately; its lines are prefixed `up124/` in the one golden | Its same-package import cycle is a type error, and golangci-lint then reports only that `typecheck` issue for everything loaded with it (verified) |
| D53 | `.project/ISSUES.md` absorbed | Two items. (1) M2: the four `new(expr)`/`fmt.Appendf`/`b.Loop` rows become PARTIAL, with the cells in §5.3. (2) A root test ties each analyzer's `URL` fragment to a `RULES.md` anchor. Everything else stays parked | jacaudi. Both are the "claims drift" problem this phase exists to fix. ("M2" was the Phase 1 final review's minor finding 2, recorded in the untracked run record; this row is its tracked definition) |
| D54 | revive `string-format` | **Not used.** UP-34 (`?`), UP-106 (other receivers) stay PARTIAL; UP-41, UP-115 and UP-121 are GAP P5 | jacaudi, after design gate 1. `StringFormatRule.Apply` (revive v1.17.0 `rule/string_format.go:28`) writes a shared callback while revive lints files concurrently. Findings are dropped or reported at the wrong file:line (reproduced: 2 of 15 and 4 of 25 runs), and golangci-lint's issue cache can replay a bad run. Unfixed upstream. A lint gate must be deterministic |
| D55 | Where the suite is linted | The e2e test copies the fixture module into `t.TempDir()` (`os.CopyFS`) and lints the copy. Every e2e lint run uses a fresh `GOLANGCI_LINT_CACHE` under `t.TempDir()` | revive `package-directory-mismatch` skips paths matching `testdata` (verified: UP-12 reports nothing in place), and depguard `!**/cmd/**` globs match absolute paths. A temporary copy lints what a consumer's code would produce. A fresh cache means no stale or bad cached result can pass |
| D56 | UP-5 initialisms (final-review fix; amends D48) | revive `var-naming` extra initialisms are DB, IOS, GRPC, not DDOS. UP-5 becomes PARTIAL; `DDoS` and the unexported `iOS`/`gRPC` forms go to P5 | Final integration review S1: revive canonicalises a listed initialism to one case, so listing DDOS made it suggest `BlockDDOS`, which GD's table calls incorrect, and accept `DDOS`. Not enforcing beats enforcing the wrong form. The golden loses one line (215 → 214) |

## 4. Item 0: `internal/typeident` (Task 1)

### 4.1 API (`internal/typeident/typeident.go`)

```go
package typeident

import "go/types"

// Is reports whether t, after unaliasing, is the named type path.name.
func Is(t types.Type, path, name string) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == path && obj.Name() == name
}

// IsOrPtr reports whether t is path.name or a pointer to it, looking
// through aliases on both sides of the pointer.
func IsOrPtr(t types.Type, path, name string) bool {
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		t = ptr.Elem()
	}
	return Is(t, path, name)
}
```

The package doc comment exists **only** in `internal/typeident/doc.go`:

```go
// Package typeident identifies named types by import path and type name,
// looking through type aliases.
package typeident
```

This matches `internal/gover` and `internal/scope` (go-standards §11.2) and keeps godoclint
`single-pkg-doc` satisfied.

### 4.2 Callers (same behaviour, one declared exception)

| Analyzer | Today | After |
|---|---|---|
| `tlsfloor` | `isNamed(t, "crypto/tls", "Config")`: unalias, one pointer deref | `typeident.IsOrPtr(t, "crypto/tls", "Config")` |
| `httptimeout` | `isNamed(t, "net/http", "Client")`: same body | `typeident.IsOrPtr(t, "net/http", "Client")` |
| `cobrarune` | `isCommand(t)`: unalias, one deref | `typeident.IsOrPtr(t, "github.com/spf13/cobra", "Command")` |
| `ctxname` | `isContext(t)`: unalias, **no** deref | `typeident.Is(t, "context", "Context")` |
| `benchloop` | `benchParam`: requires `*types.Pointer`, **no unalias** (`benchloop.go:63`) | `ptr, ok := types.Unalias(pass.TypesInfo.TypeOf(params[0].Type)).(*types.Pointer)`, then `ok && typeident.Is(ptr.Elem(), "testing", "B")` |

The private helpers `isNamed` and `isContext` are deleted. `isCommand` stays as a one-line
wrapper, `return typeident.IsOrPtr(t, "github.com/spf13/cobra", "Command")`, because it has
two call sites and keeps the cobra path in one place.

**The benchloop exception is intended.** A benchmark whose parameter is spelled through an
alias (`type B = testing.B; func BenchmarkX(b *B)`) is now recognised, and a new analysistest
case in `analyzers/benchloop/testdata` pins it. Task 1 is `Kind: refactor`. Its blind A/B
brief must state this one intended behaviour change, so the A/B critic doesn't score it as a
regression.

### 4.3 Tests (TDD)

`internal/typeident/typeident_test.go` is a table test over types built with `go/types`
constructors (`types.NewPackage`, `types.NewTypeName`, `types.NewNamed`, `types.NewAlias`,
`types.NewPointer`). The cases:
- `Is` accepts the named type and an alias of it.
- `Is` rejects a pointer to it, a different path, a different name, a basic type, and the
  universe `error` type (nil `Pkg`).
- `IsOrPtr` also accepts a pointer, a pointer to an alias, and an alias of a pointer, and
  rejects a pointer to a pointer.

RED is the test file compiling against a missing package. The five analyzers' existing
analysistest suites must still pass unchanged.

### 4.4 The D42 amendment in the Phase 1 design and the README

Task 1 edits `docs/designs/2026-09-27-tricorder-design.md` in three places, each citing D43:
- The D42 row, item (1).
- §4's tree gains `internal/typeident/   named-type identity through aliases (D43)`.
- §4.1's sentence becomes "Analyzers depend only on `x/tools`, `internal/gover`,
  `internal/scope` and `internal/typeident` (D42, D43), never on each other."

Task 1 also adds `internal/typeident` wherever `README.md` lists the internal packages.

## 5. The upstream coverage suite (Tasks 2–3)

### 5.1 Layout

```
e2e/testdata/upstream/           module example.com/upstream, go 1.27 (moved from docs/research/testdata/upstream)
  go.mod, go.sum                 testdata-only requires: cobra v1.10.2, pflag v1.0.9, testify v1.12.1,
                                 go-cmp v0.7.0, protobuf v1.36.12, sigs.k8s.io/yaml v1.6.0 (plus indirects)
  up001/ … up123/                one package per row; bad code, one violation per clause, tagged // UP-n
  up124/                         nested module example.com/upstream/up124 (D52)
  expected.txt                   the golden (D45)
```

The root module's `./...`, `go mod tidy`, `govulncheck` and `bin/custom-gcl fmt` all skip
`testdata`. `fmt --diff` and `go mod tidy -diff` were verified; `govulncheck` is inferred from
`go list ./...`, which lists no testdata package. So the deliberately unformatted `up031`,
`up092` and `up104` cannot break `task ci`.

### 5.2 Tests (`e2e/e2e_test.go`, build tag `e2e`)

**Helpers:**
- `var update = flag.Bool("update", false, "rewrite e2e/testdata/upstream/expected.txt")`.
  `gochecknoglobals` and forbidigo are already excluded in `_test.go`, and the flag ban skips
  `$test`.
- `lint` gains a sibling `lintDir(t, dir, config, extra...)` that runs in an absolute
  directory. `lint(t, fixture, …)` becomes `lintDir(t, repoPath(t, "e2e", "testdata", fixture), …)`.
  `lintDir` sets `cmd.Env = append(os.Environ(), "GOLANGCI_LINT_CACHE="+t.TempDir())` (D55),
  and so does every existing e2e test.
- `copyModule(t, name) string` copies `e2e/testdata/<name>` into `t.TempDir()` with
  `os.CopyFS` and returns the copy's path (D55).
- `ruleLines(r report, prefix string) []string` renders every issue per D45, prepending
  `prefix` to the path. The existing `tricorderLines` keeps its own format for the `current/`
  golden, which is unchanged.

**`TestUpstreamCatalogueMatchesExpected` (Task 2):**
- `dir := copyModule(t, "upstream")`, then `lintDir(t, dir, …config/golangci.yml)` (the full
  config, no `--enable-only`) and `lintDir(t, filepath.Join(dir, "up124"), …)`. Both must
  exit 1.
- The lines are `ruleLines(main, "")` plus `ruleLines(nested, "up124/")`, sorted.
- With `-update` it writes `e2e/testdata/upstream/expected.txt` in the repo. Otherwise it
  requires exact equality and prints both lists on mismatch.
- Its failure messages don't use the words "expected" or "actual" (UP-115 style).
- **RED:** run before `expected.txt` exists; it fails reading the golden. **GREEN:** after
  `-update`.

**`TestUpstreamStatusMatchesEvidence` (Task 3, D46):**
- Reads `RULES.md` and selects rows matching `^\| UP-(\d+) \|`.
- The status is the second-to-last cell, splitting the row on ` | `. An escaped `\|` never
  forms ` | `.
- It reads the golden from `e2e/testdata/upstream/expected.txt` and lists `up*` directories
  under `e2e/testdata/upstream/`.
- It fails, listing every violation: wrong row count, a non-token status, a missing or orphan
  directory, or an evidence mismatch.
- **RED:** run against the Task 2 `RULES.md`; all 124 rows are `UNMAPPED`. **GREEN:** after
  the Task 3 rows.

Both tests run in `task e2e`, which `task ci` already calls (D42(5)).

### 5.3 RULES.md changes (Task 3)

- **UP rows.** The `Enforced by`, `Status` and `Phase` cells of every UP row come verbatim from
  `upstream-probe.md` "RULES.md cells":
  - the **Task 3 cells** table for its 23 rows;
  - the **Final cells** table for the other 101.

  The `ID`, `Rule` and `Source(s)` cells are unchanged.
- **Header.** The "Upstream style-guide rules" header changes from "(Phase 2 maps these)" to
  "(mapped in Phase 2)". A sentence follows: "The evidence for `UP-n` is
  `e2e/testdata/upstream/up<NNN>/`, pinned by `expected.txt` and
  `TestUpstreamStatusMatchesEvidence`; a golden update that removes a line under an ENFORCED
  row re-statuses that row in the same commit."
- **Status values.** In the list at the top, `ENFORCED` gains "(every statically checkable
  clause; non-static clauses are noted, not counted)". `UNMAPPED` keeps its definition; it
  becomes unused.
- **M2 (D53).** Four rows are rewritten:

  | Row | Enforced by | Status | Phase |
  |---|---|---|---|
  | GS-63 | tricorder `sprintfbytes` — missing: spread-argument `fmt.Sprint*(format, args...)` calls (P4) | PARTIAL | P4 |
  | GS-83 | tricorder `benchloop` (the three `b.N` loop forms; deliberately skips loops that call `StopTimer`/`StartTimer`/`ResetTimer`) — missing: benchmarks where `b.N` also appears outside the loop (P4) | PARTIAL | P4 |
  | GS-86 | tricorder `newval` (compile-time constant initializers only); modernize `newexpr` (`func f(x T) *T { return &x }` helpers only) — missing: non-constant values and other `&tmp` forms (P4) | PARTIAL | P4 |
  | EG-D2 | same cell as GS-86 | PARTIAL | P4 |
- **URL anchors (D53).** `tricorder_test.go` gains `missingAnchors(rules string, names []string) []string`
  and two tests:
  - `TestMissingAnchors` is a table test: an anchor present, absent, and present for another
    name. It goes RED first.
  - `TestAnalyzerURLsHaveRulesAnchors` checks that each `All()` analyzer's `URL` fragment is
    `tr-<Name>` and that `RULES.md` contains `<a id="tr-<Name>"></a>`.

## 6. Mapping result

| | ENFORCED | PARTIAL | GAP | DECLINED | NOT-STATIC |
|---|---|---|---|---|---|
| Baseline (probe at `049b913`) | 28 | 33 | 52 | 10 | 1 |
| After Task 3 (decision-only rows final) | 28 | 33 | 49 | 13 | 1 |
| After Task 4 (the Phase 2 config) | 38 | 34 | 38 | 13 | 1 |
| After the final-review fix (D56) | 37 | 35 | 38 | 13 | 1 |

Golden sizes (temporary copy, including the `up124/` line) were **163 after Task 2** and
**215 after Task 4**, and were byte-identical across three fresh-cache runs each. The D46
invariant holds at both points. The builder regenerates the golden with `-update` and must
reproduce these counts, since the fixtures and config are fixed.

## 7. Configuration changes (Task 4, `config/golangci.yml`)

Every addition carries a head comment on the line above that cites its source and UP row, per
Phase 1 §8. For example: `# UP-1 (CRC#receiver-names): tricorder caps receiver names at 2 letters; the sources say usually 1–2 (D48).`
Settings that equal the linter's defaults are not written. All values were verified with
`bin/custom-gcl config verify`, a run, and `task floor:check`.

- **`linters.enable` +=** `importas`, `embeddedstructfieldcheck`, `perfsprint`, `godot`.
- **revive `var-naming`**, a floor rule, so only its arguments change (`floor:check` item 2
  compares names only): `arguments: [[], [DB, IOS, GRPC]]` (UP-5; `DDOS` dropped by D56).
- **revive `rules` +=**
  ```yaml
  - name: receiver-naming
    arguments: [{max-length: 2}]
  - name: package-naming
    arguments: [{check-extra-bad-name: true, user-defined-bad-names: [utility, helper, lib, model, testhelper]}]
  - name: import-alias-naming
  - name: redundant-import-alias
  - name: var-declaration
  - name: epoch-naming
  - name: enforce-slice-style
    arguments: [nil]
  - name: max-control-nesting
    arguments: [5]
  ```
- **musttag `functions` +=** `{name: sigs.k8s.io/yaml.Marshal, tag: json, arg-pos: 0}` and
  `{name: sigs.k8s.io/yaml.Unmarshal, tag: json, arg-pos: 1}` (UP-79; go-standards §10 names
  that library).
- **depguard `rules` += a new list** (UP-68):
  ```yaml
  flags-in-main-only:
    files: ["!$test", "!**/cmd/**", "!**/examples/**"]
    deny:
      - pkg: flag$
        desc: flags are defined only in package main (GD#flags)
      - pkg: github.com/spf13/pflag
        desc: flags are defined only in package main (GD#flags)
  ```
  `examples/` is exempt because D24 makes runnable examples `package main` programs.
- **forbidigo `forbid` +=**
  `{pattern: '^atomic\.(Add|And|Or|Load|Store|Swap|CompareAndSwap)(Int32|Int64|Uint32|Uint64|Uintptr)$', msg: use the typed atomics such as atomic.Int64 (U#use-gouberorgatomic)}`
  (UP-64).
- **New settings blocks:**
  - `importas: {alias: [{pkg: '^(.*/)?(\w+pb)$', alias: '${2}'}]}` (UP-21);
  - `embeddedstructfieldcheck: {forbid-mutex: true}` (UP-57; the default `empty-line: true`
    covers UP-76);
  - `perfsprint: {errorf: false}` (UP-109; `errorf` off per C08).
  - `godot` has no settings block: its defaults (declarations, period only) are the decision.

**Churn (Task 4 report re-measures it):**
- stormglass: 439 → 470 (+31). godot 13, enforce-slice-style 9, epoch-naming 5,
  embeddedstructfieldcheck 2, import-alias-naming 2.
- tricorder: +0.

No single setting exceeds 20, so batch A is one commit.

## 8. Documentation

### 8.1 `docs/research/`

Task 2 moves `testdata/upstream/` out. `upstream-probe.md` stays as the evidence record, and
its header is updated to point at `e2e/testdata/upstream/`. The gate report
`phase2-design-gate-1.md` is already committed alongside it.

### 8.2 Root README

Task 1 adds `internal/typeident` to the internal-package list (§4.4). Task 4 adds nothing: the
README does not enumerate linters.

### 8.3 `docs/roadmap.md` (Task 5)

- **Phase 2:** mark it done, with the counts from §6.
- **Item 3:** replace the stale examples. revive `bare-return` is D37, and `error-strings` is
  already on. Point to D48 instead.
- **Phase 3:** add UP-47 (`libpanic`), UP-48 and UP-117 (tests rules), UP-54's Cobra clause and
  UP-83 (options conflict).
- **Phase 4:** add GS-63, GS-83, GS-86 and EG-D2's missing forms (D53).
- **Phase 5:**
  - Replace the "Likely candidates, to confirm in P2" preamble with "Confirmed by the Phase 2
    probe". List every GAP row and missing PARTIAL clause whose Phase cell is `P5`, grouped by
    theme, each with its UP ID.
  - Drop the existing entry "flags defined only in `main`", which Phase 2 closed (UP-68
    ENFORCED).
  - Keep the entries the probe confirmed open: getters, `Must*`, subtest names, got/want, `%q`
    outside `Sprintf`.
  - Add `string-format`'s five clauses (D54).
- **Phase 6:** add UP-74's internal-only clause and UP-82.
- **Maintenance:** add the D46 bump rule (a golden update that removes a line under an
  ENFORCED row re-statuses that row in the same commit) and the D54 note (don't use revive
  `string-format` until the race is fixed upstream).

## 9. Task sequence

| # | Task | Kind | Churn (stormglass / tricorder) |
|---|---|---|---|
| 1 | D43: `internal/typeident`, the five callers, the benchloop alias case, the Phase 1 design amendment, the README | refactor (A/B; benchloop change declared) | 0 / 0 |
| 2 | `git mv docs/research/testdata/upstream e2e/testdata/upstream`; the `lintDir`/`copyModule`/`ruleLines` helpers; `TestUpstreamCatalogueMatchesExpected`; `expected.txt` by `-update` (163 lines); the `upstream-probe.md` header | new | — |
| 3 | RULES.md (§5.3); `TestUpstreamStatusMatchesEvidence`; M2; the URL-anchor tests | docs + tests | — |
| 4 | Batch A config (§7); golden `-update` (215 lines); the 23 RULES.md rows move to their final cells; churn recorded in the report | config | +31 / 0 |
| 5 | Roadmap (§8.3) | docs | — |

Every task ends with `task ci` green. Task 2 adds only the golden test, so the invariant does
not exist yet and cannot fail on `UNMAPPED` rows. From Task 3 on, the invariant must pass after
every commit.

## 10. Testing and done criteria

Each is shown with real command output:
1. `task ci` passes on the merged result: `fmt:check`, `tidy:check`, `lint`, `vuln`, `test`,
   `floor:check` and `e2e`.
2. `go test ./internal/typeident/... ./analyzers/...` passes, including the alias/pointer
   cases and the benchloop alias case.
3. `go test -tags e2e -count=1 ./e2e -run 'TestUpstream'` passes three times in a row.
   `expected.txt` has 214 lines (215 before D56), and the invariant reports 124 rows.
4. `grep -c 'UNMAPPED' RULES.md` prints `1`: only the status-definition line.
5. `bin/custom-gcl config verify` passes for `config/golangci.yml`, and `task floor:check`
   passes all 10 items.

## 11. Risks

| Risk | Mitigation |
|---|---|
| A golangci-lint bump changes a message's leading `<id>: ` or a linter's behaviour | The golden fails loudly. Regenerate with `-update`, review the diff, and re-status any ENFORCED row that lost a line (D46 bump rule) |
| A linter special-cases paths (`testdata`, `cmd/`) | The suite lints a temporary copy (D55). Consumers with a checkout under a `cmd` directory are affected by the `**/cmd/**` globs, a pre-existing limitation of the depguard lists |
| A racy rule makes CI nondeterministic | `string-format` dropped (D54). The suite runs with a fresh cache, and done criterion 3 repeats it three times |
| `enforce-slice-style nil` vs JSON `[]` output | Canon (GD#nil-slices) carves out JSON. Use a justified `//nolint:revive // enforce-slice-style: JSON []` |
| Fixture module dependencies drift (testify, protobuf …) | They are pinned in the testdata `go.mod`, which only the e2e run loads; bumps are deliberate |
| A rename at 100 % similarity hides fixture content from the Task 2 critic | Design gate 1 read all 124 fixtures; the golden and the invariant pin their behaviour |

## 12. Run contract (agreed 2026-09-28)

Copy verbatim into the Phase 2 plan header.

- **Integration:** (a) merge locally into `main` when green, then remove the worktree.
- **Base branch:** `main`.
- **Remote / forge:** none. `git remote get-url origin` prints "No such remote", so there is no
  push and no PR.
- **Ownership:** github.com/jacaudi/tricorder (the intended path) is owned by the user; moot
  for option (a).
- **Direct push to base branch:** never.
- **Branch / worktree:** `feat/tricorder-phase2` at `.worktrees/feat/tricorder-phase2`.
- **Sanctioned test command:** `task ci`.
- **Sanctioned environment:** host toolchain (Go 1.27.1, task 3.51.1, yq v4.53.2). There is no
  `.devcontainer/`.
- **New dependencies:** none in the root module. The testdata module `e2e/testdata/upstream/`
  requires `github.com/spf13/cobra v1.10.2`, `github.com/spf13/pflag v1.0.9`,
  `github.com/stretchr/testify v1.12.1`, `github.com/google/go-cmp v0.7.0`,
  `google.golang.org/protobuf v1.36.12` and `sigs.k8s.io/yaml v1.6.0`, with indirects.
- **Outside the worktree:** read-only churn runs in `~/src/github/stormglass` (never
  write, never run its tasks). `~/.config/reference/` and `~/.claude/` are never written.
- **Network:** allowed for `golangci-lint custom`, module downloads and `govulncheck`.
- **Boundaries:** 8 h wall clock; dispatch cap 6 × tasks + 6; 2 h without a task completing.
- **Worktree after merge:** remove it.
