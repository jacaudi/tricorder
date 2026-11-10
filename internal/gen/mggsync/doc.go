// Mggsync re-copies the use-modern-go skill from the newest modern-go-guidelines plugin
// installed in Claude Code's plugin cache, so go-tricorder serves JetBrains' skill
// byte for byte. internal/skills/skills.go runs it through go generate under a command
// name of its own, so that CI can skip it: `go generate -skip mggsync ./...`. It needs
// the plugin on the machine, which CI does not have.
package main
