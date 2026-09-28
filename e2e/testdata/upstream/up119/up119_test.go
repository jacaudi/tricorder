package up119

import (
	"reflect"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestSplitDeepEqual(t *testing.T) {
	got := strings.Split("a,b", ",")
	want := []string{"a", "b"}
	if !reflect.DeepEqual(got, want) { // UP-119: reflect.DeepEqual instead of cmp
		t.Errorf("Split(%q) = %q, want %q", "a,b", got, want)
	}
}

func TestSplitDiff(t *testing.T) {
	got := strings.Split("c,d", ",")
	want := []string{"c", "d"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Split(%q) mismatch:\n%s", "c,d", diff) // UP-119: diff without (-want +got) legend
	}
}
