# Using tricorder

This page is a task guide: keep tricorder's lint running in your Go repository after the
[Quick Start](../README.md#quick-start): upgrade it, point your editor at it, run the
whole-module checks, and configure it.

## Upgrade

[`examples/custom-gcl.yml`](examples/custom-gcl.yml) pins the tricorder release in its plugin `version:` line. To upgrade,
change that line in your `.custom-gcl.yml` and the `@vX` of your `tricorder module` line
together.

Each release also names the golangci-lint it is built and tested with, in the top-level `version:`
of its `examples/custom-gcl.yml`. Set your top-level `version:` to that one and install that
golangci-lint: the plugin's modules override the host's in the build, so an older host is
silently built against newer modules than it was released with. Copy `config/golangci.yml` again
from the same release, since its settings assume that golangci-lint. Then set goimports
`local-prefixes` to your module path again, with any other edits you made, and rebuild with
`golangci-lint custom`.

`golangci-lint custom` clones golangci-lint, at the top-level `version:` of `.custom-gcl.yml`,
over the network on every build.

## Point Your Editor at `bin/custom-gcl`

Point your editor's golangci-lint at `bin/custom-gcl`: the stock binary fails with
`plugin "tricorder" not found`.

## Run the Whole-Module Checks

Run `tricorder module` from the module root with the repo's `run.build-tags`, because it sees
only the files the build selects. `--help` lists its flags. Each setting is a flag, an environment
variable or a key of the [config file](#config-file); a flag wins over the variable,
the variable over the file:

| Flag | Environment variable | File key | Meaning |
|---|---|---|---|
| `--tags` | `TRICORDER_MODULE_TAGS` | `module.tags` | Build tags to load the module with, comma separated; use your linter's `run.build-tags` |
| `--disable` | `TRICORDER_MODULE_DISABLE` | `module.disable` | Rules to switch off, comma separated |
| `--format` | `TRICORDER_MODULE_FORMAT` | `module.format` | `text` (the default), `json` or `sarif` |
| `--json` | — | — | Shorthand for `--format json` |

It exits 0 with no findings, 1 with findings or a failure (an unreadable or unparsable config
file included), and 2 on a usage error (a bad flag, variable or file value included).

## Config File

tricorder reads its settings from flags, then `TRICORDER_*` environment variables, then a file
in the working directory, then its defaults; the first that sets a key wins. The file is
`config.yaml`, `config.yml`, `config.json` or `config.toml`; every other `config.*` file is
ignored. When several of them exist, Viper reads the first in the order `config.json`,
`config.toml`, `config.yaml`, `config.yml`. `mcp.*` keys are [`tricorder mcp`'s](mcp-server.md) and `module.*` keys are
[`tricorder module`'s](#run-the-whole-module-checks);
each command reads only its own section, so a bad value in the other one never stops it. A config
file that cannot be read or parsed exits 1; a value that does not decode or validate exits 2.

```yaml
mcp:
  addr: "8787"
module:
  tags: [integration, e2e]
```

[`examples/config.yaml`](examples/config.yaml) shows every key with its meaning.
[`examples/taskfile.yml`](examples/taskfile.yml) and
[`examples/github-actions.yml`](examples/github-actions.yml) run the lint and the whole-module
checks from Task and from GitHub Actions; the workflow uploads the module findings as SARIF.

## Suppress or Disable a Rule

[`RULES.md`](../RULES.md) lists every rule, where it comes from and what enforces it, and how to
suppress or disable one.

[← Back to README](../README.md)
