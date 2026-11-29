package count_test

import (
	"testing"

	"example.com/pn/count"
)

func TestInc(t *testing.T) {
	n := count.Inc(1)
	count := n
	_ = count
}
