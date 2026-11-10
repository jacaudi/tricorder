package main

var (
	Version = "dev"
	Commit  = "unknown"
	Date    = "unknown"
)

func main() { // want `main package lacks version, commit, date`
	_, _, _ = Version, Commit, Date
}
