// Package up049 plants process exits outside main (UP-49).
package up049

import (
	"log"
	"os"
)

// Check exits the process when err is non-nil.
func Check(err error) {
	if err != nil {
		os.Exit(1) // UP-49: os.Exit outside main()
	}
}

// Must aborts the process when err is non-nil.
func Must(err error) {
	if err != nil {
		log.Fatal(err) // UP-49: log.Fatal outside main()
	}
}
