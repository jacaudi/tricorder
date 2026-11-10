# Provenance

This directory is a copy of the `use-modern-go` skill of JetBrains' `go-modern-guidelines`
plugin, vendored so go-tricorder serves it beside its own skills (Apache-2.0 §4).

- Upstream: https://github.com/JetBrains/go-modern-guidelines, `plugin/skills/use-modern-go/`
- Plugin version: 1.1.1
- CLI version (`scripts/VERSION`): v0.1.1
- Copied from the plugin, unmodified, byte for byte: `SKILL.md`, `scripts/VERSION`, `scripts/run-tool.ps1`, `scripts/run-tool.sh`
- Added here, not upstream files: `LICENSE` (the upstream Apache-2.0 text), this file, and
  `references/`, which `go generate ./...` writes from the CLI's `list` and `explain` output
  by running the skill's own `scripts/run-tool.sh` (`internal/gen/mgg`).
- License: Apache-2.0, in `LICENSE`.
- NOTICE: the upstream repository had no NOTICE file when this was vendored (checked
  2026-11-10). If it adds one, copy it here (Apache-2.0 §4(d)).
- Refresh: `go generate ./...` on a machine with the plugin installed runs `internal/gen/mggsync`,
  which re-copies the files above from the newest installed plugin and rewrites this file, and
  then regenerates `references/`. CI skips that step: `go generate -skip mggsync ./...`.
