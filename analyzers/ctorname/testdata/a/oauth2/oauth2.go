package oauth2

// Client is a client.
type Client struct{}

// NewOAuth2Client splits as O, Auth2, Client.
func NewOAuth2Client() *Client { return nil } // want `^NewOAuth2Client repeats the package name; call it NewClient \(Google style: repetitive with package\)$`

// NewOAuth is only part of the package name.
func NewOAuth() *Client { return nil }
