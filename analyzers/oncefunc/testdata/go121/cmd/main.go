package main

import "sync"

var (
	mainOnce sync.Once
	helpOnce sync.Once
)

// main in package main is not a function a variable can replace.
func main() {
	mainOnce.Do(func() { help() })
}

func help() {
	helpOnce.Do(func() {}) // want `^sync\.Once helpOnce only guards help; use sync\.OnceFunc\(`
}
