package up068

import "github.com/spf13/pflag"

// Verbose defines a pflag flag in a library.
func Verbose(fs *pflag.FlagSet) *bool {
	return fs.Bool("verbose", false, "verbose output") // UP-68: pflag flag defined in a library
}
