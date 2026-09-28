> **Provenance:** review of github.com/samber/cc-skills-golang @ 19a0626ae8565d27a7b7bdf59d8d99d94d7e284c, produced 2026-09-27 (Go 1.27.1, golangci-lint 2.13.2). Scratchpad paths below were throwaway.

## samber/cc-skills-golang review: what to adopt, what conflicts

**Headline:** samber mostly agrees with your standards. Where it doesn't, your standards are usually the better choice. The real value is about ten cheap linter additions plus four new tricorder analyzers. It also exposed three places where your own standards fail your own baseline.

## 1. Repo overview
- **Commit:** `19a0626ae8565d27a7b7bdf59d8d99d94d7e284c` (2026-09-07), shallow-cloned to `/tmp/claude-501/-tmp-spike-go-lint/22482401-cfad-4f66-bc41-bf9df9229df1/scratchpad/samber/repo`.
- **Size:** 48 skills, about 48k lines of markdown, plus `rules/golang-always.mdc` (the router) and `GOLANG-AI-DRIVEN-REVIEW.md` (CI prompts, no Go rules).
- **Skill groups:**
  - **Core style:** code-style, naming, error-handling, safety, structs-interfaces, context, concurrency, testing, modernize, lint, data-structures, design-patterns.
  - **Operations:** security, database, CI, dependency-mgmt, project-layout, documentation, performance, benchmark, observability, troubleshooting, refactoring.
  - **Library how-to:** cobra, viper, testify, cli, grpc, graphql, swagger, gopls, pkg-go-dev, how-to, popular-libraries, stay-updated, DI plus wire/dig/fx, and samber-do/lo/mo/ro/oops/slog/hot.
- **How I split the reading:**
  - I read the core-style skills in full myself.
  - Four subagents read the rest in full: DI and samber libraries; CLI, tools and API; perf, observability and troubleshooting; security, DB, CI, deps, layout and docs.
- **How it was checked:** claims were verified against go1.27.1 `$GOROOT/api`, `go doc`, the saved upstream pages in `scratchpad/src/`, and golangci-lint v2.13.2 `linters` output. Fixture runs are in `scratchpad/samber/fx`, `fx2`, `fx3` and `work-*`.
- **Critical-thinking tool:** not used by me or the subagents; we reasoned directly.
- **One caveat about the repo:** its code examples frequently break its own rules and your baseline (`http.DefaultClient`, `http.Get`, `var rootCmd`, `init()`, TLS 1.2, `context.Background()` in tests, fire-and-forget goroutines). That matters because agents copy examples.

## 2. CONTRADICTS (most important first)

| # | samber (file:line, relative to `skills/`) | yours | Recommendation |
|---|---|---|---|
| 1 | naming/references/types-errors.md:123 "Always protect the zero value… place an explicit `Unknown` sentinel at iota 0, or start at `iota + 1`. This is not optional". Also design-patterns SKILL.md:20 and troubleshooting common-go-bugs.md:487 | Appendix A `Active LifecycleStatus = iota`. Spec §5: "`iota + 1`… Not enforced… (Appendix A uses a meaningful zero value)" | **Keep not-enforced, but samber has a point for Appendix A itself.** A zero `InventoryEntry{}` silently reads as `Active`. Add one §4.2 line: "the zero value must be a meaningful default or an explicit Unknown". That is judgement, not lint. |
| 2 | error-handling/SKILL.md:23 "Use `%w` internally, `%v` at system boundaries". error-wrapping.md:32 "Use `%v` at public API / system boundaries" | §4.4 "Wrap with context using `%w`… must remain checkable via `errors.Is` / `errors.As`". Baseline errorlint `errorf: true` (verified: it fires on `fmt.Errorf("boundary: %v", err)`) | **Keep `%w` as the default.** samber and Google GB are right that exported boundaries sometimes should break the chain. Add a §4.4 sentence allowing `%v` at a deliberate public boundary with `//nolint:errorlint // hide internal chain`. |
| 3 | error-creation.md:76-80 "✗ … `fmt.Errorf("user %s not found in tenant %s", …)`"; oops SKILL.md:198 "Error messages MUST be low-cardinality" | §4.4 "Error messages are actionable"; example `fmt.Errorf("validate cluster name %q: must match…, got %d chars", name, len(name))` | **Keep yours for errors.** Callers and agents read them (§1). Low cardinality matters for log messages, and baseline sloglint `static-msg` already enforces that. |
| 4 | code-style/SKILL.md:46 "Slices and maps MUST be initialized explicitly, never nil" (`users := []User{}`) | Precedence D5 → upstream-rules.md:145-146 (CRC#declaring-empty-slices, GD#nil-slices: `var x []T`, return nil) | **Reject samber.** It contradicts the canon and its own :36 rule ("`var` for zero value"). Keep only the JSON-`[]` exception. |
| 5 | naming/types-errors.md:160 "Error strings MUST be fully lowercase — including acronyms" (`"invalid message id"`) | CRC (verified, src/crc.md:227): "should not be capitalized (unless beginning with proper nouns or acronyms)"; revive `error-strings` | **Reject samber. It is wrong per CRC.** |
| 6 | naming/references/testing.md:15 subtest names "fully lowercase, descriptive phrases" (`"valid id"`, with spaces); `input`/`expected` fields | GD#subtest-names (verified, g_decisions.md:2329): "replaces spaces with underscores… recommended to avoid using these characters"; TC got/want (upstream-rules.md:182); roadmap P5 | **Keep upstream.** |
| 7 | design-patterns/SKILL.md:18 "Functional options MUST return an error if validation can fail" | §5.1 / Appendix C `type SchedulerOption func(*Scheduler)`; §5.4 no `(T, error)` for compile-time inputs | **Keep yours.** Options are almost always literals. |
| 8 | DI: dependency-injection SKILL.md:237 containers "Strongly recommended" for 20+ services; :48 "Prefer lazy initialization"; fx/dig struct-tag injection | §5.4 "No reflection-driven config injection"; §1 compile-time over runtime; §15.3 fail fast; §16 open question on DI style | **Keep yours, and close §16:** manual constructors plus functional options. Ban dig and fx (see the ADOPT table, row 9). Lazy init hides misconfiguration past readiness. |
| 9 | Self-promotion: `samber/lo` for filter/group-by (code-style :201), `samber/oops` "drop-in replacement" (oops :27), `mo.Result` "replaces (T, error)", `ro` pipelines | §1 "A little copy is better than a little dependency"; toolchain "Errors \| `fmt.Errorf("%w")`"; §10 stdlib first | **Keep yours.** Ban the four with depguard. |
| 10 | testing/references/examples.md:40 put `ExampleXxx` in `package foo_test` | §8.1 "`foo.go` and `foo_test.go` in the same package" | **samber is better for Example funcs.** They prove the public API and render qualified on pkg.go.dev. Add a §8.1 carve-out for examples. |
| 11 | cobra SKILL.md:130 "Never use `os.Stdout`/`os.Stderr` directly in command handlers — use `cmd.OutOrStdout()`" | §6.1 example `json.NewEncoder(os.Stdout)` | **samber is better** (testable through `SetOut`). Fix §6.1. |
| 12 | cli SKILL.md:77 "`SilenceErrors: true` MUST be set" | §6 "`RunE`… Return errors; let Cobra format them" | **Hybrid.** Always set `SilenceUsage: true`. With `--json`, set `SilenceErrors` and have `main` print the error once. samber's own `main.go` forgets to, so errors vanish. |
| 13 | modernize/references/versions.md:475 "`b.Loop()` MUST be used in benchmarks" | Spec D7 "worded as suggestions, with no auto-fix" (golang/go#74967) | **Keep D7.** |
| 14 | security/references/cryptography.md:7 "TLS MUST use 1.2+", `MinVersion: tls.VersionTLS12` | §15.1 `MinVersion: tls.VersionTLS13`; spec `tlsfloor` | **Keep 1.3.** samber's TLS12 equals the Go default, so it is a no-op. |
| 15 | project-layout SKILL.md:45 "`pkg/{name}/`" for libraries | §2 "named domain packages… not a generic `pkg/`" | **Keep yours.** samber contradicts itself at directory-layouts.md:94. |
| 16 | lint config disables `gochecknoglobals`/`gochecknoinits` ("too strict"), `depguard`, `godoclint`, `iface`, `iotamixing`; enables `intrange`; excludes `examples$` | §5.4, spec §5 "Avoid init()", §11.2, §12, spec §8 "Keep intrange… off", §8.3 "A broken example is a broken release" | **Keep the baseline.** |
| 17 | observability SKILL.md:138 migrate zap to slog; `slog.SetDefault` plus global `slog.Info`; `promauto` globals and `/metrics` on the app mux | §7 zap carve-out with `zapslog`; §7 no package-level loggers (sloglint `no-global` fires); §14.2 separate `/metrics` port | **Keep yours.** |
| 18 | common-go-bugs.md:265 and context cancellation.md:180: `go …(context.WithoutCancel(ctx))` from a handler | §13 "Every goroutine has a shutdown path… never fire-and-forget" | **Keep yours.** `WithoutCancel` is fine, but only inside a server-owned errgroup that shutdown cancels. |

**Also contradict, keep yours (one line each):**
- `var rootCmd` + `init()` registration: cobra SKILL.md:71.
- Commit `vendor/`: dep-mgmt SKILL.md:68.
- Local `replace`: conflicts.md:34.
- "`cmd/` MUST contain only `main.go`": directory-layouts.md:100.
- README order: documentation SKILL.md:152.
- Examples without a `go.mod`.
- swaggo instead of Huma; Gin/Echo/Fiber listed as frameworks.
- testify/mock and gomock instead of fakes.
- `go get -u`.
- `go get -tool` golangci-lint (golangci-lint's own docs advise against it).
- Bind to localhost (breaks containers).
- viper instance stored in a struct.
- `--output` enum instead of `--json`.
- fatih/color and tablewriter instead of Lip Gloss/tabwriter.
- slogmulti Fanout instead of `slog.NewMultiHandler` (1.26).
- CI running raw `go` and `golangci-lint-action version: latest`, which can't run tricorder (spec §4.5).

**Your call:**
- `doc.go` for a 2-file package: samber says no; your §11.2 says always.
- Renovate automerge of minor/patch updates vs §10 "intentionally".
- Blanket `recover()` at every goroutine boundary (concurrency channels-and-select.md:48, oops): this is unresolved upstream conflict #14. I'd reject it, because it hides corrupted state.

## 3. ADOPT (ranked)

| # | Rule | samber source | Lands where | Checkable by |
|---|---|---|---|---|
| 1 | Close response bodies and `sql.Rows`/`Stmt`; check `rows.Err()`; never return nil when `err != nil`; flag ineffectual assignments | security SKILL.md:125; database SKILL.md:43,162; lint assets | Baseline | `bodyclose`, `sqlclosecheck`, `rowserrcheck`, `nilerr`, `ineffassign`. **Verified: none is in the baseline, all fire (fx2), and the baseline caught 0 of these.** `ineffassign` is missing because the baseline sets `default: none`. |
| 2 | Formatting is checked at all | lint assets `formatters:` | Baseline `formatters: enable: [gofmt, goimports]` (goimports `local-prefixes` = module) | **Verified: the baseline currently checks no formatting.** gofmt fired only once formatters were added. Prefer gofmt over samber's gofumpt: upstream canon, less churn. |
| 3 | Test helpers call `t.Helper()`; printf wrappers end in `f` | lint assets (`thelper`); naming functions-methods.md:37 | Baseline; **removes two roadmap P5 analyzer candidates** | `thelper`, `goprintffuncname` (verified firing) |
| 4 | HTTP servers set `ReadHeaderTimeout`, Read, Write, Idle timeouts and `MaxHeaderBytes` | security network.md:97; perf io-networking.md:64 | **Fix go-standards §13.1.** Its `&http.Server{Addr, Handler}` fails baseline gosec G112 (verified by two agents). Add tricorder `srvtimeout` (P3, sibling of `httptimeout`) for Write/Idle. | G112 (read side) plus a new analyzer |
| 5 | Never return a typed-nil pointer as `error` | safety SKILL.md:12; common-go-bugs.md:67 | New tricorder analyzer `typednilerr` (P5) | **GAP verified:** staticcheck all, `nilnil`, `nilnesserr`, `nilerr` and vet `nilness` all miss it (fx) |
| 6 | Cobra handlers write through `cmd.OutOrStdout()`/`ErrOrStderr()`; root sets `SilenceUsage`; exit-code contract 0/1/2 via a typed error decoded once in `main` | cobra SKILL.md:74,130; cli SKILL.md:151 | §6 plus new §6.3; tricorder `cobraout` (P3) | Custom analyzer (forbidigo can't scope to the handler) |
| 7 | `go test -race` in the Makefile `test` target and in CI | testing SKILL.md:36; CI test.yml:45 | §8 + Appendix G. **Needs a §9.3 exception:** on linux `-race` requires cgo. Verified: `CGO_ENABLED=0 GOOS=linux go test -race` → "go: -race requires cgo"; darwin works. | Repo checker |
| 8 | Comma-ok type assertions; consistent receiver kinds; tagged marshaled structs; examples have `// Output:` | structs-interfaces SKILL.md:157,225,247; testing examples.md | Baseline; maps UNMAPPED upstream rules (upstream-rules.md:81,106,134,64) | `forcetypeassert`, `recvcheck`, `musttag` (also add viper `Unmarshal`/`UnmarshalKey` to its `functions:`), `testableexamples`. All verified firing. Prefer `forcetypeassert` over errcheck `check-type-assertions`: both fired, but errcheck's message is misleading. |
| 9 | depguard additions | modernize versions.md; DI; libraries.md | Baseline `depguard.banned` | **Additions:** `math/rand$` → v2 (verified: `$` exact-match leaves `math/rand/v2` alone); `go.uber.org/dig`, `go.uber.org/fx`; `github.com/samber/{lo,mo,ro,oops}`; `gofiber/fiber` (fasthttp); `swaggo/*`; `go.uber.org/mock` (successor of the already-banned golang/mock); `github.com/pkg/errors`; `go.uber.org/automaxprocs` (Go ≥1.25, cgroup-aware; verified in godebug.md); `golang.org/x/crypto/{sha3,hkdf,pbkdf2}` (stdlib since 1.24, verified `api/go1.24.txt`); `hashicorp/go-multierror` and `go.uber.org/multierr` (use `errors.Join`) |
| 10 | `append(b, fmt.Sprintf(…)...)` → `fmt.Appendf(b, …)` | modernize versions.md:552 | Extend spec §6.10 `fmtappendf`. **Verified:** x/tools v0.49 fmtappendf only matches `[]byte(fmt.Sprintf…)` (fmtappendf.go:36), and nothing in the baseline fired. This form has no nil-semantics issue, so it can be auto-fixed. | tricorder |
| 11 | Don't reuse a parent-bound `assert.New(t)` inside `t.Run` closures (failures are misattributed; subtest shows PASS) | testing SKILL.md:121 | tricorder P3 test rules | **GAP verified:** testifylint enable-all, `thelper`, `tparallel` and vet all say "0 issues" (fx3) |
| 12 | Spans are ended and error paths set status; no PII keys in logs; snake_case log keys | observability tracing.md:140; logging.md:196 | Baseline: `spancheck checks: [end, set-status]`; sloglint `forbidden-keys`, `key-naming-case: snake` | Linters verified (`record-error` did not fire) |
| 13 | Config: `viper.New()` decoded into a typed struct in `cmd/`; no global `viper.*`; viper and cobra imported only under `cmd/` | viper SKILL.md:149 | §5.4/§6; forbidigo + depguard `files: ["!**/cmd/**","!$test"]` | Verified firing (work-B/cfg) |
| 14 | Lint integration-tagged files | derived from gopls settings.md:24 | Baseline `run.build-tags: [integration]` | Config (verified) |
| 15 | Add to roadmap P5: `logandreturn` (upstream-rules.md:79; not in the P5 list today), `regexpinfunc` (SA6000 only covers loops; gochecknoglobals exempts regexp globals, verified). Extend spec §6.8 `nogoinctor` to builder `Build()` (samber-hot `.WithJanitor().Build()`; §5.2 "Build() only finalizes"). | error-handling ref :14; common-go-bugs.md:802; samber-hot SKILL.md:71 | Roadmap P5 / spec §6.8 | tricorder |
| 16 | Doc-only additions | various | modern-go-guidelines / go-standards | Not static |

**Doc-only additions (row 16), all API-verified:**
- `context.WithoutCancel`: 1.21, but the goroutine must be owned by a tracked group.
- `sql.Null[T]`: 1.22.
- `reflect.TypeAssert`: 1.25, already in coverage.md.
- `http.CrossOriginProtection`: 1.25.
- `runtime/pprof goroutineleak`: GA in 1.27.
- Go 1.27 bump risk: removed GODEBUGs such as `asynctimerchan` now fail the build (godoebug.md:171).
- §13.1 step: flush OTel providers after drain.
- §9.2: `debug.ReadBuildInfo()` fallback when ldflags are unset.
- CI: `go generate && git diff --exit-code`; `go mod verify`.
- A LICENSE file must exist.
- GOMEMLIMIT at about 85% of the container limit.

## 4. golangci config diff (samber `skills/golang-lint/assets/.golangci.yml` vs `baseline.golangci.yml`)
- **Shape:** samber passes `config verify`. It has no `default: none`, so the standard set is implicitly on. It enables 48 linters and 2 formatters, and explicitly disables 30.
- **Enabled by both (18):** containedctx, errcheck, errname, errorlint, exhaustive, fatcontext, gocritic, gosec, govet, modernize, noctx, nolintlint, revive, sloglint, staticcheck, testifylint, unused, usetesting.
- **samber-only — adopt:** bodyclose, sqlclosecheck, rowserrcheck, nilerr, ineffassign, forcetypeassert, thelper; formatters gofmt/goimports (samber uses gofumpt `extra-rules`).
- **samber-only — optional, low value:** durationcheck, reassign, bidichk, asciicheck, usestdlibvars, exptostd, misspell, dupword, godot (closes upstream "comment ends with a period").
- **samber-only — reject:**
  - `predeclared`: duplicates gocritic `builtinShadow`; verified both fire on the same line.
  - `copyloopvar`: modernize `forvar` covers it.
  - `intrange`: spec §8 keeps it off.
  - `paralleltest`: noisy; conflicts with `t.Setenv`/`t.Chdir`.
  - `wsl_v5`, `whitespace`: style noise.
  - `gocyclo` 13, `funlen` 120/80, `nestif`, `dupl` 100, `goconst` 3/4: arbitrary thresholds, KISS/DRY are judgement.
  - `perfsprint`, `unconvert`: marginal.
  - `loggercheck`: vet `slog` covers slog; keep it only if zap is used.
- **Baseline-only (samber disables or lacks):** contextcheck, depguard, forbidigo, gochecknoglobals, gochecknoinits, godoclint, gomoddirectives, iface, interfacebloat, iotamixing, ireturn. Keep all of them.
- **Settings:**
  - samber `max-same-issues: 50` and default uniq-by-line vs baseline `0` and `uniq-by-line: false`. The baseline is right; the coverage research showed the defaults hide findings.
  - samber `run.timeout: 5m`: harmless.
  - samber `errcheck check-type-assertions: true`: use `forcetypeassert` instead.
  - samber exclusions `examples$`, `testutils$`: reject `examples$` (§8.3).
  - `nolintlint` settings: identical.

## 5. Counts and notable REJECTs
- **ALREADY-COVERED:** about 190, mostly gosec G-rules, noctx, errorlint, vet (lostcancel, waitgroup, copylocks), gocritic (deferInLoop, exitAfterDefer), §4–§15, upstream-rules, and coverage.md's Go 1.24–1.27 list.
- **REJECT:** about 130, plus about 500 pure how-to items (counted, not classified).

**Notable REJECTs, all verified:**
1. **Map internals are outdated.** data-structures map-internals.md describes "8-entry buckets and overflow chains"; since 1.24 maps are Swiss tables (`internal/runtime/maps/map.go:18`).
2. **`runtime.SetFinalizer` is listed as "Deprecated"** (modernize SKILL.md:89); `go doc` shows no deprecation.
3. **`runtime/secret.Do` is listed as a 1.27 API preference,** but the package is experiment-gated ("build constraints exclude all Go files").
4. **`omitzero` is "more correct for bool"** (versions.md:434); `omitempty` already drops false.
5. **Other stale Go facts:**
   - "Go has no method-level type parameters" is false in 1.27.
   - `time.After` in a loop leaks: fixed in 1.23.
   - `//go:noinline` for preemption: async preemption made it unnecessary.
   - The `crypto/rand.Read` error must be handled: it never errors since 1.24.
   - "append without prealloc is O(n²)": it is amortised O(n).
   - `strings.Clone` 1.20: it is 1.18.
6. **Buggy example code:**
   - viper `errors.As(err, &*ConfigFileNotFoundError)` never matches; viper returns a value type.
   - `version.go` ldflags path prints `dev`.
   - A duplicate `port` flag panics.
   - An invalid `//go:build` line in the wire docs.
   - Hexagonal example returns `port.OrderService`, an interface (violates §12, ireturn).
   - `internal/shared` and `internal/util` examples break samber's own naming ban.
7. **Naming inventions that aren't Go convention:**
   - an `In` suffix for in-place functions (stdlib `slices.Sort` has none);
   - mandatory `is`/`has` prefixes on bool fields (stdlib uses `InsecureSkipVerify`, `DisableKeepAlives`);
   - "function calls with 4+ args MUST be one per line";
   - "≤4 params".
8. **XXE guidance for `encoding/xml`:** it doesn't resolve external entities, so the advice is cargo cult.
9. **Promoting `samber/*`, clockwork (use `testing/synctest`), gods and golang-set** over stdlib.
10. **Supply chain:** `npx skills add` unpinned in CI with `ANTHROPIC_API_KEY` in scope.

**Unverified:**
- "google/wire archived Aug 2025".
- pkg.go.dev hides docs for modules without a license.
- That no linter covers `defer tx.Rollback()`.

## Places where your standards contradict themselves (surfaced by this review)
1. The **§13.1 reference server fails your own baseline** (gosec G112: no `ReadHeaderTimeout`).
2. The **§6.1 example uses `os.Stdout`** directly.
3. **`--log-format` is missing from the persistent-flag whitelist:** §7 needs it, but §6 omits it, so the planned P3 PersistentFlags analyzer would flag your own §7.
4. The **toolchain row "Logging (large) | Zap"** reads as a default, while §7 treats zap as a justified exception.
5. **`-race` needs cgo on linux,** which clashes with §9.3 `CGO_ENABLED=0`.

**Tangent:** the baseline's `godoclint require-doc` flags `TestXxx` functions in `_test.go` (seen in the fx2 run), so the baseline needs a test-file exclusion.

**Next action (under 2 minutes):** decide rows 1, 2 and 10 of the contradictions table (enum zero value, `%v` at boundaries, examples in `_test` package). Every other contradiction resolves as "keep yours".

