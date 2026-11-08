// Command multi has a wrong first line. // want `^command doc starts with "Command"; begin it with the command name, Multi \(Go doc comments: commands\)$`
//
// The report is on that first line, not the last one.
package main

func main() {}
