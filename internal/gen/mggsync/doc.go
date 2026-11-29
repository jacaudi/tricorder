// Mggsync re-copies the use-modern-go skill from the newest modern-go-guidelines plugin
// installed in Claude Code's plugin cache, so go-tricorder serves JetBrains' skill
// byte for byte, and records the sha256 of each copied file in the skill's PROVENANCE.md.
// `task skills:sync` runs it. It is not a go:generate step: it needs the plugin on the
// machine, and it replaces the vendored scripts that the generators then run. It builds
// the new tree beside the skill and swaps it in, so a failed run changes nothing.
package main
