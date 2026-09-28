> **Provenance:** plan gate #1 (sr-eng-review) on docs/plans/2026-09-27-go-tricorder-implementation.md @ 7cb7410, 2026-09-27; it simulated every task in a fresh git copy. Scratchpad paths were throwaway.

## Plan gate review: go-tricorder Phase 1 implementation plan

The plan doesn't pass the gate yet. I found 3 Blocking issues. Two of them stop an unattended run: it halts at Task 3, and `task ci` stays red at Task 17.

**How I tested it.** I extracted all 122 embedded files from the plan. They match the prototype byte for byte. I then made a fresh git copy of the worktree HEAD, including `docs/research`, at `/tmp/claude-501/-tmp-spike-go-lint/22482401-cfad-4f66-bc41-bf9df9229df1/scratchpad/plangate/sim`. In that scratch repo only, I set local `commit.gpgsign=false`. I ran every task's commands in order and compared the output with each `Expected:`. The prototype was not a git repo and had no `docs/`, so it never exercised some of these paths. I didn't modify the user's repo. The critical-thinking tool was not used; I checked every claim by running something.

### 1. Blocking

**B1. Tasks 3–12 cannot pass as written: go.sum is missing modules that `analysistest` needs, and no step runs `go mod tidy`.**
- After Task 2, go.sum has no entries for `golang.org/x/sync` or `golang.org/x/mod`. Task 3's `ctxname_test.go` imports `analysistest`, which imports `go/packages`, which needs `x/sync/errgroup`.
- What actually happens:
  - Task 3 Step 2 prints `missing go.sum entry for module providing package golang.org/x/sync/errgroup ... [setup failed]`. The plan expects `no non-test Go files`.
  - Step 4 fails instead of printing `ok`.
  - The same failure repeats in every analyzer task up to Task 12.
- Even if the executor improvises a `go get`, the commit lines (`git add analyzers/ctxname tricorder.go tricorder_test.go`, plan line 1171) leave go.mod and go.sum out. Task 17 Step 5 (`only ?? README.md and ?? RULES.md`) then fails.
- With a `go mod tidy` inserted after the Task 3 test files, all Expected lines in Tasks 3–12 matched. Tidy adds `golang.org/x/mod v0.41.0 // indirect` and `golang.org/x/sync v0.23.0 // indirect`.
- **Fix:** add `go mod tidy` to Task 3 Step 1, with that Expected text, and add `go.mod go.sum` to Task 3's `git add`.

**B2. `TestGoModPins` fails on the go.mod the plan's own commands produce.**
- Task 1 Step 1 and Task 2 Steps 1 and 5 (`go get`, `go mod tidy`, `go get`, `go mod tidy`) leave two single-line requires:
  ```
  require golang.org/x/tools v0.50.0

  require github.com/golangci/plugin-module-register v0.1.2
  ```
- The test's regexes only match indented lines inside a `require (...)` block: `(?m)^\s+golang\.org/x/tools ...` and `(?m)^\s+\S+ v\S+$` (plan lines 4391 and 4394).
- Result in the sim:
  - `go.mod does not require golang.org/x/tools v0.50.0 as a direct dependency`
  - `go.mod has 0 direct requires`
- Task 13 Step 2 shows an extra failure, Step 4 fails, and Task 17 Step 4 `task ci` fails at `go:test`. Everything else in `task ci` was green in the sim.
- The prototype only passed because its go.mod happened to be in block form. With the prototype's block-form go.mod, `go mod tidy -diff` stays clean and `task ci` exits 0, e2e included.
- A second problem with the same regex: a third direct dependency added by `go get` lands as a single-line require, which the count never sees. The "exactly two direct requires" guard can miss exactly what it exists to catch.
- **Fix:** match both forms, for example `^(?:require\s+|\s+)(\S+) (v\S+)$` excluding `// indirect`. Or have Task 2 write go.mod as literal block-form content.

**B3. The Global Constraints contradict four steps, so a literal executor has two readings.**
- Line 43 says: "Never touch ... anything outside the worktree except reading."
- These steps write outside the worktree:
  - Task 13 Step 6 writes `/tmp/tricorder-neg.yml`.
  - Task 15 Step 5 writes `/tmp/gs.md`.
  - Task 16 Step 4 writes `/tmp/mgg.md`.
  - Task 17 Step 3 uses `mktemp -d`.
- The harness also tells agents not to use `/tmp`. By the gate's own rule, a step an executor can read two ways is Blocking. It's a wording fix.
- **Fix:** use `$(mktemp)` in those steps, and scope the constraint to allow the Go and tool caches plus the named temp files.

### 2. Significant

**Fix now:**

- **S1. `floor:check` item 10 skips the exclusion-path half of design §8.1 item 10.** The design says "every exclusion path in ours that is not in the floor carries a head comment", but `scripts/floor-check.sh` only checks `rules`. I added `internal$` to the linters and to the formatters exclusion paths, and both gave **0 FAIL**. That means a single uncommented line can silence every linter on `internal/`. This is a defect, and the plan doesn't record it as a decision.

- **S2. The plan diverges from D40 without saying so, and D40 as written still leaks a secret.**
  - The plan's `Secret` has no `GoString`, and its struct rule says `Format`+`LogValue` where D40 says `String`/`GoString`/`LogValue` (plan lines 5962–5986 and 6863).
  - I ran both versions. D40's struct rule still leaks through `%d`: it prints `{%!d(main.Secret=hunter2)}`. The plan's `Format`+`LogValue` rule redacts every verb, and `Secret.Format` covers `%#v`, so `GoString` isn't needed.
  - The plan is right, but it must record this as a ruling. The design and the D8 diff reviewer need to be told D40's wording is unsafe.

- **S3. The proposed 12-factor `LoadConfig` fails on every call (plan lines 7628–7664).**
  - It decodes the default `"info"` into `LogLevel slog.Level` through `v.Unmarshal`. Viper v1.21.0's default decode hooks (`viper.go:975–982`) have no TextUnmarshaler hook.
  - Result: `'log_level' cannot parse value as 'slog.Level': strconv.ParseInt: invalid syntax`. The original doc used `parseLevel(GetString)`, so the plan introduced this.
  - **Fix:** `v.Unmarshal(&cfg, viper.DecodeHook(mapstructure.ComposeDecodeHookFunc(mapstructure.TextUnmarshallerHookFunc(), mapstructure.StringToTimeDurationHookFunc())))` (I ran it: `err=<nil> LogLevel:INFO`), or make `LogLevel` a `string` and parse it.

- **S4. `newval`'s auto-fix deletes unrelated code.** `lineRange` (plan lines 3392–3412) says "when stmt is alone on them" but never checks that. On `x := 30; y := 2` followed by `return &x, y`, the fix removes `y := 2` too, and the file stops compiling (`undefined: y`). It's narrow, because gofmt'd code never shares a line like this, but `run --fix` can run before `fmt`.

- **S5. The 17 commit steps have no `Run:`/`Expected:` and no stated failure path.**
  - The user's git config signs through the signing agent (`gpg.ssh.program=/Applications/the signing agent.app/.../op-ssh-sign`, `commit.gpgsign=true`).
  - If the signing agent locks or asks for approval during an unattended run, `git commit` will hang or fail. The plan forbids disabling signing but never says what to do instead.
  - feature-workflow also requires `Run:`/`Expected:` on every step that runs a command.
  - **Fix:** add the pair to each commit step, plus "if signing fails: PLAN: BLOCKED; never disable signing".

**Fix or park:**

- **S6. No `Kind:` marks where the skill's rule calls for them.** Tasks 3–12 each say "Replace the whole of `tricorder.go`", and Task 3 also replaces `tricorder_test.go`. By the skill's rule, that is rewriting an existing file, and the plan has zero `Kind:` marks. Adding `Kind: rewrite` literally would break the blind A/B: `git show $(merge-base):tricorder.go` fails because the file doesn't exist on `main`. State the exemption explicitly, or phrase these as additive edits.

- **S7. `httptimeout` reports in a different place than design §6.4 says.** The design says "Reports at: the composite literal". The plan reports at the `Timeout` key when `Timeout: 0` (`pass.Reportf(key.Pos(), …)`, plan line 1932). That changes where a `//nolint` must go in multi-line literals. `httptimeout` and `tlsfloor` also silently skip positional literals. Neither is recorded as a ruling.

- **S8. Design §8 says every linter setting carries a head comment naming its source.** Many don't: `govet`, `staticcheck`, `gocyclo`, `errorlint`, `nolintlint`, `godoclint`, `exhaustive`, `iface`, `usetesting`, `depguard`, `forbidigo`. The plan also says "do not improve", so builders can't fix this.

- **S9. Some design contracts have no test.**
  - No analyzer fixture contains a generated file, and `internal/scope` has no tests, so "every analyzer skips generated files" is never tested.
  - The `newval` "reassigned variable" negative required by §10.1 is missing.
  - `TestSelectRejectsUnknownRule` doesn't check that the error lists the valid names, which §10.1 requires.

- **S10. `RULES.md` has rows that contradict settled decisions.** Builders must copy it verbatim, so these ship as written:
  - EG-E2 still says "**decide**", but D39 decided it.
  - EG-D1 and EG-ER10 say "Add to go-standards", but both were added.
  - EG-ER6 says "not in standards", but D36 added it.
  - EG-I3 and EG-CC6 say "planned" yet are marked ENFORCED under "P1 (baseline)".
  - SR-1 says "none is in the baseline", and SR-2 says "the baseline currently checks no formatting".
  - SR-7 still says "Makefile".

### 3. Minor

- **Undocumented deviations from the design:**
  - `task ci` also runs `e2e`, but design §4 lists only repo:ci, go:ci and floor:check. It's an improvement; record it as a ruling.
  - Several messages don't follow the §4.2 `<wrong>; <do> (<ref>)` shape: `ctxname`, `newval`, `sprintfbytes`, `benchloop`, `tlsfloor`.
  - The `nogoinctor` regex also matches a function named plain `new`.
  - `chandir`'s "used as a value anywhere in the package" scan skips generated files, so a function referenced only from generated code is a false-positive risk.
- **Weak or host-specific checks:**
  - Task 15 Step 5's `git diff --stat` proves nothing, because the file is still untracked. It will always show no diff.
  - Task 16 Step 2's `grep -c` exits 1 when it prints `0`.
  - `sed -i ''` only works with BSD sed, which is fine on the sanctioned macOS host.
  - The commit trailer hardcodes "Claude Sonnet 5" whichever model actually builds.
- **Content in the proposed docs that still disagrees with the linter (D8):**
  - go-standards §14.2 says "Always use `slog.InfoContext(ctx, …)`", which sloglint `no-global: all` and forbidigo reject.
  - §8.1 says `task test-integration`, and no template defines that task.
  - The 12-factor disposability snippet does `":" + cfg.Port` with an int `Port` and doesn't compile (this was already in the original).
  - In `zz_stubs.go`, `LifecycleStatus` has `Active` as its zero value, which contradicts D15.
  - The changelog row is out of chronological order.
  - §13.2 uses `%q` where the design says `%s`.
  - The chaski item mentions only idempotent subcommands, not "reconcilers, generators".
- **Other:**
  - The README Quick Start can't work until v0.1.0 is published, and it doesn't say so.
  - The TDD exemption wording in Task 16 doesn't meet the skill's "no observable behavior" test (the generator has behavior), and Task 17 has no exemption statement at all.

### 4. Verification results

Checked in the fresh scratch sim, which matched the prototype everywhere except B1 and B2:

- **Task 1:** `go get` printed `go: added golang.org/x/tools v0.50.0`. The TDD failure (`undefined: AtLeast`/`FileAtLeast`) and the `task test` output matched.
- **Task 2:** the failure messages matched, `task test` passed, and the version line was `v2.14.0-custom-gcl-…` (build took 7 s).
- **Tasks 3–12:** every Expected line matched once `go mod tidy` was added.
- **Task 13:**
  - `config verify` gave `verify=0`.
  - shellcheck and yamllint were clean, including `docs/research/baseline.golangci.yml`.
  - All ten floor items printed `ok`.
  - Each of the seven negative mutations fired exactly its expected item.
  - `task lint` printed `0 issues.`
- **Task 14:** only `TestCurrentFixtureMatchesExpected` failed before `expected.txt` existed; afterwards the suite passed, and all line numbers in `expected.txt` were correct.
- **Task 15:** the snippets built, lint printed `0 issues`, `TestSnippets` passed, and the drift check named `cmd/server/main.go`.
- **Task 16:** the script printed `regenerated … (plugin 1.1.1, Go 1.27)`, with counts 54 and 3; regenerating again gave `diff=0`.
- **Task 17:** the counts were 10/360/17, the build timings were cold 11.5–11.75 s and warm 5.7 s, and `/usr/bin/time` exists. The host is an Apple M4 Pro, so the README's "Apple Silicon" is correct.
- **After fixing go.mod:** `task ci` exited 0, and `git status` showed only README.md and RULES.md.
- **Pins:** `go version -m bin/custom-gcl` shows golangci-lint v2.14.0 with x/tools v0.50.0, x/mod v0.41.0 and x/sync v0.23.0, the same versions as the plugin. x/tools v0.50.0's go.mod says `go 1.26.0`.
- **Templates:** `.yamllint.yml`, `repo.yml` and the floor snapshot are verbatim; `go.yml` differs only by D25.
- **Research counts:** RULES.md's UP-1..124 matches the 124 rows in `upstream-rules.md`, and its EG rows match the 132 IDs in the audit's §5.
- **Modernize:** `strings.CutLast` is present in x/tools v0.50.0 modernize (`stringscut.go`).
- **Run contract:** identical to design §12 (the diff is empty).
- **Cache staleness concern, refuted:** in the golangci-lint v2.13.2 source, `createVersion` hashes the plugin directory, so editing an analyzer changes the cache salt.

**Could not verify:**
- Whether the signing agent's approval and lock settings allow signing during a multi-hour unattended run.
- Whether builder subagents' sandbox allows writes to `/tmp`.
- golangci-lint v2.14.0's salt code: I read v2.13.2's and assumed it is unchanged.
- Behavior on a Linux/GNU host.
- Network reliability for the repeated `golangci-lint custom` clones.
- How SDD's tooling interprets "Replace the whole of".
- The accuracy of all 360 RULES.md rows; I only spot-checked them.
- The upstream issue numbers cited in the design (golang/go#74967, #77581, #77557).

### 5. What it gets right

- All embedded code is literal, complete, and identical to the verified prototype. There are no TBDs or "decide later" steps.
- The header structure is complete: Spec line, execution block, verbatim run contract, Global Constraints, and 17 `### Task` headings.
- The TDD cycles are real: each test fails first, for the reason the plan claims.
- It covers every §9.2 correction item except the smaller gaps listed under Minor.
- The e2e harness is well designed, including the byte-identity check between fixtures, the positive controls, and the nolint semantics tests.
- Every floor:check negative mutation is proven to fire its item.
- Beyond B1 and B2, nothing in the real worktree differs from the prototype in a way that breaks anything; `docs/research` passes yamllint.

Useful paths:
- Plan: `~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase1/docs/plans/2026-09-27-go-tricorder-implementation.md`
- Design: `~/src/github/go-tricorder/.worktrees/feat/go-tricorder-phase1/docs/designs/2026-09-27-go-tricorder-design.md`
- Scratch folder `/tmp/claude-501/-tmp-spike-go-lint/22482401-cfad-4f66-bc41-bf9df9229df1/scratchpad/plangate/` (all paths below are inside it):
  - `sim/`: the simulated worktree
  - `pt/`: plan files extracted per task
  - `analyzers.sh`: replays the analyzer tasks
  - `secret/`: the D40 leak test
  - `viperlevel/`: the S3 decode test
  - `nvfix/`: the S4 newval fix test
