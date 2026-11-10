// Package appendclone reports append(s[:0:0], s...) and append([]T(nil), s...),
// which copy a slice the way Go 1.21 slices.Clone does (modern-go-guidelines;
// Phase 4 design §5.6).
package appendclone
