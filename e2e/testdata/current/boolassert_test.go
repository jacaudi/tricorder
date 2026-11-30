package fixture

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBoolassert(t *testing.T) {
	got, want := 1, 2
	assert.True(t, got == want)
}
