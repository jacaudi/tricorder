package a

// A value read in any form.
func valueReads() bool {
	a := make(chan bool, 1)
	a <- true
	v := <-a

	b := make(chan bool, 1)
	b <- true
	if <-b {
		v = false
	}

	c := make(chan bool, 1)
	c <- true
	_, ok := <-c

	d := make(chan bool, 1)
	d <- true
	select {
	case got := <-d:
		v = got
	default:
	}

	e := make(chan bool, 1)
	close(e)
	for got := range e {
		v = got
	}

	f := make(chan bool, 1)
	f <- true
	return v && ok && <-f
}

// A send of a variable carries a value.
func variableSend(cond bool) {
	ch := make(chan bool, 1)
	ch <- cond
	<-ch
}

// Escapes: passed as an argument, assigned, returned, sent on a channel,
// stored in a struct, slice or map, or its address taken.
func consume(ch chan bool) { <-ch }

func passed() {
	ch := make(chan bool)
	go consume(ch)
	ch <- true
}

func assigned() {
	ch := make(chan bool, 1)
	other := ch
	ch <- true
	<-other
}

func returned() chan bool {
	ch := make(chan bool)
	go func() { ch <- true }()
	return ch
}

func sentOn(chs chan chan bool) {
	ch := make(chan bool, 1)
	chs <- ch
	ch <- true
}

// holder's field is read, so a local stored in it carries values.
type holder struct{ ch chan bool }

func (h holder) get() bool { return <-h.ch }

func stored() []holder {
	a := make(chan bool, 1)
	b := make(chan bool, 1)
	c := make(chan bool, 1)
	a <- true
	b <- true
	c <- true
	_ = []chan bool{b}
	_ = map[string]chan bool{"c": c}
	return []holder{{ch: a}}
}

func addressed() {
	ch := make(chan bool, 1)
	p := &ch
	ch <- true
	<-*p
}

// A field given a channel made elsewhere.
type relay struct{ done chan bool }

func newRelay(done chan bool) *relay {
	r := &relay{}
	r.done = done
	return r
}

func (r *relay) fire() { r.done <- true }

type unkeyed struct{ done chan bool }

func newUnkeyed(done chan bool) unkeyed { return unkeyed{done} }

func (u unkeyed) wait() { <-u.done }

// Values not made in place: a call result and a range variable.
func makeChan() chan bool { return make(chan bool) }

func fromCall() {
	ch := makeChan()
	close(ch)
}

func fromRange(chs []chan bool) {
	for _, c := range chs {
		<-c
	}
}

// Parameters and named results come from outside.
func param(ch chan bool) {
	ch <- true
}

func result() (ch chan bool) {
	return
}

// len, cap, comparison with nil and assigning nil are uses sigchan does
// not place.
func otherUses() int {
	a := make(chan bool, 1)
	a <- true
	n := len(a)

	b := make(chan bool, 1)
	b <- true
	n += cap(b)

	c := make(chan bool, 1)
	if c == nil {
		n++
	}

	d := make(chan bool, 1)
	d <- true
	d = nil
	return n
}

// Exported package-level variables and fields.
var Quit = make(chan bool)

func waitExported() { <-Quit }

type Service struct{ Done chan bool }

func (s Service) Wait() { <-s.Done }

// Other channel types, a named element type and a named channel type.
type flag bool

type quitChan chan bool

func otherTypes() {
	a := make(chan struct{})
	b := make(chan int, 1)
	c := make(chan flag, 1)
	d := make(quitChan, 1)
	close(a)
	b <- 1
	c <- true
	d <- true
	<-b
	<-c
	<-d
}

// A package-level variable that escapes only in a generated file.
var hidden = make(chan bool)

func waitHidden() { <-hidden }

// A field of a generic struct that escapes through an instantiation.
type gbox[T any] struct {
	v  T
	ch chan bool
}

func leak(b gbox[int]) chan bool { return b.ch }

// An unkeyed literal whose &T is elided.
type elided struct{ done chan bool }

func elidedLits(done chan bool) []*elided { return []*elided{{done}} }

func (e *elided) wait() { <-e.done }

// A map key is not a struct literal's field name.
func mapKey() map[chan bool]chan bool {
	k := make(chan bool, 1)
	k <- true
	return map[chan bool]chan bool{k: make(chan bool)}
}

// Declared with a value other than make, and two values from one call.
func twoChans() (chan bool, chan bool) { return make(chan bool), make(chan bool) }

func declaredOther() {
	var a = makeChan()
	b, c := twoChans()
	var d, e = twoChans()
	close(a)
	close(b)
	close(c)
	close(d)
	close(e)
}

// A field copied into a declared variable.
type source struct{ ch chan bool }

func copied(s source) {
	var c = s.ch
	close(c)
}

// A local handed to a field but also read, handed along a chain of
// variables, or handed to an exported field.
type leaky struct{ ch chan bool }

func newLeaky() leaky {
	ch := make(chan bool, 1)
	l := leaky{ch: ch}
	ch <- true
	if <-ch {
		return leaky{}
	}
	return l
}

func (l leaky) wait() { <-l.ch }

type chained struct{ ch chan bool }

func newChained() *chained {
	a := make(chan bool, 1)
	b := a
	return &chained{ch: b}
}

func (c *chained) wait() { <-c.ch }

type Exported struct{ Done chan bool }

func newExported() Exported {
	done := make(chan bool)
	return Exported{Done: done}
}

// Only a local is handed to a field: a package-level variable or another
// field stored in one escapes.
var shared = make(chan bool)

type sharer struct{ ch chan bool }

func newSharer() sharer { return sharer{ch: shared} }

func (s sharer) wait() { <-s.ch }

type mirror struct{ ch chan bool }

func (m *mirror) copyFrom(t *mirror) { m.ch = t.ch }

func (m *mirror) wait() { <-m.ch }

func newMirror() *mirror { return &mirror{ch: make(chan bool)} }

func sendShared() { shared <- true }

// A local stored in two fields shares one channel: values read through one
// field are values sent through the other, so neither is judged alone.
type reader struct{ ch chan bool }

type sender struct{ ch chan bool }

func newPair() (reader, sender) {
	ch := make(chan bool, 1)
	return reader{ch: ch}, sender{ch: ch}
}

func (r reader) read() bool { return <-r.ch }

func (s sender) send() { s.ch <- true }

type both struct{ sig, data chan bool }

func newBoth() *both {
	ch := make(chan bool, 1)
	return &both{sig: ch, data: ch}
}

func (b *both) signal() { b.sig <- true }

func (b *both) value() bool { return <-b.data }
