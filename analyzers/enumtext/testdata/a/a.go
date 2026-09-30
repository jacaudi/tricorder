package a

type Status int // want `iota enum Status lacks MarshalText and UnmarshalText; implement encoding.TextMarshaler and TextUnmarshaler`

const (
	Active Status = iota
	Destroying
)

type Level int // want `iota enum Level lacks UnmarshalText;`

const (
	Low Level = iota + 1
	High
)

func (l Level) MarshalText() ([]byte, error) { return []byte("level"), nil }

type Mode int // want `iota enum Mode lacks MarshalText;`

const (
	Read Mode = iota
	Write
)

func (m *Mode) MarshalText() ([]byte, error) { return []byte("mode"), nil }

func (m *Mode) UnmarshalText([]byte) error { return nil }

type Shape int // want `iota enum Shape lacks MarshalText;`

const (
	Circle Shape = iota
	Square
)

func (s Shape) MarshalText() string { return "shape" }

func (s *Shape) UnmarshalText([]byte) error { return nil }

type Color int // want `iota enum Color lacks MarshalText and UnmarshalText`

const (
	Red Color = iota
	Green
)

func (c Color) MarshalJSON() ([]byte, error) { return []byte(`"color"`), nil }

type Phase int

const (
	Starting Phase = iota
	Running
)

func (p Phase) MarshalText() ([]byte, error) { return []byte("phase"), nil }

func (p *Phase) UnmarshalText([]byte) error { return nil }

type state int

const (
	idle state = iota
	busy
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

type Variadic int // want `iota enum Variadic lacks UnmarshalText;`

const (
	VarA Variadic = iota
	VarB
)

func (v Variadic) MarshalText() ([]byte, error) { return []byte("variadic"), nil }

func (v *Variadic) UnmarshalText(b ...byte) error { return nil }
