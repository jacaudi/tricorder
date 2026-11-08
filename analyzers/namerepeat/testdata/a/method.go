package a

import (
	"fmt"
	"io"
)

// Config is a fixture type.
type Config struct{}

func (c *Config) WriteConfigTo() {} // want `^method WriteConfigTo repeats its receiver type Config; drop it from the name \(Google best practices: avoid repetition\)$`

func (c *Config) Write() {}

// A value receiver and an unnamed receiver are both reported.
func (c Config) LoadConfig() {} // want `^method LoadConfig repeats its receiver type Config; drop it from the name`

func (Config) DumpConfig() {} // want `^method DumpConfig repeats its receiver type Config; drop it from the name`

// Case does not matter: the unexported configWrite repeats Config.
func (c *Config) configWrite() {} // want `^method configWrite repeats its receiver type Config; drop it from the name`

// A method named like its type has nothing left once the type is dropped, so no
// rename could follow the advice.
func (c *Config) Config() {}

// A word that only starts with the type's word is another word.
func (c *Config) WriteConfigs() {}

func (c *Config) Configure() {}

// ServerConfig has the words Server and Config, in that order.
type ServerConfig struct{}

func (s *ServerConfig) LoadServerConfig() {} // want `^method LoadServerConfig repeats its receiver type ServerConfig; drop it from the name`

// Order matters.
func (s *ServerConfig) ConfigServer() {}

// The words must be contiguous.
func (s *ServerConfig) ServerThenConfig() {}

// One of the words is not enough.
func (s *ServerConfig) ServerOnly() {}

func (s *ServerConfig) ConfigOnly() {}

// A generic receiver is judged by its type's name.
type Box[T any] struct{}

func (b *Box[T]) UnwrapBox() {} // want `^method UnwrapBox repeats its receiver type Box; drop it from the name`

func (b *Box[T]) Unbox() {}

// Names with a mixed-case initialism split oddly (I, Pv4, Addr; O, Auth2), so
// the words are matched as a joined run.
type IPv4Addr struct{}

func (a *IPv4Addr) ParseIPv4AddrFast() {} // want `^method ParseIPv4AddrFast repeats its receiver type IPv4Addr; drop it from the name`

func (a *IPv4Addr) Parse() {}

type OAuth2 struct{}

func (o *OAuth2) RefreshOAuth2Token() {} // want `^method RefreshOAuth2Token repeats its receiver type OAuth2; drop it from the name`

func (o *OAuth2) Refresh() {}

// An alias is judged under its own name and under the name of the type it
// stands for.
type Cfg = Config

func (c *Cfg) DeleteCfg() {} // want `^method DeleteCfg repeats its receiver type Cfg; drop it from the name`

func (c *Cfg) ParseConfig() {} // want `^method ParseConfig repeats its receiver type Config; drop it from the name`

func (c *Cfg) Read() {}

// An alias may stand for a pointer.
type PtrCfg = *Config

func (p PtrCfg) DumpPtrCfg() {} // want `^method DumpPtrCfg repeats its receiver type PtrCfg; drop it from the name`

func (p PtrCfg) CopyConfig() {} // want `^method CopyConfig repeats its receiver type Config; drop it from the name`

// A function is not a method, and an interface method has no receiver.
func WriteConfig(c *Config) {}

type Writer interface{ WriteConfig() }

// String satisfies fmt.Stringer, which fixes the name.
type String struct{}

func (String) String() string { return "" }

var _ fmt.Stringer = String{}

var _ io.Closer = io.NopCloser(nil)

// Close has the name io.Closer fixes but not its signature; its name is the type,
// so there is nothing to drop.
type Close struct{}

func (Close) Close(n int) {}

// Error implements the predeclared error interface, which no import declares
// and which fixes the name.
type Error struct{}

func (e *Error) Error() string { return "" }

// A method that is not named Error is reported even with error's signature.
type Packet struct{}

func (p *Packet) ReadPacket() string { return "" } // want `^method ReadPacket repeats its receiver type Packet; drop it from the name`

// A name that holds both the alias's name and its target's is reported once,
// under the first of them whose removal leaves a name that is free: dropping Cfg
// leaves Config, the method above, so the report names Config.
func (c *Cfg) CfgConfig() {} // want `^method CfgConfig repeats its receiver type Config; drop it from the name`

// The advice is skipped when the name without the type's words is already a
// method or a field of the receiver: dropping the type would collide.
type Store struct{ Count int }

func (s *Store) WriteTo() {}

func (s *Store) WriteStoreTo() {}

func (s *Store) CountStore() {}

func (s *Store) Open() {}

// A promoted method or field counts too.
type Holder struct {
	Store
	Label string
}

func (h *Holder) OpenHolder() {}

func (h *Holder) LabelHolder() {}

// An unexported name is looked up as unexported: dropping the type from
// storeFlush leaves flush, which exists, while storeSync leaves sync, which
// does not.
func (s *Store) flush() {}

func (s *Store) storeFlush() {}

func (s *Store) storeSync() {} // want `^method storeSync repeats its receiver type Store; drop it from the name`

// Only the receiver's own method set counts: Close is a method of another type.
func (s *Store) CloseStore() {} // want `^method CloseStore repeats its receiver type Store; drop it from the name`

// The name left must be an identifier: dropping Go from goFor leaves the
// keyword for, and dropping Config from Config_2 leaves 2.
type Go struct{}

func (g *Go) goFor() {}

func (g *Go) goTo() {} // want `^method goTo repeats its receiver type Go; drop it from the name`

func (c *Config) Config_2() {}

// A pointer-receiver method counts for a value receiver: the rename would
// collide for the addressable value too.
func (s *Store) Read() {}

func (s Store) ReadStore() {}
