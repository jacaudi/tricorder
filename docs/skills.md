# Agent Plugin

This page explains the agent plugin tricorder ships for Claude Code and OpenCode: what it carries,
how to install it, how it is checked, and how its files are generated and kept current.

[`agent-plugin/`](../agent-plugin/) holds go-standards' guidance as
[Agent Skills](https://agentskills.io/specification), one directory per skill under
[`agent-plugin/skills/`](../agent-plugin/skills/). It is the single source.

| Skill | What it carries |
|---|---|
| [`tricorder-lint`](../agent-plugin/skills/tricorder-lint/SKILL.md) | How to run the lint, read a finding, fix it, and suppress one with a reason; `references/RULES.md` |
| [`go-standards`](../agent-plugin/skills/go-standards/SKILL.md) | An index of go-standards §1–§16, plus the lines that supersede conflicting samber/cc-skills-golang skills; `references/` holds the standards and their two companions |

The plugin's names are the marketplace and plugin `tricorder`, the OpenCode package
`opencode-tricorder`, and the skills `tricorder-lint` and `go-standards`. Both skills need
JetBrains' `use-modern-go` skill; the plugin installs it, as the next section says.

## Install

Claude Code. Add JetBrains' marketplace first, because tricorder declares
`modern-go-guidelines@goland-claude-marketplace` as a plugin dependency. Without it, tricorder
installs and then fails to load.

```text
/plugin marketplace add JetBrains/go-modern-guidelines
/plugin marketplace add jacaudi/tricorder
/plugin install tricorder@tricorder
```

OpenCode:

<!-- x-release-please-start-version -->
```bash
opencode plugin add 'github:jacaudi/tricorder#v1.1.0'
```
<!-- x-release-please-end -->

The line names the exact release, and each release PR updates it. To upgrade, re-run
`opencode plugin add` with the new tag.

OpenCode cannot declare JetBrains' skill as a package dependency, so the plugin installs it
itself. On first start it downloads JetBrains' use-modern-go skill from raw.githubusercontent.com
at the commit pinned in
[`agent-plugin/use-modern-go.lock.json`](../agent-plugin/use-modern-go.lock.json). It checks every
file's sha256, then caches the files in `$XDG_CACHE_HOME/opencode-tricorder/use-modern-go/<commit>/`
(falling back to `~/.cache/…`). If that fails, the plugin shows as failed, with the reason, in
OpenCode's plugin list and log, and the next start retries.

## One Copy

The standards live only in `agent-plugin/skills/go-standards/references/`: `go-standards.md`,
`modern-go-guidelines.md` and `12-factor-go-mapping.md`. `RULES.md` lives only at
`agent-plugin/skills/tricorder-lint/references/RULES.md`, and the root `RULES.md` is a stub that
points there, so a finding URL from an older release still lands. `docs/standards/` holds only
`snippets/`, the compiled reference code. Finding URLs are built by `internal/rulesurl`. Edit each
file in its one place.

The other files under `references/` are generated: `sections/` and `rules/` are pieces of the
standards and of `RULES.md`. After editing a source, run
`go test -run TestSkillReferencesAreCurrent ./internal/repo -update` and commit the generated pieces;
`TestSkillReferencesAreCurrent` fails while they differ.

A link from a skill file to anything outside its skill is an absolute
`https://github.com/jacaudi/tricorder/blob/main/<path>` URL, since an installed plugin holds only
`agent-plugin/`; `TestSkillsAreValid` fails on a relative link that leaves its skill.

## What `TestSkillsAreValid` Checks

`validateSkill` in `internal/repo/skillspec_test.go` is the one validator of a skill, and
`TestSkillsAreValid` runs it on every skill directory. It holds each `SKILL.md` to the Agent Skills
specification: the frontmatter `name` equals its directory and follows the name rules,
`description` is 1–1024 characters, `compatibility`, if present, is 1–500, `license` is `MIT`, and
the string fields read as the strings written. A new skill is a new directory under
`agent-plugin/skills/`.

`TestInstallStepsAddJetBrainsMarketplaceFirst` holds the README, this page and `tricorder-lint` to
the install steps above: JetBrains' marketplace is added before tricorder is installed, and the
OpenCode command is present.

## How the Modern-Go Guidance Is Generated

The source of truth for modern idioms is the Modern Go Guidelines CLI (JetBrains'
[`go-modern-guidelines`](https://github.com/JetBrains/go-modern-guidelines), Apache-2.0). Its
`list --go-version <v>` command prints the guidelines that apply to a Go version, newest first,
and `explain <id>` prints one guideline's details and examples.

`./hack/regenerate.sh` (`task generate`) runs one step, [`internal/gen/mgg`](../internal/gen/mgg/main.go). It downloads
JetBrains' module at the commit of its use-modern-go plugin release (`skillCommit`) into Go's
checksum-verified module cache, runs that module's CLI at the version in the skill's
`scripts/VERSION`, and writes:

- the generated block of
  [`modern-go-guidelines.md`](../agent-plugin/skills/go-standards/references/modern-go-guidelines.md);
- `agent-plugin/use-modern-go.lock.json`: the commit, the CLI version and the sha256 of each of the
  skill's files, which the OpenCode plugin downloads and checks.

`skillCommit` is a commit on JetBrains' go-modern-guidelines `main`; the CLI version it installs is
in [`agent-plugin/use-modern-go.lock.json`](../agent-plugin/use-modern-go.lock.json). Renovate opens
a `deps(git-refs)` PR on the 1st of each month that moves `skillCommit` to `main`'s HEAD, and
`./hack/regenerate.sh` regenerates the lock file and the guideline block inside that PR. The PR
never automerges: the reviewer runs the bump check (step 3) before merging. Renovate follows `main`
HEAD, not a plugin release, so a proposed commit may sit between JetBrains releases, and the
reviewer decides whether to take it. A hand bump works the same way:

1. Set `skillCommit` to the commit to pin.
2. Run `./hack/regenerate.sh` (`task generate`), which updates the lock file and the standards block.
3. Run the bump check, an OpenCode install in an isolated sandbox: `env -i` with a private `HOME`
   and private `XDG_*` directories, `opencode plugin add git+file://<checkout>#<branch>`, then
   `opencode serve` on a private port, then `GET /api/skill`. Confirm `use-modern-go` loads.

`mgg` lists the guidelines for Go 1.27 (`goVersion`), the newest the CLI knows, and also for Go
9.99: if that list has an id the 1.27 list lacks, it fails and says to raise `goVersion`. The
download needs the network once. The output has no dates and a fixed order, so a second run changes
nothing. `task generate:check` (part of `task ci`) runs `./hack/regenerate.sh` and fails on any
difference.

[← Back to README](../README.md)
