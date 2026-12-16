# tricorder

A [golangci-lint](https://golangci-lint.run) v2 plugin, a baseline lint config
and a whole-module checker that report drift from personal Go standards, modern
Go idioms and the upstream Go canon. It is not a standalone linter: its rules
run inside a golangci-lint binary you build with `golangci-lint custom`.

> [!WARNING]
> **Agentically generated.** This codebase was produced through agentic,
> spec-driven development: each feature began as a written design and
> implementation spec, then a coding agent executed the plan under human
> review. Tests, code review, and CI gates apply as they would for any
> project, but the authorship pattern is not a single human contributor —
> keep that in mind when evaluating fit for your environment.

## What It Does

You copy tricorder's baseline config into a Go repository, build a
golangci-lint binary with the tricorder plugin in it, and lint as usual. Each
finding names its rule and the standard behind it, and [`RULES.md`](agent-plugin/skills/tricorder-lint/references/RULES.md)
traces every rule to its source. A second command, `tricorder module`, checks
what a per-package linter cannot see, such as an exported interface with one
implementation.

## Features

- **Baseline config** — `config/golangci.yml`, the golangci-lint v2 settings the
  rules build on.
- **tricorder plugin** — one analyzer per rule, run by golangci-lint; a modern
  idiom is only asked of a file whose Go version has it. Switch a rule off with
  the plugin's `disable` setting.
- **Whole-module rules** — `tricorder module` loads the whole module and reports
  as text, JSON or SARIF.
- **Traceable findings** — every rule in `RULES.md` names its source: the
  go-standards section, Effective Go, or an upstream style guide.
- **Agent plugin** — the tricorder-lint and go-standards skills for Claude Code and OpenCode, with
  JetBrains' use-modern-go installed as a prerequisite; see [Agent plugin](docs/skills.md).

## Quick Start

You need Go 1.26 or later, golangci-lint v2 on `PATH`, and the network:
`golangci-lint custom` clones golangci-lint v2.15.0 on every build.

In the repository you want to lint:

<!-- x-release-please-start-version -->
```bash
git clone https://github.com/jacaudi/tricorder.git ../tricorder
cp ../tricorder/docs/examples/custom-gcl.yml .custom-gcl.yml
cp ../tricorder/config/golangci.yml .golangci.yml
golangci-lint custom                     # builds bin/custom-gcl
bin/custom-gcl run ./...
go run github.com/jacaudi/tricorder/cmd/tricorder@v1.1.0 module --tags <the repo's run.build-tags>
```
<!-- x-release-please-end -->

Not optional: in `.golangci.yml`, set goimports `local-prefixes` to your module
path; it ships set to tricorder's. Run `bin/custom-gcl`, not the stock
`golangci-lint`, which fails with `plugin "tricorder" not found`.

The copied config pins tricorder `v1.1.0`. <!-- x-release-please-version -->
[Usage](docs/usage.md) covers upgrades, editor setup, and `tricorder module`'s
flags and exit codes.

It worked when both lint commands exit 0 on a clean repo, or print findings
that name their rule:

```text
cobra.go:8:3: cobrarune: Run swallows errors; use RunE and return the error (go-standards §6) (tricorder)
```

## Install the Agent Plugin

Optional. The plugin gives a coding agent the standards and the rule list as skills. In Claude Code,
add JetBrains' marketplace first, because tricorder depends on its plugin:

```text
/plugin marketplace add JetBrains/go-modern-guidelines
/plugin marketplace add jacaudi/tricorder
/plugin install tricorder@tricorder
```

In OpenCode:

<!-- x-release-please-start-version -->
```bash
opencode plugin add 'github:jacaudi/tricorder#v1.1.0'
```
<!-- x-release-please-end -->

The OpenCode line names the exact release; each release PR updates it. To upgrade, re-run
`opencode plugin add` with the new tag. On first start the OpenCode plugin downloads JetBrains' use-modern-go skill and caches it; if that
fails, the plugin shows as failed with the reason. [Agent plugin](docs/skills.md) has the details.

## How It Works

![tricorder's parts: the golangci-lint plugin and baseline config, tricorder module, and the agent plugin with its skills.](docs/images/architecture.svg)

| Component | Where | Role |
|---|---|---|
| Baseline config | `config/golangci.yml` | The golangci-lint v2 settings a repo copies |
| Plugin | `plugin/`, `internal/analyzers/` | One analyzer per rule, built into `bin/custom-gcl` |
| `tricorder module` | `cmd/tricorder/`, `internal/modrules/` | Rules that need the whole module |
| Rules and standards | `agent-plugin/skills/tricorder-lint/references/RULES.md`, `agent-plugin/skills/go-standards/references/` | The source of every rule; the standards live only in the go-standards skill |

### Stability

tricorder follows [Semantic Versioning 2.0.0](https://semver.org/). From 1.0.0
every 1.x release keeps this [public API](https://semver.org/#spec-item-5):

- the linter name `tricorder` that `//nolint:tricorder` names, the rule names
  in RULES.md's [analyzer](agent-plugin/skills/tricorder-lint/references/RULES.md#tricorder-analyzers) and
  [module](agent-plugin/skills/tricorder-lint/references/RULES.md#tricorder-module-rules) tables, and the `<rule>: ` prefix
  of each finding's text;
- the plugin import path `github.com/jacaudi/tricorder/plugin` and its settings
  `disable` and `application`;
- the command path `github.com/jacaudi/tricorder/cmd/tricorder`, and its config
  file in the working directory: `config.yaml`, `config.yml`, `config.json` or
  `config.toml`;
- `tricorder module`'s flags `--tags`, `--disable` and `--format`, also read as
  `TRICORDER_MODULE_<FLAG>` and `module.<flag>`, and `--json`; its `text`,
  `json` and `sarif` formats; its exit codes 0, 1 and 2; and its directive
  `//tricorder:ignore <rule>[,<rule>] // <why>`;
- the agent plugin's names: marketplace and plugin `tricorder`, OpenCode package `opencode-tricorder`,
  and the skills `tricorder-lint` and `go-standards`.

Which code a rule reports is not part of this API: a new rule ships in a
[minor release](https://semver.org/#spec-item-7), and a fix that makes a rule
report more can ship in a [patch](https://semver.org/#spec-item-6); either can
fail a CI run that passed before. Removing or renaming anything above is a
[major release](https://semver.org/#spec-item-8), under the module path
`github.com/jacaudi/tricorder/v2` that
[Go's import compatibility rule](https://go.dev/ref/mod#major-version-suffixes)
requires. Before 1.0.0, [anything may change](https://semver.org/#spec-item-4).

1.1.0 removed `tricorder mcp`, the container image and the Helm chart, which 1.0.0 listed here.
The Go import API did not change, so the removal shipped as a minor release; the published 1.0.0
image and chart stay available.

## Documentation

**Use**

- [Usage](docs/usage.md) — upgrade, editor setup, configuration, and
  `tricorder module` flags and exit codes.
- [Rules](agent-plugin/skills/tricorder-lint/references/RULES.md) — every rule, its source, what enforces it, and how to
  suppress it.
- [Agent plugin](docs/skills.md) — the Claude Code and OpenCode plugin, its skills, and how they
  are generated.

**Standards**

- [Go Coding Standards](agent-plugin/skills/go-standards/references/go-standards.md) — go-standards, the
  canonical copy the rules check.
- [Modern Go Guidelines](agent-plugin/skills/go-standards/references/modern-go-guidelines.md) — JetBrains'
  guideline list plus local deltas.
- [12-Factor App → Go Mapping](agent-plugin/skills/go-standards/references/12-factor-go-mapping.md) — each
  factor's idiomatic Go implementation.
- [Moved Standards](docs/proposed/standards-moved.md) — where the once-proposed
  standards went.

**Develop**

- [Development](docs/development.md) — tools, `task ci`, the repository layout,
  and adding a rule.
- [Roadmap](docs/roadmap.md) — what is done, what is next, and the maintenance
  procedures.

## Credits

- **JetBrains** — the `use-modern-go` skill and the
  [Modern Go Guidelines](https://github.com/JetBrains/go-modern-guidelines) CLI
  (Apache-2.0), installed alongside: a Claude Code plugin dependency, and downloaded at a pinned
  commit by the OpenCode plugin.
- **The Go team** — Effective Go, Go Code Review Comments, Go Doc Comments and
  Go Test Comments (CC BY 4.0), the canon behind many rules.
- **Google** and **Uber** — their Go style guides (CC BY 3.0 and CC BY 4.0).
- **[golangci-lint](https://golangci-lint.run)** — the module plugin system the
  plugin runs in.

## License

[MIT](LICENSE) © 2026 jacaudi
