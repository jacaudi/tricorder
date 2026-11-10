package a

import "testing"

// Tests in the package itself are where the standard wants them.
func TestAdd(t *testing.T) {
	if Add(1, 2) != 3 {
		t.Error("1+2")
	}
}

func BenchmarkAdd(b *testing.B) {
	for b.Loop() {
		Add(1, 2)
	}
}

func FuzzAdd(f *testing.F) {
	f.Fuzz(func(t *testing.T, x, y int) { Add(x, y) })
}
