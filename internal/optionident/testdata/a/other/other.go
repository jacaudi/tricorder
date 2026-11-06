package other

type settings struct{ n int } // want `^not option$`

// Option is an option type of this package, not of package a.
type Option func(*settings) // want `^option$`
