# go-tricorder

A [golangci-lint](https://golangci-lint.run) v2 module plugin, `tricorder`, plus a baseline lint
config. Together they scan Go code for drift from personal Go standards, from modern Go idioms
and from the upstream idiomatic-Go canon.

The baseline config, `config/golangci.yml`, enables maintained linters for the rules they already
enforce. The plugin adds one analyzer per rule, for the gaps. [`RULES.md`](RULES.md) lists every
rule: where it comes from, what enforces it and its status. The standards themselves live in
[`docs/standards/`](docs/standards/): this repository holds the canonical copy.

## Quick start

Run these in the repository you want to lint:

```bash
cp <go-tricorder>/config/custom-gcl.yml .custom-gcl.yml
cp <go-tricorder>/config/golangci.yml .golangci.yml   # then set goimports local-prefixes to your module
golangci-lint custom                                   # builds bin/custom-gcl
bin/custom-gcl run ./...
```

`config/custom-gcl.yml` pins the current go-tricorder release, `v0.5.0`. To upgrade, change the
plugin's `version:` line to a newer tag, and bump the `@vX` of your taskfile's `tricorder-module`
line with it.

Point your editor's golangci-lint integration at `bin/custom-gcl`. The stock `golangci-lint`
binary fails with `plugin "tricorder" not found`.

You need Go 1.26 or later and golangci-lint v2 on `PATH`. `golangci-lint custom` builds
golangci-lint v2.14.0 with the plugin and clones it over the network on every build.

A finding names the linter `tricorder` and starts with the rule ID:

```
cobra.go:8:3: cobrarune: Run swallows errors; use RunE and return the error (go-standards §6) (tricorder)
```

## Suppress or disable a rule

- **One finding:** `//nolint:tricorder // <rule>: <why>`. `//nolint:<rule>` does not work.
- **One rule by text:**
  `linters.exclusions.rules: [{linters: [tricorder], text: "^<rule>: "}]`.
- **One rule for a repo:** `disable: [<rule>]` under `linters.settings.custom.tricorder.settings`.
  An unknown name fails the run with exit code 3 and lists the valid rules.

## tricorder-module

A golangci-lint plugin sees one package at a time, so it cannot count an interface's
implementations. `tricorder-module` is a second command that loads the whole module and runs the
rules that need that view: [`singleimpl`](RULES.md#tm-singleimpl),
[`localiface`](RULES.md#tm-localiface), [`modalias`](RULES.md#tm-modalias),
[`geninst`](RULES.md#tm-geninst), [`onemock`](RULES.md#tm-onemock) and
[`ifaceowner`](RULES.md#tm-ifaceowner). Run it from the module root, with the version pinned in your
taskfile:

```bash
go run github.com/jacaudi/tricorder/cmd/tricorder-module@v0.5.0 --tags <the repo's run.build-tags>
```

It takes no arguments and sees only the files the build configuration selects (`--tags`,
GOOS/GOARCH), so an implementation, reference or instantiation in an excluded file is invisible:
pass the repo's `run.build-tags`. Other flags are `--disable <rule>[,<rule>]`,
`--format text|json|sarif` and `--json`. It exits 0 with no findings, 1 with findings or a
failure, and 2 on a usage error. Suppress a finding with `//tricorder:ignore <rule> // <why>`,
trailing, or alone on the line above; the reason is required.

## Skills

[`skills/`](skills/) holds go-standards' guidance as [Agent Skills](https://agentskills.io/specification),
one directory per skill. It is the single source: the Claude Code plugin and `tricorder-mcp` both
serve it.

| Skill | What it carries |
|---|---|
| [`tricorder-lint`](skills/tricorder-lint/SKILL.md) | How to run the lint, read a finding, fix it, and suppress one with a reason; `references/RULES.md` |
| [`go-standards`](skills/go-standards/SKILL.md) | An index of go-standards §1–§17; `references/` holds the standards and their two companions |
| [`use-modern-go`](skills/use-modern-go/SKILL.md) | JetBrains' `use-modern-go` skill, vendored: it runs the Modern Go Guidelines CLI for the idioms a Go version allows |

To use them in Claude Code, install the plugin from this repository's marketplace:

```text
/plugin marketplace add jacaudi/tricorder
/plugin install go-tricorder@go-tricorder
```

`.claude-plugin/plugin.json` names the plugin and points at `./skills/`; `.claude-plugin/marketplace.json`
lists that one plugin with source `./`. `claude plugin validate . --strict` checks both. The plugin's
`version` is the next release: bump it with each release tag (a set `version` pins users to it).

The files under `skills/*/references/` are byte-for-byte copies of `RULES.md` and
`docs/standards/*.md`. Edit the source, then run
`go test -run TestSkillReferencesAreCurrent -update .` and commit the copies;
`TestSkillReferencesAreCurrent` fails while they differ. `TestSkillsAreValid` holds each
`SKILL.md` to the Agent Skills specification: the frontmatter `name` equals its directory and
follows the name rules, `description` is 1–1024 characters, and every relative link resolves
inside the skill directory.

`skills/skills.go` is package `skills`, which embeds every skill file as `skills.FS` so that
`tricorder-mcp` can serve them. It is a second public package beside `plugin`, deliberate because
the skills are the product (a justified §2 variation, like `docs/standards/snippets/`).

### How the modern-Go guidance is generated

The source of truth for modern idioms is the Modern Go Guidelines CLI (JetBrains'
[`go-modern-guidelines`](https://github.com/JetBrains/go-modern-guidelines), Apache-2.0), which
ships inside its Claude Code plugin. Its `list --go-version <v>` subcommand prints the guideline
IDs that apply to a Go version, and `explain <id>` prints one guideline's details and examples.
Two tasks copy what it provides into this repository, and both find the newest installed plugin
the same way (`scripts/mgg-plugin.sh`):

- `task docs:mgg` regenerates the dated snapshot block of
  [`docs/standards/modern-go-guidelines.md`](docs/standards/modern-go-guidelines.md) from
  `list --go-version 1.27`; `skills/go-standards/references/` carries that file.
- `task skills:mgg` re-copies the plugin's `use-modern-go` skill into `skills/use-modern-go/` and
  rewrites its `PROVENANCE.md` (upstream, plugin and CLI versions, date, changes). The copy is
  unmodified; `LICENSE` is upstream's Apache-2.0 text and the upstream repository ships no
  NOTICE file. Run both after a plugin update, then
  `go test -run TestSkillReferencesAreCurrent -update .` and commit.

## Development

`task ci` runs everything CI runs: format, tidy, lint through `bin/custom-gcl`, govulncheck,
race-enabled tests and the end-to-end suite. It needs [Task](https://taskfile.dev) 3.x, yq v4,
govulncheck and yamllint.

A new rule is an `internal/analyzers/<rule>/` package, one line in `All()` in
`internal/analyzers/analyzers.go`, and its row
in `RULES.md`, all in one commit. A module-wide rule is an `internal/modrules/<rule>/` package and
one line in `modrules.All()` instead. The public packages are `plugin` (what golangci-lint
imports) and `skills` (the embedded skills, a second justified §2 variation: the skills are the product, see
Skills); everything else is `internal/` (go-standards §2). `docs/standards/snippets/` holds the
standard's compiled reference code, kept beside the text it illustrates (a justified §2 variation). The rule's `Doc` is its description: one sentence, a blank
line, then the detail. Both `RULES.md` generated tables come from the `Doc` titles, so run
`go test -run TestRulesTableIsCurrent -update .` after changing one.

The design is in
[`docs/designs/2026-09-27-go-tricorder-design.md`](docs/designs/2026-09-27-go-tricorder-design.md);
what is done and what is next is in [`docs/roadmap.md`](docs/roadmap.md).
