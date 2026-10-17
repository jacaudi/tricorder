package a

import (
	"regexp"
	"testing"
)

// Tests are an allowed place (design D155, D173).
func TestParse(t *testing.T) {
	if MustParse("1") != 1 || !regexp.MustCompile("a+").MatchString("a") {
		t.Fatal("parse")
	}
}

func helper(s string) int { return MustParse(s) }
