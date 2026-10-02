package fixture

import (
	"os"
	"testing"
)

func TestRelPath(t *testing.T) {
	if err := os.WriteFile("out.txt", nil, 0o600); err != nil {
		t.Fatal(err)
	}
}
