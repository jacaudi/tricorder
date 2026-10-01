// Package pflag is a minimal stub of github.com/spf13/pflag for tests.
package pflag

// Value mirrors pflag.Value.
type Value interface {
	String() string
	Set(string) error
	Type() string
}

// Flag mirrors pflag.Flag.
type Flag struct{ Name string }

// FlagSet mirrors pflag.FlagSet.
type FlagSet struct{}

func (f *FlagSet) Bool(name string, value bool, usage string) *bool { return new(bool) }

func (f *FlagSet) StringVarP(p *string, name, shorthand string, value string, usage string) {}

func (f *FlagSet) VarPF(value Value, name, shorthand, usage string) *Flag { return nil }

func (f *FlagSet) Func(name string, usage string, fn func(string) error) {}

func (f *FlagSet) Lookup(name string) *Flag { return nil }

func (f *FlagSet) Set(name, value string) error { return nil }

func (f *FlagSet) GetString(name string) (string, error) { return "", nil }

func (f *FlagSet) MarkDeprecated(name string, usageMessage string) error { return nil }

func (f *FlagSet) MarkHidden(name string) error { return nil }

// Other is not in pflag. It gives the tests a pflag method that has name and
// usage parameters and is not on a FlagSet.
type Other struct{}

func (Other) Bool(name string, value bool, usage string) *bool { return new(bool) }

func String(name string, value string, usage string) *string { return new(string) }

func IntP(name, shorthand string, value int, usage string) *int { return new(int) }

func Lookup(name string) *Flag { return nil }
