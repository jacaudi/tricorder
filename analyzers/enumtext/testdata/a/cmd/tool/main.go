package main

import "fmt"

// Mode is a flag value that nothing else can import.
type Mode int

const (
	Fast Mode = iota
	Safe
)

func main() { fmt.Println(Fast, Safe) }
