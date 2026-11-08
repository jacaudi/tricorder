package widget

// Widget is the package's type.
type Widget struct{}

// Gadget is a second exported type, so the package is not Widget alone.
type Gadget struct{}

// NewWidget repeats the package name and nothing else. The package exports
// two types, so the advice is Google style's, not Effective Go's.
func NewWidget() *Widget { return &Widget{} } // want `^NewWidget repeats the package name; call it New \(Google style: repetitive with package\)$`

// NewWidgetWithName repeats the package name and adds a rest.
func NewWidgetWithName(name string) *Widget { return &Widget{} } // want `^NewWidgetWithName repeats the package name; call it NewWithName \(Google style: repetitive with package\)$`

// NewWidgetOf is generic; the type parameters do not matter.
func NewWidgetOf[T any](v T) *Widget { return &Widget{} } // want `^NewWidgetOf repeats the package name; call it NewOf \(Google style: repetitive with package\)$`

// NewWidget_Writer keeps its rest without the underscore.
func NewWidget_Writer() *Widget { return &Widget{} } // want `^NewWidget_Writer repeats the package name; call it NewWriter \(Google style: repetitive with package\)$`

// NewWIDGET is matched ignoring case.
func NewWIDGET() *Widget { return &Widget{} } // want `^NewWIDGET repeats the package name; call it New \(Google style: repetitive with package\)$`

// NewWidgets is a different word than widget.
func NewWidgets() []*Widget { return nil }

// NewWidgetry is a different word than widget.
func NewWidgetry() *Widget { return nil }

// NewMyWidget does not start with the package name.
func NewMyWidget() *Widget { return nil }

// NewGadget does not repeat the package name.
func NewGadget() *Gadget { return nil }

// Newwidget is not New followed by a word.
func Newwidget() *Widget { return nil }

// NewWidget on a method is not a constructor.
func (w *Widget) NewWidget() *Widget { return w }

// newWidget is not exported.
func newWidget() *Widget { return nil }

// MakeWidget has the package name but does not start with New.
func MakeWidget() *Widget { return nil }

// A blank function has a name with no words.
func _() {}

// Widgetize does not start with New.
func Widgetize() *Widget { return nil }

// NewWidgetFn is a function value, not a declaration.
var NewWidgetFn = func() *Widget { return nil }
