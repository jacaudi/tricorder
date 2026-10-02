package a

import "github.com/spf13/cobra"

const (
	shortConst = "apply a plan."
	hidden     = true
	empty      = ""
)

type lookalike struct {
	Short string
	RunE  func(cmd *cobra.Command, args []string) error
}

func run(cmd *cobra.Command, args []string) error { return nil }

func describe() string { return "built at run time." }

func commands(dynamic string, hide bool) []*cobra.Command {
	period := &cobra.Command{
		Use:   "period",
		Short: "Apply a plan.", // want `Short ends with a period; drop it \(go-standards §6.2\)`
	}
	lower := &cobra.Command{
		Use:   "lower",
		Short: "apply a plan", // want `Short starts lower-case; use sentence case \(go-standards §6.2\)`
	}
	both := cobra.Command{
		Use:   "both",
		Short: shortConst, // want `Short ends with a period` `Short starts lower-case`
	}
	noHelp := &cobra.Command{ // want `runnable command without Long and Example; set Long and Example, agents read help text \(go-standards §6.2\)`
		Use:   "no-help",
		Short: "Apply a plan",
		RunE:  run,
	}
	noLong := &cobra.Command{ // want `runnable command without Long; set Long, agents read help text`
		Use:     "no-long",
		Example: "  tool no-long",
		Run:     func(cmd *cobra.Command, args []string) {},
	}
	noExample := &cobra.Command{ // want `runnable command without Example; set Example, agents read help text`
		Use:  "no-example",
		Long: "Applies the plan.",
		RunE: run,
	}
	emptyHelp := &cobra.Command{ // want `runnable command without Long and Example`
		Use:     "empty-help",
		Long:    "",
		Example: empty,
		RunE:    run,
	}
	notHidden := &cobra.Command{ // want `runnable command without Long and Example`
		Use:    "not-hidden",
		Hidden: false,
		RunE:   run,
	}
	maybeHidden := &cobra.Command{ // want `runnable command without Long and Example`
		Use:    "maybe-hidden",
		Hidden: hide,
		RunE:   run,
	}
	hiddenShort := &cobra.Command{
		Use:    "hidden-short",
		Hidden: true,
		Short:  "Apply a plan.", // want `Short ends with a period`
		RunE:   run,
	}
	lateHelp := &cobra.Command{ // want `runnable command without Long and Example`
		Use:  "late-help",
		RunE: run,
	}
	lateHelp.Long = "Set by assignment: the literal is judged by its own keys (design D102)."
	lateHelp.Example = "  tool late-help"
	_ = lookalike{Short: "not a command.", RunE: run}
	elided := []*cobra.Command{
		{Use: "elided", RunE: run}, // want `runnable command without Long and Example`
	}

	complete := &cobra.Command{
		Use:     "complete",
		Short:   "Apply a plan",
		Long:    "Applies the plan produced by `tool plan`.",
		Example: "  tool complete --json",
		RunE:    run,
	}
	group := &cobra.Command{
		Use:   "group",
		Short: "Manage plans",
	}
	isHidden := &cobra.Command{
		Use:    "hidden",
		Hidden: true,
		RunE:   run,
	}
	hiddenConst := &cobra.Command{
		Use:    "hidden-const",
		Hidden: hidden,
		RunE:   run,
	}
	computed := &cobra.Command{
		Use:     "computed",
		Short:   describe(),
		Long:    dynamic,
		Example: dynamic,
		RunE:    run,
	}
	digit := &cobra.Command{
		Use:   "digit",
		Short: "2FA setup",
	}
	titleCase := &cobra.Command{
		Use:   "title-case",
		Short: "Apply A Plan",
	}
	blank := &cobra.Command{
		Use:   "blank",
		Short: "",
	}
	assigned := &cobra.Command{Use: "assigned"}
	assigned.Short = "set by assignment."
	assigned.RunE = run

	return append(elided, hiddenShort, lateHelp, period, lower, &both, noHelp, noLong, noExample, emptyHelp, notHidden, maybeHidden,
		complete, group, isHidden, hiddenConst, computed, digit, titleCase, blank, assigned)
}

// shortEdges holds the Short edge cases of design D109: Short is judged after
// its surrounding white space is trimmed, and a first word with an upper-case
// letter in it (gRPC, iOS) is not lower-case.
func shortEdges() []*cobra.Command {
	return []*cobra.Command{
		{Use: "trailing-space", Short: "Apply a plan. "},    // want `Short ends with a period`
		{Use: "trailing-newline", Short: "Apply a plan.\n"}, // want `Short ends with a period`
		{Use: "leading-space", Short: " apply a plan"},      // want `Short starts lower-case`
		{Use: "ellipsis", Short: "Loading..."},              // want `Short ends with a period`
		{Use: "later-word", Short: "grpc Gateway"},          // want `Short starts lower-case`
		{Use: "tab", Short: "grpc\tGateway"},                // want `Short starts lower-case`
		{Use: "proper-noun", Short: "kubectl plugin"},       // want `Short starts lower-case`
		{Use: "mixed-period", Short: "gRPC gateway."},       // want `Short ends with a period`
		{Use: "mixed-case", Short: "gRPC gateway"},
		{Use: "mixed-case-padded", Short: " iOS build "},
		{Use: "one-word", Short: "eBPF"},
		{Use: "spaces", Short: "   "},
	}
}
