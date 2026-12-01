# Using tricorder

This page is a task guide: keep tricorder's lint running in your Go repository after the
[Quick Start](../README.md#quick-start): upgrade it, point your editor at it, and run the
whole-module checks.

## Upgrade

`config/custom-gcl.yml` pins the tricorder release in its plugin `version:` line. To upgrade,
change that line in your `.custom-gcl.yml` and the `@vX` of your `tricorder module` line
together, then rebuild with `golangci-lint custom`.

`golangci-lint custom` clones golangci-lint, at the top-level `version:` of `.custom-gcl.yml`,
over the network on every build.

## Point Your Editor at `bin/custom-gcl`

Point your editor's golangci-lint at `bin/custom-gcl`: the stock binary fails with
`plugin "tricorder" not found`.

## Run the Whole-Module Checks

Run `tricorder module` from the module root with the repo's `run.build-tags`, because it sees
only the files the build selects. `--help` lists its flags. Each setting is a flag, an environment
variable or a key of the [config file](mcp-server.md#config-file); a flag wins over the variable,
the variable over the file:

| Flag | Environment variable | File key | Meaning |
|---|---|---|---|
| `--tags` | `TRICORDER_MODULE_TAGS` | `module.tags` | Build tags to load the module with, comma separated; use your linter's `run.build-tags` |
| `--disable` | `TRICORDER_MODULE_DISABLE` | `module.disable` | Rules to switch off, comma separated |
| `--format` | `TRICORDER_MODULE_FORMAT` | `module.format` | `text` (the default), `json` or `sarif` |
| `--json` | — | — | Shorthand for `--format json` |

It exits 0 with no findings, 1 with findings or a failure (an unreadable or unparsable config
file included), and 2 on a usage error (a bad flag, variable or file value included).

## Suppress or Disable a Rule

[`RULES.md`](../RULES.md) lists every rule, where it comes from and what enforces it, and how to
suppress or disable one.

[← Back to README](../README.md)
