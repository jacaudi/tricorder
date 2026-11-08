package ipv4

// Conn is a connection.
type Conn struct{}

// NewIPv4 splits as I, Pv4, which together spell the package name.
func NewIPv4() *Conn { return nil } // want `^constructor NewIPv4 repeats the package name; call it New \(Effective Go: package names\)$`

// NewIPv4Conn splits as I, Pv4, Conn.
func NewIPv4Conn() *Conn { return nil } // want `^NewIPv4Conn repeats the package name; call it NewConn \(Google style: repetitive with package\)$`

// NewIP is only part of the package name.
func NewIP() *Conn { return nil }
