Don't call the critical-thinking MCP tool (`mcp__agentgateway__critical-thinking_criticalthinking`) at any point; reason directly.
READ-ONLY on every repository. Scratch work under `/tmp/p6-followups/verify-2/` (`git -C <repo> archive main | tar -x -C …`). Copy the corpora before running anything in them.

# Independent re-verification (decision flow, re-entry at step 1)

You are the different-model verifier in jacaudi's decision flow
(`<repo>/docs/research/2026-11-08-decision-flow.svg`). For each item a
researcher either (a) dropped the follow-up as stated and proposed a **researched replacement objective**, or
(b) applied it on a step-1/step-2 basis that the controller wants cross-checked. Re-run each objective
**from step 1**, independently: read the cited primary sources yourself (and others you find), and decide
whether it is (1) an industry standard or best practice, or (2) specified by a custom standard (personal Go
standards `~/.config/reference/go-standards.md`; engineering principles `~/.claude/rules/engineering-principles.md`).
Community trend is direction only. Do not trust the summaries; verify each cited fact (run probes where cheap).

Project: go-tricorder (`<repo>`, `main` at d44891f): a golangci-lint v2
plugin, a baseline config `config/golangci.yml`, and the whole-module command `tricorder-module`. Goal: full
enforcement of personal Go standards plus industry best practice; zero corpus hits is not a reason to drop a
rule; prefer enabling an existing linter that fully covers a rule. Decisions D1–D252 in `docs/designs/*.md`.
Corpora (read-only): `/tmp/go-tricorder-5dg/corpora/{stormglass,fleet-cli,diyddns}`.

For each item return **CONFIRM** (which step settles it, citation), **CONFIRM WITH CORRECTIONS** (state
them), or **REJECT** (why, and what the flow yields instead), plus what you verified and could not.

## B1a — tricorder-module `--disable` from the plugin's settings block (D239 follow-up)
Original: if per-repo disabling becomes common, read `linters.settings.custom.tricorder.settings` from the
repo's `.golangci.yml` instead of the `--disable` flag. Replacement: keep the flag (Go-team convention
`go tool vet -NAME=false`); no change; reopen only if two or more fleet repos carry the same `--disable`.
Sources: `go tool vet help`; golangci-lint v2.14.0 `pkg/config/base_loader.go:101-147`; plugin-module-register
v0.1.2 `register/register.go:63-64` (`DisallowUnknownFields`); `tricorder.go:210-214`; YAGNI.

## B2 — enable iface `unexported` in the baseline (cross-check of a step-2 basis)
Objective: add `unexported` to iface's `enable:` (reports an unexported interface in an exported function's
signature). Researcher's basis: step 2, personal Go standards §1 ("Design for humans. A consumer should not
need to read the implementation to use the package. Public APIs are self-documenting."); step 1 judged only
partial (golint `lintUnexportedReturn` / revive `unexported-return` cover results only). Churn measured 0/10/0,
self 0. Decide: is §1 a specification of this rule (step 2), is there a step-1 source the researcher missed
(GD/GB/Uber/CRC on unexported types in exported APIs, parameters included), or is it step 3?

## B3 — a configured canonical alias map for UP-21 (D243 follow-up)
Original: a configured canonical alias map (importas or Kubernetes `hack/.import-aliases` style) when a fleet
module imports versioned paths needing one. Replacement: no baseline-wide map; the standard is per-module
consistency (already shipped: `importalias`, `modalias`) plus a per-project preferred-alias list when a project
chooses one. Sources: GD#import-renaming, GD#package-names; Kubernetes `hack/.import-aliases` and
`verify-import-aliases.sh`; controller-runtime / client-go alias usage (direction only); `julz/importas@v0.2.0`.

## B5 — `TestGoModPins` and indirect pins (D250 follow-up)
Original: assert the indirect `pflag` and `mousetrap` pins. Replacement: assert **every** require line (direct
and indirect: x/tools, plugin-module-register, cobra, pflag, mousetrap, x/mod, x/sync) as exact versions
mirroring golangci-lint v2.14.0's `go.mod`, keeping the exactly-three-direct check. Sources: go.dev/ref/mod
(MVS; graph pruning keeps `// indirect` requirements); golangci-lint v2.14.0 `pkg/commands/internal/builder.go:133,167`
(`go get` + `go mod tidy` in `golangci-lint custom`); go-tricorder Phase 1 design §4.4 (`docs/designs/2026-09-27-go-tricorder-design.md`).

## C2b — gocritic `importShadow` vs revive `import-shadowing` "duplicate pair"
Original: drop one of the pair from the baseline. Replacement: keep both, document as complementary (each
reports a shape the other misses: type-info-derived names in function signatures and local defs vs path-guessed
names on every declaration incl. range vars); `import-shadowing` is a fleet-floor rule (`scripts/floor-check.sh`
item 2). Sources: gocritic `checkers/...importShadow`, `astwalk/local_def_walker.go`; revive v1.17.0
`rule/import_shadowing.go`; GB#shadowing.

## C4 — `ptrparam` use `ifaceident.Fixed` instead of `!Foreign && !Local`
Original: replace with `ifaceident.Fixed` (which adds an "overrides a promoted method" skip). Replacement: keep
the current check (the override clause protects renames, but a retyped override fails to compile, so it is
different knowledge; DRY's extraction gate fails); add a comment at `analyzers/ptrparam/ptrparam.go:55`.
Sources: `internal/ifaceident/ifaceident.go:59` (Fixed's doc); engineering principles DRY extraction gate;
unparam `check/check.go:546,553-556` (direction).

## C8 — `linebreak` reports headers broken inside a call's arguments (cross-check; reverses a 5dg-a narrowing)
Objective: report an `if`/`for`/`switch` header broken only inside a call's arguments
(`if err := rows.Scan(\n…); err != nil`). Researcher: step 1, GD#conditionals-and-loops ("An if statement
should not be line broken"; exceptions named: closures, multi-line struct literals), GD#function-formatting,
GD#indentation-confusion; re-measured added churn 0/5/7 production, 16/5/58 tests. The 5dg-a addendum §9a
(`docs/designs/2026-11-06-go-tricorder-phase5dg-addendum.md`) narrowed D218 to skip call arguments. Decide
whether step 1 really settles it (read GD's text yourself at https://google.github.io/styleguide/go/decisions),
and whether the remedy (move the call above the `if`) conflicts with any other enabled rule (e.g. tricorder
`ifassign`, `analyzers/ifassign/ifassign.go`).

## C9 — `subtestname` resolve `tt := tt`
Original: resolve a `tt := tt` copy so names read through it are checked. Replacement: no resolver; the copy is
redundant since Go 1.22 per-iteration loop variables and is already reported by modernize `forvar` (GS-76, enabled
via the modernize suite in the baseline). Sources: Go spec (loop variables per iteration, Go 1.22); x/tools v0.50.0
`go/analysis/passes/modernize/doc.go:184-190` and `modernize.go` Suite; `config/golangci.yml` modernize settings.

Return a table (ID | verdict | step that settles it | one-line reason) plus per-item notes; under 1000 words.
