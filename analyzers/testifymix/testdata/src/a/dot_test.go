package a

import (
	"testing"

	. "github.com/stretchr/testify/assert"
)

func TestDotImport(t *testing.T) {
	True(t, true)
	t.Error("x") // want `stdlib assertion t\.Error in a file that uses testify`
}
