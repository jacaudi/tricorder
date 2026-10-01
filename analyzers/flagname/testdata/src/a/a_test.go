package a

import "github.com/spf13/pflag"

func defineInTest(fs *pflag.FlagSet) {
	fs.BoolP("In_Test", "tt", false, "usage")
}
