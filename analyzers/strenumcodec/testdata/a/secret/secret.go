// Package secret holds a redacting Secret that has two constants (design D92).
package secret

type Secret string

const (
	None    Secret = ""
	Default Secret = "changeme"
)

func (s Secret) MarshalJSON() ([]byte, error) { return []byte(`"****"`), nil }

func (s Secret) MarshalText() ([]byte, error) { return []byte("****"), nil }

func (s *Secret) UnmarshalJSON(data []byte) error {
	*s = Secret(data)
	return nil
}

type Token string

const (
	TokenNone    Token = ""
	TokenDefault Token = "changeme"
)

func (t Token) MarshalText() ([]byte, error) { return []byte("****"), nil } // want `string enum Token declares MarshalText`
