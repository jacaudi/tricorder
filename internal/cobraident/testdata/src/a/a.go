package a

import (
	"helpers"

	"github.com/spf13/cobra"
)

type app struct{}

func (app) run(cmd *cobra.Command, args []string) error { // want `handler`
	return nil
}

func shared(cmd *cobra.Command, args []string) error { // want `handler`
	return nil
}

func newRootCmd() *cobra.Command {
	var a app
	return &cobra.Command{
		Use:               "root",
		RunE:              a.run,
		PersistentPreRunE: shared,
		PreRunE: func(cmd *cobra.Command, args []string) error { // want `handler`
			return nil
		},
		PersistentPostRunE: helpers.Run,
		ValidArgsFunction: func(cmd *cobra.Command, args []string) []string {
			return nil
		},
	}
}

func newSubCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "sub"}
	cmd.RunE = shared
	cmd.Run = func(cmd *cobra.Command, args []string) {} // want `handler`
	return cmd
}

type other struct{ RunE func() error }

func notCobra() {
	o := other{RunE: func() error { return nil }}
	o.RunE = nil
	_ = o
}
