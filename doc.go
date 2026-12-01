// Package tricorder is tricorder's module root. It holds no library code and is
// the only Go file here. The golangci-lint plugin is package plugin; cmd/tricorder
// holds the command, with tricorder module (the whole-module checks) and tricorder mcp
// (the MCP server for the skills); everything else is under internal/: the analyzers, the
// module-wide rules, the skills and their server, the generator for the JetBrains
// guidance, and the tests that check the repository itself (internal/repo).
package tricorder
