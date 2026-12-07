// Command stamp holds the -ldflags version vars and one other global (commit 05f4881).
package main

import "fmt"

// Set by -ldflags -X (go-standards §9.2): not reported.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

var verbose = false

func main() {
	fmt.Println(version, commit, date, verbose)
}
