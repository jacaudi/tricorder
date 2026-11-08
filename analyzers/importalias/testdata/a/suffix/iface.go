package suffix

import ml "net/mail" // want `^import "net/mail" is renamed to ml without a collision; drop the alias \(Go code review comments: imports\)$`

// Getter's parameter is named like the package but has no scope over any code.
type Getter interface {
	Get(mail string) (*ml.Address, error)
}
