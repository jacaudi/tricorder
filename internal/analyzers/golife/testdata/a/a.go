package a

import (
	"context"
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

func work() {}

// A function literal whose body mentions no context, channel, select,
// WaitGroup, errgroup or Cond, and whose call passes none, is reported.
func fireAndForget(poll func()) {
	go func() { // want `^goroutine loops forever with no exit; pass it a context\.Context or a done channel, and wait for it with sync\.WaitGroup or errgroup \(go-standards §13\)$`
		for {
			poll()
			time.Sleep(time.Second)
		}
	}()
	go func() { // want `^goroutine has no way to stop or be waited for; pass it a context\.Context or a done channel, and wait for it with sync\.WaitGroup or errgroup \(go-standards §13\)$`
		work()
	}()
	go func(n int) { // want `^goroutine has no way to stop or be waited for;`
		fmt.Println(n)
	}(1)
}

type server struct {
	n    int
	done chan struct{}
}

func (s *server) spin() {
	for i := 0; ; i++ {
		s.n = i
	}
}

func (s *server) serve() {
	for {
		select {
		case <-s.done:
			return
		default:
			s.n++
		}
	}
}

func tick() { time.Sleep(time.Second) }

func spinAll[T any](xs []T) {
	defer work()
	for {
		_ = len(xs)
	}
}

type box[T any] struct{ v T }

func (b *box[T]) spin() {
	for {
		_ = b.v
	}
}

// A function or method declared in this package, generic ones included, is
// judged by its body.
func declared(s *server, b *box[int]) {
	go tick()                // want `^goroutine has no way to stop or be waited for;`
	go s.spin()              // want `^goroutine loops forever with no exit;`
	go spinAll([]int{1})     // want `^goroutine loops forever with no exit;`
	go spinAll[string](nil)  // want `^goroutine loops forever with no exit;`
	go b.spin()              // want `^goroutine loops forever with no exit;`
	go s.serve()             // a select and a channel field: it can stop
	go fmt.Println("hello")  // want `^goroutine has no way to stop or be waited for;`
	go time.Sleep(time.Hour) // want `^goroutine has no way to stop or be waited for;`
}

// A function from another package, or held in a variable, is judged by the
// call's arguments alone.
func elsewhere(ctx context.Context, f func(), g func(context.Context), out chan int) {
	go f()                       // want `^goroutine has no way to stop or be waited for;`
	go g(ctx)                    // a context argument
	go fmt.Println(out)          // a channel argument
	go context.AfterFunc(ctx, f) // a context argument
}

// The loops-forever message needs an unconditional for with no return,
// break or goto inside it, outside function literals; any of them, even a
// break out of a switch, gives the plain message.
func loops(ready func() bool) {
	go func() { // want `^goroutine has no way to stop or be waited for;`
		for ready() {
			work()
		}
	}()
	go func() { // want `^goroutine has no way to stop or be waited for;`
		for {
			if ready() {
				return
			}
		}
	}()
	go func() { // want `^goroutine has no way to stop or be waited for;`
		for {
			switch {
			case ready():
				break
			}
		}
	}()
	go func() { // want `^goroutine has no way to stop or be waited for;`
		for {
			if ready() {
				goto out
			}
		}
	out:
		work()
	}()
	go func() { // want `^goroutine loops forever with no exit;`
	loop:
		for {
			func() { return }()
			if ready() {
				continue loop
			}
		}
	}()
	go func() { // want `^goroutine has no way to stop or be waited for;`
	loop:
		for {
			if ready() {
				break loop
			}
		}
	}()
}

// A goroutine that mentions a context, a channel, a select, a WaitGroup, an
// errgroup or a Cond has a way to stop or be waited for.
func signalled(ctx context.Context, done chan struct{}, results chan<- int, wg *sync.WaitGroup, g *errgroup.Group, c *sync.Cond) {
	go func() {
		for {
			if ctx.Err() != nil {
				return
			}
		}
	}()
	go func() {
		for {
			work()
			results <- 1
		}
	}()
	go func() {
		defer close(done)
		work()
	}()
	go func() {
		select {}
	}()
	go func() {
		defer wg.Done()
		work()
	}()
	var local sync.WaitGroup
	local.Add(1)
	go func() {
		defer local.Done()
		work()
	}()
	go func() {
		_ = g.Wait()
	}()
	go func() {
		c.L.Lock()
		c.Wait()
		c.L.Unlock()
	}()
	go func(stop <-chan struct{}) {
		work()
	}(done)
	var group errgroup.Group
	go func() {
		_ = group.Wait()
	}()
	var cond sync.Cond
	go func() {
		cond.Broadcast()
	}()
	wg.Go(func() { // wg.Go and errgroup.Go are not go statements: they wait
		for {
			work()
		}
	})
	local.Wait()
}
