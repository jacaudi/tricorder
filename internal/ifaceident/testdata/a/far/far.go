// Package far declares interfaces that package a does not import directly.
package far

// Lonely is exported, but package a does not import far.
type Lonely interface{ Lonely() }

// Deep is embedded in dep.Outer, which package a does import.
type Deep interface{ Deep() }
