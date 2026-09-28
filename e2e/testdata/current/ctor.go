package fixture

// Worker runs a loop.
type Worker struct{}

func NewWorker() *Worker {
	w := &Worker{}
	go w.loop()
	return w
}

func (w *Worker) loop() {}
