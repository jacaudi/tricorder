package main

const version = "dev"

var (
	commit = "unknown"
	date   = "unknown"
)

func main() { // want `main package lacks version \(of version, commit, date\)`
	_, _, _ = version, commit, date
}
