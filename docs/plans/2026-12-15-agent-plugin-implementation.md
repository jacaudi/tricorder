# tricorder agent plugin: implementation plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace `tricorder mcp`, its image and chart with one Claude Code + OpenCode agent plugin. Keep exactly one copy of RULES.md and of the standards docs, inside the plugin.

**Architecture:**
- The plugin lives in `agent-plugin/`: the skills, the Claude manifest, the OpenCode server part, and a generated lock file pinning JetBrains' use-modern-go.
- A root `.claude-plugin/marketplace.json` and a root `package.json` make the repo installable by both agents.
- One leaf package, `internal/rulesurl`, produces every finding URL.
- `internal/repo` tests replace `internal/skillserver` as the skill validator.

**Tech Stack:** Go module (`go 1.26.0`, toolchain go1.27.5), golangci-lint v2.15.0 module plugin, cobra/viper, bun 1.4.5 (`bun test`), the Claude Code plugin manifests, the OpenCode V2 plugin API, release-please, Renovate, GitHub Actions.

**Spec:** docs/designs/2026-12-15-agent-plugin-design.md. Its OpenCode facts are verified in `docs/designs/2026-12-15-agent-plugin-opencode-findings.md`.

> **For Claude:** REQUIRED EXECUTION WORKFLOW (follow in order):
> 1. `superpowers:using-git-worktrees`: the worktree already exists (`.worktrees/feat/agent-plugin`). Verify it; never create a second.
> 2. `superpowers:subagent-driven-development`: one builder per task (batched where SDD says so), a fresh critic per task.
> 3. `superpowers:test-driven-development`: every builder.
> 4. `superpowers:verification-before-completion`: every task.
> 5. Per-task review is SDD's own `task-reviewer-prompt.md` (built in).
> 6. After all tasks: whole-branch review by `sr-eng-review` (automatic; see the feature-workflow skill, Phase 4).
> 7. `superpowers:finishing-a-development-branch`: executes the run contract.
>
> Skills carry their own model and effort settings. Do not override them; the feature-workflow skill's routing table is the only place a model is chosen.

**Run contract** (owner, 2026-12-15):
- **Integration:** (b). Push `feat/agent-plugin` and open a PR on github.com/jacaudi/tricorder with `gh`.
- **PR:** draft. Title: `feat(plugin): ship tricorder as a Claude Code and OpenCode plugin, replacing tricorder mcp, the image and the chart`. Body: the design's §1 objective plus the handoff summary without security lines, keeping only the `security:` counts. No reviewers.
- **Base branch:** `main`. Remote: `git@github.com:jacaudi/tricorder.git`. Forge: GitHub (`gh`). The repo is the user's own.
- **Direct push to `main`:** never.
- **Branch:** `feat/agent-plugin`. Worktree: `/home/agent/projects/github/tricorder/.worktrees/feat/agent-plugin`.
- **Test command:** `task ci`.
- **Environment:** a Podman container, via `sh /mnt/scratch/tricorder-ci/run.sh <worktree> [command…]` (default command `task ci`). One heavy job at a time.
- **New dependencies:** only with a present requirement, pinned, and named in the report.
- **Boundaries:** 8 h wall clock; dispatch cap `6 × tasks + 12` = 54; 2 h without a finished task.
- **Worktree after finishing:** kept (integration is a PR).
- **Builders:** `sr-go-engineer`, with TDD, the use-modern-go skill and ponytail at level ULTRA. **Reviewers:** `sr-eng-review`.
- **Commits:** signed, every subject `type(scope): subject` with a non-blank scope, and a `Co-Authored-By:` trailer. This includes Phase 4 fix commits, for example `fix(security): …`, never a bare `fix: …`.

**Baseline** (`main`, through `run.sh`, 2026-12-15):
- `repo:ci` FAILS at `repo:docker`: hadolint is missing from the harness, and the pod's copy is an arm64 binary. `repo:helm` and `repo:commits:test` did not run because of that.
- `examples:check`, `go:ci`, `floor:check`, `generate:check` and `e2e` PASS.
- Task 1 removes the Dockerfile; from then on `task ci` must pass in full.

## Global Constraints

- Release **v1.1.0**. The module path stays `github.com/jacaudi/tricorder`. No `!` and no `BREAKING CHANGE` in any commit.
- Every commit subject is `type(scope): subject` with a non-blank scope (`scripts/commits/check.ts`). Commit with `git commit -m "<subject>" -m "Co-Authored-By: <builder model> <noreply@anthropic.com>"`.
- No analyzer behavior or rule changes. Analyzers change only `URL:` (Task 5).
- RULES.md changes are limited to the intro's location links (Tasks 4 and 5) and the "Enforced by" and "Phase" cells of GS-106 to GS-110 and GS-113 (Task 1).
- Dated records are never edited: `docs/designs/*`, `docs/plans/*`, `docs/research/*`, `CHANGELOG.md`.
- One copy: no hand-maintained file exists twice. Only the generated views `references/rules/*.md` and `references/sections/*.md` repeat text.
- Links from any file under `agent-plugin/skills/<skill>/` to outside that skill are absolute `https://github.com/jacaudi/tricorder/blob/main/<path>` URLs. Links inside the same skill are relative to the linking file.
- Every Go, bun and task command runs through `sh /mnt/scratch/tricorder-ci/run.sh <worktree> <command…>`, one at a time. `git`, `claude`, `opencode` and `podman` run directly.
- **Before any `task ci` or `task generate:check`, stage everything (`git add -A`).** `generate:check` diffs the index. Derived files are regenerated, never edited by hand:
  - `go test ./internal/repo -run '<Test>' -update -count=1` for the RULES.md tables and the skill views;
  - `go test ./internal/modcheck -update -count=1` for the golden SARIF;
  - `go generate ./...` for `modern-go-guidelines.md`'s block and `agent-plugin/use-modern-go.lock.json`.
- The JetBrains pin is mgg's `skillCommit = "40781f167719913666fe2a7dc1c77ea6f256df0a"` (plugin 1.1.1). The CLI version (`v0.1.1`) and the lock file derive from it.
- Line numbers cited in Tasks 2–7 are at plan BASE `c5fdd03`. Earlier tasks shift them, so locate each target by the quoted content and use the number only as a hint.
- The Claude Code dependency entry is exactly `{"name": "modern-go-guidelines", "marketplace": "goland-claude-marketplace"}`.
- **TDD exemption:** a step that only deletes files or edits configuration with no observable runtime behavior is verified by the named commands instead of a failing test. Each task below says which steps those are.

## Failure and rollback

- **A step fails after two fix attempts within its task.** Restore the task's start: `git stash -u` (kept for the report), or, if the task has not committed yet, `git reset --hard <task BASE>`, then `git clean -fd -- <paths the task created>`. Report the failing command's output. The controller then rules on it per SDD. Never use `git push --force`, and never rewrite a commit already on the branch.
- **No network** (`go generate`, `go run …@v0.1.1`, raw.githubusercontent.com). Retry once after 60 s. If it fails again: `PLAN: BLOCKED — every path is a guess: network`.
- **A Podman or harness failure** (exit 125/126/127 from `run.sh`, or "no space left on device"). Rerun `sh /mnt/scratch/tricorder-ci/setup.sh` once. If it still fails: BLOCKED, naming the command.
- **Withdrawing the result.** The PR is a draft, and only the owner merges. To withdraw: `gh pr close <n> -R jacaudi/tricorder` and `git push origin --delete feat/agent-plugin`. These are the owner's commands, never run by the workflow.

## Review Focus

1. **Claude Code install without JetBrains' marketplace added.** tricorder installs and then fails to load, so every install text adds JetBrains' marketplace first. Pinned by `TestInstallStepsAddJetBrainsMarketplaceFirst` (Task 7).
2. **OpenCode first start offline, or a tampered download.** The plugin must fail visibly with the file and the reason, write nothing bad, and register nothing. Pinned by `server.test.ts` cases 4 and 5 (Task 6).
3. **A finding URL from a v1.0.0 binary** (`…/blob/main/RULES.md#tr-x`) must land on the root stub, which links the new file. Pinned by `TestRootRulesStubPointsAtTheRules` (Task 5).
4. **A skill reference file that links outside its skill.** The link is dead in an installed plugin, which holds only `agent-plugin/`. Pinned by `TestCheckContained` and `TestSkillsAreValid` (Task 4).
5. **A release bump, or a hand bump of `skillCommit`, that leaves a pin behind.** Pinned by `TestPluginManifests` (Task 6: versions and `extra-files`) and `generate:check` (Task 3: the lock file and the standards block versus `skillCommit`).

---

### Task 1: Remove the deployment (image, chart, their CI and tasks)
Kind: rewrite

**Files:**
- Delete: `Dockerfile`, `.dockerignore`, `.hadolint.yaml`, `chart/`, `.github/workflows/ci-build.yml`, `.github/workflows/ci-chart.yml`, `.github/workflows/ci-smoke.yml`, `.github/workflows/release-republish.yml`, `docs/deployment.md`, `docs/examples/helm-values.yaml`, `docs/examples/flux.yaml`
- Modify:
  - `.github/workflows/ci.yaml`, `.github/zizmor.yml`, `.github/actions/setup/action.yml`, `.github/renovate.json`, `.github/release-please-config.json`;
  - `.gitignore`, `taskfile.yml`, `.taskfiles/repo.yml`, `.taskfiles/tricorder.yml`;
  - `internal/repo/pins_test.go`;
  - `RULES.md` (six rows' cells), `internal/skills/tricorder-lint/references/RULES.md` and `references/rules/gs-*.md` (regenerated);
  - `README.md`, `docs/development.md`, `docs/usage.md` (only sentences about the deleted files).
- Test: `internal/repo/pins_test.go`

**Interfaces:** Produces a repo whose `task ci` needs no hadolint, helm or Docker.

- [ ] **Step 1: Delete the pin and Renovate test rows** for the removed things. Line numbers are at plan BASE `c5fdd03`; edit bottom-up so the numbers hold.
  - `TestTricorderPinsAnnotated` cases at `pins_test.go:342, 344, 345, 348, 349, 351, 353, 354`.
  - The `rev-parse` entry of `tricorderPinREs` (`:279`) and its cases (`:355-358`).
  - The `ghcr.io/jacaudi/tricorder:v` and `oci://ghcr.io/jacaudi/charts/tricorder` entries of `tricorderPinREs`, and the `docs/examples/flux.yaml` entry of `filePinREs`.
  - `docs/deployment.md` in the repo path list (`:370`).
  - `TestChartVersionFollowsRelease`.
  - In `TestRenovateTypesCIOnlyUpdates`, delete the rows at `:800, :803, :806, :807, :809, :811, :818, :824-826` and the loop at `:832-834`. Also delete the `publishing` group check (`:795`, `:828-831`, `:835`, `:837-856`), which tests the "build, sign, attest or publish" rule deleted in Step 4. Every one of those rows names an image or chart dependency or manager; if a listed line holds anything else, stop and report it.
  - The hadolint entry in `TestRenovateMovesToolDigests` (`:717`).
- [ ] **Step 2: Delete the files** listed above with `git rm -r`. This step is TDD-exempt: deletion only.
- [ ] **Step 3: Reshape `ci.yaml`** to jobs `commits`, `test`, `release` and `ci`.
  - Delete `context`, `build`, `smoke`, `release-image`, `release-smoke` and `release-chart`, plus the "Reject a skipped image build" step.
  - `release` gets `needs: [test]`, keeping its existing `if:`.
  - `ci` gets `needs: [commits, test]`. Its "Assert required stages" step (`:205-226`) checks only `needs.commits.result` and `needs.test.result`, and its `pull-requests: read` permission (`:200-202`) is removed.
  - TDD-exempt: configuration.
- [ ] **Step 4: Other CI files.**
  - `.github/zizmor.yml`: delete the `release-republish.yml` ignore line.
  - `.github/actions/setup/action.yml`: delete the hadolint step (lines 144-162) and the words about hadolint in the comment at line 23.
  - `.github/renovate.json`:
    - delete the packageRule whose `matchDepNames` begins with `docker/build-push-action`;
    - delete the rule with `matchDepNames: ["helm/helm"]`;
    - delete the rule with `matchManagers: ["dockerfile"]`;
    - delete the docker golang rule at `.github/renovate.json:152-160` (`matchDatasources: ["docker"]`, `matchPackageNames: ["golang"]`). Keep the go-toolchain rule at `:90-99`, whose `matchDepNames` includes `golang`;
    - delete `github>jacaudi/renovate-config:helm` from `extends`.
  - `.github/release-please-config.json`: delete the `chart/Chart.yaml`, `docs/deployment.md` and `docs/examples/flux.yaml` entries of `extra-files`.
  - `.gitignore`: delete `/chart/charts/`.
- [ ] **Step 5: Tasks.**
  - Delete root `smoke` in `taskfile.yml` and `- task: examples:check` from its `ci`.
  - Delete `repo:docker`, `repo:chart:deps` and `repo:helm`, and their lines in `repo:ci`.
  - Delete `tricorder:examples:check`.
- [ ] **Step 6: RULES.md rows.** In GS-106, GS-107, GS-108, GS-109 and GS-110:
  - set "Enforced by" to `— (go-standards §9.5 text; a service repo's own ci-build.yml)`;
  - set "Phase" to `—`.

  In GS-113, set "Enforced by" to `— (go-standards §9.5 text; a service repo's own renovate.json)` and "Phase" to `—`. No other cell changes. Then regenerate the copy:
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . go test ./internal/repo -run TestSkillReferencesAreCurrent -update -count=1`
  - Expected: `ok`. `git status --short internal/skills` shows only `internal/skills/tricorder-lint/references/RULES.md` modified. The per-rule view holds only `tr-*`/`tm-*` rows, so it doesn't change.
- [ ] **Step 7: Sentences about the deleted files.**
  - Run: `git grep -nE 'deployment\.md|helm-values|flux\.yaml|chart/values|ci-build\.yml|ci-chart\.yml|ci-smoke\.yml|release-republish|task smoke|examples:check|hadolint' -- ':!docs/designs' ':!docs/plans' ':!docs/research' ':!CHANGELOG.md' ':!RULES.md' ':!internal/skills' ':!docs/standards' ':!scripts/commits'`
  - Rewrite or delete each hit's sentence:
    - In `README.md`, delete the "Container image" and "Helm chart" feature bullets.
    - In `docs/development.md`, delete the image, smoke and chart paragraphs (`:24-110`, the `build`/`smoke`/`release-*` parts only) and the hadolint mention at `:110`.
    - In `.github/renovate.json:57`, delete the word `hadolint` from the description's tool list.
    - `docs/standards/` is the go-standards text, and its mentions of these names describe other repos, so it is excluded.
    - `scripts/commits/check.test.ts` is a verbatim fixture, so it is excluded.
  - Expected: rerunning the grep prints nothing.
- [ ] **Step 8: Verify.** Run `git add -A` first.
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . task ci`. Expected: exit 0, with `repo:ci` now passing in full.
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . sh -c 'actionlint && zizmor --offline .github'`. Expected: actionlint prints nothing; zizmor reports `No findings to report` or only findings already ignored in `.github/zizmor.yml`.
- [ ] **Step 9: Commit.** `git commit -m "refactor(deploy): remove the container image, the Helm chart and their CI" -m "Co-Authored-By: …"`.

### Task 2: Retire `tricorder mcp` and the skill server
Kind: rewrite

**Files:**
- Delete: `cmd/tricorder/mcp.go`, `cmd/tricorder/serve.go`, `cmd/tricorder/serve_test.go`, `internal/skillserver/`, `internal/skills/skills.go`, `internal/skills/doc.go`, `internal/repo/examples_test.go`, `docs/examples/mcp.json`, `docs/mcp-server.md`
- Create: `internal/repo/skillspec_test.go`
- Modify:
  - `cmd/tricorder/main.go`, `main_test.go`, `config.go`, `config_test.go`, `doc.go`, `version.go:10-12` (its comment);
  - root `doc.go`, `go.mod`, `go.sum`, `internal/gen/mgg/doc.go`;
  - `internal/repo/skills_test.go`, `internal/repo/pins_test.go`, `internal/repo/doc.go`;
  - `.taskfiles/go.yml:48`;
  - `docs/examples/config.yaml`, `docs/usage.md`, `README.md`, `docs/skills.md`, `docs/development.md`, `docs/roadmap.md` (MCP sentences and links only);
  - `docs/images/architecture.svg` (only the text node at `:77` that the Step 10 grep hits; Task 7 redraws the figure).
- Test: `cmd/tricorder/main_test.go`, `internal/repo/skillspec_test.go`

**Interfaces:** Produces `func validateSkill(fsys fs.FS, dir string) error` in `internal/repo/skillspec_test.go`. It checks one skill directory:
- the `SKILL.md` frontmatter parses (the ported `parseFrontmatter`);
- `name == dir`, matching `^[a-z0-9]+(?:-[a-z0-9]+)*$`, at most 64 runes;
- `description` is 1–1024 runes after trimming;
- `compatibility`, if present, is 1–500 runes;
- `license == "MIT"`, except while the skill directory still holds a `LICENSE` file (use-modern-go only, until Task 3 deletes it).

`TestSkillsAreValid` runs it on every directory under `skillsDir` and fails if there are fewer than two.

- [ ] **Step 1: Port the parser tests** to `skillspec_test.go`, unchanged except for imports. From `internal/skillserver/frontmatter_test.go`: `TestParseFrontmatter*` and `FuzzParseFrontmatter`. From `catalog_test.go`: the `TestNewCatalogRejects` and `TestNewCatalogAccepts` rows that exercise frontmatter only (string fields, typed lookalikes, merge keys, BOM, line endings, quoted lookalikes). Rewrite them as `validateSkill` cases. Drop the rows about `skill://` URIs, limits, scripts and MIME types.
- [ ] **Step 2: Add `TestValidateSkill`.** Table cases on `fstest.MapFS`, each with its expected error substring:

  | Case | Expected error |
  |---|---|
  | `name` ≠ dir | `must equal its directory` |
  | dir `Bad_Name` | `not a valid skill name` |
  | `description: ""` | `description must be 1 to 1024` |
  | a 1025-rune description | `description must be 1 to 1024` |
  | `compatibility: ""` | `compatibility must be 1 to 500` |
  | a 501-rune `compatibility` | `compatibility must be 1 to 500` |
  | `license: Apache-2.0` | `license must be MIT` |
  | a valid skill | `nil` |

- [ ] **Step 3: Add `TestRootHasOnlyModuleAndVersion`** in `cmd/tricorder/main_test.go`:

  ```go
  var names []string
  for _, c := range newRootCmd().Commands() {
  	if n := c.Name(); n != "help" && n != "completion" {
  		names = append(names, n)
  	}
  }
  slices.Sort(names)
  if !slices.Equal(names, []string{"module", "version"}) {
  	t.Errorf("root commands = %q, want [module version]", names)
  }
  ```
- [ ] **Step 4: Run them to see them fail.**
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . go test ./cmd/tricorder ./internal/repo -run 'TestRootHasOnlyModuleAndVersion|TestValidateSkill|TestParseFrontmatter' -count=1`
  - Expected: FAIL. `validateSkill` is undefined, and `mcp` is listed.
- [ ] **Step 5: Implement `validateSkill` and the ported parser** from `catalog.go` (`addSkill`, minus `checkLimits`, `checkFileURI`, `mimeType`, the `skill://` URIs and the digests) and `frontmatter.go` (whole). Rewrite `TestSkillsAreValid` to use it. Delete `TestSkillsFSHoldsEveryFile` and the `internal/skills`/`internal/skillserver` imports.
- [ ] **Step 6: Trim the CLI.**
  - Delete `mcp.go`, `serve.go` and `serve_test.go`.
  - `main.go`:
    - `newRootCmd` registers only `newModuleCmd()` and `newVersionCmd()`;
    - `Short` becomes `"Lint Go modules with tricorder's whole-module rules"`, and `Long` drops every MCP sentence;
    - `reportError` loses its `httpError`/`eventHandler`/`transportHTTP` branch;
    - `jsonModeError` stays (`module.go:87` uses it).
  - `config.go`: delete `mcpConfig`, `addrEnv`, the drain env, `parseAddr` and every `mcp.*` key; keep `moduleConfig`, `loadConfig` and `newViper`.
  - `version.go:10-12`: the comment drops "the MCP server reports".
- [ ] **Step 7: `config_test.go` and `config.go`, test by test.**
  - Delete `TestParseAddr`, `FuzzParseAddr` (if present) and `TestDrainEnvNeedsAUnitExceptZero`.
  - Delete `TestConfigDecodeFailureFromEnvNamesFileAndEnv` (`:234`) and `TestConfigDecodeFailureFromEnvWithoutFileNamesEnv` (`:276`). Both need an env value that fails to decode, and every `module.*` key is a string or string list, which always decodes.
  - `config.go:96-98`, the env-only decode-failure branch: leave it unchanged. It becomes unreachable, because every `moduleConfig` field is a string or a `[]string` and the hooks always decode env text. It is two lines of error handling, so the ruling is to keep it rather than strip it. The branch with a file stays covered by `TestConfigDecodeFailureIsUsageError`.
  - Leave unchanged (already module-only): `TestModuleHelpNamesUnboundFlags`, `TestConfigEnvOnlyNestedKey`, `TestConfigPrecedence`, `TestConfigFileInWorkingDirectory`, `TestConfigDirectoryIsNotAFile`, `TestConfigFileUnparsable`, `TestConfigDecodeFailureIsUsageError`. If any of them references `mcp`, replace that reference with the matching `module.tags`/`TRICORDER_MODULE_TAGS`, keeping the assertion.
  - `TestConfigUndecodableFileIsIgnored` (`:292-335`): delete its `mcp` rows, and keep its `module` rows.
  - `TestSectionsAreIndependent` (`:352-385`): keep the row "an-undecodable-mcp-addr-leaves-module" (`:361`), renamed `a-stale-mcp-section-is-ignored-by-module`. Its `config.yaml` still holds an `mcp:` section, as a 1.0.0 user's does, and `module` must load with that section ignored. Delete the rows that load the `mcp` section.
  - `TestExampleConfigLoads` (`:391-410`): delete its `mcpSection`/`mcpConfig` half (`:397-405`), and keep the `module` half.
- [ ] **Step 8: `main_test.go`.**
  - Delete the go-sdk import and the MCP session tests that start at lines 222, 288, 333, 348, 364, 387 and 478.
  - In the four generic tests (lines 70, 104, 130, 431), delete only their MCP rows (79, 83, 440). Equivalent `module`/`version` rows already exist, so no re-basing is needed.
  - Delete the `automemlimit` and `goleak` uses (lines 223, 289, 388, 481) with those tests.
- [ ] **Step 9: Move `go:generate` and delete the embed.**
  - Add `//go:generate go run . ../../skills/use-modern-go ../../../docs/standards/modern-go-guidelines.md` to the existing `internal/gen/mgg/doc.go`.
  - `git rm internal/skills/skills.go internal/skills/doc.go`.
  - `git rm -r internal/skillserver`.
  - Delete the `internal/skillserver/**` exclude at `.taskfiles/go.yml:48`.
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . go mod tidy`. Expected: exit 0, and `grep -cE 'modelcontextprotocol|automemlimit' go.mod` prints `0`.
- [ ] **Step 10: Docs and pins.** TDD-exempt: docs and config.
  - `git rm docs/mcp-server.md docs/examples/mcp.json internal/repo/examples_test.go`.
  - Delete the `mcp:` section of `docs/examples/config.yaml` and the `mcp.*` rows of `docs/usage.md`.
  - `pins_test.go`: delete `docs/mcp-server.md` from the repo path list, and any go-sdk pin.
  - `internal/repo/doc.go`: "the served skills" becomes "the skills".
  - Run: `git grep -nE 'mcp-server\.md|tricorder mcp|TRICORDER_MCP|skillserver' -- ':!docs/designs' ':!docs/plans' ':!docs/research' ':!CHANGELOG.md' ':!RULES.md' ':!internal/skills/tricorder-lint/references' ':!scripts/commits'`
  - Rewrite or delete each hit's sentence. README's `tricorder mcp` row at `:85` goes.
  - Expected: rerunning the grep prints nothing.
- [ ] **Step 11: Verify.** Run `git add -A` first.
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . task generate:check`. Expected: exit 0.
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . task ci`. Expected: exit 0.
- [ ] **Step 12: Commit.** `git commit -m "refactor(mcp): remove tricorder mcp and the skill server" -m "Co-Authored-By: …"`.

### Task 3: Stop vendoring use-modern-go; generate the pin
Kind: rewrite

**Files:**
- Delete: `internal/skills/use-modern-go/` (all of it except `LICENSE`), `internal/gen/mggsync/`
- Move: `internal/skills/use-modern-go/LICENSE` → `internal/skills/go-standards/references/LICENSE-go-modern-guidelines`
- Create: `agent-plugin/use-modern-go.lock.json` (generated)
- Modify:
  - `internal/gen/mgg/main.go`, `main_test.go`, `doc.go`;
  - `.taskfiles/tricorder.yml`, `.gitattributes`;
  - `internal/repo/skills_test.go`, `internal/repo/skillspec_test.go`;
  - `docs/standards/modern-go-guidelines.md` and its copy `internal/skills/go-standards/references/modern-go-guidelines.md` (regenerated);
  - `internal/skills/go-standards/SKILL.md`;
  - `docs/skills.md` (`:14`, `:40-49`, `:64`), `docs/roadmap.md` (`:483`, `:485`), `README.md:156-160`.
- Test: `internal/gen/mgg/main_test.go`

**Interfaces** (design §5.7):
- In mgg's `const` block, add `skillCommit = "40781f167719913666fe2a7dc1c77ea6f256df0a"`, with the line above it reading `// JetBrains go-modern-guidelines plugin 1.1.1; bump by hand to the commit of JetBrains' next plugin release`. There is no `cliVersion` constant: the CLI version is read at run time.
- `type cli func(args ...string) (string, error)` stays.
- `func goRunArgs(version string, args ...string) []string` returns `["run", "github.com/JetBrains/go-modern-guidelines@" + version, args...]`.
- `func goRun(ctx context.Context, version string) cli`.
- `type downloader func(ref string) (commit, dir string, err error)`.
- `func goModDownload(ctx context.Context) downloader` runs `go mod download -json github.com/JetBrains/go-modern-guidelines@<ref>` and returns `Origin.Hash` and `Dir`.
- `type skillLock struct { Version string `json:"version"`; Commit string `json:"commit"`; Dir string `json:"dir"`; Files map[string]string `json:"files"` }`.
- `func generate(newCLI func(version string) cli, download downloader, standards, lock string) error`:
  1. `download(skillCommit)`; the returned commit must equal `skillCommit`;
  2. read `<dir>/plugin/skills/use-modern-go/scripts/VERSION`, trimmed, which must match `^v\d+\.\d+\.\d+$`; that is the CLI version;
  3. `newCLI(version)` for `list`/`explain`/`--version`, checking that `--version` equals it;
  4. write both files.
- Usage: `mgg <modern-go-guidelines.md> <use-modern-go.lock.json>`.
- Produces `agent-plugin/use-modern-go.lock.json` for Task 6:
  - `version` is the CLI version, `commit` is `skillCommit`, and `dir` is `plugin/skills/use-modern-go`;
  - `files` maps each regular file under that directory (path relative to it, slash-separated) to its lowercase hex sha256;
  - it is encoded with `json.MarshalIndent(…, "", "  ")` plus `"\n"`;
  - mgg creates the parent directory (`os.MkdirAll(…, 0o750)`).

- [ ] **Step 1: Write the tests.**
  - `TestGoRunArgs`: `goRunArgs("v0.1.1", "list", "--go-version", "1.27")` equals `[]string{"run", "github.com/JetBrains/go-modern-guidelines@v0.1.1", "list", "--go-version", "1.27"}`.
  - `TestGenerateWritesTheStandardsBlockAndTheLock` replaces `TestGenerateWritesTheReferencesAndTheStandardsBlock`. It sets up:
    - `fakeDownload`, which returns `(skillCommit, tmp)`;
    - `tmp/plugin/skills/use-modern-go`, holding `SKILL.md` = `"a"` and `scripts/VERSION` = `"v0.0.9\n"`;
    - the fake CLI's `--version`, which prints `v0.0.9` (the existing test constant at `main_test.go:23`, `"v0.0.9"`, stays as the fake CLI version).

    It asserts:
    - the standards block changes, and its provenance line names `v0.0.9` and `skillCommit`;
    - no `references/` directory is created;
    - the lock decodes to `{Version: "v0.0.9", Commit: skillCommit, Dir: "plugin/skills/use-modern-go", Files: {"SKILL.md": "ca978112ca1bbdcafac231b39a23dc4da786eff8147c4e72b9807785afee48bb", "scripts/VERSION": <sha256 of "v0.0.9\n", computed in the test with crypto/sha256>}}`;
    - the file ends in `"}\n"`.
  - `TestGenerateIsDeterministic`: running it twice leaves both files byte-identical.
  - `TestGenerateRejects` keeps the `--version` mismatch case and adds:
    - the download returns another commit → error containing `skillCommit`;
    - `scripts/VERSION` is `"latest"` → error containing `scripts/VERSION`;
    - the download error is returned.
  - Delete `TestGenerateNeedsTheSkillsVersionFile` and `TestWrapperRunsTheSkillsScript`.
- [ ] **Step 2: Run them to see them fail.**
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . go test ./internal/gen/mgg -count=1`
  - Expected: FAIL. `goRunArgs`/`skillCommit` are undefined, and `generate`'s arity is wrong.
- [ ] **Step 3: Implement mgg.**
  - Replace `wrapper` with `goRun`, and make `run()` take the two paths.
  - Delete `writeReferences`.
  - `writeStandards`' provenance line becomes `Generated by tricorder's internal/gen/mgg from JetBrains' go-modern-guidelines CLI <version>, the version JetBrains' use-modern-go skill at commit <skillCommit[:12]> (plugin 1.1.1) installs.`
  - Add `writeLock`.
  - `doc.go`'s `//go:generate` becomes `go run . ../../../docs/standards/modern-go-guidelines.md ../../../agent-plugin/use-modern-go.lock.json`.
- [ ] **Step 4: Delete the vendored copy.**
  - Run `git mv internal/skills/use-modern-go/LICENSE internal/skills/go-standards/references/LICENSE-go-modern-guidelines`, then `git rm -r internal/skills/use-modern-go internal/gen/mggsync`.
  - Delete `TestVerbatimFilesMatchProvenance` and `provenanceLine` from `skills_test.go`.
  - Delete the LICENSE exception from `validateSkill` (Task 2), so every skill must be `license: MIT`.
  - `.taskfiles/tricorder.yml`:
    - delete `skills:sync`;
    - in `generate:check`, the `git diff --exit-code` and untracked paths become `docs/standards/modern-go-guidelines.md agent-plugin/use-modern-go.lock.json`;
    - add `generate: { desc: "Regenerate generated files (go generate ./...)", cmds: ["go generate ./..."] }`. `taskfile.yml` flattens this file, so the task is `task generate`.
  - `.gitattributes`: delete the `internal/skills/** -text` rule and its two comment lines.
  - TDD-exempt: deletions and configuration.
- [ ] **Step 5: Generate.**
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . go generate ./...`
  - Expected: exit 0. `jq -r .version,.commit agent-plugin/use-modern-go.lock.json` prints `v0.1.1` and `40781f167719913666fe2a7dc1c77ea6f256df0a`, and its `files` holds exactly the four digests in the findings doc's item 1, entry 6.
  - Then: `sh /mnt/scratch/tricorder-ci/run.sh . go test ./internal/repo -run TestSkillReferencesAreCurrent -update -count=1`. Expected: `ok`.
- [ ] **Step 6: Texts that pointed at the vendored files.** TDD-exempt: docs.
  - `docs/standards/modern-go-guidelines.md:4` and its licence line: the licence links `../../internal/skills/go-standards/references/LICENSE-go-modern-guidelines`.
  - go-standards `SKILL.md` "Companions": names the use-modern-go skill as the source.
  - `docs/skills.md`: `:14` and its table drop the `use-modern-go` row, and `:40-49` and `:64` (the vendoring and `skills:sync` text) become two sentences:
    1. JetBrains' skill is installed alongside: a dependency in Claude Code, and downloaded at the pinned commit by the OpenCode plugin.
    2. To bump it: set `skillCommit` to the commit of JetBrains' next plugin release, run `task generate`, then run Task 6 Step 10.3's sandbox install check.
  - `docs/roadmap.md:483`, `:485`: replace the vendoring and `skills:sync` sentences with "use-modern-go is pinned by JetBrains' plugin-release commit in internal/gen/mgg (2026-12-15)".
  - `README.md:156-160` ("shipped unmodified") becomes "installed alongside: a Claude Code plugin dependency; downloaded at a pinned commit by the OpenCode plugin".
  - Then rerun the `-update` from Step 5.
  - Run: `git grep -nE 'use-modern-go/(references|scripts|PROVENANCE|SKILL)|skills:sync|mggsync|run-tool' -- ':!docs/designs' ':!docs/plans' ':!docs/research' ':!CHANGELOG.md' ':!agent-plugin/use-modern-go.lock.json'`. Expected: no output.
- [ ] **Step 7: Verify.** Run `git add -A` first.
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . task generate:check`. Expected: exit 0.
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . task ci`. Expected: exit 0.
- [ ] **Step 8: Commit.** `git commit -m "refactor(mgg): pin JetBrains' use-modern-go by plugin-release commit and stop vendoring it" -m "Co-Authored-By: …"`.

### Task 4: Move the skills and the standards into `agent-plugin/` (one copy)
Kind: rewrite

**Files:**
- Move:
  - `internal/skills/tricorder-lint/` → `agent-plugin/skills/tricorder-lint/`;
  - `internal/skills/go-standards/` → `agent-plugin/skills/go-standards/`;
  - `docs/standards/{go-standards,modern-go-guidelines,12-factor-go-mapping}.md` → `agent-plugin/skills/go-standards/references/`, replacing the copies there (`git rm` each copy, then `git mv` each source).
- Modify:
  - `internal/repo/skills_test.go`, `docs_test.go`, `pins_test.go`, `skillspec_test.go`;
  - `internal/gen/mgg/doc.go`, `.taskfiles/tricorder.yml`, `.taskfiles/go.yml:49`, `.github/release-please-config.json`;
  - `README.md`, `RULES.md` (intro lines 7–9), `config/golangci.yml:1`;
  - `docs/development.md`, `docs/roadmap.md`, `docs/proposed/standards-moved.md`, `docs/skills.md`.
- Test: `internal/repo/skills_test.go`

**Interfaces:**
- `const skillsDir = "agent-plugin/skills"`.
- `standardsDoc = "agent-plugin/skills/go-standards/references/go-standards.md"`.
- `skillReferences` holds only `{"RULES.md", "agent-plugin/skills/tricorder-lint/references/RULES.md"}`; Task 5 deletes it.
- `skillSplits` is repointed under `agent-plugin/skills/`.
- `func checkContained(skillDir, name string, l relativeLink) string` returns `""` when relative link `l` of file `name` (a repo path) resolves inside `skillDir`, else a message containing `leaves the skill`.
- `func repoBlobPath(target string) (path string, ok bool)`: for `https://github.com/jacaudi/tricorder/blob/main/<path>[#frag]` it returns `<path>[#frag]`, true; for anything else, "", false.
- `func blobLinks(text string) []relativeLink` uses the same Markdown syntax as `relativeLinks`, but keeps only links whose target `repoBlobPath` accepts. Each returned `relativeLink.target` is the repo path that `repoBlobPath` returns.
- `func fileLinkProblems(fsys fs.FS, name, text string) []string` returns the problem messages for one file: `checkLink` over `relativeLinks` (resolved from the file's directory) and over `blobLinks` (resolved from the repo root). `TestMarkdownLinksResolve` calls it per file.

- [ ] **Step 1: Write the tests.**
  - `TestCheckContained`, with skill `agent-plugin/skills/go-standards`:

    | File | Link | Expected |
    |---|---|---|
    | `…/references/go-standards.md` | `modern-go-guidelines.md` | `""` |
    | `…/references/go-standards.md` | `sections/8.md` | `""` |
    | `…/references/go-standards.md` | `../../tricorder-lint/references/RULES.md` | contains `leaves the skill` |
    | `…/SKILL.md` | an HTML `<a href="../../x">` (taken through `relativeLinks`) | contains `leaves the skill` |

  - `TestRepoBlobPath`:

    | Input | Expected |
    |---|---|
    | `https://github.com/jacaudi/tricorder/blob/main/README.md#tricorder` | `("README.md#tricorder", true)` |
    | `https://github.com/jacaudi/tricorder/blob/main/a/b.md` | `("a/b.md", true)` |
    | `https://github.com/other/x/blob/main/a.md` | `("", false)` |
    | `docs/a.md` | `("", false)` |
  - `TestFileLinkProblems` uses an `fstest.MapFS` holding `README.md` (with a `# tricorder` heading) and `docs/a.md`. For file `docs/a.md`:
    - text `[x](https://github.com/jacaudi/tricorder/blob/main/README.md#tricorder)` → no problems;
    - text `[x](https://github.com/jacaudi/tricorder/blob/main/nope.md)` → one problem mentioning `nope.md`;
    - text `[x](../README.md)` → no problems.

  - `TestSkillsAreValid` also runs `checkContained` on every `relativeLinks` result of every `*.md` under each skill.
- [ ] **Step 2: Run them to see them fail.**
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . go test ./internal/repo -run 'TestCheckContained|TestRepoBlobPath|TestFileLinkProblems' -count=1`
  - Expected: FAIL (all three helpers undefined).
- [ ] **Step 3: Move the files** with `git mv`/`git rm`, as listed above. From each moved standards doc, delete the trailing `[← Back to README](…)` line **and the blank line before it**.
- [ ] **Step 4: Test code.**
  - Update `skillsDir`, `standardsDoc`, `skillReferences` and `skillSplits`.
  - Delete the three standards pairs, `withoutBackLink` and `TestWithoutBackLink`. RULES.md has no back link, so its remaining copy check compares bytes directly.
  - In `TestMarkdownLinksResolve`:
    - delete the skill-root special case (`:666-672`);
    - the per-file loop body becomes `fileLinkProblems` (relative links and `blobLinks`);
    - skip `docs/designs/` and `docs/plans/`, beside `docs/research/sources/`.
  - Implement `checkContained` and `repoBlobPath`.
- [ ] **Step 5: Links in the moved files.**
  - Links within the go-standards skill stay relative to the linking file.
  - Links to anything outside it become absolute `https://github.com/jacaudi/tricorder/blob/main/<path>` URLs. That covers `docs/standards/snippets/…` and the root `RULES.md`, which Task 5 moves.
  - The licence line becomes `[LICENSE-go-modern-guidelines](LICENSE-go-modern-guidelines)`.
- [ ] **Step 6: Repoint the rest.**
  - `internal/gen/mgg/doc.go`'s `//go:generate`: first path `../../../agent-plugin/skills/go-standards/references/modern-go-guidelines.md`.
  - `generate:check` paths: the same file, plus the lock.
  - `.taskfiles/go.yml:49`: delete the `internal/skills/**` exclude.
  - `release-please-config.json`: repath both `SKILL.md` entries.
  - `TestSkillVersionsFollowRelease`: build its path from `skillsDir`.
  - `docs_test.go`: `standardsDoc`.
  - `README.md`: the standards links, and the "Rules and standards" row at `:86`.
  - `RULES.md` lines 7–9: absolute URLs to the new paths.
  - `config/golangci.yml:1`, `docs/development.md` (the repo map), `docs/roadmap.md` (the "canonical in docs/standards" note), `docs/proposed/standards-moved.md` and `docs/skills.md`.
- [ ] **Step 7: Regenerate the views.**
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . go test ./internal/repo -run TestSkillReferencesAreCurrent -update -count=1`
  - Expected: `ok`. `git status --short agent-plugin/skills/*/references/sections agent-plugin/skills/*/references/rules` shows no content changes other than renames.
- [ ] **Step 8: Scoped sweep.**
  - Run: `git grep -nE 'internal/skills|docs/standards/(go-standards|modern-go-guidelines|12-factor-go-mapping)\.md' -- ':!docs/designs' ':!docs/plans' ':!docs/research' ':!CHANGELOG.md'`
  - Expected: no output.
- [ ] **Step 9: Verify.** Run `git add -A` first.
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . task ci`. Expected: exit 0.
  - Run: `ls docs/standards`. Expected: `snippets`.
- [ ] **Step 10: Commit.** `git commit -m "refactor(skills): move the skills and the standards into agent-plugin, one copy" -m "Co-Authored-By: …"`.

### Task 5: One RULES.md and one finding URL
Kind: rewrite

**Files:**
- Create: `internal/rulesurl/doc.go`, `internal/rulesurl/rulesurl.go`, `internal/rulesurl/rulesurl_test.go`, `internal/repo/rulesstub_test.go`, and a root `RULES.md` stub (after the move)
- Move: `RULES.md` → `agent-plugin/skills/tricorder-lint/references/RULES.md` (`git rm` the copy first)
- Modify:
  - every `internal/analyzers/*/*.go` file that sets `URL:` (101 files);
  - `internal/modcheck/sarif.go:88`, `internal/modcheck/write_test.go:285`, `internal/modcheck/testdata/golden/output.sarif`;
  - `internal/repo/generated_test.go:23`, `internal/repo/tricorder_test.go:34,39`, `internal/repo/skills_test.go`;
  - `e2e/e2e_test.go:380`;
  - the moved `RULES.md` (13 intro links);
  - `agent-plugin/skills/go-standards/references/go-standards.md:9`;
  - every non-dated `*.md` that links the root `RULES.md`.
- Test: `internal/rulesurl/rulesurl_test.go`, `internal/repo/tricorder_test.go`, `internal/repo/rulesstub_test.go`

**Interfaces:** Package `rulesurl`, standard library only:
- `const Base = "https://github.com/jacaudi/tricorder/blob/main/agent-plugin/skills/tricorder-lint/references/RULES.md"`;
- `func TR(name string) string`;
- `func TM(name string) string`.

- [ ] **Step 1: Write the tests.**
  - `TestTRAndTM`: `TR("ctxname") == Base + "#tr-ctxname"` and `TM("singleimpl") == Base + "#tm-singleimpl"`.
  - `TestRulesURLBase` (internal/repo): `rulesurl.Base == "https://github.com/jacaudi/tricorder/blob/main/" + rulesPath`.
  - `TestAnalyzerURLsHaveRulesAnchors` asserts `a.URL == rulesurl.TR(a.Name)` and reads `rulesPath`.
  - `write_test.go:285` expects `rulesurl.TM("demo")`.
  - `internal/repo/rulesstub_test.go`:
    - `TestRootRulesStubPointsAtTheRules`: the root `RULES.md` has at most 5 lines, contains `](agent-plugin/skills/tricorder-lint/references/RULES.md)`, and has no `<a id=`.
    - `TestNothingLinksToRulesStub`: over `git ls-files '*.md'`, skipping `docs/designs/`, `docs/plans/`, `docs/research/`, `CHANGELOG.md` and the root `RULES.md`, no relative link resolves to `RULES.md`, and no text contains `"https://github.com/jacaudi/tricorder/" + "blob/main/RULES.md"`, built from two parts.
- [ ] **Step 2: Run them to see them fail.**
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . go test ./internal/rulesurl ./internal/repo ./internal/modcheck -count=1`
  - Expected: FAIL (the package is missing, and the URLs differ).
- [ ] **Step 3: Implement `rulesurl`**, with a package comment in `doc.go`.
- [ ] **Step 4: Move RULES.md.**
  - `git rm agent-plugin/skills/tricorder-lint/references/RULES.md`, then `git mv RULES.md agent-plugin/skills/tricorder-lint/references/RULES.md`.
  - Write the root stub, three lines: `# tricorder rules`, an empty line, then `The rules moved to [agent-plugin/skills/tricorder-lint/references/RULES.md](agent-plugin/skills/tricorder-lint/references/RULES.md).`
  - `rulesPath = "agent-plugin/skills/tricorder-lint/references/RULES.md"`. `e2e_test.go:380` reads that path.
  - Delete `skillReferences` and its loop and branch in `TestSkillReferencesAreCurrent` and `generatedCopy`. `skillSplits`' rules source becomes `rulesPath`.
- [ ] **Step 5: Point everything at `rulesurl`.**
  - Every analyzer: `URL: rulesurl.TR("<its Name>")`, adding the import.
  - `sarif.go:88`: `HelpURI: rulesurl.TM(r.Name)`. `repoURL` stays for `InformationURI`.
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . go test ./internal/modcheck -update -count=1`. Expected: `ok`. `git diff --stat internal/modcheck/testdata/golden/output.sarif` shows 2 lines changed.
- [ ] **Step 6: Links.**
  - In the moved RULES.md, make its 13 intro links absolute `blob/main` URLs: the three standards docs (now under `agent-plugin/skills/go-standards/references/`), nine designs, and `docs/research/`.
  - `go-standards.md:9`: both absolute RULES.md URLs get the new path.
  - Repoint every hit `TestNothingLinksToRulesStub` reports (README `:20,:129`, `docs/usage.md:71` at plan BASE, and any others).
- [ ] **Step 7: Verify.** Run `git add -A` first.
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . task ci`. Expected: exit 0. e2e logs `checked 124 UP rows`.
  - Run: `git grep -c 'blob/main/RULES.md' -- internal cmd plugin`. Expected: no output.
- [ ] **Step 8: Commit.** `git commit -m "refactor(rules): keep RULES.md once, in the plugin, behind one finding URL" -m "Co-Authored-By: …"`.

### Task 6: The agent plugin (manifests, OpenCode server, use-modern-go install)
Kind: rewrite

**Files:**
- Create: `.claude-plugin/marketplace.json`, `agent-plugin/.claude-plugin/plugin.json`, root `package.json`, `agent-plugin/server.ts`, `agent-plugin/server.test.ts`, `internal/repo/plugin_test.go`
- Modify:
  - `.github/actions/setup/detect.sh:39-42`;
  - `.taskfiles/repo.yml`, `.github/release-please-config.json`, `.github/renovate.json`;
  - `internal/repo/pins_test.go`;
  - `agent-plugin/skills/tricorder-lint/SKILL.md`, `agent-plugin/skills/go-standards/SKILL.md`.
- Test: `agent-plugin/server.test.ts`, `internal/repo/plugin_test.go`

**Interfaces:**
- Consumes: `agent-plugin/use-modern-go.lock.json` (Task 3).
- `server.ts` exports:
  - `type Lock = { version: string; commit: string; dir: string; files: Record<string, string> }`;
  - `makePlugin(deps?: { fetch?: typeof fetch; cacheDir?: string; lock?: Lock; timeoutMs?: number }): { id: "tricorder"; setup(ctx: any): Promise<void> }`, where `lock` defaults to the imported `./use-modern-go.lock.json` and `timeoutMs` to `30_000`;
  - `default makePlugin()`;
  - `installError(file: string, reason: string): string`, which returns `` `tricorder could not install JetBrains' use-modern-go skill (${file}: ${reason}); check the network and restart OpenCode` ``.
- `cacheDir` defaults to `join(process.env.XDG_CACHE_HOME || join(homedir(), ".cache"), "opencode-tricorder")`. Use `||` so that an empty variable falls back too. The skill directory is `<cacheDir>/use-modern-go/<commit>/`.
- The fake `ctx` shape, as verified: `ctx.skill.transform(cb)` calls `cb(editor)`, where the editor has `get(id)`, `add({id, name, description, path, content})` and `list()`.

- [ ] **Step 1: Write `internal/repo/plugin_test.go` `TestPluginManifests`.** It asserts:
  - the marketplace has one plugin, `name: tricorder`, `source: ./agent-plugin`, and no `description`; `allowCrossMarketplaceDependenciesOn` contains `goland-claude-marketplace`;
  - `plugin.json` `dependencies` equals the Global Constraints entry;
  - `package.json`:
    - `exports["."]` is `./agent-plugin/server.ts`;
    - `files` is exactly `["agent-plugin/server.ts", "agent-plugin/use-modern-go.lock.json", "agent-plugin/skills"]`;
    - `packageManager` equals `scripts/commits/package.json`'s;
    - there is no `dependencies` key;
  - `plugin.json` `version`, `package.json` `version` and both `SKILL.md` `metadata.version` equal the release in `.github/.release-please-manifest.json`;
  - all four files are in `extra-files`: the JSON two as `{"type": "json", "path": …, "jsonpath": "$.version"}`, the `SKILL.md` two as `generic`;
  - each `SKILL.md` has exactly one `x-release-please` marker.

  Delete `TestSkillVersionsFollowRelease`.
- [ ] **Step 2: Write `agent-plugin/server.test.ts`** (`bun:test`; offline; no JetBrains bytes in the test).
  - The fixture is a test lock, `{version: "v0.0.9", commit: "c0ffee", dir: "plugin/skills/use-modern-go", files}`. `files` maps four names to the sha256 of in-memory bodies:
    - `SKILL.md` = `"---\nname: use-modern-go\ndescription: test\n---\nbody\n"`;
    - `scripts/VERSION` = `"v0.0.9\n"`;
    - `scripts/run-tool.sh` = `"#!/bin/sh\n"`;
    - `scripts/run-tool.ps1` = `"#ps\n"`.
  - `fakeFetch(url)` serves those bodies by URL suffix and counts its calls.
  - Each case calls `makePlugin({ fetch: fakeFetch, cacheDir: mkdtempSync(join(tmpdir(), "trc-")), lock: testLock, timeoutMs: 50 })` with a fake `ctx` whose editor is backed by a `Map`.

  The cases:
  1. Empty cache: 4 fetch calls to `https://raw.githubusercontent.com/JetBrains/go-modern-guidelines/<commit>/plugin/skills/use-modern-go/<file>`. The files are written, `scripts/run-tool.sh` has mode `0o755`, and `use-modern-go`, `tricorder-lint` and `go-standards` are added with absolute `path`s ending `/SKILL.md` and `content` not starting with `---`.
  2. Warm cache (run case 1's setup twice): the second run makes 0 fetch calls.
  3. A corrupted cached `SKILL.md`: exactly 1 fetch, and the file is replaced.
  4. `fakeFetch` returns wrong bytes for `SKILL.md`: `setup` rejects with `installError("SKILL.md", "sha256 mismatch")`, the file does not exist, and nothing is added.
  5. `fakeFetch` rejects with `TypeError("fetch failed")` → rejects with `installError("SKILL.md", "fetch failed")`. A 404 → `installError("SKILL.md", "HTTP 404")`.
  6. An editor that already holds `use-modern-go`: that entry is not replaced (same object).
  7. `fakeFetch` never resolves: `setup` rejects within 1 s with `installError("SKILL.md", "timeout")`.
- [ ] **Step 3: Run them to see them fail.**
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . go test ./internal/repo -run TestPluginManifests -count=1`. Expected: FAIL (the files are missing).
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . bun test agent-plugin`. Expected: FAIL (module not found).
- [ ] **Step 4: Write the manifests.**
  - `.claude-plugin/marketplace.json`: as in design §5.2, with `metadata.description: "tricorder's Go standards and lint skills"`.
  - `agent-plugin/.claude-plugin/plugin.json`:
    - `name: "tricorder"`;
    - `description: "tricorder's Go lint and standards skills"`;
    - `author: {"name": "jacaudi"}`;
    - `homepage` and `repository`: `https://github.com/jacaudi/tricorder`;
    - `license: "MIT"`;
    - `keywords: ["go", "golang", "lint", "golangci-lint", "standards"]`;
    - `dependencies` as in Global Constraints;
    - `version` equal to `.github/.release-please-manifest.json`'s value.
  - Root `package.json`: as in design §5.3, with the same `version`.
  - `release-please-config.json`: add the two JSON entries.
- [ ] **Step 5: Implement `server.ts`** per design §5.3:
  - `ensure` loops over `lock.files` in sorted order.
  - Each fetch passes `signal: AbortSignal.timeout(timeoutMs)`. An `AbortError` or `TimeoutError` maps to the reason `timeout`, any other rejection to its `message`, and a non-OK status to `HTTP <status>`.
  - `sha256` uses `new Bun.CryptoHasher("sha256")`.
  - Frontmatter goes through `Bun.YAML.parse`, and skill directories are found from `import.meta.dir`.
  - Files are written via `Bun.write` only after the digest matches. `chmod 0o755` applies to `scripts/*.sh`.
  - The whole of `setup` runs before any `editor.add`, so a failure registers nothing.
- [ ] **Step 6: CI wiring.**
  - `detect.sh`: on line 42, a `package.json` counts as bun's when a `bun.lock` sits beside it **or** `grep -q '"packageManager": *"bun@' "$p"` matches.
    - Run: `bash .github/actions/setup/detect.sh | grep -E '^(node|bun|bunpkg|variant)='`
    - Expected, exactly: `node=false`, `bun=true`, `bunpkg=scripts/commits/package.json`, `variant=library`.
  - `.taskfiles/repo.yml`: add `plugin:test: { desc: "Test the OpenCode plugin (bun test)", cmds: ["bun test agent-plugin"] }` and `- task: plugin:test` in `repo:ci` after `commits:test`.
  - Renovate:
    - add `{"matchDepNames": ["bun"], "groupName": "bun", "semanticCommitType": "ci"}`, placed after the existing `ci` typing rule;
    - in `pins_test.go`, change the row at `:805` to expect group `bun`, and add rows asserting that `bun` from manager `npm` and from manager `bun` both get type `ci` and group `bun`.
    - Run: `podman run --rm -v "$PWD:/repo:ro" -w /repo ghcr.io/renovatebot/renovate:45 renovate-config-validator .github/renovate.json`
    - Expected: output contains `Config validated successfully`.
- [ ] **Step 7: SKILL.md texts.** TDD-exempt: docs.
  - Both skills get a `## Prerequisite` section with the design §5.4 quote, and a `compatibility:` line of at most 500 characters naming use-modern-go and how each agent installs it.
  - `tricorder-lint` gets `## Install the plugin`:
    - Claude Code: `/plugin marketplace add JetBrains/go-modern-guidelines`, `/plugin marketplace add jacaudi/tricorder`, `/plugin install tricorder@tricorder`;
    - OpenCode: `opencode plugin add 'github:jacaudi/tricorder#semver:^1.1.0'`, plus the sentence "The first start downloads JetBrains' use-modern-go skill; if that fails, the plugin shows as failed with the reason in OpenCode's plugin list and log, and the next start retries";
    - it drops every MCP mention.
- [ ] **Step 8: Verify.** Run `git add -A` first.
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . task ci`. Expected: exit 0, including `repo:plugin:test`.
- [ ] **Step 9: Commit.** `git commit -m "feat(plugin): add the Claude Code and OpenCode agent plugin" -m "Co-Authored-By: …"`.
- [ ] **Step 10: Install checks, against the commit.** Run each one from the worktree root.
  1. Run: `C=$(mktemp -d); CLAUDE_CONFIG_DIR=$C claude plugin validate . && CLAUDE_CONFIG_DIR=$C claude plugin validate ./agent-plugin; rm -rf "$C"`. Expected: each prints `Validation passed` (`with warnings` is allowed only for the author email and the marketplace description).
  2. Run: `C=$(mktemp -d); CLAUDE_CONFIG_DIR=$C claude plugin marketplace add JetBrains/go-modern-guidelines && CLAUDE_CONFIG_DIR=$C claude plugin marketplace add "$PWD" && CLAUDE_CONFIG_DIR=$C claude plugin install tricorder@tricorder && CLAUDE_CONFIG_DIR=$C claude plugin list; rm -rf "$C"`. Expected: `tricorder@tricorder` and `modern-go-guidelines@goland-claude-marketplace` both `✔ enabled`.
  3. OpenCode, in a sandbox stripped by `env -i`:

     ```bash
     S=$(mktemp -d /mnt/scratch/oc-XXXX); mkdir -p "$S/home" "$S/proj"
     E="env -i PATH=/usr/local/bin:/usr/bin:/bin HOME=$S/home TERM=dumb XDG_CONFIG_HOME=$S/c XDG_DATA_HOME=$S/d XDG_CACHE_HOME=$S/k XDG_STATE_HOME=$S/s"
     $E opencode plugin add "git+file://$PWD#feat/agent-plugin"
     (cd "$S/proj" && $E opencode serve --port 47812 --hostname 127.0.0.1 > "$S/serve.log" 2>&1) & PID=$!
     trap 'kill $PID; rm -rf "$S"' EXIT
     for i in $(seq 1 60); do grep -q '^server password ' "$S/serve.log" 2>/dev/null && break; sleep 1; done
     PW=$(sed -n 's/^server password //p' "$S/serve.log")
     Q="http://127.0.0.1:47812/api/skill?location%5Bdirectory%5D=$S/proj"
     for i in $(seq 1 60); do
       R=$(curl -s -u "opencode:$PW" "$Q" | jq -c '[.data[].id] | map(select(. == "use-modern-go" or . == "tricorder-lint" or . == "go-standards")) | sort')
       [ "$R" = '["go-standards","tricorder-lint","use-modern-go"]' ] && break
       sleep 2
     done
     echo "$R"
     find "$S/k" -path '*node_modules/opencode-tricorder*' -type f | sed 's|.*opencode-tricorder/||' | sort
     ```

     Expected:
     - `["go-standards","tricorder-lint","use-modern-go"]`;
     - the file list is exactly `LICENSE`, `README.md`, `agent-plugin/server.ts`, `agent-plugin/use-modern-go.lock.json`, `package.json` and the files under `agent-plugin/skills/`. npm always packs `README*` and `LICENSE*`, whatever `files` says.
  4. Record all outputs in the task report.

### Task 7: Documentation and the final sweep
Kind: rewrite

**Files:**
- Modify:
  - `README.md`, `docs/skills.md`, `docs/usage.md`, `docs/development.md`, `docs/roadmap.md`, `docs/images/architecture.svg`;
  - `cmd/tricorder/doc.go` and root `doc.go`, only if either still names MCP or the image;
  - `internal/repo/plugin_test.go`.
- Test: `internal/repo/plugin_test.go` (`TestInstallStepsAddJetBrainsMarketplaceFirst`)

- [ ] **Step 1: Write `TestInstallStepsAddJetBrainsMarketplaceFirst`.** For each of `README.md`, `docs/skills.md` and `agent-plugin/skills/tricorder-lint/SKILL.md`, with `a := strings.Index(text, "marketplace add JetBrains/go-modern-guidelines")` and `b := strings.Index(text, "plugin install tricorder@tricorder")`, assert `a >= 0 && b >= 0 && a < b`. Assert `strings.Contains(text, "opencode plugin add 'github:jacaudi/tricorder#semver:^1.1.0'")`.
- [ ] **Step 2: Run it.**
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . go test ./internal/repo -run TestInstallStepsAddJetBrainsMarketplaceFirst -count=1`
  - Expected: FAIL for `README.md` and `docs/skills.md`.
- [ ] **Step 3: README, per design §5.9.**
  - **Features:** delete the MCP bullet, and add `**Agent plugin** — the tricorder-lint and go-standards skills for Claude Code and OpenCode, with JetBrains' use-modern-go installed as a prerequisite`, linking `docs/skills.md`.
  - **Install:** a section with both agents' steps.
  - **Compatibility:** replace the MCP bullet and the image/chart bullet with `the agent plugin's names: marketplace and plugin tricorder, OpenCode package opencode-tricorder, and the skills tricorder-lint and go-standards`. After the "major release" sentence, add the design §5.9 sentence verbatim (versions without a `v`).
  - **Image alt text** (`:78`): `tricorder's parts: the golangci-lint plugin and baseline config, tricorder module, and the agent plugin with its skills`.
- [ ] **Step 4: Docs.**
  - `docs/skills.md` becomes the agent-plugin page. It covers:
    - what each skill carries;
    - both installs;
    - how the OpenCode plugin installs use-modern-go (the lock file and the cache directory);
    - the one-copy rule;
    - regeneration: `task generate`, and the hand bump of `skillCommit`, followed by Task 6 Step 10.3's sandbox install check (design §5.7);
    - `TestSkillsAreValid`'s rules.
  - `docs/usage.md`: drop any remaining MCP text.
  - `docs/development.md`: the repo map shows `agent-plugin/` and `internal/rulesurl/`, and drops `internal/skills/`, `internal/skillserver/` and `chart/` (Task 2 already removed the `mcp-server.md` link).
  - `docs/roadmap.md`: one dated line, `2026-12-15: 1.1.0 replaced tricorder mcp, the image and the chart with the agent plugin`.
  - `docs/images/architecture.svg`: delete every element whose text mentions MCP, the image, GHCR or the chart. Add one box labelled `agent plugin (Claude Code, OpenCode)` beside the skills.
    - Run: `grep -ciE 'mcp|ghcr|helm|chart' docs/images/architecture.svg`. Expected: `0`.
    - Run: `grep -c 'agent plugin' docs/images/architecture.svg`. Expected: at least `1`.
    - Run: `sh /mnt/scratch/tricorder-ci/run.sh . yq -p xml '.' docs/images/architecture.svg > /dev/null`. Expected: exit 0 (well-formed XML).
- [ ] **Step 5: Final sweep.**
  - Run:

    ```bash
    git grep -nE 'skillserver|internal/skills|tricorder mcp|TRICORDER_MCP|skill://|ghcr\.io/jacaudi|charts/tricorder|chart/values|docs/standards/(go-standards|modern-go-guidelines|12-factor-go-mapping)\.md|blob/main/RULES\.md|use-modern-go/references|mggsync|skills:sync|hadolint|an MCP server' -- ':!docs/designs' ':!docs/plans' ':!docs/research' ':!CHANGELOG.md' ':!RULES.md' ':!scripts/commits'
    ```

  - Expected: no output. Fix every hit within this task's files. A hit in a Go, task or CI file is a defect of an earlier task: fix it here, with a `fix(<area>): …` commit of its own.
- [ ] **Step 6: Verify.** Run `git add -A` first.
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . task ci`. Expected: exit 0.
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . task repo:commits:check BASE=origin/main`. Expected: exit 0: every branch commit has a scoped subject and no extra changelog entries.
- [ ] **Step 7: Commit.** `git commit -m "docs(plugin): document the agent plugin and drop the MCP, image and chart docs" -m "Co-Authored-By: …"`.
