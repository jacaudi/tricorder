# 12-Factor App → Go Mapping

**Companion to:** [The Twelve-Factor App](https://12factor.net/) | [Go Coding Standards](go-standards.md)

This maps each factor to its idiomatic Go implementation using the blessed toolchain from the coding standards.

---

## Mapping Table

| Factor | Principle | Go Implementation | Standards Reference |
|--------|-----------|-------------------|---------------------|
| **I. Codebase** | One codebase tracked in VCS | `go.mod` defines the module; monorepo or single-repo both work | §3 (Modules) |
| **II. Dependencies** | Explicitly declare and isolate | `go.mod` + `go.sum` — deterministic, reproducible, vendorable | §3, §10 (Dependencies) |
| **III. Config** | Store config in the environment | A viper instance (`viper.NewWithOptions(viper.ExperimentalBindStruct())`): `SetEnvPrefix()` + `SetEnvKeyReplacer()` + `AutomaticEnv()`, a `SetDefault()` for keys that have a default, optional config file, `Unmarshal()` → typed struct. Validate at startup, fail fast. | §10.3 (Viper), §15.3 |
| **IV. Backing Services** | Treat as attached resources | Define an interface (`type Store interface{...}`), inject via constructor. Connection string from env var (`DATABASE_URL`). | §12 (Interfaces), §5 (Constructors) |
| **V. Build/Release/Run** | Strictly separate stages | Multi-stage Dockerfile: `go build` in the official `golang` image → `distroless/static-debian13:nonroot`. `-ldflags` version injection. | §9 (Build & Release), §9.7 (Container Images), Appendix G |
| **VI. Processes** | Execute as stateless processes | No in-process session state. Use Redis/DB for shared state. Go's value semantics help — no hidden mutable globals. | §5.4 (no global singletons) |
| **VII. Port Binding** | Export services via port binding | `net/http` is a self-contained server — no external container needed. Bind port via env var (`PORT`). `/metrics`, `/healthz` and `/readyz` bind the admin port, 9090, never routed by the Service. | §13.1, §14.2 (admin listener), §15.1 (HTTP defaults) |
| **VIII. Concurrency** | Scale out via the process model | Goroutines handle internal concurrency; horizontal scaling via K8s replicas handles external. Both coexist. | §13 (Concurrency) |
| **IX. Disposability** | Fast startup, graceful shutdown | `signal.NotifyContext` → mark draining → drain delay → `Server.Shutdown(ctx)` | §13.1, §13.2 |
| **X. Dev/Prod Parity** | Keep environments similar | Same binary in all environments. Devcontainers for local dev. Config differences only via env vars. | §9.3 (CGO_ENABLED=0) |
| **XI. Logs** | Treat as event streams | `slog` → JSON → stdout. No file writes, no log rotation in-process. Collector handles aggregation. | §7 (Logging), §14 (Observability) |
| **XII. Admin Processes** | Run as one-off processes | Compile migrations into the binary as a Cobra subcommand. Run as K8s Job or initContainer. | §6 (CLI Tools) |

---

## Alignment Notes

**Frictionless in Go (language/toolchain handles it naturally):**

- **I. Codebase** — `go.mod` is the single source of truth for module identity.
- **II. Dependencies** — Go modules provide hermetic builds without extra tooling.
- **V. Build/Release/Run** — Static binaries (`CGO_ENABLED=0`) produce a single artifact. No runtime framework to install.
- **VII. Port Binding** — `net/http` is a complete server; no Tomcat/uWSGI/Passenger equivalent needed.
- **XI. Logs** — `slog` writes structured JSON to stdout by default. No log-routing framework required.

**Requires deliberate pattern choices:**

- **III. Config** — Go has no built-in config framework. Use a Viper instance created with `viper.NewWithOptions(viper.ExperimentalBindStruct())`, env-var binding and typed structs; with BindStruct, `Unmarshal` reads every struct key from the environment even without a default (plain `viper.New()` silently drops env-only keys; verified on v1.21.0). Validate all required values at startup (§15.3) — a misconfigured service should never start.
- **IV. Backing Services** — Define interfaces at the consumer site (§12). Accept connection strings from environment. Swap implementations without code changes.
- **IX. Disposability** — Requires explicit signal handling and ordered shutdown (§13.1). Go does not provide this automatically.

**One tension point:**

- **VIII. Concurrency** — The 12-factor model prescribes horizontal process scaling exclusively. Go adds an internal concurrency dimension via goroutines. Both apply: goroutines for in-process parallelism, K8s replicas for horizontal scaling. They are complementary, not contradictory. Use `errgroup` (§13) for bounded internal concurrency; rely on the orchestrator for scaling out.

---

## Quick Reference: Config Pattern

```go
// Typed config struct — env vars override the optional config file.
type Config struct {
    Port        int        `mapstructure:"port"`
    DatabaseURL Secret     `mapstructure:"database_url"`
    APIKey      Secret     `mapstructure:"api_key"`
    LogLevel    slog.Level `mapstructure:"log_level"`
}

func LoadConfig() (*Config, error) {
    v := viper.NewWithOptions(viper.ExperimentalBindStruct()) // never the global viper.* functions; BindStruct keeps env-only keys
    v.SetEnvPrefix("APP")
    v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
    v.AutomaticEnv()

    // Defaults only for keys that have one; BindStruct already reads env-only keys.
    v.SetDefault("port", 8080)
    v.SetDefault("log_level", "info")

    v.SetConfigName("config")
    v.AddConfigPath(".")
    if err := v.ReadInConfig(); err != nil {
        if _, notFound := errors.AsType[viper.ConfigFileNotFoundError](err); !notFound {
            return nil, fmt.Errorf("read config: %w", err)
        }
    }

    var cfg Config
    // slog.Level decodes from "info" only through the TextUnmarshaler hook
    // (mapstructure is github.com/go-viper/mapstructure/v2).
    hook := viper.DecodeHook(mapstructure.ComposeDecodeHookFunc(
        mapstructure.TextUnmarshallerHookFunc(),
        mapstructure.StringToTimeDurationHookFunc(),
        mapstructure.StringToSliceHookFunc(","), // DecodeHook replaces Viper's defaults
    ))
    if err := v.Unmarshal(&cfg, hook); err != nil {
        return nil, fmt.Errorf("decode config: %w", err)
    }
    if err := validateSecrets(cfg.DatabaseURL, cfg.APIKey); err != nil { // go-standards §15.3
        return nil, err
    }
    return &cfg, nil
}
```

## Quick Reference: Disposability Pattern

The reference implementation is go-standards §13.1 (compiled and lint-checked in tricorder's
`docs/standards/snippets/cmd/server`). Its essentials:

- `signal.NotifyContext` for SIGINT/SIGTERM, and `stop()` right after the first signal so a
  second one force-kills a stuck drain.
- An `http.Server` with `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout` and
  `MaxHeaderBytes`, serving an explicit `ServeMux`.
- The probes and `/metrics` on a second `http.Server`, the admin listener on `:9090` (go-standards
  §14.2). Both ports are bound before either serves, the checker turns Ready only once the main
  listener is bound, and the admin server stops last.
- `Serve` errors other than `http.ErrServerClosed` reach `run` through a channel; no
  fire-and-forget goroutine.
- The shutdown context is `context.WithTimeout(context.WithoutCancel(ctx), grace)`: the signal
  context is already cancelled, and a timeout derived from it drops in-flight requests.

## Quick Reference: Admin Process Pattern

```go
// cmd/myservice/main.go
func main() {
    ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
    root := &cobra.Command{Use: "myservice", SilenceUsage: true}
    root.AddCommand(serveCmd())
    root.AddCommand(migrateCmd()) // same binary, different entry point
    err := root.ExecuteContext(ctx) // handlers read it with cmd.Context() (go-standards §6)
    stop()
    if err != nil {
        os.Exit(1) // Cobra already printed the error
    }
}

// Run as: myservice migrate --direction up
// In K8s: initContainer runs "myservice migrate" before the main container starts.
```

[← Back to README](../../README.md)
