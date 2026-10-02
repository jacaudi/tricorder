package a

import (
	"testing"

	"github.com/stretchr/testify/mock"
)

// Only testify's assert and require packages make a file a testify file.
func TestMockOnly(t *testing.T) {
	var m mock.Mock
	_ = m
	t.Fatal("x")
}
