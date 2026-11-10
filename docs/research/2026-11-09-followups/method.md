# Method: run each item through jacaudi's decision flow

Don't call the critical-thinking MCP tool (`mcp__agentgateway__critical-thinking_criticalthinking`) at any point; reason directly.
READ-ONLY: never edit, commit or checkout anything in `<repo>` (the
main checkout, on `main` at `d44891f`, tag `v0.5.0`) or any worktree. Scratch work under
`/tmp/p6-followups/<your group>/` is fine (`git -C <repo> archive main | tar -x -C …`).
Never write `~/.config/reference/` or `~/.claude/`. File nothing upstream.

## The project

go-tricorder is a golangci-lint v2 module plugin (`tricorder`, one go/analysis analyzer per rule in
`analyzers/<rule>/`, registered in `tricorder.go`'s `All()`), a baseline config (`config/golangci.yml`),
and since v0.5.0 a separate whole-module command `cmd/tricorder-module` (`internal/modcheck`,
`internal/modrules/<rule>`). Its goal (jacaudi): **full programmatic enforcement of his personal Go
standards plus industry best practice — full coverage, not a minimal fleet gate. A rule with zero
corpus hits is not a reason to drop it (a preventive rule still counts as enforcement).** Speed comes
from process, not from cutting rules. Prefer enabling an existing linter that fully covers a rule over
writing a custom analyzer.

Read for context: `RULES.md` (every rule, its source and status), `docs/roadmap.md` (the items' own
text and neighbours), the design docs in `docs/designs/` that an item cites (D-numbers are decisions;
`grep -rn 'D1[0-9][0-9] \|' docs/designs/` finds a decision row), the analyzer source an item names.
Personal Go standards: `~/.config/reference/go-standards.md` (read-only; proposed edits live in
`docs/proposed/go-standards.md`). Engineering principles: `~/.claude/rules/engineering-principles.md`
(DRY tier A/B, KISS, YAGNI, Patchbay, SOLID, 12-Factor). Corpora for evidence (read-only copies; copy
before running anything): `/tmp/go-tricorder-5dg/corpora/{stormglass,fleet-cli,diyddns}`.
Library docs: use Context7 (`mcp__agentgateway__context7_*`) or primary-source pages; never answer
from memory.

## The flow (diagram `docs/research/2026-11-08-decision-flow.svg`)

For each item, the "objective or edit" is: **do the follow-up as the roadmap states it** (build the
check, apply the edit, enable the linter, extract the helper…). Decide:

1. **Is the objective an industry standard or best practice?** Sources: the Go team (go.dev docs,
   Go Code Review Comments "CRC", Effective Go "EG", the Go spec, cmd/go docs, x/tools), Google Go
   style guide and best practices (GD/GB), Uber Go style guide, linter documentation and source of
   established tools (staticcheck, golangci-lint, revive, gopls), official specs. **Quote the primary
   source** (URL + quoted sentence, or file:line in a module cache / GOROOT). If yes → **APPLY**,
   cite the source.
2. **If no: is it specified as a custom standard?** Personal Go standards (cite §) or the engineering
   principles (cite the principle, e.g. "DRY tier A: two copies of one named algorithm"). If yes →
   **APPLY**, cite the section.
3. **If neither: DROP it as stated, then research and verify what the industry standard and best
   practice would be** for the underlying problem (primary sources quoted; community trend — what
   popular projects or linters do — for direction only, never the answer by itself). State the
   researched standard as a concrete replacement objective (or "no standard: leave it dropped").
   This item then goes to a **different model** for re-verification from step 1 (the controller
   dispatches that; you do not).

Rules:
- Community trend ("community rally") is direction only, never the answer by itself.
- "APPLY" means the follow-up should be scheduled and done; say concretely what (rule / config line /
  refactor / test / doc) and its rough size (S < 1 h, M < 4 h, L larger) and where it would land
  (plugin analyzer, baseline config, tricorder-module, repo-structure checker, docs).
- An item the roadmap marks as needing jacaudi (a spec-level question, a permission) is still run
  through the flow; if the flow settles it, say so; if it cannot (a real trade-off against his stated
  goals, a conflict with his standards or an earlier ruling, large fleet churn, a decline, or an
  outward action such as filing upstream), mark it **ASK** with the one-sentence question and your
  researched recommendation.
- Verify every factual claim you rely on (read the code, run a probe on a scratch copy, read the
  doc). List claims you could not verify.

## Output

Write your result to `<repo>/docs/research/2026-11-09-followups/<group>.md`
(group letter, e.g. `A.md`), one section per item:

```
### <ID>: <short title>
- Objective: <the follow-up as stated, one line>
- Step: 1 | 2 | 3
- Verdict: APPLY | DROP→RESEARCHED (needs re-verification) | ASK
- Evidence: <quoted primary source(s) with URL or file:line; for step 2 the § / principle>
- What to do: <concrete action, size S/M/L, where it lands>   (for step 3: the researched replacement objective)
- Unverified: <claims you could not verify, or "none">
```

End with a summary table (ID | step | verdict | size | lands in) and the list of step-3 and ASK items.
Return a summary under 300 words (counts per verdict, the step-3 IDs, the ASK IDs with their
questions).
