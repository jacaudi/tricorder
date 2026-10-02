package a

import (
	"testing"

	_ "github.com/stretchr/testify/require"
)

// A blank import is still an import of the package (design §7.2 says "imports").
func TestBlankImport(t *testing.T) {
	t.Error("x") // want `stdlib assertion t\.Error in a file that uses testify`
}
