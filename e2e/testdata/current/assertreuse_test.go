package fixture

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAssertReuse(t *testing.T) {
	a := assert.New(t)
	t.Run("sub", func(t *testing.T) {
		a.True(true)
	})
}
