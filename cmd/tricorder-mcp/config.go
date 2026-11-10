package main

import (
	"cmp"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
)

// ponytail: the one setting is read straight from the environment, with no Viper
// instance; move to the go-standards §10 pattern when a second setting or a config file appears.
const (
	// addrEnv selects Streamable HTTP and the address it listens on. Unset, the
	// server speaks MCP over stdio.
	addrEnv = "TRICORDER_MCP_ADDR"

	// loopbackHost is the host a bare port gets: a plaintext listener is reachable
	// from this machine only unless the operator names another host.
	loopbackHost = "127.0.0.1"
)

// parseAddr turns the value of TRICORDER_MCP_ADDR into a listen address: "" for
// stdio, otherwise host:port, where a bare port or ":port" listens on loopback.
func parseAddr(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	hostPort := raw
	if !strings.Contains(raw, ":") {
		hostPort = ":" + raw
	}
	host, portText, err := net.SplitHostPort(hostPort)
	if err == nil {
		var port uint64
		if port, err = strconv.ParseUint(portText, 10, 16); err == nil && port == 0 {
			err = errors.New("port must be 1 to 65535")
		}
	}
	if err != nil {
		return "", fmt.Errorf("%s=%q: want [host:]port, such as 8080 or 127.0.0.1:8080: %w", addrEnv, raw, err)
	}
	return net.JoinHostPort(cmp.Or(host, loopbackHost), portText), nil
}
