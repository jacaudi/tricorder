# go-tricorder

A golangci-lint plugin and baseline config that scan Go code for drift from personal Go standards,
modern Go idioms, and the upstream idiomatic-Go canon.

## Quick Start

In the repository you want to lint. `config/custom-gcl.yml` fetches go-tricorder `v0.1.0`, which
resolves once the module is published; until then, replace its `version: v0.1.0` line with
`path: <absolute path to your go-tricorder checkout>`.

```bash
cp <go-tricorder>/config/custom-gcl.yml .custom-gcl.yml
cp <go-tricorder>/config/golangci.yml .golangci.yml   # then set goimports local-prefixes to your module
golangci-lint custom                                   # builds bin/custom-gcl
bin/custom-gcl run ./...
```

Point your editor's golangci-lint integration at `bin/custom-gcl`. The stock `golangci-lint`
binary cannot load this config: it fails with `plugin "tricorder" not found`.

## Prerequisites

- Go 1.26 or later (the module's `go` directive is 1.26.0; developed on Go 1.27.1).
- golangci-lint v2 on `PATH`, to run `golangci-lint custom`. It builds golangci-lint v2.14.0
  with the plugin, and clones golangci-lint over the network on every build.
- [Task](https://taskfile.dev) 3.x, yq v4, and govulncheck for `task ci`.

## Examples

`e2e/testdata/current/` is a fixture module on which every rule fires once, with the expected
findings in `e2e/testdata/current/expected.txt`. The corrected go-standards code examples live in
`docs/proposed/snippets/`.

## Architecture

```
go-tricorder/
  analyzers/<rule>/    one go/analysis analyzer per rule
  internal/gover/      Go-version gate for idiom rules
  internal/scope/      which files a rule inspects (generated files never; tests per rule)
  internal/typeident/  named-type identity through aliases; error-implementing and nillable types
  internal/enumident/  sequential iota enum detection (design D30)
  internal/cobraident/ cobra command and handler identification
  internal/flagident/  pflag flag-definer identification
  internal/varident/   the one value a local variable is assigned
  internal/constident/ constant values of expressions
  internal/objident/   predeclared identifiers and package-level functions a call denotes
  internal/testident/  calls on the testing package's types; testify's assertion packages; calls that stop a test
  internal/panicident/ functions that recover a panic, and the Must* functions allowed to panic
  internal/exprident/  effect-free expressions, their equality, address-taking, and message text
  internal/stmtident/  index loops and statement lists the idiom rules share
  internal/ctorident/  library constructors, for the rules that police what they start
  internal/ifaceident/ methods that satisfy an interface declared in an imported package
  tricorder.go         All(): the registry; Select(): All minus disabled rules
  plugin/              golangci-lint module plugin "tricorder"
  config/              golangci.yml baseline, custom-gcl.yml template, fleet-floor snapshot
  e2e/                 end-to-end tests through the real custom binary
  RULES.md             every rule: source, enforcer, status
  docs/                design, roadmap, research, proposed reference-doc corrections
```

The baseline enables maintained linters for the rules they already enforce and adds the
`tricorder` plugin only for the gaps. See `RULES.md` for which is which, and
`docs/designs/2026-09-27-go-tricorder-design.md` for why.

## Rules and suppression

The fifty-seven tricorder rules are listed in `RULES.md` under "go-tricorder analyzers".
golangci-lint reports all of them as the linter `tricorder`, with the rule ID as a message prefix:

```
file.go:7:2: cobrarune: Run swallows errors; use RunE and return the error (go-standards §6) (tricorder)
```

- **Suppress one finding:** `//nolint:tricorder // <rule>: <why>`. This silences every tricorder
  rule on that node. `//nolint:<rule>` does not work: golangci-lint warns "unknown linters" and
  keeps the finding.
- **Suppress one rule by text:** `linters.exclusions.rules: [{linters: [tricorder], text: "^<rule>: "}]`.
- **Switch a rule off for a repo:** `disable: [<rule>]` under
  `linters.settings.custom.tricorder.settings`. An unknown rule name fails the run (exit 3).

## Installation

Build the custom binary from this repository:

```bash
task go:gcl:build   # bin/custom-gcl; rebuilt only when .custom-gcl.yml, go.mod, go.sum or Go sources change
```

Measured `golangci-lint custom` build times (Go 1.27.1, Apple Silicon):

| Build | Command | Time |
|---|---|---|
| Cold | `GOCACHE=$(mktemp -d) golangci-lint custom` | 12.3 s |
| Warm | `golangci-lint custom` | 6.2 s |

## Contributing

- `task ci` runs everything CI runs: format, tidy, lint (through `bin/custom-gcl`), govulncheck,
  race-enabled tests, the fleet-floor superset check, and the end-to-end suite.
- A new rule is a new `analyzers/<rule>/` package plus one line in `All()` in `tricorder.go`, and
  its row in `RULES.md`, all in one commit.
- Bumping golangci-lint moves `.custom-gcl.yml`, `config/custom-gcl.yml`, the `x/tools`
  requirement in `go.mod` and the constants in `pins_test.go` together (`docs/roadmap.md`,
  Maintenance).
