package a

import (
	"strings"
	"testing"

	"github.com/matryer/is"
	"github.com/stretchr/testify/assert"
)

func pair() (string, string) { return "abc", "b" }

// A multi-value call as the arguments gives no operands to advise on: silent.
func TestMultiValue(t *testing.T) {
	assert.True(t, strings.Contains(pair()))
	is.New(t).True(strings.Contains(pair()))
}
