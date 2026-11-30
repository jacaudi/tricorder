# go-tricorder

A [golangci-lint](https://golangci-lint.run) v2 plugin, a baseline lint config and a whole-module
checker that report drift from personal Go standards, modern Go idioms and the upstream Go canon.

## Quick Start

In the repository you want to lint:

<!-- x-release-please-start-version -->
```bash
cp <go-tricorder>/config/custom-gcl.yml .custom-gcl.yml
cp <go-tricorder>/config/golangci.yml .golangci.yml   # then set goimports local-prefixes to your module
golangci-lint custom                                   # builds bin/custom-gcl
bin/custom-gcl run ./...
go run github.com/jacaudi/tricorder/cmd/tricorder-module@v0.5.0 --tags <the repo's run.build-tags>
```
<!-- x-release-please-end -->

A finding names its rule:

```
cobra.go:8:3: cobrarune: Run swallows errors; use RunE and return the error (go-standards §6) (tricorder)
```

[`RULES.md`](RULES.md) lists every rule, where it comes from and what enforces it, and how to
suppress or disable one.

## Prerequisites

- Go 1.26 or later.
- golangci-lint v2 on `PATH`. `golangci-lint custom` clones golangci-lint v2.14.0 over the network on
  every build.
- To work on go-tricorder itself: [Task](https://taskfile.dev) 3.x, yq v4, govulncheck, yamllint,
  Node.js (`npx`), and the network.

## Architecture

```
config/                  the baseline golangci.yml and custom-gcl.yml that repos copy
plugin/                  the golangci-lint module plugin, tricorder: the one public package
internal/analyzers/      one analyzer per rule, which the plugin runs
cmd/tricorder-module/    the rules that need the whole module (internal/modrules/)
cmd/tricorder-mcp/       an MCP server for the Agent Skills in internal/skills/
docs/standards/          go-standards, the canonical copy; snippets/ is its compiled reference code
                         (kept beside the text it illustrates: a justified §2 variation)
```

A golangci-lint plugin sees one package at a time, so rules such as "an exported interface with one
implementation" run in `tricorder-module` instead. The skills and the server are described in
[`docs/skills.md`](docs/skills.md) and [`docs/mcp-server.md`](docs/mcp-server.md); the design is in
[`docs/designs/2026-09-27-go-tricorder-design.md`](docs/designs/2026-09-27-go-tricorder-design.md).

## Installation

`config/custom-gcl.yml` pins the release, `v0.5.0`. <!-- x-release-please-version --> To upgrade, change its `version:` line and the
`@vX` of your `tricorder-module` line together. Point your editor's golangci-lint at `bin/custom-gcl`:
the stock binary fails with `plugin "tricorder" not found`.

Run `tricorder-module` from the module root with the repo's `run.build-tags`, because it sees only the
files the build selects. `--help` lists its flags; it exits 0 with no findings, 1 with findings or a
failure, and 2 on a usage error.

Build go-tricorder's own binaries into `bin/` with `task build`.

## Contributing

`task ci` runs everything CI runs. A new rule is a package under `internal/analyzers/` (or
`internal/modrules/` for a module-wide rule), one line in its `All()`, and its `RULES.md` row, in one
commit. The rule's `Doc` is one sentence, a blank line, then the detail; the `RULES.md` tables come
from the titles, and `go test -run TestRulesTableIsCurrent ./internal/repo -update` regenerates them. What
is done and what is next is in [`docs/roadmap.md`](docs/roadmap.md).
