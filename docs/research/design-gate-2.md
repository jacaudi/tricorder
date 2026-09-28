> **Provenance:** design gate #2 (sr-eng-review) on the design @ 84adbe3, 2026-09-27. Scratchpad paths were throwaway.

# Design gate 2: go-tricorder design @ 84adbe3

The revision fixes most of gate 1, but it isn't ready for an unattended plan. I found **3 blocking defects**, two of them introduced by the revision itself, and **12 significant ones**. Every blocking item has a cheap fix, and none reopens a D1–D32 decision.

**Housekeeping:**
- The repo is untouched: `git status` is clean and HEAD is still 84adbe3.
- Experiments are in `/tmp/claude-501/-tmp-spike-go-lint/22482401-cfad-4f66-bc41-bf9df9229df1/scratchpad/gate2/`. They used the gate-1 v2.14.0 custom binary at `.../scratchpad/gate/exp/bin/custom-gcl`.
- The critical-thinking tool was available. I ran a 3-step check on severity.
- I loaded no standards beyond the engineering rules; this is a design document, not Go code.

---

## 1. Gate-1 finding status

| ID | Status | What I checked |
|---|---|---|
| B1 newval loop/closure | **FIXED, but the new text is still unsafe** | §6.7 conditions 1–3 are in place. The claim "`&x` runs at most once per execution" is false; see N-B2. |
| B2 double prefix | **FIXED; the fix added a defect** | The prefix is gone from Message. But §4.2's `issues.exclusions.rules` key is wrong: v2 uses `linters.exclusions` (see S5). |
| B3 `task ci` can't pass | FIXED | D25 plus §4.5 `gcl:build`. The `sources:`/`generates:` semantics hold on task 3.51.1 (verified). |
| S1 bloop conditions | FIXED | §6.9 conditions 1, 2 and 4 are right. The attribution is slightly off (Minor m6). |
| S2 nogoinctor wg.Go | FIXED | §6.8 |
| S3 version gate `""` | FIXED | §4.2. Module-layout analysistest verified at x/tools v0.50.0. |
| S4 self-lint / symlink | **FIXED; the fix added a defect** | D26–D28 cover exactly the 3 findings (re-verified on the gate-1 plugin). The symlink breaks D27's exclusion (N-B1). |
| S5 validation gate / forbidigo | PARTIALLY FIXED | Both commands are now required. Still open: which binary runs `config verify` (S10), analyze-types left to "builder confirms" (m1), "where needed" paths (m1), and the incomplete function list (S9). |
| S6 done-criteria gaps | PARTIALLY FIXED | Fixed: positive control, 1.18 syntax, nolint e2e, cold build, D8 criterion, custom-gcl deferral. Still open: floor:check gaps (S7) and an e2e harness that isn't executable as written (S1). |
| S7 nolint | FIXED | §4.2, §11, e2e |
| S8 omitzero / 12-factor | FIXED | D29, §9.3 |
| S9 standards break linters | **PARTIALLY FIXED** | The list is still incomplete (N-B3). |
| S10 enumstringer widening | FIXED, but D30's rationale contradicts the rule (S4) | |
| S11 conflicts | FIXED | All 17 map to §5, D-rows or D31. #14 `recover` exists only in D20, not §5 (m9). |
| S12 chandir vacuous | FIXED | §6.3 |
| Minors | Mostly FIXED | Fixed: §6.10 context/type, §6.7 precondition, pin-test wording, per-linter cap, all 4 roadmap items, dot-imports, test-file scope, G402, ctxname scope, fixture location, cobra source, name clash, `Build` scope. **`.gitignore` is only partially fixed:** `.task/` is missing (S11). |

---

## 2. Blocking

### N-B1. A symlinked `.golangci.yml` breaks the D27 exclusion, so `task ci` lint fails
§4 makes `.golangci.yml` a symlink to `config/golangci.yml`, and D27 excludes path `^analyzers/`.

- **Cause.** golangci-lint v2.14.0 resolves the symlink: `ShortestRelPath` calls `EvalSymlinks` (`pkg/fsutils/fsutils.go:79`, `pkg/config/base_loader.go:199-213`). The config dir therefore becomes `config/`. `run.relative-path-mode` defaults to `cfg` (reference yml line 5000), so file paths become `../analyzers/...`.
- **Reproduced** (`gate2/repo`):
  - Symlink: `../analyzers/foo/foo.go:5:5: Analyzer is a global variable (gochecknoglobals)`, exit 1.
  - Copied file instead of a symlink: `0 issues`, exit 0.
  - `-c config/golangci.yml`: same failure as the symlink.
- **Second effect.** All output paths come out as `../x.go`, which breaks editor integration (§4.5 step 3).
- **Fix.** Add `run.relative-path-mode: gomod` to `config/golangci.yml`. Verified: symlink run exits 0. It is a no-op for consumers, whose config sits at the module root. It also stabilises e2e paths (S1).

### N-B2. The `newval` auto-fix still changes behavior silently (the B1 class)
§6.7's three conditions all hold in both of these cases, and the constant-only fix still changes output.

- **Backward `goto`.** `x := 0; again: ps = append(ps, &x); if len(ps) < 3 { goto again }`:
  - before: `7 7 7`;
  - after `new(0)`: `7 0 0`.
  - Demo: `gate2/gotoloop/before`, `after`. The sentence "`&x` runs at most once per execution of the declaration" is false.
- **Shadowed identifier inside `<expr>`.** `const limit = 10; x := limit; if limit := 20; … { p = &x }`:
  - before: `10`;
  - after `new(limit)`: `20`.
  - Demo: `gotoloop/shadow_*`. Moving `<expr>` text to the `&x` scope re-resolves its identifiers.
- **Fix, two clauses:**
  - "no labeled statement lies between the declaration and `&x`" (or "the function contains no `goto`");
  - "every identifier in `<expr>` resolves to the same object at the `&x` position" (the upstream `lookup(...) == obj` pattern, already used for `new`).

### N-B3. §10.5 / §9.2.5: the D8 snippet criterion can't be met without judgment calls
I ran the verbatim code through the merged baseline plus the §8 additions, at the design's paths (`gate2/snip`). Five problems:

1. **forbidigo fires on the server snippet.** At `docs/proposed/snippets/server/main.go`, forbidigo reports "library code must not log at Info+" 5 times. The baseline exempts only `(^|/)cmd/`. §9.2.5 doesn't list this.
2. **Unlisted doc and stutter findings.**
   - §13.2 has about 10 godoclint `require-doc` findings plus revive `exported` missing-comment findings.
   - Revive also flags stutter: `health.HealthState`, `health.HealthChecker`. That depends on the package name, which the design doesn't fix.
   - Appendix B gets godoclint on `Error`/`Unwrap` and the enum consts.
   - None of these are in §9.2.5, so the executor must rewrite your standards content unprompted.
3. **Appendix B doesn't compile.** It needs `ResourceRef` and `LifecycleStatus`. A stub file breaks "each snippet file's body appears verbatim". Appendix B also uses 4-space indentation, and gofmt (fmt:check) forces tabs, so the doc block itself must change.
4. **"Body" is undefined.** The three blocks have different shapes: a full file with `package core` (App. B), bare `func main()` with no imports (§13.1), and bare declarations (§13.2).
5. **OTel conflicts with the dependency rules.** "Flush OTel providers" in a compiled main-module package needs OTel `require`s. That contradicts §4.4 ("No other `require` lines") and §12, and it puts OTel into the plugin module graph that `golangci-lint custom` builds. That graph is the dependency-override hazard §4.4 exists to prevent.

**Fix, in the design:**
- the snippet paths (for example under `snippets/cmd/…`);
- package names;
- the stub convention (for example `zz_stubs.go`, excluded from docs_test);
- what "body" means;
- the OTel shape (for example `shutdown func(context.Context) error`, with no OTel import);
- extend the §9.2.5 list with the findings above.

---

## 3. Significant

1. **S1. The §10.2 e2e harness isn't executable as written.**
   - The command implies cwd = repo root (`-c config/golangci.yml`). Linting the nested fixture from root fails: `directory prefix e2e/testdata/current does not contain main module`, exit 7, "0 issues".
   - stdout isn't pure JSON: stats follow it. Go `json.Unmarshal` fails with `invalid character '3' after top-level value`; you need `--show-stats=false` or `json.Decoder`.
   - JSON `Filename` is relative to the config dir (`../e2e/testdata/current/a.go`).
   - The Disable run needs a second config, but §4.4 bans a YAML library. A temp config moves the base path. A minimal config also lacks the uniq-by-line and max-same-issues caps.
   - Specify: `cmd.Dir`, the flags, the path form (`a.go` under `gomod` mode, verified), and how the disable config is built.
2. **S2. `sprintfbytes` form 1 duplicates maintained linters.** `w.Write([]byte(fmt.Sprintf(…)))` already fires gocritic `preferFprint` **and** staticcheck `QF1012` in the baseline (verified, `gate2/pf`). That contradicts the §2 non-goal and means three nolints per line. Drop form 1 or record the overlap.
3. **S3. D26 vs the baseline.** "gochecknoinits on everywhere", but the research baseline excludes `(^|/)cmd/` from gochecknoinits. The design doesn't say to remove it, so there are two readings.
4. **S4. D30's rationale vs its rule.**
   - The rationale says `iota`-only "avoids false positives on … bitmasks". But `1 << iota` bitmasks, and Effective Go's `ByteSize` units, use iota and will be flagged.
   - An implementer can read "uses iota" as any use or as plain sequences only.
5. **S5. §4.2 names the wrong key.** "`issues.exclusions.rules`" is rejected by `config verify` on both 2.13.2 and 2.14.0: "additional properties 'exclusions' not allowed". It must be `linters.exclusions.rules`. The README will copy this.
6. **S6. Task names don't exist as written.**
   - `task e2e`, `task floor:check` and `task docs:mgg` don't exist if they're defined in the included `.taskfiles/tricorder.yml`. Verified: `Task "e2e" does not exist`; `tricorder:e2e` works.
   - Where `floor:check` joins `ci` isn't stated. If it goes in go.yml's `ci`, that's a second deviation that D25 doesn't record.
   - State `flatten: true` or root tasks.
7. **S7. §8.1 floor:check has gaps.** yq can express all 8 items (verified on v4.53.2), but it doesn't check:
   - added exclusions that silence floor linters (for example a `_test.go` revive rule without `text: dot-imports`);
   - `run.tests`;
   - `exclusions.generated`.
   - It also doesn't say whether `examples$` is removed from `linters.exclusions.paths`, `formatters.exclusions.paths`, or both.
   - "It is commented" is not checkable as specified.
8. **S8. §4.4 vs `go mod tidy`.** "No other `require` lines are allowed" contradicts tidy, which adds `golang.org/x/mod v0.41.0 // indirect` and `golang.org/x/sync v0.23.0 // indirect` (verified). These match the host, so they're safe, but a literal executor fights tidy:check. Say "no other direct requires; indirect ≤ host".
9. **S9. The viper ban covers about 20 of roughly 70 global-state functions.** viper v1.21.0 exports 90 funcs. Uncovered examples: `GetStringMap`, `IsSet`, `GetInt64`, `Sub`, `ReadConfig`, `SetConfigType`, `MergeInConfig`, `WatchConfig`, `GetViper`. So "no global `viper.*`" isn't met.
10. **S10. `config verify` binary is unspecified.** It uses the schema embedded in the binary that runs it (`config_verify.go:31`, no network). The local stock binary is 2.13.2, not 2.14.0. Say `bin/custom-gcl config verify`.
11. **S11. `.task/` isn't ignored.** Task writes `.task/checksum/` at the root (verified), and `.gitignore` lists only `bin/`. Separately, the fleet `gitignore.base` template commits `.worktrees/`, which contradicts §4's `.git/info/exclude` rule. That's unacknowledged drift.
12. **S12. musttag function names are unspecified.** musttag matches `callee.FullName()` (`musttag.go:100`) and has no viper builtin. Under D13 the right entries are `(*github.com/spf13/viper.Viper).Unmarshal` (tag `mapstructure`, arg-pos 0) and `.UnmarshalKey` (arg-pos 1). A package-level name would be silently inert.

---

## 4. Minor

- **m1. forbidigo.** The "builder confirms analyze-types naming" item is resolvable now:
  - the baseline already sets `analyze-types: true`;
  - with it, the pattern flags `viper.GetString` and aliased `vp.GetString`, and not methods or a shadowed `viper` var (verified; `false` misses the alias and false-flags the shadow).
  - "scoped with exclusions paths where needed" names no paths.
- **m2.** `config/custom-gcl.yml` needs a plugin `version:` (required when no `path`), and there's no tag. The placeholder value is unspecified.
- **m3.** §6.10 form 1: "receiver implements io.Writer" has two readings for a value `bytes.Buffer` (only `*bytes.Buffer` implements it).
- **m4.** §6.8: do methods named `NewXxx` count?
- **m5.** §4.2 "Test files: skipped unless the rule is about tests" contradicts §6, where 5 non-test rules are "checked".
- **m6.** §6.9 "copied from upstream … plus one of our own": conditions 3 (index unused, `for i := range b.N`) and 5 are also not upstream (`bloop.go`).
- **m7.** D29: the header date sits outside the generated block, but "regeneration replaces only the generated block", so the date goes stale. `docs:mgg` also hardcodes the plugin-cache path with version 1.1.1.
- **m8.** §9.2 item 2 misses Appendix H's `make build` (go-standards line 1379).
- **m9.** RULES.md `ID` format is undefined; neither source table has IDs. Conflict #14 (`recover`) resolves only via D20.
- **m10.** `gcl:build` sources:
  - they omit root `*.go` other than `tricorder.go` (for example the §11.2 `doc.go`);
  - they include testdata `.go`, which triggers needless network rebuilds.
- **m11.** `run.build-tags: [integration]` means `e2e_test.go` is never linted.
- **m12.** §10.5's last bullet is human-gated. The plan must mark it as a post-run controller step, not an unattended success condition.
- **m13.** Roadmap drift:
  - Phase 1 omits the 12-factor mapping (§9.3);
  - Phase 2's revive examples are already enabled;
  - Maintenance says "pin-test constant" (singular);
  - the forbidigo PersistentFlags message lacks `--log-format` (§9.2.6).
- **m14.** Formatting runs on two versions: `fmt:check` uses stock (2.13.2 locally, 2.12.2 CI pin) while `bin/custom-gcl run` also runs formatters at 2.14.0.

---

## 5. Verification results

**Verified, with source:**
- **`--enable-only tricorder`** works with the module plugin. It keeps `Settings` and `Exclusions` and **clears formatters** (`pkg/config/loader.go:204-225`). Observed: only `tricorder` and `typecheck` enabled.
- **`--output.json.path stdout`** is the right flag (`flagsets.go:86`). Stats are appended to stdout unless `--show-stats=false` (`flagsets.go:67`). Verified.
- **The `//nolint:<rule>` warning** is printed on stderr, and the finding is kept (verified).
- **Symlink handling:** `EvalSymlinks` plus `cfg` mode (source and reproduction above).
- **analysistest at x/tools v0.50.0:**
  - module layout is supported ("If the directory contains a go.mod file…");
  - FileVersions is `go1.26` for a `go 1.26` module, and a `go 1.18` module is suppressed;
  - `RunWithSuggestedFixes` golden works in module layout;
  - the GOPATH layout gives `""`, and a gated positive test fails.
  - Experiment: `gate2/at`.
- **A build-tag-only `e2e` package** is fine for `go test ./...`, `go vet` and golangci-lint.
- **Task 3.51.1:** up-to-date skip, rebuild on source change, rebuild when the binary is deleted, `.task/checksum/` created, included tasks run in the root dir, and namespacing verified.
- **yq v4.53.2** can express all 8 floor:check items with `load()` and array subtraction.
- **forbidigo v2.3.1 naming** (`forbidigo.go:279-356`): with analyze-types, package funcs appear as `pkg.Func` and methods as `pkg.Type.Method`.
- **depguard v2.2.1:**
  - a negation-only `files:` list matches all other files (`settings.go:133-137`);
  - `math/rand$` is an exact match (`strInPrefixList`).
- **golangci internals:**
  - `runners.go:92-96` adds the prefix;
  - `builder.go:91-108` clones on every build;
  - `imports.go` blank-imports the plugin;
  - `runner_loadingpackage.go:188-197` falls back to the runtime version.
- **plugin-module-register v0.1.2:** the `NewPlugin` signature, `LoadModeTypesInfo`, and `DisallowUnknownFields`.
- **newexpr** handles helpers only (`newexpr.go:39-60`).
- **D27:** 54 `var Analyzer =` passes in v0.50.0.
- **gochecknoglobals text** is `Analyzer is a global variable`.
- **cobra v1.10.2** exists; its go line is `go 1.15`, and its deps don't force the go118 fixture's go line up.
- **The modern-go CLI path** runs, and `list --go-version 1.27` gives 54 lines including `json_omitzero` and `time_tick_gc`.
- **go-standards section references in §9.2** exist, except that Appendix H was missed.
- **OTel SDK v1.46.0's shared dependencies** don't currently exceed golangci-lint v2.14.0's.
- **D26–D28** cover exactly the 3 self-lint findings.
- **Only sprintfbytes form 1 overlaps existing linters.** None of the other 9 rules fired on a probe.

**Could NOT verify:**
- Cold `golangci-lint custom` build time.
- The musttag config actually firing with the method `FullName` (derived from source only).
- That `run.relative-path-mode: gomod` has no side effects on depguard `files:` globs or gomoddirectives in consumer multi-module repos.
- A whole real `config/golangci.yml` (it doesn't exist yet). I tested the mechanisms on minimal configs.
- godoclint `require-doc` flagging `TestXxx`.
- revive `deep-exit` semantics.
- Whether a stock 2.12.2 (CI pin) `golangci-lint custom` can build v2.14.0. I only tested 2.13.2 building 2.14.0.
- yq on CI runners.

---

## 6. What holds
- The B2 contract (no manual prefix, exclusion by `^<rule>: `) works exactly as written, apart from the key name.
- The D25 deviation plus `sources:`/`generates:` is sound.
- The version-gate spec, including the `""` handling and `version.Lang`, matches verified behavior in both golangci-lint and analysistest.
- benchloop's safety conditions and nogoinctor's `wg.Go` coverage are correct.
- The e2e positive control (the go118 fixture passes only if tricorder actually loaded) is correctly designed.
- The disable and nolint semantics match the real binary.

**Next action (about 2 minutes):** add `run.relative-path-mode: gomod` to §8 of the design. That clears N-B1 and settles the e2e path format. Then fix N-B2's two clauses and N-B3's snippet conventions, and re-run this gate.
