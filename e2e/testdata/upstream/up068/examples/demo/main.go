// Command demo defines its flags in an examples/ program (design D24): a
// positive control for the flags-in-main-only exemption (UP-68).
package main

import (
	"flag"
	"fmt"
)

func main() {
	name := flag.String("name", "world", "who to greet")
	flag.Parse()
	fmt.Println("hello", *name)
}
