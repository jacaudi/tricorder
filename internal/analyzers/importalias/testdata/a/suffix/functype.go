package suffix

import sm "net/smtp" // want `^import "net/smtp" is renamed to sm without a collision; drop the alias \(Go code review comments: imports\)$`

// Hook's result is named like the package but scopes over no code.
type Hook func(s string) (smtp sm.Auth)
