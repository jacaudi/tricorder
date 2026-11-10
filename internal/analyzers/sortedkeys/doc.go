// Package sortedkeys reports a loop that collects the keys or values of a
// map into a slice, which Go 1.23 slices.Collect and slices.Sorted with
// maps.Keys or maps.Values replace (modern-go-guidelines; Phase 4 design
// §6.3).
package sortedkeys
