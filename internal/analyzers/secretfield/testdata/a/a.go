package a

import (
	"fmt"
	"io"
	"log/slog"
	"os"

	"a/bsecret"
)

type Secret string

func (s Secret) Format(f fmt.State, _ rune) { _, _ = io.WriteString(f, "****") }

func (s Secret) LogValue() slog.Value { return slog.StringValue("****") }

type client struct { // want `struct client holds a Secret in unexported field token; fmt and slog bypass its redaction, so implement Format and LogValue on client`
	addr  string
	token Secret
}

type safeClient struct {
	token *Secret
}

func (c safeClient) Format(f fmt.State, _ rune) { _, _ = io.WriteString(f, "safeClient") }

func (c safeClient) LogValue() slog.Value { return slog.StringValue("safeClient") }

type ptrClient struct { // want `struct ptrClient holds a Secret in unexported field key`
	key Secret
}

func (c *ptrClient) Format(f fmt.State, _ rune) { _, _ = io.WriteString(f, "ptrClient") }

func (c *ptrClient) LogValue() slog.Value { return slog.StringValue("ptrClient") }

type halfClient struct { // want `struct halfClient holds a Secret in unexported field key`
	key Secret
}

func (c halfClient) Format(f fmt.State, _ rune) { _, _ = io.WriteString(f, "halfClient") }

func (c halfClient) LogValue() string { return "halfClient" }

type Exposed struct {
	Token Secret
}

type ptrSecretClient struct { // want `struct ptrSecretClient holds a Secret in unexported field key`
	key *Secret
}

func percentP(s Secret, b bsecret.Secret, name string) {
	fmt.Printf("%p\n", s)                       // want `%p prints a Secret's raw value; use %v`
	_ = fmt.Sprintf("%v and %p", name, s)       // want `%p prints a Secret's raw value`
	_, _ = fmt.Fprintf(os.Stdout, "%-8p|\n", s) // want `%p prints a Secret's raw value`
	fmt.Printf("%p\n", b)
	fmt.Printf("%p\n", &s)
	fmt.Printf("%v\n", s)
	fmt.Printf("%%p %v\n", s)
	fmt.Printf("%[1]p\n", s)
	fmt.Printf("%*p\n", 8, s)
	format := "%p\n"
	fmt.Printf(format, s)
	args := []any{s}
	fmt.Printf("%p\n", args...)
}

type Config struct {
	Port          int    `mapstructure:"port"`
	Password      string `mapstructure:"password"` // want `config field Password looks like a secret; make it a Secret`
	APIKey        string // want `config field APIKey looks like a secret`
	ClientSecret  []byte `mapstructure:"client_secret"` // want `config field ClientSecret looks like a secret`
	apiToken      string // want `config field apiToken looks like a secret`
	TokenURL      string `mapstructure:"token_url"`
	PasswordFile  string `mapstructure:"password_file"`
	SecretName    string `mapstructure:"secret_name"`
	TokenID       string `mapstructure:"token_id"`
	TokenTTL      int    `mapstructure:"token_ttl"`
	DBPassword    Secret `mapstructure:"db_password"`
	PasswordHash  string `mapstructure:"password_hash"`
	TokenSealed   string `mapstructure:"token_sealed"`
	SecretRef     string `mapstructure:"secret_ref"`
	TokenURI      string `mapstructure:"token_uri"`
	SecretPath    string `mapstructure:"secret_path"`
	TokenEndpoint string `mapstructure:"token_endpoint"`
	APIKeyEnv     string `mapstructure:"api_key_env"`
	APIToken             // want `config field APIToken looks like a secret`
}

// APIToken is an embedded string field; it is checked by its type name.
type APIToken string

type Form struct {
	Password string `json:"password"`
}

// EnvConfig is decoded by caarlos0/env, as konflate's config is.
type EnvConfig struct {
	Token string `env:"KONFLATE_TOKEN,unset"` // want `^config field Token looks like a secret; make it a Secret \(go-standards §15\.2\)$`
}

type EnvconfigConfig struct {
	Password string `envconfig:"DB_PASSWORD"` // want `^config field Password looks like a secret;`
}

type KoanfConfig struct {
	ClientSecret string `koanf:"client_secret"` // want `^config field ClientSecret looks like a secret;`
}

// XenvConfig's tag key is xenv, not env: not a config struct.
type XenvConfig struct {
	Token string `xenv:"TOKEN"`
}
