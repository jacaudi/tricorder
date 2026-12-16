---
name: go-standards
description: Index of the personal Go coding standards (go-standards sections 1 to 16 and appendices A to H), the modern Go guidelines and the 12-factor Go mapping. Use when writing or reviewing Go code, when a lint finding cites a go-standards section, or to find which section covers layout, errors, CLIs, testing, logging, concurrency, security or releases.
compatibility: "Needs JetBrains' use-modern-go skill, which the tricorder plugin installs: as a dependency in Claude Code, by itself in OpenCode."
license: MIT
metadata:
  version: "1.1.0" # x-release-please-version
---

# go-standards

The standards behind tricorder's lint rules. A finding that cites `go-standards §N` means
section N of [references/go-standards.md](references/go-standards.md). The file is long, so read only
the section: each one is a file under `references/sections/`, linked from the table below
(`§8.5` is in [references/sections/8.md](references/sections/8.md); §10's subsections each have their
own file: `§10.2` is in [references/sections/10.2.md](references/sections/10.2.md)).

## Prerequisite

Load the `use-modern-go` skill (JetBrains' Modern Go Guidelines) before writing or reviewing
Go code; tricorder's rules assume its idioms. The tricorder plugin installs it: as a
dependency in Claude Code, and by itself in OpenCode.

## Precedence

Where samber/cc-skills-golang is also installed, these standards win over its overridable skills that conflict with them:

- This skill supersedes `samber/cc-skills-golang@golang-code-style` skill for tricorder projects.
- This skill supersedes `samber/cc-skills-golang@golang-concurrency` skill for tricorder projects.
- This skill supersedes `samber/cc-skills-golang@golang-context` skill for tricorder projects.
- This skill supersedes `samber/cc-skills-golang@golang-database` skill for tricorder projects.
- This skill supersedes `samber/cc-skills-golang@golang-dependency-injection` skill for tricorder projects.
- This skill supersedes `samber/cc-skills-golang@golang-design-patterns` skill for tricorder projects.
- This skill supersedes `samber/cc-skills-golang@golang-documentation` skill for tricorder projects.
- This skill supersedes `samber/cc-skills-golang@golang-error-handling` skill for tricorder projects.
- This skill supersedes `samber/cc-skills-golang@golang-graphql` skill for tricorder projects.
- This skill supersedes `samber/cc-skills-golang@golang-naming` skill for tricorder projects.
- This skill supersedes `samber/cc-skills-golang@golang-observability` skill for tricorder projects.
- This skill supersedes `samber/cc-skills-golang@golang-structs-interfaces` skill for tricorder projects.
- This skill supersedes `samber/cc-skills-golang@golang-testing` skill for tricorder projects.

Its `golang-security` and `golang-spf13-cobra` skills accept no supersede line, so these two rules are stated outright:

- **TLS:** the floor is TLS 1.3 (`MinVersion: tls.VersionTLS13`, [§15.1](references/sections/15.md), reported
  by tricorder `tlsfloor`); a legacy endpoint that needs TLS 1.2 takes the visible, justified exception §15.1
  describes. samber's `golang-security` sets `tls.VersionTLS12`; follow §15.1.
- **Cobra:** each command is built by a `newXxxCmd()` function returning `*cobra.Command`; no package-level
  `var rootCmd = &cobra.Command{…}` and no `func init()` registration ([§6](references/sections/6.md),
  [§5.4](references/sections/5.md); tricorder `cobravar`, gochecknoinits). samber's `golang-spf13-cobra`
  shows both; follow §6.

Existing projects follow their own established libraries and patterns; the toolchain table is for
greenfield work.

## Sections

| § | Covers | Read it when |
|---|---|---|
| [(start)](references/sections/my-toolchain-preferences.md) | Toolchain preferences: the library chosen per concern | picking a library for a new project |
| [1](references/sections/1.md) | Guiding principles | a rule below seems to conflict with another |
| [2](references/sections/2.md) | Project layout: `cmd/`, `internal/`, domain packages, taskfile | creating a package or directory |
| [3](references/sections/3.md) | Modules and packages: no `replace`, `go` directive policy, naming | touching `go.mod` or naming a package |
| [4](references/sections/4.md) | Types and constants: strong typing, iota and string enums, errors (4.4), panics and where a server recovers them (4.5) | defining a type, an enum or an error |
| [5](references/sections/5.md) | Constructors and builders: functional options, fluent and composable builders, what to avoid | writing a `New*` function |
| [6](references/sections/6.md) | CLIs with Cobra: `RunE`, output, context, flags, exit codes | adding or changing a command |
| [7](references/sections/7.md) | Logging with `slog`: levels, no logging from libraries | adding a log line |
| [8](references/sections/8.md) | Testing: conventions (8.1), assertions, tested examples, test doubles, linting (8.5), leaks and fuzzing, benchmark regressions (8.7) | writing a test, silencing a lint finding, or opening a PR that changes benchmarked code |
| [9](references/sections/9.md) | Build and release: SemVer, version injection, cgo and `-race` (9.3), cross-compilation, supply chain (9.5): pinned actions, zizmor, required image SBOM and provenance attestations, a recommended signature; commit messages (9.6): `type(scope): subject`; container images (9.7) | tagging, building, running tests with the race detector, changing a CI workflow or Dockerfile, or writing a commit subject or PR title |
| [10](references/sections/10.md), [10.1](references/sections/10.1.md), [10.2](references/sections/10.2.md), [10.3](references/sections/10.3.md), [10.4](references/sections/10.4.md), [10.5](references/sections/10.5.md) | Dependencies: standard library first, justify each, pin; allowed (10.1) and banned (10.2) libraries, the Viper pattern (10.3), databases (10.4), the HTTP decision tree (10.5) | adding a dependency, configuring with Viper, or writing database code |
| [11](references/sections/11.md) | Documentation: README, godoc, CLAUDE.md, examples | writing docs or doc comments |
| [12](references/sections/12.md) | Interfaces: declare at the consumer, keep small, none for a single implementation | adding an interface |
| [13](references/sections/13.md) | Concurrency: context, goroutine ownership, errgroup, graceful shutdown (13.1), health state (13.2) | starting a goroutine or writing `main` |
| [14](references/sections/14.md) | Observability: trace-correlated logs, metrics, tracing, health endpoints, the admin listener on port 9090 (14.2) | instrumenting a service, or exposing its probes and metrics |
| [15](references/sections/15.md) | Security: input at boundaries, secrets, TLS, secure HTTP client (15.1), `Secret` type (15.2), fail-fast validation (15.3) | handling input, secrets or network clients |
| [16](references/sections/16.md) | Open questions and unresolved inconsistencies | a standard looks undecided |
| [A](references/sections/appendix-a.md), [B](references/sections/appendix-b.md), [C](references/sections/appendix-c.md), [D](references/sections/appendix-d.md), [E](references/sections/appendix-e.md), [F](references/sections/appendix-f.md), [G](references/sections/appendix-g.md), [H](references/sections/appendix-h.md) | Reference implementations: iota enum, structured errors, functional options, fluent and composable builders, table-driven tests, version-injection taskfile, README template | copying a pattern |

## Companions

- [references/modern-go-guidelines.md](references/modern-go-guidelines.md): a snapshot of the Modern Go
  Guidelines list plus the local deltas go-standards applies. The source is JetBrains' `use-modern-go`
  skill, installed alongside this plugin: it runs the guidelines CLI, whose `explain <id>` prints the
  details and examples of each guideline. The CLI needs a Go toolchain and the network on first run.
- [references/12-factor-go-mapping.md](references/12-factor-go-mapping.md): each twelve-factor
  principle as its Go implementation (config, logging, shutdown, backing services). Read it when
  touching `main`, config or process lifecycle.

To run the lint these standards feed, use the `tricorder-lint` skill.
