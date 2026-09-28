// Package up001 shows receiver-name violations.
package up001

// Alpha is a fixture type.
type Alpha struct{ n int }

// Name returns the value.
func (this *Alpha) Name() int { return this.n } // UP-1: denylist this

// Echo is a fixture type.
type Echo struct{ n int }

// Name returns the value.
func (me *Echo) Name() int { return me.n } // UP-1: denylist me

// Bravo is a fixture type.
type Bravo struct{}

// Value returns a constant.
func (_ *Bravo) Value() int { return 1 } // UP-1: blank receiver

// Charlie is a fixture type.
type Charlie struct{ n int }

// Count returns the value.
func (charlie *Charlie) Count() int { return charlie.n } // UP-1: long (not 1-2 letters)

// Delta is a fixture type.
type Delta struct{ n int }

// Size returns the value.
func (q *Delta) Size() int { return q.n } // UP-1: does not abbreviate the type

// Foxtrot is a fixture type.
type Foxtrot struct{ n int }

// Size returns the value.
func (self *Foxtrot) Size() int { return self.n } // UP-1: denylist self
