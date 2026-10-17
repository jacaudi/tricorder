// Command twice exits in two places in main, the UP-49 shape.
package main

import (
	"errors"
	"os"
)

func main() {
	if len(os.Args) > 2 {
		os.Exit(2)
	}
	if err := run(os.Args[1:]); err != nil {
		os.Exit(1) // want `^main exits in 2 places; exit once: have run\(\) return an error and call os\.Exit at the end of main \(Uber: exit once\)$`
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("missing argument")
	}
	return nil
}
