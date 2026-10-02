// Either tag builds this file, so plain go test -tags e2e runs it: reported.

//go:build integration || e2e

package tagged // want `integration test file lacks a //go:build integration constraint`
