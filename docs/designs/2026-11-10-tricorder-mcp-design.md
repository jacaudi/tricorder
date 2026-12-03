# tricorder-mcp: serving the skills over MCP (2026-11-10)

Decided by jacaudi, 2026-11-10. It amends Phase 1 §4.4 and Phase 6 D250 (below).

## What ships

- **`internal/skills/`**: three Agent Skills, the source of truth for tricorder's guidance:
  `tricorder-lint` and `go-standards` (hand-written `SKILL.md`; `references/` are byte-for-byte copies of
  `RULES.md` and `docs/standards/*.md`, kept current by `go test -run TestSkillReferencesAreCurrent ./internal/repo -update`) and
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
| `go generate` for the JetBrains references (`internal/gen/mgg`); `task skills:sync` for the verbatim files (`internal/gen/mggsync`) | The skill is JetBrains' own, byte for byte: `SKILL.md` and `scripts/` (`run-tool.sh`, `run-tool.ps1`, `VERSION`), so a host runs the same wrapper the plugin ships, with the user's approval. `mgg` runs that wrapper (`sh scripts/run-tool.sh list` and `explain <id>`) instead of a second pin: the CLI version is `scripts/VERSION` alone. It writes `references/guidelines.md`, one `<id>.md` per guideline and the block of `docs/standards/modern-go-guidelines.md` from one run; `task generate:check` fails CI on drift. The wrapper installs the CLI into `~/.cache/go-modern-guidelines` on its first run (network once). `mggsync` is not a `go:generate` step (amended after review, below): `task skills:sync` re-copies the verbatim files from the newest installed plugin, and `task generate:check` runs plain `go generate ./...`. The server serves the scripts (`.sh` as `text/x-shellscript`) and never runs them. |
| Skill and server in the main module, not a nested `mcp/` module | A nested module needed a `go.work`, a second taskfile, a second lint run and a release flow of its own, to keep the SDK out of `go.mod`. The invariant that mattered is below, and a test holds it. |
| No Viper (a deviation from go-standards §10): `TRICORDER_MCP_ADDR` is read with `os.Getenv` in `cmd/tricorder-mcp/config.go` | The server has one setting, no config file and no default to merge; a Viper instance, a typed struct and a decode hook would be more code than the one `parseAddr` call and would validate nothing more. Move to the §10 pattern when a second setting or a config file appears. |
| `skillserver.HTTPHandler` wraps the SDK handler in `http.CrossOriginProtection` | The base protocol's Streamable HTTP section requires a server to validate `Origin`. A request with a cross-origin `Origin` or `Sec-Fetch-Site` is answered 403; one with neither (a client that is not a browser) is served. The SDK's own `StreamableHTTPOptions.CrossOriginProtection` is deprecated in v1.8.0 in favour of wrapping the handler, and a safe method (GET) always passes. |
| Fatal errors over HTTP are an Error event on stdout; a non-loopback listener logs a Warn | Over HTTP stdout is the event stream (12-factor XI), so a failure that stops the server is a JSON event there (exit status stays non-zero) and not text on stderr. The listener is plaintext with no authentication, so a host beyond loopback is worth a Warn at startup. |

## Amendments from the review

- **`mggsync` is no longer a `go:generate` step.** It is `task skills:sync`, which runs
  `go run ./internal/gen/mggsync internal/skills/use-modern-go`: it builds the new tree beside the
  skill and swaps it in atomically (a failed run changes nothing), records the sha256 of each verbatim
  file in `PROVENANCE.md`, and fails if the upstream skill ships a `NOTICE` file. `task generate:check`
  runs plain `go generate ./...`, so `-skip mggsync` is gone. Refreshing a copied reference is
  `go test -run TestSkillReferencesAreCurrent ./internal/repo -update`: the package comes before the
  custom flag, and `-update ./internal/repo` silently does nothing.
- **The link check reads the Markdown, not the raw text.** `internal/skillserver` strips fenced code
  blocks and code spans before it matches inline links (with an optional title) and link reference
  definitions, so Go such as `m[k](arg)` in a code block is not a link, and a broken definition is.
  It stays a regexp, not a Markdown parser; the ceiling is in the code.
- **A file whose name does not make a plain `skill://` URI is an error from `New`**: a space, `#`, `?`,
  `%` or a non-ASCII character. The SDK panics on a URI it cannot parse; a client would read the others
  as a different path.
- **`TestGoModPins` fails closed.** It derives its limits from golangci-lint's committed `go.mod`
  instead of a hand table that skipped any module it did not list, and it checks the `go` directive.
- **The link check reads only the body after the frontmatter**, takes a reference definition as a
  whole line (so prose such as `[WARNING]: …` is no link), opens no backtick fence on a line that
  has another backtick after the fence, and fails on a fence left open, which would hide every link
  after it. A YAML merge key (`<<`) is refused: it could set a string field to a coerced value.
- **Line endings.** `.gitattributes` keeps `internal/skills/**` byte-exact and checks every other text
  file out with LF, so a copied reference and its source compare equal on any checkout.

## v1 omissions

- **Not every step of go-standards §13.1 applies.** `serveHTTP` stops the listener, drains in-flight
  requests within a 10 second grace and exits (steps 3, 4, 6, 7), and restores default signal handling
  after the first signal so a second one ends a stuck drain. It has no NOT READY state and no drain delay
  (steps 1 and 2): the server is stateless and has no health or readiness endpoint, so there is no probe
  for a load balancer to observe. It has no background work to cancel (step 5). Add a readiness
  endpoint and the first two steps when the server is deployed behind a load balancer that needs them
  (§13.2). Superseded by the restructure design's
  [§3.3](2026-12-01-tricorder-restructure-design.md#33-health-and-drain-for-kubernetes): `/healthz`,
  `/readyz` with a NOT READY state, and `mcp.drain` shipped in #39.
- **No authentication on the HTTP listener**, as above: loopback by default, a Warn off loopback.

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
the host's versions unchanged and no go-sdk package in the binary. The test reads golangci-lint's own
`go.mod`, committed as `internal/repo/testdata/golangci-lint-<golangciVersion>.go.mod`, and holds
every require of ours that it shares at or below golangci-lint's version, and our `go` directive at or
below its; a module golangci-lint does not require cannot be overridden in the host, so it is free.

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
