package a

import "testing"

func BenchmarkClassic(b *testing.B) {
	for i := 0; i < b.N; i++ {
		work()
	}
}
