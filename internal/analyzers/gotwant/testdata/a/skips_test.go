package a

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// logger has an Errorf method, but is not a testing type.
type logger struct{}

func (logger) Errorf(format string, args ...any) {}
func (logger) Fatal(args ...any)                 {}

func describe(s string) string { return s }

// Got before want, and words that only contain or resemble the two.
func TestGotWantFine(t *testing.T) {
	t.Errorf("got %d, want %d", 1, 2)
	t.Error("got 1, want 2")
	t.Errorf("got %d, want %d, got %d", 1, 2, 3)
	t.Errorf("want %d", 1)
	t.Errorf("got %d", 1)
	t.Errorf("unexpected %d", 1)
	t.Errorf("expectedValue %d", 1)
	t.Errorf("actually %d", 1)
	t.Errorf("inactual %d", 1)
	t.Errorf("forgot %d, wanted %d", 1, 2)
}

// A run followed by a dot and a letter is part of a file name.
func TestFileNames(t *testing.T) {
	t.Errorf("read %s: differs from expected.txt", "x")
	t.Errorf("differs from actual.json")
	t.Error("see expected.txt")
	t.Error("see want.txt, got.txt")
	t.Error("see want.go got 1")
}

// Only a constant string format, or first operand, is read.
func TestNotConstant(t *testing.T) {
	format := "expected %d"
	t.Errorf(format, 1)
	t.Error(fmt.Sprint("expected"))
	t.Error(describe("actual"))
	t.Error(1, "expected")
	t.Error(fmt.Sprintf("%d", 1), "expected")
	t.Error()
	args := []any{"expected"}
	t.Error(args...)
	t.Errorf("%s", "expected")
}

// Other testing methods are not failure calls.
func TestOtherMethods(t *testing.T) {
	t.Log("expected")
	t.Logf("want %d, got %d", 1, 2)
	t.Skip("actual")
	t.Fail()
}

// A method named Errorf or Fatal of a type outside testing is not checked.
func TestOtherReceiver(t *testing.T) {
	var l logger
	l.Errorf("expected %d", 1)
	l.Fatal("want 1, got 2")
}

// testify is covered by testifylint's expected-actual, not by gotwant.
func TestTestify(t *testing.T) {
	assert.Equal(t, 1, 2, "expected one")
	require.NoError(t, nil, "actual")
	assert.New(t).Equal(1, 2, "want 1, got 2")
}
