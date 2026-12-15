# Skills

This page explains the Agent Skills tricorder ships, how they are checked, and how their files are
generated and kept current.

[`agent-plugin/skills/`](../agent-plugin/skills/) holds go-standards' guidance as
[Agent Skills](https://agentskills.io/specification), one directory per skill. It is the single
source.

| Skill | What it carries |
|---|---|
| [`tricorder-lint`](../agent-plugin/skills/tricorder-lint/SKILL.md) | How to run the lint, read a finding, fix it, and suppress one with a reason; `references/RULES.md` |
| [`go-standards`](../agent-plugin/skills/go-standards/SKILL.md) | An index of go-standards §1–§16, plus the lines that supersede conflicting samber/cc-skills-golang skills; `references/` holds the standards and their two companions |

The standards live only in `agent-plugin/skills/go-standards/references/`; edit them there. The other
files under `references/` are generated: `tricorder-lint/references/RULES.md` is a copy of `RULES.md`,
and `sections/` and `rules/` are pieces of the standards and of `RULES.md`. After editing a source, run
`go test -run TestSkillReferencesAreCurrent ./internal/repo -update` and commit the copies;
`TestSkillReferencesAreCurrent` fails while they differ.

A link from a skill file to anything outside its skill is an absolute
`https://github.com/jacaudi/tricorder/blob/main/<path>` URL, since an installed plugin holds only
`agent-plugin/`; `TestSkillsAreValid` fails on a relative link that leaves its skill.

`validateSkill` in `internal/repo/skillspec_test.go` is the one validator of a skill, and
`TestSkillsAreValid` runs it on every skill directory. It holds each `SKILL.md` to the Agent Skills
specification: the frontmatter `name` equals its directory and follows the name rules,
`description` is 1–1024 characters, `compatibility`, if present, is 1–500, `license` is `MIT`, and
the string fields read as the strings written. A new skill is a new directory under
`agent-plugin/skills/`.

## How the Modern-Go Guidance Is Generated

The source of truth for modern idioms is the Modern Go Guidelines CLI (JetBrains'
[`go-modern-guidelines`](https://github.com/JetBrains/go-modern-guidelines), Apache-2.0). Its
`list --go-version <v>` command prints the guidelines that apply to a Go version, newest first,
and `explain <id>` prints one guideline's details and examples.

`go generate ./...` runs one step, [`internal/gen/mgg`](../internal/gen/mgg/main.go). It downloads
JetBrains' module at the commit of its use-modern-go plugin release (`skillCommit`) into Go's
checksum-verified module cache, runs that module's CLI at the version in the skill's
`scripts/VERSION`, and writes:

- the generated block of [`modern-go-guidelines.md`](../agent-plugin/skills/go-standards/references/modern-go-guidelines.md);
- `agent-plugin/use-modern-go.lock.json`, the commit, the CLI version and the sha256 of each of the
  skill's files, which the OpenCode plugin downloads and checks.

JetBrains' skill is installed alongside: a dependency in Claude Code, and downloaded at the pinned commit by the OpenCode plugin. To bump it: set `skillCommit` to the commit of JetBrains' next plugin release, run `task generate`, then run Task 6 Step 10.3's sandbox install check.

`mgg` lists the guidelines for Go 1.27 (`goVersion`), the newest the CLI knows, and also for Go 9.99:
if that list has an id the 1.27 list lacks, it fails and says to raise `goVersion`. The download needs
the network once. The output has no dates and a fixed order, so a second run changes nothing.
`task generate:check` (part of `task ci`) runs `go generate ./...` and fails on any difference.
