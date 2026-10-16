package fixture

import "testing"

func BenchmarkRender(b *testing.B) {
	for i := 0; i < b.N; i++ {
		render(1)
	}
}

func BenchmarkRenderTotal(b *testing.B) {
	for i := 0; i < b.N; i++ {
		render(1)
	}
	_ = b.N
}
