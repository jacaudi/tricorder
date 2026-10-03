package fixture

type dialSettings struct{ retries int }

// DialOption configures a dial.
type DialOption func(*dialSettings)

// Retries sets the retry count; optionstyle wants WithRetries.
func Retries(n int) DialOption {
	return func(s *dialSettings) { s.retries = n }
}
