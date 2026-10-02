package a

import "os"

// A non-test file is not checked.
func write() error {
	return os.WriteFile("out.txt", nil, 0o644)
}

func pair() (string, string) { return "old", "new" }

func triple() (string, int, os.FileMode) { return "log", os.O_CREATE, 0o644 }

func name() string { return "name" }

// Remove and Join share a name with the functions the rule checks.
func Remove(name string) error { return nil }

func Join(elem ...string) string { return "joined" }
