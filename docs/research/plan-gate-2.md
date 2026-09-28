> **Provenance:** plan gate #2 (sr-eng-review) on the plan @ 1097e79, 2026-09-28; it replayed all 17 tasks (305 actions) in a fresh clone. Scratchpad paths were throwaway.

## Plan gate review, pass 2: go-tricorder Phase 1 plan @ 1097e79

**Verdict: 2 Blocking.** Under feature-workflow SKILL.md:186, a second Blocking pass halts the run. Both fixes are one-line text changes and neither reopens a settled decision.

Apart from those two, the revised plan ran end to end:
- I replayed all 17 tasks in order (305 actions) in a fresh clone of HEAD 1097e79, at `/tmp/claude-501/-tmp-spike-go-lint/22482401-cfad-4f66-bc41-bf9df9229df1/scratchpad/plangate2/sim`. The only local change was `commit.gpgsign=false`.
- The replay was fence-aware and applied every Create, exact-match Edit and Append as written.
- Every Run command went through the same `rtk hook claude` rewrite the builders get, and ran under zsh, the builders' shell.
- `task ci` exited 0 and the final tree was clean with 19 commits.
- The user's worktree is untouched: HEAD 1097e79, clean.

### 1. Pass-1 findings: status

| Finding | Status | What I checked |
|---|---|---|
| B1 go.sum / tidy | FIXED | Task 3 Step 1 `go mod tidy && grep -c …` printed `2`. Commit includes go.mod/go.sum; tree clean after every commit. |
| B2 pin regex | FIXED | `requireLine` matches both forms. `TestGoModPins` passes on the mixed single-line + block go.mod that the plan's commands produce. `TestDirectRequiresParsesBothForms` pins this. |
| B3 writes outside worktree | FIXED | Global Constraints (plan:43) allow the tool caches plus `mktemp` files deleted in the same step. No `/tmp` literal is left in the plan. Task 13 S6, Task 15 S5, Task 16 S4 and Task 17 S3 all use `mktemp`. |
| S1 floor:check paths | FIXED | Mutations adding `internal$` to linters paths and to formatters paths each print only `FAIL 10`. |
| S2 D40 | FIXED | D40 is revised. The §15.2 snippet and prose redact for every verb, JSON and slog (verified). |
| S3 Viper decode | FIX INTRODUCED NEW DEFECT | `slog.Level` now decodes, but the hook drops Viper's default slice hook. See S-1. |
| S4 newval fix | FIXED | `sharedLine` fixture is reported with no fix; golden passes. The narrowing is not in design §6.7 (Minor m-2). |
| S5 commit Run/Expected | FIXED | All 17 commit steps have Run/Expected, with BLOCKED-on-signing wording. |
| S6 `Kind:` | FIXED | D42(8). SKILL.md:173 only applies to tasks that rewrite a file. All 20 registry edits matched exactly once, and the resulting `tricorder.go` and `tricorder_test.go` are byte-identical to the prototype. |
| S7 report position | FIXED | D42(6); §6.4 updated. |
| S8 setting comments | PARTIAL | `spancheck:` has no comment at all (yq `head_comment` shows none on the key or its child). The ledger's claim that comments were added "for every linter setting" is false. |
| S9 missing tests | FIXED | `ctxname/testdata/a/gen.go` covers the shared `scope.Files`. `reassignedSource` negative added. `TestSelectErrorListsValidRules` added. |
| S10 RULES.md | FIXED | EG-E2, EG-D1, EG-ER10, EG-ER6, EG-I3, EG-CC6, SR-1, SR-2 and SR-7 are corrected; none of the stale phrases remain. |
| Minor: `task ci` runs e2e | FIXED | D42(5). |
| Minor: §4.2 message shape | PARTIAL | `tlsfloor` puts text after the `(ref)`. `benchloop`'s extra text is required by §6.9. |
| Minor: nogoinctor matches `new` | FIXED | |
| Minor: chandir generated files | FIXED | |
| Minor: T15 `git diff`, T16 `grep` exit, BSD `sed`, commit trailer | FIXED | |
| Minor: §14.2, §8.1, 12-factor disposability snippet, `zz_stubs`, changelog, §13.2 `%q`, chaski item | FIXED | |
| Minor: README v0.1.0, TDD exemptions | FIXED | |

### 2. Blocking

**B-1. The registry count check expects the wrong number in all ten analyzer tasks (Tasks 3–12, Step 5).**
- Every task runs `grep -c '\.Analyzer,' tricorder.go` and expects `1` through `10`.
- The pattern also matches `func Select(disable []string) ([]*analysis.Analyzer, error)` and `selected := make([]*analysis.Analyzer, 0, len(all))`.
- Raw output in the sim was 3, 4, …, 12. The prototype's own `tricorder.go` gives `12`, so this check was never run.
- Plan:44 says "If a command's output differs from `Expected:`, stop and report BLOCKED". A literal builder therefore stops at Task 3 Step 5.
- **Fix:** use `grep -cE '^[[:space:]]+[a-z]+\.Analyzer,$' tricorder.go`. Verified: it prints `1` at Task 3 and `10` at Task 12. Alternatively, change each Expected to N+2.

**B-2. The host's RTK hook blanks one Expected and changes the format of twelve others.**
This is host-induced, but the run contract names this host as the sanctioned environment.
- `~/.claude/settings.json` runs `rtk hook claude` (rtk 0.43.0) on every Bash call by every agent. My own subagent calls were rewritten, so builders' calls will be too.
- The hook turns `go test`, `go build`, `go vet`, `grep`, `ls`, `git status`/`log`/`add`, `shellcheck` and `yamllint` into `rtk …`. Multi-line commands and `task …` are left alone.
- **Hard break, Task 14 Step 4 (plan:5339):** `go test -tags e2e -count=1 -v ./e2e/ | grep -- '--- '` becomes `rtk go test … | grep …`. It prints nothing and exits 1. Raw, it prints the six expected `--- PASS` lines. No reading of the Expected is satisfied, so plan:44 forces a stop.
- **Format-only mismatches (12 steps):**
  - Tasks 3–12 Step 4, Task 13 Step 4, Task 15 Step 5 (first command).
  - Each prints `Go test: N passed in M packages` where the plan quotes `ok  github.com/…` or `--- PASS: …`.
  - Failure outputs keep the key text (`undefined: …`, `no non-test Go files`, test names and messages), so the TDD red checks still read correctly.
- **Fix:** add one Global Constraint, for example: "This host rewrites commands through RTK. Run any command whose Expected quotes raw `go test`/`grep` output as `rtk proxy <command>`. An RTK summary with the same pass/fail counts is equivalent." At minimum, prefix Task 14 Step 4 with `rtk proxy`.

### 3. Significant

**S-1. The S3 fix breaks comma-separated slices from env.**
- `viper.DecodeHook` replaces Viper's whole default hook (`viper.go:101-104`). That default includes `stringToWeakSliceHookFunc(",")` (`viper.go:975-983`, v1.21.0).
- Both go-standards §10 and the 12-factor Quick Reference compose only `TextUnmarshallerHookFunc` and `StringToTimeDurationHookFunc`.
- Verified: with the documented hook, `APP_HOSTS=a,b` decodes to `["a,b"]` (length 1). The default gives `["a" "b"]`.
- **Fix:** add `mapstructure.StringToSliceHookFunc(",")` to the composed hook. Verified: this gives `["a" "b"]` and still decodes `LogLevel:DEBUG`. It fits D42(9)'s "…".

**S-2. The per-task critic may flag Task 3's appended tests as TDD violations.**
`TestSelectDisablesNamedRule` and `TestSelectErrorListsValidRules` are added after the implementation and never seen failing. The plan should say they are characterization tests of Task 2's behavior, so a TDD-strict critic doesn't trigger a fix round.

### 4. Minor

- **m-1. Stale design text.**
  - §9.2 item 9 still lists "`GoString`, `Format` and `LogValue`", which contradicts revised D40.
  - §9.2 item 5 still says `%s`, against D42(7).
  - §4 line 124 still says `ci` runs three tasks, against D42(5).
  - The §4 tree omits `internal/scope` and `scripts/`.
- **m-2.** The newval fix narrowing (alone-on-line) is recorded only in the git-ignored SDD ledger and a code comment. Neither design §6.7 nor D42 mentions it.
- **m-3.** `spancheck` has no source comment (S8). The `custom:` block has none either, though a head comment above `custom:` would not affect the `disable: []` marker.
- **m-4.** `tlsfloor`'s message puts text after `(go-standards §15.1)`, against §4.2's shape.
- **m-5. Pre-existing issues in the proposed 12-factor doc:**
  - `validateSecrets(cfg.DatabaseURL)` passes one argument; §15.3 defines it with two.
  - `root.Execute()` is unchecked (errcheck).
  - Both are also in the original file (lines 74 and 108).
- **m-6.** §15.2 says an unexported `Secret` field leaks "through `%v`, `%+v` and slog". `%#v` leaks too (`main.holder{pw:"hunter2"}`). The prescribed `Format` fix covers it.
- **m-7.** Task 1 Step 1's Expected relies on `grep '^go ' go.mod`, which is not in its Run line.
- **m-8.** newval neither reports nor fixes a declaration placed directly in a `case` or `select` clause body, because `sameIteration` needs a `BlockStmt`. This is a false negative only, and it is not new.

### 5. Verification results

- **Replay:** driver at `plangate2/tools/replay.py`; logs `plangate2/logs_t*.txt`.
  - **Task 1:** `go: added golang.org/x/tools v0.50.0`; `go 1.26.0`; fails with `undefined: AtLeast`/`FileAtLeast`, then passes.
  - **Task 2:** plugin added; fails with `undefined: All`/`Select`/`New`/`Name`, then passes; `v2.14.0-custom-gcl`; build took about 7 s.
  - **Task 3:** tidy grep printed `2`; fail then pass. All 20 edits across Tasks 3–12 matched once, and the append landed correctly. `gofmt -l` printed nothing, tests passed and vet was clean. Counts were 3–12 (B-1).
  - **Task 13:** Step 2 showed 2 passed and 2 failed, with the expected `read config/custom-gcl.yml` messages. The symlink was created, pins passed, `verify=0`, shellcheck and yamllint were silent, and floor:check printed ten `ok` lines.
  - **Task 13 Step 6:** all nine mutations fired exactly their expected item. `task lint` printed `0 issues.`
  - **Task 14:** `identical`; tidy worked. Before `expected.txt` existed, only the expected-file test failed. Raw, all six tests pass. Under the hook, Step 4 prints nothing (B-2).
  - **Task 15:** red, then build and lint clean, then PASS. The drift check failed naming `cmd/server/main.go`, then printed `restored`.
  - **Task 16:** shellcheck clean and count `0`; `regenerated … (plugin 1.1.1, Go 1.27)`; counts `54` and `3`; `diff=0`; `1`.
  - **Task 17:** counts `10`, `360`, `17`. Build times were `real 12.55` cold and `real 7.11` warm, and `BUILD_` was then replaced (count `0`). `task ci` exited 0 with `0 issues.`, `No vulnerabilities found.`, every package `ok`, floor items 1–10 `ok`, and `ok … /e2e`. `git status` showed exactly `?? README.md` and `?? RULES.md`; after the commit it was clean, with a count of `19`.
- **Stock binary:** stock golangci-lint 2.13.2 fails with `plugin "tricorder" not found` and exit 3, as the README says.
- **Secret snippet:** all nine verbs, JSON and slog are redacted. A holder struct with `Format`+`LogValue` is redacted on every path.
- **Viper:** checked from the v1.21.0 source and by running both variants (S-1).
- **Modern-go CLI:** `run-tool.sh` would write to `~/.cache/go-modern-guidelines` if its binary were missing. `v0.1.1` is already there, so no write happens.
- **Could NOT verify:**
  - Whether the signing agent signing stays unlocked for a multi-hour unattended run. All sim commits were unsigned.
  - Whether the SDD harness passes the builder the rewritten command text. I did verify that the hook applies to subagents: my own calls were rewritten.
  - Behavior on Linux/GNU.
  - golangci-lint v2.14.0's cache-salt code; I relied on pass 1's reading of v2.13.2.
  - The accuracy of all 360 RULES.md rows; I only spot-checked the S10 rows.
  - The upstream issue numbers cited in the design.
  - Network reliability for the repeated `golangci-lint custom` clones.

### 6. What holds

- All embedded code is literal and complete, and matches the prototype byte for byte, including after the incremental registry edits.
- Every pass-1 Blocking item is genuinely fixed.
- The pin test now catches both go.mod forms.
- floor:check enforces the whole of §8.1 item 10.
- The D40 security fix is correct.
- Signing failure has an explicit BLOCKED path.
- Beyond B-1 and B-2, a builder can run the plan unattended on this host.

Next action (under 2 min): swap the grep pattern in plan Tasks 3–12 Step 5 for `grep -cE '^[[:space:]]+[a-z]+\.Analyzer,$' tricorder.go`, and add the one-line RTK Global Constraint.
