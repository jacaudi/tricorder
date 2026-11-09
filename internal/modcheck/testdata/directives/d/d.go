// Package d exercises every //tricorder:ignore form.
package d

func FlagPlain() {}

func FlagTrailing() {} //tricorder:ignore flags // trailing
func FlagNext()     {}

//tricorder:ignore flags // line above
func FlagAbove() {}

func FlagSeveral() {} //tricorder:ignore off,flags // several rules

func FlagNoReason() {} //tricorder:ignore flags

func FlagEmptyReason() {} //tricorder:ignore flags //

func FlagNoRule() {} //tricorder:ignore // why

func FlagUnknown() {} //tricorder:ignore flags,nosuch // why

func FlagIgnoreName() {} //tricorder:ignore ignore // why

//tricorder:ignore flags // unused: nothing is reported below
func Quiet() {}

//tricorder:ignore flags // a blank line in between

func FlagGap() {}

//tricorder:ignore off // names another rule
func FlagOtherRule() {}

func OffPlain() {}

func OffTrailing() {} //tricorder:ignore off // the rule that reports here

func FlagBare() {} //tricorder:ignore

func FlagBoth() {} //tricorder:ignore nosuch

func FlagForeignTool() {} //other:ignore flags // not this tool's directive

func FlagOtherName() {} //tricorder:keep flags // not the ignore directive
