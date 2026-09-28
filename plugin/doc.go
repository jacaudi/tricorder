// Package plugin registers go-tricorder's analyzers with golangci-lint's
// module plugin system under the linter name "tricorder". golangci-lint
// custom blank-imports this package; registration happens in init.
package plugin
