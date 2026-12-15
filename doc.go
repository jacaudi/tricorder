// Package tricorder is tricorder's module root. It holds no library code and is
// the only Go file here. The golangci-lint plugin is package plugin; cmd/tricorder
// holds the command, with tricorder module (the whole-module checks); everything
// else is under internal/: the analyzers, the module-wide rules, the generator for
// the JetBrains guidance, and the tests that check the repository itself
// (internal/repo). The skills live in agent-plugin/skills/.
package tricorder
