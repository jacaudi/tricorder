# Group C: naming/imports/docs (5dg-b) and tests/control flow (5dg-a)

Run 2026-11-09 against `main` at `d44891f` (scratch copy `/tmp/p6-followups/C/src`). Corpora were copied to `/tmp/p6-followups/C/corpora`. Counts are `sg/hc/dd`; `p`/`t` split production and tests. The style-guide quotes come from the 2026-11-06 copies in `/tmp/go-tricorder-5dg/src/`, and the anchors exist in the matching `.html` files. The C8 quotes were re-checked on the live page on 2026-11-09.

### C1: Data-driven `pkgname`
- Objective: report a module package whose name its importers shadow (the D206 follow-up).
- Step: 1
- Verdict: APPLY
- Evidence:
  - GB#shadowing (https://google.github.io/styleguide/go/best-practices#shadowing): "when picking a name for your package, avoid names that are likely to require import renaming or cause shadowing of otherwise good variable names at the client side" (gb.txt:296).
  - GD#package-names (https://google.github.io/styleguide/go/decisions#package-names): "Avoid selecting package names that are likely to be shadowed by commonly used local variable names. For example, usercount is a better package name than count" (gd.txt:29).
  - jacaudi took D206 (Q3) himself.
  - A plugin pass cannot see a package's importers (D232), but `tricorder-module` can.
  - Probe `src/cmd/zzpkgname` (importers only) finds 1/0/4 packages:
    - stormglass `internal/metrics`: 4 locals.
    - diyddns `internal/email`: 22 locals, plus 6 files that import it as `emailpkg`.
    - diyddns `server/feed`: 6 locals.
    - diyddns `server/notify`: 4 locals.
    - diyddns `oidc`: 1 local.
  - The pack's 3/1/9 counts locals anywhere in the module, not only in importers (`.superpowers/research/2026-11-06-phase5dg/probe/main.go:43-52`).
- What to do:
  - New rule `internal/modrules/pkgname`, plus its `modrules.All()` line, a TM- row and the UP-17 Enforced-by cell.
  - It reports a library package when a package that imports it declares a non-field variable (local, parameter, result or range variable) with the package's name.
  - One finding per package, at the package clause in its doc.go, with each importer site as a related location.
  - Size M. Lands in tricorder-module.
  - Fleet effect: 5 package renames.
- Unverified: whether a single importer local (as with `oidc`) is good enough evidence of "commonly used".

### C2: Baseline duplicate pairs (three separate verdicts)

**C2a: revive receiver-naming with ST1006**
- Objective: drop one of the pair.
- Step: 2
- Verdict: APPLY
- Evidence:
  - ST1006 reports only `this`, `self` and `_` (staticcheck v0.8.1 `stylecheck/st1006/st1006.go:55,58`).
  - revive reports those three, plus names over the max length and inconsistent names (revive v1.17.0 `rule/receiver_naming.go:63,73,83`).
  - All three ST1006 golden lines (`up001.go:8,20,38`) are revive lines too (`expected.txt:147-151,201-203`).
  - Corpora: 0/0/0 for both.
  - KISS: "can I remove this … and still meet a present requirement? Yes → remove it."
- What to do:
  - Change staticcheck `checks` to `[all, -ST1006]`, with a comment naming revive receiver-naming.
  - The golden file loses 3 lines; RULES.md UP-1 drops ST1006.
  - Size S. Baseline config.
- Unverified/caveat:
  - The fleet floor's default staticcheck checks include ST1006 (golangci-lint `staticcheck.go:62`).
  - `floor:check` (`scripts/floor-check.sh`) doesn't compare staticcheck checks, so it still passes, and enforcement coverage stays a superset.
  - If go-standards §8.5's "superset of the fleet floor" means check-for-check, make this ASK.

**C2b: gocritic importShadow with revive import-shadowing**
- Objective: drop one of the pair.
- Step: 3
- Verdict: DROP→RESEARCHED
- Evidence:
  - gocritic gets package names from type information (`linter.go:281`). It only checks function signatures and `:=`/`var`/`const` in bodies (`astwalk/local_def_walker.go`).
  - revive guesses the name from the import path and checks every declaration, including range variables and function-literal parameters (`rule/import_shadowing.go`).
  - In a run (`/tmp/p6-followups/C/c2`), only gocritic reported `thing := thing.N()` (directory `go-thing`), and only revive reported `for _, url := range raw`.
  - `import-shadowing` is a fleet-floor revive rule, and `floor:check` item 2 requires it.
  - Corpora: 0/0/0.
  - GB#shadowing (gb.txt:296) is the rule both tools enforce in part.
- What to do (replacement): keep both and document them as complementary (a config comment and a RULES.md UP-17 note). Remove this pair from the roadmap's list. Size S.
- Unverified: I found no primary source about duplicate linters as such.

**C2c: revive var-naming with ST1003**
- Objective: drop one of the pair.
- Step: 2
- Verdict: APPLY (drop ST1003)
- Evidence:
  - The initialism lists differ:
    - ST1003's default list (staticcheck `config/config.go:167-175`) has AMQP, GID, RTP, SIP and TS, which revive lacks (`internal/rule/name.go:12-52` plus the baseline's `[DB, IOS, GRPC]`).
    - revive's list has IDS, LHS, RHS, IOS and GRPC, which ST1003 lacks.
  - Every ST1003 golden line has a revive line at the same place: var-naming, or package-naming for up009 (`expected.txt:132-133,159-172,185-198`).
  - Corpora: ST1003 reports 0/0/6 (five `…Ts` and one `IdP`); revive reports 0.
  - When revive is given the five extra initialisms and ST1003 is off, revive reports all five `Ts` lines. Only `IdP → IDP` is lost.
  - That loss is correct: GD#initialisms says a mixed-case initialism "should appear as it would in standard prose" (gd.txt:88).
  - ST1003 is off in the floor's defaults; var-naming is a floor rule and must stay.
  - KISS, and DRY tier A: one initialism list.
- What to do:
  - Add `-ST1003` to the staticcheck checks.
  - Set revive var-naming's second argument to `[DB, IOS, GRPC, AMQP, GID, RTP, SIP, TS]`.
  - The golden file loses 14 lines and gains none.
  - In RULES.md, GS-2, EG-N1 and UP-9 move to revive package-naming; EG-N12, UP-3, UP-4 and UP-5 drop ST1003.
  - Size M. Ship it in its own commit.
- Unverified: whether ST1003 catches other shapes revive misses outside the three corpora and the catalogue.

### C3: `timeunit.lastWord` → `nameident.Words`
- Objective: replace the hand-written word splitter with `nameident.Words`.
- Step: 2
- Verdict: APPLY
- Evidence:
  - DRY tier A, one named algorithm. D223 names "the words of a MixedCaps name" as shared knowledge, with 4 consumers.
  - A probe over 194,390 distinct identifiers (corpora, self and GOROOT/src) found:
    - The last word differs for 6,718 of them; lastWord mis-splits, e.g. `IFT_IEEE80212` → `E80212`.
    - `hasUnit` changes for only one: `min_`.
- What to do:
  - Delete `lastWord` (timeunit.go:366-387); `hasUnit` uses the last element of `Words` (empty → false).
  - Align the Doc at timeunit.go:27-29.
  - Kind: refactor. Size S.
- Unverified: I did not run `task ci` with the change.

### C4: `ptrparam` → `ifaceident.Fixed`
- Objective: replace `!Foreign && !Local` with `ifaceident.Fixed`.
- Step: 3
- Verdict: DROP→RESEARCHED
- Evidence:
  - ptrparam only checks declared methods with bodies, so swapping in Fixed (`ifaceident.go:59`) changes one thing: the override clause.
  - Run (`zzc4`): ptrparam reports both `(*Inner).Add` and the overriding `(*Outer).Add`; with Fixed, the override would be skipped.
  - Fixed's stated reason is about renames: "renaming it would still compile, through the promoted method".
  - A retyped override does not compile silently. I built it: changing `Outer.Add` to take `int` gives "cannot use &x (value of type *int) as int value".
  - The one silent effect (a dynamic `interface{Add(*int)}` check) applies to every method ptrparam reports, override or not.
  - So this is different knowledge, and DRY's extraction gate fails.
  - Direction from other linters: unparam skips methods that are "required to implement an interface" and has no override clause (`mvdan.cc/unparam check/check.go:546,553-556`).
- What to do (replacement): keep the current check, add a comment at ptrparam.go:55 saying why it doesn't use Fixed, and remove the roadmap item. Size S.
- Unverified: none.

### C5: Receiver base type, one helper
- Objective: extract the receiver-type steps that recvname and namerepeat both spell.
- Step: 2
- Verdict: APPLY
- Evidence:
  - The Go spec calls it "receiver base type" and allows aliases of pointers (go_spec.html:3000,3068).
  - There are seven copies:
    - `recvname.namedType`
    - `namerepeat.receiverNames`
    - `refrecv.receiver` (:73)
    - `strenumcodec.receiverType` (:103)
    - `ptrstringer.ownType` (:73)
    - `buildererr.named` (:61)
    - `geninst.receiverBase` (:163)
  - `boundarycopy.receiverName` is a similar variant that builds message text.
  - Two of the copies are wrong for `type P = *T`, confirmed by run:
    - refrecv misses `func (m PM) Get`.
    - ptrstringer reports `*p` inside `func (p PT) String()` and advises "pass p", which would recurse forever.
  - DRY tier A: the copies have already diverged.
- What to do:
  - Add `typeident.ReceiverBase(t) (*types.Named, *types.Alias)`: strip a pointer, record and strip an alias, strip a pointer again, and return the origin.
  - Replace all seven copies.
  - Add tests for the refrecv and ptrstringer fixes.
  - Size M.
- Unverified: whether more copies exist under other names. I only searched for `Recv()` users and `types.Alias)`.

### C6: ifaceident constraint check
- Objective: when binding a generic interface's type parameters, check their constraints.
- Step: 1
- Verdict: APPLY
- Evidence:
  - Go spec: "After substitution, each type argument must satisfy the constraint … Otherwise instantiation fails" (go_spec.html:4401-4403).
  - go/types offers `Instantiate(…, validate)` (instantiate.go:54) and `Satisfies` (api_predicates.go:70).
  - Run (`zzc6`): with `Logger[T fmt.Stringer]` and a printf wrapper `L.Log`, printfname reports `Logger.Log` (c6.go:8) instead of `L.Log`. The path is `LocalMethods` → `implementedBy` (printfname.go:114).
  - So "can only lose reports" is false.
- What to do:
  - After `unify` binds every parameter, validate the bound types. When some parameters are unbound, keep today's match.
  - Tests: the zzc6 pair, plus a getter or canonmethod case.
  - Size M. Schedule with E9, which also touches ifaceident's generic matching.
- Unverified: behaviour when only some parameters are bound.

### C7: blankimport and revive's grouped blank imports
- Objective: report the blank imports that revive's group rule skips.
- Step: 1
- Verdict: APPLY
- Evidence:
  - GD#import-blank: "Avoid blank imports in library packages, even if the library indirectly depends on them", and "The following are the only exceptions to this rule" (nogo, embed) (gd.txt:449-456).
  - CRC#import-blank says the same.
  - revive skips a blank import when the previous import is also blank, isn't `embed`, and is on the line directly above (`rule/blank_imports.go:31-47`).
  - Baseline run (`c7/`): in a group of gif (commented), jpeg and png, only gif is reported. With gif removed, only jpeg is reported; png stays hidden.
  - So N blank imports take N fix rounds to surface.
- What to do: blankimport also reports an uncommented, non-exempt library blank import whose previous import is a blank non-`embed` import on the line directly above. Cite revive's skip condition at the code. Size S.
  - Alternative: blankimport owns UP-24 entirely and revive `blank-imports` goes off (it is not a floor rule), as D214 did. This reverses D225, so it is not the default.
- Unverified: none.

### C8: linebreak and call-argument headers (marked for jacaudi; settled by the flow)
- Objective: report an `if`/`for`/`switch` header that is broken only inside a call's arguments.
- Step: 1
- Verdict: APPLY
- Evidence (GD; confirmed on the live page 2026-11-09):
  - GD#conditionals-and-loops: "An if statement should not be line broken; multi-line if clauses can lead to indentation confusion." … "if statements that contain closures or multi-line struct literals should ensure that the braces match to avoid indentation confusion." … "Similarly, don't try inserting artificial linebreaks into for statements." … "switch and case statements should also remain on a single line."
  - GD#function-formatting: "function and method calls should not be separated based solely on line length." … "If the API cannot be changed or if the local call is unusual … it is always permissible to add line breaks if it aids in understanding the call."
  - GD#indentation-confusion: "Avoid introducing a line break if it would align the rest of the line with an indented code block."
  - The exceptions are named, and a call's arguments are not among them. Moving the call above the `if` satisfies both rules, and ifassign skips a multi-line `:=` (ifassign.go:142,164-166).
  - D218's approved text and the pack's Q14 already reported this case. The §9a narrowing came from the 5dg-a controller (progress.md:153-154).
- Churn (re-measured):
  - Today: 1/1/0 p, 1/2/4 t.
  - The change adds 0/5/7 p and 16/5/58 t, 91 lines in all. Self: 0.
  - The roadmap's figures are totals and also include the type-literal skip.
  - Of the 91, 54 use the "trailing" form, where the arguments run onto the header's last line; 37 close the call on its own line.
- What to do:
  - Drop `*ast.CallExpr` from the skip list at linebreak.go:114.
  - The argument-break cases in conditionskips.go become `want` lines; the closure case stays clean.
  - Update the Doc and the TR row.
  - The fleet fix ships in its own labelled commit (diyddns +65, over the threshold of 20).
  - Size S.
- Unverified: none.

### C9: subtestname and `tt := tt`
- Objective: resolve a `tt := tt` copy so the names read through it are checked.
- Step: 3
- Verdict: DROP→RESEARCHED
- Evidence:
  - Go spec: range variables get "new variables" on each iteration [Go 1.22] (go_spec.html:6848-6852).
  - `forvar` (x/tools v0.50.0 modernize doc.go:184-190): "making this pattern redundant".
  - `forvar` is in `modernize.Suite` (:40), and the baseline enables the whole suite. GS-76 is ENFORCED.
  - Corpora and self have 0 `x := x` lines.
- What to do (replacement): no resolver. Optionally name `forvar` (GS-76) in subtestname's Doc. Size S.
- Unverified: `forvar` only removes copies at the start of the loop body, so a later copy or a renamed one (`tc := tt`) stays unseen. There are 0 in the corpora.

### C10: identExprs
- Objective: extract the `identExprs` adapter once a third copy appears.
- Step: 2
- Verdict: APPLY (nothing to do now)
- Evidence: DRY tier B ("decide on the third") plus the extraction gate. There are two verbatim copies (emptyslice.go:175, fieldcompare.go:152). `make([]ast.Expr` appears nowhere else.
- What to do: keep it as a trigger. When a third copy appears, the gate may still say "duplicate", because a `[]*ast.Ident` → `[]ast.Expr` adapter holds no knowledge that changes.
- Unverified: none.

### Summary

| ID | Step | Verdict | Size | Lands in |
|---|---|---|---|---|
| C1 | 1 | APPLY | M | tricorder-module `internal/modrules/pkgname` |
| C2a | 2 | APPLY | S | baseline config |
| C2b | 3 | DROP→RESEARCHED | S | config comment, RULES.md |
| C2c | 2 | APPLY | M | baseline config, RULES.md, golden |
| C3 | 2 | APPLY | S | `analyzers/timeunit` |
| C4 | 3 | DROP→RESEARCHED | S | ptrparam comment |
| C5 | 2 | APPLY | M | `internal/typeident` + 7 sites |
| C6 | 1 | APPLY | M | `internal/ifaceident` |
| C7 | 1 | APPLY | S | `analyzers/blankimport` |
| C8 | 1 | APPLY | S | `analyzers/linebreak` |
| C9 | 3 | DROP→RESEARCHED | S | subtestname Doc |
| C10 | 2 | APPLY (deferred) | S | `internal/exprident` |

- Step-3 items: C2b, C4, C9.
- ASK items: none. C8 is settled by step 1 but reverses §9a, so tell jacaudi.

### Other things I found (parked)
1. RULES.md:282 (GS-76) lists copyloopvar as an enforcer, but the baseline doesn't enable it.
2. RULES.md UP-98 says ENFORCED while C8 is still open.
3. GD's IdP rule contradicts ST1003's advice. This supports C2c.

