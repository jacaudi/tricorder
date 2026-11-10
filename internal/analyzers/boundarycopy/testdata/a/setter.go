package a

import (
	"maps"
	"slices"
)

// Setters.

type Names []string

type Trip struct {
	bookings []string
	counts   map[string]int
	names    Names
	anything any
	inner    struct{ bookings []string }
}

func (t *Trip) SetBookings(b []string) { t.bookings = b } // want `^SetBookings stores the caller's slice b in t\.bookings, so later changes by the caller alter Trip; store slices\.Clone\(b\) \(Uber: copy slices and maps at boundaries\)$`

func (t *Trip) SetCounts(c map[string]int) { t.counts = c } // want `^SetCounts stores the caller's map c in t\.counts, so later changes by the caller alter Trip; store maps\.Clone\(c\) \(Uber: copy slices and maps at boundaries\)$`

func (t *Trip) SetNames(n Names) { t.names = n } // want `^SetNames stores the caller's slice n in t\.names`

func (t *Trip) SetBoth(b []string, c map[string]int) {
	t.bookings, t.counts = b, c // want `stores the caller's slice b in t\.bookings` `stores the caller's map c in t\.counts`
}

// Any field type holds the caller's slice.
func (t *Trip) SetAnything(b []string) { t.anything = b } // want `^SetAnything stores the caller's slice b in t\.anything`

// A value receiver is a receiver too.
func (t Trip) WithBookings(b []string) Trip {
	t.bookings = b // want `^WithBookings stores the caller's slice b in t\.bookings, so later changes by the caller alter Trip`
	return t
}

// So is an unexported receiver type, and a store in a closure.
type trips struct{ all []Trip }

func (t *trips) Later(all []Trip) func() {
	return func() { t.all = all } // want `^Later stores the caller's slice all in t\.all, so later changes by the caller alter trips; store slices\.Clone\(all\)`
}

// A local named maps hides the package.
func (t *Trip) Shadowed(c map[string]int) {
	maps := 0
	_ = maps
	t.counts = c // want `^Shadowed stores the caller's map c in t\.counts, so later changes by the caller alter Trip; store a copy \(Uber: copy slices and maps at boundaries\)$`
}

// Not reported.

func (t *Trip) setBookings(b []string) { t.bookings = b } // unexported

func (t *Trip) Add(b ...string) { t.bookings = b } // variadic: the call builds a new slice

func (t *Trip) SetCloned(b []string, c map[string]int) {
	t.bookings = slices.Clone(b)
	t.counts = maps.Clone(c)
	t.names = append(Names(nil), b...)
}

func (t *Trip) SetReassigned(b []string) {
	b = slices.Clone(b)
	t.bookings = b
}

func (t *Trip) Reset(b []string) *Trip { return &Trip{bookings: b} }

func NewTrip(b []string) *Trip { return &Trip{bookings: b} }

func Set(t *Trip, b []string) { t.bookings = b }

func (t *Trip) Fill(o *Trip, b []string) { o.bookings = b }

func (t *Trip) SetInner(b []string) { t.inner.bookings = b }

func (t *Trip) SetLocal() {
	b := []string{"x"}
	t.bookings = b
}

func (t *Trip) SetName(n string) { t.anything = n }
