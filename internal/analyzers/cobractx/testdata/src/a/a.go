package a

import (
	"context"
	"time"

	"github.com/spf13/cobra"
)

type fakeContext struct{}

func (fakeContext) Background() context.Context { return nil }

func work(ctx context.Context) error { return ctx.Err() }

func handler(cmd *cobra.Command, args []string) error {
	if err := work(context.Background()); err != nil { // want `command handler calls context.Background\(\); use cmd.Context\(\), or context.WithoutCancel\(cmd.Context\(\)\) for work that must outlive cancellation \(Google Go best practices: complex command-line interfaces\)`
		return err
	}
	ctx, cancel := context.WithTimeout(context.TODO(), time.Second) // want `command handler calls context.TODO\(\); use cmd.Context\(\), or context.WithoutCancel\(cmd.Context\(\)\) for work that must outlive cancellation \(Google Go best practices: complex command-line interfaces\)`
	defer cancel()
	_ = work(ctx)
	go func() {
		_ = work(context.Background()) // want `command handler calls context.Background\(\)`
	}()

	var local fakeContext
	_ = local.Background()
	if err := callee(); err != nil {
		return err
	}
	return work(cmd.Context())
}

func callee() error {
	return work(context.Background())
}

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:  "root",
		RunE: handler,
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			_ = work(context.Background())
			return nil, 0
		},
	}
	cmd.PreRunE = func(cmd *cobra.Command, args []string) error {
		return work(context.TODO()) // want `command handler calls context.TODO\(\)`
	}
	return cmd
}

func newOuterCmd() *cobra.Command {
	return &cobra.Command{
		Use: "outer",
		RunE: func(cmd *cobra.Command, args []string) error {
			inner := &cobra.Command{
				Use: "inner",
				RunE: func(cmd *cobra.Command, args []string) error {
					return work(context.Background()) // want `command handler calls context.Background\(\)`
				},
			}
			return inner.RunE(cmd, args)
		},
	}
}

func main() {
	_ = newRootCmd().ExecuteContext(context.Background())
}
