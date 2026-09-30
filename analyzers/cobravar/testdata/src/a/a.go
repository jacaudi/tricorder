package a

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{Use: "root"} // want `package-level cobra command var rootCmd; build it in a newXxxCmd\(\) constructor`

var valueCmd cobra.Command // want `package-level cobra command var valueCmd`

var (
	firstCmd, secondCmd = &cobra.Command{}, &cobra.Command{} // want `var firstCmd` `var secondCmd`
)

type cmdAlias = cobra.Command

var aliasCmd *cmdAlias // want `package-level cobra command var aliasCmd`

var _ = &cobra.Command{Use: "blank"}

var allCmds []*cobra.Command

var useName = "root"

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{Use: useName}
	return cmd
}

type app struct {
	root *cobra.Command
}

var byName map[string]*cobra.Command

var newCmd func() *cobra.Command
