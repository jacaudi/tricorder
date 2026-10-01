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

func generic[T any](cmd *cobra.Command, args []string) error {
	return nil
}

func newGenericCmd() *cobra.Command {
	return &cobra.Command{Use: "generic", RunE: generic[int]}
}

func newOuterCmd() *cobra.Command {
	return &cobra.Command{
		Use: "outer",
		RunE: func(cmd *cobra.Command, args []string) error { // want `handler`
			inner := &cobra.Command{
				Use: "inner",
				RunE: func(cmd *cobra.Command, args []string) error {
					return nil
				},
			}
			return inner.RunE(cmd, args)
		},
	}
}

type other struct{ RunE func() error }

func notCobra() {
	o := other{RunE: func() error { return nil }}
	o.RunE = nil
	_ = o
}
