package a

func producer(out chan int) { // want `channel parameter out is only sent on; declare it chan<- int`
	out <- 1
	close(out)
}

func consumer(in chan string) int { // want `channel parameter in is only received from; declare it <-chan string`
	n := 0
	for range in {
		n++
	}
	v := <-in
	_ = v
	return n + len(in)
}

func selecting(in chan int, done chan struct{}) { // want `channel parameter in is only received from` `channel parameter done is only received from`
	select {
	case <-in:
	case <-done:
	}
}

func both(c chan int) {
	c <- 1
	<-c
}

func directional(out chan<- int, in <-chan int) {
	out <- <-in
}

func passedOn(c chan int) { producer(c) }

func unused(c chan int) {}

func lenOnly(c chan int) int { return len(c) }

func sendAndCap(c chan int) int { // want `channel parameter c is only sent on; declare it chan<- int`
	c <- 1
	return cap(c)
}

func captured(c chan int) {
	go func() { c <- 1 }()
}

func forced(c chan int) { c <- 1 }

var handler func(chan int) = forced

type T struct{}

func (T) Push(c chan int) { c <- 1 } // want `channel parameter c is only sent on`

func usesT() { T{}.Push(nil) }

type Node struct{ Next *Node }

func (n Node) walk(c chan *Node) { c <- n.Next } // want `channel parameter c is only sent on; declare it chan<- \*Node`

type intChan = chan int

func viaAlias(out intChan) { out <- 1 } // want `channel parameter out is only sent on; declare it chan<- int`

type Box[T any] struct{}

func (Box[T]) Put(c chan T) {
	var z T
	c <- z
}

var boxPut func(chan int) = Box[int]{}.Put

type pusher struct{}

func (pusher) Send(c chan int) pusher { // want `channel parameter c is only sent on; declare it chan<- int`
	c <- 1
	return pusher{}
}

func (pusher) Wait() {}

func chained(c chan int) { pusher{}.Send(c).Wait() }

func gen[T any](c chan T) { // want `channel parameter c is only sent on; declare it chan<- T`
	var z T
	c <- z
}

func useGen(c chan int) { gen[int](c) }
