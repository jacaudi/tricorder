// Package up066 shows non-deterministic init functions.
package up066

import "os"

// Settings are read at startup.
type Settings struct {
	Home string
	Data []byte
	Args []string
	Dir  string
}

// Current returns the settings.
func Current() Settings { return Settings{} }

func init() { // UP-66: init reads the environment
	_ = Current().Home + os.Getenv("HOME")
}

func init() { // UP-66: init does I/O
	if _, err := os.ReadFile("/etc/hosts"); err != nil {
		panic(err)
	}
}

func init() { // UP-66: init reads os.Args
	_ = len(os.Args)
}

func init() { // UP-66: init reads the working directory
	if _, err := os.Getwd(); err != nil {
		panic(err)
	}
}
