package a

import "testing"

func BenchmarkClassic(b *testing.B) {
	for i := 0; i < b.N; i++ { // want `b.N loop lets the compiler drop the measured code`
		work()
	}
}

func BenchmarkRange(b *testing.B) {
	for range b.N { // want `b.N loop lets the compiler drop the measured code`
		work()
	}
}

func BenchmarkIndexUsed(b *testing.B) {
	s := make([]int, 8)
	for i := 0; i < b.N; i++ {
		s[i%8] = work()
	}
}

func BenchmarkTimer(b *testing.B) {
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		work()
		b.StartTimer()
	}
}

func BenchmarkTwoLoops(b *testing.B) {
	for range b.N {
		work()
	}
	for range b.N {
		work()
	}
}

func BenchmarkReportsN(b *testing.B) {
	for range b.N {
		work()
	}
	b.ReportMetric(float64(b.N), "ops")
}

func BenchmarkInClosure(b *testing.B) {
	b.Run("sub", func(b *testing.B) {
		for range b.N {
			work()
		}
	})
}

func BenchmarkAlready(b *testing.B) {
	for b.Loop() {
		work()
	}
}

func BenchmarkRangeAssign(b *testing.B) {
	var i int
	for i = range b.N {
		work()
	}
	_ = i
}

// fakeB has an N field but is not testing.B.
type fakeB struct{ N int }

// Benchmarkish has the name prefix but no *testing.B parameter, so it is not
// a benchmark. (go test ignores it too: the name continues in lower case.)
func Benchmarkish(b *fakeB) {
	for i := 0; i < b.N; i++ {
		work()
	}
}

// B spells the benchmark parameter through an alias (design D43).
type B = testing.B

func BenchmarkAliasParam(b *B) {
	for range b.N { // want `b.N loop lets the compiler drop the measured code`
		work()
	}
}
