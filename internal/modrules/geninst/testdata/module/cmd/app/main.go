// Command app is package main: nothing imports it, so its exported generics
// are judged.
package main

func Exported[T any](x T) T { return x }

func main() { _ = Exported(1) }
