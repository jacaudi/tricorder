// Command kinds calls every exit function in main, one in a function literal.
// It imports cobra but never executes a command, so only the exit-once
// clause applies.
package main

import (
	"log"
	"os"
	"syscall"

	"github.com/spf13/cobra"
)

func main() {
	logger := log.New(os.Stderr, "", 0)
	defer func() {
		os.Exit(3) // the first exit in source order is not reported
	}()
	switch len(os.Args) {
	case 1:
		os.Exit(0) // want `^main exits in 10 places; exit once`
	case 2:
		syscall.Exit(1) // want `^main exits in 10 places`
	case 3:
		log.Fatal("three") // want `^main exits in 10 places`
	case 4:
		log.Fatalf("%d", 4) // want `^main exits in 10 places`
	case 5:
		log.Fatalln("five") // want `^main exits in 10 places`
	case 6:
		logger.Fatal("six") // want `^main exits in 10 places`
	case 7:
		logger.Fatalf("%d", 7) // want `^main exits in 10 places`
	case 8:
		logger.Fatalln("eight") // want `^main exits in 10 places`
	default:
		cobra.CheckErr(os.ErrInvalid) // want `^main exits in 10 places`
	}
}
