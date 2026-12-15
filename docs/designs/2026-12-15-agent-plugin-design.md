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
   - **use-modern-go** (JetBrains), as a declared prerequisite: a plugin dependency in Claude
     Code and an enforced start-up check in OpenCode. The other two skills name it as a
     prerequisite;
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
| OpenCode | npm can't install JetBrains' repo (§3); the plugin checks at start-up and the user installs JetBrains' skill with JetBrains' documented command | Same three skills, one install |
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
├── server.ts                          # OpenCode server part
├── server.test.ts                     # bun test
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

Root `package.json`:

```json
{
  "name": "opencode-tricorder",
  "version": "1.0.0",
  "private": true,
  "type": "module",
  "packageManager": "bun@1.4.5",
  "exports": { ".": "./agent-plugin/server.ts" },
  "files": ["agent-plugin/server.ts", "agent-plugin/skills"]
}
```

- `version` is stamped by release-please.
- `packageManager` equals `scripts/commits/package.json`'s. `TestPluginManifests` asserts it.
- **No `bun.lock` and no `dependencies`**, unless open item 3 requires `@opencode/plugin`. Bun
  can't write a lockfile for a package with no dependencies (§3).
- **`detect.sh` change.** Its existing local modification (line 39-42: a `package.json` beside a
  `bun.lock` is bun's) gains a second test. A `package.json` whose `packageManager` starts with
  `"bun@"` is also bun's, not Node's. So the root manifest neither triggers `setup-node` nor
  needs a lockfile. `bunpkg` is unchanged (still `scripts/commits/package.json`).
- If open item 3 adds a dependency, `bun.lock` is committed at the root. `bunpkg` then becomes
  the root `package.json`, whose `packageManager` the test already ties to the same pin.
  Renovate types `@opencode/plugin` updates `deps`, not the CI-only `ci(bun)`, because it
  ships in the plugin.

`agent-plugin/server.ts` exports `makePlugin()`, which returns a fresh `{ id: "tricorder", setup }`
with its own state, including the log-once flag. Its default export is `makePlugin()`, or
`Plugin.define(makePlugin())` per open item 3. Each `server.test.ts` case calls `makePlugin()`,
so no state leaks between cases. `setup` does the following:

1. Lists the skill directories under `agent-plugin/skills/`, found from `import.meta.dir`.
2. For each one, reads `SKILL.md`, splits off the frontmatter, and reads `name` and `description`
   with `Bun.YAML.parse`. It registers
   `{ id: name, name, description, path: <absolute SKILL.md path>, content: <body> }` in one
   `ctx.skill.transform`, skipping any id the editor already holds (`editor.get(id)`).
3. Checks the prerequisite. If `use-modern-go` is not registered, it throws:
   `tricorder needs JetBrains' use-modern-go skill. Install it with: npx skills add JetBrains/go-modern-guidelines --skill use-modern-go -g, then restart OpenCode.`
   The `npx` form is JetBrains' documented command. The plugin then fails to load, as Claude
   Code does with a missing dependency.

User install, next to the Claude Code steps:

```
npx skills add JetBrains/go-modern-guidelines --skill use-modern-go -g
opencode plugin add 'github:jacaudi/tricorder#semver:^1.1.0'
```

`#semver:^1.1.0` follows every release from 1.1.0 up to v2 (opencode.ai/docs/plugins, "Manage").
So neither the README nor `SKILL.md` holds a release literal that goes stale, and each
`SKILL.md` keeps exactly one release-please marker (§5.6). The range starts at 1.1.0 because
v1.0.0 has no `package.json`. Between this PR merging and the 1.1.0 tag, the install fails with
"no matching version" instead of installing a broken plugin.

**Open items, verified in the plan's first task.** Use isolated `XDG_CONFIG_HOME`,
`XDG_DATA_HOME`, `XDG_CACHE_HOME` and `XDG_STATE_HOME` in the scratchpad, and add the plugin from a
local `git+file://` clone of the branch. Each item has a defined fallback, and the plan records
which path the verification chose.

1. **Does `ctx.skill.list()` inside `setup` include skills discovered from disk?**
   - **Fallback (designer's call):** the check moves into tricorder's own transform callback,
     through `editor.get("use-modern-go")`. When the skill is missing, the callback adds none of
     tricorder's skills and logs the step-3 message with `console.error`, once per process
     through the per-instance flag that `makePlugin()` creates, because transforms replay on
     every registry change.
   - It does not throw, because a throw inside a transform could break the whole skill
     registry, other plugins' skills included.
   - If transforms run before disk discovery, so `editor.get` can't see an installed skill
     either, the check is dropped and the prerequisite stays documentation only. The owner is
     told about that deviation.
2. **Where does `skills add … -g` install, and does OpenCode discover it?** OpenCode's documented
   sources include `~/.agents/skills` and `~/.config/opencode/skills`.
   - **Fallback:** the install line and the message use the `skills add` form the task verifies,
     for example `--agent opencode`.
3. **Does OpenCode 2.4.2 load a plain `{ id, setup }` default export?**
   - **Fallback:** add `@opencode/plugin`, pinned to an exact version that loads in 2.4.2, and
     wrap the export in `Plugin.define`.
4. **Where does a thrown `setup` error show to the user?** Check the `opencode plugin list`
   status, the TUI and the server log.
   - The README and `tricorder-lint` say where to look. If it shows nowhere a user would see,
     step 3 switches to the item-1 fallback behavior.
5. **Does `#semver:^1.1.0` resolve** against a `git+file://` clone that has a `v1.1.0` tag (made in
   the scratch clone only)?
   - **Fallback:** the install line pins `#v1.1.0` inside the README's existing
     `x-release-please-start-version` block. `SKILL.md` names no ref:
     `opencode plugin add github:jacaudi/tricorder`.

### 5.4 The skills

- Move `internal/skills/tricorder-lint/` and `internal/skills/go-standards/` to
  `agent-plugin/skills/` with `git mv`.
- Both `SKILL.md` files gain a **Prerequisite** section near the top:

  > Load the `use-modern-go` skill (JetBrains' Modern Go Guidelines) before writing or reviewing
  > Go code; tricorder's rules assume its idioms. The tricorder plugin requires it: Claude Code
  > installs it as a dependency, and OpenCode won't load tricorder without it.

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
- **TestPluginManifests** (new):
  - the three manifests parse;
  - the marketplace has one plugin, `name: tricorder`, `source: ./agent-plugin`, and no
    `description`;
  - `plugin.json` `dependencies` is exactly the JetBrains entry, and its marketplace is in
    `allowCrossMarketplaceDependenciesOn`;
  - `package.json` `exports["."]` is `./agent-plugin/server.ts`, its `files` is exactly
    `["agent-plugin/server.ts", "agent-plugin/skills"]`, its `packageManager` equals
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
- **`agent-plugin/server.test.ts`** (bun test) runs `setup` against a fake context:
  1. Both tricorder skills are registered with absolute `path`s and bodies without frontmatter.
  2. An id already present is not replaced.
  3. With no `use-modern-go`, the chosen path behaves as §5.3 says: `setup` throws the message,
     or (item-1 fallback) no tricorder skill is added and the message is logged exactly once
     across two transform replays.
  4. With `use-modern-go` present, everything registers and nothing is logged.
- A new **`repo:plugin:test`** task (`.taskfiles/repo.yml`, beside `commits:test`) runs
  `bun test agent-plugin` at the root, after `bun install --frozen-lockfile` only if a root
  `bun.lock` exists. `repo:ci` runs it.

### 5.7 The modern-go generator (`internal/gen/mgg`)

- **Where `go:generate` lives.** The directive moves from `internal/skills/skills.go:15` (deleted)
  to `internal/gen/mgg/doc.go`:
  `//go:generate go run . ../../../agent-plugin/skills/go-standards/references/modern-go-guidelines.md`.
  `task generate:check` then still runs it through `go generate ./...`, and its `git diff`/untracked
  paths in `.taskfiles/tricorder.yml:34-38` become that one file.
- **What it runs.** It no longer runs the vendored `run-tool.sh`; it runs
  `go run github.com/JetBrains/go-modern-guidelines@<cliVersion> list|explain`.
  - `cliVersion` is a constant in `main.go`, `v0.1.1`.
  - The `goVersion`/`futureGoVersion` guard and the `--version` == `cliVersion` check stay.
  - It adds nothing to `go.mod`.
- **What it writes.** Only the generated block of the moved `modern-go-guidelines.md`. The
  `use-modern-go/references/*` output is removed.
- **Renovate flow for `cliVersion`.**
  - The constant carries `// renovate: datasource=github-tags depName=JetBrains/go-modern-guidelines`.
  - A new custom regex manager matches `internal/gen/mgg/main.go`. The existing one reads only
    YAML and `# renovate:` lines (`renovate.json:33-37`).
  - Its updates are typed `deps(github-tags)`, not `ci(…)`, because the generated text ships in
    the plugin.
  - The PR goes red on `generate:check` until someone runs `task tricorder:generate` on its
    branch and pushes. That task is new; it runs `go generate ./...`. `docs/skills.md`
    documents the step. Red is intended: a person reviews the changed guideline text.
- **Tests without the network.** `TestWrapperRunsTheSkillsScript` goes. mgg's CLI call is
  injected as a function value (`run func(ctx, args ...string) ([]byte, error)`). The tests drive
  it with a fake that returns canned `list`/`explain`/`--version` output, so `go test` never
  reaches the network. Only `go generate` runs the real CLI.

### 5.8 Removals and adjustments

| Area | Remove | Adjust |
|---|---|---|
| CLI | `cmd/tricorder/mcp.go`, `serve.go`, `serve_test.go` | `main.go`: the root registers `module` and `version` only, help drops MCP, and `reportError` loses its `httpError`/`eventHandler`/`transportHTTP` branch. `config.go`/`config_test.go`: drop `mcp.*` keys and `TRICORDER_MCP_*`, keep `module.*`. `cmd/tricorder/doc.go`, root `doc.go` |
| Go packages | `internal/skillserver/` (after §5.6 moves its spec checks), `internal/skills/`, `internal/gen/mggsync/` | `go mod tidy` drops go-sdk and every requirement that becomes unused |
| Deployment | `Dockerfile`, `.dockerignore`, `.hadolint.yaml`, `chart/` | — |
| CI workflows | `ci-build.yml`, `ci-chart.yml`, `ci-smoke.yml`, `release-republish.yml` | `ci.yaml` target: jobs `commits`, `test`, `release` (`needs: [test]`, same `if`), and aggregate `ci` (`needs: [commits, test]`). Delete `context`, `build`, `smoke`, `release-image`, `release-smoke`, `release-chart` and the "Reject a skipped image build" step. The `ci` job's "Assert required stages" step (`ci.yaml:205-226`) checks only `needs.commits` and `needs.test`. Drop its `pull-requests: read` permission (`:200-202`) if nothing left uses it. `.github/zizmor.yml`: drop the `release-republish.yml` ignore. `action.yml`: drop the hadolint step (lines 144-162) and the hadolint mention in the comment at line 23 |
| Setup action | — | `detect.sh`: the `packageManager: "bun@…"` test (§5.3) |
| Renovate | Rules that exist only for the image or chart: the "build, sign, attest or publish" `deps` rule, the `helm/helm` rule, the `dockerfile` rule, the docker `golang` rule, and the `renovate-config:helm` preset. Plus the `pins_test.go` cases that name them, including the hadolint entry at `:717` | Add the §5.7 custom manager and its `deps` typing. Add one rule, `matchDepNames: ["bun"]` with `groupName: "bun"`, so that both `packageManager: bun@…` pins (root and `scripts/commits`) move in one PR and `TestPluginManifests`' equality holds. Both pins are CI-only and keep their `ci` type. Only if open item 3 adds `@opencode/plugin`, add `matchDepNames: ["@opencode/plugin"]` typed `deps`, matching by name and never by file, because `renovateApply` rejects unmodelled `match*` keys (`pins_test.go:923-931`). The plan checks which manager owns the root pin with `bunx renovate-config-validator` and a `TestRenovateTypesCIOnlyUpdates` case |
| release-please | `extra-files`: `chart/Chart.yaml`, `docs/deployment.md`, `docs/examples/flux.yaml` | Repath both `SKILL.md` entries; add `agent-plugin/.claude-plugin/plugin.json` and `package.json` as `{"type":"json","path":…,"jsonpath":"$.version"}` |
| Tasks | root `smoke`; `repo:docker`, `repo:chart:deps`, `repo:helm`; `tricorder:skills:sync`; `tricorder:examples:check` (it renders the chart) and its call in `taskfile.yml:23` | `.taskfiles/go.yml:48-49` excludes; `generate:check` paths (§5.7); add `repo:plugin:test` and `tricorder:generate` (§5.7). The root `build` task stays (it doesn't build the image) |
| Pin tests | `tricorderPinREs` image and chart patterns, the `flux.yaml` file pattern (`pins_test.go:275-283`); `docs/mcp-server.md` and `docs/deployment.md` in the repo path list (`:370`) | Add `github:jacaudi/tricorder#v(\d+\.\d+\.\d+)` to `tricorderPinREs`, used only if open item 5's fallback applies |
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
  - without `use-modern-go`, the §5.3 behavior is seen where open item 4 says;
  - after the documented `skills add`, the skill list holds `tricorder-lint`, `go-standards` and
    `use-modern-go`.
- This grep returns nothing:

  ```bash
  git grep -nE 'skillserver|internal/skills|tricorder mcp|TRICORDER_MCP|skill://|ghcr\.io/jacaudi|charts/tricorder|chart/values|docs/standards/(go-standards|modern-go-guidelines|12-factor-go-mapping)\.md|blob/main/RULES\.md|use-modern-go/references|run-tool\.sh|mggsync|skills:sync|hadolint|an MCP server' \
    -- ':!docs/designs' ':!docs/plans' ':!docs/research' ':!CHANGELOG.md' ':!RULES.md' ':!scripts/commits'
  ```

  The excluded paths are:
  - the dated records;
  - the root stub;
  - `scripts/commits`, whose `check.test.ts:22-23` is a verbatim historical commit message kept
    to reproduce a parser bug.

  The repointed GS-113 row no longer names hadolint (§5.5).

## 8. Open questions

The five open items in §5.3. Each has a defined fallback, and the plan's first task settles them.
