// Package inband reports a function that signals failure with an in-band
// value: -1 or "" returned under an error or ok guard, where an extra error
// or ok result belongs (Google style: in-band errors; Phase 5 design §6.9).
package inband
