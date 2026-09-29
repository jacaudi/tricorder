# Phase 3 canon audit: rules vs Go industry standards and best practice

**Date:** 2026-09-28. Run on the Phase 3 design at `102d644` because jacaudi made his approval
conditional on it: "approved as long as we checked these against industry standards and best
practice".
**Method:** a research agent read primary sources and library code (Go 1.27.1, testify v1.11.1,
viper v1.21.0, pflag v1.0.9, cobra v1.10.2, gosec v2.29.0, revive v1.17.0) and ran scratch
probes. It wrote no repo files. Its condensed findings follow; the design records the
dispositions (§3, D78–D84).

## Verdicts

| # | Item | Verdict | Existing-linter overlap | Note |
|---|---|---|---|---|
| 1 | enumtext | STRICTER / NO-CANON | none (recvcheck complementary) | No guide requires TextMarshaler on enums; stdlib exported iota enums (`time.Month`, `reflect.Kind`, `http.ConnState`) lack it. enumer `-text` generates the pair and never errors |
| 2 | strenumcodec | NO-CANON, consistent with encoding/json | none | String kinds already marshal as their value; custom `MarshalText` makes map-key output depend on the json version |
| 3 | srvtimeout | STRICTER; tension with net/http docs | gosec G112 is narrower: silent once `ReadHeaderTimeout` **or** `ReadTimeout` is keyed | net/http: "most users will prefer to use ReadHeaderTimeout". Streaming no longer needs `WriteTimeout: 0` since Go 1.20 (`ResponseController`) |
| 4 | secretfield | NO-CANON; matches OWASP intent | gosec G117 complementary but conflicts with the Secret pattern (flags an exported `Secret` field on `json.Marshal` although `Secret.MarshalJSON` redacts); govet printf flags `%p` only without `Format` | OWASP Logging Cheat Sheet |
| 5 | libpanic | Core ALIGNED (CRC#dont-panic, Uber, EG#panic); edges STRICTER; CONTRARY on `init` | gochecknoinits already reports `init` | GB#when-to-panic blesses invariant / API-misuse panics and a helper panic recovered by its caller |
| 6 | cobravar | CONTRARY to cobra docs and cobra-cli scaffold; ALIGNED with Uber "Avoid Mutable Globals", GB#global-state, kubectl/gh/docker | gochecknoglobals excluded under `cmd/`; complementary | cobra `user_guide.md:47`, cobra-cli `tpl/main.go:53,135` |
| 7 | flagname | CONTRARY to GD#flags (snake_case, for Google's `flag`); ALIGNED with getopt and kubectl | none | GB#complex-clis classes cobra as "Flag convention: getopt". pflag's shorthand limit is bytes, not runes (`flag.go:889-892`) |
| 8 | persistflag | STRICTER than cobra docs and practice | replaces the forbidigo pattern | kubectl, docker and gh use more persistent flags |
| 9 | cobrahelp | Short rules ALIGNED; Long/Example STRICTER | none | kubectl conventions: Short uppercase, no period; Long optional |
| 10 | cobraout | NO-CANON; consistent with practice | forbidigo's default print pattern is replaced by the config's list; complementary | `cmd.Print*` writes to `OutOrStderr()` (`command.go:1435`); `os.Stdout.Fd()` TTY checks are legitimate |
| 11 | cobractx | ALIGNED | contextcheck/usetesting don't reach handlers | GB#complex-clis: use `cmd.Context()` |
| 12 | integtag | NO-CANON; common practice | vet `buildtag` checks syntax only | `testing.Short()` is the other convention |
| 13 | testifymix | NO-CANON; canon discourages testify (TC#assert-libraries, GD#assert) | testifylint has no such check | Owner permits testify (D23) |
| 14 | testrelpath | ALIGNED with intent | usetesting partial, complementary | False positive after `t.Chdir`; `t.ArtifactDir()` (Go 1.26) for kept outputs |
| 15 | assertreuse | NO-CANON; assert behaviour verified | testifylint `go-require` covers goroutines/handlers only | `require` reuse stops the subtest **and** the rest of the parent |
| 16 | fatalloop | ALIGNED (TC#keep-going, GB#t-fatal); exemption looser than canon | none | Recorded as UP-117 PARTIAL |
| 17 | testpanic | ALIGNED (Uber: "Even in tests, prefer t.Fatal or t.FailNow") | forbidigo excluded in tests | False positive: fakes that `panic("not implemented")` |
| 18 | optionstyle | Value clause ALIGNED (GB#variadic-options); `With*` STRICTER; pointer clause NO-CANON | none | Google's example is `rpc.FailFast(enable bool)`; Uber uses `WithCache(bool)`; zero-param presets (zap `Development()`) are a false positive |
| 19 | argument-limit [5] | STRICTER; no canonical number | revive itself | revive default 8; Google scopes the advice to exported APIs; revive counts names, FuncDecl only, includes unexported and tests |
| 20 | versionvars | ALIGNED with goreleaser defaults; STRICTER than practice | gochecknoglobals (D76) | gh uses `internal/build` + `debug.ReadBuildInfo`; Go 1.24 stamps `Main.Version` from VCS tags |
| 21 | buildererr / sticky errors | Sticky error ALIGNED ("Errors are values" errWriter, `bufio.Scanner.Err`); builders NO-CANON | none | Google prefers option structs or variadic options |
| 22 | D59 ExperimentalBindStruct | NOT ESTABLISHED; behaviour verified | n/a | v1.18.0 regressions (#1706, #1717) → build tag (#1720) → runtime option v1.20.0 (#1854); still experimental; open bugs #2001, #1800; upstream quiet since v1.21.0 (2025-09-08) |
| 23 | §10.1 TextMarshaler coverage | Mostly TRUE, one gap | n/a | JSON values and keys, sigs.k8s.io/yaml, `flag.TextVar`, both slog handlers verified; viper decodes via `UnmarshalText` only with `TextUnmarshallerHookFunc` (already in §10's DecodeHook); string-kind map keys differ between json v1 and Go 1.27's v2 default |

## Factual corrections to the design (all applied)

1. pflag shorthand limit counts bytes (`len(s) > 1`), not runes.
2. G112 is silent when either `ReadHeaderTimeout` or `ReadTimeout` is keyed.
3. `ReadHeaderTimeout`/`IdleTimeout` of 0 fall back to `ReadTimeout` (`net/http/server.go:3072-3091`); only negatives, or 0 with `ReadTimeout` ≤ 0, disable them.
4. Streaming needs no `WriteTimeout: 0` since Go 1.20: `http.NewResponseController(w).SetWriteDeadline(time.Time{})`.
5. `require.New` reuse inside `t.Run` stops the subtest and the rest of the parent.
6. `UnmarshalText` validates viper input only through `TextUnmarshallerHookFunc`, and flags only through `TextVar`.
7. JSONv2 (Go 1.27 default) uses `MarshalText` for string-kind map keys; v1 ignored it.
8. Uber's "three or more arguments" is a heuristic for adopting functional options, not a parameter limit.
9. revive `argument-limit` counts parameter names, checks `FuncDecl` only, and includes unexported functions and tests.
10. The value-option example is GB#variadic-options' `rpc.FailFast(enable bool)`.
11. `t.Chdir` (Go 1.24) makes relative test writes safe.
12. gosec G117 flags an exported `Secret` field on marshal despite `Secret.MarshalJSON`.
13. `cmd.Print*` writes to stderr, and `os.Stdout.Fd()` is a legitimate handler use.

## Sources

Effective Go (#panic, #recover); Go Code Review Comments (#dont-panic, #contexts); Go Test Comments
(#keep-going, #assert-libraries); Google Go Style decisions (#dont-panic, #must-functions, #flags,
#assert, #keep-going) and best practices (#when-to-panic, #function-argument-lists,
#variadic-options, #complex-clis, #t-fatal, #global-state); Uber Go Style (Don't Panic, Avoid
Mutable Globals, Avoid init(), Functional Options); go.dev/blog/errors-are-values; Go 1.20 and 1.24
release notes; Cloudflare's net/http timeouts guide (2016); OWASP Logging Cheat Sheet; goreleaser
Go builds; kubectl conventions (kubernetes/community); viper releases and issues #761, #1429, #1706,
#1717, #1720, #1800, #1854, #2001; stdlib and module-cache sources as cited per row.

## Not verified

Sonar go:S107's default (7); JSONv2 default status per the Go 1.27 release notes (inferred from
`internal/buildcfg/exp.go:87` and behaviour); viper v2 plans; whether gh sets `SilenceUsage`
unconditionally; the pflag version that introduced `TextVar`.
