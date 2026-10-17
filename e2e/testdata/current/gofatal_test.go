package fixture

import (
	"sync"
	"testing"
)

func TestGofatal(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {
		t.Fatal("boom")
	})
	wg.Wait()
}
