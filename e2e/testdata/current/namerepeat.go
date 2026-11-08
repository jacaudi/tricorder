package fixture

// Packet holds a payload.
type Packet struct{ body string }

func (p *Packet) ReadPacket() string { return p.body } // repeats the receiver type

// Label returns the packet's body in brackets.
func Label(p *Packet) string {
	bodyStr := "[" + p.body + "]" // repeats its type string
	return bodyStr
}
