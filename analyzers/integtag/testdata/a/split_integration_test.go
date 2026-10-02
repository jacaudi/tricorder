// The report sits on the package keyword, not on the name.

package // want `integration test file lacks a //go:build integration constraint`
a
