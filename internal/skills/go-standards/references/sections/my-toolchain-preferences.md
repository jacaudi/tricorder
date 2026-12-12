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
| **HTTP (REST API services)** | [Huma](https://huma.rocks/) | Only for a service whose REST API other services or clients consume: code-first OpenAPI 3.1, RFC 9457 problem details, an oasdiff breaking-change check in CI (§10.5); use `humago` adapter (stdlib) for simple routing, `humachi` adapter (chi) when route groups or layered middleware are needed; built-in Scalar renderer |
| **HTTP (other services)** | stdlib `net/http` `ServeMux` | Every service without such an API, operators included; an explicit `http.NewServeMux()` (§13.1) |
| **API Docs** | [Scalar](https://scalar.com/) | Dark theme; use `github.com/bdpiprava/scalar-go` for non-Huma services (community-maintained; the `scalar-go` on [Scalar's Go page](https://scalar.com/products/api-references/integrations/go)) |

**HTTP decision tree** (§10.5):
- Writing an SDK or library others import → stdlib `net/http` only, no router deps
- Writing a service whose REST API other services or clients consume → Huma, with OpenAPI 3.1, RFC 9457 problem details and an oasdiff breaking-change check; `humago` (stdlib adapter) for simple routing, `humachi` (chi adapter) for complex routing/middleware
- Writing any other service → stdlib `net/http` with an explicit `ServeMux`, no framework
- chi is only used as an adapter underneath Huma, not standalone
- Avoid echo/gin/fiber — framework lock-in, non-stdlib handler signatures

### TUIs (Standard +)

| Concern | Standard | Notes |
|---------|----------|-------|
| **Framework** | [Bubble Tea](https://github.com/charmbracelet/bubbletea) (`charm.land/bubbletea/v2`) | Elm-architecture TUI framework |
| **Components** | [Bubbles](https://github.com/charmbracelet/bubbles) (`charm.land/bubbles/v2`) | Inputs, spinners, progress bars for Bubble Tea |
| **Styling** | [Lip Gloss](https://github.com/charmbracelet/lipgloss) (`charm.land/lipgloss/v2`) | Terminal styling and layout; works standalone for CLIs or with Bubble Tea for TUIs |

---

