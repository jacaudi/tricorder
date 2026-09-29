# Phase 3 probe: churn corpora, spikes and estimates

**Date:** 2026-09-28 (brainstorming session for
[`docs/designs/2026-09-28-go-tricorder-phase3-design.md`](../designs/2026-09-28-go-tricorder-phase3-design.md)).
Everything here was measured read-only. No corpus repo was written to. The probe programs were
throwaway and live only in the session scratchpad; this file records the method and the numbers.

## 1. Corpora and baselines (D58)

Each corpus is linted as a copy (`rsync -a --exclude .git --exclude .worktrees --exclude node_modules`)
with a fresh `GOLANGCI_LINT_CACHE`:
`bin/custom-gcl run --output.json.path <out> --show-stats=false -c config/golangci.yml ./...`.
The config was go-tricorder `main` at `946fb9e`.

| Corpus | Commit | Why chosen | Baseline findings |
|---|---|---|---|
| `~/src/github/stormglass` | `aef62c4` | Phase 2 fleet repo (D47); about 800 `.go` files | 454 on the copy (470 in place: the extra 16 are all in `web/node_modules/flatted/golang/pkg/flatted/flatted.go`, a Go file shipped inside an npm package) |
| `~/src/gitlab/fleet-cli` | `b06d236` | cobra (28 files), viper (10) | 655 |
| `~/src/github/diyddns` | `0d476ac` | cobra, viper (the only D13 `Unmarshal` user), goleak; `go 1.27.1` | 785, no `typecheck` issue, so golangci-lint v2.14.0 loads a go 1.27 module |

stormglass imports none of cobra, viper, testify or goleak, which is why the other two were added.
None of the three uses testify: GS-31 and SR-11 are proven by fixtures only.

## 2. Viper env-only keys (D59)

Program: struct `Config{Name string mapstructure:"name"; DB struct{Host string; Port int}}`, env
`APP_NAME`, `APP_DB_HOST`, `APP_DB_PORT`, `SetEnvPrefix("APP")`, `SetEnvKeyReplacer(".", "_")`,
`AutomaticEnv()`, `SetDefault("name", "dflt")` only, then `Unmarshal`. viper v1.21.0 (the latest
release; `go list -m -versions`).

```
plain       : {Name:fromenv DB:{Host: Port:0}}
bindstruct  : {Name:fromenv DB:{Host:envhost Port:5432}}
```

`viper.New()` drops the env-only keys; `viper.NewWithOptions(viper.ExperimentalBindStruct())`
keeps them. v1.21.0 also has the `viper_bind_struct` build tag (`internal/features/bind_struct.go`).
In the corpora only diyddns uses the D13 `Unmarshal` pattern, and it registers keys with
`for key, def := range keyDefaults { v.SetDefault(key, def); v.BindEnv(key) }`, so a static
`viperdefault` that bails on non-constant keys would report nothing there. fleet-cli, booty and
critical-thinking use `Get*`, which reads the environment directly and has no trap.

## 3. secretfield name heuristic (D60)

Non-test code, fields of type `string`/`[]byte` whose names contain
password/passwd/secret/token/apikey/privatekey/credential:

| Variant | stormglass | fleet-cli | diyddns |
|---|---|---|---|
| Broad | 1 | 3 | 37 |
| Minus `*Hash`/`*Sealed`/`*ID`/`*Ref` | 1 | 1 | 28 |
| Minus `json:`-tagged too | 1 | 1 | 15 |
| Only structs with `mapstructure` tags | 0 | 0 | 2 (`SecretKey`, `ClientSecret`) |

The broad diyddns hits are mostly deliberate reveals (web view-models such as
`Secret string // base64, rotate reveal only`, and JSON DTOs that carry a secret to its owner).
No corpus declares a `Secret` type.

## 4. revive `argument-limit` (D61)

`linters.default: none`, revive with only `argument-limit`. Total (non-test in parentheses):

| Arguments | stormglass | fleet-cli | diyddns | go-tricorder |
|---|---|---|---|---|
| `[3]` | 45 (36) | 53 (47) | 256 (169) | 4 |
| `[4]` | 16 (15) | 26 (22) | 96 (59) | 1 |
| `[5]` | 5 (5) | 13 (10) | 42 (26) | 0 |
| `[6]` | 1 (1) | 7 (4) | 17 (10) | 0 |

The ≥ 6-parameter hits are mostly dependency-injection constructors
(`NewAdminService(st, audit, grants, notify, mailer, log)`) and wide helpers.

## 5. forbidigo on the `panic` builtin (D63)

forbidigo `^panic$` reports the builtin, and `exclusions.rules: [{path-except: _test\.go,
linters: [forbidigo], text: "use t.Fatal"}]` scopes it to tests (verified on a two-file module).
But `config/golangci.yml:441` excludes forbidigo in `_test.go` entirely, so the pattern cannot
fire in tests without narrowing that exclusion to an enumerated list of every other forbidigo
message. UP-48 becomes the analyzer `testpanic` instead.

## 6. Syntax-only estimates for the remaining rules

A throwaway `go/parser` walker (no type information, so the numbers are estimates):

| Rule | stormglass | fleet-cli | diyddns | go-tricorder |
|---|---|---|---|---|
| `t.Fatal*`/`FailNow` in a loop outside `t.Run` (all) | 28 | 41 | 96 | 2 |
| … of which `if err != nil { t.Fatal… }` (exempt, D69) | 11 | 12 | 63 | 2 |
| … assertion-shaped (reported) | 17 | 29 | 33 | 0 |
| `panic` in `_test.go` | 4 | 0 | 8 | 0 |
| `panic` in non-main, non-test code | 0 | 1 | 3 | 0 |
| cobra.Command literals / runnable ones missing `Long` or `Example` | 0 / 0 | 43 / ≤ 26 | 7 / 7 | 0 |
| `Short` with a trailing period / lower-case start | 0 / 0 | 0 / 1 | 0 / 0 | 0 |
| Non-kebab flag names; disallowed persistent flags | 0; 0 | 0; 0 | 0; 0 | 0; 0 |
| Package-level cobra vars | 0 | 0 | 0 | 0 |
| `context.Background()` in a handler literal | 0 | 0 | 1 | 0 |
| `http.Server{` literals | 2 | 0 | 1 | 1 (sets all four timeouts) |
| Exported sequential iota enums | 0 | 3 | 4 | 3 (snippets) |
| `package main` dirs lacking `version`+`commit`+`date` | 1 (has `version` only) | 1 | 2 | 1 (snippet) |
| Functional-option constructors | 2 (both `WithX`, compliant) | 0 | 0 | 0 |

goleak: diyddns calls it from **external** test packages (`server_test`, `email_test`) as
well as internal ones, which a per-package analyzer of the library package cannot see (D64).
