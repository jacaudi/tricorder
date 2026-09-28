package a

import "github.com/spf13/cobra"

func newGoodCmd() *cobra.Command {
	return &cobra.Command{
		Use:    "good",
		RunE:   func(cmd *cobra.Command, args []string) error { return nil },
		PreRun: func(cmd *cobra.Command, args []string) {},
	}
}

func newBadCmd() *cobra.Command {
	return &cobra.Command{
		Use: "bad",
		Run: func(cmd *cobra.Command, args []string) {}, // want `Run swallows errors; use RunE`
	}
}

func valueLiteral() cobra.Command {
	return cobra.Command{Run: nil} // want `Run swallows errors; use RunE`
}

func assigned() {
	cmd := &cobra.Command{}
	cmd.Run = func(cmd *cobra.Command, args []string) {} // want `Run swallows errors; use RunE`
	cmd.RunE = func(cmd *cobra.Command, args []string) error { return nil }
}

type other struct{ Run func() }

func notCobra() {
	o := other{Run: func() {}}
	o.Run = nil
	_ = o
}

type cmdAlias = cobra.Command

func aliased() *cmdAlias { return &cmdAlias{Run: nil} } // want `Run swallows errors; use RunE`
