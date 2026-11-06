package fixture

import "log"

// printfstyleReady logs a fixed line with Printf; printfstyle wants log.Print.
func printfstyleReady() {
	log.Printf("ready")
}
