package skills

import "embed"

// use-modern-go is JetBrains' skill, served byte for byte (see use-modern-go/PROVENANCE.md).
// Two generators keep it so. Both run under `go generate ./...`, in this order.
//
// mggsync re-copies SKILL.md and scripts/ from the newest modern-go-guidelines plugin
// installed in Claude Code's plugin cache. It needs that plugin on the machine, so it is
// opt-in: CI runs `go generate -skip mggsync ./...` (task generate:check), and the name
// mggsync is what -skip matches.
//
//go:generate go run github.com/jacaudi/tricorder/internal/gen/mggsync use-modern-go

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
