package up114

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLen(t *testing.T) {
	got := len("ab")
	require.NotZero(t, got) // UP-114: assertion library (require)
	assert.Equal(t, 2, got) // UP-114: assertion library (assert)
}
