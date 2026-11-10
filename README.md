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

[`internal/skills/`](internal/skills/) holds go-standards' guidance as
[Agent Skills](https://agentskills.io/specification), one directory per skill. It is the single
source, and [`tricorder-mcp`](#mcp-server) is the only thing that serves it.

| Skill | What it carries |
|---|---|
| [`tricorder-lint`](internal/skills/tricorder-lint/SKILL.md) | How to run the lint, read a finding, fix it, and suppress one with a reason; `references/RULES.md` |
| [`go-standards`](internal/skills/go-standards/SKILL.md) | An index of go-standards §1–§17; `references/` holds the standards and their two companions |
| [`use-modern-go`](internal/skills/use-modern-go/SKILL.md) | JetBrains' Modern Go Guidelines skill, unmodified, with its `scripts/` wrapper; `references/` holds one file per guideline for the Go version a repository targets |

The files under `internal/skills/{tricorder-lint,go-standards}/references/` are byte-for-byte copies
of `RULES.md` and `docs/standards/*.md`. Edit the source, then run
`go test -run TestSkillReferencesAreCurrent -update ./internal/repo` and commit the copies;
`TestSkillReferencesAreCurrent` fails while they differ.

`internal/skillserver` is the one validator of a skill: `tricorder-mcp` refuses to start on a skill
that fails it, and `TestSkillsAreValid` builds the same catalog from `skills.FS`. It holds each
`SKILL.md` to the Agent Skills specification: the frontmatter `name` equals its directory and follows
the name rules, `description` is 1–1024 characters, the string fields read as the strings written,
and every relative link resolves to a file inside the skill directory.

`internal/skills/skills.go` is package `skills`, which embeds every skill file as `skills.FS` so
that `tricorder-mcp` can serve them. A new skill is a new directory there and its name on the
`//go:embed` line; `TestSkillsFSHoldsEveryFile` fails until it is listed.

### How the modern-Go guidance is generated

The source of truth for modern idioms is the Modern Go Guidelines CLI (JetBrains'
[`go-modern-guidelines`](https://github.com/JetBrains/go-modern-guidelines), Apache-2.0). Its
`list --go-version <v>` command prints the guidelines that apply to a Go version, newest first,
and `explain <id>` prints one guideline's details and examples.

The `use-modern-go` skill is JetBrains' own, unmodified: `SKILL.md` and `scripts/` (`run-tool.sh`,
`run-tool.ps1`, `VERSION`) are byte for byte the files of the plugin; only `LICENSE`,
`PROVENANCE.md` and `references/` are ours. `go generate ./...` runs two steps, in this order:

1. [`internal/gen/mggsync`](internal/gen/mggsync/main.go) re-copies the skill's upstream files from
   the newest modern-go-guidelines plugin installed in Claude Code's plugin cache and rewrites
   `PROVENANCE.md`. It needs that plugin on the machine, so it is opt-in: CI runs
   `go generate -skip mggsync ./...`, and `TestGenerateCheckSkipsTheOptInStep` keeps that name in
   step with the directive in `skills.go`.
2. [`internal/gen/mgg`](internal/gen/mgg/main.go) runs JetBrains' own wrapper,
   `sh internal/skills/use-modern-go/scripts/run-tool.sh`, for `list` and for `explain <id>` of every
   listed guideline, and writes from that one run:
   - `internal/skills/use-modern-go/references/guidelines.md`, the list with the Go version each
     guideline applies from, and `references/<id>.md` for every guideline;
   - the generated block of [`docs/standards/modern-go-guidelines.md`](docs/standards/modern-go-guidelines.md),
     which `internal/skills/go-standards/references/` carries a copy of.

   The CLI version is the one in the skill's `scripts/VERSION` and nowhere else. The wrapper installs
   that version into `~/.cache/go-modern-guidelines` on its first run, which needs the network and a
   Go toolchain; later runs are offline.

The output has no dates and a fixed order, so a second run changes nothing. `task generate:check`
(part of `task ci`) runs step 2 and fails on any difference. To take a newer guideline set, install
the newer plugin, run `go generate ./...`, then
`go test -run TestSkillReferencesAreCurrent -update ./internal/repo`, and commit.
`internal/skills/use-modern-go/PROVENANCE.md` records the plugin and CLI versions (Apache-2.0 §4(b)).

## MCP server

`tricorder-mcp` serves the [skills](#skills) to MCP clients as the MCP Skills extension
(`io.modelcontextprotocol/skills`, protocol 2026-07-28) defines. It is
[`cmd/tricorder-mcp`](cmd/tricorder-mcp/), built on the official Go SDK
(`github.com/modelcontextprotocol/go-sdk` v1.8.0), with the skills read from `skills.FS`.
`task go:build` writes `bin/tricorder-mcp`, or install it with
`go install github.com/jacaudi/tricorder/cmd/tricorder-mcp@vX.Y.Z`.

**stdio**, the default. A client starts the binary and speaks MCP over its stdin and stdout; the
logs go to stderr, so stdout carries only the protocol:

```bash
claude mcp add tricorder -- /path/to/bin/tricorder-mcp
```

**Streamable HTTP**, when `TRICORDER_MCP_ADDR` is set. The endpoint is `/mcp`, stateless: each
request stands alone, so a restart loses nothing and replicas need no affinity. The logs go to
stdout as JSON.

```bash
TRICORDER_MCP_ADDR=8787 bin/tricorder-mcp
claude mcp add --transport http tricorder http://127.0.0.1:8787/mcp
```

| Variable | Meaning |
|---|---|
| `TRICORDER_MCP_ADDR` | Unset: serve stdio. `8787` or `:8787`: listen on `127.0.0.1:8787`, loopback only. `host:port`: listen on that host. A value that is not `[host:]port` with a port of 1 to 65535 fails at startup, as does a port already in use. |

The listener is plaintext and has no authentication. Loopback is the default so the port is
reachable from this machine only; when you expose it with a `host`, terminate TLS and put
authentication in front of it (an ingress or a proxy). The SDK rejects a request to a loopback
listener whose `Host` header is not loopback (DNS rebinding). SIGINT or SIGTERM stops the listener
and lets in-flight requests finish for up to 10 seconds.

**Listing the skills.** The server declares `capabilities.extensions["io.modelcontextprotocol/skills"]`
and `capabilities.resources` in `server/discover`, and its `instructions` name each skill's
`SKILL.md` URI. A client that implements the extension then calls `skills/list`, which returns one
entry per skill: the `uri` of its `SKILL.md`, its `frontmatter` verbatim as JSON, and a complete
`resources` manifest with each file's `sha256:` digest and size. It reads any file with
`resources/read`; `skills/get` with a `SKILL.md` URI returns one entry. An unknown skill or
resource is error `-32602`. With MCP Inspector:

```bash
npx @modelcontextprotocol/inspector --cli bin/tricorder-mcp --method skills/list
npx @modelcontextprotocol/inspector --cli bin/tricorder-mcp --method skills/get --uri skill://tricorder-lint/SKILL.md
npx @modelcontextprotocol/inspector --cli bin/tricorder-mcp --method resources/read --uri skill://tricorder-lint/references/RULES.md
```

For HTTP, pass `http://127.0.0.1:8787/mcp --transport http` instead of the binary.

The server holds the skills in memory, read from the embedded `skills.FS` at startup; it refuses to
start on a skill whose frontmatter `name` differs from its directory, whose `SKILL.md` links to a file the skill does not hold, or that exceeds the
extension's limits (512 files, 16 MiB). It also refuses a frontmatter YAML would coerce: `name`,
`description`, `license`, `compatibility`, `allowed-tools`, every `metadata` value and every key must
read as the string written, so quote a plain `yes`, `0755` or `1.0` (the Agent Skills specification
defines those fields as strings; the repository's own skill test builds the same catalog, so it applies the same rules).

**Scripts.** `use-modern-go` ships `scripts/`. They are served and listed in the manifest with their
digests like any other file: `.sh` as `text/x-shellscript`, `.ps1` and `VERSION` as `text/plain`,
`.md` as `text/markdown`. The server only serves; it never runs one, and a host runs a skill's script
only with the user's approval (the extension's security rules).

The Go SDK's dependencies are in this module's `go.mod`, which the golangci-lint plugin build also
reads. That is safe while none of them is newer than golangci-lint's own: `TestGoModPins` holds
every require to that. The reasons and the decisions are in
[`docs/designs/2026-11-10-tricorder-mcp-design.md`](docs/designs/2026-11-10-tricorder-mcp-design.md).

## Development

`task ci` runs everything CI runs: format, tidy, lint through `bin/custom-gcl`, govulncheck,
race-enabled tests, the generated-file check, and the end-to-end suite. It needs
[Task](https://taskfile.dev) 3.x, yq v4, govulncheck and yamllint, and the network (the
generated-file check fetches the modern-Go CLI).

A new rule is an `internal/analyzers/<rule>/` package, one line in `All()` in
`internal/analyzers/analyzers.go`, and its row
in `RULES.md`, all in one commit. A module-wide rule is an `internal/modrules/<rule>/` package and
one line in `modrules.All()` instead. The one public package is `plugin` (what golangci-lint
imports); everything else is `cmd/` or `internal/` (go-standards §2). The repository-level tests live in
`internal/repo`. `docs/standards/snippets/` holds the
standard's compiled reference code, kept beside the text it illustrates (a justified §2 variation). The rule's `Doc` is its description: one sentence, a blank
line, then the detail. Both `RULES.md` generated tables come from the `Doc` titles, so run
`go test -run TestRulesTableIsCurrent -update ./internal/repo` after changing one.

The design is in
[`docs/designs/2026-09-27-go-tricorder-design.md`](docs/designs/2026-09-27-go-tricorder-design.md);
what is done and what is next is in [`docs/roadmap.md`](docs/roadmap.md).
