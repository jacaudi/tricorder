# MCP Server

This page is the reference for `tricorder mcp`: how to run it, its settings, and what it serves.

`tricorder mcp` serves the [skills](skills.md) to MCP clients as the MCP Skills extension
(`io.modelcontextprotocol/skills`, protocol 2026-07-28) defines. It is a command of
[`cmd/tricorder`](../cmd/tricorder/), built on the official Go SDK
(`github.com/modelcontextprotocol/go-sdk` v1.8.0), with the skills read from `skills.FS`.
`task go:build` writes `bin/tricorder`, or install it with
`go install github.com/jacaudi/tricorder/cmd/tricorder@vX.Y.Z`.

**stdio**, the default. A client starts the binary and speaks MCP over its stdin and stdout; the
logs go to stderr, so stdout carries only the protocol:

```bash
claude mcp add tricorder -- /path/to/bin/tricorder mcp
```

SIGINT or SIGTERM ends the session once the calls in flight finish; a second signal ends the
process at once.

Other clients take [`examples/mcp.json`](examples/mcp.json). [Deployment](deployment.md) runs the
server as a container or on Kubernetes.

**Streamable HTTP**, when `TRICORDER_MCP_ADDR` (`mcp.addr`) is set. The endpoint is `/mcp`, stateless: each
request stands alone, so a restart loses nothing and replicas need no affinity. The logs go to
stdout as JSON. Beside it, `GET /healthz` answers `200 ok` while the process serves (a liveness
probe) and `GET /readyz` answers `200 ok` while the server is ready and `503 draining` from the first
signal (a readiness probe), both as `text/plain`.

```bash
TRICORDER_MCP_ADDR=8787 bin/tricorder mcp
claude mcp add --transport http tricorder http://127.0.0.1:8787/mcp
```

| Environment variable | File key | Meaning |
|---|---|---|
| `TRICORDER_MCP_ADDR` | `mcp.addr` | Unset: serve stdio. `8787` or `:8787`: listen on `127.0.0.1:8787`, loopback only. `host:port`: listen on that host. A value that is not `[host:]port` with a port of 1 to 65535 is a usage error (exit 2); a port already in use fails at startup (exit 1). |
| `TRICORDER_MCP_DRAIN` | `mcp.drain` | How long HTTP waits after the first signal, with `/readyz` at 503 and `/mcp` still serving, before it stops the listener, so a load balancer can deregister the server. Default `0s`: stop at once. Give it a unit, such as `5s`: a bare number in the config file is nanoseconds; the environment requires a unit, except for `0`. A negative value, or one that is not a duration, is a usage error (exit 2). |

The file keys go in the [config file](usage.md#config-file).

The listener is plaintext and has no authentication. Loopback is the default so the port is
reachable from this machine only; when you expose it with a `host`, the server logs a Warn at
startup, and you should terminate TLS and put authentication in front of it (an ingress or a
proxy). The server rejects a cross-origin browser request (`Origin` or `Sec-Fetch-Site` marks it
cross-origin) with 403, and the SDK rejects a request to a loopback listener whose `Host` header is
not loopback (DNS rebinding). A failure that stops the server is one JSON Error event on stdout,
and the exit status is non-zero. SIGINT or SIGTERM marks the server not ready, waits
`TRICORDER_MCP_DRAIN`, then stops the listener and lets in-flight requests finish for up to 10
seconds; a second signal ends the process at once.

**Listing the skills.** The server declares `capabilities.extensions["io.modelcontextprotocol/skills"]`
and `capabilities.resources` in `server/discover`, and its `instructions` name each skill's
`SKILL.md` URI. A client that implements the extension then calls `skills/list`, which returns one
entry per skill: the `uri` of its `SKILL.md`, its `frontmatter` verbatim as JSON, and a complete
`resources` manifest with each file's `sha256:` digest and size. It reads any file with
`resources/read`; `skills/get` with a `SKILL.md` URI returns one entry. An unknown skill or
resource is error `-32602`. With MCP Inspector:

```bash
npx @modelcontextprotocol/inspector --cli bin/tricorder mcp --method skills/list
npx @modelcontextprotocol/inspector --cli bin/tricorder mcp --method skills/get --uri skill://tricorder-lint/SKILL.md
npx @modelcontextprotocol/inspector --cli bin/tricorder mcp --method resources/read --uri skill://tricorder-lint/references/RULES.md
```

For HTTP, pass `http://127.0.0.1:8787/mcp --transport http` instead of the binary.

The server holds the skills in memory, read from the embedded `skills.FS` at startup; it refuses to
start on a skill whose frontmatter `name` differs from its directory, whose `SKILL.md` links to a
file the skill does not hold (links inside code blocks and code spans are not links), that holds a
file whose name is not a plain `skill://` URI (a space, `#`, `?`, `%` or a non-ASCII character), or
that exceeds the extension's limits (512 files, 16 MiB). It also refuses a frontmatter YAML would coerce: `name`,
`description`, `license`, `compatibility`, `allowed-tools`, every `metadata` value and every key must
read as the string written, so quote a plain `yes`, `0755` or `1.0` (the Agent Skills specification
defines those fields as strings; the repository's own skill test builds the same catalog, so it applies the same rules).
`tricorder-lint` and `go-standards` carry `license: MIT` and `metadata.version`, the tricorder release
they describe without the leading `v` (`X.Y.Z`; a tagged binary reports its tag, `vX.Y.Z`, as
`serverInfo.version`), which release-please sets; `use-modern-go` stays JetBrains' skill without
either field (its license is its bundled `LICENSE`).

**Scripts.** `use-modern-go` ships `scripts/`. They are served and listed in the manifest with their
digests like any other file: `.sh` as `text/x-shellscript`, `.ps1` and `VERSION` as `text/plain`,
`.md` as `text/markdown`. The server only serves; it never runs one, and a host runs a skill's script
only with the user's approval (the extension's security rules).

The Go SDK's dependencies are in this module's `go.mod`, which the golangci-lint plugin build also
reads, and a plugin's dependency versions override the host binary's. The rule is therefore that no
require is newer than golangci-lint's own: `TestGoModPins` holds every require, and the `go`
directive, to the real `go.mod` of the pinned golangci-lint release, committed as
`internal/repo/testdata/golangci-lint-<version>.go.mod` (the name is built from the version constant in
`internal/repo/pins_test.go`, so a bump that forgets the file fails). A module that file lacks is exempt.
There is one allowed exception (owner ruling 2026-12-01): Viper, spf13/cast and subosito/gotenv,
which the config file needs, at exactly the versions in `hostOverrides` in `internal/repo/pins_test.go`.
Its effect on consumers' custom-gcl was measured, with no change in findings, linters or config
verification. How to refresh the pins on a golangci-lint bump is in [`docs/roadmap.md`](roadmap.md),
"Bumping golangci-lint". The reasons and the decisions are in
`docs/designs/2026-11-10-tricorder-mcp-design.md` and
[`designs/2026-12-01-tricorder-restructure-design.md`](designs/2026-12-01-tricorder-restructure-design.md).

[← Back to README](../README.md)
