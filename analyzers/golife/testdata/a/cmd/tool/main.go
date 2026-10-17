package main

// nogoinctor skips package main, so golife judges its constructors.
func NewServer() {
	go func() {}() // want `^goroutine has no way to stop or be waited for;`
}

func main() { NewServer() }
