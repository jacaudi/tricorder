package a

type Echo struct{}

func (me *Echo) Pointer() {} // want `^receiver name me is generic; use a one or two letter abbreviation of Echo \(Go code review comments: receiver names\)$`

func (me Echo) Value() {} // want `^receiver name me is generic; use a one or two letter abbreviation of Echo \(Go code review comments: receiver names\)$`

// Metric starts with M: me still abbreviates it, but the name is generic, and
// one diagnostic is reported per receiver, under the me clause.
type Metric struct{}

func (me *Metric) Name() {} // want `^receiver name me is generic; use a one or two letter abbreviation of Metric \(Go code review comments: receiver names\)$`

type Box[T any] struct{}

func (me *Box[T]) Generic() {} // want `^receiver name me is generic; use a one or two letter abbreviation of Box \(Go code review comments: receiver names\)$`

// A name that only starts with me is a different name.
func (mex *Echo) Longer() {}

// Case matters: Me is a two letter name judged by the abbreviation clause.
type Message struct{}

func (Me *Message) Capital() {}
