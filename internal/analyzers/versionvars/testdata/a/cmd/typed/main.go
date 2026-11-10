package main

import "strings"

var (
	version = strings.ToLower("DEV")
	commit  int
	date    = []string{}
)

func main() {
	_, _, _ = version, commit, date
}
