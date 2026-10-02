package a

import (
	"testing"

	req "github.com/stretchr/testify/require"
)

func TestRenamedRequire(t *testing.T) {
	req.NoError(t, nil)
	t.Fatal("x") // want `stdlib assertion t\.Fatal in a file that uses testify`
}
