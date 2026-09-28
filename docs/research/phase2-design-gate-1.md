# Phase 2 design gate 1 (sr-eng-review, 2026-09-28)

> **Provenance:** the automatic design gate (feature-workflow). It reviewed
> `docs/designs/2026-09-28-go-tricorder-phase2-design.md` at commit `42a1211`, plus its probe
> evidence. The findings are condensed below from the reviewer's report; every "verified"
> claim was backed by a command the reviewer ran. Resolutions refer to the revised design.
>
> **Verdict:** not ready for a plan. Three blocking issues.

## Blocking

| # | Finding | Resolution |
|---|---|---|
| B1 | revive `string-format` races. `rule/string_format.go:28` writes a shared `onFailure` callback on every `Apply`, while revive lints files concurrently (`lint/package.go:214-219`) and golangci-lint shares one rule slice across packages. Findings are dropped or reported at the wrong file:line. Reproduced: 4 of 25 revive-only runs lost findings; stormglass got/want counts were 40, 75 and 80 against 81 serially; one run reported got/want on non-test lines of `cmd/stormglass/main.go`. golangci-lint's issue cache can replay a bad result. Unfixed on revive master | **D54:** `string-format` is not used (jacaudi chose option A). The controller also reproduced it: 2 of 15 fresh-cache runs gave 10 and 11 instead of 12. Five clauses go to P5; Tasks 5–6 and the Appendix F change are dropped |
| B2 | The invariant test sat in Task 2, while RULES.md is still `UNMAPPED`; the status vocabulary was undefined (`ENFORCED (was PARTIAL)`, typos) | D46 now requires exactly one of five bare tokens, with anything else failing. The test moves to Task 3 with an explicit RED |
| B3 | RULES.md cell content was underspecified: column mapping, baseline text for moved rows, rows with `+` but no "was", and M2 undefined | `upstream-probe.md` "RULES.md cells" gives a mapping rule, the Final cells for all 124 rows and the Task 3 cells for the 23 moved rows. D53 and §5.3 give the exact M2 cells |

## Significant

| # | Finding | Resolution |
|---|---|---|
| S1 | ENFORCED claims broke D46: UP-121 (literal `t.Run` names only), UP-68 (`pflag` not banned), UP-106, UP-41 | UP-41/106/121 changed with D54. UP-68's ban now covers `github.com/spf13/pflag`, with a fixture clause |
| S2 | The depguard `flag$` ban flagged `examples/` (`package main`, D24), and the `!**/cmd/**` glob matches absolute paths | A new list `flags-in-main-only` exempts `examples/`. The suite lints a temporary copy (D55) |
| S3 | Formatters report one issue per file, so UP-31's code-block and nested-list clauses had no evidence | Formatter rows now put one clause per file (`up031/`, `up092/`) |
| S4 | The invariant cannot see ENFORCED → PARTIAL drift, or orphan fixture directories | D46 now says so and adds the bump rule; the invariant checks for orphan directories |
| S5 | `up053`'s embeddedstructfieldcheck line was the blank-line clause, not custom context; depguard lines on `up049`/`up050`/`up113` broke "clean except the plant" | The `up053` fixture was fixed and its citation dropped; the method now names banned-import lines as plant consequences |
| S6 | New e2e messages could contain "expected" | Moot after D54; §5.2 still bars "expected"/"actual" in messages |
| S7 | The D45 extraction algorithm was ambiguous (related-information messages, fallback) | D45 now states the exact regex and the fallback |
| S8 | The filler regex reached leaf `errors.New` messages, and the `?` rule duplicated ST1005 | Moot after D54 |

## Minor (all applied)

- The package doc comment lives only in `doc.go`.
- The README's internal-package list is added to Task 1.
- §2 now counts `tricorder_test.go`.
- The §8.3 Phase 5 contradiction is resolved.
- Default-valued settings (`godot` scope, `empty-line`) are no longer written.
- The status parser no longer needs escape handling.
- The `up024` doc names `image/gif`.
- UP-1 gains a `self` plant and UP-79 a `yaml.Unmarshal` plant.
- UP-2 cites revive `receiver-naming`.
- The A/B brief must declare the benchloop behaviour change.
- The characterization tests get an explicit RED.

## Found by the controller while applying the fixes

revive `package-directory-mismatch` skips paths matching `testdata`
(`rule/package_directory_mismatch.go:18`). Linted in place under `testdata/`, UP-12 had no
evidence and failed the invariant. Linting a temporary copy restores it and matches consumer
behaviour (D55).

## Verified by the gate (unchanged by the revision)

- Counts and task-boundary invariant simulation.
- `config verify`, `floor:check` and yamllint on all configs.
- YAML regex escaping.
- go-tricorder self-lint.
- stormglass batch-A churn (+32 with the three dropped `string-format` entries; +31 without).
- D52's nested-module necessity.
- typeident semantics, including a nil type.
- Caller equivalence.
- testdata isolation for `fmt`, `tidy` and `go list`.
- e2e runtime: 5.1 s cold, 1.6 s warm.

## Could not verify (open)

- `govulncheck` skipping testdata; inferred from `go list`.
- The ruleguard claims in D51.
- Candidate churn figures the gate did not re-run.
- `run.concurrency` cost; moot after D54.
