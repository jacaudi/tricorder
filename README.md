# go-tricorder

go-tricorder is a golangci-lint v2 module plugin, `tricorder`, and a baseline lint config. Together
they scan Go code for drift from personal Go standards, from modern Go idioms, and from the
upstream idiomatic-Go canon.

The baseline config, `config/golangci.yml`, enables maintained linters for the rules they already
enforce. The `tricorder` plugin adds 67 analyzers, one per rule, for the gaps. [`RULES.md`](RULES.md)
says which rule is enforced by what, and
[`docs/designs/2026-09-27-go-tricorder-design.md`](docs/designs/2026-09-27-go-tricorder-design.md)
says why.

## Quick start

Run these in the repository you want to lint:

```bash
cp <go-tricorder>/config/custom-gcl.yml .custom-gcl.yml
cp <go-tricorder>/config/golangci.yml .golangci.yml   # then set goimports local-prefixes to your module
golangci-lint custom                                   # builds bin/custom-gcl
bin/custom-gcl run ./...
```

`config/custom-gcl.yml` fetches go-tricorder `v0.1.0`. No release is tagged yet, so that version
does not resolve. Until it does, replace the plugin's `version: v0.1.0` line with
`path: <absolute path to your go-tricorder checkout>`.

Point your editor's golangci-lint integration at `bin/custom-gcl`. The stock `golangci-lint`
binary cannot load this config: it fails with `plugin "tricorder" not found`.

## Prerequisites

- Go 1.26 or later. The module's `go` directive is 1.26.0; it is tested on Go 1.27.2.
- golangci-lint v2 on `PATH`, to run `golangci-lint custom`. That command builds golangci-lint
  v2.14.0 with the plugin, and clones golangci-lint over the network on every build.
- For `task ci` in this repository: [Task](https://taskfile.dev) 3.x, yq v4 (`task floor:check`),
  govulncheck (`task go:vuln`) and yamllint (`task repo:yaml`, because `.yamllint.yml` exists).

## Examples

- `e2e/testdata/current/` is a fixture module on which every rule fires at least once. Its
  expected tricorder findings, 64 lines, are in `e2e/testdata/current/expected.txt`.
- `e2e/testdata/upstream/` holds one small fixture per upstream style-guide rule (`up<NNN>/`). Its
  golden file, `expected.txt`, lists what the baseline reports there.
- `docs/proposed/snippets/` holds the corrected go-standards code examples. A test checks that
  each one appears verbatim in `docs/proposed/go-standards.md`.

A finding looks like this; golangci-lint names the linter `tricorder` and prefixes the rule ID:

```
cobra.go:8:3: cobrarune: Run swallows errors; use RunE and return the error (go-standards §6) (tricorder)
```

## Installation

To build the custom binary from this repository:

```bash
task go:gcl:build   # writes bin/custom-gcl
```

It rebuilds only when `.custom-gcl.yml`, `go.mod`, `go.sum` or a Go source outside `testdata/`,
`e2e/` and `docs/` changes, or when the Go toolchain differs from the one that built the binary.
Each build clears the repo-local lint cache, `bin/gcl-cache`.

Measured `golangci-lint custom` build times (2026-10-17, Go 1.27.2, Apple Silicon, module cache
warm):

| Build | Command | Time |
|---|---|---|
| Cold | `GOCACHE=$(mktemp -d) golangci-lint custom` | 13.0 s |
| Warm | `golangci-lint custom` | 7.2 s |

## Layout

```
go-tricorder/
  tricorder.go         All(): the rule registry; Select(): All minus the disabled rules
  plugin/              the golangci-lint module plugin "tricorder" and its disable setting
  analyzers/<rule>/    one go/analysis analyzer per rule (67, listed below)
  internal/            helpers the analyzers share (listed below)
  config/              golangci.yml baseline, custom-gcl.yml consumer template,
                       fleet-floor.golangci.yml snapshot of the fleet lint floor
  scripts/             floor-check.sh (task floor:check), mgg-snapshot.sh (task docs:mgg)
  e2e/                 end-to-end tests through the real bin/custom-gcl
  RULES.md             every rule: source, enforcer, status, phase
  docs/                designs, plans, roadmap, research, proposed reference-doc corrections
```

`.golangci.yml` at the root is a symlink to `config/golangci.yml`, so go-tricorder lints itself
with the baseline it ships.

**Analyzers** (`analyzers/`), by theme. Each package's `doc.go` says what it reports.
- **Cobra and flags:** `cobractx`, `cobrahelp`, `cobraout`, `cobrarune`, `cobravar`,
  `flagname`, `persistflag`.
- **Errors, panics and logging:** `errstrcmp`, `errstring`, `errunwrap`, `inband`,
  `libloglevel`, `libpanic`, `logandreturn`, `mainexit`, `mustcall`, `typednilerr`.
- **Concurrency and context:** `chandir`, `ctxerr`, `ctxname`, `ctxtype`, `golife`,
  `lockdefer`, `mutexfield`, `nocopy`, `nogoinctor`, `sigchan`.
- **Types and API shape:** `boundarycopy`, `buildererr`, `enumstringer`, `enumtext`,
  `optionstyle`, `ptrparam`, `refrecv`, `secretfield`, `strenumcodec`, `testdouble`, `timeunit`,
  `typealias`, `versionvars`.
- **Declarations and formatting:** `blankvar`, `constbytes`, `initstyle`, `printfstyle`,
  `ptrstringer`.
- **HTTP and TLS:** `httptimeout`, `srvtimeout`, `tlsfloor`.
- **Tests:** `assertreuse`, `benchloop`, `fatalloop`, `gofatal`, `integtag`, `testifymix`,
  `testpanic`, `testrelpath`.
- **Modern idioms:** `appendclone`, `clearloop`, `cmpor`, `deletefunc`, `minmaxloop`, `newval`,
  `oncefunc`, `reverseloop`, `sliceindex`, `sortedkeys`, `sprintfbytes`.

**Helpers** (`internal/`):

| Package | What it identifies |
|---|---|
| `cobraident` | cobra commands and their handler functions; a package's function declarations |
| `constident` | the constant value of an expression |
| `ctorident` | library constructors, for the rules that police what they start |
| `enumident` | sequential iota enum types (design D30) |
| `exprident` | effect-free and equal expressions, address-taking, parts of a variable; the text a message quotes |
| `flagident` | calls that define a pflag flag |
| `gover` | whether a file's Go language version allows a diagnostic |
| `ifaceident` | a method that matches, by name and signature, an exported interface of a directly imported package, or any interface of its own package |
| `objident` | the object an expression or call denotes: predeclared identifiers, package-level functions, what a written name would denote; functions used as values |
| `optionident` | functional-option types |
| `panicident` | functions that recover a panic, and the `Must*` functions allowed to panic |
| `printident` | a print or printf call's format and operands, and the operand each format directive takes, and the method fmt prints an operand through |
| `scope` | the files a rule inspects: never generated files; test files only when the rule asks |
| `stmtident` | shared statement shapes: index loops over a slice, statement lists and a node's own list, `goto` |
| `testident` | calls on the testing package's types, calls that stop a test, testify's assertion packages |
| `typeident` | named types through aliases, `context.Context`, the error type and its implementors, nillable types, the `Secret` type |
| `varident` | the one value a local variable is assigned |

## Rules and suppression

[`RULES.md`](RULES.md) lists every rule, its source, what enforces it and its status. The 67
tricorder rules are under "go-tricorder analyzers". golangci-lint reports all of them as the
linter `tricorder`, with the rule ID as the message prefix.

- **Suppress one finding:** `//nolint:tricorder // <rule>: <why>`. This silences every tricorder
  rule on that node. `//nolint:<rule>` does not work: golangci-lint warns "Found unknown linters
  in //nolint directives" and keeps the finding.
- **Suppress one rule by text:**
  `linters.exclusions.rules: [{linters: [tricorder], text: "^<rule>: "}]`.
- **Switch a rule off for a repo:** `disable: [<rule>]` under
  `linters.settings.custom.tricorder.settings`. An unknown rule name fails the run with exit
  code 3 and lists the valid rules.

## Contributing

- `task ci` runs everything CI runs: the repo checks (workflows, YAML, Dockerfiles and Helm
  charts, each skipped when absent), format, tidy, lint through `bin/custom-gcl`, govulncheck,
  race-enabled tests, the fleet-floor superset check and the end-to-end suite. `task --list`
  shows the individual tasks.
- A new rule is a new `analyzers/<rule>/` package, one line in `All()` in `tricorder.go`, and its
  row in `RULES.md`, all in one commit. Its analyzer `URL` ends in `RULES.md#tr-<rule>`, which a
  test checks.
- Bumping golangci-lint moves `.custom-gcl.yml`, `config/custom-gcl.yml`, the `x/tools`
  requirement in `go.mod` and the constants in `pins_test.go` together
  ([`docs/roadmap.md`](docs/roadmap.md), Maintenance).
- [`docs/roadmap.md`](docs/roadmap.md) holds what is done, what is next and the open follow-ups.
