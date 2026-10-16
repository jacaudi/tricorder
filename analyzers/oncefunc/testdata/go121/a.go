package a

import (
	"errors"
	"sync"
)

type Config struct{ N int }

func load() *Config             { return &Config{} }
func loadErr() (*Config, error) { return &Config{}, errors.New("x") }
func setup()                    {}

// Package-level shape: a package-level Once guarding one package-level
// function.
var (
	initOnce sync.Once
	cfgOnce  sync.Once
	cfg      *Config
	pairOnce sync.Once
	pairCfg  *Config
	pairErr  error
)

func Init() {
	initOnce.Do(func() { setup() }) // want `^sync\.Once initOnce only guards Init; use sync\.OnceFunc\(func\(\) { … }\), which re-panics on every call after a panic, where Once\.Do returns silently, and turns runtime\.Goexit \(t\.Fatal, t\.Skip\) into a panic \(Go 1\.21\)$`
}

func Get() *Config {
	cfgOnce.Do(func() { cfg = load() }) // want `^sync\.Once cfgOnce only guards Get; use sync\.OnceValue\(func\(\) \*Config { … }\), which re-panics on every call after a panic, where Once\.Do returns silently, and turns runtime\.Goexit \(t\.Fatal, t\.Skip\) into a panic \(Go 1\.21\)$`
	return cfg
}

func Pair() (*Config, error) {
	pairOnce.Do(func() { pairCfg, pairErr = loadErr() }) // want `^sync\.Once pairOnce only guards Pair; use sync\.OnceValues\(func\(\) \(\*Config, error\) { … }\), which re-panics on every call after a panic, where Once\.Do returns silently, and turns runtime\.Goexit \(t\.Fatal, t\.Skip\) into a panic \(Go 1\.21\)$`
	return pairCfg, pairErr
}

// Function-local shape: a local Once guarding one function literal that is
// returned, assigned or declared.
func returned(ch chan int) func() {
	var once sync.Once
	return func() {
		once.Do(func() { close(ch) }) // want `^sync\.Once once only guards the function literal; use sync\.OnceFunc\(func\(\) { … }\), which re-panics on every call after a panic, where Once\.Do returns silently, and turns runtime\.Goexit \(t\.Fatal, t\.Skip\) into a panic \(Go 1\.21\)$`
	}
}

func assigned(ch chan int) (func(), func()) {
	var once, again sync.Once
	cleanup := func() {
		once.Do(func() { close(ch) }) // want `^sync\.Once once only guards the function literal; use sync\.OnceFunc\(`
	}
	var other func()
	other = func() {
		again.Do(func() { close(ch) }) // want `^sync\.Once again only guards the function literal; use sync\.OnceFunc\(`
	}
	return cleanup, other
}

func declared(ch chan int) func() {
	var once sync.Once
	var cleanup = func() {
		once.Do(func() { close(ch) }) // want `^sync\.Once once only guards the function literal; use sync\.OnceFunc\(`
	}
	return cleanup
}

func localValue() func() *Config {
	var once sync.Once
	var c *Config
	return func() *Config {
		once.Do(func() { c = load() }) // want `^sync\.Once once only guards the function literal; use sync\.OnceValue\(func\(\) \*Config { … }\)`
		return c
	}
}

func localValues() func() (*Config, error) {
	var once sync.Once
	var (
		c   *Config
		err error
	)
	return func() (*Config, error) {
		once.Do(func() { c, err = loadErr() }) // want `^sync\.Once once only guards the function literal; use sync\.OnceValues\(func\(\) \(\*Config, error\) { … }\)`
		return c, err
	}
}

// A Once declared inside a loop body is a new Once on every iteration, as
// the literal is.
func perIteration(chs []chan int) []func() {
	var fns []func()
	for _, ch := range chs {
		var once sync.Once
		f := func() {
			once.Do(func() { close(ch) }) // want `^sync\.Once once only guards the function literal; use sync\.OnceFunc\(`
		}
		fns = append(fns, f)
	}
	return fns
}

// Inside a block that runs once per call, such as an if.
func inIf(ok bool, ch chan int) func() {
	var once sync.Once
	if ok {
		return func() {
			once.Do(func() { close(ch) }) // want `^sync\.Once once only guards the function literal; use sync\.OnceFunc\(`
		}
	}
	return nil
}

// main outside package main is an ordinary function.
var mainOnce sync.Once

func main() {
	mainOnce.Do(func() {}) // want `^sync\.Once mainOnce only guards main; use sync\.OnceFunc\(`
}
