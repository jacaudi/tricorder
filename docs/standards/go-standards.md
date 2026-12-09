# Go Coding Standards

A coding standards document for Go code across platform projects. This is a living document — refine as patterns evolve.

The audience is human engineers and AI agents working together. Standards optimize for **clarity, consistency, and discoverability** over cleverness.

**Companion reference:** [Modern Go Guidelines](modern-go-guidelines.md) — version-specific idioms from Go 1.0 through 1.26. Always use modern alternatives when available for the project's target version.

**External references.** This standard builds on the sources below. Where a rule here speaks, it wins. Where it is silent, follow them, except where tricorder's [`RULES.md`](https://github.com/jacaudi/tricorder/blob/main/RULES.md) records a departure (`DECLINED` rows) or settles a conflict between them ([Upstream conflicts](https://github.com/jacaudi/tricorder/blob/main/RULES.md#upstream-conflicts)). [Modern Go Guidelines](modern-go-guidelines.md) wins over Effective Go where Go has changed since 2009.

- [Effective Go](https://go.dev/doc/effective_go): baseline idiomatic Go.
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) and [Go Test Comments](https://go.dev/wiki/TestComments): review checklists.
- [Go Doc Comments](https://go.dev/doc/comment): doc comment syntax.
- [Google Go Style Guide](https://google.github.io/styleguide/go/): its guide is canonical and wins over its decisions; its best practices are not canonical.
- [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/): commit subjects (§9.6 adds a required scope).
- [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md): community best practice, informative only; it binds through its `ENFORCED` rows in `RULES.md` and nowhere else.

---

## My Toolchain Preferences

**Existing projects: follow their established patterns.** Before writing code in an existing project, check `go.mod` for dependency choices, read 2-3 existing test files for testing patterns, and grep for the logging library in use. Match what you find, not what this table says.

These preferences apply to greenfield work:

### Standard (Base — Applies to All Project Types)

| Concern | Standard | Notes |
|---------|----------|-------|
| **CLI** | Cobra | All CLI tools |
| **Logging (small)** | `log/slog` | Simple services, CLI tools; use `charm.land/log/v2` as slog handler for styled CLI output |
| **Logging (large)** | Zap | Exception, not a default: only with a benchmark showing slog is the bottleneck (§7) |
| **Config** | Viper | Viper instance, file + env (§10.3) |
| **Linting** | golangci-lint + tricorder plugin | Custom binary built by `golangci-lint custom`; baseline `config/golangci.yml` (§8.5) |
| **Build** | Task (`taskfile.yml`, lowercase) | github-actions-align contract: `task ci` runs everything CI runs; `build`, `test`, `lint` |
| **Testing** | stdlib `testing` | Table-driven tests preferred |
| **Errors** | `fmt.Errorf("%w", err)` | stdlib wrapping |

### SDKs & Services (Standard +)

| Concern | Standard | Notes |
|---------|----------|-------|
| **HTTP (SDKs)** | stdlib `net/http` only | Zero deps — consumers inject `*http.Client` |
| **HTTP (services)** | [Huma](https://huma.rocks/) | Code-first OpenAPI 3.1; use `humago` adapter (stdlib) for simple routing, `humachi` adapter (chi) when route groups or layered middleware are needed; built-in Scalar renderer |
| **API Docs** | [Scalar](https://scalar.com/) | Dark theme; use `github.com/bdpiprava/scalar-go` for non-Huma services (community-maintained; the `scalar-go` on [Scalar's Go page](https://scalar.com/products/api-references/integrations/go)) |

**HTTP decision tree:**
- Writing an SDK or library others import → stdlib `net/http` only, no router deps
- Writing a service with simple routing → Huma + `humago` (stdlib adapter)
- Writing a service with complex routing/middleware → Huma + `humachi` (chi adapter)
- All services produce an OpenAPI spec. Huma is always the service framework.
- chi is only used as an adapter underneath Huma, not standalone
- Avoid echo/gin — framework lock-in, non-stdlib handler signatures

### TUIs (Standard +)

| Concern | Standard | Notes |
|---------|----------|-------|
| **Framework** | [Bubble Tea](https://github.com/charmbracelet/bubbletea) (`charm.land/bubbletea/v2`) | Elm-architecture TUI framework |
| **Components** | [Bubbles](https://github.com/charmbracelet/bubbles) (`charm.land/bubbles/v2`) | Inputs, spinners, progress bars for Bubble Tea |
| **Styling** | [Lip Gloss](https://github.com/charmbracelet/lipgloss) (`charm.land/lipgloss/v2`) | Terminal styling and layout; works standalone for CLIs or with Bubble Tea for TUIs |

---

## 1. Guiding Principles

These are the load-bearing values. When a rule below conflicts with one of these, the principle wins and the rule needs revision.

- **Convention over magic.** Predictable layouts and naming beat clever DSLs. A new engineer (or agent) should be able to find things by guessing.
- **A little copy is better than a little dependency.** Copy a 20-line helper before adding a transitive dependency tree. Pin dependencies you do take.
- **Batteries included.** A module ships with sane defaults, working examples, and a CLI (where applicable) so users can be productive in under five minutes.
- **Design for humans.** A consumer should not need to read the implementation to use the package. Public APIs are self-documenting.
- **Design for AI agents.** JSON output modes, structured help text, actionable error messages. Agents are first-class users.
- **Compile-time over runtime.** Use Go's type system to make invalid states unrepresentable. Prefer named types and enums over stringly-typed APIs.
- **Test-driven design is mandatory.** Tests describe intended behavior; code conforms to tests, not the other way around.
- **Idempotent by default.** Operations that can run more than once — reconcilers, code generators, CLI subcommands, migrations — must be safe to re-run, including after being killed partway: identical input yields identical output and state, with no accumulating side effects. The strongest form of this is a stateless process. When an operation genuinely cannot be idempotent (a schema migration), say so explicitly and guard it: record what was applied, or wrap the result in a transaction so a killed run leaves nothing behind ([12-Factor IX](https://12factor.net/disposability): "all jobs are reentrant"; a Kubernetes Job's program ["may sometimes be started twice"](https://kubernetes.io/docs/concepts/workloads/controllers/job/#handling-pod-and-container-failures)).

---

## 2. Project Layout

All projects follow a consistent top-level layout. Variations are allowed but must be justified.

```
<project>/
  cmd/<binary>/        # main.go entry points, one dir per binary
  internal/            # non-exported packages (only consumed by this project)
  <domain>/            # exported library code (e.g. core/, sdk/, engine/)
  examples/<name>/     # runnable example programs (package main) inside the main module
  docs/                # design docs, ADRs, supplementary documentation
  testdata/            # golden files, fixtures, sample inputs
  taskfile.yml         # lowercase; the github-actions-align CI contract (`task ci`)
  .taskfiles/          # repo.yml, go.yml (included by taskfile.yml)
  README.md            # the §11.1 sections, in order
  .claude/CLAUDE.md    # (optional) agent-specific guidance, separate from README
  go.mod
  .goreleaser.yml      # if the project ships binaries
```

**Rules:**

- Library code lives in named domain packages (`core/`, `sdk/`, `engine/`), **not** a generic `pkg/`. Name the package after what it does.
- **A module that exports exactly one package puts it at the module root**, so the import path ends in the package name (`import "github.com/acme/widget"`, `package widget`) instead of stuttering (`github.com/acme/widget/widget`). This is Go's own "basic package" layout ([Organizing a Go module](https://go.dev/doc/modules/layout#basic-package)). Named domain packages start when the module exports a second package; helpers that are not part of the API still go in `internal/`.
- `internal/` is for code that has no business being imported by other projects. Default to `internal/` when unsure — it's easier to promote later than to demote.
- **Dependencies flow one way.** Once a module has layers, such as `internal/core` ← `internal/engine` ← `internal/cli` (core at the bottom, cli at the top), no package imports a layer above its own. Enforce it with depguard, one rule per layer: `files:` scoped to the layer's non-test files, denying the import paths of every layer above it. The depguard rules in `.golangci.yml` start with a commented example of two such rules (`layer-core`, `layer-engine`) to uncomment and fill in with your module path and layers. Go's standard library is layered the same way, as a declared order a test checks ([`go/build/deps_test.go`](https://github.com/golang/go/blob/go1.27.4/src/go/build/deps_test.go#L24-L38)), and [home-operations/flate](https://github.com/home-operations/flate/blob/21664c89cf894970dda586cedab32b47680fb4a8/.golangci.yml#L137-L166) enforces its layers with depguard rules of this shape.
- API usage is shown by testable `ExampleXxx` functions in the external `foo_test` package (§8.1). Larger runnable programs live in `examples/<name>/` as `package main` **inside the main module** — no nested `go.mod`, so no `replace` directive is ever needed (§3) and `go test ./...` builds them.
- Every project has a lowercase `taskfile.yml` (plus `.taskfiles/`) implementing the github-actions-align contract: `task ci` runs everything CI runs, and `build`, `test`, `lint` exist. CI invokes `task ci` — do not duplicate logic in CI scripts.

---

## 3. Modules & Packages

- **Module path**: use your organization's canonical path (e.g. `github.com/acme/project`). Standalone tools may use a shorter path, but must document why in their README.
- **No local `replace` directives** in committed `go.mod` files. Use `go.work` for multi-module development locally; never ship a `replace` directive pointing at a local path.
- **Package names** are short, lowercase, no underscores or camelCase. `infralib/core`, not `infraLib/Core`.
- **Go directive policy.** Pin the `go` directive to the lowest `1.N.0` your dependencies allow and raise it only when the code or a dependency needs a newer version. Version-gated linters key off it. After a toolchain bump, run `go fix` as the Go team's [`go fix` post](https://go.dev/blog/gofix) says: "start from a clean git state so that the change consists only of edits from go fix"; preview with `go fix -diff ./...`; run `go fix ./...` "more than once until it reaches a fixed point; twice is usually enough"; and if the project makes heavy use of files tagged for other platforms, run it again per `GOOS`/`GOARCH`, since each run "analyzes only a specific build configuration".
- **Packages namespace constants and types.** A constant `core.LifecycleStatus` is preferred over a free-floating `CoreLifecycleStatus`. Let the package name carry the prefix.

---

## 4. Types & Constants

### 4.1 Strong Typing Over Strings

Wrap string constants in named types so the compiler catches misuse.

```go
// Good
type Environment string

const (
    EnvDev  Environment = "dev"
    EnvProd Environment = "prod"
)

func Deploy(env Environment) error { ... }

// Bad
func Deploy(env string) error { ... }  // anyone can pass "porduction"
```

### 4.2 Iota Enums

Use `iota` with a named `int` type when values are opaque identifiers with no meaningful string representation at the declaration site. See [Appendix A](#appendix-a-iota-enum-reference) for the full reference implementation.

```go
type LifecycleStatus int

const (
    StatusUnknown LifecycleStatus = iota // zero value: unset is never a real state
    Active
    Destroying
    Abandoned
    Tainted
)

func (s LifecycleStatus) String() string { ... }                // always implement Stringer
func (s LifecycleStatus) MarshalText() ([]byte, error) { ... }  // and the text pair (enumtext)
func (s *LifecycleStatus) UnmarshalText(text []byte) error { ... }
```

**Rules for iota enums:**

- **The zero value is a meaningful default or an explicit `Unknown`.** A zero struct field must never silently read as a real state: `var e Entry` should not mean `Active`.
- Implement `fmt.Stringer` (enforced by tricorder `enumstringer` for sequential iota groups).
- Implement `encoding.TextMarshaler` and `encoding.TextUnmarshaler` (`MarshalText` / `UnmarshalText`), not `MarshalJSON` / `UnmarshalJSON`. One pair is used by `encoding/json` for values and map keys (so also by `sigs.k8s.io/yaml`, which goes through JSON), by both slog handlers, by `flag.TextVar` / `pflag.TextVar`, and by Viper through [§10.3](#103-viper-pattern-file--env)'s `TextUnmarshallerHookFunc`. Every encoding carries the name, never the int. Exported iota enums always implement both (enforced by tricorder `enumtext`). `MarshalText` rejects values outside the declared range, and `UnmarshalText` rejects unknown names; see [Appendix A](#appendix-a-iota-enum-reference).
- Adding the pair to an enum that is already serialized changes its wire format from the int to the name. Data stored as ints needs a migration, during which `UnmarshalText` may also accept the decimal form.
- Group related constants in a single `const ( ... )` block with the type declared on the first entry.
- Computed units are not sequential enums; write them without a bare `iota` line so `iotamixing` accepts them: `KB ByteSize = 1 << (10 * (iota + 1))`.

### 4.3 String Enums

Use a named `string` type (§4.1) when the underlying value is meaningful and stable (API identifiers, config keys, wire-format values). String enums marshal correctly by default in every encoding — do not add `MarshalJSON`, or `MarshalText` on its own. Add `UnmarshalText` only when decoding must reject unknown values; `MarshalText` may then join it to complete the pair.

**Rules for string enums:**

- Do **not** implement `MarshalJSON` or `UnmarshalJSON`, or `MarshalText` without `UnmarshalText` (enforced by tricorder `strenumcodec`). Validate with `UnmarshalText`, which `encoding/json`, Viper's `TextUnmarshallerHookFunc` ([§10.3](#103-viper-pattern-file--env)) and `flag.TextVar` all call. `MarshalText` is allowed only to complete that pair: the [`encoding`](https://pkg.go.dev/encoding) interfaces "come in pairs that produce and consume encoded data", and [`flag.TextVar`](https://pkg.go.dev/flag#TextVar)`(p encoding.TextUnmarshaler, name string, value encoding.TextMarshaler, usage string)` takes its default as a `TextMarshaler`.
- Group related constants in a single `const ( ... )` block, same as iota enums.

### 4.4 Errors

- **Wrap with context using `%w`**: `fmt.Errorf("load state from %s: %w", path, err)`. Wrapped errors must remain checkable via `errors.Is` / `errors.As`.
- **Sentinel errors are exported as `ErrFoo`** when callers need to branch on them: `var ErrNotFound = errors.New("store: not found")`.
- **Every error string identifies its origin** (Effective Go #errors: "naming the operation or package"). A wrap or a leaf message names the operation, as above, and a wrap never repeats the package. A sentinel, or another message that names no operation and can leave its package unwrapped, starts with `<pkg>: `. A message its own package wraps with the operation before returning it (Appendix D's builder errors), or that a binary reports itself at startup (§15.3's `validateSecrets`), needs no prefix. Exempt: shared contract sentinels in the `io.EOF` style, and a sentinel returned only inside a structured error that names the origin (`strconv.ErrSyntax` inside `*strconv.NumError`).
- **Validation errors are structured types** so they can be marshaled to JSON for agent consumers. See [Appendix B](#appendix-b-structured-errors) for the reference implementation.
- **Error messages are actionable**: state what failed, what was expected, and (when possible) what to do about it.
- **`%v` at a deliberate public boundary.** `%w` is the default. When an exported API must not leak its internal error chain, wrap with `%v` and mark it: `//nolint:errorlint // hide internal chain`.
- **Classify once, at the boundary.** Turn internal errors into an HTTP status, exit code, or condition in one `errors.Is`/`errors.As` switch at the edge, not throughout business logic.
- **Return errors, not in-band values.** Signal failure with an extra `error` or `ok` result, never a `-1`/`""` sentinel (tricorder `inband`). Where `-1` or `""` is a valid result, it stays, as Code Review Comments allows.
- **Never discard an error with `_`** (errcheck `check-blank`). For writes, join the close error: `defer func() { err = errors.Join(err, f.Close()) }()`. For read-only closes: `defer f.Close() //nolint:errcheck // read-only`.
- **Handle an error once**: either log it or return it, never both (tricorder `logandreturn`). "Never both" is this standard's absolute form of Google's "it’s usually better not to log it yourself" ([Logging errors](https://google.github.io/styleguide/go/best-practices#error-logging)) and Uber's "it should typically handle each error only once" ([Handle Errors Once](https://github.com/uber-go/guide/blob/master/style.md#handle-errors-once)).

```go
// Bad
return fmt.Errorf("invalid input")

// Good
return fmt.Errorf("validate cluster name %q: must match [a-z0-9-]{1,63}, got %d chars", name, len(name))
```

### 4.5 Panics and Recover

- **No `panic` in library code** except `Must*` functions, which exist for compile-time-known inputs (`regexp.MustCompile`) and are called at package initialization, in `main`, or in tests (tricorder `mustcall`). Return errors instead. (Enforced by tricorder `libpanic`; a function that recovers the panic itself is exempt, and so is `init()`, which gochecknoinits already reports, §5.4.) Google's best practices also allow panics for internal invariants and API misuse (`panic("unreachable")`); this standard does not exempt them automatically. Mark a genuine invariant with `//nolint:tricorder // libpanic: invariant <why>`. (Effective Go #panic agrees that "real library functions should avoid panic".)
- **No blanket `recover()`.** Recovering a panic leaves corrupted state and held locks behind. Two uses are allowed: converting an internal panic to an error inside one package (Effective Go's `regexp` pattern, never exposing the panic), and log-then-re-panic. In the first, the helper that panics is reported by `libpanic`, because the `recover` is in its caller; mark it `//nolint:tricorder // libpanic: recovered in <Caller>`.
- **Re-panic with the original value**: `pe, ok := e.(Error); if !ok { panic(e) }`, not an unchecked type assertion (forcetypeassert).
- **Go canon is split here.** Effective Go #recover shows a server recovering failed goroutines, and `net/http` recovers handler panics itself; Google's guide calls that recovery "a historical mistake". This standard deliberately does not recover (D20, D36).
  - For no recover: no corrupted state or held locks survive, and the crash restarts the process clean.
  - Against: one bad request kills the in-flight requests of everyone else.

---

## 5. Constructors & Builders

Three patterns are blessed. Pick based on the use case.

### 5.1 Functional Options (for Configurable Services)

Use when a struct has many optional fields and you want a minimal default constructor. See [Appendix C](#appendix-c-functional-options) for the full reference implementation.

```go
type Scheduler struct { ... }

type SchedulerOption func(*Scheduler)

func WithQueue(q *Queue) SchedulerOption {
    return func(s *Scheduler) { s.queue = q }
}

func NewScheduler(opts ...SchedulerOption) *Scheduler {
    s := &Scheduler{queue: NewQueue()}  // sane defaults
    for _, opt := range opts {
        opt(s)
    }
    return s
}
```

**Rules:**

- Every input that has a sane default is an option, so the call with no options (`NewScheduler()`) produces a working instance.
- **An input the service cannot work without, and has no sane default for, is a positional parameter before `opts`** — a credential, or the one resource the service wraps: `New(apiKey Secret, opts ...ClientOption) (*Client, error)`, not `New(WithAPIKey(k))`. Leaving it out is then a compile error, not a runtime failure on the first call (§1: compile-time over runtime); the standard library does the same (`slog.New(h Handler)`, `sql.Open(driverName, dataSourceName)`). Keep positional parameters to these few; the constructor still rejects an empty value at once (§15.3).
- Options are named `WithFoo`, never `SetFoo` (which implies post-construction mutation) (tricorder `optionstyle`).
- Options take values, not pointers to any non-struct type; a pointer to a struct (a shared dependency such as `*Queue` or `*sql.DB`) is fine (tricorder `optionstyle`).
- Every option takes a value — `WithFailFast(bool)`, not a presence-only `FailFast()` — so callers can pass a configured value straight through (tricorder `optionstyle`).

### 5.2 Fluent Builder (for Resource Graphs / Declarative Trees)

Use when constructing a tree-shaped value that reads naturally as a chain. See [Appendix D](#appendix-d-fluent-builder) for the reference implementation.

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

**Rules:**

- `New*` returns the builder; `Build()` returns the constructed value. Builders are one-shot — do not reuse a builder after `Build()`.
- **Sticky errors.** Chain methods never return an error. A method that gets invalid input records the first error in the builder, and `Build()` returns `(T, error)`, as §5.3's `Build(stack)` does. A builder whose chain cannot fail may return `T` alone (enforced by tricorder `buildererr`).
- Method chains end at the same indent level. If a chain exceeds ~6 calls, split into multiple statements.
- Defaults are applied at `New*` time; `Build()` only finalizes.

### 5.3 Composable Builders (for Tree-Shaped Configs with Progressive Disclosure)

Use when a config has independently-configurable sub-structures (subnet groups, node groups, pipeline stages) that compose into a parent. Sub-builders own their own concerns; the parent just assembles them. See [Appendix E](#appendix-e-composable-builder) for full examples.

```go
// Sub-builders: each concern is independently configured
system := eks.NodeGroup("system").
    InstanceType("m6i.large").
    InAZCount(2).
    MinSize(2).MaxSize(4).
    Tag("workload", "system")

app := eks.NodeGroup("app").
    InstanceType("m6i.xlarge").
    InAZCount(4).
    MinSize(4).MaxSize(20).
    Tag("workload", "application")

// Parent builder: composes sub-builders
_, err := eks.NewCluster("my-cluster").
    InRegion(regions.USWest2).
    WithVPC(vpcOut).
    WithNodeGroup(system).
    WithNodeGroup(app).
    WithAddon(eks.CoreDNS).
    Build(stack)
```

**Rules:**

1. **Smallest valid config first.** The simplest constructor call + one or two required methods must produce a working result. Every feature after that is opt-in.
2. **Sub-builders for tree nodes.** When a config has repeated or complex sub-structures, each gets its own constructor + fluent chain. The parent accepts the finished sub-builder via `With*` or `Add*`.
3. **Constructors encode domain constraints.** If a value is always the same, the constructor sets it — don't make the user pass it. (e.g., a `NonroutableGroup` constructor always sets the fixed CIDR; a `PublicGroup` constructor always sets IGW routing.)
4. **Explicit over magical.** `.InAZs("a", "b")` over auto-detection. Named constants over raw strings. If a reader can't tell what a line does without checking the implementation, it's too magical.
5. **Adding features doesn't change existing lines.** New capability = new line appended, not existing lines modified. This is what makes configs reviewable in PRs.

### 5.4 What to Avoid

- **No reflection-driven config injection** for public APIs. The compiler should know the field exists.
- **No global singletons** unless absolutely required (process-wide logging is the only blessed example). Pass dependencies explicitly (gochecknoglobals; Google Go Style Guide, [Global state](https://google.github.io/styleguide/go/best-practices#global-state)). Code Review Comments' Contexts section lists globals as a permitted place for application data; this standard does not, because package state makes tests order-dependent and hides a function's inputs.
- **No `init()` functions** (gochecknoinits, everywhere including `cmd/`). Validate configuration in `run()` at startup (§15.3), build a lookup table inside the function that uses it or with a `Must*` initializer (gochecknoglobals reports other package `var`s, error values, `regexp.MustCompile` and `//go:embed` aside; see "Fail fast on fixed inputs" below), and wire flags through Cobra. Effective Go treats `init` as normal for verifying program state; this standard does not, because `init` runs on import, inside tests, and hides failures. **The single exception** is a golangci-lint module plugin's registration, which golangci-lint only triggers by blank-importing the package: exactly one `init()` containing only `register.Plugin(...)`, with `//nolint:gochecknoinits // module plugins register only via package init`.
- **Make the zero value useful.** Design types so `var t T` is ready to use (like `sync.Mutex` or `bytes.Buffer`) or clearly invalid, never subtly wrong.
- **Fail fast on fixed inputs.** A constructor that can fail returns `(T, error)`, whatever its inputs. When the inputs are fixed at build time (constants, `//go:embed` data), also offer, or call, a `Must*` form at package initialization (a package-level `var`), in `main`, or in a test, so a bad input stops the program at startup and fails `go test` (tricorder `mustcall`; Google style: Must functions). A package-level `var` built this way needs no `//nolint:gochecknoglobals`: the baseline excludes a `Must*` initializer, which runs once at package initialization. Its inputs never read files there, since an importer's tests run in another working directory; embed them and parse them with `template.ParseFS` (tricorder `mustcall`). If validation is expensive, name it `Validate()` and let callers invoke it.

---

## 6. CLI Tools (Cobra)

All CLIs use [Cobra](https://github.com/spf13/cobra). Conventions:

- **Root command** lives in `cmd/<binary>/main.go`. Subcommand definitions live in sibling files (`plan.go`, `apply.go`).
- **Each subcommand is built by a `newXxxCmd()` function** returning `*cobra.Command`. No global `var cmd = ...` declarations (tricorder `cobravar`; this deliberately departs from cobra-cli's `var rootCmd` + `init()` scaffold, following Uber's avoid-mutable-globals and avoid-`init()` rules and kubectl, gh and docker practice).
- **Flag scope**: prefer per-command `cmd.Flags()` over `PersistentFlags()`. Only use persistent flags for truly global concerns (`--json`, `--verbose`, `--config`, `--log-format`) (tricorder `persistflag`).
- **Flag names**: long form is kebab-case (`--dry-run`), short form is single character only when the meaning is obvious (`-v` for verbose, `-h` for help) (tricorder `flagname`; cobra follows the getopt convention, per Google's best practices on complex CLIs, so Google's snake_case `flag` guidance does not apply).
- **Required flags** use `cmd.MarkFlagRequired("name")`. Don't manually validate "required" flags in `RunE`.
- **`RunE`, never `Run`.** Return errors (tricorder `cobrarune`).
- **Handlers write through the command:** `cmd.OutOrStdout()` / `cmd.ErrOrStderr()`, never `os.Stdout`/`os.Stderr`, so tests capture output with `SetOut`/`SetErr` (tricorder `cobraout`).
- **Handlers take their context from `cmd.Context()`**, never `context.Background()` (tricorder `cobractx`); `main` passes the root context with `ExecuteContext`.
- **`main.go` is wiring only**: parse config, build the logger, construct dependencies, run, translate the top-level error into an exit code. Business logic lives in `internal/`.
- **Subcommands are idempotent** (§1).

### 6.1 JSON Output Mode

Every command that produces structured output supports `--json`:

```go
if jsonOutput {
    enc := json.NewEncoder(cmd.OutOrStdout())
    enc.SetIndent("", "  ")
    return enc.Encode(result)
}
// human-readable output, also to cmd.OutOrStdout()
```

- JSON output is pretty-printed with two-space indent.
- JSON shapes are versioned implicitly via SemVer of the binary. Breaking changes to JSON output are breaking changes to the API.
- JSON output includes a top-level `message` field where helpful, so agents get both structured data and human-readable context.

### 6.2 Help Text

- `Short` is one line, sentence case, no trailing period. Shown in command lists.
- `Long` is a full paragraph, includes 1–2 example invocations.
- `Example` is a multiline block with realistic usage. Agents read this.

tricorder `cobrahelp` checks the `Short` form, and that every runnable command sets `Long` and `Example`. Both fields are optional in Cobra. The `Example` half follows community practice: clig.dev's "Lead with examples" ([help](https://clig.dev/#help)) and kubectl's "`Example` should contain usage examples covering the common cases" ([kubectl conventions](https://github.com/kubernetes/community/blob/master/contributors/devel/sig-cli/kubectl-conventions.md#documentation-conventions)). The `Long` half is this standard's own rule: agents read the help.

```go
&cobra.Command{
    Use:   "apply",
    Short: "Apply a plan to reach the desired state",
    Long:  "Apply executes the plan produced by `infra plan`...",
    Example: "  infra apply --json\n  infra apply --plan-file=plan.json",
}
```

### 6.3 Errors and Exit Codes

- The root command sets `SilenceUsage: true`: a runtime error is not a usage error (tricorder `cobraout`).
- With `--json`, also set `SilenceErrors: true` and have `main` print the error exactly once, as JSON, so agents get one machine-readable failure.
- `main` maps the returned error to the process exit code with one `errors.Is`/`errors.As` switch (§4.4): 0 success, 1 failure, 2 usage error; further codes are allowed when documented in the command's help (tricorder `mainexit`).

---

## 7. Logging

**Standardize on `log/slog`** (Go 1.21+) for structured logging. Do not introduce zerolog or logrus to new projects.

For high-throughput services where allocation-free logging is a measured requirement, `go.uber.org/zap` is permitted. Document the benchmark justification in the project README or an ADR. When zap is used, use `zapslog.NewHandler` to bridge it behind the `slog.Handler` interface so library code remains slog-native.

- Loggers are passed explicitly via constructor options or context. No package-level loggers in library code.
- CLI binaries set the default logger in `main()` based on flags (`--verbose`, `--log-format=json|text`).
- Log levels: `Debug` for tracing, `Info` for milestones, `Warn` for recoverable issues, `Error` for failures. **Library code does not log at `Info` or above** — return errors and let the caller decide.
- **Library code** is code another module can import. A package in an `internal/` directory of a module that builds a binary is application code: it may log at `Info` and above, through the injected logger. tricorder's `libloglevel` treats every package outside `main` and `cmd/` as library code unless the repo sets the plugin setting `application: true`, which makes `internal/` application code.

**Migration:** Existing projects that do not yet use `slog` should adopt it incrementally. Start with new packages and CLI entry points. Existing logging can be wrapped behind an `slog.Handler` adapter rather than rewritten in one pass.

---

## 8. Testing

Test-driven design is **mandatory**. The cycle is: write the test, watch it fail, write the code, watch it pass, refactor.

**You do not write tests to conform to existing code. You write code that conforms to tests.** When this rule feels inconvenient, it is doing its job.

### 8.1 Conventions

- Test files live next to the code: `foo.go` and `foo_test.go` in the same package. **Exception:** `ExampleXxx` functions go in the external `foo_test` package with an `// Output:` comment (testableexamples), because they prove the public API and render with the package qualifier on pkg.go.dev.
- Run tests with the race detector: `go test -race ./...` (§9.3 explains the cgo exception).
- Integration tests use the `_integration_test.go` suffix and a `//go:build integration` tag. Run with `go test -tags integration ./...`; a repo with integration tests adds a `test-integration` task to `.taskfiles/go.yml` that runs exactly that (tricorder `integtag`).
- Use **table-driven tests** for any function with more than one input/output case. See [Appendix F](#appendix-f-table-driven-tests) for the reference implementation.
- In a loop that is not a `t.Run` subtest, report with `t.Error` and `continue`; `t.Fatal` is for setup (tricorder `fatalloop`).
- Tests fail with `t.Fatal` / `t.FailNow`, never `panic` (tricorder `testpanic`).
- Use `t.TempDir()` for filesystem fixtures. Never write to the repo working directory from tests (tricorder `testrelpath` flags writes to literal relative paths; `testdata/` is exempt for golden updates).
- Golden files live in `testdata/` and are updated via a `-update` flag on the test binary.

### 8.2 Assertion Library

`github.com/stretchr/testify` is permitted but not required. Within a single package, be consistent. Do not mix testify and stdlib assertions in the same test file (tricorder `testifymix`). Never use a parent test's `assert.New(t)` / `require.New(t)` inside a `t.Run` closure: failures are reported against the parent, or stop the parent, instead of the subtest (tricorder `assertreuse`).

Assert on the value, not on a bool built from it, so the failure shows what the code produced: `Equal`/`Contains` over `True(a == b)`. With `matryer/is`, `is.True` is for a named bool only (tricorder `boolassert`).

### 8.3 Examples Are Tested

Every example is compiled by CI: `ExampleXxx` functions run with `go test`, and `examples/<name>/` programs live inside the main module, so `go build ./...` and `task ci` cover them (the lint baseline does not exclude `examples/`).

A broken example is a broken release.

### 8.4 Test Doubles

Test through the real implementation first: real types, in-memory backends, `httptest`. When a double is needed, prefer a hand-written fake against an interface the consumer defines (§12) over a mock-generation library: it is easier to read, debug and maintain than generated expectations. A fake shared across packages lives in a `<pkg>test` package, never exported from production code (tricorder `testdouble`; Google best practices: test doubles).

If a mock library is needed for complex interaction verification, standardize on one per project. Do not mix mock libraries in the same codebase.

Integration tests (tagged `//go:build integration`) hit real services. Unit tests use fakes or in-memory implementations. Do not mock the database in integration tests.

### 8.5 Linting

**`golangci-lint` with the tricorder plugin** is the standard linter for all projects. Every project includes `.golangci.yml` (copied from tricorder's `config/golangci.yml`, a superset of the github-actions-align fleet floor) and `.custom-gcl.yml` (copied from `docs/examples/custom-gcl.yml`).

- `golangci-lint custom` builds `bin/custom-gcl`, golangci-lint with the tricorder analyzers. The stock binary cannot load this config (`plugin "tricorder" not found`); point editors at `bin/custom-gcl` too.
- `task lint` builds the binary when its inputs change and runs `bin/custom-gcl run`. CI fails on lint violations.
- Disable linters intentionally, with a comment, not by omitting them. A tricorder rule can be switched off per repo with `disable: [<rule>]` in its settings.
- No `//nolint` without a specific linter and a justifying comment (nolintlint). Tricorder rules are suppressed only as `//nolint:tricorder // <rule>: <why>`; `//nolint:<rule>` does not work.
- **`tricorder module`** is tricorder's second command, for rules that need the whole module (an exported interface with one implementation, an interface only its own package uses, an import path renamed differently across packages, a generic instantiated with one type-argument list only, mixed mock libraries, an interface declared beside its implementations, a package under a generic `pkg/` directory, a released binary's main package outside `cmd/<binary>/main.go`, an example under `examples/` that is not `package main` in the main module with a `README.md`, a package whose importers declare variables with its name). A golangci-lint plugin sees one package at a time, so these cannot run in `bin/custom-gcl`. Run it from the module root with the same tags as `run.build-tags`; it exits 0 with no findings, 1 with findings or a failure, and 2 on a usage error. tricorder's own `lint` task runs it after `bin/custom-gcl run`; wiring it into the fleet's taskfile is fleet integration's work.
- Suppress a `tricorder-module` finding only as `//tricorder:ignore <rule> // <why>`, trailing on the reported line or alone on the line above it; the reason is required, and `//nolint` does not reach this command. gofmt moves a directive that follows doc text onto its own paragraph, with a `//` line between, so write it that way:

```go
// Reader reads rows.
//
//tricorder:ignore singleimpl // the other implementation lives in another module
type Reader interface{ Read() Row }
```

**`dupl` ignores identifiers, so for twin files, the suppression scope is the file.** It compares token shape: two files that implement the same API for different nouns are reported over their whole length, and a shared helper does not narrow the report while the public types stay separate per noun.

**Twins by design.** Suppress `dupl` once per twin, alone on the line before `package`, with a reason that names the twin file and its guard test. The guard is a twin-lock test that fails when the files drift: it swaps the nouns and their a/an article, lets gofmt redo the alignment, and compares. Shape that matches only by coincidence (different endpoints) gets a reason that says so, `by coincidence`, and no guard. tricorder `nolintdupl` reports a `//nolint:dupl` anywhere else, or one whose reason names neither another `.go` file of the package nor `by coincidence`. The twin-lock test is copied, not imported (compiled in tricorder's `docs/standards/snippets/twin`):

```go
// denylist.go

//nolint:dupl // twin of allowlist.go by design (same API, other noun); TestDenylistAllowlistStayInStep keeps them in step
package twin

// allowlist.go

//nolint:dupl // twin of denylist.go by design (same API, other noun); TestDenylistAllowlistStayInStep keeps them in step
package twin
```

```go
// nouns turns denylist.go into allowlist.go: each noun, and its article.
var nouns = strings.NewReplacer(" a denylist", " an allowlist", "Denylist", "Allowlist", "denylist", "allowlist")

// TestDenylistAllowlistStayInStep fails when denylist.go and allowlist.go
// differ in more than their noun, so a change to one is made to both.
func TestDenylistAllowlistStayInStep(t *testing.T) {
	if diff := twinDiff(t, "denylist.go", "allowlist.go", nouns); diff != "" {
		t.Errorf("denylist.go and allowlist.go differ in more than their noun; make the change to both: %s", diff)
	}
}

// twinDiff returns the first line at which file a, with r applied and
// gofmt redoing the alignment, differs from file b, or "". The text up to
// each file's package clause, its own //nolint:dupl reason, is skipped.
func twinDiff(t *testing.T, a, b string, r *strings.Replacer) string {
	t.Helper()
	body := func(name string, r *strings.Replacer) []string {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		_, rest, _ := strings.Cut(string(data), "\npackage ")
		out, err := format.Source([]byte("package " + r.Replace(rest)))
		if err != nil {
			t.Fatalf("gofmt %s: %v", name, err)
		}
		return strings.Split(string(out), "\n")
	}
	got, want := body(a, r), body(b, strings.NewReplacer())
	line := func(lines []string, i int) string {
		if i < len(lines) {
			return lines[i]
		}
		return "the end of the file"
	}
	for i := range max(len(got), len(want)) {
		if line(got, i) != line(want, i) {
			return fmt.Sprintf("%s has %q where %s has %q", a, line(got, i), b, line(want, i))
		}
	}
	return ""
}
```

---

### 8.6 Leak Detection and Fuzzing

- **Goroutine leaks.** In packages that start goroutines, tests that exercise them end with `defer goleak.VerifyNone(t)`, or the package's `TestMain` calls `goleak.VerifyTestMain(m)` (`go.uber.org/goleak`). A leak is a failing test, not a warning. Not statically checkable (goleak often lives in an external `_test` package), so reviewers check it.
- **Timers, deadlines and goroutines.** Test them inside `synctest.Test(t, func(t *testing.T) { … })` (`testing/synctest`, Go 1.25). Inside the bubble, time is fake and moves only when every goroutine in it is blocked, and `synctest.Wait()` waits for them to settle, so the test needs no `time.Sleep` and does not flake.
- **Fuzzing.** Parsers, decoders, and anything that reads untrusted bytes get a `FuzzXxx(f *testing.F)` seeded from the table-test inputs. Run `go test -fuzz=FuzzXxx -fuzztime=30s` locally before merging; keep `testdata/fuzz/` committed so CI replays the corpus as regular tests.
- **Snapshots** of large structured output (rendered templates, generated manifests) are golden files per §8.1: compared from `testdata/`, regenerated only with the explicit `-update` flag, never silently in CI.

### 8.7 Benchmark Regressions

- **A PR that changes code a benchmark measures shows `benchstat` output, base against branch, in its description**, as the Go project asks of changes that affect performance ([Contribution Guide](https://go.dev/doc/contribute#main_content)). A repo with benchmarks adds the `go:bench` and `go:bench:compare` tasks to its `.taskfiles/go.yml`, copied from tricorder's; `task go:bench:compare` produces it: it runs the benchmarks of `BASE` (default: the commit where the branch left `origin/main`, `git merge-base origin/main HEAD`) and of the working tree in turn, `COUNT` times each (default 10, the least [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat)'s docs advise), then compares the two with `benchstat`. Alternating the sides spreads the machine's noise over both, as benchstat's docs advise; run it on an otherwise idle machine. `task go:bench` runs every benchmark once.
- **Only a change benchstat marks significant counts.** `~` means it found none at its default α of 0.05. The pasted comparison uses at least 10 runs a side (benchstat's docs: "at least 10, ideally 20") and is never rerun to change its result, in either direction: benchstat's docs call that the multiple-testing error. Even with no real change, about one comparison in twenty shows as significant.
- **A significant allocs/op increase on any benchmark, or a sec/op slowdown over 5% on a hot path, needs a written justification with the numbers, which the reviewer accepts explicitly** (home-operations/flate, [AGENTS.md](https://github.com/home-operations/flate/blob/21664c89cf894970dda586cedab32b47680fb4a8/AGENTS.md#L155-L160)). A hot path is any code an existing benchmark measures. When allocs/op goes from 0 to more, benchstat prints `?` instead of a percentage; that is a rise too.
- **When the PR also changes what a benchmark runs on** (its fixture or input, or the set of things it runs), the two sides do different work, so the delta is not a regression: the PR says so instead of arguing the numbers.
- **A green comparison clears only what the benchmark can see.** A benchmark that times a whole pipeline can hide one stage of it slowing down, so its doc comment says what it covers and what it misses; tricorder's `BenchmarkAll` is an example.
- Neither task is in `task ci`: benchmarks need a quiet machine and minutes of runtime, and shared CI runners are noisy.

## 9. Build & Release

### 9.1 Versioning

- **SemVer** for all git tags: `v1.2.3`. No `v` prefix variations, no date-based tags.
- Pre-releases use `-rc.N` / `-beta.N` suffixes: `v1.2.0-rc.1`.
- A tag is a release. Once pushed, never re-tag.

### 9.2 Version Injection

Every binary embeds version info via `-ldflags`. See [Appendix G](#appendix-g-version-injection-taskfile) for the reference taskfile.

```yaml
vars:
  VERSION: {sh: git describe --tags --always --dirty}
  COMMIT: {sh: git rev-parse --short HEAD}
  DATE: {sh: date -u +%Y-%m-%dT%H:%M:%SZ}
  LDFLAGS: -X main.version={{.VERSION}} -X main.commit={{.COMMIT}} -X main.date={{.DATE}}
```

`main.go` declares:

```go
var (
    version = "dev"
    commit  = "unknown"
    date    = "unknown"
)
```

tricorder `versionvars` checks that every `package main` declares all three; programs under `examples/`, `tools/`, `hack/` and `internal/` are exempt. A binary built without `-ldflags` (`go install module@vX`, or a plain `go build`, which stamps the VCS tag since Go 1.24) falls back to its build info:

```go
// buildVersion returns the -ldflags version, or the module version from the build info.
func buildVersion() string {
    if version != "dev" {
        return version
    }
    if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "(devel)" {
        return info.Main.Version
    }
    return version
}
```

The build info's `vcs.revision` and `vcs.time` settings carry the commit and date in the same way.

Every binary exposes a `version` subcommand that prints these in both text and `--json` form.

### 9.3 CGO

**`CGO_ENABLED=0` by default.** Use pure-Go alternatives:

- SQLite → `modernc.org/sqlite` (not `mattn/go-sqlite3`)
- Crypto → stdlib `crypto/*` first
- DNS → stdlib resolver

CGO is permitted only when there is no pure-Go alternative for a hard requirement. Adding CGO requires explicit justification in a commit message or ADR.

**Exception: the race detector.** `go test -race` requires cgo on linux (`go: -race requires cgo`). Race-enabled test runs set `CGO_ENABLED=1`; built and released binaries stay `CGO_ENABLED=0`.

**Containers:** services set `GOMEMLIMIT` to 90% of the container memory limit so the GC reclaims before the cgroup OOM-kills the process; the [GC guide](https://go.dev/doc/gc-guide#Suggested_uses) advises "5-10% of headroom". Derive it in `run()` with `memlimit.Set` from `github.com/KimMachineGun/automemlimit` (90% of the cgroup limit by default) and return its error, except `memlimit.ErrCgroupsNotSupported` and `memlimit.ErrNoCgroup`, which mean no container limit applies. Not its blank import, which does the same work in a dependency's `init()` (§5.4). An explicit `GOMEMLIMIT` in the deployment wins: `Set` skips when it is set. `AUTOMEMLIMIT` also overrides it from the deployment: a ratio in (0.0, 1.0] replaces the 90%, and `off` skips `Set`. CLIs set no limit: the guide says "Don't use the memory limit" for "a CLI tool". `GOMAXPROCS` needs nothing: it respects cgroup CPU limits since Go 1.25.

### 9.4 Cross-Compilation

All binaries must cross-compile to at least `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64` without code changes. If a feature breaks cross-compilation, gate it with build tags.

### 9.5 Supply Chain

How CI pins what it runs and proves what it ships. These rules are language-neutral and may move to a fleet CI standard (follow-up #95).

- **Pin every action to a commit SHA.** Every `uses:` of an action or of another repository's reusable workflow names a full-length commit SHA with a `# vX.Y.Z` comment: `uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1`. Local `./` refs are exempt. Why: "a tag can be moved or deleted if a bad actor gains access to the repository storing the action" ([GitHub, secure use](https://docs.github.com/en/actions/reference/security/secure-use#using-third-party-actions)). Renovate's [`helpers:pinGitHubActionDigestsToSemver`](https://docs.renovatebot.com/presets-helpers/) preset keeps the SHA and the comment current, and pins an action added by tag. GitHub's secure-use page also says its [workflow lockfile](https://docs.github.com/en/actions/concepts/security/workflow-dependency-lockfiles) (`actions.lock`) supersedes SHA pins, and lockfiles are [generally available](https://github.blog/changelog/2026-10-28-github-actions-workflow-lockfiles-are-generally-available/) since 2026-10-28. SHA pins stay the rule because Renovate's `actions.lock` support is ["flagged as experimental"](https://docs.renovatebot.com/modules/manager/github-actions/); the lockfile becomes the rule once that support leaves experimental (follow-up #94).
- **Pin base images by digest, keeping the tag.** Every `FROM` image, and the Dockerfile's `# syntax=` frontend, names its tag and its manifest-list digest: `FROM golang:1.27@sha256:<digest> AS builder`. Why: a tag moves (`golang:1.27` follows every 1.27.x patch, a distroless tag every rebuild), so the same commit can build a different image tomorrow, with provenance that records inputs nobody can fetch again. OpenSSF Scorecard's Pinned-Dependencies check asks Dockerfiles used in building and releasing to "pin dependencies by hash", and adds: "If you are using a manifest list to support builds across multiple architectures, you can pin to the manifest list hash" ([Scorecard checks](https://github.com/ossf/scorecard/blob/315fcf486ec33d15721263037cf7d5394251e386/docs/checks.md#pinned-dependencies)). Pin the index (`skopeo inspect --raw docker://<image>:<tag>` shows its platforms), not one platform's manifest, so one line serves every platform the build targets. Renovate keeps the digests current: it raises a digest update for any image already pinned, and a `packageRules` entry with `matchManagers: ["dockerfile"]` and [`pinDigests: true`](https://docs.renovatebot.com/configuration-options/#pindigests) pins an image added by tag. Set `minimumReleaseAgeBehaviour: "timestamp-optional"` in that entry: gcr.io, an unversioned tag such as `nonroot`, and Docker Hub for an image with over 1,000 tags such as `golang` (it refuses anonymous paging past them) give no release timestamp, and under the default a digest update without one is "held indefinitely" ([Renovate, minimum release age](https://docs.renovatebot.com/key-concepts/minimum-release-age/)). Scope it to the Dockerfile rather than extending the `docker:pinDigests` preset, which would also pin a Helm chart's values image (the helm-values manager) whose empty tag the chart fills in. The updates are `deps` (§9.6).
- **Audit workflows with zizmor.** `task ci` runs [zizmor](https://docs.zizmor.sh/audits/) on `.github/` after actionlint. It finds template injection, excessive permissions and persisted credentials, and its `unpinned-uses` audit enforces the rule above. Ignores live in `.github/zizmor.yml`, each with its reason.
- **No attestation manifests in the image index.** Set `provenance: false` and `sbom: false` on `docker/build-push-action`. Why: BuildKit stores them in the index as entries whose platform is `unknown/unknown` ([Docker, attestation storage](https://docs.docker.com/build/metadata/attestations/attestation-storage/)), and those entries break registry mirrors and pull-through caches that sync whole indexes (the fleet decision, authentik-operator `ci-build.yml`). The two rules below attach them as separate attestations instead.
- **An SBOM for every pushed image, per platform.** syft scans one platform of a multi-arch index, so resolve each platform manifest digest from the pushed index, generate an SBOM of each with syft (`anchore/sbom-action`, SPDX JSON), and attach it as a signed attestation to that platform manifest digest with `actions/attest` (`sbom-path`, `push-to-registry: true`), as BuildKit attaches its SBOMs to each platform manifest too ([Docker, attestation storage](https://docs.docker.com/build/metadata/attestations/attestation-storage/)). Why: it lists what the image contains, so a new vulnerability can be matched against an image without pulling it.
- **SLSA build provenance for every pushed image,** on the index digest, from `actions/attest` with `push-to-registry: true`. Why: [provenance](https://slsa.dev/spec/v1.0/provenance) records the workflow, commit and run that built the digest. Use `actions/attest`, not `actions/attest-build-provenance`: as of v4 the latter "is simply a wrapper" and "new implementations should use `actions/attest`" (its README). `actions/attest`, for the SBOM and for provenance, needs `id-token: write` and `attestations: write`, and `packages: write` to push the attestation to the registry.
- **A keyless cosign signature on the index digest:** `cosign sign --yes <image>@<digest>`. Why: the short-lived certificate binds the signature to the workflow's OIDC identity, so there is no key to store or rotate ([Sigstore, keyless signing](https://docs.sigstore.dev/cosign/signing/overview/)). Sign the digest, never a tag: a tag can move. cosign needs `id-token: write`, and `packages: write` to push the signature to the registry. A caller of a reusable workflow must grant every permission the called job uses.
- **How to verify** that main's run of the build workflow built and signed an image: provenance and the signature on the index digest, an SBOM on a platform manifest digest. Pin the repository, the workflow and main's ref: `gh attestation verify --help` says a reusable workflow needs `--signer-workflow` or `--signer-repo`, and a branch build is signed by the same workflow. The certificate and the provenance name that run's ref and commit, so for a rebuild dispatched from main, such as `release-republish`'s, they name main's head commit rather than the tag's. The `cosign verify` below needs cosign 2.6.3 or newer (v3 included); older releases find no signature (on 2.6.0–2.6.2, `--new-bundle-format` works around it).

```sh
gh attestation verify oci://<image>@<digest> --repo <owner>/<repo> \
  --signer-workflow <owner>/<repo>/.github/workflows/<workflow> --source-ref refs/heads/main
gh attestation verify oci://<image>@<platform digest> --repo <owner>/<repo> \
  --signer-workflow <owner>/<repo>/.github/workflows/<workflow> --source-ref refs/heads/main \
  --predicate-type https://spdx.dev/Document/v2.3
cosign verify <image>@<digest> \
  --certificate-identity-regexp '^https://github\.com/<owner>/<repo>/\.github/workflows/<workflow>@refs/heads/main$' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

### 9.6 Commit Messages

- **Every commit subject is `type(scope): subject`.** Subjects follow [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/#specification) with a **required** scope. This is jacaudi's rule on top of the spec, where the scope is optional: "A scope MAY be provided after a type" (item 4). Every subject the rule accepts is still a valid Conventional Commit.
- **The scope names the section of the codebase** the change touches: `fix(rules): …`, `ci(commits): …`. A blank scope, `deps( ): …`, is no scope.
- **`build` is decided by output, not by which file changed.** `build` and `ci` classify changes to the build and release machinery; a change to the product's code or documentation keeps its own type (`feat`, `fix`, `perf`, `refactor`, `docs`, `test`), including documentation the artifacts embed, such as the skills' references in the image, even though it alters the artifact's bytes. Read literally, "an artifact's contents" below would make every code change `build` (8f7ca51 `refactor(testident)` moved go test's test-name rule into a shared package) and every standards edit `build` (the references are embedded); Angular's `docs` ("Documentation only changes") and `refactor` ("A code change that neither fixes a bug nor adds a feature") rows cover them (lines 49 and 53 of the guidelines linked below). A changelog is "a file which contains a curated, chronologically ordered list of notable changes for each version of a project" ([Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/)), and a release whose outputs are identical has nothing notable in it. `feat`, `fix` and `perf` describe the product and come first: adding an artifact users install or run is `feat` (the Helm chart, #43), and an image bug is `fix(image)` (#55). `build(<scope>)` is any other change to what users get: an artifact's contents; its signatures, SBOMs or provenance; or where and under which tags it is published. The model case is #102, which would have been `build(supply-chain)`: images are now signed, with an SBOM and SLSA provenance. It is shown in the release notes under "Build and Release", and a build-only change opens a release PR for a patch bump, 0.8.4 to 0.8.5 (release-please 17.6.0 `versioning-strategies/default.js:64,76-84`). `ci(<scope>)` is a change to the build machinery that leaves those outputs the same: a stricter Dockerfile check (#81's `# check=error=true` is `ci` under this test; its `build(docker)` subject on main stays as history), a `.dockerignore` line that drops nothing shipped, a task the publish job calls when its output does not change; plus test and lint jobs, lint settings for this repo's own checks, the commit check, this repo's Renovate config (which writes the `deps` and `ci` types) and release-PR mechanics (title pattern, changelog config). It is hidden. `config/golangci.yml` ships to consumers, the baseline they copy, so a change to it, comments included, is `feat(config)` or `fix(config)` (`perf` if it applies), whatever else the commit does: #103, which added a commented two-rule layering example to its depguard section, should have been `feat(config)`. Split a change that fits more than one type into separate PRs whenever possible: the [Conventional Commits FAQ](https://www.conventionalcommits.org/en/v1.0.0/#what-do-i-do-if-the-commit-conforms-to-more-than-one-of-the-commit-types) says "Go back and make multiple commits whenever possible". A commit that still mixes types takes the one the release notes show, the first of `feat`, `fix`, `perf`, `build`, `refactor`: a `docs` change that also refactors code is `refactor` (#58, typed `docs(mcp)`, dropped a no-op timer stop in `serve.go` and is `refactor(mcp)`), and a change that touches what users get is `build`.
- **The `build`/`ci` rule is jacaudi's (issue #111), adapted from [Angular's commit-message guidelines](https://github.com/angular/angular/blob/7f3f3d7da1ed9f978fef5ac39f78dea292832b4c/contributing-docs/commit-message-guidelines.md),** as the scope rule is jacaudi's on top of Conventional Commits. Angular, the convention Conventional Commits 1.0.0 cites for types beyond `feat` and `fix`, defines build as "Changes that affect the build system or external dependencies (example scopes: gulp, broccoli, npm)" and ci as "Changes to our CI configuration files and scripts (examples: GitHub Actions)" (lines 47–48). The rule departs from it three ways: dependency bumps are `deps` (this repo's Renovate config), not `build`; a workflow change that alters what users get (signing, SBOM, provenance) is `build`, not `ci`; build machinery that leaves the outputs the same is `ci`, not `build`. Not mechanically checked: the type is a judgement about what users get, which `scripts/commits` does not try to make. The body is not free-form, though Conventional Commits allows that: release-please reads a body line that parses as a commit header as its own changelog entry, and an entry of a shown type can open a release. The commit check therefore fails, on branches and on main's squash message, a body line that parses as a header of a shown type (`build`, `deps`, `feat`, `fix`, `perf`, `refactor`, `revert`), or of any type when it carries a `BREAKING CHANGE` or `Release-As` note, and any message that does not parse.
- **It holds for every subject:** the PR title, the squash subject on main, every branch commit, and bot commits. Renovate writes `deps(<manager>): …` (`semanticCommitScope: "{{{manager}}}"` with an empty `commitMessagePrefix`), except that updates from the custom regex manager read `deps(<datasource>): …`, such as `deps(github-releases): …` (a `matchManagers: ["custom.regex"]` package rule sets `semanticCommitScope: "{{{datasource}}}"`); release-please titles its PR, and so its commit, `chore(release): release <version>` (`pull-request-title-pattern`). An update only CI uses reads `ci(<manager or datasource>): …`, hidden, and one the image or chart uses stays `deps`, decided by output as `build` is: Go modules, the Go toolchain, base images, the chart's dependencies, the actions and pins that build or publish the image and chart, and the golangci-lint pin, which the example workflow consumers copy follows. Renovate types a group by the highest of `chore`, `ci`, `build`, `fix`, `feat` among its updates, and `deps` is not one of them (Renovate `lib/workers/repository/updates/generate.ts`), so the publish-path actions are `deps` in a group of their own and the go-toolchain group is `deps` as a whole (tricorder #122).
- **Enforcement:** tricorder's `scripts/commits` check, whose tests run in `task ci`. CI's `commits` job runs it on every push: on a branch it fails a commit whose subject has no scope, has no description after `: `, or is not conventional; on main it fails such a squash subject. Run `task repo:commits:check-message FILE=<file>` on the squash message before `gh pr merge`.
- **A revert is `revert(<scope>): <original description>`** naming the reverted commit in a `Refs: <sha>` footer or a `This reverts commit <sha>.` body line (not a footer: a footer token has no spaces, spec items 8-9). GitHub's Revert button and `git revert` write `Revert "<original subject>"`, which is not conventional and fails the check: reword it. The [Conventional Commits FAQ](https://www.conventionalcommits.org/en/v1.0.0/#how-does-conventional-commits-handle-revert-commits) says: "One recommendation is to use the `revert` type, and a footer that references the commit SHAs that are being reverted".
- **Update a branch that falls behind main by rebase** (`gh pr update-branch --rebase`, or Renovate's and release-please's own rebase), never with a merge commit, the release PR included: the check fails a `Merge branch …` subject, and `ci`, which needs `commits`, is the required check.

### 9.7 Container Images

A service image is a [multi-stage build](https://docs.docker.com/build/building/best-practices/#use-multi-stage-builds) that ships only the binary and runs it as a non-root user. This repository's `Dockerfile` follows it.

- **Build in the official `golang:<version>` image, not `-alpine`.** The golang official image's docs call the alpine variant "*not* officially supported by the Go project" ([docker-library, golang alpine variant](https://github.com/docker-library/docs/blob/master/golang/variant-alpine.md)). Build with `CGO_ENABLED=0` (§9.3).
- **Run on `gcr.io/distroless/static-debian13:nonroot`.** Name the Debian release: without it, distroless "will change in the future to a newer version of Debian" ([distroless](https://github.com/GoogleContainerTools/distroless#base-operating-system)). Use `distroless/base-debian13` only when cgo needs libc (§9.3).
- **No `USER` line.** `:nonroot` already runs as the numeric user `65532`. `USER nonroot:nonroot` replaces it with a name, and the kubelet refuses a non-numeric user under `runAsNonRoot` because it "cannot verify user is non-root" ([`verifyRunAsNonRoot`](https://github.com/kubernetes/kubernetes/blob/master/pkg/kubelet/kuberuntime/security_context_others.go)).
- **Pin both `FROM` images by digest,** and let Renovate keep the digests current (§9.5).

---

## 10. Dependencies

- **Default to the standard library.** If you can do it with `net/http` and `encoding/json`, do.
- **Justify each new direct dependency** in the PR description: what does it provide that we can't do in 50 lines?
- **Run `go mod tidy`** before every commit that touches `go.mod`.
- **`task ci` runs `go mod verify`**, which checks that the module cache has not been modified since download, and, in a repo with `//go:generate` directives, a drift check: `go generate ./...`, then `git diff --exit-code` and a check for untracked files, so committed generated code matches its generator.
- **No vendored directories** in committed code. Use Go modules.
- **Pin major versions** in `go.mod`. Update intentionally via Renovate/Dependabot, not on a whim.

`golang.org/x/*` packages (`x/sync`, `x/text`, `x/crypto`, etc.) are treated as near-stdlib. They do not require the same justification bar as third-party dependencies, but should still be imported intentionally — not speculatively.

Subsections: [10.1 Allowed Libraries](#101-allowed-libraries), [10.2 Banned Libraries](#102-banned-libraries), [10.3 Viper Pattern](#103-viper-pattern-file--env), [10.4 Databases](#104-databases), [10.5 HTTP Decision Tree](#105-http-decision-tree).

### 10.1 Allowed Libraries

Status key (checked 2026-12-09 against the GitHub API and proxy.golang.org; a release date is the tagged commit's time from proxy.golang.org): **Active** = a release in the last 6 months. **Steady** = commits continue, releases are rare. **Slowing** = no release for 12+ months and few recent commits. **Maintenance** = the maintainers say so in the README. **Archived** = read-only on GitHub. **Superseded** = the stdlib or runtime now does it.

Use these before introducing alternatives.

| Library | What it does | Where | Latest release (checked 2026-12-09) | Status |
|---|---|---|---|---|
| `github.com/spf13/cobra` | CLI commands, flags, help | `cmd/` and tests | v1.10.2 · 2025-12-03 | Steady |
| `github.com/spf13/viper` | Config: file + env + defaults | `cmd/` and tests | v1.21.0 · 2025-09-08 | Slowing (last commit 2026-01-12) |
| `github.com/go-viper/mapstructure/v2` | Decode hooks for the Viper pattern | `cmd/` and tests | v2.5.0 · 2026-01-12 | Steady |
| `github.com/spf13/pflag` | POSIX flags (under cobra) | `cmd/`, `examples/` and tests | v1.1.0 · 2026-10-29 | Active |
| `log/slog` (stdlib) | Structured logging, the default | everywhere | Go release | Active |
| `go.uber.org/zap` | High-throughput logging; only with a benchmark (§7) | exception | v1.28.0 · 2026-04-28 | Active |
| `charm.land/log/v2` | Styled slog handler for CLIs | CLIs | v2.0.1 · 2026-09-03 | Active |
| `github.com/danielgtaylor/huma/v2` | HTTP services, OpenAPI 3.1 | services | v2.41.0 · 2026-11-17 | Active |
| `github.com/go-chi/chi/v5` | Router, only under Huma (`humachi`) | services | v5.5.0 · 2026-10-14 | Active |
| `net/http` (stdlib) | HTTP client; SDKs use nothing else | everywhere | Go release | Active |
| `github.com/bdpiprava/scalar-go` | API docs renderer outside Huma (community-maintained) | services | v0.13.0 · 2025-11-04 | Slowing (last push 2026-06-22) |
| `sigs.k8s.io/yaml` | YAML via JSON tags | everywhere | v1.6.0 · 2025-07-24 | Steady (Kubernetes SIG) |
| `go.yaml.in/yaml/v3` | YAML Node API, the maintained `gopkg.in/yaml.v3` fork | Node API only (positions, comments, key order, duplicate-key errors) | v3.0.6 · 2026-10-13 | Maintenance (stable, frozen API; security fixes only) |
| `go.yaml.in/yaml/v4` | YAML Node API, the fork's developed major | Node API only (positions, comments, key order, duplicate-key errors) | v4.0.0 · 2026-11-04 | Active |
| `modernc.org/sqlite` | SQLite in pure Go (no cgo) | everywhere | v1.64.0 · 2026-12-01 | Active |
| `k8s.io/client-go` | Kubernetes API client | operators | v0.37.3 · 2026-11-25 | Active |
| `github.com/stretchr/testify` | Test assertions (optional) | tests | v1.12.1 · 2026-08-17 | Active |
| `go.uber.org/goleak` | Goroutine leak checks (required where goroutines start, §8.6) | tests | v1.3.0 · 2023-10-24 | Steady (commits 2026-09) |
| `golang.org/x/sync` (errgroup) | Fallible fan-out (§13) | everywhere | v0.25.0 · 2026-10-15 | Active (Go team) |
| `golang.org/x/*` (others) | Near-stdlib; import on purpose | everywhere, except the Banned rows | e.g. x/crypto v0.60.0 · 2026-12-04 | Active (Go team) |
| `github.com/KimMachineGun/automemlimit` | Sets `GOMEMLIMIT` to 90% of the cgroup limit; `memlimit.Set` in `run()` (§9.3) | services, `cmd/` only | v1.0.2 · 2026-11-04 | Active |
| `go.opentelemetry.io/otel` | OpenTelemetry API: traces, metrics, logs (§14) | everywhere | v1.48.0 · 2026-12-03 | Active |
| `go.opentelemetry.io/otel/sdk`, `/sdk/metric`, `/sdk/log`, `/exporters/*` | OpenTelemetry SDK and exporters (§14) | `cmd/` only | v1.48.0 · 2026-12-03 (v0.x: Prometheus exporter v0.70.0, OTLP log exporters v0.24.0) | Active (v0.x exporters: unstable API) |
| `go.opentelemetry.io/contrib/bridges/otelslog` | slog handler that bridges to OTel Logs; v0.x, pin it (§14) | `cmd/` only | v0.21.1 · 2026-12-05 | Active (v0.x: unstable API) |
| `charm.land/bubbletea/v2`, `charm.land/bubbles/v2`, `charm.land/lipgloss/v2` | TUI framework, widgets, styling | TUIs | v2.2.0 / v2.2.2 / v2.1.1 · Nov 2026 | Active |
| `github.com/caarlos0/env/v11` | Env-tag struct config | `cmd/` and tests | v11.4.2 · 2026-11-02 | Active |
| golangci-lint + tricorder | Linting | dev tool | v2.15.0 · 2026-10-16 | Active |
| Task (`github.com/go-task/task/v3`) | Task runner (`taskfile.yml`) | dev tool | v3.55.0 · 2026-12-01 | Active |

### 10.2 Banned Libraries

depguard in `config/golangci.yml` denies these; a row marked planned is not in the config yet. The Status key is in [§10.1](#101-allowed-libraries). Every banned library names an approved replacement: a standard-library package, or a library with a §10.1 row. A pattern this standard specifies by section counts only where no library exists, and only for a row the test lists (today `go.uber.org/dig`). tricorder's `TestBannedRowsNameApprovedReplacement` enforces it.

| Library | What it does | Why banned / use instead | Latest release (checked 2026-11-28) | Status |
|---|---|---|---|---|
| `github.com/sirupsen/logrus` | Structured logging | `log/slog` (§7) | v1.10.2 · 2026-08-25 | Maintenance |
| `github.com/rs/zerolog` | Zero-alloc JSON logging | `log/slog` (§7) | v1.35.1 · 2026-04-20 | Active |
| `log` (stdlib) | Unstructured logging | `log/slog` (D37) | Go release | Active |
| `github.com/labstack/echo` | Web framework | `github.com/danielgtaylor/huma/v2` (§10.5) | v5.4.7 · 2026-11-20 | Active |
| `github.com/gin-gonic/gin` | Web framework | `github.com/danielgtaylor/huma/v2` (§10.5) | v1.12.0 · 2026-02-28 | Active |
| `github.com/gofiber/fiber` | fasthttp web framework, not `net/http` | `github.com/danielgtaylor/huma/v2` (§10.5) | v3.7.0 · 2026-11-09 | Active |
| `github.com/swaggo/*` | OpenAPI from comments | `github.com/danielgtaylor/huma/v2` generates OpenAPI | v2.0.0-rc6 · 2026-09-13 | Active (v2 still RC) |
| `github.com/mattn/go-sqlite3` | SQLite via cgo | `modernc.org/sqlite` (§9.3) | v1.14.53 · 2026-11-05 | Active |
| `gopkg.in/yaml` | YAML (`yaml.v2`, `yaml.v3`) | `sigs.k8s.io/yaml`; `go.yaml.in/yaml/v3` or `/v4` for the Node API | last commit 2025-04-01 | Archived |
| `go.yaml.in/yaml/v2` | YAML, the fork's old major | `sigs.k8s.io/yaml`; `go.yaml.in/yaml/v3` or `/v4` for the Node API | v2.4.5 · 2026-11-02 | Maintenance |
| `github.com/golang/mock` | Generated mocks | hand-written fakes and `net/http/httptest` (§8.4) | v1.6.0 · 2021-06-11 | Archived |
| `go.uber.org/mock` | Generated mocks (golang/mock fork) | hand-written fakes and `net/http/httptest` (§8.4) | v0.6.0 · 2025-08-18 | Active |
| `go.uber.org/dig` | Reflection DI container | manual constructor wiring (§16) | v1.19.0 · 2025-05-13 | Slowing |
| `go.uber.org/fx` | Application framework on dig | manual constructors (§16); `os/signal` and `golang.org/x/sync` errgroup run the lifecycle (§13) | v1.24.0 · 2025-05-13 | Steady |
| `github.com/samber/lo` | Lodash-style generics | stdlib `slices`/`maps` | v1.53.0 · 2026-03-02 | Active |
| `github.com/samber/mo` | Monads (Option, Result) | `(T, error)` returns with `errors` (Result); comma-ok `(T, bool)` (Option); `database/sql` `Null[T]` for nullable columns (§10.4) | v1.17.0 · 2026-06-02 | Active |
| `github.com/samber/ro` | Reactive streams | iterators (`iter`), channels | v0.4.1 · 2026-08-23 | Active |
| `github.com/samber/oops` | Rich errors | `fmt.Errorf` with `%w` | v1.23.2 · 2026-09-14 | Active |
| `github.com/pkg/errors` | Stack-trace error wrapping | `fmt.Errorf` `%w`, `errors.Is`/`As` | v0.9.1 · 2020-01-14 | Maintenance |
| `github.com/hashicorp/go-multierror` | Combine errors | `errors.Join` (its README agrees) | v1.1.1 · 2021-03-11 | Maintenance |
| `go.uber.org/multierr` | Combine errors | `errors.Join` | v1.11.0 · 2023-03-29 | Slowing (last commit 2024-04) |
| `go.uber.org/automaxprocs` | Sets GOMAXPROCS from the cgroup | the `runtime` package does it since Go 1.25 | v1.6.0 · 2024-09-23 | Superseded |
| `golang.org/x/crypto/sha3`, `golang.org/x/crypto/hkdf`, `golang.org/x/crypto/pbkdf2` | Crypto primitives | `crypto/sha3`, `crypto/hkdf`, `crypto/pbkdf2` (stdlib since Go 1.24) | x/crypto v0.59.0 | Superseded |
| `math/rand` (v1) | Pseudo-random numbers | `math/rand/v2` | Go release | Superseded (Go 1.22) |
| `reflect` | Runtime reflection | banned outside `cmd/` and tests (§5.4); Allowed there: `reflect`. Elsewhere, take typed values through constructors (§5.1) | Go release | Scope ban |
| `github.com/kelseyhightower/envconfig` | Env-tag struct config | banned outside `cmd/` and tests (§5.4); there use `github.com/caarlos0/env/v11` | v1.4.0 · 2019-05-24 | Slowing (dormant) |
| `github.com/caarlos0/env` | Env-tag struct config | banned outside `cmd/` and tests (§5.4); Allowed there: `github.com/caarlos0/env/v11` | v11.4.2 · 2026-11-03 | Active (scope ban) |
| `github.com/go-viper/mapstructure` | Map → struct decoding | banned outside `cmd/` and tests (§5.4); Allowed there: `github.com/go-viper/mapstructure/v2` | v2.5.0 · 2026-01-12 | Steady (scope ban) |
| `github.com/mitchellh/mapstructure` | Map → struct decoding | banned outside `cmd/` and tests; use the go-viper fork, `github.com/go-viper/mapstructure/v2` | last commit 2024-06 | Archived |
| `github.com/spf13/viper`, `github.com/spf13/cobra` | Config, CLI | banned outside `cmd/` and tests (§6); Allowed there: `github.com/spf13/viper`, `github.com/spf13/cobra` | see Allowed | Scope ban |
| `github.com/KimMachineGun/automemlimit` | Sets `GOMEMLIMIT` from the cgroup limit | banned outside `cmd/` and tests (§9.3); Allowed there: `github.com/KimMachineGun/automemlimit`, as `memlimit.Set` in `run()` | see Allowed | Scope ban |
| `go.opentelemetry.io/otel/sdk`, `go.opentelemetry.io/otel/exporters` | OpenTelemetry SDK and exporters | banned outside `cmd/` and tests (§14); Allowed there: `go.opentelemetry.io/otel/sdk` and its exporters. Libraries use the API, `go.opentelemetry.io/otel` | see Allowed | Scope ban |
| `flag`, `github.com/spf13/pflag` | Flags | banned outside `cmd/`, `examples/` and tests (GD#flags); Allowed there: `github.com/spf13/pflag` | see Allowed | Scope ban |
| `github.com/goccy/go-yaml` | YAML | one YAML library (H4): `sigs.k8s.io/yaml`; `go.yaml.in/yaml/v3` or `/v4` for the Node API | v1.19.2 · 2026-01-08 | Active |
| `github.com/cockroachdb/errors` | pkg/errors superset with Sentry | `fmt.Errorf` `%w` (H4) | v1.14.0 · 2026-06-18 | Active |

### 10.3 Viper Pattern (File + Env)

Use a viper instance in `cmd/`, created with `viper.NewWithOptions(viper.ExperimentalBindStruct())`, never the global `viper.*` functions (forbidigo), and pass the typed struct down:

```go
// ExperimentalBindStruct makes Unmarshal read every struct key from the environment, even
// one with no default; plain viper.New() silently drops env-only keys (verified, v1.21.0).
v := viper.NewWithOptions(viper.ExperimentalBindStruct())
v.SetEnvPrefix("APP")
v.SetEnvKeyReplacer(strings.NewReplacer(".", "_")) // APP_DB_HOST overrides db.host
v.AutomaticEnv()
v.SetDefault("port", 8080) // defaults only for keys that have one
v.SetConfigName("config")
v.AddConfigPath(".")
if err := v.ReadInConfig(); err != nil {
    if _, notFound := errors.AsType[viper.ConfigFileNotFoundError](err); !notFound {
        return nil, fmt.Errorf("read config: %w", err)
    }
}
var cfg Config // mapstructure tags on every field (musttag)
// TextUnmarshallerHookFunc decodes typed values such as slog.Level from strings like "info";
// without it Unmarshal fails on them. mapstructure is github.com/go-viper/mapstructure/v2.
hook := viper.DecodeHook(mapstructure.ComposeDecodeHookFunc(
    mapstructure.TextUnmarshallerHookFunc(),
    mapstructure.StringToTimeDurationHookFunc(),
    mapstructure.StringToSliceHookFunc(","), // DecodeHook replaces Viper's defaults; keep APP_HOSTS=a,b → [a b]
))
if err := v.Unmarshal(&cfg, hook); err != nil {
    return nil, fmt.Errorf("decode config: %w", err)
}
// Unmarshal has read the environment; drop the secret from it now (§15.3).
if err := os.Unsetenv("APP_API_TOKEN"); err != nil {
    return nil, fmt.Errorf("unset APP_API_TOKEN: %w", err)
}
return &cfg, cfg.Validate() // report every problem at once with errors.Join (§15.3)
```

`ExperimentalBindStruct` is marked experimental upstream (introduced in v1.18, a runtime option since v1.20). If a release renames or removes it, the build fails loudly; the `viper_bind_struct` build tag enables the same behaviour. Keep one config test that sets an env-only nested key (no default, no config file) and asserts it decodes, so a change in behaviour also fails loudly.

Precedence is flags, then environment, then the config file, then defaults.

### 10.4 Databases

The linters enforce the first four rules; the reasons are here.

- **Parameterized queries only** (gosec G201/G202): `tx.ExecContext(ctx, "UPDATE users SET name = $1 WHERE id = $2", name, id)`. A query built with `fmt.Sprintf` or `+` is SQL injection.
- **`*Context` calls** (noctx): `QueryContext`, `ExecContext`, `BeginTx`, so a cancelled request stops its query.
- **Close rows and check `rows.Err()`** (sqlclosecheck, rowserrcheck; RULES SR-1). Open rows hold their connection, and a `rows.Next` loop that ends early hides its error until `rows.Err()`.
- **`errors.Is(err, sql.ErrNoRows)`** (errorlint), never `==`, so a wrapped "not found" still matches.
- **Defer the `Rollback` right after `BeginTx`, and handle its error.** A binary logs it:

  ```go
  defer func() {
  	if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
  		logger.WarnContext(ctx, "rollback failed", "err", err)
  	}
  }()
  ```

  Library code joins it into a named `err` result:

  ```go
  func (s *Store) Put(ctx context.Context, key, value string) (err error) {
  	tx, err := s.db.BeginTx(ctx, nil)
  	if err != nil {
  		return err
  	}
  	defer func() {
  		if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
  			err = errors.Join(err, rbErr)
  		}
  	}()
  	if _, err := tx.ExecContext(ctx, "INSERT INTO kv (k, v) VALUES ($1, $2)", key, value); err != nil {
  		return err
  	}
  	return tx.Commit()
  }
  ```

  The error is never discarded (D38, §4.4), and libraries return errors while binaries log them (§7). With pgx, either form calls `tx.Rollback(ctx)` and skips `pgx.ErrTxClosed`. After `Commit` the call is a no-op that returns that error: the `database/sql` example says "The rollback will be ignored if the tx has been committed later in the function", and pgx's `Tx.Rollback` doc says "a defer tx.Rollback() is safe even if tx.Commit() will be called first". Where neither form fits, `defer tx.Rollback() //nolint:errcheck // a no-op once Commit has run` is acceptable. errcheck stays strict, with no `Tx.Rollback` exclusion: one would also silence an explicit `tx.Rollback()` on an error path. tricorder `txrollback` reports a transaction from `Begin`, `BeginTx`, `Beginx` or `BeginTxx` that an exit leaves neither committed nor rolled back (commit a03a82e).
- **Size the pool** at startup with `SetMaxOpenConns` and `SetConnMaxLifetime`: by default open connections are unlimited and live forever.
- **Agents do not design schemas.** A person writes or approves each schema and migration; an agent implements against it (samber/cc-skills-golang `golang-database`).
- A nullable column scans into `sql.Null[T]` (Go 1.22), which replaces the per-type `sql.NullString`, `sql.NullInt64` family.

### 10.5 HTTP Decision Tree

- Writing a service with simple routing → Huma + `humago` adapter (stdlib).
- Writing a service with complex routing/middleware → Huma + `humachi` adapter (chi).
- All services produce an OpenAPI spec. Huma is always the service framework.
- chi is only used as an adapter underneath Huma, not as a standalone router.
- Avoid echo/gin — framework lock-in, non-stdlib handler signatures.

---

## 11. Documentation

### 11.1 README.md

The root README follows the README standard (`~/.config/reference/readme-standard.md`), which wins over this section and Appendix H on README and `docs/` layout and required content. This section restates its section order so the rule ships with these standards. Where the `readme-docs` skill is installed, use it to write or update a README and `docs/` to that standard: it dispatches its `docs-writer` agent, which works in its own git worktree and ends in a draft PR or MR, or in local commits when the repo has no PR path.

A product repo (anything others install, run or import) has these sections, in this order, and no other `##` sections:

1. `# Name` and a description of at most two short paragraphs: what it is and the problem it solves, and what it is not if people commonly assume otherwise.
2. `## What It Does`: two to four sentences of prose from the user's point of view.
3. `## Features`: one bullet per feature: a **bold name**, an em dash, and what it gives you.
4. `## Quick Start`: the simplest real path to a working install, its prerequisites (the minimum Go version, required tools) and how the reader knows it worked. A CLI uses `go install` or a release binary; a library, the import line and a ten-line example.
5. `## How It Works`, with two or more components: an SVG diagram at `docs/images/architecture.svg`, then a table or short bullets naming each component. No ASCII or Mermaid diagrams.
6. `## Documentation`, when `docs/` has pages: a link and a one-line blurb for each, ending with the issue tracker, and `CONTRIBUTING.md` and `SECURITY.md` when they exist.
7. `## Credits`, when there is an upstream, a fork origin, or a bjw-s app-template or common chart (deployment manifests count): what each one gave the project.
8. `## License`, always last: the SPDX name, a link to `LICENSE` and the owner.

Headings use Title Case, and there is no in-page table of contents. Other repos (infrastructure, config, templates) use only the sections that fit. Detail beyond the quick start moves to `docs/`, and runnable programs to `examples/` (§11.4). The README standard also sets the line budget, the top alert, the screenshot and the diagram rules.

See [Appendix H](#appendix-h-readme-template) for a reference README structure.

Every repository also has a `LICENSE` file at its root.

### 11.2 Godoc

- Every exported symbol has a doc comment.
- Doc comments start with the symbol name: `// NewScheduler creates...`, not `// Creates a...`.
- Package-level docs live in a `doc.go` file in the package.
- A `package main` doc comment begins with the capitalized command name (`// Gofmt formats Go programs.`), the form [Go Doc Comments](https://go.dev/doc/comment#cmd) says the first sentence "conventionally begins with" (tricorder `cmddoc`). Code Review Comments and Google's guide also accept other forms, such as `Command gofmt …`; this standard narrows to the one form on purpose, so the rule is exact and checkable (D158).
- Comments explain non-obvious constraints (a hidden invariant, why a workaround exists); they never narrate what the code says or describe the change that introduced it — that belongs in the commit message.
- Prefer a short name plus a doc comment over a long name that tries to be its own documentation.

### 11.3 CLAUDE.md (Agent Guidance)

Projects that are actively worked on by AI agents include a `CLAUDE.md` at `.claude/CLAUDE.md`. It covers:

- Architecture quirks and gotchas not obvious from the code.
- Build / test invocations specific to this project.
- Common pitfalls (e.g. "the `apply` step is not idempotent if X").
- Pointers to where to find domain context.

CLAUDE.md is **agent-facing** and may be more verbose than the README. Keep it accurate — stale agent docs are worse than no docs. The `.claude/` directory keeps all agent-related configuration (settings, skills, hooks) in one place.

### 11.4 Examples

`examples/` is documentation. Every major feature has a runnable example. Each example:

- Lives inside the main module as `package main` (no nested `go.mod`).
- Has a short README explaining what it demonstrates.
- Is buildable and (where applicable) executable via `go run ./examples/<name>`.

---

## 12. Interfaces

- **Define interfaces at the consumer site**, not alongside the implementation. The package that calls `Read()` defines the `Reader` it needs; the implementation just satisfies it.
- **Keep interfaces small.** One to three methods is ideal. If an interface has more than five methods, it probably needs splitting.
- **Accept interfaces, return structs.** Functions accept the narrowest interface they need and return concrete types. This keeps call sites flexible and return values discoverable. **Carve-out:** returning a *standard-library* interface (`hash.Hash32`, `io.Reader`, `cipher.Block`) from a constructor is fine when the concrete type exists only to implement it (Effective Go #generality); `ireturn` allows `stdlib`. Google style also allows a project interface as a result for encapsulation and for the command, chaining, factory and strategy patterns; mark each such constructor `//nolint:ireturn // <pattern>`.
- **Embedding** an exported type in an exported struct makes every promoted method permanent public API. Prefer a named field unless the promotion is the point (Effective Go allows it; Uber discourages it).
- A compile-time assertion `var _ I = (*T)(nil)` is allowed but not required; add one only when nothing else in the package checks the conversion.
- **Do not export an interface if only one implementation exists within the same module.** Extract the interface when a second consumer appears, not before. **Carve-out:** an interface in an exported function's or method's signature is not a single-use export: it is part of the API, so export it (§1 wins: `go doc` cannot show an unexported parameter type). iface `unexported` reports the unexported form.

---

## 13. Concurrency

- **`context.Context` is the first parameter**, named `ctx`. Never store a context in a struct field.
- **Respect cancellation.** Check `ctx.Err()` in loops and before expensive operations. Propagate the context to downstream calls.
- **Do not use `context.Value` for function parameters.** That is what functional options and explicit arguments are for. Reserve context values for cross-cutting concerns (request IDs, trace spans).
- **Use `golang.org/x/sync/errgroup`** for bounded concurrent work with error propagation. Prefer `errgroup` over manually managing goroutines and channels.
- **Every goroutine has a shutdown path.** If you launch it, you must be able to stop it. Use context cancellation, done channels, or `errgroup` — never fire-and-forget.
- **Channel direction in signatures.** Functions that only send use `chan<- T`; functions that only receive use `<-chan T`. Never pass a bidirectional channel when a directional one suffices.
- **No goroutines in library constructors.** If a library needs background work, make it explicit: `Start(ctx)` / `Stop()` or accept a context that controls the lifetime. That includes `context.AfterFunc`, whose `f` runs in its own goroutine and whose `stop` does not wait for `f` (tricorder `nogoinctor`).

**A goroutine's error reaches the caller.** A goroutine that logs its error and cancels, in a function that then returns `nil` after `wg.Wait()`, makes the process exit 0 after a failure, and a supervisor (Kubernetes `restartPolicy: OnFailure`, systemd `Restart=on-failure`) treats the crash as a clean exit. Return the error through `errgroup`: `g.Go` cancels the group's context on the first error, and `g.Wait()` returns it. Reviewers check this; no linter does (commit f858dac: the shape was too rare in the fleet to justify a rule).

```go
// Wrong: the failure is logged, and run returns nil.
wg.Go(func() {
	if err := c.Run(ctx); err != nil {
		slog.Error("controller stopped", "error", err)
		cancel()
	}
})
wg.Wait()
return nil

// Right: g.Wait returns the first error.
g, ctx := errgroup.WithContext(ctx)
g.Go(func() error { return c.Run(ctx) })
return g.Wait()
```

### 13.1 Graceful Shutdown Pattern

Every network service must shut down gracefully. Serve with an explicit `http.ServeMux`, never `http.DefaultServeMux` (forbidigo). The Google Go Style Guide allows the default mux in binaries but does not recommend it; this standard bans it everywhere because any blank import of `net/http/pprof` registers `/debug/pprof/` on it (gosec G108). The correct sequence:

```
Signal received
  1. Mark NOT READY          (readiness probe → 503)
  2. Wait drain delay        (LBs observe probe, deregister)
  3. Stop listener           (reject new connections)
  4. Drain in-flight         (existing requests complete)
  5. Cancel background work  (workers finish current item)
  6. Wait for completion     (bounded by grace period)
  7. Exit
```

Reference implementation (stdlib plus §13.2's `health.Checker`; compiled and lint-checked in tricorder's `docs/standards/snippets/cmd/server`). It covers steps 1–4, 6 and 7; step 5 goes where its comment marks, after `srv.Shutdown`, since this example has no workers. `drainDelay` is an example value: size it to your load balancers, and keep it plus the drain timeout within the Pod's termination grace period (30 seconds by default in Kubernetes). The shutdown context comes from `context.WithoutCancel(ctx)`: the signal context is already cancelled when shutdown starts, and a timeout derived from it drops in-flight requests.

```go
// Set at build time with -ldflags -X (§9.2).
var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("starting", "version", version, "commit", commit, "date", date)
	// Pass the real TracerProvider.Shutdown / MeterProvider.Shutdown here;
	// a no-op keeps this example free of OpenTelemetry dependencies.
	shutdown := func(context.Context) error { return nil }
	// drainDelay must cover the time load balancers take to stop routing here once /readyz fails.
	const drainDelay = 5 * time.Second
	if err := run(context.Background(), logger, drainDelay, shutdown); err != nil {
		logger.Error("server stopped with error", "error", err)
		os.Exit(1)
	}
}

// run serves HTTP until SIGINT or SIGTERM, then reports not ready, waits
// drainDelay and drains in-flight requests.
func run(ctx context.Context, logger *slog.Logger, drainDelay time.Duration, shutdown func(context.Context) error) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var checker health.Checker // §13.2; Starting until Set
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", checker.LivenessHandler)
	mux.HandleFunc("GET /readyz", checker.ReadinessHandler)
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(2 * time.Second):
			if _, err := w.Write([]byte("done")); err != nil {
				logger.WarnContext(r.Context(), "write response", "error", err)
			}
		case <-r.Context().Done():
		}
	})

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	errCh := make(chan error, 1)
	checker.Set(health.Ready) // probes reach /readyz only through srv, so none sees Ready before it serves
	go func() {
		logger.InfoContext(ctx, "server starting", "addr", srv.Addr)
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) { //nolint:forbidigo // TLS terminates at the ingress; the shutdown sequence is transport-agnostic
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
		logger.InfoContext(ctx, "shutdown signal received")
	}
	stop() // restore default signal handling: a second SIGINT/SIGTERM kills a stuck drain

	checker.Set(health.Draining) // step 1: /readyz reports 503
	time.Sleep(drainDelay)       // step 2: keep serving while load balancers deregister

	// ctx is already cancelled here. WithoutCancel keeps its values but not its
	// cancellation, so the drain gets its full grace period.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown server: %w", err)
	}
	// Step 5: cancel background workers here and wait for them; this example has none.
	if err := shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("flush telemetry: %w", err)
	}
	logger.InfoContext(shutdownCtx, "server stopped gracefully")
	return nil
}
```

Keep all four timeouts on every `http.Server` (tricorder `srvtimeout`). A handler that streams, or accepts a large upload, extends its own deadline with `http.NewResponseController(w).SetWriteDeadline(time.Time{})` or `SetReadDeadline`, instead of the server dropping the timeout for everyone.

### 13.2 Health Check State Machine

For Kubernetes deployments, readiness transitions to "not ready" before draining begins, giving load balancers time to deregister:

```go
// State is the service lifecycle state that health probes report.
type State int

const (
	// Starting means the service is initializing and not yet serving.
	Starting State = iota
	// Ready means the service accepts traffic.
	Ready
	// Draining means the service is shutting down and rejects new traffic.
	Draining
	// Stopped means the service has stopped.
	Stopped
)

// String returns the state's name.
func (s State) String() string {
	switch s {
	case Starting:
		return "starting"
	case Ready:
		return "ready"
	case Draining:
		return "draining"
	case Stopped:
		return "stopped"
	default:
		return "unknown"
	}
}

// MarshalText encodes the state as its name, so every encoding carries the
// string form (§4.2).
func (s State) MarshalText() ([]byte, error) {
	if s < Starting || s > Stopped {
		return nil, fmt.Errorf("invalid state %d", int(s))
	}
	return []byte(s.String()), nil
}

// UnmarshalText decodes a state name and rejects unknown names.
func (s *State) UnmarshalText(text []byte) error {
	for c := range Stopped + 1 {
		if c.String() == string(text) {
			*s = c
			return nil
		}
	}
	return fmt.Errorf("unknown state %q", text)
}

// Checker serves liveness and readiness probes from the current State.
type Checker struct {
	state atomic.Int64
}

// Set records the current state.
func (c *Checker) Set(s State) { c.state.Store(int64(s)) }

// Current returns the current state.
func (c *Checker) Current() State { return State(c.state.Load()) }

// LivenessHandler reports 503 once the service has stopped; it checks no dependencies.
func (c *Checker) LivenessHandler(w http.ResponseWriter, _ *http.Request) {
	c.respond(w, c.Current() != Stopped)
}

// ReadinessHandler reports 503 unless the service is Ready.
func (c *Checker) ReadinessHandler(w http.ResponseWriter, _ *http.Request) {
	c.respond(w, c.Current() == Ready)
}

func (c *Checker) respond(w http.ResponseWriter, healthy bool) {
	if !healthy {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	if _, err := fmt.Fprintf(w, `{"status":%q}`, c.Current()); err != nil {
		return // the probe client went away; there is no one left to tell
	}
}
```

A `/readyz` that also checks dependencies (§14.2):

- caches the result for a short TTL (seconds), so frequent probes from many probers do not become load on the dependency;
- collapses concurrent probes into one check with `golang.org/x/sync/singleflight` (`Group.Do`);
- returns a **generic** body, such as `{"status":"not ready"}`, and logs the cause. A dependency's error names hosts and topology, and the prober is unauthenticated (§15: error messages do not leak internals).

---

## 14. Observability

OpenTelemetry is the one stack for traces and metrics. Library code imports only the API, `go.opentelemetry.io/otel`; only `cmd/` installs and configures the SDK, `go.opentelemetry.io/otel/sdk`. The specification says "Instrumentation authors MUST NOT directly reference any SDK package of any kind, only the API" ([overview](https://opentelemetry.io/docs/specs/otel/overview/)), and without an SDK "the API calls should be no-ops" ([library guidelines](https://opentelemetry.io/docs/specs/otel/library-guidelines/)). Logs stay on `slog` (§7). When they must also leave over OTLP, bridge them with `go.opentelemetry.io/contrib/bridges/otelslog`, pinned to an exact version: the bridge is still v0.x, although OpenTelemetry Go's Logs signal is Stable.

### 14.1 Trace-Correlated Logging

Wrap any `slog.Handler` to inject `trace_id` and `span_id` from context into every log record. This enables joining logs and traces in backends like Grafana/Loki:

```go
type TraceHandler struct {
	inner slog.Handler
}

func NewTraceHandler(inner slog.Handler) *TraceHandler {
	return &TraceHandler{inner: inner}
}

func (h *TraceHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}

func (h *TraceHandler) Handle(ctx context.Context, rec slog.Record) error {
	sc := trace.SpanContextFromContext(ctx)
	if sc.IsValid() {
		rec = rec.Clone() // Record copies share state; modify only a clone (slog.Record docs)
		rec.AddAttrs(
			slog.String("trace_id", sc.TraceID().String()),
			slog.String("span_id", sc.SpanID().String()),
		)
	}
	return h.inner.Handle(ctx, rec)
}

func (h *TraceHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &TraceHandler{inner: h.inner.WithAttrs(attrs)}
}

func (h *TraceHandler) WithGroup(name string) slog.Handler {
	return &TraceHandler{inner: h.inner.WithGroup(name)}
}
```

### 14.2 Conventions

- **Metrics:** Use OpenTelemetry with a Prometheus exporter. Expose `/metrics` on a separate port (not mixed with application traffic).
- **Tracing:** Use W3C TraceContext propagation. One span per inbound request. Pass `ctx` to all downstream calls so spans nest correctly.
- **Health endpoints:** `/healthz` (liveness — process alive, no dep checks) and `/readyz` (readiness — all deps reachable). See §13.2, whose `LivenessHandler` and `ReadinessHandler` mount at these two paths respectively.
- **Structured logs:** Always log through the injected logger's `…Context` methods (`logger.InfoContext(ctx, ...)`) so trace IDs propagate (sloglint `context: scope`). Never the package-level `slog.Info`/`slog.InfoContext` (sloglint `no-global: all`, §7).

---

## 15. Security

- **Validate at system boundaries.** User input, API responses, file contents, and environment variables are untrusted. Validate and sanitize before use. Internal function calls between packages within the same module do not need redundant validation.
- **No secrets in code or config files.** Use environment variables or a secret manager. Never commit `.env` files, credentials, or API keys.
- **TLS for all network communication.** Default to TLS; require explicit opt-out (with justification) for plaintext.
- **`gosec` runs in CI** as part of the golangci-lint configuration (see §8.5). Do not suppress `gosec` findings without a justifying comment.
- **Dependency auditing.** Run `govulncheck` as part of CI. Address findings before release.
- **Error messages do not leak internals.** User-facing errors are actionable (see §4.4). Internal details (stack traces, file paths, SQL queries) go to logs, not to the caller.
- **Paths from untrusted input** open through `os.OpenRoot(dir)` and its `*os.Root` methods, or `os.OpenInRoot(dir, name)` (Go 1.24), which fail when a name resolves outside `dir` through `..` or a symlink. That is the fix for gosec G304 and G703.
- **Browser-facing services** wrap their handler in `http.NewCrossOriginProtection().Handler(h)` (Go 1.25), which rejects non-safe cross-origin browser requests (CSRF) by `Sec-Fetch-Site` or `Origin`, with no tokens.

### 15.1 Secure HTTP Client Defaults

Every HTTP client must have explicit timeouts and a TLS floor. The zero-arg constructor below is safe for production use:

```go
func NewSecureClient() *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				MinVersion: tls.VersionTLS13,
			},
			DialContext: (&net.Dialer{
				Timeout:   5 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			TLSHandshakeTimeout:   5 * time.Second,
			ResponseHeaderTimeout: 10 * time.Second,
			IdleConnTimeout:       90 * time.Second,
			MaxIdleConns:          100,
			MaxIdleConnsPerHost:   10,
			MaxConnsPerHost:       25,
			ForceAttemptHTTP2:     true,
		},
	}
}
```

Never use `http.DefaultClient` in production — it has no timeouts.

TLS 1.3 is the floor (tricorder `tlsfloor`). A legacy endpoint that genuinely needs TLS 1.2 gets a visible, justified exception: `//nolint:tricorder // tlsfloor: <endpoint> needs 1.2`.

**Retries** follow this policy. It is a review item; nothing checks it statically.

- Retry only idempotent methods: GET, HEAD, OPTIONS, TRACE, PUT and DELETE (RFC 9110 §9.2.2). A retried POST can create the record twice.
- Retry 429 (RFC 6585 §4) and 503 (RFC 9110 §15.6.4) for any method: the server did not process the request. Never auto-retry a non-idempotent request after any other 5xx; the server may have applied it.
- Honour `Retry-After` (RFC 9110 §10.2.3: seconds or an HTTP-date), clamped to a maximum. Otherwise back off exponentially with jitter, and bound the number of attempts.
- Wait with `select` on `ctx.Done()` and a timer, never `time.Sleep`, so cancellation ends the loop.
- Drain (`io.Copy(io.Discard, resp.Body)`) and close the previous body before retrying, so the connection goes back to the pool.

**One request helper (SDKs).** An SDK's methods send requests through one unexported helper that builds the request, sends it, decodes the response and wraps any error once with the operation. A method body is: validate the request, build the path, one helper call. Grouping the request fields keeps the helper within revive's `argument-limit` (tricorder `reqboiler` reports a package where 3 or more functions build and send a request inline; compiled in tricorder's `docs/standards/snippets/sdk`):

```go
// apiRequest is one call to the API.
type apiRequest struct {
	method string
	path   string
	query  url.Values
	body   any
}

// call sends r, decodes the response into out (nil discards it), and wraps
// any error once with op, such as "create denylist".
func (c *Client) call(ctx context.Context, op string, r apiRequest, out any) error {
	req, err := c.newRequest(ctx, r.method, r.path, r.query, r.body)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err := c.do(ctx, req, out); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// Create adds request.Denylist to the profile's denylist.
func (s *DenylistService) Create(ctx context.Context, request *CreateDenylistRequest) error {
	if request == nil {
		return fmt.Errorf("create denylist: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), denylistAPIPath)
	return s.client.call(ctx, "create denylist", apiRequest{method: http.MethodPut, path: path, body: request.Denylist}, nil)
}
```

### 15.2 Secret Type Pattern

Prevent accidental secret exposure in logs, JSON, and fmt output with a named type:

```go
// Secret holds a sensitive string and redacts it in fmt, slog, JSON and text output.
type Secret string

// String redacts the value for %s and %v.
func (s Secret) String() string { return "****" }

// Format redacts the value for every fmt verb except %p, including %#v, %d
// and %x. fmt handles %p before calling Format and prints the raw value.
func (s Secret) Format(f fmt.State, _ rune) {
	if _, err := io.WriteString(f, "****"); err != nil {
		return // fmt.State offers no way to report a write error
	}
}

// LogValue redacts the value in slog output.
func (s Secret) LogValue() slog.Value { return slog.StringValue("****") }

// MarshalJSON redacts the value in JSON.
func (s Secret) MarshalJSON() ([]byte, error) { return []byte(`"****"`), nil }

// MarshalText redacts the value in text encodings.
func (s Secret) MarshalText() ([]byte, error) { return []byte("****"), nil }

// Expose returns the real value. Call it only where the secret is consumed
// (an API client, a TLS config); the name keeps those call sites grep-able.
func (s Secret) Expose() string { return string(s) }
```

`String` alone is not enough (verified): `%#v` printed `"hunter2"` and `%d` printed `%!d(main.Secret=hunter2)`. `Format` covers every fmt verb except `%p`, and `LogValue` covers slog. Two gaps remain that no method on `Secret` can close. **`%p` bypasses `Format`:** fmt handles the verb before calling any method and prints `%!p(main.Secret=hunter2)` (verified), and `go vet` stays silent because `Secret` implements `fmt.Formatter`, so never format a `Secret` with `%p`. **fmt cannot call methods on unexported struct fields**, so a struct holding a `Secret` in an unexported field leaks it through `%v`, `%+v`, `%#v` and slog. Such a struct must implement `Format` and `LogValue` itself (tricorder `secretfield`, which also flags `%p` on a `Secret`, and a `string` or `[]byte` field in a config struct — one with `mapstructure`, `env`, `envconfig` or `koanf` tags — whose name says password, secret, token, API key, private key or credential).

gosec G117 reports an exported `Secret` field when its struct is JSON- or YAML-marshaled, even though `Secret.MarshalJSON` redacts it, because G117 checks for a marshaler only on the outer type. Suppress it on the marshal call: `//nolint:gosec // G117: Secret redacts itself`.

Use `Expose()` only when passing the value to an API client or TLS config. The name is intentional — it is grep-able in code review.

### 15.3 Fail-Fast Secret Validation

Validate all required secrets at startup. Report all missing secrets in one error so operators fix everything in one deploy cycle:

```go
func validateSecrets(dbURL, apiKey Secret) error {
	var missing []error
	if dbURL.Expose() == "" {
		missing = append(missing, errors.New("DATABASE_URL is required"))
	}
	if apiKey.Expose() == "" {
		missing = append(missing, errors.New("API_KEY is required"))
	}
	return errors.Join(missing...)
}
```

**Where a secret comes from.** Prefer a mounted file to a plain environment variable: read the path in `<NAME>_FILE`, such as a Kubernetes Secret volume. A secret that must come from the environment is removed with `os.Unsetenv` once read, so a later `os.Environ()` dump or an `os/exec` child cannot see it; in the [§10.3](#103-viper-pattern-file--env) Viper pattern that is after `Unmarshal`. caarlos0/env's `,file` and `,unset` tags are the same two defences.

The limit (verified 2026-11-28): after `os.Unsetenv`, `os.Getenv` and `os/exec` children no longer see the value, but `/proc/self/environ` still holds it, with and without cgo, because it shows the environment the process started with. That is why the mounted file comes first.

---

## 16. Open Questions / Inconsistencies to Resolve

These are real inconsistencies that may exist across projects. The standards above pick a direction, but existing code may not yet match.

- **Logging framework**: resolved — §7 as written (adopt slog incrementally; zap only with a benchmark).
- **Dependency injection style**: resolved — manual constructors plus functional options (§5.1). DI containers (`go.uber.org/dig`, `go.uber.org/fx`) are banned by depguard: they are reflection-driven (§5.4) and defer misconfiguration past compile time.
- **CLI flag inheritance**: resolved — per-command flags; persistent only for `--json`, `--verbose`, `--config`, `--log-format` (§6).
- **Module paths**: standardize on a single convention; eliminate local `replace` directives.
- **JSON output coverage**: audit all CLIs for `--json` support completeness.

---

## 17. Changelog

| Date | Change | Author |
|---|---|---|
| 2026-05-11 | Initial draft | — |
| 2026-05-11 | Review: split string/iota enums (§4.2-4.3), add zap carve-out (§7), add test doubles and linting (§8.4-8.5), expand deps table (§10), add interfaces (§12), concurrency (§13), security (§14), clarify constructor error returns (§5.3), add README prerequisites (§11.1) | — |
| 2026-09-27 | tricorder alignment: taskfile contract replaces Makefile; linting via golangci-lint + tricorder; zero-value enum rule; `%v` boundary exception; panics and recover (§4.5); no `init()`; Cobra output and exit codes (§6.3); Example funcs in `_test` packages; race tests need cgo; Viper file + env pattern; examples inside the main module; §13.1/§13.2/Appendix B code made lint-clean; Secret redaction fixed; §16 closed | tricorder design D11–D40 |
| 2026-10-16 | tricorder Phase 5: fail fast on fixed inputs (§5.4, replaces validate at first use); `Must*` in `main` (§4.5); exit codes at least 0/1/2 (§6.3) | tricorder Phase 5 design D155, D159 |
| 2026-11-28 | A single-package library sits at the module root (§2); a required input with no sane default, such as a credential, is a positional constructor parameter before the options (§5.1) | nextdns v1.0.0 design §8 (owner decisions OD-1, OD-3) |
| 2026-10-18 | tricorder Phase 5c: interface-return exceptions named (§12); test doubles in canon order and `<pkg>test` (§8.4) | tricorder Phase 5c addendum D197 |
| 2026-11-06 | tricorder Phase 5dg: Appendix F subtest names without spaces (Appendix F) | tricorder Phase 5dg addendum D228 |
| 2026-11-08 | tricorder Phase 6: the `tricorder-module` command and its `//tricorder:ignore` directive (§8.5) | tricorder Phase 6 design D232, D238 |
| 2026-11-09 | tricorder finish-16: the §8.5 module-rule list grew by `onemock` and `ifaceowner`; the §13.1 `ListenAndServe` line carries `//nolint:forbidigo` with its reason (plaintext opt-out, §15); this repository's copy of the standards became canonical | tricorder finish-16 spec, roadmap Maintenance |
| 2026-11-28 | tricorder Phase 7a: an interface in an exported signature is not a single-use export (§12, §1 wins); iface `unexported` enforces it | tricorder follow-up B2 (decisions 2026-11-09) |
| 2026-11-28 | tricorder Phase 7e: the §8.5 module-rule list grew by `pkgdir`, `cmdlayout`, `examplelayout` and `pkgname` | tricorder follow-ups A1, A2, A3, C1 (decisions 2026-11-09) |
| 2026-11-28 | tricorder Phase 7c: a `Must*`-initialized package `var` needs no `//nolint:gochecknoglobals`, and its inputs never read files (§5.4) | tricorder follow-ups D6, D8 (decisions 2026-11-09) |
| 2026-11-28 | §10's blessed-dependency table becomes the Allowed and Banned libraries tables, each library with where it may be used (the depguard `files:` scopes: `cmd/`, `examples/` for flags, and tests), its latest release and maintenance status; the toolchain tables name the v2 `charm.land/...` import paths and `github.com/scalar/scalar-go` | the owner (2026-11-28); tricorder `TestBannedTableCoversDepguard` keeps the Banned table and depguard in step |
| 2026-11-29 | An outbound retry policy: idempotent methods only, 429 and 503 for any method, `Retry-After` clamped, backoff with jitter, a context-aware wait, the body drained first (§15.1, a review item) | home-ops review (2026-11-28) §4 item 2, adopted by the owner |
| 2026-11-29 | Secret hygiene: prefer a mounted `<NAME>_FILE` to an env var, `os.Unsetenv` an env secret once read (after `Unmarshal` in the §10 Viper pattern), and the verified limit that `/proc/self/environ` keeps it (§15.3, §10) | home-ops review (2026-11-28) §4 item 3a, adopted by the owner |
| 2026-11-29 | A dependency-checking `/readyz` caches its result for a short TTL, collapses concurrent probes with `singleflight`, and returns a generic body, logging the cause (§13.2) | home-ops review (2026-11-28) §4 item 5, adopted by the owner |
| 2026-11-29 | The SR-16 text: `testing/synctest` (§8.6); `go mod verify` and a `go generate` drift check in `task ci`, and `sql.Null[T]` (§10); `os.Root`/`OpenInRoot` for gosec G304/G703, and `http.CrossOriginProtection` (§15) | samber review (2026-11-28) §4 item 3, adopted by the owner |
| 2026-11-29 | A "Databases" block in §10: why parameterized queries, `*Context` calls, closed rows and `errors.Is(err, sql.ErrNoRows)`; `defer tx.Rollback()` right after `BeginTx`; pool sizing; no agent-designed schemas | samber review (2026-11-28) §4 item 4, adopted by the owner; `txrollback` decided in commit a03a82e (2026-11-29) |
| 2026-11-29 | §4.5 notes that Go canon is split on recovering server panics, with both sides; the no-recover rule stays (D20, D36) | home-ops review (2026-11-28) §5, note approved by the owner |
| 2026-11-29 | Every repository has a `LICENSE` file at its root (§11.1) | samber review (2026-11-28) §4 item 3, adopted by the owner; tricorder's own is MIT (commit a03a82e, 2026-11-29) |
| 2026-11-29 | §7 defines library code as code another module can import; a binary's `internal/` packages are application code, and tricorder's `application` setting exempts them from `libloglevel` | home-ops review (2026-11-28) §4 item 1 (H1), option A chosen by the owner (2026-11-28) |
| 2026-11-29 | tricorder `secretfield` recognises a config struct by `env`, `envconfig` and `koanf` tags as well as `mapstructure` (§15.2) | home-ops review (2026-11-28) §4 item 3b, adopted by the owner |
| 2026-11-29 | §10 Databases: tricorder `txrollback` enforces the deferred `Rollback`, for any `Begin*` result with `Commit` and `Rollback` methods | samber review (2026-11-28) proposal 6; owner decision in commit a03a82e (2026-11-29) |
| 2026-11-29 | §10: depguard denies `github.com/goccy/go-yaml` and `github.com/cockroachdb/errors` (no longer planned); the `gopkg.in/yaml` message names the April 2025 archive and the `go.yaml.in/yaml/v3` fork, which is allowed for the Node API only (positions, comments, key order, duplicate-key errors) | home-ops review (2026-11-28) §4 item 4 (H4), adopted by the owner aligned with commit a03a82e |
| 2026-11-29 | §10: the fork's `go.yaml.in/yaml/v3` and `/v4` majors are allowed for the Node API only; depguard denies `go.yaml.in/yaml/v2`, and the `gopkg.in/yaml` message names both archived paths (`yaml.v2`, `yaml.v3`) and both allowed majors | the owner (2026-11-29) |
| 2026-11-29 | §10 Databases: the deferred `Rollback` that handles its error (skipping `sql.ErrTxDone`, or `pgx.ErrTxClosed`) is the main form; the one-line `//nolint:errcheck` form stays acceptable where no logger is in scope; errcheck gets no `Tx.Rollback` exclusion, which would also silence an explicit `tx.Rollback()` on an error path | the owner (2026-11-29) |
| 2026-11-29 | §10 Databases: library code joins the deferred `Rollback`'s error into a named `err` result (D38, §7); binaries log it; the one-line `//nolint:errcheck` form stays acceptable where neither fits | the owner (2026-11-29) |
| 2026-11-29 | §13: a goroutine's error reaches the caller through `errgroup`, not a log and a cancel followed by `return nil` after `wg.Wait()` (standards text only: a fleet probe found the narrow shape 0 times) | home-ops review (2026-11-28) proposal 10; commit f858dac |
| 2026-11-29 | §8.2: assert on the value, not on a bool built from it; `is.True` is for a named bool only (tricorder `boolassert`, which also reports a `%` in `is.True`'s argument while matryer/is#63 is open) | nextdns v1.0.0 build; commit f858dac |
| 2026-11-29 | §8.5: `dupl` ignores identifiers, so for twin files, the suppression scope is the file; twins by design suppress it once, on the line before `package`, naming the twin and a twin-lock test (compiled in `docs/standards/snippets/twin`), or say `by coincidence` (tricorder `nolintdupl`) | nextdns v1.0.0 build; commit f858dac |
| 2026-11-30 | §15.1: an SDK's methods send requests through one unexported helper that builds, sends, decodes and wraps the error once with the operation; a method body validates, builds the path and makes one helper call (compiled in `docs/standards/snippets/sdk`; tricorder `reqboiler`) | nextdns v1.0.0 build; commit f858dac |
| 2026-11-30 | §13: no `context.AfterFunc` in a library constructor either, even with `stop` kept, since `stop` does not wait for `f` (tricorder `nogoinctor`; `gofatal` also reports a `t.Fatal` in its callback) | owner decision in commit f858dac (2026-11-30) |
| 2026-11-30 | §10's parts become subsections 10.1–10.5 (allowed and banned libraries, the Viper pattern, databases, the HTTP decision tree) and the `golang.org/x/*` paragraph moves to the section's start, and §10's intro lists them; no rule changes | tricorder #8: the go-standards skill serves each subsection as its own file |
| 2026-12-01 | The toolchain Config row points at §10.3 instead of restating a Viper setup §10.3 had replaced (`viper.New()`, `SetDefault` for every key); the Banned echo, gin and fiber rows and the echo, gin, fiber and swaggo depguard messages name §10.5; no rule changes | tricorder #21 |
| 2026-12-01 | §11.1 and Appendix H restate the README standard's section order (What It Does, Features, Quick Start, How It Works, Documentation, Credits, License), which wins over them on README layout; Prerequisites and Installation merge into Quick Start, Architecture becomes How It Works (SVG only), Contributing moves to Documentation's Project group, and the Examples section goes; `TestReadmeSectionsAgree` keeps §11.1, Appendix H and `readme:check` in step | issue #23 |
| 2026-12-05 | Citations of one §10 subsection name it: the Viper pattern in §4.2, §4.3 and §15.3 and the 12-factor mapping's Config row (§10.3); the YAML, samber/lo and samber/ro depguard messages (§10.2), the forbidigo Viper message (§10.3) and the txrollback messages and RULES.md rows (§10.4); no rule changes | tricorder #29 |
| 2026-12-05 | §2: a module's layers depend one way, enforced with `files:`-scoped depguard rules, one per layer; `config/golangci.yml` starts its depguard rules with a commented two-rule example, which the e2e test `TestLayeringExample` uncomments and runs; one declared order checked module-wide is issue #89 | home-ops review (2026-11-28) proposal 6; issue #4 |
| 2026-12-05 | §9.5 Supply Chain: actions pinned to a commit SHA (Renovate `helpers:pinGitHubActionDigestsToSemver`), zizmor in `task ci`, no attestation manifests in the image index, an SBOM and SLSA provenance attached as attestations with `actions/attest`, a keyless cosign signature on the digest, and how to verify them | issue #6 |
| 2026-12-05 | §8.7: a PR that changes code a benchmark measures shows `benchstat` base against branch, and a significant allocs/op increase, or a sec/op slowdown over 5% on a hot path, needs a written justification unless the PR changes the benchmark's own input; the `bench` and `bench:compare` tasks, the second alternating runs of the branch point and the working tree as benchstat's docs advise; tricorder's first benchmark, `BenchmarkAll`, runs every analyzer over the e2e fixture module | home-ops review (2026-11-28) proposal 7; issue #5 |
| 2026-12-07 | §9.6 Commit Messages: every commit subject is `type(scope): subject`, jacaudi's rule on top of Conventional Commits 1.0.0, where the scope is optional; it holds for PR titles, squash subjects, branch commits and bot commits (Renovate `deps(<manager>):`, or `deps(<datasource>):` for its custom regex manager, release-please `chore(release): release <version>`); a subject needs a description after `: `; a revert is `revert(<scope>):` with a footer naming the reverted commit; a branch behind main is updated by rebase, never a merge commit; tricorder's `scripts/commits` check enforces it | tricorder #112 |
| 2026-12-07 | §9.6 Commit Messages: `build` and `ci` classify build and release machinery, while product code and documentation, embedded documentation included, keep their own types; `build` is decided by output, not by which file changed (Keep a Changelog 1.1.0: a changelog lists notable changes); `feat`, `fix` and `perf` come first, so adding an artifact users install or run is `feat`; `build(<scope>)` for any other change to what users get (an artifact's contents, its signatures, SBOMs or provenance, where and under which tags it is published), shown in the release notes under "Build and Release", a build-only change opening a patch release PR; `ci(<scope>)` for build machinery that leaves those outputs the same and for checks and automation, hidden; `config/golangci.yml` ships, so a change to it, comments included, is `feat(config)` or `fix(config)`; a commit that mixes types takes the first shown one of `feat`, `fix`, `perf`, `build`, `refactor`; jacaudi's rule adapted from Angular's guidelines, with three named departures; not mechanically checked, but a body line starting `build:` fails the commit check | tricorder #111 |
| 2026-12-07 | §9.6 Commit Messages: Renovate writes `ci(<manager or datasource>):`, hidden, for an update only CI uses and `deps(…)` for one the image or chart uses (Go modules, the Go toolchain, base images, the chart's dependencies, the actions and pins that build or publish the image and chart, and the golangci-lint pin, which the example workflow consumers copy follows), decided by output; the publish-path actions are `deps` in a Renovate group of their own and the go-toolchain group is `deps` as a whole, since a group with one `ci` update is typed `ci` | tricorder #122 |
| 2026-12-08 | §9.5 Supply Chain: base images and the Dockerfile's `# syntax=` frontend are pinned to their manifest-list digest, keeping the tag (OpenSSF Scorecard Pinned-Dependencies); Renovate keeps the digests current and pins an image added by tag (`pinDigests` scoped to the dockerfile manager, not the `docker:pinDigests` preset, which would also pin a chart's values image; `minimumReleaseAgeBehaviour: timestamp-optional`, since golang's and distroless's digests carry no release timestamp) | tricorder #107 |

---
---

# Appendices — Reference Implementations

These appendices contain generic reference implementations for the patterns described throughout the standards. They demonstrate the conventions in a self-contained way.

---

## Appendix A: Iota Enum Reference

**Referenced by:** §4.2 (iota enums), §3 (package namespacing)

This shows the core types for a resource management library: interfaces, iota enums with Stringer, and value types.

```go
package core

import (
    "context"
    "fmt"
)

// Resource is the base interface for all managed resources.
type Resource interface {
    // Type returns the resource type identifier (e.g., "compute_instance").
    Type() string
    // Name returns the unique name of this resource within its type.
    Name() string
}

// ResourceWithFields exposes displayable fields for plan output.
type ResourceWithFields interface {
    Resource
    // Fields returns field name -> value pairs for display.
    // Sensitive fields should be redacted (e.g., "****").
    Fields() map[string]any
}

// Reconciler defines the CRUD lifecycle for a managed resource.
type Reconciler interface {
    Create(ctx context.Context) (id string, err error)
    Read(ctx context.Context, id string) (any, error)
    Update(ctx context.Context, id string) (string, error)
    Delete(ctx context.Context, id string) error
}

// ReconcilerWithValidate adds static validation before operations.
type ReconcilerWithValidate interface {
    Reconciler
    Validate(ctx context.Context) error
}

// LifecycleStatus represents the current lifecycle state of a resource.
type LifecycleStatus int

const (
    // StatusUnknown is the zero value: an unset status is never mistaken for a real one (§4.2).
    StatusUnknown LifecycleStatus = iota
    // Active indicates the resource is actively managed.
    Active
    // Destroying indicates the resource is scheduled for deletion.
    Destroying
    // Abandoned indicates the resource is unmanaged but not deleted.
    Abandoned
    // Tainted indicates the resource should be recreated.
    Tainted
)

// String returns the string representation of a LifecycleStatus.
func (s LifecycleStatus) String() string {
    switch s {
    case StatusUnknown:
        return "unknown"
    case Active:
        return "active"
    case Destroying:
        return "destroying"
    case Abandoned:
        return "abandoned"
    case Tainted:
        return "tainted"
    default:
        return "unknown"
    }
}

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

// Mutability describes how a field can be changed after creation.
type Mutability int

const (
    // Mutable fields can be updated in-place.
    Mutable Mutability = iota
    // Immutable fields require resource replacement to change.
    Immutable
    // Computed fields are set by the provider, not the user.
    Computed
)

// String returns the string representation of a Mutability.
func (m Mutability) String() string {
    switch m {
    case Mutable:
        return "mutable"
    case Immutable:
        return "immutable"
    case Computed:
        return "computed"
    default:
        return "unknown"
    }
}

// MarshalText encodes the mutability as its name (§4.2).
func (m Mutability) MarshalText() ([]byte, error) {
    if m < Mutable || m > Computed {
        return nil, fmt.Errorf("invalid mutability %d", int(m))
    }
    return []byte(m.String()), nil
}

// UnmarshalText decodes a mutability name and rejects unknown names.
func (m *Mutability) UnmarshalText(text []byte) error {
    for c := range Computed + 1 {
        if c.String() == string(text) {
            *m = c
            return nil
        }
    }
    return fmt.Errorf("unknown mutability %q", text)
}

// ResourceRef is a reference to a resource by type and name.
type ResourceRef struct {
    Type string
    Name string
}

// String returns "type.name" for display.
func (r ResourceRef) String() string {
    return r.Type + "." + r.Name
}

// Edge represents a dependency between two resources.
type Edge struct {
    From ResourceRef
    To   ResourceRef
}

// Inventory tracks managed resources and their provider-assigned IDs.
type Inventory struct {
    Resources map[ResourceRef]InventoryEntry
}

// InventoryEntry represents a single resource in the inventory.
type InventoryEntry struct {
    ID     string
    Status LifecycleStatus
}

// NewInventory creates a new empty Inventory.
func NewInventory() *Inventory {
    return &Inventory{
        Resources: make(map[ResourceRef]InventoryEntry),
    }
}
```

---

## Appendix B: Structured Errors

**Referenced by:** §4.4 (errors)

This shows a family of typed errors: operation errors with `Unwrap()` for chaining, lifecycle errors, and structured validation errors suitable for JSON marshaling.

```go
package core

import (
	"fmt"
	"strings"
)

// OperationError represents a failure during a resource operation.
type OperationError struct {
	Resource  ResourceRef
	Operation string // "create", "read", "update", "delete"
	Cause     error
}

// Error describes the failed operation and its cause.
func (e *OperationError) Error() string {
	return fmt.Sprintf("%s failed for %s: %v", e.Operation, e.Resource, e.Cause)
}

// Unwrap returns the underlying cause for errors.Is and errors.As.
func (e *OperationError) Unwrap() error { return e.Cause }

// LifecycleError represents an invalid state transition.
type LifecycleError struct {
	Resource      ResourceRef
	CurrentStatus LifecycleStatus
	TargetStatus  LifecycleStatus
	Reason        string
}

// Error describes the rejected transition.
func (e *LifecycleError) Error() string {
	return fmt.Sprintf("lifecycle error for %s: cannot transition from %s to %s: %s",
		e.Resource, e.CurrentStatus, e.TargetStatus, e.Reason)
}

// ValidationError collects multiple validation issues.
type ValidationError struct {
	Issues []ValidationIssue
}

// ValidationIssue describes a single validation problem.
type ValidationIssue struct {
	Resource *ResourceRef
	Type     ValidationIssueType
	Message  string
}

// ValidationIssueType categorizes validation issues.
type ValidationIssueType int

const (
	// CyclicDependency means resources depend on each other in a cycle.
	CyclicDependency ValidationIssueType = iota
	// MissingDependency means a referenced resource does not exist.
	MissingDependency
	// DuplicateResource means two resources share a type and name.
	DuplicateResource
	// InvalidReference means a reference cannot be resolved.
	InvalidReference
	// InvalidConfiguration means a resource's configuration is invalid.
	InvalidConfiguration
)

// String returns a string representation of the issue type.
func (t ValidationIssueType) String() string {
	switch t {
	case CyclicDependency:
		return "cyclic_dependency"
	case MissingDependency:
		return "missing_dependency"
	case DuplicateResource:
		return "duplicate_resource"
	case InvalidReference:
		return "invalid_reference"
	case InvalidConfiguration:
		return "invalid_configuration"
	default:
		return "unknown"
	}
}

// MarshalText encodes the issue type as its name, so every encoding carries
// the string form (§4.2).
func (t ValidationIssueType) MarshalText() ([]byte, error) {
	if t < CyclicDependency || t > InvalidConfiguration {
		return nil, fmt.Errorf("invalid validation issue type %d", int(t))
	}
	return []byte(t.String()), nil
}

// UnmarshalText decodes an issue type name and rejects unknown names.
func (t *ValidationIssueType) UnmarshalText(text []byte) error {
	for c := range InvalidConfiguration + 1 {
		if c.String() == string(text) {
			*t = c
			return nil
		}
	}
	return fmt.Errorf("unknown validation issue type %q", text)
}

// Error lists every issue, one per line when there is more than one.
func (e *ValidationError) Error() string {
	if len(e.Issues) == 0 {
		return "validation error: no issues specified"
	}
	if len(e.Issues) == 1 {
		issue := e.Issues[0]
		if issue.Resource != nil {
			return fmt.Sprintf("validation error for %s: [%s] %s",
				issue.Resource, issue.Type, issue.Message)
		}
		return fmt.Sprintf("validation error: [%s] %s", issue.Type, issue.Message)
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "validation error: %d issues found:\n", len(e.Issues))
	for i, issue := range e.Issues {
		if issue.Resource != nil {
			fmt.Fprintf(&sb, "  %d. %s: [%s] %s", i+1, issue.Resource, issue.Type, issue.Message)
		} else {
			fmt.Fprintf(&sb, "  %d. [%s] %s", i+1, issue.Type, issue.Message)
		}
		if i < len(e.Issues)-1 {
			sb.WriteString("\n")
		}
	}
	return sb.String()
}
```

---

## Appendix C: Functional Options

**Referenced by:** §5.1 (functional options)

This shows a scheduler with functional options: sane defaults, `With*` option functions, and a zero-arg constructor that produces a working instance.

```go
package core

// ReconcilerFactory creates a reconciler for a given resource.
type ReconcilerFactory func(ref ResourceRef, resource Resource) (Reconciler, bool)

// Scheduler coordinates resource operations with dependency ordering.
type Scheduler struct {
    inventory *Inventory
    factory   ReconcilerFactory
}

// SchedulerOption configures a Scheduler.
type SchedulerOption func(*Scheduler)

// WithInventory sets the inventory for the scheduler.
func WithInventory(inv *Inventory) SchedulerOption {
    return func(s *Scheduler) {
        s.inventory = inv
    }
}

// WithReconcilerFactory sets a custom reconciler factory.
func WithReconcilerFactory(factory ReconcilerFactory) SchedulerOption {
    return func(s *Scheduler) {
        s.factory = factory
    }
}

// NewScheduler creates a new Scheduler with the given options.
// The zero-arg call produces a working instance with sane defaults.
func NewScheduler(opts ...SchedulerOption) *Scheduler {
    s := &Scheduler{
        inventory: NewInventory(),
    }
    for _, opt := range opts {
        opt(s)
    }
    return s
}

// Inventory returns the scheduler's inventory.
func (s *Scheduler) Inventory() *Inventory {
    return s.inventory
}
```

---

## Appendix D: Fluent Builder

**Referenced by:** §5.2 (fluent builder)

This shows a deployment builder: `New*` returns the builder, method calls configure it and record the first invalid input, and `Build()` finalizes, returning that error.

```go
package workload

import (
    "errors"
    "fmt"
)

// Deployment represents a container deployment specification.
type Deployment struct {
    name     string
    image    string
    replicas int
    ports    map[string]int
}

// DeploymentBuilder constructs a Deployment via a fluent API. A chain method
// that gets invalid input records the first error, and Build returns it
// (sticky error, §5.2); the chain itself never returns an error.
type DeploymentBuilder struct {
    d   Deployment
    err error
}

// NewDeployment starts building a deployment with the given name.
func NewDeployment(name string) *DeploymentBuilder {
    return &DeploymentBuilder{
        d: Deployment{
            name:     name,
            replicas: 1,
            ports:    make(map[string]int),
        },
    }
}

// Image sets the container image.
func (b *DeploymentBuilder) Image(image string) *DeploymentBuilder {
    if image == "" {
        b.fail(errors.New("image must not be empty"))
    }
    b.d.image = image
    return b
}

// Replicas sets the desired replica count.
func (b *DeploymentBuilder) Replicas(n int) *DeploymentBuilder {
    if n < 1 {
        b.fail(fmt.Errorf("replicas must be at least 1, got %d", n))
    }
    b.d.replicas = n
    return b
}

// Port adds a named port mapping.
func (b *DeploymentBuilder) Port(name string, port int) *DeploymentBuilder {
    if _, dup := b.d.ports[name]; dup {
        b.fail(fmt.Errorf("port %q is already mapped", name))
    }
    b.d.ports[name] = port
    return b
}

// fail records err unless an earlier error is already recorded.
func (b *DeploymentBuilder) fail(err error) {
    if b.err == nil {
        b.err = err
    }
}

// Build returns the constructed Deployment, or the first error the chain
// recorded. The builder should not be reused.
func (b *DeploymentBuilder) Build() (Deployment, error) {
    if b.err != nil {
        return Deployment{}, fmt.Errorf("build deployment %q: %w", b.d.name, b.err)
    }
    return b.d, nil
}
```

---

## Appendix E: Composable Builder

**Referenced by:** §5.3 (composable builders)

The composable builder pattern addresses configs with tree-shaped structure: a parent config that composes independently-configured sub-structures. The key properties are progressive disclosure (simplest config first, features opt-in) and additive modification (new features = new lines, not changed lines).

### Minimal Config — Two Lines, Working VPC

```go
nonroute := network.NonroutableGroup(routes.NAT).InAZs("a", "b")
public := network.PublicGroup("100.64.0.0/20").InAZs("a", "b")

_, err := network.NewConfig("my-vpc").
    InEnvironment("dev").
    InRegion(regions.USWest2).
    WithNonroutable(nonroute).
    WithPublic(public).
    Build(stack)
```

`NonroutableGroup` encodes the domain constraint (always `10.255.0.0/16`). `PublicGroup` encodes its constraint (always IGW routing). The user decides only what matters: route mode and AZs.

### Adding Features Incrementally

Start from the minimal config. Each feature is one more line — nothing moves, nothing breaks:

```go
// Sub-builders: each concern is independently configured
private := network.Group("10.188.42.0/26", routes.None).
    InAZs("a", "b").
    Tag("NetworkGroup", "private").
    Tag("private", "true")

nonroute := network.NonroutableGroup(routes.None).
    InAZCount(4).
    Tag("NetworkGroup", "nonroute")

// Parent builder: composes sub-builders, each feature is one line
_, err := network.NewConfig("my-vpc").
    InEnvironment("production").
    InRegion(regions.USWest2).
    WithPrivate(private).
    WithNonroutable(nonroute).
    WithPrivateNAT("10.0.0.0/8").
    WithGatewayEndpoints("nonroute", endpoints.S3).
    MergeTags(map[string]string{"Team": "platform"}).
    Build(stack)
```

### Sub-Builders for Repeated Structures

When the parent has multiple instances of the same kind (node groups, pipeline stages), each instance gets its own sub-builder. The parent doesn't know or care about the sub-builder's internals:

```go
system := eks.NodeGroup("system").
    InstanceType("m6i.large").
    InAZCount(2).
    MinSize(2).MaxSize(4).
    Tag("workload", "system")

app := eks.NodeGroup("app").
    InstanceType("m6i.xlarge").
    InAZCount(4).
    MinSize(4).MaxSize(20).
    Tag("workload", "application")

_, err := eks.NewCluster("my-cluster").
    InRegion(regions.USWest2).
    WithVPC(vpcOut).
    WithNodeGroup(system).
    WithNodeGroup(app).
    WithAddon(eks.CoreDNS).
    WithAddon(eks.VPCCni).
    Build(stack)
```

Adding a third node group is one variable definition + one `WithNodeGroup()` line. No existing lines change.

### Pattern Summary

| Concern | How it's handled |
|---------|-----------------|
| Required values | Constructor parameters: `Group(cidr, mode)`, `NewCluster(name)` |
| Domain constraints | Specialized constructors: `NonroutableGroup()` always sets the CIDR, `PublicGroup()` always sets IGW |
| Optional per-node config | Fluent methods on sub-builder: `.InAZs()`, `.Tag()`, `.MinSize()` |
| Composition | Parent `With*`/`Add*` methods accept finished sub-builders |
| Cross-cutting config | Parent methods after composition: `.MergeTags()`, `.WithPrivateNAT()` |
| Finalization | `.Build(stack)` validates and produces the result |

---

## Appendix F: Table-Driven Tests

**Referenced by:** §8.1 (testing conventions)

This shows the table-driven test pattern for a `MergeConfigs` function: test cases as a slice of structs, iterated with `t.Run` for clear subtests.

```go
package config

import (
    "testing"
)

func TestMergeConfigs(t *testing.T) {
    tests := []struct {
        name     string
        base     map[string]string
        override map[string]string
        want     map[string]string
    }{
        {
            name:     "empty_base_and_override",
            base:     nil,
            override: nil,
            want:     map[string]string{},
        },
        {
            name:     "override_wins_on_conflict",
            base:     map[string]string{"key": "base"},
            override: map[string]string{"key": "override"},
            want:     map[string]string{"key": "override"},
        },
        {
            name:     "disjoint_keys_are_merged",
            base:     map[string]string{"a": "1"},
            override: map[string]string{"b": "2"},
            want:     map[string]string{"a": "1", "b": "2"},
        },
        {
            name:     "nil_override_preserves_base",
            base:     map[string]string{"key": "value"},
            override: nil,
            want:     map[string]string{"key": "value"},
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := MergeConfigs(tt.base, tt.override)
            if len(got) != len(tt.want) {
                t.Fatalf("MergeConfigs() returned %d entries, want %d", len(got), len(tt.want))
            }
            for k, want := range tt.want {
                if got[k] != want {
                    t.Errorf("MergeConfigs()[%q] = %q, want %q", k, got[k], want)
                }
            }
        })
    }
}
```

---

## Appendix G: Version Injection Taskfile

**Referenced by:** §9.2 (version injection)

This shows `.taskfiles/go.yml` build and test tasks (github-actions-align contract) with `-ldflags` version injection, `-trimpath`, and the race detector.

```yaml
version: '3'

vars:
  BINARY: infra
  VERSION: {sh: git describe --tags --always --dirty}
  COMMIT: {sh: git rev-parse --short HEAD}
  DATE: {sh: date -u +%Y-%m-%dT%H:%M:%SZ}

tasks:
  build:
    desc: Build the binary into ./bin/
    env:
      CGO_ENABLED: '0'
    cmds:
      - go build -trimpath -ldflags "-X main.version={{.VERSION}} -X main.commit={{.COMMIT}} -X main.date={{.DATE}}" -o bin/{{.BINARY}} ./cmd/{{.BINARY}}

  test:
    desc: Run tests with the race detector (needs cgo on linux, §9.3)
    env:
      CGO_ENABLED: '1'
    cmds:
      - go test ./... -race

  lint:
    desc: golangci-lint with the tricorder plugin (§8.5)
    cmds:
      - bin/custom-gcl run
```

---

## Appendix H: README Template

**Referenced by:** §11.1 (README structure)

This shows the §11.1 sections in order, for a CLI with a `docs/` folder and an upstream.

```markdown
# projectname

projectname plans and applies a stack of resources in dependency order. It is
not a provisioning service: it runs once, from your machine or CI.

## What It Does

You describe a stack once. projectname computes the plan, shows every change,
and applies the resources in the order their dependencies need.

## Features

- **Dependency ordering** — applies resources in the order their
  dependencies need.
- **Dry runs** — `projectname plan` shows every change before it is made.

## Quick Start

Requires Go 1.26 or later.

\`\`\`bash
go install github.com/acme/projectname/cmd/projectname@latest
projectname init --name my-stack
projectname plan
\`\`\`

`projectname plan` prints the resources it would create.

## How It Works

![The CLI reads the stack file, the planner computes the plan, and the executor applies it in dependency order.](docs/images/architecture.svg)

| Component | Role |
|---|---|
| `cmd/projectname` | CLI entry point |
| `internal/planner` | Plan computation |
| `internal/executor` | Plan execution in dependency order |

## Documentation

- [Configuration](docs/configuration.md) — every setting and its default.

**Project**

- [Issues](https://github.com/acme/projectname/issues) — questions and bug reports.
- [CONTRIBUTING.md](CONTRIBUTING.md) — development setup and guidelines.

## Credits

- [upstream/planner](https://github.com/upstream/planner) — the planning engine this project forks.

## License

[MIT](LICENSE) © 2026 acme
```

[← Back to README](../../README.md)
