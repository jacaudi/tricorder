# go-tricorder Phase 3: remaining go-standards gaps — Design

**Date:** 2026-09-28
**Status:** Draft for design gate 1. Decisions D57–D72 were made with jacaudi in the brainstorming
session, or are settled defaults listed in §3 for his review. jacaudi's rule for this phase: **every
call is settled here, before any plan executes**. A plan that meets a question this design does
not answer is a design defect, not a ruling.
**Builds on:** the Phase 1 design [`2026-09-27-go-tricorder-design.md`](2026-09-27-go-tricorder-design.md)
(D1–D42) and the Phase 2 design [`2026-09-28-go-tricorder-phase2-design.md`](2026-09-28-go-tricorder-phase2-design.md)
(D43–D56). Every earlier decision stands. This design amends D42(1)/D43 once more (D65: two
new internal helpers) and D47 (D58: three churn corpora).
**Roadmap:** [`docs/roadmap.md`](../roadmap.md), Phase 3, plus the conflicts table rows settled
on 2026-09-28 (builders, iota enum serialization, cobra command vars).
**Evidence:** [`docs/research/phase3-probe.md`](../research/phase3-probe.md): corpus baselines,
the viper and forbidigo spikes, the `argument-limit` and `secretfield` measurements, and the
syntax-only churn estimates quoted below.

## 1. Goal

Close the go-standards GAP and PARTIAL rows the roadmap assigns to Phase 3, and the RULES.md
rows marked `P3`, with 20 new tricorder analyzers, one revive setting, one forbidigo removal
and the go-standards text those rules need. Every rule's final status is proven the way Phase 2
proved them: analysistest cases, the `current/` e2e golden, the upstream golden and
`TestUpstreamStatusMatchesEvidence`.

**Exit:** no RULES.md row keeps Phase `P3`. Each P3 row is ENFORCED, PARTIAL (with the missing
clause and its new phase named), NOT-STATIC or DECLINED, as §9 lists.

## 2. Non-goals

- **`viperdefault`.** Declined (D59). The trap is fixed in go-standards §10 instead.
- **goleak enforcement (GS-34) and goroutine shutdown (GS-49).** NOT-STATIC (D64).
- **GS-27 (library logging).** Stays PARTIAL on forbidigo; re-phased to P5 (D64).
- **Rows not scheduled for P3**, even where a Phase 3 helper would make them cheap (GS-4, GS-7,
  GS-13, GS-16, GS-17, GS-30, …).
- **Editing a consumer repo.** The corpora are measured read-only (D58).
- **Fleet integration** (publishing, templates). Unchanged roadmap item.
- **Never enabled, restated:** revive `string-format` (D54), `gofumpt`, `gci`, `funcorder`,
  `decorder`, revive `bare-return` (D37), ruleguard (D3, D51).

## 3. Decisions (continuing the log)

"jacaudi" means decided with jacaudi in this session. "Default" means a settled default this design
proposes; jacaudi's approval of the design settles it.

| # | Decision | Chosen | Why |
|---|---|---|---|
| D57 | Phase structure | **One design, four plans run in sequence:** 3a settled + standalone, 3b Cobra, 3c tests, 3d options/build (§4). Each has its own plan, plan gate, worktree, run and local merge into `main`. A later plan is written only after the previous slice has merged, against the merged `main` | jacaudi. About 20 rules at Phase 1's rate (17 tasks took 10.1 h) is about 35 tasks and 20 h, past the 8 h run boundary |
| D58 | Churn corpora (amends D47) | Measured read-only on **copies** (`rsync -a --exclude .git --exclude .worktrees --exclude node_modules`, fresh `GOLANGCI_LINT_CACHE`) of stormglass `aef62c4` (baseline 454), fleet-cli `b06d236` (655) and diyddns `0d476ac` (785), plus go-tricorder itself (0). The churn rule applies **per corpus**: a setting or analyzer that adds more than 20 findings on any one corpus ships in its own commit. A corpus that has moved past its recorded commit is measured at the recorded commit (`git -C <repo> archive <commit>` into the copy) | jacaudi chose the corpora. stormglass has no cobra, viper, testify or goleak, so on its own it proves nothing for 3b–3d. Copies drop 16 stray findings under stormglass's `web/node_modules` |
| D59 | `viperdefault` | **Declined.** go-standards §10 switches the Viper pattern to `viper.NewWithOptions(viper.ExperimentalBindStruct())` (§8.3) | jacaudi. Verified on v1.21.0 (the latest): plain `viper.New()` + `AutomaticEnv` + `Unmarshal` drops env-only keys, BindStruct keeps them. The only real D13 user (diyddns) sets defaults in a map loop, which a conservative analyzer must skip. Accepted risk: the option is experimental; a removal is a compile error |
| D60 | `secretfield` scope | The D40 core rule, `%p` on a `Secret`, and a **config-struct name heuristic** (§5.6) | jacaudi. The broad heuristic hit 37 diyddns fields, mostly intentional reveals; the config scope hit 2 real ones and no noise |
| D61 | UP-83 argument count | revive `argument-limit` with `arguments: [5]` (reports functions with 6+ parameters), in its own commit | jacaudi. +5 / +13 / +42 / 0. `[3]` was +256 on diyddns; `[6]` was too weak |
| D62 | `enumtext` scope | **Every exported sequential iota enum** must implement `MarshalText` + `UnmarshalText`. The reference snippets gain the pair: Appendix A (`LifecycleStatus`, `Mutability`), Appendix B `ValidationIssueType`, §13 `health.State` and the `core/zz_stubs.go` stub | jacaudi. "Appears in serialized output" is invisible across packages. The tagged-struct alternative misses Appendix B, whose untagged `ValidationIssue` is JSON-marshaled and today writes the enum as an int |
| D63 | UP-48 (panic in tests) | tricorder analyzer **`testpanic`**, not forbidigo | forbidigo matches the builtin (verified), but `config/golangci.yml:441` excludes forbidigo in `_test.go`, and narrowing that exclusion means enumerating every other forbidigo message |
| D64 | Rows not enforced statically | GS-34 goleak → **NOT-STATIC**: diyddns calls goleak from external `_test` packages, which no per-package analyzer of the library can see. GS-49 → **NOT-STATIC** (runtime property). GS-27 stays PARTIAL, Phase → **P5** | Default. GS-27 is not in the roadmap's Phase 3 list, and forbidigo already covers slog |
| D65 | Shared helpers (amends D42(1)/D43) | Two new internal packages. **`internal/enumident`** holds the D30 sequential-iota detection, moved verbatim out of `enumstringer` (which then calls it). **`internal/cobraident`** resolves cobra handler bodies for `cobraout` and `cobractx`. Analyzers may depend on `x/tools`, `internal/gover`, `internal/scope`, `internal/typeident`, `internal/enumident` and `internal/cobraident`, never on each other | Default. DRY tier A: D30 is one named algorithm, and "which cobra.Command fields are handlers" is one contract. Each has two consumers in this phase |
| D66 | Incidental hits in the upstream suite | Every **new** golden line in `e2e/testdata/upstream/` must be evidence listed in §9.1. Any other new line (a new rule firing on a fixture written for a different row) is suppressed on its own line in the fixture with `//nolint:tricorder // <rule>: incidental, not UP-<n> evidence` (or `//nolint:revive // argument-limit: …`), then the golden is regenerated. Nothing else in a fixture changes | Default. Keeps "every golden line is intended evidence" true, so D46's "a removed line under ENFORCED re-statuses the row" stays meaningful, and a GAP row never gains a line by accident |
| D67 | Evidence and statuses | The transitions in §9: UP-47, UP-48, UP-54 → ENFORCED; UP-83 → ENFORCED at the D61 threshold, with the `up083` fixture's `Connect` widened to 6 parameters; UP-117 → PARTIAL (err-guarded assertion loops missed, P5). GS/SR rows as listed | Default. Each follows from the rule specs in §5–§8 |
| D68 | `optionstyle` details | Option constructors must start with `With`; a pointer parameter is allowed only to a struct; a zero-parameter option is reported (UP-83's value clause) | Section 1 of the brainstorm (jacaudi: approved). `With` is stricter than Google's `FailFast(bool)` but not contrary to it |
| D69 | `fatalloop` details | Exempt `if <err> != nil { t.Fatal… }` (the setup shape); `*testing.B` receivers and testify `require` are out of scope | Section 1 (jacaudi: approved) for the exemption. The exemption drops 86 of 184 raw hits across the corpora |
| D70 | `versionvars` and the §13.1 snippet | `docs/proposed/snippets/cmd/server` is a reference program, not a binary: it gets `//nolint:tricorder // versionvars: reference snippet, not a released binary` on its package clause, outside the `doc:begin` region, so §13.1's text is unchanged | Default. Replaces section 1's "add the vars to the snippet": the vars would be unused (U1000) unless the pinned §13.1 text changed too |
| D71 | `strenumcodec` covers `UnmarshalJSON` | On a string enum, `MarshalJSON`, `MarshalText` and `UnmarshalJSON` are reported; only `UnmarshalText` is allowed (validation) | Default. Follows settled decision 2 (`encoding.Text*` replaces the JSON pair) through to string enums: one `UnmarshalText` also validates YAML, flags and map keys |
| D72 | go-standards text flow (D8) | The exact wording is in §10 and is approved with this design. Each slice writes its own part into `docs/proposed/go-standards.md` (3a carries the substantive rewording; 3b–3d add their tricorder references). After each slice merges, its handoff shows the `docs/proposed/go-standards.md` diff since the last apply; it is copied to `~/.config/reference/go-standards.md` only on jacaudi's explicit yes, in a later attended message | jacaudi's D8 flow. The run never writes `~/.config/reference/` |

## 4. Slices and task order

Each slice is one plan and one run. Tasks run serially (SDD). Every task ends with `task ci`
green. The churn column is the probe's estimate (stormglass / fleet-cli / diyddns / go-tricorder);
the builder measures the real figure (§11.2) and a task over 20 on any corpus splits its
config/golden commit out as its own commit (D58).

### 4.1 Slice 3a — settled and standalone

| # | Task | Kind | Est. churn |
|---|---|---|---|
| 1 | `internal/enumident` extracted from `enumstringer`; `enumstringer` calls it (D65) | refactor (A/B on `enumstringer.go`) | 0 |
| 2 | go-standards text for 3a (§10.1–§10.8) in `docs/proposed/go-standards.md`, with the snippet changes (`core/errors.go`, `core/zz_stubs.go`, `health/health.go`) | docs + snippets | 0 |
| 3 | `cobravar` (§5.1) | new | 0/0/0/0 |
| 4 | `enumtext` (§5.2) | new | 0/3/4/0 (snippets fixed by task 2) |
| 5 | `strenumcodec` (§5.3) | new | ~0 |
| 6 | `buildererr` (§5.4) | new | ~0 |
| 7 | `srvtimeout` (§5.5) | new | ≤ 2/0/1/0 |
| 8 | `secretfield` (§5.6) | new | 0/0/2/0 |
| 9 | `libpanic` (§5.7) | new | 0/1/3/0 |
| 10 | Roadmap and RULES.md closing edits for 3a (§9, §12) | docs | — |

Task 2 precedes the analyzers so go-tricorder's own lint stays at 0 when `enumtext` lands.

### 4.2 Slice 3b — Cobra

| # | Task | Kind | Est. churn |
|---|---|---|---|
| 1 | `internal/cobraident` (§6.0) | new | — |
| 2 | `flagname` (§6.1) | new | 0 |
| 3 | `persistflag` (§6.2), and removal of the forbidigo `^cobra\.Command\.PersistentFlags$` pattern | new + config | 0 |
| 4 | `cobrahelp` (§6.3) | new | 0/≤ 26/7/0 (own commit if > 20) |
| 5 | `cobraout` (§6.4) | new | ~0 + the `Execute` check, unmeasured |
| 6 | `cobractx` (§6.5) | new | 0/0/1/0 |
| 7 | go-standards §6 tricorder references (§10.9); roadmap and RULES.md closing edits | docs | — |

### 4.3 Slice 3c — tests

| # | Task | Kind | Est. churn |
|---|---|---|---|
| 1 | `integtag` (§7.1) | new | ≤ 2/0/0/0 |
| 2 | `testifymix` (§7.2) | new | 0 |
| 3 | `testrelpath` (§7.3) | new | low, unmeasured |
| 4 | `assertreuse` (§7.4) | new | 0 |
| 5 | `fatalloop` (§7.5) | new | 17/29/33/0 (own commit) |
| 6 | `testpanic` (§7.6) | new | 4/0/8/0 |
| 7 | go-standards §8 references (§10.10); roadmap and RULES.md closing edits | docs | — |

### 4.4 Slice 3d — options and build

| # | Task | Kind | Est. churn |
|---|---|---|---|
| 1 | `optionstyle` (§8.1) | new | 0 |
| 2 | revive `argument-limit [5]` (§8.2); the `up083` fixture widened | config | 5/13/42/0 (own commit) |
| 3 | `versionvars` (§8.3), with the D70 nolint on the §13.1 snippet | new | 1/1/2/0 |
| 4 | go-standards §5.1 and §9.2 references (§10.11); roadmap Phase 3 marked done; RULES.md closing edits | docs | — |

## 5. Slice 3a analyzers

Common to every analyzer in this design (Phase 1 §4.2): the rule ID is `Analyzer.Name`; the
message is `"<what is wrong>; <what to do> (<source ref>)"`; generated files are skipped
(`scope.Files`); `URL` is `https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-<name>`;
no analyzer has a version gate, so analysistest uses the GOPATH layout
(`testdata/src/<pkg>/…`), with minimal stubs for third-party packages under
`testdata/src/github.com/…`, like `cobrarune`'s cobra stub. Types are always resolved through
`go/types` (`typeident.Is`/`IsOrPtr`), never by identifier text. No analyzer offers a fix.

### 5.1 `cobravar` (GS-19; go-standards §6)
- **Flags:** each name in a top-level `var` declaration whose object type is `cobra.Command` or
  `*cobra.Command` (`typeident.IsOrPtr(obj.Type(), "github.com/spf13/cobra", "Command")`).
- **Ignores:** `_`; local variables; struct fields; slices, maps and funcs of commands; `_test.go`.
- **Reports at:** the variable's name.
- **Message:** `package-level cobra command var <name>; build it in a newXxxCmd() constructor (go-standards §6)`.

### 5.2 `enumtext` (GS-6; go-standards §4.2; D62)
- **Detection:** `enumident.EnumType` (the D30 sequential iota group of a package-local named
  integer type, at least two constants).
- **Flags:** such a type whose name is exported and that lacks either method:
  - `MarshalText() ([]byte, error)` in the **value** method set;
  - `UnmarshalText([]byte) error` in the **pointer** method set.

  Methods are matched by name and exact signature.
- **Ignores:** unexported enum types; bitmasks and computed units (D30); `_test.go`.
- **Reports at:** the type spec's name, once per type.
- **Message:** `iota enum <T> lacks <MarshalText | UnmarshalText | MarshalText and UnmarshalText>; implement encoding.TextMarshaler and TextUnmarshaler so every encoding carries the name (go-standards §4.2)`.

### 5.3 `strenumcodec` (GS-8; go-standards §4.3; D71)
- **String enum:** a package-level named type declared in the package whose underlying type is
  `string`, with at least one package-level constant of that type in a non-test file.
- **Flags:** a method declared on the type (value or pointer receiver) named `MarshalJSON`,
  `MarshalText` or `UnmarshalJSON`.
- **Ignores:** `UnmarshalText` (validation, §4.3); types with no constants (a `Secret` is not an
  enum); `_test.go`.
- **Reports at:** the method's name.
- **Messages:**
  - `MarshalJSON`/`MarshalText`: `string enum <T> declares <M>; a string enum already marshals as its value, so delete it (go-standards §4.3)`;
  - `UnmarshalJSON`: `string enum <T> declares UnmarshalJSON; validate in UnmarshalText, which also covers YAML, flags and map keys (go-standards §4.3)`.

### 5.4 `buildererr` (settled builders decision; go-standards §5.2)
- **Builder:** a package-level named struct type `T` with a method named `Build` (value or
  pointer receiver) and at least one other method whose only result is `T` or `*T` (a chain
  method).
- **Flags:**
  1. `T` has a field of type `error` or `[]error` (the sticky error) and `Build`'s last result is
     not `error`. **Reports at** `Build`'s name: `builder <T> records errors but Build does not return one; return (<T's Build result>, error) (go-standards §5.2)`.
  2. A method on `T` other than `Build` whose results are exactly (`T` or `*T`, `error`).
     **Reports at** the method's name: `builder method <m> returns an error mid-chain; record it in the builder and return it from Build (go-standards §5.2)`.
- **Ignores:** types without `Build`; a builder with no error field and no failing method (a
  chain that cannot fail may return `T` alone); `_test.go`.
- **Known gap:** a chain method that silently drops a failure, with no error field, is not
  detectable. Noted in RULES.md.

### 5.5 `srvtimeout` (GS-52, SR-4; go-standards §13.1)
- **Flags:** a keyed composite literal of type `net/http.Server` (value or `&`) where any of
  `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout` is missing or set to a
  constant ≤ 0.
- **Reports** (D42(6) shape, like `httptimeout`):
  - each key set to a constant ≤ 0, **at the key**: `<Field> <= 0 disables the timeout; set a positive duration (go-standards §13.1)`;
  - the missing keys, once, **at the literal**: `http.Server without <F1, F2, …>; set ReadHeaderTimeout, ReadTimeout, WriteTimeout and IdleTimeout (go-standards §13.1)`, listing the missing keys in that order.
- **Ignores:** non-constant values; positional literals (vet `composites` reports them);
  `_test.go` (httptest servers); assignments after construction.
- **Known overlap:** gosec G112 also reports a missing `ReadHeaderTimeout`. Both are accepted,
  as with `tlsfloor`/G402.
- **Known false positive:** a streaming (SSE) server needs `WriteTimeout: 0`. Suppress with
  `//nolint:tricorder // srvtimeout: streaming responses; per-request deadlines via http.ResponseController`.
- **Not covered:** SR-4's `MaxHeaderBytes`. go-standards does not require it (the 1 MB default
  is safe), so SR-4 stays PARTIAL with that note.

### 5.6 `secretfield` (go-standards §15.2; D40, D60)
- **Secret type:** a named type whose name is exactly `Secret` and whose underlying type is
  `string` or `[]byte`, from any package.
- **Flags:**
  1. **Unexported Secret field.** A package-level named struct type with an unexported field of
     type `Secret` or `*Secret` whose **value** method set lacks `Format(fmt.State, rune)` or
     `LogValue() log/slog.Value` (matched by name and signature; the parameter and result types
     via `typeident.Is`). The value method set is required because fmt and slog receive the
     struct by value as often as by pointer, and a pointer-receiver `Format` is skipped for a
     value. **Reports at** the struct type's name: `struct <T> holds a Secret in unexported field <f>; fmt and slog bypass its redaction, so implement Format and LogValue on <T> (go-standards §15.2)`. One report per type, naming the first such field.
  2. **`%p` on a Secret.** A call to `fmt.Printf`, `fmt.Sprintf`, `fmt.Fprintf`, `fmt.Errorf`
     or `fmt.Appendf` whose format argument is a constant string with no explicit argument index
     (`[n]`) and no `*` width or precision, where a `%p` verb consumes an argument of type
     `Secret` (not `*Secret`: `%p` on a pointer prints an address). **Reports at** that argument:
     `%p prints a Secret's raw value; use %v (go-standards §15.2)`.
  3. **Config-struct heuristic.** A package-level named struct type with at least one field whose
     tag has a `mapstructure` key. Each of its fields whose type's underlying type is `string` or
     `[]byte`, that is not the Secret type, whose lower-cased name contains `password`, `passwd`,
     `secret`, `token`, `apikey`, `privatekey` or `credential`, and whose lower-cased name does
     **not** end in `hash`, `sealed`, `id`, `ref`, `url`, `uri`, `path`, `file`, `name`,
     `endpoint` or `env`. **Reports at** the field's name: `config field <f> looks like a secret; make it a Secret (go-standards §15.2)`.
- **Ignores:** `_test.go`; exported Secret fields (fmt reaches their `Format`, and
  `encoding/json` their `MarshalJSON`).
- **The suffix list** extends D60's `Hash/Sealed/ID/Ref` with `URL`, `URI`, `Path`, `File`,
  `Name`, `Endpoint`, `Env`: `TokenURL`, `PasswordFile` and `SecretName` name a secret's location,
  not its value. The corpora result is unchanged (diyddns `SecretKey`, `ClientSecret`).

### 5.7 `libpanic` (UP-47, EG-ER6; go-standards §4.5)
- **Flags:** a call to the builtin `panic` (`types.Universe.Lookup("panic")`) in a non-test file
  of a package not named `main`.
- **Exempt:**
  - inside a `FuncDecl` whose name is `Must` or `must`, or starts with `Must`/`must` followed by
    an upper-case letter or a digit;
  - inside a `FuncDecl` whose body contains a call to the builtin `recover` (the panic-to-error
    pattern, and log-then-re-panic in a deferred literal);
  - outside any `FuncDecl` (a package-level `var` initializer runs at init time, which UP-47
    allows).
- **Reports at:** the `panic` call.
- **Message:** `panic in library code; return an error, or move it into a Must* function (go-standards §4.5)`.
- **Known strictness:** Effective Go's `regexp` pattern panics in an internal helper and recovers
  in the exported caller; the helper is reported. Suppress with
  `//nolint:tricorder // libpanic: recovered in <Caller>`.

## 6. Slice 3b analyzers

### 6.0 `internal/cobraident` (D65)
- `HandlerFields`: `Run`, `RunE`, `PreRun`, `PreRunE`, `PostRun`, `PostRunE`,
  `PersistentPreRun`, `PersistentPreRunE`, `PersistentPostRun`, `PersistentPostRunE`. This is the
  single source for "which fields hold handlers".
- `func IsCommand(t types.Type) bool`: `typeident.IsOrPtr(t, "github.com/spf13/cobra", "Command")`.
- `func Handlers(pass *analysis.Pass, files []*ast.File) []*ast.BlockStmt`: the bodies of every
  handler found in `files`, deduplicated, in source order:
  - a `HandlerFields` key in a cobra.Command composite literal, or an assignment
    `x.<HandlerField> = v` where `x` is a command;
  - `v` a `*ast.FuncLit` → its body;
  - `v` an identifier or selector resolving to a `*types.Func` declared in this package → that
    `FuncDecl`'s body. Anything else (a func from another package, a variable) is skipped.
- Tests: table-driven analysistest-style unit tests over a stub cobra package, covering literal
  handlers, method values, a same-package func, a cross-package func (skipped) and assignment
  form.
- `cobrarune` is **not** changed.

### 6.1 `flagname` (GS-21; go-standards §6)
- **Definer:** a method call whose receiver type is `github.com/spf13/pflag.FlagSet` or a pointer
  to it, and whose signature has parameters named `name` and `usage` (every pflag definer, e.g.
  `StringVarP(p *string, name, shorthand, value, usage string)`, and none of `Lookup`, `Set` or
  `GetString`).
- **Flags:** the `name` argument is a constant string that doesn't match
  `^[a-z0-9]+(-[a-z0-9]+)*$`.
- **Ignores:** non-constant names; the `shorthand` argument (pflag panics at definition time on a
  shorthand longer than one character); `_test.go`.
- **Reports at:** the `name` argument.
- **Message:** `flag name <q-name> is not kebab-case; use lower-case words joined by '-' (go-standards §6)`.

### 6.2 `persistflag` (GS-20; go-standards §6, §7)
- **Flags:** a definer call (§6.1) on a persistent flag set whose `name` argument is a constant
  not in {`json`, `verbose`, `config`, `log-format`}. A persistent flag set is:
  - the direct result of calling `PersistentFlags()` on a cobra command
    (`cobraident.IsCommand`), or
  - a local variable whose only assignment in the function is such a call.
- **Ignores:** non-constant names; `_test.go`.
- **Reports at:** the `name` argument.
- **Message:** `persistent flag <q-name> is not a global concern; define it with cmd.Flags() (go-standards §6)`.
- **Config:** the forbidigo pattern `^cobra\.Command\.PersistentFlags$` and its `msg` are removed
  from `config/golangci.yml` in the same commit. GS-20 moves from PARTIAL to ENFORCED.

### 6.3 `cobrahelp` (GS-23; go-standards §6.2)
- **Flags**, on cobra.Command composite literals:
  1. `Short` is a constant string ending in `.`: `Short ends with a period; drop it (go-standards §6.2)`, at the value.
  2. `Short` is a constant string whose first rune is a lower-case letter: `Short starts lower-case; use sentence case (go-standards §6.2)`, at the value.
  3. The literal has a `Run` or `RunE` key, is not `Hidden: true` (constant), and `Long` or
     `Example` is missing or a constant `""`: `runnable command without <Long | Example | Long and Example>; add them, agents read them (go-standards §6.2)`, at the literal.
- **Ignores:** non-constant values; commands built by assignment instead of a literal; Title
  Case inside `Short` (not decidable); `_test.go`.

### 6.4 `cobraout` (SR-6; go-standards §6, §6.3)
- **Handler writes.** Inside each `cobraident.Handlers` body (including nested function
  literals), report:
  - a selector resolving to the `os.Stdout` or `os.Stderr` variable;
  - a call to `fmt.Print`, `fmt.Printf` or `fmt.Println`;
  - a call to the builtin `print` or `println`.

  **At** the expression: `command handler writes to <os.Stdout | os.Stderr | fmt.Println | …>; use cmd.OutOrStdout() or cmd.ErrOrStderr() (go-standards §6)`.
- **Root `SilenceUsage`.** A call to `Execute`, `ExecuteC`, `ExecuteContext` or
  `ExecuteContextC` on a cobra command whose receiver is an identifier `r` that resolves, in the
  same function, to either:
  - a cobra.Command composite literal (`r := &cobra.Command{…}`), or
  - a call to a same-package function whose every `return` returns a cobra.Command composite
    literal or an identifier assigned from one.

  It is reported when the literal has no `SilenceUsage` key set to constant `true` **and** neither
  the calling function nor the constructor contains an assignment `<ident>.SilenceUsage = true`.
  **At** the call: `root command runs without SilenceUsage; set SilenceUsage: true so runtime errors don't print usage (go-standards §6.3)`.
  An unresolvable receiver (a parameter, a field, a cross-package constructor) is not reported.
- **Ignores:** callees of handlers (only the handler bodies themselves); `_test.go`.

### 6.5 `cobractx` (UP-54 cobra clause; Google Go style #contexts)
- **Flags:** inside each `cobraident.Handlers` body (including nested function literals), a call
  to `context.Background` or `context.TODO`.
- **Reports at:** the call.
- **Message:** `command handler calls context.<Background | TODO>; use cmd.Context() (Google Go style: contexts)`.
- **Ignores:** `_test.go`; `main` outside handlers (go-standards §13.1's `main` legitimately
  calls `Background`).

## 7. Slice 3c analyzers

All six look only at `_test.go` files.

### 7.1 `integtag` (GS-28; go-standards §8.1)
- **Flags:** a file whose base name ends in `_integration_test.go` and that has no `//go:build`
  constraint, or whose constraint (parsed with `go/build/constraint`) evaluates to true when the
  tag `integration` is unset and every other tag is set, meaning it does not require
  `integration`.
- **Note:** golangci-lint loads no build tags by default, so a correctly tagged file is never
  loaded and never checked. Only an untagged file reaches the analyzer, which is exactly the
  violation.
- **Reports at:** the package clause.
- **Message:** `integration test file lacks a //go:build integration constraint; add it so go test ./... skips it (go-standards §8.1)`.

### 7.2 `testifymix` (GS-31; go-standards §8.2)
- **Flags:** in a `_test.go` file that imports `github.com/stretchr/testify/assert` or
  `github.com/stretchr/testify/require`, a call to `Error`, `Errorf`, `Fatal`, `Fatalf`, `Fail`
  or `FailNow` whose receiver type is `*testing.T`, `*testing.B`, `*testing.F` or `testing.TB`.
- **Reports at:** the call.
- **Message:** `stdlib assertion t.<M> in a file that uses testify; use assert/require throughout the file (go-standards §8.2)`.

### 7.3 `testrelpath` (GS-29; go-standards §8.1)
- **Flags:** in a `_test.go` file, a path argument that is a constant string, or a
  `filepath.Join`/`path.Join` call whose arguments are all constant strings, that is relative
  (`!filepath.IsAbs`) and whose first path element is not `testdata`. The path arguments
  checked are:
  - the first argument of `os.WriteFile`, `os.Create`, `os.Mkdir`, `os.MkdirAll`, `os.OpenFile`,
    `os.Remove` and `os.RemoveAll`;
  - both arguments of `os.Rename`;
  - the second argument of `os.Symlink`.
- **Ignores:** non-constant paths (anything built from `t.TempDir()`); `testdata/…` (golden
  `-update`, §8.1).
- **Reports at:** the path argument.
- **Message:** `test writes to relative path <q>; use t.TempDir() (go-standards §8.1)`.

### 7.4 `assertreuse` (SR-11; go-standards §8.2)
- **Flags:** a variable `v` assigned from `assert.New(x)` or `require.New(x)` (testify, by
  package path), where `x` is a `*testing.T` parameter `P`, and then referenced inside a function
  literal that is the second argument of a `Run` method call on a `*testing.T`, when that
  literal's own first parameter is a `*testing.T` other than `P`.
- **Reports at:** the first reference to `v` inside each such literal.
- **Message:** `<v> is bound to the parent test; failures inside t.Run are reported against the parent and the subtest shows PASS, so call assert.New(t) inside the closure (samber testing)`.

### 7.5 `fatalloop` (UP-117; D69)
- **Flags:** a call to `Fatal`, `Fatalf` or `FailNow` with receiver type `*testing.T` or
  `testing.TB` whose nearest enclosing loop (`for` or `range`) is reached before any enclosing
  `*ast.FuncLit`. A function literal is a boundary: `t.Run` closures, goroutines and helpers are
  not "in the loop".
- **Exempt:** the call is a statement directly in the body of an `if` whose condition is
  `<ident> != nil` and whose identifier has type `error` (the setup shape).
- **Ignores:** `*testing.B` (benchmark loops); testify `require`; non-test files.
- **Reports at:** the call.
- **Message:** `t.<M> in a loop stops at the first failing case; use t.Error and continue, or a t.Run subtest (Go test comments: keep going)`.

### 7.6 `testpanic` (UP-48; D63)
- **Flags:** a call to the builtin `panic` in a `_test.go` file.
- **Exempt:** inside a `FuncDecl` or `FuncLit` whose body contains a call to the builtin
  `recover` (re-panic in a deferred literal).
- **Reports at:** the call.
- **Message:** `panic in a test; use t.Fatal or t.FailNow (Uber Go style: don't panic)`.

## 8. Slice 3d rules

### 8.1 `optionstyle` (GS-14, GS-15, UP-83 value clause; go-standards §5.1; D68)
- **Option type:** a package-level named type whose underlying type is either:
  - a func signature with exactly one parameter, of pointer-to-struct type, and no results or one
    `error` result; or
  - an interface whose method set is exactly one unexported method with one parameter of
    pointer-to-struct type.
- **Option constructor:** an exported package-level `FuncDecl` with exactly one result, whose
  type is an option type declared in the same package.
- **Flags:**
  1. the name does not match `^With[A-Z0-9]`. **At** the name: `option <name> is not named With<X>; <"Set" implies mutation after construction; " if it starts with Set>name it With<X> (go-standards §5.1)`;
  2. a parameter whose type is a pointer whose element's underlying type is not a struct. **At**
     the parameter: `option <name> takes a pointer to <elem>; take the value (go-standards §5.1)`;
  3. zero parameters. **At** the name: `option <name> takes no value; take one, as in WithFailFast(bool) (Google Go style: option values)`.
- **Ignores:** unexported constructors; option types from other packages; `_test.go`.

### 8.2 revive `argument-limit` (UP-83 count clause; D61)
Add to `config/golangci.yml` under `linters.settings.revive.rules`:

```yaml
        # UP-83 (U#functional-options, GB#function-argument-lists; Phase 3 D61): 6+ parameters
        # need an option struct, functional options or a builder.
        - name: argument-limit
          arguments: [5]
```

The `up083` fixture's `Connect` gains two parameters (`timeout time.Duration, tls bool`) so it
has 6 and is reported; its `// UP-83:` comment is unchanged. `Connect`'s body uses them in its
`fmt.Sprintf`, so `unparam` stays quiet.

### 8.3 `versionvars` (GS-35; go-standards §9.2; D70)
- **Flags:** a `package main` (non-test files) that lacks a package-level variable named
  `version`, `commit` or `date`.
- **Ignores:** packages whose import path has a path element `examples` (UP-68's exemption);
  `_test.go`.
- **Reports at:** the package clause of the file that declares `func main`, once per package.
- **Message:** `main package lacks <version | commit | date | …> vars; declare version, commit and date for -ldflags -X injection (go-standards §9.2)`.
- **go-tricorder itself:** `docs/proposed/snippets/cmd/server/main.go` gets
  `//nolint:tricorder // versionvars: reference snippet, not a released binary` on its package
  clause (D70).

## 9. RULES.md

### 9.1 Upstream evidence map (D66, D67)
Only these new lines are evidence in `e2e/testdata/upstream/`. Every other new line is
suppressed per D66.

| Row | Evidence (fixture line) | Status → | Enforced by (new cell) |
|---|---|---|---|
| UP-47 | `libpanic` at `up047.go` `Parse` and `check`; `MustParse` stays silent | GAP → ENFORCED | tricorder `libpanic` (Must*, recover-containing functions and init-time initializers exempt; a helper panic recovered by its caller needs a justified nolint) |
| UP-48 | `testpanic` at `up048_test.go` | GAP → ENFORCED | tricorder `testpanic` |
| UP-54 | `cobractx` at `cmd/up054.go` (the existing contextcheck and usetesting lines stay) | PARTIAL → ENFORCED | contextcheck; usetesting; tricorder `cobractx` |
| UP-83 | revive `argument-limit` at `Connect`; `optionstyle` at `FailFast` (zero parameters) | GAP → ENFORCED | revive `argument-limit` (6+ parameters, D61); tricorder `optionstyle` |
| UP-117 | `fatalloop` at `up117_test.go` | GAP → PARTIAL | tricorder `fatalloop` — missing: `if err != nil { t.Fatal }` inside an assertion loop, indistinguishable from setup statically (P5) |

The Phase cell becomes `P3` for all five (the phase that enforced them), as Phase 2 kept `P2`
on the rows it enforced. `TestUpstreamStatusMatchesEvidence` passes after each slice's last
task.

### 9.2 GS, SR, EG and TR rows

| Row | Status → | Enforced by / note | Slice |
|---|---|---|---|
| GS-6 | GAP → PARTIAL | tricorder `enumtext` — missing: unexported enums (not visible as serialized) | 3a |
| GS-8 | GAP → ENFORCED | tricorder `strenumcodec`; the Stringer clause was removed by D21 | 3a |
| GS-14, GS-15 | GAP → ENFORCED | tricorder `optionstyle` | 3d |
| GS-19 | PARTIAL → ENFORCED | tricorder `cobravar` | 3a |
| GS-20 | PARTIAL → ENFORCED | tricorder `persistflag` (replaces the forbidigo pattern) | 3b |
| GS-21 | GAP → ENFORCED | tricorder `flagname`; pflag rejects multi-character shorthands at runtime | 3b |
| GS-23 | GAP → PARTIAL | tricorder `cobrahelp` — missing: Title Case inside `Short` (not decidable) | 3b |
| GS-27 | PARTIAL, Phase P3 → P5 | unchanged enforcement (D64) | 3a |
| GS-28 | GAP → ENFORCED | tricorder `integtag` | 3c |
| GS-29 | PARTIAL → ENFORCED, Phase unscheduled → P3 | usetesting; tricorder `testrelpath` (constant paths; computed relative paths are not statically knowable) | 3c |
| GS-31 | GAP → ENFORCED | tricorder `testifymix` | 3c |
| GS-34 | GAP → NOT-STATIC, Phase → — | goleak runs at test time; external test packages make it undecidable per package (D64) | 3a |
| GS-35 | GAP → ENFORCED | tricorder `versionvars` | 3d |
| GS-49 | GAP → NOT-STATIC, Phase → — | runtime goleak (§8.6) | 3a |
| GS-52 | PARTIAL → ENFORCED | gosec G112/G114; tricorder `srvtimeout` | 3a |
| SR-4 | PARTIAL (stays) | gosec G112; tricorder `srvtimeout` — missing: `MaxHeaderBytes` (not required by go-standards) | 3a |
| SR-6 | GAP → PARTIAL | tricorder `cobraout` — missing: the 0/1/2 exit-code contract in `main` (P5) | 3b |
| SR-11 | GAP → ENFORCED | tricorder `assertreuse` | 3c |
| EG-ER6 | GAP → ENFORCED | tricorder `libpanic` | 3a |

Each new analyzer also gets a TR row with its anchor (`<a id="tr-<name>"></a>`), in alphabetical
order in the analyzers table, in the same commit as the analyzer
(`TestAnalyzerURLsHaveRulesAnchors`). The file's header line gains "and
`docs/designs/2026-09-28-go-tricorder-phase3-design.md` (D57–D72)". A new analyzer row reads
`ENFORCED | P3` unless §9.2 says PARTIAL for its GS row, in which case the TR row carries the
same missing-clause note.

`buildererr` and `secretfield` have no GS row. They get TR rows only; the go-standards sections
they enforce are named in the Source(s) cell.

## 10. go-standards text (D72)

All edits land in `docs/proposed/go-standards.md`; snippet edits keep
`TestSnippetsAppearVerbatimInProposedStandards` green (the snippet region and the document text
change in the same commit). Wording below is final; the plan copies it.

### 10.1 §4.2 Iota enums (slice 3a)
Replace the bullet "Implement `MarshalJSON` / `UnmarshalJSON` if the type appears in serialized
output. JSON must use the string form, not the int." with:

> - Implement `encoding.TextMarshaler` and `encoding.TextUnmarshaler` (`MarshalText` /
>   `UnmarshalText`), not `MarshalJSON` / `UnmarshalJSON`. One pair covers JSON, YAML, TOML, map
>   keys, flags and slog, so every encoding carries the name, never the int. Exported iota enums
>   always implement both (enforced by tricorder `enumtext`); `MarshalText` rejects values outside
>   the declared range, and `UnmarshalText` rejects unknown names.

### 10.2 §4.3 String enums (slice 3a)
Replace the paragraph's second and third sentences and the first rule with:

> String enums marshal correctly by default in every encoding — do not add `MarshalText` or
> `MarshalJSON`. Add `UnmarshalText` only when decoding must reject unknown values.
>
> **Rules for string enums:**
>
> - Do **not** implement `MarshalText`, `MarshalJSON` or `UnmarshalJSON` (enforced by tricorder
>   `strenumcodec`). Validate with `UnmarshalText`, which also covers YAML, flags and map keys.

### 10.3 Appendix A (slice 3a)
`import "context"` becomes `import ("context"; "fmt")` (a grouped import block), and each enum
gains the pair after its `String` method. For `LifecycleStatus`:

```go
// MarshalText encodes the status as its name, so every encoding carries the
// string form (§4.2).
func (s LifecycleStatus) MarshalText() ([]byte, error) {
    if s < StatusUnknown || s > Tainted {
        return nil, fmt.Errorf("invalid lifecycle status %d", int(s))
    }
    return []byte(s.String()), nil
}

// UnmarshalText decodes a status name and rejects unknown names.
func (s *LifecycleStatus) UnmarshalText(text []byte) error {
    for c := range Tainted + 1 {
        if c.String() == string(text) {
            *s = c
            return nil
        }
    }
    return fmt.Errorf("unknown lifecycle status %q", text)
}
```

`Mutability` gets the same pair (range `Mutable`…`Computed`, messages `invalid mutability %d` /
`unknown mutability %q`). The shape was linted clean under `config/golangci.yml` during the
brainstorm (recvcheck accepts the pointer-receiver `UnmarshalText`).

### 10.4 Appendix B and `snippets/core` (slice 3a)
`ValidationIssueType` gains the pair (range `CyclicDependency`…`InvalidConfiguration`, messages
`invalid validation issue type %d` / `unknown validation issue type %q`) in
`docs/proposed/snippets/core/errors.go` and in Appendix B's text. `core/zz_stubs.go`'s
`LifecycleStatus` stub gains the pair for its three constants (outside any doc region).

### 10.5 §13 health snippet (slice 3a)
`health.State` gains the pair (range `Starting`…`Stopped`, messages `invalid state %d` /
`unknown state %q`) in `docs/proposed/snippets/health/health.go` and in the matching §13 text.

### 10.6 §5.2 and Appendix D, sticky errors (slice 3a)
§5.2's example becomes:

```go
deploy, err := workload.NewDeployment("myapp").
    Image(image).
    Replicas(3).
    Port("http", 8080).
    Build()
if err != nil {
    return fmt.Errorf("configure myapp: %w", err)
}
```

§5.2's first rule becomes:

> - `New*` returns the builder; `Build()` returns the constructed value. Builders are one-shot —
>   do not reuse a builder after `Build()`.
> - **Sticky errors.** Chain methods never return an error. A method that gets invalid input
>   records the first error in the builder, and `Build()` returns `(T, error)`, as §5.3's
>   `Build(stack)` does. A builder whose chain cannot fail may return `T` alone (enforced by
>   tricorder `buildererr`).

Appendix D's intro sentence becomes "This shows a deployment builder: `New*` returns the
builder, method calls configure it and record the first invalid input, and `Build()` finalizes,
returning that error." Its code is replaced by the version tested and linted clean during the
brainstorm (package `workload`, imports `errors` and `fmt`; `Deployment` fields ordered
`ports, name, image, replicas` for fieldalignment; `DeploymentBuilder{err error; d Deployment}`;
`Image`, `Replicas` and `Port` validate and call `b.fail(err)`, which records only the first
error; `Build() (Deployment, error)` wraps it as `build deployment %q: %w`). The plan carries
that file verbatim.

### 10.7 §10 Viper pattern (slice 3a; D59)
The sentence before the snippet becomes "Use a viper instance in `cmd/` —
`viper.NewWithOptions(viper.ExperimentalBindStruct())` — never the global `viper.*` functions
(forbidigo), and pass the typed struct down:". In the snippet:
- `v := viper.New()` becomes:

  ```go
  // ExperimentalBindStruct makes Unmarshal read every struct key from the environment, even
  // one with no default; plain viper.New() silently drops env-only keys (verified, v1.21.0).
  v := viper.NewWithOptions(viper.ExperimentalBindStruct())
  ```
- The two `SetDefault` lines and their trailing comments become one line:
  `v.SetDefault("port", 8080) // defaults only for keys that have one`.

After the snippet's closing fence, add: "`ExperimentalBindStruct` is marked experimental
upstream. If a release renames or removes it, the build fails loudly; the `viper_bind_struct`
build tag enables the same behaviour."

### 10.8 §4.5 and §15.2 (slice 3a)
- §4.5 first bullet: after "Return errors instead." add "(enforced by tricorder `libpanic`; a
  function that recovers the panic itself is exempt)".
- §15.2 last paragraph: "(planned tricorder rule `secretfield`, which should also flag `%p` on a
  `Secret`)" becomes "(tricorder `secretfield`, which also flags `%p` on a `Secret`, and a
  `string` or `[]byte` field in a config struct — one with `mapstructure` tags — whose name says
  password, secret, token, API key, private key or credential)".

### 10.9 §6 Cobra references (slice 3b)
- "No global `var cmd = ...` declarations." → add " (tricorder `cobravar`)". (Written in 3b
  with the other §6 references, although `cobravar` ships in 3a.)
- The flag-scope bullet: add " (tricorder `persistflag`)" at its end.
- The flag-names bullet: add " (tricorder `flagname`; pflag itself rejects multi-character
  shorthands)".
- "Handlers write through the command" bullet: add " (tricorder `cobraout`)".
- New bullet after it: "- **Handlers take their context from `cmd.Context()`**, never
  `context.Background()` (tricorder `cobractx`); `main` passes the root context with
  `ExecuteContext`."
- §6.2: after the three bullets add "tricorder `cobrahelp` checks the `Short` form, and that every
  runnable command sets `Long` and `Example`."
- §6.3 first bullet: add " (tricorder `cobraout`)".

### 10.10 §8 test references (slice 3c)
- §8.1 integration bullet: add " (tricorder `integtag`)".
- §8.1 `t.TempDir()` bullet: add " (tricorder `testrelpath` flags writes to literal relative
  paths; `testdata/` is exempt for golden updates)".
- New §8.1 bullets after the table-driven bullet:
  - "- In a loop that is not a `t.Run` subtest, report with `t.Error` and `continue`; `t.Fatal`
    is for setup (tricorder `fatalloop`)."
  - "- Tests fail with `t.Fatal` / `t.FailNow`, never `panic` (tricorder `testpanic`)."
- §8.2: add " (tricorder `testifymix`)" after "same test file.", then a new sentence: "Never use a
  parent test's `assert.New(t)` / `require.New(t)` inside a `t.Run` closure: failures are
  reported against the parent and the subtest shows PASS (tricorder `assertreuse`)."
- §8.6 goroutine-leaks bullet: add "Not statically checkable (goleak often lives in an external
  `_test` package), so reviewers check it."

### 10.11 §5.1 and §9.2 references (slice 3d)
- §5.1 rules:
  - "Options are named `WithFoo`, never `SetFoo` …" → add " (tricorder `optionstyle`)".
  - "Options take values, not pointers, unless the value is meant to be shared/mutable." becomes
    "Options take values, not pointers to basic, slice, map or func types; a pointer to a struct
    (a shared dependency such as `*Queue` or `*sql.DB`) is fine (tricorder `optionstyle`)."
  - New: "- Every option takes a value — `WithFailFast(bool)`, not a presence-only
    `FailFast()` — so callers can pass a configured value straight through (tricorder
    `optionstyle`)."
- §9.2: after "`main.go` declares:" and its snippet, add "(tricorder `versionvars`; programs
  under `examples/` are exempt)."

## 11. Testing

### 11.1 Per analyzer (every task that adds one)
1. **TDD.** The analysistest file (`<rule>_test.go`, `analysistest.Run`) with positive
   (`// want`) and negative cases is written and run **red** first, then the analyzer.
   Negative cases cover every "Ignores" and "Exempt" bullet of its spec.
2. **Registry.** One import and one line in `All()` (alphabetical), per Phase 1 §4.1.
3. **`current/` fixture.** A new file `e2e/testdata/current/<rule>.go` (or `_test.go`; for
   `versionvars` a new package `e2e/testdata/current/cmd/tool/main.go`; for `integtag` a file
   `e2e/testdata/current/x_integration_test.go`) that fires the rule at least once, and the
   matching lines in `current/expected.txt`, which is hand-maintained and sorted. Incidental
   hits of the new rule on existing `current/` files are **kept and listed** (that fixture's
   golden lists everything tricorder reports). `TestCurrentFixtureMatchesExpected` requires every
   `All()` rule to fire there.
   - `current/go.mod` gains `github.com/stretchr/testify v1.12.1` in slice 3c (for
     `testifymix` and `assertreuse`), with `go.sum` from `go mod tidy` inside that directory.
   - The `go118/` fixture is untouched. Its gated files must stay byte-identical to
     `current/`'s, and no new analyzer fires on `gated.go` / `gated_test.go`; the builder checks
     this with the `go118` test.
4. **Upstream golden.** `go test -tags e2e ./e2e -run TestUpstreamCatalogueMatchesExpected
   -update`, then apply D66 to every new line not in §9.1 and re-run `-update`. The golden is
   never hand-edited.
5. **RULES.md** row(s) per §9 in the same commit, and `TestUpstreamStatusMatchesEvidence`
   green.
6. **go-tricorder self-lint** stays at 0 (`task lint`).
7. **Churn** measured per §11.2 and recorded in the task report.

### 11.2 Churn measurement (D58)
Before a task's commit, for each corpus, the builder lints the copy with the worktree's freshly
built `bin/custom-gcl` and `config/golangci.yml`, and reports the count of findings from the
new rule (`jq '[.Issues[] | select(.FromLinter=="tricorder" and (.Text | startswith("<rule>: ")))] | length'`,
or `FromLinter=="revive"` and `argument-limit: ` for D61). The copies are re-made fresh at the
start of each run from the commits in D58.

### 11.3 Done criteria (each slice)
Shown with real command output:
1. `task ci` passes on the merged result.
2. `go test ./analyzers/... ./internal/...` passes.
3. `go test -tags e2e -count=1 ./e2e` passes three times in a row.
4. Every row §9 assigns to the slice has its new cells. After slice 3d, no row is left with
   status GAP and Phase `P3`: `grep -E '\| GAP \| P3 \|' RULES.md` prints nothing.
5. `bin/custom-gcl config verify -c config/golangci.yml` passes, and `task floor:check` passes.

## 12. Roadmap and documentation

- **Roadmap:** each slice marks its items done in "Phase 3", with the design and plan links. Slice
  3a adds the D59 note (viperdefault declined) and moves GS-27 to Phase 5's list; slice 3c
  adds UP-117's err-guard clause to Phase 5's list; slice 3b adds SR-6's exit-code clause to
  Phase 5's list. Slice 3d marks Phase 3 done.
- **README:** "The ten tricorder rules" becomes the rule count after each slice (17 after 3a,
  22 after 3b, 28 after 3c, 30 after 3d).
- **Phase 1 design D42(1) note:** the amendment list names D65 and the two new packages, as D43
  did.

## 13. Risks

| Risk | Mitigation |
|---|---|
| A new analyzer fires on many upstream fixtures | D66 is mechanical: each non-evidence line gets a same-line nolint and the golden is regenerated. The builder lists every suppression in its report |
| `ExperimentalBindStruct` changes semantics silently | §10.7 states the risk; a rename or removal fails the build. Revisit if viper ships v2 |
| Heuristic rules (`secretfield` names, `fatalloop` err-guard, `cobraout` root resolution) mis-fire in consumers | Each has a justified-nolint escape and a stated known gap; churn on three corpora is measured before merge |
| Four runs drift from one design | Each plan is written against the merged `main` of the previous slice, carries this design as its `Spec:`, and has its own plan gate |
| A corpus moves between slices | D58 pins the commits; copies are made from them |

## 14. Run contract

Asked once at the end of this design's approval and recorded here, verbatim, for all four plans.
**Pending:** filled in after jacaudi answers the contract questions.
