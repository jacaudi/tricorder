# Provenance

This directory is a copy of the `use-modern-go` skill of JetBrains' `go-modern-guidelines`
plugin, vendored so go-tricorder serves it beside its own skills (Apache-2.0 §4).

- Upstream: https://github.com/JetBrains/go-modern-guidelines, `plugin/skills/use-modern-go/`
- Plugin version: 1.1.1
- CLI version (`scripts/VERSION`): v0.1.1
- Copied from the plugin, unmodified, byte for byte, with the sha256 of each:
  - `SKILL.md` d5f4918c97aa4d8bd5ae4df31ab74dea56175248bd432169677c3ff432888f16
  - `scripts/VERSION` 588f5d8e92b8639ca0f92b568a7f881a32531a06112de4bb7705f4fbeede5ae5
  - `scripts/run-tool.ps1` 7bd7bd8c8394e9cdbd290251b143e54639e527d52a1099135f1ba91edb5a677b
  - `scripts/run-tool.sh` a593b2484834fc7d068e7cbe1a09f92b149ed61b9a07556ea50790d95f50a25b
- Added here, not upstream files: `LICENSE` (the Apache-2.0 text; the plugin's own, listed above, if it ships
  one), this file, and `references/`, which `go generate ./...` writes from the CLI's `list` and
  `explain` output by running the skill's own `scripts/run-tool.sh` (`internal/gen/mgg`).
- License: Apache-2.0, in `LICENSE`.
- NOTICE: the plugin's skill directory ships no NOTICE file; `mggsync` fails if it does, so this
  holds for the version above. `mggsync` sees only the plugin cache, not the upstream repository
  root; check that for a NOTICE when taking a new version.
- Refresh: `task skills:sync` (`internal/gen/mggsync`) re-copies the files above from the newest
  installed plugin and rewrites this file; it needs the plugin in Claude Code's plugin cache and is
  not part of `go generate`. Then run `go generate ./...` to regenerate `references/`.
