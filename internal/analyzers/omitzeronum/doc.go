// Package omitzeronum reports a json omitempty tag on a bool or numeric field,
// where Go 1.24's omitzero says the same thing (modern-go-guidelines Go 1.24;
// GS-82). modernize's omitzero owns struct and time fields.
package omitzeronum
