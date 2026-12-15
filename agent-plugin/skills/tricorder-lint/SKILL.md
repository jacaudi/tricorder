---
name: tricorder-lint
description: Run the tricorder lint on Go code, read what a finding says and fix it. Use after editing Go code in a repo that uses tricorder, before committing, and whenever a lint finding names a tricorder rule such as ctxname or singleimpl or cites a go-standards section.
compatibility: "Needs a Go toolchain, bin/custom-gcl (the golangci-lint custom build of tricorder) and JetBrains' use-modern-go skill, which the tricorder plugin installs: as a dependency in Claude Code, by itself in OpenCode."
license: MIT
metadata:
  version: "1.0.0" # x-release-please-version
---

# tricorder-lint

tricorder is a golangci-lint v2 plugin, `tricorder`, plus a baseline config (`.golangci.yml`).
It scans Go code for drift from the personal Go standards, modern Go idioms and the upstream
idiomatic-Go canon. A second command, `tricorder module`, runs the rules that need the whole
module (an interface with one implementation, for example).

## Prerequisite

Load the `use-modern-go` skill (JetBrains' Modern Go Guidelines) before writing or reviewing
Go code; tricorder's rules assume its idioms. The tricorder plugin installs it: as a
dependency in Claude Code, and by itself in OpenCode.

## When

After editing Go code in a repo that carries `.custom-gcl.yml`, and before every commit.

## Install the plugin

Claude Code (JetBrains' marketplace first: tricorder depends on its plugin):

```
/plugin marketplace add JetBrains/go-modern-guidelines
/plugin marketplace add jacaudi/tricorder
/plugin install tricorder@tricorder
```

OpenCode:

<!-- x-release-please-start-version -->
```
opencode plugin add 'github:jacaudi/tricorder#v1.1.0'
```
<!-- x-release-please-end -->

The line names the exact release, and each release PR updates it; to upgrade, re-run `opencode plugin add` with the new tag. The first start downloads JetBrains' use-modern-go skill; if that fails, the plugin shows as failed with the reason in OpenCode's plugin list and log, and the next start retries.

## Run it

```bash
task lint                      # when the repo has a taskfile: builds bin/custom-gcl if needed, then lints
golangci-lint custom           # build bin/custom-gcl, golangci-lint with the plugin (first time, or after the plugin version changed)
bin/custom-gcl run ./...       # the plugin and the baseline linters
go run github.com/jacaudi/tricorder/cmd/tricorder@<ver> module --tags <run.build-tags>
```

- Lint only through `bin/custom-gcl`. The stock `golangci-lint` fails with
  `plugin "tricorder" not found`.
- `<ver>` is the tricorder version the repo's taskfile pins; `<run.build-tags>` is `run.build-tags`
  in `.golangci.yml`, comma-separated. The command takes no arguments, runs from the module root, and
  exits 0 with no findings, 1 with findings or a failure, 2 on a usage error. If the taskfile's lint task
  does not already run it, run it by hand.
- When the plugin changed (a new `version:` in `.custom-gcl.yml`; in tricorder itself, an edit to
  its analyzers), rebuild first: `golangci-lint custom` (tricorder: `task go:gcl:build --force`).
- Report the result line you saw (`0 issues.`), not "lint is clean".

## Read a finding

```
cobra.go:8:3: cobrarune: Run swallows errors; use RunE and return the error (go-standards §6) (tricorder)
```

`<file>:<line>:<col>: <rule>: <what is wrong>; <what to do> (<source>) (tricorder)`. A
`tricorder-module` finding ends `(tricorder-module)`.

- The message already says what to do. Do that.
- The source names the standard behind the rule. `go-standards §6` is section 6 of the
  `go-standards` skill's `references/go-standards.md`, alone in its `references/sections/6.md`.
  `KEY#anchor` is an upstream guide: CRC Code
  Review Comments, GD / GB / GG the Google Go Style decisions / best practices / guide, U Uber,
  EG Effective Go, TC Test Comments, DC Go Doc Comments.
- The rule ID is the lookup key in [references/RULES.md](references/RULES.md): anchor `tr-<rule>` for
  the plugin, `tm-<rule>` for `tricorder module`. Each row is also a file of its own, so read only
  that: `references/rules/tr-<rule>.md` or `references/rules/tm-<rule>.md`
  ([references/rules/tr-ctxname.md](references/rules/tr-ctxname.md), for example). The row gives the
  rule, its sources, what enforces it and its status; RULES.md's opening explains the columns.

## Fix first

Change the code so the finding goes away. Do not edit `.golangci.yml` or `.custom-gcl.yml`, add
exclusions, or turn a rule off to get a clean run. If a finding looks wrong, read its row in
`RULES.md` and the standard it cites before deciding it is a false positive.

## Suppress, rarely, with a reason

The reason is required in every form.

| Finding from | Write |
|---|---|
| a tricorder rule | `//nolint:tricorder // <rule>: <why>` (`//nolint:<rule>` does not work) |
| another linter | `//nolint:<linter> // <why>` |
| `tricorder-module` | `//tricorder:ignore <rule>[,<rule>] // <why>`, trailing on the reported line or alone on the line above; `//nolint` never reaches this command |

A `tricorder:ignore` directive with no reason, no rule name or an unknown rule is reported as rule
`ignore` and suppresses nothing. gofmt moves a directive that follows doc text onto its own
paragraph, so write it that way:

```go
// Reader reads rows.
//
//tricorder:ignore singleimpl // the other implementation lives in another module
type Reader interface{ Read() Row }
```

To switch a rule off for a whole repo, with a comment saying why: `disable: [<rule>]` under
`linters.settings.custom.tricorder.settings` in `.golangci.yml`, or `--disable <rule>[,<rule>]` on
`tricorder module`. An unknown name fails the run and lists the valid rules. In a module that builds
a binary, `application: true` in the same settings block makes `internal/` application code, which
`libloglevel` lets log at Info and above (go-standards §7).
