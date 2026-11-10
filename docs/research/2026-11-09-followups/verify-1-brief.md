Don't call the critical-thinking MCP tool (`mcp__agentgateway__critical-thinking_criticalthinking`) at any point; reason directly.
READ-ONLY on every repository. Scratch work under `/tmp/p6-followups/verify-1/` (`git -C <repo> archive main | tar -x -C …`).

# Independent re-verification (decision flow, re-entry at step 1)

You are the different-model verifier in jacaudi's decision flow
(`<repo>/docs/research/2026-11-08-decision-flow.svg`): each item below
was dropped as stated (it was neither an industry standard nor a custom standard), a researcher then
proposed a **researched replacement objective** grounded in the sources listed. Your job: re-run the
replacement objective **from step 1**, independently — read the cited primary sources yourself (and any
others you find), and decide whether the replacement objective is (1) an industry standard or best
practice, or (2) specified by a custom standard (personal Go standards `~/.config/reference/go-standards.md`;
engineering principles `~/.claude/rules/engineering-principles.md`). Community trend is direction only.
Do not trust the summaries below; verify each cited fact.

Project: go-tricorder (`<repo>`, `main` at d44891f), a golangci-lint
v2 plugin plus baseline config plus the `tricorder-module` command. Goal: full enforcement of personal Go
standards plus industry best practice; zero corpus hits is not a reason to drop a rule. Decisions D1–D252
live in `docs/designs/*.md`; D153: known false positives are documented and suppressed with
`//nolint:tricorder // <rule>: <why>`; D135: advice in a message never changes behaviour.

For each item return: **CONFIRM** (the replacement passes step 1 or 2 — say which and cite), **CONFIRM WITH
CORRECTIONS** (state them), or **REJECT** (why; and what the flow then yields), plus what you verified and
could not verify.

## D5 — `objident.PackageAt` for five slice-4a rules
Original follow-up: guard `sliceindex`, `minmaxloop`, `reverseloop`, `deletefunc`, `appendclone` with
`objident.PackageAt` (skip the report when the std package name, e.g. `slices`, is shadowed at the report
position), as `cmpor`, `oncefunc`, `sortedkeys` do.
Replacement objective: never gate a diagnostic on whether a std package name is free at the report
position; gate only a SuggestedFix. The five 4a rules stay as they are; `cmpor` (`analyzers/cmpor/cmpor.go:98`),
`oncefunc` (`oncefunc.go:132`), `sortedkeys` (`sortedkeys.go:63`) stop skipping on a shadowed name.
Sources cited: x/tools v0.50.0 `go/analysis/passes/modernize/slicescontains.go` (message, `refactor.AddImport`),
`internal/refactor/imports.go:37-87`, `modernize/minmax.go:109-110,175-176` (skip only when a builtin is shadowed).

## E7 — `ctxerr`: functions that inspect cancellation
Original follow-up: exempt functions "whose job is to inspect cancellation" (e.g. `context.Cause`
classifiers) from ctxerr's cancellation message.
Replacement objective: keep the broad exemption dropped (D153 nolint route); optionally exempt only a
function whose returned value is the `ctx.Err()` / `context.Cause(ctx)` value itself or computed from it.
Sources cited: Google style decisions (contexts tip: "A function that takes a context.Context argument should
usually return an error so that the caller can determine if the context was cancelled while the function was
running"); `analyzers/ctxerr` Doc; corpora `/tmp/go-tricorder-5dg/corpora/{fleet-cli,diyddns}`
(fleet-cli `internal/forgejo/metadata.go:82-91`, diyddns `notify/worker.go:245-246`, `feed/hub.go:69`, `auth/hmac.go:43`).

## E8 — `ctxerr`: functions only ever started with `go`
Original follow-up: skip a declaration that non-test code only ever starts with `go` (narrows design §7.9).
Replacement objective: keep reporting; when every non-test reference is the function of a `go` statement,
the message names the change: return the error and start it with `errgroup.Group.Go`, whose `Wait` returns
it (go-standards §13).
Sources cited: x/sync v0.23.0 `errgroup/errgroup.go:5-6, 69-72`; go-standards §13 ("Use
`golang.org/x/sync/errgroup` for bounded concurrent work with error propagation. Prefer `errgroup` over
manually managing goroutines and channels"); design D181 (rationale "nowhere to go when started with go") and
D133 in `docs/designs/2026-10-16-go-tricorder-phase5-design.md` — weigh them.

## E9b — `ifaceident.Foreign` misses a consumer-declared interface
Original follow-up: make `ifaceident.Foreign` (used by `ctxerr`) recognize a method that satisfies an
interface declared by a consumer package the implementor does not import (today reported as a false positive).
Replacement objective: leave `Foreign` unchanged (a modular per-package analyzer cannot see later consumers);
optionally one Doc line: "a method that satisfies a consumer's interface is reported; change the interface with it."
Sources cited: x/tools `go/analysis/doc.go` (facts flow from dependencies only); gopls v0.22.0
`internal/analysis/unusedparams/doc.go:19-21` (ignores exported functions/methods); unparam `-exported`
default false; go-standards §12.

## F2 — `printfstyle` wrapper fact
Original follow-up: build a tricorder wrapper fact (as `typednilerr`'s) "if `printf.Result.Kind`'s
coverage of wrappers proves short".
Replacement objective: no wrapper fact; keep x/tools printf `Result.Kind` (which infers wrappers across
packages), add an e2e fixture (a separate follow-up) as the tripwire; local func-literal wrappers stay a
documented miss.
Sources cited: x/tools v0.50.0 `go/analysis/passes/printf/printf.go:72-73` and `doc.go:70-130`; YAGNI
(engineering principles).

## F12 — `timeunit` and a field whose defined type carries the unit
Original follow-up: stop reporting a field whose defined type names the unit (`type Seconds int`; `Timeout Seconds`).
Replacement objective: no exemption; reword timeunit's Doc (`analyzers/timeunit/timeunit.go:42-44`), which
calls it a known false positive, to say it is reported on purpose.
Sources cited: Uber Go style guide `src/time.md` ("When it is not possible to use time.Duration in these
interactions, use int or float64 and include the unit in the name of the field"); Kubernetes API conventions
(direction only).

Return a table (ID | verdict | step that settles it | one-line reason) plus per-item notes; under 900 words.
