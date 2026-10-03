package main

func main() { // want `main package lacks version, commit, date`
	var (
		version = "dev"
		commit  = "unknown"
		date    = "unknown"
	)
	_, _, _ = version, commit, date
}
