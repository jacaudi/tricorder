package a

import (
	"flag"

	"github.com/spf13/pflag"
)

const (
	goodName = "log-format"
	badName  = "logFormat"
)

func define(fs *pflag.FlagSet, dynamic string) {
	var s string

	fs.Bool("dry_run", false, "usage")    // want `flag name "dry_run" is not kebab-case; use lower-case words joined by '-' \(go-standards §6\)`
	fs.Bool("DryRun", false, "usage")     // want `flag name "DryRun" is not kebab-case`
	fs.Bool("dry--run", false, "usage")   // want `flag name "dry--run" is not kebab-case`
	fs.Bool("-dry-run", false, "usage")   // want `flag name "-dry-run" is not kebab-case`
	fs.Bool("dry-run-", false, "usage")   // want `flag name "dry-run-" is not kebab-case`
	fs.Bool("dry run", false, "usage")    // want `flag name "dry run" is not kebab-case`
	fs.Bool("", false, "usage")           // want `flag name "" is not kebab-case`
	fs.Bool(badName, false, "usage")      // want `flag name "logFormat" is not kebab-case`
	pflag.String("Global", "", "usage")   // want `flag name "Global" is not kebab-case`
	fs.Bool("dry"+"_run", false, "usage") // want `flag name "dry_run" is not kebab-case`

	fs.BoolP("verbose", "vv", false, "usage")       // want `flag shorthand "vv" is more than one ASCII character; pflag panics on it at startup \(go-standards §6\)`
	fs.StringVarP(&s, "output", "out", "", "usage") // want `flag shorthand "out" is more than one ASCII character`
	fs.BoolP("ünicode", "é", false, "usage")        // want `flag name "ünicode" is not kebab-case` `flag shorthand "é" is more than one ASCII character`
	pflag.BoolP("Quiet_Mode", "qq", false, "usage") // want `flag name "Quiet_Mode" is not kebab-case` `flag shorthand "qq" is more than one ASCII character`

	fs.BoolP(
		"Multi_Line", // want `flag name "Multi_Line" is not kebab-case`
		"ml",         // want `flag shorthand "ml" is more than one ASCII character`
		false, "usage")

	fs.Bool("dry-run", false, "usage")
	fs.Bool("v2", false, "usage")
	fs.Bool("2fa", false, "usage")
	fs.Bool(goodName, false, "usage")
	fs.BoolP("verbose", "v", false, "usage")
	fs.BoolP("quiet", "", false, "usage")
	fs.StringVarP(&s, "output", "o", "", "usage")
	pflag.String("global", "", "usage")

	fs.Bool(dynamic, false, "usage")
	fs.BoolP("force", dynamic, false, "usage")

	fs.Lookup("Not_Defined")
	fs.MarkDeprecated("Old_Name", "use --new-name")

	flag.Bool("std_lib", false, "usage")
}
