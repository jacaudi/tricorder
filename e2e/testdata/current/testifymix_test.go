package fixture

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMixed(t *testing.T) {
	assert.Equal(t, 4, 2+2)
	if 2+2 != 4 {
		t.Error("a stdlib assertion beside testify")
	}
}
