package a

// omitzero needs Go 1.24, so the module's version silences the rule.
type Below struct {
	N int `json:"n,omitempty"`
}
