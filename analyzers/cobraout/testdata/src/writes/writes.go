package writes

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

type printer struct{}

func (printer) Println(a ...any) {}

func isTerminal(fd uintptr) bool { return fd == 1 }

func handler(cmd *cobra.Command, args []string) error {
	fmt.Println("done")           // want `command handler writes to fmt.Println; write to cmd.OutOrStdout\(\) or cmd.ErrOrStderr\(\), not cmd.Print\*, which goes to stderr \(go-standards §6\)`
	fmt.Print("done")             // want `command handler writes to fmt.Print;`
	fmt.Printf("%s\n", "done")    // want `command handler writes to fmt.Printf;`
	fmt.Fprintln(os.Stdout, "ok") // want `command handler writes to os.Stdout;`
	fmt.Fprintln(os.Stderr, "ok") // want `command handler writes to os.Stderr;`
	print("done")                 // want `command handler writes to print;`
	println("done")               // want `command handler writes to println;`
	out := (os.Stdout)            // want `command handler writes to os.Stdout;`
	fmt.Fprintln(out, "ok")
	go func() {
		fmt.Println("nested") // want `command handler writes to fmt.Println;`
	}()

	os.Stdout.WriteString("done") // want `command handler writes to os.Stdout;`

	fmt.Fprintln(cmd.OutOrStdout(), "ok")
	fmt.Fprintln(cmd.ErrOrStderr(), "ok")
	child := exec.Command("true")
	child.Stdout = cmd.OutOrStdout()
	child.Stderr = cmd.ErrOrStderr()
	cmd.Println("ok")
	if isTerminal(os.Stdout.Fd()) || isTerminal((os.Stderr).Fd()) {
		return nil
	}
	if fi, err := os.Stdout.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 {
		return nil
	}
	if _, err := (os.Stderr).Stat(); err != nil {
		return err
	}
	if _, err := (os.Stdout.Stat)(); err != nil {
		return err
	}
	_ = os.Stdout.Name() // want `command handler writes to os.Stdout;`
	_ = os.Stdout.Stat   // want `command handler writes to os.Stdout;`
	var p printer
	p.Println("ok")
	_ = fmt.Sprintf("%s", "ok")
	_ = os.Stdin
	callee()
	return nil
}

func callee() {
	fmt.Println("a handler's callee is not the handler")
}

func notHandler() {
	fmt.Println("not a handler")
	fmt.Fprintln(os.Stderr, "not a handler")
}

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "root",
		SilenceUsage: true,
		RunE:         handler,
		PreRun: func(cmd *cobra.Command, args []string) {
			fmt.Println("literal") // want `command handler writes to fmt.Println;`
		},
	}
	cmd.Run = func(cmd *cobra.Command, args []string) {
		fmt.Fprintln(os.Stderr, "assigned") // want `command handler writes to os.Stderr;`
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
					fmt.Println("reported once") // want `command handler writes to fmt.Println;`
					return nil
				},
			}
			return inner.RunE(cmd, args)
		},
	}
}
