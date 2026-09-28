# go-tricorder Phase 2: map the upstream catalogue — Design

**Date:** 2026-09-28
**Status:** Draft for the design gate. Decisions D43–D53 were made with jacaudi in the
brainstorming session.
**Builds on:** [`2026-09-27-go-tricorder-design.md`](2026-09-27-go-tricorder-design.md) (the
Phase 1 design, D1–D42). Every Phase 1 decision stands; this design amends only D42(1) (D43).
**Roadmap:** [`docs/roadmap.md`](../roadmap.md), Phase 2 items 0–4.
**Evidence:** [`docs/research/upstream-probe.md`](../research/upstream-probe.md) and its
fixture module [`docs/research/testdata/upstream/`](../research/testdata/upstream/).

## 1. Goal

Phase 2 has two goals:
- Turn all 124 `UNMAPPED` rows of `RULES.md` (`UP-1`…`UP-124`, from `upstream-rules.md`) into
  proven statuses. Each status has committed evidence that fails CI when it drifts.
- Close the gaps that existing golangci-lint v2.14.0 settings can close without contradicting
  a settled decision.

The roadmap's order is kept: item 0 (the `internal/typeident` refactor) runs first as its own
task.

**Exit (roadmap):** `RULES.md` has no `UNMAPPED` rows, and the GAP rows are listed for P3, P5
and P6.

## 2. Non-goals

- **New analyzers.** GAP rows are recorded for P3, P5 and P6; none is implemented here. The
  only Go code this phase changes is `internal/typeident`, its five callers, and the e2e test.
- **Settings that contradict a settled decision or go-standards.** These stay out even when
  they would close a gap: `gofumpt`, `gci`, ruleguard, `funcorder`/`decorder`, and revive
  `bare-return`, `argument-limit` and `unnecessary-format` (D49–D51).
- **The P3/P5 standards conflicts in the roadmap table.** UP-19 (validate at first use vs
  `Must*`) and UP-83 (builders vs option structs) stay GAP and are decided when those phases
  start.
- **Parked `.project/ISSUES.md` items.** The `floor:check` loosening routes and the
  `mgg-snapshot.sh` marker guard (D53) stay parked.

## 3. Decisions (continuing the Phase 1 log)

| # | Decision | Chosen | Why |
|---|---|---|---|
| D43 | Shared type identity (amends D42(1)) | New package `internal/typeident` with `Is(t, path, name)` and `IsOrPtr(t, path, name)`. Analyzers may depend on `x/tools`, `internal/gover`, `internal/scope` and `internal/typeident` | jacaudi, 2026-09-28. Five copies of one named-type check had drifted: `benchloop` lacked `types.Unalias`. Phase 1 final review S4 |
| D44 | When to map | A throwaway probe **during design**. It wrote all 124 fixtures, ran the baseline and every candidate setting, and measured churn. jacaudi ruled on every conflict before approval. The fixture module is committed as design evidence under `docs/research/testdata/upstream/`, and Task 2 `git mv`s it into the suite | jacaudi. The run after approval is unattended, and conflicts must reach jacaudi first (standing instruction). The plan also needs real fixtures and real expected output |
| D45 | Golden format | One line per issue, `linter[/rule] path:line`, sorted, duplicates kept, no message text. `rule` is the message's leading `<id>: ` for the allowlist `revive, gocritic, staticcheck, gosec, tricorder, govet, modernize, perfsprint, iface`; every other linter is plain `linter`. Paths are relative to the fixture module (D33). The file is rewritten by `-update` (go-standards §8.1) | jacaudi. It refines roadmap item 1's `linter file:line`: several linters are rule families, and a linter-only line cannot prove which rule fired |
| D46 | Status ↔ evidence invariant | A test parses the 124 UP rows of `RULES.md`. Every row has a fixture directory `up<NNN>/`. `ENFORCED` and `PARTIAL` rows have ≥ 1 golden line under it; `GAP`, `DECLINED` and `NOT-STATIC` rows have none. `ENFORCED` means every statically checkable clause is reported; non-static clauses are noted, not counted | Together with the golden, this catches drift both ways: a claim without evidence, and evidence without a claim |
| D47 | Churn rule's fleet repo | `~/src/github/stormglass`, measured **read-only**: `bin/custom-gcl run -c <config>` in that repo, counting new findings against the previous config. The rule is per setting: a setting with more than 20 new findings ships in its own commit | jacaudi. It is a fleet-contract repo (about 800 `.go` files) |
| D48 | Settings enabled (batch A) | The 16 settings in §7.1, plus godot (D49). Each adds ≤ 13 findings on stormglass and 0 on go-tricorder | jacaudi ("enable all 16"). Each closes a proven clause and contradicts no decision |
| D49 | Churny settings (batch B) | revive `string-format` got/want wording ships in its own commit (+70 on stormglass). `godot` ships **period-only** (`scope: declarations`, no `capital`) inside batch A (+13). `funcorder` is **declined** | jacaudi. `capital: true` flagged sentences that start with an identifier, which Go doc convention allows (~114 of 127 hits). `funcorder` is Uber-only and caught no bugs (+134) |
| D50 | Conflicts and judgment calls (batch C) | DECLINED: UP-35 origin prefix (go-standards §4.4, Appendix B), UP-119 go-cmp (D23), UP-122 `give`/`want` (Uber-only, D5), UP-32 comment wrapping (C02). UP-121: subtest names without spaces are **enforced**, and go-standards Appendix F is fixed through `docs/proposed/` (D8 flow). UP-120: GAP P5. `gofumpt` and `gci` are not added. revive `argument-limit` (UP-83) and forbidigo `context.Background` (UP-54) are deferred to P3 | jacaudi ("accept all"). D5 precedence; `gci` duplicates goimports (C03); `gofumpt` would reformat code fleet-wide |
| D51 | ruleguard | Not used, even where a probe rule was precise (UP-38, 42, 43, 44, 48). Those rows go to P3/P5 analyzers | D3 already rejected ruleguard: it can't version-gate, and its upstream is dormant. The probe also found it needs a lint-only dependency in every consumer and a cache that ignores rule-file edits |
| D52 | UP-124 fixture | `up124/` is a **nested module** (`module example.com/upstream/up124`). The e2e test lints it separately and prefixes its lines with `up124/` in the one golden | Its same-package import cycle is a type error, and golangci-lint then reports only that `typecheck` issue for every package loaded with it (verified) |
| D53 | `.project/ISSUES.md` absorbed | (1) M2: `RULES.md` GS-86 and EG-D2 (`new(expr)`), GS-63 (`fmt.Appendf`) and GS-83 (`b.Loop`) become `PARTIAL`, naming what is missing. (2) A root test ties each analyzer's `URL` fragment to a `RULES.md` anchor. Everything else stays parked | jacaudi. Both are the "claims drift" problem this phase exists to fix |

## 4. Item 0: `internal/typeident` (Task 1)

### 4.1 API

```go
// Package typeident identifies named types by import path and type name,
// looking through type aliases.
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

The package doc comment lives in `internal/typeident/doc.go`, following the pattern of
`internal/gover` and `internal/scope` (go-standards §11.2).

### 4.2 Callers (same behaviour, one exception)

| Analyzer | Today | After |
|---|---|---|
| `tlsfloor` | `isNamed(t, "crypto/tls", "Config")`: unalias, one pointer deref | `typeident.IsOrPtr(t, "crypto/tls", "Config")` |
| `httptimeout` | `isNamed(t, "net/http", "Client")`: same body | `typeident.IsOrPtr(t, "net/http", "Client")` |
| `cobrarune` | `isCommand(t)`: unalias, one deref | `typeident.IsOrPtr(t, "github.com/spf13/cobra", "Command")` |
| `ctxname` | `isContext(t)`: unalias, **no** deref | `typeident.Is(t, "context", "Context")` |
| `benchloop` | `benchParam`: requires `*types.Pointer`, **no unalias** (`benchloop.go:63`) | `ptr, ok := types.Unalias(t).(*types.Pointer)`, then `typeident.Is(ptr.Elem(), "testing", "B")` |

The private helpers `isNamed`, `isCommand` and `isContext` are deleted. The benchloop
exception is **intended**: a benchmark whose parameter is spelled through an alias
(`type B = testing.B; func BenchmarkX(b *B)`) is now recognised. A new analysistest case pins
this.

### 4.3 Tests (TDD)

`internal/typeident/typeident_test.go` is a table test over types built with `go/types`
constructors (`types.NewPackage`, `types.NewTypeName`, `types.NewNamed`, `types.NewAlias`,
`types.NewPointer`). The cases:
- `Is` accepts the named type and an alias of it.
- `Is` rejects a pointer to it, a different path, a different name, a basic type, and the
  universe `error` type (nil `Pkg`).
- `IsOrPtr` also accepts a pointer, a pointer to an alias, and an alias of a pointer, and
  still rejects a pointer to a pointer.

All five analyzers' existing analysistest suites must still pass unchanged. Task 1 is
`Kind: refactor` (blind A/B on each modified analyzer file).

### 4.4 The D42 amendment in the Phase 1 design

Task 1 edits `docs/designs/2026-09-27-go-tricorder-design.md` in three places, each pointing to
D43:
- The D42 row, item (1).
- §4's tree gains `internal/typeident/   named-type identity through aliases (D43)`.
- §4.1's sentence becomes "Analyzers depend only on `x/tools`, `internal/gover`,
  `internal/scope` and `internal/typeident` (D42, D43), never on each other."

## 5. The upstream coverage suite (Tasks 2–3)

### 5.1 Layout

```
e2e/testdata/upstream/           module example.com/upstream, go 1.27 (moved from docs/research/testdata/upstream)
  go.mod, go.sum                 testdata-only requires: cobra v1.10.2, testify v1.12.1, go-cmp v0.7.0,
                                 protobuf v1.36.12, sigs.k8s.io/yaml v1.6.0 (plus their indirects)
  up001/ … up123/                one package per row: the bad code, one violation per clause, tagged // UP-n
  up124/                         nested module example.com/upstream/up124 (D52)
  expected.txt                   the golden (D45)
```

The root module's `./...`, `go mod tidy`, `govulncheck` and `bin/custom-gcl fmt` all skip
`testdata` (verified for `fmt --diff`, with a positive control), so the deliberately
unformatted fixtures `up092` and `up104` cannot break `task ci`.

### 5.2 Tests (`e2e/e2e_test.go`, build tag `e2e`)

- A package-level `var update = flag.Bool("update", false, "rewrite e2e/testdata/upstream/expected.txt")`.
  `gochecknoglobals` and forbidigo are already excluded in `_test.go`, and depguard's `flag$`
  ban skips `$test`.
- `ruleLines(r report, prefix string) []string` renders every issue per D45. The existing
  `tricorderLines` keeps its own `<rule>: <file>:<line>` format for the `current/` golden
  (unchanged).
- **`TestUpstreamCatalogueMatchesExpected`:**
  - Runs `lint(t, "upstream", <config/golangci.yml>)` (full config, no `--enable-only`) and
    `lint(t, "upstream/up124", …)`. Both must exit 1.
  - Merges `ruleLines(main, "")` with `ruleLines(nested, "up124/")` and sorts.
  - With `-update`, writes `expected.txt`. Otherwise it compares for exact equality and
    prints `got`/`want` on mismatch.
- **`TestUpstreamStatusMatchesEvidence` (D46):**
  - Reads `RULES.md` and selects rows matching `^\| UP-(\d+) \|`; it must find exactly 124.
  - Takes the status from the second-to-last cell, splitting on ` | ` that is not preceded by
    `\`.
  - Checks, per row: `up<NNN>/` exists; ENFORCED/PARTIAL rows have ≥ 1 golden line with
    prefix `up<NNN>/`; GAP/DECLINED/NOT-STATIC rows have 0.
  - Fails listing every violating row.
- The suite runs in `task e2e`, which `task ci` already calls (D42(5)).

### 5.3 RULES.md changes (Task 3)

- **Rows.** Each UP row gets its final status, "Enforced by" (linter/rule), and the phase that
  owns what is missing, from the `upstream-probe.md` row table.
  - Task 3 writes the final row for every row whose status does not depend on a Task 4–6
    setting. That includes the decision-only rows UP-35, UP-119 and UP-122 (DECLINED) and
    UP-120 (GAP P5).
  - The rows marked "was …" with a `+` setting get their **baseline** status in Task 3, and
    Tasks 4–6 move each one as its setting lands.
- **Header note.** The section header says the evidence for `UP-n` is
  `e2e/testdata/upstream/up<NNN>/`, pinned by `expected.txt` and `TestUpstreamStatusMatchesEvidence`.
- **Status definitions.** The definitions at the top gain the D46 clause rule for `ENFORCED`.
- **M2 (D53).** Re-status GS-86, EG-D2, GS-63 and GS-83.

## 6. Mapping result

`docs/research/upstream-probe.md` holds the full 124-row table and is the binding source for
the `RULES.md` rows.

| | ENFORCED | PARTIAL | GAP | DECLINED | NOT-STATIC |
|---|---|---|---|---|---|
| Baseline (probe at `049b913`) | 28 | 33 | 52 | 10 | 1 |
| After Task 3 (decision-only rows final) | 28 | 33 | 49 | 13 | 1 |
| After Tasks 4–6 | 42 | 33 | 35 | 13 | 1 |

The 35 GAP rows plus the missing PARTIAL clauses form the P3/P5/P6 lists in §8.3.

## 7. Configuration changes (`config/golangci.yml`)

Every addition carries a head comment that cites its source and the UP row (design §8
convention), for example `# UP-1 (CRC#receiver-names): receivers are 1–2 letters (D48).`
Head comments go on the line above, never inline. All values below were verified with
`bin/custom-gcl config verify` and a run.

### 7.1 Task 4, batch A (D48, D49 godot). About +32 on stormglass, +0 on go-tricorder

- **`linters.enable` +=** `importas`, `embeddedstructfieldcheck`, `perfsprint`, `godot`.
- **revive `var-naming`** (a floor rule, so only arguments are added; `floor:check` item 2
  checks the name only): `arguments: [[], [DB, DDOS, IOS, GRPC]]`. Closes UP-5.
- **revive `rules` +=:**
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
  - name: string-format
    arguments:
      - ["errors.New[0],fmt.Errorf[0]", "/(^|[^.:!?])$/", "error strings end without punctuation (CRC#error-strings)"]
      - ["errors.New[0],fmt.Errorf[0]", '!/(?i)^(failed( to)?|error|err|unable to|could not|cannot)\b/', 'no "failed to"/"error" filler in error context (U#error-wrapping)']
      - ["fmt.Sprintf,fmt.Errorf,fmt.Printf,fmt.Fprintf,t.Errorf,t.Fatalf,tb.Errorf,tb.Fatalf", '!/''%s''|\\"%s\\"/', "use %q, not '%s' (GD#use-q)"]
  ```
- **musttag `functions` +=** `{name: sigs.k8s.io/yaml.Marshal, tag: json, arg-pos: 0}` and
  `{name: sigs.k8s.io/yaml.Unmarshal, tag: json, arg-pos: 1}` (UP-79; go-standards §10 names
  that library).
- **depguard `cli-config-in-cmd-only.deny` +=** `{pkg: flag$, desc: flags are defined only in package main (GD#flags)}`
  (UP-68).
- **forbidigo `forbid` +=**
  `{pattern: '^atomic\.(Add|And|Or|Load|Store|Swap|CompareAndSwap)(Int32|Int64|Uint32|Uint64|Uintptr)$', msg: use the typed atomics such as atomic.Int64 (U#use-gouberorgatomic)}`
  (UP-64).
- **New settings blocks:**
  - `importas: {alias: [{pkg: '^(.*/)?(\w+pb)$', alias: '${2}'}]}` (UP-21);
  - `embeddedstructfieldcheck: {forbid-mutex: true, empty-line: true}` (UP-57, UP-76);
  - `perfsprint: {errorf: false}` (UP-109; `errorf` off per C08);
  - `godot: {scope: declarations}` (UP-27).

### 7.2 Task 5: got/want wording (D49). Own commit, +70 stormglass, +2 go-tricorder

Append to the `string-format` arguments:
`["t.Errorf,t.Fatalf,tb.Errorf,tb.Fatalf", '!/(?i)\b(expected|actual)\b|\bwant\b.*\bgot\b/', "got before want, worded got/want (TC#got-before-want)"]`.

The two go-tricorder hits are `e2e/e2e_test.go` messages that mention `expected.txt`. Reword
them to say "golden file". This false-positive class (a file name containing "expected") is
noted in the RULES.md row, because RE2 has no lookahead.

### 7.3 Task 6: subtest names (D50). Own commit, +16 stormglass, +0 go-tricorder

- **Config.** Append `["t.Run,b.Run", '!/[\s\/]|\\[abfnrtvx0-7u]/', "subtest names have no spaces, slashes or escapes (TC#choose-human-readable-subtest-names)"]`.
- **`docs/proposed/go-standards.md` Appendix F.**
  - Rename the four subtest names to `empty_base_and_override`, `override_wins_on_conflict`,
    `disjoint_keys_are_merged` and `nil_override_preserves_base`.
  - Add a §17 changelog row.
  - The file is applied to `~/.config/reference/` only after jacaudi sees the diff (D8, §10).

## 8. Documentation

### 8.1 `docs/research/`

Task 2 moves `testdata/upstream/` out; `upstream-probe.md` stays as the evidence record. Its
header points at the new location.

### 8.2 Root test for analyzer URLs (D53)

`tricorder_test.go` gains `TestAnalyzerURLsHaveRulesAnchors`. For each analyzer in `All()`,
the fragment of `URL` (`#tr-<name>`) must appear in `RULES.md` as `<a id="tr-<name>"></a>`.

### 8.3 `docs/roadmap.md` (Task 7)

- **Phase 2:** mark it done, with the counts.
- **Item 3:** remove the stale examples. revive `bare-return` is D37, and `error-strings` is
  already on.
- **Phase 3:** add UP-47 (`libpanic`), UP-48 and UP-117 (tests rules), UP-54's Cobra clause
  and UP-83 (options conflict).
- **Phase 5:** add every remaining GAP row and PARTIAL clause, grouped by theme, with its UP
  ID. Mark entries the probe proved (getters, `Must*`, `%q` is now ENFORCED, subtest names are
  now ENFORCED, flags-only-in-main is now ENFORCED). Remove the entries Phase 2 closed.
- **Phase 6:** add UP-74's internal-only clause and UP-82.

## 9. Task sequence

| # | Task | Kind | Churn (stormglass / go-tricorder) |
|---|---|---|---|
| 1 | D43: `internal/typeident` plus the five callers plus the Phase 1 design amendment | refactor (A/B) | 0 / 0 |
| 2 | `git mv docs/research/testdata/upstream e2e/testdata/upstream`; the two e2e tests; baseline `expected.txt` (156 main-module lines + 1 `up124/` line in the probe; recomputed with `-update`) | new | — |
| 3 | RULES.md: 124 UP rows at baseline status, header and status rules, M2 re-status, the URL-anchor test | docs + test | — |
| 4 | Batch A config (§7.1); golden `-update`; RULES.md rows move; churn recorded in the report | config | +32 / 0 |
| 5 | got/want wording (§7.2); reword the two e2e messages; golden; RULES.md UP-115 | config, own commit | +70 / +2 → 0 |
| 6 | subtest names (§7.3); Appendix F in `docs/proposed/go-standards.md`; golden; RULES.md UP-121 | config + docs, own commit | +16 / 0 |
| 7 | roadmap (§8.3) | docs | — |

Every task ends with `task ci` green. From Task 3 on, `TestUpstreamStatusMatchesEvidence`
must pass after every commit, so no commit leaves a status without its evidence.

## 10. Testing and done criteria

Shown with real command output:
1. `task ci` passes on the merged result: `fmt:check`, `tidy:check`, `lint`, `vuln`, `test`,
   `floor:check`, `e2e`.
2. `go test ./internal/typeident/...` passes, including the alias and pointer cases. The
   benchloop alias case passes in `go test ./analyzers/benchloop/...`.
3. `go test -tags e2e ./e2e -run 'TestUpstream'` passes. `expected.txt` has one line per
   finding, and the invariant reports 124 rows.
4. `grep -c 'UNMAPPED' RULES.md` prints `1` (only the definition in the header).
5. `bin/custom-gcl config verify` passes for `config/golangci.yml`, and `task floor:check`
   passes.
6. **Post-run controller step, not an unattended criterion:** jacaudi sees the
   `docs/proposed/go-standards.md` vs `~/.config/reference/go-standards.md` diff (Appendix F,
   changelog) and it is applied only on an explicit yes (D8).

## 11. Risks

| Risk | Mitigation |
|---|---|
| A golangci-lint bump changes a message's leading `<id>: ` | The golden fails loudly; regenerate with `-update` and review the diff (roadmap Maintenance) |
| revive `string-format` matches call scopes by identifier name (`t.Errorf` only for a variable named `t`) | Documented in the RULES.md rows; aliased receivers are false negatives only |
| The got/want regex flags messages that mention a file like `expected.txt` | Reword, or `//nolint:revive // string-format: file name`; noted in RULES.md |
| `enforce-slice-style nil` vs JSON `[]` output | Canon (GD#nil-slices) carves out JSON; use a justified nolint where `[]` must serialize |
| Fixture module dependencies drift (testify, protobuf …) | They are pinned in the testdata `go.mod`, which only the e2e run loads; bumps are deliberate |
| A rename at 100 % similarity hides fixture content from the Task 2 critic | The design gate reviews the fixtures in `docs/research/testdata/upstream/` before the plan exists |

## 12. Run contract (agreed 2026-09-28)

Copy verbatim into the Phase 2 plan header.

- **Integration:** (a) merge locally into `main` when green, then remove the worktree.
- **Base branch:** `main`.
- **Remote / forge:** none. `git remote get-url origin` prints "No such remote", so there is no
  push and no PR.
- **Ownership:** github.com/jacaudi/tricorder (the intended path) is owned by the user; moot
  for option (a).
- **Direct push to base branch:** never.
- **Branch / worktree:** `feat/go-tricorder-phase2` at `.worktrees/feat/go-tricorder-phase2`.
- **Sanctioned test command:** `task ci`.
- **Sanctioned environment:** host toolchain (Go 1.27.1, task 3.51.1, yq v4.53.2). There is no
  `.devcontainer/`.
- **New dependencies:** none in the root module. The testdata module
  `e2e/testdata/upstream/` requires `github.com/spf13/cobra v1.10.2`,
  `github.com/stretchr/testify v1.12.1`, `github.com/google/go-cmp v0.7.0`,
  `google.golang.org/protobuf v1.36.12` and `sigs.k8s.io/yaml v1.6.0`, with indirects.
- **Outside the worktree:** read-only churn runs in `~/src/github/stormglass` (never
  write, never run its tasks). `~/.config/reference/` and `~/.claude/` are never written.
- **Reference-doc corrections:** builders edit `docs/proposed/go-standards.md` only. After the
  run, the controller shows jacaudi the diff and applies it only on an explicit yes (D8).
- **Network:** allowed for `golangci-lint custom`, module downloads and `govulncheck`.
- **Boundaries:** 8 h wall clock; dispatch cap 6 × tasks + 6; 2 h without a task completing.
- **Worktree after merge:** remove it.
