# Independent re-verification — Phase 6 follow-ups D5, E7, E8, E9b, F2, F12

Repo verified at `main` d44891f (extracted to `/tmp/p6-followups/verify-1/repo`); x/tools v0.50.0, x/sync v0.23.0, gopls v0.22.0 read from the module cache. No repository was mutated.

| ID | Verdict | Step | Reason |
|---|---|---|---|
| D5 | CONFIRM WITH CORRECTIONS | 1 | Go team practice (modernize): report always, let the fix alias a shadowed import; skip only for shadowed builtins |
| E7 | CONFIRM WITH CORRECTIONS | 3 (+D153) | Google's tip settles the rule; no source specifies the "optional" exemption, which would bless in-band errors |
| E8 | CONFIRM WITH CORRECTIONS | 2 (go-standards §13), corroborated at 1 | errgroup is the prescribed home for the error; detection is package-local, so the clause needs a bound |
| E9b | CONFIRM WITH CORRECTIONS | 1 | Facts flow only from import dependencies, so the original ask is infeasible; the Doc line should describe intent, not a false positive |
| F2 | CONFIRM WITH CORRECTIONS | 1 + 2 (YAGNI) | x/tools already exports the wrapper fact cross-package; the local-literal miss is real but currently undocumented |
| F12 | CONFIRM | 1 | Uber puts the unit in the field *name*; a unit-bearing type name does not satisfy it |

## D5
Verified: `slicescontains.go:203-219` reports unconditionally and `refactor.AddImport` (`imports.go:19-37, 67-72`) picks a `FreshName` when `slices` is taken; `minmax.go:109-110, 175-176` skip only when the *builtin* `min`/`max` is shadowed (nothing can be aliased around a builtin). Corrections: (a) go-tricorder emits no `SuggestedFix` (D132, D154; all eight rules use `pass.Reportf`), so "gate only a fix" gates nothing — the concrete change is to delete the three gates at `cmpor.go:98`, `oncefunc.go:132`, `sortedkeys.go:63` and reword `cmpor.go:81-82` ("compiles at stmt"); (b) keep the `PredeclaredAt` gates (`newval.go:205`, `clearloop.go:67, 92`) — they are the minmax case; (c) `boundarycopy.go:232` uses `PackageAt` only to choose message text, not to gate; leave it. No design row records the shadow gate (phase 4 §6.1 conditions 1–6 omit it), so nothing is amended.

## E7
Verified the tip exists verbatim — but under Decisions > Errors > **Returning errors**, not "Contexts": "A function that takes a context.Context argument should usually return an error so that the caller can determine if the context was cancelled while the function was running." Plan ruling 29 (phase 5b plan:443-446) and the Doc (`ctxerr.go:36-38`) already route this through D153. Corrections: (a) drop the "optional" exemption — no primary or custom source specifies it, and "computed from it" admits `storeRejection` (`auth/hmac.go:43-51`), which turns `ctx.Err()` into a reason string, i.e. an in-band error (Google Decisions has an "In-band errors" section on the same page); only `causeOf` (`feed/hub.go:69-74`) returns the cause itself; (b) the other cited corpus hits are true positives, not inspectors: fleet-cli `applyMetadata` (`metadata.go:82-91`) returns `nil, nil` on cancel and diyddns `attempt` (`worker.go:211, 245-246`) returns `""`, so neither caller can tell cancelled from finished.

## E8
Verified: errgroup.go:5-6 and 69-71 ("The error will be returned by Wait"); go-standards §13 lines 622-623 ("Prefer errgroup over manually managing goroutines and channels … never fire-and-forget"); Google best-practices names errgroup for "a group of operations that can all fail or be canceled as a group". D181's "nowhere to go" is therefore superseded by a custom standard — record it as amending D181. `runPruner`/`RetryLoop` are started at `server.go:551-552` with bare `go`. Corrections: (a) the analyzer is modular, so for an exported function (`RetryLoop`, started from package `server`) the package sees zero references; make the errgroup clause fire only when at least one `go` statement in the package starts the function and every other non-test reference does too — never on zero references; (b) D135: the message should name that `Wait` blocks until the goroutines return (today `Server.Run` does not wait), and should say zero-value `errgroup.Group`, which does not cancel on error (errgroup.go:23-24), not `WithContext`; (c) remove the "goroutine entry function" known-false-positive entry from `ctxerr.go:33-34` and `doc.go`.

## E9b
Verified: `go/analysis/doc.go:235-237, 261-263` (facts importable only from "an import dependency of the current package"); gopls `unusedparams/doc.go:19-20` skips exported functions "since they may be address-taken in another package"; unparam `main.go:19` `exported` default `false` (checked at pseudo-version 2026-08-23; unparam has no tags); go-standards §12 line 608 "Define interfaces at the consumer site". Correction: because §12 makes consumer-site interfaces the norm, this is not a rare false positive; under the Google tip it is also not a false positive at all — the consumer's interface in the same module should gain the `error`. Word the Doc line as intended behaviour with that rationale, and keep a D153 nolint only for a consumer interface outside the module. The gopls/unparam alternative (skip all exported methods) is a legitimate precedent the record should note as declined.

## F2
Verified: `printf.go:72-79` `Result.Kind(fn *types.Func)`; wrappers exported as `isWrapper` facts (`printf.go:439-441`) and imported (`663-669`); `doc.go:70-103` covers local function literals, which printf keys by `*types.Var` (`printf.go:125-133`). Correction: the miss is real — `printident.Split` (`printident.go:44-48`) requires a `*types.Func`, so calls through a local literal wrapper are silently skipped — but it is *not* documented: `printfstyle.go:46-51` and `doc.go` list four known false positives, none this. Add it. Also note interface-method wrappers need Go 1.26 files (`doc.go:132-133`).

## F12
Verified: Uber `time.md:123-124` "use int or float64 and include the unit in the name of the field", example `IntervalMillis` (line 146); Kubernetes `api-conventions.md:1222-1228` "Units must either be explicit in the field name … Duration fields must be represented as integer fields with units being part of the field name" (direction only). The defined-type case appears only in the Doc (`timeunit.go:42-44`); 5c addendum §5.7's known-false-positive list does not include it, so the reword touches the Doc alone.

## Not verified
- Churn counts (14/4/27 etc.); no analyzer was run on the corpora.
- Google pages read in full via saved HTML; the WebFetch tool's own reads stopped at 100k chars.
- Whether golangci-lint's `--fix` behaviour (D132's reason) still holds at the current version — not re-checked; immaterial since no fix is proposed.
