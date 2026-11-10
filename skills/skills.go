package skills

import "embed"

// FS holds every file of every skill, rooted at skills/: <skill>/SKILL.md,
// <skill>/references/..., <skill>/scripts/....
//
//go:embed tricorder-lint go-standards use-modern-go
var FS embed.FS
