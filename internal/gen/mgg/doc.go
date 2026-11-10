// Mgg generates the use-modern-go skill's guideline files and the generated block of
// docs/standards/modern-go-guidelines.md from JetBrains' go-modern-guidelines CLI. It
// runs JetBrains' own wrapper, the skill's scripts/run-tool.sh, so the CLI version is
// the one in the skill's scripts/VERSION and nowhere else. internal/skills/skills.go
// runs it through go generate. The wrapper installs that CLI into
// ~/.cache/go-modern-guidelines the first time, which needs the network.
package main
