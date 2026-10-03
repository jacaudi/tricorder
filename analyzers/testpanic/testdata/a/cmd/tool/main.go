// Command tool may panic in main, and libpanic skips it.
package main

func main() { panic("main may panic") }
