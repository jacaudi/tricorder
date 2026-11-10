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

// After the loop b.N is the total iteration count (go doc testing.B.Loop), so
// reading it there keeps its meaning under b.Loop (D142).
func BenchmarkReportsN(b *testing.B) {
	for range b.N { // want `b.N loop lets the compiler drop the measured code`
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

func BenchmarkAfterMetric(b *testing.B) {
	total := 0
	for i := 0; i < b.N; i++ { // want `b.N loop lets the compiler drop the measured code`
		total += work()
	}
	b.ReportMetric(float64(total)/float64(b.N), "x/op")
}

func BenchmarkAfterInClosure(b *testing.B) {
	for range b.N { // want `b.N loop lets the compiler drop the measured code`
		work()
	}
	b.Cleanup(func() { b.ReportMetric(float64(b.N), "ops") })
}

// n := b.N after the loop is allowed; only a later loop bound by b.N itself is
// detected (a known false positive if n bounds one).
func BenchmarkAfterCopy(b *testing.B) {
	for range b.N { // want `b.N loop lets the compiler drop the measured code`
		work()
	}
	n := b.N
	if n > 1000 {
		b.Log(n)
	}
}

// A b.N in a later loop's body, not its header, is allowed (2c).
func BenchmarkAfterLoopBody(b *testing.B) {
	for range b.N { // want `b.N loop lets the compiler drop the measured code`
		work()
	}
	total := 0
	for i := 0; i < 3; i++ {
		total += b.N
	}
	_ = total
}

// Before the first b.Loop call b.N is not the iteration count, so setup sized
// by it would change meaning (2b).
func BenchmarkBeforeSizing(b *testing.B) {
	in := make([]int, b.N)
	for i := 0; i < b.N; i++ {
		in[i] = work()
	}
}

func BenchmarkBeforeUnrelated(b *testing.B) {
	n := b.N
	for range b.N {
		work()
	}
	_ = n
}

// 2b holds inside function literals too, even one that runs after the loop.
func BenchmarkBeforeInClosure(b *testing.B) {
	defer func() { b.Log(b.N) }()
	for range b.N {
		work()
	}
}

// Inside the loop b.N is 0 under b.Loop (2a).
func BenchmarkInsideBody(b *testing.B) {
	for range b.N {
		if work() > b.N {
			return
		}
	}
}

func BenchmarkInsideClosure(b *testing.B) {
	for range b.N {
		func() { _ = b.N }()
	}
}

// A later loop bounded by b.N would run unmeasured: b.Loop stops the timer
// when it returns false (2c). Each header position counts.
func BenchmarkAfterLoopCond(b *testing.B) {
	for range b.N {
		work()
	}
	for i := 0; i < b.N; i++ {
		work()
	}
}

func BenchmarkAfterLoopInit(b *testing.B) {
	for range b.N {
		work()
	}
	for i := b.N; i > 0; i-- {
		work()
	}
}

func BenchmarkAfterLoopPost(b *testing.B) {
	for range b.N {
		work()
	}
	for i := 0; i < 1<<20; i += b.N {
		work()
	}
}

func BenchmarkAfterRange(b *testing.B) {
	for i := 0; i < b.N; i++ {
		work()
	}
	for range b.N / 2 {
		work()
	}
}

// 2c applies inside a function literal after the loop too.
func BenchmarkAfterRangeInClosure(b *testing.B) {
	for range b.N {
		work()
	}
	b.Cleanup(func() {
		for range b.N {
			work()
		}
	})
}

// A timer call in the loop body still skips the rule (condition 4), even
// with a harmless b.N afterwards.
func BenchmarkAfterMetricTimer(b *testing.B) {
	for range b.N {
		b.StopTimer()
		work()
		b.StartTimer()
	}
	b.ReportMetric(float64(b.N), "ops")
}

// A later for statement with no init or post is searched safely.
func BenchmarkAfterCondOnlyLoop(b *testing.B) {
	for range b.N { // want `b.N loop lets the compiler drop the measured code`
		work()
	}
	for work() < 0 {
		work()
	}
}
