package a

// Worker runs a loop.
type Worker struct{}

func (w *Worker) loop() {}

// nogoinctor reports a go statement directly in a library constructor or
// Build method, so golife does not.
func NewWorker() *Worker {
	w := &Worker{}
	go w.loop()
	return w
}

type Builder struct{}

func (b *Builder) Build() *Worker {
	go work()
	return &Worker{}
}

// nogoinctor skips a go statement inside a function literal in a
// constructor, and functions that are not constructors by its definition,
// so golife judges them.
func NewLazy() func() {
	return func() {
		go work() // want `^goroutine has no way to stop or be waited for;`
	}
}

type Factory struct{}

func (Factory) NewWorker() {
	go work() // want `^goroutine has no way to stop or be waited for;`
}

func Build() {
	go work() // want `^goroutine has no way to stop or be waited for;`
}

func Newsletter() {
	go work() // want `^goroutine has no way to stop or be waited for;`
}
