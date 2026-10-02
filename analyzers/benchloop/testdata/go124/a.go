package a

import "testing"

func work() int { return 1 }

// BenchmarkInLibrary is not in a _test.go file, so the rule does not inspect it.
func BenchmarkInLibrary(b *testing.B) {
	for i := 0; i < b.N; i++ {
		work()
	}
}
