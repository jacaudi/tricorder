# tricorder agent plugin: implementation plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace `tricorder mcp`, its image and chart with one Claude Code + OpenCode agent plugin, and keep exactly one copy of RULES.md and the standards docs (inside the plugin).

**Architecture:** The plugin lives in `agent-plugin/` (skills plus two manifests). A root `.claude-plugin/marketplace.json` and a root `package.json` make the repo installable by both agents. The lint's finding URLs come from one leaf package, `internal/rulesurl`. Repo tests in `internal/repo` replace `internal/skillserver` as the skill validator.

**Tech Stack:** Go 1.26 module (toolchain go1.27.5), golangci-lint v2.15.0 module plugin, cobra, bun 1.4.5 (`bun test`), Claude Code plugin manifests, OpenCode V2 plugin API, release-please, Renovate, GitHub Actions.

**Spec:** docs/designs/2026-12-15-agent-plugin-design.md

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

**Run contract:** (owner, 2026-12-15)
- Integration: (b) push `feat/agent-plugin` and open a PR on github.com/jacaudi/tricorder with `gh`.
- PR: **draft**. Title: `feat(plugin): ship tricorder as a Claude Code and OpenCode plugin, replacing tricorder mcp, the image and the chart`. Body: the design's §1 objective plus the handoff summary without security lines (keep only the `security:` counts). No reviewers.
- Base branch: `main`. Remote: `git@github.com:jacaudi/tricorder.git`, forge GitHub (`gh`), owned by the user.
- Direct push to `main`: never.
- Branch: `feat/agent-plugin`. Worktree: `/home/agent/projects/github/tricorder/.worktrees/feat/agent-plugin`.
- Test command: `task ci`.
- Environment: a **Podman container**, through `sh /mnt/scratch/tricorder-ci/run.sh <worktree> [command…]` (default command `task ci`). One heavy job at a time.
- New dependencies: only with a present requirement, pinned, named in the report.
- Boundaries: 8 h wall clock; dispatch cap `6 × tasks + 12`; 2 h without a finished task.
- Worktree after finishing: kept (integration is a PR).
- Builders: `sr-go-engineer`, with TDD, the use-modern-go skill and ponytail at level ULTRA. Reviewers: `sr-eng-review`.
- Commits: signed, every subject `type(scope): subject` with a non-blank scope, and a `Co-Authored-By:` trailer.

## Global Constraints

- Release **v1.1.0**. The module path stays `github.com/jacaudi/tricorder`. No `!` and no `BREAKING CHANGE` in any commit.
- Every commit subject is `type(scope): subject` with a non-blank scope (`scripts/commits/check.ts`).
- No analyzer behavior or rule changes. Analyzers change only `URL:` (Task 6).
- RULES.md changes are limited to:
  - the intro's location links (Task 6);
  - the Enforced-by and Phase cells of GS-106 to GS-110 and GS-113 (Task 2).
- Dated records are never edited: `docs/designs/*` (except the open-items record in Task 1), `docs/plans/*`, `docs/research/*`, `CHANGELOG.md`.
- One copy: no maintained file may exist twice. Only the generated views `references/rules/*.md` and `references/sections/*.md` may repeat text.
- Links from any file under `agent-plugin/skills/<skill>/` to outside that skill are absolute `https://github.com/jacaudi/tricorder/blob/main/<path>` URLs. Links inside the same skill are relative to the linking file.
- Every Go, bun and task command runs through `sh /mnt/scratch/tricorder-ci/run.sh <worktree> <command…>`. Never two at once.
- Regenerate derived files with `go test ./internal/repo -run '<Test>' -update` (or `go test ./internal/modcheck -update` for the golden SARIF), never by hand.
- JetBrains' go-modern-guidelines CLI pin is `v0.1.1`.
- The Claude Code dependency entry is exactly `{"name": "modern-go-guidelines", "marketplace": "goland-claude-marketplace"}`.

## Review Focus

1. **Claude Code install without JetBrains' marketplace added.** tricorder installs and then fails to load, so every install text must add JetBrains' marketplace first. Pinned by `TestInstallStepsAddJetBrainsMarketplaceFirst` (Task 8).
2. **OpenCode with no use-modern-go skill.** The user must get the exact fix command, never a half-loaded plugin. Pinned by `server.test.ts` case 3 (Task 7).
3. **A finding URL from a v1.0.0 binary** (`…/blob/main/RULES.md#tr-x`) must land on the root stub, which links the new file. Pinned by `TestRootRulesStubPointsAtTheRules` (Task 6).
4. **A skill reference file that links outside its skill.** The link is dead in an installed plugin, which holds only `agent-plugin/`. Pinned by `TestSkillsAreValid` containment (Task 5).
5. **A release bump that leaves a manifest version behind.** Pinned by `TestPluginManifests` (Task 7), which checks the versions and `extra-files`.

---

### Task 1: Verify the OpenCode open items

Settles design §5.3 open items 1–5 before any OpenCode code is written. No repo code changes.

**Files:**
- Create: `docs/designs/2026-12-15-agent-plugin-opencode-findings.md`

- [ ] **Step 1: Build a throwaway plugin and repo in the scratchpad.** Use `$S=/tmp/claude-1000/-home-agent-projects-github-tricorder/<session>/scratchpad/oc` or `/mnt/scratch/oc-verify`. Set `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_CACHE_HOME` and `XDG_STATE_HOME` under `$S/xdg`.
  - The repo has a root `package.json` shaped like design §5.3 (`files`, `exports` to `agent-plugin/server.ts`, `packageManager: "bun@1.4.5"`, no dependencies).
  - It has one skill `agent-plugin/skills/probe/SKILL.md`.
  - Its `server.ts` writes `JSON.stringify(await ctx.skill.list())` and a timestamp to `$S/probe.json` inside `setup`, then registers `probe` with `ctx.skill.transform`. Inside the transform it records `editor.get("use-modern-go")` to `$S/probe-transform.json`.
  - Commit it, and tag the commit `v1.1.0` in the scratch repo only.
- [ ] **Step 2: Item 3, the plain export.** Run `opencode plugin add "git+file://$S/repo#main"`, then `opencode plugin list`. Record whether a plain `export default { id, setup }` loads. If not, retry with `@opencode/plugin`'s `Plugin.define`, using the newest registry version that loads in OpenCode 2.4.2, and record that version.
- [ ] **Step 3: Item 1, discovered skills in `setup`.** Place a dummy `use-modern-go/SKILL.md` in `$S/xdg/config/opencode/skills/`. Start the server once (`opencode serve --port 0` for ~10 s, or `opencode run "hi"` with any configured model). Read `probe.json` and `probe-transform.json`, and record whether `setup` and the transform each see `use-modern-go`.
- [ ] **Step 4: Item 4, a thrown error.** Make `setup` throw `"probe: missing prerequisite"`. Record where that text appears: `opencode plugin list`, `~/.local/share/opencode/log/*` under `$S/xdg`, or the TUI.
- [ ] **Step 5: Item 2, where `npx skills add` installs.** With `HOME=$S/home`, run `npx skills add JetBrains/go-modern-guidelines --skill use-modern-go -g`. Record the directory it writes, and whether step 3's server discovers it.
- [ ] **Step 6: Item 5, the semver range.** Run `opencode plugin add "git+file://$S/repo#semver:^1.1.0"`. Record whether it resolves to the `v1.1.0` tag.
- [ ] **Step 7: Write the findings file.** One section per item, each with: the command, the observed output (verbatim, trimmed), and the decision. The decision is either "design default holds" or "fallback N applies", using the fallback text from design §5.3. Tasks 7 and 8 read this file.
- [ ] **Step 8: Commit.** `git add docs/designs/2026-12-15-agent-plugin-opencode-findings.md && git commit -m "docs(design): record the OpenCode plugin verification results"`. Then delete `$S`.

### Task 2: Remove the deployment (image, chart, their CI and tasks)
Kind: rewrite

**Files:**
- Delete: `Dockerfile`, `.dockerignore`, `.hadolint.yaml`, `chart/`, `.github/workflows/ci-build.yml`, `.github/workflows/ci-chart.yml`, `.github/workflows/ci-smoke.yml`, `.github/workflows/release-republish.yml`, `docs/deployment.md`, `docs/examples/helm-values.yaml`, `docs/examples/flux.yaml`
- Modify:
  - `.github/workflows/ci.yaml`
  - `.github/zizmor.yml`
  - `.github/actions/setup/action.yml`
  - `.github/renovate.json`
  - `.github/release-please-config.json`
  - `taskfile.yml`
  - `.taskfiles/repo.yml`
  - `.taskfiles/tricorder.yml`
  - `internal/repo/pins_test.go`
  - `RULES.md` (rows GS-106, GS-107, GS-108, GS-109, GS-110 and GS-113: cells only)
  - `README.md` and `docs/*.md` (links to the deleted files only)
- Test: `internal/repo/pins_test.go`

**Interfaces:** Produces a repo where `task ci` needs no hadolint, helm or Docker.

- [ ] **Step 1: Update the failing tests first.**
  - In `pins_test.go`, delete `TestChartVersionFollowsRelease`. Delete the image and chart entries of `tricorderPinREs` (the `ghcr.io/jacaudi/tricorder:v` and `oci://ghcr.io/jacaudi/charts/tricorder` patterns) and the `docs/examples/flux.yaml` entry of `filePinREs`. Drop `docs/deployment.md` from the repo path list (today `:370`).
  - Delete the `TestRenovate*` cases that name a removed rule, including the hadolint entry (`:717`).
  - Add `TestNoImageOrChartLeft`: `for _, p := range []string{"Dockerfile", "chart", ".github/workflows/ci-build.yml", ".github/workflows/ci-chart.yml", ".github/workflows/ci-smoke.yml", ".github/workflows/release-republish.yml"} { if _, err := os.Stat(repoPath(t, p)); !errors.Is(err, fs.ErrNotExist) { t.Errorf("%s still exists", p) } }`.
- [ ] **Step 2: Run it to see it fail.** Run: `sh /mnt/scratch/tricorder-ci/run.sh . go test ./internal/repo -run 'TestNoImageOrChartLeft' -count=1`. Expected: FAIL, naming each existing path.
- [ ] **Step 3: Delete the files** listed above with `git rm -r`.
- [ ] **Step 4: Reshape `ci.yaml`.**
  - Jobs left: `commits`, `test`, `release` (`needs: [test]`, keeping its `if`) and aggregate `ci` (`needs: [commits, test]`).
  - Delete `context`, `build`, `smoke`, `release-image`, `release-smoke` and `release-chart`, plus the "Reject a skipped image build" step.
  - The "Assert required stages" step checks only `needs.commits` and `needs.test`. Remove `pull-requests: read` from `ci` if nothing left uses it.
- [ ] **Step 5: CI side files.**
  - `.github/zizmor.yml`: drop the `release-republish.yml` ignore.
  - `.github/actions/setup/action.yml`: delete the hadolint step (lines 144-162) and the hadolint words in the comment at line 23.
- [ ] **Step 6: Renovate.**
  - Delete the packageRule whose `matchDepNames` lists `docker/build-push-action`.
  - Delete the `helm/helm` rule, the `matchManagers: ["dockerfile"]` rule and the docker `golang` rule.
  - Delete `github>jacaudi/renovate-config:helm` from `extends`.
  - Keep the Go `golang`/`go` toolchain rule (it names `golangci/golangci-lint`).
- [ ] **Step 7: release-please.** Drop `chart/Chart.yaml`, `docs/deployment.md` and `docs/examples/flux.yaml` from `extra-files`.
- [ ] **Step 8: Tasks.**
  - Delete root `smoke`.
  - Delete `repo:docker`, `repo:chart:deps` and `repo:helm`, and their lines in `repo:ci`.
  - Delete `tricorder:examples:check` and `- task: examples:check` in `taskfile.yml` `ci`.
- [ ] **Step 9: RULES.md rows.**
  - In GS-106, GS-107, GS-108, GS-109 and GS-110, set "Enforced by" to `— (go-standards §9.5 text; a service repo's own ci-build.yml)` and "Phase" to `—`.
  - In GS-113, set "Enforced by" to `— (go-standards §9.5 text; a service repo's own renovate.json)` and "Phase" to `—`.
  - Change no other cell.
- [ ] **Step 10: Fix links to deleted files.** Find them with `git grep -nE 'deployment\.md|helm-values|flux\.yaml|chart/values|ci-build\.yml|ci-chart\.yml|ci-smoke\.yml'`, excluding dated records and `CHANGELOG.md`. Remove or reword each sentence. README feature bullets for the image and chart go now; Task 8 rewrites the rest.
- [ ] **Step 11: Verify.**
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . task ci`. Expected: exit 0, or only failures listed in `baseline-failures:`.
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . actionlint`. Expected: no output.
- [ ] **Step 12: Commit.** `refactor(deploy): remove the container image, the Helm chart and their CI`.

### Task 3: Retire `tricorder mcp` and the skill server
Kind: rewrite

**Files:**
- Delete: `cmd/tricorder/mcp.go`, `cmd/tricorder/serve.go`, `cmd/tricorder/serve_test.go`, `internal/skillserver/`, `internal/skills/skills.go`, `internal/skills/doc.go`, `internal/repo/examples_test.go`, `docs/examples/mcp.json`, `docs/mcp-server.md`
- Create:
  - `internal/repo/skillspec_test.go`: the spec checks ported from `internal/skillserver/{catalog,frontmatter}.go`;
  - `internal/gen/mgg/doc.go`: gains the `//go:generate` line, unchanged from `internal/skills/skills.go:15` except its paths, which become relative to `internal/gen/mgg` (`go run . ../../skills/use-modern-go ../../../docs/standards/modern-go-guidelines.md`).
- Modify:
  - `cmd/tricorder/main.go`, `cmd/tricorder/main_test.go`, `cmd/tricorder/config.go`, `cmd/tricorder/config_test.go`, `cmd/tricorder/doc.go`;
  - root `doc.go`, `go.mod`, `go.sum`;
  - `internal/repo/skills_test.go`, `internal/repo/pins_test.go`;
  - `docs/examples/config.yaml`, `docs/usage.md`;
  - `README.md` and `docs/*.md` (links to `docs/mcp-server.md` only).
- Test: `cmd/tricorder/main_test.go`, `internal/repo/skillspec_test.go`

**Interfaces:**
- Produces `func validateSkill(fsys fs.FS, dir string) error` in `internal/repo/skillspec_test.go`. It checks one skill directory against the Agent Skills spec:
  - frontmatter parses (the ported `parseFrontmatter`);
  - `name == dir` and matches `^[a-z0-9]+(?:-[a-z0-9]+)*$` with length ≤ 64;
  - `description` is 1–1024 runes after trimming;
  - `compatibility`, if present, is 1–500 runes;
  - `license == "MIT"`, except for any skill whose directory has a `LICENSE` file of its own (use-modern-go, until Task 4 deletes it).
- `TestSkillsAreValid` calls `validateSkill` for every directory under `skillsDir`. Task 5 adds the every-`.md` containment check.

- [ ] **Step 1: Port the parser tests.** Move `TestParseFrontmatter*` from `internal/skillserver/frontmatter_test.go` into `internal/repo/skillspec_test.go` unchanged.
- [ ] **Step 2: Add `TestValidateSkill`.** Table cases on `fstest.MapFS`, each with its expected error substring:
  - `name` ≠ dir → `must equal its directory`;
  - `Bad_Name` → `not a valid skill name`;
  - empty description → `description must be 1 to 1024`;
  - 1025-rune description → same;
  - 501-rune `compatibility` → `compatibility must be 1 to 500`;
  - `license: Apache-2.0` → `license must be MIT`;
  - a valid skill → `nil`.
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
- [ ] **Step 4: Run them to see them fail.** Run: `sh /mnt/scratch/tricorder-ci/run.sh . go test ./cmd/tricorder ./internal/repo -run 'TestRootHasOnlyModuleAndVersion|TestValidateSkill|TestParseFrontmatter' -count=1`. Expected: FAIL (`validateSkill` undefined; `mcp` listed).
- [ ] **Step 5: Implement `validateSkill` and the ported parser** in `skillspec_test.go`, from `catalog.go` `addSkill` and `frontmatter.go`. Drop the MCP-only parts: `skill://` URIs, digests, `checkLimits`, `mimeType`, `checkFileURI`.
- [ ] **Step 6: Rewrite `TestSkillsAreValid`** to call `validateSkill` for each skill directory. Delete `TestSkillsFSHoldsEveryFile`, the `internal/skills` and `internal/skillserver` imports, and `internal/repo/examples_test.go`.
- [ ] **Step 7: Delete the CLI parts.**
  - Delete `mcp.go`, `serve.go` and `serve_test.go`.
  - In `main.go`, `newRootCmd` registers only `newModuleCmd()` and `newVersionCmd()`, and `Short`/`Long` drop MCP. `reportError` loses its `httpError`/`eventHandler`/`transportHTTP` branch, and `jsonModeError` stays if `module` uses it.
  - In `config.go`, drop `mcpConfig`, `addrEnv`, `parseAddr` and every `mcp.*` key and `TRICORDER_MCP_*` env; keep `moduleConfig` and `loadConfig`.
  - In `config_test.go`, drop the MCP cases and keep every `module.*` case unchanged.
- [ ] **Step 8: `main_test.go`.**
  - Drop the go-sdk import and the MCP session tests (they start at lines 222, 288, 333, 348, 364, 387, 478).
  - In the four generic tests (lines 70, 104, 130, 431), drop only the MCP rows (79, 83, 440).
  - Drop the `automemlimit`/`goleak` uses that served only those tests.
- [ ] **Step 9: Delete** `internal/skillserver/`, `internal/skills/skills.go` and `internal/skills/doc.go`, after creating `internal/gen/mgg/doc.go`'s `//go:generate` line. Run `go mod tidy`.
- [ ] **Step 10: Docs and pins.**
  - Delete `docs/mcp-server.md` and `docs/examples/mcp.json`.
  - Drop the `mcp:` section of `docs/examples/config.yaml` and the `mcp.*` rows of `docs/usage.md`.
  - In `pins_test.go`, drop `docs/mcp-server.md` from the repo path list and any go-sdk pin.
  - Repoint or remove every link to `docs/mcp-server.md`, found with `git grep -n 'mcp-server\.md'` (excluding dated records and `CHANGELOG.md`).
- [ ] **Step 11: Verify.**
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . sh -c 'go generate ./... && git status --porcelain'`. Expected: no output.
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . task ci`. Expected: exit 0.
  - Run: `grep -c modelcontextprotocol go.mod`. Expected: `0`.
- [ ] **Step 12: Commit.** `refactor(mcp): remove tricorder mcp and the skill server`.

### Task 4: Stop vendoring use-modern-go
Kind: rewrite

**Files:**
- Delete: `internal/skills/use-modern-go/` (everything except `LICENSE`), `internal/gen/mggsync/`
- Move: `internal/skills/use-modern-go/LICENSE` → `internal/skills/go-standards/references/LICENSE-go-modern-guidelines`
- Modify:
  - `internal/gen/mgg/main.go`, `internal/gen/mgg/main_test.go`, `internal/gen/mgg/doc.go`;
  - `.taskfiles/tricorder.yml`, `.gitattributes`, `.github/renovate.json`;
  - `internal/repo/skills_test.go`, `internal/repo/pins_test.go`;
  - `docs/standards/modern-go-guidelines.md`, `internal/skills/go-standards/SKILL.md`.
- Test: `internal/gen/mgg/main_test.go`, `internal/repo/pins_test.go`

**Interfaces:**
- In `mgg`:
  - `const cliVersion = "v0.1.1"`, with the line above it `// renovate: datasource=github-tags depName=JetBrains/go-modern-guidelines`;
  - `func goRunArgs(version string, args ...string) []string`, which returns `["run", "github.com/JetBrains/go-modern-guidelines@" + version, args...]`;
  - `func goRun(ctx context.Context, version string) cli` runs `go` with `goRunArgs`;
  - `func generate(run cli, standards string) error`, whose `skill` parameter is removed.
- `type cli` is unchanged.
- Usage: `mgg <modern-go-guidelines.md>`.

- [ ] **Step 1: Write the tests.**
  - `TestGoRunArgs`: `goRunArgs("v0.1.1", "list", "--go-version", "1.27")` equals `[]string{"run", "github.com/JetBrains/go-modern-guidelines@v0.1.1", "list", "--go-version", "1.27"}`.
  - Change `TestGenerateWritesTheReferencesAndTheStandardsBlock` (rename it `TestGenerateWritesTheStandardsBlock`) to call `generate(fake.run, doc)`. It asserts that only the standards block changes and that no `references/` directory is created.
  - The fake's `--version` output is `cliVersion`, and a mismatch still errors (keep that `TestGenerateRejects` case).
  - Delete `TestGenerateNeedsTheSkillsVersionFile` and `TestWrapperRunsTheSkillsScript`.
- [ ] **Step 2: Run them to see them fail.** Run: `sh /mnt/scratch/tricorder-ci/run.sh . go test ./internal/gen/mgg -count=1`. Expected: FAIL (`goRunArgs` undefined; wrong `generate` arity).
- [ ] **Step 3: Implement.**
  - Replace `wrapper` with `goRun`, and `run()`'s argument handling with the one-path usage.
  - Delete `writeReferences` and the `scripts/VERSION` read.
  - `writeStandards`'s provenance line no longer names `references/`. It says: "Generated by tricorder's `internal/gen/mgg` from JetBrains' go-modern-guidelines CLI `<cliVersion>`; the use-modern-go skill (JetBrains' Modern Go Guidelines plugin) runs the same CLI."
  - `doc.go`'s `//go:generate` becomes `go run . ../../../docs/standards/modern-go-guidelines.md`. Task 5 repoints it.
- [ ] **Step 4: Delete the vendored copy.**
  - `git mv` the LICENSE first, then `git rm -r internal/skills/use-modern-go internal/gen/mggsync`.
  - Delete `TestVerbatimFilesMatchProvenance` and `provenanceLine` from `skills_test.go`.
  - Delete the `tricorder:skills:sync` task.
  - Drop `internal/skills/use-modern-go` from `generate:check`'s `git diff`/untracked paths, leaving `docs/standards/modern-go-guidelines.md`.
  - Add the `tricorder:generate` task (`desc: Regenerate generated files (go generate ./...)`, `cmds: [go generate ./...]`).
  - Drop `.gitattributes`'s `internal/skills/** -text` rule and its comment.
- [ ] **Step 5: Texts that pointed at the vendored `references/`.**
  - Rewrite `docs/standards/modern-go-guidelines.md:4` and its licence line, which links `../../internal/skills/go-standards/references/LICENSE-go-modern-guidelines` until Task 5 moves both files.
  - Rewrite go-standards `SKILL.md`'s "Companions" text to name the use-modern-go skill as the source of the guidelines.
- [ ] **Step 6: Renovate.**
  - Add a `customManagers` entry: `customType: regex`, `managerFilePatterns: ["/^internal/gen/mgg/main\\.go$/"]`, and a `matchStrings` entry matching `// renovate: datasource=(?<datasource>\S+) depName=(?<depName>\S+)\n\s*const cliVersion = "(?<currentValue>[^"]+)"`.
  - Add a packageRule `matchDepNames: ["JetBrains/go-modern-guidelines"]` with `semanticCommitType: "deps"`.
  - Add a `TestRenovateTypesCIOnlyUpdates`-style case asserting the type `deps` for that dependency, or extend `renovateApply`'s model if the rule's keys need it.
- [ ] **Step 7: Verify.**
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . sh -c 'go generate ./... && git status --porcelain'`. Expected: no output (the CLI output is unchanged at v0.1.1).
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . task ci`. Expected: exit 0.
- [ ] **Step 8: Commit.** `refactor(mgg): run JetBrains' CLI directly and stop vendoring use-modern-go`.

### Task 5: Move the skills and the standards into `agent-plugin/` (one copy)
Kind: rewrite

**Files:**
- Move:
  - `internal/skills/tricorder-lint/` → `agent-plugin/skills/tricorder-lint/`;
  - `internal/skills/go-standards/` → `agent-plugin/skills/go-standards/`;
  - `docs/standards/{go-standards,modern-go-guidelines,12-factor-go-mapping}.md` → `agent-plugin/skills/go-standards/references/`, overwriting the copies (`git rm` the copy, then `git mv` the source).
- Modify:
  - `internal/repo/skills_test.go`, `internal/repo/docs_test.go`, `internal/repo/pins_test.go`;
  - `internal/gen/mgg/doc.go`, `.taskfiles/tricorder.yml`, `.taskfiles/go.yml`, `.github/release-please-config.json`;
  - `README.md`, `RULES.md` (intro lines 7–9 only), `config/golangci.yml:1`;
  - `docs/development.md`, `docs/roadmap.md`, `docs/proposed/standards-moved.md`, `docs/skills.md`.
- Test: `internal/repo/skills_test.go`

**Interfaces:**
- `const skillsDir = "agent-plugin/skills"`.
- `standardsDoc = "agent-plugin/skills/go-standards/references/go-standards.md"`.
- `skillReferences` holds only `{"RULES.md", "agent-plugin/skills/tricorder-lint/references/RULES.md"}` until Task 6 deletes it.
- `skillSplits` points at the new dirs.
- `func checkContained(skill, name string, l relativeLink) string` returns `""` when link `l` of file `name` stays inside `skill`, else a message.

- [ ] **Step 1: Write the tests.**
  - `TestCheckContained` cases (skill `agent-plugin/skills/go-standards`):
    - `references/go-standards.md` → `modern-go-guidelines.md`: `""`;
    - `references/go-standards.md` → `sections/8.md`: `""`;
    - `references/go-standards.md` → `../../tricorder-lint/references/RULES.md`: contains `leaves the skill`;
    - `SKILL.md` → `<a href="../../x">` (through `relativeLinks`): contains `leaves the skill`.
  - In `skills_test.go`, extend `TestSkillsAreValid` to run `checkContained` on every `relativeLinks` result of every `*.md` under each skill.
  - Add a `TestMarkdownLinksResolve` case for an absolute `https://github.com/jacaudi/tricorder/blob/main/README.md#tricorder` link (resolves) and `…/blob/main/nope.md` (fails).
- [ ] **Step 2: Run them to see them fail.** Run: `sh /mnt/scratch/tricorder-ci/run.sh . go test ./internal/repo -run 'TestCheckContained|TestSkillsAreValid|TestMarkdownLinksResolve' -count=1`. Expected: FAIL.
- [ ] **Step 3: Move the files** with `git mv`, as listed above. Strip each moved standards doc's trailing `[← Back to README](…)` line.
- [ ] **Step 4: Test code.**
  - Update `skillsDir`, `standardsDoc`, `skillReferences` and `skillSplits`.
  - Delete the three standards pairs and `withoutBackLink` plus `TestWithoutBackLink`, once only RULES.md remains a copy. RULES.md has no back link, so its copy check needs none.
  - In `TestMarkdownLinksResolve`, delete the skill-root special case. Resolve `https://github.com/jacaudi/tricorder/blob/main/<path>[#anchor]` URLs as repo paths through `checkLink`. Skip `docs/designs/` and `docs/plans/`, as `docs/research/sources/` is skipped.
  - Implement `checkContained`.
- [ ] **Step 5: Links in the moved files.**
  - Inside the skill (`go-standards.md` → `modern-go-guidelines.md` and similar), keep them relative, written from the file's own directory.
  - To outside the skill (for example `docs/standards/snippets/…`, `../../RULES.md`, `blob/main/RULES.md`), make them absolute `https://github.com/jacaudi/tricorder/blob/main/<path>` URLs. Links to RULES.md use the root path until Task 6.
  - The licence line becomes `[LICENSE-go-modern-guidelines](LICENSE-go-modern-guidelines)`.
- [ ] **Step 6: Repoint the rest of the repo.**
  - `mgg/doc.go`'s `//go:generate` uses `../../../agent-plugin/skills/go-standards/references/modern-go-guidelines.md`, and `generate:check`'s paths match.
  - `.taskfiles/go.yml`'s excludes for `internal/skills/**` are dropped.
  - `release-please-config.json` repaths both `SKILL.md` entries, and `TestSkillVersionsFollowRelease`'s path uses `skillsDir`.
  - `internal/repo/docs_test.go` uses the new `standardsDoc`.
  - `README.md` (standards links, and the "Rules and standards" row at `:86`), `RULES.md` lines 7–9 (absolute URLs to the new paths), `config/golangci.yml:1`, `docs/development.md`, `docs/roadmap.md`'s "canonical in docs/standards" note, `docs/proposed/standards-moved.md` and `docs/skills.md`.
- [ ] **Step 7: Regenerate the views.** Run: `sh /mnt/scratch/tricorder-ci/run.sh . go test ./internal/repo -run TestSkillReferencesAreCurrent -update -count=1`. Expected: `ok`. `git status` shows only the expected `sections/`/`rules/` changes, or none.
- [ ] **Step 8: Verify.**
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . task ci`. Expected: exit 0.
  - Run: `ls docs/standards`. Expected: `snippets`.
- [ ] **Step 9: Commit.** `refactor(skills): move the skills and the standards into agent-plugin, one copy`.

### Task 6: One RULES.md and one finding URL
Kind: rewrite

**Files:**
- Create: `internal/rulesurl/doc.go`, `internal/rulesurl/rulesurl.go`, `internal/rulesurl/rulesurl_test.go`, root `RULES.md` (the stub, after the move)
- Move: `RULES.md` → `agent-plugin/skills/tricorder-lint/references/RULES.md` (`git rm` the copy first)
- Modify:
  - every `internal/analyzers/*/*.go` that sets `URL:` (101 files);
  - `internal/modcheck/sarif.go:88`, `internal/modcheck/write_test.go:285`, `internal/modcheck/testdata/golden/output.sarif`;
  - `internal/repo/generated_test.go:23` (`rulesPath`), `internal/repo/tricorder_test.go:34,39`, `internal/repo/skills_test.go`;
  - `e2e/e2e_test.go:380`;
  - the moved `RULES.md` (13 intro links);
  - `README.md`, `docs/usage.md`, and every other non-dated `*.md` linking `RULES.md`;
  - `agent-plugin/skills/go-standards/references/go-standards.md:9`.
- Test: `internal/rulesurl/rulesurl_test.go`, `internal/repo/tricorder_test.go`, `internal/repo/rulesstub_test.go` (new)

**Interfaces:** Produces package `rulesurl`, standard library only:
- `const Base = "https://github.com/jacaudi/tricorder/blob/main/agent-plugin/skills/tricorder-lint/references/RULES.md"`;
- `func TR(name string) string`;
- `func TM(name string) string`.

- [ ] **Step 1: Write the tests.**
  - `TestTRAndTM`: `TR("ctxname") == Base + "#tr-ctxname"` and `TM("singleimpl") == Base + "#tm-singleimpl"`.
  - `TestRulesURLBase` (internal/repo): `rulesurl.Base == "https://github.com/jacaudi/tricorder/blob/main/" + rulesPath`.
  - `TestAnalyzerURLsHaveRulesAnchors` asserts `a.URL == rulesurl.TR(a.Name)` and reads `rulesPath`.
  - `write_test.go:285` expects `rulesurl.TM("demo")`.
  - New `internal/repo/rulesstub_test.go`:
    - `TestRootRulesStubPointsAtTheRules`: the root `RULES.md` is ≤ 5 lines, contains `](agent-plugin/skills/tricorder-lint/references/RULES.md)`, and has no `<a id=`;
    - `TestNothingLinksToRulesStub`: over `git ls-files '*.md'`, skipping `docs/designs/`, `docs/plans/`, `docs/research/`, `CHANGELOG.md` and the stub itself, no relative link resolves to `RULES.md`, and no text contains `"https://github.com/jacaudi/tricorder/" + "blob/main/RULES.md"` (built from two parts).
- [ ] **Step 2: Run them to see them fail.** Run: `sh /mnt/scratch/tricorder-ci/run.sh . go test ./internal/rulesurl ./internal/repo ./internal/modcheck -count=1`. Expected: FAIL (package missing; URLs differ).
- [ ] **Step 3: Implement `rulesurl`** with a package doc in `doc.go`.
- [ ] **Step 4: Move RULES.md.**
  - `git rm` the skill copy, `git mv RULES.md agent-plugin/skills/tricorder-lint/references/RULES.md`, and write the root stub: `# tricorder rules`, a blank line, then `The rules moved to [agent-plugin/skills/tricorder-lint/references/RULES.md](agent-plugin/skills/tricorder-lint/references/RULES.md).`
  - Set `rulesPath` to the new path, and `e2e_test.go:380` to read `rulesPath`'s value.
  - Delete `skillReferences`, now empty, and its loop in `TestSkillReferencesAreCurrent`. `skillSplits`'s rules source becomes the new path.
- [ ] **Step 5: Point everything at `rulesurl`.**
  - Every analyzer: `URL: rulesurl.TR("<its Name>")`, with the import added.
  - `sarif.go`: `HelpURI: rulesurl.TM(r.Name)`. Its `repoURL` constant stays for `InformationURI`.
  - Regenerate the golden: `sh /mnt/scratch/tricorder-ci/run.sh . go test ./internal/modcheck -update -count=1`.
- [ ] **Step 6: Links.**
  - The moved RULES.md's 13 intro links (three standards, nine designs, `docs/research/`) become absolute `blob/main` URLs.
  - Its links to the go-standards skill files become absolute too, since they cross skills.
  - `go-standards.md:9`'s two absolute RULES.md URLs get the new path.
  - Repoint every non-dated `*.md` link to the root RULES.md, following `TestNothingLinksToRulesStub`'s output.
- [ ] **Step 7: Verify.**
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . task ci`. Expected: exit 0. This includes e2e `TestUpstreamStatusMatchesEvidence` ("checked 124 UP rows").
  - Run: `git grep -c 'blob/main/RULES.md' -- internal`. Expected: no output.
- [ ] **Step 8: Commit.** `refactor(rules): keep RULES.md once, in the plugin, behind one finding URL`.

### Task 7: The agent plugin (manifests, OpenCode server, prerequisite)
Kind: rewrite

Read `docs/designs/2026-12-15-agent-plugin-opencode-findings.md` (Task 1) first. Where it says a fallback applies, use the fallback's form everywhere below.

**Files:**
- Create: `.claude-plugin/marketplace.json`, `agent-plugin/.claude-plugin/plugin.json`, root `package.json`, `agent-plugin/server.ts`, `agent-plugin/server.test.ts`, `internal/repo/plugin_test.go`
- Modify:
  - `.github/actions/setup/detect.sh:39-42`;
  - `.taskfiles/repo.yml` (`plugin:test`, plus its line in `repo:ci`);
  - `.github/release-please-config.json`, `.github/renovate.json`;
  - `internal/repo/pins_test.go`;
  - `agent-plugin/skills/{tricorder-lint,go-standards}/SKILL.md`.
- Test: `agent-plugin/server.test.ts`, `internal/repo/plugin_test.go`

**Interfaces:**
- `server.ts` exports `makePlugin(): { id: "tricorder"; setup(ctx): Promise<void> }` and `default makePlugin()` (or `Plugin.define(makePlugin())`, per Task 1 item 3).
- It also exports `const PREREQ_MESSAGE` with the exact design §5.3 text: `tricorder needs JetBrains' use-modern-go skill. Install it with: npx skills add JetBrains/go-modern-guidelines --skill use-modern-go -g, then restart OpenCode.` If Task 1 item 2 changed the command, use that form.

- [ ] **Step 1: Write `internal/repo/plugin_test.go` `TestPluginManifests`.** It asserts every bullet of design §5.6 "TestPluginManifests":
  - the marketplace: one plugin, `name: tricorder`, `source: ./agent-plugin`, no `description`, and `allowCrossMarketplaceDependenciesOn` holding `goland-claude-marketplace`;
  - `plugin.json` `dependencies` equal to the Global Constraints entry;
  - `package.json`'s `exports["."]`, `files`, `packageManager` (equal to `scripts/commits/package.json`'s) and no `go-modern-guidelines` dependency;
  - the four versions equal to the release, all four files in `extra-files` (`json` with `jsonpath: "$.version"` for the two JSON files), and exactly one marker per `SKILL.md`.

  Delete `TestSkillVersionsFollowRelease`.
- [ ] **Step 2: Write `server.test.ts`** with `bun:test`. Each case calls `makePlugin()` against a fake `ctx` whose `skill.transform(cb)` keeps `cb` and replays it on a fake editor (`get/add/list`) twice:
  1. With `use-modern-go` pre-registered, `tricorder-lint` and `go-standards` are added with absolute `path` ending `/SKILL.md` and `content` not starting with `---`.
  2. With a pre-registered `go-standards`, it isn't replaced (same object).
  3. Without `use-modern-go`: the design default rejects `setup` with `PREREQ_MESSAGE`. Under the item-1 fallback, no tricorder skill is added and `console.error` is called once with `PREREQ_MESSAGE` across both replays.
  4. With `use-modern-go`: no `console.error` and no throw.
- [ ] **Step 3: Run them to see them fail.**
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . go test ./internal/repo -run TestPluginManifests -count=1`. Expected: FAIL.
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . bun test agent-plugin`. Expected: FAIL (module missing).
- [ ] **Step 4: Write the manifests.**
  - Use the design §5.2/§5.3 shapes. `plugin.json`: `description` "tricorder's Go lint and standards skills", `author {"name": "jacaudi"}`, `homepage`/`repository` `https://github.com/jacaudi/tricorder`, `license` MIT, `keywords` `["go", "golang", "lint", "golangci-lint", "standards"]`, and `version` equal to the release manifest's current value.
  - `package.json` takes the same `version`.
  - Add both to `extra-files` as `{"type": "json", "path": "…", "jsonpath": "$.version"}`.
- [ ] **Step 5: Implement `server.ts`** per design §5.3 steps 1–3. Use `Bun.YAML.parse` for the frontmatter, `import.meta.dir` for the skills directory, and the per-instance log-once flag.
- [ ] **Step 6: CI wiring.**
  - `detect.sh`: a `package.json` counts as bun's, not Node's, when a `bun.lock` sits beside it **or** `grep -q '"packageManager": *"bun@'` matches it.
  - `repo:plugin:test`: `cmds: [bun test agent-plugin]`, preceded by `bun install --frozen-lockfile` only if `bun.lock` exists at the root. Add it to `repo:ci`.
  - Renovate: add `{"matchDepNames": ["bun"], "groupName": "bun"}`. If Task 1 item 3 added `@opencode/plugin`, also add `{"matchDepNames": ["@opencode/plugin"], "semanticCommitType": "deps"}`, plus a `TestRenovateTypesCIOnlyUpdates` row for each.
  - Run: `sh /mnt/scratch/tricorder-ci/run.sh . bunx --yes renovate-config-validator@latest .github/renovate.json`. Expected: `Config validated successfully`. Record in the report which manager owns the root `packageManager` pin.
- [ ] **Step 7: SKILL.md texts.**
  - Both skills get a `## Prerequisite` section with the design §5.4 quote and a `compatibility:` line naming use-modern-go, at most 500 characters.
  - `tricorder-lint` gets `## Install the plugin`, with the Claude Code steps (JetBrains' marketplace first) and the OpenCode steps (`npx skills add …`, then `opencode plugin add 'github:jacaudi/tricorder#semver:^1.1.0'`, or Task 1's form). It drops every MCP mention.
- [ ] **Step 8: Install checks (no network push).**
  - Run: `claude plugin validate . && claude plugin validate ./agent-plugin`. Expected: `Validation passed` (warnings only for omitted optional fields).
  - With `CLAUDE_CONFIG_DIR` set to a scratch dir, run `claude plugin marketplace add JetBrains/go-modern-guidelines`, then `claude plugin marketplace add <worktree path>`, then `claude plugin install tricorder@tricorder`, then `claude plugin list`. Expected: `tricorder@tricorder` and `modern-go-guidelines@goland-claude-marketplace` both `✔ enabled`.
  - With scratch `XDG_*` dirs, run `opencode plugin add "git+file://<worktree>#feat/agent-plugin"`. Expected: the installed package holds only `package.json` and `agent-plugin/{server.ts,skills/…}`. Then check both the missing and the installed prerequisite behave as Task 1 recorded.
  - Delete the scratch dirs.
- [ ] **Step 9: Verify.** Run: `sh /mnt/scratch/tricorder-ci/run.sh . task ci`. Expected: exit 0, including `repo:plugin:test`.
- [ ] **Step 10: Commit.** `feat(plugin): add the Claude Code and OpenCode agent plugin`.

### Task 8: Documentation and the final sweep
Kind: rewrite

**Files:**
- Modify: `README.md`, `docs/skills.md`, `docs/usage.md`, `docs/development.md`, `docs/roadmap.md`, `docs/images/architecture.svg`, `cmd/tricorder/doc.go` (only if it still names MCP)
- Test: `internal/repo/plugin_test.go` (`TestInstallStepsAddJetBrainsMarketplaceFirst`)

- [ ] **Step 1: Write `TestInstallStepsAddJetBrainsMarketplaceFirst`.** In `README.md` and `agent-plugin/skills/tricorder-lint/SKILL.md`, the index of `marketplace add JetBrains/go-modern-guidelines` is ≥ 0 and less than the index of `plugin install tricorder@tricorder`. The index of `skills add JetBrains/go-modern-guidelines` is less than the index of `opencode plugin add`.
- [ ] **Step 2: Run it.** Run: `sh /mnt/scratch/tricorder-ci/run.sh . go test ./internal/repo -run TestInstallStepsAddJetBrainsMarketplaceFirst -count=1`. Expected: FAIL for `README.md`.
- [ ] **Step 3: README, per design §5.9.**
  - Features: drop the MCP bullet; add the Agent plugin bullet linking `docs/skills.md`.
  - Add an install section with both agents' steps.
  - Compatibility section: replace the MCP and image/chart bullets with the plugin-names bullet, and add the 1.1.0 sentence exactly as design §5.9 words it, with versions without `v`.
  - Rewrite the architecture image's alt text (`:78`) to describe the plugin.
- [ ] **Step 4: Docs.**
  - `docs/skills.md` becomes the agent-plugin page: what each skill carries, both installs, the one-copy rule, how the views and `modern-go-guidelines.md` are regenerated (`task tricorder:generate`, and the red-until-regenerated Renovate flow), and `TestSkillsAreValid`'s rules.
  - Update `docs/usage.md`, `docs/development.md` (repo map: `agent-plugin/`, `internal/rulesurl/`; no `internal/skills`, `internal/skillserver` or `chart/`) and `docs/roadmap.md` (a dated note that 1.1.0 replaced MCP with the plugin).
  - Edit `docs/images/architecture.svg` by hand: remove the MCP server, image and chart boxes, and add the agent plugin.
- [ ] **Step 5: Final sweep.** Run the design §7 grep from the worktree root:

  ```bash
  git grep -nE 'skillserver|internal/skills|tricorder mcp|TRICORDER_MCP|skill://|ghcr\.io/jacaudi|charts/tricorder|chart/values|docs/standards/(go-standards|modern-go-guidelines|12-factor-go-mapping)\.md|blob/main/RULES\.md|use-modern-go/references|run-tool\.sh|mggsync|skills:sync|hadolint|an MCP server' -- ':!docs/designs' ':!docs/plans' ':!docs/research' ':!CHANGELOG.md' ':!RULES.md' ':!scripts/commits'
  ```

  Expected: no output. Fix every hit.
- [ ] **Step 6: Verify.** Run: `sh /mnt/scratch/tricorder-ci/run.sh . task ci`. Expected: exit 0.
- [ ] **Step 7: Commit.** `docs(plugin): document the agent plugin and drop the MCP, image and chart docs`.
