# Follow-ups through jacaudi's decision flow — decision table (2026-11-09)

Flow: `docs/research/2026-11-08-decision-flow.svg`. Items: the repo-structure checker (A1–A12) and the 46
roadmap "Follow-ups (unscheduled)" (B–F), at `main` d44891f / `v0.5.0`. Research: six Opus `sr-eng-review`
agents (A.md–F.md, evidence quoted per item). Step-3 items and two cross-checks (B2, C8) re-verified from step 1
by **Fable** `sr-eng-review`, briefed cold (verify-1-result.md, verify-2-result.md). Every re-verification
confirmed (none disagreed), so no item goes to jacaudi on that ground.

Size: S < 1 h, M < 4 h, L larger. "Lands in": plugin = `analyzers/` (+ `internal/`), module = `tricorder-module`
rule, config = `config/golangci.yml`, fleet = github-actions-align templates.

## Outcome counts

| Verdict | Items |
|---|---|
| APPLY at step 1 or 2 | 44 |
| Step 3: dropped as stated; researched replacement confirmed by Fable | 12 (B1a, B3, B5, C2b, C4, C9, D5, E7, E8, E9b, F2, F12) |
| ASK jacaudi | 3 (A6, B6, D9) |
| Cross-checks confirmed (step 1/2 basis) | B2, C8 |

## A — repo-structure checker

| ID | Step | Verdict | Size | Lands in | Note |
|---|---|---|---|---|---|
| A1 no `pkg/` | 2 (§2) | APPLY | M | module rule `pkgdir` | revive package-naming does not cover it |
| A2 `cmd/<bin>/main.go` | 2 (§2, §6) | APPLY | M | module rule `cmdlayout` + versionvars exempt helper shared | fleet-cli's root main.go is the 1 hit |
| A3 `examples/<name>/` | 2 (§2, §11.4, D24) | APPLY | M | module rule `examplelayout` | nested go.mod escapes every check today |
| A4 taskfile contract | 2 (§2, D11) | APPLY | S | fleet `.taskfiles/repo.yml` | use `git ls-files` (APFS case-insensitive) |
| A5 root `.golangci.yml` | 2 (§8.5) | APPLY | S | `-c .golangci.yml` on lint/fmt tasks | golangci-lint fails open without it |
| A6 README section order | 2 (§11.1) | **ASK** | S+M | fleet repo task (markdownlint MD043) | 0 of 4 READMEs comply |
| A7 no `vendor/` | 2 (§10) | APPLY | S | fleet go task (`git ls-files -- vendor`) | |
| A8 `go mod tidy -diff` | 1 | APPLY (already enforced) | S | RULES.md GS row only | template `tidy:check` |
| A9 govulncheck | 1 | APPLY (already enforced) | S | RULES.md GS row only | note JSON/SARIF exit-0 trap |
| A10 no cgo (GS-36) | 2 (§9.3) | APPLY, mechanism corrected | S | fleet `cgo:check` task | `CGO_ENABLED=1`, linux+darwin, `-deps`, `not .Standard`, allowlist |
| A11 cross-compile matrix | 2 (§9.4) | APPLY | S | fleet go task | `CGO_ENABLED=0` explicit, `./...` |
| A12 `testdata/fuzz` committed | 1 (corrected reading) | APPLY | S | fleet go task | not "must exist": not ignored, not left untracked |

## B — Phase 6 module-wide

| ID | Step | Verdict | Size | Lands in | Note |
|---|---|---|---|---|---|
| B1a `--disable` from plugin settings | 3 → Fable CONFIRM (1, YAGNI) | keep the flag; no change | — | — | plugin rejects unknown keys; module rules are a separate set |
| B1b `--tags` from `run.build-tags` | 2 (DRY tier A) | APPLY | S | own `.taskfiles/go.yml` (yq var); drop the hand-sync guard test | fleet template with B6 |
| B2 iface `unexported` | 1 (Go-team practice) + 2 (§1); Fable CONFIRM w/ corrections | APPLY | S | config + RULES.md GS row + proposed §12 | add iface `_test.go` exclusion; §12/D240 carve-out: an interface in an exported signature is not a single-use export (§1 wins); churn 0/10/0 |
| B3 canonical alias map | 3 → Fable CONFIRM (1) | no baseline map; per-project importas list when wanted | — | docs | only `pb` is GD-mandated (already in importas) |
| B4 errcheck `errors.AsType` | 1 | APPLY | S | config + drop `//nolint` in `cmd/tricorder-module/main.go` | errcheck v1.30.0 excludes it by default (delete on the v2.15.0 bump) |
| B5 indirect pins | 3 → Fable CONFIRM w/ corrections (2: Phase 1 §4.4) | assert all 7 requires exactly | S | `pins_test.go` | record why exact (stdlib-only test, no semver). **Superseded** by the tricorder-mcp §4.4 amendment (2026-11-10): `TestGoModPins` checks every require against golangci-lint's committed `go.mod` with `x/mod/semver`; owner 2026-11-28 |
| B6 fleet integration of tricorder-module | 2 (§8.5) | **ASK** | M | fleet template, jacaudi/renovate-config, consumer CI | bare `go run …@vX` not bumped by Renovate (verified); **repo is private** |

## C — naming/imports/docs (5dg-b) and tests/control flow (5dg-a)

| ID | Step | Verdict | Size | Lands in | Note |
|---|---|---|---|---|---|
| C1 data-driven `pkgname` | 1 (GB/GD) | APPLY | M | module rule `pkgname` | 1/0/4 packages; one finding per package with importer sites related |
| C2a receiver-naming ⊇ ST1006 | 2 (KISS) | APPLY | S | config `-ST1006` | golden −3 |
| C2b importShadow / import-shadowing | 3 → Fable CONFIRM w/ corrections | keep both; document as complementary | S | config comment, RULES.md | revive skips CallExpr subtrees (t.Run bodies) |
| C2c var-naming ⊇ ST1003 | 2 (KISS, DRY) | APPLY | M | config `-ST1003` + 5 initialisms to revive | golden −14; own commit |
| C3 `timeunit` → `nameident.Words` | 2 (DRY tier A) | APPLY | S | plugin | refactor; one `hasUnit` change (`min_`) |
| C4 `ptrparam` → `ifaceident.Fixed` | 3 → Fable CONFIRM (2, DRY gate) | keep; add a why-comment | S | plugin comment | |
| C5 receiver base type helper | 2 (DRY tier A) | APPLY | M | `typeident.ReceiverBase` + 7 sites | fixes refrecv miss and a ptrstringer FP (infinite-recursion advice) on `type P = *T` |
| C6 ifaceident constraint check | 1 (Go spec) | APPLY | M | `internal/ifaceident` | "can only lose reports" was false (printfname flags the wrong decl) |
| C7 blankimport after revive skip | 1 (GD/CRC) | APPLY | S | plugin `blankimport` | |
| C8 `linebreak` call-argument headers | 1 (GD); Fable CONFIRM w/ corrections | APPLY — reverses 5dg-a §9a narrowing back to D218 | S | plugin `linebreak` (drop only `*ast.CallExpr` from the skip list) | ~91 corpus lines (0/5/7 p, 16/5/58 t); fleet fix in its own commit |
| C9 `tt := tt` resolver | 3 → Fable CONFIRM (1) | no resolver; modernize `forvar` covers it | S | subtestname Doc note | |
| C10 `identExprs` third copy | 2 (DRY tier B) | APPLY as a trigger (nothing now) | — | — | |

## D — modern idioms (Phase 4) and errors/config (5a)

| ID | Step | Verdict | Size | Lands in | Note |
|---|---|---|---|---|---|
| D1 `clear(a[:])` arrays | 2 (modern-go-guidelines) | APPLY | M | plugin `clearloop` + `stmtident` | GS-68 → ENFORCED |
| D2 `newval` composite literal / `var x T` | 1 (EG, GB) | APPLY | M | plugin `newval` | |
| D3 `newval` keyed literals, case/select bodies | 2 | APPLY | M | plugin `newval` | |
| D4 D132 fix candidates | 1 (x/tools modernize, Go 1.26 notes) | APPLY | M | plugin `clearloop`, `sliceindex` fixes | fixes not run by `task lint`/CI |
| D5 `PackageAt` gates | 3 → Fable CONFIRM w/ corrections (1) | delete the 3 shadow gates in cmpor/oncefunc/sortedkeys; keep `PredeclaredAt` gates | S | plugin | report always, as modernize does |
| D6 Must* globals | 1 (text/template, GD) | APPLY via baseline `source:` exclusion (not a replacement analyzer) | S | config + proposed §5.4 | land with/after D8 |
| D7 slog patterns into `libloglevel` | 2 (DRY tier A) | APPLY | M | plugin + config | forbidigo and libloglevel boundaries already disagree |
| D8 `mustcall` package-level ParseFiles | 1 (Uber, spec) | APPLY | S | plugin `mustcall` | before/with D6 |
| D9 golangci-lint cache-salt bug | 1 | **ASK** (outward action) | S | upstream issue | still in v2.15.0; no duplicate found |

## E — concurrency (5b)

| ID | Step | Verdict | Size | Lands in | Note |
|---|---|---|---|---|---|
| E1 revive `forbidden-call-in-wg-go` | 1 (sync doc, revive) | APPLY | S | config | matches only a var named `wg` |
| E2 spawner names + `FuncDecls` home | 2 (DRY A, SOLID S) | APPLY | M | `objident` + 6 analyzers | copies already drifted (TryGo, AfterFunc) |
| E3 `lockdefer` select/label/re-Lock | 1 (D180, spec, Uber) | APPLY | M | plugin `lockdefer` | ownership rule in `unlockedBefore` |
| E4 `lockdefer` t.Fatal/Goexit exits | 1 (runtime, testing docs) | APPLY | S | plugin `lockdefer` | found a real latent hang in `runtime/crash_test.go` |
| E5 `nocopy` interface params | 1 (CRC, copylocks) | APPLY | S | plugin `nocopy` | skip print calls (ptrstringer's domain) |
| E6 `nocopy` type-param slices | 1 | APPLY | S | plugin `nocopy` | |
| E7 ctxerr cancellation inspectors | 3 → Fable CONFIRM w/ corrections | keep D153 nolint route; no exemption | — | — | the optional exemption is dropped (it blesses in-band errors) |
| E8 ctxerr `go`-only functions | 3 → Fable CONFIRM w/ corrections (2: §13) | keep reporting; message names zero-value `errgroup.Group.Go` (Wait blocks) when the package starts it with `go`; amends D181 | S | plugin `ctxerr` | never on zero references |
| E9a ifaceident generic interface | 1 | already shipped (6a44193); strike roadmap line | S | docs | |
| E9b consumer-declared interface | 3 → Fable CONFIRM w/ corrections (1) | `Foreign` unchanged; Doc says it is intended (change the consumer's interface too) | S | ctxerr Doc | |

## F — types and fmt (5c)

| ID | Step | Verdict | Size | Lands in | Note |
|---|---|---|---|---|---|
| F1 ptrstringer nested + slog | 1 (EG, fmt source) | APPLY | L | plugin + addendum | new advice text for containers |
| F2 printfstyle wrapper fact | 3 → Fable CONFIRM w/ corrections (1 + YAGNI) | no fact; document the local func-literal miss | S | printfstyle Doc | |
| F3 cross-package wrapper e2e fixture | 2 (§8) | APPLY | S | `e2e/testdata/current` | |
| F4 addendum §5.8 erratum | 1 (go/doc) | APPLY | S | docs | |
| F5 shared callee namer | 2 (DRY A) | APPLY | S | `exprident.Callee` + 4 analyzers | changes shipped long-callee messages |
| F6 printfstyle Sprintf-like wrappers | 1 (GD %q) | APPLY | S | plugin `printfstyle` | signature test (first result string/[]byte) |
| F7 deferred 5c fixtures | 2 (§8) | APPLY | M | five analyzers' testdata | after F11 for blankvar |
| F8 ptrparam generic-interface fixture | 2 (§8) | APPLY | S | ptrparam testdata | |
| F9 timeunit nested module | 1 (go.dev/ref/mod) + D193 | APPLY | M | plugin `timeunit` (module-path fact) | settled by the flow; no ASK |
| F10 blankvar side-effect advice | 1 (Uber) + 2 (§5.4) | APPLY (message clause) | S | plugin `blankvar` | settled by the flow; no ASK |
| F11 blankvar zero value by file qualifier | 1 (spec) | APPLY | S | plugin `blankvar` + `objident` | |
| F12 timeunit unit-bearing defined types | 3 → Fable CONFIRM (1, Uber) | no exemption; reword the Doc | S | timeunit Doc | |

## Ordering constraints found

D8 before or with D6 · F5 before F6 · F10 + F11 together, then F7's blankvar fixtures · C6 with E9 (ifaceident) ·
C3 and F9 both touch timeunit · D2 and D3 both touch newval · E3 and E4 both touch lockdefer · E5 and E6 both touch nocopy ·
B1b with B6 for the fleet template.

## Also found (outside the items)

- Repo `github.com/jacaudi/tricorder` is **private** (`gh api`): consumers' `go run …@v0.5.0` and `golangci-lint custom` need GOPRIVATE + a credential, or the repo made public (B6).
- golangci-lint v2.15.0 fixed the version-pinned custom-cache case (PR #6827); roadmap "Consumer lint cache" note is stale after a pin bump.
- The fleet's existing `# renovate:` annotations are not extracted under the shared presets; stormglass's renovate.json fails validation on Renovate 44.7.1.
- RULES.md GS-76 lists copyloopvar, which the baseline does not enable; UP-98 says ENFORCED while C8 was open.
- Template `build` task lacks `CGO_ENABLED=0` (§9.3).

## jacaudi's answers (2026-11-09)

- **A6:** enforce, lenient — markdownlint MD043, case-insensitive, other sections allowed between the required ones, `## Examples` only when `examples/` exists; rewrite the 4 READMEs.
- **B6:** defer fleet integration (access question and template change both "not yet"); tricorder-module keeps running only in go-tricorder.
- **D9:** keep "not reported"; the D171 local workaround stays; nothing filed.
