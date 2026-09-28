// Package widget is a fixture for UP-13.
package widget

// WidgetFile is a fixture type.
type WidgetFile struct{ n int } // UP-13: type stutters (widget.WidgetFile)

// WidgetCount returns the count.
func WidgetCount(f *WidgetFile) int { return f.n } // UP-13: func stutters (widget.WidgetCount)

// NewWidget returns a WidgetFile.
func NewWidget() *WidgetFile { return &WidgetFile{n: 1} } // UP-13: constructor repeats package name (want New)
