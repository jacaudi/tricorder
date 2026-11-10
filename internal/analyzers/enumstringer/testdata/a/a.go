package a

type Status int // want `enum type Status has no String method`

const (
	Active Status = iota
	Destroying
	Abandoned
)

type Level int

const (
	Low Level = iota + 1
	High
)

func (l Level) String() string { return "level" }

type Phase uint8 // want `enum type Phase has no String method`

const (
	Starting Phase = iota + 1
	Running
)

type Flag uint

const (
	FlagA Flag = 1 << iota
	FlagB
)

type ByteSize float64

const (
	KB ByteSize = 1 << (10 * (iota + 1))
	MB
)

type Port int

const (
	HTTP  Port = 80
	HTTPS Port = 443
)

type Color string

const (
	Red   Color = "red"
	Green Color = "green"
)

type Single int

const (
	OnlyOne Single = iota
)

type PtrString int // want `enum type PtrString has no String method`

const (
	P1 PtrString = iota
	P2
)

func (p *PtrString) String() string { return "p" }

type Mode int // want `enum type Mode has no String method`

type modeAlias = Mode

const (
	ModeA modeAlias = iota
	ModeB
)
