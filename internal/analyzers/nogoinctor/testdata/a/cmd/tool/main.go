package main

func NewServer() { go func() {}() }

func main() {
	NewServer()
	run()
}
