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

// A method named like its type is the shortest repetition.
func (c *Config) Config() {} // want `^method Config repeats its receiver type Config; drop it from the name`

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

func (b *Box[T]) UnboxBox() {} // want `^method UnboxBox repeats its receiver type Box; drop it from the name`

func (b *Box[T]) Unbox() {}

// Names with a mixed-case initialism split oddly (I, Pv4, Addr; O, Auth2), so
// the words are matched as a joined run.
type IPv4Addr struct{}

func (a *IPv4Addr) ParseIPv4Addr() {} // want `^method ParseIPv4Addr repeats its receiver type IPv4Addr; drop it from the name`

func (a *IPv4Addr) Parse() {}

type OAuth2 struct{}

func (o *OAuth2) RefreshOAuth2() {} // want `^method RefreshOAuth2 repeats its receiver type OAuth2; drop it from the name`

func (o *OAuth2) Refresh() {}

// An alias is judged under its own name and under the name of the type it
// stands for.
type Cfg = Config

func (c *Cfg) WriteCfg() {} // want `^method WriteCfg repeats its receiver type Cfg; drop it from the name`

func (c *Cfg) ReadConfig() {} // want `^method ReadConfig repeats its receiver type Config; drop it from the name`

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

// Close has the name io.Closer fixes but not its signature.
type Close struct{}

func (Close) Close(n int) {} // want `^method Close repeats its receiver type Close; drop it from the name`

// Error implements the predeclared error interface, which no import declares
// and which fixes the name.
type Error struct{}

func (e *Error) Error() string { return "" }

// A method that is not named Error is reported even with error's signature.
type Packet struct{}

func (p *Packet) ReadPacket() string { return "" } // want `^method ReadPacket repeats its receiver type Packet; drop it from the name`

// A name that holds both the alias's name and its target's is reported once.
func (c *Cfg) CfgConfig() {} // want `^method CfgConfig repeats its receiver type Cfg; drop it from the name`
