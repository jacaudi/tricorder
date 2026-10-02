package silence

import (
	"context"
	"helpers"

	"github.com/spf13/cobra"
)

const yes = true

type app struct {
	root *cobra.Command
}

func (app) rootCmd() *cobra.Command { return &cobra.Command{Use: "method"} }

type gen[T any] struct{}

func (gen[T]) rootCmd() *cobra.Command { return &cobra.Command{Use: "generic"} }

type wrapper struct {
	*cobra.Command
}

type lookalike struct {
	SilenceUsage bool
}

type runner interface {
	Execute() error
}

type template struct{}

func (template) Execute() error { return nil }

func loud() *cobra.Command { return &cobra.Command{Use: "loud"} }

func loudValue() cobra.Command { return cobra.Command{Use: "loud-value"} }

func loudFalse() *cobra.Command {
	return &cobra.Command{Use: "loud-false", SilenceUsage: false}
}

func loudVar() *cobra.Command {
	cmd := &cobra.Command{Use: "loud-var"}
	cmd.SilenceErrors = true
	return cmd
}

func loudBranch(json bool) *cobra.Command {
	if json {
		return &cobra.Command{Use: "json", SilenceUsage: true}
	}
	return &cobra.Command{Use: "text"}
}

func loudWithHandler() *cobra.Command {
	return &cobra.Command{
		Use:  "loud-with-handler",
		RunE: func(cmd *cobra.Command, args []string) error { return nil },
	}
}

func silenced() *cobra.Command {
	return &cobra.Command{Use: "silenced", SilenceUsage: true}
}

func silencedConst() *cobra.Command {
	return &cobra.Command{Use: "silenced-const", SilenceUsage: yes}
}

func silencedLater() *cobra.Command {
	cmd := &cobra.Command{Use: "silenced-later"}
	cmd.SilenceUsage = true
	return cmd
}

func silencedInLiteral() *cobra.Command {
	cmd := &cobra.Command{Use: "silenced-in-literal"}
	func() { cmd.SilenceUsage = true }()
	return cmd
}

func opaque() *cobra.Command { return helpers.New() }

func asRunner() runner { return &cobra.Command{Use: "runner"} }

func namedBare() (cmd *cobra.Command) {
	cmd = &cobra.Command{Use: "named-bare"}
	return
}

func namedExplicit() (cmd *cobra.Command) {
	cmd = &cobra.Command{Use: "named-explicit"}
	return cmd
}

func loudParens() *cobra.Command {
	cmd := &cobra.Command{Use: "loud-parens"}
	return (cmd)
}

func twoBools() (bool, bool) { return true, true }

func implementedElsewhere() *cobra.Command

func mixed(remote bool) *cobra.Command {
	if remote {
		return helpers.New()
	}
	return &cobra.Command{Use: "mixed"}
}

func reassigned() *cobra.Command {
	cmd := &cobra.Command{Use: "first"}
	cmd = &cobra.Command{Use: "second"}
	return cmd
}

func reported(ctx context.Context, a app) {
	_ = loud().Execute()               // want `root command runs without SilenceUsage; set SilenceUsage: true so runtime errors don't print usage \(go-standards §6.3\)`
	_, _ = loud().ExecuteC()           // want `root command runs without SilenceUsage`
	_ = loud().ExecuteContext(ctx)     // want `root command runs without SilenceUsage`
	_, _ = loud().ExecuteContextC(ctx) // want `root command runs without SilenceUsage`
	_ = loudFalse().Execute()          // want `root command runs without SilenceUsage`
	_ = loudVar().Execute()            // want `root command runs without SilenceUsage`
	_ = loudBranch(true).Execute()     // want `root command runs without SilenceUsage`
	_ = silencedInLiteral().Execute()  // want `root command runs without SilenceUsage`
	_ = a.rootCmd().Execute()          // want `root command runs without SilenceUsage`
	_ = gen[int]{}.rootCmd().Execute() // want `root command runs without SilenceUsage`
	_ = (loud()).Execute()             // want `root command runs without SilenceUsage`
	_ = loudWithHandler().Execute()    // want `root command runs without SilenceUsage`
	_ = loudParens().Execute()         // want `root command runs without SilenceUsage`
	_ = loud().
		ExecuteContext(ctx) // want `root command runs without SilenceUsage`

	fromCall := loud()
	_ = fromCall.Execute()   // want `root command runs without SilenceUsage`
	_ = (fromCall).Execute() // want `root command runs without SilenceUsage`

	fromLiteral := &cobra.Command{Use: "inline"}
	_ = fromLiteral.Execute() // want `root command runs without SilenceUsage`

	value := loudValue()
	_ = value.Execute() // want `root command runs without SilenceUsage`

	_ = func() error {
		inLiteral := loud()
		return inLiteral.Execute() // want `root command runs without SilenceUsage`
	}()
}

func notReported(ctx context.Context, a app, param *cobra.Command) {
	_ = silenced().Execute()
	_ = silencedConst().ExecuteContext(ctx)
	_ = silencedLater().Execute()

	inline := &cobra.Command{Use: "inline", SilenceUsage: true}
	_ = inline.Execute()

	_ = param.Execute()
	_ = a.root.Execute()
	_ = helpers.New().Execute()
	_ = opaque().Execute()
	_ = mixed(true).Execute()
	_ = namedBare().Execute()
	_ = namedExplicit().Execute()
	_ = asRunner().Execute()
	_ = implementedElsewhere().Execute()
	_ = reassigned().Execute()
	_ = (&cobra.Command{Use: "direct"}).Execute()

	twice := loud()
	twice = silenced()
	_ = twice.Execute()

	outer := loud()
	_ = func() error { return outer.Execute() }()

	_ = template{}.Execute()
}

func setInCaller() {
	root := loud()
	root.SilenceUsage = true
	_ = root.Execute()
}

func setThroughWrapper() {
	root := loud()
	w := wrapper{Command: root}
	w.SilenceUsage = true
	_ = root.Execute()
}

func setOnLookalike() {
	root := loud()
	var other lookalike
	other.SilenceUsage = true
	_ = root.Execute() // want `root command runs without SilenceUsage`
}

func setFalse() {
	root := loud()
	root.SilenceUsage = false
	_ = root.Execute() // want `root command runs without SilenceUsage`
}

func reassignedParameter(root *cobra.Command) error {
	if root == nil {
		root = loud()
	}
	return root.Execute()
}

func reassignedOuterVariable(debug bool) error {
	root := silenced()
	return func() error {
		if debug {
			root = loud()
		}
		return root.Execute()
	}()
}

var atInit = func() error {
	return loud().Execute() // want `root command runs without SilenceUsage`
}()

func setByTupleAssignment() {
	root := loud()
	_, root.SilenceUsage = twoBools()
	_ = root.Execute() // want `root command runs without SilenceUsage`
}

func setInLiteral() {
	root := loud()
	func() { root.SilenceUsage = true }()
	_ = root.Execute() // want `root command runs without SilenceUsage`
}

func configure(cmd *cobra.Command) { cmd.SilenceUsage = true }

func configureWith(ctx context.Context, cmd *cobra.Command) { cmd.SilenceUsage = true }

func builtAndPassed() *cobra.Command {
	cmd := &cobra.Command{Use: "built"}
	configure(cmd)
	return cmd
}

func builtWithChild() *cobra.Command {
	cmd := &cobra.Command{Use: "parent"}
	child := &cobra.Command{Use: "child"}
	cmd.AddCommand(child)
	return cmd
}

func passedInCaller() {
	root := loud()
	configure(root)
	_ = root.Execute()
}

func passedLiteralInCaller() {
	root := &cobra.Command{Use: "inline"}
	configure(root)
	_ = root.Execute()
}

func passedInConstructor() {
	_ = builtAndPassed().Execute()
	root := builtAndPassed()
	_ = root.Execute()
}

func passedAsLaterArgument(ctx context.Context) {
	root := loud()
	configureWith(ctx, root)
	_ = root.Execute()
}

func passedParenthesised() {
	root := loud()
	configure((root))
	_ = root.Execute()
}

func passedInNestedLiteral() {
	root := loud()
	func() { configure(root) }()
	_ = root.Execute()
}

func passedToConversion() {
	root := loud()
	_ = runner(root)
	_ = root.Execute()
}

func passedToBuiltin() {
	root := loud()
	println(root)
	_ = root.Execute()
}

func passedAfterExecute() {
	root := loud()
	_ = root.Execute()
	configure(root)
}

func configured(cmd *cobra.Command) *cobra.Command {
	cmd.SilenceUsage = true
	return cmd
}

func pair(a, b *cobra.Command) {}

func passedInsideAnotherCall() {
	root := loud()
	pair(configured(root), silenced())
	_ = root.Execute()
}

func receiverOnly() {
	root := loud()
	root.AddCommand(silenced())
	_ = root.Execute() // want `root command runs without SilenceUsage`
}

func anotherVariablePassed() {
	root := loud()
	other := loud()
	configure(other)
	_ = root.Execute() // want `root command runs without SilenceUsage`
	_ = other.Execute()
}

func sameNamePassed() {
	root := loud()
	{
		root := loud()
		configure(root)
	}
	_ = root.Execute() // want `root command runs without SilenceUsage`
}

func fieldPassed() {
	root := loud()
	println(root.Use)
	_ = root.Execute() // want `root command runs without SilenceUsage`
}

func constructorPassesChild() {
	_ = builtWithChild().Execute() // want `root command runs without SilenceUsage`
}

// Only the variable passed directly is unresolvable (design D116). A root
// that reaches a call some other way is still followed, so each of the next
// three is reported.

func setupApp(a app) { a.root.SilenceUsage = true }

func configureAll(cmds ...*cobra.Command) {}

func heldInLiteralPassed() {
	root := loud()
	setupApp(app{root: root})
	_ = root.Execute() // want `root command runs without SilenceUsage`
}

func aliasPassed() {
	root := loud()
	alias := root
	configure(alias)
	_ = root.Execute() // want `root command runs without SilenceUsage`
}

func heldInSlicePassed() {
	root := loud()
	cmds := []*cobra.Command{root}
	configureAll(cmds...)
	_ = root.Execute() // want `root command runs without SilenceUsage`
}

// A root passed to a method of another command is an argument of that call,
// so it is unresolvable.
func passedToMethod() {
	root := loud()
	parent := silenced()
	parent.AddCommand(root)
	_ = root.Execute()
}
