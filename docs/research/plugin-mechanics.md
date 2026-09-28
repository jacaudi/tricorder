> **Provenance:** research report produced 2026-09-27 during go-tricorder design (Go 1.27.1, golangci-lint 2.13.2 local; target v2.14.0). Paths under `/tmp/claude-501/...scratchpad/` referenced below were throwaway and no longer exist; re-run the described commands to reproduce.

## Recommendation

1. **Put the analyzers in their own Go module, with a thin plugin package on top.** Each analyzer lives in a plain `analysis.Analyzer` package. A separate `gclplugin` package calls `register.Plugin`. A `cmd/<tool>` binary calls `multichecker.Main(...)`. That one analyzer code base then runs in three places, all shown working in the spike:
   - inside a custom golangci-lint binary
   - standalone (`tool ./...`, and `tool -fix ./...` applies fixes)
   - through `go vet -vettool=$(which tool)` (the multichecker binary speaks the unitchecker protocol, so a separate unitchecker binary isn't needed)
2. **Use the golangci-lint Module Plugin System.** Build with `golangci-lint custom` from `.custom-gcl.yml` and set `type: module` in `.golangci.yml`. The docs label the Go Plugin System (`-buildmode=plugin` `.so`) "not recommended". Its build requirements are brittle:
   - `CGO_ENABLED` is required.
   - The plugin and golangci-lint must be built for the same environment.
   - Every dependency version shared with golangci-lint must match exactly.
3. **Before writing an analyzer, check whether a built-in linter already covers the rule.**
   - `modernize` is built into golangci-lint 2.13.2 and already flags `interface{}` → `any` (I ran it on the fixture: 3 hits).
   - `forbidigo` handles "ban this identifier". With `analyze-types: true` it matches through import renames: it caught `f.Println` where `fmt` was imported as `f`.
   - ruleguard (via gocritic) handles AST pattern rules with auto-fixes and needs no Go plugin build. It still works in 2.13.2, but **its version gating is broken there** (gotcha 4). The ruleguard repo was last pushed 2025-09, so it is barely maintained.
   - Write a hand-written analyzer only when you need types, flow, version gating or configuration.
4. **Gate idioms on the Go version per file** using `pass.TypesInfo.FileVersions[file]` and the stdlib `go/version` package (`version.Compare(version.Lang(v), "go1.18") >= 0`). Treat a missing entry as "don't report". The modernize analyzers in x/tools do the same thing: `modernize.filesUsingGoVersion` calls the internal `analyzerutil.FileUsesGoVersion`, which returns `!versions.Before(fileVersion, v)` and `false` when there is no entry. Those helpers live in `internal/`, so you can't import them; copy the pattern. It needs `register.LoadModeTypesInfo`. Under `LoadModeSyntax` golangci-lint skips type checking entirely, so `pass.TypesInfo` and `pass.Pkg` are nil (from the loader source).

**Versions:** latest x/tools is v0.50.0; golangci-lint 2.13.2 is built on x/tools v0.49.0 and go 1.26.0; plugin-module-register is v0.1.2. golangci-lint v2.14.0 came out 2026-09-24.

## Module plugin API (verified from source)
- `register.Plugin(name string, New func(conf any) (register.LinterPlugin, error))`.
- A `LinterPlugin` has `BuildAnalyzers() ([]*analysis.Analyzer, error)` and `GetLoadMode() string`. The load mode is `register.LoadModeSyntax` ("syntax") or `register.LoadModeTypesInfo` ("typesinfo"); anything else falls back to typesinfo.
- `register.DecodeSettings[T](settings)` round-trips the settings through JSON with `DisallowUnknownFields`, so a typo fails loudly. Verified: `plugin(anylint): newPlugin decoding settings: json: unknown field "mesage"`.
- golangci-lint looks up `register.GetPlugin(<key under linters.settings.custom>)`. That key must equal the registered name. All analyzers from one plugin appear as one linter with that name.
- **Local `path:` modules work**, absolute or relative (verified relative). Under the hood `golangci-lint custom` does:
  1. `git clone --branch <version> --depth 1 https://github.com/golangci/golangci-lint.git`
  2. writes `cmd/golangci-lint/plugins.go` with blank imports of the plugins
  3. runs `go mod edit -replace` for `path:` plugins, or `go get module@version` otherwise
  4. runs `go mod tidy`, then `go build`
- It needs git and network access.

## Spike commands (throwaway)
Directory: `/tmp/claude-501/-tmp-spike-go-lint/22482401-cfad-4f66-bc41-bf9df9229df1/scratchpad/mechanics`

```
cd anylint && go test -v ./...        # both analysistest tests PASS; flipping go117→1.18 makes the gated test FAIL (checked)
cd .. && golangci-lint custom -v      # took 8.9s wall with a warm module cache -> bin/custom-gcl (42 MB); cold time not measured
cd fixture && ../bin/custom-gcl run ./...
  modern/buildtag.go:6:15: use any instead of interface{} (spike) (anylint)
  modern/modern.go:3:13: ... (anylint)   modern/modern.go:5:20: ... (anylint)   -> 3 issues, exit 1
cd ../fixture-old && ../bin/custom-gcl run ./...    -> 0 issues   (go.mod says go 1.17: the gate works)
go build -o bin/anylint ./anylint/cmd/anylint; bin/anylint ./...  -> 4 diagnostics, exit 3
go vet -vettool=$PWD/bin/anylint ./...  -> the same 4, exit 1; fixture-old -> exit 0
anylint -fix ./...  and  custom-gcl run --fix ./...  -> both rewrote interface{} to any (checked with diff)
```

`.custom-gcl.yml`:
```yaml
version: v2.13.2
name: custom-gcl
destination: ./bin
plugins:
  - module: 'example.com/anylint'
    import: 'example.com/anylint/gclplugin'
    path: ./anylint
```

`.golangci.yml`:
```yaml
version: "2"
linters:
  default: none
  enable: [anylint]
  settings:
    custom:
      anylint:
        type: module
        description: flags interface{} -> any, gated on file Go version
        original-url: example.com/anylint
        settings:
          message: "use any instead of interface{} (spike)"
```

Tests use `analysistest.TestData()+"/go118"`. That directory has its own `go.mod`, so `Run` treats it as a module root; without a `go.mod` it expects the GOPATH-style `testdata/src/<pkg>` layout. `RunWithSuggestedFixes` compares the fixed output against `a.go.golden`. Expectations are written as ``// want `regexp` `regexp` `` on the flagged line.

## Gotchas (all observed)
1. **The stock golangci-lint binary fails hard on a config that names a module plugin:** `plugin "anylint" not found`. CI, editors and pre-commit all have to use the custom binary.
2. **Dependency versions from the plugin silently win.** A plugin requiring x/tools v0.50.0 bumped the custom binary's x/tools from v0.49.0 to v0.50.0 without any warning (checked with `go version -m`). Pin the plugin's x/tools and go directive to at most golangci-lint's own (`go mod init` defaulted to `go 1.27.1`; I set it to `go 1.25.0`).
3. **golangci-lint's defaults hide diagnostics.** `uniq-by-line` defaults to true and `max-same-issues` defaults to 3, which hid one of the 4 hits. Use `--uniq-by-line=false --max-same-issues=0` to see everything.
4. **gocritic's ruleguard never passes a Go version**, so `m.GoVersion()` filters always pass. The rule still fired with `go 1.17` in go.mod after `golangci-lint cache clean`. Source: `ruleguard_checker.go` in go-critic v0.14.4 builds its `RunContext` without a `GoVersion`, and ruleguard treats an unset version as "any". So ruleguard can't be used for version-gated idioms under golangci-lint.
5. **ruleguard rules files need the dsl module in your go.mod** (`go get github.com/quasilyte/go-ruleguard/dsl@v0.3.23`); without it the linter errors with "could not import ...dsl".
6. **A `//go:build go1.17` line can't lower a file below go1.21.** go/types clamps it with `versionMax(fileVersion, go1_21)`. Only the go.mod `go` line gates features older than 1.21.

Not verified: whether `//nolint:anylint` works for plugin linters, and how long a cold `golangci-lint custom` build takes.

## Files
- `.../mechanics/anylint/anylint.go`, `gclplugin/plugin.go`, `cmd/anylint/main.go`, `anylint_test.go`, `testdata/`
- `.../mechanics/.custom-gcl.yml`, `fixture/.golangci.yml`, `fixture-old/`, `fixture-rg/` (ruleguard and forbidigo config, plus `ruleguard/rules.go`)

**Sources:** golangci-lint main-branch docs (`docs/content/docs/plugins/*.md`, `.custom-gcl.reference.yml`), `pkg/commands/internal/builder.go`, and the v2.13.2 sources `pkg/lint/lintersdb/builder_plugin_module.go`, `pkg/goanalysis/runner_loadingpackage.go`, `pkg/config/loader.go` and `.golangci.reference.yml`. Also `plugin-module-register` `register/register.go`, `example-plugin-module-linter`, `go doc` for analysistest/unitchecker/multichecker at x/tools v0.49.0, x/tools modernize and `internal/versions` sources, and Context7 (pkg.go.dev x/tools). The golangci-lint.run WebFetch failed, so I read the raw docs from GitHub instead. I didn't use the critical-thinking tool; this was research with no irreversible actions, so I reasoned directly.
