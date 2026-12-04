package alwaysstops

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// FailSoft is a local Fail* function: not testify's, so it does not stop.
func FailSoft() {}

// A call stops on every path only as a stopping testing method or testify's
// Fail*; a require assertion returns when it holds.
func calls(t *testing.T, err error) {
	t.Fatal("x") // want `^always stops$`
	t.Error("x")
	require.FailNow(t, "x") // want `^always stops$`
	require.Fail(t, "x")    // want `^always stops$`
	require.NoError(t, err)
	assert.FailNow(t, "x") // want `^always stops$`
	FailSoft()
}
