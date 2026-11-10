# Group E: concurrency follow-ups (slice 5b), run through the decision flow

Base: main@d44891f, go1.27.3, x/tools v0.50.0, golangci-lint v2.14.0 (`bin/custom-gcl`, revive v1.17.0). Churn figures are stormglass/fleet-cli/diyddns copies, tests included. "std" means go1.27.3 `std` with tests, run through a multichecker built from the scratch copy.

### E1: Enable revive `forbidden-call-in-wg-go`
- Objective: add `- name: forbidden-call-in-wg-go` to the baseline's revive rules.
- Step: 1
- Verdict: APPLY
- Evidence:
  - Go docs: `$GOROOT/src/sync/waitgroup.go:223` says of `(*WaitGroup).Go`: "The function f must not panic." Lines 239-251 explain why: Go skips `Done` and re-panics.
  - Linter: golangci-lint v2.14.0 pins revive v1.17.0 (`go.mod:102`). Its `RULES_DESCRIPTIONS.md:1044-1056` says: "This rule ensures that functions don't panic as is specified in the documentation of `WaitGroup.Go` … [and] warns against … accidentally leaving behind a call to `WaitGroup.Done`".
  - method.md: prefer enabling an existing linter.
  - Probe (custom-gcl, this rule alone):
    - A positive control is reported: `panic` and `defer wg.Done()` inside `wg.Go`.
    - Corpora 0/0/0; go-tricorder self-lint 0; e2e upstream fixtures 0, so no golden change.
  - Limits, from source and probe:
    - It matches only an identifier literally named `wg` (`rule/forbidden_call_in_wg_go.go:64`, `IsPkgDotName(call.Fun, "wg", "Go")`). `s.wg.Go(func(){panic(…)})` and `group.Go(…)` were not reported.
    - It walks only FuncDecl bodies.
    - It runs only for Go ≥ 1.25 (`:17`); the fleet's go directives (1.25.0, 1.26.6, 1.27.1) qualify.
  - Interplay: a `panic` inside `wg.Go` in library code is also reported by tricorder `libpanic` (libpanic.go:26-33 reports every non-exempt panic outside `main` and tests). That gives two findings on one line.
- What to do: add one line plus a source comment to `config/golangci.yml` revive rules, and add the rule to RULES.md GS-85's enforcement cell. S. Lands in the baseline config. Possible follow-up, outside this item: a typed check for WaitGroups not named `wg` would fit `gofatal`, which already matches `(*sync.WaitGroup).Go` by object.
- Unverified: why the 5b recon parked it (no reason is recorded in docs/ or .superpowers/); churn in the fleet beyond the three corpora.

### E2: One home for the spawner names and `FuncDecls`
- Objective: (a) keep the goroutine-starting method names that `gofatal` and `nogoinctor` both spell in one place; (b) move `cobraident.FuncDecls` to a neutral package. Its users are `golife`, `mainexit`, `cobraout` and cobraident itself.
- Step: 2
- Verdict: APPLY
- Evidence:
  - (a) DRY tier A, engineering principles: "external contracts … two copies is enough".
    - `"(*sync.WaitGroup).Go"` and `"(*golang.org/x/sync/errgroup.Group).Go"` appear at gofatal.go:66,68 and at nogoinctor.go:66,68.
    - Extraction gate: the shared knowledge is "which calls run their function argument in a new goroutine". It changes when sync, x/sync, time or context add such an API.
    - The copies have already drifted. `gofatal` has `TryGo` (:70); `nogoinctor` has `time.AfterFunc` (:70) but no `TryGo`.
    - Probe: `nogoinctor` reports `NewGo`'s `g.Go(…)` but not `NewTry`'s `g.TryGo(…)`. x/sync v0.23.0 errgroup.go:104: "TryGo calls the given function in a new goroutine…".
    - `gofatal` misses `time.AfterFunc`, which "calls f in its own goroutine" (`$GOROOT/src/time/sleep.go:173-174`). Google best practices: "it is incorrect to call t.FailNow, t.Fatal, etc. from any goroutine but the one running the Test function".
  - (b) SOLID S, engineering principles: "one actor per unit … In Go the unit is the package".
    - cobraident's doc reads "identifies cobra commands and their handler functions" (doc.go:1-2).
    - Yet `golife.go:40`, which has nothing to do with cobra, and `mainexit.go:45` import cobraident for a generic declaration map.
    - Plan 5b ruling 16: "a follow-up moves it to a neutral package".
    - objident's doc already covers "which declared functions are used as values" (`objident.UsedAsValues`).
- What to do:
  1. Move `FuncDecls` to `objident.FuncDecls(info *types.Info, files []*ast.File)`; it uses only `pass.TypesInfo`. Update cobraident.Handlers, cobraout/silence.go:22, golife.go:40 and mainexit.go:45, and widen objident's doc.
  2. Add one matcher, for example `objident.Spawner(info, call) (*types.Func, bool)`. It covers the union of both lists: `(*sync.WaitGroup).Go`, errgroup `Go` and `TryGo`, and `time.AfterFunc`.
     - Each analyzer keeps its own message labels.
     - `nogoinctor` gains `TryGo`. `gofatal` gains `time.AfterFunc`; its `len(call.Args) != 1` guard must take the function argument by position.
     - `context.AfterFunc` ("arranges to call f in its own goroutine", context.go:309) is a candidate member.
  3. Add fixtures for the new reports. Corpora contain no `TryGo` or `AfterFunc`, so churn is 0.
  - Size: M. Lands in the internal helper and the plugin analyzers.
- Unverified: none. The choice of objident as the home is a judgement call based on its doc.

### E3: `lockdefer`: select, labeled Lock, re-Lock after unlock-before-blocking
- Objective: (a) count a `select` whose every clause unlocks as a release; (b) check a labeled `Lock`; (c) stop reporting a re-`Lock` after unlock-before-blocking.
- Step: 1
- Verdict: APPLY
- Evidence:
  - D180 (jacaudi) says to report only "a lock still held at a return, panic, goto or outward branch, or past the end of its statement list". Its stated reason: "Go canon uses it … to unlock before blocking".
  - (c) The Go team's own code has this shape, and all of these are reported today:
    - `$GOROOT/src/net/http/transport.go:3000-3004`
    - `net/http/internal/http2/transport.go:2012-2014` (`cc.mu.Unlock() // avoid any deadlocks in MarkDead`)
    - `testing/testing.go:1060-1066` (under a deferred RUnlock)
    - `sync/cond.go:70-72`
  - Std run, lockdefer only: 54 findings. The restore-exemption probe removes 9 and adds none. Six of the nine are inside `if` bodies, not loops, so the shape is not loop-specific.
  - (a) Go spec, Select statements: "a single one that can proceed is chosen … Otherwise, if there is a default case, that case is chosen." Exactly one clause runs.
    - Probe: today it is reported as "has no matching Unlock".
    - With a `default` clause the message is wrong. It says "still held at the return on line 39", a return reached after every clause had already unlocked.
  - (b) Uber, "Defer to Clean Up": "Use defer to clean up resources such as files and locks." A label does not change that.
    - Probe: a labeled lock held at a `return`, and one held at a `goto` back to its own label (a self-deadlock), are both unreported today.
    - Plan ruling 6 records this as a miss.
  - Corpora 0/0/0 before and after; self-lint 0. Existing fixtures pass with all probe gates on.
  - **Trap:** simply skipping the re-Lock loses a true positive.
    - Plan ruling 3 depends on "the re-Lock is itself checked". `unlockedBefore` counts an earlier unlock in an enclosing list even when a re-Lock follows it.
    - Probe `restoreThenReturn` (`Unlock; <-ch; Lock; if … { return -1 }`, outer lock released by hand) is reported today and lost under the naive skip.
    - Making `unlockedBefore` stop at the nearest earlier lock or unlock restores it, now reported at the outer Lock, and std stays at −9. But the existing fixture `exits.go:189 relock` then double-reports.
- What to do, in `lockdefer.go`:
  - `releases` handles `*ast.SelectStmt`: at least one clause, and every CommClause unlocks.
  - `lockStmt` unwraps `*ast.LabeledStmt`.
  - A restore re-Lock is not checked for "past the list". A restore re-Lock is one whose own list has an earlier unlock of the same receiver, with no lock of that receiver before that unlock.
  - `unlockedBefore` uses ownership: the nearest earlier statement decides.
    - An unlock means the lock is released.
    - A re-Lock that is checked on its own owns the exit.
    - A restore re-Lock means the lock is held, and the outer lock owns the exit.
  - Fixtures for all three shapes, plus `restoreThenReturn` and the existing `relock`.
  - Update the Doc and add an "Amended" note under design §7.1, covering rulings 5 and 6.
  - Size: M. Lands in the plugin analyzer.
- Unverified: the ownership refinement was reasoned out and only the nearest-statement variant was run. (a) and (b) have 0 hits in std and the corpora, so they are preventive.

### E4: `lockdefer`: count t.Fatal, FailNow and Goexit as exits
- Objective: count `runtime.Goexit` and test-stopping calls as exits in lockdefer.
- Step: 1
- Verdict: APPLY
- Evidence:
  - `$GOROOT/src/runtime/panic.go:672-673`: "Goexit runs all deferred calls before terminating the goroutine."
  - `$GOROOT/src/testing/testing.go:1072-1074`: "FailNow … stops its execution by calling runtime.Goexit (which then runs all deferred calls…)".
  - So only a deferred unlock runs. This is the case Uber's "Use defer to clean up resources such as files and locks" exists for (uber-go/guide style.md, fetched 2026-11-09).
  - DRY tier A: `testident.Stops` already keeps "stops a test" in one place (D170, plan ruling 10).
  - Probe: today, `t.Fatal` and `runtime.Goexit` with a lock held are not reported, while `panic` is. With the patch both are reported, and existing fixtures pass.
  - Std: 4 new findings:
    - crypto/tls/handshake_test.go:698
    - runtime/crash_test.go:143
    - sync/mutex_test.go:83
    - sync/rwmutex_test.go:113
  - `crash_test.go:143-147` is a real latent hang. The package-level `testprog` lock is still held after `t.Fatalf`, so every later `buildTestProg` blocks.
  - Corpora 0/0/0; self-lint 0.
- What to do:
  - `exitKind` returns `exprident.Print(call.Fun)` when `testident.Stops(info, call)` holds or `objident.PkgFunc(info, call, "runtime") == "Goexit"`.
  - `os.Exit` and `log.Fatal` stay out: the process ends, deferred calls do not run, so "defer" advice does not apply.
  - Fixtures, including an os.Exit negative case. Update the Doc and amend §7.1's exit list.
  - Size: S. Lands in the plugin analyzer.
- Unverified: none.

### E5: `nocopy`: copies boxed into an interface parameter
- Objective: report a hazard-type copy passed to an interface parameter.
- Step: 1
- Verdict: APPLY
- Evidence:
  - CRC "Copying" (go.dev/wiki/CodeReviewComments, fetched 2026-11-09): "In general, do not copy a value of type T if its methods are associated with the pointer type, *T."
  - govet copylocks reports every call argument, whatever the parameter type (x/tools v0.50.0 copylock.go:168-171). nocopy mirrors it (D182; plan ruling 17, "exact parity with the enabled linter").
    - Probe: `go vet -copylocks` gives "call of fmt.Println copies lock value".
  - nocopy is inconsistent with itself. It reports `var a any = *b` but skips interface parameters (nocopy.go:90, ruling 18).
  - Interplay: `ptrstringer` already reports `fmt.Println(*b)` and `fmt.Println(*sb)` (confirmed by probe). It does not report `*bytes.Reader`, which has no String method.
  - Probe patch:
    - It reports `fmt.Println(*b)` and `fmt.Println(*r)`.
    - The fixture `testdata/a/calls.go:33` flips.
    - Std +0, corpora 0/0/0, self-lint 0.
- What to do:
  - In `args`, check interface parameters too. Skip arguments of calls that `printident.Split` classifies as print calls: printing is ptrstringer's domain, fmt only reads the copy, and this avoids double reports (D176).
  - nocopy then needs `Requires: printf.Analyzer`, which D169 allows.
  - Fixtures: `m.Store(k, *b)` and `context.WithValue(ctx, k, *b)` are reported; `fmt.Println(*b)` stays unreported by nocopy.
  - Add a note to design §7.4 (ruling 18 reversed).
  - Size: S. Lands in the plugin analyzer.
- Unverified: the cost of adding Requires, though printf's result is shared per D169.

### E6: `nocopy`: range over a type-parameter slice
- Objective: report the range value over a type parameter whose type set is slices, arrays or maps of a hazard type.
- Step: 1
- Verdict: APPLY
- Evidence:
  - CRC "Copying", as in E5.
  - `$GOROOT/src/go/types/typeparam.go:95-96`: "Underlying returns the underlying type of the type parameter t, which is the underlying type of its constraint. This type is always an interface." So the switch at nocopy.go:141 skips type parameters.
  - Probe: `func each[S ~[]bytes.Buffer]` is unreported, while plain `[]bytes.Buffer` is reported.
  - copylocks checks the range variable's own type (copylock.go:210-237). Probe: "range var v copies lock: sync.Mutex" for `S ~[]sync.Mutex`.
  - The corpora have no `~[]` or `~map[` constraints, so churn is 0.
- What to do: for a `*types.TypeParam` operand, accept it when every term of its constraint's union has a slice, array or map underlying type. go/types exports no core-type helper, so walk the terms directly. Add a fixture. Size: S. Lands in the plugin analyzer.
- Unverified: none.

### E7: `ctxerr`: functions that inspect cancellation
- Objective: exempt functions "whose job is to inspect cancellation" from the cancellation message.
- Step: 3
- Verdict: DROP→RESEARCHED (needs re-verification)
- Evidence:
  - Step 1: no source defines this exemption.
    - Google decisions (fetched 2026-11-09): "Tip: A function that takes a context.Context argument should usually return an error so that the caller can determine if the context was cancelled while the function was running."
    - "Usually" is judgement; RULES.md UP-55 already says so.
    - No established linter implements UP-55.
  - Step 2: no personal-standard section covers it.
  - Research: the obvious static test ("Err or Cause decides the returned value") would also exempt true positives:
    - fleet-cli `internal/forgejo/metadata.go:82-91`: `if ctx.Err() != nil { return nil, nil }` erases the cancellation.
    - diyddns `notify/worker.go:245-246`: `return ""`.
    - Meanwhile the intended targets are `feed/hub.go:69` causeOf, which returns the cause, and `auth/hmac.go:43` storeRejection, which returns a "cancelled" reason.
  - D153 already covers this with documented known false positives plus nolint. ctxerr's Doc and doc.go already list causeOf, runStream and storeRejection (plan ruling 29).
- What to do (replacement): leave the broad exemption dropped and keep the D153 nolint route.
  - The only shape that meets the Tip's purpose by construction: exempt a function whose returned value is the `ctx.Err()` or `context.Cause(ctx)` value itself, or is computed from it. That means inside the return expression, or in the initializer of a variable that is returned.
  - Effect: −1 (causeOf). storeRejection and runStream keep their nolint.
  - Size: S. Lands in the plugin analyzer.
- Unverified: that criterion's corpus effect was read from the code, not run.

### E8: `ctxerr`: functions only ever started with `go`
- Objective: skip a declaration that non-test code only ever starts with `go`.
- Step: 3
- Verdict: DROP→RESEARCHED (needs re-verification)
- Evidence:
  - Step 1: no source exempts goroutine entry functions. errgroup exists to give their errors somewhere to go.
    - x/sync v0.23.0 errgroup.go:5-6: "provides synchronization, error propagation, and Context cancellation for groups of goroutines".
    - errgroup.go:69-72: "The first goroutine in the group that returns a non-nil error will cancel the associated Context… The error will be returned by Wait."
  - Step 2: go-standards §13 points the other way: "Use `golang.org/x/sync/errgroup` for bounded concurrent work with error propagation. Prefer `errgroup` over manually managing goroutines and channels."
  - Tension: D181's rationale ("nowhere to go when started with go") and plan ruling 27 (D133) argue for silence. The re-verifier should weigh D181 against §13.
  - E8 as stated would silence exactly the two known false positives ctxerr's Doc already lists:
    - diyddns RetryLoop (oidc/manager.go:130, started at server.go:552)
    - runPruner (pruner.go:38, started at server.go:551)
- What to do (replacement): keep reporting. When every non-test reference to the declaration is the function of a `go` statement, the message names the change (D133/D135): "…; return the error and start it with errgroup.Group.Go, whose Wait returns it (go-standards §13)". Size: S. Lands in the plugin analyzer.
- Unverified: which reading jacaudi prefers, D181's or §13's.

### E9: `ifaceident.Foreign` misses
- Objective: match (a) an imported generic interface and (b) an interface declared by a consumer that the implementor does not import.
- **E9a.** Step: 1. Verdict: APPLY (docs only; the code already shipped).
  - Evidence:
    - Commit 6a44193 (2026-11-08): "ifaceident compared an interface method with types.Identical, which never holds when the signature mentions the interface's own type parameters … Matching now unifies the two signatures". The code is at ifaceident.go:135-223.
    - Probe: `X.Run(ctx, int)` satisfying the imported `dep.Runner[int]` is no longer reported.
    - The roadmap line (roadmap.md:356-358, from db513e7 on 2026-10-17) predates the fix.
  - What to do: strike clause (a) from the roadmap. Size: S. Lands in docs.
  - Unverified: none.
- **E9b.** Step: 3. Verdict: DROP→RESEARCHED (needs re-verification).
  - Evidence:
    - Impossible in a modular analyzer. x/tools go/analysis/doc.go:235-236: "The driver program ensures that facts for a pass's dependencies are generated before analyzing the package." The implementor is analyzed before its consumer.
    - gopls v0.22.0 `internal/analysis/unusedparams/doc.go:19-21` handles the unknowable case: "exported functions or methods, since they may be address-taken in another package" are ignored.
    - unparam skips exported functions by default (`-exported` default false, main.go:19) and tracks interface conversions in its loaded program (check.go:402-405).
    - A blanket skip conflicts with D153.
    - Under go-standards §12 ("the implementation just satisfies it") a consumer interface follows the implementor, so the method's signature is its own author's choice. "Return the error" applies to the method and to the consumer's interface alike.
    - Probe: `impl.Mailer.Notify` satisfying `cons.notifier` is reported, confirming the miss.
    - Corpora: 0 such hits. The 5 exported-method hits are all used through concrete types.
  - What to do (replacement): leave `Foreign` unchanged. Optionally add one Doc line: "a method that satisfies a consumer's interface is reported; change the interface with it." Size: S. Lands in docs.
  - Unverified: hits in the fleet beyond the three corpora.

## Summary table

| ID | step | verdict | size | lands in |
|---|---|---|---|---|
| E1 | 1 | APPLY | S | baseline config (+RULES GS-85) |
| E2 | 2 | APPLY | M | internal/objident + gofatal, nogoinctor, golife, mainexit, cobraout, cobraident |
| E3 | 1 | APPLY | M | plugin analyzer lockdefer (+design §7.1 note) |
| E4 | 1 | APPLY | S | plugin analyzer lockdefer (+design §7.1 note) |
| E5 | 1 | APPLY | S | plugin analyzer nocopy (+design §7.4 note) |
| E6 | 1 | APPLY | S | plugin analyzer nocopy |
| E7 | 3 | DROP→RESEARCHED | S (replacement) | plugin analyzer ctxerr |
| E8 | 3 | DROP→RESEARCHED | S (replacement) | plugin analyzer ctxerr |
| E9a | 1 | APPLY (docs; code shipped in 6a44193) | S | docs/roadmap.md |
| E9b | 3 | DROP→RESEARCHED | S (doc line) | ctxerr Doc |

**Step-3 items:** E7, E8, E9b. **ASK items:** none.
