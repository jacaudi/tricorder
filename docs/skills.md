# Skills

This page explains the Agent Skills tricorder ships, how they are checked, and how their files are
generated and kept current.

[`internal/skills/`](../internal/skills/) holds go-standards' guidance as
[Agent Skills](https://agentskills.io/specification), one directory per skill. It is the single
source, and [`tricorder mcp`](mcp-server.md) is the only thing that serves it.

| Skill | What it carries |
|---|---|
| [`tricorder-lint`](../internal/skills/tricorder-lint/SKILL.md) | How to run the lint, read a finding, fix it, and suppress one with a reason; `references/RULES.md` |
| [`go-standards`](../internal/skills/go-standards/SKILL.md) | An index of go-standards §1–§16, plus the lines that supersede conflicting samber/cc-skills-golang skills; `references/` holds the standards and their two companions |
| [`use-modern-go`](../internal/skills/use-modern-go/SKILL.md) | JetBrains' Modern Go Guidelines skill, unmodified, with its `scripts/` wrapper; `references/` holds `guidelines.md`, the index of every guideline with the Go version it applies from, and one file per guideline |

The files under `internal/skills/{tricorder-lint,go-standards}/references/` are copies of `RULES.md`
and `docs/standards/*.md` without a page's trailing `[← Back to README]` line, which would point
outside an installed skill. Edit the source, then run
`go test -run TestSkillReferencesAreCurrent ./internal/repo -update` and commit the copies;
`TestSkillReferencesAreCurrent` fails while they differ.

`internal/skillserver` is the one validator of a skill: `tricorder mcp` refuses to start on a skill
that fails it, and `TestSkillsAreValid` builds the same catalog from `skills.FS`. It holds each
`SKILL.md` to the Agent Skills specification: the frontmatter `name` equals its directory and follows
the name rules, `description` is 1–1024 characters, the string fields read as the strings written,
and every relative link outside code (inline, with or without a title, or a reference definition)
resolves to a file inside the skill directory.

`internal/skills/skills.go` is package `skills`, which embeds every skill file as `skills.FS` so
that `tricorder mcp` can serve them. A new skill is a new directory there and its name on the
`//go:embed` line; `TestSkillsFSHoldsEveryFile` fails until it is listed.

## How the Modern-Go Guidance Is Generated

The source of truth for modern idioms is the Modern Go Guidelines CLI (JetBrains'
[`go-modern-guidelines`](https://github.com/JetBrains/go-modern-guidelines), Apache-2.0). Its
`list --go-version <v>` command prints the guidelines that apply to a Go version, newest first,
and `explain <id>` prints one guideline's details and examples.

The `use-modern-go` skill is JetBrains' own, unmodified: `SKILL.md` and `scripts/` (`run-tool.sh`,
`run-tool.ps1`, `VERSION`) are byte for byte the files of the plugin; only `LICENSE`,
`PROVENANCE.md` (which records the sha256 of each upstream file; `TestVerbatimFilesMatchProvenance`
recomputes them) and `references/` are ours. `.gitattributes` marks `internal/skills/**` `-text`, so
no checkout rewrites their bytes. `go generate ./...` runs one step,
[`internal/gen/mgg`](../internal/gen/mgg/main.go), which runs JetBrains' own wrapper,
`sh internal/skills/use-modern-go/scripts/run-tool.sh`, for `list` and for `explain <id>` of every
listed guideline, and writes from that one run:

- `internal/skills/use-modern-go/references/guidelines.md`, the list with the Go version each
  guideline applies from, and `references/<id>.md` for every guideline;
- the generated block of [`docs/standards/modern-go-guidelines.md`](standards/modern-go-guidelines.md),
  which `internal/skills/go-standards/references/` carries a copy of.

The CLI version is the one in the skill's `scripts/VERSION` and nowhere else; `mgg` fails if the
wrapper's `--version` reports another (a `GO_MODERN_GUIDELINES_DEV` build, say). The wrapper installs
that version into `~/.cache/go-modern-guidelines` on its first run, which needs the network and a
Go toolchain; later runs are offline. `mgg` lists the guidelines for Go 1.27 (`goVersion`), the newest
the CLI knows, so `references/` holds all of them, and also for Go 9.99: if that list has
an id the 1.27 list lacks, it fails and says to raise `goVersion`.

The output has no dates and a fixed order, so a second run changes nothing. `task generate:check`
(part of `task ci`) runs `go generate ./...` and fails on any difference.

To take a newer plugin version, install the plugin and run `task skills:sync`: it re-copies the
skill's upstream files from the newest plugin in Claude Code's plugin cache and rewrites
`PROVENANCE.md` (with the plugin and CLI versions, Apache-2.0 §4(b), and each file's sha256),
building the new tree beside the old and swapping it in, so a failed run changes nothing. It fails
if the plugin's skill directory ships a NOTICE file. It is not a `go:generate` step: it needs the
plugin on the machine, and it replaces the scripts the generator runs. Then run `go generate ./...`,
then `go test -run TestSkillReferencesAreCurrent ./internal/repo -update`, and commit.

[← Back to README](../README.md)
