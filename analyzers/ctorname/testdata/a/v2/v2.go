package v2

// Client is a client.
type Client struct{}

// NewV2Client has a digit in the package name.
func NewV2Client() *Client { return nil } // want `^NewV2Client repeats the package name; call it NewClient \(Google style: repetitive with package\)$`

// NewV is only part of the package name.
func NewV() *Client { return nil }
