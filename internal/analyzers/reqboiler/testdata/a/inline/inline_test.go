package inline

import (
	"net/http"
	"testing"
)

// Tests are not counted.
func TestGet(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "/x", nil)
	_, _ = http.DefaultClient.Do(req)
}
