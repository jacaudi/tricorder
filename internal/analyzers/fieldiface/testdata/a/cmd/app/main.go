// Command app is a main package: nothing imports it, so it is not reported.
package main

type store interface{ Get(string) string }

// Server is an exported struct in package main.
type Server struct {
	Store store
}

func main() { _ = Server{} }
