package a

// A local, sent a constant and received as a statement.
func statementReceive() {
	done := make(chan bool) // want `^chan bool done only signals: its values are never read; use chan struct\{\} and send struct\{\}\{\}; or close it to wake every receiver \(a later send then panics\); or a context\.Context for cancellation \(go-standards §13; Effective Go: channels\)$`
	go func() { done <- true }()
	<-done
}

// _ = <-ch, and a false send.
func blankReceive() {
	ready := make(chan bool, 1) // want `^chan bool ready only signals:`
	ready <- false
	_ = <-ready
}

// case <-ch: and a send case, in a select.
func selectCases(stop chan struct{}) {
	tick := make(chan bool, 1) // want `^chan bool tick only signals:`
	select {
	case tick <- true:
	case <-stop:
	}
	select {
	case <-tick:
	case _ = <-tick:
	default:
	}
}

// for range ch, ended by close(ch).
func rangeClose() {
	events := make(chan bool) // want `^chan bool events only signals:`
	go func() {
		events <- true
		close(events)
	}()
	for range events {
	}
	for _ = range events {
	}
}

// Parentheses around the channel and the receive, and a named constant.
const on = true

func parenthesized() {
	ch := make(chan bool, 1) // want `^chan bool ch only signals:`
	(ch) <- on
	(<-ch)
	close((ch))
}

// var with a make value, and with none, made later.
func declared() {
	var a = make(chan bool, 1) // want `^chan bool a only signals:`
	var b chan bool            // want `^chan bool b only signals:`
	b = make(chan bool, 1)
	a <- true
	b <- true
	<-a
	<-b
}

// Two channels made in one assignment.
func pair() {
	left, right := make(chan bool, 1), make(chan bool, 1) // want `^chan bool left only signals:` `^chan bool right only signals:`
	left <- true
	right <- true
	<-left
	<-right
}

// Exported is only a package-level or field property: a local with a
// capital name is still reported.
func capitalLocal() {
	Done := make(chan bool, 1) // want `^chan bool Done only signals:`
	Done <- true
	<-Done
}

// Directional channels, made with make.
func directional() {
	var out chan<- bool = make(chan bool, 1) // want `^chan bool out only signals:`
	var in <-chan bool = make(chan bool)     // want `^chan bool in only signals:`
	out <- true
	select {
	case <-in:
	default:
	}
}

// An alias of bool, and an alias of the channel type.
type (
	truth  = bool
	signal = chan bool
)

func aliases() {
	t := make(chan truth, 1) // want `^chan bool t only signals:`
	var s signal = make(signal, 1) // want `^chan bool s only signals:`
	t <- true
	s <- true
	<-t
	<-s
}

// Inside a generic function.
func generic[T any](v T) T {
	ch := make(chan bool, 1) // want `^chan bool ch only signals:`
	ch <- true
	<-ch
	return v
}

// An unexported package-level variable, used from two functions.
var quit = make(chan bool) // want `^chan bool quit only signals:`

func waitQuit() { <-quit }

func sendQuit() { quit <- true }

// A package-level variable made in init.
var stopped chan bool // want `^chan bool stopped only signals:`

func init() { stopped = make(chan bool, 1) }

func stopNow() {
	stopped <- true
	<-stopped
}

// An unexported field, made in a keyed literal and by assignment.
type worker struct {
	quit chan bool // want `^chan bool quit only signals:`
	jobs chan int
}

func newWorker() *worker {
	return &worker{quit: make(chan bool), jobs: make(chan int)}
}

func (w *worker) restart() { w.quit = make(chan bool) }

func (w *worker) run() {
	for {
		select {
		case j := <-w.jobs:
			_ = j
		case <-w.quit:
			return
		}
	}
}

func (w *worker) stop() { w.quit <- true }

// A field of an exported struct, made in an unkeyed literal.
type Pool struct {
	size int
	done chan bool // want `^chan bool done only signals:`
}

func NewPool() Pool { return Pool{4, make(chan bool)} }

func (p Pool) Close() { close(p.done) }

// A field of a generic struct, used through an instantiation.
type box[T any] struct {
	v     T
	ready chan bool // want `^chan bool ready only signals:`
}

func fill(b *box[int]) {
	b.ready = make(chan bool, 1)
	b.ready <- true
	<-b.ready
}

// Fields given locals made just before, as a constructor does: the fields
// are reported, the locals are handed on.
type pusher struct {
	more chan bool // want `^chan bool more only signals:`
	kick chan bool // want `^chan bool kick only signals:`
}

func newPusher() *pusher {
	more := make(chan bool, 1)
	kick := make(chan bool, 1)
	p := &pusher{more: more}
	p.kick = kick
	return p
}

func (p *pusher) push() {
	select {
	case p.more <- true:
	default:
	}
	p.kick <- true
	<-p.more
	<-p.kick
}

type ticker struct{ c chan bool } // want `^chan bool c only signals:`

func newTicker() ticker {
	c := make(chan bool)
	return ticker{(c)}
}

func (t ticker) stop() { close(t.c) }
