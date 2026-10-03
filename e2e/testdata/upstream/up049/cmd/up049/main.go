// Command up049 plants more than one exit in main (UP-49).
package main

import (
	"errors"
	"os"
)

func main() { //nolint:tricorder // versionvars: incidental, not UP-49 evidence
	if len(os.Args) > 2 {
		os.Exit(2) // UP-49: first exit in main
	}
	if err := run(os.Args[1:]); err != nil {
		os.Exit(1) // UP-49: second exit in main (exit once)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("up049: missing argument")
	}
	return nil
}
