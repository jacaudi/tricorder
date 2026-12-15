# tricorder agent plugin: design

Date: 2026-12-15 · Status: draft, revised after the design gate · Branch: `feat/agent-plugin` · Release: v1.1.0

## 1. Intent

tricorder has one goal: express Go best practices, personal and industry standard, as code that
checks Go code. It does that through three parts:

- the golangci-lint plugin (`plugin/`, `internal/analyzers/…`);
- the baseline config (`config/golangci.yml`);
- `tricorder module`.

Around that core it grew a delivery surface for three Agent Skills: `tricorder mcp` (stdio and
HTTP), a container image, a Helm chart, and their CI.

The owner judged that surface overcomplicated (2026-12-15). Both target agents can now load skills
over MCP: Claude Code since v2.1.331 (public beta, code.claude.com/docs/en/mcp, "Use skills from
MCP servers"), and OpenCode. The owner re-confirmed the removal knowing that.

The reasons are:

- A plugin is files the agent reads. Nothing has to run.
- A plugin can declare a prerequisite plugin (§3).
- Plugins are stable; MCP skills are beta.
- Removing MCP takes `internal/skillserver`, go-sdk, the image and the chart off the
  maintenance load.

This change removes the MCP server and its deployment, and ships the skills as one **agent
plugin** for Claude Code and OpenCode. It also applies the owner's **one-copy rule**: every
maintained file exists once, and the plugin holds it.

## 2. Goals, non-goals, anti-goals

**Goals**

1. Remove the deployment: `Dockerfile`, `.dockerignore`, `.hadolint.yaml`, `chart/`, the image and
   chart CI, the image smoke test, and their docs and examples.
2. Remove skills over MCP: `tricorder mcp` (and its HTTP `serve` path), `internal/skillserver`,
   the `internal/skills` embed package, and the MCP-only dependencies.
3. Ship one agent plugin, installable in Claude Code and OpenCode, that provides:
   - **use-modern-go** (JetBrains), installed as a prerequisite and named as one in the other
     two skills. In Claude Code it is a plugin dependency. In OpenCode the plugin downloads it at
     a pinned, sha256-checked commit (§5.3);
   - **tricorder-lint**: how to set up, run and read the tricorder golangci-lint plugin and
     `tricorder module`, and how to suppress a finding;
   - **go-standards**: the standards index, with the per-section reference breakdown
     (`references/sections/*.md`) kept.
4. **One copy** (owner, 2026-12-15). `RULES.md` and the three standards documents live once,
   inside the plugin. The lint's finding links point there.
5. Rework the skill-validation test so it validates the plugin's skills without `internal/skillserver`.

**Non-goals**

- No change to any analyzer's behavior, any rule, `RULES.md` rule content, `config/golangci.yml`
  rules, or `tricorder module` behavior. Three named exceptions:
  - where each analyzer's help URL points (§5.5);
  - the RULES.md intro lines that name file locations;
  - the "Enforced by" and "Phase" cells of GS-106 to GS-110 and GS-113 (owner, 2026-12-15,
    §5.5). Those rows named tricorder's own image CI, which this change deletes.
- No change to the Go module path (stays `github.com/jacaudi/tricorder`).
- No Codex or Cursor plugin. No publishing to npm or Anthropic's plugin directory.
- No edits to dated records: `docs/designs/*`, `docs/plans/*`, `docs/research/*`, `CHANGELOG.md`.
- No condensing of RULES.md. That is parked as a possible follow-up.

**Anti-goals** (failure even if it technically works)

- A vendored copy of JetBrains' skill.
- Any maintained file that exists twice. Generated per-unit views (`references/rules/*.md`,
  `references/sections/*.md`) are allowed, because they are rebuilt by `-update` and checked,
  never edited by hand.
- A plugin that loads in a half-working state: a missing prerequisite either stops tricorder or
  leaves it with no skills, and it says how to fix it.

## 3. Constraints and verified facts

- **Release v1.1.0, no module-path change** (owner, 2026-12-15). Go's compatibility rule covers
  the import API (go.dev/blog/v2-go-modules), and `plugin/` and the analyzers keep their API.
  - This knowingly breaks the README's own compatibility promise (`README.md:106-119`), which
    lists `tricorder mcp`, the image and the chart as public API whose removal means a `/v2`
    major. §5.9 rewrites that section and records the exception.
- **One PR** (owner, 2026-12-15). `main` allows only squash merges, and the squash commit takes
  the PR title (repo settings: `allow_squash_merge` only; `squash_merge_commit_title:
  COMMIT_OR_PR_TITLE`). `scripts/commits/check.ts` rejects a squash body line that
  release-please would read as another changelog entry.
  - Every commit subject on the branch needs a scope, `type(scope): subject`. Its
    `subjectProblem` check runs in the `commits` job, which the aggregate `ci` job needs.
- The plugin-deps invariant (`internal/repo/pins_test.go`: tricorder's requires never exceed
  golangci-lint's) still holds. This change only removes Go requires and adds a stdlib-only package.
- **Claude Code dependencies** (code.claude.com/docs/en/plugins/dependencies):
  - `plugin.json` `dependencies` accepts `{ "name", "marketplace" }`. The root marketplace must
    list the other marketplace in `allowCrossMarketplaceDependenciesOn`.
  - **Verified 2026-12-15** on Claude Code 2.1.332 in an isolated `CLAUDE_CONFIG_DIR`. Without
    `goland-claude-marketplace` added, `tricorder` installs and then fails to load
    (`Dependency "modern-go-guidelines@goland-claude-marketplace" is not installed`). After
    `claude plugin marketplace add JetBrains/go-modern-guidelines`, the dependency installs on
    its own and both plugins show `✔ enabled`.
- The Agent Skills spec (agentskills.io/specification) has no dependency field. A prerequisite in
  `SKILL.md` can only be prose plus `compatibility` (1–500 characters).
- **OpenCode plugins** (opencode.ai/docs/plugins, /docs/build/plugins, /docs/build/plugins/server):
  - They are npm-style packages. The server part registers skills with
    `ctx.skill.transform(editor => editor.add({ id, name, description, path, content }))`.
  - A plugin added as `name@<range>` or `github:…#semver:<range>` updates itself within the
    range.
- **OpenCode installs plugin packages with npm (arborist), not bun.** Verified 2026-12-15 on
  OpenCode 2.4.2 with isolated `XDG_*` dirs and throwaway local `git+file://` repos:
  1. A plugin depending on `github:JetBrains/go-modern-guidelines#v0.1.1` fails to install
     (`NpmInstallFailedError … Could not read package.json`), because JetBrains' repo has no
     `package.json`. **So OpenCode can't declare JetBrains' skill as a package dependency.**
  2. A `::path:<dir>` target installs only when the repo also has a root `package.json`.
  3. A root `package.json` with `"files": ["agent-plugin/server.ts", "agent-plugin/skills"]`
     installs only `package.json` and those paths.
- **bun and CI detection.**
  - `bun install` on a package with no dependencies writes no `bun.lock`, and deletes an
    existing one. Verified 2026-12-15 with bun 1.4.5; the design gate confirmed it in bun's
    source.
  - `.github/actions/setup/detect.sh:42` treats any `package.json` without a `bun.lock` beside
    it as Node. Node detection then runs `setup-node` (`action.yml:45-56`), which needs a
    `.node-version` the repo lacks.
  - `bunpkg`, the `bun-version-file` for `setup-bun`, is the `package.json` beside the first
    `bun.lock`.
  - Without a `Dockerfile`, `detect.sh` reports `variant=library`.
- JetBrains' repo: marketplace `goland-claude-marketplace`, plugin `modern-go-guidelines` from
  `./plugin`, tags `v0.1.1`/`v0.1.0`, no `package.json`, no NOTICE. JetBrains documents the
  OpenCode route as `npx skills add JetBrains/go-modern-guidelines` (README, "Other Agents").

## 4. Approaches considered

| | A. Don't vendor; declare JetBrains' skill as a prerequisite (**chosen**) | B. Keep vendoring it |
|---|---|---|
| Claude Code | `plugin.json` `dependencies` → `modern-go-guidelines@goland-claude-marketplace` | The plugin ships all three skills |
| OpenCode | npm can't install JetBrains' repo (§3), so the plugin downloads JetBrains' skill files at a pinned commit, checks each sha256 and registers the skill (owner, 2026-12-15; §5.3) | Same three skills, one install |
| Removed | 61 vendored files, `PROVENANCE.md` and its digest test, `task skills:sync`, `internal/gen/mggsync` | Nothing |
| Risk | JetBrains decides the skill's content and version | Users with JetBrains' plugin see the skill twice |

The owner picked A (2026-12-15). It supersedes the 2026-11-10 ruling that the skill is copied
verbatim, which existed because MCP had to serve the files.

Two other options were dropped:

- **The hybrid** (Claude Code depends on JetBrains; OpenCode vendors a copy). It keeps the sync
  machinery for one agent.
- **Keeping MCP**, alone or alongside the plugin. The owner rejected it after the gate showed MCP
  skills now load in Claude Code (§1). Alongside the plugin, the same skills would have two
  delivery paths. On its own, vendoring would return, because MCP has no dependency mechanism.

## 5. Design

### 5.1 Repository layout after the change

```
.claude-plugin/marketplace.json        # Claude Code marketplace "tricorder", one plugin
package.json                           # OpenCode plugin manifest (root, so git installs work; §3)
RULES.md                               # 3-line stub pointing at the moved file (§5.5)
agent-plugin/                          # the plugin root, shared by both agents
├── .claude-plugin/plugin.json         # Claude Code manifest
├── server.ts                          # OpenCode server part: installs use-modern-go, registers skills
├── server.test.ts                     # bun test
├── use-modern-go.lock.json            # generated: JetBrains commit + file digests (§5.3, §5.7)
└── skills/
    ├── tricorder-lint/
    │   ├── SKILL.md
    │   └── references/
    │       ├── RULES.md               # THE RULES.md (moved from the root)
    │       └── rules/*.md             # generated: one file per rule
    └── go-standards/
        ├── SKILL.md
        └── references/
            ├── go-standards.md        # THE go-standards (moved from docs/standards/)
            ├── modern-go-guidelines.md
            ├── 12-factor-go-mapping.md
            ├── LICENSE-go-modern-guidelines
            └── sections/*.md          # generated: one file per §
docs/standards/snippets/               # stays: compiled Go reference code
internal/rulesurl/                     # new: the one finding-URL definition (§5.5)
```

`agent-plugin/` is new because `plugin/` is already the golangci-lint plugin package. Claude Code
copies only `agent-plugin/` into its cache, and OpenCode's npm copies only the `files` paths, so
neither ships the Go source.

### 5.2 Claude Code

`.claude-plugin/marketplace.json`:

```json
{
  "name": "tricorder",
  "owner": { "name": "jacaudi" },
  "metadata": { "description": "tricorder's Go standards and lint skills" },
  "allowCrossMarketplaceDependenciesOn": ["goland-claude-marketplace"],
  "plugins": [{ "name": "tricorder", "source": "./agent-plugin" }]
}
```

The plugin entry carries no `description`. `plugin.json`'s is the only one; an entry's would
override it for display.

`agent-plugin/.claude-plugin/plugin.json` carries:

- `name: "tricorder"`;
- `version`, stamped by release-please;
- `description`, `author`, `homepage`, `repository`, `license: "MIT"` and `keywords`;
- `"dependencies": [{ "name": "modern-go-guidelines", "marketplace": "goland-claude-marketplace" }]`.

There is no version constraint on the dependency. JetBrains references the plugin by a relative
path and doesn't tag `modern-go-guidelines--v*`, so a constraint would only be checked at load
time, and could disable tricorder after a JetBrains update. There is no `skills` key, because
skills load from the default `skills/` directory.

User install, in the README and `tricorder-lint`:

```
/plugin marketplace add JetBrains/go-modern-guidelines
/plugin marketplace add jacaudi/tricorder
/plugin install tricorder@tricorder
```

### 5.3 OpenCode

Verified in `docs/designs/2026-12-15-agent-plugin-opencode-findings.md`. Two of those findings
shape this section:

- A plugin's `setup` can't see disk skills, because OpenCode builds the skill list after every
  `setup` returns. So a start-up check for `use-modern-go` is impossible.
- A plugin whose `setup` throws shows `failed` with its error, and its skills are rolled back.

**Decision (owner, 2026-12-15): the plugin installs `use-modern-go` itself.** It downloads
JetBrains' skill files at a pinned commit, checks each sha256, caches them and registers the
skill. Nothing of JetBrains' is vendored in this repo.

Root `package.json`:

```json
{
  "name": "opencode-tricorder",
  "version": "1.0.0",
  "private": true,
  "type": "module",
  "packageManager": "bun@1.4.5",
  "exports": { ".": "./agent-plugin/server.ts" },
  "files": ["agent-plugin/server.ts", "agent-plugin/use-modern-go.lock.json", "agent-plugin/skills"]
}
```

- `version` is stamped by release-please.
- `packageManager` equals `scripts/commits/package.json`'s, and `TestPluginManifests` asserts it.
- There are no `dependencies` and no root `bun.lock`. A plain `export default { id, setup }`
  loads (findings, item 3), and bun writes no lockfile for a package without dependencies (§3).
- **`detect.sh`:** its local modification (lines 39-42) gains a second test. A `package.json`
  whose `packageManager` starts with `"bun@"` is bun's, not Node's. `bunpkg` stays
  `scripts/commits/package.json`.

**The pin: `agent-plugin/use-modern-go.lock.json`.** It is generated by `go generate` (§5.7) and
never edited by hand:

```json
{
  "version": "v0.1.1",
  "commit": "40781f167719913666fe2a7dc1c77ea6f256df0a",
  "dir": "plugin/skills/use-modern-go",
  "files": {
    "SKILL.md": "7a94e3467b184953584c66a96e9afcb35f04c80446369be860e82627a8a61c86",
    "scripts/VERSION": "588f5d8e92b8639ca0f92b568a7f881a32531a06112de4bb7705f4fbeede5ae5",
    "scripts/run-tool.ps1": "7bd7bd8c8394e9cdbd290251b143e54639e527d52a1099135f1ba91edb5a677b",
    "scripts/run-tool.sh": "a593b2484834fc7d068e7cbe1a09f92b149ed61b9a07556ea50790d95f50a25b"
  }
}
```

`commit` is mgg's `skillCommit` (JetBrains' plugin 1.1.1), and `version` is the CLI version
read from that commit's `scripts/VERSION` (§5.7). Bumping `skillCommit` and running `go generate`
updates this lock file and the standards block together.

**`agent-plugin/server.ts`** exports `makePlugin(deps?)`, which returns `{ id: "tricorder", setup }`.
`deps` is `{ fetch?, cacheDir?, lock?, timeoutMs? }`. They default to the global `fetch`, the
cache directory below, the imported lock file and `30_000`, so tests can inject fakes and a
temporary directory. The default export is `makePlugin()`. `setup` does three things:

1. **Ensure JetBrains' skill.** The directory is `<cacheDir>/use-modern-go/<commit>/`, where
   `cacheDir` defaults to `$XDG_CACHE_HOME/opencode-tricorder` when that variable is non-empty,
   or `~/.cache/opencode-tricorder`. Each fetch is bounded by `AbortSignal.timeout(30_000)`, so a
   hung network fails the start-up after at most 30 s per file instead of stalling it.
   For each `files` entry, it keeps a cached file whose sha256 matches. Otherwise it fetches
   `https://raw.githubusercontent.com/JetBrains/go-modern-guidelines/<commit>/<dir>/<file>`,
   checks the sha256, and writes it with `scripts/*.sh` mode `0755`.
   - Any failure (HTTP status, network error or digest mismatch) throws
     `tricorder could not install JetBrains' use-modern-go skill (<file>: <reason>); check the network and restart OpenCode`.
     The plugin then shows `failed` with that text, and its skills are rolled back (findings,
     item 4).
   - A mismatch never writes the file.
2. **Register the skills.** It registers three skills: `use-modern-go` from the cached directory,
   and `tricorder-lint` and `go-standards` from `agent-plugin/skills/` (found from
   `import.meta.dir`).
   - For each one, it reads `SKILL.md`, splits off the frontmatter, and reads `name` and
     `description` with `Bun.YAML.parse`.
   - All three go into one `ctx.skill.transform` as
     `{ id: name, name, description, path: <absolute SKILL.md path>, content: <body> }`.
   - It skips any id the editor already holds (`editor.get(id)`). A user's own disk copy of
     `use-modern-go` wins anyway (findings, item 1, probe 3).
3. **No other check.** The prerequisite is met by construction.

**User install** (README and `tricorder-lint`):

```
opencode plugin add 'github:jacaudi/tricorder#semver:^1.1.0'
```

- `#semver:^1.1.0` follows every release from 1.1.0 up to v2. Before 1.1.0 is tagged it fails
  cleanly with "No matching version" (findings, item 5).
- So no release literal goes stale, and each `SKILL.md` keeps exactly one release-please marker.
- The first start needs network access to `raw.githubusercontent.com`. After that the skill
  is served from the cache.

Amended 2026-12-15 (owner): the OpenCode install line is an exact `#vX.Y.Z` pin inside release-please start/end blocks (README, docs/skills.md, tricorder-lint SKILL.md), and Renovate tracks `skillCommit` via git-refs on JetBrains' main monthly, running `./hack/regenerate.sh` as an allowlisted postUpgradeTask; the JetBrains rule is last with automerge false and minimumReleaseAge null.

### 5.4 The skills

- Move `internal/skills/tricorder-lint/` and `internal/skills/go-standards/` to
  `agent-plugin/skills/` with `git mv`.
- Both `SKILL.md` files gain a **Prerequisite** section near the top:

  > Load the `use-modern-go` skill (JetBrains' Modern Go Guidelines) before writing or reviewing
  > Go code; tricorder's rules assume its idioms. The tricorder plugin installs it: as a
  > dependency in Claude Code, and by itself in OpenCode.

  Their `compatibility` field names it too, in at most 500 characters. go-standards gains the
  field.
- `tricorder-lint` gains an **Install the plugin** section with the 5.2 and 5.3 steps, and
  loses every MCP mention.
- **Text about JetBrains' references.** JetBrains' skill ships only `SKILL.md` and `scripts/`.
  The `references/` files were tricorder's addition, so every pointer to them is rewritten. Each
  one instead says the guidelines come from the `use-modern-go` skill, which runs JetBrains' CLI.
  The pointers are:
  - go-standards `SKILL.md`'s "Companions" text;
  - `modern-go-guidelines.md:4`;
  - the line `internal/gen/mgg` emits in `writeStandards`.
- **One copy of the standards.** `docs/standards/go-standards.md`, `modern-go-guidelines.md` and
  `12-factor-go-mapping.md` move with `git mv` into `agent-plugin/skills/go-standards/references/`,
  replacing the copies there.
  - Each moved file loses its trailing `[← Back to README]` line.
  - `docs/standards/` keeps only `snippets/`.
  - `internal/repo/docs_test.go`'s `standardsDoc` points at the moved `go-standards.md`.
- **Licence.** `internal/skills/use-modern-go/` is deleted, except its Apache-2.0 `LICENSE`. That
  file moves with `git mv` to `agent-plugin/skills/go-standards/references/LICENSE-go-modern-guidelines`.
  - Designer's call: the generated list in `modern-go-guidelines.md` is output of JetBrains'
    Apache-2.0 CLI. §4(a) requires giving recipients the License, and JetBrains ships no NOTICE.
  - `modern-go-guidelines.md`'s licence line becomes a relative link to that file beside it.
- **Links.** Two rules apply to every file under `agent-plugin/skills/`, `SKILL.md` and
  `references/` alike:
  - A link to a file **inside the same skill** stays relative and resolves from the linking
    file's own directory, as GitHub resolves it. Examples: `go-standards.md` to
    `modern-go-guidelines.md`, and `RULES.md` to `rules/tr-x.md`. The test's skill-root special
    case is removed (§5.6).
  - A link to anything **outside the skill** becomes an absolute
    `https://github.com/jacaudi/tricorder/blob/main/<path>` URL. That covers `RULES.md`'s 13
    links to `docs/designs/…`, `docs/research/…` and `config/golangci.yml`, the standards docs'
    links out, and the cross-skill links between `RULES.md` and `go-standards.md`. These links
    work on GitHub and in an installed plugin.
- `metadata.version` stays stamped by release-please, one marker per `SKILL.md`.

### 5.5 One RULES.md, one finding URL

- `git mv RULES.md agent-plugin/skills/tricorder-lint/references/RULES.md`, replacing the
  generated copy.
- The intro's 13 outside links (lines 7–9: the three standards docs; lines 11, 13–21: nine
  designs and `docs/research/`) become absolute URLs (§5.4).
- **Six rows are repointed (owner, 2026-12-15).** GS-106, GS-107, GS-108, GS-109, GS-110 and
  GS-113 are go-standards §9.5 image-supply-chain rules. Their "Enforced by" cells name
  `.github/workflows/ci-build.yml`, `docs/deployment.md`, the `dockerfile` Renovate rule and
  hadolint, all deleted here.
  - Each "Enforced by" cell becomes
    `— (go-standards §9.5 text; a service repo's own ci-build.yml)`. For GS-113 the cell says
    `renovate.json` instead of `ci-build.yml`.
  - Each "Phase" cell becomes `—`.
  - Rule, Source(s) and Status (NOT-STATIC) don't change. No other row changes.
- Every reader of the file is repointed:
  - `rulesPath` (`internal/repo/generated_test.go:23`);
  - the literal at `internal/repo/tricorder_test.go:39`, replaced by `rulesPath`;
  - the per-rule split's source at `internal/repo/skills_test.go:46`;
  - `upstreamRowStatuses` (`e2e/e2e_test.go:380`).
- **`internal/rulesurl`** is a new leaf package, standard library only, with a `doc.go` like every
  package here. It declares:
  - `const Base = "https://github.com/jacaudi/tricorder/blob/main/agent-plugin/skills/tricorder-lint/references/RULES.md"`;
  - `func TR(name string) string { return Base + "#tr-" + name }`;
  - `func TM(name string) string { return Base + "#tm-" + name }`.

  All 101 analyzers set `URL: rulesurl.TR("<name>")`. `internal/modcheck/sarif.go:88` uses
  `rulesurl.TM(r.Name)`. The anchors don't change.
- The tests that follow it:
  - `internal/repo/tricorder_test.go:34` asserts `a.URL == rulesurl.TR(a.Name)`.
  - `internal/modcheck/write_test.go:285` expects `rulesurl.TM("demo")`.
  - `internal/modcheck/testdata/golden/output.sarif` lines 17 and 24 are regenerated with its
    `-update`.
  - **New `TestRulesURLBase`** asserts
    `rulesurl.Base == "https://github.com/jacaudi/tricorder/blob/main/" + rulesPath`, so a typo
    or a later move can't silently 404 every finding.
- **Root stub (designer's call).** The root keeps a 3-line `RULES.md`: a title, "The rules moved
  to …", and a link. Links in v1.0.0 binaries (`…/blob/main/RULES.md#tr-x`) then land on a
  pointer instead of a 404. The stub is never edited and holds no rules. To stop it hiding stale
  links, **new `TestNothingLinksToRulesStub`** checks every tracked `*.md` except dated records
  (`docs/designs/`, `docs/plans/`, `docs/research/`, `CHANGELOG.md`).
  - It fails on any relative link that resolves to the root `RULES.md`, and on any
    `https://github.com/jacaudi/tricorder/blob/main/RULES.md` URL.
  - It builds that URL from two string parts (`"blob/main/" + "RULES.md"`), so its own source
    doesn't match the §7 grep.
- **Tests of the stub and the URLs (new):**
  - `TestRootRulesStubPointsAtTheRules` proves a finding URL from a v1.0.0 binary lands on the
    root stub, and that the stub links the new file.
  - `TestTRAndTM` pins `rulesurl.TR` and `rulesurl.TM` to the anchors `#tr-<name>` and
    `#tm-<name>`.
- `references/rules/*.md` stays a generated view of the moved `RULES.md`.

### 5.6 Tests: skill validation reworked, links, manifests

`internal/skillserver`'s validation code moves into `internal/repo` as test-only code. Only the
spec checks move. The MCP-only catalog checks (`skill://` URIs, digests, the 512-file and 16 MiB
limits, MIME types) go with the package.

- **TestSkillsAreValid**: every `agent-plugin/skills/*/SKILL.md` must have:
  - a frontmatter `name` that equals its directory and follows the Agent Skills name rules;
  - a `description` of 1–1024 characters;
  - a `compatibility` field, when present, of 1–500 characters;
  - `license: MIT` (carried over from `server_test.go:371`);
  - string fields that read as the strings written;
  - in **every** `*.md` under the skill (not only `SKILL.md`), only relative links that resolve
    to a file inside that skill. This enforces the §5.4 link rule.
    - It reuses `internal/repo`'s existing `relativeLinks` extractor, which also sees HTML
      `href`s, plus a containment check. It does not use skillserver's separate regex checker,
      so the package has one link extractor.

  Table tests come with it:
  - the frontmatter parser's;
  - new cases for the name, description, `compatibility`, `license` and containment rules;
  - a containment case for an `<a href="../../x">` that leaves the skill.
- **TestMarkdownLinksResolve** changes in three ways:
  - Its skill-root special case is deleted. Every relative link resolves from the linking file's
    directory, as on GitHub.
  - It also resolves `https://github.com/jacaudi/tricorder/blob/main/<path>[#anchor]` URLs as
    repo paths, so absolute links stay checked.
  - It skips dated records (`docs/designs/`, `docs/plans/`) as it already skips
    `docs/research/sources/`. Those documents describe the repo as it was. One of them,
    `docs/designs/2026-09-28-tricorder-phase3-design.md:1052`, links a moved file.
- **TestInstallStepsAddJetBrainsMarketplaceFirst** (new) pins §5.2: every install text adds
  JetBrains' marketplace before it installs `tricorder`.
- **TestPluginManifests** (new):
  - the three manifests parse;
  - the marketplace has one plugin, `name: tricorder`, `source: ./agent-plugin`, and no
    `description`;
  - `plugin.json` `dependencies` is exactly the JetBrains entry, and its marketplace is in
    `allowCrossMarketplaceDependenciesOn`;
  - `package.json` `exports["."]` is `./agent-plugin/server.ts`, its `files` is exactly
    `["agent-plugin/server.ts", "agent-plugin/use-modern-go.lock.json", "agent-plugin/skills"]`, its `packageManager` equals
    `scripts/commits/package.json`'s, and no dependency names `go-modern-guidelines`;
  - `plugin.json` `version`, `package.json` `version` and both skills' `metadata.version` equal
    the release-please manifest version;
  - each of those four files is listed in `release-please-config.json` `extra-files`;
  - each `SKILL.md` holds exactly one `x-release-please-version` marker.

  This replaces `TestSkillVersionsFollowRelease` entirely, and it is deleted. It also replaces
  `TestChartVersionFollowsRelease`.
- **TestSkillReferencesAreCurrent** keeps only the two generated views: `tricorder-lint/references/rules/`
  from the moved `RULES.md`, and `go-standards/references/sections/` from the moved
  `go-standards.md`. The whole-file pairs (`skills_test.go:31-36`) and `withoutBackLink` are
  deleted.
- **Removed:** `TestSkillsFSHoldsEveryFile`, `TestVerbatimFilesMatchProvenance`,
  `TestExampleMCPJSONParses` (and `internal/repo/examples_test.go`).
- **`cmd/tricorder/main_test.go`:**
  - Drop the go-sdk import.
  - Drop the MCP session tests, which start at lines 222, 288, 333, 348, 364, 387 and 478.
  - Keep the four generic exit-code and usage tests (lines 70, 104, 130, 431). Drop only their
    MCP rows (lines 79, 83, 440), and re-base each test on `module` and `version` so its
    coverage stays.
  - Drop the `automemlimit` and `goleak` uses that exist only for the server, if `go mod tidy`
    then removes those requires.
- **`agent-plugin/server.test.ts`** (bun test, offline) runs `makePlugin({ fetch, cacheDir })`
  against a fake `ctx`, a fake `fetch` serving the lock file's four files from memory, and a
  temporary `cacheDir`:
  1. An empty cache: four fetches of the exact `raw.githubusercontent.com/…/<commit>/<dir>/<file>`
     URLs. Files are written, `scripts/run-tool.sh` is executable, and `use-modern-go`,
     `tricorder-lint` and `go-standards` are registered with absolute `path`s and bodies without
     frontmatter.
  2. A warm cache: zero fetches, same three registrations.
  3. A corrupted cached file: refetched and replaced.
  4. A fetch returning wrong bytes: `setup` rejects with the §5.3 message naming the file. The
     bad file is not written and nothing is registered.
  5. A fetch that rejects (network error) or returns 404: the same rejection.
  6. An id already in the editor (for example `use-modern-go`) is not replaced.
  7. A fetch that never resolves, with `timeoutMs: 50`, rejects with the §5.3 message and the
     reason `timeout`.
- A new **`repo:plugin:test`** task (`.taskfiles/repo.yml`, beside `commits:test`) runs
  `bun test agent-plugin` at the root. `repo:ci` runs it.

### 5.7 The modern-go generator (`internal/gen/mgg`)

**The one pin (owner, 2026-12-15): JetBrains' plugin-release commit, not the CLI tag.**
JetBrains tagged `v0.1.1` before bumping the skill: at that tag the skill's `scripts/VERSION`
still says `v0.1.0`. Their release that matches CLI v0.1.1 is plugin 1.1.1, commit
`40781f167719913666fe2a7dc1c77ea6f256df0a` (2026-08-19, untagged). Claude Code users get that
release from JetBrains' marketplace. Pinning that commit gives OpenCode users the same skill.
The CLI version is then **read from that commit's `scripts/VERSION`**, so the OpenCode skill
and our generated docs run the same CLI by construction.

- **The constant.** `skillCommit = "40781f167719913666fe2a7dc1c77ea6f256df0a"` in `main.go`'s
  const block, with the comment
  `// JetBrains go-modern-guidelines plugin 1.1.1; bump by hand to the commit of JetBrains' next plugin release`.
  - JetBrains doesn't tag plugin releases, so Renovate can't follow them. There is no Renovate
    manager for this pin.
  - Bumping is by hand: set `skillCommit`, then run `task generate`, then run the OpenCode
    sandbox install check (§7). `docs/skills.md` documents that sequence.
- **Where `go:generate` lives.** The directive moves from `internal/skills/skills.go:15`
  (deleted) to `internal/gen/mgg/doc.go`:
  `//go:generate go run . ../../../agent-plugin/skills/go-standards/references/modern-go-guidelines.md ../../../agent-plugin/use-modern-go.lock.json`.
  `task generate:check` runs it through `go generate ./...`, and its `git diff` and untracked
  paths in `.taskfiles/tricorder.yml:34-38` become those two files.
- **What it runs.**
  1. `go mod download -json github.com/JetBrains/go-modern-guidelines@<skillCommit>`. Go
     resolves a pseudo-version, `v0.1.2-0.20260819173952-40781f167719`, verified 2026-12-15.
     - `Origin.Hash` must equal `skillCommit`, or mgg fails.
     - `Dir` holds the files.
     - Go's checksum database verifies the download.
  2. Read `Dir/plugin/skills/use-modern-go/scripts/VERSION` (trimmed). This is `cliVersion`,
     `v0.1.1` at the pin. It must match `^v\d+\.\d+\.\d+$`, or mgg fails.
  3. `go run github.com/JetBrains/go-modern-guidelines@<cliVersion> list|explain`. The
     `goVersion`/`futureGoVersion` guard stays, and so does the check that the CLI's
     `--version` equals `cliVersion`.

  It adds nothing to `go.mod`, and `go mod download mod@version` leaves `go.sum` alone.
- **What it writes.** Exactly two files. The `use-modern-go/references/*` output is removed.
  1. The generated block of the moved `modern-go-guidelines.md`. Its provenance line names
     `cliVersion` and the plugin commit.
  2. `agent-plugin/use-modern-go.lock.json` (§5.3) holds `{version: cliVersion, commit:
     skillCommit, dir: "plugin/skills/use-modern-go", files: {<path>: <sha256>}}`.
     - `files` covers every regular file under `Dir/plugin/skills/use-modern-go`.
     - It is written with sorted keys, two-space indent and a trailing newline.
     - mgg creates `agent-plugin/` if it is missing.
- **Tests without the network.** `TestWrapperRunsTheSkillsScript` goes. `generate` takes two
  injected functions:
  - the existing `cli`, `func(args ...string) (string, error)`;
  - `download func(ref string) (commit, dir string, err error)`.

  The tests pass fakes that return canned CLI output and a temporary module directory, so
  `go test` never reaches the network. Only `go generate` does.
- **Why the module copy is safe to pin.** The module cache and
  `raw.githubusercontent.com/JetBrains/go-modern-guidelines/<commit>/…`, where OpenCode users
  download from, served byte-identical files at `40781f1` (verified 2026-12-15). The bump
  sequence re-checks that with the sandbox install.

Amended 2026-12-15 (owner): the OpenCode install line is an exact `#vX.Y.Z` pin inside release-please start/end blocks (README, docs/skills.md, tricorder-lint SKILL.md), and Renovate tracks `skillCommit` via git-refs on JetBrains' main monthly, running `./hack/regenerate.sh` as an allowlisted postUpgradeTask; the JetBrains rule is last with automerge false and minimumReleaseAge null.

### 5.8 Removals and adjustments

| Area | Remove | Adjust |
|---|---|---|
| CLI | `cmd/tricorder/mcp.go`, `serve.go`, `serve_test.go` | `main.go`: the root registers `module` and `version` only, help drops MCP, and `reportError` loses its `httpError`/`eventHandler`/`transportHTTP` branch. `config.go`/`config_test.go`: drop `mcp.*` keys and `TRICORDER_MCP_*`, keep `module.*`. `cmd/tricorder/doc.go`, root `doc.go`. New tests: `TestRootHasOnlyModuleAndVersion` (`main_test.go`: the root offers `module` and `version` and nothing else of its own) and `TestStaleMCPSectionIsIgnoredByModule` (`config_test.go`: a 1.0.0 user's `mcp:` config section is ignored by `module`) |
| Go packages | `internal/skillserver/` (after §5.6 moves its spec checks), `internal/skills/`, `internal/gen/mggsync/` | `go mod tidy` drops go-sdk and every requirement that becomes unused |
| Deployment | `Dockerfile`, `.dockerignore`, `.hadolint.yaml`, `chart/` | — |
| CI workflows | `ci-build.yml`, `ci-chart.yml`, `ci-smoke.yml`, `release-republish.yml` | `ci.yaml` target: jobs `commits`, `test`, `release` (`needs: [test]`, same `if`), and aggregate `ci` (`needs: [commits, test]`). Delete `context`, `build`, `smoke`, `release-image`, `release-smoke`, `release-chart` and the "Reject a skipped image build" step. The `ci` job's "Assert required stages" step (`ci.yaml:205-226`) checks only `needs.commits` and `needs.test`. Drop its `pull-requests: read` permission (`:200-202`) if nothing left uses it. `.github/zizmor.yml`: drop the `release-republish.yml` ignore. `action.yml`: drop the hadolint step (lines 144-162) and the hadolint mention in the comment at line 23 |
| Setup action | — | `detect.sh`: the `packageManager: "bun@…"` test (§5.3) |
| Renovate | Rules that exist only for the image or chart: the "build, sign, attest or publish" `deps` rule, the `helm/helm` rule, the `dockerfile` rule, the docker `golang` rule, and the `renovate-config:helm` preset. Plus the `pins_test.go` cases that name them, including the hadolint entry at `:717` | Add one rule `{"matchDepNames": ["bun"], "groupName": "bun", "semanticCommitType": "ci"}`, so both `packageManager: bun@…` pins (root and `scripts/commits`) move in one PR whichever manager owns them, and `TestPluginManifests`' equality holds. There is no Renovate manager for the JetBrains pin (§5.7) |
| release-please | `extra-files`: `chart/Chart.yaml`, `docs/deployment.md`, `docs/examples/flux.yaml` | Repath both `SKILL.md` entries; add `agent-plugin/.claude-plugin/plugin.json` and `package.json` as `{"type":"json","path":…,"jsonpath":"$.version"}` |
| Tasks | root `smoke`; `repo:docker`, `repo:chart:deps`, `repo:helm`; `tricorder:skills:sync`; `tricorder:examples:check` (it renders the chart) and its call in `taskfile.yml:23` | `.taskfiles/go.yml:48-49` excludes; `generate:check` paths (§5.7); add `repo:plugin:test` and `tricorder:generate` (§5.7). The root `build` task stays (it doesn't build the image) |
| Pin tests | `tricorderPinREs` image and chart patterns, the `flux.yaml` file pattern (`pins_test.go:275-283`); the `rev-parse` tag-commit pattern `rev-parse (?:--verify )?['"]?v(\d+\.\d+\.\d+)` and its cases (`unmarked-tag-commit`, `unmarked-tag-commit-verify`, `unmarked-tag-commit-double-quoted`, `tag-commit-in-block`), whose only consumer was `docs/deployment.md`; `docs/mcp-server.md` and `docs/deployment.md` in the repo path list (`:370`) | — |
| Repo files | — | `.gitattributes`: drop the `internal/skills/** -text` rule and its comment. `.gitignore`: drop removed paths (it already has `node_modules/`) |
| Docs | `docs/deployment.md`, `docs/mcp-server.md`, `docs/examples/{helm-values.yaml,flux.yaml,mcp.json}` | `README.md` (§5.9). `docs/skills.md`, rewritten as the agent-plugin page. `docs/usage.md` and `docs/examples/config.yaml` drop `mcp.*`. `docs/development.md`, `docs/roadmap.md` (the "canonical in docs/standards" note), `docs/proposed/standards-moved.md`, `docs/images/architecture.svg`. `config/golangci.yml:1` gets the new standards path |

### 5.9 README

- **Features:** drop "Agent Skills (optional) — `tricorder mcp`", "Container image" and "Helm
  chart". Add "**Agent plugin** — the tricorder-lint and go-standards skills for Claude Code and
  OpenCode, with JetBrains' use-modern-go as a prerequisite", linking `docs/skills.md`.
- **Install section:** the Claude Code and OpenCode steps from 5.2 and 5.3.
- **The compatibility section** (`README.md:92-119`):
  - Its MCP bullet and its image/chart bullet are replaced by one bullet: "the agent plugin's
    names: marketplace and plugin `tricorder`, OpenCode package `opencode-tricorder`, and the
    skills `tricorder-lint` and `go-standards`."
  - After the "major release" sentence, add: "1.1.0 removed `tricorder mcp`, the container
    image and the Helm chart, which 1.0.0 listed here. The Go import API did not change, so the
    removal shipped as a minor release; the published 1.0.0 image and chart stay available."
    The versions are written without a `v`, as `README.md:90,121` already do, because
    `TestReadmePinsAnnotated` rejects an unmarked `vX.Y.Z` and a marker would make
    release-please rewrite history.
- **How It Works** (`README.md:86`): the "Rules and standards" row points at the skill paths.
- The architecture image's alt text (`README.md:78`, "an MCP server … over stdio or HTTP")
  describes the plugin instead.
- Links to `RULES.md` and `docs/standards/*.md` point at the new paths (`TestNothingLinksToRulesStub`
  catches any that are missed).

### 5.10 Release

- One PR, squash title (the one changelog line):
  `feat(plugin): ship tricorder as a Claude Code and OpenCode plugin, replacing tricorder mcp, the image and the chart`
  → v1.1.0.
- Branch commits use scoped conventional subjects, for example `refactor(mcp): …`,
  `feat(plugin): …`, `ci(release): …`, `test(repo): …`.
- No `!` and no `BREAKING CHANGE`, anywhere. The squash body must pass `scripts/commits/check.ts`.
- The published v1.0.0 image and chart stay in GHCR untouched.

## 6. Left to the builder

- Exact wording of the new SKILL.md sections, the README sections and `docs/skills.md`, within
  the facts above.
- How `config.go` is trimmed, as long as `module.*` keys, flags and env behave as today (the
  existing `config_test.go` `module.*` cases stay green unchanged).
- Updating `docs/images/architecture.svg` by hand.

## 7. Verification

- `task ci` passes. That includes `go test ./...`, the e2e suite, `generate:check`,
  `repo:plugin:test`, lint, and the yaml and actions checks.
- `claude plugin validate .` and `claude plugin validate ./agent-plugin` pass. Warnings are
  allowed only for fields this design leaves out.
- In an isolated `CLAUDE_CONFIG_DIR`, run the 5.2 steps against the branch checkout (marketplace
  added by path). Both `tricorder` and `modern-go-guidelines` must show `✔ enabled`.
- In isolated OpenCode `XDG_*` dirs:
  - the install copies only `package.json` and `agent-plugin/{server.ts,skills}`;
  - with no `use-modern-go` anywhere on disk, after start-up `GET /api/skill` holds
    `use-modern-go` (from the plugin's cache), `tricorder-lint` and `go-standards`.
- This grep returns nothing:

  ```bash
  git grep -nE 'skillserver|internal/skills|tricorder mcp|TRICORDER_MCP|skill://|ghcr\.io/jacaudi|charts/tricorder|chart/values|docs/standards/(go-standards|modern-go-guidelines|12-factor-go-mapping)\.md|blob/main/RULES\.md|use-modern-go/references|mggsync|skills:sync|hadolint|an MCP server' \
    -- ':!docs/designs' ':!docs/plans' ':!docs/research' ':!CHANGELOG.md' ':!RULES.md' ':!scripts/commits' \
    | grep -vF '1.1.0 removed `tricorder mcp`' | grep -vF '1.1.0 replaced tricorder mcp'
  ```

  The two `grep -vF` filters exempt the two intentional history lines: the README §5.9 sentence
  and the roadmap's 2026-12-15 line.

  The excluded paths are:
  - the dated records;
  - the root stub;
  - `scripts/commits`, whose `check.test.ts:22-23` is a verbatim historical commit message kept
    to reproduce a parser bug.

  The repointed GS-113 row no longer names hadolint (§5.5).

## 8. Open questions

None. The five §5.3 open items were verified on 2026-12-15, and the results are in
`docs/designs/2026-12-15-agent-plugin-opencode-findings.md`. Item 1 changed the OpenCode
design: the plugin installs use-modern-go itself (owner decision).
