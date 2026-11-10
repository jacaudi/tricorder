package skills

import "embed"

// use-modern-go is JetBrains' skill, served byte for byte (see use-modern-go/PROVENANCE.md).
// To take a newer plugin version run `task skills:sync` (internal/gen/mggsync), which
// re-copies the verbatim files from Claude Code's plugin cache. It is deliberately not a
// generate step, since it needs the plugin installed and replaces the scripts below.
//
// mgg runs the skill's own scripts/run-tool.sh to write use-modern-go/references/ and the
// generated block of docs/standards/modern-go-guidelines.md. The wrapper installs the CLI
// version in scripts/VERSION into ~/.cache/go-modern-guidelines the first time, which
// needs the network and a Go toolchain.
//
//go:generate go run github.com/jacaudi/tricorder/internal/gen/mgg use-modern-go ../../docs/standards/modern-go-guidelines.md

// FS holds every file of every skill, rooted at internal/skills/: <skill>/SKILL.md,
// <skill>/references/..., and use-modern-go's scripts/.
//
//go:embed tricorder-lint go-standards use-modern-go
var FS embed.FS
