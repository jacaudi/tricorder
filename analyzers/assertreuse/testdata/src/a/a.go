package a

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// A non-test file is not checked.
func checkAll(t *testing.T) {
	a := assert.New(t)
	t.Run("sub", func(t *testing.T) {
		a.True(true)
	})
}

type thing struct{}

func (thing) Use() {}

// New shares its name with testify's constructors.
func New(t *testing.T) thing { return thing{} }

func namedCase(a *assert.Assertions) (string, func(*testing.T)) {
	return "named", func(t *testing.T) { a.True(true) }
}
