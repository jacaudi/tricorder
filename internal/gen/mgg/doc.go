// Mgg generates the use-modern-go skill's guideline files and the generated block of
// docs/standards/modern-go-guidelines.md from JetBrains' go-modern-guidelines CLI. It
// runs JetBrains' own wrapper, the skill's scripts/run-tool.sh, so the CLI version is
// the one in the skill's scripts/VERSION and nowhere else. This file runs it through
// go generate. The wrapper installs that CLI into ~/.cache/go-modern-guidelines the
// first time, which needs the network.
package main

// use-modern-go is JetBrains' skill, kept byte for byte (see use-modern-go/PROVENANCE.md).
// To take a newer plugin version run `task skills:sync` (internal/gen/mggsync), which
// re-copies the verbatim files from Claude Code's plugin cache. It is deliberately not a
// generate step, since it needs the plugin installed and replaces the scripts.
//
//go:generate go run . ../../skills/use-modern-go ../../../docs/standards/modern-go-guidelines.md
