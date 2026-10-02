package a

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// A non-test file is not checked, even when it uses both.
func checkBoth(t *testing.T, got int) {
	assert.Equal(t, 1, got)
	t.Error("not a test file")
}
