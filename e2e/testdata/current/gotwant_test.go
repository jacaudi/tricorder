package fixture

import "testing"

func TestGotwant(t *testing.T) {
	t.Errorf("double(2) = %d, expected %d", 3, 4)
	t.Errorf("double(2): want %d, got %d", 4, 3)
}
