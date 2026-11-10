---
name: go-standards
description: Index of the personal Go coding standards (go-standards sections 1 to 17 and appendices A to H), the modern Go guidelines and the 12-factor Go mapping. Use when writing or reviewing Go code, when a lint finding cites a go-standards section, or to find which section covers layout, errors, CLIs, testing, logging, concurrency, security or releases.
---

# go-standards

The standards behind go-tricorder's lint rules. A finding that cites `go-standards §N` means
section N of [references/go-standards.md](references/go-standards.md). The file is long, so find the
section and read only that: `grep -n '^## 8\.\|^### 8\.' references/go-standards.md`.

Existing projects follow their own established libraries and patterns; the toolchain table is for
greenfield work.

## Sections

| § | Covers | Read it when |
|---|---|---|
| (start) | Toolchain preferences: the library chosen per concern | picking a library for a new project |
| 1 | Guiding principles | a rule below seems to conflict with another |
| 2 | Project layout: `cmd/`, `internal/`, domain packages, taskfile | creating a package or directory |
| 3 | Modules and packages: no `replace`, `go` directive policy, naming | touching `go.mod` or naming a package |
| 4 | Types and constants: strong typing, iota and string enums, errors (4.4), panics (4.5) | defining a type, an enum or an error |
| 5 | Constructors and builders: functional options, fluent and composable builders, what to avoid | writing a `New*` function |
| 6 | CLIs with Cobra: `RunE`, output, context, flags, exit codes | adding or changing a command |
| 7 | Logging with `slog`: levels, no logging from libraries | adding a log line |
| 8 | Testing: conventions (8.1), assertions, tested examples, test doubles, linting (8.5), leaks and fuzzing | writing a test or silencing a lint finding |
| 9 | Build and release: SemVer, version injection, cgo and `-race` (9.3), cross-compilation | tagging, building, or running tests with the race detector |
| 10 | Dependencies: standard library first, justify each, pin | adding a dependency |
| 11 | Documentation: README, godoc, CLAUDE.md, examples | writing docs or doc comments |
| 12 | Interfaces: declare at the consumer, keep small, none for a single implementation | adding an interface |
| 13 | Concurrency: context, goroutine ownership, errgroup, graceful shutdown (13.1), health state (13.2) | starting a goroutine or writing `main` |
| 14 | Observability: trace-correlated logs, metrics, tracing, health endpoints | instrumenting a service |
| 15 | Security: input at boundaries, secrets, TLS, secure HTTP client (15.1), `Secret` type (15.2), fail-fast validation (15.3) | handling input, secrets or network clients |
| 16 | Open questions and unresolved inconsistencies | a standard looks undecided |
| 17 | Changelog | checking what changed and when |
| A to H | Reference implementations: iota enum, structured errors, functional options, fluent and composable builders, table-driven tests, version-injection taskfile, README template | copying a pattern |

## Companions

- [references/modern-go-guidelines.md](references/modern-go-guidelines.md): a snapshot of the Modern Go
  Guidelines list plus the local deltas go-standards applies. The `use-modern-go` skill carries
  the same list with the details and examples of each guideline: its `references/guidelines.md` is the
  per-version index (each guideline with the Go version it applies from), and `references/<id>.md`
  holds one guideline.
- [references/12-factor-go-mapping.md](references/12-factor-go-mapping.md): each twelve-factor
  principle as its Go implementation (config, logging, shutdown, backing services). Read it when
  touching `main`, config or process lifecycle.

To run the lint these standards feed, use the `tricorder-lint` skill.
