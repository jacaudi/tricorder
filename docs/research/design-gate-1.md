> **Provenance:** design gate #1 (sr-eng-review) on docs/designs/2026-09-27-go-tricorder-design.md @ 07d4ecf, 2026-09-27. Scratchpad paths were throwaway.

## Design gate review: go-tricorder Phase 1

I found **3 blocking defects and 12 significant ones**. One blocking defect is unsafe: the `newval` auto-fix changes program behavior. The other two make the design wrong or impossible to run unattended. None of the blocking items reopens a D1–D24 decision.

**Artifacts reviewed:**
- `~/src/github/go-tricorder/docs/designs/2026-09-27-go-tricorder-design.md`
- `~/src/github/go-tricorder/docs/roadmap.md`

**Mid-review change:** HEAD moved from c2e4f9e to 07d4ecf while I worked; you added §12 "Run contract". I reviewed §12 as well. I changed nothing in the repo; `git status` is clean.

**Where the evidence is:** throwaway experiments are under `/tmp/claude-501/-tmp-spike-go-lint/22482401-cfad-4f66-bc41-bf9df9229df1/scratchpad/gate/` (`exp/`, `gcl/` = golangci-lint v2.14.0 source, `gocritic/` = go-critic v0.15.0 source).

**Side effects outside the scratchpad:**
- New modules were downloaded into the shared Go module cache (v2.14.0 dependencies).
- `golangci-lint custom` makes its own temporary clone under `/var/folders/...`.

**Critical-thinking tool:** it was available, and I ran a 3-step check on the severity classification.

---

## 1. Blocking issues

### B1. §6.7 `newval`: the auto-fix silently changes program behavior
The spec reads: "the only reference to `x` anywhere in the enclosing function is one `&x`", with the fix "offered only when `<expr>` is a compile-time constant, because otherwise moving evaluation … could reorder side effects."

- **What the guard misses.** The constant check handles reordering, but not how many times `&x` runs. One `&x` inside a loop, or inside a closure that runs repeatedly, points at one shared variable. `new(0)` creates a fresh one on every evaluation.
- **Demonstrated.** In `exp/newval/`, with `x := 0; for range 3 { ps = append(ps, &x) }; *ps[0] = 7`:
  - before the fix, the program prints `7 7 7`;
  - after the fix, it prints `7 0 0`.
- **Why it matters.** `run --fix` applies this silently. A pattern like `x := 0; for … { go worker(&x) }` would turn a shared counter into one counter per goroutine.
- **Required change.** Report (and fix) only when no `ForStmt`, `RangeStmt` or `FuncLit` sits between the declaration and the `&x`.
- **Also add.** The fix must check that `new` is not shadowed at the use site. Upstream `newexpr` does this: `lookup(info, curRet, "new") == builtinNew`.

### B2. §4.2 message contract doubles the rule ID, and its stated reason is false
§4.2 says the message is `"<rule>: …"` because "the prefix is what lets `issues.exclusions` and `severity.rules` target one rule."

- **What golangci-lint actually does.** It already writes `<Analyzer.Name>: ` in front of the message whenever the analyzer name differs from the linter name (`pkg/goanalysis/runners.go:93-97`, v2.14.0).
- **Observed on a real v2.14.0 custom build:** `a.go:7:2: alpha: alpha: Bad is bad; use Good (go-standards §0) … (tricorder)`.
- **The goal still works without the manual prefix.** `exclusions.rules: [{linters: [tricorder], text: "^alpha: "}]` matched golangci-lint's own prefix and suppressed only that rule (verified).
- **Required change.** Drop `<rule>: ` from `Message`. The contract becomes: "`Analyzer.Name` is the rule ID; golangci-lint adds the prefix."
- **Why fix it now.** Every analysistest `// want` pattern and `e2e/expected.txt` is built on this contract, so it gets expensive to change after ten analyzers exist.

### B3. The repo's own `task ci` cannot pass with the architecture as drawn
- **The setup.** §4 says `.taskfiles/` holds "repo.yml + go.yml from the github-actions-align templates." The template `go.yml` `lint` task runs the stock `golangci-lint run`. This repo's `.golangci.yml` names the tricorder plugin.
- **Verified failure.** The stock binary exits 3 with `plugin "tricorder" not found`.
- **The contradiction.** §10.3 requires `task ci` to be clean, including lint. §4.5 and the roadmap push the `go.yml` change to "Fleet integration (after Phase 1)". An unattended executor then has to choose between editing `go.yml` (which drifts from the template) and dropping tricorder from self-lint (which breaks "under its own baseline config").
- **Needed from the design:** the decision itself, recorded as a deliberate deviation. That deviation would also become the Fleet-integration template.
- **What does not need changing.** Only `lint` needs the custom binary. Stock `golangci-lint fmt --diff` works with a config that names the plugin: it exits 1 on drift and 0 when clean (verified).
- **Correct §4.5's "cached".** `golangci-lint custom` does `git clone` of golangci-lint on every run (`pkg/commands/internal/builder.go:91-108`). "Cached" only means the Go build cache is warm, and every lint needs network. Consider Task `sources:`/`generates:` so the binary is only rebuilt when inputs change.

---

## 2. Significant concerns

### S1. §6.9 `bloop` leaves out upstream's safety conditions
- **What upstream checks.** The x/tools v0.50.0 `bloop.go` function `usesBenchmarkNOnce` only reports when both hold:
  - the loop sits directly in a `Benchmark*` function declaration, not a closure ("b.Loop() must be called in the same goroutine");
  - `b.N` appears exactly once in the benchmark ("Multiple calls result in 'B.Loop called with timer stopped' error").
- **What §6.9 does.** It flags every `b.N` loop with an unused index, in any function.
- **Verified consequence.** Following §6.9's suggestion on a two-loop benchmark fails with `B.Loop called with timer stopped`.
- **Other bad cases.** A benchmark that also uses `b.N` elsewhere (for example `make([]T, b.N)` or `ReportMetric`) should not be flagged either.
- **Cost.** Under D7 these are failing findings, so every false positive costs a `nolint`. This is about detection conditions, not about D7 itself.
- **Undocumented divergence from research.** coverage.md recommended reusing the exported `BLoopAnalyzer` and `FmtAppendfAnalyzer`. The design writes both by hand and doesn't say why. Wrapping upstream (keep its conditions, strip the suggested fixes, reword the message) is the DRY option to weigh.

### S2. §6.8 `nogoinctor` misses the idiom the baseline itself pushes
- **What happened.** I wrote a `NewWorker` with `w.wg.Add(1); go func(){ defer w.wg.Done() }()`. modernize flagged it (`waitgroupgo`). After `run --fix` it became `w.wg.Go(func(){})`, which has no `go` statement (verified).
- **Why it matters.** modern-go-guidelines says "ALWAYS use wg.Go()". So code that follows the fleet's own guidance slips past §13's rule.
- **Fix.** Also flag calls to `(*sync.WaitGroup).Go` and `(*errgroup.Group).Go`, and consider `time.AfterFunc`. Otherwise, document this as a known miss.

### S3. §4.2 version gate: "matches x/tools" is only half true
- **x/tools behavior.** `FileUsesGoVersion` treats a missing entry as "don't report" (as the design says). But a present entry of `""` equals `versions.Future` and **is** reported (`internal/versions/features.go:27,44-48`).
- **stdlib behavior.** `go/version.Compare("", "go1.24")` is `-1` (verified), so a gate built on go/version stays silent.
- **Where `""` shows up.** In analysistest's GOPATH layout (`testdata/src/a`), the entry is present with value `""` (probe printed `fv="" ok=true`). My gated test analyzer then reported nothing, and its positive test failed.
- **Where it doesn't.** golangci-lint never produces `""`; it falls back to the runtime version (`runner_loadingpackage.go:189-196`).
- **Fix.** Specify how `""` is handled. Require module-layout testdata (a `go.mod` per case) for gated analyzers. Also require bare `"go1.NN"` gate constants or `version.Lang`, because `Compare("go1.26","go1.26.0")` is `-1`.

### S4. Self-lint conflicts with the idiomatic plugin shape (§10.3)
- **Verified.** Running the merged baseline+floor over a throwaway plugin gave:
  - `Analyzer is a global variable (gochecknoglobals)`, once per analyzer package;
  - `don't use init function (gochecknoinits)` on the `init()` that `register.Plugin` requires;
  - `New returns interface … register.LinterPlugin (ireturn)`, a signature `register.Plugin` forces on you.
- **Why it's a design issue.** For Phase 1 that is about 12 findings the design never mentions, while §5 says "Avoid init()". The roadmap's standing instruction says standards-vs-canon conflicts need a user decision before they are encoded.
- **Decide:** justified nolints (listed), analyzer constructor functions, or path exclusions.
- **Also resolve.** "`.golangci.yml` … using config/golangci.yml content" is ambiguous: a copy, a symlink, or `-c config/golangci.yml`? Two hand-synced copies would be a Tier-A DRY violation.

### S5. The §8 validation gate misses invalid settings keys, and §8 prescribes one
- **The bad key.** §8 says "forbidigo + depguard scoped with `files:`". forbidigo has no `files:` setting (v2.14.0 reference).
- **Verified.**
  - `run` silently ignored `forbidigo.files` and still flagged the `cmd/` file.
  - `config verify` rejected it: "additional properties 'files' not allowed".
- **The gap in §8/§10.4.** They treat `run` as the gate. But each command is blind to the other's error class:
  - `config verify` accepted a homoglyph linter name with exit 0;
  - `run` ignored the invalid key.
- **Fix.**
  - Require both commands.
  - Scope forbidigo through `linters.exclusions.rules` paths instead.
  - "No global `viper.*`" can't use negative lookahead (Go regexps are RE2), so the banned functions must be listed.

### S6. Gaps in the done criteria (§10)
- **Vacuous pass (§10.2).** "A fixture whose go.mod says go 1.18 produces no gated-rule findings" also passes if tricorder never ran. Require the non-gated findings to appear as a positive control.
- **1.18 fixture syntax.** A go 1.18 fixture can't contain `for range b.N`; it aborts with a typecheck error (verified).
- **Promises not in §10.**
  - §11 promises an e2e check of `//nolint:<rule>` and a measured cold build time in the README; neither is a done criterion.
  - D8's goal, "so the docs and the linter agree", has no criterion that checks it.
- **Untested deliverable.** Nothing exercises `config/custom-gcl.yml`, and it needs a go-tricorder version that can't exist yet (§12: no remote, so no tag).
- **"Enables every floor linter" is too coarse.**
  - revive runs only the rules you list. The floor's revive rules (`error-return`, `indent-error-flow`, `comment-spacings`, `import-shadowing`) aren't in the research baseline, and neither are `gocyclo: 15` or the gosec `G104` exclude.
  - A merge could drop all of these and still pass. D12's "superset" needs to be defined at rule/setting level, not just linter names.

### S7. `//nolint:<rule>` is settled: it does not work
§11 still lists it as unverified.

- **Mechanism.** `nolint_filter.go` resolves names through `GetLinterConfigs` and matches on `issue.FromLinter`, which is always `tricorder`.
- **Verified.** `//nolint:alpha` produced the warning "Found unknown linters in //nolint directives: alpha" and suppressed nothing.
- **What to document.**
  - `//nolint:tricorder` (used by D22, §6.3 and §6.9) silences all ten analyzers.
  - On its own line above a statement it covers the whole statement. Verified: both analyzers went quiet across a closure block.
  - §15.1's `&http.Client{…&tls.Config{…}}` is exactly where `tlsfloor` and `httptimeout` meet.
- **Also specify each analyzer's report position.** Only `enumstringer` and `newval` have one today. Without it, nolint placement and the e2e expectations are guesswork.

### S8. §9 contradicts itself on `omitzero`, and a decision is still open
- **The contradiction.**
  - §9 calls the CLI's guidance correct and quotes "keep omitempty for … slices, and maps".
  - The elided text is: "Use omitzero on JSON-tagged **bool, numeric**, struct, and time fields … keep omitempty for empty strings, slices, and maps". Its example converts `bool` and `int64` fields to omitzero (`explain json_omitzero`).
  - Correction 1 says: "Limit 'ALWAYS' to time.Time and struct-typed fields".
  - If the shrink proposal is accepted, the pointer to the CLI and the retained correction disagree.
- **Open decision.** §9's "confirm at diff time" plus §12's "builders write the corrected full files to docs/proposed/" leaves the builder to pick which `modern-go-guidelines.md` to write. Decide now, or tell the builder to write both.
- **Missing file.** §9 item 4 also edits `12-factor-go-mapping.md`, which neither §9's headings nor §12 list.

### S9. §9.5's "places where the standards break their own linters" list is incomplete
I ran the §13.1 and §13.2 code, verbatim, through the merged baseline.

- **§13.1** also fails:
  - errcheck on `w.Write`;
  - gocritic `exitAfterDefer` (`os.Exit(1)` with `defer stop()` pending).
- **§13.2** fails errcheck on both `fmt.Fprintf(w, …)` calls. Its `HealthState` iota enum has no `String()`, so the new `enumstringer` would flag it.
- **Effect.** With §9.5 as written, D8's goal isn't met.

### S10. §6.6 `enumstringer` widens its source rule without saying so
- **Source rule.** The §4.2 rule is about iota enums, and the coverage row is "iota enum implements Stringer".
- **What the spec flags.** Any integer named type with at least two package-level constants. That catches unit and size types (`type Bytes int64; const KiB Bytes = 1<<10; MiB …`), ports and bitmasks.
- **Fix.** Require `iota` in the const group, or record the widening as a decision.

### S11. §7 says RULES.md records all 17 conflict resolutions, but some are undecided
- **Unresolved:**
  - #3 import groups;
  - #6 compile-time interface assertions;
  - #16 keyed literals;
  - #17b underscores in test package names.
- **Effect.** An unattended executor would have to invent policy for these.
- **Fix.** Resolve them, or add an explicit status value for undecided conflicts.

### S12. §6.3 `chandir` has a vacuous match
- **The bug.** "Every use is a send … or every use is a receive" is true of both directions for a parameter with no directional uses (unused, or only `len`/`cap`). Require at least one directional use.
- **Missing false-positive class.** The known-false-positive list covers interfaces only. A function whose signature is forced by a func type is the same problem: assigned to a `func(chan T)` variable or field, or passed as a callback. For exported functions, other packages' uses of it as a value are invisible to a per-package analyzer.

---

## 3. Minor / polish
- **§6.10 context gap.** For `append(x, []byte(fmt.Sprintf(…))...)`, the "otherwise suggest `Appendf(nil, …)`" message is exactly the suggestion golang/go#77581 called worse ("the better version would be `fmt.Appendf(constructByteSlice(), …)`").
- **§6.10 fix type change.** For the append-form fix, restrict `b` to exactly `[]byte`; a named byte-slice type changes the result type and breaks method calls on it.
- **§6.7 precondition is already resolved.** v0.50.0 `newexpr` only handles helper functions of the form `func varOf(x int) *int { return &x }` (`newexpr.go:40-60` plus its doc). Keep `newval`, and drop "fewer if newval is dropped" from §10.1.
- **§4.4 pin test wording.** It "asserts … equals the one pinned in `.custom-gcl.yml`'s golangci-lint version", but an offline test can't derive the x/tools version from a golangci version.
  - Say it compares a constant pair against `.custom-gcl.yml`, `config/custom-gcl.yml` and `go.mod`.
  - Parse the YAML without adding a dependency. Any extra `require` can override the host binary's version (the §4.4 gotcha), and §12 allows only two dependencies.
- **§8 per-linter issue cap.** §8 omits `max-issues-per-linter: 0`. The default is 50, and all ten analyzers share that one linter's cap. The floor sets 0; state it explicitly.
- **Roadmap inconsistencies:**
  - The repo-structure checker's line "`examples/` with its own go.mod" contradicts D24.
  - Fleet integration says `fmt:check` needs the custom binary; it doesn't (verified).
  - P5's "exits with pending defers" is already caught by gocritic `exitAfterDefer` (verified firing).
  - P5's "no goroutines in init()" is subsumed by `gochecknoinits`.
- **§5 dot-imports.** "Banned, except in external `_test` packages" is enforced by a `_test.go` path exclusion, which also exempts same-package tests.
- **§6.4 / §6.5 test-file scope.** Their "Ignores" lists are silent on `_test.go`, while §6.6 and §6.8 list it. A literal reading flags httptest clients and `InsecureSkipVerify` configs in tests. The floor exempts gosec from tests.
- **§6.5 overlap.** `tlsfloor` duplicates gosec G402 on a missing `MinVersion`.
- **§6.2 `ctxname` scope.** State that a FuncLit parameter named `ctx` shadowing an outer `ctx` is intended. govet `shadow` is off, so there's no conflict. Interface method specs and func types aren't covered.
- **e2e fixture formatting.** `golangci-lint fmt --diff` checks `e2e/fixture/` (a nested module) but skips `testdata/` (verified). Fixtures must stay gofmt/goimports-clean.
- **Where cobra types come from.** The design doesn't say whether the e2e and analysistest fixtures use a local stub module or real cobra.
- **Missing `.gitignore`.** The §4 tree has none, and the repo currently has none (verified). §12 puts `.worktrees/` inside the repo, and `bin/` needs ignoring too.
- **Name clash.** `bloop` and `fmtappendf` reuse x/tools analyzer names. Findings are mapped to linters by pointer (`metalinter.go`), so nothing is misattributed, but the output text is ambiguous next to modernize/gopls.
- **§6.8 `Build` match.** Any method named `Build` matches (for example a pipeline's `Build(ctx)`). Whether plain functions named `Build` count is unstated.

---

## 4. Verification results

### Verified, with source
- **D9 pins.** golangci-lint v2.14.0 `go.mod`: `go 1.26.0`, `x/tools v0.50.0`, `plugin-module-register v0.1.2`. Release time `2026-09-24T10:54:53Z` (proxy.golang.org `.info`). v2.13.2 uses x/tools v0.49.0.
- **CutLast via modernize.** Present in v0.50.0 `stringscut.go`, absent in v0.49.0.
- **Stdlib versions** (`$GOROOT/api`, go1.27.1):
  - `strings.Clone` 1.18, `bytes.Clone` 1.20;
  - `fmt.Append*` 1.19;
  - `B.Loop` and `T.Context` 1.24; `WaitGroup.Go` 1.25; `errors.AsType` 1.26;
  - `strings`/`bytes` `CutLast`, `uuid`, `url.URL.Clone`/`url.Values.Clone`, and the json/v2 APIs 1.27;
  - `crypto/sha3`, `hkdf`, `pbkdf2` 1.24.
- **Issue numbers.**
  - #74967: "Can't use b.Loop() if loop contains b.StopTimer/b.StartTimer".
  - #77581: "remove the fmtappendf modernizer" (with the `Fprintf` and append examples).
  - #77557: nil semantics of `[]byte` conversion.
  - Suite exclusions confirmed at `modernize.go:65-68`.
- **Plugin mechanics** (v2.14.0 source plus a real custom build):
  - All plugin analyzers report as `tricorder`.
  - The name prefix is added automatically (B2).
  - `BuildAnalyzers` errors are fatal: exit 3, "BuildAnalyzers unknown rule".
  - `DecodeSettings` uses `DisallowUnknownFields`: exit 3, `unknown field "disabel"`.
  - The stock binary fails with `plugin "tricorder" not found` (exit 3).
  - `path:` is made absolute.
  - The binary is re-cloned on every build.
  - `disable: [alpha]` removes exactly that rule.
  - A `go 1.18` fixture suppresses the gated rule.
  - The cache salt includes the plugin-directory hash, so an analyzer edit invalidates cached results (tested: the changed message appeared after rebuilding).
- **Build time.** Warm build took 7.5 s (the design says about 9 s).
- **Defaults and blind spots.**
  - `uniq-by-line` defaults to true; `max-same-issues` defaults to 3; `max-issues-per-linter` defaults to 50 (reference yml).
  - The `config verify` homoglyph blind spot is real: verify exit 0, run exit 3.
  - `config verify` also accepts a config containing the plugin block.
- **D3.** go-critic v0.15.0 (the version v2.14.0 uses) still builds ruleguard's `RunContext` without a `GoVersion`.
- **D19.** A linux target with `CGO_ENABLED=0` and `-race` fails: "go: -race requires cgo". darwin is fine.
- **§9 inputs.**
  - The modern-go CLI (plugin 1.1.1, CLI v0.1.1) output was captured.
  - Its Go 1.27 section is present.
  - Its omitzero text contradicts correction 1 (S8).
- **§12 facts.** No remote; branch `main`; no `.devcontainer`. `~/.config/reference` is not a git repo, which makes §12's `docs/proposed/` rule the right call.
- **Linter names.** Every §8 linter name exists in v2.14.0 (`builder_linter.go`). sloglint `forbidden-keys`/`key-naming-case` and spancheck `checks` exist.
- **chaski-sourced items (§9.5 `stop()`, §9.6).** Present in the snapshot (lines 59-193).

### Could NOT verify
- Cold `golangci-lint custom` build time (only warm measured).
- `b.Loop` called from a goroutine inside a benchmark. The failure claim comes from x/tools code comments; I only ran the two-loop case.
- D13's viper v1.21.0 `SetDefault`/`AutomaticEnv` trap (not re-run).
- revive v1.17.0 `deep-exit` exact semantics (source not read).
- That every samber-review addition still fires on v2.14.0 (I only confirmed the names exist).
- godoclint `require-doc` flagging `TestXxx`.
- musttag configuration for viper's method-form `Unmarshal`.
- depguard `math/rand$` exact-match behavior.
- "encoding/json uses the v2 implementation by default" in 1.27 (only the API file was checked, not the release notes).
- Any claim about the sloglint PII key list (the design doesn't give one).

### 12-factor verdict
Mostly not applicable; this is a lint tool, not a service.
- **III (config):** passes. Settings are strictly decoded and fail at startup (verified).
- **V (build/release):** versions are pinned, but every build does a network clone (B3).
- **X (dev/prod parity):** passes. One custom binary is used for editor, CI and local runs.
- **All other factors:** not applicable.

---

## 5. What the design gets right
- Every version pin and issue number held up against primary sources. D3's ruleguard rationale still holds at the pinned go-critic version.
- The fail-loud `disable` validation works exactly as designed, and it is fatal in golangci-lint rather than just logged.
- Architecture A and the Patchbay registry are clean: one package per rule, no dependencies between siblings, and a single `All()` list.
- The research gotchas are real and correctly carried forward: the load-mode requirement, the default settings that hide findings, the stock-binary failure, and the `config verify` blind spot for linter names.
- §12 keeps unattended builders away from `~/.config/reference`, which has no version control, so there is nothing to roll back to.

**Next action:** fix B1–B3 in the design (about 20 minutes of text edits), then re-run this gate before writing the plan.
