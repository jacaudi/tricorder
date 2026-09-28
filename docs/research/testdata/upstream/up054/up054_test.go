package up054

import (
	"context"
	"testing"
)

func TestLoad(t *testing.T) {
	if err := Load(context.Background(), "x"); err != nil { // UP-54: test uses Background, not t.Context
		t.Fatal(err)
	}
}
