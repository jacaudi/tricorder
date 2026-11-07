package a

import "testing"

// Rule (a): the whole word expected, in any case, in the format of an f form
// or the first operand of a non-f form, on a T, a B and a TB.
func TestExpected(t *testing.T) {
	t.Errorf("double(%d) = %d, expected %d", 1, 2, 3) // want `^failure message says "expected"; print got before want, using the words got and want \(Go test comments: got before want; Google style: got before want\)$`
	t.Error("expected", 3)                            // want `^failure message says "expected";`
	t.Fatal("Expected 4")                             // want `^failure message says "expected";`
	t.Fatalf("EXPECTED %d", 4)                        // want `^failure message says "expected";`
}

// Rule (a): the whole word actual.
func TestActual(t *testing.T) {
	t.Errorf("double(%d) = %d, actual %d", 1, 2, 3) // want `^failure message says "actual";`
	t.Error("Actual", 3)                            // want `^failure message says "actual";`
	t.Fatal("ACTUAL 4")                             // want `^failure message says "actual";`
	t.Fatalf("actual %d", 4)                        // want `^failure message says "actual";`
}

// Rule (b): want before got, any case, in each of the four calls.
func TestOrder(t *testing.T) {
	t.Errorf("double(%d): want %d, got %d", 1, 2, 3) // want `^failure message prints want before got; print got before want, using the words got and want \(Go test comments: got before want; Google style: got before want\)$`
	t.Error("want 2, got 3")                         // want `^failure message prints want before got;`
	t.Fatal("Want 2, Got 3")                         // want `^failure message prints want before got;`
	t.Fatalf("WANT %d GOT %d", 2, 3)                 // want `^failure message prints want before got;`
}

// The first got is compared with the first want; a later got does not matter,
// and a got before the first want does not stop rule (a).
func TestOrderFirst(t *testing.T) {
	t.Errorf("want %d, got %d, got %d", 1, 2, 3)      // want `^failure message prints want before got;`
	t.Errorf("got %d, want %d, expected %d", 1, 2, 3) // want `^failure message says "expected";`
	// Known false positive (D153): the got value is printed first as "= %q".
	t.Errorf("state = %q, want %q (got %+v)", "a", "b", 1) // want `^failure message prints want before got;`
}

// One diagnostic per call, at the call, and rule (a) wins over (b); the first
// of expected and actual in the text names the word.
func TestOnePerCall(t *testing.T) {
	t.Errorf("want %d, got %d, expected %d", 1, 2, 3) // want `^failure message says "expected";`
	t.Errorf("actual %d, expected %d", 1, 2)          // want `^failure message says "actual";`
	t.Errorf("expected %d, actual %d", 1, 2)          // want `^failure message says "expected";`
	t.Errorf(                                         // want `^failure message says "expected";`
		"expected %d",
		1,
	)
}

// A word ends at any non-letter, a trailing dot included; a named constant
// is a constant string.
func TestBoundaries(t *testing.T) {
	const format = "differs, expected %d"
	t.Errorf(format, 1)         // want `^failure message says "expected";`
	t.Error("got 1, expected.") // want `^failure message says "expected";`
	t.Error("expected_value 1") // want `^failure message says "expected";`
	t.Error("expected1")        // want `^failure message says "expected";`
	t.Error("(expected) 1")     // want `^failure message says "expected";`
	t.Error("want: 1; got: 2")  // want `^failure message prints want before got;`
}

// The same rules on a B and a TB.
func BenchmarkWords(b *testing.B) {
	b.Errorf("expected %d", 1)        // want `^failure message says "expected";`
	b.Fatal("actual", 1)              // want `^failure message says "actual";`
	b.Fatalf("want %d, got %d", 1, 2) // want `^failure message prints want before got;`
	b.Error("want 1, got 2")          // want `^failure message prints want before got;`
}

func checkTB(tb testing.TB) {
	tb.Errorf("expected %d", 1)        // want `^failure message says "expected";`
	tb.Fatal("actual", 1)              // want `^failure message says "actual";`
	tb.Fatalf("want %d, got %d", 1, 2) // want `^failure message prints want before got;`
	tb.Error("want 1, got 2")          // want `^failure message prints want before got;`
}
