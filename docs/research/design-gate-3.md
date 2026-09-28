> **Provenance:** design gate #3 (sr-eng-review) on the design @ 86fb148, 2026-09-27. Scratchpad paths were throwaway.

## Design gate 3: go-tricorder design @ 86fb148

The gate-2 edits hold up mechanically. I checked every new mechanism against the real v2.14.0 binary, Task 3.51.1 and yq 4.53.2, and each one works as written. I found **1 blocking defect**, introduced by the new §9.2 item 5 rules, and **6 significant** ones. Two gate-2 findings are only half-fixed (S4, S10), one minor is not fixed (m2), so the header's "all addressed" (lines 4–6) is not accurate.

**Housekeeping:**
- I wrote nothing to the repo.
- HEAD has moved to 6488123. That commit only adds `docs/research/sources/`; the design and roadmap are byte-identical to 86fb148.
- There is an untracked `docs/research/effective-go-audit.md`. I did not create it.
- Experiments are in `.../scratchpad/gate3/`, run with the gate-1 v2.14.0 toy-plugin binary (analyzers alpha and beta).
- The critical-thinking tool was available; I ran a 3-step severity check.

---

### 1. Status of the gate-2 findings

| ID | Status | Evidence |
|---|---|---|
| N-B1 | FIXED | D33 and §8 line 433. `gomod` gives `a.go` paths with the config in another module and in a temp dir. The `^analyzers/` exclusion works in a self-lint run. |
| N-B2 | FIXED (the auto-fix path) | Conditions 4–5 plus the literal-only fix (§6.7, lines 328–339). Literal typing verified. The diagnostic path is still unsafe: see S-4. |
| N-B3 | **FIX INTRODUCED NEW DEFECT** | The conventions are now pinned, and the §13.2 and App. B findings match the list exactly. But the stopping rule creates B-1 and S-1. |
| S1 | FIXED | cmd.Dir, flags, path form, the disable substitution and the caps all verified. Exit codes are unstated (minor). |
| S2 | FIXED | D34, §6.10 |
| S3 | FIXED | D26 |
| S4 | **PARTIAL** | D30 was updated, but §6.6 (lines 305, 309) still says "uses `iota`" and calls bitmasks non-iota. See S-2. |
| S5 | FIXED | §4.2. `linters.exclusions.rules` with `text: "^<rule>: "` verified under `--enable-only`. |
| S6 | FIXED | Flatten verified. |
| S7 | FIXED, with a residual | Items 8–10 can be implemented in yq (verified). The gate-2 example itself (dot-imports) can still be written wrong: S-3. |
| S8 | FIXED | §4.4 |
| S9 | FIXED | The pattern is exactly the 69 top-level funcs plus `GetViper` and `Sub`. Verified firing and non-firing. |
| S10 | **PARTIAL** | §8 is fixed. §10.4 (line 676) still says `golangci-lint config verify`, which is the stock 2.13.2 on this host. |
| S11 | FIXED | `.task/` added. The `.worktrees/` drift is "left to Fleet integration", but the roadmap doesn't list it (minor). |
| S12 | FIXED | Verified firing. The §8 text is now stale (minor). |
| m1, m3–m13 | FIXED | m7: the path glob, `sort -V` and the CLI all verified. m10: the excludes are honored. |
| m2 | **NOT FIXED** | `config/custom-gcl.yml` still has no plugin `version:` value (lines 98, 183–185). |
| m14 | FIXED; the fix left stale text | D25 now runs fmt through the custom binary. §11 line 694 ("`fmt` works with the stock binary (D25)") and roadmap lines 166–167 ("keep the stock `golangci-lint fmt`") contradict it. |

---

### 2. Blocking

**B-1. §9.2 item 5, §13.1: the "fix only what lint reports" rule leads to a lint-clean snippet that no longer drains in-flight requests.**
- **How it happens.** §9.2.5 requires the `run() error` pattern and the OTel `shutdown func(context.Context) error` parameter. The natural signature is `run(ctx, logger, shutdown)`. Linting that snippet at `docs/proposed/snippets/cmd/server/main.go` gives:
  - **contextcheck ×2:** "Non-inherited new context" on `srv.Shutdown(shutdownCtx)` and `shutdown(shutdownCtx)`, where `shutdownCtx` comes from `context.Background()`;
  - sloglint InfoContext ×3.
- **Two fixes clear contextcheck, with opposite behavior:**
  - **Naive:** `context.WithTimeout(ctx, 10*time.Second)`. It is lint-clean, but `ctx` is the signal context and is already cancelled. At runtime an in-flight request got `curl: (52) Empty reply`, and the process exited 1 with `"shutdown: context canceled"`.
  - **Correct:** `context.WithTimeout(context.WithoutCancel(ctx), …)`. The request drained (HTTP 200 after 2 s) and the process exited 0.
  - A `run()` with no ctx parameter lints clean with 0 issues.
- **Why it blocks.** No Phase 1 gate catches the naive version: lint is clean and docs_test only checks text containment. The result is a broken reference implementation of graceful shutdown.
- **Fix (one sentence in §9.2.5).** "The shutdown context is `context.WithTimeout(context.WithoutCancel(ctx), …)` (contextcheck); never derive it from the signal context." Also say what `main` passes for `shutdown`, for example a no-op closure with a comment naming the provider's `Shutdown`.

---

### 3. Significant

- **S-1. §9.2.5 contradicts itself** (lines 604–605 vs 612–614).
  - The list requires "call `stop()` after the first signal" and "flush OTel providers". Neither is a lint finding; both are chaski content.
  - The stopping rule says the builder "never adds content beyond what makes the snippets lint-clean".
  - So there are two readings. Say "the listed items plus whatever lint reports, nothing else".
- **S-2. §6.6 vs D30 (gate-2 S4 half-fixed).**
  - §6.6 Flags says "a `const` group that uses `iota`".
  - §6.6 Ignores says "constants don't use `iota` (… bitmasks; D30)".
  - D30 says only sequential groups (`iota` or `iota + <int literal>`) count, and that `1 << iota` is excluded.
  - An executor working from §6.6 flags bitmasks. Copy D30's rule into §6.6.
- **S-3. The dot-imports `_test\.go` exclusion has no pinned `text:`** (§5 line 227, §8 line 455).
  - Revive's issue text is `dot-imports: should not use dot imports`.
  - The floor rule `var-naming` also fires in `_test.go` (verified).
  - A rule written as `{path: _test\.go, linters: [revive]}` silences every floor revive rule in tests. floor:check item 10 then passes as long as the rule carries a `deviation:` comment.
  - Pin it as `{path: _test\.go, linters: [revive], text: "^dot-imports: "}`.
- **S-4. `newval` still recommends behavior-changing rewrites for non-literal expressions** (§6.7).
  - Conditions 1–5 don't cover evaluation order, and the check fails CI.
  - Verified with a program: `start := time.Now(); …; &start` versus `new(time.Now())` differs by 21 ms.
  - `x := n; n = 2; &x` passes condition 5, yet gives 1 where `new(n)` gives 2.
  - Fix: report non-literal `<expr>` only when the declaration and the `&x` statement are adjacent, or only for constant expressions.
- **S-5. Self-lint gaps with no ruling** (§8 lines 496–499 read as the complete list of exceptions).
  - Standard x/tools idioms fail the baseline: `pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)` and `n.(*ast.UnaryExpr)` each trigger **forcetypeassert**, and `switch u.Op` triggers **exhaustive** on `go/token.Token`.
  - Across 10 analyzers this means predictable rework. State the ruling: comma-ok plus an error, and `if` instead of a `token` switch, or a scoped exclusion recorded as a D-row.
- **S-6. The go118 negative can pass vacuously** (§10.2, lines 669–673).
  - After D34, the familiar `w.Write([]byte(fmt.Sprintf…))` example no longer fires at any Go version, so a fixture built on it would pass the go118 check even if the version gate were broken.
  - Require the go118 files for `benchloop`, `sprintfbytes` and `newval` to be byte-identical copies of the `current/` files that appear in `expected.txt`.

---

### 4. Minor

1. **Stale or contradictory text:**
   - §8 lines 463–464 say musttag firing is "unverified, so e2e can't prove it; … (§10.1)". It now fires (verified), and the test lives in §10.2.
   - §10.1 line 642 omits the goto and shadowed-identifier negatives that §6.7 requires.
   - §1 table omits `design-gate-2.md`.
   - D33–D35 sit before D32 in the table.
2. **e2e harness details:**
   - Exit codes are unstated. Observed: 1 with findings, 0 without, 3 for an unknown `disable` name.
   - From the flattened include, the dependency must be `go:gcl:build`. `:go:gcl:build` fails with "does not exist" (verified).
   - The musttag fixture needs `github.com/spf13/viper v1.21.0`, but §12 pre-lists only cobra.
3. **docs_test:**
   - Say whether the region is trimmed of leading and trailing blank lines.
   - Say that `// doc:begin` must not sit directly above a doc comment, or it becomes part of that comment.
4. **§8.1 item 10:**
   - A comment after `- path: x # deviation:` attaches to `.path`'s line_comment, not to the item's.
   - The research baseline's existing comment above the `cmd/` rule makes the item's head_comment multi-line.
   - Pin where the comment goes: the item's head comment, starting with `deviation:`.
5. **Smaller items:**
   - §7: is `SR-<n>` numbered by the samber §3 `#` column? When an analyzer closes a GS gap, does the GS row become ENFORCED as well as a `TR-` row existing?
   - `task build` (`go build -o bin/ ./...`) now emits `bin/server` from the snippet.
   - An inline comment on `disable: []` would break the e2e marker regex; §8 "every setting carries a comment" invites one.

**Unattended stop-points (the places an executor must guess):** B-1, S-1, S-2, S-3, S-5, S-6, S10 (§10.4), m2, and Minor 2–5.

---

### 5. Verification results

**Verified:**
- **Path mode.** `gomod` takes its base from `go env GOMOD` in the process's working directory (`pkg/fsutils/basepath.go:40-46`). With `cmd.Dir` = the fixture and `-c` pointing at another module or a temp dir, `Filename` is `a.go` / `a_test.go`.
- **Issue caps and exclusions under `--enable-only tricorder`.**
  - Issue caps are kept: 63 issues (60 + 2 on one line + 1 in a test file). The control run without the `issues` section showed 3.
  - `linters.exclusions` are kept: `^beta: ` excluded beta, and the control run without it showed 1 beta finding.
- **Disable substitution.** The regex matched exactly one line; govet's `disable: [fieldalignment, shadow]` did not match. `disable: [alpha]` gave 0 issues. An unknown name exits 3 with `unknown rule "gamma" in disable`.
- **config verify.**
  - It uses the embedded schema (`config_verify.go`, `jsonsch.NextSchema` with `NewEmbedLoader`).
  - My approximation of `config/golangci.yml` passes `config verify` on both 2.14.0-custom and stock 2.13.2. It includes the tricorder block with `original-url`, the musttag `functions`, spancheck, the sloglint keys, `relative-path-mode`, `build-tags`, and the viper pattern as a plain scalar.
- **Viper pattern.**
  - `go doc -short` on v1.21.0 lists 69 top-level funcs; the pattern is exactly those plus `GetViper` and `Sub`.
  - It flags `viper.GetString`, `vp.GetInt64`, `Sub`, `GetViper`, `SetDefault` and the global `Unmarshal`.
  - It does not flag `New`, `NewWithOptions`, `EnvKeyReplacer`, `KeyDelimiter`, or `v.*` methods.
- **musttag.** It fires on `v.Unmarshal(&untagged)` and `v.UnmarshalKey("sub", &untagged)`. It does not fire on tagged structs or on the global `viper.Unmarshal`.
- **yq 4.53.2.**
  - `head_comment` works on mapping and scalar sequence items, first or not.
  - Array subtraction is structural (it ignores style, key order and comments), and `head_comment` survives the subtraction.
- **Task 3.51.1.**
  - Flattened names work (`task e2e`, `floor:check`, `docs:mgg`).
  - `sources:` `exclude:` entries are honored for testdata, `e2e/` and `docs/`; a root `doc.go` change triggers a rebuild.
  - The `ci` chain runs in order.
- **docs:mgg.** The plugin path resolves to 1.1.1, macOS `sort` (2.3-Apple) supports `-V`, and `list --go-version 1.27` gives 54 lines.
- **§13.2 and Appendix B.**
  - A plausibly fixed §13.2 snippet has 0 issues.
  - Appendix B with only the QF1012 fix reports exactly the classes §9.2.5 lists (godoclint, revive `exported`, gofmt/goimports, QF1012).
- **newval literals.** `new(30)`, `new(-1)`, `new(+2.5)`, `new("s")`, `new('a')` and `new(1i)` give `*int`, `*int`, `*float64`, `*string`, `*int32` and `*complex128`.
- **nolint.** `//nolint:alpha` keeps the finding and prints on stderr: `level=warning msg="[runner/nolint_filter] Found unknown linters in //nolint directives: alpha"`. `//nolint:tricorder`, inline or on the line above, suppresses it.
- **godoclint** `require-doc` flags `TestX`. This closes one of gate 2's could-not-verify items.
- **fmt.** `bin/custom-gcl fmt --diff` exits 1 on a diff and 0 when clean.
- **govulncheck** on the snippet module: no vulnerabilities today.
- **QF1012** (staticcheck v0.8.1 source) covers `Sprint`, `Sprintf` and `Sprintln` inside `Write([]byte(…))`, but only when the receiver implements `io.Writer`.
- **The floor template** matches §8.1 items 2 and 4–9.

**Could NOT verify:**
- The real 10 analyzers and the real `config/golangci.yml` (neither exists). I used a toy plugin and a close approximation of the config.
- The new newval conditions (labels, `LookupParent`) in analysistest.
- How likely an executor is to choose `run(ctx, …)`. B-1's severity rests on that judgment.
- Whether staticcheck v0.8.1 is the version golangci-lint v2.14.0 pins, and whether gocritic `preferFprint` covers `Sprint`/`Sprintln`.
- Cold build time; stock 2.12.2 building v2.14.0; yq and Task on CI runners.

---

### 6. What holds
- Every gate-2 mechanism (D33, flatten, excludes, the disable substitution, caps and exclusions under `--enable-only`, the viper ban, the musttag entries, the yq comment checks, config verify on 2.14.0) works as written.
- The newval auto-fix is now safe.
- The e2e harness spec is executable.
- The §13.2 and Appendix B fix lists are complete.

**Next action (about 2 minutes):** add the `context.WithoutCancel` sentence to §9.2 item 5 (§13.1). That clears B-1.

Paths:
- ~/src/github/go-tricorder/docs/designs/2026-09-27-go-tricorder-design.md
- ~/src/github/go-tricorder/docs/roadmap.md
- Experiments: /tmp/claude-501/-tmp-spike-go-lint/22482401-cfad-4f66-bc41-bf9df9229df1/scratchpad/gate3/ (`repo/`, `snip/`, `drain/`, `yq/`, `tk/`, `selflint/`, `newlit/`, `dot/`, `nl/`)
