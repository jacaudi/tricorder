// Command lookalike exits once; its other calls only share an exit
// function's name.
package main

import (
	"log"
	"os"
)

type logger struct{}

func (logger) Fatal(v ...any) {}

// Exit is not os.Exit.
func Exit(code int) {}

func main() {
	var l logger
	l.Fatal("not a log.Logger")
	Exit(1)
	log.Print("not fatal")
	os.Exit(1)
}
