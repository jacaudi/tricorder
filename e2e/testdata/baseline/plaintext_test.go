package baseline

import (
	"testing"

	"github.com/kelseyhightower/envconfig"
)

func TestImportInTest(t *testing.T) {
	var s struct{}
	if err := envconfig.Process("t", &s); err != nil {
		t.Fatal(err)
	}
}
