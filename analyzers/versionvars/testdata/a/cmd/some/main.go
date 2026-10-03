package main

var version = "dev"

func main() { // want `main package lacks commit, date \(of version, commit, date\)`
	_ = version
}
