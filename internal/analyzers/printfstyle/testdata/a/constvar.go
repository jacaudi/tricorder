package a

import (
	"fmt"
	"log"
)

// UP-107: a format held in a variable that could be const.

var greeting = "hi %s" // want `^greeting holds a constant format string; declare it const so go vet can check the format against its arguments \(Uber: format strings outside Printf\)$`

func local(s string) {
	format := "hello %s" // want `^format holds a constant format string; declare it const`
	fmt.Printf(format, s)
	fmt.Printf(format, s)
	var line = "line %d" // want `^line holds a constant format string`
	log.Printf(line, 1)
	log.Printf(greeting, s)
	_ = fmt.Errorf(greeting, s)
	inner := func() {
		f := "in %d" // want `^f holds a constant format string`
		fmt.Printf(f, 1)
	}
	inner()
}

// Not reported: formats that are already const, assigned more than once,
// built at run time, addressed, declared without an initializer, used with
// no operands or spread, from parameters, fields, exported or reassigned
// package-level variables, or call results, and print-kind calls.

const constFormat = "c %d"

var (
	Exported   = "e %d"
	reassigned = "r %d"
	addressed  = "a %d"
	unused     = "u %d"
	built      = "b" + fmt.Sprint(1)
)

func init() {
	reassigned = "r2 %d"
	_ = &addressed
}

type config struct{ format string }

func notConstVar(s string, param string, c config, args []any) {
	fmt.Printf(constFormat, 1)
	twice := "t %d"
	twice = "t2 %d"
	fmt.Printf(twice, 1)
	plus := "p %d"
	plus += " %d"
	fmt.Printf(plus, 1, 2)
	runtime := s + " %d"
	fmt.Printf(runtime, 1)
	addr := "x %d"
	_ = &addr
	fmt.Printf(addr, 1)
	var late string
	late = "l %d"
	fmt.Printf(late, 1)
	none := "n"
	fmt.Printf(none)
	spread := "s %d"
	fmt.Printf(spread, args...)
	fmt.Printf(param, 1)
	fmt.Printf(c.format, 1)
	fmt.Printf(Exported, 1)
	fmt.Printf(reassigned, 1)
	fmt.Printf(addressed, 1)
	fmt.Printf(built, 1)
	fmt.Printf(fmt.Sprint("%d"), 1)
	text := "%d"
	fmt.Println(text, 1)
	_ = unused
}
