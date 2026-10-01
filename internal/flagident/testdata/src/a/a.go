package a

import (
	"flag"

	"github.com/spf13/pflag"
)

type flagAlias = pflag.FlagSet

type local struct{}

func (local) Bool(name string, value bool, usage string) *bool { return new(bool) }

func three() (string, bool, string) { return "spread", false, "usage" }

func define(fs *pflag.FlagSet, value pflag.FlagSet, alias *flagAlias, v pflag.Value) {
	var s string
	fs.Bool("dry-run", false, "usage")                        // want `name`
	fs.StringVarP(&s, "output", "o", "", "usage")             // want `name` `shorthand`
	fs.VarPF(v, "level", "l", "usage")                        // want `name` `shorthand`
	fs.Func("on", "usage", func(string) error { return nil }) // want `name`
	value.Bool("by-value", false, "usage")                    // want `name`
	alias.Bool("by-alias", false, "usage")                    // want `name`
	(fs).Bool("paren", false, "usage")                        // want `name`
	pflag.String("global", "", "usage")                       // want `name`
	pflag.IntP("count", "c", 0, "usage")                      // want `name` `shorthand`

	fs.Lookup("dry-run")
	fs.Set("dry-run", "true")
	fs.GetString("output")
	fs.MarkDeprecated("output", "use --out")
	fs.MarkHidden("output")
	pflag.Lookup("global")

	bound := fs.Bool
	bound("method-value", false, "usage")

	fs.Bool(three())
	pflag.Other{}.Bool("not-a-flag-set", false, "usage")

	flag.Bool("stdlib", false, "usage")
	local{}.Bool("local", false, "usage")
}
