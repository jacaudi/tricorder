package main

import "os"

var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

func main() {
	_, _, _ = version, commit, date
	if len(os.Args) > 2 {
		os.Exit(2)
	}
	os.Exit(1)
}
