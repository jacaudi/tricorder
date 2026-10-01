package a

import (
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const constName = "region"

var rootFlags = (&cobra.Command{}).PersistentFlags()

var shared *pflag.FlagSet

type app struct {
	flags *pflag.FlagSet
}

type embedded struct {
	*cobra.Command
}

type fake struct{}

func (fake) PersistentFlags() *pflag.FlagSet { return &pflag.FlagSet{} }

func newRootCmd(dynamic string) *cobra.Command {
	cmd := &cobra.Command{Use: "root"}
	var s string

	cmd.PersistentFlags().Bool("dry-run", false, "usage")            // want `persistent flag "dry-run" is not a global concern; define it with cmd.Flags\(\) \(go-standards §6\)`
	cmd.PersistentFlags().StringVarP(&s, "output", "o", "", "usage") // want `persistent flag "output" is not a global concern`
	(cmd.PersistentFlags()).Bool("paren", false, "usage")            // want `persistent flag "paren" is not a global concern`
	cmd.PersistentFlags().Bool(constName, false, "usage")            // want `persistent flag "region" is not a global concern`

	pf := cmd.PersistentFlags()
	pf.Bool("force", false, "usage")    // want `persistent flag "force" is not a global concern`
	(pf).Bool("parens", false, "usage") // want `persistent flag "parens" is not a global concern`
	func() {
		pf.Bool("nested", false, "usage") // want `persistent flag "nested" is not a global concern`
	}()

	cmd.PersistentFlags().Bool(
		"multi-line", // want `persistent flag "multi-line" is not a global concern`
		false, "usage")

	var declared = cmd.PersistentFlags()
	declared.Bool("declared", false, "usage") // want `persistent flag "declared" is not a global concern`

	var late *pflag.FlagSet
	late = cmd.PersistentFlags()
	late.Bool("late", false, "usage") // want `persistent flag "late" is not a global concern`

	var value cobra.Command
	value.PersistentFlags().Bool("by-value", false, "usage") // want `persistent flag "by-value" is not a global concern`

	wrapped := embedded{Command: cmd}
	wrapped.PersistentFlags().Bool("promoted", false, "usage") // want `persistent flag "promoted" is not a global concern`

	cmd.PersistentFlags().Bool("json", false, "usage")
	cmd.PersistentFlags().Bool("verbose", false, "usage")
	cmd.PersistentFlags().StringVarP(&s, "config", "c", "", "usage")
	pf.StringVarP(&s, "log-format", "", "text", "usage")

	cmd.Flags().Bool("dry-run", false, "usage")
	local := cmd.Flags()
	local.Bool("local", false, "usage")

	reassigned := cmd.PersistentFlags()
	reassigned = cmd.Flags()
	reassigned.Bool("reassigned", false, "usage")

	cmd.PersistentFlags().Bool(dynamic, false, "usage")
	cmd.PersistentFlags().Lookup("dry-run")

	rootFlags.Bool("package-level", false, "usage")

	a := app{flags: cmd.PersistentFlags()}
	a.flags.Bool("in-field", false, "usage")
	addFlags(cmd.PersistentFlags())

	shared = cmd.PersistentFlags()
	shared.Bool("package-variable", false, "usage")

	fake{}.PersistentFlags().Bool("not-cobra", false, "usage")
	return cmd
}

func addFlags(fs *pflag.FlagSet) {
	fs.Bool("in-helper", false, "usage")
}

func addTo(cmd *cobra.Command, fs *pflag.FlagSet, global bool) {
	if global {
		fs = cmd.PersistentFlags()
	}
	fs.Bool("reassigned-parameter", false, "usage")
}

var registered = func() bool {
	(&cobra.Command{}).PersistentFlags().Bool("in-initializer", false, "usage") // want `persistent flag "in-initializer" is not a global concern`
	return true
}()

var registeredThroughVariable = func() bool {
	pf := (&cobra.Command{}).PersistentFlags()
	pf.Bool("in-initializer-variable", false, "usage")
	return true
}()
