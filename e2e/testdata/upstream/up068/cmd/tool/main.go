// Command tool defines its flags in package main under cmd/, which GD#flags
// allows: a positive control for the flags-in-main-only exemption (UP-68).
package main

import (
	"flag"
	"fmt"
)

func main() {
	verbose := flag.Bool("verbose", false, "print more detail")
	flag.Parse()
	fmt.Println(*verbose)
}
