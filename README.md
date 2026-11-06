# go-tricorder

A [golangci-lint](https://golangci-lint.run) v2 module plugin, `tricorder`, plus a baseline lint
config. Together they scan Go code for drift from personal Go standards, from modern Go idioms
and from the upstream idiomatic-Go canon.

The baseline config, `config/golangci.yml`, enables maintained linters for the rules they already
enforce. The plugin adds one analyzer per rule, for the gaps. [`RULES.md`](RULES.md) lists every
rule: where it comes from, what enforces it and its status.

## Quick start

Run these in the repository you want to lint:

```bash
cp <go-tricorder>/config/custom-gcl.yml .custom-gcl.yml
cp <go-tricorder>/config/golangci.yml .golangci.yml   # then set goimports local-prefixes to your module
golangci-lint custom                                   # builds bin/custom-gcl
bin/custom-gcl run ./...
```

`config/custom-gcl.yml` fetches go-tricorder `v0.1.0`. No release is tagged yet, so replace the
plugin's `version: v0.1.0` line with `path: <absolute path to your go-tricorder checkout>`.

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

## Development

`task ci` runs everything CI runs: format, tidy, lint through `bin/custom-gcl`, govulncheck,
race-enabled tests and the end-to-end suite. It needs [Task](https://taskfile.dev) 3.x, yq v4,
govulncheck and yamllint.

A new rule is an `analyzers/<rule>/` package, one line in `All()` in `tricorder.go`, and its row
in `RULES.md`, all in one commit. The analyzer's `Doc` is its description: one sentence, a blank
line, then the detail. The `RULES.md` analyzer table is generated from the `Doc` titles, so run
`go test -run TestRulesTableIsCurrent -update .` after changing one.

The design is in
[`docs/designs/2026-09-27-go-tricorder-design.md`](docs/designs/2026-09-27-go-tricorder-design.md);
what is done and what is next is in [`docs/roadmap.md`](docs/roadmap.md).
