package main

// T has a main method, which is not func main.
type T struct{}

func (T) main() {}

func _() {}
