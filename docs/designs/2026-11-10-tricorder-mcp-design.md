# tricorder-mcp: serving the skills over MCP (2026-11-10)

Decided by jacaudi, 2026-11-10. It amends Phase 1 §4.4 and Phase 6 D250 (below).

## What ships

- **`internal/skills/`**: three Agent Skills, the source of truth for go-tricorder's guidance:
  `tricorder-lint` and `go-standards` (hand-written `SKILL.md`; `references/` are byte-for-byte copies of
  `RULES.md` and `docs/standards/*.md`, kept current by `TestSkillReferencesAreCurrent -update`) and
  `use-modern-go` (JetBrains' skill, unmodified; `references/` generated, see below). Package `skills`
  embeds them as `skills.FS`.
- **`cmd/tricorder-mcp`**, in the main module, over **`internal/skillserver`**: serves them as the MCP
  Skills extension (`io.modelcontextprotocol/skills`, protocol 2026-07-28): `skills/list`, `skills/get`
  and every file as a `skill://<name>/<path>` resource, with digests computed once at startup.
  stdio by default; Streamable HTTP when `TRICORDER_MCP_ADDR` is set. HTTP listens on loopback unless
  a host is given, is plaintext and has **no authentication in v1**.
- Skills reach agents only through this server. There is no Claude Code plugin.

## Decisions

| Decision | Reason |
|---|---|
| go-sdk v1.8.0 with `mcp.AddReceivingCustomMethod` for `skills/list` and `skills/get` | The SDK has no skills support yet. Switch to its `ext/skills` when go-sdk #1238 lands, and delete the custom methods. |
| `StreamableHTTPHandler` with `Stateless: true` and JSON responses | go-sdk #1506: never `Server.Connect` a streamable server transport directly. The skills are read-only, so no session is needed: a restart loses nothing and replicas need no affinity (12-factor VI, IX). |
| Logs go to stdout as JSON over HTTP, to stderr over stdio | In stdio mode stdout is the protocol channel; a log line there corrupts it. |
| Skills only via MCP; no `.claude-plugin/` | One server, one source, one way to consume it. A plugin would be a second distribution to keep in step with each release. |
| `go generate` for the JetBrains content (`internal/gen/mgg`, `internal/gen/mggsync`) | The skill is JetBrains' own, byte for byte: `SKILL.md` and `scripts/` (`run-tool.sh`, `run-tool.ps1`, `VERSION`), so a host runs the same wrapper the plugin ships, with the user's approval. `mgg` runs that wrapper (`sh scripts/run-tool.sh list` and `explain <id>`) instead of a second pin: the CLI version is `scripts/VERSION` alone. It writes `references/guidelines.md`, one `<id>.md` per guideline and the block of `docs/standards/modern-go-guidelines.md` from one run; `task generate:check` fails CI on drift. The wrapper installs the CLI into `~/.cache/go-modern-guidelines` on its first run (network once). `mggsync` is a second, opt-in `go:generate` step that re-copies the verbatim files from the newest installed plugin; CI runs `go generate -skip mggsync ./...`. The server serves the scripts (`.sh` as `text/x-shellscript`) and never runs them. |
| Skill and server in the main module, not a nested `mcp/` module | A nested module needed a `go.work`, a second taskfile, a second lint run and a release flow of its own, to keep the SDK out of `go.mod`. The invariant that mattered is below, and a test holds it. |

## Amendment of §4.4 and D250

§4.4 allowed two direct requires, D250 three. Both existed to stop a plugin dependency from raising a
version in the `golangci-lint custom` build, since a plugin's versions silently override the host's.
The invariant is the one rule, and `TestGoModPins` now checks it directly: **every require in `go.mod`,
direct or indirect, is either absent from golangci-lint v2.14.0's `go.mod` or at a version no newer than
the one there**, plus the exact pins (x/tools, plugin-module-register, cobra).

Evidence, 2026-11-10. go-sdk v1.8.0's requires against golangci-lint v2.14.0's: go-cmp v0.7.0 = v0.7.0;
x/tools v0.42.0 < v0.50.0; x/sync v0.20.0 < v0.23.0; x/sys v0.41.0 < v0.48.0; jwt, jsonschema-go,
segmentio/encoding, uritemplate, oauth2 and x/time are absent from golangci-lint's. The resulting
`go.mod`: 9 requires shared with golangci-lint (all at its version, except `go.yaml.in/yaml/v3` v3.0.4 <
its v3.0.5) and 11 absent from it. `go version -m bin/custom-gcl` after `task go:gcl:build --force` shows
the host's versions unchanged and no go-sdk package in the binary. The test encodes golangci-lint's
versions of the shared modules as a table; a module missing from it is taken to be absent, so adding a
dependency means looking it up in golangci-lint's `go.mod` (stated in the test).

## Follow-ups

- Decode the frontmatter from the YAML v3 node alone, dropping `sigs.k8s.io/yaml` (the strict parse and
  the node walk both exist today).
- Test that `HTTPHandler` hands its logger to the SDK (the SDK logs only on a failed `Connect`).
- Check `compatibility`'s 500-character limit in the catalog. (The skillserver catalog is the one
  skill validator: `internal/repo` builds it from `skills.FS`, and it checks `name` against the
  directory and every relative link in `SKILL.md`, so the second copy of `yamlTyped` and its drift
  test are gone.)
- Switch to go-sdk's `ext/skills` when #1238 lands.
- Authentication if the HTTP listener is ever exposed beyond loopback: until then TLS and auth belong in
  the ingress in front of it.
