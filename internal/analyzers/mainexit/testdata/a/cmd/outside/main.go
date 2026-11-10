// Command outside exits only outside func main, which revive's deep-exit
// reports, so mainexit does not.
package main

import (
	"errors"
	"log"
	"os"
)

func init() {
	if os.Getenv("BAD") != "" {
		os.Exit(2)
	}
}

func main() {
	check(load())
	check(save())
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func load() error { return nil }

func save() error { return errors.New("save") }

type cli struct{}

// main is a method, not the program's func main.
func (cli) main() {
	os.Exit(1)
	os.Exit(2)
}
