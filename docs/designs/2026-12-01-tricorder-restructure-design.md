# tricorder restructure: one binary, release pipeline, image, chart, examples (2026-12-01)

Status: APPROVED by jacaudi 2026-12-01 (revision 4), with the rulings below; revisions 1–3 went
through the builder check and two design-gate passes.

## 0. Owner rulings (jacaudi, 2026-12-01)

- **D1: Viper v1.21**, chosen knowing the consumer-parsing risk; follow go-standards §10.3 as
  written (`viper.NewWithOptions(viper.ExperimentalBindStruct())`, the go-viper/mapstructure v2
  DecodeHook). Because it overrides golangci-lint's viper v1.12.0 in every consumer's custom-gcl
  build, P2 **proves the effect**: build custom-gcl with the plugin at the P2 branch and at cd7e57b,
  run both against `config/golangci.yml`, `config/fleet-floor.golangci.yml`, the e2e fixtures and
  real fleet configs (nextdns-go, diyddns, stormglass `.golangci.yml`), and compare findings.
  `TestGoModPins` allows exactly viper and only what viper 1.21 forces, documented with the reason
  and the golangci-lint#3205/#3280 history. **If any config's findings or settings change, stop
  before opening P2** and bring the exact diffs. Option A text below is superseded.
- **D2: search the working directory, as §10.3 does** (`SetConfigName("config")`,
  `AddConfigPath(".")`, a missing file is not an error). No `--config` flag.
- **D3: keep `bump-minor-pre-major: true`** (#16 stays v0.8.0).
- **D4: A**, adopt nextdns-operator's `ci.yaml` orchestrator.
- hadolint v2.15.1 approved for a live install in `/tmp/live-tools` (lost on an app-container
  restart).
- Development images `sha-*` and `latest` are published as the references do.
- Topics set as listed **plus `renovate`**; `helm-chart` added after P5. (Done 2026-12-01.)
- Renovate holds (§3.4) follow D1: viper is no longer held at 1.12.0; the hold list is the modules
  golangci-lint pins exactly (cobra, x/tools, plugin-module-register) plus viper, which moves only
  by hand with the `TestGoModPins` allowance.

Base: origin/main cd7e57b (README-standard layout; #22 and #26 merged).
Requested by jacaudi, 2026-12-01. Decisions marked **OWNER Dn** are open; everything else is a
proposal with its reason.

## 1. Intent

The owner asked, verbatim:

1. "move release please to .github and add a renovate, if not already there"
2. "add topics to the repo"
3. "under cmd/ can we just have tricorder be the cmd and mcp and module be actions (cobra/viper)?"
4. "docs should carry the examples and not the config unless that is needed elsewhere"
5. "add deployment examples and config examples for the module as well as the mcp server (both http and stdio)"
6. "the release config from the nextdns operator/radar to be used here plus a container image to run
   the MCP and a oci chart based on bjw-s common (again look to the nextdns operator and radar)"

**Goals.** One `tricorder` binary; release-please config in `.github/`; Renovate; GitHub topics;
an image that runs the MCP server (stdio and HTTP); an OCI Helm chart on bjw-s common; config and
deployment examples under `docs/`; small, separately mergeable PRs.

**Non-goals.** No change to the plugin, its analyzers or what the module rules check. No new MCP
features (authentication, TLS, metrics).

**Anti-goals** (failures even if it works):
- a dependency that overrides golangci-lint's module versions inside consumers' `custom-gcl`
  (design §4.4, `TestGoModPins`);
- a dependency bump that reaches main untested;
- a *release* artifact (git tag, `vX.Y.Z`/`vX.Y`/`vX` image tags, chart version) before the owner
  merges #16 (development images `sha-*` and `latest` are a separate question, §3.5);
- scrubbed names entering from the reference repos;
- a docs layout that reverts the README standard.

## 2. Reference repos (item 6)

The owner said "nextdns operator/radar". Two radars exist:

- **`jacaudi/radar`, branch `feat/radar-go-service`** (worktree
  `~/projects/github/radar/.worktrees/feat/radar-go-service`, head f02d020 on 2026-12-01): the
  only one with release-please under `.github/`, a multi-arch distroless image and a bjw-s common
  5.3.0 chart at `chart/` published to `oci://ghcr.io/jacaudi/charts/radar`. Its `main` has a
  Dockerfile but no `.github/` and no chart; unreleased (manifest `{}`). **This is the radar meant.**
- `stormglass/radar`: a Python sidecar in the stormglass monorepo, built and booted in CI but never
  pushed, no chart, no version of its own. Not the reference.

radar's pipeline is a copy of **nextdns-operator** (radar 8a967a2 "adopt the nextdns-operator
release-please config") that lags it: `ci.yaml`'s `context` lacks `needs: [test]` (nextdns's fix
for "seven silent false greens") and its `ci` gate lacks the skipped-build backstop;
`ci-release.yml` lacks `timeout-minutes` and App-token permission scoping; pins are older; no
Renovate regex manager for the `# renovate:` tool pins. So: **nextdns-operator's workflow files**
plus **radar's deliberate deltas** (release-please files in `.github/`; a chart and Dockerfile for
a stateless HTTP service). Scrub grep of both repos' `.github/`, `chart/`, Dockerfiles, taskfiles:
zero hits.

## 3. Decisions

### 3.1 One binary: `cmd/tricorder` (item 3)

```
tricorder                     root: prints help; --config persistent flag
tricorder mcp                 was tricorder-mcp      stdio; Streamable HTTP when mcp.addr is set
tricorder module [flags]      was tricorder-module   --tags --disable --format --json
tricorder version [--json]    one version command
```

Superseded by §0 (D2): there is no `--config` flag; the config file is searched in the working directory.

- Files: `cmd/tricorder/{doc.go, main.go, config.go, mcp.go, serve.go, module.go, version.go}` with
  tests; each command from a `newXxxCmd()`, no `init()`, no package-level command variables
  (go-standards §6, `cobravar`). `cmd/tricorder-mcp` and `cmd/tricorder-module` are deleted.
- **No shims.** The only present consumer found, `nextdns-go/taskfile.yml:82`, runs a
  `tricorder-module` on PATH pinned to an old go-tricorder version; it is unaffected until it bumps
  (named in that PR's body; that repo is not touched). Released tags keep the old paths working.
- **Exit codes** stay 0 success, 1 failure or module findings, 2 usage error (§6.3). The root has
  `Args: noArgs` and a `RunE` that prints help, so `tricorder bogus` is a usage error (exit 2),
  not cobra's plain "unknown command" (exit 1). Tested.
- **One `reportError`.** JSON `{"message"}` on stdout when the command that ran is in JSON mode,
  the HTTP Error event for a failure of the HTTP server, otherwise `tricorder: <error>` on stderr.
  JSON mode is decided from the **resolved** config, not only the flags: `module` is in JSON mode
  when the resolved format is `json` (flag, env or file). `--json` sets the format to `json` and,
  being a flag, wins over env and file; `--json` together with a different `--format` flag stays a
  usage error. When resolution itself fails (an unreadable `--config`, a bad value), JSON mode falls
  back to the flags alone. An invalid setting is a usage error (exit 2) whether it came from a flag,
  the environment or the file, as a bad `--format` is today. Cost: a root that runs `noArgs`
  loses cobra's "did you mean …?" suggestion for a mistyped subcommand.
- **Finding label stays `tricorder-module`** (`modcheck.ToolName`: the text finding's
  `(tricorder-module)` suffix, SARIF `tool.driver.name`, the e2e line prefix, and the "Enforced by"
  label `enforcedBy: "tricorder-module"` in `internal/repo/generated_test.go:38`). It names the rule
  set, as `(tricorder)` names the plugin's. Renaming it would leave consumers' GitHub code-scanning
  alerts in a stale configuration that stays open until deleted by hand (GitHub docs, "Removing
  stale configurations"). RULES.md keeps the "tricorder-module rules" heading and `TM-` ids; every
  mention of the *command* becomes `tricorder module`.
- Everything that names the commands moves with them: `.taskfiles/go.yml` (`lint` runs
  `go run ./cmd/tricorder module --tags …`; `gcl:build` excludes `cmd/tricorder/**`), e2e
  (`moduleLines` builds `./cmd/tricorder`, runs `module --json`), README, `docs/usage.md`,
  `docs/mcp-server.md`, `docs/development.md` (layout), `docs/skills.md`, RULES.md prose,
  `docs/standards/go-standards.md` §8.5, `internal/skills/tricorder-lint/SKILL.md`, package docs,
  `skillserver` (MCP `Implementation.Name` becomes `tricorder`), and the generated references
  (`go test -run 'TestSkillReferencesAreCurrent|TestRulesTableIsCurrent' ./internal/repo -update`,
  never hand-edited). The consumer line becomes
  `go run github.com/jacaudi/tricorder/cmd/tricorder@vX module --tags …`.

### 3.2 Configuration (item 3)

**OWNER D1 — Viper version** (ruled: v1.21, §0). The owner asked for cobra/viper. go-standards §10.3 prescribes
`viper.NewWithOptions(viper.ExperimentalBindStruct())` and a `go-viper/mapstructure/v2`
DecodeHook, which need Viper ≥ v1.20. That conflicts with this repo's own invariant:

- golangci-lint v2.14.0, v2.15.0 and `main` all require `github.com/spf13/viper v1.12.0` (their
  go.mod line 128). Upstream bumped to 1.13 (golangci-lint#3205, merged 2022-09-11); #3280 (open)
  reports linter settings keys arriving lowercased (revive panics on `allowtypesbefore`), and
  golangci-lint has stayed on 1.12.0 since.
- `internal/repo/pins_test.go` `TestGoModPins`: tricorder may require no module newer than
  golangci-lint does, because Go's minimal version selection makes the plugin's requirement win in
  every consumer's `golangci-lint custom` build. Viper 1.21 would swap the Viper that parses
  consumers' `.golangci.yml`.
- The tricorder-mcp design (2026-11-10) already rejected a nested module for the CLI.

| Option | What it means | Cost |
|---|---|---|
| **A (recommended)**: Viper **v1.12.0**, golangci-lint's own | A `viper.New()` instance in `cmd/tricorder` (never the globals); `SetEnvPrefix("TRICORDER")`, `SetEnvKeyReplacer(strings.NewReplacer(".", "_"))`, `BindEnv` per key (needed without BindStruct; diyddns `internal/config/config.go:365` does the same), flags bound with `BindPFlag`, `Unmarshal` into a `mapstructure`-tagged struct with Viper's default decode hooks (string→duration, string→slice; no direct mapstructure import), then `validate()` joining every error. | Departs from two lines of §10.3 (no `ExperimentalBindStruct`; no go-viper DecodeHook) for a documented reason. Viper 1.12's dependencies are all already in golangci-lint's graph. |
| (A, checked) | Spike on cd7e57b: `go get github.com/spf13/viper@v1.12.0` + `go mod tidy` adds 15 requires, all at or below golangci-lint's; `TestGoModPins` passes (the gate reproduced it); `govulncheck` reports no reachable vulnerability (two module-level ones in old indirect versions: the builder raises those indirects to golangci-lint's versions, never above). | |
| B: no Viper | Keep `os.Getenv` + cobra flags (the 2026-11-10 decision) | Not what the owner asked. |
| C: Viper v1.21 in a nested module `cmd/tricorder/go.mod` | Full §10.3 | Second module, `go.work`, second tag line (`cmd/tricorder/vX`), release-please monorepo; rejected once. |
| D: Viper v1.21 in the main module | Full §10.3 | Fails `TestGoModPins`; changes Viper in every consumer's custom-gcl (#3280). Not acceptable. |

Settings: today's, plus the drain the chart needs.

| Key | Env | Flag | Default | PR |
|---|---|---|---|---|
| `mcp.addr` | `TRICORDER_MCP_ADDR` (name unchanged) | — | "" = stdio | P2 |
| `mcp.drain` | `TRICORDER_MCP_DRAIN` | — | `0s` | P3 |
| `module.tags` | `TRICORDER_MODULE_TAGS` | `--tags` | none | P2 |
| `module.disable` | `TRICORDER_MODULE_DISABLE` | `--disable` | none | P2 |
| `module.format` | `TRICORDER_MODULE_FORMAT` | `--format` | `text` | P2 |

Precedence flag > env > file > default (§10.3). Tests clear every `TRICORDER_*` variable
(`t.Setenv` to empty) so the developer's environment cannot change results; one test sets an
env-only nested key and asserts it decodes (§10.3's loud-failure test).

**OWNER D2 — config file discovery** (ruled: search `.`, §0). §10.3's snippet searches `config.yaml` in `.`.
`tricorder module` runs in *consumers'* repositories, where an unrelated root `config.yaml` is
common and would be read silently. **Recommended: explicit `--config <file>` only**, a persistent
root flag (§6 lists `--config` as a global concern; `persistflag` allows it), read with
`SetConfigFile`; no search path. Option B: the §10.3 search as written.

### 3.3 Health and drain for Kubernetes

go-standards §13.1/§13.2: for Kubernetes, readiness goes NOT READY before draining. Today
`serveHTTP` skips §13.1 steps 1–2 "because the server exposes no health endpoint". With a chart
those steps apply. In HTTP mode only: `GET /healthz` (200 while the process serves) and
`GET /readyz` (200 while ready, 503 from the first signal); on the signal, readiness flips, the
server waits `mcp.drain`, then calls `Shutdown` with the existing 10 s grace. Default `0s` keeps a
local Ctrl-C instant; the chart sets `5s`. Both endpoints sit beside `/mcp` on the mux, outside
the MCP handler and its cross-origin check, and serve no data.

### 3.4 Release config, Renovate, CI (items 1 and 6)

**Release-please.** `release-please-config.json` → `.github/release-please-config.json`,
`.release-please-manifest.json` → `.github/.release-please-manifest.json` (radar's layout), with
nextdns-operator's settings: `include-component-in-tag: false`,
`pull-request-title-pattern: "chore: release ${version}"`, `include-v-in-tag: true` and its
`changelog-sections` (`docs`, `chore`, `style`, `test`, `build`, `ci` hidden; `deps` visible),
keeping tricorder's `extra-files`. Every reader of the two files moves: `release.yml` inputs,
`internal/repo/pins_test.go` (`TestSkillVersionsFollowRelease` and the config read),
`internal/skillserver/server_test.go:358` (reads the manifest), `docs/roadmap.md` "Releasing";
later `ci-build.yml`'s "Verify the checkout" step reads the `.github/` path (as radar's does).

**OWNER D3 — `bump-minor-pre-major`.** nextdns-operator and radar set `false` (the fleet setting:
the next breaking change cuts v1.0.0). tricorder has `true`. P2 removes `cmd/tricorder-module` and
`cmd/tricorder-mcp`, a breaking change that Conventional Commits says to mark (`feat!`).

| Option | #16 becomes | Consequence |
|---|---|---|
| **A (recommended)**: keep `true` | v0.8.0 | SemVer 2.0.0 §4: anything may change in 0.y. 1.0 stays a deliberate declaration (§5). |
| B: fleet `false` | v1.0.0 | Every later `feat!` cuts v2.0.0, v3.0.0…; Go requires the module path `github.com/jacaudi/tricorder/v2` from v2 on, and release-please rewrites neither `go.mod` nor imports, so `go run …/cmd/tricorder@v2.0.0` and the plugin pin in `custom-gcl.yml` fail ("module path must match major version") until someone does the /v2 migration by hand. |

**Renovate.** `.github/renovate.json` (the onboarding path of `jacaudi/renovate-config:base`)
arrives **with branch CI in P4, not before**: before CI exists no check runs on a Renovate PR.
Content: `extends` `base`, `go`, `helm` (nextdns-operator's set, minus `kubernetes`: no k8s
libraries here); its `deps:` commit prefix (bumps cut a patch, matching the visible `deps`
section); its `# renovate: datasource= depName=` regex manager (tool pins in the copied setup
action and `ci-chart.yml`); its rule grouping golangci-lint and govulncheck with the Go toolchain;
and three tricorder rules:

- `ignorePaths` written out in full, because a repo-level `ignorePaths` replaces the preset's list
  (`mergeable: false`): `**/node_modules/**`, `**/bower_components/**`, `**/vendor/**`,
  `**/examples/**`, `**/__tests__/**`, `**/test/**`, `**/tests/**`, `**/__fixtures__/**`,
  `**/testdata/**`. `config:recommended`'s `:ignoreModulesAndTests` misses `testdata/`, and about
  200 fixture `go.mod` files (e2e `depban` pins banned libraries on purpose) would otherwise get
  bump PRs; `**/examples/**` keeps Renovate off `docs/examples` (release-please owns those pins).
- `allowedVersions` holds the `go-toolchain` group's `toolchain` line to `1.27.x` (golangci-lint
  is bumped by hand; a go1.28 bump would turn the whole group red until it is).
- `enabled: false` for the modules golangci-lint pins exactly or that `TestGoModPins` caps:
  `github.com/spf13/viper`, `github.com/spf13/cobra`, `golang.org/x/tools`,
  `github.com/golangci/plugin-module-register` (bumped by hand with a golangci-lint bump, as
  `pins_test.go` documents). Any other bump that crosses golangci-lint's version fails
  `TestGoModPins` in CI and stays unmerged.
- **No `automerge` preset until `ci` is a required status check** (today branch protection requires
  none; Renovate's docs warn platform automerge can then merge failing PRs). Automerge is P7, a
  one-line PR the owner asks for after making `ci` required.

Renovate here appears to be the owner's self-hosted instance (nextdns's config cites
`RENOVATE_ALLOWED_COMMANDS` in home-ops `renovate-system`); it must be told to cover
`jacaudi/tricorder` (owner's side).

**OWNER D4 — branch CI.** The repo has no CI today; its one workflow, `release.yml`, runs
release-please on main. Both references run everything from one orchestrator, `ci.yaml`, on every
branch push (deliberately not `pull_request`, to avoid double runs):
`test` (`task ci`) → `context` (open PR or main?) → `build` (multi-arch image) → `smoke` →
`release` (release-please, main only) → `release-image` → `release-smoke` → `release-chart`, with
one required check `ci`.

| Option | What it means | Consequence |
|---|---|---|
| **A (recommended)**: adopt nextdns-operator's `ci.yaml`, `ci-test.yml`, `ci-build.yml`, `ci-smoke.yml`, `ci-release.yml`, `ci-chart.yml`, `release-republish.yml`, `.github/actions/setup/{action.yml,detect.sh}` and `.hadolint.yaml`; `.github/` release-please paths; delete `release.yml` | Branch pushes run `task ci`; PR branches and main build and smoke the image; releases publish image then chart | release-please on main now waits for test, build and smoke to pass on main: a red main stops #16 updating until fixed. The owner adds `ci` as the required check. |
| B: release only | Keep release-please on push to main; add release-image and release-chart jobs after it | No check on any branch or Renovate PR; Renovate bumps are merged by hand after a local `task ci`, and automerge is never enabled. |

**Toolchain for CI (gate B1).** `go.mod` says `go 1.26.0` and has no `toolchain` line, so
setup-go would install Go 1.26.0. On it `task ci` fails: 53 testdata modules declare
`go 1.27`, which a 1.26-built type checker refuses, and govulncheck reports the standard-library
fixes after 1.26.0. P4 adds `toolchain go1.27.4` (the pod's Go; a `toolchain` line affects only
this module's own builds, never consumers, and `checkPins` reads only the `go` directive).

### 3.5 Image (item 6)

- `Dockerfile` (radar's shape): `FROM --platform=$BUILDPLATFORM golang:1.27 AS builder`
  (matches the toolchain line), `GOTOOLCHAIN=local`, `CGO_ENABLED=0`, cache mounts,
  `go build -trimpath -ldflags "-s -w -X main.version=… -X main.commit=… -X main.date=…"
  -o /tricorder ./cmd/tricorder`; final `gcr.io/distroless/static-debian13:nonroot` (UID 65532,
  CA certificates; 12-factor mapping V: scratch or distroless). `ENTRYPOINT ["/tricorder"]`,
  `CMD ["mcp"]`, `EXPOSE 8080`. No `HEALTHCHECK`: the default stdio mode has nothing to probe;
  Kubernetes uses the HTTP probes. OCI labels come from `docker/metadata-action` in `ci-build.yml`.
- `ghcr.io/jacaudi/tricorder`, `linux/amd64,linux/arm64`; tags `sha-*` on PR branches and main,
  `latest` on main, `vX.Y.Z`/`vX.Y`/`vX` on release (`ci-build.yml` as copied).
- `.dockerignore`: nextdns-operator's managed block plus `chart/`, `e2e/`, `.superpowers/`.
- The image runs `tricorder mcp`. `tricorder module` needs a Go toolchain to load packages, so it
  is not in the image; its deployment is CI and local use (§3.7).
- stdio: `docker run -i --rm ghcr.io/jacaudi/tricorder:vX mcp`. HTTP on one machine:
  `docker run --rm -e TRICORDER_MCP_ADDR=0.0.0.0:8080 -p 127.0.0.1:8080:8080 …` (the MCP transport
  spec: a locally run server SHOULD bind localhost; the container listens on all of its own
  interfaces, and the host publishes it on loopback only).
- **Development images.** As in both references, a branch with an open PR and every main push
  publish `sha-*` (and `latest` on main). Only the release path pushes semver tags and the chart.
- **GHCR visibility.** GitHub creates a new user-scoped package **private**. After the first push
  the owner sets `ghcr.io/jacaudi/tricorder` and `ghcr.io/jacaudi/charts/tricorder` to public, or
  anonymous `docker run`, `helm pull` and Flux fail (today `jacaudi/tricorder` returns DENIED;
  nextdns-operator's image and chart pull anonymously).

### 3.6 Chart (item 6)

`chart/` at the repository root, as both references (also outside the `*/charts/*` exclusion in
`.taskfiles/repo.yml`). bjw-s `common` 5.3.0 (latest in the index today) from
`https://bjw-s-labs.github.io/helm-charts`, `Chart.lock` committed, `chart/charts/` gitignored.
`version` and `appVersion` carry `# x-release-please-version`, follow the release in lockstep, and
`chart/Chart.yaml` joins the release-please `extra-files`; a repo test (beside
`TestSkillVersionsFollowRelease`) asserts both equal the manifest. Image tag defaults to
`v<appVersion>`.

Templates follow radar: `common.yaml` loader, `_helpers.tpl`, `_values-controllers.tpl` (one
Deployment, replicas 1, `RollingUpdate`, `args: [mcp]`, env `TRICORDER_MCP_ADDR=0.0.0.0:8080` and
`TRICORDER_MCP_DRAIN=5s`, probes `/readyz` startup+readiness and `/healthz` liveness, read-only
root filesystem, no privilege escalation, all capabilities dropped, requests 10m/32Mi, limit
64Mi, `GOMEMLIMIT=48MiB`; measured peak 17 MB resident serving all 208 resources), `_values-security.tpl` (non-root 65532, seccomp `RuntimeDefault`,
`automountServiceAccountToken: false`, `enableServiceLinks: false`, which also stops a Service
named `tricorder` injecting `TRICORDER_*` variables into the config prefix,
`terminationGracePeriodSeconds: 30` ≥ drain 5 s + grace 10 s), `_values-service.tpl` (one `http`
port), `_values-serviceaccount.tpl`, `_values-ingress.tpl`, `_values-route.tpl` (Gateway API
HTTPRoute), `NOTES.txt` (plaintext, no authentication: put TLS and authentication at the ingress or
gateway; the content is the public skill text, read-only). No ServiceMonitor (no metrics
endpoint). `.helmignore` from nextdns-operator. Published by `ci-chart.yml` to
`oci://ghcr.io/jacaudi/charts/tricorder` only after the release image exists and passed smoke.
CI's `ci-test` uses the runner's Helm 3 while `ci-chart` installs Helm v4.3.2 (as in
nextdns-operator); the local gate uses Helm 4.3.2.

### 3.7 config/ and examples (items 4 and 5)

| File | Decision | Reason |
|---|---|---|
| `config/golangci.yml` | **keep** | Needed where it is: `.golangci.yml` is a symlink to it (tricorder's own lint), e2e reads it 12 times, `internal/repo/deps_test.go`, `scripts/floor-check.sh`; consumers copy it. Docs link to it rather than keep a second copy. |
| `config/fleet-floor.golangci.yml` | **keep** | Input of `task floor:check` (`scripts/floor-check.sh`); not an example. |
| `config/custom-gcl.yml` | **move** → `docs/examples/custom-gcl.yml` | Only consumers use it. Its release pin moves with it: the `extra-files` path and `pins_test.go` follow. |

Examples go in `docs/examples/`, not a root `examples/`: go-standards §2 and tricorder's own
`TM-examplelayout` reserve `examples/` for runnable `package main` programs.

- **module**: `custom-gcl.yml` (moved); `tricorder.yaml` (the config file: `module.*`, `mcp.*`);
  `taskfile.yml` snippet and `github-actions.yml` job (`bin/custom-gcl run` and
  `go run …/cmd/tricorder@vX module --format sarif` with the SARIF upload).
- **MCP stdio**: `mcp.json` for the binary on PATH (no version in it); the container form
  (`docker run -i --rm …:vX mcp`) as a fenced block in `docs/mcp-server.md`.
- **MCP HTTP**: `docker run` in `docs/mcp-server.md`; `helm-values.yaml` (ingress and HTTPRoute
  commented); `flux.yaml` with an `OCIRepository` and `HelmRelease` for
  `oci://ghcr.io/jacaudi/charts/tricorder`.
- **tricorder's own version pins in examples:** release-please owns them (Renovate's ignore list
  skips `**/examples/**`). A *tricorder* pin (`github.com/jacaudi/tricorder…@vX.Y.Z`,
  `ghcr.io/jacaudi/tricorder:vX.Y.Z`, the `custom-gcl.yml` plugin `version:`, the chart `version:`
  in Flux and Helm examples) may appear only in a YAML file with an inline
  `# x-release-please-version` marker, or in Markdown inside `x-release-please-start-version`/`end`
  markers, and each such file is in `extra-files`. JSON examples carry no version. A repo test
  (extending `TestReadmePinsAnnotated`) scans `README.md`, `docs/usage.md`, `docs/mcp-server.md`,
  `docs/deployment.md` and `docs/examples/**` for those tricorder pin forms only and fails on an
  unmarked one. Third-party pins in examples (`actions/checkout@<sha> # v7.0.1` and the like)
  follow the repo's own workflow style and are not release-please's.
- **Checked, not just written:** a test loads `docs/examples/tricorder.yaml` through the real
  config loader; `mcp.json` parses; an `examples:check` task in `.taskfiles/tricorder.yml` (flattened,
  so `task examples:check`; not the fleet-managed `repo.yml`) runs `task: :repo:chart:deps` first,
  then `helm template` with `docs/examples/helm-values.yaml`, and `task ci` runs it after `repo:ci`.
- Pages: `docs/usage.md` (module, config), `docs/mcp-server.md` (both transports, container,
  chart), new `docs/deployment.md`; README Quick Start, Features, How It Works table and
  Documentation groups updated in the README-standard layout (no "Project" group).

### 3.8 Topics (item 2)

One command, after the owner's go:
`gh repo edit jacaudi/tricorder --add-topic go,golang,linter,golangci-lint,golangci-lint-plugin,static-analysis,go-analysis,code-quality,mcp,mcp-server,model-context-protocol,agent-skills`
and `--add-topic helm-chart` once the chart PR merges. Not `renovate`: that topic describes a
Renovate tool or preset, which this repo is not. Reversible with `--remove-topic`.

## 4. PRs, in merge order

Each is based on main after the previous one merges; each stops for the owner's "merge NN".

| # | Branch | Content | Size |
|---|---|---|---|
| P1 | `ci/release-please-github` | release-please files to `.github/` with nextdns-operator's settings (D3); `release.yml` inputs; `pins_test.go`, `skillserver/server_test.go`, roadmap "Releasing". | small |
| P2 | `feat/tricorder-cmd` | §3.1, §3.2 (D1, D2): `cmd/tricorder`, delete the two commands, taskfiles, e2e, RULES.md, SKILL.md, docs pages, regenerated references; this design under `docs/designs/`. `feat!`. | medium |
| P3 | `feat/mcp-health` | §3.3: `/healthz`, `/readyz`, `mcp.drain`, tests (goleak). | small |
| P4 | `ci/image-pipeline` | §3.4 D4 + §3.5: workflows (all but `ci-chart.yml`) and setup action, `toolchain go1.27.4`, Dockerfile, `.dockerignore`, `.hadolint.yaml`, `task smoke` (image: `version`; HTTP boot, `/healthz`, `/readyz`, an MCP `initialize` POST), `.github/renovate.json` (no automerge). | medium |
| P5 | `feat/chart` | §3.6: `chart/`, `ci-chart.yml` and the `release-chart` job, `extra-files` entry, chart version test. | medium |
| P6 | `docs/examples` | §3.7: `config/custom-gcl.yml` move, examples, their checks, docs pages, README. | medium |
| P7 | `ci/renovate-automerge` | `automerge` preset; only after the owner makes `ci` a required check. | one line |
| — | — | §3.8 topics. | — |

**Release PR #16.** release-please finds its open PR by the `autorelease: pending` label, then the
head branch `release-please--branches--main` (release-please `manifest.ts`); not by config path.
It rewrites that PR only when the generated body differs from the current one
(`maybeUpdateExistingPullRequest`); otherwise it logs "remained the same" and leaves title, branch
and files alone. P1 adds no visible commit (`ci:` is hidden), so unless the UTC date in the body has
changed, the push after P1 leaves #16 stale: old title "chore(main): release 0.8.0", the manifest
edit at the root path, and (already, from main's runs on 2026-12-01) a README that predates #22.
Merging #16 in that state would fail: the new title pattern cannot parse the old title, no tag is
cut, and later runs abort on "untagged, merged release PRs outstanding". **So #16 must not be
merged until it shows the title "chore: release 0.8.0".** P2's `feat!` commit changes the body,
so the push after P2 rewrites #16 with the new title, the `.github/` manifest path and current
files. It stays 0.8.0 (D3 A). After P4 release-please runs only when main's test, build and smoke pass.
Nothing is tagged or published as a release until the owner merges #16; that merge publishes the
image, then the chart.

## 5. Proof per PR

TDD red-then-green for new code; `sr-eng-review` (claude-agent/opus), findings resolved. Gate on a
fresh `git clone --no-local` and on the worktree: `task ci`, e2e, self-lint after
`task go:gcl:build --force`, the module check (`go run ./cmd/tricorder-module --tags
integration,e2e` in P1; `go run ./cmd/tricorder module --tags integration,e2e` from P2 on).
P4/P5 also: image built through podman remote, `tricorder mcp` started from it in stdio and HTTP;
`helm lint`, `helm template`, kubeconform; actionlint, zizmor. PR URL, SHAs, GitHub signature
verification, scrub check. One follow-up issue per PR.

## 6. Needs the owner

1. **D1** Viper version — recommend A, v1.12.0 (golangci-lint's).
2. **D2** config file discovery — recommend explicit `--config` only.
3. **D3** `bump-minor-pre-major` — recommend keep `true` (#16 stays 0.8.0; avoids /v2 paths).
4. **D4** branch CI — recommend A (nextdns-operator's orchestrator); then add `ci` as the required
   check (his setting), which unlocks P7 automerge.
5. **hadolint** v2.15.1 (the reference setup action's pin) into `/tmp/live-tools`: from P4, `task ci`
   runs `repo:docker`, which needs it; not in /etc/ode/tools.md, so installing needs approval. It is
   gone after an app-container restart.
6. **Development images** (`sha-*`, `latest`) pushed from PR branches and main before a release:
   default yes, as the references.
7. **After the first push:** make both GHCR packages public.
8. **Renovate:** point the self-hosted Renovate at `jacaudi/tricorder`.
9. **Go for the topics edit.**

## 7. Left to the builder

Test names and file splits inside `cmd/tricorder`; the smoke script's wording; values comments.

## 8. Could not verify

- That GHCR accepts the chart push to `ghcr.io/jacaudi/charts` with this repo's `GITHUB_TOKEN`
  (nextdns-operator does it; first proven at the first release after #16).
- That `task ci` passes on `ubuntu-latest` beyond the toolchain fix (network clone of
  golangci-lint, `npx` markdownlint, the JetBrains CLI install in `generate:check`, Helm 3 with
  bjw-s 5.3.0, run time); first proven by P4's branch run.
- How Renovate automerge interacts with required signatures and linear history.
- That `enabled: false` also stops Renovate's vulnerability-alert PRs for the four held modules.
- Memory under many concurrent HTTP requests (measured sequentially only).
