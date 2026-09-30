package health

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

// doc:begin

// State is the service lifecycle state that health probes report.
type State int

const (
	// Starting means the service is initializing and not yet serving.
	Starting State = iota
	// Ready means the service accepts traffic.
	Ready
	// Draining means the service is shutting down and rejects new traffic.
	Draining
	// Stopped means the service has stopped.
	Stopped
)

// String returns the state's name.
func (s State) String() string {
	switch s {
	case Starting:
		return "starting"
	case Ready:
		return "ready"
	case Draining:
		return "draining"
	case Stopped:
		return "stopped"
	default:
		return "unknown"
	}
}

// MarshalText encodes the state as its name, so every encoding carries the
// string form (§4.2).
func (s State) MarshalText() ([]byte, error) {
	if s < Starting || s > Stopped {
		return nil, fmt.Errorf("invalid state %d", int(s))
	}
	return []byte(s.String()), nil
}

// UnmarshalText decodes a state name and rejects unknown names.
func (s *State) UnmarshalText(text []byte) error {
	for c := range Stopped + 1 {
		if c.String() == string(text) {
			*s = c
			return nil
		}
	}
	return fmt.Errorf("unknown state %q", text)
}

// Checker serves liveness and readiness probes from the current State.
type Checker struct {
	state atomic.Int64
}

// Set records the current state.
func (c *Checker) Set(s State) { c.state.Store(int64(s)) }

// Current returns the current state.
func (c *Checker) Current() State { return State(c.state.Load()) }

// LivenessHandler reports 503 once the service has stopped; it checks no dependencies.
func (c *Checker) LivenessHandler(w http.ResponseWriter, _ *http.Request) {
	c.respond(w, c.Current() != Stopped)
}

// ReadinessHandler reports 503 unless the service is Ready.
func (c *Checker) ReadinessHandler(w http.ResponseWriter, _ *http.Request) {
	c.respond(w, c.Current() == Ready)
}

func (c *Checker) respond(w http.ResponseWriter, healthy bool) {
	if !healthy {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	if _, err := fmt.Fprintf(w, `{"status":%q}`, c.Current()); err != nil {
		return // the probe client went away; there is no one left to tell
	}
}

// doc:end
