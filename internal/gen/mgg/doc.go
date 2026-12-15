// Mgg generates the generated block of agent-plugin/skills/go-standards/references/modern-go-guidelines.md and
// agent-plugin/use-modern-go.lock.json from JetBrains' go-modern-guidelines module,
// downloaded at the commit of JetBrains' use-modern-go plugin release that skillCommit
// names. The CLI version is the one in that commit's skill scripts/VERSION and nowhere
// else. This file runs it through go generate, which needs the network the first time.
// To take a newer plugin release, set skillCommit to its commit and run `task generate`.
package main

//go:generate go run . ../../../agent-plugin/skills/go-standards/references/modern-go-guidelines.md ../../../agent-plugin/use-modern-go.lock.json
