// Package pflag is a minimal stub of github.com/spf13/pflag for tests.
package pflag

// Flag mirrors pflag.Flag.
type Flag struct{ Name string }

// FlagSet mirrors pflag.FlagSet.
type FlagSet struct{}

func (f *FlagSet) Bool(name string, value bool, usage string) *bool { return new(bool) }

func (f *FlagSet) BoolP(name, shorthand string, value bool, usage string) *bool { return new(bool) }

func (f *FlagSet) StringVarP(p *string, name, shorthand string, value string, usage string) {}

func (f *FlagSet) Lookup(name string) *Flag { return nil }

func (f *FlagSet) MarkDeprecated(name string, usageMessage string) error { return nil }

func String(name string, value string, usage string) *string { return new(string) }

func BoolP(name, shorthand string, value bool, usage string) *bool { return new(bool) }
