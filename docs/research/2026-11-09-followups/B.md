# Group B: Phase 6 module-wide follow-ups (B1–B6)

Run 2026-11-09 against `main` at `d44891f` (`v0.5.0`). Scratch: `/tmp/p6-followups/B/`. Tools: go1.27.3; golangci-lint v2.15.0 (stock); `bin/custom-gcl` v2.14.0; yq v4.54.1; Renovate 44.7.1 `--platform=local`. B1 is split into B1a (`--disable`) and B1b (`--tags`) because its two halves get different verdicts.

### B1a: tricorder-module `--disable` read from tricorder's settings block
- Objective: if per-repo disabling becomes common across the fleet, read `linters.settings.custom.tricorder.settings` from `.golangci.yml` instead of the `--disable` flag (D239).
- Step: 3
- Verdict: DROP→RESEARCHED (needs re-verification)
- Evidence:
  - **Go-team convention is flags.** `go tool vet help` (go1.27.3): "To select specific analyzers, use the -NAME flag for each one, or -NAME=false to run all analyzers not explicitly disabled."
  - Aggregators read only their own config file. golangci-lint's own config search is `pkg/config/base_loader.go:101-147` (v2.14.0); D239 surveys staticcheck.conf and revive. None of the surveyed tools reads another tool's config.
  - **No custom standard.** go-standards §8.5 promises `disable: [<rule>]` for plugin rules only. DRY does not apply: plugin and module rule names are separate sets, so the two lists share no knowledge.
  - **Mechanical blocker.** The plugin rejects unknown settings keys: `register.DecodeSettings` calls `DisallowUnknownFields` (plugin-module-register v0.1.2 `register/register.go:63-64`), pinned by `plugin` `TestNewRejectsUnknownSettingsKey`. It also rejects unknown rule names (`tricorder.Select`, `tricorder.go:210-214`). A module rule in `disable:` would break `bin/custom-gcl`; a new key would change the plugin's contract.
  - **YAGNI.** No fleet repo runs tricorder-module yet (B6), so the trigger "becomes common" has zero instances.
- What to do (replacement): keep `--disable` as a flag (Go-team convention; D239). No change: no standard requires it, so leave it dropped. Reopen only if two or more fleet repos carry the same `--disable`. The option then would be a new plugin settings key, which is a plugin contract change.
- Unverified: tools outside the D239 survey.

### B1b: tricorder-module `--tags` from `run.build-tags`
- Objective: take `--tags` from the repo's `.golangci.yml` `run.build-tags` instead of hand-writing it (D239).
- Step: 2
- Verdict: APPLY (single-sourced in the taskfile; the command keeps its flag)
- Evidence:
  - Engineering principles, DRY tier A: "config values … unify on sight (two copies is enough)", and "Generate, don't hand-sync, when two representations must stay parallel".
  - go-tricorder holds the value twice today: `.taskfiles/go.yml:55` (`--tags integration,e2e`) and `config/golangci.yml:16-18`. A hand-sync guard keeps them equal (`taskfile_test.go` `TestModuleTagsMatchBuildTags`).
  - Every fleet repo gets another copy at B6: `docs/proposed/go-standards.md` §8.5 says "Run it from the module root with the same tags as `run.build-tags`".
  - Wrong tags produce false findings, not an error (design §12, "build configuration").
- What to do:
  - In `.taskfiles/go.yml`, add `vars: BUILD_TAGS: {sh: "yq -r '(.run.\"build-tags\" // []) | join(\",\")' .golangci.yml"}` and change the lint command to `go run ./cmd/tricorder-module --tags '{{.BUILD_TAGS}}'`. go-standards §9.2 already uses `sh:` vars in the same way.
  - Delete `TestModuleTagsMatchBuildTags`, `TestTagParsersReadBothFiles` and their regexes; nothing is left for them to guard. This replaces D247's guard test with derivation.
  - The fleet template takes the same form with B6.
  - Size S. Lands in go-tricorder `.taskfiles/go.yml` and `taskfile_test.go`, plus README / proposed §8.5 wording.
  - Verified:
    - The yq expression prints `integration,e2e` (go-tricorder, through its `.golangci.yml` symlink), `smoke,browser` (diyddns) and an empty string (stormglass).
    - `tricorder-module --tags ''` loads and runs (stormglass: exit 1, the known D243 pair).
    - yq is already a `task ci` dependency (`scripts/floor-check.sh:11`) and ships on GitHub's ubuntu-24.04 runner (runner-images `Ubuntu2404-Readme.md`: "yq 4.54.1").
  - Not chosen: having the command read `.golangci.yml` itself.
    - It needs a fourth direct require, `go.yaml.in/yaml/v3`. golangci-lint v2.14.0 pins v3.0.5 (`go.mod:151`); cobra v1.10.2 already pulls in v3.0.4.
    - That amends D250's three-direct-requires ruling, which is jacaudi's.
    - It would also have to mirror golangci-lint's config discovery (`.golangci.*`, current directory, then parents, then home; `base_loader.go:101-147`).
    - Ask jacaudi only if running the command directly, without the task, must pick the right tags by default.
  - Side effect: `task lint` alone would then need yq; today only `task ci` does.
- Unverified: yq on the fleet's GitLab CI images (fleet-cli uses `golang:*-alpine`); the Task-level edit itself was not run, only its yq expression and the empty `--tags` value.

### B2: Enable iface `unexported` in the baseline
- Objective: enable iface `unexported` (an unexported interface in an exported signature) after measuring its churn on the D58 corpora (D241).
- Step: 2
- Verdict: APPLY
- Evidence:
  - **Churn (measured).** Config: stock golangci-lint v2.15.0, `linters.default: none`, `iface.enable: [unexported]`, `run.tests: true`, each corpus's own `run.build-tags` (diyddns `smoke,browser`; self `integration,e2e`), `uniq-by-line: false`, on scratch copies. Results:

    | Target | New findings |
    |---|---|
    | stormglass | 0 |
    | fleet-cli | 10 |
    | diyddns | 0 |
    | self | 0 |
    | e2e `upstream`, `current`, `go118`, `musttag` | 0 each |

  - fleet-cli's 10 are 4 interfaces in 2 packages, all production code, all parameters of exported package-level functions:
    - `internal/bmc` `conn` (`fan.go:74,197,240`) and `chassis` (`power.go:162,172,191,224`)
    - `internal/forgejo` `orgAPI` (`mirror.go:58,86`) and `repoAPI` (`mirror.go:58`)

    `internal/cli` satisfies each without naming it (`*gitea.Client`, `cachedOrg`, the value from `bmc.Dial`), and each has test fakes.
  - iface's `unexported/` directory is byte-identical in v1.5.3 (golangci-lint v2.15.0) and v1.5.1 (v2.14.0; `diff -r`), so the counts hold for the pin.
  - stormglass, the churn-rule fleet repo (D47), adds 0, below the 20 that would need its own commit.
  - **Step 1 is partial and already enforced.** Go-team golint `lintUnexportedReturn` reports "exported %s %s returns unexported type %s, which can be annoying to use" (`golang.org/x/lint` `lint.go:1273-1302`). revive `unexported-return` inherits it and is in the fleet floor and baseline. It covers results only, and skips non-importable files and exported methods of unexported types (revive v1.17.0 `rule/unexported_return.go`). No Go-team, Google (GD#interfaces, GB#interface-ownership-and-visibility, fetched 2026-11-09) or Uber source covers the parameter clause.
  - **Step 2.** Personal Go standards §1: "Design for humans. A consumer should not need to read the implementation to use the package. Public APIs are self-documenting."
    - Verified: `go doc ./lib Run` prints `func Run(s step)`, and `go doc ./lib step` prints "doc: no symbol step in package". `go help doc`: only `-u` "Show[s] documentation for unexported … symbols".
    - RULES.md already has a §1-backed row (GS-9, "supports §1").
    - Consistent with D241: an interface in the exported API is the contract. Exporting it is the fix, `localiface` stays silent on it, and with fakes `singleimpl` would too (inferred from D240).
  - Direction only: in the std library, 1 of 4,729 exported functions and methods (exported receivers, non-internal packages) takes or returns an unexported interface: `testing.MainStart(deps testDeps, …)`, documented "not meant to be called directly" (probe `stdprobe/`).
- What to do:
  - `config/golangci.yml:243-247`: add `- unexported` to iface `enable:`, with a comment citing go-standards §1.
  - RULES.md: a new GS row, "Exported functions and methods take and return no unexported interface (supports §1)", enforced by iface `unexported` and revive `unexported-return`, status ENFORCED. GS rows need no upstream fixture (`TestUpstreamStatusMatchesEvidence` checks UP rows only).
  - `docs/proposed/go-standards.md` §12: add the explicit bullet.
  - Known false positives (D153), each verified by probe:
    - an exported function in `package main` (`cmd/tool/main.go:11`)
    - an exported function in a `_test.go` file (`lib/lib_test.go:5`)
    - an exported method of an unexported type (`lib/lib.go:19`)

    No exclusions now: the corpora hit none of them.
  - Add iface `unexported` plus revive `unexported-return` to C2's duplicate pairs. Both report `func New() step` at the same line and column (verified).
  - Re-run the e2e golden (measured: no change). The 10 fleet-cli lines are fleet-cli's to fix.
  - Size S. Lands in the baseline config, RULES.md and `docs/proposed`.
- Unverified:
  - Counts under `bin/custom-gcl` v2.14.0 itself (inferred from the identical source).
  - That exporting fleet-cli's four interfaces triggers no tricorder-module finding.
  - Fleet repos beyond the three corpora.
  - Whether you accept §1 as "specified"; if not, this becomes step 3 with the same replacement.

### B3: A configured canonical alias map for UP-21
- Objective: a configured canonical alias map (importas, or the Kubernetes `hack/.import-aliases` style) when a fleet module imports versioned paths that need one (D243).
- Step: 3
- Verdict: DROP→RESEARCHED (needs re-verification)
- Evidence:
  - **The standard is consistency, not a list.**
    - GD#import-renaming: "Try to be consistent by always using the same local name for the same imported package."
    - GD#package-names: "If a given import is renamed in multiple files, particularly in the same or nearby packages, the same local name should be used wherever possible for consistency."
    - Both are already enforced inside a module by `importalias` and `modalias` (UP-21 ENFORCED P6).
    - On versions GD only permits renaming: "an imported, non-autogenerated package _can_ be renamed if it has an uninformative name (e.g. `util` or `v1`)".
    - Google's only canonical name is protobuf's `pb` suffix, already in the baseline importas rule.
  - **No custom standard.** Neither the personal standards nor the engineering principles state one.
  - **Community direction disagrees on the content**, so there is no canonical name to configure:
    - Kubernetes `hack/.import-aliases` ("This script verifies that all the imports have our preferred alias(es)", `verify-import-aliases.sh`) maps `"k8s.io/api/core/v1": "v1"` and has no `meta/v1` entry.
    - controller-runtime v0.25.2 uses `corev1` in all 56 of its imports.
    - client-go v0.37.2 mixes `corev1` (145), `v1` (90), `apicorev1` (17), `apiv1` (2) and unaliased (16 files).
  - **The trigger yields nothing to report.** The only versioned-path renames in the fleet corpora are fleet-cli's `corev1` and `metav1`, one file each and consistent. The `semconv` and `gitlab` aliases equal their package names, which are not renames under D207. A map would report 0.
  - **The mechanism is compatible with D216.** With `no-unaliased: false`, importas skips an unaliased import of a listed path (`julz/importas@v0.2.0` `analyzer.go:47-49,69-83`).
- What to do (replacement): no baseline-wide map. The standard is per-module consistency (shipped) plus a per-project preferred-alias list when a project chooses one (the Kubernetes practice). A repo that wants fixed names adds importas `alias:` entries to its own `.golangci.yml`, in the golangci-lint reference form `pkg: …/(\w+)/(v[\w\d]+)`, `alias: $1$2`. Leave it dropped.
- Unverified: fleet repos beyond the corpora. Whether jacaudi wants fleet-wide (cross-module) names: GD's "always" covers one codebase (Google's monorepo). If he does, it is a naming decision, not a standard.

### B4: Baseline errcheck excludes `errors.AsType`
- Objective: baseline `errcheck.exclude-functions: [errors.AsType]`, removing the `//nolint:errcheck` in `cmd/tricorder-module/main.go` (fleet-wide config change).
- Step: 1
- Verdict: APPLY
- Evidence:
  - **errcheck upstream excludes it by default.** `DefaultExcludedSymbols` lists `// errors` `"errors.AsType",` (`kisielk/errcheck@v1.30.0` `errcheck/excludes.go:23-24`). v1.20.0, golangci-lint v2.14.0's version (`go.mod:85`), does not; v2.15.0 ships v1.30.0.
  - **Go doc.** `errors.AsType` "finds the first error in err's tree that matches the type E, and if one is found, returns that error value and true" (GOROOT `src/errors/wrap.go:154-156`). The first result is the match, so discarding it drops no error.
  - **Verified by run** on a scratch copy of `main` with the nolint removed:

    | Run | Result |
    |---|---|
    | `bin/custom-gcl` v2.14.0, `check-blank: true` | reports `cmd/tricorder-module/main.go:58:5: Error return value of errors.AsType is not checked` |
    | same, plus `exclude-functions: [errors.AsType]` | 0 issues |
    | stock v2.15.0, no exclude line | 0 issues |

  - **Fleet.** Under v2.14.0 baseline errcheck (`_test.go` excluded), the false positives are:
    - stormglass: 0
    - fleet-cli: 1 (`internal/cli/forgejo.go:175`)
    - diyddns: 2 (`internal/server/notify/worker.go:307,315`)

    The personal standards' own viper example (`go-standards.md:527`, `if _, notFound := errors.AsType[viper.ConfigFileNotFoundError](err); !notFound {`) would be flagged in every repo that copies it.
- What to do:
  - Under `config/golangci.yml:130-132` errcheck, add `exclude-functions: [errors.AsType]`, commented "errcheck v1.30.0 (golangci-lint v2.15.0) excludes it by default; delete on that bump".
  - Delete the nolint and its comment line at `main.go:57-58`.
  - floor-check is unaffected: its item 10 covers exclusion rules and paths only.
  - e2e golden: unchanged. `e2e/testdata` contains no `errors.AsType`, and its 2 errcheck lines are on `up036`.
  - Size S. Lands in the baseline config and `cmd/`.
  - Alternative: the golangci-lint v2.15.0 bump covers this with no config line. It is a larger change (Maintenance pins, x/tools), so not proposed here.
- Unverified: none.

### B5: `TestGoModPins` does not assert indirect pins
- Objective: assert the indirect `pflag` and `mousetrap` pins (D250), so a `pflag` bump beyond golangci-lint's fails.
- Step: 3
- Verdict: DROP→RESEARCHED (needs re-verification)
- Evidence:
  - No published standard prescribes this test.
  - The personal standards and engineering principles do not state the rule. It lives in go-tricorder's Phase 1 design §4.4: "Indirect requires … are fine only at versions ≤ golangci-lint v2.14.0's … The pin test asserts the direct-require count."
  - **The hazard comes from the Go modules reference** (go.dev/ref/mod):
    - MVS: "tracking the highest required version of each module"
    - graph pruning: the graph "includes only the _immediate_ requirements for each module dependency that specifies `go 1.17` or higher", and those include `// indirect` lines.
  - `golangci-lint custom` runs `go get <plugin>@<version>` then `go mod tidy` (`pkg/commands/internal/builder.go:133,167`, v2.14.0). So every require line in go-tricorder's `go.mod` can raise the host's version.
  - **The item is too narrow.** `directRequires` skips indirect lines (`pins_test.go:56`), so `x/mod v0.41.0` and `x/sync v0.23.0` are unasserted too. All seven requires currently equal golangci-lint v2.14.0's (`go.mod:72,126,127,153,154,156,201`).
- What to do (replacement): extend `TestGoModPins` to assert every require line, direct and indirect, as exact `module version` pairs, against constants that mirror golangci-lint v2.14.0's `go.mod`.
  - The seven: `x/tools`, `plugin-module-register`, `cobra`, `pflag`, `mousetrap`, `x/mod`, `x/sync`.
  - Keep the exactly-three-direct check.
  - Stdlib regexes only (§4.4). Comparing against a minimum version would need `x/mod/semver`, which would add a fourth direct require.
  - Maintenance's "update the constants in `pins_test.go`" already covers bumps.
  - Size S. Lands in `pins_test.go`.
- Unverified: none. The bypass is shown by reading the code, not by running a mutated `go.mod`.

### B6: Fleet integration of `tricorder-module`
- Objective: add tricorder-module's `go run …@vX` line to the fleet taskfile template (D247), and find out whether Renovate bumps the version in that line.
- Step: 2 (the Renovate question is settled by a run)
- Verdict: ASK
- Evidence:
  - **Step 2.** go-standards §8.5: "golangci-lint with the go-tricorder plugin is the standard linter for all projects … CI fails on lint violations". §2: `task ci` runs everything CI runs. GS-43 (§12 "Do not export an interface if only one implementation exists within the same module") is enforced only by tricorder-module (TM-singleimpl); today that happens only in go-tricorder.
  - **Renovate, verified by run** (44.7.1, `--platform=local`, `github>jacaudi/renovate-config:base` and `:go` resolved):
    - A bare `go run golang.org/x/vuln/cmd/govulncheck@v1.1.0` in `taskfile.yml` or `.taskfiles/go.yml` is **not extracted**. The only package files found are `go.mod` and `.github/renovate.json`.
    - The gomod manager matches only `/(^|/)go\.mod$/` (Renovate docs). No Taskfile manager is listed. jacaudi's `go.json` has one custom manager, for `go-version:` in workflows.
    - **With** a `# renovate: datasource=go depName=golang.org/x/vuln` comment above `GOVULNCHECK_VERSION: v1.1.0` and a taskfile regex custom manager, Renovate extracts it from `.taskfiles/go.yml` and proposes v1.9.0.
  - **The repo is private.** `gh api repos/jacaudi/tricorder` returns `"private": true`; tags v0.1.0–v0.5.0 are pushed.
    - Consumers then need `GOPRIVATE` (`go help private`: private modules "should therefore not use the proxy or checksum database") and a credential in every consumer CI. Renovate needs host rules to look up versions.
    - `golangci-lint custom` has the same need for the plugin (`builder.go:133`).
    - Neither D247, the README nor §8.5 addresses this; design §10 says the path was "not tried in a consumer repo".
  - **Template state.** `~/.claude/skills/github-actions-align/templates/taskfiles/go.yml` lint still runs stock `golangci-lint run`; the plugin (D25) is not in the template yet. fleet-cli is on GitLab, outside that template.
- What to do: one fleet-integration change, size M.
  1. Template `.taskfiles/go.yml` lint: `bin/custom-gcl run`, then `go run github.com/jacaudi/tricorder/cmd/tricorder-module@{{.TRICORDER_VERSION}} --tags '{{.BUILD_TAGS}}'`. Add `vars:` with `# renovate: datasource=go depName=github.com/jacaudi/tricorder` above `TRICORDER_VERSION: v0.5.0`, plus B1b's `BUILD_TAGS`.
  2. jacaudi/renovate-config `go.json`: add a regex custom manager for `taskfile.yml` and `.taskfiles/*.yml`, using the `customManagers:githubActionsVersions` regex.
  3. Decide private-module access.

  Lands in the github-actions-align templates, jacaudi/renovate-config, and consumer CI.
- ASK: "Should fleet integration proceed (template edit plus a renovate-config taskfile manager), and should consumers reach the private github.com/jacaudi/tricorder through GOPRIVATE plus a CI read credential, or should the repo be made public?"
  - Recommendation: proceed with the annotated var, since the bare line is verified not bumped. Visibility is jacaudi's call: public removes per-repo secrets for both the plugin and the command.
- Unverified:
  - Renovate's hosted version may differ from 44.7.1. The local run also logged "Unsupported node environment" (node 26), though extraction completed.
  - Renovate host rules for private Go modules were not tested.
  - The GitLab fleet path was not checked.
- Parked tangent (verified): under the shared presets, the fleet's existing `# renovate:` annotations are **not extracted**. In a stormglass scratch run there were 0 hits for golangci-lint, govulncheck, actionlint, hadolint and ruff (setup action `VERSION:` and `.taskfiles/python.yml` `RUFF:`). `customManagers:githubActionsVersions` is not in `config:recommended`, and its regex needs a `*_VERSION` name. Separately, stormglass's own `.github/renovate.json` fails validation on Renovate 44.7.1 (`matchPackageNames` `["**", "!golang"]`).

### Summary table

| ID | Step | Verdict | Size | Lands in |
|---|---|---|---|---|
| B1a | 3 | DROP→RESEARCHED | – | none (keep `--disable`) |
| B1b | 2 | APPLY | S | go-tricorder `.taskfiles/go.yml`, `taskfile_test.go`; fleet template with B6 |
| B2 | 2 | APPLY | S | baseline config; RULES.md GS row; `docs/proposed` §12 |
| B3 | 3 | DROP→RESEARCHED | – | none (per-repo importas if wanted) |
| B4 | 1 | APPLY | S | baseline config; `cmd/tricorder-module/main.go` |
| B5 | 3 | DROP→RESEARCHED | S | `pins_test.go` |
| B6 | 2 | ASK | M | fleet template; jacaudi/renovate-config; consumer CI |

**Step 3:** B1a, B3, B5 (and B2 if §1 is judged not to be "specified").
**ASK:** B6, with the question above.

---

## Claims I could not verify
1. **B2:** churn under `bin/custom-gcl` v2.14.0 itself (inferred from identical iface source); that the fleet-cli fix causes no tricorder-module findings; fleet repos beyond the three corpora.
2. **B1b:** yq on GitLab CI images; the Task-level edit was not run end to end.
3. **B1a:** tools outside D239's survey that might read another tool's config.
4. **B6:** behaviour of the hosted Renovate version; Renovate with private Go modules; the GitLab fleet path.
5. **B3:** jacaudi's intent on fleet-wide (cross-module) alias consistency.

Key files: the method `<repo>/docs/research/2026-11-09-followups/method.md`; the design `<repo>/docs/designs/2026-11-08-go-tricorder-phase6-design.md`; scratch evidence `/tmp/p6-followups/B/` (`out-*.txt` iface churn, `probe-iface/`, `stdprobe/`, `renovate-probe*.log`, `renovate-sg2.log`, `cfg/`).
