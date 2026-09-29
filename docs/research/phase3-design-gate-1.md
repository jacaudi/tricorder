# Phase 3 design gate 1 (sr-eng-review) — findings and dispositions

**Reviewed:** `docs/designs/2026-09-28-go-tricorder-phase3-design.md` at `ef318a0`.
**Verdict:** not ready (3 Blocking, 16 Significant, 14 Minor). The reviewer wrote nothing to the repo
or corpora; its scratch experiments were in the session scratchpad. The report is condensed below;
each finding carries its disposition in the revised design.

## Blocking

| # | Finding | Disposition |
|---|---|---|
| B1 | Appendix D code "carried verbatim" existed only in a scratchpad file, not in the design | §10.6 now contains the full code (doc-style 4-space indent; fieldalignment is disabled in `config/golangci.yml:108-110`, so the original field order is kept) |
| B2 | 3d task 1 (`optionstyle`) adds `up083` golden lines while UP-83 is still GAP, turning the invariant red | §9.3 states UP-83's cells after each 3d task (D67) |
| B3 | D66 not executable: `up083.go:19` carries two `optionstyle` findings on one line (a nolint would silence the evidence too); `up028/mainform/main.go:2` already ends in a `// UP-28:` comment | Both `FailFast` findings are evidence (§9.1). `versionvars` reports at `func main`'s name, never the package clause (§8.3); every predicted incidental line is listed with its exact suppression (§9.2) |

## Significant

| # | Finding | Disposition |
|---|---|---|
| S1 | Phase/Status cells contradictory; §11.3 grep misses `GAP \| P3 (…)` | D74 fixes the Phase-cell convention; §1 exit and §11.3 use `\| GAP \| P3` |
| S2 | ENFORCED overreach: UP-83 (declined clause), GS-20 (helper-passed flag sets), GS-21 (shorthand checkable), GS-29 (computed paths); GS-52 graceful shutdown | UP-83, GS-20, GS-29 → PARTIAL; `flagname` checks shorthand length (GS-21 ENFORCED); GS-52 stays ENFORCED with graceful shutdown noted NOT-STATIC per the ENFORCED definition |
| S3 | GS-49 NOT-STATIC contradicts UP-61's planned P5 heuristic | GS-49 stays GAP, Phase P5, pointing at UP-61 |
| S4 | `docs/proposed/12-factor-go-mapping.md` still teaches `viper.New()` + SetDefault for every key | §10.7 edits it too (3a) |
| S5 | `integtag` note false: `config/golangci.yml:16-18` builds with `integration`; `!windows` evaluation; analysistest negative case | §7.1 rewritten: truth-table evaluator unit-tested directly; e2e negative case uses a tagged file (loaded under the config) |
| S6 | `%p` on a `[]byte` Secret prints an address, not the value | §5.6 clause 2 limited to string-underlying Secrets |
| S7 | `buildererr` misses builders whose chain methods all return `(*T, error)` | Chain method = first result `T`/`*T` |
| S8 | `cobraout` root check misses `newRootCmd().Execute()`; multiple returns; nested assignments | §6.4 resolves call receivers, requires every return to resolve, and excludes nested literals |
| S9 | `testpanic`/`libpanic` recover exemption ambiguous; recover-middleware tests | Exact walk defined (§5.7); middleware tests listed as a known false positive |
| S10 | RULES.md edit split between tasks undefined | §9.5 ownership table; D75 TR-row convention |
| S11 | "Own commit" undefined for analyzer tasks | D73: one commit per task |
| S12 | Enum-pair code and receivers not written out; §10.2 sentence count wrong | §10.3–§10.5 carry every pair verbatim (applied to a scratch copy: builds, 0 lint issues, JSON map-key round-trip test passes); §10.2 fixed |
| S13 | `optionstyle` message template garbled; `versionvars` wording ambiguous | Messages rewritten with explicit computed parts |
| S14 | §14 run contract pending | Filled in (jacaudi, "approved") |
| S15 | D66 hides real UP-19 evidence (`libpanic` at `up019.go:10`) | UP-19 → PARTIAL, P5 (§9.1) |
| S16 | Cobra type contract in three places; `HandlerFields` global fails self-lint | `cobraident` moves to 3a; `cobrarune` and `cobravar` use `cobraident.IsCommand`; `IsHandlerField` is a func (D65) |

## Minor (all adopted)

`libpanic` reports `init()` panics and does not exempt package-level func literals; go118 claim corrected;
D69 figure is 86 of 165; `cobrahelp` fleet-cli ≤ 27; `assertreuse` message differs for `require.New`;
`strenumcodec` needs ≥ 2 constants; `versionvars` needs a gochecknoglobals exclusion for `commit`/`date`
outside `cmd/`; `flagname` covers package-level `pflag` functions; `testrelpath` cleans paths and checks
`os.OpenFile` only with write flags; `fatalloop` poll-loop false positive noted; README internal list and
the forbidigo Viper message assigned; one corpus copy method; expected golden sizes stated;
`enumtext`/`enumstringer` share a report position (noted).

## Verified by the reviewer

pflag definers (157 `FlagSet` methods take `name` and `usage`; no non-definer does); shorthand panic at
definition (`flag.go:889-892`); fmt skips a pointer-receiver `Format` for a value; `%p` leaks a string
Secret; vet silent on `%p` with `Format`; slog TextHandler leaks unexported fields; recvcheck v0.3.1
excludes `*.UnmarshalText`; the `LifecycleStatus` pair and the brainstorm builder lint at 0; viper
BindStruct behaviour and build tag; forbidigo matches `panic`; nolintlint reports an unused
`//nolint:tricorder` (so each D66 suppression lands with its analyzer); all 20 rule IDs match
`^[a-z]+$`; every P3 row has a destination; no upstream fixture has ≥ 6 parameters.

**Could not verify:** the analyzers' behaviour (none exist yet); churn estimates and baselines; D57's
10.1 h; viper v1.21.0 being latest (verified in the brainstorm with `go list -m -versions`); gosec G112's
exact trigger; yaml.v3/TOML `TextMarshaler` claims.
